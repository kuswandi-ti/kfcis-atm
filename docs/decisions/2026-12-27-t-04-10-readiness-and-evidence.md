# T-04.10 Security Middleware — Keputusan Scope dan Bukti

**Tanggal:** 27 Desember 2026

**Roadmap analisis:** REV33; baseline setelah acceptance: REV34.

**Status:** Parent dan tujuh subtasks Completed menurut Owner acceptance dengan batas subset Development/repository-level. Catatan sebelum acceptance di bawah dipertahankan sebagai riwayat.

## Batas penerimaan

T-04.10 diverifikasi terhadap route yang benar-benar dirakit pada Development composition. Route account, dashboard, savings, dan loans yang belum memiliki handler/composition tidak dinyatakan terlindungi atau teruji oleh bukti ini. Ownership pada resource anggota di route tersebut harus diverifikasi saat handler terkait tersedia.

## Keputusan `deviceId`

Atas keputusan Project Owner dalam percakapan T-04.10 tanggal 27 Desember 2026, `deviceId` untuk operasi logout device dan device session status divalidasi sebagai UUID v4 kanonis. OpenAPI saat ini menyebut format/panjang identifier belum ditetapkan; keputusan ini merupakan keputusan spesifik T-04.10 dan belum mengubah kontrak OpenAPI.

## Bukti T-04.10.01 — Authentication middleware

- Bearer middleware memvalidasi access token memakai session validation service sebelum subset handler Bearer Development dijalankan.
- Middleware menaruh `domain.CurrentSession` tervalidasi di request context.
- Header Authorization hilang, malformed, duplikat, scheme keliru, token invalid, dan validator error ditolak dengan response aman.
- Route tanpa scheme, ActivationAuth, dan PasswordResetAuth tidak dibungkus Bearer middleware.
- File: `backend/internal/app/authentication.go`, `backend/internal/app/authentication_middleware.go`, `backend/internal/app/authentication_middleware_test.go`.
- Batas: operasi account/dashboard/savings/loans belum dirakit di Development composition.

## Checklist validasi T-04.10.04

| Area dalam Development composition | Validasi yang diperiksa | Bukti/batas |
|---|---|---|
| Activation ID | UUID v4 kanonis pada path `activationId` | Handler activation dan test endpoint |
| Activation request body | JSON tunggal, field asing ditolak, field wajib diperiksa | `DecodeJSON`; handler/test activation |
| Verify OTP | format enam digit diperiksa service | OTP verifier dan service tests |
| Login/refresh | JSON dan field wajib; device input divalidasi service | Handler/service tests; tidak menambah limit body baru |
| Authorization header | satu header dengan scheme sesuai operasi | Handler auth/password tests; Bearer middleware tests |
| Device ID | keputusan Owner: UUID v4 kanonis | Service tests menerima ID kanonis dan menolak malformed/non-canonical ID |
| Reset request ID | tidak kosong; format/panjang belum ditetapkan | Tidak ditambah format baru |
| Enum/pagination feature routes | belum terverifikasi | Savings/loan handlers belum dirakit di Development composition |

## Bukti lain

- T-04.10.03: RL-01 test memeriksa tiga kegagalan password dan lockout satu jam; RL-04 test memeriksa lock pada kegagalan OTP ketiga; RL-05 test memeriksa cooldown 60 detik, maksimum lima resend berhasil, lock dan reset quota, serta provider failure tanpa penyimpanan state. Numeric global limit, shared storage multi-instance, dan RL-11 feature-route coverage tetap di luar bukti subset.
- T-04.10.05: verifikasi sumber menemukan `X-Request-ID` sebagai header response eksplisit dan JSON response memakai `Content-Type`; tidak ditemukan kewajiban security header tambahan pada sumber yang diperiksa. Tidak ada header baru ditambahkan. Diterima Owner.
- T-04.10.06: review subset handler tidak menemukan logging eksplisit password, OTP, token, atau Authorization; audit rate-limit mencatat metadata event/request ID. Diterima Owner dengan batas subset.
- T-04.10.07: repository operasional membaca lima tabel operasional; repository test memeriksa query, parameterisasi input hostile, dan larangan SQL tulis. Diterima Owner sebagai bukti repository-level, bukan route-to-repository end-to-end.

