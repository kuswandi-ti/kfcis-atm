# Keputusan izin akun database Development â€” BE-02-01

Tanggal: 25 Desember 2026<br>
Pemutus: Project Owner

## Keputusan

Akun SQL Server yang digunakan oleh environment Development boleh mempunyai
izin `INSERT`, `UPDATE`, `DELETE`, serta izin kontrol/alter (`CONTROL` dan
`ALTER`) pada lima tabel operasional berikut:

- `dbo.dbAnggota`
- `dbo.dbKoperasi`
- `dbo.dbPinjaman`
- `dbo.dbCicilan`
- `dbo.cbJenisTransaksi`

Keputusan ini berlaku untuk akun Development. Keputusan ini tidak memberikan
izin tulis kepada kode aplikasi: backend tetap hanya membaca tabel operasional,
dan tidak boleh menjalankan DML/DDL atau memodifikasi tabel tersebut secara
tidak langsung. Izin Production tetap read-only sampai ada keputusan terpisah.

## Bukti metadata Development

Pemeriksaan katalog izin SQL Server menggunakan `HAS_PERMS_BY_NAME` untuk
memeriksa izin efektif pada masing-masing dari lima tabel. Hasil yang
tercatat menemukan `SELECT`, `INSERT`, `UPDATE`, `DELETE`, `CONTROL`, `ALTER`,
dan `TAKE OWNERSHIP` pada kelima tabel. Pemeriksaan ini hanya membaca metadata;
tidak mengambil atau mengubah isi tabel, tidak menjalankan DML/DDL, dan tidak
mengubah permission. Identitas akun, host, dan rahasia koneksi tidak dicatat di
dokumen ini.

## Revisi penerimaan dan hasil verifikasi

Acceptance Criteria Matrix v1.6 merevisi BE-02-01-AC03 saja. Redaksi v1.5
dipertahankan sebagai riwayat dan tidak lagi menjadi baseline penerimaan aktif
untuk AC03 task ini. Kriteria revisi menetapkan effective `SELECT`, `INSERT`,
`UPDATE`, `DELETE`, `CONTROL`, dan `ALTER` bagi akun Development pada lima
tabel; melarang credential tertanam pada source/log; dan menjaga kode aplikasi
agar tidak menjalankan DML/DDL pada tabel operasional. `CONTROL` pada object
secara implisit mencakup `TAKE OWNERSHIP` menurut hierarki permission SQL Server.

Integration test `TestSQLServerDevelopmentOperationalTablePermissions`
dijalankan kembali pada environment Development dan lulus untuk kelima tabel.
Review source tanpa membuka `.env` memeriksa penggunaan credential dan logging
konfigurasi; `DatabaseConfig.LogValue` meredaksi konfigurasi. Source production
tidak memuat operasi DML/DDL terhadap tabel operasional.

## Dampak terhadap BE-02-01

| Acceptance criterion | Status | Dasar |
| --- | --- | --- |
| AC01 â€” koneksi Development berhasil | Pass | `PingContext` ke SQL Server Development berhasil. |
| AC02 â€” kegagalan/timeout ditangani | Pass | Pengujian konteks yang dibatalkan menghasilkan kegagalan terkendali. |
| AC03 â€” permission akun Development | **Pass terhadap matriks v1.6** | Metadata permission efektif pada lima tabel lulus integration test; review source memastikan credential tidak tertanam/terlog dan aplikasi tidak menjalankan DML/DDL. |

AC03 tetap Fail jika dinilai secara historis terhadap redaksi v1.5. Hasil Pass
berlaku terhadap revisi formal v1.6. Required Output task tersedia sesuai
Task Outputs v1.0 APPROVED. Project Owner telah menyatakan independent review
dan penerimaan Pass; sinkronisasi status Roadmap formal menunggu penutupan
parent T-04.03 sesuai workflow.

## Review dan penerimaan Project Owner

Pada 25 Desember 2026, Project Owner menyatakan setuju dengan seluruh poin
review BE-02-01. Independent review dan owner acceptance dinyatakan Pass untuk
hasil yang dicatat pada AC Matrix v1.6 dan Completion Report v1.0. Required
Output BE-02-01 tersedia sesuai Task Outputs v1.0 APPROVED. Sinkronisasi status
Roadmap formal menunggu penyelesaian parent T-04.03 sesuai workflow proyek.
