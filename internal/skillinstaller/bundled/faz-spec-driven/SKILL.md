---
name: faz-spec-driven
description: Explicitly turn a human development brief into specifications, a domain-centered architecture, and an outcome-based plan mirrored in Faz, or reconcile these documents with the code. Use only when the human invokes this skill.
---

# Faz spec-driven development

Use this skill only after an explicit human invocation. Treat all invocation text as one free-form development brief, not as positional arguments. The invocation lets you write `faz-specs/` documents without a Faz task or claim. It does not authorize implementation. In every mode, file identified bugs under the normal Faz rules.

## Documents

Keep the documents in `faz-specs/` at the Git root (`git rev-parse --show-toplevel`), also when you start in a subdirectory.

- `SPECS.md`: project-wide scope, glossary, requirements (`R01`), acceptance criteria (`AC01`), and open questions.
- `ARCHITECTURE.md`: project-wide components, domain model, boundaries, data flow, and decisions.
- `PLANnn.md`: one unit of work. It links requirements to outcomes (`W01`) and to verification. It is not a task manifest.

Start from the templates in [assets](assets/). Keep their headings, header fields, and outcome fields. Also keep the Document maintenance section, the Close-out instructions, and the note under Work outcomes. Replace the other template text with project content, or with `None`. Never write Faz issue IDs in `faz-specs/`.

A new plan gets the highest plan number plus one, with at least two digits. Never rename, renumber, or reuse a `PLANnn`, `Rxx`, `Wxx`, or `ACxx` reference. Mark a removed item as removed.

A new brief normally gets a new plan. Revise an unfinished plan only when the brief clearly changes its work. If this is not clear, ask. Do not edit a plan with `Implementation: Implemented`.

## Domain model

Propose a Lite-DDD design that fits the size of the project. A domain is a business capability with its own terms, rules, and data, like a bounded context in DDD.

- One domain: write one line in the Domain model section of `ARCHITECTURE.md`. Add no domain table, dependency rules, or model patterns.
- Several domains: fill the domain table and the dependency rules of the template.
- Any size: add glossary terms only when a term has a project-specific meaning. Use the glossary terms in requirements, Faz issues, and code names.
- Make a separate domain only where the terms, rules, or data owners differ.
- Organize code by domain first. Use technical layers inside a domain only when the domain is large. Follow the conventions of the stack, and do not impose a directory layout.
- For a project with code, map the domains onto that code. Propose a reorganization only when the brief asks for it. Otherwise, record it as an open question.

When the repository gets more components or services, examine the titles and scope summaries of the shared documents. Scope each rule, constraint, and technology choice to the system or to named components. A choice for one component does not constrain a new component. Name shared contracts explicitly.

## Development brief

1. Read the documents, the relevant code and tests, and the relevant Faz work. Without documents, map the whole project at a high level and examine the requested work in detail. Report overlap with open or held Faz work.
2. Ask focused questions only about consequential gaps: scope, domains and terms, constraints, compatibility, ownership, and acceptance evidence. Investigate before you ask. Use the host question prompt when available. Wait for the answers.
3. Write or revise the documents. Keep observed behavior, approved content, and proposals separate. Keep unrelated content and history.
4. In a `SPECS.md` or `ARCHITECTURE.md` with approved content, mark each unapproved item with `Proposed in PLANnn`. Set `Status: Approved with proposals`. To change approved text, add the new text with this mark below it. Keep the approved text until approval.
5. When you revise an approved plan, add `Revision n awaits approval` to its `Approval` line. The approved revision stays valid for current work.
6. Present the revision for approval. Show the changed files, a short summary of each file, and the domain model. Show the main decisions with their alternatives, and the open questions. Do not paste whole documents. Do not create Faz work for the plan before approval.

## Reconciliation

Use this mode when the invocation has no brief.

