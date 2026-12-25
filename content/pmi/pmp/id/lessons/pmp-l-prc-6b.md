---
id: pmp-l-prc-6b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-6]
lang: id
title: "Merencanakan dan mengelola keuangan: mengendalikan belanja dan memprakirakan"
summary: "Memantau varians keuangan, bekerja bersama tata kelola, dan memprakirakan biaya akhir menggunakan earned value."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/blog/earned-value-management
    title: "Earned Value Management: Reading the Numbers (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at completion (EAC)", "Cost Performance Index (CPI)"]
  - url: https://www.pmi.org/learning/library/make-earned-value-work-project-6001
    title: "How to make earned value work on your project (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at Completion (EAC)", "To Complete Performance Index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Skenario proyek
Delapan belas bulan memasuki proyek laboratorium, pelaporan bulanan menunjukkan masalah. Pekerjaan yang diselesaikan hingga saat ini direncanakan berbiaya 100.000 pada periode ini, menghasilkan earned value sebesar 85.000, sementara 95.000 telah dibelanjakan. Total budget at completion adalah 400.000 untuk lingkup yang diukur. Risiko kondisi tanah terwujud dan harga peralatan bergerak. Komite keuangan menanyakan apakah proyek membutuhkan tambahan dana, siapa yang berwenang melepaskannya, dan apakah kinerja saat ini akan pulih atau harus diprakirakan secara jujur. Manajer proyek harus memantau varians melalui tata kelola, mengelola cadangan sesuai aturannya, dan menyajikan prakiraan yang dapat langsung ditindaklanjuti komite.
:::

## Mengendalikan belanja dan memprakirakan penyelesaian

### Analisis varians memisahkan efek biaya, jadwal, dan lingkup

**Analisis varians memisahkan efek biaya, jadwal, dan lingkup**: Memantau variasi keuangan dimulai dengan menguraikan varians ke penyebabnya. Cost variance (CV) membandingkan earned value dengan actual cost: 85.000 dihasilkan dikurangi 95.000 dibelanjakan memberi negatif 10.000, artinya pekerjaan yang dituntaskan berbiaya lebih mahal daripada nilai yang dihasilkan. Schedule variance (SV) membandingkan earned dengan planned: 85.000 dikurangi 100.000 memberi negatif 15.000, artinya lebih sedikit pekerjaan yang selesai dibanding rencana. Kedua varians menceritakan kisah yang berbeda. Belanja berlebih dengan capaian penuh menandakan masalah harga atau efisiensi. Belanja rendah dengan capaian rendah menandakan keterlambatan. Di sini keduanya negatif, menandakan masalah tanah memperlambat kerja sekaligus menambah biaya, penyebab majemuk yang memerlukan respons berbeda untuk pemulihan biaya dan pemulihan jadwal. Melaporkan satu angka merah gabungan menyembunyikan tuas mana yang harus ditarik.

Nilailah analisis varians dengan memeriksa apakah varians biaya dan jadwal dihitung terpisah beserta penyebutan penyebabnya.

### Indeks mengubah varians menjadi sinyal kinerja yang sebanding

**Indeks mengubah varians menjadi sinyal kinerja yang sebanding**: Cost performance index (CPI) membagi earned value dengan actual cost: 85.000 dibagi 95.000 sama dengan sekitar 0,8947 (atau 0,895), sehingga setiap unit belanja menghasilkan sekitar 0,89 nilai terencana. Schedule performance index (SPI) membagi earned dengan planned: 85.000 dibagi 100.000 sama dengan 0,850. Indeks di bawah satu mengonfirmasi kisah varians dalam bentuk rasio yang mudah dibandingkan lintas periode dan paket. Tren sama pentingnya dengan level: tiga bulan CPI mendekati 0,89 membentuk pola yang kecil kemungkinannya membaik sendiri tanpa intervensi, membenarkan prakiraan berbasis efisiensi saat ini alih-alih berharap angka berbalik sendiri. Tata kelola menerima indeks beserta penyebab varians, sehingga komite melihat tingkat kinerja maupun alasan di baliknya.

