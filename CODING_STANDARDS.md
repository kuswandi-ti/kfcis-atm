# KFCIS --- Coding Standards

**Dokumen:** `CODING_STANDARDS.md`\
**Proyek:** Mobile App ATM Koperasi --- KFCIS\
**Versi:** 1.0\
**Status:** Baseline standar kode disetujui; T-02.29 Completed\
**Cakupan:** Go Backend dan Dart/Flutter Mobile App\
**Task:** PHASE 02 --- T-02.29 Project Coding Standards

------------------------------------------------------------------------

## 1. Tujuan dan ruang lingkup

Dokumen ini menetapkan standar penulisan, struktur, penamaan,
dokumentasi, error handling, logging, dan quality control kode untuk
proyek Mobile App ATM Koperasi KFCIS.

Standar ini berlaku untuk:

-   Backend API menggunakan Go.
-   Mobile application menggunakan Flutter/Dart.
-   Pengujian, konfigurasi, dokumentasi kode, serta pipeline pemeriksaan
    otomatis yang terkait.

Dokumen ini merupakan konsolidasi keputusan T-02.29.01 sampai
T-02.29.06. Dokumen ini tidak menggantikan spesifikasi arsitektur,
business rules, API contract, UI/UX behavior, atau security
specification yang telah disetujui.

### 1.1 Prinsip utama

1.  Ikuti arsitektur Go pada T-02.17 dan arsitektur Flutter pada
    T-02.18.
2.  Utamakan kode yang jelas, mudah diuji, mudah dipelihara, dan tidak
    berlebihan kompleksitasnya.
3.  Jangan membuat business rules baru melalui implementasi atau
    komentar kode.
4.  Pisahkan tanggung jawab antar-layer dan antar-feature.
5.  Jangan mencatat atau mengekspos data sensitif.
6.  Perubahan kode yang berdampak pada dokumentasi harus disertai
    pembaruan dokumentasi terkait.
7.  Keputusan yang masih Pending Investigation tetap terbuka dan tidak
    boleh diisi dengan asumsi.

### 1.2 Status keputusan

-   **Confirmed:** telah disetujui dan menjadi standar proyek.
-   **Pending Investigation:** perlu verifikasi atau keputusan pada
    task/aktivitas terkait.
-   Standar ini tidak mengubah keputusan yang telah ditetapkan pada
    dokumen proyek lain.

------------------------------------------------------------------------

## 2. Standar umum dan quality control

### 2.1 Prinsip kualitas

-   Terapkan prinsip Effective Go dan Effective Dart.
-   Pilih solusi sederhana yang sesuai kebutuhan; hindari abstraksi,
    interface, layer, atau helper yang tidak memberikan manfaat nyata.
-   Hindari duplikasi logika yang berisiko menimbulkan perbedaan
    perilaku.
-   Tangani error secara eksplisit.
-   Hindari global mutable state.
-   Jangan menyimpan secret, credential, token, atau password di source
    code maupun repository.
-   Jangan mengubah kontrak API, business rules, database schema, atau
    scope tanpa persetujuan dan pembaruan dokumen terkait.

### 2.2 Format, analisis, dan pemeriksaan

**Go** - `gofmt` wajib digunakan untuk memformat source code. -
`goimports` digunakan untuk merapikan import. - Jalankan `go vet`. -
Gunakan `golangci-lint` sebagai pemeriksaan lint. - Gunakan
`govulncheck` untuk pemeriksaan kerentanan dependency. - Pemeriksaan
wajib dijalankan dalam alur review/CI yang disepakati.

**Dart/Flutter** - `dart format` wajib digunakan. - `flutter analyze`
wajib dijalankan. - Gunakan `analysis_options.yaml` dengan aturan lint
resmi Flutter/Dart yang telah disepakati. - Jangan mengabaikan
diagnostic/lint tanpa alasan yang jelas dan terdokumentasi.

Versi pasti tool dan dependency harus diverifikasi kompatibilitasnya
dengan SDK proyek ketika implementasi dan pipeline disiapkan. Dokumen
ini tidak menetapkan versi tool yang belum disetujui.

### 2.3 Testing dan coverage

