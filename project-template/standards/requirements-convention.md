# requirements-convention.md — requirements and behavioral-spec convention

This is the organization-supplied requirements convention. The CoS and
the spec-producing agents read it and follow it when consuming uploaded
requirements and when writing behavioral specs. The platform does not
judge requirements quality — this document is the quality bar, and the
organization owns it.

## 1. The shape: BRD flows into BSD

Requirements are written in two documents, in order:

**BRD (business requirements document)** — what is needed and why.
Written by the business side or the CoS from uploaded requirements.

- **Business objective:** 1–3 sentences: the problem being solved and
  the expected outcome.
- **Functional requirements with IDs:** each requirement gets a stable
  id (BR-1, BR-2, …) and one clear capability statement per id. One
  requirement joined by "and" is two requirements.
- **Constraints and edge classes:** the rules that are not the happy
  path — precision/data rules, failure/retry expectations, security
  and compliance rules.
- **Out of scope:** what this change must not include.

**BSD (behavioral specification document)** — the exact testable
behavior. Written from the BRD using
`requirements/behavioral/spec-template.md`. For coding work the spec
carries, per the template:

- **Interface / entry point:** one coarse-grained entry point with
  typed inputs, outputs, and an unambiguous list of error states —
  the boundary every scenario tests at, so no implementer guesses.
- **Behavioral scenarios:** Given/When/Then with exact expected
  values. Every scenario's Then states the exact output, state, or
  error to compare — a scenario that can only be judged by opinion
  fails. Each scenario's pass condition is self-contained.
- **Always-holds invariants:** any rule that must hold for every
  input is written as an invariant line, with the boundary seeds that
  exercise it.
- **Boundary seed set:** valid, empty/zero, duplicate/retry, invalid
  — all four classes present with concrete values.

Non-coding shapes (legal, business, research) keep the template's
Behavior, Acceptance criteria, and Out of scope sections with
domain-appropriate content.

## 2. The edge-class sweep

Every behavioral spec is swept for the four edge classes before it
lands. A requirement that touches one of these classes without a
scenario or invariant covering it is not finished:

- **Idempotency / retry:** a repeated submission of the same request
  returns the original result and creates no duplicate. Any write
  operation is assumed retryable until stated otherwise.
- **Numeric precision:** money is integer minor units (cents), not
  floating point. Any quantity with rounding semantics states the rule
  explicitly.
- **Exceptions:** every error state of the entry point has the input
  condition that triggers it, and a scenario asserting the error and
  that no state changed.
- **Secrets / PII:** no secrets or personal data in logs, error
  messages, or persisted artifacts. Stated as a constraint in the BRD
  and as an acceptance criterion wherever it applies.

## 3. The exact-observable acceptance rule

Every acceptance criterion states the exact expected value or state to
compare, observable by an outsider: the response, the state, the data.
"Returns the correct total" fails; "TotalCents equals 3500 and err is
nil" passes. Each criterion is independently verifiable and names the
evidence that proves it. A criterion that needs insider knowledge to
check is rewritten until an outsider can check it.

## 4. The always-holds rule statement requirement

Any rule a scenario encodes that must hold for every input — not just
the seeded examples — is written as an invariant line in the spec's
always-holds section. A rule that "always applies" but is only
embedded inside a scenario fails the sweep. Invariants are asserted by
independent checks, never by calling shared implementation helpers.

## 5. The traceability chain

The machine-enforced contract is the traceability table
(`requirements/traceability.md`):

> business requirement → behavioral spec → work package → verification
> evidence → deliverable

Every business requirement traces forward to a behavioral spec, to the
work packages that implement it, to the verification evidence that
proves it. Rows are appended, never deleted. A requirement with an
empty downstream cell is unfinished work, not an error. Orphan
scenarios (no requirement) and dead requirements (no behavior) fail
the sweep.

## 6. What the platform checks vs. what this document asks

The platform's one machine-enforced contract is the traceability chain.
Everything else in this document — exact values, invariants, seed
classes, edge sweep — is the organization's discipline, applied by the
agents that read this file. Nothing here is platform-enforced.
