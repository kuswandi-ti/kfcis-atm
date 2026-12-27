# Prompt pembuka chat Codex baru — T-04.12

Salin blok berikut ke chat Codex baru.

```text
Kita akan membahas task T-04.12 pada proyek KFCIS Mobile App ATM.

Repository: D:\source\projects\kfcis\kfcis-atm
Folder sumber kanonis: D:\source\projects\kfcis\_task_references

Mulai dengan pemeriksaan read-only. Ikuti AGENTS.md, WORKFLOW.md, CODING_STANDARDS.md, SKILLS.md jika ditemukan, dan skill proyek yang relevan, terutama flutter-feature-development serta api-contract-implementation bila relevan. Jangan mengubah file, menjalankan flutter create/pub get/generator, menulis kode/dokumen, mengubah environment, menjalankan migrasi, membuat commit/push/PR, atau mengubah Roadmap sampai saya menyetujui scope, keputusan, dan write paths untuk T-04.12. Persetujuan T-04.11 tidak menjadi persetujuan implementasi T-04.12. Selesaikan analisis sebelum meminta keputusan; jangan meminta ulang persetujuan yang sudah diberikan.

Baseline aktif yang wajib diverifikasi langsung pada 02_Project_Baselines:
- Master_Project_Development_Roadmap_KFCIS_REV35_T-04.11_COMPLETED.xlsx
- Project_Handover_Summary_KFCIS_v76.0_T-04.11_COMPLETED.md
- KFCIS_Documentation_Baseline_Manifest_v58.0_T-04.11_COMPLETED.md
- KFCIS_Documentation_Update_Approved_Change_Register_v5.2_T-04.11_COMPLETED.md

Sumber kontrol tambahan:
- 03_Task_Control/KFCIS_T-03.08_Backend_Development_Plan_v1.2_T-04.11_LOGGING_AUDIT_HEALTH_SYNC.md untuk konteks lintas backend; bukan pengganti rencana Flutter.
- 03_Task_Control/KFCIS_T-02.31.05_Acceptance_Criteria_v1.8_BE-02-04_DEVELOPMENT_PERMISSION_DECISION.xlsx: baca isi sebenarnya karena juga memuat task FL; Approved berarti persetujuan kriteria, bukan Pass/acceptance implementasi.
- Kedua Task Outputs pada 07_Review_and_Limitations: KFCIS_T-02.31.06_Task_Outputs_v1.0_APPROVED.xlsx dan KFCIS_Task_Outputs_Matrix_v2.0_RECONSTRUCTED_155_TASKS.xlsx. Sumber historis v1.0 kini tersedia; keterbatasan pada v2.0 adalah riwayat saat rekonstruksi, bukan alasan mengabaikan v1.0.
- 00_READ_FIRST/README_FIRST.md sekarang mengarahkan baseline terkini. Snapshot BE-01-01 lama di bagian bawah dan inventory ZIP historis bukan status project saat ini.

Identitas T-04.12 dibaca langsung dari REV35; verifikasi ulang semua field:
- T-04.12 — Flutter Project Initialization.
- Deskripsi: Membuat fondasi aplikasi Flutter.
- Dependency: T-03.12; priority Medium; status Not Started; progress 0%.
- Required Output/Deliverable: Flutter Project Foundation.
- Tujuh subtask, semuanya Not Started:
  T-04.12.01 Membuat proyek Flutter
  T-04.12.02 Menentukan application ID
  T-04.12.03 Menentukan package structure
  T-04.12.04 Menyiapkan dependency
  T-04.12.05 Menyiapkan environment configuration
  T-04.12.06 Menyiapkan Android configuration
  T-04.12.07 Menjalankan aplikasi awal
- T-03.12 — Project Development Kickoff: parent Completed/100% dan lima subtask Completed; ini acceptance kickoff/dokumentasi, bukan bukti Flutter foundation sudah dibuat. Telusuri bukti penerimaannya pada Handover dan deliverable sumber. Jangan menambahkan T-04.11 sebagai dependency Roadmap tanpa keputusan kanonis.

Lakukan analisis:
1. Periksa branch, Git status, staged/unstaged diff, remote dan struktur aktual secara read-only. Branch penutupan T-04.11 adalah feature/t-04-11-logging-error-handling dengan base develop c4ca179. Source commit 457f7b5940960b356f414f613329e5416ddc0e68 telah dipush dan hash remote saat penyerahan cocok; finalisasi dokumentasi diserahkan sesudahnya. PR/merge belum dijalankan pada penyerahan tersebut. Verifikasi ulang HEAD remote, PR sudah dibuat atau belum, dan apakah sudah merged; tiga kejadian ini berbeda. Jangan berasumsi develop sudah mengandung T-04.11 atau menggabungkan branch tanpa izin. Pertahankan perubahan pengguna.
2. Verifikasi parent/subtask/dependency/Required Output T-04.12 dan bukti readiness T-03.12. Cari instruksi task-specific, rencana Flutter, task FL-01 dan crosswalk eksplisit; jangan menyamakan ID Roadmap dengan ID FL tanpa sumber. Baca AC dan Task Outputs aktual, termasuk gap/konflik sumber.
3. Baca T-02.18 Flutter Architecture, Handover bagian Flutter, Coding Standards, PRD/FRD, API/security, UI/UX/Design System/Screen Inventory/UI Behavior sesuai relevansi fondasi. Bedakan approved, proposed, pending investigation dan contoh konseptual. Jangan mengarang ID FR/AC/decision/test.
4. Inspect seluruh mobile/ termasuk hidden files, android/, lib/, test/, integration_test/, assets/, pubspec/lockfile, config Gradle/Kotlin/manifest, entrypoint/router/provider/API client, dan README jika ada. Keberadaan direktori atau .gitkeep bukan proyek Flutter yang dapat dijalankan. Proyek di _task_references/09_Test adalah sumber eksperimen terpisah; jangan menyalin, menganggapnya implementasi kanonis, atau membawa artefak build/secret ke repository tanpa keputusan.
5. Periksa toolchain secara read-only: flutter/dart/Java/Android SDK/Gradle, versi/compatibility, lisensi/device/emulator yang tersedia. Jangan mengunduh SDK/dependency, menerima lisensi, menjalankan build atau emulator, atau mengubah konfigurasi hanya untuk mengecek readiness. Laporkan yang belum tersedia dengan bukti, tanpa mengklaim check yang tidak dijalankan.
6. Telusuri keputusan applicationId/namespace/organization/display name, Android min/target/compile SDK, Kotlin/Gradle/JDK, environment/flavor/entrypoint, API base URL dan build mode. Cari nilai kanonis dulu. Jika tidak ada, tampilkan opsi beralasan sebagai Proposed dan minta keputusan; jangan memakai nilai contoh sebagai keputusan Owner. Perubahan permission/network security/cleartext Development/signing/secrets memerlukan keputusan sumber yang sesuai.
7. Pertahankan Flutter/Dart Android-first, feature-first pragmatic layered architecture, Riverpod, go_router, Dio melalui centralized API Client, DTO terpisah Domain Entity, HTTPS/REST JSON melalui Go API saja. Jangan menambahkan koneksi SQL langsung, financial transaction, fitur auth/dashboard/savings/loans atau seluruh design-system sebagai placeholder di luar fondasi yang disetujui. Paket dan versinya harus mengikuti sumber/compatibility yang diverifikasi sebelum diusulkan, termasuk kebutuhan code generation dan lockfile.
8. Sajikan crosswalk tujuh subtask → komponen/FL/API → AC → Required Output/location → bukti/gap, readiness dependency/toolchain, Confirmed/Proposed/Pending Investigation, scope minimal, Allowed/Restricted Paths, keputusan terbuka, risiko, dan rencana verifikasi (dart format, flutter analyze, unit/widget/integration serta Android run/build sesuai cakupan yang nantinya disetujui). Jangan mengubah AC backend menjadi acceptance UI tanpa keputusan.

Konteks T-04.11 yang harus dipertahankan:
- Parent dan tujuh subtask Completed/100% berdasarkan review dan acceptance eksplisit Owner "Sudah saya review dan saya setuju", terbatas subset Development/repository. REV35 dan Handover v76 bagian 164 sudah menyinkronkan status; bukan bukti seluruh task BE atau Production selesai.
- Bukti/keputusan: docs/decisions/2026-12-27-t-04-11-readiness-and-scope.md; testing/T-04.11-verification-evidence.md bagian 8–10; docs/project/2026-12-27-t-04-11-reference-baseline-sync.md.
- Error envelope existing memakai error.requestId dan X-Request-ID yang sama. Sesi invalid 401, anggota inactive 403, dependency unavailable 503, panic/encode failure safe 500 INTERNAL_ERROR. Detail internal tidak keluar ke client dan error tidak diubah menjadi sukses kosong.
- Operational JSON terpisah dari audit. SQL append-only adalah audit utama; JSON auth_audit hanya metadata aman setelah commit, mengikuti LOG_LEVEL, tanpa credential/OTP/token/hash/NIK/email/device/session ID/IP. Rollback/savepoint membuang event sementara. Jangan menambahkan pencatatan sensitif pada Flutter/client.
- Health Development: GET /api/v1/health/live dan /api/v1/health/ready, peer koneksi loopback saja, tanpa Bearer, di luar limiter/jam layanan autentikasi. Ready satu PingContext, timeout min(DB_CONNECT_TIMEOUT, AUTH_REQUEST_TIMEOUT), tanpa cache/retry. Ini endpoint operasional; bukan endpoint client Flutter atau bukti aplikasi Android dapat mengakses loopback host. Jangan mengubah akses/network policy atau startup/maintenance untuk workaround.
- Full unit suite, vet, build, dan kompilasi integration suite lulus. Coverage domain100.0/repository80.4/service80.2/app82.0/handler86.3/middleware94.0 persen pada enam package; bukan gate seluruh proyek. Race terhalang CGO=0; goimports/golangci-lint/govulncheck/gcc tidak tersedia. SQL live, email live, Postman, full OpenAPI conformance dan Production tidak diverifikasi pada akhir T-04.11.
- Route account/dashboard/savings/loans belum dirakit; ownership umum, RL-11, pagination/filter fitur dan multi-instance limit masih lanjutan. Keputusan deviceId UUID v4 kanonis belum tersinkron di detail OpenAPI. Catat perbedaan sebelum perubahan kontrak; jangan memperluas T-04.12 untuk menutupnya tanpa kebutuhan yang disetujui.
- Retensi audit numerik/collector/admin-access lingkungan dan perbedaan startup/maintenance outage masih follow-up terpisah. Baseline eksternal berada di luar Git; hash/versi di repository bukan unggahan file baseline ke GitHub/Project Sources.
- Jangan mengubah status T-04.06–T-04.11 atau mengklaim task FL selesai karena source/parent task tersedia.

Pada tahap ini hanya analisis read-only dan usulan scope T-04.12. Mulai dengan ringkasan field yang benar-benar ditemukan, readiness T-03.12, kondisi mobile/toolchain aktual, serta gap keputusan application ID/config/dependency/AC. Tunggu persetujuan saya sebelum perubahan apa pun.
```
