# T-04.12 — Keputusan fondasi Flutter

**Tanggal:** 27 Desember 2026

**Status keputusan:** Disetujui Project Owner sebelum implementasi.
**Otorisasi:** “Oke, rekomendasi 1-10 saya setujui. Mulai eksekusi sekarang”.

## 1. Sumber dan batas penerimaan

Task Roadmap T-04.12 adalah Flutter Project Initialization, deskripsi “Membuat
fondasi aplikasi Flutter.”, dependency hanya T-03.12, priority Medium, Required
Output Flutter Project Foundation. Baseline REV35 mencatat Not Started/0%; tujuh
subtask Not Started. T-03.12 Completed/100% (5/5) berdasarkan penerimaan kickoff
yang tercatat pada Handover v77 §§121–123; bukan bukti proyek Flutter telah dibuat.
Tidak menambahkan T-04.11 sebagai dependency atau mengubah status task.

Baseline sumber lokal yang disetujui:

- `02_Project_Baselines/Master_Project_Development_Roadmap_KFCIS_REV35_T-04.11_COMPLETED.xlsx`.
- Handover v77.0 EMAIL_PROVIDER_SELECTION, Manifest v59.0 dan Register v5.3.
- Backlog/Dependency Matrix FINAL v1.1; AC v1.8; Task Outputs historis v1.0 Approved.
- Instruksi FL-01 v1.3, CODING_STANDARDS v1.0, AGENTS, WORKFLOW, serta skill Flutter.

Owner menyetujui file REV35 aktual berukuran 142510 byte, SHA-256
`63cf53d61b00e839e403af08db8beb6bc820ff83d8ddb4d6585a3b3a3b68ef3e`.
Inventory sebelumnya merekam 118430 byte dan hash berbeda. Penyebab perubahan
byte belum diketahui; tidak mengklaim file identik dengan snapshot inventory.
Sinkronisasi inventory hanya merekam file aktual, tanpa mengedit workbook.

Flutter Architecture Specification dan Flutter Development Plan lengkap belum
ditemukan. Khusus fondasi terbatas T-04.12, Owner menyetujui Handover v77 §52 dan
§115 sebagai sumber konsolidasi arsitektur/rencana, bersama matrix dan instruksi
di atas. Backend Development Plan bukan pengganti rencana Flutter. Keputusan
arsitektur yang telah Approved tetap dipertahankan.

## 2. Crosswalk dan urutan

| Subtask Roadmap | Tanggung jawab yang disetujui | AC sumber |
|---|---|---|
| T-04.12.01 Membuat proyek Flutter | FL-01-01 | FL-01-01-AC01–AC03 |
| T-04.12.02 Menentukan application ID | Identitas native bagian FL-01-01 | FL-01-01-AC02 |
| T-04.12.03 Menentukan package structure | FL-01-01 dan T-02.18 | FL-01-01-AC01–AC03 |
| T-04.12.04 Menyiapkan dependency | FL-01-02 serta analyzer/lint FL-01-06 | FL-01-02-AC01–AC03; FL-01-06-AC01–AC03 |
| T-04.12.05 Menyiapkan environment configuration | FL-01-03 | FL-01-03-AC01–AC03 |
| T-04.12.06 Menyiapkan Android configuration | Native FL-01-01 dan environment FL-01-03 | FL-01-01-AC02–AC03; FL-01-03-AC01–AC03 |
| T-04.12.07 Menjalankan aplikasi awal | Runnable FL-01-01 dan bootstrap FL-01-04 | FL-01-01-AC02–AC03; FL-01-04-AC01–AC03 |

Urutan siklus: FL-01-01 → FL-01-02 → FL-01-03 → FL-01-06 → FL-01-04.
Hard dependency dan completion gate tetap berlaku. Verifikasi teknis tiap siklus
tidak berarti acceptance Owner atau status FL Completed. FL-01-05 tidak ditargetkan
selesai karena asset aplikasi final belum tersedia. ID historis `FL-01.01` sampai
`FL-01.06` pada Task Outputs v1.0 berkorespondensi dengan bentuk hyphen pada
Backlog/AC berdasarkan nama task; sumber historis tidak diedit. Wording 18 AC
FL-01 dan Verification Evidence tetap immutable. Approved bukan hasil Pass.

Required Output historis: kerangka Flutter runnable dalam direktori aplikasi
mobile (FL-01-01); manifest dan lockfile package yang disetujui (FL-01-02);
mekanisme environment/base URL tanpa secret (FL-01-03); bootstrap dalam entrypoint
dan app layer sesuai scope (FL-01-04); serta konfigurasi analyzer/linter pada root
aplikasi (FL-01-06). Catatan sumber v2.0 reconstructed merupakan riwayat ketika
Task Outputs v1.0 belum tersedia.

## 3. Identitas, environment dan toolchain

