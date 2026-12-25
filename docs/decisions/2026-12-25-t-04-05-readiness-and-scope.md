# T-04.05 Readiness, Traceability, and Allowed Paths

**Task:** T-04.05 — Backend Business Logic
**Roadmap baseline:** REV27
**Decision date:** 25 December 2026
**Status:** T-04.05 implementation and documentation synchronization completed. Roadmap REV28 records the parent task and nine subtasks as Completed; Handover v66.0 and Manifest v48.0 record the approved decisions and evidence. Automated Go checks are listed in Section 7.

## 1. Purpose and approval boundary

This record captures source reconciliation and Project Owner decisions on readiness, Allowed Paths, per-subtask AC content, Required Output level, and crosswalk model. It does not assign AC IDs; the approved BE-to-subtask links are recorded in Section 3. It does not change Roadmap status or authorize behavior whose rules remain unresolved.

## 2. Dependency and repository evidence

- Roadmap REV27 records T-04.05 as Not Started, with direct predecessor T-04.04 and nine subtasks.
- Roadmap REV27 and Handover Summary v65.0 record T-04.04 Completed.
- The repository is on `develop`, tracking `origin/develop`; the only pre-existing task change is this T-04.05 readiness record. HEAD is merge commit `e68a7be` (`Merge pull request #6 from kuswandi-ti/feature/t-04-04-database-repository`); its parent history contains T-04.04 implementation commit `d7c66ed`. This verifies that the T-04.04 repository work is present on the current `develop` branch.
- The T-04.04 domain and repository files are present. Existing behavior remains read-only and repository responsibilities are not reassigned to T-04.05.
- Repository source reconciliation found that `SavingsRepository.TransactionsByNIK` filtered `TanggalPosting IS NOT NULL`. The Project Owner confirmed the filter is no longer used for T-04.05 and approved adding the repository source/test paths in Section 6. The savings repository query will return all member rows; summary and mutation services apply their distinct approved query rules.

## 3. Crosswalk, Acceptance Criteria, and Required Output

- No prior T-04.05-to-BE crosswalk was found. On 25 December 2026, the Project Owner approved the following T-04.05-specific many-to-many crosswalk. The T-04.04 crosswalk is not reused.
- Roadmap REV27 provides the T-04.05 parent task and the exact nine subtask names, but it does not provide T-04.05 Acceptance Criteria wording.
- Acceptance Criteria Matrix v1.5 has no T-04.05 rows or native AC IDs. On 25 December 2026, the Project Owner approved the content of the per-subtask criteria summarized in Section 5; no new AC IDs or separate formal matrix wording have been assigned.
- Task Outputs Matrix v1.0 APPROVED has no T-04.05 Required Output row. The Project Owner selected the Roadmap-level deliverable wording, **Backend Business Logic Module**, as T-04.05 Required Output. The reconstructed v2.0 matrix is not used to fill or alter this choice.
- The mapping records business-logic traceability only. It does not transfer repository, handler, API, response-mapping, or other layer responsibilities from the BE tasks to T-04.05.

| T-04.05 subtask | Approved related BE task(s) |
|---|---|
| T-04.05.01 | BE-04-06 Complete Activation; BE-05-01 Login |
| T-04.05.02 | BE-07-02 Get Savings Summary; BE-07-06 Savings Balance Calculation |
| T-04.05.03 | BE-08-02 Get Savings Mutations; BE-08-03 Month & Year Filter |
| T-04.05.04 | BE-09-03 Get Loans; BE-09-07 Loan Filter Implementation |
| T-04.05.05 | BE-09-04 Get Loan Details |
| T-04.05.06 | BE-09-04 Get Loan Details; BE-09-10 Loan Calculation Validation |
| T-04.05.07 | BE-09-05 Get Loan Installments; BE-09-07 Loan Filter Implementation |
| T-04.05.08 | BE-10-05 Service Hours Configuration Validation; BE-10-06 Service Hours Evaluation; BE-10-10 Fail-Closed Handling |
| T-04.05.09 | BE-07-06 Savings Balance Calculation; BE-08-02 Get Savings Mutations; BE-08-03 Month & Year Filter; BE-09-03 Get Loans; BE-09-04 Get Loan Details; BE-09-05 Get Loan Installments; BE-09-10 Loan Calculation Validation; BE-10-05 Service Hours Configuration Validation; BE-10-06 Service Hours Evaluation; BE-10-10 Fail-Closed Handling |

## 4. Confirmed rules and unresolved decisions

