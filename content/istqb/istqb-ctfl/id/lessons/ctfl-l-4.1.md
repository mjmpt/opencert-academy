---
id: ctfl-l-4.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.1]
lang: id
title: "Gambaran umum teknik pengujian: kategori kotak hitam, kotak putih, dan berbasis pengalaman"
summary: "Pahami bagaimana teknik pengujian sistematis memandu analisis dan desain pengujian, bedakan kategori kotak hitam, kotak putih, dan berbasis pengalaman, serta pilih kombinasi teknik yang tepat untuk konteks proyek."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Menguji kalkulator hipotek dengan tebakan atau struktur
Tim fintech meluncurkan kalkulator keterjangkauan hipotek yang menerima pendapatan pemohon, skor kredit, persentase uang muka, jangka waktu pinjaman, dan jenis properti. Menguji setiap kombinasi masukan numerik tidak mungkin dilakukan secara matematis. Klik ad hoc hanya mencakup beberapa jalur normal dan melewatkan kasus tepi ketika pinjaman veteran tanpa uang muka bertemu ambang rasio utang terhadap pendapatan maksimum. Teknik pengujian sistematis mengganti tebakan tanpa arah dengan kumpulan kasus uji ringkas dan dapat dipertanggungjawabkan yang terkait langsung dengan butir cakupan terukur.
:::

## Mengapa teknik pengujian sistematis diperlukan

Pengujian menyeluruh mustahil dilakukan pada perangkat lunak nontrivial. Teknik pengujian membantu tester menangani dua masalah inti dengan cara disiplin dan berulang:

- **Analisis pengujian ("apa yang diuji")**: Mengambil **kondisi pengujian** yang dapat diuji dan menetapkan **butir cakupan** yang jelas dari basis pengujian atau desain internal.
- **Desain pengujian ("bagaimana menguji")**: Memilih **data uji** konkret dan menyusun kumpulan **kasus uji** yang relatif kecil tetapi memadai untuk menjalankan butir cakupan tersebut.

Alih-alih membuat lima puluh skenario acak yang semuanya memeriksa aturan sama sementara cabang lain tidak tersentuh, teknik terstruktur mengurangi pengulangan dan memberi tim metrik penghentian yang jelas, yaitu **cakupan**: persentase butir cakupan teridentifikasi yang telah dijalankan oleh rangkaian pengujian.

Standar **ISO/IEC/IEEE 29119-4** mengatalogkan teknik pengujian perangkat lunak formal di berbagai industri. Silabus CTFL v4.0 mengelompokkan teknik dasar ke dalam tiga kategori yang saling melengkapi: **kotak hitam**, **kotak putih**, dan **berbasis pengalaman** (diikuti pendekatan berbasis kolaborasi yang berfokus mencegah cacat sebelum kode ditulis).

## Perbandingan tiga kategori teknik pengujian (FL-4.1.1)

Setiap kategori melihat objek uji dari sudut berbeda, mengandalkan artefak berbeda, dan mengungkap kelas cacat yang berbeda.

| Karakteristik | Kotak hitam (berbasis spesifikasi) | Kotak putih (berbasis struktur) | Berbasis pengalaman |
|---|---|---|---|
| **Dasar utama** | Perilaku eksternal yang ditentukan (persyaratan, cerita pengguna, spesifikasi API, model) | Struktur dan pemrosesan internal (kode sumber, alur kontrol, arsitektur) | Pengetahuan tester, intuisi domain, cacat terdahulu, dan keterampilan investigasi |
| **Merujuk implementasi internal?** | Tidak | Ya | Tidak wajib; dapat memeriksa petunjuk eksternal atau internal |
| **Kapan pengujian dapat dibuat** | Begitu spesifikasi atau persyaratan tersedia (awal SDLC) | Setelah desain internal atau kode sumber tersedia | Kapan saja, terutama berguna saat jadwal ketat atau dokumentasi tipis |
| **Ketahanan terhadap refaktorisasi** | Tinggi; pengujian tetap berlaku jika kode berubah sementara perilaku wajib tetap sama | Lebih rendah; perubahan struktur internal atau cabang sering mengharuskan pembaruan pengujian | Sedang; bergantung pada adaptasi manusia dan pembelajaran cacat berkelanjutan |
| **Ukuran cakupan objektif?** | Ya (partisi, batas, aturan keputusan, status/transisi) | Ya (pernyataan, cabang, jalur) | Terbatas (butir daftar periksa, penyelesaian charter, catatan cakupan sesi) |
| **Titik buta** | Cabang defensif yang tidak diterapkan atau tidak terdokumentasi dan kode mati | Cacat akibat penghilangan (persyaratan yang lupa dibuat oleh pengembang) | Sangat bergantung pada keterampilan tester; lebih sulit diulang persis |
| **Teknik CTFL v4.0** | Partisi ekuivalensi, analisis nilai batas, tabel keputusan, transisi status | Pengujian pernyataan, pengujian cabang | Prediksi kesalahan, pengujian eksploratif, pengujian berbasis daftar periksa |

### Teknik pengujian kotak hitam (berbasis spesifikasi)

