# T-04.04 Readiness, Traceability, and Allowed Paths

**Task:** T-04.04 — Database Repository Layer
**Decision date:** 25 December 2026
**Decision authority:** Project Owner direction in the task conversation
**Status:** Approved for implementation within the paths and boundaries below

## 1. Purpose

This record closes the readiness gaps identified before implementation of T-04.04. It establishes traceability to existing backend task outputs and acceptance criteria without changing their IDs or wording. It does not change Roadmap status or claim that any implementation or AC is complete.

## 2. Dependency and repository readiness

- Master Project Development Roadmap REV26 records T-04.03 Completed and T-04.04 Not Started, with T-04.03 as the direct dependency.
- The current repository is on `develop` with a clean working tree. Go 1.27.5 is available.
- The shared SQL Server handle is implemented in `backend/internal/database` and owned by the application composition root in `backend/internal/app`.
- The repository and operational domain packages do not yet exist.
- The existing T-04.01 crosswalk does not apply to T-04.04. This record establishes the T-04.04-specific mapping below, as authorized by the Project Owner.

## 3. Approved crosswalk

The BE-02 tasks are cross-cutting technical responsibilities for T-04.04. Their mappings are many-to-many; the mapping does not change the identity or scope of any BE task.

| T-04.04 subtask | Mapped backend task(s) | Mapping rationale |
|---|---|---|
| T-04.04.01 Repository anggota | BE-02-05, BE-02-06, BE-02-07 | Repository foundation, mapping, and parameterized retrieval apply to the member repository. |
| T-04.04.02 Repository simpanan | BE-02-05, BE-02-06, BE-02-07 | Repository foundation, mapping, and parameterized retrieval apply to savings transactions. |
| T-04.04.03 Repository pinjaman | BE-02-05, BE-02-06, BE-02-07 | Repository foundation, mapping, and parameterized retrieval apply to loan records. |
| T-04.04.04 Repository cicilan | BE-02-05, BE-02-06, BE-02-07 | Repository foundation, mapping, and parameterized retrieval apply to installment records. |
| T-04.04.05 Repository jenis transaksi | BE-02-05, BE-02-06, BE-02-07 | Repository foundation, mapping, and parameterized lookup apply to transaction types. |
| T-04.04.06 Query implementation | BE-02-07 | This subtask implements the approved parameterized SQL queries used by the repositories. |
| T-04.04.07 Result mapping | BE-02-06 | This subtask maps SQL Server values to operational domain projections. |
| T-04.04.08 Repository testing | BE-02-05, BE-02-06, BE-02-07 | Tests provide evidence for repository behavior, mapping, parameter binding, and read-only access. |

BE-02-05, BE-02-06, and BE-02-07 retain their own Hard dependencies from Backlog/Dependency Matrix FINAL v1.1. Within T-04.04, implement in dependency order: repository foundation, mapping, then parameterized queries; tests cover the combined result.

## 4. Acceptance criteria and required outputs

No T-04.04-specific AC IDs or Required Output rows were found in AC Matrix v1.5 or Task Outputs Matrix v1.0. For T-04.04 verification, use the exact existing ACs and output definitions for the mapped BE-02 tasks. Do not create T-04.04 AC IDs or rewrite the source wording.

### 4.1 Acceptance criteria used

| AC ID | Exact wording | Source |
|---|---|---|
| BE-02-05-AC01 | Komponen repository/data source menjalankan query atau akses data yang menjadi tanggung jawab task dan mengembalikan model/hasil sesuai kontrak. | Acceptance Criteria Matrix v1.5 |
| BE-02-05-AC02 | Mapping dan filter tidak mengubah makna data sumber; akses ke tabel operasional tetap read-only. | Acceptance Criteria Matrix v1.5 |
| BE-02-05-AC03 | Pengujian mencakup hasil data, hasil kosong, error database, dan parameter/filter yang relevan. | Acceptance Criteria Matrix v1.5 |
| BE-02-06-AC01 | Fungsi utama 'Database-to-Domain Mapping' diimplementasikan sesuai scope task dan spesifikasi proyek yang telah disetujui. | Acceptance Criteria Matrix v1.5 |
| BE-02-06-AC02 | Implementasi mengikuti arsitektur, coding standards, dependency, dan batas perubahan yang berlaku; tidak menambahkan scope baru. | Acceptance Criteria Matrix v1.5 |
| BE-02-06-AC03 | Bukti pengujian yang relevan tersedia dan berhasil; hasil normal serta kondisi gagal yang relevan telah diperiksa. | Acceptance Criteria Matrix v1.5 |
| BE-02-07-AC01 | Query menggunakan parameter binding; tidak membangun SQL dari input pengguna secara langsung. | Acceptance Criteria Matrix v1.5 |
| BE-02-07-AC02 | Operasi terhadap lima tabel operasional dibatasi read-only; tidak ada INSERT, UPDATE, DELETE, atau perubahan schema. | Acceptance Criteria Matrix v1.5 |
| BE-02-07-AC03 | Pengujian membuktikan query valid berjalan dan input berbahaya/tidak valid tidak mengubah data. | Acceptance Criteria Matrix v1.5 |

