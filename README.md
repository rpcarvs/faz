# faz

`faz` is a lightweight local task tracker for agent workflows.
It uses Go + Cobra for the CLI and SQLite for issue storage with graph-like task relationships.

## Why faz

- Personal local-first task tracking for daily coding workflows
- Minimal friction for humans and AI agents
- No GitHub integration or remote coupling
- Explicit lifecycle and dependency commands with practical output
- Fast project context recovery from the terminal

## Quick start

### Homebrew

```bash
brew tap rpcarvs/faz
brew install faz
```

### Go
```bash
# Install directly from GitHub:
go install github.com/rpcarvs/faz@latest

# Check the installed version:
faz -v

# Or clone the repo and install locally:
go install .
# If `faz` is not found, add GOPATH/bin to PATH (Bash example):
grep -q '$(go env GOPATH)/bin' ~/.bashrc || echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.bashrc
source ~/.bashrc
faz init
faz onboard
```

## Install agent integration

`faz` can install its agent integration for Codex or Claude:

```bash
faz install codex
faz install claude
```

Behavior:

- Installs the `faz-task-management`, `faz-spec-driven`, `faz-orchestration`, `faz-code-cleanup`, `faz-handoff`, and `faz-resume` skills.
- Adds or updates the managed FAZ task-management context block.
- Installs a SessionStart hook that runs `faz init && faz onboard` inside Git repositories.
- Identical Faz hooks are left unchanged. Differing Faz hooks are preserved unless `--force` is supplied; installation reports created, unchanged, skipped, or updated. Unrelated hooks and settings are preserved.
- Keeps spec-driven development, orchestration, code cleanup, handoff, and resume explicitly invoked. The SessionStart hook runs only normal Faz initialization and onboarding.
- Prints all installed or updated paths.

Use `--local` to install into the current Git repository instead of the global agent config:

```bash
faz install codex --local
faz install claude --local
```

Local behavior:

- Resolves the Git repository root even when run from a subdirectory.
- Writes the managed context block to repo-root `AGENTS.md`.
- For Claude, writes repo-root `CLAUDE.md` as a pointer to `AGENTS.md`.
- Installs skills and hooks under repo-root `.codex/` or `.claude/`.

## Context handoff and resume

`faz-handoff` and `faz-resume` run only when manually invoked. Both accept optional free-form trailing instructions.

For Claude:

```text
/faz-handoff
/faz-handoff Emphasize the OAuth decisions and omit unrelated UI discussion.
/faz-resume
/faz-resume Afterwards implement the approved OAuth tasks.
```

For Codex, use `$faz-handoff` and `$faz-resume` with the same optional instructions.

`faz-handoff` writes `handoff.md` at the Git repository root, or in the current directory outside Git. The file is a short snapshot for the next agent, under 800 words, in Simplified Technical English. It starts with a `Snapshot:` line (date, branch, HEAD commit, worktree state) and has four sections: `Project` (purpose, stack, layout, commands), `Current State`, `Decisions`, and `Remaining Work` (pause point and next action). It refers to `AGENTS.md`, `CLAUDE.md`, and other documents by path instead of copying them, and it omits old history. Trailing instructions adjust emphasis or omissions. Inside Git, it keeps the file untracked through the local `info/exclude` entry `/handoff.md`. It reports an already tracked file and does not remove it from the index.

`faz-resume` compares `handoff.md` with the current state: Git status, branch, and commits after the snapshot commit; pull requests when `gh` is available; claimed, ready, and held Faz issues; and the status lines of SDD plans. Without a handoff, it runs a short discovery from the README, the manifest and build files, `faz-specs/`, and `treelines overview`, and stops when it can state the purpose, stack, layout, commands, and current work. It reports a fixed-form overview with each difference as "Recorded / Current (source)". It stays read-only: no file or issue changes, no `git fetch`, no builds or tests, and no recommendations. It lists suspected bugs in the overview instead of filing them. With no trailing instructions, it stops after the overview. Explicit continuation instructions run after the overview under normal project and Faz rules.

Handoff writing and resume context loading need no separate Faz issue, claim, or approval. Subsequent implementation follows the normal approval and claim rules. Existing personal `agent-handoff` skill copies are preserved by installation.

## Task orchestration

`faz-orchestration` explicitly starts supervised subagent execution of existing Faz work. It works with or without SDD, in the planning session or a fresh session. Optional trailing text selects scope or adds execution instructions:

```text
$faz-orchestration Implement PLAN01 using at most 3 subagents.
```

```text
/faz-orchestration
```

Prepare the tasks, epics, and dependencies first. The skill does not create an initial task graph. It confirms ambiguous scope, respects dependencies and claims, and uses up to 10 concurrent subagents by default, subject to runtime capacity. If delegation is unavailable, it stops and reports the limitation.

Each worker gets a short brief from a template in the skill: one issue, a claim with a `--ttl` that covers the work and the review (claims cannot be renewed), owned files, context, verification, and rules. Workers do not run Git commands that change history or discard changes (commit, push, merge, rebase, stash, checkout, restore, reset, clean), because all workers share one worktree. They file bugs and decision issues instead of silent fixes. The orchestrator records `git status` before the first dispatch, reviews each diff and its file ownership, checks for holds before it closes an issue, and runs the full project checks at the end. Workers may read `faz-specs/` but cannot edit it. Only the orchestrator updates an active plan and does the plan close-out task. Ordinary Faz sessions do not automatically invoke orchestration.

## Code cleanup planning

`faz-code-cleanup` runs only when explicitly invoked by the user. It assesses dead code, unnecessary files, over-engineering, simplification, comments, Faz and SDD references in code, documentation, test quality, and organization, then prepares evidence-backed Faz work for approval. Without trailing text, it assesses the whole repository. It does not edit project files or start implementation.

For Codex:

```text
$faz-code-cleanup Inspect the installer for obsolete wrappers and low-value tests.
```

For Claude:

```text
/faz-code-cleanup
```

A removal is confirmed only when treelines, a text search, and compiler or linter output agree, and indirect uses (entry points, registration, reflection, configuration, build tags) are checked. Test-only callers do not by themselves prove dead code. Code comments keep only requirement references such as `R07`, never Faz issue IDs. Confirmed findings become `chore` issues grouped by file, with their verification steps. Uncertain candidates stay in the report, and user choices become `decision` issues. Real defects are filed as bugs. The skill stops for approval, and subsequent implementation uses the normal Faz workflow.

## Spec-driven development

`faz-spec-driven` is an optional, explicitly invoked skill for turning a human development brief into tracked specifications, architecture, and an outcome-based plan. It is not part of the normal Faz task loop.

Invoke it with the complete brief, including goals, constraints, architecture ideas, stack preferences, and desired behavior.

For Codex, the installed skill metadata disables implicit invocation. For Claude, the installed skill disables model invocation. In both providers, explicit invocation passes the complete trailing text as the development brief.

Codex invocation:

```text
$faz-spec-driven Add CSV import with validation, audit logging, and a PostgreSQL-backed importer. Keep the existing CLI compatible.
```

Claude invocation:

```text
/faz-spec-driven Add CSV import with validation, audit logging, and a PostgreSQL-backed importer. Keep the existing CLI compatible.
```