**Go** - Gunakan package testing standar Go. - Terapkan table-driven
tests bila sesuai. - Target coverage minimal **80%** untuk production
code yang dapat diuji. - Skenario business logic dan financial logic
yang relevan wajib diuji, terlepas dari angka coverage keseluruhan. -
`go test -race` digunakan untuk mendeteksi data race pada pengujian yang
relevan.

**Dart/Flutter** - Gunakan `flutter_test` untuk unit test dan widget
test. - Gunakan `integration_test` untuk alur kritis, terutama
authentication dan alur yang melibatkan API. - Target coverage minimal
**80%** untuk production code yang dapat diuji. - Logic kritis dan
perilaku UI penting wajib memiliki pengujian yang relevan.

Pengecualian coverage, misalnya bootstrap atau generated code, harus
memiliki alasan yang dapat dipertanggungjawabkan. Daftar pengecualian
teknis yang pasti ditentukan saat implementasi testing.

### 2.4 Continuous Integration dan review

Pipeline GitHub Actions direncanakan untuk menjalankan pemeriksaan yang
relevan, antara lain:

-   Formatting check.
-   Static analysis dan lint.
-   Unit/widget/integration tests sesuai cakupan pipeline.
-   Build check.
-   Dependency/vulnerability check.

Branch protection dan Pull Request review digunakan sesuai workflow
repository. Detail versi action, konfigurasi branch protection, dan
urutan job ditentukan ketika CI disiapkan.

------------------------------------------------------------------------

## 3. Go Backend Coding Standards

### 3.1 Versi dan dependency

-   Baseline versi Go yang digunakan pada lingkungan pengembangan saat
    pembahasan standar adalah **Go 1.27.5**.
-   Perubahan/upgrade versi Go harus melalui review kompatibilitas dan
    dampaknya terhadap dependency serta CI.
-   Gunakan Go Modules.
-   Tetapkan versi dependency secara eksplisit dan tinjau perubahan
    dependency melalui review.
-   Jangan menambahkan dependency hanya untuk kebutuhan kecil yang dapat
    diselesaikan secara sederhana dengan standard library.
-   Jalankan pemeriksaan vulnerability dependency menggunakan
    `govulncheck`.

Directive `go`, penggunaan `toolchain`, dan versi pasti dependency/tool
masih perlu diverifikasi ketika konfigurasi repository dan CI
difinalisasi.

### 3.2 Arsitektur dan struktur package

Gunakan Pragmatic Layered Architecture sesuai T-02.17 dengan struktur
baseline:

``` text
backend/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── app/
│   ├── config/
│   ├── database/
│   ├── domain/
│   ├── handler/
│   ├── middleware/
│   ├── repository/
│   └── service/
├── migrations/
├── scripts/
├── configs/
├── docs/
└── tests/
```

Tanggung jawab layer:

  ---------------------------------------------------------------------
  Package/layer                      Tanggung jawab
  ---------------------------------- ----------------------------------
  `cmd/api`                          Entry point executable API.

  `internal/app`                     Composition root dan wiring
                                     dependency/router.

  `internal/config`                  Membaca dan memvalidasi
                                     konfigurasi.

  `internal/database`                Koneksi database bersama, termasuk
                                     pengelolaan `*sql.DB`.

  `internal/domain`                  Domain model, entity, shared
                                     domain types, dan business/domain
                                     errors.

  `internal/handler`                 Parsing HTTP, validasi teknis
                                     request, pemanggilan service, dan
                                     pemetaan response HTTP.

  `internal/middleware`              Concern lintas request seperti
                                     request ID, recovery, dan access
                                     logging.

  `internal/repository`              Query SQL Server, pemetaan data,
                                     dan operasi database yang
                                     context-aware.

  `internal/service`                 Business logic dan orkestrasi
                                     proses.
  ---------------------------------------------------------------------

Ketentuan dependency: - Alur request mengikuti Middleware → Handler →
Service → Repository → SQL Server. - Handler tidak berisi query SQL atau
business logic. - Service tidak bergantung pada detail HTTP maupun
SQL. - Repository tidak menangani business logic atau HTTP. - Interface
ditempatkan dekat package yang mengonsumsi interface tersebut. - Gunakan
dependency injection secara pragmatis; tidak perlu membuat interface
untuk setiap struct. - Package `internal/` menjaga package internal agar
tidak menjadi API import publik untuk consumer eksternal.

