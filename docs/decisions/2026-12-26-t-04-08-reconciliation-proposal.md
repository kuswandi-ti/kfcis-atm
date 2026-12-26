# T-04.08 — Paket Rekonsiliasi dan Usulan Scope untuk Review

**Tanggal pemeriksaan:** 26 Desember 2026
**Status dokumen:** Rekaman rekonsiliasi; §13 memperbarui disposisi usulan setelah keputusan Project Owner. Bukan perubahan Roadmap dan bukan penerimaan completion task.
**Cakupan pemeriksaan:** Project Sources lokal `D:\source\projects\kfcis\_task_references` dan repository lokal pada branch `develop`.

## 1. Tujuan

Dokumen ini mengumpulkan fakta T-04.08 yang dapat diverifikasi, mengidentifikasi sumber yang belum ditemukan, dan menawarkan batas scope agar Project Owner dapat memutuskan langkah berikutnya. Tidak ada file kode, Roadmap, API contract, schema, atau status task yang diubah dalam penyusunan ini.

## 2. Sumber baseline dan hasil penelusuran

| Sumber | Status temuan | Temuan |
|---|---|---|
| `Master_Project_Development_Roadmap_KFCIS_REV31_T-04.07_COMPLETED.xlsx`, `Task Tracker` row T-04.08 dan `Subtask Checklist` rows T-04.08.01–.07 | **Confirmed** | Parent `OTP & Email Module`; tujuan `Mengimplementasikan verifikasi email berbasis OTP.`; priority Medium; dependency T-01.04; status Not Started (0%); Required Output `OTP & Email Module`; 7 subtask, semuanya Not Started. |
| Roadmap REV31, T-01.04 dan catatan T-01.04.05 | **Confirmed** | Kanal email untuk autentikasi diuji dan email diterima di Inbox Gmail. Catatan membatasi bukti: generate, expiry, validation, attempt limit, dan one-time use belum diimplementasikan pada T-01.04 dan berada di scope T-04.08. |
| Handover v72.0, §109 dan §159–160 | **Confirmed** | §109 mempertahankan kebijakan OTP 5 menit, maksimum 3 kesalahan, cooldown resend 60 detik, maksimum 5 resend lalu lock 24 jam. §109 merupakan readiness review desain T-03.07.05, bukan bukti runtime. §159 mencatat OTP baru saat activation credential diganti. §160 menerima implementasi T-04.07, tanpa menyatakan kesiapan Production. |
| Manifest v54.0 | **Confirmed** | Menunjuk Roadmap REV31 dan Handover v72.0 sebagai baseline lokal aktif serta mempertahankan sinkronisasi T-04.07. Tidak menyediakan task instruction/AC T-04.08. |
| T-04.08 task instruction pada folder `01_Task_Instruction` | **Pending Investigation** | Pencarian nama/ID menemukan instruksi FL-04-08 v1.2/v1.3 (task Flutter berbeda), tetapi tidak menemukan instruksi T-04.08 atau BE-04-08. Instruksi FL-04-08 tidak digunakan sebagai authority untuk T-04.08. |
| Acceptance Criteria Matrix v1.5 | **Pending Investigation** | File tidak ditemukan pada paket Project Sources yang diperiksa. Workbook T-02.31.05 yang tersedia adalah matriks untuk BE-02-04, bukan AC T-04.08. Tidak ada AC T-04.08 yang dapat disalin dan diverifikasi. |
| Development Task Backlog & Dependency Matrix FINAL v1.1 | **Confirmed limitation** | Workbook ditemukan dan diperiksa; tidak ada row T-04.08 atau T-04.07 yang dapat digunakan untuk dependency teknis task. Roadmap tetap sumber dependency tingkat proyek yang ditemukan. |
| Task Outputs Matrix v2.0 reconstructed | **Confirmed limitation** | Workbook ada, tetapi merupakan reconstructed replacement, bukan matriks historis. Sumber baseline menyatakan Required Output task-specific selain kasus yang memiliki bukti otoritatif tetap Pending Investigation sampai dipastikan. Tidak ada Required Output T-04.08 yang dapat disahkan dari matriks ini. |
| Backend Development Plan v1.1 | **Not found in expected/current package** | File T-03.08 yang tersedia adalah catatan khusus schema Service Hours, bukan Backend Development Plan lengkap yang menjadi baseline di Manifest. |
| Flutter Development Plan v1.0 | **Not found** | Handover menyebut plan ini dalam riwayat baseline, tetapi file tidak ditemukan pada paket yang diperiksa. Tidak cukup relevan untuk menetapkan scope backend T-04.08. |
| PRD v3.1 dan FRD Induk v2.5 | **Found, limited applicability** | Versi tersedia; sinkronisasi aktivasi T-04.07. Handover §160 menyatakan penerimaan T-04.07 tidak mengubah functional requirement. Dokumen ini bukan pengganti task-specific T-04.08 AC. |
| API/OpenAPI | **Confirmed current repository evidence** | `openapi.yaml` pada repository mendefinisikan submit email, verify activation OTP, dan resend activation OTP. Ini bukti kontrak repository saat ini, bukan persetujuan bahwa seluruh endpoint/perilaku adalah deliverable T-04.08. |