| Konfigurasi | Keputusan |
|---|---|
| Dart project/package | `kfcis_atm` |
| Organization / namespace | `org.kfcis` / `org.kfcis.atm` |
| Application ID production | `org.kfcis.atm` |
| Application ID development | `org.kfcis.atm.dev` |
| Display name production / development | `ATM Koperasi KFCIS` / `ATM KFCIS Dev` |
| Versi awal | `0.1.0+1` |
| Flavor | `development`, `production`; satu `lib/main.dart` |
| Base URL development | `https://api-dev.kfcis.org/api/v1` |
| Base URL production | `https://api.kfcis.org/api/v1` |
| Flutter / Dart | `3.50.3 stable` / `3.14.3` |
| min / compile / target SDK | `24` / `36` / `36` |
| Gradle / AGP / Kotlin | `9.5.0` / `9.3.1` / `2.4.20` |
| JDK build | Android Studio JBR `25.0.4.1`, verifikasi seleksi efektif |
| Java/Kotlin bytecode target | `17` |
| NDK bila diperlukan template | `28.2.13676358` |

`appFlavor` menentukan environment. Flavor kosong/tidak dikenal ditolak secara
terkendali, tanpa fallback Production atau URL override bebas. URL adalah
konfigurasi publik desain, bukan bukti deployment tersedia. Build mode tidak
menentukan environment. Build/run task ini hanya development/debug; tidak ada
koneksi live atau pengujian Production. Tidak mengubah JAVA_HOME/config global.

Dependency langsung dipin: `material_ui 1.14.0`, `flutter_riverpod 3.5.0`,
`go_router 18.2.1`; dev dependency `flutter_lints 6.0.0`, `flutter_test` dan
`integration_test` dari SDK. `flutter` berasal dari SDK. `pubspec.lock` dilacak
Git; tanpa dependency override. Kompatibilitas gabungan tetap dibuktikan solver,
analyzer, test dan build. Dio, json_serializable, generator dan secure storage
tetap mengikuti keputusan arsitektur dan ditunda sampai task pemakainya.

## 4. Scope dan keamanan

Fondasi hanya mencakup binding, konfigurasi, ProviderScope, root aplikasi, satu
route terpusat dan tampilan teknis “Fondasi aplikasi KFCIS — Development”. Tampilan
ini bukan implementasi SCR-022 atau onboarding. Kegagalan startup ditangani tanpa
detail internal/secret. Tidak ada request backend, health probe, auth/session,
dashboard, saldo, pinjaman, feature placeholder, API client atau interceptor.

Struktur awal hanya `main.dart`, `app/`, `core/config/`; fitur berikut mengikuti
feature-first dengan presentation/application/domain/data. Riverpod, go_router,
Dio centralized API Client, DTO/domain terpisah, serta Flutter → HTTPS Go API
tetap baseline. Tidak ada akses SQL Server atau transaksi finansial.

Permission minimum INTERNET, cleartext nonaktif, validasi sertifikat Android
standar tanpa bypass/custom trust. Tidak ada secret/backend .env/provider key,
request-body logging, token storage, atau data anggota. Debug signing hanya untuk
development/debug. Release tidak memakai fallback debug signing; signing
Production belum dikonfigurasi. Font Poppins, logo, ikon final dan design system
menunggu scope/asset terkait. Resource bawaan hanya untuk Development.

Kontrak error/request ID dan batas health loopback T-04.11 tetap. HTTP 401 session
invalid, 403 inactive, 503 dependency unavailable dan safe 500 tidak diubah. Health
bukan probe Android. Follow-up UUID v4 deviceId/OpenAPI tetap terpisah. Brevo hanya
di backend; tidak memindahkan secret atau menambahkan integrasi email mobile.

## 5. Allowed dan Restricted Paths

Allowed repository:

- `mobile/{pubspec.yaml,pubspec.lock,analysis_options.yaml,.metadata,.gitignore,README.md}`.
- `mobile/lib/main.dart`, `mobile/lib/app/**`, `mobile/lib/core/config/**`.
- `mobile/android/**` hanya foundation/build/manifest/MainActivity/resource perlu.
- `mobile/test/**`, `mobile/integration_test/**` hanya pengujian fondasi.
- Dokumen ini dan `testing/T-04.12-verification-evidence.md`.

Allowed lokal tidak dilacak: `.dart_tool/`, build output, Android `.gradle/`,
`local.properties`, serta artefak IDE yang memang dihasilkan tool. Cache normal
Flutter/Pub/Gradle, restore package yang disetujui, dan menjalankan emulator yang
sudah tersedia disetujui. Tidak ada upgrade/download SDK, penerimaan lisensi,
perubahan konfigurasi global atau perbaikan environment di luar scope.

