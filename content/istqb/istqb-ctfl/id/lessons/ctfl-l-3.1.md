---
id: ctfl-l-3.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-3.1]
lang: id
title: "Dasar pengujian statis: produk kerja, nilai, dan perbedaannya dari pengujian dinamis"
summary: "Kenali produk kerja yang cocok untuk tinjauan manual dan analisis statis otomatis, jelaskan nilai ekonomi dan kualitas pengujian statis, serta bedakan pengujian statis dari pengujian dinamis pada ujian ISTQB CTFL v4.0."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Static Testing]
  - url: https://owasp.org/www-community/Source_Code_Analysis_Tools
    title: "Source Code Analysis Tools (OWASP)"
    checked: '2026-12-30'
    expect: [static analysis, source code, false positive]
  - url: https://owasp.org/www-community/Vulnerability_Scanning_Tools
    title: "Vulnerability Scanning Tools (OWASP)"
    checked: '2026-12-30'
    expect: [dynamic, automated, vulnerabilities]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Cacat aturan penagihan ditemukan sebelum ada satu baris kode
Saat penyempurnaan sprint untuk platform faktur regional, seorang penguji membaca draf cerita pengguna tentang pembulatan pajak pertambahan nilai. Satu paragraf menyebut pembulatan half-up untuk tiap baris, sedangkan catatan kaki menetapkan pembulatan half-even pada total faktur. Belum ada kode aplikasi atau lingkungan pengujian. Menemukan pertentangan saat penyempurnaan backlog hanya memerlukan percakapan lima belas menit, bukan berhari-hari men-debug selisih satu sen yang diperselisihkan pada ribuan faktur produksi.
:::

## Definisi pengujian statis

Pengujian statis mengevaluasi produk kerja perangkat lunak tanpa mengeksekusi perangkat lunak yang diuji. Alih-alih memberikan input dan mengamati output runtime, tim memeriksa artefak secara langsung melalui dua pendekatan yang saling melengkapi: pemeriksaan manual (tinjauan) dan evaluasi berbantuan alat (analisis statis).

Tinjauan manual mengandalkan penilaian manusia untuk menilai kejelasan, ketepatan, kelengkapan, konsistensi, keterbacaan, dan kemudahan pengujian. Analisis statis menggunakan alat otomatis untuk mengurai artefak terstruktur seperti kode sumber, templat infrastruktur, skema API, atau model formal berdasarkan sekumpulan aturan. Pemeriksa ejaan dan penganalisis keterbacaan juga termasuk analisis statis karena memeriksa struktur dokumen secara otomatis tanpa menjalankan program.

Pengujian statis mendukung **verifikasi**, yaitu memeriksa kesesuaian produk kerja terhadap persyaratan dan standar, serta **validasi**, yaitu memeriksa apakah produk kerja memenuhi kebutuhan nyata pemangku kepentingan. Penguji sering bergabung dengan pemilik produk, analis bisnis, dan pengembang dalam pemetaan contoh, penulisan cerita kolaboratif, dan penyempurnaan backlog. Mereka memastikan item backlog memenuhi Definition of Ready tim serta memiliki kriteria penerimaan yang dapat diuji sebelum pengodean dimulai.

Dalam pipeline pengiriman modern, analisis statis berjalan otomatis dalam alur kerja integrasi berkelanjutan (CI) pada setiap pull request. Tim mengonfigurasi linter, pemeriksa tipe, penganalisis kompleksitas, dan pemindai static application security testing (SAST) agar cacat, masalah kemudahan pemeliharaan, dan kelemahan keamanan ditandai segera saat kode di-commit.

## Produk kerja yang dapat diuji secara statis (FL-3.1.1)

Hampir semua produk kerja yang dapat dibaca dapat menjalani pengujian statis, walaupun tinjauan manual dan analisis statis otomatis memerlukan format artefak yang berbeda. Tinjauan berlaku bagi hampir semua artefak yang dapat dibaca dan dipahami manusia. Analisis statis membutuhkan struktur atau sintaks formal yang dapat diurai perangkat lunak secara andal.