### 3.3 Penulisan kode dan context

-   Ikuti idiom Go dan gunakan nama package yang singkat, lowercase, dan
    bermakna.
-   Gunakan `context.Context` sebagai parameter pertama pada fungsi yang
    memerlukan cancellation/deadline atau melakukan operasi yang
    bergantung pada request.
-   Jangan menyimpan request context melewati lifecycle request.
-   Teruskan context ke operasi database dan proses I/O yang
    mendukungnya.
-   Jangan mengabaikan error tanpa alasan yang jelas.
-   Jangan menggunakan `panic` untuk alur error normal.
-   Gunakan constant untuk nilai tetap yang memiliki makna dan dipakai
    berulang.
-   Hindari global mutable state.
-   Perhatikan lifecycle goroutine, cancellation, dan race safety.
-   Sediakan graceful shutdown untuk proses server.

### 3.4 Database dan SQL Server

-   Gunakan `database/sql` dengan driver SQL Server yang telah
    ditetapkan proyek.
-   Gunakan shared `*sql.DB`; lakukan pemeriksaan koneksi saat startup
    dengan `PingContext`.
-   Gunakan parameterized query; jangan membangun SQL dengan
    menggabungkan input pengguna.
-   Gunakan operasi database yang context-aware.
-   Tutup `rows` dan periksa `rows.Err()`.
-   Tangani NULL database secara eksplisit; jangan menyamakan NULL
    dengan zero value tanpa aturan mapping yang jelas.
-   Batasi query dan hindari retry tanpa batas.
-   Gunakan akun database dengan prinsip least privilege.
-   Secret dan connection credential hanya melalui konfigurasi
    aman/environment, bukan source code atau Git.

**Lima tabel operasional wajib read-only:**

-   `dbo.dbAnggota`
-   `dbo.dbKoperasi`
-   `dbo.dbPinjaman`
-   `dbo.dbCicilan`
-   `dbo.cbJenisTransaksi`

Tidak boleh ada operasi `INSERT`, `UPDATE`, atau `DELETE` terhadap lima
tabel tersebut. Keberadaan folder migrations tidak memberikan izin untuk
mengubah tabel operasional tersebut. Operasi pada tabel internal
account/authentication mengikuti spesifikasi dan permission yang telah
disetujui secara terpisah.

### 3.5 Financial data dan tanggal/waktu

-   Jangan menggunakan `float32` atau `float64` untuk aritmetika
    keuangan.
-   Pertahankan presisi nilai keuangan; backend tidak melakukan
    pembulatan tampilan.
-   Pilihan library decimal dan detail representasi internal masih
    memerlukan verifikasi/keputusan teknis.
-   Representasi nominal dalam API harus mengikuti kontrak T-02.23;
    coding standards tidak boleh mengubah format JSON yang telah
    disepakati.
-   Validasi perhitungan keuangan dengan hasil MS Access sesuai prosedur
    pengujian proyek.
-   Gunakan timezone aplikasi **Asia/Jakarta (WIB, UTC+7)** sesuai
    baseline proyek.
-   Nilai SQL Server `datetime`/`datetime2` tanpa timezone ditafsirkan
    sebagai WIB sesuai keputusan proyek.
-   Semantik mapping `datetimeoffset`, konversi, dan serialisasi harus
    mengikuti spesifikasi tanggal/waktu terkait dan diverifikasi saat
    implementasi.
-   Jangan mengasumsikan nilai tanggal/waktu tanpa timezone sebagai UTC.

### 3.6 HTTP dan konfigurasi

-   HTTP handler bertanggung jawab pada parsing request, validasi
    teknis, pemanggilan service, dan mapping response.
-   DTO transport/HTTP dipisahkan dari domain model.
-   Format JSON, HTTP status, error code, request/response fields, dan
    API behavior wajib mengikuti spesifikasi T-02.22, T-02.23, T-02.24,
    dan T-02.25.
-   Jangan mendefinisikan ulang API contract dalam source code atau
    dokumen coding standards.
