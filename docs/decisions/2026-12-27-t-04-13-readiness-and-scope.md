# T-04.13 — Keputusan scope Flutter Design System

**Dibuat:** 27 Desember 2026. **Diperbarui:** 28 Desember 2026.
**Status:** hasil T-04.13/tujuh subtask diterima Owner **Completed/100%** (§10);
baseline REV37/v79.0/v61.0/v5.5 tersinkron lokal. Otorisasi scope awal:
“Oke, saya setujui 6 point diatas”. Acceptance hasil terpisah dicatat pada §10.
Dokumen ini merekam enam rekomendasi hasil analisis read-only yang disetujui,
bukan persetujuan implementasi yang diwariskan dari T-04.12.

## 1. Sumber, identitas dan kondisi awal

- Roadmap REV36 T-04.12 COMPLETED, 143427 byte, SHA-256
  `5c3318d774bb11740637271420673371a21f7a0120adbafa2a4746ef0079f737`.
- Handover v78.0 §§52/102/115/166, Manifest v60.0, Register v5.4,
  README_FIRST dan bagian inventory SHA-256 T-04.12 terbaru.
- Backlog/Dependency Matrix FINAL v1.1; AC v1.8; Task Outputs v1.0 APPROVED
  dan v2.0 RECONSTRUCTED; tujuh instruksi FL-02 v1.3.
- PRD v3.1, FRD Induk v2.5, T-02.26 v1.3, T-02.27 v1.1 dan T-02.28 v1.5.
- AGENTS.md, WORKFLOW.md, CODING_STANDARDS.md dan skill
  `.agents/skills/flutter-feature-development/SKILL.md`. SKILLS.md tidak ditemukan.

Task T-04.13: Design System Implementation; deskripsi “Mengimplementasikan
komponen visual reusable.”; dependency T-04.12; priority Medium; Required Output
Flutter Design System. REV36 mencatat Not Started/0%, tujuh subtask Not Started.
Status Roadmap tidak diubah pada implementasi sebelum review/penerimaan Owner.

T-04.12 dan tujuh subtask Completed/100% telah diterima Owner. Bootstrap aktual
dan evidence `testing/T-04.12-verification-evidence.md` §§6/8/11/12 memenuhi
fondasi yang menjadi predecessor; tidak menandai seluruh task FL-01 Completed.
FL-01-05 asset final tetap ditunda. Theme Material bawaan bukan design system.

Git awal: develop lokal/remote `7b911b3cda76e282dd6a57090a77cdf921f4c79b`, PR #17
T-04.12 sudah merged. Branch implementasi yang disetujui:
`feature/t-04-13-design-system`. Diff staged/unstaged awal kosong. Kickoff Owner
`docs/project/2026-12-27-t-04-12-kickoff-prompt.md` tetap untracked, 11150 byte,
SHA-256 `b9bb742aa215df0b2762e29298f1a0f06c0cdd3c5f8cc92a23d41b576587b0ed`.

## 2. Enam keputusan yang disetujui

1. Crosswalk dan scope presentasi pada §3 disetujui, termasuk FL-02-07 sebagai
   dukungan lintas subtask, bukan subtask Roadmap kedelapan.
2. Handover §§52/115 diizinkan sebagai konsolidasi terbatas T-04.13 bersama
   spesifikasi/matriks yang tersedia. File lengkap Flutter Architecture dan
   Flutter Development Plan belum ditemukan; tidak mengklaim pemulihan sumber.
   Backend Development Plan v1.2 tetap hanya konteks backend.
3. Kedua tema menggunakan `ThemeMode.system`, tanpa selector/persistence atau
   provider tema tambahan. Tidak mengganti palette dengan dynamic system colors.
4. Pengadaan empat Poppins resmi weight 400/500/600/700, local assets dan OFL
   disetujui. Tidak runtime Google Fonts/package baru atau salinan 09_Test.
