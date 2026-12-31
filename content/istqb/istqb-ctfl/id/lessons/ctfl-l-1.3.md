---
id: ctfl-l-1.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.3]
lang: id
title: "Tujuh prinsip pengujian dalam pertimbangan rekayasa nyata"
summary: "Menerapkan ketujuh prinsip pengujian CTFL v4.0.1 pada dilema rilis praktis, dari menghindari jebakan pengujian menyeluruh hingga mengenali kekeliruan menganggap tidak adanya cacat."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Fundamentals of Testing
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Testing for Reliability (Google SRE Book)"
    checked: '2026-12-30'
    expect:
      - unit test
      - regression
      - release
  - url: https://csrc.nist.gov/glossary/term/risk_management
    title: "Risk Management (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - risk management
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Kebuntuan kesiapan rilis di ParcelFlow
ParcelFlow akan merilis mesin penetapan harga angkutan multikurir Jumat depan. Seorang VP menuntut "jaminan 100% bahwa tidak ada bug tersisa", pimpinan QA meminta untuk menjalankan kembali 300 pengujian smoke manual persis seperti yang digunakan selama 18 bulan terakhir, dan manajer produk merayakan pelacak cacat yang bersih walaupun tiga gudang pilot mengeluhkan layar label paket baru mengharuskan pemindaian dua kali lebih banyak untuk setiap palet. Setiap argumen di ruang konferensi itu melanggar salah satu dari tujuh prinsip dasar pengujian.
:::

## Mengapa tujuh panduan umum mengatur setiap strategi pengujian

Pengalaman puluhan tahun penyampaian perangkat lunak menghasilkan tujuh aturan praktis yang berlaku pada sistem berurutan, Agile, DevOps, tertanam, dan web. Aturan ini bukan prosedur kaku atau daftar periksa untuk satu alat. Aturan ini menjadi pagar pembatas agar tim tidak membuang upaya untuk mengejar jaminan yang mustahil atau kebiasaan yang usang. Dalam ujian CTFL v4.0, harapkan soal skenario yang menjelaskan keputusan tim nyata lalu menanyakan prinsip yang dicontohkan atau dilanggar.

| # | Prinsip CTFL v4.0.1 | Arti operasional | Kesalahan umum bila diabaikan |
|---|---|---|---|
| 1 | **Pengujian menunjukkan adanya cacat, bukan ketiadaannya** | Pengujian yang lulus menurunkan risiko, tetapi tidak membuktikan kesempurnaan | Menjanjikan "nol bug" kepada pemangku kepentingan setelah rangkaian lulus |
| 2 | **Pengujian menyeluruh tidak mungkin dilakukan** | Menguji setiap kombinasi masukan dan jalur tidak praktis kecuali pada kasus remeh | Menghabiskan berminggu-minggu mendata kombinasi remeh tetapi melewatkan alur berisiko tinggi |
| 3 | **Pengujian dini menghemat waktu dan biaya** | Memulai pengujian statis dan dinamis lebih awal mencegah pengerjaan ulang mahal di hilir | Menunggu hingga pembekuan staging terakhir untuk meninjau persyaratan |
| 4 | **Cacat cenderung mengelompok** | Sebagian kecil modul biasanya memiliki sebagian besar cacat atau menyebabkan sebagian besar kegagalan | Membagi jam pengujian rata antara komponen berisiko rendah dan rapuh |
| 5 | **Pengujian menjadi usang** | Mengulang pengujian identik mengurangi efektivitas dalam menemukan cacat **baru** | Menjalankan paket regresi yang tidak berubah dan berharap bug baru muncul |
| 6 | **Pengujian bergantung pada konteks** | Strategi berubah mengikuti risiko, domain, SDLC, regulasi, dan susunan tim | Menyalin protokol perangkat medis untuk prototipe internal |
| 7 | **Kekeliruan menganggap tidak adanya cacat** | Perangkat lunak tanpa cacat yang sesuai spesifikasi tetap dapat gagal memenuhi kebutuhan pengguna atau tujuan bisnis | Melewatkan validasi karena semua kasus uji persyaratan lulus |

## Menguraikan prinsip 1 sampai 4

### 1. Pengujian menunjukkan adanya cacat, bukan ketiadaannya

