# ADR-0015 — Requirements Doctrine Standard: the behavioral-spec grammar as the built-in scaffold shape

**Status:** ACCEPTED (owner, 2026-12-22 — all decisions and open questions
ruled; see the acceptance record at the end of this document)
**Date:** 2026-12-22
**Origin:** The agent-roster's 14-agent doctrine integration (commit
9e5632f, ephemeral-org roster) merged the AI-coding-core doctrine into
the roster's agent definitions — including the behavioral-specification
worker's exact-expected-values, invariant-and-seed-annotator, and
red-baseline methods. That upgrade exposed Gap 3: the **doctrine
delivery path**. The hermes-ephemeral executor hydrates roster
definitions at runtime, so its workers inherit the doctrine
automatically. The **claude-coder executor never reads the roster** —
it is brief-only and receives only TASK_PROMPT + BEHAVIORAL_SPEC
(ADR-0008, ADR-0014 §1). The behavioral_spec the CoS writes is
therefore the ONLY doctrine delivery path to coder workers. Today the
platform's built-in spec shape (spec-template.md) carries the shall-
statement / acceptance-criteria skeleton but none of the doctrine, and
the template's `requirements_standard` field has no organization
document shipped to point at — the commented example line
`standards/requirements-convention.md` is real-looking but empty.

---

## 1. Context

The project scaffold (ADR-0007 D-scaffold) carries
`requirements/behavioral/spec-template.md` as the built-in spec shape,
`requirements/traceability.md` as the machine-enforced audit chain,
and — since the template work — an OPTIONAL `requirements_standard`
field in `project.yaml` pointing at a repo-relative path under
`standards/`. `validate-scaffold.py` enforces the manifest fields; the
platform deliberately never judges requirements quality (garbage in,
garbage out is designed behavior).

`schemas/message-v1.json` declares `behavioral_spec` as a REQUIRED
free-text field on the work-package message. The CoS fills that field
for every coder task; the coder receives it and nothing else of the
organization's requirements doctrine. If the CoS writes a thin,
opinion-worded spec, the coder receives a thin, opinion-worded spec —
there is no downstream layer that fixes it.

Meanwhile the roster doctrine integration (commit 9e5632f in
agent-roster) gave the specification worker exactly the craft the coder
needs arriving in `behavioral_spec`: exact expected values in every
scenario, always-holds invariants with boundary seeds (valid /
empty-zero / duplicate-retry / invalid), and a red-baseline rule. None
of that reaches a claude-coder worker unless the CoS puts it in the
spec.

## 2. Decision

