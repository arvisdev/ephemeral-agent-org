# ADR-0016 — Operations-to-Requirements Feedback Loop: the finding-to-BRD path from production back into the requirements layer

**Status:** ACCEPTED (owner, 2026-12-22 — all decisions accepted, the five
rulings OQ-L1..L5 binding and recorded in §8; implementation follow-up is the
five-agent definition upgrade pass per §7)
**Date:** 2026-12-22
**Origin:** The doctrine-integration close-out (agent-roster commit
9e5632f; ephemeral-agent-org ADR-0015 commit 1987ac4, bounded-spec
exercise 2a2210c) closed SDLC phases 1–7. The one remaining gap — Gap 1 —
is the operations/maintenance edge: the estate handles production
events per ADR-0005 (watchdog, systemd units, incident runbook), but
the runbook resolves the event operationally and has no defined exit
into the requirements layer. Design brief:
`/home/arvisdev/.hermes/cache/scratch/gap4-exercise/gap1-ops-feedback-loop-design.md`
(owner-approved). This ADR codifies that brief.

---

## 1. Context

Requirements enter the estate one way today: the owner states a need →
the CoS classifies it → a BRD/BSD pair is written per the ADR-0015
grammar → gated build. Traceability runs forward: business requirement
→ behavioral spec → work package → verification evidence →
deliverable.

On the operations side, production events — incidents, monitoring
alerts, post-deploy defects surfaced in verification, capacity signals,
security events — are handled per ADR-0005, but that runbook resolves
the event operationally. It has no defined exit into the requirements
layer. Specifically missing:

1. No intake class for an ops-originated finding (the CoS
   classification grammar has no such category).
2. No severity routing from an ops event to intake urgency, or a
   hotfix-vs-standard decision rule.
3. No rule for who authors the BRD when the trigger is a production
   event rather than the owner's initiative.
4. No closure rule tying a fix's verification evidence back to the
   originating finding.

Consequence: the loop is currently closed by human memory, not by the
machine-checkable chain.

## 2. Decision

