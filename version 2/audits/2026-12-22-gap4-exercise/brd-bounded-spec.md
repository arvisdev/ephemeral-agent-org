# BRD — Bounded behavioral_spec on the work-package message

- **BRS set:** GAP4-BRS
- **Status:** DRAFT — awaiting owner confirmation at the gate
- **Date:** 2026-12-22
- **Business seed:** ADR-0015 OQ-S1 (accepted 2026-12-22, owner ruling).
- **Repo state this BRD was written against:** /home/arvisdev/Projects/AI/ephemeral-agent-org @ HEAD 1987ac4 (read-only pass; no commits).

## 1. Objective

BRS-000 (objective, trace: ADR-0015 OQ-S1)

- **Who:** The manager service (services/manager), acting on behalf of the owner.
- **What:** The `behavioral_spec` field on the work-package message (schemas/message-v1.json, required, free text, line ~19) is currently unbounded. A CoS drift/retry loop can produce a spec that exceeds useful size yet passes validation, and the executor's attention degrades as a result.
- **Why bounded:** A deterministic, manager-enforced max-bytes bound on `behavioral_spec` converts "bloated spec passes validation" from a possible runtime outcome into an impossible one. The manager validates packages deterministically ("the agent proposes, the code disposes"); the bound belongs in that validation, not in agent judgment.
- **Business outcome:** Every work-package message published to the agent.tasks topic carries a `behavioral_spec` of at most N bytes (N confirmed by owner at the gate), and any package that does not is rejected before publication with a deterministic error.

## 2. Functional requirements

BRS-001 (reject-over-limit, trace: BRS-000)

- **Who:** The manager's package-validation path (services/manager/message.go, wired via main.go/m1.go).
- **Shall:** The manager shall reject any work-package message whose `behavioral_spec` byte length exceeds the configured maximum.
- **Acceptance criterion:** With a spec of exactly (max+1) bytes, validation returns a rejection; with a spec of exactly max bytes, validation accepts. Observer action: run the manager validation test suite in services/manager (`go test` inside services/manager, its own module per ADR-0014 toolchain) with a case pair at max and max+1 bytes; the pair must split (reject/accept) — a suite that accepts both or rejects both fails.
- **In scope:** byte length of the `behavioral_spec` string as serialized (UTF-8 bytes, consistent with the byte-exact hashing convention documented in the approval_hash comment on message-v1.json).
- **Out of scope:** bounding any other field; changing the field type.

BRS-002 (deterministic error, trace: BRS-001)

- **Who:** The manager's rejection path.
- **Shall:** The manager shall return the same rejection outcome and message content for the same over-limit input on every invocation.
- **Acceptance criterion:** Calling validation twice with an identical over-limit package produces byte-identical error output both times. Observer action: run the same validation call twice in the test suite and assert equal error strings and equal outcomes; unequal output fails.
- **In scope:** the rejection message for the over-limit case.
- **Out of scope:** error formatting for unrelated validation failures.

BRS-003 (retry-integrity interaction, trace: BRS-000)

- **Who:** The manager, plus the CoS drift/retry loop caller.
- **Shall:** A work package previously rejected for an over-limit spec, retried with the same task_id and an unchanged (still over-limit) spec, shall be rejected again with the identical rejection outcome.
- **Acceptance criterion:** Replay of the identical over-limit package under the same task_id yields the identical rejection; only a package with a spec at or under the limit is accepted. Observer action: test-suite case that submits the over-limit package, resubmits it unchanged under the same task_id, and asserts both outcomes are rejections with equal error strings; an accepted resubmit fails.
- **In scope:** manager-side revalidation on each submission attempt.
- **Out of scope:** CoS-side prevention of oversized specs (explicitly excluded); workflow-level idempotency mechanics (existing task_id = workflow-ID rule in message-v1.json is unchanged).

BRS-004 (configurable limit, trace: BRS-000)

- **Who:** The owner / operator of the manager deployment.
- **Shall:** The manager shall read the maximum `behavioral_spec` byte size from configuration, not from a hardcoded constant in the validation code.
- **Acceptance criterion:** Changing the configured value changes the accept/reject boundary with no code change. Observer action: run the test suite with the limit set to two different values (e.g., 1000 and 2000 bytes) and assert the same probe package is rejected under the smaller and accepted under the larger; a boundary that does not move fails.
- **In scope:** one configuration knob for the behavioral_spec limit only.
- **Out of scope:** general per-field size configuration for other fields.