The task completion report must show all nine mapped ACs individually with actual evidence. The report must state that these are mapped BE-02 ACs, not T-04.04-native AC IDs. No Roadmap status is changed by this record.

### 4.2 Required outputs used

The Required Output and Output Location/Reference are taken verbatim from Task Outputs Matrix v1.0 for the mapped tasks:

| Task | Required Output | Output Location / Reference |
|---|---|---|
| BE-02-05 | Abstraksi/pola query repository dan helper yang diperlukan oleh repository fitur. | Package repository/database backend. |
| BE-02-06 | Mapper dari row/tipe SQL Server ke domain model sesuai data dictionary yang dikonfirmasi. | Package mapper/repository backend. |
| BE-02-07 | Query SQL berparameter untuk pola akses yang menjadi cakupan task; tanpa string concatenation input pengguna. | Query/repository backend terkait. |

The mapped output locations resolve to the specific Allowed Paths in §6. The completion report must separately document that no native T-04.04 Required Output row exists in the historical matrix.

## 5. Query and domain mapping decisions

### 5.1 Authoritative sources

- The five SQL schema scripts in `10_Value` define table/column names and SQL types.
- Handover Summary v64.0 supplies the confirmed operational interpretations listed below.
- No separate approved Database Query Specification or operational data dictionary was present in the reference folder. The implementation therefore uses only the explicit rules below and does not introduce status, aggregation, or posting filters beyond them.

### 5.2 Repository query boundaries

| Repository | Query boundary |
|---|---|
| Anggota | Retrieve by parameterized `NIK`. Return the source `Status`; do not apply an active-member business decision in the repository. |
| Simpanan | Retrieve transaction rows from `dbo.dbKoperasi` by parameterized `NIK` and `TanggalPosting IS NOT NULL`. Do not aggregate balances; keep SimSuk2 fields separate. |
| Pinjaman | Retrieve source rows by parameterized `NIK` without filtering `flgApprove`, `TanggalPosting`, or `FlagLunas`. Valid/display eligibility remains Pending Investigation for a later business-logic decision. |
| Cicilan | Retrieve by parameterized `NIK` with `Cicilan > 0`. Do not add a posting filter; posting validity is still unresolved. Preserve nullable `JnsTransaksi` as stored. |
| Jenis transaksi | Support parameterized lookup by `cbJenisTransaksi.ID`, the confirmed relation target from pinjaman/cicilan. |

No ordering, pagination, aggregate, join, or additional filter is added without an approved task-specific requirement. All five tables remain SELECT-only in application code.

### 5.3 Domain projection and SQL type mapping

The five domain projections may contain only columns present in the supplied schema scripts. Nullable SQL columns remain nullable in Go so SQL `NULL` is not silently changed to a zero value. Mapping is direct and performs no business calculation or normalization.

| SQL Server type | Go projection type |
|---|---|
| `nvarchar` | `string` (nullable columns represented as nullable values) |
| `int` | `int32` (nullable columns represented as nullable values) |
| `smallint` | `int16` (nullable columns represented as nullable values) |
| `bit` | `bool` (nullable columns represented as nullable values) |
| `datetime` | `time.Time` (nullable columns represented as nullable values) |
| `float` | `float64` (nullable columns represented as nullable values); no arithmetic is performed in repository/domain mapping |
| SQL Server `timestamp` / `rowversion` | Omitted from member-facing operational projections because it is database concurrency metadata, not an approved member data field |

This mapping does not define JSON/API serialization. Financial formulas, balances, loan eligibility, posting behavior beyond the explicit savings/cicilan filters, and service rules remain outside this task.

## 6. Allowed Paths

The Project Owner authorizes writes only to:

- `docs/decisions/2026-12-25-t-04-04-readiness-and-scope.md` — this approved scope/readiness record.
- `backend/internal/domain/operational.go` — the five schema-backed operational projections described in §5.3.
- `backend/internal/repository/operational.go` — read-only repositories and parameterized queries described in §5.2.
- `backend/internal/repository/operational_test.go` — isolated repository/query/mapping tests using the standard Go test package and synthetic rows.
- `backend/internal/repository/operational_integration_test.go` — build-tagged, read-only SQL Server Development query validation using synthetic no-match identifiers and `.env` connection configuration.

Do not change `go.mod`, database schema/scripts, existing database connection lifecycle, API handlers, services, OpenAPI, Roadmap, Backlog, Acceptance Criteria Matrix, or external reference files under this task. Do not add third-party test dependencies. If implementation requires any additional path, stop and request a path decision.

## 7. Open items preserved

The following remain Pending Investigation and must not be resolved in repository code:

- Pinjaman validity/display rules for approval, posting, and paid status.
- Whether posted cicilan is required for any downstream financial calculation or display.
- Final SimSuk2 withdrawal interpretation and any balance formula.
- Financial calculation precision/library behavior (no financial calculations are in T-04.04).
- API serialization and endpoint-specific data selection.

## 8. Approval and status boundary

This record authorizes implementation within §6 only. T-04.04 and its eight Roadmap subtasks remain Not Started until source changes and test evidence exist. It does not grant authority to update Roadmap status, commit, push, merge, or change database permissions.

## 9. Implementation evidence

The five authorized files in §6 were created or updated. The five repositories use the shared `*sql.DB`, parameter binding, context-aware queries, explicit NULL mapping, row closing, and `rows.Err()` handling. No application write statement is present in the repository source.

### 9.1 AC verification status

| AC ID | Status | Evidence |
|---|---|---|
| BE-02-05-AC01 | Pass | Unit tests exercise all repository methods and mapping; all five repository queries also ran against SQL Server Development with a synthetic no-match probe. |
| BE-02-05-AC02 | Pass | Static review confirms source data is mapped without calculations; repository SQL is SELECT-only and applies only the approved savings/cicilan filters. |
| BE-02-05-AC03 | Pass | `go test ./...` covers populated/empty results, NULLs, query errors, iteration errors, and bound inputs. |
| BE-02-06-AC01 | Pass | Five schema-backed projections and result mappings are implemented; representative values and NULLs are tested. |
| BE-02-06-AC02 | Pass | Changes stay within approved paths, use the shared handle, and add no dependency or other task scope. |
| BE-02-06-AC03 | Pass | Unit tests cover normal, empty, NULL, query-error, and iteration-error cases. Repository coverage is 95.3%. |
| BE-02-07-AC01 | Pass | All input predicates use `@p1` binding; hostile fixture input remains outside SQL text. |
| BE-02-07-AC02 | Pass | All five repository statements are SELECT-only; static review and test assertions find no operational DML/DDL. |
| BE-02-07-AC03 | Pass | Unit tests bind hostile input as data; the five actual SQL Server queries ran with synthetic no-match inputs; static review confirms no write statement exists in the repository. |

These statuses apply to the mapped BE-02 criteria described in §4, not native T-04.04 AC IDs.

### 9.2 Checks run

- `go test ./...` — Pass.
- `go test -cover ./internal/repository` — Pass, 95.3% statement coverage.
- `go test -tags integration ./internal/database` — Pass; Development connection and operational-permission metadata checks only, not repository query integration.
- `go test -tags integration ./internal/repository` — Pass; all five repository queries ran on the configured Development SQL Server and returned the expected no-match outcomes for synthetic identifiers.
- `go build -buildvcs=false ./...` — Pass. VCS stamping was disabled for this command because Git ownership protection prevented Go from obtaining repository metadata.
- `go vet -buildvcs=false ./...` — Pass.
- `gofmt -d` for all changed Go files — no output; formatted.
- `go test -race ./...` — Not Run successfully; Go reported that race requires CGO, while `CGO_ENABLED=0` and no C compiler is available.
- `goimports`, `golangci-lint`, and `govulncheck` — Not Run; executables are unavailable in the environment.
- SQL Server repository integration tests use synthetic identifiers that cannot match source NIK values and a negative transaction-type ID; they validate SQL execution and empty-result behavior without depending on or returning member data. The test does not create or modify fixture rows.
