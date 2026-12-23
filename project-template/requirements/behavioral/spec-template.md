# Behavioral spec: <spec-id> — <feature/case/study name>

**Status:** DRAFT | APPROVED
**Traces to:** <business requirement id in requirements/traceability.md>
**Domain shape:** <coding | legal | business | research>

## Behavior

<!-- Coding: "The system shall …" statements. Legal: obligations and
     filings. Business: required content of the analysis. Research:
     hypothesis and method. One behavior per statement — a statement
     joined by "and" is two behaviors. Every statement names its own
     observable state change, happy path and exception path alike. -->

1. The system shall <observable behavior>.

## Interface / entry point (coding shape only)

<!-- The deep-interface boundary: ONE coarse-grained entry point that
     hides all internal sequencing from callers. This section is what
     makes the scenarios below testable directly at a boundary instead
     of by reading internals. Not used by legal/business/research specs. -->

- **Entry point:** <single coarse-grained function/method signature,
  e.g. CheckoutCart(ctx, cartID, idempotencyKey) (Invoice, error)>
- **Inputs:** <types and valid ranges>
- **Outputs:** <return types>
- **Error states:** <each error the entry point can return, with the
  input condition that triggers it — unambiguous, so an implementer
  makes zero assumptions>

## Behavioral scenarios (coding shape only)

<!-- Given/When/Then, one behavior per scenario, with EXACT expected
     values: "TotalCents equals 3500 and err is nil", never "returns
     the correct total". A criterion that can only be judged by
     opinion fails. Each scenario's Then is self-contained — its pass
     condition depends on no other scenario and no implementation
     wording. A generated test for each scenario must be able to fail
     before any implementation exists; a scenario that cannot fail
     first is not a specification. Each scenario names the boundary
     seed(s) it exercises (see boundary seed set below). -->

| # | Traces to | Given | When | Then (exact expected) | Seeds |
| :-- | :-- | :-- | :-- | :-- | :-- |
| 1 | <requirement id> | <initial state + concrete inputs> | <action invoked> | <exact output/state/error> | <seed ids> |

## Always-holds invariants (coding shape only)

<!-- Any rule a scenario encodes that must hold for EVERY input is
     written here as an invariant line — a rule that "always applies"
     but is not written as an invariant fails. Invariants are checked
     by independent structural assertions, never by calling shared
     implementation helpers. Each invariant lists the boundary seeds
     that exercise it. -->

| # | Invariant | Boundary seeds exercised |
| :-- | :-- | :-- |
| INV-1 | <rule that holds for every input, e.g. total is always the sum of line items minus discount> | valid, empty/zero |
| INV-2 | <e.g. a call returning an error leaves all state unchanged> | invalid, duplicate/retry |

## Boundary seed set (coding shape only)

<!-- The minimum seed set every coding spec defines: valid input,
     empty/zero input, duplicate/retry, invalid input. A spec missing
     one of the four classes is incomplete. Seeds are concrete values,
     not descriptions of values. -->

- **Valid:** <concrete valid input>
- **Empty/zero:** <concrete empty or zero-valued input>
- **Duplicate/retry:** <concrete repeated-request input, e.g. the same idempotency key submitted twice>
- **Invalid:** <concrete out-of-range or malformed input>

## Acceptance criteria (verifiable)

<!-- Each criterion is checkable without judgment calls — the
     exact-observable rule: the response, the state, the data, with
     the exact expected value or state to compare. Name the evidence
     that proves it. -->

| # | Criterion | Verification evidence |
| :-- | :-- | :-- |
| 1 | <criterion stating the exact expected value> | <where the proof lands, e.g. verification/tests/> |

## Out of scope

<what this spec deliberately does not cover>

<!-- ------------------------------------------------------------------
     LEGAL / BUSINESS / RESEARCH DOMAIN SHAPES

     The interface/entry-point, behavioral-scenarios, always-holds
     and boundary-seed sections above are CODING-shape additions.
     Legal, business and research specs keep their existing shape:
     they use the Behavior, Acceptance criteria and Out of scope
     sections only, with domain-appropriate content in Behavior
     (obligations and filings / required content of the analysis /
     hypothesis and method) and domain-appropriate evidence in the
     criteria table. The traceability chain applies identically to
     all four shapes.
------------------------------------------------------------------- -->
