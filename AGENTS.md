# AGENTS.md

## 1. Project Overview

This repository contains the **Mobile App ATM Koperasi** project for KFCIS. These instructions apply to Codex and other AI coding agents working in this repository.

The application replaces the information-terminal function previously provided by Computer 2. It is an information channel for cooperative members, not a financial transaction channel.

Follow the current Project Development Roadmap, approved project documents, task-specific specifications, and this repository's actual state. Do not assume that a planned component, directory, configuration, database object, or implementation already exists.

## 2. Project Purpose and Technology

### Purpose and scope

The application provides members with approved information and account-access functions, including savings, savings mutations, loans, installments, and account management according to the approved PRD/FRDs and UI/UX specifications.

The application must not initiate financial transactions such as deposits, withdrawals, loan applications/disbursements, or installment payments.

### Technology baseline

- Mobile application: Flutter / Dart; Android is the initial platform.
- Backend: Go REST API.
- Database: Microsoft SQL Server.
- Communication: HTTPS and REST/JSON.
- External access: Cloudflare Tunnel to the Go API.
- Backend architecture: Pragmatic Layered Architecture.
- Repository: GitHub monorepo.
- Development tools: Visual Studio Code and Codex.

Flutter must communicate only with the Go API. It must never connect directly to SQL Server. Do not change the approved language, framework, database, architecture, or integration pattern without explicit user approval.

## 3. Repository Structure

The approved repository root is:

```text
docs/
backend/
mobile/
testing/
AGENTS.md
WORKFLOW.md
CODING_STANDARDS.md
.agents/
  skills/
```

The documentation structure is organized under `docs/` for project, requirements, architecture, database, business rules, API, UI/UX, security, testing, and decisions. Backend source belongs under `backend/`; Flutter source belongs under `mobile/`; cross-component test artifacts belong under `testing/`.

The detailed internal layout of `backend/` and `mobile/lib/` follows their approved architecture specifications and task deliverables. Do not create or assume directories merely because they appear in a planned structure. Inspect the actual workspace first and follow the applicable canonical specification.

Codex must preserve the approved naming conventions in `CODING_STANDARDS.md`. Do not restructure the repository without explaining the need and obtaining approval.

## 4. Mandatory Business Rules

- Member identity is based on NIK. Login accepts NIK or the registered email, subject to the authentication specifications.
- `dbo.dbAnggota.Status = 1` means Active; `Status = 2` means Inactive. Only active members may complete activation and use the application, subject to backend validation.
- Email is managed by Pengurus. Members cannot change their registered email. Duplicate email is rejected during Mobile App activation.
- The application is not a financial transaction channel.
- Only features confirmed as In-Scope may be implemented. A Proposed feature is not automatically in scope. Pending Investigation items must remain unresolved until an authorized decision is recorded.
- The four savings types are Simpanan Pokok, Simpanan Wajib, Simpanan Sukarela, and Simpanan Sukarela 2 (SimSuk2). Do not combine SimSuk2 with SimSuk.
- `dbo.dbAnggota` is member master/template data, not the transaction source for savings aggregation. `dbo.dbKoperasi` stores savings transactions; each row represents a transaction amount, not an accumulated balance.
- Follow the task-specific approved query specification. A general rule must not override an explicit task-specific exception. For example, apply the exact filtering behavior specified by the relevant query specification rather than assuming one universal posting filter.
- Loan and installment eligibility, status interpretation, and financial formulas must follow approved task-specific specifications. Do not invent loan-active rules, paid-status rules, remaining-principal formulas, early/partial-payment behavior, or schedule logic.
- Authentication and session behavior must follow the approved FRD and security specifications. Fingerprint authentication does not bypass backend validation.
- Cache is temporary and account/session isolated. Do not present cached information as current data when the backend cannot validate freshness. Follow the approved offline and session-expiry behavior.
- Partial API success must preserve successfully loaded components and clearly represent failed components as specified. Never expose internal technical errors to members.

When sources conflict, use the approved document hierarchy in Section 10 and stop if the conflict cannot be resolved safely.

