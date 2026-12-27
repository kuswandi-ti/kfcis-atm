# Deskripsi Pull Request T-04.11

**Title:** `feat: complete T-04.11 logging, audit, and health checks`

**Base:** `develop`

**Head:** `feature/t-04-11-logging-error-handling`

Salin isi di bawah sebagai description PR.

---

Composition autentikasi Development kini memiliki logging dan error handling terpusat: setiap request memakai correlation ID, failure response aman, serta access record yang menandai response tidak lengkap. Audit SQL tetap menjadi bukti utama; JSON hanya menyalin metadata aman setelah commit. Health live/ready tersedia dengan kontrak loopback yang disetujui Owner.

## Perubahan

- Shared slog JSON, access/error boundary, safe SQL/error classification, serta mapper transport auth/password terpusat. Encode failure menghasilkan safe 500; panic sesudah response committed mengakhiri koneksi tanpa mencampur body error ke response parsial.
- Audit activation/OTP/session/device/password/inactive/rate rejection mengikuti transisi existing. Rollback/savepoint membuang pending mirror events; audit delivery/notifikasi yang gagal setelah commit atau pada reset anti-enumeration dicatat tanpa membalik hasil bisnis.
- `GET /api/v1/health/live` dan `/api/v1/health/ready`: peer loopback, no-store, request ID, shared PingContext, timeout dari konfigurasi existing; di luar limiter/jam layanan autentikasi. OpenAPI hanya ditambah kontrak health.
- Catatan acceptance Owner, klarifikasi BE-03-05-AC01–03 tanpa mengubah wording AC, rekaman sinkronisasi baseline eksternal REV35/Handover v76/Manifest v58/Register v5.2, serta prompt pembahasan T-04.12.

## Verifikasi

- Lulus: `go test -count=1 ./...`, `go vet ./...`, `go build -buildvcs=false ./...`, `gofmt`, dan `git diff --check`.
- `go test -tags integration -run '^$' ./...` lulus sebagai kompilasi saja.
- Coverage domain 100.0%, repository 80.4%, service 80.2%, app 82.0%, handler 86.3%, middleware 94.0%; enam package terdampak, bukan gate seluruh proyek.
- Fixtures sintetis dan HTTP loopback memeriksa redaksi, correlation, SQL/audit failure, commit/rollback/savepoint, response parsial, serta health gagal→pulih tanpa cache.

## Penerimaan dan batas

Owner telah mereview dan menerima parent T-04.11 serta tujuh subtask Completed/100% dalam batas Development/repository. Bukti: [verification evidence](https://github.com/kuswandi-ti/kfcis-atm/blob/feature/t-04-11-logging-error-handling/testing/T-04.11-verification-evidence.md), [scope/decisions](https://github.com/kuswandi-ti/kfcis-atm/blob/feature/t-04-11-logging-error-handling/docs/decisions/2026-12-27-t-04-11-readiness-and-scope.md), dan [baseline sync](https://github.com/kuswandi-ti/kfcis-atm/blob/feature/t-04-11-logging-error-handling/docs/project/2026-12-27-t-04-11-reference-baseline-sync.md).

Race test terhalang CGO=0; goimports/golangci-lint/govulncheck/gcc tidak tersedia. SQL live, email live, Postman, full OpenAPI/YAML conformance, deployment/Tunnel dan Production belum diverifikasi pada task ini. Runtime SQL OUTPUT/permission tetap memerlukan verifikasi lingkungan. JSON best effort tidak menyediakan atomicity/replay bersama SQL.

Startup/maintenance outage, retensi/collector/admin audit operasional, deviceId OpenAPI, serta feature routes dan batas seluruh API yang belum diterima tetap follow-up terpisah. Tidak ada schema/migration/dependency baru, mutasi tabel operasional, atau konfigurasi Production. Dokumen kanonis eksternal tetap berada di folder referensi lokal; Git memuat daftar versi/hash dan bukti sinkronisasinya. PR ini tidak menyatakan seluruh task BE selesai atau kesiapan Production.
