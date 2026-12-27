# Keputusan: Provider Email Transaksional

**Tanggal:** 27 Desember 2026  
**Status:** Disetujui Project Owner melalui instruksi implementasi pada sesi ini

## Keputusan

Backend boleh memilih satu provider email transaksional saat startup melalui
`EMAIL_PROVIDER`, dengan nilai `resend` atau `brevo`. Jika variabel tidak ada
atau kosong, backend menggunakan `resend` agar konfigurasi yang sudah ada
tetap kompatibel. Backend hanya memvalidasi kredensial provider yang dipilih.

Brevo digunakan melalui Transactional Email API HTTPS. API key, alamat sender,
nama sender opsional, dan timeout disediakan lewat konfigurasi backend yang
terlindungi. Provider aktif yang gagal mengirim tidak memicu fallback otomatis
ke provider lain.

Keputusan ini mencakup email OTP aktivasi, tautan reset kata sandi, dan
notifikasi perubahan kata sandi yang telah memakai abstraksi sender bersama.
Tidak mengubah API publik, alur autentikasi, isi kebijakan bisnis, database,
atau konfigurasi Production aktual.

## Batas verifikasi

Implementasi lokal dan pengujian dengan server HTTP tiruan tidak membuktikan
deliverability atau kesiapan Production. Pengiriman live dan pengaturan secret
Development/Production tetap dilakukan terpisah oleh pemilik environment.
