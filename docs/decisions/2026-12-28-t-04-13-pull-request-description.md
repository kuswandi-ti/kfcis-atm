# Deskripsi Pull Request T-04.13

**Title:** `feat: implement accepted T-04.13 Flutter design system`

**Base:** `develop`
**Head:** `feature/t-04-13-design-system`

Salin bagian setelah garis berikut sebagai description PR.

---

Aplikasi Flutter kini memiliki token dan komponen visual KFCIS yang dapat
digunakan lintas fitur, dengan tema Light/Dark dan Poppins lokal. Root aplikasi
mengikuti brightness sistem melalui `ThemeMode.system`; route teknis fondasi
tetap digunakan tanpa menambah screen atau gallery produk.

## Perubahan

- Token color/semantic/state, typography, spacing/sizing/radius dan gradient
  terpusat di `core/theme`, dipetakan ke ThemeData/ColorScheme/TextTheme melalui
  material_ui 1.14.0. SDK dan dependency pin/lockfile tetap.
- Empat font Poppins resmi 400/500/600/700 dibundel offline bersama SIL OFL 1.1
  dan registrasi LicenseRegistry; provenance/hash tercatat pada evidence.
- Button Primary/Secondary/Text, input/password/OTP presentation, card variants
  serta reusable header/navigation/information/list/summary/feedback/avatar/
  profile components di `shared/widgets`. Lifecycle, validation dan callback
  tetap milik pemakai; tanpa aturan bisnis auth/OTP atau navigasi fitur baru.
- Treatment Light yang disetujui memperbaiki kontras secondary/text button;
  palette dan treatment Dark tetap.
- README, keputusan, evidence, acceptance Owner dan catatan sinkronisasi baseline
  lokal REV37/Handover v79.0/Manifest v61.0/Register v5.5.

## Verifikasi

- `dart format --output=none --set-exit-if-changed lib test integration_test`
  dan `flutter analyze --no-pub` lulus.
- `flutter test --no-pub --coverage`: **73 unit/widget tests lulus**, tanpa skip;
  coverage **567/569 executable lines (99.65%)** tanpa filter manual.
- Kedua tema × tiga viewport × tiga text scale: **18 kombinasi** lulus;
  state/interaksi/validation presentation/focus/semantics/target sentuh/kontras
  diuji. PNG diagnostik bukan golden/pixel baseline.
- Development/debug APK x86_64 build dan **1 Android startup integration** lulus.
  Run visual Android pada emulator Owner lulus; screenshot ADB dan pengamatan
  langsung Owner menampilkan halaman fondasi dengan benar.
- Sinkronisasi workbook diverifikasi: 34 sel status/date/notes/banner/cache
  berubah; formula/styles/validasi/PIC T-04.12/task lain dipertahankan.

## Penerimaan dan batas

Project Owner telah mereview dan menerima **T-04.13 beserta tujuh subtask
Completed/100%** pada 28 Desember 2026. **21 AC FL-02 Pass secara teknis**;
workbook AC/Backlog/Task Outputs dan status FL/BE tidak diedit otomatis.
Evidence: `testing/T-04.13-verification-evidence.md` §10–13,
`docs/decisions/2026-12-27-t-04-13-readiness-and-scope.md` dan
`docs/project/2026-12-28-t-04-13-reference-baseline-sync.md`.

Riwayat kontras gagal, layar hitam dan crash emulator tetap dicatat. Keberhasilan
ulang bukan diagnosis root cause atau benchmark seluruh perangkat. Native Dark,
perangkat fisik, runtime API 24/36, golden, full security/vulnerability suite,
CI dan Production belum diverifikasi pada task ini.

Auth/API/Dio client/DTO/storage/session, fitur anggota, asset final, provider/
router lengkap T-04.14 dan splash/onboarding T-04.15 tidak diimplementasikan.
Baseline mentah tetap di folder reference eksternal; Git memuat versi/hash dan
bukti sinkronisasi, bukan workbook, APK, screenshot atau Project Sources/cloud
sync. PR ini tidak menyatakan seluruh task Flutter atau Production selesai.
