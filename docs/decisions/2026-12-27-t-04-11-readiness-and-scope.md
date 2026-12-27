# T-04.11 — Scope implementasi dan batas keputusan

Tanggal: 27 Desember 2026.

## Otorisasi dan baseline

Project Owner menyatakan: "Saya memberi persetujuan scope, keputusan, serta write paths" setelah laporan analisis read-only T-04.11. Persetujuan berlaku untuk scope dan kandidat path yang disajikan dalam laporan tersebut. Persetujuan tidak mengisi nilai kontrak yang sebelumnya belum diusulkan.

Baseline yang dibaca langsung dari `D:/source/projects/kfcis/_task_references/02_Project_Baselines`: Roadmap REV34, Handover v75.0, Manifest v57.0, Change Register v5.1. T-04.11 dan tujuh subtasks Not Started; dependency hanya T-04.01 (Completed, 7/7). Required Output parent: `Logging & Error Handling Module`. Tidak ada perubahan Roadmap dalam pekerjaan ini.

Git awal: `develop`, `c4ca179`, working tree bersih. PR #14 T-04.10 merged ke develop; source `c0463c2`. Penerimaan T-04.10 tetap terbatas subset Development/repository-level. Baseline di luar repository tidak otomatis tersinkron ke GitHub atau Project Sources.

## Crosswalk dan sumber output

Pemetaan berikut diusulkan pada analisis dan termasuk scope yang disetujui. Pemetaan tidak mengubah dependency atau menyatakan task BE diterima.

| Subtask | Kontributor teknis | Sumber |
|---|---|---|
| .01 logging service | Logger bootstrap/config, BE-03-04 | Handover §50.7–50.9; Coding Standards §8 |
| .02 centralized error handler | BE-03-05/06, recovery BE-03-03 | Handover §50.6, §65.6, §66.8 |
| .03 request logging | BE-03-04 dan BE-03-02 | Handover §50.7 |
| .04 authentication audit | Operasi BE-04/05/06, audit SQL existing | Handover §59.3–59.4; keputusan schema T-04.07 |
| .05 database error logging | HTTP error boundary, repository existing | Handover §50.6/50.8, §66.8 |
| .06 secret exclusion | Logging, recovery, error/audit | Handover §60.6, §66.8 |
| .07 health check | BE-02-03 sebagai kontributor connectivity; dua endpoint operasional Development | Kontrak disetujui Owner pada bagian health di bawah; tidak mengubah AC BE-02-03 |

AC workbook v1.8 memuat 480 kriteria/160 task IDs, termasuk 78 task BE; tidak ada AC langsung T-04.11. Approved adalah persetujuan kriteria. AC BE-03-02/03/04/05/06 masing-masing AC01–03 tetap immutable. Backend Development Plan v1.1 §10 meminta klarifikasi tanggung jawab BE-03-05-AC01/02 yang memakai wording state UI; tidak dinyatakan Pass melalui interpretasi sepihak.

Task Outputs historis `KFCIS_T-02.31.06_Task_Outputs_v1.0_APPROVED.xlsx` tersedia dan dibaca: BE-03.04 menyediakan structured access logging/redaksi di package middleware/observability; BE-03.05 menyediakan mapping error HTTP/OpenAPI di package error/transport; BE-03.03 menyediakan recovery middleware; BE-02.03 menyediakan connectivity check database. Sumber v2.0 RECONSTRUCTED memuat gap historis dan tidak menghapus output yang ditemukan pada v1.0. Instruction v1.3 yang masih merujuk REV11/AC v1.5/output belum tersedia dibaca sebagai riwayat sumber; baseline terbaru tidak diubah.

Hard dependencies BE-03-03: BE-03-01/02; BE-03-04: BE-03-02/03; BE-03-05: BE-03-01. Keberadaan router/request ID bukan acceptance seluruh task BE; hasil implementasi dilaporkan per komponen untuk review Owner.

## Scope teknis

Implementasi terbatas composition autentikasi Development yang telah dirakit: logger JSON bersama, access logging, observasi error terpusat, pemusatan mapping transport existing, recovery, dan pengujian redaksi. Request ID tetap dari middleware existing. Operational log memakai stdout/stderr; aplikasi tidak mengelola file log/rotasi/retensi.

