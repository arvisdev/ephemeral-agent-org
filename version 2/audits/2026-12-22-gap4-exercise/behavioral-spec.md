# Behavioral spec: GAP4-BSPEC-001 — Bounded behavioral_spec on the work-package message

**Status:** DRAFT
**Traces to:** GAP4-BRS (BRS-000..005) via GAP4-REQ (REQ-401..405); seed ADR-0015 OQ-S1
**Domain shape:** coding

## Behavior

1. The system shall reject any work-package message whose `behavioral_spec` UTF-8 byte length is strictly greater than the limit read from environment variable `EA_SPEC_MAX_BYTES` (default 8192), by returning a non-nil error from `TaskMessage.Validate()` and not publishing the message to `agent.tasks`. (BRS-001 / REQ-401)
2. The system shall return the same error string for the same over-limit input and the same configured limit on every invocation. (BRS-002 / REQ-402)
3. The system shall revalidate the `behavioral_spec` on every submission attempt: an unchanged over-limit retry under the same `task_id` is rejected with the identical error string; a retry under the same `task_id` with a spec at or under the limit is accepted. (BRS-003 / REQ-403)
4. The system shall read the maximum byte size from `EA_SPEC_MAX_BYTES` on every validation attempt, so changing that variable moves the accept/reject boundary with no code change. (BRS-004 / REQ-404; CoS ruling 2026-12-22 resolves the A-1 mechanism)
5. The system shall surface exactly one requester-visible rejection carrying the bound-exceeded cause for an over-limit package, with no acceptance, no silent drop, and no partial publication state. (BRS-005 / REQ-405)

## Interface / entry point

- **Entry point:** `func (m TaskMessage) Validate() error` — `services/manager/message.go:290` (manager is its own Go module: run tests with `go test ./...` inside `services/manager/`).
- **Inputs:** receiver `m TaskMessage` with `BehavioralSpec string` (UTF-8 string field; the measured quantity is `len(m.BehavioralSpec)` bytes as serialized, not the byte length of the JSON envelope — Stage 2 A-5 closed reading). Configuration input: `EA_SPEC_MAX_BYTES` (decimal integer, bytes; unset → 8192). No other field is bounded.
- **Outputs:** `error` — `nil` = accepted; non-nil = rejected. (Contract convention stated: Stage 2 A-3.)
- **Error states:**
  - Over-limit bound rejection (new): non-nil error containing the literal substring `behavioral_spec`, the actual byte count in decimal, and the configured limit in decimal. Pinned form: `behavioral_spec=<actual-bytes> exceeds configured limit <limit>` (e.g. `behavioral_spec=8193 exceeds configured limit 8192`). Byte layout beyond the three required elements is implementation freedom provided INV-4 determinism holds. (Stage 2 A-2 contract, proposed and marked owner-confirmable.)
  - Empty-spec rejection (pre-existing, unchanged): error exactly `required field behavioral_spec empty` — the bound rule does not apply at length 0. (Stage 2 A-6.)
  - All pre-existing rejection states are unchanged (UUID, required fields, ttl_s, priority, toolchain gate) and precede or coexist with the bound check without altering their outcomes. (INV-7.)

## Behavioral scenarios

