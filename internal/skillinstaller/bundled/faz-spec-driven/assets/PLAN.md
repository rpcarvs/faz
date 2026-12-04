# PLANnn: Short plan title

Approval: Revision 1 awaits approval
Implementation: Not started
Revision: 1

## Document maintenance

Keep this section. Do not write Faz issue IDs in this document, also not in
decisions, revisions, reviews, or completion records. This document is
committed, and other developers do not have the local `.faz/` database.
Write decisions, rationale, dates, approvals, and verification evidence here.
References such as PLAN04, R01, W01, and AC01 are valid. Keep issue
provenance and task mappings in Faz.

## Purpose and scope

State the approved problem, the intended result, and the boundaries.

## Scope exclusions

List excluded behavior, deferred work, and assumptions that need a separate approval.

## Completion summary

### Close-out instructions

Keep these instructions. The agent that implements the plan follows them without the SDD skill. Under orchestration, only the orchestrator edits this plan. Do not change approved requirements when you record progress.

1. When authorized implementation starts, set `Implementation: In progress`.
2. Record dated evidence for each outcome under Completion records, also partial results and open checks. Closed Faz issues do not prove completion. Do not copy Faz task lists or counts.
3. Held Faz work is deferred. Its outcome stays unverified until the work is done or an approved revision removes it from this plan.
4. A human check is necessary when a criterion asks for it, or when you find that a human must test or confirm a result. Record what the human must check and why. Set `Implementation: Awaiting human validation` and ask the human. The check then gates completion.
5. If the human reports a failure, record it and set `Implementation: In progress`. Create or reopen Faz work for this plan and outcome. Correct the defect, verify again, and ask for the check again. Keep the earlier evidence. A correction of approved behavior needs no scope revision. A changed requirement needs an approved revision of this plan.
6. When all applicable criteria pass and the human confirmed each requested check, record dated whole-plan evidence and the confirmation. Then set `Implementation: Implemented YYYY-MM-DD` and report completion. A clear confirmation such as "it works" covers only the requested checks. Without a requested check, agent verification is sufficient.
7. `Approval` and `Revision` record document approval, not implementation results. After `Implemented`, this plan is a historical record. Do not reopen or edit it for new issues or reconciliation results. Use a new SDD plan or ordinary Faz work.

### Completion records

Record for each outcome the date, the evidence, the open criteria, and the human checks with their results.

## Requirements

- R01: Summary of the `SPECS.md` requirement that this plan addresses.

## Work outcomes

Keep this note. Wxx entries are outcomes, not Faz task slots. Agents choose the issue types, hierarchy, count, and dependencies, and can add bugs or other work. Outcome dependencies are real prerequisites, not an order. Independent parts of dependent outcomes can proceed in parallel. Keep the table and the outcome subsections consistent.

| Outcome | Depends on | Requirements |
| --- | --- | --- |
| [W01: Short outcome title](#w01-short-outcome-title) | None | R01 |

### W01 Short outcome title

Describe the outcome and its boundaries. Do not name Faz issues, issue types, counts, or epics.

Expected result: State the observable result when this outcome is complete.

Depends on: None

Requirements: R01

Verification: AC01

## Code boundaries

- Domain or component: the outcomes that change it, its modules or paths, and the shared files or resources that limit parallel work. These are guidance, not a ban on a justified refactor.

## Acceptance and verification

- AC01 (short criterion from `SPECS.md`): the test, command, inspection, or human check that proves it. For a human check, state what the human must confirm.

## Review history

- Revision 1: YYYY-MM-DD, draft prepared. Awaits approval.
