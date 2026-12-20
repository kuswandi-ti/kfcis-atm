---
name: go-backend-development
description: Implement, modify, review, or test Go backend components for the KFCIS Mobile App ATM project, including handlers, services, repositories, middleware, database access, and API endpoints. Use when a task explicitly concerns Go backend code. Follow the approved Pragmatic Layered Architecture, API contract, security rules, and CODING_STANDARDS.md; do not redesign architecture or business rules.
---

# Go Backend Development

## Authority and sources

Before editing, read the repository `AGENTS.md`, `WORKFLOW.md`, and `CODING_STANDARDS.md`, plus the relevant approved task specifications. Use:

- T-02.17 Backend Architecture for package/layer responsibilities and dependency direction.
- T-02.19 Authentication & Security Design and T-02.24 API Security & Validation Specification for security behavior.
- T-02.22 API Endpoint Mapping, T-02.23 API Request & Response Specification, and `openapi.yaml` for API behavior.
- Task-specific database/query and business-rule specifications for data behavior.

Inspect actual files and versions. Do not assume a design document means its component has already been implemented.

## Architecture and implementation rules

- Follow the approved Pragmatic Layered Architecture and existing repository conventions.
- Keep responsibilities separate: Handler handles HTTP transport; Service coordinates application/business behavior; Repository owns persistence/query access. Middleware handles cross-cutting HTTP concerns; configuration, database, app bootstrap, and domain packages retain their approved responsibilities.
- Preserve dependency direction. Do not place SQL in handlers or business rules in repositories.
- Use `database/sql`, context-aware operations, parameterized SQL, explicit NULL handling, correct row closing, and `rows.Err()` checks.
- Use the approved SQL Server driver and dependency versions already selected for the project. If a required driver/version is not confirmed, do not select one silently; report the decision needed.
- Use `context.Context` through request-scoped operations. Avoid unbounded goroutines, hidden global mutable state, and unbounded retries.
- Follow approved centralized error handling and structured JSON logging (`log/slog`). Do not expose SQL text, credentials, stack traces, or internal implementation details in client responses or logs.
- Treat the five operational tables as SELECT-only: `dbo.dbAnggota`, `dbo.dbKoperasi`, `dbo.dbPinjaman`, `dbo.dbCicilan`, and `dbo.cbJenisTransaksi`. Internal account/auth table CRUD is allowed only where the approved design and task explicitly require it; do not assume a table or migration already exists.
- Derive member identity from validated credentials/session. Enforce owner-only access and resource ownership on member data. Do not trust a client-supplied member ID as authorization.
- Follow API request/response, status, error-code, authentication, authorization, validation, rate-limit, and retry contracts. Do not change `openapi.yaml` or API behavior without explicit approval.
- Do not add dependencies, middleware, configuration mechanisms, packages, or architecture patterns without approval.
- Do not invent unresolved business rules or resolve Pending Investigation by assumption.

## Procedure

1. Identify task ID, scope, acceptance criteria, dependencies, and the exact API/query/specification involved.
2. Inspect Git branch/status and local changes. Read relevant source and tests before editing; preserve unrelated work.
3. Trace the request path and affected layers. Propose a concise plan and identify security, data, compatibility, and migration risks.
4. Implement only the requested scope. Keep changes minimal and consistent with existing patterns.
5. Add/update unit, repository, handler, and integration tests as appropriate. Use mocks, fixtures, or isolated test databases; never mutate operational data.
6. Run relevant checks from `CODING_STANDARDS.md`, including `gofmt`, `goimports`, `go vet`, `golangci-lint`, `govulncheck`, `go test`, and `go test -race` where relevant and available. Do not claim checks passed if not run.
7. Review API contract conformance, authorization/ownership, error mapping, logs, SQL parameterization, and operational-table read-only guarantees.
8. Update affected canonical documentation when behavior, API, architecture, configuration, or setup changes. Do not create duplicate documents if an existing canonical document should be updated.
9. Report results and wait for developer review. Do not commit, push, merge, or change remote/repository settings without explicit approval.

## Required output

Report task/scope, implementation summary, files created/changed/deleted, layer responsibilities affected, API/database/security implications, tests and exact commands/results, skipped or failed checks, documentation updates, risks, and Pending Investigation items.
