# COPY-READY CODEX TASK INSTRUCTION — T-04.08

**Instruction status:** Approved task instruction for the T-04.08 cycle; completion and Owner acceptance are recorded in §12.
**Prepared:** 26 December 2026
**Task ID:** `T-04.08`
**Task name:** `OTP & Email Module`
**Execution baseline:** REV31; closure is recorded in Roadmap REV32.

## 1. Task identity and objective

- **Phase:** Phase 04 — Development
- **Priority:** Medium (Roadmap REV31)
- **Final Roadmap status:** Completed in REV32 on 26 December 2026.
- **Roadmap dependency:** T-01.04
- **Objective:** Implement and verify the seven T-04.08 OTP/email subtasks against the seven owner-approved AC below, reviewing the already available T-04.07 implementation as the baseline. Reuse existing code where it satisfies the AC; change only demonstrated gaps within paths approved for this task.
- **Required Output:** `OTP & Email Module`, ratified by Project Owner on 26 December 2026; retain evidence mapped to each AC in the task completion report.

At the time this instruction was approved, it did not amend Roadmap status, priority, dependency, or task wording. The completion update below records the later Owner acceptance and Roadmap REV32 status without changing task wording, priority, or dependency.

## 2. Authority and source findings

### Confirmed sources

1. `Master_Project_Development_Roadmap_KFCIS_REV31_T-04.07_COMPLETED.xlsx`
   - `Task Tracker`, T-04.08 row: exact title, description, priority, dependency, status, Required Output.
   - `Subtask Checklist`, rows T-04.08.01–T-04.08.07: exact subtask titles; all Not Started.
2. `Project_Handover_Summary_KFCIS_v72.0_T-04.07_ACCEPTED.md`
   - §109.2: OTP lifetime five minutes; maximum three wrong codes; resend cooldown 60 seconds; at most five successful resends followed by a 24-hour resend lock.
   - §109.4: previous implementation investigation items are documented as design-time Pending Investigation; this task must verify what T-04.07 has since implemented and tested.
   - §159: a new OTP is required when the activation credential is replaced.
   - §160: T-04.07 implementation accepted; its acceptance is not Production readiness and does not automatically accept T-04.08.
3. Repository implementation evidence on `develop`:
   - `backend/internal/service/resend_email.go`
   - `backend/internal/security/activation_otp.go`
   - `backend/internal/service/activation_otp_issue.go`
   - `backend/internal/service/activation_otp_verify.go`
   - `backend/internal/repository/activation.go`
   - relevant configuration, handler/app wiring, migrations, OpenAPI, and tests.
   These paths are inspection references, not pre-approved write paths.
4. `openapi.yaml`: submit activation email, verify activation OTP, and resend activation OTP operations. Existing contract is authoritative for current API shape; this task does not authorize changing it.
5. `testing/T-04.07-reconciliation.md`: evidence and limits for the implementation accepted under T-04.07; use as prior evidence and rerun only relevant checks required by T-04.08.
6. Repository `AGENTS.md`, `WORKFLOW.md`, `CODING_STANDARDS.md`, and `.agents/skills/go-backend-development/SKILL.md` apply to execution.
7. Project Sources `TESTING_STRATEGY.md` §§3.1–3.2, §5 and `TEST_CASES.md` §§2–4, 6–7 guide verification.

### Missing or limited canonical sources

- No T-04.08 task instruction or BE-04-08 instruction was found. FL-04-08 instructions found in the package describe another Flutter task and are not applicable.
- Acceptance Criteria Matrix v1.5 was not found in the supplied package. The available T-02.31.05 workbook concerns BE-02-04.
- The available Task Outputs Matrix v2.0 is reconstructed. Historical task-specific output/evidence for T-04.08 is not verified.
- Backlog & Dependency Matrix FINAL v1.1 was inspected and has no T-04.08 or T-04.07 row. Roadmap REV31 is the only confirmed task dependency source located for T-04.08.
- The complete Backend Development Plan v1.1 was not found. The T-03.08 file present is a Service Hours schema record, not the full plan.

**Owner decisions recorded:** the seven AC below are approved as the task basis; use/review T-04.07 implementation; Required Output `OTP & Email Module` is ratified with evidence per AC; this instruction is accepted as the controlling task-specific record for this cycle. The missing historical AC Matrix is not represented as recovered and may be updated separately through project document control.

## 3. Dependency and readiness

