# Prompt Chat Codex — T-04.13 Design System Implementation

Kita akan membahas task T-04.13 pada proyek KFCIS Mobile App ATM.

Repository: `D:\source\projects\kfcis\kfcis-atm`
Sumber kanonis: `D:\source\projects\kfcis\_task_references`

Mulai dengan pemeriksaan **read-only**. Ikuti AGENTS.md, WORKFLOW.md,
CODING_STANDARDS.md, SKILLS.md jika ditemukan, dan terutama skill proyek
flutter-feature-development. Jangan mengubah file/dokumen/Roadmap, menjalankan
pub get/generator/build/run, mengunduh package/font/SDK, menerima lisensi,
mengubah environment, membuat commit/push/PR/merge sampai scope, keputusan dan
write paths T-04.13 disetujui. Persetujuan T-04.12 tidak menjadi izin implementasi
T-04.13. Selesaikan analisis sebelum meminta keputusan; jangan meminta ulang
keputusan fondasi yang sudah disetujui.

## Baseline aktif — verifikasi langsung

- `02_Project_Baselines/Master_Project_Development_Roadmap_KFCIS_REV36_T-04.12_COMPLETED.xlsx`
- `02_Project_Baselines/Project_Handover_Summary_KFCIS_v78.0_T-04.12_COMPLETED.md`, khususnya §52, §115 dan §166.
- `02_Project_Baselines/KFCIS_Documentation_Baseline_Manifest_v60.0_T-04.12_COMPLETED.md`
- `02_Project_Baselines/KFCIS_Documentation_Update_Approved_Change_Register_v5.4_T-04.12_COMPLETED.md`
- `00_READ_FIRST/README_FIRST.md` dan inventory SHA-256 terbaru.

Source REV36 aktual telah berisi PIC Kuswandi pada parent/subtask T-04.12 dan
tersimpan ulang setelah generator awal. Gunakan hash aktual inventory terbaru;
jangan mengembalikan file ke hash awal. Versi sebelumnya tetap riwayat.

Sumber kontrol tambahan:

- Backlog/Dependency Matrix FINAL v1.1 pada `03_Task_Control`.
- AC v1.8 BE-02-04_DEVELOPMENT_PERMISSION_DECISION.xlsx pada `03_Task_Control`.
- Kedua Task Outputs di `07_Review_and_Limitations`: v1.0 APPROVED dan v2.0 RECONSTRUCTED_155_TASKS.
- Instruksi FL-02-01–FL-02-07 v1.3 pada `01_Task_Instruction/Codex_Task_Instructions_1.3/`.
- Backend Development Plan v1.2 hanya konteks backend, bukan pengganti rencana Flutter.

Baca isi workbook, bukan hanya nama file. AC memuat BE dan FL; Approved adalah
persetujuan kriteria, bukan Pass/acceptance implementasi. Task Outputs historis
v1.0 kini tersedia; keterbatasan v2.0/instruksi lama adalah riwayat. Bentuk ID
bertitik pada output tidak otomatis diganti menjadi hyphen tanpa korespondensi
berdasarkan nama/sumber. Jangan mengarang ID FR/AC/decision/test atau status FL.

## Identitas T-04.13 — verifikasi semua field

- T-04.13 — Design System Implementation.
- Deskripsi: Mengimplementasikan komponen visual reusable.
- Dependency: T-04.12.
- Priority: Medium.
- Status/Progress: Not Started / 0%.
- Required Output: Flutter Design System.
- Tujuh subtask, seluruhnya Not Started:
  - T-04.13.01 Mengimplementasikan color palette
  - T-04.13.02 Mengimplementasikan typography
  - T-04.13.03 Mengimplementasikan spacing
  - T-04.13.04 Mengimplementasikan button components
  - T-04.13.05 Mengimplementasikan input components
  - T-04.13.06 Mengimplementasikan card components
  - T-04.13.07 Mengimplementasikan reusable widgets

T-04.12 dan tujuh subtask Completed/100% berdasarkan review/penerimaan Owner
“Review sudah saya lakukan, dan saya nyatakan hasilnya sudah OK.” Dependency ini
adalah fondasi Development/repository yang telah diterima, bukan bukti design
system atau seluruh FL-01 selesai. FL-01-05 asset final tetap ditunda. Telusuri
bukti bootstrap FL-01-04 dan hard dependency setiap kandidat FL-02; jangan
mengubah status FL berdasarkan parent Roadmap saja.

## Git dan kondisi aktual

Branch penutupan T-04.12: `feature/t-04-12-flutter-project-initialization`, base
develop saat implementasi `5cdc62694deebb57d830be760bb27790b56b83cd`.

