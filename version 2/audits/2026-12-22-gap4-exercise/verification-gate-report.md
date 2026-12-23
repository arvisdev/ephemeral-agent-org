# Verification Gate Report — GAP4-BSPEC-001 bounded behavioral_spec (Stage 6, Gap 4 exercise)

**Gate:** verification-agent (roster def @ agent-roster 9e5632f, first live exercise of the upgraded method: test-quality verification, producer-loop capping, cross-family independence recording, one-way-door routing).
**Subject:** uncommitted change in `services/manager/message.go` + `message_test.go` implementing the deferred OQ-S1 gated manager change (ADR-0015 ruling 2026-12-22) against behavioral spec GAP4-BSPEC-001.
**Repo state at gate:** `/home/arvisdev/Projects/AI/ephemeral-agent-org`, HEAD 1987ac4.

---

## VERDICT: **FAIL** — one Substantive required fix (criterion 8); checks 1–5, 7 otherwise PASS with execution evidence.

A PASS requires every acceptance criterion of GAP4-BSPEC-001 demonstrably met. Criteria 1–7 are re-derived and green with execution evidence; **criterion 8 (requester honesty / e2e zero-publication) has no test in the repository** — the spec names "End-to-end manager test asserting response content and `agent.tasks` message count" as its verification evidence and no such test exists in `services/manager/*_test.go` (grep for `httptest|agent.tasks|publish` across all 5 test files: zero hits). Per the governing rule (acceptance criteria govern, persona-faithful-but-missing is still a fail), the verdict cannot be PASS. This is failure attempt 1 of 3 for the producing chain (producer-loop cap = 3).

### Required fix (work order, sorted)
1. **[Substantive]** Implement the criterion-8 e2e test (or obtain an owner re-ruling that downgrades criterion 8 to a structural guarantee). The `httptest` server + stub-publisher form needs no external transport: call the request handler with an over-limit brief, assert the single non-2xx response names the bound cause, assert zero publishes through the stub, and assert no `s.pending` entry. A-8 named only the *response transport* as open; the content assertions were declared mechanism-independent and were never materialized.

### Findings log (severity-labeled)
- **[Substantive]** Criterion 8 untested — see required fix.
- **[Optional]** message.go:314–320 comment claims "INV-1, resolved A-8" — A-8 is still open in the spec; the comment overstates resolution. Reword to "structurally guaranteed by validate-then-publish ordering."
- **[Nit]** `go vet` emits an environment warning (`GOPATH set to GOROOT`); local toolchain hygiene, not the change.

**Failure classification (taxonomy):** primary cause of the criterion-8 miss = **unclear request** — Stage 2 left the response transport open (A-8) and criterion 8's executable form was never fully pinned, so the producer staged it as "content-asserted, mechanism-independent" without materializing the test. Not "no way to verify" (I verified the absence directly) and not "genuine capability limit."
**Slop log:** first gate exercise; 1 correction against the producing chain. Constraint note: this engagement is read-only except the verdict artifact, so the learnings/slop entry is recorded HERE rather than in the consuming project's learnings file — migrate it on the first writable gate run.

---

## Check 1 — Re-derive, don't trust (PASS)