The following existing rules remain applicable where relevant:

- `dbo.dbAnggota.Status = 1` is Active and `Status = 2` is Inactive.
- Savings transactions come from `dbo.dbKoperasi`; `dbo.dbAnggota` amounts are master/template values. The general posting rule remains subject to query-specific exceptions. For T-04.05, the Project Owner approved retrieving savings rows without a `TanggalPosting IS NOT NULL` filter for both summary and mutations.
- Simpanan Pokok, Simpanan Wajib, Simpanan Sukarela, and SimSuk2 remain separate. SimSuk2 withdrawal treatment is unresolved.
- Positive installment rows require `Cicilan > 0`. Any downstream posting filter must follow the specific approved query/business specification.
- `dbCicilan.JnsTransaksi IS NULL` maps to Pinjaman Reguler without changing the source value.
- Operational tables remain read-only. Financial calculations must not use `float32` or `float64` arithmetic. The Owner selected exact rational arithmetic with Go `math/big.Rat`, without rounding or Go-side formatting.

- **Project Owner decision, 25 December 2026:** the previously discussed loan rules in Handover Summary v65.0 sections 37.2-37.4 are final for T-04.05. A loan is included when all section 37.2 conditions hold: `NilaiPinjaman > 0`, `KaliCicilan > 0`, `Tanggal` is populated, the loan NIK matches `dbAnggota.NIK`, and transaction type is Reguler/Pendanaan/Sosial (reference ID 1/2/3). `flgApprove`, `dbAnggota.Status`, and `TanggalPosting` do not filter the loan; `FlagLunas` does not exclude a loan from the list/history. The meanings in sections 37.3-37.4 apply as documented. This owner decision resolves the conflict with the T-04.05 prompt Pending Investigation guardrail for these loan rules. It does not create AC wording or Required Output.
- **Project Owner financial decision, 25 December 2026:** Total Tabungan is `(SUM(SimPok+) + SUM(SimWjb+) + SUM(SimSuk+) + SUM(SimSuk2+)) - (SUM(SimPok-) + SUM(SimWjb-) + SUM(SimSuk-))`, sourced from `dbo.dbKoperasi`; do not round. The four component types remain separate in component results. This formula contains no SimSuk2 subtraction term; it does not establish a general SimSuk2 withdrawal mechanism.
- **Project Owner clarification, 25 December 2026:** for T-04.05 savings summary, apply the QRY-SAVINGS-001 exception: do not filter on `TanggalPosting` and retain its SQL `SUM`/NULL semantics without adding `COALESCE`. Keep four component results separate for T-04.05; the Owner-approved Total Tabungan formula adds those components without folding SimSuk2 into the SimSuk component.
- **Project Owner precision decision, 25 December 2026:** service-layer financial values use `math/big.Rat`. Each SQL Server FLOAT value received from the driver as `float64` is converted exactly with `Rat.SetFloat64`; all financial addition/subtraction uses rational arithmetic only. No rounding or formatting is performed in Go. NULL behavior follows the confirmed SQL `SUM` semantics (no `COALESCE`). API serialization/Flutter presentation remains outside T-04.05 and must follow its own approved contract.
- **Project Owner data-validity decision, 25 December 2026:** the Project Owner reports that Pengurus confirmed no correction, cancellation, or invalid installment records need to be excluded for T-04.05; existing data values are valid. For this task, installments meeting the confirmed `Cicilan > 0` and loan-match criteria are treated as valid, with no additional correction/cancellation filter. This task decision does not change PI-DD-05's global status in Handover v65.0.

The following items remain unresolved:

- Handover Summary v65.0 sections 37.9 and 37.11 document a remaining-principal formula and state that earlier MS Access validation was waived, not performed. On 25 December 2026, the Project Owner explicitly waived MS Access validation as a prerequisite for T-04.05.06 and considers that validation requirement complete by owner decision. No claim is made that MS Access validation was executed. T-05.09 remains a separate Roadmap task and its status is not changed.
- Handover Summary v65.0 sections 62.2-62.6 confirm daily per-day schedules, `HH:mm` minute precision, `Asia/Jakarta` as the backend time authority, the configured start as the inclusive opening boundary, the configured end as the closing boundary, immediate effect after configuration changes, and Fail Closed when the latest configuration cannot be obtained. The configuration table/schema and refresh/invalidation mechanism remain unresolved and belong to repository/integration scope; they do not change these confirmed evaluation rules.
- Handover Summary v65.0 sections 41.12-41.16 define mutation, loan, loan-detail, and installment-history selection/output/ordering. Their query-specific posting rules apply. For T-04.05, the Project Owner confirmed existing installment records are valid; no extra correction/cancellation filter is applied. PI-DD-05 remains open globally in Handover v65.0.