5. Gradient vertikal atas→bawah, stop 0/1: Light `#CA3A47`→`#A92E3A`;
   Dark `#E36A75`→`#CF636F`, foreground onPrimary mode terkait. Endpoint Dark
   adalah treatment campuran 90% primary dan 10% surface primary, bukan hasil
   ekstraksi PNG atau penggantian token primaryDark. Metode verifikasi WCAG AA:
   teks biasa 4.5:1, teks besar 3:1 dan informasi kontrol/state esensial 3:1,
   dengan pengecualian yang relevan; hasil aktual harus dibuktikan.
6. Write paths/verifikasi pada §5/§6 dan branch baru disetujui. Tidak ada izin
   commit/push/PR/merge, perubahan SDK/global environment atau Production.

Keputusan gradient di atas menyelesaikan detail stop/arah yang masih Pending
Investigation pada COLOR_PALETTE §5/§10 dan Handover §102 untuk scope T-04.13.
Contrast verification tetap pekerjaan implementasi, bukan otomatis Pass.
Catatan task ini menjadi rekam keputusan Owner; baseline mentah eksternal dan
Roadmap tetap read-only sampai sinkronisasi kanonis diotorisasi secara khusus.

Input normal tetap memakai border neutral sesuai BUTTON_INPUT §5. Pemilihan
teknis outline esensial menggunakan neutral `text.secondary` agar terlihat pada
surface; `border.primary` tetap token asli untuk batas dekoratif/card. Tidak ada
HEX palette yang diubah. Focus/error menggunakan token mode terkait. Ini adalah
pemetaan komponen dalam batas neutral/kontras, bukan aturan validasi baru.

## 3. Crosswalk dan hard dependency

| Subtask Roadmap | Tanggung jawab FL | AC sumber |
|---|---|---|
| T-04.13.01 Mengimplementasikan color palette | FL-02-01 | FL-02-01-AC01–AC03 |
| T-04.13.02 Mengimplementasikan typography | FL-02-02 | FL-02-02-AC01–AC03 |
| T-04.13.03 Mengimplementasikan spacing | FL-02-03 | FL-02-03-AC01–AC03 |
| T-04.13.04 Mengimplementasikan button components | Button bagian FL-02-04 | FL-02-04-AC01–AC03 |
| T-04.13.05 Mengimplementasikan input components | Input bagian FL-02-04 | FL-02-04-AC01–AC03 |
| T-04.13.06 Mengimplementasikan card components | FL-02-05 | FL-02-05-AC01–AC03 |
| T-04.13.07 Mengimplementasikan reusable widgets | FL-02-06 | FL-02-06-AC01–AC03 |
| Lintas tujuh subtask, dukungan tema | FL-02-07 | FL-02-07-AC01–AC03 |

Hard dependency langsung: FL-02-01/02/03 → FL-01-04; FL-02-04 → FL-02-01/02/03;
FL-02-05 → FL-02-01/03; FL-02-06 → FL-02-01/02/03; FL-02-07 → seluruh FL-02-01–06.
FL-01-04 → FL-01-01/02/03; FL-01-03 → FL-01-01/02; FL-01-02 → FL-01-01.
Urutan implementasi/verifikasi mengikuti dependency. Technical verification
tidak menetapkan status FL atau acceptance Owner secara otomatis.

ID historis FL-02.01–FL-02.07 pada Task Outputs v1.0 berkorespondensi dengan
FL-02-01–FL-02-07 berdasarkan nama task yang sama. Sumber tidak diedit. Gap output
v2.0/instruksi v1.3 kini merupakan riwayat karena v1.0 sudah ditemukan/dibaca.

## 4. Batas presentasi

Tokens menggunakan nilai Confirmed pada enam dokumen T-02.27. Heading “proposed”
lama tidak membatalkan persetujuan final/review T-03.04.05. Poppins, scale,
line height dan letter spacing 0.0 tidak diputuskan ulang. `TextStyle.height`
menggunakan lineHeight/fontSize. Text scaling sistem tidak dikunci/dibatasi.

