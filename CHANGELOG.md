# Changelog

Preserve published release entries here, grouped by actual version and release date.
Earlier unrecorded history remains in Git; do not invent releases or dates.

## [Unreleased]

## [0.4.0] - 2026-12-29

### Added

- Curated Antigravity CLI skills (`implementation-plan`, `plan-review`, `code-review-gate`) installed to `~/.gemini/config/skills/<skill>/` (or `.agents/skills/<skill>/` per project) with a delimited, block-hashed managed pointer block in `GEMINI.md` (enforcing the 24,000-byte limit, symlink/traversal guards, CRLF/EOF handling, write-time re-validation, and snapshot rollback on uninstall).
- `code-review-gate` skill complementing built-in and two-axis Standards/Spec `code-review` with static-gates-first, mental mutation testing for hollow tests, entry-point-to-sink tracing, and `new`/`repeat` regression tracking.
- Companion-skill pointers in canonical `planner`, `plan-reviewer`, and `code-reviewer` definitions while keeping standalone role definitions portable.
- Release/bootstrap staging of bundled `skills/` beside the `agent-fabric` binary so Antigravity skill installs work without `--source`.
- `agent-fabric route`: advisory difficulty router (easy → implementor; complex → planner), with explicit override/escalation and no dispatch or automatic retry. Contract: [`docs/specs/difficulty-router.md`](docs/specs/difficulty-router.md).

### Removed

- Retire deprecated `agents/loop-supervisor.md`, `docs/architecture/loop-supervisor.md`, and deprecated `skills/task-review/` redirect (keeping `loop-supervisor` only in legacy uninstall cleanup).
- Retire the temporary retrospective implementation-plan artifact; replace it with a current-state harness-review architecture/workflow guide. Projektor remains the plan SSOT.
- Remove the retrospective decisions artifact; retain its condensed historical decision in Projektor and keep future task-plan updates and decision comments there.
- Withdraw unreleased optional fail-open Decide screening from `guard check`. `op: "screen"` and request fields `text`, `assessment`, and `model` are invalid. Historical screening environment names do not configure a model client. Deterministic shell and read checks are unchanged.

### Changed

- Antigravity adapter now emits minimal agentskills.io `SKILL.md` frontmatter (`name`, `description`) at `skills/<id>/SKILL.md` and safely cleans up unmodified legacy `agents/<id>/agent.md` files during `sync` (leaving modified/unmanaged files untouched without `--force`).
- Trim redundant legacy `loop-supervisor` continuation branch from `implementor.md` and update active agent counts from twelve to eleven.

- Exempt a bounded authorized docs-only harness-review correction of canonical prose, its spec, and mechanical artifact mirrors from `delegate-task`'s permission-only Execution preflight. Code, executables, hooks, runtime/config, permissions, and mixed changes keep that preflight. The final visible supervisor close uses `## findings` and `## proposed improvements/fixes`; the audit record is unchanged.
- Amend existing plans and tasks in place; keep recovery with the delivery owner and verify on the requested target rather than substituting a demo.

- Treat requests for plans and subsequent scope clarifications as planning-only; require human execution authorization separately from reviewer acceptance before implementation handoff.
- Distinguish implementation ownership from accepted-artifact execution outcomes; review the complete plan once, with focused same-reviewer follow-up and preserved code-review, sizing and operational gates.
- Replace repeated policy summaries in `AGENTS.md` with conditional contract links, retaining repository rules and standalone exported role instructions.
- Make the lifecycle artifact the single current human workflow reference; replace duplicate per-agent diagrams with pointers and require same-change maintenance.
- Limit plan re-reviews to unresolved findings and changed scope/regressions; reserve pre-mutation recovery journaling for inherited failed attempts rather than fresh direct work.
- Align planner/reviewer on objective-bounded <=1-hour E2E MVP phases, cumulative grill, optional-complexity backlog and isolated human secret creation; require truthful in-place status HTML via `with-artifact` for unfinished stops.
- OpenCode renderer emits `hidden: false` only for `plan-reviewer` and `code-reviewer` so OpenCode 2.3.0 subagent discovery can list them. Other hidden agents, other targets, permissions, models, and canonical visibility stay unchanged.
- Route coherent plans directly to implementor and dependent slices through one coordinator; require minimum testable results and diagnosis-driven, independently reviewed amendments preserving objectives, progress and hard budgets.
- Make implementor public/selectable while retaining direct and child entry and existing permissions.
- Bound harness review to one high-impact correction by default (two maximum), selected history windows and compact scope-qualified outcomes; use one visible parent with fresh-context child subagents and retain historical audits/correction budgets.
- Document isolated exact-version Pi test fixtures with private, distinct npm configuration paths and explicit Node/Go package selectors.
- Make fresh direct implementor execution ledger-free with compact truthful output; preserve parent macro ownership and explicit legacy continuity. Resolve implementor's ledger hook to an on-demand reference instead of embedding its body/template; other roles remain unchanged.
- Make the top-level task owner evaluate harness review across delegated work, including direct harness/skill maintenance, and communicate its decision at every closure; preserve nonrecursive assigned review episodes and native-context installation.
- Delegate phases and bounded fixes directly to implementor, which owns tests/remediations and independent code review in the same session. Scope OpenCode implementor delegation to code-reviewer; preserve fail-closed review, single-owner hooks/checkpoints, and direct reviewer fallback when nesting is unavailable.