## 3. Identitas task pada Roadmap

| Field | Teks/nilai yang ditemukan | Status |
|---|---|---|
| Task ID | T-04.08 | **Confirmed** |
| Judul | `OTP & Email Module` | **Confirmed** |
| Deskripsi | `Mengimplementasikan verifikasi email berbasis OTP.` | **Confirmed** |
| Priority | Medium | **Confirmed** |
| Dependency Roadmap | T-01.04 | **Confirmed** |
| Status/progress | Not Started / 0% | **Confirmed** |
| Required Output Roadmap | `OTP & Email Module` | **Confirmed sebagai teks Roadmap**; kecukupan sebagai Required Output task-specific masih **Pending Investigation** |

### Subtask Roadmap

| Subtask | Judul persis | Status Roadmap | Cakupan kandidat untuk crosswalk, belum AC |
|---|---|---|---|
| T-04.08.01 | Mengimplementasikan email service | Not Started | Email provider adapter, konfigurasi, dan penanganan hasil provider. Repository saat ini memiliki `backend/internal/service/resend_email.go`. |
| T-04.08.02 | Mengimplementasikan pembuatan OTP | Not Started | Generate kode dan penyimpanan verifier/hash. Kandidat bukti: `backend/internal/security/activation_otp.go` dan `ActivationOTPIssuer`. |
| T-04.08.03 | Mengimplementasikan pengiriman OTP | Not Started | Hubungkan issuer ke email sender dan batas keamanan. Kandidat bukti: service email, activation service/wiring, endpoint OpenAPI. |
| T-04.08.04 | Mengimplementasikan masa berlaku OTP | Not Started | Expiry sesuai keputusan OTP yang berlaku. Kandidat bukti: issuer/repository/migration dan uji batas waktu. |
| T-04.08.05 | Mengimplementasikan validasi OTP | Not Started | Validasi kode dan transisi status. Kandidat bukti: `ActivationOTPVerifier`, repository dan endpoint. |
| T-04.08.06 | Mengimplementasikan pembatasan percobaan | Not Started | Kesalahan input dan kebijakan resend harus dibedakan sesuai keputusan masing-masing. Kandidat bukti: verifier/issuer/repository dan tests. |
| T-04.08.07 | Mengimplementasikan OTP one-time use | Not Started | Pastikan OTP terverifikasi tidak dapat dipakai ulang dan bukti terikat pada proses/email yang tepat. Kandidat bukti: repository transaction, migration, dan test. |

Judul subtask tidak mendefinisikan kontrak teknis lengkap, expected result, atau test oracle. Tabel “cakupan kandidat” adalah **Proposed** dan tidak boleh diperlakukan sebagai AC yang disetujui.

## 4. Dependency dan readiness

### Dependency yang dapat dibuktikan