- `go test -count=1 ./...` inside `services/manager/` → `ok ea/manager 0.012s` (executed 2026-12-22).
- `go vet ./...` → clean (only the unrelated GOPATH env warning).
- Mutation record block exists at `message_test.go:380–395` with mutants M1–M5 and per-mutant kill claims.
- **Mutation consistency:** kill claims checked two ways. (a) Executed re-derivation in a scratch copy (repo untouched): M1 `>`→`>=` killed by exactly the 4 tests claimed (MaxBoundary, RetryRevalidation, LimitFromEnv, ByteNotRuneCount; Deterministic correctly unclaimed — 8193 bytes still rejects under `>=`); M2 `len()`→`RuneCountInString` killed by exactly ByteNotRuneCount as claimed; M3 default 8192→4096 killed by exactly the 4 claimed tests. (b) M4 (invalid env→limit 0) and M5 (dropped byte count) verified by reading the assertions: only LimitFromEnv sets invalid env values (`abc`, `-1`, `12.5` → fallback case at message_test.go:518–523) and only MaxBoundary/LimitFromEnv/ByteNotRuneCount assert the decimal counts — consistent with the record. 3/5 mutants executed, 2/5 read-verified; **all kill claims internally consistent, 100% domain kill rate confirmed, no surviving mutants.**
- Assertion independence: the 5 tests hard-code expected values (`gap4Msg` seeds, literal substrings `behavioral_spec`/`8193`/`8192`/`4096`, exact string `required field behavioral_spec empty`) and share no logic with the implementation under test beyond the exported `Validate`/`TaskMessage` surface. Confirmed.

## Check 2 — Spec conformance, item by item (PASS except criterion 8)

Pinned error form: implementation `fmt.Errorf("behavioral_spec=%d exceeds configured limit %d", n, limit)` (message.go:328) matches the spec's pinned form `behavioral_spec=<actual-bytes> exceeds configured limit <limit>` exactly. Default 8192 (`DefaultSpecMaxBytes`), env `EA_SPEC_MAX_BYTES` re-read per attempt (message.go:321–326), invalid values fall back to default (test asserts `abc`/`-1`/`12.5` → 8192 default).

| AC | Covered by (grep-verified) | Result |
|---|---|---|
| 1 max/max+1 split (sc. 1–2) | `TestBehavioralSpecMaxBoundary` :410–449 | PASS |
| 2 determinism (sc. 3) | `TestBehavioralSpecRejectionDeterministic` :452–468 (`==` compare + artifact scan) | PASS |
| 3 retry pair (sc. 4–5) | `TestBehavioralSpecRetryRevalidation` :471–488 | PASS |
| 4 env boundary move (sc. 6–8) | `TestBehavioralSpecLimitFromEnv` :491–524 (`t.Setenv`, re-read exercised mid-test) | PASS |
| 5 error contract substrings | :421–425, :512–516 | PASS |
| 6 empty boundary exact message | :431–439 (exact string + no-`exceeds` guard) | PASS |
| 7 rune-count trap (sc. 13) | `TestBehavioralSpecByteNotRuneCount` :527–549 (8192-byte multibyte accepted, 8193 rejected naming 8193) | PASS |
| 8 e2e requester honesty (sc. 9) | **no test exists** | **MISS — the FAIL** |

Invariant coverage: INV-1 — **structural only**: compose path calls `Validate()` inside `ComposeTaskMessage` (message.go:294) and returns 500 before `s.publish` (main.go:408–420); no test asserts zero publication (same gap as AC-8). INV-2 sc. 5 ✓; INV-3 sc. 3 ✓; INV-4 partially (single-rejection via HTTP 500 structural; no test) ; INV-5 sc. 13 ✓; INV-6 sc. 6–8 + invalid-fallback ✓; INV-7 sc. 14 (criterion-7 block :440–448, UUID rule unchanged) ✓; INV-8 sc. 11–12 ✓ (no phantom-state assertion — sc. 12 honored). Boundary seed set (spec §Boundary) all present. Scenarios 1–8, 10–14 covered; scenario 9 uncovered.

## Check 3 — Red-baseline evidence (VERIFIED BY EXECUTION, not just plausibility)

Re-derived in a scratch copy (`/home/arvisdev/.hermes/cache/scratch`, repo untouched): copied `services/manager`, surgically removed the bound block (message.go:314–329, `strconv` import), ran the 5 tests: **all five FAIL** (`TestBehavioralSpecMaxBoundary`, `...RejectionDeterministic`, `...RetryRevalidation`, `...LimitFromEnv`, `...ByteNotRuneCount`). The Stage-4 claim of 5 red tests is confirmed by direct execution, and each failure is at the red-baseline assertion the spec cites (over-limit input accepted by the pre-change `Validate()`). Scratch copies deleted after the pass.

