# Agent Fabric

Agent Fabric installs twelve portable agents into OpenCode, Kilo, Codex, Claude
Code, and Pi, and curated progressive-disclosure skills (plus a managed
`GEMINI.md` planning pointer block) into Antigravity CLI. It copies generated
files and records ownership in a manifest so upgrades do not overwrite user
edits.

[Agent workflow](https://artifacts.nimblersoft.com/project/agent-fabric/artifact/agent-fabric-architecture-lifecycle)
is the single human guide to routing, planning, implementation, recovery and delivery.

## Requirements

Linux or macOS on amd64 or arm64. The bootstrap needs `curl`, `tar`, and either
`sha256sum` or `shasum`. Windows archives are produced by the release workflow.

## Install

Run this on Linux or macOS:

```sh
curl -fsSL https://ericmaster.ninja/agent-fabric/install | bash
```

For a headless install, pass all selections explicitly:

```sh
curl -fsSL https://ericmaster.ninja/agent-fabric/install | \
  bash -s -- --all --tools opencode,kilo,agy,codex,claude --yes
```

The bootstrap verifies the release checksum, installs `agent-fabric` and the `agf`
alias into `~/.local/bin`, then starts the setup prompt. It does not edit shell
profiles, authenticate with a provider, or make a model request.

If `agf` is not found, use it immediately with:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Add that directory to your shell configuration yourself if you want it to persist.

The CLI uses `/dev/tty` when selections are omitted. The interactive prompt
preselects all built-in agents and tools found on `PATH`; enter comma-separated
IDs to change either selection, including tools not currently installed.

## Verify

Run these commands after installation:

```sh
agf --version
agf validate
agf list
agf doctor
```

`validate` checks the canonical source and all adapter mappings. `doctor` checks
the manifest, generated-file hashes, file permissions, and mapping availability.
The installed source is bundled beside the executable, so these commands work
outside a checkout.

## Install And Sync

Global installation is the default. Use `--project` for files inside a specific
repository. Generated paths are the native agent directories for each target.
For Antigravity CLI, Agent Fabric installs curated skills (`implementation-plan`,
`plan-review`) into `~/.gemini/config/skills/<skill>/` globally (or
`.agents/skills/<skill>/` per project) and maintains a delimited planning-skills
pointer block in `~/.gemini/GEMINI.md` (or `<project>/GEMINI.md`), removing
unmodified legacy `agents/<agent-id>/agent.md` files on `sync`.

Pi requires its optional subagent extension; follow [Pi setup](docs/runbooks/pi.md)
before installing with `--tools pi`.

```sh
agf install --all --tools opencode,kilo --yes
agf install --project /path/to/repo --agents planner,qa-runner --tools kilo --yes
agf sync --all --tools opencode,kilo --yes
```

The global manifest is `~/.config/agent-fabric/.agent-fabric-manifest.json`. A
project manifest is `<project>/.agent-fabric/.agent-fabric-manifest.json`.
`sync` is idempotent. Files are copied, never symlinked.

If a managed file still matches its manifest hash, `sync` updates it. A file
edited by the user is preserved and the command reports its path. Use `--force`
only when replacing that edit is intentional:

```sh
agf sync --all --tools opencode --yes --force
agf uninstall
agf uninstall --force
```

Without `--force`, uninstall removes only unchanged manifest-owned files and
keeps modified files. If a command fails, inspect `agf doctor`, review the
reported paths, and rerun with explicit selections. No shell profile changes
are made automatically.

## Hub Agents

Hub installation is explicit and never part of the public bootstrap. Install the
public catalog after Fabric is available:

```sh
agf hub install https://github.com/ericmaster/agent-hub \
  --tools opencode,kilo --yes
```

`simplification-planner` requires the Fabric `planner` agent. Interactive hub
installation offers to install a missing dependency; noninteractive installation
fails before writing and tells you to install Fabric first. Name collisions and
invalid dependency graphs are rejected before any generated file is written.
Local paths, HTTPS tarballs, GitHub repository/tree/tag URLs, and HTTPS Git URLs
are accepted as hub sources.

## Overrides And Migration

The bootstrap accepts these environment variables:

```sh
AGF_VERSION=1.0.0
AGF_REPOSITORY=owner/agent-fabric
AGF_INSTALL_DIR="$HOME/bin"
```

`AGF_INSTALL_DIR` controls where the bootstrap places the executable. The CLI
does not move or reinstall its own executable.

Optional target profile overrides live in one user file,
`~/.config/agent-fabric/config.json` (or `AGF_CONFIG`):

```json
{
  "profiles": {
    "opencode": {
      "worker": {
        "model": "openai/gpt-6.1-sol",
        "effort": "high",
        "permissions": { "network": "deny" },
        "tools": {
          "*": false,
          "bash": true,
          "read": true,
          "glob": true,
          "grep": true,
          "skill": true,
          "codebase-memory-mcp_*": true,
          "context7_*": true
        }
      }
    }
  }
}
```

`permissions` and `tools` merge by entry with the checked-in target profile.
`tools` is compiled only for OpenCode 2 into sorted native permission rules;
use `"*": false` followed by explicit allow entries for a lean profile. Other
targets ignore `tools`.

For an exact OpenCode agent override, add an `agents` entry. Its `tools` map
merges after the agent's profile tools. During sync, the override can refresh a
manifest-owned, otherwise unselected Markdown agent; unknown IDs fail before any
writes. A project sync ignores an override owned only by the global manifest, so
it never creates or modifies a project-local hub file.

```json
{
  "agents": {
    "opencode": {
      "mr-meeseeks": {
        "tools": { "*": false, "read": true, "task": true }
      }
    }
  }
}
```

Use `--source /path/to/agent-fabric` when testing a local checkout. Migration
removes only known legacy symlink entries by default; known regular legacy entries
require `--force`. Unrelated files and unknown entries are preserved.

## Canonical Contract

Each `agents/<id>.md` derives identity from its filename and contains a required
description, OpenCode-compatible mode, and `x-agent-fabric` schema version 1
block. The block carries logical `profile`, `effort`, tool-neutral permissions,
visibility, isolation, hooks, and optional dependencies. Provider model IDs live
only in `adapters/<target>.json`.

The portable hook events are `load-task`, `pre-plan`, `classify`, `label`,
`persist-ticket`, `decompose`, `post-plan`, `record-ledger`, `pre-deploy`, and
`post-deploy`, plus dispatchers' `pre-delegate-<agent>` and
`post-delegate-<agent>` lifecycle events. Canonical agents use declarative hook placeholders,
which `install` and `sync` resolve once from the host-global `~/.agent-hooks/`
directory. Markdown instructions take precedence over an executable script.
Generated agents receive fixed instructions to follow the Markdown hook or invoke
the script, and explicitly continue when no hook is installed; optional lifecycle
hooks are omitted. Hooks, task
systems, credentials, caching, logging, and runtime input transport remain
host-owned.

Canonical definitions contain the complete portable workflow for each role. They
are not summaries: role boundaries, evidence contracts, failure handling, and
output schemas live in `agents/`; provider models, harness-specific commands,
credentials, and private task-system details remain adapter- or host-owned.

Every explicit fresh-context handoff is self-locating and fails closed on a
missing, unreadable, or ambiguous required input. The normative Delegation Packet,
Declared Root, locator, and inspection boundaries live in
[`docs/specs/delegation-and-evaluation.md`](docs/specs/delegation-and-evaluation.md)
(hook resolution and schema contracts in [`docs/specs/agent-fabric.md`](docs/specs/agent-fabric.md)).
Structural tests verify that those safeguards render through every adapter; they do not prove model
compliance or add runtime transport.

## Harness review

After main-task completion, invoke [`harness-review`](skills/harness-review/SKILL.md)
to evaluate repeated tool errors, context searches without progress, misleading
instructions or stalls. Retain evidence during execution; only an explicit user
request permits early review. A visible
supervisor delegates investigation to a persisted read-only worker, verifies
blocker claims and owns authorized correction with tests and independent review.
`/task-review` is deprecated; migrate callers to `/harness-review`.

Install the short activation pointer in native global instructions as described
in the runbook; the full workflow stays on demand. There are no native retrospective
hooks, GLiDE calls, automatic capture or background review jobs. The same skill uses the host's existing
session tools and configured model in OpenCode/OpenChamber and Pi/PiChamber.
One private append-only JSONL per engine records review and correction actions;
agent reports and dispatch receipts are not proof of successful delivery.

See the [runbook](docs/runbooks/task-retrospective.md) for audit and old-hook
removal, and the [contract](docs/specs/task-retrospective.md) for safety boundaries.

## Release And Maintainer Checks

```sh
scripts/release.sh 1.0.0 dist
```

The release script builds static Linux amd64/arm64, macOS amd64/arm64, and
Windows amd64 archives, `sha256sums.txt`, and `release-manifest.json`.

## ☕ Cómprame un café / Buy me a coffee

Si este recurso te sirvió, invítame un café con DeUna (Ecuador). / If this project helped you, you can buy me a coffee via DeUna.

<img src=".github/assets/deuna-qr-300.png" alt="Código QR de DeUna / DeUna QR code" width="200">

Escanéalo desde la app DeUna o desde la app de tu banco ecuatoriano compatible con DeUna. / Scan it with the DeUna app or a DeUna-enabled Ecuadorian banking app.