Nilailah pelaporan indeks dengan memeriksa apakah CPI dan SPI dihitung, dilacak trennya, dan dijelaskan beserta penyebabnya.

### Prakiraan menerapkan kinerja secara jujur ke sisa pekerjaan

**Prakiraan menerapkan kinerja secara jujur ke sisa pekerjaan**: Mengestimasi biaya akhir memproyeksikan efisiensi saat ini ke sisa pekerjaan. Estimate at completion (EAC) memakai indeks biaya adalah budget at completion dibagi CPI: 400.000 dibagi (85.000 / 95.000) sama dengan sekitar 447.059. Estimate to complete (ETC) adalah prakiraan tersebut dikurangi belanja hingga saat ini: 447.059 dikurangi 95.000 menghasilkan sekitar 352.059. Variance at completion (VAC) adalah 400.000 dikurangi 447.059, sekitar negatif 47.059, yaitu perkiraan pembengkakan biaya pada efisiensi saat ini. Prakiraan menyatakan asumsinya secara terus terang: pekerjaan mendatang berjalan pada efisiensi biaya yang sudah terbukti. Jika risiko tanah telah berakhir dan sisa pekerjaan memiliki profil biaya berbeda, susun estimate to complete (ETC) bottom-up terdokumentasi lalu hitung EAC sebagai actual cost ditambah ETC tersebut. Untuk kasus ini, membagi BAC dengan CPI tak dibulatkan (85.000 / 95.000 ≈ 0,8947) menghasilkan EAC sekitar $447.059, lalu mengurangkan AC dari EAC memberi ETC sekitar $352.059, dan VAC sekitar −$47.059. Skenario berbasis kinerja itu mengasumsikan pekerjaan mendatang terus berlangsung pada CPI teramati. Alternatif bottom-up harus memberi harga sisa lingkup disetujui, pesanan pembelian terbuka, eskalasi, pengujian, dan penutupan. Bandingkan kedua metode dan jelaskan mengapa salah satunya lebih mewakili sisa pekerjaan. Setiap perubahan baseline tetap membutuhkan persetujuan melalui pengendalian perubahan.

Nilailah prakiraan dengan memeriksa apakah EAC, ETC, dan VAC dihitung beserta asumsi efisiensi yang dinyatakan.

### Cadangan dan tata kelola mengubah prakiraan menjadi keputusan

**Cadangan dan tata kelola mengubah prakiraan menjadi keputusan**: Dipantau melalui tata kelola, prakiraan memicu keputusan pelepasan cadangan sesuai aturan. Risiko tanah berharga menarik cadangan kontinjensi ($420k yang dipegang di dalam baseline $6,2 juta) yang memang disiapkan untuk tujuan tersebut, dilepaskan oleh dewan proyek dengan catatan varians terlampir. Sisa perkiraan pembengkakan di luar kontinjensi menjadi pertanyaan cadangan manajemen ($250k yang dipegang terpisah di luar baseline) bagi komite keuangan, atau keputusan pengurangan lingkup serta pembiayaan ulang. Manajer proyek menyajikan indeks, prakiraan, saldo cadangan, dan opsi secara bersama: danai pembengkakan, kurangi lingkup peralatan, atau urutkan ulang guna memulihkan efisiensi. Pengendalian keuangan berakhir pada keputusan bertata kelola, bukan grafik merah yang diedarkan tanpa konsekuensi. Penutupan itulah yang membedakan mengelola keuangan dari sekadar melaporkannya.

Nilailah penutupan dengan memeriksa apakah pelepasan cadangan dan keputusan pendanaan dicatat terhadap prakiraan yang memicunya.


## Menafsirkan varians dengan earned value

Paparkan varians laboratorium, indeks, prakiraan, dan keputusan pelepasan cadangan kepada komite keuangan.

