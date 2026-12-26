# T-04.06 Readiness, Scope, and API Baseline

**Task:** T-04.06 REST API Implementation
**Decision date:** 25 December 2026
**Decision authority:** Project Owner decisions in the task conversation
**Roadmap baseline:** REV28
**Roadmap status:** Not Started; this record does not change Roadmap status.

## 1. Purpose and source baseline

This record captures the approved T-04.06 scope decisions and implementation boundaries. It does not declare the task complete or claim that all handlers are implemented or runnable.

Sources reviewed:

- Master Project Development Roadmap REV28: `T-04.06 — REST API Implementation`, Medium, dependency T-04.05, Required Output `REST API Module`, status `Not Started`, nine subtasks.
- Project Handover Summary v66.0: §§41.7–41.16, 49–50, 62, 64–67, and 154.
- Backend Development Plan v1.0: API endpoint priority and module sequence.
- PRD v3.0 and Screen/API Mapping v1.3: product behavior and screen operation needs.
- Repository `AGENTS.md`, `WORKFLOW.md`, `CODING_STANDARDS.md`, and `.agents/skills/go-backend-development/SKILL.md`.

The standalone T-02.22, T-02.23, T-02.24, and `openapi.yaml` artifacts were not present in the active task-reference set or repository. Their recorded decisions are available in Handover v66.0 §§64–66. The OpenAPI source was recovered for reconstruction from the `_Backup/openapi.yaml` reference and adjusted only for the decisions below.

## 2. Dependency and repository state

- Roadmap REV28 records T-04.05 Completed and T-04.06 Not Started.
- Handover v66.0 §154 records T-04.05 accepted and merged through PR #7.
- Git was inspected read-only: clean working tree on `develop`; merge commit `dcbffd5` is an ancestor of the inspected HEAD.
- Existing service and repository code is present for member status, savings, loans, and pure service-hours evaluation. No HTTP handler or middleware package exists yet.
- The service-hours configuration schema/repository and a member-owned account profile query are not present in the repository. Handover §41.7 QRY-MEMBER-001 returns all active members and is not a profile query for the authenticated member.

## 3. Owner-approved API decisions

1. Handover v66.0 §§64–66 may serve as the available baseline for T-04.06 analysis and implementation.
2. The API route registry covers all API operations except the four Data Status operations deferred below.
3. Member information for this task uses `GET /api/v1/account` and is restricted to the authenticated account.
4. The four Data Status operations are deferred from T-04.06 v1 implementation and OpenAPI. Feature state is obtained from the corresponding data request outcome; no freshness claim or `lastUpdatedAt` is introduced.
5. `GET /api/v1/loans/{loanId}/installments` returns the QRY-LOAN-002 schedule only. QRY-LOAN-003 and `PembayaranMelebihiJadwal` are not mapped to this operation and are deferred to a separate API/scope decision.
6. The availability operation uses `serviceCode` values `login` and `member-data`. The backend must whitelist these values.
7. The canonical OpenAPI source for this implementation is root `openapi.yaml`, OpenAPI 3.1.0. T-04.06 v1 contains 28 operations across 27 paths.
8. Route registration must not use placeholder handlers. The router requires a handler supplied by the owning feature module for every registered operation.

These decisions revise Handover v66.0 §§64.6–64.8, 65.1–65.2, 65.7, 66.2, and 67 where they describe the four Data Status operations as included API operations. The revisions are limited to T-04.06 v1 scope; the Data Status semantics remain Pending Investigation for any future API version/task.

## 4. API route inventory

The 28 operations in `openapi.yaml` are:

- Activation: Start Activation; Submit Activation Email; Verify Activation OTP; Resend Activation OTP; Get Activation Status; Complete Activation.
- Session: Login; Refresh Token; Logout Current Session; Validate Current Session.
- Password reset: Request Password Reset; Validate Password Reset Token; Complete Password Reset; Get Password Reset Status.
- Account/device: Get Account Information; Change Password; Get Active Devices; Logout Device; Logout Other Devices; Get Device Session Status.
- Dashboard/savings: Get Dashboard Summary; Get Savings Summary; Get Savings Mutations.
- Loans: Get Loans; Get Loan Details; Get Loan Installments (QRY-LOAN-002 schedule only).
- Service hours: Get Service Status & Hours; Get Service Availability.