| # | Traces to | Given | When | Then (exact expected) | Seeds |
| :-- | :-- | :-- | :-- | :-- | :-- |
| 1 | REQ-401, BRS-001 | A `TaskMessage` with `BehavioralSpec` of exactly `L` bytes (L = current `EA_SPEC_MAX_BYTES`), all other fields valid | `Validate()` is called | Return value is `nil` (accepted) | S-1 (valid) |
| 2 | REQ-401, BRS-001, BRS-2 | A `TaskMessage` with `BehavioralSpec` of exactly `L+1` bytes ('a' × 8193 with default limit), all other fields valid | `Validate()` is called | Return value is non-nil and its `Error()` string contains the substrings `behavioral_spec`, `8193`, and `8192` (actual bytes and limit in decimal) | S-4 (invalid) |
| 3 | REQ-402, BRS-002, B-9 | The identical over-limit message from scenario 2, same process, same configured limit | `Validate()` is called twice in succession | Both calls return non-nil and the two `Error()` strings compare byte-identical under `==`; neither string contains a timestamp, address, or iteration-order artifact | S-4 (invalid) + S-3 (duplicate/retry) |
| 4 | REQ-403, BRS-003, B-7 | An over-limit message rejected under `task_id` T (unchanged spec, unchanged limit) | `Validate()` is called again on the byte-identical resubmission | Return value is non-nil and `Error()` equals byte-for-byte the string from the first rejection of this same input and limit | S-3 (duplicate/retry) |
| 5 | REQ-403, BRS-003, B-8 | A package rejected for an over-limit spec under `task_id` T | The resubmission under T has `BehavioralSpec` of exactly `L` bytes | Return value is `nil` (accepted) — the prior rejection does not poison the task_id | S-3 (duplicate/retry) + S-1 (valid) |
| 6 | REQ-404, BRS-004, B-6 | A fixed probe message with `BehavioralSpec` of exactly 1500 bytes | `Validate()` runs with `EA_SPEC_MAX_BYTES=1000`, then with `EA_SPEC_MAX_BYTES=2000` | First run returns non-nil; second run returns `nil` — the boundary moves with the env var and no code change | S-1 + S-4 |
| 7 | REQ-401, B-1 (limit default) | A valid `TaskMessage` with `BehavioralSpec` of exactly 8192 bytes and `EA_SPEC_MAX_BYTES` unset | `Validate()` is called | Return value is `nil` — default limit 8192 applies when the env var is absent | S-1 (valid) |
| 8 | REQ-404, BRS-004 | A valid `TaskMessage` with `BehavioralSpec` of exactly 8192 bytes and `EA_SPEC_MAX_BYTES=4096` | `Validate()` is called | Return value is non-nil and `Error()` contains `8192` and `4096` — the override is honored over the default | S-4 (invalid) |
| 9 | REQ-405, BRS-005, BRS-002 | An over-limit message submitted to the manager's package-validation path | The full manager handling runs | Exactly one requester-visible rejection is produced whose message contains `behavioral_spec` and a bound-exceeded cause; the `agent.tasks` topic received zero messages for the submission and no task/workflow record was created; there is no acceptance response and no second response | S-4 (invalid) |
| 10 | REQ-401 (boundary exclusivity), B-2 | A `TaskMessage` with `BehavioralSpec` of exactly 8193 bytes with `EA_SPEC_MAX_BYTES=8193` | `Validate()` is called | Return value is `nil` — the limit is inclusive (spec length == limit accepts) | S-1 (valid) |
| 11 | REQ-401, B-3 | A `TaskMessage` with `BehavioralSpec` of exactly `""` (0 bytes), all other fields valid | `Validate()` is called | Return value is non-nil and `Error()` equals exactly `required field behavioral_spec empty` — the pre-existing message, not the bound error (the bound error form would contain `exceeds`, this must not) | S-2 (empty/zero) |
| 12 | REQ-401, B-4 | Same input as scenario 11 | `Validate()` is called | Observable identical to scenario 11: for a Go string, empty IS 0 bytes; there is no separate 0-length state with a different outcome — no test may assert a phantom state | S-2 (empty/zero) |
| 13 | REQ-401, B-5 (rune-count trap) | `TaskMessage` A with `BehavioralSpec` of exactly `L` bytes composed of multibyte UTF-8 (e.g. 2048× U+1F600 padded to exactly 8192 bytes); `TaskMessage` B padded to exactly 8193 bytes (rune count ≈ 2050, well under 8192) | `Validate()` on A, then on B | A returns `nil`; B returns non-nil with `Error()` containing `8193` — a rune-count-based implementation that accepts B fails this scenario | S-1 + S-4 (multibyte invalid) |
| 14 | REQ-401 (additivity), INV-7 | A valid `TaskMessage` violating no pre-existing rule | `Validate()` is called | Return value is `nil` and the outcomes of the pre-existing rules are unchanged: e.g. `BehavioralSpec: ""` still yields exactly `required field behavioral_spec empty`; `TaskID: "not-a-uuid"` still yields `task_id not a UUID: "not-a-uuid"` | S-1 + S-2 + S-4 |

