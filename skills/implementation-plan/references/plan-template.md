# Canonical Plan Template (Phase-Block Form)

Use this compact template inline or when persisting to a file/tracker. Omit empty optional bullets; keep every required field concrete and verifiable.

```markdown
# Plan: <Concise Title>

## Objective & Non-Goals
- **Objective:** <Observable outcome this plan delivers.>
- **Non-Goals:** <Explicit exclusions to prevent scope creep.>

## Context, Constraints & Key Decisions
- **Current state:** <Grounded summary citing real `path:line` references.>
- **Constraints:** <Auth, data, compatibility, infra, or deadline constraints.>
- **Key decisions:**
  - <Decision + brief reason. Note rejected alternative if non-obvious.>
- **Unresolved conditions (if any):** <Keep outside executable phase fields; blocking items keep the plan unaccepted.>

## Execution Mode
- **Mode:** `direct` | `coordinated/parallel`
- **Rationale:** <One sentence explaining why.>

---

### Phase 1 — <Short E2E Vertical Slice Name>
- **Type:** `implementation` | `execution` | `human_pull`
- **Readiness:** `exec_ready` | `blocked_by:<phase>` | `human_pull` | `needs_decision`
- **Sizing:** `<= 1h` — <Brief sizing rationale including tests and review.>
- **Outcome & Reproducible Demo:** <Useful behavior observable end-to-end when this phase finishes.>
- **Affected Paths & Contracts:** <Exact files/modules/specs/endpoints touched.>
- **Dependencies:** `none` | `<phase IDs + exact consumed contract/artifact>`
- **Evaluation Baseline:**
  - `C1`: `<exact command or reproducible inspection>` → `<expected observable outcome>`
  - `C2`: `<exact command or reproducible inspection>` → `<expected observable outcome>`
- **Rollback Seam:** <How to revert safely without impacting unrelated work.>
- **Risks & Explicit Deferrals:** <Key risk + what is intentionally deferred.>

*(Repeat one block per slice; keep dependencies minimal and acyclic.)*

---

## Global Completion Criteria
- <Parent/end-to-end acceptance checks across all slices (and tracker/deployment closure when authorized).>
- **Review disposition:** `PASS` | `REVISE` | `skipped: trivial` (<reviewer summary / unresolved items if any>)
```

## Quick Notes for `Amend` Mode
When amending an approved or in-flight plan, prepend a short delta header instead of creating a new plan:
- **Amendment of:** <prior plan ID/revision>
- **Diagnosis & violated criterion:** <failed approach, attempts, root cause>
- **Accepted work preserved:** <completed phases/revisions>
- **Contract / Evaluation Baseline delta:** <explicitly changed IDs and bounded remaining allowance>
