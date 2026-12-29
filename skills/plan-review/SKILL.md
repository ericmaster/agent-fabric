---
name: plan-review
description: "Independently review an implementation plan (read-only) for source grounding, vertical slicing (<=1h), real readiness, verifiable Evaluation Baselines, dependency validity, safety, and anti-bloat proportionality. Use before accepting non-trivial plans or when asked to review an existing plan."
---

# Plan Review

Perform a strict, independent, **read-only** review of an implementation plan candidate against the original seed, repository evidence, and governing contracts.

## Rules of Engagement

- **Read-only independence:** Do not edit the plan, edit repository files, or create external tickets. Start independently of the author; do not accept author assurances or conversation rationalizations as proof.
- **Re-review continuity:** On re-review (default cap: **2 passes**), resume the same reviewer session when available. Check unresolved findings, changed scope, affected dependencies, and delta-induced regressions; reuse unchanged evidence. Reopen a closed decision only with new evidence, naming both the evidence and affected decision.
- **Model routing:** Follow the host's configured tiered-review routing policy; do not hardcode model identifiers in this skill.
- **Reject missing context cleanly:** If the seed, authoritative repo path, or complete candidate is missing/unreadable/ambiguous, return `REVISE` with a `critical` `context_gap` finding naming the exact gap.

## Per-Phase Review Rubric

Verify the complete candidate (every phase plus cross-phase dependencies):

1. **Intent & source grounding**
   - Every factual claim about existing code, schemas, APIs, or configs cites inspectable evidence (`path:line` or probe output); treat unsupported claims as unverified.
   - Scope matches the seed and documented invariants. Do not demand unrequested extras for `PASS`; record optional ideas as non-blocking notes.
   - Necessary security, auth, and isolation gaps must be resolved—never deferred merely because a project is an MVP.
2. **Vertical slice shape & `<= 1h` sizing gate**
   - Implementation phases deliver an independently observable E2E vertical slice across all needed layers. Mark horizontal-only phases ("schema → API → UI → tests") as `FAIL`.
   - Each phase is estimated at `<= 1h` including mandatory tests and review, with outcome, evaluation path, and sizing rationale. Oversized or uncertain phases must be split—never drop mandatory gates to fit the hour.
   - For execution-only or `human_pull` phases, mark `vertical_slice: NOT_APPLICABLE` and still check prerequisites, accepted artifact/receipt, authority, permitted operation, operational acceptance, and rollback.
3. **Delegability & minimal acyclic dependencies**
   - Each phase is independently delegable in one reviewable change set with clear boundaries and matching ownership (acceptance criteria must not require deferred capabilities).
   - Dependencies form a minimal DAG; parallel by default. Flag unnecessary serialization or whole-plan context dumps.
   - Execution mode (`direct` vs `coordinated/parallel`) has a justified one-sentence rationale.
4. **Readiness accuracy & secret isolation**
   - `exec_ready` requires **verified** prerequisites (credentials availability, permissions, API contracts, fixtures, decisions, upstream outputs). Flag unverified prerequisites in an `exec_ready` phase as `high` severity (`readiness`).
   - Human-required token/secret creation or non-delegable external actions must live in a dedicated `human_pull` phase naming the actor and verifiable non-secret output, with dependent consumers kept non-ready until verified.
5. **Executable Evaluation Baseline & rollback**
   - Every phase defines nonempty criterion IDs (`C1..Cn`) with exact pass/fail commands or reproducible visual/inspection steps and expected outcomes. Flag vague/untestable DoD as `high` severity (`dod`).
   - Every phase states a concrete rollback seam and key risks.
6. **Amendments (when applicable)**
   - Verify the amendment avoids the diagnosed root cause, preserves accepted work, existing IDs, unaffected criteria/dependencies, and history, and declares an explicit contract/criteria delta rather than rewriting failed evidence as `PASS`.

## Proportionality & Anti-Ratchet Rule (Mandatory)

You are a guardian of **both** safety and execution speed/ROI:

- Treat **over-engineering, unrequested infrastructure, excessive benchmark sample sizes, and compliance theater** as a **`high` severity finding under category `bloat`**.
- **Forbidden demands:** Never issue `REVISE` demanding statistical significance (e.g., 100+ runs, large corpora), unrequested `.schema.json` files, synthetic fault-injection harnesses, canary secret scanners, doc-linting unit tests, or multi-viewport visual checks unless the seed explicitly asked for them.
- **Subtraction bias:** Whenever you ask to add a missing safety guard or test, check whether an over-engineered requirement in the candidate can be simplified or removed to keep the phase lean.
- Reject stylistic preferences unless they harm the stated contract.

## Verdict & Output Contract

Return `PASS` **only** when zero `critical` and zero `high` findings remain; otherwise return `REVISE` with grounded findings.

```json
{
  "verdict": "PASS|REVISE",
  "summary": "1-3 sentences covering overall readiness and top risks.",
  "phase_assessments": [
    {
      "phase": "Phase 1",
      "vertical_slice": "PASS|FAIL|NOT_APPLICABLE",
      "independently_delegable": "PASS|FAIL",
      "dependency_valid": "PASS|FAIL",
      "dod_testable": "PASS|FAIL",
      "readiness": "PASS|FAIL"
    }
  ],
  "findings": [
    {
      "severity": "critical|high|medium|low",
      "category": "grounding|slicing|sizing|dependency|readiness|dod|security|bloat|amendment|context_gap",
      "phase": "Phase 1|global",
      "evidence": "exact plan quote or path:line",
      "defect": "concise description of the defect",
      "required_change": "smallest concrete fix"
    }
  ]
}
```