## Always-holds invariants

| # | Invariant | Boundary seeds exercised |
| :-- | :-- | :-- |
| INV-1 | A rejected package is never published to `agent.tasks` and never creates a workflow — for any rejection reason, including the over-limit bound, on any attempt. | valid, empty/zero, invalid |
| INV-2 | A retry with a within-bound spec under the same `task_id` is accepted — revalidation is per attempt; a prior rejection never poisons the task_id (task_id remains the workflow-idempotency key, unchanged). | duplicate/retry, valid |
| INV-3 | Identical over-limit input under the same configured limit yields byte-identical rejection output — the rejection error string is a pure function of (input bytes, limit); no timestamps, addresses, or iteration-order artifacts in the error. (Stage 2 AH-3; determinism scope narrowed per A-7 to the (input, limit) pair.) | invalid, duplicate/retry |
| INV-4 | No partial or misleading success state — an over-limit package yields exactly one rejection response to the requester; no acceptance, no silent drop, no truncation, no auto-repair, no content rewriting. | invalid, duplicate/retry |
| INV-5 | The bound is measured in UTF-8 bytes of the `behavioral_spec` string as serialized — never in runes, characters, words, or schema-layer size units; the byte length of the JSON envelope is not the measured quantity. | valid (multibyte at exact limit), invalid (multibyte at limit+1) |
| INV-6 | The limit is read from `EA_SPEC_MAX_BYTES` (default 8192 when unset) on every validation attempt — the boundary follows the currently configured value; no hardcoded constant participates in the decision. | valid, invalid |
| INV-7 | Validation of all pre-existing rules is unchanged — every rule in `Validate()` before this change (UUID, required fields, ttl_s, priority, toolchain gate) applies with the same outcomes; the bound is additive behavior, not a replacement. | valid, empty/zero, invalid |
| INV-8 | The bound applies only to length > 0 — an empty spec is rejected under the pre-existing required-field rule with the pre-existing message, never by the bound rule. | empty/zero |

## Boundary seed set

- **Valid:** a `TaskMessage` with `BehavioralSpec` of exactly 8192 bytes (all 'a'), `TaskID` a valid UUID, all other required fields non-empty — `Validate()` returns `nil`.
- **Empty/zero:** `BehavioralSpec: ""` — `Validate()` returns error exactly `required field behavioral_spec empty` (pre-existing path, INV-8).
- **Duplicate/retry:** the same over-limit `TaskMessage` (same `task_id`, byte-identical spec) resubmitted → byte-identical rejection (scenario 4); same `task_id` resubmitted with an exactly-8192-byte spec → accepted (scenario 5).
- **Invalid:** `BehavioralSpec` of exactly 8193 bytes ('a' × 8193, default limit) → rejection naming `8193` and `8192`; multibyte over-limit: 8193 bytes via multibyte UTF-8 padding (rune count < 8192) → rejected (scenario 13).
- Additional Stage-2 boundaries covered above: B-3/B-4 empty vs zero (scenarios 11–12), B-6 config-move probe (scenario 6), B-7/B-8 retry pair (scenarios 4–5), B-9 determinism (scenario 3), B-5 rune-count trap (scenario 13).

## Acceptance criteria (verifiable)

