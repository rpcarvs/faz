# Project architecture

Status: Draft
Last approved: None

## Document maintenance

Keep this section. Do not write Faz issue IDs in this document, also not in
decisions, revisions, reviews, or completion records. This document is
committed, and other developers do not have the local `.faz/` database.
Write decisions, rationale, dates, approvals, and verification evidence here.
References such as PLAN04, R01, W01, and AC01 are valid. Keep issue
provenance and task mappings in Faz.

## System overview

Describe the main components and their responsibilities, at a level that fits the project.

Scope stack, deployment, versions, access policy, and frontend documents to the system or to named components. Name shared contracts. A choice for one component does not apply to a new component.

## Domain model

For one domain, write one line: the domain, its responsibility, and its code location. For several domains, use the table, the dependency rules, and the model patterns. For a project with code, describe the observed domains and rules, and mark each change as proposed.

| Domain | Responsibility | Owns | Code location |
| --- | --- | --- | --- |
| Name | The business capability | The data and rules that only this domain changes | Modules or paths |

Dependency rules:

- Domain code does not depend on infrastructure. Adapters for databases, HTTP, CLI frameworks, files, and external services depend on the domain.
- A domain uses another domain only through its public interface or a named contract.

Model patterns: name each aggregate, entity, or value object that protects an invariant or an identity, with its domain. Write None when no pattern helps.

## Current architecture

Record the relevant boundaries, data flow, persistence, integrations, and constraints. Mark observations as observed.

## Proposed architecture

Describe the approved or proposed changes for the current plan. Explain interfaces, ownership, errors, compatibility, and operational consequences where they matter.

## Decisions and tradeoffs

Record material choices, their rationale, and the alternatives. Mark each unresolved choice as open.

## Verification implications

List the architecture tests, migrations, compatibility checks, or operational checks that the plan needs.
