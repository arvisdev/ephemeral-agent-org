// Copyright 2026 A&R Visual Development Inc (arvisdev)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func testAgent() AgentIndexEntry {
	return AgentIndexEntry{
		Ref: "dev-agent", Name: "Dev Agent", Role: "dev",
		Folder: "agents/dev-agent", Skills: []string{"go", "git"},
		SpecRef: "agents/dev-agent/behavioral-spec.md",
	}
}

func testReq() TaskRequest {
	return TaskRequest{Title: "add health endpoint", AgentCapability: "dev", TaskBrief: "add /healthz"}
}

// --- ttl_s rule: max(3 × B1 boot-time p50, brief estimate) -----------------

func TestComputeTTLS(t *testing.T) {
	cases := []struct {
		name         string
		bootP50, est int64
		want         int64
	}{
		{"estimate dominates", 60, 1800, 1800},
		{"3x p50 dominates", 60, 100, 180},
		{"equal", 300, 900, 900},
		{"zero estimate", 45, 0, 135},
		{"floor at 1 (schema minimum)", 0, 0, 1},
		{"negative p50 clamped", -5, 10, 10},
	}
	for _, tc := range cases {
		if got := ComputeTTLS(tc.bootP50, tc.est); got != tc.want {
			t.Errorf("%s: ComputeTTLS(%d,%d) = %d, want %d", tc.name, tc.bootP50, tc.est, got, tc.want)
		}
	}
}

// --- schema conformance (schemas/message-v1.json) ---------------------------

func TestComposeTaskMessageSchemaConformance(t *testing.T) {
	msg, err := ComposeTaskMessage(testReq(), testAgent(),
		"https://github.com/owner/agent-roster.git",
		"https://github.com/owner/project.git", "desktop-engineer", "ea-tasks.response.domain-a", 60, 100)
	if err != nil {
		t.Fatalf("ComposeTaskMessage: %v", err)
	}
	if err := msg.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	// required fields present + typed per the schema
	if !uuidRe.MatchString(msg.TaskID) {
		t.Errorf("task_id %q not a UUID", msg.TaskID)
	}
	if msg.AgentRef == "" || msg.BehavioralSpec == "" || msg.RepoTarget == "" || msg.Requester == "" {
		t.Errorf("a required field is empty: %+v", msg)
	}
	// agent_ref = repo location + repo folder (Note 1)
	if !strings.HasPrefix(msg.AgentRef, "https://github.com/owner/agent-roster.git#") ||
		!strings.HasSuffix(msg.AgentRef, "agents/dev-agent") {
		t.Errorf("agent_ref = %q, want repo#folder", msg.AgentRef)
	}
	// ttl_s written by the manager: max(3*60, 100) = 180
	if msg.TTLS == nil || *msg.TTLS != 180 {
		t.Errorf("ttl_s = %v, want 180 (manager sole writer)", msg.TTLS)
	}
	// MarshalStrict output must contain exactly the schema's allowed keys
	b, err := msg.MarshalStrict()
	if err != nil {
		t.Fatalf("MarshalStrict: %v", err)
	}
	var probe map[string]any
	if err := json.Unmarshal(b, &probe); err != nil {
		t.Fatalf("wire format not JSON: %v", err)
	}
	for _, k := range []string{"task_id", "agent_ref", "behavioral_spec", "repo_target", "requester", "ttl_s"} {
		if _, ok := probe[k]; !ok {
			t.Errorf("wire format missing %q: %s", k, b)
		}
	}
	if len(probe) != 7 {
		t.Errorf("wire format has %d keys, want exactly the 7 schema properties (incl. reply_to): %s", len(probe), b)
	}
	if probe["reply_to"] != "ea-tasks.response.domain-a" {
		t.Errorf("reply_to not stamped on the outbound message: %s", b)
	}
	// unique task_ids across compositions (idempotency key)
	msg2, _ := ComposeTaskMessage(testReq(), testAgent(), "r", "rt", "rq", "", 1, 1)
	if msg2.TaskID == msg.TaskID {
		t.Error("two compositions produced the same task_id")
	}
}