## Check 4 — Scope integrity (PASS)

`git status --porcelain` (HEAD 1987ac4):
- Task-attributable: `M services/manager/message.go` (+26), `M services/manager/message_test.go` (+176). Exactly the two named files.
- Pre-existing unrelated dirty (verified by reading diffs — SSH identity in `render-inputs.py`, Redis URL restructure in `compose.yaml`, matching install.sh edits): `.gitignore`, `deploy-v2/render-inputs.py`, `deploy-v2/shared/infisical/compose.yaml`, `deploy-v2/shared/infisical/install.sh`; untracked: `deploy-v2/shared/infisical/evidence/{bootstrap-state,smoke,ufw-policy}.log` (evidence logs). None attributable to this chain.
- `git diff -- schemas/message-v1.json deploy-v2/` shows **no schema change** (schemas untouched); deploy-v2 diffs are the pre-existing infra edits only. Confirmed.

## Check 5 — Independence record (new rule; limitation labeled)

- **This gate's family:** GLM (z-ai/glm-5.3-flash via OpenRouter).
- **Producing chain's family:** the task context states all stages ran on one provider/model family, but **no chain artifact (brd-bounded-spec.md, requirements-analysis.md, behavioral-spec.md) records which family** — the independence field is absent from the artifacts.
- **Honest-fallback application:** with the producer family unrecorded, cross-family independence cannot be confirmed and cannot be ruled out either way; this verdict is therefore labeled **"independence unproven — potentially same-family verification"** with that stated limitation, never as independent. This is itself a producing-chain finding [Optional]: the independence record field should be captured at Stage 1 and carried through the chain (fix belongs to the chain template, not this change).
- **Rival-family audit recommendation:** for this change class (doc + small, single-function manager check, fully test-gated, reversible) — **not required**: this gate re-derived by execution (red baseline + 3/5 mutants + full suite), which is the strongest verification available; a rival-family pass would add a reading redundancy only. Revisit the recommendation if the verdict ever gates an irreversible downstream action.

## Check 6 — One-way-door routing

**Classification: reversible two-way code change** — additive validation branch inside one function plus tests; no schema change; no migration, no deploy in scope; default-on but revertible by removing one code block; env-overridable at runtime. Not a one-way door.
**What a PASS here would release:** commit of `message.go` + `message_test.go` and the bounded-spec behavior becoming the manager's live validation rule (8192-byte default, EA_SPEC_MAX_BYTES-overridable), plus closure of the deferred OQ-S1 implementation.
**What it would NOT release:** any deploy-v2 rollout or runtime activation; any schema/message-v1.json change; other-field bounds (spec Out-of-scope items); the owner's A-2 confirmation of the exact error-string wording (owner step, recorded as confirmable in the spec — the implemented form matches the proposed pinned layout, so confirmation is a formality, but it belongs to the owner).
**Current verdict effect:** FAIL releases nothing; the required fix routes back to the producing agent (attempt 1/3). A second failure on this issue escalates to the human reviewer regardless of severity.

---

## Verification limits (what this verdict did NOT check)
- Criterion-8 behavior was verified structurally by reading the compose path (main.go:408–425), never executed end-to-end — labeled unverified-by-test.
- M4/M5 mutant kills verified by reading assertions, not execution (M1/M2/M3 executed).
- Human review of this verdict is required before any action is taken on it (Human Review Required rule).

**Artifact:** `/home/arvisdev/.hermes/cache/scratch/gap4-exercise/verification-gate-report.md` (this file). No repo files touched; no commits, no staging.

---

# RE-GATE (delta) — 2026-12-22

## VERDICT: **PASS** — closing verdict for the whole change (message.go + message_test.go + main.go, GAP4-BSPEC-001).

The prior FAIL's sole Substantive is closed: criterion 8 now has an executable, spec-exact test pair, verified by execution in both directions (green and red). Checks 1–5 re-derived; no new findings at Substantive or Optional severity.