-   Konfigurasi dibaca dan divalidasi melalui `internal/config`.
-   Nama environment variable menggunakan `UPPER_SNAKE_CASE`.
-   Jangan menyimpan secret di file konfigurasi yang dilacak Git.
-   Nilai timeout, connection pool, dan parameter operasional lain harus
    configurable; angka pastinya belum ditetapkan di dokumen ini.

------------------------------------------------------------------------

## 4. Dart/Flutter Coding Standards

### 4.1 SDK dan dependency

-   Gunakan versi Flutter/Dart yang telah ditetapkan pada environment
    proyek.
-   Upgrade SDK atau dependency harus melalui review kompatibilitas dan
    dampak.
-   Tetapkan versi dependency secara terkontrol.
-   Jangan mengedit source code hasil code generation secara manual.
-   Detail versi package harus diverifikasi ketika dependency proyek
    difinalisasi.

### 4.2 Null safety dan gaya kode

-   Gunakan sound null safety.
-   Hindari `dynamic` kecuali benar-benar diperlukan dan alasannya
    jelas.
-   Hindari null assertion operator (`!`) tanpa justifikasi.
-   Utamakan `final` dan `const` bila sesuai.
-   Ikuti Effective Dart.
-   Hindari kompleksitas dan abstraksi yang tidak diperlukan.
-   Gunakan `StatelessWidget` sebagai pilihan awal; gunakan
    `StatefulWidget` jika widget memang memiliki local UI state.

### 4.3 Arsitektur dan struktur feature

Gunakan feature-first pragmatic layered architecture sesuai T-02.18:

``` text
mobile/
├── android/
├── lib/
│   ├── app/
│   ├── core/
│   ├── shared/
│   └── features/
│       └── <feature>/
│           ├── presentation/
│           ├── application/
│           ├── domain/
│           └── data/
├── test/
├── assets/
└── integration_test/
```

Tanggung jawab: - `app/`: bootstrap, composition, dan routing utama. -
`core/`: infrastruktur lintas feature. - `shared/`: komponen yang
benar-benar digunakan lintas feature. -
`features/<feature>/presentation/`: UI dan widget khusus feature. -
`features/<feature>/application/`: state/application orchestration yang
relevan. - `features/<feature>/domain/`: domain entity dan repository
contract. - `features/<feature>/data/`: DTO, data source, API service,
repository implementation, dan mapping.

Ketentuan: - Widget khusus feature ditempatkan pada feature terkait. -
Widget lintas feature ditempatkan di `shared/` hanya jika benar-benar
reusable. - Hindari folder/layer global yang tidak memiliki tanggung
jawab jelas. - Tidak ada batas jumlah baris file yang kaku; pisahkan
file saat memiliki banyak tanggung jawab atau sulit diuji/dipelihara. -
Barrel/index files tidak digunakan secara default; gunakan hanya jika
benar-benar membantu tanpa menyamarkan dependency. - Pertahankan root
monorepo `backend/`, `mobile/`, `docs/`, dan `testing/`.

### 4.4 State management, routing, dan API access

-   Gunakan Riverpod sebagai mekanisme utama state management dan
    dependency injection.
-   `setState` hanya untuk local UI state yang sederhana.
-   Kelompokkan provider/notifier berdasarkan feature dan tanggung
    jawabnya.
-   Gunakan `go_router` dengan definisi route terpusat; jangan
    menambahkan mekanisme routing kedua.
-   Gunakan Dio melalui centralized API Client.
-   API Service dan Remote Data Source dikelompokkan per feature.
-   Gunakan Repository Pattern: contract/abstract repository pada
    Domain, implementasi pada Data.
-   Flutter berkomunikasi dengan Go Backend API melalui HTTPS/REST +
    JSON; Flutter tidak mengakses SQL Server secara langsung.

### 4.5 DTO, entity, dan code generation

-   Pisahkan DTO dari Domain Entity.
-   DTO berada di Data Layer; entity berada di Domain Layer.
-   Mapping DTO ↔ Domain Entity dilakukan pada Data Layer.
-   Gunakan `json_serializable` dan code generation sesuai arsitektur.
-   File generated ditempatkan dekat source terkait dan tidak diedit
    manual.
-   Jangan mengarang field model sebelum kontrak API menetapkannya.
-   Serialization dan field JSON harus mengikuti kontrak T-02.23.

