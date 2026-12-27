# Backend KFCIS Mobile App ATM Koperasi

## Environment startup

Untuk menjalankan backend secara lokal, salin [`.env.example`](.env.example)
ke `.env` di direktori `backend`. Isi alamat database, port, nama database,
dan akun yang disetujui. Jalankan Go API dengan direktori kerja `backend`.
File `.env` diabaikan Git. Lindungi file dengan hak akses akun yang menjalankan
backend dan simpan kredensial untuk masing-masing environment secara terpisah.

Untuk berganti mode lokal, ubah `APP_ENV` ke `development` atau `production`
beserta `DB_*` yang sesuai, lalu jalankan ulang backend. Loader membaca file
sekali saat startup. Setiap variabel yang sudah disetel pada process environment
diprioritaskan, termasuk nilai kosong yang kemudian diperiksa oleh validasi.

Gunakan satu `KEY=value` per baris. Baris kosong dan baris komentar berawalan
`#` diabaikan. Tanda kutip tunggal atau ganda mengapit nilai literal, misalnya
saat kata sandi memuat spasi di awal atau akhir. Komentar ditempatkan di baris
tersendiri. Gunakan setiap key sekali dalam file.

Untuk deployment Production, sediakan `APP_ENV=production` serta konfigurasi
layanan melalui process environment dan kredensial melalui mekanisme secret
yang disetujui. File `.env` bersifat opsional saat seluruh konfigurasi wajib
sudah disediakan oleh proses.

Reset password memakai URL dasar email terpisah melalui
`AUTH_PASSWORD_RESET_LINK_BASE_URL`. Development lokal memakai URL loopback di
`.env.example`; aplikasi/API saat ini belum menyediakan halaman UI reset, jadi
untuk pemeriksaan manual token dan request ID diambil dari URL fragment email.
Production harus memakai HTTPS dan URL aplikasi yang memang tersedia.

### SQL Server TLS

Sesuai keputusan Project Owner tanggal 25 Desember 2026, set
`DB_TRUST_SERVER_CERTIFICATE=true` untuk environment Development dan
Production. Pastikan `DB_ENCRYPT=true` tetap aktif. Variabel trust certificate
memiliki default runtime `false`, sehingga konfigurasi proses Production harus
menetapkannya secara eksplisit. Nilai pada `.env.example` mengikuti keputusan
tersebut.

## Izin akun database

Atas keputusan Project Owner tanggal 25 Desember 2026, akun database untuk
environment Development boleh memiliki izin `INSERT`, `UPDATE`, `DELETE`,
`CONTROL`, dan `ALTER` pada lima tabel operasional yang tercantum di
`AGENTS.md`. Metadata permission Development menunjukkan izin efektif tersebut
pada kelima tabel. Keputusan ini hanya menetapkan hak akun Development; kode
aplikasi tetap tidak boleh menulis atau mengubah tabel operasional. Izin
Production tetap read-only sampai ada keputusan terpisah. Pemeriksaan metadata
tidak menjalankan DML/DDL dan tidak mengubah izin database.

AC03 BE-02-01 mengikuti redaksi revisi matriks penerimaan v1.6. Integration
check Development memverifikasi izin efektif yang disetujui pada kelima tabel;
review source memastikan kredensial tidak dicatat dan kode aplikasi tidak
menjalankan DML/DDL terhadap tabel operasional. Matriks v1.5 tetap tersimpan
sebagai riwayat.

## Alamat dan port HTTP

Isi pengaturan berikut di `.env` lokal atau pada process environment untuk
mengganti nilai bawaan pada Development atau Production.

| Variabel | Default jika tidak disetel | Nilai yang diterima |
| --- | --- | --- |
| `HTTP_HOST` | `127.0.0.1` | Alamat IP loopback tanpa zona, seperti `127.0.0.1` atau `::1`. |
| `HTTP_PORT` | `8080` | Bilangan bulat antara `1` dan `65535`. |

Nilai kosong atau tidak valid menyebabkan startup gagal. Listener
autentikasi Development menggunakan alamat loopback ini. Kebijakan proxy dan
deployment Production masih memerlukan pengaturan terpisah.

## Level log

`LOG_LEVEL` mengatur level minimum log JSON yang ditulis ke stderr.
Default berlaku saat variabel tidak disetel.

| `APP_ENV` | Default | Nilai `LOG_LEVEL` yang diterima |
| --- | --- | --- |
| `development` | `INFO` | `DEBUG`, `INFO`, `WARN`, `ERROR` |
| `production` | `INFO` | `INFO`, `WARN`, `ERROR` |