| Dependency | Bukti | Status |
|---|---|---|
| T-01.04 | Roadmap REV31 menyatakan selesai dan mencatat email uji berhasil diterima. Bukti tersebut untuk kanal email saja. | **Confirmed selesai pada level Roadmap**; bukan bukti implementasi T-04.08. |
| T-04.07 | Roadmap REV31/Handover v72 §160 dan `testing/T-04.07-reconciliation.md` mencatat penerimaan implementasi; Git lokal menunjukkan commit `84f85d9` menjadi parent source dari merge `91ba58d` di `develop`. | **Confirmed tersedia dan diterima**, tetapi bukan dependency yang tercantum di Roadmap T-04.08. |
| Task-level BE dependency | Backlog & Dependency Matrix yang diperiksa tidak memuat T-04.08 atau T-04.07. | **Pending Investigation**. |

### Readiness yang diusulkan

**Status saat pemeriksaan awal:** Ready for owner scope decision; Blocked for implementation authorization/specification. **Disposisi terkini pada §13:** Project Owner menutup gap otoritas AC/instruksi/Required Output untuk siklus ini dan menyetujui test-only paths. Readiness sekarang Ready with limitation untuk verifikasi test-only; perubahan production source tetap memerlukan persetujuan terpisah.

Pertanyaan rekonsiliasi dependency: apakah T-04.07 perlu dicatat sebagai dependency teknis T-04.08, atau hanya baseline yang boleh dipakai/review karena implementasi saat ini sudah mengonsumsi fungsi OTP/email? Tidak ada perubahan dependency yang diusulkan sebagai fakta. Roadmap T-04.08 tetap hanya menunjukkan T-01.04.

## 5. Bukti repository dan overlap T-04.07

Repository pada pemeriksaan sebelumnya:

- Branch `develop`, working tree bersih; remote `origin` tercatat. Fetch remote gagal karena koneksi GitHub tidak tersedia. Tidak ada perubahan sejak pemeriksaan.
- Merge `91ba58d` menyertakan source commit T-04.07 `84f85d9`; branch lokal dan remote-tracking `feature/t-04-07-authentication-module` tersedia.
- `backend/internal/service/resend_email.go`: sender Resend, validasi recipient/OTP/idempotency key, timeout melalui config, dan response body provider tidak dikirim keluar.
- `backend/internal/security/activation_otp.go`: generate OTP dan HMAC digest/verifikasi berversi.
- `backend/internal/service/activation_otp_issue.go`: issue/resend, pemeriksaan prereq aktivasi, email/password binding, cooldown 60 detik, maksimum lima resend dan lock 24 jam.
- `backend/internal/service/activation_otp_verify.go`: validasi format enam digit, expiry, verifikasi, maksimum tiga kesalahan dan lock status.
- `backend/internal/repository/activation.go`, schema/migrations: transaksi issue/verify, status lifecycle, binding email, dan retention terkait.
- Test yang ada mencakup service sender, issue/resend, transition verifikasi/concurrency, serta repository transition/rollback. Laporan T-04.07 mencatat berbagai pengujian backend lulus; paket ini tidak menjalankannya ulang.

**Batas kesimpulan:** bukti di atas menunjukkan implementasi yang tersedia pada branch `develop`; itu tidak dengan sendirinya memenuhi setiap AC T-04.08, tidak menyelesaikan penerimaan T-04.08, dan tidak membuktikan readiness Production. Beberapa keputusan implementasi T-04.07 mungkin lebih spesifik daripada kebutuhan T-04.08; usulan ini tidak memperluasnya lintas task tanpa traceability.

## 6. Crosswalk requirement dan API/BE (usulan)