| # | Criterion | Verification evidence |
| :-- | :-- | :-- |
| 1 | The max/max+1 pair splits: `Validate()` returns `nil` at exactly L bytes and a non-nil error containing `behavioral_spec`, the actual byte count, and the limit at L+1 bytes (scenarios 1–2). Red baseline: with no bound check present, the L+1 case returns `nil` and the test fails — each scenario's test can fail before implementation. | New tests in `services/manager/message_test.go` (currently 12 tests); run `go test ./...` inside `services/manager/`. |
| 2 | Determinism: two in-process invocations on identical over-limit input return `Error()` strings that compare equal under `==` (scenario 3). Red baseline: without the check, no error exists to compare, so the equality assertion fails. | `TestBehavioralSpecRejectionDeterministic` in `services/manager/message_test.go`. |
| 3 | Retry pair: unchanged over-limit retry under same `task_id` → identical rejection string; corrected (L-byte) retry under same `task_id` → `nil` (scenarios 4–5). Red baseline: the corrected-retry case fails under a poisoned-task_id or one-shot implementation. | `TestBehavioralSpecRetryRevalidation` in `services/manager/message_test.go`. |
| 4 | Boundary moves with config: probe spec of 1500 bytes rejected under `EA_SPEC_MAX_BYTES=1000`, accepted under `EA_SPEC_MAX_BYTES=2000`; unset default is 8192 (scenarios 6–7). Red baseline: a hardcoded constant yields the same outcome under both env values and the test fails. | `TestBehavioralSpecLimitFromEnv` (test sets `EA_SPEC_MAX_BYTES` via `t.Setenv`) in `services/manager/message_test.go`. |
| 5 | Error contract: the rejection string contains the literal field name, the observed byte count in decimal, and the configured limit in decimal (scenario 2, 8). Red baseline: no bound error exists before implementation. | Substring assertions in the scenario-2/8 tests in `services/manager/message_test.go`. |
| 6 | Empty boundary uses the pre-existing rejection exactly `required field behavioral_spec empty`, not the bound error (scenarios 11–12). Red baseline: pre-existing test coverage already exercises this path; any implementation that routes empty specs to the bound error makes the exact-string assertion fail. | Existing empty-spec test in `services/manager/message_test.go` plus new explicit assertion in the bound test set. |
| 7 | Rune-count trap: an 8192-byte multibyte spec is accepted and an 8193-byte multibyte spec (rune count far below 8192) is rejected (scenario 13). Red baseline: a rune-count implementation accepts the 8193-byte case and the test fails. | `TestBehavioralSpecByteNotRuneCount` in `services/manager/message_test.go`. |
| 8 | Requester honesty: over-limit submission yields exactly one rejection response naming the bound cause, zero messages on `agent.tasks`, no task record (scenario 9). Red baseline: before implementation the package is accepted and published, so the zero-publication assertion fails. | `TestBehavioralSpecRequesterHonestyOverLimit` + positive twin `TestBehavioralSpecRequesterHonestyWithinLimit` in `services/manager/message_test.go`: httptest against the real `handleTask` with a local file-path catalog clone; `server.publishFn` seam (main.go, nil = real AMQP publish, unchanged behavior) substitutes a counting fake. Over-limit → single 500 response naming `behavioral_spec`/`exceeds configured limit`/`8192`, zero publish calls, zero pending entries (memory + disk). Within-limit → 202 with `task_id`, exactly one publish, one pending entry. Red capability confirmed by execution on a mutated scratch copy (bound check neutralized): the over-limit case returns 202 and the test fails at the non-2xx assertion. |

## Out of scope

- No schema change to the `behavioral_spec` field type — it remains a required free-text string in `schemas/message-v1.json`; the change adds validation behavior, not a schema rule.
- No CoS-side enforcement — the manager is the sole enforcement point.
- No size bound on any other message field (`task_id`, `agent_ref`, `repo_target`, `requester`, `ttl_s`, `priority`).
- No auto-truncation or content rewriting of over-limit specs.
- Workflow-level idempotency mechanics — the existing task_id = workflow-ID rule in message-v1.json is unchanged.
- Error formatting for unrelated (non-bound) validation failures.

## Open items (for the principal)

- **A-2 confirmable:** the exact rejection string layout `behavioral_spec=<actual-bytes> exceeds configured limit <limit>` is the proposed contract; the spec pins only the three required elements (field name, actual bytes, limit), leaving layout freedom under INV-3. Owner confirms wording at the gate.
- **A-8 flagged:** the requester response transport (Stage 2 open item) remains unnamed; criterion 8's content assertions are mechanism-independent and executable, but the e2e test's transport hook needs the mechanism named by the response-path owner.
- **Verification-gate note:** no verification-agent run was available in this spawn's scope. Repo-state claims (`Validate()` at services/manager/message.go:290–316 returning nil/non-nil; existing empty-spec message `required field behavioral_spec empty` at message.go:301; 12 tests in message_test.go) were checked by direct file inspection during authoring. Human review required before any action is taken on this artifact.