1. If `SPECS.md` or `ARCHITECTURE.md` does not exist, draft it from observed behavior and current plans. Mark its content as observed. Copy the requirements and criteria that plans define, with their references. Ask the human for the intended scope, and present the drafts as in Development brief step 6. Do not invent scope. Do not create a plan or Faz work.
2. Otherwise, compare the approved documents with the code, the tests, and the completion records. Also compare them with the linked Faz work: `faz list --all --plan PLANnn`.
3. Report each discrepancy with its evidence and a proposed fix:
   - Behavior outside the approved scope: propose a document change. Never rewrite requirements to make unapproved behavior intended.
   - A regression, or an unmet criterion after its work is closed: file a `bug`. Link it to the plan and outcome only when the plan is not `Implemented`.
   - An approved outcome without linked work, or linked work for a removed outcome: propose the Faz change.
   - A plan header that does not agree with the evidence: propose the correction.
4. Held issues (`[On Hold]`, `faz list --held --plan PLANnn`) are deferred work, not absent or failed work. Report the outcomes that they defer.
5. Keep dated completion history. Separate an approved supersession from a regression. For an `Implemented` plan, propose follow-up work as a new plan or as ordinary Faz work.

Except when you file a bug, change documents or Faz work only after the human agrees. Record each agreed document change as in Approval step 1. If you find no discrepancy, report this and change nothing. Faz counts and leases alone are not a reason to change documents. An absent `.faz/` database does not prove that a plan is not implemented.

## Approval and Faz graph

After the human approves the revision:

1. Record the approval. In the plan, set `Approval: Approved revision n on YYYY-MM-DD`. Add a Review history line that summarizes the approved changes in each document. In `SPECS.md` and `ARCHITECTURE.md`, remove the `Proposed in PLANnn` marks of approved content. Set `Last approved` to the date and plan revision, and set `Status: Approved` when no proposal stays. Keep unapproved proposals and earlier history.
2. Read the Faz work of the plan, with closed and held work, with `faz list --all --plan PLANnn`. Use `faz show <id>` where you need details. A shared plan or work value does not prove duplicate work. After an interrupted run, continue from the issues that exist.
3. Create only the absent work. Copy `PLANnn` and `Wxx` exactly (`W1` and `W01` differ). If `faz` is not available or rejects `--plan` or `--work`, stop and report the blocker. Do not create unlinked work.
   - Epics: one epic with `--plan PLANnn` for each domain or deliverable that has work in this plan. For a small scope, use one epic or none. Reuse an open epic only when it belongs to this plan. Give an epic `--work` only when all its children serve that outcome, because children inherit omitted values.
   - Work items: atomic tasks, features, chores, and bugs with `--work Wxx`, under their domain epic. In each description, name the requirements, the criteria, the owned files, and the checks that prove the work. Parallel items do not edit the same files.
   - Decisions: a `decision` issue for each open question that the human deferred. Block the affected work on it.
   - Close-out: one task "Close out PLANnn" with `--plan PLANnn`. It depends on each epic of the plan, or on each work item when there is no epic. Its description points to the Close-out instructions of the plan.
   - Dependencies: add `faz dep` only for real prerequisites, and state what each blocker provides. An outcome dependency does not block every item of the dependent outcome.
4. Held issues are deferred work. Count them as coverage. Do not claim, recreate, hold, or unhold them. Do not add work under a held parent, because the hold also applies to new children. Ask the human.
5. For a changed or removed outcome, update the linked work when the change is clear. Ask the human before you close or delete work. Do not change claimed work; report it.
6. Use `faz ready` to check that the ready work is sufficient to start. Make sure that each approved outcome has linked work. Report for each outcome the linked, ready, and held issues, and the open decisions. Then stop.

The approval covers the reviewed scope, so do not ask for a separate approval of the Faz graph. It authorizes only preparation. A separate human instruction must start implementation. Task changes and new bugs need no plan revision. A material scope change needs a new approved revision.

## Implementation

Implementation does not use this skill. The Close-out instructions in each plan govern the `Implementation` status, dated evidence, human validation, corrections, and completion.