func TestComposeTaskMessageRejections(t *testing.T) {
	if _, err := ComposeTaskMessage(testReq(), AgentIndexEntry{Role: "dev"}, "repo", "rt", "rq", "", 1, 1); err == nil {
		t.Error("entry without folder accepted")
	}
	if _, err := ComposeTaskMessage(testReq(), testAgent(), "", "rt", "rq", "", 1, 1); err == nil {
		t.Error("empty catalog repo accepted")
	}
	if _, err := ComposeTaskMessage(testReq(), testAgent(), "repo", "", "rq", "", 1, 1); err == nil {
		t.Error("empty repo_target accepted")
	}
	if _, err := ComposeTaskMessage(testReq(), testAgent(), "repo", "rt", "", "", 1, 1); err == nil {
		t.Error("empty requester accepted")
	}
}

// --- reply_to: present stamps the manager's queue; absent stays absent ------

func TestReplyToStampedAndOmitted(t *testing.T) {
	msg, err := ComposeTaskMessage(testReq(), testAgent(), "repo", "rt", "rq", "ea-tasks.response.domain-b", 1, 1)
	if err != nil {
		t.Fatalf("ComposeTaskMessage: %v", err)
	}
	if msg.ReplyTo != "ea-tasks.response.domain-b" {
		t.Errorf("reply_to = %q, want the publishing manager's queue", msg.ReplyTo)
	}
	b, err := msg.MarshalStrict()
	if err != nil {
		t.Fatalf("MarshalStrict: %v", err)
	}
	if !strings.Contains(string(b), `"reply_to":"ea-tasks.response.domain-b"`) {
		t.Errorf("marshaled message missing reply_to: %s", b)
	}
	// Absent reply_to (legacy manager): the field must not leak onto the wire
	// so old lifecycle publishers fall back to the shared queue.
	legacy, err := ComposeTaskMessage(testReq(), testAgent(), "repo", "rt", "rq", "", 1, 1)
	if err != nil {
		t.Fatalf("ComposeTaskMessage legacy: %v", err)
	}
	b, err = legacy.MarshalStrict()
	if err != nil {
		t.Fatalf("MarshalStrict legacy: %v", err)
	}
	if strings.Contains(string(b), "reply_to") {
		t.Errorf("absent reply_to leaked onto the wire (omitempty): %s", b)
	}
}

// --- per-domain response queue derivation (wrong-queue isolation) -----------

func TestResponseQueueNameDerivation(t *testing.T) {
	cases := []struct{ env, id, want string }{
		{"", "", DefaultResponseQueue},                       // legacy default
		{"", "domain-a", DefaultResponseQueue + ".domain-a"}, // per-domain
		{"", "domain-b", DefaultResponseQueue + ".domain-b"}, // distinct per manager
		{"custom-queue", "domain-a", "custom-queue"},         // explicit RESPONSE_QUEUE wins
		{"custom-queue", "", "custom-queue"},                 // explicit with no id
	}
	for _, tc := range cases {
		if got := ResponseQueueName(tc.env, tc.id); got != tc.want {
			t.Errorf("ResponseQueueName(%q,%q) = %q, want %q", tc.env, tc.id, got, tc.want)
		}
	}
	if ResponseQueueName("", "domain-a") == ResponseQueueName("", "domain-b") {
		t.Error("two managers with different MANAGER_ID derived the same response queue — no isolation")
	}
}

// --- per-request repo_target allow-list (Change 2) --------------------------

func TestValidateRepoTarget(t *testing.T) {
	static := "repos/primary"
	none := map[string]bool{}
	listed := ParseRepoTargetAllowlist(" repos/docs , repos/infra ,")

	// Absent per-request target → static fallback, always allowed.
	if err := ValidateRepoTarget("", static, none); err != nil {
		t.Errorf("empty target must fall back to static, got %v", err)
	}
	// Static target always permitted.
	if err := ValidateRepoTarget(static, static, none); err != nil {
		t.Errorf("static target rejected: %v", err)
	}
	// Empty allow-list: only the static target is permitted.
	if err := ValidateRepoTarget("repos/docs", static, none); err == nil {
		t.Error("non-allowlisted target accepted with empty allow-list")
	}
	// Non-empty allow-list: listed targets pass, unlisted fail.
	if err := ValidateRepoTarget("repos/docs", static, listed); err != nil {
		t.Errorf("allow-listed target rejected: %v", err)
	}
	if err := ValidateRepoTarget("repos/other", static, listed); err == nil {
		t.Error("unlisted target accepted despite non-empty allow-list")
	}
	// Parse hygiene.
	if listed["repos/docs"] == false || listed["repos/infra"] == false || listed[""] == true {
		t.Errorf("ParseRepoTargetAllowlist mishandled entries: %v", listed)
	}
}