| Dependency | Type/status | Evidence and impact |
|---|---|---|
| T-01.04 | Roadmap predecessor; Completed | Roadmap records successful email channel testing. It proves channel readiness at that test, not all OTP lifecycle behavior. |
| T-04.07 | Not listed as T-04.08 Roadmap dependency; accepted implementation baseline | Roadmap REV31/Handover v72 §160 and `testing/T-04.07-reconciliation.md`; local commit `84f85d9` is included in merge `91ba58d` on `develop`. Inspect/reuse and verify against T-04.08 AC. Do not change dependency classification without canonical approval. |

**Readiness:** Ready for implementation within the approved test-only paths. Existing service/repository implementation is the baseline. Any production-code change, migration, API/OpenAPI edit, or write outside the approved test paths requires a separate path/scope approval before editing.

## 4. Scope

### In scope

Only the following seven Roadmap subtasks and their AC:

1. T-04.08.01 — Mengimplementasikan email service.
2. T-04.08.02 — Mengimplementasikan pembuatan OTP.
3. T-04.08.03 — Mengimplementasikan pengiriman OTP.
4. T-04.08.04 — Mengimplementasikan masa berlaku OTP.
5. T-04.08.05 — Mengimplementasikan validasi OTP.
6. T-04.08.06 — Mengimplementasikan pembatasan percobaan.
7. T-04.08.07 — Mengimplementasikan OTP one-time use.

Review current implementation first. Prefer no code change when existing implementation and evidence satisfy the approved AC. Add/update only task-traceable tests and minimum implementation fixes for gaps.

### Out of scope

- Changing Roadmap, task/subtask wording, dependency, priority, or status.
- Production rollout, production secret changes, Production database migrations, or live-provider actions beyond a separately authorized Development verification.
- Changes to PRD/FRD, architecture, schema/API contract, business rules, email provider, security policy, or library versions unless separately approved.
- Password reset OTP or other OTP flows not explicitly in the seven T-04.08 subtasks and confirmed activation requirements.
- T-04.07 acceptance/status changes or re-opening its scope.
- Commit, push, merge, tag, release, or remote/Git setting changes.

## 5. Acceptance criteria — owner-approved basis

The following wording is the seven-item basis approved by the Project Owner for this draft. AC IDs are proposed because the canonical T-04.08 matrix was not found. Keep these criteria unchanged unless the Owner approves a revision.

| AC ID (proposed) | Subtask | Acceptance criterion | Minimum evidence proposal |
|---|---|---|---|
| T-04.08-AC01 | .01 Email service | Email service/provider failure is handled safely. | Tests/review show configured provider success and failure handling, controlled error behavior, no disclosure of provider response/secret, and configuration validation. |
| T-04.08-AC02 | .02 OTP generation | A secure six-digit numeric OTP is generated and only a keyed verifier/hash is stored. | Unit tests for format/generation and digest verification; repository/schema review confirms raw OTP is not stored or logged. |
| T-04.08-AC03 | .03 OTP sending | OTP is sent to the validated registered email and is not exposed in API response or logs. | Service/handler tests and code review of recipient binding, response, logs, and provider request handling. Live delivery only if a Development test is separately approved. |
| T-04.08-AC04 | .04 Expiry | OTP is valid for five minutes and rejected after expiry. | Boundary tests at before/at/after expiry and repository status review, using the approved time source/semantics. |
| T-04.08-AC05 | .05 Validation | A valid OTP verifies the same activation email; invalid or expired input is rejected. | Tests for valid, invalid, expired, wrong activation/email binding and safe API error mapping. |
| T-04.08-AC06 | .06 Attempt limitation | Three wrong inputs lock the OTP; resend has a 60-second cooldown, allows five successful resends, then locks for 24 hours. | Unit and repository tests for each boundary, unsuccessful delivery behavior, reset after lock interval, and relevant concurrency. |
| T-04.08-AC07 | .07 One-time use | OTP can be used only once, including concurrent requests; activation credential rotation invalidates the old OTP and old verification evidence. | Repository SQL integration tests for repeat/concurrent verification and rotation; transaction/rollback evidence and code review. |

**Evidence limitation:** the Owner accepted this instruction as the controlling AC record for this cycle. The historical canonical AC Matrix remains not found and is not represented as recovered. AC results are determined from T-04.08 evidence below; T-04.07 tests are evidence only where explicitly mapped and rerun/reviewed.

## 6. Ratified Required Output

**Ratified exact Required Output:** `OTP & Email Module` (wording retained in Roadmap REV32), with evidence mapped to each AC as directed by the Project Owner.

Suggested contents for review/acceptance:

- implementation/reuse evidence mapped to all seven AC;
- tests and command output with actual results;
- T-04.07 baseline-to-T-04.08 AC crosswalk and gaps;
- API/DB/security review notes and limitations;
- completion report with remaining Pending Investigation and production limitations.