Deferred operations: Get Dashboard Data Status, Get Savings Data Status, Get Savings Mutation Data Status, and Get Loan Data Status.

## 5. Working acceptance criteria by Roadmap subtask

No native T-04.06 AC IDs or wording were found in the available acceptance matrices. The following are task verification criteria, not newly assigned AC IDs.

| Subtask | Verification criterion |
|---|---|
| T-04.06.01 | Register all 28 approved method/path operations; router construction fails when a required handler is missing or an unknown operation is supplied. |
| T-04.06.02 | HTTP handlers delegate business work to the owning service/feature module and do not contain SQL or business rules. |
| T-04.06.03 | Validate request JSON, path/query values, enums, and pagination before business processing; do not invent unresolved identifier/body-size limits. |
| T-04.06.04 | Format success results with the approved JSON envelope and preserve null/empty, nominal, date, timestamp, and time rules. |
| T-04.06.05 | Use the approved safe error envelope and common HTTP status/error baseline; do not expose internal details or invent endpoint mappings still Pending Investigation. |
| T-04.06.06 | `GET /api/v1/account` is protected and returns only the authenticated member's account. Do not use QRY-MEMBER-001 as a single-member profile query. |
| T-04.06.07 | Savings summary keeps four types distinct; mutation input, ordering, and pagination follow the approved savings specifications and authenticated ownership. |
| T-04.06.08 | Loan list/detail ownership, filters, and pagination follow approved rules; installments return only the QRY-LOAN-002 schedule. |
| T-04.06.09 | Service-hours routes use WIB and current configuration, distinguish Service Closed from unavailable configuration, and fail closed. |

## 6. Proposed crosswalk to backend tasks

The mapping remains Proposed; it does not reassign BE task ownership.

| T-04.06 subtask | Candidate BE task(s) |
|---|---|
| .01 Router | BE-03-01 |
| .02 Handlers | BE-05-05; BE-07-02; BE-08-02; BE-09-03/04/05; BE-10-07/08; feature tasks owning activation/session/password/device handlers |
| .03 Request validation | BE-03-06; BE-03-08; BE-08-03; BE-09-07/08 |
| .04 Response formatter | BE-03-06; BE-09-09; relevant feature tasks |
| .05 Error response | BE-03-05; BE-03-06 |
| .06 Account endpoint | BE-05-05 |
| .07 Savings/mutations | BE-07-02; BE-08-02/03 |
| .08 Loans/details/schedule | BE-09-03/04/05/07/08/09 |
| .09 Service hours | BE-10-01; BE-10-05/06/07/08/10 |

Overall mapping is many-to-many because shared transport subtasks apply across feature tasks. Data Status tasks and QRY-LOAN-003 are excluded from this T-04.06 v1 mapping.

## 7. Allowed Paths and boundaries

Approved for this T-04.06 implementation scope:

- `docs/decisions/2026-12-25-t-04-06-readiness-and-scope.md` — task decisions and traceability.
- `openapi.yaml` — canonical OpenAPI 3.1.0 for the 28-operation v1 API.
- `backend/internal/app/router.go` and `backend/internal/app/router_test.go` — route registration and route tests.
- `backend/internal/handler/*.go` and `backend/internal/handler/*_test.go` — transport handlers and tests for approved T-04.06 endpoint behavior.
- `backend/internal/app/app.go`, related app tests, and `backend/cmd/api/main.go` only where required to wire implemented handlers and server lifecycle.

Repository, middleware, security, config, schema, and Production changes are outside this authorization. If implementation requires another path or a new database/schema decision, stop that part and request a path/decision review.

## 8. Open blockers and preserved Pending Investigation

