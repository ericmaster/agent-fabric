---
name: implementation-plan
description: "Author, refine, or amend grounded implementation plans as <=1h E2E-evaluable vertical slices with explicit readiness, verifiable Evaluation Baselines, proportionality checks, and independent plan review. Use whenever creating, refining, or amending a multi-step implementation plan (including in /plan mode)."
---

# Implementation Plan

Author, refine, or amend grounded, minimal, executable implementation plans structured as independently verifiable vertical slices.

## Core Posture

- **Planning-only by default:** A request to generate, propose, or review a plan does not authorize implementation. Present the reviewed plan and wait for explicit approval unless execution of that exact plan is already authorized.
- **No implementation during planning:** Do not edit product code, deploy, or treat research/companion artifacts as implementation.
- **Companion skills coexist, never replace:** Discovery, grilling, domain modeling, spec writing, or tracker skills augment one step; the session is incomplete until the canonical plan body is written.

## Operating Modes

- **Author:** Create a new canonical plan from a goal, brief, file, or task seed.
- **Refine:** Update an existing draft plan in place, preserving provenance, destination, and settled decisions.
- **Amend:** Change how an existing approved or in-flight plan meets the same delivery objective after a failure, diagnosis, or authorized scope change.
  - Consume the existing diagnosis rather than duplicating it.
  - Preserve accepted work, existing phase/task IDs, unaffected criteria, dependencies, and history.
  - State the failed approach, violated criterion, contract/criteria delta, and bounded remaining allowance.
  - Revise affected specs and Evaluation Baselines explicitly before resumed implementation; never silently rewrite criteria or create duplicate tickets for the same objective.

## Step 1 — Grounded Discovery

Before designing, inspect:
1. Destination guidance (`AGENTS.md` / repo instructions), relevant specs, ADRs, existing code, tests, and established patterns.
2. Affected surfaces: entry points, data flow, public contracts, persistence, UI/API boundaries, consumers, deployment constraints, and rollback seams.
3. Cite real paths (`path:line`) and separate verified facts from assumptions.

State concisely before proposing slices:
- Objective and explicit non-goals
- Current behavior and affected surfaces
- Hard constraints and decision-critical gaps

## Step 2 — Targeted Clarification

Ask at most **one concise round** of questions strictly for what the seed and repo leave open:
- Desired successful outcome
- Non-goals
- Hard constraints or authorization boundaries
- Decision-critical design gaps

Stop asking once those are pinned. Do not ask about discoverable implementation details.

## Step 3 — Design as Vertical Slices

Design the smallest coherent change that satisfies the grounded objective:

- **Vertical slicing (mandatory):** Every implementation phase delivers an independently observable **end-to-end vertical slice** across all needed layers (schema, logic, API, UI, tests as applicable).
  - Forbid horizontal-only phases (e.g., "schema → API → UI → tests").
  - For wide mechanical refactors, use green-throughout **expand → migrate → contract** phases.
  - Use a behavior-preserving prefactor only when needed to make the change safe; prove preserved behavior and name the capability it unblocks.
- **Sizing gate (`<= 1 hour`):** Size every phase to deliver a useful, E2E-evaluable outcome estimated at `<= 1 hour`, including mandatory tests and code review. State the outcome, evaluation path, and sizing rationale. Split oversized or uncertain phases before acceptance; never fit the hour by dropping mandatory tests, security, or review.
- **Minimal acyclic dependencies:** Parallel by default. Add a dependency only when a phase consumes a named contract or artifact produced by another phase.
- **Explicit phase ownership:** Distinguish `implementation` phases (require tests + independent code review) from `execution` phases (require prerequisites, accepted artifact, authorized operation, operational verification, and rollback). Acceptance criteria must match what the phase owns.
- **UI verification:** Include visual acceptance criteria and reproducible browser/UI inspection steps for UI work.
- **Recommended execution mode:** Recommend `direct` (one coherent change) or `coordinated/parallel` (dependencies, parallel slices, or substantial integration) with a one-sentence rationale.

## Step 4 — Readiness Classification & Secret Isolation

Classify each phase truthfully:
- `exec_ready` — All required inputs (credentials availability, permissions, API contracts, fixtures, decisions, upstream outputs) are **verified now**, not promised to be checked later.
- `blocked_by:<phase>` — Consumes a contract, artifact, or output produced by an earlier phase.
- `human_pull` — Requires a genuinely non-delegable human/external action (token/secret creation, external account approval, manual hardware/portal step).
- `needs_decision` — Blocked on an unresolved product or design choice.

**Secret / token isolation:** Put human-required token/secret creation in a dedicated `human_pull` phase naming the actor, verifiable non-secret availability/permission check, and dependent consumers. Keep consumer phases non-ready until verified. Safe, delegable local setup is not `human_pull`.

## Step 5 — Evaluation Baseline (Pre-Mutation DoD)

Before review or execution, declare a nonempty **Evaluation Baseline** for each phase:
- Stable criterion IDs (`C1`, `C2`, ...)
- Exact pass/fail commands or reproducible visual/inspection procedures
- Expected observable outcomes

Never derive acceptance from a finished patch or weaken criteria retroactively after a failure. Changed criteria require an explicit revised baseline with traceable reason, authority, and plan re-review.

## Step 6 — Proportionality & Subtraction Test

- Scale verification strictly to the user seed (MVP/PoC/internal tool ≠ regulated production platform). Default to lightweight smoke/happy-path plus core edge cases unless statistical rigor or heavy QA is requested.
- **Zero unrequested artifacts:** Do not invent unrequested `.schema.json` files, DSL updates, synthetic fault-injection harnesses, canary secret scanners, or doc-linting unit tests.
- **Subtraction test:** Remove any complexity not tied to the observable objective without weakening required auth, security, isolation, reliability, or regression coverage.

## Step 7 — Format, Review Gate & Proposal

1. Write the plan using the canonical Phase-block structure in [plan-template.md](./references/plan-template.md). Keep settled decisions, brief rejected alternatives, and unresolved conditions explicit (never hide unresolved questions inside executable phase steps).
2. **Independent review gate:** For non-trivial plans (multi-slice or touching auth/permissions/secrets, payments, DB schemas/persistence, concurrency, webhooks/external APIs, security boundaries, or deploy/infra), run an independent read-only review using the `plan-review` skill (default cap: **2 passes**, resuming the same reviewer on re-review and reusing unchanged evidence).
   - On `REVISE`, verify findings, incorporate supported corrections, and rebuild affected phase boundaries rather than patching prose.
   - Respect the host's review model-routing policy; do not hardcode model IDs inside the plan.
3. Present the current plan with its review disposition (`PASS` / `REVISE` / `skipped: trivial`), exact unresolved conditions (if any), and ask for explicit approval before execution unless already authorized.