### 4.6 Asynchronous programming dan lifecycle

-   Gunakan `async`/`await` untuk alur asynchronous yang jelas.
-   Tangani error pada Future, provider, dan proses asynchronous.
-   Hindari Future yang tidak di-await tanpa alasan yang jelas.
-   Cegah state update setelah widget/provider lifecycle berakhir.
-   Jangan menggunakan global mutable state atau singleton manual yang
    tidak diperlukan.
-   Secure storage dan session handling mengikuti T-02.18 dan T-02.19;
    jangan membuat mekanisme penyimpanan alternatif tanpa persetujuan.

### 4.7 Assets dan testing

Struktur assets baseline:

``` text
assets/
├── images/
├── icons/
└── fonts/
```

Pengelompokan lebih lanjut dapat mengikuti fungsi/kebutuhan.

Testing: - Unit dan widget tests berada di `test/` dengan struktur yang
mencerminkan `lib/`. - Integration tests berada di
`integration_test/`. - Gunakan `flutter_test` dan `integration_test`
sesuai jenis pengujian. - Coverage minimal 80% untuk production code
yang dapat diuji. - Alur kritis authentication dan API wajib diuji
secara integration test sesuai cakupan test.

------------------------------------------------------------------------

## 5. Naming Convention

### 5.1 Go

-   Folder dan package: lowercase.
-   Nama file: lowercase; gunakan `snake_case` bila nama file terdiri
    dari beberapa kata.
-   Nama package: satu kata lowercase bila memungkinkan.
-   Exported identifier: ikuti konvensi Go dan gunakan nama yang
    bermakna.
-   Interface: berdasarkan perilaku/tanggung jawab, misalnya `Reader`
    atau `Repository`; jangan gunakan prefix `I`.
-   Constant: ikuti idiom penamaan Go; jangan memaksakan satu gaya
    kapitalisasi yang bertentangan dengan idiom Go.

### 5.2 Dart/Flutter

-   Nama file: `snake_case.dart`.
-   Class, enum, typedef, dan widget: `PascalCase`.
-   Variable, parameter, function, dan method: `camelCase`.
-   Constant: `lowerCamelCase`.
-   Provider Riverpod: nama variable `camelCase`, mencerminkan
    feature/tanggung jawab.
-   Widget: `PascalCase` dan nama mencerminkan tanggung jawab.
-   Model/DTO: gunakan suffix yang menjelaskan peran, misalnya
    `MemberEntity` dan `MemberResponseDto`.

### 5.3 API, route, test, dan konfigurasi

-   Field JSON/API mengikuti kontrak T-02.23; Dart property menggunakan
    `camelCase` dan mapping serialization mengikuti kontrak.
-   Route identifier/path harus konsisten dan mengikuti spesifikasi
    routing/API yang disetujui.
-   Go test file menggunakan suffix `_test.go`.
-   Dart test file menggunakan suffix `_test.dart`.
-   Nama test menjelaskan kondisi dan hasil yang diharapkan.
-   Environment variable menggunakan `UPPER_SNAKE_CASE`.
-   Internal config key mengikuti konvensi bahasa yang digunakan.

------------------------------------------------------------------------

## 6. Komentar dan Dokumentasi Kode

### 6.1 Prinsip umum

-   Komentar menjelaskan alasan, konteks, constraint, atau perilaku yang
    tidak jelas dari kode.
-   Hindari komentar yang hanya mengulang apa yang sudah dilakukan kode.
-   Perbarui komentar ketika implementasi berubah; komentar yang
    menyesatkan lebih buruk daripada tidak ada komentar.
-   Gunakan bahasa Inggris untuk identifier dan komentar teknis di
    source code.
-   Dokumentasi proyek dan penjelasan business rules menggunakan bahasa
    Indonesia, dengan istilah teknis yang konsisten.

### 6.2 Go documentation

-   Package yang memiliki fungsi/tanggung jawab penting diberi package
    documentation, pada `doc.go` atau file utama package.
-   Dokumentasikan exported function, type, constant, dan variable.
-   Komentar dokumentasi identifier yang diekspor diawali dengan nama
    identifier sesuai konvensi Go Doc.
-   Dokumentasikan fungsi/method publik dan fungsi internal yang
    logikanya tidak langsung jelas.