- The router can list all approved route patterns, but runtime composition must wait for a real handler from each owning module; no placeholder behavior is allowed.
- `GET /api/v1/account` lacks an implemented member-owned profile service/query. QRY-MEMBER-001 is a list of all active members and must not be repurposed.
- Service-hours configuration must be read directly from the latest `dbo.ServiceHours` configuration without cache, use `Asia/Jakarta`, and fail closed when it cannot be obtained. The physical schema, column names, and constraints remain Pending Investigation. Existing `EvaluateServiceHours` only evaluates an in-memory schedule; it cannot retrieve the latest SQL configuration.
- The approved pagination contract is server-side cursor/keyset for savings mutations and loans, with `pageSize` default 20/minimum 1/maximum 100, opaque `cursor`, and `data.items`, `data.hasMore`, `data.nextCursor`. Loan installments follow the bounded QRY-LOAN-002 and are not paginated. Existing savings/loan services and repositories do not implement this contract; implementation belongs to their owning BE tasks before handler wiring.
- Authentication/authorization middleware is not present. Backend Development Plan v1.0 identifies BE-03-08 as the authentication/authorization/rate-limit middleware foundation, not the full Login implementation. Protected routes must receive identity from validated session context.
- The common error envelope and baseline HTTP statuses/application codes are specified in Handover §65.6. Endpoint-specific code/status mapping, some identifier/body-size limits, and service-hours physical schema remain Pending Investigation.
- Data Status contracts and QRY-LOAN-003 mapping remain deferred as recorded in §3.

## 9. Status boundary

This record and OpenAPI reconstruction do not change Roadmap status and do not claim implementation, runtime availability, integration, or acceptance. No commit, push, merge, or Production action is authorized.

## 10. Work completed in the current execution

- Reconstructed root `openapi.yaml` from the historical reference in `_Backup/openapi.yaml`, removed the four deferred Data Status paths, and applied the owner-approved `serviceCode` enum. The document contains 27 paths and 28 operations; route patterns and operation IDs match `backend/internal/app/router.go`.
- Added a route registry that requires all 28 owning handlers and rejects missing, nil, or unknown handlers. It does not install placeholder responses.
- Added generic JSON request decoding with unknown-field/trailing-value rejection, the common success/error envelope writers, and tests for these transport behaviors.
- Added `ParsePaginationQuery` for the confirmed `pageSize` default/range and opaque `cursor` transport values. It preserves absent versus present-empty cursor and does not interpret cursor contents.
- Added `ValidateEnumParameter` for case-sensitive validation against an explicitly supplied approved enum set. It does not decide endpoint defaults or optional-field behavior.
- Added Service Hours error response constructors for the Owner-approved `403 SERVICE_CLOSED` and `503 SERVICE_UNAVAILABLE` mappings. They include a request ID only when supplied by the caller and use the retryability values shown in the canonical OpenAPI examples.
- Added request error constructors for the Owner-approved `400 INVALID_REQUEST` and `422 VALIDATION_ERROR` distinction. Pagination parsing now returns separate errors for malformed values and well-formed `pageSize` values outside the approved 1–100 range.
- Added route registration tests using test-only handlers.

Checks actually run:

- `gofmt -w` on the four changed Go files — completed.
- `go test ./...` from `backend` with a task-local temporary `GOCACHE` — passed.
- `go vet ./...` from `backend` with the same cache — passed.
- `go build -buildvcs=false ./...` from `backend` with the same cache — passed.
- Pagination parser tests cover default/min/max page size, invalid values, malformed query encoding, and opaque cursor preservation; included in the passing `go test ./...` run.
- Enum validation tests cover the approved `serviceCode` values and loan filter enum behavior; included in the passing `go test ./...` run.
- Service Hours error response tests verify the approved status/code/message, retryability examples, envelope, and conditional request ID; included in the passing `go test ./...` run.
- Request error response tests verify the approved status/code/message and request ID; pagination tests distinguish malformed request syntax from page-size validation bounds. Included in the passing `go test ./...` run.
- A source-level structural comparison found 27 OpenAPI paths, 28 operations/unique operation IDs, and an exact match between OpenAPI method/path/operation IDs and the route registry. This is not YAML parsing or full OpenAPI validation.
- An initial `go test ./...` using the default Go cache was blocked by an access-denied cache file; rerunning with a temporary cache passed.
- `go test -race ./...` did not run successfully because the environment requires CGO for race instrumentation and reports CGO disabled.
- `goimports`, `golangci-lint`, and `govulncheck` were not available. No full OpenAPI 3.1 validator was run.