Log hanya menggunakan metadata yang dipilih secara eksplisit. Path berupa pola route server, bukan URL mentah, query, atau nilai identifier. Penyebab SQL/timeout dapat diklasifikasikan tanpa mencatat `err.Error()`, query, parameter, atau credential. Panic payload tidak diserialisasi. Stack internal hanya memakai frame tanpa argumen, tidak dikirim ke client. Error request dicatat sekali pada boundary; access record memiliki tujuan terpisah.

Mapping endpoint dan pesan existing dipertahankan, termasuk 401 sesi invalid, 403 inactive, dan 503 dependency unavailable. Recovery memakai 500 `INTERNAL_ERROR` dari kontrak terkini; contoh konseptual `INTERNAL_SERVER_ERROR`/`request_id` pada arsitektur lama tidak menggantikan OpenAPI `error.requestId`.

## Allowed paths yang disetujui

- `backend/internal/app/logging.go`, `logging_test.go`, `backend/cmd/api/main.go`.
- `backend/internal/middleware/access_logging.go`, `access_logging_test.go`, `recovery.go`, `recovery_test.go`.
- `backend/internal/handler/errors.go`, `errors_test.go`, serta penyesuaian terbatas `authentication.go`, `password_management.go`, `json.go` dan test pasangannya.
- `backend/internal/app/authentication.go`, `authentication_middleware.go`, `server.go` dan test terkait.
- Dokumen ini, `testing/T-04.11-verification-evidence.md`, `backend/README.md`.

Tambahan khusus health yang disetujui setelah pembahasan kontrak: `backend/internal/handler/health.go`, `health_test.go`, `backend/internal/app/health.go`, `health_test.go`, penyesuaian `backend/internal/app/authentication.go` dan test terkait, serta `openapi.yaml` hanya untuk kontrak health. Persetujuan paths sebelumnya tetap berlaku.

Path lain tetap restricted, termasuk baseline eksternal/Roadmap, bagian OpenAPI di luar health, migration/schema, secret/environment, Production, dan mobile. Tambahan repository/service audit yang kemudian disetujui dicatat pada bagian kebijakan audit di bawah. Tidak ada commit/push/PR/merge, perubahan permission, tabel operasional, atau dependency Go baru yang diotorisasi.

## Kontrak health disetujui — T-04.11.07

Setelah menjawab "Belum ada" atas pertanyaan awal kontrak, Owner membahas proposal dua endpoint dan kemudian menyatakan **"Saya menyetujui kontrak dan tambahan write paths ini untuk diimplementasikan"**. Keputusan berikut menggantikan Pending Investigation mekanisme health untuk subset Development; Handover §49.9/§63.13 tetap merupakan snapshot desain sebelum keputusan ini. Roadmap tidak diubah oleh persetujuan implementasi.

| Endpoint | Hasil |
|---|---|
| `GET /api/v1/health/live` | 200 `{"data":{"status":"alive"}}`; tanpa akses database. |
| `GET /api/v1/health/ready` | `PingContext` pada shared `*sql.DB` untuk setiap request; berhasil 200 `{"data":{"status":"ready"}}`, gagal/timeout 503 `SERVICE_UNAVAILABLE` dengan envelope existing. |

- Composition Development saja. Tanpa Bearer, activation/reset credential, atau session. Peer koneksi wajib loopback; forwarding headers tidak dipercaya. Peer bukan loopback/malformed ditolak 403 `ACCESS_DENIED` sebelum probe dengan pesan ACCESS_DENIED existing pada OpenAPI dan `retryable=false`.
- Method selain GET ditolak 405 `INVALID_REQUEST`, pesan existing `Permintaan tidak valid.`, dan `Allow: GET`. Pemeriksaan peer mendahului method; HEAD tidak menjadi operasi yang didukung.
- Health berada di luar global/peer/endpoint authentication limiter dan service-hours gate, tetapi tetap di dalam request timeout, request ID, access logging, serta recovery. Health tidak menulis audit SQL.
- Timeout probe adalah `min(DB_CONNECT_TIMEOUT, AUTH_REQUEST_TIMEOUT)` dan mengikuti cancellation/deadline request. Keduanya menggunakan konfigurasi existing yang positif. Tidak ada default angka baru, cache, retry, atau goroutine probe latar.
- Semua response health memakai `Cache-Control: no-store`, JSON transport existing, dan `X-Request-ID`. Error JSON memakai ID yang sama pada `error.requestId`. Panic mengikuti 500 `INTERNAL_ERROR` existing.
- Tidak membaca data anggota, tabel operasional, permission metadata, email provider, Cloudflare, maupun layanan eksternal. Ping berhasil hanya menyatakan konektivitas SQL pada saat probe, bukan kesiapan seluruh fitur, permission, schema, atau dependency lain.
- Perubahan kebijakan startup dan maintenance dikecualikan: ketika proses berhenti, monitor mendapatkan kegagalan koneksi, bukan response health. Tidak menghapus privilege check atau mengubah kebijakan kegagalan maintenance demi menyalakan health.
- OpenAPI ditambah hanya dua operasi health; tidak ada perubahan deviceId, feature contract, konfigurasi Tunnel, atau Production.