## Verifikasi yang dijalankan

- `go test ./internal/app ./internal/handler` — lulus.
- `go test ./internal/repository ./internal/service` — lulus.
- `go test ./internal/app ./internal/handler ./internal/repository ./internal/service` — lulus.
- `go test ./internal/service ./internal/handler` — lulus setelah keputusan UUID `deviceId`.
- `go test ./internal/repository` — lulus untuk bukti read-only.
- `git diff --check` — tidak melaporkan whitespace error pada pemeriksaan terakhir.

## Status acceptance

Owner menerima T-04.10.05, .06, dan .07 dalam batas di atas. Bukti .01–.04 disiapkan untuk review; dokumen ini tidak menyatakan parent T-04.10 Completed. Roadmap REV33 tetap sumber status task dan belum diubah.

## Koreksi rekonsiliasi dan review middleware

Pembacaan isi workbook `KFCIS_T-02.31.05_Acceptance_Criteria_v1.8_BE-02-04_DEVELOPMENT_PERMISSION_DECISION.xlsx` mengonfirmasi bahwa file tersebut memuat AC BE-03-08, BE-05-05, BE-07-02, dan BE-08-02, masing-masing AC01–AC03 berstatus Approved. Pernyataan sebelumnya dalam percakapan bahwa workbook hanya menyediakan AC BE-02-04 dikoreksi. Approved adalah persetujuan kriteria, bukan hasil pengujian atau penerimaan implementasi task.

Review kode menemukan middleware Bearer sebelumnya memetakan semua error validator ke 401. Implementasi diperbaiki: sesi invalid tetap 401 SESSION_INVALID, anggota inactive menjadi 403 MEMBER_INACTIVE, dan error lain menjadi 503 SERVICE_UNAVAILABLE dengan pesan aman. Test mencakup kegagalan dependency dan inactive member. Composition test juga mencakup penolakan credential kosong untuk ketujuh operasi Bearer yang telah dirakit. Bukti tersebut tidak menyatakan valid-session HTTP integration dengan SQL Server live telah dijalankan.

## Paket review penutupan subset Development

**Required Output:** Backend Security Middleware, direalisasikan oleh kode middleware/wiring dan test dalam `backend/internal/app/`, test ambang login pada `backend/internal/repository/session_critical_test.go`, serta dokumen bukti ini. Status: siap ditinjau dengan keterbatasan; bukan klaim completion seluruh API.

| Subtask | Bukti untuk review | Status penerimaan |
|---|---|---|
| .01 | `TestDevelopmentBearerPolicyThroughRouter` memakai fungsi wiring yang dipakai composition dan router aktual dengan handler sintetis. Seluruh operasi subset diuji dengan token hilang, invalid, dan valid; tujuh operasi Bearer mendapatkan identitas tervalidasi. Test middleware juga memeriksa duplicate Authorization, inactive member, dan error validator. | Menunggu penerimaan Owner untuk subset |
| .02 | `TestDeviceLogoutChecksOwnershipAndCurrentSession` dan `TestReadDevicesEnforcesOwnershipAndMemberStatus` memeriksa pembatasan device milik akun lain; repository menurunkan identitas dari token/session. Tidak ada middleware authorization resource umum baru. | Menunggu penerimaan Owner untuk kontrol existing subset; resource anggota lain belum tercakup |
| .03 | Test repository login memeriksa state awal counter 0, 1, 2 dan nilai update yang dihasilkan, termasuk lock satu jam pada counter ketiga. Fixture tidak mensimulasikan tiga transaksi persisten berurutan. Test OTP mencakup RL-04/05; test limiter memeriksa selector dan fail-closed. | Menunggu penerimaan Owner dengan batas RL-11 dan multi-instance |
| .04 | Checklist di atas dan test handler/service tersedia; keputusan UUID device dicatat. Body/header/path validation yang ada ditinjau untuk subset. Test device yang ditinjau belum merupakan bukti exhaustive seluruh variasi UUID. | Menunggu penerimaan Owner dengan batas feature routes |
| .05 | Review header wajib sumber kanonis; tidak menambahkan kebijakan header | Diterima Owner dalam percakapan |
| .06 | Review response/log subset auth/session/device/password | Diterima Owner dalam percakapan |
| .07 | Repository read-only dan test lima tabel operasional | Diterima Owner pada tingkat repository |

