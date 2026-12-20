# WORKFLOW.md

## 1. Purpose and Scope

This document defines the operational workflow for the KFCIS Mobile App ATM Koperasi project when work is performed by the developer with ChatGPT and Codex.

It applies to task preparation, implementation, testing, review, documentation synchronization, Git operations, and handover. It does not replace the Master Project Development Roadmap, approved requirements, architecture specifications, or `CODING_STANDARDS.md`.

## 2. Roles and Responsibilities

### ChatGPT
- Analyze requirements, dependencies, technical options, risks, and acceptance criteria.
- Prepare clear, bounded implementation instructions for Codex.
- Identify conflicts and missing decisions.
- Never assume work is complete without evidence or user confirmation.

### Codex
- Inspect the actual repository and relevant documents.
- Implement only the approved task scope.
- Add/update tests and run applicable quality checks.
- Synchronize affected documentation within the approved task.
- Report changes, commands, results, failures, skips, and unresolved items.
- Never make unilateral business-rule, scope, or architecture decisions.

### Developer / User
- Approve scope, decisions, and implementation direction.
- Review and accept Codex output.
- Decide whether and when to commit, push, merge, or release.
- Control repository and production-impacting actions.

## 3. Task Preparation

Before implementation:

1. Locate the task in the current Master Project Development Roadmap.
2. Confirm Task ID, status, priority, dependency, deliverable, and acceptance criteria.
3. Read the relevant PRD/FRD, technical specifications, Handover Summary, and coding standards.
4. Check whether any relevant decision is Proposed or Pending Investigation.
5. Inspect the repository path, current branch, Git status, and existing uncommitted changes.
6. Confirm the actual files and implementation state; do not assume the planned structure exists.
7. Define the permitted scope, files likely affected, tests, and expected output.

Do not start a task whose dependency is incomplete or whose required decision is unresolved. Raise the issue and wait for direction.

## 4. Implementation Workflow

Use this sequence:

1. Understand the task, source documents, dependency, and acceptance criteria.
2. Inspect existing code and tests before editing.
3. Present a concise plan for non-trivial changes.
4. Implement only the agreed scope.
5. Add or update tests for changed behavior.
6. Run relevant formatting, static analysis, lint, test, build, and security checks.
7. Review the diff for unintended changes, secrets, unsafe database access, and scope creep.
8. Update affected canonical documentation.
9. Prepare a completion report and wait for developer/user review.

Preserve unrelated changes. Do not delete, rename, overwrite, or reformat unrelated files without a clear reason and approval where required.

## 5. Git Branch Workflow

The approved branch flow is:

```text
feature/*  ->  develop  ->  release/*  ->  main
                         release/* -> develop (merge back)
```

- `feature/*` is used for task/feature implementation.
- `fix/*` may be used for focused fixes according to repository practice.
- `develop` is the integration branch.
- `release/*` is the release/staging preparation branch.
- `main` is the production branch.

This describes the approved strategy; it does not prove that every branch currently exists. Inspect the actual repository before using a branch. Do not change the branch strategy without approval.

## 6. Code Review and Approval

The developer/user reviews the implementation and Codex report before accepting the task output.

Review at minimum:

- Scope and acceptance criteria.
- Correctness against canonical requirements/specifications.
- Business-rule and database read-only compliance.
- Security, privacy, and member data ownership.
- Tests and quality-check evidence.
- Unintended changes and documentation consistency.
- Pending or unresolved items.

Codex must not declare a task accepted on behalf of the developer/user. If review identifies a defect, return it for correction and retesting.

## 7. Commit and Push Procedure

Commit, push, merge, tag, and release operations require explicit user approval.

Before an approved commit/push:

1. Confirm the intended branch and remote.
2. Review `git status` and the complete diff.
3. Confirm no secrets, local-only configuration, generated artifacts, or unrelated changes are included.
4. Run the required checks.
5. Summarize the exact changes and proposed Git action.
6. Execute only the action explicitly approved.

Never commit or push automatically at the end of implementation. Never alter remotes, GitHub permissions/settings, branch protection, production configuration, or release state without explicit approval.

## 8. Documentation Synchronization

When an approved change affects project behavior or technical decisions:

- Update the existing canonical document rather than creating a duplicate, patch, or addendum when practical.
- Update `openapi.yaml` when an approved API contract change requires it.
- Update architecture, database, business-rule, security, UI/UX, testing, README, or coding-standard documentation as applicable.
- Keep task status and deliverable references aligned with the Roadmap.
- Record important decisions and progress in the Project Handover Summary.
- Update the Documentation Baseline Manifest when the active baseline/version set changes.
- Preserve historical records and version/revision history.

For parent tasks with multiple subtasks, follow the user's project rule to synchronize the Roadmap once after all subtasks of that parent task are complete, unless the user directs otherwise.

## 9. Exception and Escalation

Stop the affected work and ask the user when:

- A required business rule or acceptance criterion is missing.
- Canonical documents conflict.
- A Proposed or Pending Investigation item would need to be treated as confirmed.
- A request changes scope, architecture, database schema, API contract, or security policy.
- A change could write to the five operational tables.
- Required credentials, environment values, or external configuration are unavailable.
- A dependency is incomplete or a test cannot be safely performed.

The escalation report must identify the Task ID, affected document/section or file, the precise issue, impact, and the decision needed. Do not silently guess or implement a workaround.

## 10. Completion and Handover

A task completion report must state:

- Task ID and deliverable.
- Files created/changed.
- Material changes and rationale.
- Tests/checks/commands actually run and results.
- Failed, skipped, or unrun checks.
- Remaining Pending Investigation items and risks.
- Documentation synchronized.
- Any actions still requiring user approval.

Mark a task Completed only according to the agreed acceptance criteria and the user's project status-confirmation process. Do not imply implementation or verification beyond the evidence available.

Before handing work to the next task, confirm that dependencies, deliverables, decisions, and Roadmap status are clear. Do not perform commit/push unless separately approved.
