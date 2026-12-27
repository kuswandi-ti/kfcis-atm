# KFCIS — Mobile App ATM Koperasi

Repository pengembangan **Mobile App ATM Koperasi — Project KFCIS**.

## 1. Tentang Proyek

Mobile App ATM Koperasi merupakan aplikasi mobile bagi anggota koperasi untuk menggantikan fungsi terminal ATM informasi anggota yang sebelumnya dijalankan pada Computer 2.

Aplikasi memungkinkan anggota mengakses informasi koperasi melalui smartphone, termasuk informasi simpanan, mutasi simpanan, pinjaman, cicilan, dan pengelolaan akun.

Aplikasi merupakan kanal informasi anggota, bukan kanal transaksi finansial operasional. Data operasional koperasi yang ditampilkan bersifat **read-only**.

## 2. Teknologi Utama

| Komponen              | Teknologi            |
| --------------------- | -------------------- |
| Mobile Application    | Flutter              |
| Target platform awal  | Android              |
| Backend API           | Go                   |
| API Communication     | REST API             |
| Database              | Microsoft SQL Server |
| External Connectivity | Cloudflare Tunnel    |

Aplikasi mobile mengakses database melalui backend API dan tidak terhubung langsung ke Microsoft SQL Server.

## 3. Struktur Repository

Repository menggunakan pendekatan monorepo.

```text
kfcis-atm/
├── docs/           # Dokumentasi proyek
├── backend/        # Go backend API
├── mobile/         # Flutter mobile application
├── testing/        # Artefak pengujian lintas komponen
├── README.md
├── AGENTS.md
├── WORKFLOW.md
└── CODING_STANDARDS.md
```

Struktur direktori dan pembagian tanggung jawab mengikuti spesifikasi workspace proyek.

Konfigurasi startup dan pengujian Go API dijelaskan di [README backend](backend/README.md).

Fondasi Android Development/debug, konfigurasi flavor dan pengujian Flutter
dijelaskan di [README mobile](mobile/README.md). Penerimaan T-04.12 terbatas pada
fondasi aplikasi; design system dan fitur anggota mengikuti task berikutnya.

## 4. Branch Strategy

Repository menggunakan strategi GitFlow dengan branch utama:

| Branch      | Fungsi                             |
| ----------- | ---------------------------------- |
| `main`      | Production                         |
| `develop`   | Integrasi pengembangan             |
| `feature/*` | Pengembangan fitur                 |
| `release/*` | Persiapan release                  |
| `hotfix/*`  | Perbaikan mendesak pada production |

Alur integrasi utama:

```text
feature/* → develop → release/* → main
```

Perubahan release diintegrasikan kembali ke `develop`. Hotfix yang berasal dari `main` juga harus diintegrasikan kembali ke `develop`.

## 5. Dokumentasi dan Instruksi Pengembangan

Dokumentasi dan instruksi proyek mengikuti sumber yang telah disetujui:

- `AGENTS.md` — instruksi dan batasan untuk Codex.
- `WORKFLOW.md` — workflow Codex dan developer.
- `CODING_STANDARDS.md` — standar penulisan kode.
- `.agents/skills/` — prosedur teknis khusus untuk pekerjaan berulang.
- `docs/` — dokumentasi proyek dan spesifikasi teknis.

Dokumen spesifikasi pada masing-masing domain tetap menjadi acuan untuk implementasi.

## 6. Prinsip Pengembangan

- Ikuti scope, requirements, dan business rules yang telah disetujui.
- Jangan mengarang atau mengubah keputusan proyek tanpa persetujuan.
- Pertahankan akses read-only terhadap lima tabel operasional yang telah ditetapkan.
- Validasi perhitungan keuangan terhadap hasil Microsoft Access sesuai ketentuan proyek.
- Jangan menyimpan secret, credential, atau data pribadi anggota di repository.
- Lakukan review dan pengujian sebelum perubahan diterima.
- Commit dan push dilakukan setelah memperoleh persetujuan yang diperlukan.

## 7. Catatan

README ini merupakan dokumentasi pengantar repository. README tidak menggantikan Project Scope Document, PRD, FRD, spesifikasi teknis, `AGENTS.md`, `WORKFLOW.md`, atau `CODING_STANDARDS.md`.

Petunjuk setup, konfigurasi, menjalankan aplikasi dan testing tersedia pada README
backend dan mobile. Keputusan serta batas bukti penerimaan mengikuti dokumen task.