### Pemeriksaan setelah penguatan wiring

- `gofmt` pada file app yang berubah: selesai.
- `go test ./internal/app ./internal/handler ./internal/repository ./internal/service`: lulus, memakai GOCACHE di direktori temporary sistem.
- `go vet ./internal/app ./internal/handler ./internal/repository ./internal/service`: lulus.
- `go build -buildvcs=false ./...`: lulus dari `backend`.
- `go test -race` pada empat package: terhalang `-race requires cgo`; `CGO_ENABLED=0`.
- `goimports`, `golangci-lint`, dan `govulncheck`: tidak tersedia pada PATH. Query `Get-Command` tidak menemukan tool tersebut dan mengembalikan nonzero; ini bukan kegagalan test/vet/build yang mendahuluinya.
- `git diff --check`: lulus; warning konversi LF ke CRLF ditampilkan Git.
- `backend/.task-gocache`: tidak ada pada pemeriksaan akhir.
- SQL Server live integration, Postman, full OpenAPI conformance, coverage gate, dan Production/deployment security: tidak dijalankan dalam verifikasi akhir ini.

### Pekerjaan lanjutan jika acceptance mensyaratkan seluruh API

1. Sahkan sumber/query dan response profil untuk GET /account sesuai keputusan T-04.06 §11; QRY-MEMBER-001 tidak boleh dialihfungsikan.
2. Selesaikan handler feature dan dependency task BE pemiliknya; AC v1.8 tersedia, tetapi persetujuan wording AC tidak membuktikan penerimaan implementasi predecessor.
3. Pasang dan uji ownership, RL-11, pagination/filter, serta trace read-only pada route account/dashboard/savings/loans ketika handler tersedia.
4. Parent hanya dapat ditetapkan Completed setelah Owner menerima subset beserta pengecualiannya secara eksplisit, atau bukti seluruh API telah dituntaskan dan diterima. Acceptance .05–.07 tidak otomatis menjadi acceptance parent.

## Konfirmasi penerimaan parent dan sinkronisasi baseline

Project Owner menyatakan **"Oke, saya menerima dan accept"** atas pengajuan parent T-04.10 dan .01–.04 dengan batas subset Development; .05–.07 telah diterima sebelumnya dengan batas masing-masing. Konfirmasi ini menggantikan status menunggu review yang dicatat dalam riwayat di atas.

Baseline lokal baru: `Master_Project_Development_Roadmap_KFCIS_REV34_T-04.10_COMPLETED.xlsx`, Handover v75.0, Manifest v57.0, Change Register v5.1. Parent dan tujuh subtasks dicatat Completed dengan catatan batas pada workbook. Dependency T-04.06, priority Medium, Required Output Backend Security Middleware, wording task/subtask, dan status task lainnya dipertahankan. Workbook versi sebelumnya tetap tersedia.

Verifikasi sinkronisasi: integritas ZIP dan XML workbook valid; perbandingan nilai sel dan formula dengan REV33 memastikan hanya banner revisi dan field status/progress/tanggal/catatan T-04.10 yang berubah. Formula dipertahankan dan workbook diminta menghitung ulang saat dibuka. Nilai hasil formula Dashboard belum dihitung ulang oleh Excel pada sesi ini.

Coverage feature routes dan keterbatasan yang disebut pada paket review tetap menjadi pekerjaan lanjutan. Acceptance ini tidak menyatakan implementasi seluruh API, Production readiness, atau penerimaan task BE lain. Perubahan source/test/dokumen repo belum di-commit atau di-push.