Verifikasi yang disepakati: live tanpa database, ready berhasil/gagal/timeout/cancel, gagal→pulih tanpa cache/retry, pembatasan peer/method, X-Request-ID/error/log, serta wiring di luar limiter autentikasi. Gunakan stub atau database/sql fixture tanpa SQL Server live dan tanpa data operasional.

## Status keputusan dan item terbuka

1. Health: kontrak subset Development telah disetujui sebagaimana bagian di atas. Hasil implementasi .07 kemudian diterima Owner bersama paket T-04.11; lihat bagian penerimaan hasil di akhir dokumen. Persetujuan kontrak awal dan acceptance hasil merupakan kejadian terpisah.
2. Audit: kebijakan SQL utama, JSON metadata setelah commit, cakupan event, dan tambahan paths telah disetujui pada bagian berikut serta diimplementasikan. Bukti transaksi, savepoint, redaksi, dan kegagalan audit tersedia pada dokumen verifikasi §8. Access log tetap mempunyai tujuan terpisah dari audit.
3. Startup outage: `main.go` berhenti ketika startup ping gagal, berbeda dengan Handover §63.5. Perbaikan lifecycle, privilege check, dan maintenance memerlukan keputusan konkret; perubahan logging tidak diam-diam mengubahnya.
4. Klarifikasi tanggung jawab BE-03-05-AC01/02/03 telah disetujui sebagaimana bagian berikut. Wording workbook tetap dipertahankan; penerimaan hasil oleh Owner dicatat terpisah di akhir dokumen dan tidak mengubah status task BE.

Retensi/rotasi/collection/storage log dan retensi audit numerik tetap Pending Investigation. Retensi OTP 90 hari bukan retensi audit. Perbedaan deviceId UUID v4 dengan OpenAPI tetap follow-up terpisah. Route account/dashboard/savings/loans yang belum dirakit dan Production tidak termasuk bukti.

## Klarifikasi AC dan kebijakan audit disetujui

Owner menyatakan **"Saya menyetujui paket klarifikasi AC, kebijakan audit, dan tambahan write paths ini untuk diimplementasikan"** setelah membaca proposal penutupan gap. Keputusan ini menyelesaikan item audit/klarifikasi di atas untuk subset Development. Persetujuan implementasi bukan penerimaan hasil test atau status Completed.

Wording BE-03-05-AC01/02/03 pada AC v1.8 tetap immutable. AC01 diterapkan pada konsistensi hasil HTTP, validasi, envelope, dan request ID lintas auth/password/health yang dirakit. AC02 diterapkan pada kegagalan/empty/timeout, response parsial, serta pemulihan dengan pemeriksaan terbaru tanpa mengubah error menjadi sukses kosong/data usang. Tampilan loading/UI berada di luar modul backend, sesuai Required Output historis BE-03.05. AC03 dibuktikan oleh test lintas operasi dan regresi backend. Ini klarifikasi tanggung jawab, bukan perubahan wording, pembuatan AC ID, implementasi Flutter, atau penerimaan seluruh task BE.

SQL append-only tetap bukti audit utama. JSON `log_type=auth_audit` menjadi salinan metadata setelah commit berhasil, mengikuti LOG_LEVEL; penyimpanan SQL tidak terfilter. JSON hanya memuat ID audit, waktu UTC, event type, outcome, failure category dan request ID, ditambah metadata dasar logger. NIK/email/device/session ID/credential/hash tidak disalin ke JSON. Rollback penuh maupun rollback savepoint membuang calon JSON event yang dibatalkan; commit gagal tidak dinyatakan committed. SQL dan stdout bukan satu transaksi terdistribusi: JSON tidak menggantikan durabilitas SQL atau menyediakan replay setelah process crash.