Teknik kotak hitam menurunkan pengujian hanya dari **perilaku yang ditentukan** untuk objek uji, tanpa melihat kode atau arsitektur internalnya. Karena pengujian hanya bergantung pada masukan, prasyarat, dan hasil eksternal yang diharapkan, pengujian tetap berguna meskipun pengembang menulis ulang implementasi dasarnya. Misalnya, mengganti modul harga lama Python dengan layanan Rust terkompilasi tidak membatalkan pengujian partisi ekuivalensi, nilai batas, dan tabel keputusan selama aturan harga bisnis tidak berubah.

Karena pengujian kotak hitam hanya memerlukan spesifikasi yang jelas, tim dapat merancangnya sejak awal SDLC, bahkan sebelum pengodean dimulai. Hal ini mendukung praktik shift-left dan pengembangan test-first.

### Teknik pengujian kotak putih (berbasis struktur)

Teknik kotak putih menurunkan pengujian dengan menganalisis **struktur dan pemrosesan internal** objek uji. Contohnya mencakup graf alur kontrol dalam fungsi, cabang kondisional, loop, serta aliran data internal. Karena teknik ini memerlukan pengetahuan tentang struktur internal perangkat lunak, pengujian baru dapat dirancang setelah desain atau implementasi tersedia.

Kekuatan utamanya adalah kelengkapan terhadap apa yang benar-benar dibangun: pemeriksaan cakupan kotak putih mengungkap cabang mati, penangan fallback yang tersembunyi, dan jalur kesalahan yang belum dijalankan walaupun dokumen persyaratan samar atau usang. Titik buta terkait adalah **cacat akibat penghilangan**: jika pengembang sama sekali lupa menerapkan diskon loyalitas yang diwajibkan, cakupan cabang 100% pada kode yang ada tetap tampak berhasil karena kode yang hilang memang tidak tersedia untuk diukur.

### Teknik pengujian berbasis pengalaman

Teknik berbasis pengalaman memanfaatkan **pengetahuan, intuisi, dan pengenalan pola** tester berpengalaman. Tester mengandalkan perilaku aplikasi sebelumnya, kesalahan umum yang dilakukan pengembang dalam bahasa tertentu, dan mode kegagalan pada sistem serupa.

Karena efektivitasnya sangat bergantung pada keahlian tester, teknik berbasis pengalaman lebih sulit diulang daripada metode formal kotak hitam atau kotak putih. Namun, teknik ini kerap menemukan bug halus dan tak terduga yang luput dari model formal, seperti karakter Unicode yang tidak biasa, kondisi balapan akibat klik ganda, kerusakan setelah tombol kembali browser digunakan, atau teks kesalahan yang membingungkan. Teknik ini **melengkapi**, bukan menggantikan, pengujian berbasis spesifikasi dan struktur.

:::predict Sebuah microservice pembayaran direfaktorisasi secara internal untuk mengganti loop bersarang dengan pustaka streaming, sementara kontrak API tetap sama. Kategori pengujian yang ada mana yang dapat langsung digunakan tanpa ditulis ulang?
**Pengujian kotak hitam** tetap dapat digunakan langsung karena hanya bergantung pada perilaku eksternal yang ditentukan, bukan implementasi internal. Sebaliknya, pengujian kotak putih yang terikat erat pada struktur kode internal atau fungsi privat tiruan sering perlu diperbarui setelah refaktorisasi, dan cakupan harus diukur ulang terhadap alur kontrol baru.
:::

## Cara memilih dan menggabungkan teknik sesuai konteks

Tidak ada satu teknik yang cocok untuk semua risiko atau artefak. Tester berpengalaman melapiskan teknik berdasarkan informasi yang tersedia, risiko dominan, dan fase penyampaian.

| Skenario proyek | Kategori utama terbaik | Teknik pelengkap | Alasan kombinasi ini bekerja |
|---|---|---|---|
| Mesin diskon checkout dengan dokumentasi baik | **Kotak hitam** (tabel keputusan, EP, BVA) | **Kotak putih** (cakupan cabang) + **prediksi kesalahan** | Aturan keputusan mencakup kombinasi, BVA menangkap ambang yang meleset satu angka, cakupan cabang mengungkap kode defensif tersembunyi, dan prediksi kesalahan menguji kupon kedaluwarsa |
| Pustaka utilitas lama dengan dokumentasi usang dan banyak cabang | **Kotak putih** (pengujian pernyataan dan cabang) | **Pengujian eksploratif** | Kotak putih membuat jaring pengaman objektif atas jalur kode aktual; pengujian eksploratif menyelidiki skenario penggunaan nyata |
| Prototipe UI konsumen baru dengan tenggat ketat dan spesifikasi minim | **Berbasis pengalaman** (eksploratif dan daftar periksa) | **Kotak hitam** ringan (EP pada formulir utama) | Pembelajaran dan pengujian serentak menemukan masalah kegunaan dan alur berisiko tinggi tanpa menunggu spesifikasi tebal |
| Pengendali status perangkat medis yang kritis bagi keselamatan | **Kotak hitam** (pengujian transisi status, semua transisi) | **Kotak putih** (cakupan cabang/jalur ketat) | Memverifikasi urutan status wajib, memeriksa transisi tidak valid dengan aman, dan memastikan tidak ada logika keselamatan yang terlewat |
| Validator masukan API REST bervolume tinggi | **Kotak hitam** (EP dan BVA 3 nilai) | **Serangan kesalahan** (injeksi, payload berlebihan) | Pengujian rentang sistematis memverifikasi kesesuaian kontrak sementara serangan kesalahan menguji ketahanan keamanan |

