# Gap 1 Design Brief — Operations-to-Requirements Feedback Loop

Status: design brief for owner review. Not an ADR. Read-only analysis; no repo changes.
Author: ephemeral-org/eph-enterprise-architect (spawned worker).
Source frame: doctrine-integration close-out (agent-roster commit 9e5632f; ephemeral-agent-org ADR-0015 commit 1987ac4, bounded-spec exercise 2a2210c). SDLC phases 1–7 closed; Gap 1 = the operations/maintenance edge has no codified path from production findings into requirements.

## Current-state statement

Requirements enter the estate one way today: the owner states a need → the CoS classifies it → a BRD/BSD pair is written per the ADR-0015 grammar → gated build. Traceability runs forward: business requirement → behavioral spec → work package → verification evidence → deliverable.

On the operations side, production events — incidents, monitoring alerts, post-deploy defects surfaced in verification, capacity signals, security events — are handled per ADR-0005 (watchdog, systemd units, incident runbook), but that runbook resolves the event operationally. It has no defined exit into the requirements layer. Specifically missing:

1. No intake class for an ops-originated finding (the CoS classification grammar has no such category).
2. No severity routing from an ops event to intake urgency, or a hotfix-vs-standard decision rule.
3. No rule for who authors the BRD when the trigger is a production event rather than the owner's initiative.
4. No closure rule tying a fix's verification evidence back to the originating finding.

Consequence: the loop is currently closed by human memory, not by the machine-checkable chain.

## The 7 answers

### 1. Trigger taxonomy — binary entry criteria

**Recommendation.** Five classes enter the loop; everything else is routine noise and stays in the ADR-0005 runbook.

| Class | Enters | Entry criterion (binary) | Does not enter |
|---|---|---|---|
| Incident | YES | A platform or estate component failed or degraded in production and the runbook had to be invoked to restore service. | An event resolved by the runbook with no requirement change implied. |
| Monitoring alert | YES | An alert fired, was confirmed real (not a false positive), and implies either a missing requirement, a wrong threshold, or a monitoring gap that is itself a requirement ("alert coverage" as a requirement). | Alert noise: duplicate, auto-cleared, confirmed false positive, tuning-only. |
| Post-deploy defect found in verification | YES | A defect found by the verification gate or in post-deploy observation that traces to a requirement that was absent, ambiguous, or incorrectly specified — i.e., the spec was the defect. | Build defects caught before the verification gate (that is the existing build loop, phase 5–7). |
| Capacity signal | YES | A measured resource trend (disk, queue depth, executor concurrency, evidence-store growth) crosses a declared threshold and implies a capacity requirement the current baseline does not state. | A single spike absorbed within headroom. |
| Security event | YES | Any authentication, token-scope, or isolation event that implies a requirement change to the security posture. | Routine audit-log entries with no posture implication. |

**Binary rule:** an event enters the loop if and only if, after the operational response, a written answer exists to "does the estate's stated requirements fail to cover this, or cover it wrongly?" YES → finding. NO → resolved in the runbook, logged, no finding.

**Reason.** A binary test keeps the loop out of triage-by-vibes: the runbook already handles the event; the only new question is whether the requirements layer needs changing, and that question has a yes/no answer.

### 2. Intake path — agent drafts, owner approves entry

**Recommendation.** Three stages, matching the existing propose → approve → submit discipline:

1. **DETECT and record:** the ops/observability agent that handled the event (or the verification-agent, for post-deploy defects) records a finding: ID, class (from Q1), the binary criterion answer, evidence links (runbook entry, alert ID, verification defect record), and a proposed severity. The agent writes this as a finding record in the estate's working store — it does not touch the tracker (agents never hold tracker credentials; the exporter holds them).
2. **DRAFT:** eph-business-requirements-specialist receives the finding and drafts a candidate BRD with a declared ops source (see Q4). This is the same authoring role as owner-initiated requirements — it is not a new role.
3. **APPROVE and ENTER:** the owner reviews the finding + draft BRD and approves entry into the Tier 1 tracker. Approval is the non-delegable act. Only after owner approval does the BRD become a Tier 1 plan item via the exporter, like any other requirement.

**Where approval bites:** at the tracker boundary. Agents can propose findings and draft BRDs freely — nothing in the loop grants them write access to the plan truth. The owner's approval is the one-way door between "candidate finding" and "tracked requirement." A hotfix urgency (Q3) changes the review cadence, not the reviewer.