| ID | Decision | Rationale |
| :-- | :-- | :-- |
| **D-loop-trigger** | Binary entry criterion: after the operational response, a written answer exists to "does the estate's stated requirements fail to cover this, or cover it wrongly?" YES → finding; NO → resolved in the runbook, logged, no finding. Five classes enter: incident (a platform or estate component failed or degraded in production and the runbook had to be invoked to restore service), monitoring alert (an alert fired, was confirmed real, and implies a missing requirement, a wrong threshold, or alert coverage as a requirement), post-deploy defect found in verification (a defect that traces to a requirement absent, ambiguous, or incorrectly specified — the spec was the defect), capacity signal (a measured resource trend crossing a declared threshold implies a capacity requirement the baseline does not state), security event (any authentication, token-scope, or isolation event implying a security-posture requirement change). Runbook noise does not enter: runbook-resolved events with no requirement change implied, alert duplicates/auto-clears/false positives/tuning-only, build defects caught before the verification gate (that is the existing phase 5–7 loop), single spikes absorbed within headroom, routine audit-log entries. | A binary test keeps the loop out of triage-by-judgment-without-criteria: the runbook already handles the event; the only new question is whether the requirements layer needs changing, and that question has a yes/no answer. |
| **D-loop-intake** | Three stages, reusing the existing propose → approve → submit discipline. (1) DETECT and record: the ops/observability agent that handled the event — or the verification-agent, for post-deploy defects — records a finding: ID, class, the binary criterion answer, evidence links (runbook entry, alert ID, verification defect record), and a proposed severity. The agent writes the finding record; it does not touch the tracker (agents never hold tracker credentials; the exporter holds them). (2) DRAFT: eph-business-requirements-specialist receives the finding and drafts a candidate BRD with a declared ops source — the same authoring role as owner-initiated requirements, not a new role. (3) APPROVE and ENTER: the owner reviews the finding + draft BRD and approves entry into the Tier 1 tracker. Approval is the non-delegable act; it bites at the tracker boundary — the one-way door between candidate finding and tracked requirement. | This reuses the estate's settled approval machinery instead of inventing a second one, and keeps the standing rule intact: approval authority is human and non-delegable. |
| **D-loop-severity** | Ops findings map onto the existing high / normal / low priority enum — no new scale. high: service down or degraded, or a security-posture defect; owner review on next working session (OQ-L2); BRD drafted immediately; the behavioral spec may be abbreviated but is never skipped (OQ-L3: full ADR-0015 grammar, reduced scope — fewer scenarios, never fewer grammar sections). normal: service functional; standard intake cadence, ranked with owner-initiated work. low: documented gap with no current operational impact; batched into the backlog. Rules that hold at every severity: a hotfix changes queue position and gate cadence, never gate existence; production deploys are one-way doors and require owner sign-off regardless of severity — severity high accelerates everything up to and including the sign-off request, it does not bypass the sign-off itself; the manager's deterministic validation is unchanged — a hotfix package that fails validation is rejected like any other. | Adding a parallel severity vocabulary would create a second taxonomy to keep in sync with the priority enum. Reusing the enum, plus two fixed rules (spec always precedes build; prod deploy always gated), gives speed without a second control plane. |
| **D-loop-traceability** | The ops-originated BRD is a BRD. It lives in the existing `requirements/` layer under the ADR-0015 grammar with two front-matter additions: `source: ops-finding` (vs the owner-initiated default) and the finding ID it came from. The finding record itself is not a new artifact class — it is a record in the project repo's per-project `ops/findings/` directory (OQ-L1: durable, exporter-readable, consistent with the repo-as-source-of-truth rule), referenced by ID, the same class as a runbook entry or verification defect record. The chain reads: finding ID → BRD (source: ops-finding, finding ref) → behavioral spec → work package → verification evidence → deliverable — the existing chain extended one link backward, with no new link type. The CoS classification grammar gains one intake class: ops-finding, with the three severities as its priority values — a grammar extension, not a new artifact class. | A separate ops-requirements artifact class would fork the traceability machinery the doctrine already validates. One declared field keeps every downstream check (BRD → spec conformance, verification referencing the requirement) working unchanged. |
| **D-loop-closure** | A work package spawned from an ops-finding BRD carries the finding ID forward (BRD → spec → work package already propagate IDs). The verification evidence for that work package must reference the finding ID in its record. The finding closes if and only if its verification evidence has landed and passed the verification gate. Until then the finding stays open on the ops side even if the fix is deployed. The Tier 1 tracker shows the closed state via the existing exporter flow; the ops-side finding record mirrors it. | This is the same invariant the doctrine already enforces forward (no deliverable without verification evidence), applied to the new backward link: no finding closed without evidence. One rule, machine-checkable, no new enforcement mechanism. |
| **D-loop-boundary** | v1 of the loop is workflow-level. Explicitly out of scope: no new VMs or estate infrastructure (the loop runs on the existing desktop → CoS → gateway :8083 → manager → RabbitMQ ea-tasks → Temporal → executors path); no new credential classes (agents still hold no tracker credentials; the exporter remains the sole credential holder); no manager changes (deterministic package validation is unchanged; the loop is workflow-level control — the same kind of control as the domain gates — enforced in existing approval machinery: owner approval at the tracker boundary, verification gate at closure, one-way-door sign-off for prod deploys); no new artifact class (the finding is a record; the BRD is a BRD with a source field); no changes to ADR-0005 (the runbook continues to own the operational response; this ADR adds only the exit from the runbook into requirements). | Keeping v1 at workflow level means the loop can be stood up as doctrine + agent-definition slices only, with zero infrastructure risk, and promoted to deeper enforcement later only if the workflow proves insufficient. |

## 3. The loop

```
PRODUCTION EVENT (incident | alert | post-deploy defect | capacity | security)
        │
        ▼
[ADR-0005 runbook: operational response]          (ops agents)
        │  binary criterion: do requirements fail to cover this?  ── NO ──▶ resolved in runbook, logged, loop ends
        │ YES
        ▼
RECORD FINDING (ID, class, evidence links, severity proposal)     (ops agents / verification-agent)   [agent-side, ops/findings/]
        │
        ▼
DRAFT candidate BRD (source: ops-finding)                         (eph-business-requirements-specialist)
        │
        ▼
════════ OWNER APPROVAL — non-delegable human gate ════════       (owner)
        │  approve entry into Tier 1 tracker
        ▼
TIER 1 TRACKER: BRD tracked (severity → priority)                 (exporter holds credentials)
        │
        ▼
BEHAVIORAL SPEC ──▶ WORK PACKAGE ──▶ [manager deterministic validation]
        │
        ▼
BUILD (ephemeral executors)
        │
        ▼
════════ VERIFICATION GATE ════════                               (verification-agent)
        │  evidence must reference FINDING ID
        ▼
════════ ONE-WAY DOOR: prod deploy sign-off (owner) ════════      (owner — required at every severity)
        │
        ▼
DEPLOY ──▶ VERIFICATION EVIDENCE LANDS ──▶ FINDING CLOSED ──▶ loop ends
```

Human gates: owner approval at tracker entry; owner sign-off at prod
deploy. Machine gates: manager validation; verification gate with
finding-ID reference.

## 4. Recorded owner rulings

Ruled by the owner on 2026-12-22; binding; folded into the decisions
above.