// --- agent index search ------------------------------------------------------

func TestMatchAgent(t *testing.T) {
	index := []AgentIndexEntry{
		{Ref: "dev-agent", Role: "dev", Folder: "agents/dev-agent"},
		{Ref: "review-agent", Role: "reviewer", Folder: "agents/review-agent"},
	}
	got, err := MatchAgent(index, "dev")
	if err != nil || got.Ref != "dev-agent" {
		t.Errorf("MatchAgent(dev) = %+v, %v", got, err)
	}
	if _, err := MatchAgent(index, "qa"); err == nil {
		t.Error("unknown capability accepted")
	}
	if _, err := MatchAgent(index, ""); err == nil {
		t.Error("empty capability accepted")
	}
	if got, err := MatchAgent(index, "review-agent"); err != nil || got.Folder != "agents/review-agent" {
		t.Errorf("exact ref match failed: %+v, %v", got, err)
	}
}

func TestParseAgentIndex(t *testing.T) {
	idx, err := ParseAgentIndex([]byte(`[
		{"ref":"dev-agent","name":"Dev Agent","role":"dev","folder":"agents/dev-agent","skills":["go"],"spec_ref":"agents/dev-agent/behavioral-spec.md"}
	]`))
	if err != nil || len(idx) != 1 || idx[0].Role != "dev" {
		t.Fatalf("ParseAgentIndex = %+v, %v", idx, err)
	}
	if _, err := ParseAgentIndex([]byte(`not json`)); err == nil {
		t.Error("malformed index accepted")
	}
	if _, err := ParseAgentIndex([]byte(`[]`)); err == nil {
		t.Error("empty index accepted")
	}
}

// --- response filtering (ea-tasks.response) -------------------------------

func TestResponseMatches(t *testing.T) {
	const id = "6f9619ff-8b86-d011-b42d-00c04fc964ff"
	if !ResponseMatches(TaskResponse{TaskID: id, Status: "success", Artifact: "task/" + id}, id) {
		t.Error("matching response filtered out")
	}
	for _, resp := range []TaskResponse{
		{TaskID: "00000000-0000-0000-0000-000000000000", Status: "success"},
		{TaskID: "", Status: "success"},
	} {
		if ResponseMatches(resp, id) {
			t.Errorf("response %+v should be ignored", resp)
		}
	}
}

func TestBuildReport(t *testing.T) {
	const id = "6f9619ff-8b86-d011-b42d-00c04fc964ff"
	r, err := BuildReport(TaskResponse{TaskID: id, Status: "success", Artifact: "task/" + id + "@abc123"}, "")
	if err != nil {
		t.Fatalf("BuildReport: %v", err)
	}
	if r.Status != "success" || r.Artifact != "task/"+id+"@abc123" || r.TaskID != id {
		t.Errorf("report = %+v", r)
	}
	if r.CompletedAt == "" {
		t.Error("completed_at missing")
	}
	// failure: human-visible reason (M5 §5)
	r, err = BuildReport(TaskResponse{TaskID: id, Status: "failure"}, "hydration source down")
	if err != nil {
		t.Fatalf("BuildReport failure: %v", err)
	}
	if r.Status != "failure" || r.Reason != "hydration source down" {
		t.Errorf("failure report = %+v", r)
	}
	r, _ = BuildReport(TaskResponse{TaskID: id, Status: "failure"}, "")
	if r.Reason == "" {
		t.Error("failure without worker reason must still carry a human-visible reason")
	}
	if _, err := BuildReport(TaskResponse{TaskID: id, Status: "weird"}, ""); err == nil {
		t.Error("unknown status accepted")
	}
	if _, err := BuildReport(TaskResponse{}, ""); err == nil {
		t.Error("response without task_id accepted")
	}
	// report marshals to the /reports/<task_id>.json shape
	b, _ := json.Marshal(r)
	var probe map[string]any
	json.Unmarshal(b, &probe)
	for _, k := range []string{"task_id", "status", "outcome", "reason", "completed_at"} {
		if _, ok := probe[k]; !ok {
			t.Errorf("report JSON missing %q: %s", k, b)
		}
	}
}