## [0.3.0] - 2026-10-31

### Added

- Standalone shell AST inspection with pinned parser, full frozen shell/read corpus and supported wrapper-state regressions; no harness installation or enforcement claim.
- Pi secret-guard source checks stock bash and read tool calls before execution, using the native-resolved read target. Custom spawn, replaced tools, `pi.exec`, and `!` remain unsupported.
- Opt-in Pi secret-guard install (`--assets secret-guard --tools pi`) writes a native discovery entry with an absolute helper path. A prior guard path is owned only as that exact destination string; a lexical alias fails before effects. Eligible managed removals roll back with the install. No host activation.
- OpenCode secret-guard source checks stock and observed read calls before execution and records shell as non-support. Opt-in install (`--assets secret-guard --tools opencode`) writes the pinned plugins discovery entry with an absolute helper path and does not rewrite OpenCode config.
- Intermediate JSON `guard check` read-path checker with symlink-before-`..` proc matching and private Linux denial audit. Shell requests explicitly return unsupported; no harness integration.
- Instincts on reusable lessons: optional `confidence` in [0.3, 0.9] and `applicability` (`project` default | `global`) on `LessonCandidate`, with validation, read filtering, and advisory-only contracts (no auto-apply).

### Changed

- Modularize the monolithic specification into four focused domain specs (`agent-fabric.md`, `delegation-and-evaluation.md`, `supervision-and-delivery.md`, and `supervision-ledger-and-qa.md`), and add proportionality constraints and anti-bloat guardrails to the planner and plan-reviewer.
- Permit explicitly user-approved harness-review correction scope amendments through a native approval locator, preserving the source/directory, append-only history and shared two-start limit.
- Make validation-to-mutation sequencing fail closed and bound implementor dispatches at structural recovery handback (instruction contracts, not runtime enforcement).
- Defer automatic harness-review loading and launch until main-task completion, including required checks, authorized delivery and cleanup; retain friction evidence during execution and allow early review only on explicit user request.
- Route harness-review by assigned role before dispatch; keep correction and patch review as leaves under one supervisor, honor skill-repair/opt-out scope, and reject recorded child identities reused as review sources before launch or audit append.
- Show root/subcommand help, including sync and hub install flags, with successful help exits; preserve unknown-flag failures.
- Require a pinned measurable evaluation baseline before phase/atomic implementation and candidate-linked criterion evidence before acceptance; preserve change history, retry budgets and discretionary QA. Add canonical role and OpenCode rendering regression guards (instruction contracts, not runtime enforcement).
- Preserve explicit OpenCode `external_directory` guard policies after tool allowlists without widening tool access or overriding role denials.
- Preserve standing maintenance authority in harness-review handoffs instead of restricting correction-owning supervisors to read-only investigation; include checkout cleanup in the activation pointer.
- Freeze correction scope/authority at the first correction start, allowing later user approval and varied earlier review prose without rewriting audit history or resetting the source's two-attempt limit.
- Rename the active review skill to `harness-review`; deprecate `task-review` as a model-disabled redirect without scripts. Add a persisted supervisor–worker investigation, supervisor evidence gates for new blocked audits, and an opt-in short native-context activation pointer; preserve historical audits and correction budgets.

### Fixed

- Reject an invalid ledger `next_stage` with the complete accepted stage vocabulary and no echo of the supplied value, without writing state; align the specification's checkpoint stage list with the hook's accepted set.
- Document verified OpenCode native history reads (`opencode api` operation discovery, `session.get`/`session.message.list`, cursor and truncation handling) with a read-only database fallback, and add targeted process-inspection plus preflight-before-mutation guidance for recovered execution detours.

## [0.2.1] - 2026-10-23

### Added

- Optional Pi package with `/agf-mode` role selection from rendered agents, exact tool-call allowlists, branch-aware persistence and prior-tool restoration; included in release archives and staged by bootstrap without automatic activation.

### Changed

- Stage a private Node executable for release CI's strict Pi runtime fixtures rather than depending on the runner binary's writable permission mode.
- Require durable task-review remediation: scoped SSOT scripts for repeated quoting failures, reusable guidance for resolved search/tool detours, and one bounded diagnostic subagent for unknown causes followed by authorized repair or explicit not-remediated evidence.
- Restore task-review's execution-learning purpose: diagnose harness/tool use, orchestration and skill/context clarity even after task success; require evidence-linked preventive actions and schema-2 execution rows while preserving legacy audits.
- Clarify discretionary task-review triggers for completion, roadblocks, repeated errors and stalls; support asynchronous visible PiChamber root reviews through the existing native API without result-return gating or new dispatch infrastructure.

- Make `CHANGELOG.md` the release-history owner and align ADR guidance with the pre-release/post-release lifecycle.
- Replace native retrospective hooks with a model-invoked `task-review` skill, visible independent session review, worktree correction and per-engine JSONL action audit.