1. Hitung varians biaya dan jadwal secara terpisah untuk periode tersebut serta namai penyebab majemuknya.
2. Hitung CPI dan SPI, lacak trennya selama tiga bulan, dan lampirkan penyebabnya ke paket komite.
3. Prakirakan EAC, ETC, dan VAC berdasarkan efisiensi saat ini, sambil menyatakan asumsi dalam makalah.
4. Sajikan saldo cadangan kontinjensi dan cadangan manajemen beserta aturan pelepasannya di samping prakiraan.
5. Tawarkan opsi bertata kelola: pelepasan cadangan, pengurangan lingkup, pengurutan ulang demi efisiensi, atau pembiayaan ulang, masing-masing berbiaya jelas.
6. Catat keputusan komite lalu perbarui baseline dan rencana pelacakan sesuai keputusan tersebut.

```text
Paket komite keuangan (kutipan bulan ke-18)
PV 100000, EV 85000, AC 95000, BAC 400000
CV -10000 (85000-95000), SV -15000 (85000-100000)
CPI 85000/95000 = 0.895, SPI 85000/100000 = 0.850
EAC 400000/(85000/95000) ≈ 447059, ETC 352059, VAC -47059
Keputusan yang diminta: lepaskan contingency untuk risiko tanah, komite memutuskan sisa kebutuhan
```

Paket tersebut memberi komite aritmetika yang dapat diaudit dalam hitungan menit. Varians terpisah memperlihatkan masalah tanah memperlambat sekaligus menambah biaya, yang mengarah ke pemulihan konkret alih-alih imbauan umum. Prakiraan pada efisiensi terbukti tetap jujur sekaligus memberi ruang bagi komite menimbang apakah sisa risiko membenarkan asumsi gabungan. Saldo cadangan di samping prakiraan mengubah keputusan menjadi tata kelola: kontinjensi bagi risiko berharga yang benar-benar terjadi, pertimbangan komite untuk sisanya.

| Sinyal | Nilai | Arti |
|---|---|---|
| Cost variance | -10.000 | Nilai dihasilkan lebih kecil daripada belanja |
| CPI | 0,8947 (≈ 0,895) | Di bawah 1, biaya tidak efisien |
| Prakiraan pembengkakan | Sekitar 47.059 | VAC pada efisiensi saat ini |

## Kesalahan umum yang perlu dihindari

- **Satu angka merah gabungan.** Varians tak terbedakan menyembunyikan apakah harus memperbaiki biaya, jadwal, atau keduanya.
- **Merata-ratakan tren hingga hilang.** Indeks satu bulan tanpa tren mengundang prakiraan berbasis harapan.
- **Memprakirakan pada efisiensi terencana.** Mengasumsikan pemulihan instan mengecilkan pembengkakan sampai cadangan habis.
- **Cadangan dibelanjakan secara informal.** Pelepasan dana tanpa catatan tata kelola merusak logika cadangan.
- **Melapor tanpa keputusan.** Grafik merah yang diedarkan tanpa opsi hanya membuang rapat komite.

```oca-walkthrough
{
  "id": "pmp-l-prc-6b-evm-control",
  "mode": "flow",
  "platform": "PMI Financial Control",
  "title": "Siklus pelacakan earned value dan prakiraan biaya",
  "caption": "Membandingkan kinerja terencana, dihasilkan, dan aktual untuk memprakirakan total biaya proyek.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "base",
      "label": "Baseline Biaya",
      "sub": "PV & BAC"
    },
    {
      "id": "ev",
      "label": "Ukur Pekerjaan",
      "sub": "EV vs AC"
    },
    {
      "id": "var",
      "label": "Rasio Varians",
      "sub": "CPI & SPI"
    },
    {
      "id": "fc",
      "label": "Prakiraan & Tindak",
      "sub": "EAC, VAC & perubahan"
    }
  ],
  "steps": [
    {
      "label": "1. Baseline Anggaran",
      "note": "Lacak Planned Value (PV) bertahap waktu yang menjumlah ke Budget at Completion (BAC).",
      "activeNodes": [
        "base"
      ]
    },
    {
      "label": "2. Rekam Realisasi",
      "note": "Bandingkan Earned Value (EV dari pekerjaan selesai) terhadap Actual Cost (AC) yang dibayarkan.",
      "activeNodes": [
        "ev"
      ]
    },
    {
      "label": "3. Analisis Indeks",
      "note": "CPI = EV/AC (< 1 berarti melebihi anggaran); SPI = EV/PV (< 1 berarti tertinggal jadwal).",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "4. Prakirakan Ulang",
      "note": "Hitung Estimate at Completion (EAC) dan ajukan tindakan korektif sebelum cadangan habis.",
      "activeNodes": [
        "fc"
      ]
    }
  ]
}
```