Sinkronisasi terpisah yang disetujui keputusan sumber: hanya bagian tambahan
inventory `D:/source/projects/kfcis/_task_references/00_READ_FIRST/PACKAGE_FILE_INVENTORY_SHA256.md`
untuk hash REV35 aktual. Workbook dan baseline lain tetap read-only.

Restricted: backend, openapi.yaml, fitur anggota, status/Roadmap/AC/Backlog/Task
Outputs, baseline lain, AGENTS/WORKFLOW/skills, file kickoff pengguna,
`_task_references/09_Test`, secret, signing/konfigurasi Production aktual,
konfigurasi global/SDK. Tidak commit/push/PR/merge atau operasi Git lain di luar
pemeriksaan read-only. Perubahan pengguna tidak ditimpa.

## 6. Verifikasi dan gate

Jalankan dart format/check, flutter analyze, unit/widget tests dan coverage,
startup integration test Android, Development/debug APK build dan launch AVD
atau perangkat. Uji konfigurasi valid, flavor kosong/tidak dikenal, startup
sukses/gagal terkendali, provider dan route awal. Periksa permission/cleartext,
secret, manifest/lockfile serta diff sesuai scope. Target coverage 80% production
code testable; pengecualian bootstrap/generated harus dijelaskan. Test tidak
dijalankan atau terblokir tidak boleh Pass. Satu build bukan penerimaan task.

Self-review, automated verification, independent review dan persetujuan hasil
Owner tetap gate terpisah. Tidak mengklaim independent review bila belum terjadi.
Roadmap dan status task tidak diubah sampai ada instruksi penerimaan/sinkronisasi.
Bukti aktual dan keterbatasan dicatat dalam verification evidence.

## 7. Review dan penerimaan hasil Owner

Bagian ini mencatat tahap penerimaan sebelum otorisasi sinkronisasi pada §8.

Pada 27 Desember 2026, setelah hasil implementasi, automated checks dan run visual
pada emulator Owner dilaporkan, Owner menyatakan:

> Review sudah saya lakukan, dan saya nyatakan hasilnya sudah OK.

Pernyataan ini mencatat review manusia oleh Project Owner yang terpisah dari
implementasi/self-review Codex, serta penerimaan hasil T-04.12 dalam scope yang
disetujui. Tidak mengarang checklist, temuan, ID review atau laporan audit pihak
ketiga. Penerimaan mencakup fondasi Development/repository, tujuh subtask dan
Required Output Flutter Project Foundation yang telah ditunjukkan; bukan
acceptance Production, integrasi API, seluruh FL-01 atau fitur berikutnya.

Dengan hasil teknis dan penerimaan ini, penutupan parent serta tujuh subtask
T-04.12 sebagai Completed/100% memiliki dasar penerimaan Owner. Ini tidak memberi
izin commit/push/PR/merge atau perluasan scope/write paths. Roadmap REV35 aktual
masih Not Started/0% pada pemeriksaan read-only; sinkronisasi workbook, Handover,
Manifest dan Change Register belum dilakukan dalam perubahan catatan penerimaan
ini. Batas write paths baseline lain pada §5 tetap berlaku.

Riwayat gangguan emulator, keterbatasan pengujian dan source limitation tetap
tercatat pada verification evidence; tidak dihapus oleh penerimaan hasil.

## 8. Otorisasi penutupan baseline dan Git

Sesudah penerimaan, Owner secara eksplisit meminta update reference terdampak,
push GitHub dengan izin branch baru, deskripsi PR siap salin dan prompt pembahasan
T-04.13. Instruksi “Lanjutkan eksekusi yg sempat terhenti” melanjutkan pekerjaan
yang sama setelah review izin otomatis sebelumnya tidak dapat diselesaikan.

Scope tambahan ini mengizinkan pembuatan REV36, Handover v78, Manifest v60 dan
Register v5.4 di folder reference; pembaruan README_FIRST/inventory; catatan
sinkronisasi, deskripsi PR/prompt pada repository; README root/mobile dan evidence
terdampak. Parent T-04.12 dan tujuh subtask disinkronkan Completed/100%; task lain,
dependency, priority, Required Output dan wording AC tetap. Versi sebelumnya
dipertahankan. Field PIC yang ditemukan pada file aktual REV36 tidak ditimpa.

Commit/push hasil yang diotorisasi memakai branch
`feature/t-04-12-flutter-project-initialization` dari develop
`5cdc62694deebb57d830be760bb27790b56b83cd`. Ini bukan izin membuat PR/merge,
mengubah remotes/settings, Production atau implementasi T-04.13. File kickoff
awal milik Owner di docs/project dipertahankan utuh dan tidak ikut staging task.
Status push aktual dicatat pada baseline sync evidence setelah diverifikasi.

Baseline mentah tetap berada di folder reference eksternal. Daftar versi/hash yang
dipush bukan unggahan workbook/baseline atau sinkronisasi Project Sources/cloud.