**Reason.** This reuses the estate's settled approval machinery instead of inventing a second one, and it keeps the standing rule intact: approval authority is human and non-delegable.

### 3. Severity routing — coarse scale, hotfix still spec'd, one-way doors stay gated

**Recommendation.** Map ops findings onto the existing high / normal / low priority enum — no new scale:

| Severity | Ops meaning | Intake behavior | Path |
|---|---|---|---|
| high | Service down or degraded, or a security-posture defect. Fix cannot wait for the next standard intake cycle. | Owner review on next availability (same day target); BRD drafted immediately, spec may be abbreviated but is never skipped. | Expedited path: BRD → behavioral spec → work package enter the normal gates in faster sequence. |
| normal | Service functional; defect or gap degrades reliability, coverage, or capacity headroom. | Standard intake cadence, ranked with owner-initiated work. | Standard flow. |
| low | Documented gap with no current operational impact (e.g. a monitoring-coverage requirement). | Batched; enters the backlog as a tracked requirement. | Standard flow, deferred priority. |

**Rules that hold at every severity:**
- A hotfix changes queue position and gate cadence, never gate existence. The behavioral spec is still written before build even on the expedited path — abbreviated scope, same grammar.
- Production deploys are one-way doors: they require owner sign-off regardless of severity. Severity high accelerates everything up to and including the sign-off request; it does not bypass the sign-off itself.
- The manager's deterministic validation is unchanged: a hotfix package that fails validation is rejected like any other.

**Reason.** Adding a parallel severity vocabulary would create a second taxonomy to keep in sync with the priority enum. Reusing the enum, plus two fixed rules (spec always precedes build; prod deploy always gated), gives speed without a second control plane.

### 4. Traceability — existing requirements/ layer, declared source field, no new artifact class

**Recommendation.** The ops-originated BRD is a BRD. It lives in the existing requirements/ layer under the ADR-0015 grammar, with two additions to its front matter:

- `source: ops-finding` (vs the owner-initiated default) and the finding ID it came from.
- The finding record itself is not a new artifact class — it is a record in the estate's operational store (same class as a runbook entry or verification defect record), referenced by ID.

The chain then reads: **finding ID → BRD (source: ops-finding, finding ref) → behavioral spec → work package → verification evidence → deliverable** — the existing chain, extended one link backward, with no new link type.

The CoS classification grammar gains one intake class: ops-finding (with the three severities as its priority values). That is a grammar extension, not a new artifact class.

**Reason.** A separate ops-requirements artifact class would fork the traceability machinery the doctrine already validates. One declared field keeps every downstream check (BRD → spec conformance, verification referencing the requirement) working unchanged.

### 5. Loop closure — verification evidence must reference the finding ID

**Recommendation.** Closure is the existing machine-checkable rule extended one link backward:

- A work package spawned from an ops-finding BRD carries the finding ID forward (BRD → spec → work package already propagate IDs).
- The verification evidence for that work package must reference the finding ID in its record.
- The finding is closed if and only if its verification evidence has landed and passed the verification gate. Until then the finding stays open on the ops side even if the fix is deployed.
- The Tier 1 tracker shows the closed state via the existing exporter flow; the ops-side finding record mirrors it.

**Reason.** This is the same invariant the doctrine already enforces forward (no deliverable without verification evidence), applied to the new backward link: no finding closed without evidence. One rule, machine-checkable, no new enforcement mechanism.

### 6. Agent assignments — current owners and the upgrade slices

**Recommendation.**

| Loop stage | Owner agent | Current state | Upgrade slice needed in follow-up pass |
|---|---|---|---|
| DETECT / record finding | Ops/observability agents; verification-agent for post-deploy defects | Handle events; no finding-recording duty defined | Add the finding-record duty: class taxonomy, binary criterion, evidence links, severity proposal. |
| Route / classify | CoS | Classifies owner-initiated needs; no ops-finding intake class | Add the ops-finding intake class + severity routing table to its classification grammar. |
| Draft BRD | eph-business-requirements-specialist | Drafts owner-initiated BRDs | Add: accept an ops finding as an input, set `source: ops-finding`, derive requirements from incident evidence rather than owner statements. |
| Approve / enter | Owner (principal) | Already non-delegable | No change — this is a standing rule, not an agent definition. |
| Build | Ephemeral executors via manager | Unchanged | No change. |
| Verify / close | verification-agent | Verifies against spec | Add: check that evidence records carry the finding ID when the chain originates from an ops finding. |
| Release side / hotfix | devops-pipeline-engineer | Owns release mechanics | Add: expedited-path runbook slice — gate cadence under severity high, prod-deploy sign-off always requested, never bypassed. |

