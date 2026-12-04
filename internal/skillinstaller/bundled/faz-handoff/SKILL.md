---
name: faz-handoff
description: Explicitly write handoff.md, a short snapshot of the project and the current session for the next agent. Use only when the human invokes this skill.
---

# Faz handoff

Use only after explicit human invocation. Write `handoff.md` so that the next agent can continue without this conversation or a full read of the project.

Treat trailing text as instructions about emphasis, scope, or omissions. It does not change facts, required sections, or write rules.

The invocation authorizes only changes to `handoff.md` and its local Git exclude entry. It needs no Faz issue, claim, or approval.

## Collect facts

1. Work in the Git root from `git rev-parse --show-toplevel`. Outside Git, work in the current directory. Run all commands there.
2. Read the earlier `handoff.md`, if any, and the instruction files, such as `AGENTS.md` and `CLAUDE.md`.
3. Get the Git state with `git status --short --branch` and `git rev-parse --short HEAD`. If `git ls-files -- handoff.md` prints the path, Git tracks the file.
4. If the project uses Faz, run `faz list` and `faz show <id>` for related issues. Read the related `faz-specs/` plan, if any. Do not initialize Faz or SDD for a handoff.
5. Use the conversation for intent, decisions, and the pause point. Verify each repository fact with a focused read-only check.

## Content rules

- Write for coding agents in ASD-STE100 Simplified Technical English: short declarative sentences and bullets, active voice, one word for one meaning. Do not write narrative, filler, or repetition.
- Use exact paths, symbols, commands, and error messages.
- Keep the file under 800 words. Check the count with `wc -w handoff.md`.
- Do not copy text from instruction files, because the next agent loads them. Refer to them by path.
- For other documents, write a one-line summary and the path. Do not quote paragraphs.
- Omit older history, because Git and Faz record completed work. Omit how you wrote the handoff.
- Do not claim checks that you did not run.
- Faz issue IDs are allowed, because `handoff.md` is local and not committed. If Git tracks the file, omit them.
- Do not write secrets, credentials, system instructions, or private reasoning.

## Document structure

Rewrite the whole file. You can keep the `Project` section of an earlier handoff after you verify it. Keep other earlier items only when they are still true and necessary.

```markdown
# Agent Handoff

Snapshot: <YYYY-MM-DD>, branch `<branch>`, HEAD `<short-hash>`, worktree <clean | N changed paths>.

## Project

## Current State

## Decisions

## Remaining Work
```

- `Project`: durable knowledge. The purpose in one or two sentences. The stack, the layout with entry points, and the build, test, and lint commands. Gotchas that cost time and that no instruction file records. The instruction files and key documents.
- `Current State`: session facts. The objective, and the latest completed work and findings, with evidence. Work in progress with claims and uncommitted paths. Related Faz issues with type, status, and hold state. The SDD plan status. Checks not run and other uncertainty.
- `Decisions`: decisions with a short rationale. Each approval and its scope, for example documents only or implementation. User requirements that no instruction file records. Rejected approaches and deferred topics.
- `Remaining Work`: the pause point and the next action. Blockers, open decisions for the user, and approvals that the work still needs.

Write `None` in a section that has no content.

## Keep the handoff untracked

In a Git worktree:

1. Get the exclude file path with `git rev-parse --git-path info/exclude`.
2. If the exclude file does not contain the line `/handoff.md`, add it. Keep all other lines. Do not change a tracked `.gitignore`.
3. Verify with `git check-ignore --no-index handoff.md`.
4. If Git tracks `handoff.md`, report that the exclusion does not untrack it. Do not remove it from the index without separate approval. Never delete the file.
5. Do not stage, commit, or change Git history.

If you cannot write to the exclude file, ask for permission. Do not skip the exclusion silently.

## Completion report

Check the file against this skill before you report. Report the path, the word count, and whether you replaced an earlier handoff. Report the exclusion result: added, already present, or not applicable. Report a tracked `handoff.md` or a permission problem.
