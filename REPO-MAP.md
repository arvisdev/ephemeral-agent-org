# Repository Map — ephemeral-agent-org

A guide to what lives where in this repository. Start with the README for
the project's story; this map answers "which file do I open for X".

The one-line architecture: a human converses with a resident Chief-of-Staff
agent; the CoS proposes work packages; a deterministic Go manager validates
every proposal ("the agent proposes, the code disposes"); approved packages
flow through RabbitMQ/Temporal to ephemeral single-task executor containers
that receive a scoped per-task GitHub token, do real work, report, and are
reaped with zero survivors.

## Top level

| Path | What it is |
| :-- | :-- |
| `README.md` | Front door: the architecture in brief, what's shipped, honest status (proven vs. validation-pending vs. designed). |
| `WORKING-STATE.md` | The living operational log — every build update, milestone close, and decision application, newest last. Read this first to know the project's current state. |
| `decision-log.md` | Dated design decisions, superseded decisions marked; the reasoning record behind the ADRs. |
| `stakeholder-guide.md` | Plain-language walkthrough of how the system runs, for non-technical readers. |
| `AUTHORSHIP.md` | Human/AI authorship provenance: the owner originated the design; AI implemented under stated rules. |
| `LICENSE`, `NOTICE`, `THIRDPARTY-NOTICES.md` | Apache-2.0 license and dependency attribution. |
| `ephemeral-agents-v2-book.pdf`, `ephemeral-agents-v2-user-manual.pdf` | The rendered Second Edition book and user manual. |
| `assets/` | Diagrams and launch assets (e.g. `architecture-pipeline.jpg`). |

## `version 2/` — the design record

| Path | What it is |
| :-- | :-- |
| `adr-0001..adr-0014` (numbered files) | Architecture Decision Records: the work-board (0001), project onboarding (0007), image lifecycle (0006), catalog consumption contract (0008), domain-as-scaling-unit (0009–0012), provider-agnostic LLM access (0013), executor toolchains (0014), and more. Status field says DRAFT or ACCEPTED. |
| `book/` | The Second Edition book source (ch1–ch15 + specials): the why and the how, written from the build's own findings. |
| `user-manual/` | The operator-facing manual: getting started, daily use, troubleshooting. |
| `judgment-corpus/` | The deterministic regression harness for the CoS: representative requests + expected decompositions, scored by `check.py`. |
| `cos-profile/` | The Chief-of-Staff's persona (`AGENTS.md`) as deployed on the front-of-house VM. |
| `audits/`, `V2-*.md` | Review passes, gap analysis, feasibility study, impact inventory, the catalog contract (ADR-0008's companion doc). |

## `services/` — the Go estate code (one module per service)

| Path | What it is |
| :-- | :-- |
| `services/manager/` | The deterministic validator/enforcer: parses every proposal, resolves agents against the roster index (`MatchAgent`, catalog-consumption contract, executor-hydration gate `checkExecutorHydration`, toolchain binding `toolchain.go`), and publishes message-v1 tasks. Tests are the enforcement spec. |
| `services/gateway/` | The HTTP front door the CoS (and the desktop) submit through. |
| `services/lifecycle/` | Spawns and reaps executor containers on the execution VM (rootless Podman), injects the per-task environment (tokens, repo URL, behavioral spec, toolchain gate), runs the zero-survivors reaper. |
| `services/topic-bridge/` | Bridges RabbitMQ queue deliveries into Temporal workflows. |
| `services/hindsight-api/` | Cross-task memory: pointer-store with pgvector; embeddings abstracted behind `embedder.go`. |
| `schemas/message-v1.json` | The task message contract — additive-only evolution policy; every field validated by the manager. |

## `deploy-v2/` — the deploy layer (install, gates, evidence)

| Path | What it is |
| :-- | :-- |
| `README.md` | How the one deploy tree is organized. |
| `m0/ … m5/`, `m1-cos/`, `h1/ h2/ h3/` | Per-milestone installs and their signed evidence packs (`evidence/` per milestone: test-procedure results, gate logs). The M0–M5 gates are what "proven" means. |
| `project/` | Per-project (per-domain) compose and env staging for the front-of-house VM and execution VM. |
| `contract-tests/run.py` | The contract suite: message-v1 schema cases, roster-catalog shape, spawn-env guarded variables. Gate prerequisite. |
| `images/` | Image lifecycle tooling (ADR-0006): `versions.env` canonical pins, the 24h drift probe `ea-img-check.sh`, gated refresh `refresh.sh`. |
| `build-project-toolchain.sh` | ADR-0014 producer: renders a project-scoped toolchain image layer and the `EA_TOOLCHAIN_JSON` projection at onboarding. |
| `init-project.sh`, `onboard-project.sh` | ADR-0007 onboarding: stamp the scaffold, validate, wire a new project/domain. |
| `restart-stack.sh`, `RUNBOOK-*.md`, `PREBUILD-CHECKLIST.md` | Operational procedures: bring-up, builds, new projects, pre-flight, incidents. |
| `resilience/` | ADR-0005 addendum: tiered diagnostics (`ea-diagnostics.sh`, `ea-reachcheck.sh` — "what's wrong" answers at three depths), watchdogs, cron units, gate battery. |
| `diagnostics/` | The diagnostic paper trail: CoS full-sweep (Tier B) reports land here. |
| `evidence/`, `comm-check-evidence/`, `teardown-evidence/` | Runtime outputs (gitignored by convention; deliberate evidence is committed under milestone `evidence/` dirs). |

## `project-template/` — the scaffold every project starts from

Stamped by `init-project.sh`: a pre-structured repo (`project.yaml` manifest
with validation via `validate-scaffold.py`, `requirements/`, `standards/`,
`verification/`, `adr/`, `reports/`, `deliverables/`, WORKING-STATE and
decision-log stubs). The `toolchains:` manifest block (ADR-0014) is declared
here; `--self-test` covers the manifest rules.

## Where to look things up

- **"Is feature X proven?"** → README `Honest status`, then the milestone's
  `deploy-v2/<milestone>/evidence/` pack.
- **"Why was decision Y made?"** → `decision-log.md` (dated), then the ADR
  in `version 2/`.
- **"What is the system's current state?"** → the last entry in
  `WORKING-STATE.md`.
- **"What does a task message look like?"** → `schemas/message-v1.json` and
  `services/manager/message.go` (the Go type and its validation).
- **"What does an executor see at boot?"** →
  `deploy-v2/m3/hermes-ephemeral/entrypoint.sh` (hydrated) and
  `deploy-v2/m3/claude-coder/entrypoint.sh` (brief-only + toolchain gate).