-   Jelaskan parameter, hasil, efek samping, constraint, atau kondisi
    khusus bila diperlukan.
-   Komentar business logic digunakan untuk menjelaskan aturan penting,
    bukan mengulang ekspresi kode.
-   Query SQL kompleks diberi penjelasan tentang tujuan, agregasi,
    filter tanggal, dan asumsi data yang penting.

### 6.3 Dart documentation

-   Gunakan `///` untuk documentation comments pada API/class/member
    yang perlu didokumentasikan.
-   Gunakan `//` untuk komentar implementasi biasa.
-   Dokumentasikan widget reusable, parameter penting, dan kondisi
    penggunaan yang tidak jelas.
-   Dokumentasikan provider/notifier yang memiliki lifecycle,
    dependency, atau perilaku khusus.
-   Dokumentasikan DTO/entity mapping yang memiliki transformasi atau
    aturan nontrivial.
-   Komentar UI dan business logic harus menjelaskan alasan/perilaku
    khusus; jangan sekadar mendeskripsikan widget.

### 6.4 TODO, FIXME, dan NOTE

Gunakan penanda secara konsisten: - `TODO:` untuk pekerjaan yang belum
dilakukan. - `FIXME:` untuk masalah/bug yang perlu diperbaiki. - `NOTE:`
untuk catatan atau constraint penting.

Sertakan konteks yang cukup agar tindak lanjut dapat dipahami. Cantumkan
Task ID atau referensi tiket bila tersedia. Penanda tersebut bukan
pengganti pencatatan pekerjaan pada backlog/task tracker.

### 6.5 Dokumentasi proyek

-   Dokumentasi endpoint, request, response, dan error API mengikuti
    OpenAPI T-02.25 serta spesifikasi T-02.22--T-02.24.
-   Dokumentasi konfigurasi menjelaskan nama, fungsi, status
    wajib/opsional, dan contoh nilai nonrahasia.
-   Sediakan README pada `backend/` dan `mobile/` untuk setup,
    menjalankan aplikasi/komponen, testing, serta kebutuhan development
    masing-masing.
-   Dokumentasikan test yang membutuhkan konfigurasi khusus, data
    sintetis, atau environment tertentu.
-   Perubahan kode yang memengaruhi perilaku, arsitektur, business
    rules, konfigurasi, atau prosedur development harus memperbarui
    dokumen terkait dalam perubahan/PR yang sama.
-   Dokumentasi harus tetap sinkron dengan perilaku kode.

------------------------------------------------------------------------

## 7. Error Handling

### 7.1 Go Backend

1.  **Error wrapping:** gunakan `%w` dan `fmt.Errorf` untuk
    mempertahankan error asli dan konteks.
2.  **Klasifikasi error:** bedakan business/domain error, validation
    error, authentication/authorization error, dan technical error.
    Gunakan typed error atau sentinel error; jangan mengandalkan
    pencocokan teks.
3.  **Error mapping:** gunakan centralized error handler pada HTTP
    boundary untuk memetakan error internal menjadi response sesuai
    kontrak T-02.23 dan T-02.24.
4.  **Repository error:** periksa error setiap operasi SQL Server.
    Gunakan `errors.Is`/`errors.As` bila sesuai. Jangan meneruskan
    detail SQL atau parameter sensitif kepada client.
5.  **Panic recovery:** gunakan recovery middleware pada HTTP boundary.
    Catat kejadian secara aman dan kembalikan response internal error
    yang aman.
6.  **Error propagation:** handler tidak mengambil alih business logic;
    service mengembalikan error bermakna; repository mengembalikan error
    teknis yang dapat ditelusuri.

### 7.2 Dart/Flutter

1.  **Klasifikasi API error:** bedakan error koneksi, timeout, HTTP,
    authentication/authorization, validation, dan parsing.
2.  **Error propagation:** Repository menerjemahkan error teknis Data
    Layer menjadi error aplikasi/domain terstruktur; UI tidak menerima
    raw exception sebagai kontrak tampilan.
3.  **UI error mapping:** pesan kepada anggota mengikuti T-02.28 UI
    Behavior dan pesan aman dari kontrak API. Jangan menampilkan raw
    exception atau detail internal.