<!-- T0412_GIT_STATE_START -->
Source T-04.12 eca8693b6f2abeb2d5a5c7f453e5bd076249ea43 (feat: complete accepted T-04.12 Flutter foundation) berhasil di-commit dan dipush pada branch feature/t-04-12-flutter-project-initialization. Pemeriksaan sesudah push membuktikan HEAD source sama dengan hash remote saat itu. Base develop tetap 5cdc62694deebb57d830be760bb27790b56b83cd. Finalisasi catatan push/hash reference diserahkan sebagai commit dokumentasi sesudah source commit; periksa HEAD remote aktual saat melanjutkan. PR T-04.12 belum dibuat dan belum merged oleh pekerjaan ini. File kickoff Owner tetap untracked dan tidak ditimpa.
<!-- T0412_GIT_STATE_END -->

Periksa branch, status, staged/unstaged/untracked diff, remote dan PR/merge
langsung. Jangan menganggap develop sudah memuat T-04.12 karena acceptance/push
atau deskripsi PR tersedia. Jangan melakukan merge atau mengganti branch untuk
memulai T-04.13 tanpa izin. T-04.11 merged melalui PR #15, Brevo melalui PR #16;
snapshot lama yang menyebut PR lain belum diperbarui bukan sumber status terkini.

File kickoff lama Owner `docs/project/2026-12-27-t-04-12-kickoff-prompt.md`
dipertahankan utuh dan dikecualikan dari commit task. Jika masih untracked,
pertahankan. Baseline mentah berada di luar Git; versi/hash di repository bukan
unggahan workbook/baseline ke GitHub atau sinkronisasi Project Sources/cloud.

## Analisis yang harus diselesaikan

1. Inspect repository/instruksi/branch/diff dan struktur aktual, termasuk hidden
   files. Baca source bootstrap, provider, router, failure UI, pubspec/lockfile,
   Android flavors dan tests. Jangan menyamakan theme bawaan Material pada layar
   teknis dengan implementasi design system. Inspect apakah shared/theme/assets
   sudah ada; jangan menganggap struktur rencana telah dibuat.
2. Verifikasi Roadmap, tujuh subtask, dependency, output dan acceptance criteria.
   Baca tujuh task FL-02 beserta **21 AC** dan seluruh hard dependency. Cari
   crosswalk eksplisit; jangan menyamakan dua set berjumlah tujuh. FL-02-04
   menggabungkan button/input, sedangkan FL-02-07 adalah Light/Dark theme.
   Nyatakan mapping yang belum disetujui sebagai Proposed.
3. Baca paket sumber `T-02.27_Design_System_Specification_v1.1_T-03.04_REVIEW_SYNCED.zip`,
   `T-02.26_Screen_Inventory_Mapping_v1.3_T-03.04_REVIEW_SYNCED.zip`,
   `T-02.28_UI_Behavior_Specification_v1.5_SYNCED.zip` dan `UI_UX_Design.zip`.
   Gunakan PRD/FRD terbaru, Handover, T-02.18 dan coding standards. Catat path,
   section, keputusan Approved/Confirmed, Proposed, Pending Investigation dan
   contoh konseptual. Jika konflik tidak dapat diselesaikan oleh hierarki sumber,
   hentikan bagian terkait dan jelaskan keputusan yang diperlukan.
4. Telusuri nilai token warna/semantic/state, Light/Dark, typography/line height/
   letter spacing/text scaling, spacing/sizing/radius, button/input/card serta
   reusable boundaries. Nilai dari PNG bukan pengukuran pasti metadata desain.
   Jangan menetapkan nilai contoh atau menggunakan status lama Proposed bila
   approval/review sumber kemudian sudah menyelesaikannya; laporkan jejak sumber.
5. Periksa font **Poppins** dan weight/file yang disetujui, ketersediaan local
   assets, sumber resmi dan lisensi redistribusi. Pada fondasi assets/fonts hanya
   .gitkeep; verifikasi keadaan kini. Jangan mengunduh font, memakai runtime Google
   Fonts/package baru, mengarang file/weight atau menyalin dari 09_Test tanpa
   keputusan. Font family yang dipilih bukan klaim diekstrak dari PNG sumber.
6. Untuk komponen, petakan hanya state/perilaku yang disetujui: normal/disabled/
   loading/error/focus, interaksi, validasi, accessibility, ukuran layar dan tema
   relevan. UI Behavior menjadi sumber behavior; jangan menciptakan aturan NIK,
   email/password/OTP, max length atau submit semantics dari contoh komponen.
   T-04.13 bukan implementasi form auth atau fitur anggota.
