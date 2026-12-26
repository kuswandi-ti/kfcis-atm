# Service Hours Configuration Table Schema Specification

**Task:** BE-10-01 — Define Service Hours Configuration Table
**Required Output:** Service Hours Configuration Table Schema Specification
**Output path:** `docs/database/service-hours-configuration.md`
**Status:** Schema design approved by the Project Owner; physical table created in Development on 26 December 2026.
**Decision date:** 26 December 2026

## 1. Scope and status boundary

The Project Owner approved this output name and path and directed BE-10-01 to define the table schema only. AC01 and AC03 remain blocked pending canonical reconciliation. The approved migration subsequently created the physical Development table; this does not declare BE-10-01 complete.

The only write allowed for this output is this design document. Table creation belongs to BE-10-02. Configuration data preparation and repository/runtime validation belong to their separately tracked tasks.

## 2. Authoritative confirmed requirements

- Service hours apply every day, Monday through Sunday. No holiday exceptions or special schedules are defined.
- Each day may have different opening and closing times.
- The schedule is stored in a dedicated SQL Server table and is changed directly by Pengurus in SQL Server; a separate operational application is not required.
- No Active/Inactive field has been approved.
- Configured times use 24-hour `HH:mm` precision to the minute. Opening is inclusive; the configured closing time is the boundary at which service is closed.
- The authoritative timezone is `Asia/Jakarta` (WIB). A schedule change takes effect immediately after it is saved.
- The latest configuration must be read without a stale cache. If it cannot be obtained, protected member-service behavior fails closed. A daily range cannot cross midnight.
- A confirmed closed service and unavailable/invalid configuration are distinct conditions. The Owner approved `403 SERVICE_CLOSED` for closed service and `503 SERVICE_UNAVAILABLE` for unavailable or invalid configuration.

## 3. Source conflict and open decision

The Project Owner decided on 26 December 2026 to use the table name `tbl_service_hours` and approved the SQL Server schema qualifier `dbo`, making the approved fully qualified name `dbo.tbl_service_hours`. This Owner decision resolves the previously recorded table-name question. It is synchronized in Project Handover Summary v70.0 §§155–158 and Backend Development Plan v1.1 §9.

The BE-10-01 task instruction v1.3 also points to Roadmap REV11 and Handover v46, while the available project baseline is Roadmap REV28/Handover v66. This version mismatch is recorded and has not been silently reconciled.

## 4. Approved logical row model

One row per weekday, with a unique weekday key and one start/end interval for that day. This model follows the confirmed seven-day schedule and avoids adding holiday, special-schedule, or Active/Inactive concepts.

| Column | SQL Server type | Approved rule | Status |
|---|---|---|---|
| `hari` | `tinyint` | Values 1–7; Monday=1 through Sunday=7; primary key | Owner approved |
| `jam_buka` | `time(0)` | Required; minute precision | Owner approved |
| `jam_tutup` | `time(0)` | Required; minute precision; greater than `jam_buka` | Owner approved |

The three Owner-provided columns are sufficient for the approved one-period-per-day schedule. No additional data column is recommended. The primary key on `hari` enforces at most one row per day. Check constraints restrict `hari` to 1–7 and require `jam_buka < jam_tutup`. No surrogate identifier, `is_active`, holiday flag, special schedule, audit timestamp, or credential column is included because the approved requirements do not call for them. If audit metadata becomes a requirement, it should be decided separately rather than added by default.

The schema alone cannot guarantee that all seven weekday rows exist. Completeness checking and the response when a day is missing are runtime validation responsibilities and remain outside this schema-only task until the AC/scope reconciliation is recorded.

## 5. Remaining decisions and follow-up

1. Before BE-10-02 creates the table, define the operational permission model for direct Pengurus edits, including separation of Development and Production database principals. No role or grant is invented here.
2. Reconcile AC01/AC03 with the schema-only BE-10-01 scope in the canonical task instruction/AC traceability. Per Owner direction, these AC remain Blocked until then.

## 6. AC and verification disposition

The exact AC wording below is copied from Acceptance Criteria Matrix v1.8; no wording is changed.

| AC ID | Exact acceptance criterion | Current disposition |
|---|---|---|
| BE-10-01-AC01 | Konfigurasi yang termasuk scope dapat dimuat dari sumber konfigurasi yang ditetapkan dan tersedia bagi komponen pemakainya. | **Blocked** — runtime loading/repository is outside the Owner-approved schema-only scope and requires canonical AC reconciliation. |
| BE-10-01-AC02 | Credential, secret, dan nilai sensitif tidak di-hardcode atau dicatat ke log; contoh konfigurasi tidak berisi secret aktif. | **Not Run** — no runtime source/config/log change is part of this design-only output. |
| BE-10-01-AC03 | Konfigurasi valid diterima dan konfigurasi wajib yang hilang/tidak valid menghasilkan error yang jelas dan dapat diuji. | **Blocked** — runtime validation/error behavior is outside the Owner-approved schema-only scope and requires canonical AC reconciliation. |

BE-10-01 was a design-only output. The Project Owner subsequently approved and the team applied the table migration in Development on 26 December 2026. Metadata verified the table, primary key, and two check constraints; no rows or grants were added. This does not establish BE-10-01 acceptance or Production deployment.

## 7. References

- Project Handover Summary v70.0 §§62.2–62.8 and 155–158.
- Backend Development Plan v1.1 §§4 and 9.
- Development Task Backlog & Dependency Matrix FINAL v1.1: BE-10-01 and BE-10-02/03/04/05/06 dependency rows.
- Acceptance Criteria Matrix v1.8: BE-10-01-AC01 through BE-10-01-AC03.
- Task Outputs Matrix v2.0 (reconstructed): BE-10-01 output fields were Pending Investigation; the Project Owner approved the output name and path recorded above on 26 December 2026.
- Codex Task Instruction BE-10-01 v1.3 §§4–7; its stale source-version references and AC/output gaps remain recorded above.
- Project Owner decision (26 December 2026): table name `tbl_service_hours`; columns `hari`, `jam_buka`, `jam_tutup`; one record per day.
- Project Owner approval (26 December 2026): `dbo` qualifier, `hari` `tinyint` primary key with Monday=1 through Sunday=7 mapping, `jam_buka`/`jam_tutup` `time(0)`, and checks for day range and `jam_buka < jam_tutup`.