4.  **Retry handling:** retry hanya untuk kondisi yang aman dan
    retryable; jangan retry semua request secara otomatis. Ikuti kontrak
    API dan security/rate-limit policy.
5.  **Async error handling:** semua Future/provider/asynchronous
    operation memiliki jalur error yang jelas. Hindari unhandled
    exception dan state update setelah lifecycle berakhir.

### 7.3 Prinsip lintas platform

-   Jangan membocorkan stack trace, query SQL, internal implementation
    detail, credential, atau secret ke response/UI.
-   Jangan mengubah HTTP status, error code, error envelope, atau pesan
    kontraktual yang sudah ditetapkan.
-   Detail error code dan HTTP status per endpoint mengikuti
    T-02.23/T-02.24.
-   Detail implementasi centralized error handler tetap mengikuti task
    implementasi T-04.11.

------------------------------------------------------------------------

## 8. Logging

### 8.1 Go Backend

-   Gunakan `log/slog` dengan structured JSON logging.
-   Level log: `DEBUG`, `INFO`, `WARN`, dan `ERROR`.
-   Development boleh menggunakan `DEBUG`; Production menggunakan `INFO`
    sebagai level minimum secara default.
-   Gunakan `LOG_LEVEL` untuk konfigurasi level sesuai environment.
-   Output log menggunakan stdout/stderr sesuai baseline arsitektur.
-   Catat error satu kali pada boundary yang tepat; hindari duplikasi di
    setiap layer.
-   Sertakan context aman yang relevan, seperti timestamp, level,
    message, komponen, dan request ID.
-   Request ID harus dapat ditelusuri dari middleware ke log terkait;
    gunakan header `X-Request-ID` sesuai baseline.
-   Pisahkan Operational Log dari Authentication Audit Log.

### 8.2 Keamanan logging backend

Informasi berikut tidak boleh dicatat: - Password. - OTP. - Access
token, refresh token, dan session token. - Authentication credential. -
Database password. - Connection string yang mengandung credential.

Ketentuan tambahan: - Request body tidak boleh dicatat otomatis tanpa
filtering. - Data pribadi anggota diminimalkan atau dimasking bila
diperlukan. - DB error boleh dicatat dengan konteks teknis yang aman,
tetapi tidak dengan credential atau nilai parameter sensitif. - Stack
trace dan detail internal tidak pernah dikirim melalui API response.

### 8.3 Dart/Flutter

-   Gunakan mekanisme logging terpusat melalui `core/`.
-   Jangan menggunakan `print()` sebagai mekanisme logging aplikasi.
-   Development boleh memiliki detail diagnostik; Production membatasi
    detail dan tidak membocorkan informasi internal.
-   Jangan mencatat password, OTP, token, credential, atau data pribadi
    anggota secara utuh.
-   Jangan mencatat seluruh request/response body secara otomatis.
-   Jika pencatatan request/response diperlukan, gunakan allowlist field
    yang aman.
-   Sediakan jalur terpusat untuk pencatatan exception/crash dengan
    informasi diagnostik yang aman.
-   Integrasi layanan crash reporting eksternal belum ditetapkan dan
    tidak boleh diasumsikan.

### 8.4 Operational Log dan Authentication Audit Log

-   **Operational Log** mencatat kejadian teknis/operasional seperti
    request, error, dan kondisi proses.
-   **Authentication Audit Log** mencatat kejadian keamanan akun.
-   Keduanya memiliki tujuan berbeda dan tidak boleh dicampur sebagai
    satu kategori log.
-   Detail event dan field Authentication Audit Log mengikuti T-02.19.
-   Coding standards ini tidak mendefinisikan ulang event audit.

------------------------------------------------------------------------

## 9. Pending Investigation dan batas keputusan