Nilai kosong atau di luar daftar menggagalkan startup. Sebelum listener
dimulai, backend mencatat rencana startup pada level `INFO`. Kegagalan
inisialisasi dicatat pada level `ERROR` tanpa nilai konfigurasi sensitif.

### Logging dan error handling T-04.11

Composition autentikasi Development memakai logger JSON bersama. Urutan
pipeline: request timeout, request ID, access logging, panic recovery, routing
health/application. Jalur application melewati global limit, peer limit,
router, kemudian middleware/handler per operasi. Logger
membawa `service`, `log_type=operational`, serta `environment` yang telah
divalidasi. Log bootstrap sebelum validasi belum membawa environment.

Access record memuat `request_id`, `method`, `path`, `status`, `duration`
(string durasi Go), dan `completed`. `path` merupakan pola route server tanpa
nilai identifier; nilainya kosong jika request ditolak sebelum routing atau
route tidak dikenal. Method yang tidak termasuk method HTTP standar dicatat
sebagai `OTHER`. Tidak ada pencatatan body, query string, Authorization,
cookie, IP, atau URL mentah.

Error response dipantau pada boundary yang sama. Business/validation error
dicatat pada `WARN`, technical error pada `ERROR`, dan access record terpisah
pada `INFO`, mengikuti minimum `LOG_LEVEL`. Penyebab SQL, timeout, cancellation,
dan kegagalan transport dicatat sebagai kategori aman; raw error, query, dan
parameter tidak diserialisasi ke log. Kegagalan encode JSON sebelum response
dimulai menghasilkan 500 `INTERNAL_ERROR`, bukan response sukses kosong.
Mapping autentikasi/password existing dan `error.requestId` dipertahankan.

Panic sebelum header terkirim menghasilkan 500 `INTERNAL_ERROR`. Panic setelah
response dimulai mengakhiri koneksi tanpa menambahkan JSON error ke body
parsial; access record membawa `completed=false`. Kegagalan write/flush juga
dicatat dengan `completed=false`. Status `0` berarti tidak
ada final HTTP status yang sempat dikirim sebelum abort/hijack. Panic payload
tidak dicatat; stack internal hanya berisi nama fungsi dan nomor baris tanpa
argumen. Diagnostic fallback `net/http` diarahkan ke JSON dengan kategori
`http_transport`, tanpa pesan mentah yang mungkin mengandung data sensitif.

Audit autentikasi memakai SQL append-only sebagai bukti utama dan JSON
`log_type=auth_audit` sebagai salinan metadata setelah commit berhasil.
Penyimpanan SQL tidak terfilter oleh `LOG_LEVEL`; salinan JSON memakai level
INFO dan mengikuti filter tersebut. JSON memuat `audit_event_id`, waktu UTC
`occurred_at`, `event_type`, `outcome`, serta `failure_category` dan `request_id`
jika tersedia, bersama metadata dasar logger. NIK, email, IP, device/session ID,
password, OTP, credential, token maupun hash tidak disalin ke JSON.

Rollback transaksi atau savepoint membuang event JSON yang dibatalkan; commit
gagal tidak menerbitkan event sebagai committed. SQL dan stderr bukan transaksi
terdistribusi: JSON bersifat best effort, tanpa replay/durabilitas tambahan.
Access/error log mempunyai tujuan terpisah dari bukti event audit. Audit
mencakup keputusan aktivasi/OTP, login/logout, pembuatan session/perangkat,
refresh/rotation/reuse, revocation/expiry pada transisi existing, password,
inactive member, serta rate rejection. Tidak ada aturan expiry/revoke baru.

Kegagalan audit kritis sebelum commit menghasilkan error teknis/rollback.
Kegagalan audit notifikasi setelah password committed, atau audit delivery reset
dengan response anti-enumeration, dicatat sekali sebagai operational ERROR
`audit_write_failed` tanpa mengubah hasil bisnis existing menjadi kegagalan.
Retensi audit numerik, collection/storage lingkungan, dan akses administrator
di luar aplikasi tetap memerlukan keputusan operasional; aplikasi tidak
mengelola file/rotasi. Retensi OTP 90 hari tetap terpisah dari retensi audit.
Kontrak health disetujui Owner dan diimplementasikan di bawah.
Snapshot `DatabaseReadyAtStartup` bukan live health check. Perbedaan perilaku startup
ketika database unavailable terhadap desain §63.5 juga masih terbuka.

Lihat [keputusan scope](../docs/decisions/2026-12-27-t-04-11-readiness-and-scope.md)
dan [bukti verifikasi](../testing/T-04.11-verification-evidence.md). T-04.11
telah diterima Owner dan dicatat Completed untuk subset Development/repository
pada 27 Desember 2026; penerimaan ini tidak menyatakan kesiapan Production.
Roadmap REV35, Handover v76.0, Manifest v58.0 dan Register v5.2 pada folder
referensi kanonis telah disinkronkan. Rincian acceptance ada pada bagian 9
dokumen bukti verifikasi tersebut; daftar versi/hash ada pada
[rekaman sinkronisasi referensi](../docs/project/2026-12-27-t-04-11-reference-baseline-sync.md).