7. Periksa kebutuhan layer app/core/shared/feature terhadap arsitektur aktual,
   pemakaian ThemeData/ColorScheme/TextTheme pada **material_ui 1.14.0**, dan
   kesesuaian tipe dengan SDK; jangan mencampur library Material legacy yang
   deprecated, menambah framework/state manager atau upgrade dependency tanpa
   persetujuan. Provider/route lengkap tetap T-04.14; splash/onboarding T-04.15.
8. Periksa toolchain/device secara read-only. Flutter CLI dapat menulis cache;
   gunakan metadata/file/version probe yang aman untuk tahap awal. Jangan build,
   run, pub get, menerima lisensi, mengganti GPU/RAM/driver/rendering backend atau
   mengubah environment untuk memaksa readiness. Emulator Owner yang tersedia
   tidak boleh ditutup/restart tanpa izin. Riwayat ANR bukan alasan mengubah app
   policy atau mengklaim seluruh lingkungan rusak/terverifikasi.
9. Sajikan kondisi/readiness aktual, crosswalk tujuh subtask → kandidat FL/komponen
   → exact AC → Required Output/location → evidence/gap; Confirmed/Proposed/Pending
   dengan sumber; scope minimum, Allowed/Restricted Paths, keputusan terbuka,
   risiko dan rencana verifikasi. Tentukan batas light/dark dan mechanism pemilihan
   tema berdasarkan sumber, bukan asumsi.
10. Rencanakan dart format, flutter analyze, unit/widget/token tests, text scaling/
    overflow/accessibility/contrast, kedua tema dan state yang relevan. Golden/
    visual checks hanya dengan baseline/prosedur yang disetujui; jangan membuat
    gallery/route/screen produk baru hanya demi pengujian tanpa scope. Tentukan
    kebutuhan integration dan Development/debug Android build/run setelah izin.
    Wording AC tetap immutable; tidak mengalihkan tanggung jawab backend/UI.

## Fondasi T-04.12 yang harus dipertahankan

- Flutter 3.50.3 stable / Dart 3.14.3; JBR 25.0.4.1; SDK 24/36/36; Gradle 9.5.0,
  AGP 9.3.1, Kotlin 2.4.20, bytecode 17, NDK 28.2.13676358. Jangan upgrade.
- Dependency pin: material_ui 1.14.0, flutter_riverpod 3.5.0, go_router 18.2.1,
  flutter_lints 6.0.0, flutter/test/integration_test SDK; lockfile dilacak.
- Feature-first pragmatic layered, Riverpod DI/state, centralized go_router,
  centralized Dio API Client untuk task pemakainya, DTO/domain terpisah.
- Namespace/production ID org.kfcis.atm, Development org.kfcis.atm.dev; labels
  ATM Koperasi KFCIS / ATM KFCIS Dev; satu main.dart dan appFlavor wajib valid.
  HTTPS base URL kanonis Development/Production; tanpa fallback Production,
  arbitrary URL override atau secret. Hanya developmentDebug diaktifkan;
  signing/build/run Production tidak termasuk penerimaan fondasi.
- 17 unit/widget + 1 Android startup integration lulus; coverage 52/53 (98.11%).
  APK debug x86_64 dan run visual pada emulator Owner lulus. Angka ini bukan gate
  seluruh proyek/fitur mendatang. Source evidence pada testing/T-04.12-verification-evidence.md,
  decision record T-04.12 dan mobile/README.md.
- Gangguan awal ANR system/SystemUI dan warning OpenGL/skipped frames tetap
  riwayat; keberhasilan ulang tidak membuktikan root cause atau performa semua
  perangkat. Screenshot/LCOV/APK lokal ignored bukan file GitHub.
- Tidak ada request API, auth/session/token storage, Dio client/DTO/generator,
  splash/onboarding, design system/Poppins atau fitur anggota pada fondasi.
  Source Architecture/Flutter Development Plan lengkap belum ditemukan; izin
  konsolidasi §52/§115 hanya untuk T-04.12, bukan izin universal T-04.13.
- Flutter hanya ke Go API melalui HTTPS/REST JSON, tidak SQL Server langsung;
  aplikasi kanal informasi, bukan transaksi finansial. Secret/email provider tetap
  backend. Jangan menyentuh .env/10_Value, data anggota, schema atau Production.
- Batas backend T-04.11, health loopback, request ID/error safety dan gap deviceId
  UUID v4/OpenAPI tetap; jangan menggunakan health sebagai probe startup Android
  atau mengubah kontrak/backend untuk design system.

Pada tahap ini hanya analisis read-only dan usulan scope T-04.13. Tunggu
persetujuan sebelum perubahan apa pun.
