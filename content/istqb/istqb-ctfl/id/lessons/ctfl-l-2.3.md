---
id: ctfl-l-2.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.3]
lang: id
title: "Pengujian pemeliharaan: pemicu, cakupan, dan analisis dampak"
summary: "Ringkas kapan dan mengapa pengujian pemeliharaan dijalankan pada sistem produksi, bedakan pemicu modifikasi, migrasi, dan penghentian, serta terapkan analisis dampak untuk menentukan cakupan regresi dengan aman."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Testing Throughout the Software Development Lifecycle, "Waterfall, Agile, DevOps"]
  - url: https://dora.dev/capabilities/version-control/
    title: "Version Control (DORA)"
    checked: '2026-12-30'
    expect: [version control, configuration, traceability]
  - url: https://dora.dev/capabilities/deployment-automation/
    title: "Deployment Automation (DORA)"
    checked: '2026-12-30'
    expect: [deployment automation, automated]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Migrasi basis data lama dan penghentian di MetroTransit
MetroTransit menjalankan sistem kartu tarif 24/7 di 180 stasiun. Dalam enam bulan ke depan, tim menghadapi tiga kejadian operasional yang sangat berbeda: memasang patch darurat untuk sertifikat TLS yang kedaluwarsa, memigrasikan basis data penumpang utama dari klaster lokal yang menua ke basis data cloud terkelola, dan menghentikan portal laporan kios berusia sepuluh tahun yang catatan historisnya harus tetap dapat dibaca selama tujuh tahun demi aturan audit publik. Tidak satu pun merupakan pembangunan produk baru, tetapi melewatkan pengujian pemeliharaan terarah berisiko menghentikan gerbang perjalanan pagi.
:::

## Cakupan pengujian pemeliharaan dan perbedaannya

Setelah perangkat lunak masuk produksi, pekerjaan rekayasa beralih dari pengembangan awal ke **pemeliharaan** sistem aktif: memperbaiki cacat (korektif), menyesuaikan diri dengan lingkungan atau peraturan baru (adaptif), meningkatkan kinerja atau kemudahan pemeliharaan (perfective), atau menonaktifkan layanan akhir masa pakai dengan aman. **Pengujian pemeliharaan** mengevaluasi dua hal:

1. **Perubahannya sendiri**, untuk memeriksa apakah patch, upgrade, skrip migrasi, atau prosedur penonaktifan bekerja dengan benar.
2. **Bagian sistem yang tidak berubah** tetapi mungkin terkena efek samping yang tidak diinginkan melalui pengujian regresi.

Berbeda dari build greenfield, pengujian pemeliharaan sering menghadapi dokumentasi lama yang tidak lengkap atau usang, lingkungan yang sulit menyamai volume data produksi, batasan uptime yang ketat, serta pelanggan yang masih mengandalkan perilaku yang ada. Karena itu, penentuan **seberapa banyak** pengujian perlu menyeimbangkan **risiko perubahan**, **ukuran sistem yang ada**, dan **ukuran perubahan**.

## Tiga pemicu pengujian pemeliharaan

CTFL v4.0.1 mengelompokkan semua kejadian yang memulai pengujian pemeliharaan ke dalam **tiga pemicu berbeda**: **modifikasi**, **migrasi**, dan **penghentian**.

### 1. Modifikasi

Modifikasi mencakup **peningkatan terencana** (pembaruan fitur berbasis rilis), **perubahan korektif** (perbaikan bug terencana), **perubahan darurat** (hotfix mendesak untuk gangguan kritis atau kerentanan keamanan aktif), dan **perubahan lingkungan operasional** seperti patch keamanan OS, upgrade pustaka, atau rotasi sertifikat TLS.

Cakupan menyesuaikan urgensi. Peningkatan fitur triwulanan terencana dapat menjalani siklus analisis, desain, dan regresi lengkap. Sebaliknya, hotfix pembayaran darurat pukul 2 pagi berfokus pada reproduksi dan konfirmasi perbaikan serta pemeriksaan smoke dan regresi berisiko tinggi saat itu juga. Validasi yang lebih luas dilakukan setelahnya jika waktu terbatas.