// --- catalog-consumption contract --------------------------------------------
// Only consumption:"runtime" entries are valid work-package targets.
// Explicit "persona" is always rejected; absent classification warns and
// proceeds unless EA_STRICT_CATALOG=true (older roster clones, fail-open).

func TestCheckConsumption(t *testing.T) {
	runtime := testAgent()
	runtime.Consumption = "runtime"
	persona := testAgent()
	persona.Consumption = "persona"
	unset := testAgent() // no field (older roster clone)

	if _, err := checkConsumption(runtime); err != nil {
		t.Errorf("runtime entry must pass, got %v", err)
	}
	if cls, err := checkConsumption(persona); cls != consumptionPersona || err == nil {
		t.Errorf("persona entry must be rejected as persona, got cls=%d err=%v", cls, err)
	} else if !strings.Contains(err.Error(), "not directly manager-routed") {
		t.Errorf("persona rejection should explain the contract, got %v", err)
	}
	if cls, err := checkConsumption(unset); cls != consumptionUnset || err == nil {
		t.Errorf("unset classification must be flagged as unset, got cls=%d err=%v", cls, err)
	}
}

func TestResolveAgentConsumption(t *testing.T) {
	writeIndex := func(t *testing.T, entries ...AgentIndexEntry) string {
		t.Helper()
		dir := t.TempDir()
		b, _ := json.Marshal(struct {
			Agents []AgentIndexEntry `json:"agents"`
		}{entries})
		if err := os.WriteFile(filepath.Join(dir, "index.json"), b, 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}

	persona := testAgent()
	persona.Consumption = "persona"
	unset := testAgent() // pre-classification clone

	req := TaskRequest{Title: "t", AgentCapability: "dev", TaskBrief: "b"}

	// persona classification: rejected regardless of strict mode
	dir := writeIndex(t, persona)
	if _, _, err := resolveAgent(dir, req); err == nil {
		t.Error("persona-classified entry must be rejected")
	} else if !strings.Contains(err.Error(), "not directly manager-routed") {
		t.Errorf("unexpected error: %v", err)
	}

	// absent classification, strict off (default): warn-and-proceed
	dir = writeIndex(t, unset)
	agent, _, err := resolveAgent(dir, req)
	if err != nil {
		t.Errorf("absent classification must fail-open in lenient mode, got %v", err)
	} else if agent.Ref != unset.Ref {
		t.Errorf("wrong agent returned: %s", agent.Ref)
	}

	// absent classification, strict on: rejected
	t.Setenv(EnvStrictCatalog, "true")
	if _, _, err := resolveAgent(dir, req); err == nil {
		t.Error("absent classification must be rejected under EA_STRICT_CATALOG=true")
	}
}

// --- GAP4-BSPEC-001: bounded behavioral_spec (GAP4-BRS / REQ-401..405) ------
// Expected values are hard-coded from the spec's scenarios; no shared logic
// with the implementation under test (red-first, single acceptance gate).
//
// MUTATION VERIFICATION RECORD (Stage 5, test-quality hardening; 2026-12-22)
// Manual single-operator mutants applied to Validate()'s bound logic in
// message.go, each run against these 5 tests and reverted exactly
// (message.go byte-identical after the pass; run with:
//  go test -run TestBehavioralSpec -count=1 inside services/manager/):
//
//	M1  `n > limit` -> `n >= limit`        KILLED  TestBehavioralSpecMaxBoundary,
//	                                               RetryRevalidation, LimitFromEnv, ByteNotRuneCount
//	M2  len() -> utf8.RuneCountInString    KILLED  TestBehavioralSpecByteNotRuneCount
//	M3  DefaultSpecMaxBytes 8192 -> 4096   KILLED  MaxBoundary, RetryRevalidation,
//	                                               LimitFromEnv, ByteNotRuneCount
//	M4  invalid env -> limit 0 (no default) KILLED TestBehavioralSpecLimitFromEnv
//	M5  error drops actual byte count      KILLED  MaxBoundary, LimitFromEnv, ByteNotRuneCount
//
// Kill rate: 5/5 (100% domain mutants). No surviving mutants, no HELD findings.
// These tests are the regression gate for any regeneration of the bound logic.

const gap4UUID = "6f9619ff-8b86-d011-b42d-00c04fc964ff"

func gap4Msg(spec string) TaskMessage {
	return TaskMessage{
		TaskID:         gap4UUID,
		AgentRef:       "https://github.com/owner/agent-roster.git#agents/dev-agent",
		BehavioralSpec: spec,
		RepoTarget:     "https://github.com/owner/project.git",
		Requester:      "gap4-test",
	}
}

// Scenarios 1-2 (criterion 1), 10, plus criteria 6-7 assertions.
func TestBehavioralSpecMaxBoundary(t *testing.T) {
	t.Setenv("EA_SPEC_MAX_BYTES", "") // unset -> default 8192
	spec8192 := strings.Repeat("a", 8192)
	if err := gap4Msg(spec8192).Validate(); err != nil {
		t.Errorf("scenario 1: exactly-L-byte spec must be accepted, got %v", err)
	}
	msg := gap4Msg(spec8192 + "b") // 8193 bytes, all other fields valid
	err := msg.Validate()
	if err == nil {
		t.Fatal("scenario 2: 8193-byte spec accepted (red baseline: no bound check)")
	}
	for _, want := range []string{"behavioral_spec", "8193", "8192"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("scenario 2: error %q missing substring %q", err.Error(), want)
		}
	}
	// scenario 10: inclusive limit -- spec length == limit accepts.
	t.Setenv("EA_SPEC_MAX_BYTES", "8193")
	if err := msg.Validate(); err != nil {
		t.Errorf("scenario 10: limit 8193 must accept an 8193-byte spec, got %v", err)
	}
	// criterion 6: empty boundary keeps the pre-existing exact message.
	t.Setenv("EA_SPEC_MAX_BYTES", "")
	err = gap4Msg("").Validate()
	if err == nil || err.Error() != "required field behavioral_spec empty" {
		t.Errorf("criterion 6: empty spec must yield exactly the pre-existing message, got %v", err)
	}
	if err != nil && strings.Contains(err.Error(), "exceeds") {
		t.Errorf("criterion 6 / INV-8: empty spec routed to the bound error: %v", err)
	}
	// criterion 7 (additivity): pre-existing rules unchanged.
	if err := gap4Msg(strings.Repeat("a", 100)).Validate(); err != nil {
		t.Errorf("criterion 7: valid message rejected: %v", err)
	}
	badID := gap4Msg(strings.Repeat("a", 100))
	badID.TaskID = "not-a-uuid"
	if err := badID.Validate(); err == nil || err.Error() != `task_id not a UUID: "not-a-uuid"` {
		t.Errorf("criterion 7: pre-existing task_id rule changed, got %v", err)
	}
}

