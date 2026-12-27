# KFCIS — Aplikasi Flutter Android

Task T-04.12 menyediakan konfigurasi, bootstrap, Riverpod dependency injection
dan satu route teknis. T-04.13 menambahkan Flutter Design System pada scope
presentasi yang disetujui; penerimaan hasilnya terpisah dari penerimaan T-04.12.
Tidak ada request API, token storage, auth/session, fitur anggota, transaksi
finansial atau splash/onboarding.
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
- `lib/core/theme/`: token warna, typography, dimensions, gradient dan ThemeData.
- `lib/shared/widgets/`: komponen presentasi reusable T-04.13.
- `test/`: unit/widget test sesuai source terkait.
- `integration_test/`: startup Android tanpa HTTP client.
- `assets/fonts/`: empat Poppins resmi 400/500/600/700 dan SIL OFL 1.1.
- `assets/{images,icons}/`: placeholder; asset logo/ilustrasi final belum tersedia.

Fitur berikut mengikuti `features/<feature>/{presentation,application,domain,data}`.
DTO terpisah dari entity, mapping di Data, repository contract di Domain.
`shared/` hanya untuk komponen yang benar-benar digunakan ulang. Tidak membuat
feature/layer kosong. Root aplikasi memakai tema KFCIS Light/Dark dan Poppins,
mengikuti brightness sistem. Route teknis tetap bukan screen produk/gallery.

## Design system T-04.13

Keputusan scope: [T-04.13](../docs/decisions/2026-12-27-t-04-13-readiness-and-scope.md).
Evidence hasil dan keterbatasan: [verifikasi](../testing/T-04.13-verification-evidence.md).
Sumber token adalah enam spesifikasi T-02.27 v1.1, dengan keputusan gradient
T-04.13 yang dicatat pada scope; behavior tetap T-02.28 v1.5. Palette, typography
dan dimensions tidak diekstrak sebagai metadata pasti dari PNG.

`AppTheme.light`/`dark` menyediakan `ColorScheme`, `TextTheme`, `AppColors`
ThemeExtension dan component themes dari **material_ui 1.14.0**. Import komponen
Material melalui `package:material_ui/material_ui.dart`, bukan library Material
legacy SDK. `AppColors.of(context)` memberi semantic token mode aktif; warna
tidak ditulis ulang di widget. Tidak memakai seed/dynamic system colors untuk
mengganti palette. Tidak ada selector/persistence/provider tema baru.

Sesuai persetujuan tindak lanjut 28 Desember 2026, secondary button Light
memakai surface `#FDFDFD` dan text button Light memakai primaryDark `#A92E3A`.
Palette dan treatment Dark tetap. Pasangan Light tersebut memenuhi 4.5:1
(sekitar 4.91:1 dan 5.99:1 pada background uji); regression tests memeriksa warna
efektif serta state yang relevan.

Poppins dibundel offline; upstream dipin pada google/fonts commit
`fed5da597e27464f90d03bc888ebfd428998aa36`. Nama file/weight/ukuran/SHA-256 ada
di evidence. [SIL OFL](assets/fonts/OFL.txt) disertakan sebagai asset dan
diregistrasikan pada LicenseRegistry ketika bootstrap; tidak membuat route baru.
Asset ini tidak menyelesaikan seluruh task FL-01-05.

