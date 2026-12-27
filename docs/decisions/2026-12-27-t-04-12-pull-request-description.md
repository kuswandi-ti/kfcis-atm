# Deskripsi Pull Request T-04.12

**Title:** `feat: initialize accepted T-04.12 Flutter Android foundation`

**Base:** `develop`
**Head:** `feature/t-04-12-flutter-project-initialization`

Salin bagian setelah garis berikut sebagai description PR.

---

`mobile/` sebelumnya hanya berisi direktori dan `.gitkeep`. Perubahan ini menyediakan fondasi Flutter Android yang dapat dibangun dan dijalankan pada flavor Development, dengan konfigurasi environment, bootstrap Riverpod, serta satu route teknis terpusat.

## Perubahan

- Flutter 3.50.3/Dart 3.14.3; dependency dipin dan lockfile dilacak. `material_ui`, Riverpod dan go_router digunakan; Dio/storage/DTO/generator menunggu task pemakainya.
- Dua native flavor dengan ID `org.kfcis.atm.dev` dan `org.kfcis.atm`, satu entrypoint, URL HTTPS kanonis dan penolakan flavor tidak dikenal tanpa fallback Production.
- Android SDK 24/36/36, Gradle 9.5.0, AGP 9.3.1, Kotlin 2.4.20, JBR 25.0.4.1; cleartext nonaktif. Hanya `developmentDebug` aktif; release tidak memakai debug-signing fallback.
- Bootstrap, provider/router disposal, serta fallback konfigurasi/render/route yang tidak menampilkan detail diagnostik. Tampilan awal hanya “Fondasi aplikasi KFCIS — Development”.
- Keputusan, evidence, setup mobile, penutupan baseline lokal REV36/Handover v78/Manifest v60/Register v5.4, serta prompt read-only T-04.13.

## Verifikasi

- Format check dan `flutter analyze --no-pub` lulus.
- `flutter test --no-pub --coverage`: 17 unit/widget tests lulus, 52/53 lines (98.11%), tanpa pengecualian source.
- Satu startup integration test Android, build APK debug x86_64, inspeksi manifest/signature, dan run visual pada emulator yang dibuka Owner lulus.
- Invalid analyzer configuration ditolak dengan expected exit 3; error konfigurasi/render/route diuji. Perbaikan awal resValues dan cleanup integration test telah diverifikasi ulang.
- Workbook reference dibandingkan terhadap REV35: perubahan terbatas T-04.12/banner/cache dan delapan PIC aktual; formula/shared formulas/styles/task lain tetap.

## Penerimaan dan batas

Owner telah mereview dan menerima parent T-04.12 serta tujuh subtask Completed/100% pada scope fondasi Development/repository. Bukti pada `testing/T-04.12-verification-evidence.md`, decision record T-04.12, dan `docs/project/2026-12-27-t-04-12-reference-baseline-sync.md`.

Riwayat ANR system/SystemUI dan warning OpenGL/skipped frames tetap dicatat; keberhasilan ulang bukan diagnosis penyebab atau benchmark. Runtime API 24/36, perangkat fisik, Production/profile/release/signing, full API/security/vulnerability suite dan CI belum diverifikasi pada task ini. APK yang diuji khusus x86_64.

Tidak mengimplementasikan auth/session, API client/request, SQL akses langsung, fitur finansial, splash/onboarding atau design system produk. FL-01-05 asset final tetap ditunda. AC/Task Outputs tidak diubah. Baseline mentah berada di folder reference eksternal; Git memuat versi/hash dan bukti sinkronisasi, bukan unggahan workbook atau Project Sources/cloud sync. PR ini tidak menyatakan seluruh task FL atau Production selesai.