| ID | Decision | Rationale |
| :-- | :-- | :-- |
| **D-spec-grammar** | The built-in spec template (`project-template/requirements/behavioral/spec-template.md`) is UPGRADED with the coding-domain shape: an interface/entry-point section (single coarse-grained entry point, inputs/outputs/error states — the deep-interface boundary), behavioral scenarios (Given/When/Then with exact expected values), an always-holds invariants section, and a boundary seed set (valid / empty-zero / duplicate-retry / invalid). The legal/business/research domain shapes keep their existing sections; the coding sections are marked as coding-shape additions. | The scaffold's built-in shape should encode the doctrine the roster already carries, so a project that declares no custom standard still gets the grammar. |
| **D-spec-convention** | A new `project-template/standards/requirements-convention.md` ships as the estate default: the BRD→BSD flow, the edge-class sweep (idempotency/retry, numeric precision, exceptions, secrets/PII), the exact-observable acceptance rule, the always-holds rule statement requirement, and the traceability chain. This is the document `requirements_standard: standards/requirements-convention.md` (the template's commented example line) points at. | The `requirements_standard` field is designed to point at an organization-supplied convention document; shipping one as the template default makes the field real instead of commented, and gives every cloned project the doctrine in readable, inheritable form. |
| **D-spec-doclevel** | The grammar is DOC-LEVEL. No schema change, no Go code change, no new machine validation beyond the existing traceability chain. `schemas/message-v1.json` `behavioral_spec` stays a free-text field; the scaffold validator's checks are unchanged. | Additive-only policy on the schema package. The platform deliberately does not judge requirements quality; the machine-enforced contract is and stays the traceability chain. |

## 3. Additive-only consequence

No file under `services/`, `schemas/`, or the Go estate changes. The
`behavioral_spec` field's contract (required, free-text, additive-only)
is untouched. A CoS that ignores the convention produces the same
message shape it always did — the difference is only the quality of
what it puts in the field, which is the organization's responsibility
by design.

## 4. Consequences per executor class

- **hermes-ephemeral executor** — unchanged in mechanism (it hydrates
  roster definitions and inherits the doctrine at runtime), but its
  spec-producing workers now also have the upgraded template and the
  convention document as attached reference material, so roster
  doctrine and scaffold shape agree instead of merely coexisting.
- **claude-coder executor** — the primary beneficiary. It still reads
  only TASK_PROMPT + BEHAVIORAL_SPEC, but the behavioral_spec it
  receives is now authored against a grammar that carries exact
  expected values, invariants, and boundary seeds — the doctrine
  arrives in the one field it reads.
- **CoS (chief-of-staff)** — its spec-authoring pass gains an explicit
  convention to follow when consuming uploaded requirements and
  producing specs, via `requirements_standard` (declared or defaulted
  to the shipped convention). The CoS reads the file; nothing parses
  it.
- **Manager / validators** — no new checks. The traceability chain
  remains the one machine-enforced contract.

## 5. Alternatives considered

- **Do nothing (status quo).** Rejected: the coder's only doctrine
  input is the spec the CoS writes; leaving the built-in shape as a
  bare skeleton means garbage in, garbage out applies to exactly the
  executor class that cannot fall back on the roster. The gap is
  structural, not stylistic.
- **Schema-level enforcement of spec fields** (structured fields in
  message-v1 for scenarios, invariants, seeds; manager-side
  validation of their presence). Rejected as premature machine
  enforcement of what the platform deliberately does not judge: the
  platform's position is that requirements quality is the
  organization's responsibility, the schema is additive-only, and the
  one machine-enforced contract is the traceability chain. A schema
  that validates spec structure would re-litigate that settled
  position and would enforce presence, not quality — a checked box,
  not a better spec.

## 6. Consequences

- Every project cloned from the template inherits the upgraded
  spec-template and the convention document; projects that declare
  their own `requirements_standard` override it as designed.
- Existing projects are unaffected until they pull the template
  changes; nothing validates spec content against the new sections.
- Docs-only footprint: the changes are reviewable as text and carry no
  runtime risk.

## 7. Open questions for owner review

- **OQ-S1:** Bounded behavioral_spec size. The spec field is
  unbounded, and a large spec is still free text in every work-package
  message. Recommendation: a deterministic max-bytes bound on
  behavioral_spec, enforced manager-side, gated SEPARATELY from this
  ADR's doc-level decision (it is a schema-adjacent manager check and
  deserves its own ruling). Until ruled, the watch item stands: an
  unbounded spec field is an unbounded message field.
- **OQ-S2:** Should the CoS-side spec-authoring skill/workflow in
  agent-roster reference the convention document explicitly (roster
  side, separate commit), so roster doctrine and the shipped convention
  cross-link? Recommendation: yes, as a follow-up roster change, not a
  platform change.

## 8. Acceptance record

Ruled by the owner on 2026-12-22 ("take your leans"):

| Item | Ruling |
| :-- | :-- |
| D-spec-grammar | ACCEPTED |
| D-spec-convention | ACCEPTED |
| D-spec-doclevel | ACCEPTED |
| OQ-S1 | Recommendation accepted; the max-bytes bound is DEFERRED to its own separately-gated manager change. **IMPLEMENTED 2026-12-22** as the Gap 4 doctrine exercise (verification-gate PASS): commit `2a2210c` — bound enforced manager-side via `EA_SPEC_MAX_BYTES`, default 8192 bytes **confirmed by the owner**; failing cases persisted as the mutation record in `services/manager/message_test.go`. |
| OQ-S2 | Recommendation accepted as a DEFERRED follow-up roster change (the upgraded behavioral-specification-specialist definition already carries most of the coverage). |