Jika rangkaian ParcelFlow melaporkan 42 kegagalan, Anda memiliki bukti kuat bahwa cacat ada. Jika rangkaian melaporkan nol kegagalan, kemungkinan adanya cacat besar yang belum ditemukan **berkurang**, tetapi Anda tetap tidak dapat membuktikan secara matematis bahwa cacat berjumlah nol. Masukan yang belum diuji, kondisi pacu, atau kasus tepi API kurir masih dapat gagal setelah peluncuran. Laporan pengujian yang bertanggung jawab menyampaikan risiko tersisa dan cakupan, bukan kepastian mutlak.

### 2. Pengujian menyeluruh tidak mungkin dilakukan

Bahkan formulir penawaran angkutan sederhana dengan 10 bidang, yaitu berat, dimensi, kode pos asal, kode pos tujuan, kurir, tingkat layanan, nilai asuransi, penanda barang berbahaya, penanda alamat rumah, dan jendela penjemputan, menghasilkan miliaran kombinasi. Mencoba setiap permutasi, urutan waktu, dan keadaan jaringan tidak praktis selain pada contoh buku teks yang sederhana. Sebaliknya, tim memusatkan upaya terbatas menggunakan **teknik pengujian** seperti partisi ekuivalensi, analisis nilai batas, dan tabel keputusan, **prioritas pengujian**, serta **pengujian berbasis risiko** agar skenario berdampak tinggi dijalankan lebih dulu.

### 3. Pengujian dini menghemat waktu dan biaya

Aturan bea cukai yang hilang dan ditemukan dalam sesi penyempurnaan backlog selama 20 menit dapat diklarifikasi dalam hitungan menit. Jika tidak ada yang menemukannya sampai pengujian integrasi sistem, insinyur harus menulis ulang kolom basis data, layanan mikro penetapan harga, layar antarmuka, dokumentasi API, dan kasus pengujian otomatis. Memulai **pengujian statis** seperti tinjauan dan analisis statis serta **pengujian dinamis** seperti pemeriksaan unit dan prototipe awal sesegera mungkin menurunkan biaya kualitas karena cacat awal tidak merambat ke produk kerja turunan.

### 4. Cacat cenderung mengelompok

Riwayat operasional berulang kali menunjukkan **prinsip Pareto**: sebagian kecil modul memiliki sebagian besar cacat atau memicu sebagian besar insiden produksi. Di ParcelFlow, adaptor tarif kurir lama, yang ditambal 19 kali dalam enam bulan oleh empat kontraktor berbeda, secara rutin menghasilkan bug empat kali lebih banyak daripada layar pencarian alamat gudang statis. **Kelompok cacat yang diprediksi**, misalnya kode kompleks, baru direfaktor, atau terhubung erat, dan **kelompok cacat yang diamati**, yaitu titik panas insiden historis, menjadi masukan penting untuk pengujian berbasis risiko.

:::exam-lens Perhatikan perubahan nama prinsip kelima
Dalam panduan CTFL v3.1 yang lebih lama, Prinsip 5 disebut "paradoks pestisida". Dalam **CTFL v4.0.1**, silabus mengganti namanya menjadi **"Pengujian menjadi usang"**. Harapkan redaksi terbaru pada soal dan ingat nuansanya: pengujian yang tidak berubah tetap bernilai untuk pemeriksaan regresi otomatis.
:::

## Menguraikan prinsip 5 sampai 7

### 5. Pengujian menjadi usang

Seperti serangga yang beradaptasi terhadap semprotan kimia yang sama, kode cepat kebal terhadap rangkaian pengujian tetap. Setelah ParcelFlow menjalankan 300 pengujian smoke manual yang persis sama selama 18 bulan, semua bug yang dapat diungkap masukan tersebut mungkin sudah diperbaiki. Mengulang pengujian kata demi kata berhenti menemukan cacat **baru**. Tim mengatasinya dengan meninjau dan memperbarui kasus pengujian secara berkala, mengganti data uji, menambahkan charter eksploratif baru, dan menulis pengujian untuk fitur yang baru diubah serta skenario yang dilaporkan pelanggan.

