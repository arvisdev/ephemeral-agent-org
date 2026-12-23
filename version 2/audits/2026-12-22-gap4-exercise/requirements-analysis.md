# Requirements Analysis — Bounded behavioral_spec (Stage 2 of Gap 4)

- **Artifact:** GAP4-REQ (requirements analysis over BRD GAP4-BRS)
- **Date:** 2026-12-22
- **Agent:** eph-requirements-analyst (requirement-structuring writer + ambiguity-review modes; upgraded checks per agent-roster commit 9e5632f applied)
- **Inputs:** `/home/arvisdev/.hermes/cache/scratch/gap4-exercise/brd-bounded-spec.md` (BRD, consumed as chain artifact, not re-derived)
- **Ground facts used (verified by orchestrator):** repo `/home/arvisdev/Projects/AI/ephemeral-agent-org` @ 1987ac4; validation path `TaskMessage.Validate()` in `services/manager/message.go:290`; 12 existing tests in `message_test.go`; manager is its own Go module; `behavioral_spec` is required free text in `schemas/message-v1.json` with byte-exact hashing convention (`approval_hash`).
- **Repo cross-check during authoring (read-only):** `Validate()` (message.go:290–316) currently returns nil on success / non-nil error on failure, and already rejects an empty `behavioral_spec` with `"required field behavioral_spec empty"`. Derived REQs below assume this return convention (nil = accept, non-nil = reject); stated in open item A-3.
- **Status:** DRAFT — human review required before use downstream.
- **Read-only pass; no commits.**

---

## 1. Derived requirements (EARS-style, INVEST-tested, each with a check naming an exact observable)

Convention: `Validate()` returns `error`; nil = accepted, non-nil = rejected. REQ-IDs are new; each maps to its BRS in §5.