## 5. Approved AC content and nine-subtask readiness

The Project Owner approved the following per-subtask AC content on 25 December 2026. These are approved criterion subjects/content, not newly assigned AC IDs or verbatim rows from Matrix v1.5. Details listed as unresolved remain Pending Investigation and block dependent implementation.

| Subtask | Owner-approved AC content | Pending details |
|---|---|---|
| T-04.05.01 | Recognize `Status = 1` as Active and `Status = 2` as Inactive. | Other or NULL status values return `ErrUnknownMemberStatus` in the service; external API mapping remains with its owning task. |
| T-04.05.02 | Calculate separate savings components from `dbo.dbKoperasi`; calculate Total Tabungan with the Owner-approved formula and `math/big.Rat` without rounding. Use the QRY-SAVINGS-001 no-posting-filter and SQL `SUM`/NULL semantics. | General SimSuk2 withdrawal mechanism remains unresolved beyond this approved summary formula. |
| T-04.05.03 | Follow Handover section 41.12: one member and year/month; emit one item per non-NULL, nonzero component; preserve sign/type and deterministic order. | Pagination is owned by its separate specification/task; query ID is a working label, not an approved ID. |
| T-04.05.04 | Apply final loan criteria and list contract in Handover sections 37.2-37.4 and 41.13; default order is specified in section 41.16. | No additional correction/cancellation/invalid-installment exclusion is applied for T-04.05, per Owner confirmation. |
| T-04.05.05 | Apply final loan criteria and detail/schedule contract in Handover sections 41.13-41.14. | No additional correction/cancellation/invalid-installment exclusion is applied for T-04.05, per Owner confirmation. |
| T-04.05.06 | Calculate remaining principal under Handover sections 37.4 and 37.9 using `math/big.Rat` without rounding; MS Access validation prerequisite waived by Owner. | Validation prerequisite waived by Owner; no additional correction/cancellation/invalid-installment exclusion is applied for T-04.05. |
| T-04.05.07 | Follow Handover section 41.15: `Cicilan > 0`, no `TanggalPosting` filter, optional inclusive period filter, and deterministic newest-first order; NULL transaction type maps to Reguler without source mutation. | Owner confirmed existing cicilan records are valid; no additional correction/cancellation filter is applied for T-04.05. |
| T-04.05.08 | Evaluate using the confirmed service-hours rules in Handover sections 62.2-62.6. | Configuration table/schema and refresh/invalidation integration are outside the pure evaluation rule and remain unspecified. |
| T-04.05.09 | Test normal, empty, NULL, error, and edge conditions for approved rules. | Synthetic unit tests cover the implemented business logic. Race testing could not run because CGO is disabled; other unavailable tooling is listed in Section 7. |

The names below are copied from Roadmap REV27. The readiness table is historical task traceability; completion status is synchronized in Roadmap REV28.

| Subtask | Exact Roadmap wording | Readiness | Blocking item |
|---|---|---|---|
| T-04.05.01 | Mengimplementasikan validasi status anggota | Completed in Roadmap REV28 | Unknown/NULL status returns a service error; API mapping is owned by the API task. |
| T-04.05.02 | Mengimplementasikan perhitungan saldo simpanan | Completed in Roadmap REV28 | Uses the approved formula, exact rational arithmetic, SQL SUM/NULL behavior, and no posting filter. |
| T-04.05.03 | Mengimplementasikan pengambilan mutasi | Completed in Roadmap REV28 | Applies the specified year/month selection and no posting filter. |
| T-04.05.04 | Mengimplementasikan daftar pinjaman | Completed in Roadmap REV28 | Applies the approved loan eligibility, output, and ordering rules. |
| T-04.05.05 | Mengimplementasikan detail pinjaman | Completed in Roadmap REV28 | Applies the approved detail and schedule rules. |
| T-04.05.06 | Mengimplementasikan perhitungan sisa pokok sesuai rumus tervalidasi | Completed in Roadmap REV28 | MS Access comparison prerequisite was waived by Owner; no execution is claimed. |
| T-04.05.07 | Mengimplementasikan riwayat cicilan | Completed in Roadmap REV28 | Applies the specified positive-payment, period, NULL-type mapping, and ordering rules. |
| T-04.05.08 | Mengimplementasikan aturan jam layanan | Completed in Roadmap REV28 | Pure schedule evaluation is implemented; configuration schema and repository refresh remain outside service logic. |
| T-04.05.09 | Menguji business logic | Completed in Roadmap REV28 | Unit tests and available Go checks are recorded in Section 7; race/static/security tooling limitations remain. |