The route table and transport helpers are implemented, but endpoint handlers are not yet wired. Account-profile data, service-hours configuration retrieval, server-side cursor/keyset pagination, and authenticated-session middleware dependencies are absent or belong to later feature/security work. The router intentionally refuses to serve until each route receives its real handler. No Roadmap, Git history, remote, or Production configuration was changed.


## 11. Owner approval of blocker recommendations

On 25 December 2026, the Project Owner approved the recommended handling of T-04.06 feature-wiring blockers:

- Keep the route registry and OpenAPI baseline; do not wire placeholder handlers.
- Resolve the account profile source/query and response behavior with the backend/database owner. Do not repurpose QRY-MEMBER-001.
- Resolve the service-hours configuration source, schema, time-zone and unavailable-configuration behavior with the responsible owner. Do not infer a schema from the in-memory evaluator.
- Complete stable server-side cursor/keyset pagination in the owning savings/loan service and repository tasks before wiring those handlers.
- Provide validated session/authentication middleware as a shared dependency for protected routes; derive member identity from the validated session.
- Establish endpoint-specific public error mappings and input limits from canonical API specifications before locking them.
- Keep these dependencies recorded as blockers; Roadmap status remains unchanged.

This approval accepts the recommended sequencing and boundaries. It does not supply the missing query, schema, pagination details, middleware implementation, or endpoint-specific error contract, and it does not authorize inventing those details.

## 12. Canonical contract clarification found during continued execution

Additional source review confirmed the following contracts and refined the blocker descriptions:

- Handover v66.0 §41.7 explicitly defines QRY-MEMBER-001 as an unparameterized list of all active members ordered by name, not a profile query for the authenticated member. A separate member-owned account query remains necessary for `GET /api/v1/account`.
- Handover v66.0 §§64.7–64.8 and 65.5 define cursor/keyset pagination for savings mutations and loans: `pageSize` defaults to 20 and is bounded 1–100; `cursor` is opaque; the response fields are `items`, `hasMore`, and `nextCursor` inside `data`; filter changes restart pagination. QRY-LOAN-002 installments are bounded and not paginated. This contract is confirmed; current service/repository implementation is still absent.
- Handover v66.0 §64.9 and Backend Development Plan v1.0 §9 confirm that service hours use the latest `dbo.ServiceHours` configuration directly without cache, in `Asia/Jakarta`, and fail closed when the latest configuration is unavailable. The table's physical DDL/columns/constraints remain Pending Investigation. Backend Development Plan §§4 and 9 name BE-10-01 as the configuration-table task and BE-03-08 as the auth/authorization/rate-limit middleware foundation.
- Handover v66.0 §§65.6 and 66.4 provide baseline error envelope/status and validation rules. Per-endpoint error mapping, request-body size, and unspecified identifier limits remain Pending Investigation.

These findings refine implementation prerequisites without changing the Owner-approved T-04.06 scope or Roadmap status. They do not authorize changes to repository/query packages, middleware/security packages, or schema.

## 13. Service Hours table timing

The Project Owner confirmed on 25 December 2026 that the Service Hours table has not yet been created and that this was discussed previously.

Recommended sequence:

1. Start BE-10-01 now as a separate backend task. Backend Development Plan v1.0 §4 records that BE-10-01 has no task-level dependency, so its schema design can proceed in parallel with T-04.06 work that does not depend on Service Hours.
2. Approve the physical schema and configuration-management/permission rules before creating the table. Do not infer columns or constraints from the in-memory evaluator.
3. Follow the approved direct dependency chain: BE-10-02 creates the table after BE-10-01; BE-10-03 prepares configuration data after BE-10-02; BE-10-04 implements the repository after the database/repository foundations and BE-10-02; BE-10-05 validates configuration after BE-10-03 and BE-10-04; BE-10-06 evaluates it after BE-10-04 and BE-10-05.
4. Implement BE-10-07/08 API operations after evaluation and their listed HTTP composition dependencies. BE-10-09 middleware integration and BE-10-10 fail-closed handling follow their direct dependencies in the approved Dependency Matrix.
5. Wire the T-04.06 Service Hours handlers after the owning service/repository exposes the approved latest-configuration behavior.

