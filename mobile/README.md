# KFCIS — Fondasi aplikasi Flutter Android

Task T-04.12 menyediakan konfigurasi, bootstrap, Riverpod dependency injection
dan satu route teknis. Tidak ada request API, token storage, auth/session, fitur
anggota, transaksi finansial, splash/onboarding atau design system produk.
Keputusan: [readiness/scope](../docs/decisions/2026-12-27-t-04-12-readiness-and-scope.md).
Bukti aktual: [verification evidence](../testing/T-04.12-verification-evidence.md).

## Toolchain

Flutter **3.50.3 stable**, Dart **3.14.3**, Android platform **36**, Build Tools
**36.0.0**, JBR **25.0.4.1** dari Android Studio. Framework revision
`493b58a7f990b9f69491a0116208c713946ece77`, engine `9512202666`.
Gradle **9.5.0**, AGP **9.3.1**, Kotlin **2.4.20**, Java/Kotlin bytecode target
**17**. Min API **24**, compile/target API **36**, NDK **28.2.13676358**.
Tidak ada izin upgrade SDK, menerima lisensi, atau mengubah global config melalui
perintah setup. SDK dan emulator disiapkan pemilik environment secara terpisah.

Direct dependencies dipin; `pubspec.lock` wajib dilacak Git. Jangan memakai
dependency override atau memperbarui package tanpa review. `material_ui` adalah
library Material resmi pada Flutter yang digunakan. Dio, DTO/code generation
dan secure storage ditambahkan pada task pemakainya sesuai arsitektur.

## Environment dan identitas

| Flavor | Application ID | Display name | API base URL publik |
|---|---|---|---|
| development | org.kfcis.atm.dev | ATM KFCIS Dev | https://api-dev.kfcis.org/api/v1 |
| production | org.kfcis.atm | ATM Koperasi KFCIS | https://api.kfcis.org/api/v1 |

Namespace `org.kfcis.atm`, package Dart `kfcis_atm`, versi `0.1.0+1`.
Satu `lib/main.dart` membaca `appFlavor` melalui bootstrap. Flavor kosong atau
tidak dikenal ditolak dengan tampilan startup aman; tanpa fallback Production,
URL override bebas, atau pemilihan environment berdasarkan debug/release.
URL adalah keputusan desain, bukan bukti endpoint tersedia. Test konfigurasi
Production tidak menghubungi server.

Hanya **developmentDebug** diaktifkan. Production, profile dan release menunggu
signing/verifikasi yang disetujui. Tidak ada fallback debug signing untuk release.
Konfigurasi flavor Production bukan deployment atau acceptance Production.

## Struktur

- `lib/main.dart`: entrypoint.
- `lib/app/`: bootstrap, provider konfigurasi, router, root dan tampilan teknis.
- `lib/core/config/`: konfigurasi publik bertipe dan validasi flavor.
- `test/`: unit/widget test sesuai source terkait.
- `integration_test/`: startup Android tanpa HTTP client.
- `assets/{images,icons,fonts}/`: disediakan, belum berisi asset produk final.

Fitur berikut mengikuti `features/<feature>/{presentation,application,domain,data}`.
DTO terpisah dari entity, mapping di Data, repository contract di Domain.
`shared/` hanya untuk komponen yang benar-benar digunakan ulang. Tidak membuat
feature/layer kosong. Theme bawaan tampilan teknis bukan penerapan Poppins/design
tokens; asset dan design system mengikuti T-04.13.

## Setup dan verifikasi

Jalankan dari `mobile/` dengan toolchain di atas. Periksa JDK/SDK efektif melalui
`flutter doctor -v`; gunakan ID Android aktual dari `flutter devices`.

```powershell
flutter --no-version-check pub get
dart format --output=none --set-exit-if-changed lib test integration_test
flutter --no-version-check analyze --no-pub
flutter --no-version-check test --no-pub --coverage
flutter --no-version-check build apk --debug --flavor development --target-platform android-x64 --no-pub
flutter --no-version-check test integration_test/startup_test.dart --flavor development -d <android-device-id> --no-pub
flutter --no-version-check run --debug --flavor development -d <android-device-id> --no-pub
```

Target `android-x64` adalah contoh AVD x86_64. Perangkat fisik memerlukan ABI dan
artifact SDK yang sesuai; jangan mengunduh/mengubah SDK untuk memaksakan test tanpa
izin. Tidak menjalankan Production. Jika Flutter memerlukan SDK/artifact baru,
hentikan dan laporkan, jangan melanjutkan download di luar scope.

Target coverage 80% production code testable. Jelaskan pengecualian bootstrap atau
generated. Catat test gagal/terblokir, command, versi dan batas bukti. Startup
integration test bukan bukti integrasi Go API, email, database, session atau fitur
anggota. Independent review dan penerimaan Owner tetap gate terpisah.

## Keamanan dan file lokal

Permission INTERNET, cleartext nonaktif, sertifikat mengikuti validasi platform
standar tanpa bypass/custom trust. Tidak ada health probe loopback, SQL langsung
atau integrasi email provider. Jangan menyalin backend .env/provider key,
credential, password/OTP/token atau data anggota ke Flutter/source/fixture/log.

`local.properties`, `.gradle/`, `.dart_tool/`, `build/`, IDE files dan signing
material tetap lokal/tidak dilacak. .gitkeep awal dipertahankan. Tidak ada CI,
perubahan backend/OpenAPI atau status Roadmap dalam implementasi ini.

## Keterbatasan verifikasi lokal T-04.12

Analyzer, 17 unit/widget tests (coverage 98.11%), satu Android startup integration
test dan Development/debug APK build lulus. Run visual yang sebelumnya terblokir
ANR system/SystemUI **berhasil pada pemeriksaan ulang emulator yang dibuka Owner**.
Screenshot lokal `build/t-04-12-user-emulator-startup.png` memperlihatkan teks
“Fondasi aplikasi KFCIS — Development”; debugger dilepas, aplikasi/emulator tetap
terbuka. Source, APK, SDK dan konfigurasi tidak diubah untuk pemeriksaan ulang.

Screenshot pada `build/t-04-12-startup.png` dan file ANR tetap merupakan riwayat
gangguan, bukan bukti visual sukses. Root cause gangguan historis belum dipastikan;
startup masih memiliki warning OpenGL/skipped frames. Hasil bukan benchmark
performa atau pengujian semua perangkat/versi Android. Detail dan batas bukti pada
verification evidence §9–11. Owner telah menyatakan review selesai dan hasil OK;
penerimaan fondasi dicatat pada evidence §12. Dasar penutupan T-04.12 Completed/100%
tersedia dan disinkronkan pada REV36 / Handover v78 / Manifest v60 / Register v5.4.
Catatan Git/hash ada pada [baseline sync](../docs/project/2026-12-27-t-04-12-reference-baseline-sync.md).
Penerimaan ini tetap
terbatas fondasi Development/repository, bukan Production atau fitur berikutnya.
