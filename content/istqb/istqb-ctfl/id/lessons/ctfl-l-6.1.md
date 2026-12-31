---
id: ctfl-l-6.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-6.1]
lang: id
title: "Kategori alat pengujian dan dukungannya terhadap pengujian"
summary: "Petakan aktivitas pengujian di seluruh SDLC ke kategori utama alat pengujian, mulai dari manajemen pengujian dan analisis statis hingga eksekusi, pengujian nonfungsional, pipeline DevOps, kolaborasi, dan standardisasi deployment."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Test Tools"]
  - url: https://owasp.org/www-community/Source_Code_Analysis_Tools
    title: "Source Code Analysis Tools (OWASP)"
    checked: '2026-12-30'
    expect: ["static analysis", "source code", "false positive"]
  - url: https://dora.dev/capabilities/continuous-integration/
    title: "DORA Capability: Continuous Integration"
    checked: '2026-12-30'
    expect: ["continuous integration", "automated", "trunk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Memilih perangkat alat untuk platform perdagangan cloud yang berkembang
Sebuah perusahaan e-commerce berkembang dari satu tim toko online kecil menjadi enam squad yang setiap minggu merilis API, aplikasi seluler, dan mikroservis gudang. Sebelumnya, penguji mencatat kasus di spreadsheet bersama, menjalankan pemeriksaan beban secara manual dari satu laptop, dan menempelkan tangkapan layar ke chat saat build bermasalah. Pimpinan ingin berinvestasi pada alat pengujian tanpa membeli platform yang fungsinya berulang. Memahami **kategori alat pengujian** yang mendukung tiap aktivitas membantu mencegah kesalahan umum, yaitu membeli alat eksekusi UI yang mahal padahal hambatan sebenarnya adalah tidak adanya analisis statis, lingkungan pengujian yang tidak stabil, atau persyaratan yang tidak terlacak.
:::

## Mencocokkan kategori alat pengujian dengan aktivitas pengujian

**Alat pengujian** adalah utilitas perangkat lunak apa pun yang membantu merencanakan, merancang, menjalankan, memantau, mengomunikasikan, atau menskalakan pengujian (FL-6.1.1, K2). Perhatikan betapa luas definisi CTFL v4.0 ini. Bahkan **spreadsheet** biasa termasuk alat pengujian jika digunakan untuk menyusun nilai batas, melacak matriks cakupan, atau mencatat piagam pengujian eksploratif.

Daripada menghafal nama merek vendor yang berubah setiap tahun dan tidak pernah menjadi jawaban wajib di CTFL v4.0, kelompokkan alat berdasarkan **masalah pengujian yang diselesaikannya**:

| Kategori alat | Aktivitas pengujian utama yang didukung | Kemampuan praktis dan contoh |
|---|---|---|
| **Alat manajemen pengujian** | Perencanaan, pemantauan, pengendalian, pelacakan cacat, konfigurasi, dan keterlacakan | Mengelola item SDLC, persyaratan, kasus uji, status eksekusi, laporan cacat, baseline, dan tautan keterlacakan dari persyaratan ke pengujian, misalnya plugin Jira, TestRail, Zephyr, dan rangkaian ALM. |
| **Alat pengujian statis** | Tinjauan statis dan analisis statis tanpa menjalankan perangkat lunak | Mendukung daftar periksa tinjauan, alur komentar, linter, penegakan standar pemrograman, pemeriksa gaya, dan pemindai keamanan SAST yang memeriksa kode sumber untuk mencari kelemahan. Alat analisis statis dapat menghasilkan positif palsu yang perlu ditinjau manusia. |
| **Alat desain dan implementasi pengujian** | Membuat kasus uji, data uji, dan prosedur pengujian | Membuat kasus uji dari model atau tabel keputusan, menurunkan masukan pairwise atau kombinatorial, menyintesis data uji realistis yang dianonimkan, atau merakit harness uji otomatis dan stub. |
| **Alat eksekusi dan cakupan pengujian** | Menjalankan pengujian otomatis dan mengukur cakupan | Menjalankan skrip uji unit, API, atau UI secara otomatis seperti pytest, JUnit, Playwright, dan Cypress, serta menginstrumentasikan kode untuk mengukur cakupan pernyataan, cabang, atau kondisi seperti coverage.py dan JaCoCo. |
| **Alat pengujian nonfungsional** | Mengevaluasi atribut kualitas yang sulit atau mustahil diuji secara manual | Menghasilkan ribuan pengguna virtual untuk uji beban dan stres, membuat profil kebocoran memori dan latensi, memeriksa aturan aksesibilitas, atau menjalankan pemindai keamanan dan kerentanan dinamis (DAST) terhadap endpoint aktif. |
| **Alat DevOps** | Orkestrasi pipeline delivery, pelacakan alur kerja, build otomatis, CI/CD | Memicu build pada commit ke trunk, menjalankan rangkaian pengujian otomatis berlapis di setiap pull request, menerbitkan laporan JUnit, menerapkan gerbang kualitas, serta mengotomatiskan promosi dan deployment artefak. |
| **Alat kolaborasi** | Komunikasi lintas peran dan visibilitas bersama | Memfasilitasi chat waktu nyata, video pairing untuk mob testing, wiki bersama untuk rencana pengujian yang terus diperbarui, papan tulis interaktif untuk lokakarya risiko, dan utas tinjauan asinkron pada pull request. |
| **Alat skalabilitas dan standardisasi deployment** | Lingkungan pengujian yang dapat direproduksi dan elastis | Menyediakan lingkungan pengujian yang konsisten dan terisolasi dengan cepat menggunakan mesin virtual, kontainerisasi (Docker), orkestrasi (Kubernetes), atau templat infrastructure-as-code. |
| **Alat bantu lainnya** | Dukungan ad hoc saat berguna dalam konteks tertentu | Spreadsheet untuk tabel keputusan dan daftar periksa, pemformat JSON/XML, klien API, editor kueri SQL, atau perekam layar untuk menyimpan bukti sesi eksploratif. |

Perlu diingat, **tidak ada satu kategori yang menggantikan kategori lain**. Tim dapat membeli alat eksekusi uji UI kelas atas, tetapi tetap mengalami gangguan yang sulit dipelihara jika tidak memiliki alat analisis statis untuk menemukan bug sebelum kompilasi, alat nonfungsional untuk menguji lonjakan trafik Black Friday, atau alat kontainerisasi untuk mengatur ulang basis data staging dengan andal di antara proses pengujian.

## Memahami kategori utama dengan lebih mendalam

Beberapa kategori perlu diperhatikan karena skenario ujian sering mencampuradukkan batasnya:

### Alat manajemen pengujian dan alat DevOps
**Alat manajemen pengujian** berpusat pada *artefak dan tata kelola pengujian*: menghubungkan persyaratan dengan kasus uji, menjadwalkan proses uji manual atau otomatis, melacak siklus hidup cacat, mengelola baseline, serta membuat laporan kemajuan dan penyelesaian. **Alat DevOps** berpusat pada *alur delivery otomatis*: pipeline build dari sumber ke artefak, pemicu alur kerja, gerbang eksekusi CI/CD, dan siklus umpan balik integrasi berkelanjutan. Di organisasi yang matang, keduanya terintegrasi erat. Pipeline DevOps menjalankan rangkaian otomatis pada setiap commit lalu mengirim hasil lulus atau gagal kembali ke alat manajemen pengujian agar dasbor terus diperbarui secara otomatis.

### Alat pengujian statis dan alat eksekusi dinamis
**Alat pengujian statis** memeriksa produk kerja *tanpa menjalankan* program yang diuji. Linter, compiler, pemindai static application security testing (SAST), dan platform komentar tinjauan menemukan pelanggaran sintaks, variabel yang tidak digunakan, pemanggilan API yang tidak aman, serta penanganan kesalahan yang hilang langsung di kode sumber atau spesifikasi. Ingat bahwa alat analisis statis dapat mengeluarkan **positif palsu**, yaitu menandai kode yang aman sebagai mencurigakan, sehingga engineer tetap perlu meninjau temuannya dengan cermat.

Sebaliknya, **alat eksekusi dan cakupan pengujian** termasuk **pengujian dinamis**. Alat tersebut menjalankan perangkat lunak dengan masukan konkret, membandingkan hasil aktual dengan oracle yang diharapkan, dan mencatat pernyataan atau cabang mana yang dijalankan selama proses tersebut.

### Mengapa alat pengujian nonfungsional sering diperlukan
Ada pengujian yang tidak dapat dilakukan manusia saja secara akurat. Bayangkan memeriksa apakah API checkout e-commerce tetap di bawah 400 milidetik pada p95 ketika 8,000 pembeli bersamaan menggunakan kode kupon, atau memeriksa 1,500 endpoint dengan payload injeksi SQL yang cacat. **Alat pengujian nonfungsional** mengotomatiskan pembuatan beban, pengumpulan telemetri, pemindaian kerentanan dinamis, injeksi failover, dan pembuatan profil sumber daya. Semua itu tidak mungkin ditiru dengan klik manual.

:::predict Sebuah tim menggunakan generator skrip yang membaca spesifikasi OpenAPI dan otomatis membuat 120 variasi payload JSON, termasuk data valid, nilai batas, dan catatan dengan kolom yang hilang. Payload itu lalu dikirim ke runner CI terpisah untuk dijalankan terhadap staging dan melaporkan cakupan cabang. Dua kategori alat berbeda apa yang bekerja bersama?
Generator payload adalah **alat desain dan implementasi pengujian** karena membuat kasus uji dan data uji. Runner CI dan pelapor cakupan menggabungkan **alat eksekusi dan cakupan pengujian** untuk menjalankan pemeriksaan dan mengukur cakupan di dalam **alat DevOps**, yaitu pipeline CI yang mengorkestrasi eksekusi.
:::

## Pemetaan kategori alat ke skenario perdagangan cloud

Memetakan kendala enam squad e-commerce ke tabel alat memperjelas investasi yang benar-benar akan membantu:

- **Kendala 1: Kekacauan spreadsheet memutus hubungan persyaratan dan bug.** Terapkan **alat manajemen pengujian** atau pelacak isu terintegrasi yang menghubungkan user story, kasus uji, eksekusi, dan laporan cacat dengan keterlacakan penuh.
- **Kendala 2: Bug keamanan dan ketidakkonsistenan format baru ditemukan setelah merge.** Tambahkan **alat pengujian statis**, seperti linter dan pemeriksaan SAST, langsung ke tinjauan pull request.
- **Kendala 3: Pemeriksaan regresi manual lambat sebelum setiap rilis mikroservis.** Tambahkan **alat desain pengujian** untuk membuat data pesanan dan keranjang sintetis, lalu pasangkan dengan **alat eksekusi dan cakupan pengujian** di **pipeline CI/CD DevOps**.
- **Kendala 4: Checkout gagal saat penjualan kilat.** Gunakan **alat pengujian nonfungsional** untuk pengukuran beban, stres, dan latensi yang dapat diulang.
- **Kendala 5: Lingkungan berbeda-beda, dengan alasan "berjalan di laptop saya", di antara enam squad.** Standarkan lingkungan pengujian sementara menggunakan **alat kontainerisasi dan virtualisasi**.
- **Kendala 6: Penguji di tiga zona waktu kehilangan konteks tentang pengujian yang tidak stabil.** Padukan **alat kolaborasi**, seperti wiki terstruktur, notifikasi chat, dan rekaman reproduksi, dengan dasbor pipeline yang transparan.

:::warning Alat memperkuat proses pengujian yang sudah ada
Membeli alat tidak akan memperbaiki persyaratan yang tidak jelas, desain pengujian yang lemah, atau disiplin triase cacat yang tidak memadai. Jika tim menjalankan pemeriksaan yang dirancang buruk dan sulit dipelihara secara manual, mengotomatiskannya dalam alat CI hanya akan menghasilkan lebih banyak gangguan yang membingungkan dalam waktu lebih singkat. Rapikan pendekatan pengujian terlebih dahulu, lalu pilih alat yang sesuai dengan hambatan tertentu.
:::

:::exam-lens Fokus CTFL v4.0 pada Bagian 6.1.1
Harapkan soal K2 berbasis skenario singkat yang meminta Anda **mencocokkan kemampuan atau aktivitas yang dijelaskan dengan kategori alatnya**. Perhatikan pasangan yang mudah tertukar ini:
- Membuat data uji sintetis atau membuat kasus uji dari model = **desain dan implementasi pengujian**, bukan eksekusi pengujian.
- Mengukur baris atau cabang yang dijalankan = **eksekusi dan cakupan pengujian**.
- Pengujian beban, stres, keandalan, atau pemindaian keamanan DAST = **pengujian nonfungsional**.
- Mendukung tinjauan kode atau menemukan cacat pada kode sumber tanpa menjalankannya = **pengujian statis**.
- Kontainer dan VM untuk menstabilkan lingkungan pengujian = **skalabilitas dan standardisasi deployment**.
- Bahkan **spreadsheet** biasa termasuk alat pengujian jika digunakan untuk membantu pengujian.
:::