### REQ-401 — Reject over-limit spec at validation (trace: BRS-001)
- **EARS:** While the manager's validation path is evaluating a work-package message whose `behavioral_spec` byte length (UTF-8 bytes as serialized, per the `approval_hash` byte-exact convention) is strictly greater than the configured maximum, the manager shall return a non-nil validation error and shall not publish the message to `agent.tasks`.
- **INVEST:** Negociable (bound is configured per REQ-404); Individual (one field, one bound); Verifiable (byte count vs configured integer); Estimable (one comparison in one function); Small.
- **Verifying check (exact observable):** In the manager module test suite, construct two messages differing only in `behavioral_spec`: one of exactly L bytes and one of exactly L+1 bytes, where L is the configured limit. Observed expected values: `Validate()` on the L-byte message returns `nil`; `Validate()` on the (L+1)-byte message returns a non-nil error whose string contains `behavioral_spec` and `exceeds` and the limit value rendered in decimal (see A-2). A suite that accepts both or rejects both, or that returns an error not containing both substrings, fails. (Test pair must split; consistent with BRS-001's split-pair criterion.)
- **Source:** BRD §2 BRS-001; ground facts (message.go:290).

### REQ-402 — Deterministic rejection output (trace: BRS-002)
- **EARS:** When the manager rejects a work-package message because its `behavioral_spec` byte length exceeds the configured maximum, the manager shall return the same error string and the same rejection outcome on every invocation with that identical input.
- **INVEST:** Individual; Verifiable (byte-identical strings comparable); no unverifiable adjectives; no hidden actor (the validation function is the producer).
- **Verifying check (exact observable):** Call the same validation invocation twice in-process with a byte-identical over-limit message. Observed expected value: the two returned error strings are byte-identical under `==` comparison, and both outcomes are rejections. Any difference in bytes fails. (Error output must not embed non-deterministic material — timestamps, memory addresses, map-iteration order — see A-2.)
- **Source:** BRD §2 BRS-002.

### REQ-403 — Retry revalidation (trace: BRS-003)
- **EARS:** When a work-package message previously rejected for an over-limit `behavioral_spec` is resubmitted with the same `task_id` and a spec that is still over the configured maximum, the manager shall revalidate the spec on the new attempt and reject it again with the identical rejection outcome and error string.
- **EARS (complement, the repair path):** When a package rejected for an over-limit spec is resubmitted with the same `task_id` and a `behavioral_spec` whose byte length is at or under the configured maximum, the manager shall accept it.
- **INVEST:** Individual (split into two statements rather than bundling accept/reject under one clause); Verifiable; Small (manager-side only; CoS-side prevention is out of scope per BRD).
- **Verifying check (exact observable):** Test case: (a) submit over-limit package under task_id T → observe rejection with error string E; (b) resubmit the identical package under T → observe rejection with error string byte-identical to E; (c) resubmit under T with spec trimmed to exactly L bytes → observe `Validate()` returns `nil`. Case (b) returning acceptance, or a non-identical error string, fails; case (c) returning non-nil fails.
- **Source:** BRD §2 BRS-003; BRD §3 idempotency row (within-bound retry is the intended repair path).

### REQ-404 — Config-sourced limit (trace: BRS-004)
- **EARS:** When the manager's validation path evaluates a work-package message, the manager shall read the maximum `behavioral_spec` byte size from deployment configuration and shall apply the configured value as the accept/reject boundary without any code change to move the boundary.
- **INVEST:** Verifiable via a two-config test; Individual (one knob, this field only per BRD scope line); Small.
- **Verifying check (exact observable):** With a fixed probe package whose spec is exactly 1,500 bytes, run the validation under limit=1,000 → `Validate()` returns non-nil; run again under limit=2,000 → returns `nil`. Boundary not moving (same outcome under both configs, or a constant used instead of config) fails. (The mechanism for supplying the two values is the open item A-1; this check is executable under any mechanism that lets the test set two different values.)
- **Source:** BRD §2 BRS-004; BRD §4 default 8,192 bytes (proposal; owner gate is authoritative).

### REQ-405 — Honest requester-visible rejection (trace: BRS-005, BRS-002)
- **EARS:** When the manager rejects a work-package message because its `behavioral_spec` byte length exceeds the configured maximum, the manager shall surface to the requester (correlated on `task_id`, per the message-v1 `requester` field) exactly one rejection response whose content states the bound-exceeded cause, with no acceptance, no silent drop, and no partial publication state (nothing published to `agent.tasks`, no workflow created).
- **INVEST:** Verifiable (observable = the response content and absence of publication); Individual; Small (requester-visible path only; no truncation/repair, per BRD out-of-scope).
- **Verifying check (exact observable):** End-to-end manager test: submit an over-limit package; observe the requester-visible response is exactly one rejection whose message content contains the substring `behavioral_spec` and a bound-exceeded cause string (per A-2 wording), AND observe that the `agent.tasks` topic received zero messages for that submission (and no task record was created). A success-shaped response, a second response, an omitted cause, or a published message fails.
- **Source:** BRD §2 BRS-005; BRD §3 exception/error row (no partial state).

---

## 2. Always-holds rules (stated verbatim; none implied)

1. **AH-1:** A rejected package is never published to `agent.tasks` and never creates a workflow — for any rejection reason, including the over-limit bound, on any attempt.
2. **AH-2:** A retry with a within-bound spec under the same `task_id` is accepted — revalidation is per attempt; a prior rejection never poisons the task_id. (task_id remains the workflow-idempotency key unchanged, per BRD §2 BRS-003 out-of-scope.)
3. **AH-3:** Identical over-limit input yields byte-identical rejection output — the rejection error string for a given over-limit package is a pure function of that package and the configured limit; no timestamps, addresses, or iteration-order artifacts in the error.
4. **AH-4:** No partial or misleading success state — an over-limit package yields exactly one rejection response to the requester; there is no acceptance, no silent drop, no truncation, no auto-repair, no content rewriting.
5. **AH-5:** The bound is measured in UTF-8 bytes of the `behavioral_spec` string as serialized, consistent with the byte-exact `approval_hash` hashing convention — never in runes, characters, words, or schema-layer size units.
6. **AH-6:** The limit is read from configuration on every validation attempt — the accept/reject boundary follows the currently configured value; no hardcoded constant participates in the decision.
7. **AH-7:** Validation of all pre-existing rules is unchanged — every rule in `Validate()` before this change (UUID, required fields, ttl_s, priority, toolchain gate) applies with the same outcomes as before; the bound is additive behavior, not a replacement.

---

## 3. Ambiguity review of the BRD (triage: defect-in-behavior-statement [B] = restate, or defect-in-verifying-check [C] = rewrite the check)

| # | Finding | Triage | Closing language / rewritten check | Blocks downstream spec? |
|---|---|---|---|---|
| A-1 | **WHERE the bound is read from is unspecified.** BRS-004 says "from configuration, not a hardcoded constant" but names no mechanism: env var? config file? CLI flag? Manager existing conventions not stated in the BRD. Two implementable readings differ in observable behavior (test setup differs; restart vs reload semantics differ). | **C — defect-in-verifying-check.** The behavior statement ("read the maximum from configuration") is implementable; the BRS-004 observer action ("run the test suite with the limit set to two different values") is unverifiable without the mechanism, because the test cannot set the value. | Rewrite the BRS-004 check after the owner picks ONE mechanism. Proposal to put to the owner (not decided here): a single env var, e.g. `MANAGER_BEHAVIORAL_SPEC_MAX_BYTES`, read at manager start. Rewritten check: "set the env var to 1000, run the probe (spec=1500 B) → rejection observed; set to 2000 → acceptance observed." If the owner instead wants a config file or flag, the same check form applies with that mechanism's setter. The behavioral spec cannot be written until the mechanism is named — this is the single blocking ambiguity. | **YES — blocking.** |
| A-2 | **WHAT the error message must contain is unspecified.** BRS-002 requires "same…message content"; BRS-005 requires the response "names the bound" — but no exact wording, no required substrings, no field layout. "Names the bound" has two readings: (a) contains the limit number, (b) contains a stable phrase. Byte-identical determinism (AH-3) is checkable without this, but REQ-401/405's checks cannot pin the expected error without it. | **B+C.** The behavior statement is slightly underspecified (B): restate BRS-002's shall as "the manager shall return a rejection error of the form `<field>=<observed-bytes> exceeds configured limit <limit>`" — proposed form, owner confirms. The BRS-005 check "message names the bound" is too weak (C): rewrite as "assert the response message contains the substrings `behavioral_spec` and `exceeds configured limit`." | Proposed message contract for the owner to confirm: error string must (i) contain the literal field name `behavioral_spec`, (ii) contain the observed byte count in decimal, (iii) contain the configured limit in decimal. Byte layout beyond that is implementation freedom, provided AH-3 holds. | Yes — spec can be drafted with the proposed contract marked owner-confirmable; not blocking if labeled as proposed. |
| A-3 | **Return convention of the validation path is implied, not stated.** The BRD's acceptance criteria say "returns a rejection / accepts" but never state the contract shape (Go `error` nil/non-nil) that an outsider must compare. | **C — defect-in-verifying-check.** The checks are rewritten here (§1) to name `Validate()` returns `nil` (accept) vs non-nil (verified at message.go:290–316 during authoring). | No. |
| A-4 | **"At most N bytes" boundary inclusivity is implicit.** BRS-000's outcome says "at most N bytes" (inclusive of N), and BRS-001's criterion confirms (max accepted, max+1 rejected). The BRD is internally consistent, but the spec should state it explicitly: the limit is a maximum, so spec length == limit is accepted. | **B — restate.** Restated explicitly in REQ-401's check (L accepted, L+1 rejected) and AH-5/AH-6 phrasing ("at or under the limit is accepted"). | No. |
| A-5 | **"Byte length as serialized" vs the Go struct field.** "As serialized (UTF-8 bytes)" — the schema field is a JSON string; the hash convention is byte-exact. Reading: `len(m.BehavioralSpec)` on the UTF-8 string = the serialized string's byte length; JSON escaping does not change the spec's byte count for measurement (the spec content, not its JSON envelope, is bounded). Alternative reading — measure the whole serialized JSON message — would change every number. The BRD scopes to "the `behavioral_spec` byte length," which selects the field reading. | **B — restate.** REQ-401 already states the closed reading: "byte length of the `behavioral_spec` string (UTF-8 bytes as serialized), not the byte length of the JSON message." Flag for owner confirmation alongside A-2 since it fixes the measured quantity. | No (closed reading is stated and consistent with the BRD's in-scope line). |
| A-6 | **Interaction with the existing empty-spec rejection.** `Validate()` already rejects an empty `behavioral_spec` (`required field behavioral_spec empty`, message.go:294–303). The BRD's edge sweep does not say whether the empty case is governed by the new bound or the pre-existing required-field rule. | **C — defect-in-verifying-check.** Rewrite the check: an empty spec is rejected under the pre-existing rule with the pre-existing message; the bound rule applies only to length > 0. Stated as boundary condition B-3/B-4 in §4 so the spec does not silently re-derive the empty case. | No. |
| A-7 | **BRS-003 "identical rejection outcome" on retry is ambiguous across attempts that see a changed config.** If the limit changes between attempts (owner moves it per A-1), "identical rejection" for a byte-identical over-limit package holds only if the limit is also unchanged. | **C — defect-in-verifying-check.** Rewrite: "byte-identical rejection output for byte-identical input under the same configured limit" — the determinism guarantee (AH-3) is a function of (input, limit). | No (check rewritten; spec inherits the (input, limit) determinism form). |
| A-8 | **Response channel semantics in BRS-005 ("response correlated on task_id").** The BRD does not name the response mechanism (reply_to field, topic, HTTP). REQ-405's check observes "the requester-visible response" — without the mechanism named, the test cannot point its assertion. | **C.** Rewrite once the owner confirms the response path; the check's content assertion (one rejection, cause stated, nothing published) is mechanism-independent and stands. Flagged in open items. | No — flagged; content assertions executable regardless. |

**Orphan check:** no REQ or BRS left without a mapping (see §5). No spec-side orphans exist yet (spec not written — this artifact is its input).

---

## 4. Boundary conditions the behavioral spec must cover

| # | Boundary | Value | Expected observable |
|---|---|---|---|
| B-1 | Exactly at the limit | `len(spec) == L` | Accepted: `Validate()` returns `nil` |
| B-2 | One byte over the limit | `len(spec) == L + 1` | Rejected: non-nil error containing `behavioral_spec` and the limit (per A-2 contract) |
| B-3 | Empty spec | `len(spec) == 0` (empty string) | Rejected under the PRE-EXISTING required-field rule: error `required field behavioral_spec empty` (not the bound error) — per A-6 |
| B-4 | Empty vs zero-length distinction | N/A — an empty string IS 0 bytes for a Go string; no separate "spec at 0 bytes" state exists. The spec must state this explicitly so no test invents a phantom state. | Same observable as B-3 |
| B-5 | Multibyte UTF-8 where byte length ≠ rune count | e.g. spec of L bytes composed of emoji/multibyte characters (rune count < byte count): construct spec with ceil(L/4) runes of a 4-byte character padded to hit exactly L bytes, and one padded to exactly L+1 bytes | The byte-count rule decides: the L-byte multibyte spec is ACCEPTED (`nil`), the (L+1)-byte is REJECTED. A rune-count-based implementation (which would accept the L+1-byte, ~L/4-rune spec) fails this case. Directly exercises AH-5. |
| B-6 | Limit boundary moves with config | probe spec = 1,500 bytes; L = 1,000 → rejected; L = 2,000 → accepted | Outcomes flip per REQ-404's check |
| B-7 | Retry after over-limit rejection, same task_id | same task_id, spec unchanged | Byte-identical rejection (REQ-403a check) |
| B-8 | Retry after over-limit rejection, spec corrected to exactly L | same task_id, spec = L bytes | Accepted: `nil` (REQ-403b check) |
| B-9 | Determinism | identical over-limit package, two invocations | Byte-identical error strings (REQ-402 check) |

---

## 5. Traceability

| REQ | Source BRS | Realized by (downstream) |
|---|---|---|
| REQ-401 | BRS-001 | behavioral spec section on validation comparison + test pair |
| REQ-402 | BRS-002 | behavioral spec section on error contract + determinism test |
| REQ-403 | BRS-003 | behavioral spec sections on revalidation + repair path tests |
| REQ-404 | BRS-004 | behavioral spec section on config source + boundary-move test |
| REQ-405 | BRS-005, BRS-002 | behavioral spec section on requester-visible rejection + e2e test |

Backward: BRS-001→REQ-401, BRS-002→REQ-402+REQ-405, BRS-003→REQ-403, BRS-004→REQ-404, BRS-005→REQ-405. BRS-000 is realized by all five (per BRD §6). **Orphans: none.** Every derived REQ maps to a BRS; every BRS has at least one derived REQ; no dangling references.

---

## 6. Open items (one batched list; blocking item called out)

- **A-1 (BLOCKING for the downstream behavioral spec):** the configuration mechanism for the limit (env var / config file / flag) is unspecified in the BRD. Proposed default: env var `MANAGER_BEHAVIORAL_SPEC_MAX_BYTES`, read at manager start. Owner must confirm or replace before the spec can be finalized — the test setup and the reload semantics both depend on it.
- **A-2 (confirmable):** the rejection error message contract (proposed: contains `behavioral_spec`, observed byte count, configured limit — see §3 A-2). Owner confirms wording; the checks in §1 pin the substrings that must appear.
- **A-3 (assumable, labeled):** proceeding on the assumption that the validation contract is Go `error` (nil = accept, non-nil = reject), verified at services/manager/message.go:290–316 during authoring. Correct if the manager intends a different response type for the bound.
- **A-4 (assumable, labeled):** proceeding on the assumption that "byte length as serialized" means the byte length of the `behavioral_spec` string field, not of the whole JSON message (see §3 A-5). Correct if the owner intends the envelope measure.
- **A-8 (flagged):** the requester response mechanism for BRS-005 is unnamed; REQ-405's content assertions are mechanism-independent, but the e2e test's transport hook needs the mechanism named at spec time.

- **Verification-gate note:** no verification-agent run was available in this spawn's scope; repo-state claims in this artifact (message.go:290–316 observed directly; BRS chain taken from the verified chain artifact per the work package) were checked by direct file inspection during authoring. Human review required before any action is taken on this artifact.