### Health check Development — T-04.11.07

Endpoint berikut tersedia selama proses listener Development berjalan:

| Endpoint | Response |
|---|---|
| `GET /api/v1/health/live` | 200 `{"data":{"status":"alive"}}`; tanpa akses database. |
| `GET /api/v1/health/ready` | Menjalankan `PingContext` pada shared database handle setiap request. Berhasil: 200 `{"data":{"status":"ready"}}`. Gagal/timeout: 503 `SERVICE_UNAVAILABLE` dengan pesan aman existing. |

Kedua endpoint tidak memerlukan Bearer/session dan hanya menerima peer koneksi
loopback (IPv4/IPv6). Header forwarding tidak digunakan sebagai sumber peer.
Peer bukan loopback/alamat tidak valid ditolak 403 `ACCESS_DENIED` sebelum
probe. Method selain GET, termasuk HEAD, ditolak 405 `INVALID_REQUEST` dengan
`Allow: GET`. Semua response membawa `Cache-Control: no-store` dan
`X-Request-ID`; error JSON memakai nilai yang sama pada `error.requestId`.

Timeout probe adalah nilai terkecil antara `DB_CONNECT_TIMEOUT` dan
`AUTH_REQUEST_TIMEOUT`, serta tidak memperpanjang deadline request. Tidak ada
cache, retry aplikasi, query bisnis, atau pemeriksaan email/Cloudflare.
Health melewati tracing/logging/recovery tetapi berada di luar limiter
autentikasi dan jam layanan. Pemeriksaan health tidak menulis audit SQL atau
mengonsumsi quota request autentikasi.

Readiness hanya membuktikan konektivitas SQL pada saat probe, bukan kesiapan
seluruh fitur, schema, atau permission. Startup/maintenance masih dapat
menghentikan proses sesuai perilaku existing; saat itu monitor menerima
kegagalan koneksi, bukan health response. Perubahan kebijakan tersebut,
deployment monitoring/Tunnel, dan Production tetap pekerjaan terpisah.

Untuk pemeriksaan lokal ketika listener sudah berjalan, gunakan
`http://127.0.0.1:<HTTP_PORT>/api/v1/health/live` atau `/api/v1/health/ready`.
Tidak diperlukan token atau data anggota.

## Verifikasi

Jalankan `go test ./...` dari direktori `backend` untuk memeriksa validasi
startup dan konfigurasi dengan data uji sintetis.

## Fondasi autentikasi Development

Migrasi `001_authentication_schema.sql`, `002_service_hours.sql`, dan
`003_activation_otp_email_binding.sql` telah
dijalankan pada database Development `Koperasi` pada 26 Desember 2026.
Migrasi tidak mengisi akun atau jadwal layanan; keduanya disiapkan terpisah
untuk pengujian sintetis. Penerapan pada environment lain memerlukan
persetujuan dan pemeriksaan terpisah.

Konfigurasi OTP memakai `AUTH_OTP_HMAC_ACTIVE_VERSION` dan
`AUTH_OTP_HMAC_KEYS_JSON`; nilai kunci disediakan melalui environment yang
terlindungi dan harus berbeda dari seluruh password pepper. Contoh nama
variabel email Resend/Brevo dan password pepper juga tersedia di `.env.example`.
Pilih satu provider dengan `EMAIL_PROVIDER=resend` atau `EMAIL_PROVIDER=brevo`;
jika tidak diisi, backend memakai Resend agar konfigurasi yang sudah ada tetap
berjalan. Hanya key, sender email, sender name opsional, dan timeout provider
terpilih yang divalidasi. Brevo memakai Transactional Email API; daftarkan dan
verifikasi sender di Brevo sebelum digunakan. Simpan API key hanya sebagai
secret environment backend.

Project Owner menyetujui batas global sementara Development untuk satu
instance berupa token bucket lima request per detik dengan burst 20. Router
Development juga menggunakan batas per peer dan endpoint sesuai spesifikasi.
Penyimpanan bersama dan limit Production belum ditetapkan. Header IP dari
proxy tidak dipercaya pada listener Development; akses langsung menggunakan
alamat loopback.

Project Owner menerima keterbatasan Development bahwa login SQL yang digunakan
memiliki peran administrator dan karenanya izin audit insert-only tidak dapat
dipaksakan pada login tersebut. Kode aplikasi hanya menambah audit dan tidak
menulis ke lima tabel operasional. Production memerlukan login non-admin dan
izin audit yang ditegakkan.