| Subtask | Requirement/kontrak yang ditemukan | Komponen repository | Dependency lintas task yang mungkin | Gap review |
|---|---|---|---|---|
| .01 Email service | T-01.04 provider/email smoke test; Handover §54/§109.2 dan konfigurasi Resend yang relevan | `service/resend_email.go`, config, tests | T-01.04 selesai; keputusan provider/config | Trace test AC dan batas sender/email template task-specific belum ditemukan. |
| .02 Generate OTP | Handover §109.2; security decisions T-02.19 references | `security/activation_otp.go`; issuer | T-04.07 baseline, bukan dependency Roadmap yang tercatat | Source AC dan semua detail generator/entropy belum ditelusuri ke task instruction. |
| .03 Send OTP | OpenAPI `POST /activations/{activationId}/email` dan `/otp/resend`; Handover §109.2 | sender + activation issuer/handler | T-04.06 API foundation dan T-04.07 integration tersedia di repo; status dependency task-level tak ditemukan | Perlu verifikasi required API behavior dan siapa pemilik endpoint/task. |
| .04 Expiry | Handover §109.2 (5 menit) | issuer/repository/schema | T-04.07 implementation | Perlu batas waktu, jam sumber, serta test oracle task-specific. |
| .05 Validate OTP | Handover §109.2; OpenAPI verify operation | verifier/repository/handler | T-04.07 implementation | Perlu AC menyebut outcome/error/status tanpa menyamakan OpenAPI dengan seluruh acceptance. |
| .06 Attempt limitation | Handover §109.2: 3 salah; resend 60 detik/5/24 jam | issuer/verifier/repository | T-04.07 implementation | Perlu AC memisahkan failed OTP attempts vs resend quota, concurrency/test evidence. |
| .07 One-time use | Handover/FRD/PRD activation context; schema terminal state and verification evidence | verifier/repository/activation completion | T-04.07 implementation | Perlu AC eksplisit untuk race/reuse/email binding dan bukti DB integration. |

API operation/mapping yang tampak relevan pada `openapi.yaml`:

- `POST /activations/{activationId}/email` — Submit Activation Email.
- `POST /activations/{activationId}/otp/verify` — Verify Activation OTP.
- `POST /activations/{activationId}/otp/resend` — Resend Activation OTP.

Pemetaan operasi tersebut ke task owner dan subtask T-04.08 adalah **Proposed**; API foundation T-04.06 dan implementasi/handler T-04.07 telah berada di kode. Tidak ada rekomendasi mengubah OpenAPI sampai scope/kontrak task disetujui.

## 7. Required Output dan acceptance criteria

### Required Output

- **Confirmed:** Roadmap REV31 menulis `OTP & Email Module` pada row parent T-04.08.
- **Confirmed oleh Owner pada §13:** `OTP & Email Module` digunakan sebagai Required Output task-specific untuk siklus ini, dengan report/evidence per AC.
- **Pending Investigation:** output file location/reference khusus di matriks historis tidak ditemukan; completion report dan evidence akan menjadi artefak pelaporan task, tanpa mengklaim matrix historis dipulihkan.

### Acceptance criteria

- **Confirmed oleh Owner pada §13:** tujuh AC dalam task instruction draf diterima sebagai basis dan instruksi tersebut menjadi task-specific controlling record untuk siklus ini.
- **Confirmed limitation:** AC Matrix historis tidak ditemukan; keputusan owner tidak dianggap sebagai pemulihan Matrix tersebut. Hasil tiap AC tetap perlu dibuktikan dan dicatat.

## 8. Allowed Paths kandidat

Instruksi T-04.08 awal tidak ditemukan. Disposisi owner pada §13 kemudian menyetujui penulisan test-only dalam `backend/internal/service/**` dan `backend/internal/repository/**`; production source serta path lain tetap inspect-only:

| Kandidat path | Alasan potensial | Status |
|---|---|---|
| `backend/internal/service/**/*_test.go` | Test sesuai AC01–AC06 | **Approved oleh Owner pada §13** |
| `backend/internal/repository/**/*_test.go` | Test sesuai AC04–AC07 | **Approved oleh Owner pada §13** |
| Production source di service/repository; seluruh `security/`, `config/`, `handler/`, `app/`, `backend/tests/` | Inspeksi saja; write butuh approval spesifik | **Restricted untuk write** |
| `backend/migrations/` | Hanya bila schema change disetujui terpisah | **Restricted** |
| `openapi.yaml`, dokumentasi backend | Hanya jika kontrak/setup berubah dan disetujui | **Restricted** |
| Roadmap, PRD/FRD, Handover/Manifest, matriks kanonis | Baseline/restricted; hanya melalui keputusan dokumentasi terpisah | **Restricted** |