Komponen: primary/secondary/text button, standard/password input, presentasi
kotak OTP, Summary/Information/List/Detail Card dan 17 reusable components
REUSABLE_COMPONENTS §3. Normal/disabled/loading button, focus/error/disabled
input mengikuti T-02.28; lifecycle/data/validator/callback disuplai pemakai.

OTP hanya menerima slot kotak yang disiapkan pemakai; tidak menetapkan digit,
format, paste/backspace/auto-focus/auto-submit. Password toggle mempertahankan
nilai input. Tidak ada validator NIK/email/password/OTP atau max length baru.
Amount Display menerima teks nominal siap tampil; tidak menghitung keuangan.

Header/avatar/ilustrasi menerima slot asset. Asset final tidak diimprovisasi;
fixture sintetis bukan acceptance logo/ilustrasi final atau FL-01-05 selesai.
Bottom navigation hanya selected index/callback; routing/shell/guard/provider
lengkap tetap T-04.14. Splash/onboarding T-04.15; UI-COMP-001 tetap Proposed
secara visual. Tidak ada route/screen/gallery produk baru untuk pengujian.

Tidak mengimplementasikan auth/session/API/Dio/storage/DTO/generator, fitur
anggota, transaksi finansial atau integrasi backend. Flutter hanya ke Go API
melalui HTTPS pada task pemakainya. Backend/OpenAPI/health/request ID/deviceId,
SQL/schema/data anggota/.env/10_Value dan Production tidak disentuh.

## 5. Allowed dan Restricted Paths

Allowed:

- `mobile/lib/core/theme/**`: colors, typography, dimensions, gradient dan tema.
- `mobile/lib/shared/widgets/**`: komponen presentasi pada §4 saja.
- `mobile/lib/app/kfcis_app.dart`; `mobile/lib/app/bootstrap.dart` untuk lisensi.
- `mobile/assets/fonts/Poppins-{Regular,Medium,SemiBold,Bold}.ttf`, `OFL.txt`;
  registrasi pada `mobile/pubspec.yaml`.
- `mobile/test/core/theme/**`, `mobile/test/shared/widgets/**`,
  `mobile/test/app/bootstrap_test.dart`, `mobile/integration_test/startup_test.dart`.
- Dokumen ini, `testing/T-04.13-verification-evidence.md`, `mobile/README.md`.
- Artefak ignored normal `.dart_tool/`, `build/`, `coverage/`, cache tool yang
  sudah tersedia. `pub get --offline` untuk registrasi asset; tanpa upgrade/pin
  atau perubahan dependency lockfile. Jika cache tidak cukup, hentikan download.

Restricted: semua path lain; backend/OpenAPI/native/flavor/signing/environment,
router/provider lengkap, main/failure boundary yang tidak perlu diubah,
AGENTS/WORKFLOW/skills/coding standards, kickoff Owner, seluruh baseline mentah
eksternal/Roadmap/Backlog/AC/Task Outputs, 09_Test/10_Value, SDK/global config dan
Production. Tidak commit/push/PR/merge atau sinkronisasi cloud otomatis.

## 6. Verifikasi dan gate

`dart format`, `flutter analyze --no-pub`, unit/widget tests dengan coverage;
test nilai token, font metadata/resolution, line height/letter spacing, tema
Light/Dark dan brightness sistem; states/callback/validation presentation;
safe area/keyboard inset/wrapping/semantics/target sentuh/contrast.

Viewport test 320×640, 360×800, 600×960 dan scaling 1.0/1.3/2.0 merupakan cakupan
uji, bukan breakpoint atau batas scaling produk. Fixture/harness hanya pada
test, tanpa route produk. Golden tidak dibuat tanpa baseline/prosedur disetujui.