BRS-005 (honest rejection surfaced to owner, trace: BRS-000, BRS-002)

- **Who:** The manager's response path back to the requester (message-v1.json `requester` field; response correlated on task_id).
- **Shall:** The manager shall surface a rejection caused by the over-limit bound to the requester as a rejection with its stated cause, with no partial or misleading success state.
- **Acceptance criterion:** The requester-observable outcome for an over-limit package is exactly one rejection carrying the bound-exceeded cause; no acceptance, no silent drop. Observer action: end-to-end test in the manager suite asserting the response for an over-limit package is a rejection whose message names the bound; a response that reads as success or omits the cause fails.
- **In scope:** the requester-visible rejection message.
- **Out of scope:** auto-truncation, auto-repair, or any silent transformation of the spec.

## 3. Constraints and edge-class sweep (each class: found / not-found verdict)

| Class | Verdict | Requirement / disposition |
|---|---|---|
| Idempotency / retry | **FOUND** | BRS-003. Rejected package retried with the same task_id and unchanged spec: the manager must revalidate and reject identically. task_id remains the idempotency key for workflow creation (schema unchanged); the bound applies per validation attempt, so a retry with a corrected (within-bound) spec is accepted — that is the intended repair path. |
| Numeric precision | **NOT FOUND** (expected) | No floating-point or fractional quantities are involved: the bound is a count of bytes (integer), compared as `len > limit`. No precision rule to state. |
| Exception / error behavior | **FOUND** | BRS-002 and BRS-005. Over-limit input produces a deterministic rejection naming the bound; no partial state — the package is not published to agent.tasks, no workflow is created, and the requester receives exactly one rejection. |
| Secrets / PII | **FOUND** | BRS-004. The limit value lives in configuration, not in source. The bound itself is not a secret, but the pattern (behavior tuning via config) keeps the validation code stable across deployments. No new secret material is introduced; `behavioral_spec` content handling is unchanged by this change. |

## 4. Open items (owner to confirm at the gate)

- **Recommended default bound: 8,192 bytes (8 KiB).** Rationale: one line of rounding to a power of two above the largest observed legitimate work-package spec, configurable per BRS-004 so the owner can move it without code change — the default is a proposal, the owner's gate confirmation is authoritative.

## 5. Out of scope

- No schema change to the `behavioral_spec` field type — it remains a required free-text string in message-v1.json (additive-only evolution preserved; this change adds validation behavior, not a schema rule).
- No CoS-side enforcement — the CoS is not required to pre-check spec size; the manager is the sole enforcement point.
- No size bound on any other message field (`task_id`, `agent_ref`, `repo_target`, `requester`, `ttl_s`, `priority`).
- No auto-truncation or content rewriting of over-limit specs.

## 6. Traceability matrix

| BRS-ID | Business outcome (BRS-000) | Seed |
|---|---|---|
| BRS-001 | Bound enforced at validation | ADR-0015 OQ-S1 |
| BRS-002 | Deterministic rejection | ADR-0015 OQ-S1 |
| BRS-003 | Drift/retry loop cannot publish oversized spec | ADR-0015 OQ-S1 |
| BRS-004 | Bound is deployment-tunable | ADR-0015 OQ-S1 |
| BRS-005 | Rejection honestly surfaced to owner | ADR-0015 OQ-S1 |

All links resolve both directions: BRS-000 is implemented solely by BRS-001..005; each BRS-NNN traces to BRS-000 and to the owner's ADR-0015 OQ-S1 ruling.

## 7. Verification note

Drafted by ephemeral BRS worker (requirement-structuring writer archetype) against repo HEAD 1987ac4; human review required before any action is taken on this artifact. Verification-gate note: no verification-agent run was available in this spawn's scope; the artifact's claims about repo state (schema field at schemas/message-v1.json line ~19; manager validation in services/manager/message.go + message_test.go; manager is its own Go module) were checked by direct file inspection during authoring.