### Menjalankan dan mencoba endpoint

Pastikan `.env` Development berisi konfigurasi database, password pepper,
OTP HMAC, provider email yang dipilih, dan keempat timeout HTTP yang
dicantumkan di `.env.example`.
`AUTH_ACTIVATION_TEMPORARY_PASSWORD` adalah password sementara bersama untuk
anggota yang akunnya sudah disiapkan Pengurus dan belum teraktivasi. Simpan
sebagai secret environment dan pisahkan nilainya antar-environment. Password
pribadi yang dibuat saat aktivasi tetap di-hash secara individual.
Migrasi `004_otp_retention.sql` wajib telah diterapkan sebelum menjalankan kode
terbaru. `OTP_RETENTION_INTERVAL=24h` adalah interval yang disetujui untuk
Development. Cleanup berjalan saat startup dan selanjutnya pada interval itu;
record OTP terminal dihapus setelah 90 hari, dan bukti email terverifikasi
untuk aktivasi yang belum selesai disimpan terpisah. Jika cleanup gagal, server
berhenti dan perlu diperiksa sebelum dijalankan kembali. Konfigurasi serta
penerapan Production memerlukan peninjauan tersendiri.
Keyring password dan OTP harus berbeda dan disimpan dengan aman; kehilangan
password pepper membuat password yang telah di-hash tidak dapat diverifikasi.
Dari direktori `backend`, jalankan `go run ./cmd/api`. Listener Development
tersedia pada `http://127.0.0.1:8080/api/v1` selama proses berjalan.
Impor [koleksi Postman Development](../testing/KFCIS_T-04.07_Authentication.postman_collection.json)
dan isi variabel yang kosong secara lokal. Koleksi tidak menyertakan secret.

Untuk akun sintetis yang telah disiapkan, urutan Postman adalah:

1. `POST /activations` dengan JSON `nik` dan `temporaryPassword`. Simpan
   `data.activationId` dan `data.activationCredential` sebagai variabel lokal.
2. `POST /activations/{activationId}/email` dengan header
   `Authorization: Activation <activationCredential>` dan JSON `email` serta
   `temporaryPassword`. OTP dikirim melalui provider email yang dipilih di
   `EMAIL_PROVIDER`.
3. `POST /activations/{activationId}/otp/verify` dengan header activation
   yang sama dan JSON `otp`. OTP serta activation credential berlaku lima menit.
4. `POST /activations/{activationId}/complete` dengan header activation dan
   JSON `newPassword` serta `confirmPassword`. Password aktivasi minimal delapan
   karakter dan hanya menggunakan huruf serta angka ASCII.
5. `POST /sessions` dengan `identity`, `password`, dan objek `device` yang
   berisi UUID acak `deviceIdentifier`, `deviceName`, `deviceType`,
   `operatingSystem`, dan `appVersion` opsional. Login baru memerlukan jadwal
   layanan yang valid dan terbuka.
6. Gunakan access token sebagai `Authorization: Bearer <accessToken>` untuk
   `GET /sessions/current`, `DELETE /sessions/current`, dan operasi perangkat.
   `POST /sessions/refresh` menerima JSON `refreshToken` dan mengembalikan
   pasangan token baru; token refresh sebelumnya tidak boleh dipakai kembali.

Jika proses sudah `InProgress`, panggil ulang Start Activation untuk mendapat
credential baru. Penerbitan credential baru membatalkan OTP aktif dan bukti OTP
terverifikasi sebelumnya; panggil `POST /activations/{activationId}/otp/resend`
dengan header activation dan verifikasi OTP yang baru. Resend
memiliki cooldown 60 detik dan batas lima kali berhasil. Jangan menaruh token,
OTP, password, atau data anggota pada contoh, log, atau koleksi yang dibagikan.


### Status korelasi audit T-04.07

Repository autentikasi meneruskan request ID dari context sebagai parameter
`tbl_auth_audit_log.RequestID`. Operasi latar tanpa request menyimpan NULL.
Middleware menerima tepat satu UUID v4 kanonis pada `X-Request-ID`, menerima
huruf besar/kecil, dan mengembalikan bentuk lowercase. Header hilang, kosong,
duplikat atau tidak valid diganti UUID v4 baru. Nilai diteruskan melalui context
ke audit autentikasi; pekerjaan latar tanpa request memakai NULL. Error JSON
memakai ID yang sama. Jalankan ulang listener dari source terbaru agar
perubahan ini aktif; instance review saat ini tersedia di `127.0.0.1:8081`. Lihat
[rekonsiliasi](../testing/T-04.07-reconciliation.md).