### 2. Migrasi

Migrasi memindahkan sistem, basis data, atau kumpulan data **dari satu platform, lingkungan, atau versi operasional ke yang lain**. Contohnya memindahkan basis data penumpang MetroTransit dari Oracle lokal ke PostgreSQL cloud, memindahkan klien desktop ke Linux, atau meng-upgrade armada gerbang stasiun ke versi runtime baru.

Pengujian migrasi memeriksa **kedua lingkungan serta penghubung di antaranya**:
- **Pengujian operasional lingkungan baru**, meliputi konfigurasi, konektivitas, latensi, kontrol akses, dan failover.
- **Pengujian perangkat lunak yang dimigrasikan** pada platform baru, termasuk regresi fungsional dan nonfungsional.
- **Pengujian konversi dan integritas data**, seperti jumlah baris, checksum, encoding karakter, offset zona waktu, aturan pembulatan, integritas foreign key, dan latihan rollback saat data dipindahkan dari penyimpanan lama.

### 3. Penghentian

Ketika aplikasi atau komponen mencapai **akhir masa pakai**, penonaktifan memerlukan pengujian cermat, bukan sekadar mematikan server. Pengujian penghentian memverifikasi:
- **Migrasi atau pengarsipan data**: Catatan historis seperti log audit MetroTransit tujuh tahun dipindahkan dengan benar ke penyimpanan arsip, lalu dapat ditemukan dan dibaca jika regulator atau auditor memintanya.
- **Prosedur pemulihan dan pengambilan**: Tim benar-benar menguji pengambilan catatan arsip, bukan berasumsi bahwa cadangan berfungsi.
- **Keamanan hidup berdampingan dan cutover**: Selama masa transisi ketika sistem lama dan baru berjalan bersamaan, pengujian memastikan tidak ada job latar belakang, webhook, atau feed penagihan yatim yang terus menulis ke layanan yang dihentikan atau meninggalkan integrasi yang rusak.

| Pemicu pemeliharaan | Contoh MetroTransit | Fokus pengujian utama | Risiko tersembunyi jika dilewatkan |
|---|---|---|---|
| **Modifikasi** | Sertifikat TLS/patch keamanan darurat atau pembaruan zona tarif terencana | Perilaku yang berubah dan regresi alur terkait | Hotfix merusak percobaan ulang tap kartu atau autentikasi API tanpa gejala |
| **Migrasi** | Memindahkan basis data penumpang dari klaster lokal ke cloud | Operasi platform baru, integritas konversi data, regresi | Tarif desimal terpotong, pergeseran zona waktu, atau rencana kueri lambat |
| **Penghentian** | Mematikan portal laporan kios lama | Pengarsipan data, pengambilan/pemulihan audit, cutover dependensi yang bersih | Arsip kepatuhan tidak terbaca atau job penagihan hilir gagal |

:::exam-lens Mengklasifikasikan pemicu pemeliharaan dengan cepat
Cocokkan pemicu dengan **kata kerja** pada skenario:
- *"Dipatch, di-upgrade, di-hotfix, ditingkatkan, atau OS/pustaka diperbarui"* -> **Modifikasi**.
- *"Dipindahkan dari Platform A ke Platform B atau datanya dikonversi ke sistem baru"* -> **Migrasi**.
- *"Dinonaktifkan, dihentikan, dimatikan, atau aplikasi akhir masa pakainya diarsipkan"* -> **Penghentian**.
:::

## Analisis dampak: menentukan apa yang perlu diuji dengan aman

Karena perubahan pemeliharaan menyentuh sistem aktif dengan dependensi yang terakumulasi selama bertahun-tahun, menguji semuanya dari awal jarang praktis. Namun, menguji *hanya* baris yang diubah dapat melewatkan pemanggil hilir yang rusak. **Analisis dampak** mengatasi hal ini dengan menilai bagian perangkat lunak, data, pengujian, dan sistem terhubung yang mungkin terkena perubahan, *sebelum* tim menetapkan cakupan dan jadwal pengujian.

Dalam praktiknya, analisis dampak menjawab empat pertanyaan konkret:

1. **Komponen, API, basis data, dan sistem eksternal mana yang bergantung pada artefak yang diubah?** Grafik dependensi, riwayat version control, serta tautan keterlacakan dua arah menunjukkan jangkauan dampak langsung dan tidak langsung.
2. **Kasus pengujian dan data pengujian yang ada mana yang masih valid, perlu diperbarui, atau harus dihentikan?**
3. **Pengujian baru apa yang diperlukan untuk mencakup perilaku yang diubah atau skrip migrasi?**
4. **Seberapa besar rangkaian regresi yang perlu dijalankan agar risiko residual tetap dapat diterima?**

### Saat analisis dampak menjadi sulit

Bahkan tim berpengalaman mengalami hambatan saat menganalisis sistem lama. CTFL mencatat beberapa kendala umum:

- **Spesifikasi dan dokumentasi hilang, usang, atau tidak akurat**, termasuk pengetahuan informal yang ikut hilang ketika penulis awal pindah.
- **Keterlacakan yang buruk atau rusak** antara persyaratan, modul kode, skema basis data, dan kasus pengujian.
- **Kasus pengujian yang tidak dipelihara atau dokumentasinya lemah**, sehingga tidak dipercaya atau dipahami siapa pun.
- **Pengetahuan domain atau dukungan alat yang terbatas**, misalnya tidak ada pemetaan dependensi, pengujian kontrak otomatis, atau adanya keterkaitan kode yang semrawut.
- **Minimnya perhatian pada kemudahan pemeliharaan dalam desain awal**, sehingga perubahan kecil merambat secara tak terduga ke modul yang tidak terkait.

:::predict MetroTransit akan menghentikan portal laporan kios lama bulan depan. Seorang manajer berpendapat, "Tidak perlu pengujian karena kita menghapus perangkat lunak, bukan menambahkan fitur." Bagaimana Anda menanggapi dengan prinsip pengujian pemeliharaan CTFL?
**Penghentian adalah pemicu eksplisit pengujian pemeliharaan.** Bahkan saat mematikan aplikasi, tim harus menguji ketepatan pengarsipan/migrasi data, memastikan catatan arsip dapat dipulihkan dan dibaca selama jangka audit tujuh tahun, serta memastikan job hilir atau integrasi mitra gagal dengan baik atau berpindah dengan benar ke layanan pengganti.
:::

:::warning Hotfix darurat tetap memerlukan analisis dampak
Saat gangguan kritis terjadi, engineer merasa tertekan untuk segera merilis patch satu baris. Bahkan **pemeriksaan dampak lima menit** untuk memeriksa pemanggil langsung, migrasi basis data, dan pengujian smoke serta konfirmasi kritis sangat mengurangi kemungkinan satu gangguan berubah menjadi kegagalan berantai yang lebih buruk.
:::

## Daftar periksa praktis sebelum perubahan pemeliharaan

Sebelum MetroTransit menjalankan jendela modifikasi, migrasi, atau penghentian, tim menyepakati gerbang kesiapan ringkas:

- **Identifikasi pemicu** (modifikasi, migrasi, atau penghentian) serta urgensinya (terencana atau darurat).
- **Lakukan analisis dampak** memakai diff version control, tautan keterlacakan, dan peta dependensi untuk menentukan area yang berubah serta sasaran regresi.
- **Perbarui testware**, termasuk menyegarkan data pengujian lama, menyesuaikan asersi terdampak, dan menambahkan pengujian pemeriksaan migrasi atau latihan pemulihan arsip.
- **Latih rollback dan verifikasi observabilitas** melalui pipeline deployment otomatis agar regresi tak terduga dapat dibatalkan dengan bersih.
- **Dokumentasikan risiko residual** bagi pemangku kepentingan jika batas waktu memaksa jendela regresi darurat yang lebih sempit, lalu jadwalkan pemeriksaan lanjutan tepat setelah stabilisasi.

Dengan menerapkan disiplin terstruktur yang sama seperti untuk fitur baru pada modifikasi, migrasi, dan penghentian, serta mendasarkannya pada analisis dampak dan keterlacakan yang andal, tim melindungi uptime tanpa melumpuhkan operasi.