Hal berikut belum ditetapkan secara final dan tidak boleh diisi dengan
asumsi:

  ------------------------------------------------------------------------
  ID/Area               Hal yang belum        Tindak lanjut
                        ditetapkan            
  --------------------- --------------------- ----------------------------
  PI-01                 Library decimal,      Verifikasi pada implementasi
                        detail representasi   financial logic dan database
                        internal, dan         mapping.
                        perilaku presisi      
                        teknis                

  PI-02                 Detail                Verifikasi terhadap tipe SQL
                        mapping/serialisasi   Server dan API date/time
                        `datetimeoffset` dan  contract.
                        semantik konversi     
                        teknis                

  PI-03                 Daftar pasti          Ditetapkan saat test suite
                        package/komponen yang dan CI disusun; pengecualian
                        dikecualikan dari     harus beralasan.
                        coverage              

  PI-04                 Versi pasti           Verifikasi kompatibilitas
                        `golangci-lint`,      dengan SDK dan pipeline.
                        `govulncheck`,        
                        `goimports`, dan tool 
                        CI                    

  PI-05                 Nilai numerik timeout Ditentukan melalui
                        dan connection pool   desain/implementasi
                                              operasional terkait; harus
                                              configurable.

  PI-06                 Directive `go`,       Ditetapkan saat konfigurasi
                        kebutuhan             module dan dependency
                        `toolchain`, dan      direview.
                        versi pasti           
                        dependency            

  PI-LOG-01             Retensi dan rotasi    Desain
                        log                   operasional/infrastruktur.

  PI-LOG-02             Pengumpulan dan       Desain
                        penyimpanan log       operasional/infrastruktur.

  PI-LOG-03             Detail event dan      Mengikuti T-02.19.
                        field Authentication  
                        Audit Log             

  PI-LOG-04             Mapping error code    Mengikuti T-02.22/T-02.23.
                        dan HTTP status per   
                        endpoint              

  PI-LOG-05             Detail implementasi   Mengikuti T-04.11.
                        logging dan           
                        centralized error     
                        handler               

  Flutter logging       Pilihan package       Verifikasi saat
                        logging spesifik dan  implementasi; tidak
                        layanan crash         ditentukan di sini.
                        reporting eksternal   
  ------------------------------------------------------------------------

### 9.1 Batas scope

Dokumen ini tidak: - Menetapkan business rules baru. - Mengubah product
scope atau UI/UX. - Mengubah struktur database atau kontrak API. -
Memberi izin menulis ke lima tabel operasional yang read-only. -
Menetapkan vendor logging/crash reporting. - Menetapkan angka timeout,
pool, retensi, atau rotasi log yang belum disetujui. - Menyatakan bahwa
source code, package, CI, middleware, atau logging telah
diimplementasikan.

------------------------------------------------------------------------

## 10. Referensi proyek

Standar ini harus dibaca bersama baseline berikut:

-   **T-02.17 --- Backend Architecture:** struktur package, layer,
    dependency direction, database access, error handling, dan logging.
-   **T-02.18 --- Flutter Architecture:** feature-first structure,
    Riverpod, go_router, Dio/API Client, Repository Pattern, DTO/entity
    separation, dan secure storage.
-   **T-02.19 --- Authentication & Security Design:** authentication,
    session, serta Authentication Audit Log.
-   **T-02.22 --- API Endpoint Mapping:** daftar operasi/endpoint API.
-   **T-02.23 --- API Request & Response Specification:**
    request/response, format data, HTTP status, error code, dan retry
    contract.
-   **T-02.24 --- API Security & Validation Specification:**
    authentication/authorization, validation, rate limiting, dan secure
    error response.
-   **T-02.25 --- OpenAPI Documentation:** kontrak OpenAPI.
-   **T-02.28 --- UI Behavior Specification:** perilaku UI, loading,
    empty/error state, dan session expired.
-   **T-04.11 --- Implementasi Error Handling dan Logging:**
    implementasi teknis terpusat yang mengikuti spesifikasi terkait.

Jika terdapat perbedaan, spesifikasi khusus pada task terkait menjadi
acuan untuk domainnya. Coding standards tidak boleh digunakan untuk
mengubah keputusan atau kontrak yang telah disetujui.

------------------------------------------------------------------------

## 11. Riwayat dokumen

  ----------------------------------------------------------------------
  Versi                  Status                 Keterangan
  ---------------------- ---------------------- ------------------------
  1.0                    Draft konsolidasi      Menggabungkan keputusan
                         untuk verifikasi       T-02.29.01--T-02.29.06
                                                ke dalam satu standar Go
                                                dan Dart/Flutter.

  ----------------------------------------------------------------------