:::predict Di tengah proyek, `EV = $400k`, `AC = $500k`, dan `PV = $400k`. Apa yang ditunjukkan `CPI` dan `SPI`?
`CPI = EV / AC = 0,80` (melebihi anggaran: menghasilkan nilai \$0,80 per \$1,00 yang dibelanjakan) dan `SPI = EV / PV = 1,00` (tepat jadwal). Fokuskan tindakan korektif pada efisiensi biaya dan segera hitung ulang prakiraan **EAC**.
:::

:::warning Jangan berasumsi pembengkakan biaya awal membaik sendiri
CPI kumulatif yang rendah adalah sinyal peringatan, bukan aturan universal tentang kapan kinerja akan pulih. Artikel pustaka PMI membahas pengamatan historis mengenai stabilisasi CPI kumulatif, tetapi pengamatan tersebut tidak membuktikan laboratorium ini akan mengikuti pola yang sama. Bandingkan beberapa periode status yang konsisten, verifikasi batas potong biaya, dan periksa sisa pekerjaan sebelum memilih prakiraan. Satu faktur penggalian satu kali dapat menekan satu periode; inefisiensi tenaga kerja berulang di berbagai paket kerja sebanding mendukung kesimpulan yang berbeda.
:::

### Memadukan earned value dengan realitas operasional

Metrik kuantitatif seperti `CPI`, `SPI`, dan `EAC` menandai varians dengan cepat, namun angka saja tidak pernah menjelaskan akar penyebab. Padukan tren varians langsung dengan wawasan tim, status pemasok, dan log lingkup sebelum memilih tindakan korektif agar intervensi mengatasi sumbatan nyata alih-alih menutupi gejala.

Saat mengevaluasi opsi skenario, kenali terlebih dahulu apakah tim bekerja dalam lingkungan prediktif, adaptif, atau hybrid dan ambang tata kelola mana yang berlaku. Berikutnya, bandingkan tiap kandidat tindakan terhadap baseline terdokumentasi, kesepakatan pemangku kepentingan, serta bukti kinerja terverifikasi agar Anda memilih langkah proaktif dan etis yang melindungi nilai alih-alih menambal gejala sementara. Dokumentasikan keputusan akhir, pemilik akuntabel, dan tanggal tinjauan lanjutan di dalam artefak proyek yang tepat.

:::exam-lens Apa yang diuji ECO Juli 2026
- Menguraikan varians menjadi efek biaya dan jadwal lengkap dengan penyebabnya.
- Menghitung dan melacak tren CPI serta SPI disertai penjelasan bagi tata kelola.
- Memprakirakan EAC, ETC, dan VAC di atas asumsi efisiensi yang dinyatakan.
- Menyalurkan pelepasan cadangan dan pilihan pendanaan melalui tata kelola secara tercatat.
:::


## Catatan sumber

[Ringkasan earned value terkini milik PMI](https://www.pmi.org/blog/earned-value-management) mendefinisikan ukuran-ukuran umum dan menyajikan EAC sebagai proyeksi efisiensi saat ini. [Artikel praktik earned value PMI](https://www.pmi.org/learning/library/make-earned-value-work-project-6001) membahas pengukuran kemajuan, asumsi prakiraan, dan pengamatan CPI historis. Perlakukan pengamatan historis sebagai konteks penyelidikan, bukan jaminan bagi proyek ini.