| Produk kerja | Cocok untuk tinjauan manual? | Cocok untuk analisis statis? | Cacat umum yang ditemukan |
|---|---|---|---|
| Spesifikasi persyaratan dan cerita pengguna | Ya | Terbatas (keterbacaan, ejaan, aturan format) | Ambiguitas, pertentangan, kriteria penerimaan hilang, pernyataan tidak dapat diuji |
| Kode sumber dan kode pengujian unit | Ya | Ya (linter, SAST, pemeriksa tipe) | Variabel tidak dideklarasikan, kode tak terjangkau, kompleksitas tinggi, titik rawan injeksi |
| Model arsitektur dan desain | Ya | Ya (jika memakai sintaks pemodelan formal) | Modularisasi buruk, skema data tidak efisien, kontrak antarmuka rusak |
| Rencana pengujian, kasus pengujian, dan piagam pengujian | Ya | Terbatas (kepatuhan templat, tata bahasa) | Cakupan test basis hilang, hasil yang diharapkan tidak jelas, kasus duplikat |
| Item backlog produk dan kontrak | Ya | Terbatas (ejaan, lint struktural) | Celah cakupan, kewajiban hukum atau SLA yang bertentangan, asumsi tidak realistis |
| Eksekutabel pihak ketiga yang sudah dikompilasi | Tidak (sulit ditafsirkan) | Umumnya tidak (sering dilarang ketentuan hukum/lisensi) | Bukan sasaran yang sesuai untuk pengujian statis standar |
| Payload terenkripsi mentah atau biner buram | Tidak | Tidak | Tidak dapat dibaca manusia dan struktur tidak dapat diurai secara sah |

Saat soal ujian menanyakan apakah dokumen tertentu dapat diuji secara statis, gunakan dua pemeriksaan. Pertama, dapatkah pemangku kepentingan yang kompeten membaca dan mengevaluasinya? Jika ya, dokumen dapat ditinjau. Kedua, apakah dokumen mengikuti sintaks formal yang dapat diperiksa parser secara sah? Jika ya, analisis statis juga dapat diterapkan. Eksekutabel pihak ketiga yang buram gagal pada kedua pemeriksaan karena manusia sulit membacanya dan perjanjian lisensi sering melarang rekayasa balik atau pemeriksaan alat.

:::predict Sebuah tim mewarisi SDK pembayaran pihak ketiga yang tidak dipelihara. SDK hanya tersedia sebagai pustaka biner bertanda tangan dengan perjanjian lisensi pengguna akhir ketat yang melarang dekompilasi. Teknik pengujian statis apa yang sebaiknya diterapkan pada SDK itu sendiri?
Tinjauan manual maupun analisis statis tidak sesuai untuk biner pihak ketiga itu sendiri. Peninjau tidak dapat menafsirkan kode mesin hasil kompilasi dengan andal, dan ketentuan hukum melarang dekompilasi atau analisis biner. Tim dapat menguji kode wrapper dan kontrak integrasinya sendiri secara statis, sambil menerapkan pengujian dinamis seperti pengujian integrasi dan kontrak API terhadap SDK saat runtime.
:::

## Nilai praktis pengujian statis (FL-3.1.2)

Tim kadang ragu menjadwalkan tinjauan formal atau memelihara aturan analisis statis karena aktivitas tersebut memakai jam rekayasa yang terlihat sejak awal. Namun, dalam proyek nyata pengujian statis biasanya memberi penghematan bersih yang besar pada jadwal, jumlah cacat, dan upaya pemeliharaan.

Lima manfaat utama menjelaskan mengapa investasi dalam pengujian statis memberi hasil:

1. **Deteksi cacat dini dalam SDLC**: Tinjauan menemukan persyaratan keliru, desain salah, dan kriteria penerimaan yang samar jauh sebelum kode tersedia. Ini menerapkan prinsip dasar pengujian dini dan mencegah cacat merambat ke implementasi serta artefak pengujian berikutnya.
2. **Menemukan cacat yang tidak terlihat dalam pengujian dinamis**: Menjalankan program tidak dapat mengungkap cacat dalam dokumen yang tidak dapat dieksekusi seperti kontrak atau diagram arsitektur. Bahkan pada kode yang dapat dijalankan, pengujian dinamis sulit menemukan cabang mati/tidak terjangkau, penyimpangan standar pengodean, atau pola arsitektur yang tidak diterapkan sesuai desain.
3. **Mengevaluasi kualitas dan meningkatkan keyakinan**: Pemangku kepentingan meninjau spesifikasi untuk memastikan teks menggambarkan kebutuhan pengguna sebenarnya, bukan asumsi seseorang. Pemeriksaan statis yang bersih meningkatkan keyakinan terhadap persyaratan dan kode sebelum lingkungan sistem yang mahal dipesan.
4. **Pemahaman bersama dan komunikasi lebih baik**: Melibatkan beragam peran, seperti pengembang, penguji, analis bisnis, engineer operasi, dan spesialis keamanan, membangun kosakata bersama serta mengungkap asumsi tersembunyi lebih awal.
5. **Biaya proyek total dan pengerjaan ulang lebih rendah**: Tinjauan memang membutuhkan waktu awal, tetapi memperbaiki ambiguitas saat penyempurnaan hanya memakan menit dibanding menulis ulang layanan terintegrasi, memigrasikan data rusak, dan menguji ulang setelah pengujian sistem. Analisis statis otomatis juga menemukan cacat pengodean tertentu dengan lebih cepat dan ringan daripada menulis rangkaian pengujian dinamis lengkap.

:::warning Peringatan analisis statis tetap perlu ditriase manusia
Alat analisis statis otomatis sering melaporkan **false positive**, yaitu menandai pola kode yang tampak berisiko secara sintaksis meskipun konteks runtime membuatnya aman. Jika setiap peringatan otomatis menjadi penghalang rilis tanpa triase, pengembang akan belajar mengabaikan alat tersebut. Tim sebaiknya menyetel kumpulan aturan, menetapkan temuan lama sebagai baseline, dan memusatkan tinjauan manusia pada kategori berdampak tinggi.
:::

## Pengujian statis dibanding pengujian dinamis (FL-3.1.3)

Pengujian statis dan dinamis memiliki tujuan bersama, yaitu menemukan cacat dan meningkatkan kualitas perangkat lunak. Keduanya **saling melengkapi**, bukan saling menggantikan. Strategi kualitas yang matang menggabungkan keduanya karena setiap teknik unggul dalam mengungkap jenis masalah yang berbeda.

| Aspek | Pengujian statis | Pengujian dinamis |
|---|---|---|
| **Perlu eksekusi?** | Tidak; produk kerja tidak dijalankan | Ya; perangkat lunak harus dikompilasi, di-deploy, atau dijalankan |
| **Cara cacat muncul** | Menemukan cacat langsung dalam artefak | Menimbulkan kegagalan; debugging berikutnya mencari cacat yang mendasari |
| **Cakupan artefak** | Produk kerja yang dapat dan tidak dapat dieksekusi | Hanya perangkat lunak yang dapat dieksekusi |
| **Jalur yang sulit dicapai** | Mudah memeriksa penangan kesalahan langka dan jalur kode mati | Membutuhkan input uji dan keadaan lingkungan khusus untuk mencapai jalur |
| **Karakteristik kualitas yang diukur** | Kualitas tanpa eksekusi, seperti keterbacaan, kemudahan pemeliharaan, kompleksitas, dan kepatuhan standar | Kualitas runtime, seperti efisiensi kinerja, konsumsi memori, konkurensi aktif, dan kegunaan |
| **Input utama** | Produk kerja, standar, daftar periksa, aturan analisis | Build yang dapat dieksekusi, lingkungan pengujian, data uji, kasus uji |

Perbedaan antara apa yang ditemukan pengujian statis **secara langsung** dan apa yang diungkap pengujian dinamis **secara tidak langsung** sering membingungkan. Saat peninjau membaca `if (discount > 100)` dan menemukan kesalahan logika, ia telah mengidentifikasi cacatnya. Saat pengujian end-to-end otomatis menerapkan kupon dan menerima total faktur negatif, pengujian mengamati **kegagalan**. Engineer kemudian harus men-debug sistem untuk melacak kegagalan itu ke cacat yang bertanggung jawab.

### Jenis cacat yang lebih mudah atau murah ditemukan secara statis

Silabus CTFL v4.0 menyoroti kategori cacat tertentu yang dapat ditemukan pengujian statis dengan lebih cepat, andal, atau luas dibanding pengujian dinamis:

- **Cacat persyaratan**: Pertentangan, ambiguitas, kelalaian, duplikasi, ketidakakuratan, dan inkonsistensi antarcerita pengguna dan spesifikasi.
- **Cacat desain**: Modularisasi buruk, coupling erat, dependensi melingkar, atau struktur basis data tidak efisien yang terlihat pada diagram dan skema.
- **Cacat pengodean tertentu**: Variabel tak terdefinisi atau belum dideklarasikan, kode tak terjangkau, blok logika duplikat, dan kompleksitas siklomatik berlebihan.
- **Penyimpangan standar**: Pelanggaran konvensi penamaan, panduan format, templat dokumentasi, atau pola API wajib.
- **Spesifikasi antarmuka yang salah**: Jumlah parameter tidak cocok, tipe data tidak kompatibel, atau urutan argumen pemanggil dan penerima terbalik.
- **Kerentanan keamanan tertentu**: Pola statis seperti buffer overflow, rahasia tertanam, penggabungan string SQL, atau pemanggilan deserialisasi yang tidak aman.
- **Celah cakupan test basis**: Kasus pengujian yang hilang untuk kriteria penerimaan, klausul regulasi, atau kondisi batas yang ditemukan saat meninjau testware.

Pengujian dinamis tetap penting untuk memvalidasi perilaku runtime dalam beban realistis, memastikan penguncian basis data saat lalu lintas bersamaan, mengukur latensi, memeriksa tampilan browser, dan menguji integrasi pihak ketiga ketika kode sumber tidak tersedia.

### Menggabungkan keduanya dalam satu alur kerja

Misalkan pull request menambahkan loop percobaan ulang untuk API pajak eksternal. Analisis statis otomatis langsung menandai timeout fallback yang di-hardcode, blok `catch` yang tidak dapat dicapai, dan variabel pengecualian yang tidak dicatat. Peninjau manusia menemukan celah spesifikasi: logika percobaan ulang mengabaikan header HTTP `429 Retry-After`. Setelah diperbaiki, pengujian integrasi dinamis menjalankan API mock yang mengembalikan `429`, `503`, dan respons lambat untuk memastikan penundaan backoff nyata sesuai batas SLA. Tidak satu pun teknik saja menemukan keempat cacat secara efisien.

:::exam-lens Mengenali istilah statis dan dinamis pada CTFL v4.0
Soal untuk **FL-3.1.1** sampai **FL-3.1.3** biasanya menggambarkan cacat atau aktivitas lalu meminta klasifikasinya:
- Kata kunci seperti *kode tak terjangkau*, *pelanggaran standar pengodean*, *persyaratan ambigu*, *ditemukan langsung*, *dokumen tak dapat dieksekusi*, dan *kemudahan pemeliharaan* mengarah ke **pengujian statis**.
- Kata kunci seperti *kegagalan runtime*, *waktu respons*, *beban*, *kasus uji dieksekusi*, dan *perlu debugging untuk menemukan cacat* mengarah ke **pengujian dinamis**.
- Ingat, **pengujian statis mendeteksi cacat secara langsung**, sedangkan **pengujian dinamis menghasilkan kegagalan** yang harus dianalisis untuk menemukan cacat dasarnya.
- Tinjauan hanya memerlukan artefak yang dapat dipahami manusia. Analisis statis memerlukan sintaks formal dan izin hukum untuk memeriksa artefak.
:::

## Daftar periksa praktis untuk menerapkan pengujian statis

Tim yang memulai dari awal dapat menerapkan pengujian statis melalui langkah ringan tanpa menghambat pengiriman:

- Aktifkan pemformatan otomatis, lint, dan aturan SAST di CI agar pemeriksaan sintaks dasar dan keamanan berjalan terus-menerus sebelum waktu tinjauan manusia digunakan.
- Tambahkan pemeriksaan kewajaran persyaratan selama lima menit dalam penyempurnaan backlog untuk menemukan pertentangan, kasus negatif yang hilang, dan frasa yang tidak dapat diuji lebih awal.
- Buat diff pull request cukup kecil agar peninjau dapat memeriksa logika dan kontrak antarmuka dengan teliti, bukan sekadar memindai ratusan baris.
- Padukan temuan statis dengan pengujian dinamis terarah saat ketepatan bergantung pada waktu runtime, konkurensi, layanan eksternal, atau alur pengguna.