Approval test-only pada dua path tersebut dicatat di §13 dan task instruction. Perubahan produksi/schema/kontrak masih membutuhkan approval spesifik.

## 9. Rencana verifikasi yang dapat dipakai setelah scope disetujui

**Sumber strategi:** Testing Strategy v1.0 §3.1–3.2 dan §5; Test Cases v1.0 §2–4, §6–7; repository `CODING_STANDARDS.md` §2.2–2.3, §4.3–4.7, §7–8; skill `.agents/skills/go-backend-development/SKILL.md`.

| Area | Bukti minimum yang diusulkan | Batas |
|---|---|---|
| Email sender | Unit test success/provider failure, input validation, timeout/error safety sesuai kontrak | Tidak membuktikan deliverability live; T-01.04 smoke test hanya bukti kanal pada waktu itu. |
| Issue/generate | Unit test generator/digest dan issuer prereq; tidak mencatat OTP | Unit test tidak membuktikan provider/DB nyata. |
| Expiry/verify | Boundary tepat sebelum/pada/setelah expiry dari aturan 5 menit; code format; status/error sesuai OpenAPI | Expected harus diambil dari AC/API final yang disetujui. |
| Failed attempts/resend | 1–3 salah, limit ketiga, cooldown, quota 5, lock 24 jam; concurrency pada repository bila disyaratkan | Kriteria pembatasan mengikuti keputusan Handover, bukan ditambah oleh test. |
| One-time use/email binding | Reuse setelah berhasil, duplicate/concurrent requests, credential rotation, email binding dan rollback | Perlu dedicated non-production DB untuk bukti SQL concurrency; tidak memakai tabel operasional. |
| Regression | Go checks relevan dari Coding Standards/skill; `git diff --check`; API contract review | Perintah aktual dan hasil dicatat saat implementasi; tidak dijalankan pada paket read-only ini. |

Tidak ada tes yang dijalankan untuk paket ini. Hasil test T-04.07 yang tercantum pada `testing/T-04.07-reconciliation.md` adalah bukti historis yang dikutip, bukan hasil pemeriksaan ulang.

## 10. Keputusan yang diminta dari Project Owner — snapshot sebelum §13

1. **Scope:** pemilihan Anda untuk review adalah penyelesaian ketujuh subtask dengan reuse dan verifikasi kode T-04.07 sebagai baseline. Ini tetap usulan scope, bukan izin implementasi.
2. **Required Output:** pemilihan Anda untuk review adalah mengajukan `OTP & Email Module` sesuai Roadmap untuk ratifikasi. Ini belum menggantikan bukti Required Output matrix task-specific.
3. **Acceptance Criteria:** apakah Project Owner akan menyediakan AC Matrix/Task Instruction otoritatif, atau menyetujui pembuatan AC usulan lalu mencatatnya ke matriks kanonis sebelum implementasi?
4. **Dependency:** apakah T-04.07 hanya baseline implementasi yang direview, atau perlu ditambahkan sebagai dependency T-04.08 melalui perubahan Roadmap/backlog yang disetujui? Saat ini Roadmap hanya mencantumkan T-01.04.
5. **Paths:** persetujuan daftar exact Allowed Paths final setelah scope dan AC diketahui. Kandidat §8 belum mendapat izin tulis.
6. **Batas production:** konfirmasi task ini tetap Development/test-only; deployment, secret production, migrasi Production, dan operasi provider live memerlukan scope/otorisasi terpisah.

## 11. Rekomendasi

Rekomendasi **Proposed** adalah menggunakan T-04.07 sebagai baseline yang harus direview dan diuji terhadap AC T-04.08, sambil mempertahankan status/dependency Roadmap sampai Anda memutuskan apakah perubahan kanonis diperlukan. Setelah butir 1–5 diputuskan dan dicatat pada dokumen berwenang, susun instruksi task final mengikuti `TASK_TEMPLATE_KFCIS_v1.0_APPROVED.md`; baru setelah itu lakukan pre-execution readiness check dan implementasi dalam Allowed Paths yang disetujui.

## 12. Status kerja paket