This is a sequencing recommendation, not authorization to create the table under T-04.06 or to change repository/schema paths. Roadmap status remains unchanged.

## 14. BE dependency status evidence

Read-only review of the available task-control workbooks and repository confirms:

- The only dependency/status rows for T-04.06 in the Roadmap are Task Tracker rows 69–70: T-04.05 is `Completed`; T-04.06 depends on T-04.05 and is `Not Started`. Its nine Subtask Checklist rows 451–459 are all `Not Started` in the workbook.
- BE task IDs are not rows in the Roadmap Task Tracker. The Backend Task Backlog contains task identity/priority/stage but no execution-status field. The Dependency Matrix contains predecessor IDs/types but no completion-status field.
- Acceptance Criteria Matrix v1.8 has a `Status` column whose values for the inspected BE criteria are `Approved`; this records approval of criterion wording, not implementation pass/completion. No available canonical source gives an authoritative per-BE-task execution status for the candidate crosswalk.
- Read-only file-name search found no per-task accepted/approved completion or implementation report under `08_Reports` for the current candidate BE dependencies. Existing BE completion reports there cover earlier BE-01/BE-02 work. Absence of a report is not proof that a task is incomplete; it means acceptance evidence was not found in the available sources.
- Dependency Matrix v1.1 confirms hard predecessors but has no status field. Examples: BE-03-08 depends on BE-03-01/02 and BE-01-05; BE-05-05 depends on BE-05-04, BE-02-05/06/07, and BE-03-06/08; BE-08-02 depends on BE-08-01/03/04, BE-05-04, and BE-03-01/05/06/08. These are sequencing constraints, not evidence that any predecessor is complete.
- Handover v66.0 §154 maps T-04.05 work to BE-07-02/06, BE-08-02/03, BE-09-03/04/05/07/10, and BE-10-05/06/10. That confirms the T-04.05 service-layer work and its approved crosswalk, not completion of every BE task end-to-end.
- Repository evidence is partial: core savings/loan business services and pure Service Hours evaluation exist; route registry/JSON helpers exist; cursor pagination, request-ID/security middleware, account profile query, Service Hours table/repository, and feature handler integration are absent. This evidence must not be converted into BE task status without task-owner acceptance evidence.
- The only workbook found with a REV28 filename has internal core title `REV20` and Task Tracker heading `REV27`; its current row data reflects T-04.05 completed and T-04.06 not started, consistent with Handover v66.0 §154. The revision metadata mismatch remains a source-integrity caveat and was not edited.

The status of BE crosswalk items is therefore **Pending Investigation** at the task-status level. Their listed predecessor relationships are confirmed in Dependency Matrix v1.1, but predecessor completion should be verified from accepted task evidence rather than inferred from the matrix or from code presence alone.

## 15. Owner decisions on Service Hours error responses

On 26 December 2026, the Project Owner approved these T-04.06 error-response decisions:

- A confirmed closed service returns HTTP `403` with application code `SERVICE_CLOSED`.
- If the latest Service Hours configuration cannot be obtained or is read but invalid, fail closed and return HTTP `503` with application code `SERVICE_UNAVAILABLE`; do not report this as Service Closed.
- Include `requestId` in every error response whenever the request-ID middleware has supplied one. Handler code does not invent a request ID when the middleware has not supplied it.

Transport constructors and mapping for `ErrServiceHoursUnknown`/`ErrInvalidServiceHours` are in `backend/internal/handler/service_hours_errors.go`; tests cover both responses and the missing-request-ID case. For an invalid configuration, `retryable` is omitted because no Owner retryability decision was made. The mapping is not yet wired to a Service Hours endpoint because its configuration repository and owning handler dependencies remain unresolved.

These decisions resolve only the two reviewed points. Endpoint-specific mappings for other errors, retryability, request-size limits, and remaining validation details retain their prior status unless specified by another approved source or Owner decision.

## 16. Owner decision on request-format and validation errors

On 26 December 2026, the Project Owner approved this mapping:

- Malformed JSON/request parameters and unknown enum values return HTTP `400` with `INVALID_REQUEST`.
- A well-formed request whose values violate an approved validation rule returns HTTP `422` with `VALIDATION_ERROR`.

Transport constructors are implemented in `backend/internal/handler/request_errors.go`. The pagination parser distinguishes malformed query syntax/non-integer `pageSize` from an integer `pageSize` outside 1–100 so a future endpoint handler can use the corresponding mapping. This does not settle unspecified endpoint-specific validation, request-body size, or identifier limits.

`MapRequestInputError` now centralizes these approved mappings for malformed JSON, enum values, pagination syntax, and page-size range failures. The corresponding package tests passed with the full Go test suite.

## 17. Canonical reference synchronization

On 26 December 2026, the affected task references were synchronized into new versioned documents while preserving their historical versions:

- Project Handover Summary v67.0 §155 records the T-04.06 API decisions and repository evidence, the approved Service Hours schema, and the fact that Roadmap REV28 still records T-04.06 as Not Started.
- Backend Development Plan v1.1 §9 replaces the prior `dbo.ServiceHours` name with the Owner-approved logical schema `dbo.tbl_service_hours` and the approved three-column model. Physical table creation and runtime loading/validation remain implementation work.
- Documentation Baseline Manifest v49.0 identifies Handover v67.0 and records that no Roadmap task status changed.

The updates do not claim feature handlers, a running HTTP listener, a physical SQL table, or Postman/runtime testing. The repository-local schema and decision records remain the linked implementation references. BE-10-01-AC01 and AC03 remain Blocked pending canonical task-criteria reconciliation.

## 18. Roadmap REV29 synchronization

The Project Owner noted that the prior documentation sync had left the Roadmap workbook at REV28. On 26 December 2026, a versioned Roadmap REV29 was created and validated. Its Dashboard and Task Tracker revision banners and workbook title metadata now identify REV29. The T-04.06 notes record commit `e9c77fc` on `feature/t-04-06-rest-api-module` as pushed but not merged or accepted.

No Roadmap task status, progress, dependency, priority, Required Output, subtask wording, or acceptance-criteria wording changed. T-04.06 and its subtasks remain Not Started/0%; T-04.07 remains Not Started and retains T-02.19 as its direct dependency. Handover v68.0 §156 and Manifest v50.0 identify REV29 as the current baseline. Handover v67.0 and Manifest v49.0 remain preserved as prior versions.

## 19. PR merge evidence and current reference baseline

After REV29 was prepared, a read-only check of `origin/develop` found merge commit `c5dcb3e` for PR #8, containing T-04.06 source commit `e9c77fc`. Roadmap REV29 records this fact. This updates the earlier “not merged” snapshot but does not establish task-level acceptance or completion: T-04.06 and all nine subtasks remain Not Started/0% in REV29.

The current reference set is Roadmap REV29, Project Handover Summary v69.0, Documentation Baseline Manifest v51.0, and Backend Development Plan v1.1. Handover v68.0 and Manifest v50.0 preserve the preceding snapshots. Runtime handlers/listener and Postman availability remain absent according to the repository state after merge.

## 20. Project Owner acceptance of parent T-04.06

On 26 December 2026, the Project Owner explicitly clarified and accepted the Roadmap parent task T-04.06 as Completed. Roadmap REV30 records the parent as Completed/100%, with actual finish date 26 December 2026. This is the Owner's task-level status confirmation; it supersedes the parent Not Started status recorded in REV29.

The Owner's instruction applies to the parent row. The nine subtask rows T-04.06.01–T-04.06.09 remain Not Started in REV30, and their status/acceptance wording was not changed. The Roadmap note and Handover v70.0 §158 make this parent-only decision explicit.

The status decision does not change the observed implementation evidence: feature handlers are not fully wired, the current API entry point does not start an HTTP listener, and Postman runtime testing is unavailable. These are follow-up technical limitations and are documented separately from the Owner's acceptance of the parent task. The active reference baseline is Roadmap REV30, Handover v70.0, Manifest v52.0, and Backend Development Plan v1.1. Earlier versions remain historical.