Ada pengecualian penting: **pengujian regresi otomatis** memang mengulang pengujian yang ada untuk memastikan perubahan kode terbaru tidak merusak fungsi yang sebelumnya berjalan. Jadi, pengulangan tetap bermanfaat jika tujuannya perlindungan regresi, bukan mencari cacat baru.

### 6. Pengujian bergantung pada konteks

Tidak ada rencana pengujian universal yang cocok bagi semua proyek. Pengujian modul kendali penerbangan avionik memerlukan keterlacakan ketat, tinjauan formal, bukti penerimaan regulasi, dan independensi tester tinggi. Pengujian situs mikro pemasaran akhir pekan membutuhkan pemeriksaan responsif yang ringan, validasi tautan, verifikasi analitik, dan pengujian eksploratif cepat. Risiko, aturan kepatuhan, arsitektur, keterampilan tim, anggaran, dan model SDLC membentuk makna "pengujian yang baik" di lingkungan tersebut.

### 7. Kekeliruan menganggap tidak adanya cacat

Bayangkan ParcelFlow memperbaiki setiap cacat yang tercatat di Jira dan lulus 100% kriteria penerimaan dari persyaratan awal. Apakah peluncuran tetap dapat gagal? Ya. Jika persyaratan mengharuskan petugas gudang memindai tiap palet dua kali, bukan sekali, atau melewatkan fitur manifes batch instan milik pesaing, produk berhasil dalam **verifikasi** tetapi gagal dalam **validasi**. Memberikan nilai yang dapat digunakan mengharuskan validasi alur kerja pengguna nyata dan tujuan bisnis, bukan sekadar menurunkan jumlah bug hingga nol.

:::predict Tim perbankan seluler meluncurkan rangkaian unit otomatis berisi 2.500 pengujian yang tetap lulus selama sembilan bulan tanpa satu pun pengujian diedit, meskipun mereka menambahkan transfer internasional instan. Prinsip apa yang menjelaskan mengapa bug transfer baru terus masuk ke produksi?
**Pengujian menjadi usang** (Prinsip 5). Rangkaian 2.500 pengujian yang ada melindungi fitur lama dari regresi, tetapi tidak pernah diperluas atau diperbarui dengan data dan skenario baru untuk transfer internasional. Karena itu rangkaian tersebut tidak dapat mendeteksi cacat baru di area itu.
:::

:::warning Prinsip 4 adalah sinyal risiko, bukan alasan untuk mengabaikan semua hal lain
Memusatkan cakupan tambahan pada modul rawan cacat adalah manajemen risiko yang baik. Namun, mengabaikan sepenuhnya modul dengan sedikit cacat tetap dapat melewatkan bug parah jika refaktor baru saja mengubahnya. Seimbangkan kembali upaya setelah perubahan kode atau pergeseran insiden.
:::

## Lab interaktif: menyelesaikan rapat rilis ParcelFlow

Ikuti tiga dilema rilis nyata dari rapat harian ParcelFlow dan pilih respons yang sejalan dengan prinsip pengujian CTFL v4.0.1.