The task-specific output location for this cycle is `testing/T-04.08-completion-report.md`, with supporting source/test evidence in the paths listed there. The historical Task Outputs Matrix location/evidence row remains unavailable and is not claimed recovered.

## 7. Approved Allowed Paths and restricted paths

The Owner approved test-only writes on the two test path patterns below. All production source and all other paths remain inspect-only or restricted unless separately approved.

| Approved path | Permitted action | AC / reason |
|---|---|---|
| `backend/internal/service/**/*_test.go` | Create/modify | Evidence for AC01–AC06 |
| `backend/internal/repository/**/*_test.go` | Create/modify | Evidence for AC04–AC07; use existing isolated DB integration-test conventions |
| `backend/internal/service/`, `backend/internal/repository/` production `.go` files | Inspect only | Source changes require a separate user approval if a demonstrated AC gap cannot be addressed test-only |
| All other paths, including security/config/handler/app, `backend/tests/`, migrations and `openapi.yaml` | Inspect only; no write | Separate path/scope approval required |
| Roadmap and canonical baseline matrices | Restricted; no write | No task status/dependency/AC matrix mutation authorized in this cycle |

Do not edit unrelated files, secrets, `.env`, Production configuration, or the five operational tables. Account/authentication tables may only be touched through approved implementation/schema mechanisms; no Production migration is authorized.

## 8. Verification plan

1. Map every test/review to one AC; use synthetic data and a dedicated non-Production DB for SQL concurrency tests.
2. Test email provider success/failure and verify secrets, OTPs and provider response body are not logged or returned.
3. Test OTP generation/format/verifier storage, expiry boundaries, valid/invalid input, attempt limits, resend cooldown/quota/lock, single use, concurrent verification and credential rotation.
4. Verify OpenAPI conformance without changing its contract.
5. Run relevant Go formatting, tests, `go vet`, build, lint/security checks available and relevant, and `git diff --check`; record exact command, tool version, environment and output. Do not claim historical T-04.07 checks were run again.
6. Do not run live Resend delivery, Production operations or database migrations without explicit authorization. If no approved Development provider/DB test is available, mark that evidence Blocked/Not Run and state its limit.

### 8.1 Read-only gap review completed

This section records source review and verification results; commands and outcomes are detailed in §8.2.

| AC | Evidence observed in current repository | Preliminary gap / next verification |
|---|---|---|
| AC01 | `resend_email_test.go` covers accepted provider response, invalid inputs, positive timeout, and does not expose provider response body on non-2xx. | Relevant full-suite tests passed. No live provider delivery was performed. |
| AC02 | `security/activation_otp.go` uses `crypto/rand`, six numeric digits, and keyed digest; issuer stores digest/version. | Relevant full-suite tests passed; review found no raw OTP persistence/logging in the request path. |
| AC03 | Issuer uses account email after activation/password checks; repository binds issue email. Handler verification returns an empty success data payload; `authentication_test.go` checks that OTP is not in success data and internal errors are not exposed. | No code gap identified from inspection. Logging behavior is covered by inspection of the request path; no OTP logging was found. |
| AC04 | Repository sets expiry to `SentAt + 5 minutes`; verifier rejects when `now >= ExpiresAt`. A new boundary test now covers just-before, at, and just-after expiry. | Test was run successfully in the service package. |
| AC05 | Verifier tests valid/invalid/expired; repository test covers email mismatch/missing issue email; repository stores verified email evidence. | Relevant service, repository and handler tests passed; completion handler/API mapping was inspected. |
| AC06 | Service tests cover cooldown, fifth successful resend lock, lock interval before reset, reset at expiry, and third wrong code. Repository serializes issuance with SQL transaction/row locks. | Unit/service test passed. No SQL-backed concurrent resend or 24-hour wait test was run; state reset is verified by deterministic service test. |
| AC07 | Repository uses serializable transactions and row locks; issuance invalidates prior OTP and clears verification evidence. Service stub test and opt-in SQL Server test cover single use under concurrent requests. SQL integration also covers active OTP invalidation on rotation, rejection of the old credential, and clearing previously verified email evidence on a later rotation. | SQL Server Development integration test passed with the eligible synthetic fixture. It retained generated audit events and cleaned only OTP/activation rows created by the test. The existing `tbl_account` fixture row was not changed or deleted. |

This evidence table is not by itself overall task acceptance. SQL Server Development concurrency and rotation were verified; live provider delivery remains unverified because no provider call was made for this task.

### 8.2 Verification run