### Faktor yang memandu pemilihan teknik

Saat menentukan waktu yang dialokasikan untuk tiap kategori dalam proyek nyata, pertimbangkan faktor praktis berikut:

- **Jenis dan tingkat kritis komponen**: Fitur yang diatur, finansial, dan kritis bagi keselamatan memerlukan model kotak hitam yang ketat bersama sasaran cakupan kotak putih yang objektif.
- **Mutu dan ketersediaan basis pengujian**: Spesifikasi lengkap dan tidak ambigu mendukung tabel keputusan, model status, dan BVA. Spesifikasi minim mendorong pengujian eksploratif, daftar periksa, dan lokakarya kolaboratif.
- **Akses ke kode sumber dan desain**: Biner vendor tertutup membatasi tim pada pendekatan kotak hitam dan berbasis pengalaman; kode internal memungkinkan alat cakupan kotak putih.
- **Pengetahuan dan keterampilan tim**: Pemodelan formal memerlukan pelatihan, sedangkan pengujian eksploratif bergantung pada pengetahuan domain, rasa ingin tahu, dan kemampuan analitis yang kuat.
- **Fase SDLC dan tekanan waktu**: Perencanaan awal mendukung desain kotak hitam; pengujian unit mendukung pemeriksaan kotak putih; jendela rilis sempit memerlukan daftar periksa berbasis risiko dan charter eksploratif berbatas waktu.
- **Jenis cacat umum yang diperkirakan**: Kesalahan satu angka mengarah ke BVA; kombinasi bisnis kompleks mengarah ke tabel keputusan; bug alur siklus hidup mengarah ke transisi status; pemulihan kesalahan yang terlewat mengarah ke cakupan cabang dan serangan kesalahan.

:::warning Cakupan tinggi pada satu kategori tidak membuktikan risiko rendah
Cakupan partisi ekuivalensi 100% berarti setiap kelas masukan diambil sampelnya sekali, tetapi tidak memberi tahu apa pun tentang ketepatan batas, interaksi beberapa parameter, atau jalur kode internal tersembunyi. Sebaliknya, cakupan cabang 100% tidak menjamin persyaratan yang hilang. Gabungkan kategori dengan sengaja agar tiap kategori menutup titik buta kategori lain.
:::

:::exam-lens Perbedaan inti untuk CTFL v4.0 FL-4.1.1
- **Kotak hitam = berbasis spesifikasi**: Berdasarkan *perilaku yang ditentukan*, terpisah dari *implementasi internal*. Tetap berlaku setelah refaktorisasi kode jika perilaku tidak berubah.
- **Kotak putih = berbasis struktur**: Berdasarkan *struktur dan pemrosesan internal*. Desain atau kode harus tersedia terlebih dahulu. Tidak otomatis mengungkap persyaratan yang hilang (cacat akibat penghilangan).
- **Berbasis pengalaman**: Sangat bergantung pada *pengetahuan dan keterampilan tester*. Selalu **melengkapi** teknik kotak hitam dan putih, bukan pengganti penuh kebutuhan cakupan yang diatur.
- **Analisis pengujian dibanding desain pengujian**: Analisis pengujian menjawab **apa yang diuji** (kondisi pengujian); desain pengujian menjawab **bagaimana menguji** (kasus uji, data uji, butir cakupan).
:::

## Menggabungkan tiga sudut pandang pada satu fitur

Kembali ke kalkulator hipotek pada kasus awal. Menerapkan ketiga kategori menghasilkan rangkaian bernilai tinggi dan ringkas, bukan ratusan klik ad hoc:

1. **Kotak hitam**: Partisikan pendapatan pemohon, skor kredit, dan jangka waktu pinjaman (EP); uji ambang tepat seperti skor kredit 619/620/621 (BVA); petakan jenis properti terhadap aturan kelayakan uang muka (tabel keputusan).
2. **Kotak putih**: Jalankan alat cakupan pada modul amortisasi selama pengujian unit untuk memastikan setiap cabang dijalankan, termasuk penanganan bunga nol dan penyesuaian escrow tahun kabisat.
3. **Berbasis pengalaman**: Jalankan sesi eksploratif 45 menit untuk menguji refresh browser di tengah pengajuan, simbol mata uang yang ditempel, koma desimal internasional, dan suku bunga usang yang tersimpan di cache.

Setiap lapisan menemukan kegagalan yang terlewat oleh dua lapisan lainnya, sehingga waktu pengujian yang terbatas menghasilkan keyakinan luas dan terukur.