// Scenario 3 / INV-3 (criterion 2): byte-identical rejection on repeat calls.
func TestBehavioralSpecRejectionDeterministic(t *testing.T) {
	t.Setenv("EA_SPEC_MAX_BYTES", "")
	msg := gap4Msg(strings.Repeat("a", 8193))
	e1 := msg.Validate()
	e2 := msg.Validate()
	if e1 == nil || e2 == nil {
		t.Fatalf("scenario 3 red baseline: over-limit input must reject (e1=%v e2=%v)", e1, e2)
	}
	if e1.Error() != e2.Error() {
		t.Errorf("scenario 3: rejection strings differ:\n  %q\n  %q", e1.Error(), e2.Error())
	}
	for _, artifact := range []string{"time.Time", "0x", "attempt"} {
		if strings.Contains(e1.Error(), artifact) {
			t.Errorf("scenario 3 / INV-3: error contains artifact %q: %q", artifact, e1.Error())
		}
	}
}

// Scenarios 4-5 (criterion 3): retry revalidation under the same task_id.
func TestBehavioralSpecRetryRevalidation(t *testing.T) {
	t.Setenv("EA_SPEC_MAX_BYTES", "")
	over := gap4Msg(strings.Repeat("a", 8193)) // same task_id throughout
	e1 := over.Validate()
	e2 := over.Validate() // byte-identical resubmission
	if e1 == nil || e2 == nil {
		t.Fatal("scenario 4 red baseline: unchanged over-limit retry must reject")
	}
	if e1.Error() != e2.Error() {
		t.Errorf("scenario 4: retry rejection differs:\n  %q\n  %q", e1.Error(), e2.Error())
	}
	// scenario 5: corrected retry (exactly L bytes) under the same task_id -> accepted.
	corrected := over
	corrected.BehavioralSpec = strings.Repeat("a", 8192)
	if err := corrected.Validate(); err != nil {
		t.Errorf("scenario 5: corrected retry must be accepted (no poisoned task_id), got %v", err)
	}
}