| Item | Ruling |
| :-- | :-- |
| OQ-L1 — finding record home | Per-project `ops/findings/` directory in the project repo (durable, exporter-readable, consistent with the repo-as-source-of-truth rule). |
| OQ-L2 — severity-high cadence | Next working session. The session boundary is the cadence; no calendar-day promise. |
| OQ-L3 — abbreviated spec | Full ADR-0015 grammar with reduced scope: fewer scenarios, never fewer grammar sections. |
| OQ-L4 — post-deploy defect DETECT owner | The verification-agent, when the defect surfaces at its own gate. |
| OQ-L5 — backfill | The loop starts at its adoption date; no retroactive findings for events resolved under the prior regime. |

## 5. Consequences per agent stage

| Loop stage | Owner agent | Current state | Change for v1 |
| :-- | :-- | :-- | :-- |
| DETECT / record finding | Ops/observability agents; verification-agent for post-deploy defects (OQ-L4) | Handle events; no finding-recording duty defined | Add the finding-record duty: class taxonomy, binary criterion, evidence links, severity proposal. |
| Route / classify | CoS | Classifies owner-initiated needs; no ops-finding intake class | Add the ops-finding intake class + severity routing table to the classification grammar. |
| Draft BRD | eph-business-requirements-specialist | Drafts owner-initiated BRDs | Accept an ops finding as input; set `source: ops-finding` with finding ID reference; derive requirements from incident evidence; produce the abbreviated-spec variant for severity high (OQ-L3). |
| Approve / enter | Owner (principal) | Already non-delegable | No change — a standing rule, not an agent definition. |
| Build | Ephemeral executors via manager | Unchanged | No change. |
| Verify / close | verification-agent | Verifies against spec | Check that evidence records carry the finding ID when the chain originates from an ops finding. |
| Release side / hotfix | devops-pipeline-engineer | Owns release mechanics | Add the expedited-path slice: severity-high gate cadence, prod-deploy sign-off always requested and never bypassed, hotfix packages still pass manager validation and still carry a behavioral spec. |

Agents flagged for the upgrade pass: ops/observability agents, CoS,
eph-business-requirements-specialist, verification-agent,
devops-pipeline-engineer. The owner's role and the manager require no
definition change for v1.

## 6. Alternatives considered

- **A separate ops-requirements artifact class.** Rejected: it forks
  the traceability machinery the doctrine already validates. One
  declared source field (`source: ops-finding`) keeps every downstream
  check (BRD → spec conformance, verification referencing the
  requirement) working unchanged.
- **Automatic tracker entry for severity high.** Rejected: it violates
  the non-delegable approval rule. The owner's approval at the tracker
  boundary is the one-way door between candidate finding and tracked
  requirement; severity high changes the review cadence (OQ-L2), not
  the reviewer.
- **A calendar-day SLA for severity high.** Rejected per OQ-L2: the
  session boundary is the cadence — owner review on next working
  session. No calendar-day promise.

## 7. Follow-up: agent-definition upgrade slices (implementation)

Dependency order; each slice is the minimal duty addition that makes
its stage executable without improvisation; all five slices are
workflow-level, matching D-loop-boundary.

1. **CoS** — add the `ops-finding` intake class to the classification
   grammar: trigger taxonomy (D-loop-trigger), binary entry criterion,
   severity → priority mapping (D-loop-severity), and the routing rule
   (finding + draft BRD → owner approval → tracker).
2. **eph-business-requirements-specialist** — add the ops-finding input
   mode: accept a finding record as the requirements source, set
   `source: ops-finding` with finding ID reference, derive requirements
   from incident evidence, produce the abbreviated-spec variant for
   severity high per OQ-L3.
3. **Ops/observability agents** — add the finding-recording duty: write
   the finding record (ID, class, criterion answer, evidence links,
   severity proposal) at `ops/findings/` per OQ-L1, with the constraint
   that the record is agent-side only (no tracker writes).
4. **devops-pipeline-engineer** — add the expedited-path slice:
   severity-high gate cadence, prod-deploy sign-off always requested
   and never bypassed, hotfix packages still pass manager validation
   and still carry a behavioral spec.
5. **verification-agent** — add the closure check: evidence records for
   work packages on an ops-finding chain must carry the finding ID; a
   finding closes only when its evidence lands and passes (OQ-L4
   DETECT duty included).

Dependency logic: 1 → 2 (the grammar must exist before BRD authoring
consumes it); 3 and 4 are independent; 5 last (it enforces closure of a
chain the others produce).

## 8. Acceptance record

Placeholder — pending owner review. This ADR is DRAFT and uncommitted;
owner acceptance converts the status to ACCEPTED and releases the
follow-up slices in §7.
