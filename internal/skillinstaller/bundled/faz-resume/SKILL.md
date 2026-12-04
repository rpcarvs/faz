---
name: faz-resume
description: Explicitly recover project context from handoff.md and current Git, Faz, and SDD state, with a short project discovery when no handoff exists. Use only when the human invokes this skill.
---

# Faz resume

Use only after explicit human invocation. Treat the text after the skill name as continuation instructions.

Current Git, Faz, and file state shows the present. `handoff.md` and `faz-specs/` are records that can be stale. Use them for intent, decisions, and history, not as proof of the current state.

## Rules

- Keep the resume read-only. Do not create or edit project files, change Faz issues, or change Git state.
- Do not run `git fetch`. Upstream counts show the state of the last fetch.
- Do not start work, SDD, orchestration, or other workflows. Do not recommend work, propose fixes, or ask what to do next.
- Do not run builds or tests. Do not turn checks into a code review or a bug hunt.
- Report suspected bugs in the overview. Do not file them during the resume.
- Do not initialize Faz or Git, install tools, or log in to services. An unavailable check does not stop the resume. Record it for the report.
- The resume needs no Faz issue, claim, or approval.

## Procedure

1. Resolve the root with `git rev-parse --show-toplevel`. Outside Git, use the current directory. Read the project instructions if they are not already in context.
2. Read `<root>/handoff.md` completely. If it is absent, empty, or unreadable, do step 5 instead of step 4. Use the date of its `Snapshot:` line as the handoff time. Without a Snapshot line, use another recorded date or the file modification time.
3. Collect the current state:
   - Git: run `git status --short --branch` and `git log -15 --format='%h %ci %s'`.
   - Pull requests: run `gh pr status`, or the equivalent for the Git host, if the tool is available.
   - Faz: run `faz info`, `faz ready`, `faz list --status in_progress`, and `faz list --held`. Run `faz show <id>` for each issue that the handoff records as open, claimed, held, or next.
   - SDD: if `faz-specs/` exists, read the `Approval:` and `Implementation:` lines of each plan. For a plan that is not `Implemented`, run `faz list --plan <plan-id>`. Read other `faz-specs/` content only when the handoff or a Faz issue refers to it.
4. Handoff mode: compare the handoff with the current state. Check the objective, pause point, Git changes, later commits, pull requests, recorded issues, claims, holds, and plan status. If the Snapshot line records a HEAD commit, list the later commits with `git log --oneline <hash>..HEAD`. For a change that the handoff records as uncommitted, find its last commit with `git log --oneline -1 -- <path>`.
5. Discovery mode: without a handoff, build a compact project picture. Read the introduction of `README.md` and the scope sections in `faz-specs/`. Read the root manifest and build files, such as `go.mod`, `package.json`, `pyproject.toml`, `Cargo.toml`, `Makefile`, or `justfile`. For Go, Python, or Rust code, follow the treelines workflow up to `treelines overview`, if treelines is available. Do not read other source files. Stop when you can state the purpose, stack, layout, build and test commands, and current work.

## Report

Write a short overview in this form. Omit lines without content.

```text
Resume: <root>; handoff <time and its source> | no handoff
Project: <purpose and stack>
Recorded: <objective and pause point>
Git: <branch, upstream, worktree, later commits, pull requests>
Faz: <open, in progress, ready, held; recorded issues>
SDD: <plan: Approval, Implementation>
Differences:
- Recorded: <claim>. Current: <fact> (<command or path>).
Not checked: <check and reason>
```

Report only differences that affect continuation. Describe them neutrally. If the evidence does not show which record is correct, say so.

With no continuation instructions, stop after the report. With instructions, finish the report first. Then do the requested work under the normal project and Faz rules. Recorded next steps do not authorize implementation.