- `gofmt -w internal/service/activation_otp_issue_test.go internal/service/activation_otp_verify_test.go internal/repository/activation_otp_sql_integration_test.go` — completed.
- `gofmt -l` on all three changed Go test files — passed; no paths reported.
- `go test ./...` — passed all packages from `backend/` using a temporary `GOCACHE` under the OS temp directory because the default user-profile cache was inaccessible.
- `go test -coverprofile=<temporary file> ./...` — passed; total statement coverage 81.1%.
- `go test -tags integration -run '^$' ./...` — passed compilation of all integration-tagged packages; no tests run.
- `AUTH_SQL_INTEGRATION=1 go test -tags integration -v -run '^TestActivationOTPConcurrentVerificationSQLServer$' -count=1 ./internal/repository` — passed against guarded Development `Koperasi` after the Owner prepared an eligible synthetic account. `TEST_NIK` was loaded from `.env` in the parent PowerShell process without printing the value. It verified SQL-backed single use across 20 concurrent requests, invalidated an active OTP on credential rotation, rejected the old credential, and cleared verified email evidence after a later rotation. Test-created activation/OTP rows were cleaned; audit events were retained; the existing `tbl_account` row was not modified or deleted.
- `go vet ./...`, `go build -buildvcs=false ./...`, `go mod verify` — passed.
- `go test -race ./...` — blocked: default CGO disabled; retry with CGO enabled failed because `gcc` is not installed.
- `goimports`, `golangci-lint`, `govulncheck` — not run because executables are unavailable.
- `git diff --check` — no whitespace errors; only Git LF-to-CRLF conversion warnings for the service test files.
- Test changes add service assertions for AC04, AC06 and stub-based concurrent single use for AC07, plus the opt-in SQL Server lifecycle/concurrency test. SQL Server concurrency and rotation evidence passed.
- The `TEST_NIK`/`TEST_NIK_2` values were never printed or recorded. The current eligible fixture passed; no existing account was reset or changed.
- `git diff --check` was run; it reported only Git's line-ending conversion warning for the two modified Go test files and no whitespace errors.

## 9. Decision and status record

| Decision | Current state | Recommendation |
|---|---|---|
| Seven AC as the task basis | Owner approved in this session | This instruction is the controlling task-specific AC source for this cycle. Do not claim the missing historical Matrix was recovered. |
| Required Output `OTP & Email Module` | Owner ratified in this session | Provide completion report/evidence mapped to every AC. |
| T-04.07 dependency | Roadmap does not list it; implementation is accepted and already merged locally | Keep T-04.07 as verified baseline, not a new dependency; update Roadmap only if Owner decides a formal dependency change is required. |
| Exact Allowed Paths | Owner approved test-only service/repository paths | The exact test patterns are listed in §7. Production code and other paths remain inspect-only. |
| Canonical task-instruction location/authority | Owner accepted this instruction as controlling for this cycle | Historical external instruction/matrix remains not found and is not claimed recovered. |

## 10. Execution safeguards and reporting

- Preserve all user changes. Recheck branch/status/diff immediately before any approved implementation.
- Do not mark T-04.08 or any subtask Completed before final Owner acceptance. After acceptance, prepare the next Roadmap revision changing only T-04.08 and its seven subtasks, preserve unrelated statuses, and report the exact update for review.
- Do not add a dependency, schema, API contract, business rule, or library based on inference.
- Report exact changed files, per-AC Pass/Fail/Blocked/Not Run with evidence, commands/results, skipped checks, limitations, risks and documentation updates.
- Stop a portion of work if its expected behavior cannot be derived from the approved AC/source. Ask the Owner for a decision with the recommended option and impact.

## 11. Recommendation at task preparation

Treat T-04.07 as implementation baseline and verify it against the seven AC above using the approved test-only paths. Keep Roadmap dependency T-01.04 unchanged. If a production-code gap is demonstrated, stop that portion and request approval for the exact source path and change before editing.

## 12. Completion and Owner acceptance — 26 December 2026

The seven Owner-approved AC were verified against the implementation and evidence in `testing/T-04.08-completion-report.md`. Independent review found no concrete test-code defect; documentation consistency findings were corrected. The Project Owner accepted the completion report with “Oke, saya terima”.

Roadmap REV32 records parent T-04.08 and subtasks T-04.08.01 through T-04.08.07 as Completed on 26 December 2026. REV31 remains preserved as the prior revision. Task title, description, priority, dependency T-01.04, Required Output wording, and subtask wording were not changed.

The accepted evidence is Development/test evidence. It does not establish Production readiness. No live email provider delivery was run for T-04.08; `go test -race ./...` could not run because CGO was disabled and `gcc` was unavailable. These limits are detailed in the completion report.

This closure record supersedes earlier statements in this instruction that the Roadmap remained Not Started or that Roadmap status synchronization was not authorized. Production source was not changed; the approved writes were limited to the service/repository test patterns in §7.
