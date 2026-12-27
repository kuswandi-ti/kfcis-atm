# Prompt pembuka chat Codex baru — T-04.11

Salin prompt berikut ke chat Codex baru.

```text
Kita akan membahas task T-04.11 pada proyek KFCIS Mobile App ATM.

Repository: D:\source\projects\kfcis\kfcis-atm
Folder sumber kanonis: D:\source\projects\kfcis\_task_references

Mulai dengan pemeriksaan read-only. Ikuti AGENTS.md, WORKFLOW.md, CODING_STANDARDS.md, serta skill proyek yang relevan. Jangan mengubah file, menulis kode/dokumen, menjalankan migrasi, membuat commit/push/PR, atau mengubah Roadmap sampai saya menyetujui scope, keputusan, dan write paths. Selesaikan analisis yang diperlukan sebelum meminta keputusan; jangan meminta ulang persetujuan yang sudah diberikan.

Baseline awal yang wajib diverifikasi langsung pada 02_Project_Baselines:
- Master_Project_Development_Roadmap_KFCIS_REV34_T-04.10_COMPLETED.xlsx
- Project_Handover_Summary_KFCIS_v75.0_T-04.10_COMPLETED.md
- KFCIS_Documentation_Baseline_Manifest_v57.0_T-04.10_COMPLETED.md
- KFCIS_Documentation_Update_Approved_Change_Register_v5.1_T-04.10_COMPLETED.md

Identitas awal task yang telah dibaca dari REV34; verifikasi ulang semua field langsung dari workbook:
- T-04.11 — Logging & Error Handling.
- Deskripsi: Membangun pencatatan aktivitas dan penanganan error.
- Dependency: T-04.01; priority Medium; status Not Started; progress 0%.
- Required Output/Deliverable: Logging & Error Handling Module.
- Tujuh subtask, semuanya Not Started:
  T-04.11.01 Membuat logging service
  T-04.11.02 Membuat centralized error handler
  T-04.11.03 Membuat request logging
  T-04.11.04 Membuat authentication audit logging
  T-04.11.05 Membuat database error logging
  T-04.11.06 Memastikan password, OTP, dan token tidak masuk log
  T-04.11.07 Mengimplementasikan health check

Lakukan analisis:
1. Baca instruksi repository dan skill relevan. Periksa branch, Git status, remote, perubahan pengguna, dan struktur aktual secara read-only. Verifikasi apakah branch T-04.10 sudah merged; push/PR/merge adalah kejadian terpisah.
2. Verifikasi seluruh field T-04.11, semua subtasks, dependency, Required Output, acceptance criteria, serta bukti penerimaan T-04.01 dari sumber yang ditemukan. Jangan menambahkan T-04.10 sebagai dependency Roadmap tanpa keputusan kanonis.
3. Baca isi workbook AC v1.8 dan kedua sumber Task Outputs yang tersedia; jangan menyimpulkan cakupan dokumen dari nama file. Workbook KFCIS_T-02.31.05_Acceptance_Criteria_v1.8_BE-02-04_DEVELOPMENT_PERMISSION_DECISION.xlsx ternyata juga memuat AC task BE lain. Approved pada AC berarti persetujuan kriteria, bukan hasil pengujian atau penerimaan implementasi.
4. Cari instruksi task-specific dan crosswalk eksplisit T-04.11 ke task BE, arsitektur, API/security, Handover bagian logging/audit, serta spesifikasi health check. Jangan mengarang endpoint health check, status, dependency probe, field log/audit, retensi, rotasi, storage, atau vendor observability.
5. Telusuri implementasi aktual dan test: konfigurasi log, bootstrap/main, request ID dan error envelope, middleware auth, auth audit repository, error mapping handler, SQL error handling, dan fitur yang benar-benar dirakit. Bedakan logging operasional dari authentication audit. Pastikan credential/OTP/token dan data pribadi tidak masuk log serta detail internal tidak keluar ke client.
6. Bandingkan implementasi terhadap spesifikasi dan laporkan Confirmed, Proposed, Pending Investigation dengan path/section. Jangan mengubah hasil error menjadi data kosong atau status bisnis yang menyesatkan.
7. Sajikan readiness, gap, crosswalk subtask → komponen/BE/API → AC → bukti, Required Output/location, usulan scope, Allowed/Restricted Paths, keputusan terbuka, risiko, dan rencana verifikasi. Jangan mengarang ID FR/AC/decision/test.

Konteks T-04.10 yang harus dipertahankan:
- Parent dan tujuh subtask Completed berdasarkan acceptance eksplisit Owner dengan batas subset Development/repository-level, bukan verifikasi seluruh API atau Production.
- Bukti/keputusan lokal: docs/decisions/2026-12-27-t-04-10-readiness-and-evidence.md; Handover v75 bagian 163.
- Bearer middleware mencakup tujuh operasi session/device/password; test memeriksa identity context dan token hilang/invalid/valid. Error sesi invalid 401, anggota inactive 403, dependency unavailable 503.
- Route account/dashboard/savings/loans belum dirakit; ownership umum, RL-11, pagination/filter feature dan trace read-only seluruh API masih pekerjaan lanjutan. Jangan membuat handler placeholder atau memperluas task tanpa kebutuhan yang disahkan.
- Keputusan Owner: deviceId UUID v4 kanonis; OpenAPI belum disinkronkan untuk detail ini. Catat perbedaannya sebelum perubahan kontrak.
- Security headers tambahan belum ditetapkan; penerimaan .05 berupa verifikasi header wajib sumber. .06 mencakup review data subset; .07 bukti read-only repository.
- Test app/handler/repository/service, go vet, build, dan diff check lulus pada pemeriksaan akhir T-04.10. Race terhalang CGO=0; goimports/golangci-lint/govulncheck tidak tersedia. SQL live, Postman, full OpenAPI conformance, dan coverage gate tidak dijalankan saat verifikasi akhir tersebut.
- Baseline kanonis lokal berada di luar repository Git; keberadaannya di disk tidak berarti file baseline ikut ter-push ke GitHub atau tersinkron ke Project Sources eksternal.
- Jangan mengubah status T-04.06 sampai T-04.10 atau mengklaim task BE selesai hanya karena source/parent task tersedia.

Pada tahap ini hanya analisis read-only dan usulan scope. Mulai dengan ringkasan task T-04.11 yang benar-benar ditemukan, readiness dependency T-04.01, komponen logging/error/health check yang aktual, dan gap sumber/AC. Tunggu persetujuan saya sebelum perubahan apa pun.
```
