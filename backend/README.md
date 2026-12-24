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

## Alamat dan port HTTP

Isi pengaturan berikut di `.env` lokal atau pada process environment untuk
mengganti nilai bawaan pada Development atau Production.

| Variabel | Default jika tidak disetel | Nilai yang diterima |
| --- | --- | --- |
| `HTTP_HOST` | `127.0.0.1` | Alamat IP loopback tanpa zona, seperti `127.0.0.1` atau `::1`. |
| `HTTP_PORT` | `8080` | Bilangan bulat antara `1` dan `65535`. |

Nilai kosong atau tidak valid menyebabkan startup gagal. Saat listener
diintegrasikan, konfigurasikan origin Cloudflare Tunnel agar menggunakan
alamat dan port yang sama. Entrypoint saat ini memuat dan memvalidasi
konfigurasi tersebut.

## Level log

`LOG_LEVEL` mengatur level minimum log JSON yang ditulis ke stderr.
Default berlaku saat variabel tidak disetel.

| `APP_ENV` | Default | Nilai `LOG_LEVEL` yang diterima |
| --- | --- | --- |
| `development` | `INFO` | `DEBUG`, `INFO`, `WARN`, `ERROR` |
| `production` | `INFO` | `INFO`, `WARN`, `ERROR` |

Nilai kosong atau di luar daftar menggagalkan startup. Startup yang sukses
mencatat bahwa konfigurasi telah dimuat pada level `INFO`. Kegagalan
inisialisasi dicatat pada level `ERROR` tanpa nilai konfigurasi sensitif.

## Verifikasi

Jalankan `go test ./...` dari direktori `backend` untuk memeriksa validasi
startup dan konfigurasi dengan data uji sintetis.