```oca-lab
{
  "id": "ctfl-l-1-3-principles",
  "type": "branch",
  "title": "Dilema rilis ParcelFlow: menerapkan tujuh prinsip",
  "prompt": "Buat keputusan rilis dan strategi pengujian yang menghormati tujuh prinsip pengujian CTFL v4.0.1.",
  "trademark": "ISTQB adalah merek dagang terdaftar milik International Software Testing Qualifications Board. OpenCert Academy independen dan tidak berafiliasi dengan atau didukung oleh ISTQB.",
  "start": "d1",
  "nodes": {
    "d1": {
      "prompt": "Seorang VP meminta tim menjamin 'tidak ada cacat di seluruh mesin penetapan harga angkutan' sebelum peluncuran Jumat. Bagaimana Anda sebaiknya merespons?",
      "choices": [
        {
          "label": "Jalankan setiap kemungkinan kombinasi masukan pada semua kurir sampai secara niscaya tidak ada cacat tersisa",
          "verdict": "avoid",
          "outcome": "Melanggar Prinsip 1 dan 2",
          "explain": "Pengujian menyeluruh tidak mungkin untuk sistem nontrivial, dan pengujian tidak dapat membuktikan bahwa cacat sama sekali tidak ada."
        },
        {
          "label": "Laporkan cakupan saat ini, risiko terbuka yang diketahui, dan risiko residual menggunakan prioritas berbasis risiko alih-alih menjanjikan nol bug",
          "next": "d2",
          "verdict": "best",
          "outcome": "Mematuhi Prinsip 1 dan 2",
          "explain": "Pengujian menunjukkan adanya cacat dan menurunkan kemungkinan risiko, sedangkan pengujian berbasis risiko memusatkan upaya terbatas pada area dengan dampak kegagalan terbesar."
        }
      ]
    },
    "d2": {
      "prompt": "Adaptor tarif kurir lama menghasilkan 62% bug produksi kuartal lalu, sedangkan tabel zona pos statis menghasilkan 2%. Sementara itu, paket smoke manual tidak berubah selama 18 bulan. Penyesuaian apa yang paling membantu?",
      "choices": [
        {
          "label": "Pertahankan paket smoke yang persis sama dan bagi jam pengujian 50/50 untuk kedua modul demi keadilan",
          "verdict": "avoid",
          "outcome": "Mengabaikan Prinsip 4 dan 5",
          "explain": "Upaya yang sama rata mengabaikan pengelompokan cacat, dan menjalankan paket manual yang tidak berubah berulang kali mengalami keusangan dalam menemukan cacat baru."
        },
        {
          "label": "Alokasikan upaya berbasis risiko yang lebih dalam ke adaptor tarif kurir, terus jalankan pemeriksaan regresi otomatis, lalu tambahkan pengujian baru dan charter eksploratif",
          "next": "d3",
          "verdict": "best",
          "outcome": "Mematuhi Prinsip 4 dan 5",
          "explain": "Pengelompokan cacat mengarahkan perhatian ekstra ke modul rapuh, sedangkan data pengujian yang diperbarui dan charter baru mengatasi keusangan tanpa kehilangan nilai regresi otomatis."
        }
      ]
    },
    "d3": {
      "prompt": "Pelacak cacat menunjukkan nol bug terbuka terhadap spesifikasi tertulis, tetapi petugas gudang pilot melaporkan bahwa layar label menggandakan waktu pemindaian per palet. Bagaimana pimpinan sebaiknya menilai kesiapan rilis?",
      "choices": [
        {
          "label": "Segera luncurkan karena tidak adanya cacat spesifikasi yang terverifikasi menjamin keberhasilan bisnis",
          "verdict": "avoid",
          "outcome": "Terjebak pada Prinsip 7, kekeliruan menganggap tidak adanya cacat",
          "explain": "Memperbaiki setiap cacat terhadap spesifikasi tertulis tidak dapat menyelamatkan rilis yang memperlambat pengguna nyata atau melewatkan sasaran operasional."
        },
        {
          "label": "Tunda dan adakan sesi validasi dengan operator gudang untuk menilai kecocokan alur kerja, lalu sesuaikan persyaratan sebelum peluncuran penuh",
          "verdict": "best",
          "outcome": "Menghindari Prinsip 7 melalui validasi",
          "explain": "Verifikasi memeriksa kesesuaian dengan spesifikasi; validasi memastikan alur kerja yang dibangun benar-benar mendukung kebutuhan pemangku kepentingan dan harapan persaingan."
        }
      ]
    }
  }
}
```

## Menggunakan prinsip sebagai pemeriksaan kewajaran saat merencanakan

Jika rencana proyek terdengar mencurigakan, periksa dengan tujuh prinsip sebelum menyetujuinya. Janji kesempurnaan bertentangan dengan Prinsip 1. Tuntutan menguji "setiap kombinasi" bertentangan dengan Prinsip 2. Tinjauan yang terlambat bertentangan dengan Prinsip 3. Anggaran pengujian seragam untuk basis kode yang tidak seragam mengabaikan Prinsip 4. Rangkaian manual yang mandek bertentangan dengan Prinsip 5. Kewajiban memakai templat kaku untuk produk yang tidak terkait mengabaikan Prinsip 6. Merayakan daftar bug kosong tanpa validasi pengguna membuka jalan bagi Prinsip 7. Gunakan tujuh prinsip sebagai lensa diagnosis cepat dalam perencanaan sprint, tinjauan strategi pengujian, dan persetujuan rilis.
