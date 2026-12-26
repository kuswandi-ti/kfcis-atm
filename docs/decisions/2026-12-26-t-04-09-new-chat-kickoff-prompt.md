# Prompt pembuka chat Codex baru — T-04.09

Salin prompt berikut ke chat Codex baru.

```text
Kita akan membahas task T-04.09 pada proyek KFCIS Mobile App ATM.

Repository:
D:\source\projects\kfcis\kfcis-atm

Folder sumber kanonis:
D:\source\projects\kfcis\_task_references

Mulai dengan pemeriksaan read-only. Ikuti AGENTS.md, WORKFLOW.md, CODING_STANDARDS.md, serta skill proyek yang relevan. Pada tahap awal jangan mengubah file, menulis kode, membuat commit/push/PR, atau mengubah Roadmap. Tunggu persetujuan saya sebelum implementasi atau penulisan dokumen di luar rekaman analisis yang saya minta.

Baseline yang harus diverifikasi langsung:
- Roadmap aktif: REV32, file `02_Project_Baselines\Master_Project_Development_Roadmap_KFCIS_REV32_T-04.08_COMPLETED.xlsx`.
- Handover aktif: `Project_Handover_Summary_KFCIS_v73.0_T-04.08_COMPLETED.md`; tetap verifikasi file terbaru di folder sumber.
- Manifest aktif: `KFCIS_Documentation_Baseline_Manifest_v55.0_T-04.08_COMPLETED.md`; tetap verifikasi file terbaru di folder sumber.
- T-04.08 diterima dan Completed pada Roadmap REV32. Jangan mengubah status T-04.08, T-04.07, atau T-04.06.
- T-04.09 belum dimulai pada REV32. Jangan menganggap implementasi hanya karena kontrak API atau task BE terkait ada.
- T-04.07 adalah dependency Roadmap T-04.09; verifikasi status dan bukti penerimaannya. Jangan menambahkan T-04.08 sebagai dependency tanpa sumber/keputusan kanonis.
- Keputusan T-04.08 mengenai OTP aktivasi tidak otomatis berlaku pada password reset. PRD menyebut reset link dengan lifecycle terpisah.

Snapshot Roadmap REV32 yang wajib diverifikasi:
- ID: T-04.09
- Judul: Password Management
- Deskripsi: Mengimplementasikan ganti dan reset password.
- Status: Not Started; progress 0%
- Priority: Medium
- Dependency: T-04.07
- Required Output: Password Management Module
- Subtask: enam baris T-04.09.01–T-04.09.06; verifikasi judul persis, status, dan seluruh field dari workbook.

Lakukan analisis berikut:
1. Baca AGENTS.md, WORKFLOW.md, CODING_STANDARDS.md dan skill yang tepat. Periksa branch, status Git, remote, perubahan pengguna dan tree aktual secara read-only. Pertahankan semua perubahan pengguna.
2. Verifikasi task, enam subtask, status, dependency, Required Output dan kriteria acceptance dari Roadmap REV32, matriks AC/Task Outputs, bukti penerimaan dependency, dan instruksi task yang benar-benar tersedia. Jangan anggap instruksi BE-06 atau FL-06 sebagai instruksi T-04.09 tanpa crosswalk yang eksplisit.
3. Telusuri dokumen relevan dan kutip bagian tepat, setidaknya PRD v3.1 §8.3, FRD Induk v2.5 §§3.3–3.4, Handover terbaru (terutama §28.3, §64.4–64.5, spesifikasi keamanan dan batas Pending Investigation), Password Reset Flow yang berlaku, T-02.19, T-02.22–T-02.24, OpenAPI saat ini, Backend Development Plan, serta task/instruksi BE-06-01–BE-06-04 dan matriks AC/output. Pastikan path dan versinya ditemukan; jangan mengarang bila tidak ada.
4. Bedakan ganti password untuk anggota yang sudah login dari forgot/reset password melalui email. Lacak API operations, backend task owner, dependency, dan subtask T-04.09 tanpa menganggap pemetaan sebagai fakta jika belum ada sumber.
5. Baca perilaku bisnis confirmed dengan tepat. Sebagai titik awal untuk diverifikasi: ganti password SCR-008 memerlukan password sekarang, password baru, konfirmasi; aturan password barunya berbeda dari aturan reset dan password baru harus berbeda dari sebelumnya; setelah berhasil ada notifikasi email, sesi perangkat lain dicabut, sesi kini dipertahankan. Reset password meminta email dengan respons anti-enumeration, tautan berlaku 30 menit, single-use dan hanya yang terbaru berlaku, batas tiga permintaan yang diterima dalam fixed window satu jam; aturan email gagal, anggota Inactive, kebijakan password, status reset dan invalidasi sesi mengikuti sumber. Jangan mengubah uraian ini jika sumber terbaru berbeda; identifikasi konflik secara tepat.
6. Tandai setiap temuan Confirmed, Proposed, atau Pending Investigation dengan dokumen/bagian. Jangan merekonstruksi AC/FR/decision/test IDs yang tidak tertulis.
7. Sajikan readiness, dependency, rancangan AC per subtask sebagai usulan (bukan keputusan), Required Output berdasarkan sumber, crosswalk T-04.09 ↔ BE/API, komponen dan perubahan aktual di repo, Allowed Paths yang mungkin diperlukan, keputusan bisnis/teknis terbuka, serta bukti dan keterbatasan pengujian.
8. Lakukan hanya analisis dan usulan scope. Jangan implementasi, menulis dokumen kanonis, menandai status, mengubah Roadmap, commit, push, atau membuka PR sampai saya menyetujui scope, keputusan, dan write paths.

Perhatian sumber: PRD v3.1 menyebut T-02.05.03 Password Reset Flow dan menyatakan rincian teknis tertentu tetap Pending Investigation. Pastikan artefak flow versi aktif benar-benar ditemukan. T-04.08 adalah OTP/email activation module; jangan mengganti reset link 30 menit menjadi OTP aktivasi lima menit atau memakai batas resend T-04.08 untuk reset.

Mulai dengan ringkasan sumber T-04.09 yang ditemukan, status dependency T-04.07, dan gap sumber/kriteria acceptance.
```
