---
name: faz-code-cleanup
description: Explicitly assess dead code, over-engineering, unnecessary files, excess comments and documentation, and low-value tests, then prepare evidence-backed Faz cleanup work for approval. Use only when the human invokes this skill.
---

# Faz code cleanup

Use only after explicit human invocation. Do not start it from another skill or workflow. Treat the trailing text as the scope and constraints, such as paths, categories, or a Git range. With no trailing text, assess the whole repository.

The invocation authorizes inspection and Faz issues only. Do not edit, delete, or format project files. Propose only changes that keep the behavior. Prefer removal over new abstractions. Do not propose architectural rewrites.

## Context

1. Read the project instructions, `handoff.md`, and the related `faz-specs/` documents if they exist. Check their statements against the code.
2. Use treelines before you read Go, Python, or Rust source: index and wait, overview, then targeted queries.
3. Find related issues with `faz list` and `faz list --all --type decision`. Do not duplicate open or held issues. Do not reverse closed decisions.
4. Skip generated, vendored, and tool-managed content, such as the managed Faz block in `AGENTS.md`. Skip files that Git ignores, such as `handoff.md` and `.faz/`.

## Categories

Each item gives the signals, then the proposed action.

- Dead code: unused code, flags, settings, and dependencies; lint suppressions that hide them; leftover debug output. Remove them.
- Unnecessary files: tracked or untracked files that nothing builds, imports, tests, or documents. Examples are agent reports, scratch scripts, logs, backups, OS metadata, and generated files without a generator. Remove them, and ignore the files that tools create again.
- Over-engineering: abstractions with one implementation and no test double, factories for one type, options that no caller changes, pass-through layers, and unused extension points. Replace them with the direct form.
- Simplification: duplicate logic for one rule, custom code that the standard library or a project helper replaces, and parameters that always get the same value. Keep one implementation, and remove constant parameters. Merge similar blocks only when they implement the same rule.
- Comments: comments that repeat the code, tell history or task status, or contradict the code; commented-out code; stale TODOs. Remove or shorten them. Keep rationale, constraints, non-obvious behavior, tool directives, legal notices, and the doc comments that the project or language requires.
- Faz and SDD references: Faz issue IDs, such as `<prefix>-a1b2` or `<prefix>-a1b2.3`, in code, comments, and committed documents. Replace each ID with the facts that a reader needs, or remove it. Example IDs in help text or test data are not findings. In comments, keep only SDD requirement references, such as `R07`, and only next to the rule that they explain.
- Documentation: statements that contradict the code or the `--help` output, repeated or narrative text, and text about removed features. Make the text short and direct, with one source for each fact. For approved `faz-specs/` content, report contradictions for SDD reconciliation.
- Tests: tests that no realistic defect can make fail, such as tests without assertions, tests of mock setup, checks of documentation prose, and duplicates. Checks of user-visible output test behavior. Remove the test, merge duplicates into one parametrized test, or rewrite the test to check behavior.
- Organization: modules that mix unrelated responsibilities or add needless coupling. Record a simple domain structure as a `decision` issue. Respect the language conventions. Do not add DDD layers for conformity.

## Removal evidence

Mark a finding as confirmed only when these checks pass. Otherwise, mark it as a candidate.

- Combine treelines queries, a text search for the name, and compiler or linter output. Each source misses some uses. Treelines can miss calls inside closures and calls through interfaces. Linters often skip exported names and count test calls as uses.
- Check entry points, public API, registration and decorators, reflection, serialization, templates, configuration, and build tags. For files, also check CI and tool conventions.
- Test-only use does not prove dead code. Public API and test helpers can have no production callers. For other code with only test callers, propose removal of the code and those tests. Keep useful coverage on the active code path.
- Unused code can show a bug: the code must run, but nothing calls it. Check the specs, open issues, and `git log -S <name>`.
- For each test removal, name the protection that disappears and the test that keeps it. A green test run alone does not prove that a removal is safe.

Use these tools if they are installed. Do not use their fix modes.

- Go: `golangci-lint run`, `go mod tidy -diff`, and `deadcode ./...` against `deadcode -test ./...` for test-only code.
- Python: `ruff check --select F401,F841,ERA001,T10,T20`, `vulture`, and `deptry`.
- Rust: `cargo clippy` and `cargo machete`.

## Faz work

1. Record each finding with its location, evidence, change, benefit, risk, and verification. Do not invent findings.
2. File real defects as `bug` issues, not as cleanup.
3. Prepare confirmed findings as `chore` issues under the Faz task rules. Group them by file or module, so that two chores do not edit the same file.
4. In each chore, state the verification: build, tests, linters, and a new text search for each removed name.
5. Do not create chores for candidates. Record a `decision` issue when the user must choose, for example about public API or compatibility.
6. Report the findings in order of benefit, with their issue IDs. Report the checks that you ran, the limits of the inspection, and the open decisions.
7. Stop for approval. Do not claim issues or start the cleanup.

If Faz is not available, report the findings only.