## 5. Database Access Rules

### Operational tables — read-only

The five approved operational tables are:

- `dbo.dbAnggota`
- `dbo.dbKoperasi`
- `dbo.dbPinjaman`
- `dbo.dbCicilan`
- `dbo.cbJenisTransaksi`

Application behavior remains read-only for these tables: do not perform `INSERT`, `UPDATE`, `DELETE`, or `MERGE` against them, and do not modify them through stored procedures, triggers, migrations, scripts, jobs, or indirect side effects. **Owner-approved Development credential exception (2026-12-25):** the SQL Server account used by the Development environment may have `INSERT`, `UPDATE`, `DELETE`, `CONTROL`, and `ALTER` privileges on these five operational tables. This is an environment-account privilege decision, not authorization for application code to write or alter operational data. It does not authorize the same privileges in Production. Record and review effective privileges separately from application behavior. Do not add operational tables or relationships without approval.

### Internal account/authentication tables

The approved account/authentication design references:

- `dbo.tbl_account`
- `dbo.tbl_account_activation`
- `dbo.tbl_account_otp`
- `dbo.tbl_account_device`
- `dbo.tbl_account_session`

A table's presence in the design does not prove that it exists in a database or that a corresponding operation has been implemented. Check the approved schema/task and actual environment before relying on it.

### Access path and query requirements

- Flutter accesses data only through the Go REST API.
- Only the backend connects to SQL Server.
- Use `database/sql` and the approved driver/configuration.
- Use parameterized SQL; never concatenate untrusted input into SQL.
- Use context-aware database operations, handle query errors, close rows, and check `rows.Err()`.
- Use explicit handling for nullable database values.
- Apply least-privilege database credentials. The Development account has the narrow owner-approved exception recorded above; Production operational-data credentials remain read-only absent a separate decision.
- Do not expose SQL Server directly to the Internet. Cloudflare Tunnel forwards to the Go API, not to SQL Server.
- Do not hardcode credentials or secrets. Use approved environment/secret configuration.
- Per keputusan Project Owner 2026-12-25, `DB_TRUST_SERVER_CERTIFICATE=true` digunakan pada Development dan Production; konfigurasi Production harus menetapkan variabel ini secara eksplisit.
- Do not convert database errors into empty or zero-valued business results.

## 6. Security and Data Protection

- Treat member data, NIK, email, credentials, passwords, OTPs, access/refresh tokens, and session identifiers as sensitive.
- Never log passwords, OTP values, tokens, database credentials, or unnecessary personal data.
- Derive the authenticated member identity from the validated access token/session. Do not trust a client-supplied member ID as authorization authority.
- Enforce member ownership on every member-specific resource and prevent IDOR/insecure direct object reference vulnerabilities.
- Isolate cached data by account/session and clear it on logout, account change, session expiry/revocation, or inactive-member handling as specified.
- Return controlled, non-sensitive errors. Never expose raw SQL, connection strings, stack traces, internal paths, or secrets to clients.
- Use synthetic, mock, stub, or isolated test data for tests. Never mutate production operational data.
- If a requested change would weaken these controls or permit operational-table writes, stop and ask for explicit direction; do not create a workaround.

## 7. Coding, Testing, and Documentation

Follow `CODING_STANDARDS.md` and the relevant architecture/API/UI specifications.

### Go

Use the approved Go conventions, Pragmatic Layered Architecture, context-aware operations, structured logging, parameterized database access, and error-handling rules. Run applicable checks, including `gofmt`, `goimports`, `go vet`, `golangci-lint`, `govulncheck`, unit tests, and `go test -race`, as available and relevant.

### Flutter

Use the approved feature-first architecture, Riverpod, `go_router`, and Dio through the centralized API Client. Keep DTOs separate from Domain Entities. Run applicable `dart format`, `flutter analyze`, `flutter_test`, and `integration_test` checks.

### Testing