// Scenarios 6-8 (criterion 4): the boundary moves with EA_SPEC_MAX_BYTES.
func TestBehavioralSpecLimitFromEnv(t *testing.T) {
	probe := gap4Msg(strings.Repeat("x", 1500))
	t.Setenv("EA_SPEC_MAX_BYTES", "1000")
	if err := probe.Validate(); err == nil {
		t.Error("scenario 6: 1500-byte probe accepted under limit 1000")
	}
	t.Setenv("EA_SPEC_MAX_BYTES", "2000")
	if err := probe.Validate(); err != nil {
		t.Errorf("scenario 6: 1500-byte probe rejected under limit 2000: %v", err)
	}
	// scenario 7: unset -> default 8192.
	t.Setenv("EA_SPEC_MAX_BYTES", "")
	if err := gap4Msg(strings.Repeat("a", 8192)).Validate(); err != nil {
		t.Errorf("scenario 7: default limit 8192 must accept an 8192-byte spec: %v", err)
	}
	// scenario 8: override honored over the default.
	t.Setenv("EA_SPEC_MAX_BYTES", "4096")
	err := gap4Msg(strings.Repeat("a", 8192)).Validate()
	if err == nil {
		t.Fatal("scenario 8: 8192-byte spec accepted under override 4096")
	}
	for _, want := range []string{"8192", "4096"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("scenario 8: error %q missing %q", err.Error(), want)
		}
	}
	// Resolved ruling: invalid env values fall back to the 8192 default.
	for _, bad := range []string{"abc", "-1", "12.5"} {
		t.Setenv("EA_SPEC_MAX_BYTES", bad)
		if err := gap4Msg(strings.Repeat("a", 8192)).Validate(); err != nil {
			t.Errorf("invalid EA_SPEC_MAX_BYTES=%q must fall back to default 8192, got %v", bad, err)
		}
	}
}

// Scenario 13 / INV-5 (criterion 7): bytes, not runes.
func TestBehavioralSpecByteNotRuneCount(t *testing.T) {
	t.Setenv("EA_SPEC_MAX_BYTES", "")
	const smile = "\U0001F600" // 4 bytes per rune
	// exactly 8192 bytes: 2048 smiles.
	exact := strings.Repeat(smile, 2048)
	if len(exact) != 8192 {
		t.Fatalf("test seed broken: exact spec is %d bytes", len(exact))
	}
	if err := gap4Msg(exact).Validate(); err != nil {
		t.Errorf("scenario 13: multibyte spec of exactly 8192 bytes must be accepted, got %v", err)
	}
	// 8193 bytes: 2048 smiles + 1 ASCII pad byte, rune count 2049 << 8192.
	over := exact + "b"
	if len(over) != 8193 {
		t.Fatalf("test seed broken: over spec is %d bytes", len(over))
	}
	err := gap4Msg(over).Validate()
	if err == nil {
		t.Fatal("scenario 13 red baseline: 8193-byte multibyte spec accepted (rune-count trap)")
	}
	if !strings.Contains(err.Error(), "8193") {
		t.Errorf("scenario 13: error %q must name the actual byte count 8193", err.Error())
	}
}

// --- criterion 8 / scenario 9 (GAP4-BSPEC-001): requester honesty e2e -------
// httptest against the REAL handler (handleTask) with a local file-path
// catalog clone (cloneCatalog accepts a plain path; no network). The
// publish seam (server.publishFn) substitutes a counting fake so the
// zero-publication assertion is executable without AMQP; nil = real path,
// unchanged behavior. "Exactly one response" = one ServeHTTP invocation and
// one WriteHeader observed on the recorder.
//
// Red capability: with the bound check absent (mutated scratch copy, see
// the MUTATION VERIFICATION RECORD above), the over-limit request flows
// through compose → publish → pending → 202, so the non-2xx assertion, the
// zero-publish count and the empty-pending assertion all fail — the test
// can fail at exactly the assertions criterion 8 pins.

