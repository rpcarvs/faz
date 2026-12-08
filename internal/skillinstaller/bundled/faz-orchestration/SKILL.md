---
name: faz-orchestration
description: Explicitly orchestrate subagents to implement existing Faz tasks, supervise verification, and close out approved work, with or without SDD documents. Use only when the human invokes this skill.
---

# Faz orchestration

The user invocation approves implementation of the selected Faz scope, not new tasks or requirements. Treat text after the skill name as instructions and scope. User instructions override the defaults in this skill. Ask before you act on a request that changes the scope.

You are the orchestrator. You dispatch ready issues to worker subagents, review each result, accept or return it, and close accepted issues. SDD is optional; do not invoke the SDD skill. Follow the normal Faz rules where this skill does not replace them.

## Establish scope and readiness

1. Read the current Faz state with `faz info`, `faz ready`, `faz list`, and `faz show <id>`. Do not use earlier chat context as the state. For a plan, use `faz list --plan <PLANnn>`.
2. Apply the scope that the user selects. If the user selects none and the ready work belongs to unrelated workstreams, ask which scope to run. Do not add other ready work or newly filed issues to the scope.
3. If the scope has no open non-epic issues, stop and ask the user to prepare tasks and dependencies. An empty `faz ready` does not prove this: work can be blocked, claimed, or on hold. Report an unreadable Faz store as an error.
4. Skip issues on hold (`[On Hold]`, directly or through the parent) and `decision` issues, which need the user. Hold or unhold issues only when the user asks.
5. Read the project instructions. For SDD-linked work, read the plan and the needed specifications. Do not start work for a plan that is not approved or for requirements that conflict.
6. Make sure that you can start subagents. If you cannot, report it and stop. Do not implement the work alone.
7. Record `git status --short` as the baseline before the first dispatch.

## Delegate and supervise

Use at most 10 workers at a time, or the user's limit, within the capacity of the environment. This is a ceiling, not a target. Assume that all workers share one worktree. Dispatch independent ready issues at the same time. Never give two active workers the same file or the same shared resource. Serialize that work, or move the ownership after the first worker finishes.

If a blocker seems unnecessary, report the dependency and the proposed fix to the user; do not bypass it. Use the worker agent type of the environment, if one exists. Set worker model or effort only when the user asks.

Workers do not inherit skills or this conversation. Give each worker one non-epic issue in a brief based on this template. The brief replaces the general Faz lifecycle for the worker.

```text
Issue: <id>, approved for implementation.
Claim: run `faz claim <id> --ttl <time for work and review, for example 2h>` before you edit. If the claim fails, stop and report.
Outcome: <expected result and acceptance checks>.
Owned files: <paths>. Edit only these files. Other workers own: <paths>.
Context: <project instructions, plan and specification sections, paths to read>.
Verify: <targeted commands for this change>.
Rules:
- Do not close Faz issues or claim other issues. Do not spawn agents.
- Do not edit `faz-specs/`. You can read it.
- Do not run Git commands that change history or discard changes: commit, push, merge, rebase, stash, checkout, restore, reset, clean.
- Keep the changes that the user or other workers made.
- Fix defects in your own change, inside your files. File other bugs in Faz; do not fix them.
- Report failures in files that other workers own; they can come from unfinished work.
- For a decision, file a `decision` issue, stop that part, and report it.
- When you are not sure, stop that part and report it. Do the same for a scope change or an edit to other files.
Report: changed files, verification results, filed issue IDs, risks, and blockers.
```

Do not dispatch an issue twice; an expired claim does not prove that its worker stopped. If a worker stops without a usable result, inspect its files. Release the claim with `faz update <id> --status open` before a new worker takes the issue. Describe the partial work in the new brief. Report a second failure to the user.

## Decisions and conflicts

Routine implementation choices within approved requirements are allowed. The orchestrator and the workers do not change requirements, architecture, constraints, or the agreed direction without the user.

Make sure that Faz records each reported decision or conflict with enough context for the user. Link each blocked issue to it with `faz dep add <blocked-id> <decision-id>`. Stop the affected work and continue the independent work.

## Review and close out

1. Read the diff of the owned files. Use `git status --short` and the baseline to confirm that every changed file has an owner. A worker report alone is not evidence.
2. Compare the change with the issue and run the checks that cover it. Return defects to the same worker when possible, with exact findings.
3. Before you close an issue, run `faz show <id>`. Do not close an issue on hold, because `faz close` removes the hold; report it.
4. Close accepted issues with `faz close <id> --reason "..."`, then the epics whose children are all closed. Write the reason from your own review and checks, not from the worker report alone. Give the outcome, the checks that passed, and the filed follow-up issues. For an epic, summarize its children. Do not add closing notes to the description with `faz update`. Run `faz ready` and dispatch newly ready work in the scope.
5. When no work in the scope can continue, run the full project checks (build, tests, linters) on the combined changes. For each failure, reopen the responsible issue, or file a bug and report it.
6. For SDD-linked work, only the orchestrator edits the plan. Do a `Close out PLANnn` task yourself; do not give it to a worker. Follow the close-out instructions in its Completion summary. Do not write Faz issue IDs in `faz-specs/`. A closed task does not complete an outcome or the plan. Do not change approved requirements, architecture, or an `Implemented` plan.
7. Stop when the scope is complete or the work that is left needs the user or an external action. Report closed issues, verification, open human validation, held and blocked work, and recorded bugs and decisions. Do not report success when verification is incomplete or a required confirmation is not done.