- **Confirmed:** pemeriksaan awal repository dan sumber lokal dilakukan secara read-only.
- **Confirmed:** setelah Owner menyetujui test-only paths, dua file test service diperbarui; production code, OpenAPI, Roadmap, status, dependency, dan baseline kanonis tidak diubah.
- **Proposed:** isi dan rekomendasi scope pada dokumen ini untuk review owner.
- **Pending Investigation:** task-specific AC, output/evidence matrix, instruksi T-04.08, plan backend lengkap, dependency teknis final, dan Allowed Paths.
- Paket ini tidak menandai parent/subtask Completed. Persetujuan instruksi dan test-only path tidak memberi izin untuk mengubah production source.

## 13. Keputusan owner dan tindak lanjut readiness — 26 Desember 2026

Project Owner kemudian menyetujui tujuh AC usulan sebagai basis task, mengizinkan `OTP & Email Module` sebagai Required Output dengan evidence per AC, menerima draf instruksi T-04.08 sebagai instruksi pengendali task, dan menyetujui write scope test-only pada `backend/internal/service/**` serta `backend/internal/repository/**`. Scope persetujuan ini tidak mencakup production source, handler/app/security/config, migration, OpenAPI, atau Roadmap.

Dalam path yang disetujui, dua file test service diperbarui untuk menguji batas expiry sebelum/pada/setelah masa berlaku, resend tepat sebelum dan saat akhir lock 24 jam, serta hanya satu sukses dari 20 verifikasi OTP valid bersamaan menggunakan repository stub terserialisasi. Satu file integration test repository opt-in ditambahkan untuk menguji SQL Server Development dengan account sintetis: active OTP invalidation saat rotasi credential, rejection credential lama, concurrency 20 permintaan verifikasi valid, one-time use, dan pembersihan bukti email setelah rotasi kedua. Email provider tidak dipanggil; hanya row activation/OTP yang dibuat test dibersihkan dan audit event dipertahankan.

`go test ./internal/service ./internal/repository ./internal/security ./internal/handler` lulus dari direktori `backend/` memakai cache sementara karena cache default tidak dapat diakses. `go test -tags integration -run '^$' ./internal/repository` lulus untuk kompilasi. Dua percobaan awal dengan TEST_NIK/TEST_NIK_2 hanya query precondition read-only dan skip; tidak ada row fixture atau audit event dibuat. Setelah Owner menambahkan akun sintetis yang memenuhi syarat pada `tbl_account`, integration test opt-in lulus di Development. Test menghapus hanya row activation/OTP yang dibuatnya, mempertahankan audit event, dan tidak mengubah/menghapus account row yang disiapkan Owner. Nilai NIK tidak dicetak atau disimpan. AC07 mendapat bukti SQL concurrency dan rotasi credential pada Development; ini bukan bukti Production.

Status pada snapshot proposal adalah seperti Roadmap REV31; tidak ada klaim Completed pada saat snapshot itu ditulis. Implementasi production source tetap memerlukan persetujuan terpisah bila test selanjutnya menunjukkan defect.

## 14. Penerimaan akhir dan sinkronisasi Roadmap — 26 Desember 2026

Project Owner menerima laporan penyelesaian T-04.08 (“Oke, saya terima”). Independent review tidak menemukan defect konkret pada test code setelah temuan konsistensi dokumentasi diperbaiki. Roadmap REV32 kemudian mencatat parent T-04.08 dan seluruh tujuh subtask Completed per 26 Desember 2026; REV31 tetap disimpan sebagai riwayat.

Required Output `OTP & Email Module`, wording task, dependency T-01.04, priority, dan AC basis tujuh butir dipertahankan. Evidence serta keterbatasan provider live/race test ada di `testing/T-04.08-completion-report.md`. Penerimaan ini tidak menyatakan Production readiness dan tidak mengubah status T-04.06 atau T-04.07.

Bagian 12–13 tetap menjadi rekaman snapshot ketika proposal dan readiness disusun. Bagian ini menjadi disposisi akhir dan menggantikan kalimat status yang menyebut Roadmap REV31 sebagai status aktif atau parent/subtask belum Completed.