func gap4Server(t *testing.T, specContent string) (*server, *[]string) {
	t.Helper()
	// Local catalog repo for cloneCatalog's git clone.
	catalogDir := t.TempDir()
	agentDir := filepath.Join(catalogDir, "agents", "dev-agent")
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		t.Fatal(err)
	}
	idx := []AgentIndexEntry{{
		Ref: "dev-agent", Name: "Dev Agent", Role: "dev",
		Folder: "agents/dev-agent", Skills: []string{"go"},
		Consumption: "runtime",
	}}
	b, _ := json.Marshal(struct {
		Agents []AgentIndexEntry `json:"agents"`
	}{idx})
	if err := os.WriteFile(filepath.Join(catalogDir, "index.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agentDir, "behavioral-spec.md"), []byte(specContent), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"-C", catalogDir, "init", "-q"},
		{"-C", catalogDir, "add", "index.json", "agents/dev-agent/behavioral-spec.md"},
		{"-C", catalogDir, "-c", "user.email=test@test", "-c", "user.name=test", "commit", "-q", "-m", "seed"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	reportsDir := t.TempDir()
	var published []string
	s := &server{
		cfg: config{
			catalogRepo:   catalogDir,
			repoTarget:    "https://github.com/owner/project.git",
			requester:     "gap4-e2e-test",
			tasksExchange: "agent.tasks",
			bootP50S:      10,
			briefEstS:     100,
			// hermes class: no toolchain gate bound, no hydration rejection.
			defaultExecutor: ExecutorHermes,
		},
		pending:    newPending(reportsDir),
		amqpCancel: make(chan struct{}),
		publishFn: func(body []byte, routingKey string) error {
			published = append(published, routingKey)
			return nil
		},
	}
	return s, &published
}

// criterion 8 / scenario 9: over-limit submission yields exactly ONE
// rejection naming the bound cause, ZERO publishes to the tasks exchange,
// and NO pending entry.
func TestBehavioralSpecRequesterHonestyOverLimit(t *testing.T) {
	t.Setenv("EA_SPEC_MAX_BYTES", "") // default 8192
	s, published := gap4Server(t, "seed spec\n")
	req := testReq()
	req.TaskBrief = strings.Repeat("x", 9000) // spec ≈ 9000+ bytes > 8192
	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest(http.MethodPost, "/task", bytes.NewReader(body))
	w := httptest.NewRecorder()
	s.handleTask(w, httpReq) // exactly one handler invocation = one response

	if w.Code == 0 {
		t.Fatal("no response written at all")
	}
	if w.Code < 400 {
		t.Fatalf("criterion 8 red baseline: over-limit request accepted with %d", w.Code)
	}
	respBody := w.Body.String()
	for _, want := range []string{"behavioral_spec", "exceeds configured limit", "8192"} {
		if !strings.Contains(respBody, want) {
			t.Errorf("rejection body %q missing bound-cause substring %q", respBody, want)
		}
	}
	if len(*published) != 0 {
		t.Errorf("criterion 8 red baseline: %d message(s) published to the tasks exchange on a rejected submission: %v", len(*published), *published)
	}
	if n := len(s.pending.waiting); n != 0 {
		t.Errorf("criterion 8 red baseline: pending has %d entr(y/ies) after a rejected submission", n)
	}
	if pendingFiles, _ := os.ReadDir(s.pending.dir); len(pendingFiles) != 0 {
		t.Errorf("pending files persisted on disk after rejection: %d", len(pendingFiles))
	}
}

// Positive twin (scenario 1 through the same handler): a within-limit
// request is accepted with exactly one publish and one pending entry.
func TestBehavioralSpecRequesterHonestyWithinLimit(t *testing.T) {
	t.Setenv("EA_SPEC_MAX_BYTES", "")
	s, published := gap4Server(t, "seed spec\n")
	req := testReq()
	body, _ := json.Marshal(req)
	w := httptest.NewRecorder()
	s.handleTask(w, httptest.NewRequest(http.MethodPost, "/task", bytes.NewReader(body)))

	if w.Code != http.StatusAccepted {
		t.Fatalf("within-limit request: code %d, want 202; body %s", w.Code, w.Body.String())
	}
	var resp struct {
		TaskID string `json:"task_id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || resp.TaskID == "" {
		t.Fatalf("202 body must carry task_id: %s (%v)", w.Body.String(), err)
	}
	if len(*published) != 1 {
		t.Fatalf("within-limit request: %d publishes recorded, want exactly 1: %v", len(*published), *published)
	}
	if n := len(s.pending.waiting); n != 1 {
		t.Fatalf("within-limit request: pending has %d entries, want 1", n)
	}
}