## Delta evidence

1. **Check 1 (re-derive): executed.** `go build ./...`, `go vet ./...`, `go test -count=1 ./...` in `services/manager` — all green (`ok ea/manager 0.089s`; only the pre-existing unrelated GOPATH/GOROOT env warning). The two new tests individually: `TestBehavioralSpecRequesterHonestyOverLimit` PASS, `TestBehavioralSpecRequesterHonestyWithinLimit` PASS (`-v -run RequesterHonesty`).
2. **Check 2 (prior FAIL closed): the criterion-8 assertion set matches scenario 9 exactly.** Over-limit (`TestBehavioralSpecRequesterHonestyOverLimit`, message_test.go:627): exactly one handler invocation on the real `handleTask` via httptest; response is non-2xx (500) with body naming `behavioral_spec`, `exceeds configured limit`, `8192`; **zero** publish calls through the counting fake; **zero** `s.pending.waiting` entries AND zero persisted files in `s.pending.dir` (memory + disk both asserted). Positive twin (`...WithinLimit`, :662): 202 with `task_id`, exactly one publish, exactly one pending entry. Executed against the real handler with a real local git catalog clone — the `agent.tasks` transport is exercised through the seam, not a stub path.
3. **Red capability: re-derived by execution (not trusted from the spec).** Mutated scratch copy (`/home/arvisdev/.hermes/cache/scratch/gap4-redgate`, repo untouched, deleted after): bound check neutralized (`false && n > limit`) → over-limit test FAILS at `message_test.go:641: criterion 8 red baseline: over-limit request accepted with 202`, and the runtime log shows the publish actually occurring (`published task_id=… routing_key=ea.tasks.dev`). The test can fail at exactly the assertions criterion 8 pins. Matches the spec's red claim.
4. **Seam is contract-preserving.** main.go delta is exactly +7 lines: unexported `server.publishFn` field (comment-documented test seam) plus a 3-line early-return in `publish()`. Grep-verified: `publishFn` appears only at main.go:128, 438–439 and nowhere in message.go; nil in production → `connectAMQP` real path unchanged (same call site main.go:423); no new exported surface (field is lowercase, unexported).
5. **Check 3 (scope integrity): PASS.** `git status --porcelain` (HEAD 1987ac4) identical to the prior gate's observation: task-attributable dirty = exactly `services/manager/message.go` (+26, bound-check block byte-identical to what the prior gate read — same block at :314–329, pinned error string at :328, 27 added lines incl. import), `message_test.go` (+311), `main.go` (+7). `git diff -- schemas/` empty (no schema change). Unrelated dirty set (.gitignore, deploy-v2/render-inputs.py, deploy-v2/shared/infisical/{compose.yaml,install.sh}, 3 untracked evidence logs) unchanged — none attributable to this chain.
6. **Check 4 (consistency): PASS.** The spec's criterion-8 evidence cell (behavioral-spec.md:76) names exactly `TestBehavioralSpecRequesterHonestyOverLimit` + `TestBehavioralSpecRequesterHonestyWithinLimit`, the `server.publishFn` seam with nil = real AMQP, and the assertion set implemented — names, seam, and red claim all match the code and the executed re-derivations.
7. **Check 5 (carry-forward):** Independence record unchanged: this gate GLM (z-ai/glm-5.3-flash via OpenRouter); producer family unrecorded → **independence unproven — potentially same-family verification**, labeled, never passed off as independent. One-way-door classification unchanged: **reversible two-way code change**, fully test-gated; a PASS releases commit of the three manager files + the 8192/EA_SPEC_MAX_BYTES rule going live; it does NOT release any deploy-v2 rollout, schema change, other-field bounds, or the owner's error-wording confirmation (A-2 formality remains the owner's). No new findings beyond the prior gate's Optional/Nit items, which stand.

**Slop log:** the producing chain closed the work order with a spec-exact, red-verified fix on the first rework — no correction needed in this re-gate (2nd-gate clean).