Regresi bootstrap/failure safety, Android startup integration tanpa HTTP client,
Development/debug APK build dan run emulator Owner disetujui. Tidak restart atau
menutup emulator, mengganti GPU/RAM/driver/rendering backend, menerima lisensi,
mengunduh SDK atau mengubah global environment untuk memaksa readiness.

Target coverage minimal 80% production code testable; hasil 98.11% T-04.12 bukan
gate task baru. Wording 21 AC dan Verification Evidence immutable. Hasil awal
seluruhnya Not Run. Not Run/Blocked bukan Pass. Evidence hasil aktual pada
`testing/T-04.13-verification-evidence.md`; self-review dan review/penerimaan
Owner tetap terpisah. Jangan menetapkan Completed sebelum gate dipenuhi.

## 7. Persetujuan tindak lanjut blocker — 28 Desember 2026

Owner menyatakan **“ya, saya setuju”** terhadap rekomendasi tindak lanjut:

- Secondary button Light memakai `surface.primary #FDFDFD` dengan foreground
  primary yang tetap; secondary Dark tidak diubah.
- Text button Light memakai `brand.primaryDark #A92E3A`; text button Dark tetap
  memakai primary. Primary button dan disabled/loading policy tetap.
- Nilai palette tidak berubah; perubahan ini adalah pemetaan visual komponen
  yang disetujui untuk menuntaskan rasio 4.465766856424285:1 sebelumnya.
- Jalankan ulang format/analyzer, seluruh unit/widget tests tanpa skip, kedua
  tema/state, startup integration, Development/debug build dan run.
- Diagnosis Android hitam membedakan tampilan aktual emulator, frame aplikasi
  dan pengambilan screenshot. Tidak mengganti GPU/renderer/SDK, global config
  atau me-restart/menutup emulator Owner untuk memaksa keberhasilan.

Persetujuan ini menyelesaikan kebutuhan keputusan treatment kontras pada
evidence sebelumnya. Ini belum acceptance hasil atau izin menutup task,
mengubah Roadmap/reference eksternal, commit/push/PR/merge.

## 8. Persetujuan satu restart emulator — 28 Desember 2026

Owner menyatakan: **“saya setuju untuk mengerjakan satu kali restart emulator
yang sama, tanpa wipe data atau perubahan konfigurasi, lalu mengulang run dan
pemeriksaan visual”**.

Ini pengecualian terbatas terhadap larangan restart pada §6–7: satu kali restart
AVD aktif `KFCIS_Devices`, memakai executable dan argumen peluncuran yang sama,
kemudian run normal Development/debug dan pemeriksaan visual. Tidak ada wipe/
reset data, perubahan GPU/RAM/driver/rendering backend/AVD/SDK, atau restart kedua.
Persetujuan bukan acceptance task, izin mengganti source/native policy, mengubah
Roadmap/baseline eksternal atau melakukan commit/push/PR/merge. Hasil aktual
dicatat pada verification evidence T-04.13.

## 9. Konfirmasi visual setelah emulator dibuka Owner — 28 Desember 2026

Owner menyampaikan **“Emulator sudah saya jalankan kembali”**. Codex melanjutkan
run Development/debug yang sudah disetujui, tanpa restart tambahan atau
perubahan konfigurasi. Screenshot ADB aktual menampilkan halaman fondasi dengan
teks dan latar biru muda. Owner mengonfirmasi pengamatan langsung:
**“Ya, teks tersebut tampil pada latar biru muda”**.

Blocker visual startup tertutup untuk pemeriksaan ini; bukti dan batas pada
verification evidence §12. Konfirmasi ini bukan acceptance seluruh hasil
T-04.13, izin perubahan scope atau penutupan Roadmap. Review hasil dan independent
review tetap terpisah; tidak ada commit/push/PR/merge atau sinkronisasi baseline
eksternal yang diotorisasi oleh pesan ini.

## 10. Acceptance Owner dan izin sinkronisasi penutupan — 28 Desember 2026

