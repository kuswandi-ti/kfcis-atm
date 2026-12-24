# Backend KFCIS Mobile App ATM Koperasi

## Environment startup

Isi konfigurasi pada process environment sebelum menjalankan Go API.
`APP_ENV` wajib diisi secara eksplisit dengan `development` atau
`production`. Startup gagal jika nilainya kosong atau di luar pilihan tersebut.

- **Development**. Pada sesi PowerShell yang menjalankan backend, gunakan
  `$env:APP_ENV = 'development'` dan sediakan variabel `DB_*` untuk SQL Server
  Development. Daftar variabel dan contoh nilai tersedia di
  [configs/database.example.env](configs/database.example.env).
- **Production**. Sediakan `APP_ENV=production` dan konfigurasi database
  Production pada environment proses layanan backend. Gunakan pengelolaan
  secret backend yang disetujui untuk memasok credential Production.

File contoh berfungsi sebagai referensi untuk mengisi variabel proses.
Loader membaca process environment. Simpan credential Development dan
Production secara terpisah dan di luar Git.

## Alamat dan port HTTP

Isi pengaturan berikut di process environment untuk mengganti nilai bawaan
pada Development atau Production:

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