- Understand the impact and acceptance criteria before editing.
- Add or update tests for changed behavior. Do not weaken or delete tests merely to make a change pass.
- Test business and financial logic against approved specifications.
- Financial calculations must not use `float32` or `float64` arithmetic. Do not invent formulas or tolerances. Validate relevant calculations against the existing MS Access application using the approved validation procedure.
- Report every check that failed, was skipped, or was not run. Never claim a test/build/security check passed unless it actually ran and passed.
- The 80% testable production-code coverage target and critical-path testing requirements are defined in `CODING_STANDARDS.md` and applicable task specifications.

### Documentation

Update affected canonical documentation in the same change when behavior, architecture, API, configuration, setup, testing, or business rules change. Keep `openapi.yaml`, README files, architecture/specification documents, and relevant code comments consistent where applicable. Do not create duplicate documents when a canonical document should be updated.

Comments should explain why, not restate obvious code. Keep source identifiers/comments in English and project/business documentation in Indonesian where specified by the project standards.

## 8. General Instructions for Codex

Before changing files:

1. Read the task instruction, acceptance criteria, dependencies, and relevant canonical documents.
2. Inspect the actual workspace, repository status, current branch, and uncommitted changes.
3. Identify the files and behavior in scope.
4. Prepare a short implementation plan when the task is non-trivial.
5. Preserve unrelated user changes and avoid out-of-scope edits.

During implementation:

- Make only changes required by the approved task.
- Do not invent business rules, credentials, environment values, schemas, API behavior, or configuration.
- Do not overwrite or delete unrelated files.
- Do not create duplicate documentation or unrequested automation/scripts.
- Stop and ask when a requirement is missing, ambiguous, contradictory, or would alter an approved decision.

After implementation, report:

- Files changed.
- Summary and reason for each material change.
- Commands/checks/tests run and their results.
- Checks not run, skipped, or failed.
- Risks, impact, and unresolved items.
- Documentation updated.

Codex may inspect, edit, and run relevant checks within the assigned task scope. Codex must not commit, push, merge, delete branches/tags, change remotes/GitHub settings, alter production configuration, or change project scope/business rules/architecture without explicit user approval.

## 9. Reference Documents

Use the latest approved versions available in the repository/Project Sources, including as applicable:

- Master Project Development Roadmap — task order, dependencies, status, and deliverables.
- Project Handover Summary — consolidated project context and decisions.
- PRD and FRDs — approved product scope and functional requirements.
- `CODING_STANDARDS.md` — code conventions and quality controls.
- `openapi.yaml` and T-02.22/T-02.23/T-02.24 specifications — API contract and security.
- Approved architecture specifications — system, Go backend, and Flutter architecture.
- UI/UX design, Screen Inventory, Design System, and UI Behavior Specification.
- Relevant database schema, data dictionary, query-analysis, profiling, and validation documents.
- `WORKFLOW.md` — operational workflow for Codex and developer.
- `.agents/skills/*/SKILL.md` — specialized repeatable technical procedures.

Read only the documents relevant to the task, but do not proceed without the authoritative specification for the behavior being changed.

## 10. Handling Unclear Requirements and Document Authority

The approved authority hierarchy is:

1. Master Project Development Roadmap for task order, dependencies, status, and deliverables.
2. Project Handover Summary for consolidated project context and decisions.
3. PRD/FRD for product scope and functional requirements.
4. Relevant domain-specific technical specifications for their subject, including API, database, architecture, security, coding standards, and UI behavior.
5. `AGENTS.md`, `WORKFLOW.md`, and Codex Skills for execution instructions only; they do not create new project decisions.

If two authoritative sources appear inconsistent:

1. Stop the affected work.
2. Identify the exact documents/sections and explain the conflict or missing information.
3. Do not silently reconcile, infer, or promote Proposed/Pending Investigation items to Confirmed.
4. Ask the user for a decision.
5. Resume only after the decision is recorded in the appropriate canonical document and, where necessary, the Roadmap is updated.

A completed documentation task does not prove that source code, infrastructure, database permissions, CI, tests, or runtime behavior have been implemented or verified.