Agents flagged for the upgrade pass: ops/observability agents, CoS, eph-business-requirements-specialist, verification-agent, devops-pipeline-engineer. The owner's role and the manager require no definition change for v1.

**Reason.** Each slice is the minimal duty addition that makes that stage executable without improvisation; all five slices are workflow-level, matching the v1 scope in Q7.

### 7. What does NOT change (v1 boundary)

**Recommendation.** The following are explicitly out of scope for v1 of the loop:

- **No new VMs or estate infrastructure.** The loop runs on the existing desktop → CoS → gateway :8083 → manager → RabbitMQ ea-tasks → Temporal → executors path.
- **No new credential classes.** Agents still hold no tracker credentials; the exporter remains the sole credential holder.
- **No manager changes.** Deterministic package validation is unchanged; the loop is workflow-level control — the same kind of control as the domain gates — enforced in existing approval machinery (owner approval at the tracker boundary, verification gate at closure, one-way-door sign-off for prod deploys).
- **No new artifact class.** The finding is a record; the BRD is a BRD with a source field (Q4).
- **No changes to ADR-0005.** The runbook continues to own the operational response; Gap 1 adds only the exit from the runbook into requirements.

**Reason.** Keeping v1 at workflow level means the loop can be stood up as doctrine + agent-definition slices only, with zero infrastructure risk, and promoted to deeper enforcement later only if the workflow proves insufficient.

## Loop diagram (text)

```
PRODUCTION EVENT (incident | alert | post-deploy defect | capacity | security)
        │
        ▼
[ADR-0005 runbook: operational response]          (ops agents)
        │  binary criterion: do requirements fail to cover this?  ── NO ──▶ resolved in runbook, logged, loop ends
        │ YES
        ▼
RECORD FINDING (ID, class, evidence links, severity proposal)     (ops agents / verification-agent)   [agent-side]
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

Human gates: owner approval at tracker entry; owner sign-off at prod deploy. Machine gates: manager validation; verification gate with finding-ID reference.

## Open questions for the owner

1. **Finding record home.** The finding record needs a durable home (ops-side store vs a finding log the exporter can also read). Recommendation assumed "the estate's working store, same class as a runbook entry" — confirm or name the location.
2. **Same-day target for severity high.** Does "owner review on next availability" mean calendar-day, or "next working session"? The expedited path needs a concrete cadence.
3. **Abbreviated spec shape.** For severity high, what does an abbreviated-but-conforming behavioral spec look like in the ADR-0015 grammar — fewer requirements, or full grammar with reduced scope?
4. **Verification-agent for post-deploy defects:** confirm the verification-agent (not only ops agents) is the DETECT owner when the defect surfaces at the verification gate itself.
5. **Backfill rule.** Do findings already resolved under the old regime get retroactively entered as findings, or does the loop start from its adoption date?

## Follow-up work list (agent definition upgrades, per-agent doctrine slices)

Design first (this brief); upgrades second, after owner review. Ordered by dependency:

1. **CoS** — add the `ops-finding` intake class to the classification grammar: trigger taxonomy (Q1), binary entry criterion, severity → priority mapping (Q3), and the routing rule (finding + draft BRD → owner approval → tracker).
2. **eph-business-requirements-specialist** — add the ops-finding input mode: accept a finding record as the requirements source, set `source: ops-finding` with finding ID reference, derive requirements from incident evidence, produce the abbreviated-spec variant for severity high (pending open question 3).
3. **Ops/observability agents** — add the finding-recording duty: write the finding record (ID, class, criterion answer, evidence links, severity proposal), and the constraint that the record is agent-side only (no tracker writes).
4. **verification-agent** — add the closure check: evidence records for work packages on an ops-finding chain must carry the finding ID; a finding closes only when its evidence lands and passes. Add the post-deploy-defect DETECT duty (pending open question 4).
5. **devops-pipeline-engineer** — add the expedited-path slice: severity-high gate cadence, prod-deploy sign-off always requested and never bypassed, hotfix packages still pass manager validation and still carry a behavioral spec.

Dependency order: 1 → 2 (the grammar must exist before BRD authoring consumes it); 3 and 5 are independent; 4 last (it enforces closure of a chain the others produce).

Open items on this artifact: none blocking. The five owner questions above gate the upgrade pass, not this design.