Setelah review keseluruhan hasil, Project Owner menyatakan:
**“Saya sudah review dan saya nilai sudah Completed. bagaimana menurut anda?”**.
Owner kemudian meminta **“Oke, lanjutkan untuk mencatat acceptance Anda dan
menyinkronkan Roadmap serta baseline terkait”**. Acceptance dicatat sebagai
penerimaan **Owner**, bukan acceptance Codex atas nama pengguna.

T-04.13 dan tujuh subtask diterima **Completed/100%** dalam scope yang disetujui.
Penutupan mengacu 21 AC teknis Pass, 73 unit/widget tests, coverage 567/569,
analyzer/build/startup integration dan konfirmasi visual pada evidence §10–13.
Review Owner telah dilakukan; tidak mengarang independent audit/IR ID tambahan.

Izin write paths diperluas hanya untuk penutupan ini:

- Reference `02_Project_Baselines/`: versi baru Roadmap REV37, Handover v79.0,
  Manifest v61.0 dan Register v5.5 dengan suffix `T-04.13_COMPLETED`.
- Reference `00_READ_FIRST/README_FIRST.md` dan
  `PACKAGE_FILE_INVENTORY_SHA256.md`: pointer/hash terbaru, riwayat dipertahankan.
- Repository `docs/project/2026-12-28-t-04-13-reference-baseline-sync.md`, evidence,
  decision record ini dan `mobile/README.md`: catatan acceptance/versi/hash/batas.

REV36 aktual beserta PIC T-04.12 dan empat baseline lama dipertahankan byte-identik.
Wording AC/Backlog/Task Outputs, status FL/BE, task lain, dependency/priority/output,
source/backend/native/SDK/configuration tidak diubah oleh sinkronisasi.
T-04.14 tetap Not Started; persetujuan bukan izin implementasi task berikut atau
commit/push/PR/merge/unggahan baseline ke GitHub/Project Sources/cloud.

Pelaksanaan sinkronisasi lulus dan hash file aktual telah diverifikasi.
Rincian: [baseline sync](../project/2026-12-28-t-04-13-reference-baseline-sync.md)
dan verification evidence §13. Batas read-only baseline pada fase implementasi
digantikan izin penutupan terbatas di atas; source/runtime/environment tidak
berubah dalam pekerjaan dokumentasi ini.

## 11. Otorisasi commit/push dan deskripsi PR — 28 Desember 2026

Owner meminta **“Push ke github. Saya bolehkan untuk membuat branch baru”** dan
**“Buatkan description untuk Pull Request”**. Commit yang diperlukan untuk push
source/dokumentasi T-04.13 termasuk dalam tindakan ini. Branch feature lokal
`feature/t-04-13-design-system` dipakai; tidak perlu mengganti branch.

Pemeriksaan awal remote membuktikan develop masih
`7b911b3cda76e282dd6a57090a77cdf921f4c79b`; branch T-04.13 belum ada di origin
dan daftar PR untuk head tersebut kosong. Tujuan push origin repository
`kuswandi-ti/kfcis-atm`, tanpa force push atau perubahan remote/settings.

Description siap salin disiapkan di
`docs/decisions/2026-12-28-t-04-13-pull-request-description.md`, base develop.
Permintaan description tidak dijadikan izin membuat PR atau merge. Kickoff Owner
tetap dikecualikan; baseline mentah/artifact lokal/secret tidak disertakan Git.
Hasil aktual push/hash dilanjutkan pada evidence dan baseline sync record.

Source commit **148c333192db1c8cf79db932f4f4447eeb9b08dd** berhasil dipush pada branch tersebut.
Hash remote source cocok dengan HEAD sesudah push; develop tetap base awal.
Description sudah disertakan; belum membuat PR/merge. Catatan source/hash reference
terbaru difinalisasi dalam commit dokumentasi penutup; tip final diperiksa setelah
push. Status acceptance/scope tidak berubah dan task berikut belum dimulai.