The explicit-invocation metadata follows the [OpenAI skill documentation](https://learn.chatgpt.com/docs/build-skills) and [Claude Code skill documentation](https://code.claude.com/docs/en/skills).

The skill writes tracked documents under `faz-specs/`:

```text
faz-specs/
  SPECS.md
  ARCHITECTURE.md
  PLAN01.md
  PLAN02.md
```

`faz-specs/` is always at the Git root. `SPECS.md` holds the scope, a glossary of project terms, the requirements (`R01`), and their acceptance criteria (`AC01`). `ARCHITECTURE.md` holds the components and a Lite-DDD domain model that fits the project size: one line for one domain, or a domain table with dependency rules (domain code does not depend on infrastructure) for several domains. Both documents carry `Status` and `Last approved` headers, and unapproved additions carry a `Proposed in PLANnn` mark. Each numbered plan describes the requested work at a high level and lists how each criterion is verified. A plan's Work outcomes section contains a summary table and detailed `Wxx` subsections with expected results, dependencies, requirement references, and verification references. Outcomes are not fixed Faz tasks: agents choose the issue types, hierarchy, count, dependencies, and any newly discovered bug work.

The skill drafts or revises the documents, asks focused questions when consequential information is missing, and presents the revision for approval. After approval it creates the missing Faz work: one epic for each domain or deliverable, atomic work items with `--plan` and `--work`, decision issues for deferred questions, and one "Close out PLANnn" task. Held issues count as deferred work. It reports readiness and stops. A separate human instruction is required before implementation begins.

Invoke the skill with no arguments to reconcile approved documents against implementation, tests, and related Faz state:

```text
$faz-spec-driven
```

```text
/faz-spec-driven
```

Reconciliation reports behavior outside the approved scope as a discrepancy and proposes changes for approval. It files regressions as bugs and creates other Faz work only after the human agrees. It does not silently redefine specifications. Completion summaries record dated acceptance evidence, not task counts or closed-task status. `.faz/` remains local and ignored; SDD documents in `faz-specs/` are intended to be tracked.

Documents in `faz-specs/` are committed and must not contain Faz issue IDs, including in decisions, revisions, or completion records. The `.faz/` database is local and uncommitted, so those references cannot be resolved by other developers. Keep decisions and evidence in the documents and issue provenance in Faz. Document references such as `PLAN04`, `R01`, and `W01` remain valid.

### Optional plan and work associations

Issues can optionally link to a plan and outcome. This does not change ordinary Faz workflows, and `plan_id` and `work_id` are not unique identifiers. Multiple issues of any type may share either or both values; Faz issue IDs remain the item identities.

Existing initialized databases are upgraded automatically when opened by the new binary. No extra `faz init` is required; uninitialized projects still require initialization.

```bash
faz create "Build CSV parser" --type task --plan PLAN01 --work W01 --description "Parse and validate imported rows"
faz create "Explore shared outcome" --type task --work W1 --description "Work association can be used without a plan"
faz update faz-ab12 --plan PLAN01 --work W01
faz update faz-ab12 --clear-plan
faz update faz-ab12 --clear-work
faz list --plan PLAN01
faz list --work W01
faz list --all --plan PLAN01 --work W01
```

Work filtering is exact: `W1` and `W01` are different values. A work-only query may return items from multiple plans; combine `--plan` and `--work` when selecting a particular outcome. `--clear-plan` and `--clear-work` deliberately remove only the selected association and do not change descendants.

When creating a child, omitted plan/work values inherit from its parent at creation time. Explicit child values override the corresponding parent value. Later parent edits or reparenting do not rewrite existing child associations.

For explicit `--plan` assignment, Faz resolves `PLAN01` to the regular file `faz-specs/PLAN01.md` under the Git root. Path escapes, plan symlinks that escape `faz-specs/`, a specs directory resolving outside the Git root, and non-regular targets are rejected. Once an association is stored, a missing plan file does not prevent normal reads, claims, closures, or other issue lifecycle operations. `faz show` and successful `faz claim` print `SDD Plan` and `SDD Work` only when the corresponding association is present.

## Shell completion

`faz` exposes shell completion through Cobra/Fang:

```bash
faz completion bash
faz completion zsh
faz completion fish
```

## Kanban

`faz kanban` hides closed epics and their tasks by default. Press `c` to show or hide them for the current session. Tasks without an epic remain available, and completed tasks under unfinished epics stay visible. The header shows the current setting.

Use `Tab` / `⇧+Tab` to cycle available epic scopes, `e` to filter by epic, `d` for epic details, and `f` to filter by kind. The epic list follows the closed-epic setting; `c` also works inside that list. If the selected epic becomes hidden or unavailable, the board returns to the aggregate view. The `a` shortcut still selects the aggregate view and is listed in the epic filter.

Use arrows or `hjkl` to move, `Enter` for task details, `r` to refresh, `o` for keybindings, and `q` to quit or close an open modal.

## Hold work

Use a hold to keep an issue that you do not want to work on now, without deleting it.

```bash
faz hold faz-ab12 --reason "waiting for API decision"
faz hold faz-ab12 --reason "new reason"   # changes the reason, keeps the hold date
faz unhold faz-ab12
faz list --held                             # only held issues
faz list --active                           # only issues not on hold
```

- Each command takes one issue ID. The reason is optional.
- A hold on a parent issue also applies to all its children, including children added later. When you unhold the parent, each child keeps only its own hold.
- A child can have its own hold. That hold stays after the parent is unheld. A child that is held only through its parent cannot be unheld alone.
- A hold releases the claim of the issue and of its `in_progress` children. Unhold does not restore claims.
- `faz ready` hides held issues and prints how many it hid. `faz claim` rejects them.
- `faz close` removes the hold. You cannot hold a closed issue.
- Lists show a red `[On Hold]` after the ID and put held issues last. `faz show` and the kanban details show the hold date and reason. `faz info` shows how many open issues are on hold.
- Agents run `faz hold` and `faz unhold` only when the user asks.

## Close work

Use `--reason` to record why an issue is closed: the outcome, the conclusions, and the checks that ran.

```bash
faz close faz-ab12.0 --reason "Implemented address validation. go test ./... passes."
faz close faz-ab12.1 --reason "Duplicate of faz-ab12.0"
faz close faz-ab12.0 --reason "New reason"   # changes the reason, keeps the close date
faz close faz-ab12.2 faz-ab12.3              # several issues, no reason
```

- The reason is optional. With `--reason`, the command takes one issue ID. A blank reason is an error.
- `faz show` and the kanban details show the reason in a `Close reason` block after the description.
- A repeated close keeps the original close date. `faz reopen` and `faz update --status open` remove the reason.
- The bundled skills tell agents to give a reason on every close and not to add closing notes to the description.

## Search project history

Use `faz search` to find why code exists and what was decided or done before. The search reads the existing issues and does not change them.

```bash
faz search monitor refresh interval
faz search claim lease --type decision
faz search '"close reason"'                  # exact phrase in inner double quotes
faz search parser --status closed --limit 5
```

- The search reads the title, description, close reason, and hold reason of all issues, also closed and held issues.
- An issue matches when it contains one or more of the query words. The best matches come first (BM25), and a title match counts more than a match in the other fields.
- The search finds other forms of a word, for example `filters` finds `filter`. Text in inner double quotes matches only that exact phrase.
- Each result shows the ID, type, status, date, and title. The date is the close date for closed issues, else the create date. A second line shows the matched part of the description, close reason, or hold reason, with brackets around the matched words.
- The default limit is 10 results. `--type` and `--status` filter the results. Run `faz show <id>` to read a result.
- The search builds a temporary index for each query. It needs no database change.
- The bundled skills tell agents to search when they need project history and to give the issue ID and date of a result. The skills also tell agents not to store notes or memories in faz.

## Storage model

`faz init` creates:

- `.faz/taskstore.db`
- `.gitignore` (if missing) and ensures `.faz/` is listed

Main schema:

- `issues`: lifecycle, hierarchy (`parent_id`), holds (`held_at`, `hold_reason`), and the close reason (`close_reason`)
- `dependencies`: issue graph (`issue_id` depends on `depends_on_id`)

The database records its schema version. A new faz version upgrades an older database the next time it opens it. An older faz version refuses a database that a newer version upgraded. The hold columns use schema version 2. The close reason column uses schema version 3.

## Core commands

```bash
faz recap
faz install codex
faz install claude
faz install codex --local
faz install claude --local
faz create "Checkout revamp" --type epic --priority 1 --description "Improve checkout"
faz create "Address validation" --type task --priority 1 --parent faz-ab12 --description "Client and server checks"
faz create "Linked work" --type task --plan PLAN01 --work W01 --description "Optional SDD association"
faz list --all --plan PLAN01 --work W01
faz dep add faz-ab12.0 faz-ab12
faz list --status open
faz monitor
faz monitor --claimed
faz monitor --all
faz children faz-ab12
faz ready
faz show faz-ab12.0
faz search claim lease --type decision
faz claim faz-ab12.0
faz close faz-ab12.0 --reason "Implemented and tested"
faz reopen faz-ab12.0
faz hold faz-ab12 --reason "waiting for API decision"
faz unhold faz-ab12
faz info
faz -v
```

## Notes

- `monitor --claimed` shows only claimed (`in_progress`) issues, without parent epics. Closed tasks disappear on refresh.
- Press `q` to quit an interactive monitor immediately, or use Ctrl+C.
- `ready` lists unblocked open non-epic issues that are not actively claimed and not on hold.
- `in_progress` is lease-based and can only be set via `faz claim`.
- `faz claim` is for executable work items. Epics are not claimable.
- If a task is already claimed, `faz claim` returns a non-zero exit code.
- Root IDs use `<project>-xxxx` and child IDs use `<parent>.<n>`.
- Valid types: `epic`, `task`, `bug`, `feature`, `chore`, `decision`.
- Valid statuses: `open`, `in_progress`, `closed`.
- Status symbols in list outputs: `○` open, `◐` in_progress, `✓` closed.