Event yang kurang dilengkapi berdasarkan Handover §59.3 dan transisi/predicate existing, tanpa mengubah expiry/revocation/eligibility. OTPExpired existing diintegrasikan, bukan menetapkan aturan retensi baru. Audit kegagalan keputusan bisnis disimpan sebelum mengembalikan error existing bila transaksi masih valid; SQL failure ditangani sebagai error teknis, tanpa mengarang audit berhasil. Kegagalan audit delivery setelah password committed atau pada response anti-enumeration reset dicatat sekali sebagai operational ERROR; response existing tetap dipertahankan. Tidak ada retry aplikasi baru.

Tambahan allowed paths: `backend/internal/domain/auth_audit.go` dan test; repository `auth_audit.go`, `transaction.go`, `activation.go`, `session.go`, `password_management.go`, `otp_retention.go` dan test terkait; service `activation_otp_issue.go`, `password_change.go`, `password_reset.go` dan test terkait. Wiring/logger/main dan dokumen yang telah disetujui tetap allowed. Tidak ada perubahan schema/migration, tabel operasional, kontrak API, Production, atau baseline eksternal/Roadmap yang diotorisasi.

Malformed transport sebelum operasi autentikasi berjalan tetap dicatat operational logging; tidak menyalin input mentah ke audit atau menciptakan account identity dari input client. Audit akses/pengelolaan oleh administrator di luar aplikasi dan retensi/collection lingkungan tetap pekerjaan operasional terpisah; aplikasi tidak menambah endpoint pengelolaan audit.

## Penerimaan hasil oleh Owner — 27 Desember 2026

Setelah laporan akhir implementasi dan hasil verifikasi disampaikan, Owner menyatakan **"Sudah saya review dan saya setuju"**. Pernyataan ini merupakan acceptance hasil yang telah direview, terpisah dari persetujuan scope/kontrak/write paths sebelumnya.

T-04.11 beserta tujuh subtask T-04.11.01–T-04.11.07 dicatat **Completed, 100% pada catatan penerimaan lokal**, untuk Required Output `Logging & Error Handling Module` dalam batas subset Development/repository yang telah disetujui. Rincian komponen, hasil test, serta acceptance per subtask ada pada `testing/T-04.11-verification-evidence.md` §9. Tidak memperluas penerimaan ke seluruh API, task BE, SQL Server live, deployment, atau Production.

Keterbatasan pemeriksaan tetap berlaku: race test terhalang CGO, tool lint/security tertentu tidak tersedia, SQL live dan full OpenAPI conformance belum dijalankan. Startup/maintenance outage, retensi audit/collector/admin-access operasional, dan perbedaan deviceId OpenAPI tetap follow-up terpisah sebagaimana scope yang diterima. Tidak ada independent review tambahan yang diklaim di luar review Owner tersebut.

Pada langkah pencatatan acceptance, Roadmap REV34/baseline eksternal belum disinkronkan dan belum ada commit/push/PR/merge. Owner kemudian mengotorisasi sinkronisasi referensi dan push; hasil berikut memperbarui snapshot tersebut. Status T-04.06–T-04.10 tetap dipertahankan.

## Sinkronisasi referensi dan persiapan Git — 27 Desember 2026

Owner meminta update dokumen reference terdampak, push GitHub dengan izin branch baru, deskripsi PR, dan prompt chat baru T-04.12. Baseline kanonis kini **REV35, Handover v76.0, Manifest v58.0, Register v5.2**, dengan T-04.11 serta tujuh subtask Completed/100%. Backend Development Plan v1.2, README_FIRST dan inventory referensi juga diselaraskan. Versi sebelumnya dipertahankan; AC wording/task BE dan status task lain tidak diubah. Rincian file/hash dan validasi: [rekaman sinkronisasi](../project/2026-12-27-t-04-11-reference-baseline-sync.md).

Branch baru `feature/t-04-11-logging-error-handling` dibuat dari develop c4ca179. Source/test/evidence serta catatan/prompt telah di-commit dan dipush ke origin pada commit `457f7b5940960b356f414f613329e5416ddc0e68`; hash remote sama dan working tree bersih saat verifikasi sesudah push. Finalisasi bukti push/hash referensi kemudian diserahkan sebagai commit dokumentasi terpisah. Push, pembuatan PR, dan merge tetap kejadian terpisah; PR/merge tidak dijalankan pada pekerjaan ini. Baseline mentah di folder referensi eksternal tidak menjadi file Git; rekaman versi/hash di repository menyediakan traceability.
