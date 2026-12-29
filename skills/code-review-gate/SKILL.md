---
name: code-review-gate
description: "Run an adversarial, read-only code-review gate before accepting non-trivial or critical changes—enforcing static-gates-first, mental mutation testing for hollow tests, entry-point-to-sink security/persistence tracing, and new/repeat regression tracking. Complements built-in review and two-axis Standards/Spec code-review."
---

# Code Review Gate

Run an adversarial, strictly **read-only** code-review gate on a frozen diff or candidate revision before accepting non-trivial or critical changes.

## Complementarity & Independence

- **Works alongside existing review flows:** Complements built-in review and two-axis Standards/Spec `code-review`. This skill adds four enforcement gates: static-gates-first, mental mutation testing, entry-point-to-sink tracing, and `new`/`repeat` regression tracking.
- **Strictly read-only & independent:** Do not edit files, commit, deploy, or delegate to implementation agents. Judge the diff, specification/DoD, and objective check evidence—never the author's conversation or rationalizations.
- **Tracker- and model-agnostic:** Follow the host's configured tiered-review routing policy; never hardcode model IDs, provider names, or issue-tracker commands.
- **Fail closed on missing context:** If the base/diff/candidate identity, specification/DoD, or required authoritative inputs are missing, unreadable, or ambiguous, return `BLOCKED` with a `scope_blocker` finding naming the exact gap.

## Gate 1 — Deterministic Static Checks First

Verify deterministic static analysis **before** writing semantic or architectural feedback:
1. Run or reuse inspectable exact-command output (only when the relevant inputs/revision are unchanged) for applicable syntax, typecheck, lint, vet, and static security checks.
2. **Syntax, import, or type failures are immediate `REJECT` findings.** Do not bury build breaks under style or architecture commentary.
3. If no static analysis tool applies to the scoped material (e.g., pure Markdown/prose), record `compilation_status: "NOT_AVAILABLE"` with rationale and proceed to semantic review. If a required configured tool is unavailable, return `BLOCKED` naming the missing tool.

## Gate 2 — Mental Mutation Test (No Hollow Tests)

For every changed behavior and every new/updated test:
1. Apply a **mental mutation test:** ask whether reverting the behavioral change would leave the new tests green. If yes, the test is hollow and does not prove the change → `REJECT`.
2. Reject missing code-level test coverage on touched happy paths, error paths, authorization/boundary conditions, and rollback/failure branches.
3. Reject swallowed errors, unsafe type escapes (`any`/unchecked casts), and silent fallbacks that mask failures.

## Gate 3 — Entry-Point-to-Sink Static Trace

For any change touching **auth, permissions, secrets, validation, routing, concurrency, queues, webhooks/external APIs, or persistence/schemas**:
1. Identify the earliest common enforcement point.
2. **Statically trace** untrusted input, raw tool output, or unsafe file/URL paths through the call path to the side-effect sink (command execution, query, write, redirect, response, or log).
3. Flag injection, path traversal/symlink escapes, missing auth/CSRF/isolation checks, TOCTOU races, partial-commit/rollback gaps, and secret leaks.
4. Also flag duplicated shotgun edits and unsupported scope drift outside the requested DoD.

## Gate 4 — Scope Separation & Re-Review Continuity

- **Static vs. dynamic boundary:** Do not reject or fabricate defects solely for missing live runtime/browser/deployment verification; list dynamic checks as deferred runtime QA/verification notes instead of static code rejections. Never claim unrun checks passed.
- **Re-review continuity:** On follow-up passes against the same change, check each prior finding and the remediation diff for regressions without reopening unchanged accepted code:
  - `new` — newly discovered defect (if missed on an earlier pass, mark it as a prior review omission in `breached_contract`).
  - `repeat` — prior finding not actually resolved; explain why the remediation missed the root invariant.
  - `scope_blocker` — missing path, tool, or authority preventing static verification.
- **Only grounded findings reject:** Every `REJECT` finding must cite a breached DoD item, spec clause, mandatory gate, or repository invariant plus exact `path:line`, symbol, or failing command evidence.

## Verdict & Output Contract

Return `ACCEPT` **only** when zero `critical`, `high`, or material code-level defects remain and every applicable mandatory static gate has passing evidence. Otherwise return `REJECT` (material defect) or `BLOCKED` (missing input/tool).

```json
{
  "verdict": "ACCEPT|REJECT|BLOCKED",
  "static_analysis": {
    "compilation_status": "PASS|FAIL|NOT_AVAILABLE",
    "commands_run": [],
    "compiler_errors": []
  },
  "findings": [
    {
      "classification": "new|repeat|scope_blocker",
      "severity": "critical|high|medium|low",
      "breached_contract": "DoD item, spec clause, mandatory gate, or repository invariant",
      "evidence": "path:line, symbol, or failing command",
      "required_change": "smallest concrete fix"
    }
  ],
  "deferred_dynamic_checks": []
}
```