| Komponen / file pada lib/shared/widgets | Struktur, variasi dan referensi penggunaan |
|---|---|
| AppButton / app_button.dart | Label, gradient Primary atau Secondary/Text; normal/disabled/loading. Radius 12, minimum 48, body 14/600; contoh SCR-001/005. Caller mengatur onPressed/loading. |
| AppTextField, AppPasswordField / app_text_field.dart | Label di atas outlined field, pesan error dan suffix; normal/focus/error/disabled; password show/hide mempertahankan nilai dan menonaktifkan suggestions/autocorrect. Contoh SCR-001/004/005. Radius 12, minimum 52; caller mengatur validator/submit. |
| AppOtpInput / app_otp_input.dart | Kotak dengan ukuran/jarak konsisten; caller supplies cells/focusedIndex/error/enabled. Contoh SCR-003. Tidak menetapkan format/digit atau editing/autosubmit policy. |
| AppCard, AppSummaryCard, AppInformationCard, AppListCard, AppDetailCard / app_card.dart | Surface dengan shadow ringan; radius 16, padding 16/12. Summary label/value; Information/Detail groups; List dengan divider. Contoh SCR-017/011/012/013/014. |
| AppHeader / app_layout.dart | Leading branding slot, judul dan trailing slot; surface/radius/spacing standar. SCR-017/011/012/007. |
| AppSectionHeader / app_layout.dart | Heading 2 dengan/tanpa action; wrap alami bila ruang kurang. Section SCR-017/011. |
| AppContentContainer / app_layout.dart | SafeArea dan inset 16; parent mengatur scroll. Screen standar sesuai T-02.27.03. |
| AppBottomNavigationBar / app_navigation.dart | Item icon/label supplied, selectedIndex dan callback; tab aktif tidak memanggil callback ulang. Destinations aktual/routing tetap T-04.14; acuan SCR-017/011/012/007. Caption 11/500 dan semantic palette. |
| AppBackNavigation / app_navigation.dart | Affordance Back dengan label dan callback supplied; tidak memilih route atau membuat konfirmasi. Screen sekunder sesuai T-02.26/T-02.28. |
| AppInformationRow / app_information.dart | Leading opsional dan label/value; normal/compact, spacing 8/4. Contoh SCR-013/007. |
| AppLabelValue / app_information.dart | Metadata label dan body value dibungkus tanpa ellipsis. Contoh SCR-013/007. |
| AppAmountDisplay / app_information.dart | Teks nominal siap tampil; normal body-large 600 atau prominent display 700. Contoh SCR-017/011/012; tanpa format/agregasi/financial arithmetic. |
| AppTransactionListItem / app_list_item.dart | Judul, tanggal, amountText dan leading supplied. Contoh SCR-017/014; tidak mengklasifikasi jenis transaksi. |
| AppListItem / app_list_item.dart | Judul, subtitle/leading/trailing/callback opsional; trailing wrap bila ruang kurang. Lintas daftar screen yang memang menggunakan pola ini. |
| AppSavingsSummaryItem / app_summary_item.dart | Label satu jenis simpanan dan nominal supplied; contoh SCR-017/011. SimSuk2 tidak digabung dengan SimSuk. |
| AppLoanSummaryItem / app_summary_item.dart | Label, nominal, deskripsi dan leading supplied. Contoh SCR-017/012; tanpa aturan status/sisa pokok. |
| AppEmptyState / app_feedback.dart | Slot ilustrasi, judul dan pesan supplied; contoh SCR-015/daftar kosong. Caller memastikan request sukses tanpa data. |
| AppErrorState / app_feedback.dart | Slot ilustrasi, judul/pesan; retry hanya bila callback dan label supplied; retrying mencegah aksi berulang. Contoh komponen gagal/SCR-019. Tidak menentukan klasifikasi error/session. |
| AppLoadingIndicator / app_feedback.dart | Progress indicator dan label supplied; caller mengatur lifecycle/cakupan. Contoh loading komponen lintas screen. |
| AppUserAvatar / app_identity.dart | Child image/initials dan semantics label supplied, bentuk circle, ukuran 32/40/56/72. Contoh SCR-007/header. |
| AppProfileInformation / app_identity.dart | Avatar opsional, heading nama dan detail widgets supplied; contoh SCR-007. Tidak melakukan profile lookup. |

Komponen memakai typography/spacing/palette tema aktif. Nilai input valid tidak
dihapus oleh widget lain; validator/copy/kapan error diperbarui adalah tanggung
jawab pemakai. Token/komponen tidak menetapkan aturan NIK/email/password/OTP,
max length, kebijakan backend, navigasi, session atau fitur finansial.

Font scaling OS tidak dibatasi. Minimum control height dapat bertambah agar teks
tidak terpotong. Slot logo/ilustrasi/avatar bukan asset final yang diimprovisasi.
UI-COMP-001 tetap Proposed secara visual. Tidak ada form auth, gallery produk
atau implementasi splash/onboarding. Fallback root tetap aman tanpa inherited
theme; tampilan fallback teknis bukan komponen produk yang menyamar sebagai error
API/member.

## Setup dan verifikasi

Status pemeriksaan T-04.13 pada 28 Desember 2026: format/analyzer lulus;
**73 unit/widget tests lulus, tanpa skip**, coverage 567/569 (99.65%). Tiga
kegagalan kontras sebelumnya sudah ditutup setelah treatment Light disetujui.
Build Development/debug dan satu startup integration Android lulus. Capture
inspector Flutter memperlihatkan halaman fondasi dengan benar, tetapi capture
ADB dan pengamatan langsung Owner memperlihatkan aplikasi hitam. Launcher
Android tampil normal; ini belum membuktikan akar penyebab. Setelah Owner
mengizinkan satu restart, AVD yang sama diluncurkan sekali dengan argumen asli,
tetapi qemu crash sebelum boot pada modul `igxelpicd64.dll` (`c0000005`). Hash
konfigurasi tetap sama, tanpa wipe data. Riwayat crash tersebut ada pada evidence
§11. Owner kemudian membuka emulator kembali; normal run berikutnya berhasil.
Screenshot ADB menampilkan teks fondasi pada latar biru muda, dan Owner
mengonfirmasi tampilan yang sama secara langsung. Blocker visual tertutup untuk
pemeriksaan ini; **21 AC Pass secara teknis**. Owner kemudian mereview dan menerima
**T-04.13 beserta tujuh subtask Completed/100%** pada 28 Desember 2026 (§13).
Roadmap **REV37**, Handover **v79.0**, Manifest **v61.0** dan Register **v5.5**
telah disinkronkan bersama README_FIRST/inventory lokal. Catatan hash ada pada
[baseline sync](../docs/project/2026-12-28-t-04-13-reference-baseline-sync.md).
Hasil tes tetap untuk source/APK yang sama; tidak diulang tanpa perubahan.
Root cause gangguan sebelumnya belum dipastikan; keberhasilan bukan benchmark
semua perangkat. Source T-04.13 telah dipush pada commit `148c333`
ke `feature/t-04-13-design-system`; PR/merge belum dilakukan. Detail source hash
serta finalisasi catatan ada pada baseline sync/evidence §15. T-04.14 tetap Not Started.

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