## 6. Approved Allowed Paths

The Project Owner approved the following proposed paths for T-04.05 readiness and any later authorized implementation:

- `docs/decisions/2026-12-25-t-04-05-readiness-and-scope.md` — task readiness, traceability, decisions, and scope boundaries.
- `backend/internal/service/*.go` — business logic only after the relevant task criteria and rules are resolved.
- `backend/internal/service/*_test.go` — isolated unit tests for approved business behavior using synthetic data.

The Project Owner later approved these additional repository paths for the T-04.05 savings query behavior: `backend/internal/repository/operational.go` and `backend/internal/repository/operational_test.go`. This authorization does not cover domain projections, HTTP handlers, API/OpenAPI contracts, schemas, authentication, production configuration, or Roadmap. If approved criteria require any additional path, obtain a path decision before editing it.

## 7. Checks and evidence

- The implementation was pushed on `feature/t-04-05-backend-business-logic` at commit `dde25fc` and subsequently merged into `develop` by PR #7 at merge commit `dcbffd5`.
- Canonical reference files were versioned without overwriting prior baselines: Roadmap REV28, Handover v66.0, and Documentation Baseline Manifest v48.0. Roadmap REV27, Handover v65.0, and Manifest v47.0 remain historical.
- Roadmap REV27 workbook was inspected for parent and subtask rows.
- Acceptance Criteria Matrix v1.5 and Task Outputs Matrix v1.0 APPROVED were inspected for T-04.05 rows; none were found.
- Handover Summary v65.0 and Backend Development Plan v1.0 were reviewed for dependency, business-rule, and outstanding-decision context.
- Implemented service logic for member status, savings summary, savings mutations, loan list/detail/installment history, and service-hours evaluation under `backend/internal/service/`.
- Updated `SavingsRepository.TransactionsByNIK` and its repository test to return all member savings rows without a `TanggalPosting IS NOT NULL` predicate, as explicitly approved by the Project Owner.
- Added synthetic unit tests for savings, loans, and service-hours behavior. `go test -count=1 -cover ./internal/service ./internal/repository` passed: service 84.5%, repository 95.3% statement coverage.
- `go test ./...`, `go vet ./...`, `go build -buildvcs=false ./...`, `gofmt -d` on changed Go files, and `git diff --check` passed.
- `go test -race ./...` could not run because CGO is disabled in the environment (`-race requires cgo`). `goimports`, `golangci-lint`, and `govulncheck` are not installed. No database integration or MS Access comparison was run; MS Access comparison for T-04.05.06 was explicitly waived by the Project Owner.
- Repository/source and service tests use synthetic fixtures; no operational database was modified.
- No API/OpenAPI, database schema, handler, or production configuration changes were made. Roadmap REV28 is a documentation/status synchronization only; no production state was changed.

## 8. Remaining integration and status notes

The approved crosswalk is recorded in Section 3. Go service financial arithmetic uses exact `math/big.Rat` values with no rounding or formatting. The Owner-approved savings formula and QRY-SAVINGS-001 no-posting-filter/NULL behavior are confirmed and implemented for T-04.05. Current installment data validity is confirmed for T-04.05; global PI-DD-05 in Handover v65.0 is unchanged. The MS Access validation prerequisite for T-04.05.06 was waived and closed by Owner decision; no validation execution is claimed.

Roadmap REV28 records T-04.05 Completed and preserves the approved Roadmap-level Required Output `Backend Business Logic Module`. Handover v66.0 section 154 records approved AC content without assigning new native IDs and the approved many-to-many crosswalk. Acceptance Criteria Matrix v1.8 remains unchanged because formal T-04.05 AC IDs were not assigned. Task Outputs Matrix v1.0 APPROVED remains unchanged because the Owner selected a Roadmap-level deliverable and that wording is present in the Roadmap. Manifest v48.0 records these dispositions. MS Access validation was waived, not executed. Configuration schema/refresh integration for service hours remains outside these pure evaluation functions. Unknown/NULL member status is surfaced as `ErrUnknownMemberStatus`; its external API mapping remains for the owning API task. Global PI-DD-05 and the separate T-05.09 status remain unchanged.
