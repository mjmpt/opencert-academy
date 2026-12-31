---
id: ctfl-l-5.1b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: id
title: "Teknik estimasi, prioritas pengujian, piramida pengujian, dan kuadran pengujian"
summary: "Hitung upaya pengujian menggunakan rasio, ekstrapolasi, Wideband Delphi, dan estimasi PERT tiga titik; prioritaskan rangkaian uji menurut risiko, cakupan, dan kebutuhan; serta terapkan piramida dan kuadran pengujian."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Google SRE Book: Testing for Reliability"
    checked: '2026-12-30'
    expect: ["unit test", "integration test", "system test", "regression"]
  - url: https://agilemanifesto.org/principles.html
    title: "Principles behind the Agile Manifesto"
    checked: '2026-12-30'
    expect: ["continuous delivery", "changing requirements", "regular intervals"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Memperkirakan dan mengurutkan QA untuk rilis pengoptimal rute logistik
Sebuah perusahaan angkutan menyiapkan rilis besar platform pengoptimal rute pengiriman. Manajemen menanyakan dua hal mendesak: berapa jam-orang penguji yang diperlukan, dan pengujian mana yang dijalankan lebih dulu jika jendela rilis dipotong separuh? Data historis menunjukkan rilis sebelumnya memakai 2 jam pengujian untuk setiap 3 jam pengembangan, sementara engineer senior berbeda pendapat tajam tentang lamanya verifikasi mesin rute bahan berbahaya yang baru. Gabungan teknik estimasi terstruktur, aturan prioritas eksplisit, piramida pengujian, dan kuadran pengujian memberi pemangku kepentingan angka realistis dan urutan eksekusi yang dapat dipertanggungjawabkan.
:::

## Memperkirakan upaya pengujian secara akurat dengan empat teknik

**Estimasi upaya pengujian** memprediksi jumlah pekerjaan pengujian yang diperlukan untuk mencapai tujuan proyek atau rilis (FL-5.1.4, K3). Setiap estimasi bergantung pada asumsi dan mengandung ketidakpastian, jadi asumsi selalu disampaikan bersama angka. Aturan praktis yang meningkatkan akurasi: **tugas kecil lebih mudah diperkirakan daripada tugas besar**. Uraikan inisiatif luas ("uji ulang penagihan") menjadi tugas pengujian konkret yang lebih kecil sebelum menetapkan jam.

ISTQB CTFL v4.0 mencakup empat teknik estimasi dalam kategori **berbasis metrik** (data historis atau teramati) dan **berbasis ahli** (pengalaman manusia):

| Teknik | Kategori | Cara kerja | Contoh terhitung |
|---|---|---|---|
| **Rasio** | Berbasis metrik | Menurunkan rasio baku dari proyek internal terdahulu (sumber paling andal), lalu mengalikannya dengan estimasi yang diketahui untuk proyek baru. | Rasio pengembangan terhadap pengujian historis `3:2`. Jika pengembangan memerlukan 600 hari-orang, estimasi pengujian `600*(2/3)=400` hari-orang. |
| **Ekstrapolasi** | Berbasis metrik | Mengumpulkan pengukuran awal dalam *proyek saat ini* lalu memproyeksikan sisa upaya secara matematis. Cocok untuk SDLC iteratif. | Pengujian memerlukan 38, 42, dan 40 jam pada tiga sprint terakhir. Estimasi sprint berikutnya adalah rata-rata: `(38+42+40)/3=40` jam. |
| **Wideband Delphi** | Berbasis ahli | Teknik konsensus iteratif: ahli memperkirakan secara mandiri, membagikan hasil, membahas pencilan di luar batas yang disepakati, lalu memperkirakan ulang secara mandiri hingga tercapai konsensus. **Planning Poker** adalah varian populer berbasis kartu Agile. | Lima penguji memperkirakan migrasi keamanan secara terpisah (`4, 6, 8, 8, 21` jam). Setelah membahas kebutuhan penyiapan uji penetrasi tambahan, putaran anonim kedua mencapai `13` jam. |
| **Estimasi tiga titik (PERT)** | Berbasis ahli | Mengumpulkan tiga angka per tugas: optimistis (`a`), paling mungkin (`m`), dan pesimistis (`b`). Menghitung rata-rata berbobot `E=(a+4*m+b)/6` dan simpangan baku `SD=(b-a)/6`. | Untuk `a=6`, `m=9`, `b=18` jam: `E=(6+4*9+18)/6=10` jam, `SD=(18-6)/6=2` jam, dilaporkan `10±2` jam-orang (`8` sampai `12`). |

Ingat bahwa **simpangan baku (`SD`)** adalah keunggulan khas estimasi tiga titik. Berbeda dari angka tunggal, `SD=(b-a)/6` memberi tahu pemangku kepentingan lebar rentang ketidakpastian. Dua tugas dapat memiliki estimasi harapan sama (`E=10` jam), tetapi tugas dengan `a=8, m=10, b=12` (`SD=0.67`) jauh lebih dapat diprediksi daripada tugas dengan `a=2, m=8, b=26` (`SD=4`).

:::predict Misalkan tugas pengujian migrasi memiliki estimasi `a=5`, `m=8`, dan `b=23` jam-orang. Berapa upaya yang diharapkan `E` dan galat pengukuran `SD`?
`E=(5+4*8+23)/6=60/6=10` jam-orang, dan `SD=(23-5)/6=18/6=3` jam-orang. Laporkan sebagai `10±3` jam-orang (`7` sampai `13`). Estimasi pesimistis yang condong menaikkan `E` (`10`) di atas nilai paling mungkin (`8`).
:::

## Lab praktik: perbaiki estimator PERT tiga titik dalam Python

Lengkapi `pert_expected` dan `pert_sd` di `estimate_pert.py` menggunakan rumus rata-rata aritmetika berbobot dan simpangan baku CTFL v4.0. Klik **Run & Check** untuk memverifikasi keluaran pada dua kasus estimasi.

```oca-lab
{
  "id": "ctfl-l-5-1b-pert-lab",
  "type": "code",
  "lang": "python",
  "file": "estimate_pert.py",
  "title": "Hitung upaya PERT tiga titik dan simpangan baku",
  "prompt": "Ubah pert_expected agar menghitung (a+4*m+b)/6 dan pert_sd agar menghitung (b-a)/6 sehingga kedua kasus uji mencetak hasil bilangan bulat yang diharapkan.",
  "trademark": "ISTQB adalah merek dagang terdaftar dari International Software Testing Qualifications Board. OpenCert Academy independen dan tidak berafiliasi dengan atau didukung oleh ISTQB.",
  "hint": "Gunakan (a+4*m+b)/6 di pert_expected dan (b-a)/6 di pert_sd. Pertahankan int(...) pada nilai yang dikembalikan.",
  "starter": "def pert_expected(a, m, b):\n    # TODO: replace unweighted average with (a+4*m+b)/6\n    e = (a+m+b)/3\n    return int(e)\n\ndef pert_sd(a, b):\n    # TODO: replace /3 with /6 for standard deviation\n    sd = (b-a)/3\n    return int(sd)\n\nprint(pert_expected(6, 9, 18), pert_sd(6, 18), pert_expected(4, 10, 28), pert_sd(4, 28))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Ganti kedua perhitungan TODO dengan rumus rata-rata berbobot PERT dan simpangan baku."
    }
  ],
  "tests": [
    {
      "name": "Menghitung rata-rata dan SD PERT berbobot dengan akurat",
      "mustMatch": "4\\s*\\*\\s*m",
      "expectOutput": "10 2 12 4",
      "okMsg": "Kasus 1 (E=10, SD=2) dan Kasus 2 (E=12, SD=4) sesuai dengan rumus PERT.",
      "failMsg": "Keluaran yang diharapkan '10 2 12 4'. Periksa (a+4*m+b)/6 dan (b-a)/6."
    },
    {
      "name": "Membagi (b-a) dengan 6 untuk simpangan baku",
      "mustMatch": "\\(\\s*b\\s*-\\s*a\\s*\\)\\s*/\\s*6",
      "okMsg": "Rumus simpangan baku sesuai dengan SD=(b-a)/6.",
      "failMsg": "Gunakan (b-a)/6 di dalam pert_sd."
    }
  ]
}
```

## Memprioritaskan kasus uji saat waktu terbatas

Setelah kasus dan prosedur disusun menjadi rangkaian uji, tim harus memilih urutan eksekusi (FL-5.1.5, K3). Tiga strategi umum:

1. **Prioritas berbasis risiko:** menjalankan kasus uji yang mencakup tingkat risiko tertinggi terlebih dahulu berdasarkan analisis risiko produk. Dalam aplikasi logistik, uji pembatasan terowongan untuk bahan berbahaya dijalankan sebelum pemeriksaan warna pin peta.
2. **Prioritas berbasis cakupan:** mengurutkan kasus menurut jumlah cakupan, misalnya cakupan pernyataan atau cabang, yang dihasilkan tiap kasus. Varian yang disempurnakan, **prioritas cakupan tambahan**, memilih kasus dengan cakupan total terbesar terlebih dahulu, lalu memilih kasus berikutnya yang menambah paling banyak baris atau cabang yang sebelumnya belum tercakup.
3. **Prioritas berbasis kebutuhan:** mengikuti prioritas kebutuhan yang ditetapkan pemangku kepentingan bisnis, menjalankan kasus yang terhubung ke kebutuhan penting misi sebelum penyempurnaan bernilai lebih rendah.

Jadwal nyata memberi dua **kendala pengesamping** pada urutan prioritas murni:

- **Ketergantungan:** Jika kasus berprioritas tinggi bergantung pada kasus berprioritas lebih rendah (misalnya persetujuan pengiriman membutuhkan akun pengangkut yang valid), prasyarat berprioritas rendah harus dijalankan lebih dahulu.
- **Ketersediaan sumber daya:** Jika lingkungan khusus, perangkat keras, atau ahli bidang hanya tersedia Selasa pagi, kasus terkait dijalankan pada jendela itu terlepas dari peringkat murninya.

## Piramida pengujian: menyeimbangkan kecepatan, isolasi, dan cakupan

**Piramida pengujian** (awalnya dipopulerkan Mike Cohn) membantu mengalokasikan upaya otomatisasi pada lapisan dengan granularitas berbeda (FL-5.1.6, K1):

- **Lapisan bawah (uji unit/komponen):** pemeriksaan kecil, terisolasi, cepat untuk satu fungsi, kelas, atau modul. Karena tiap uji mencakup bagian sempit, tim membuat **banyak** pengujian dan menjalankannya pada setiap commit dalam hitungan detik.
- **Lapisan tengah (integrasi layanan/komponen/uji API):** kecepatan dan cakupan sedang untuk memeriksa kontrak serta logika bisnis lintas layanan atau basis data tanpa mengendalikan browser grafis penuh.
- **Lapisan atas (UI/ujung-ke-ujung):** pemeriksaan besar, lambat, dengan isolasi rendah yang menelusuri sistem seperti pengguna akhir. Karena tiap uji ujung-ke-ujung mencakup fungsi luas dan cenderung lebih rapuh, jumlahnya **sedikit** dan berfokus pada alur inti.

Saat naik dari dasar ke puncak, **granularitas turun**, **isolasi turun** (lebih banyak ketergantungan eksternal dapat menggagalkan eksekusi), dan **waktu eksekusi naik**. Membalik piramida menjadi "kerucut es krim" yang berat pada pemeriksaan UI lambat menunda umpan balik dan menaikkan biaya pemeliharaan.

## Kuadran pengujian: memetakan jenis uji Agile menurut tujuan

Diajukan Brian Marick dan dipopulerkan Lisa Crispin serta Janet Gregory, **kuadran pengujian** membantu tim Agile memetakan tingkat dan jenis pengujian pada dua sumbu (FL-5.1.7, K2): apakah uji **berorientasi teknologi** atau **berorientasi bisnis**, serta apakah uji **mendukung tim** (mengarahkan pengembangan) atau **mengkritisi produk** (menilai perilaku selesai terhadap harapan).

| Kuadran | Orientasi dan tujuan | Tingkat dan jenis uji umum | Kecenderungan otomatisasi |
|---|---|---|---|
| **Q1** | **Berorientasi teknologi**, **mendukung tim** | Uji komponen (unit) dan integrasi komponen | Sebaiknya diotomatisasi dan langsung masuk CI |
| **Q2** | **Berorientasi bisnis**, **mendukung tim** | Uji fungsional, contoh, uji user story, prototipe UX, uji API, simulasi (verifikasi kriteria penerimaan) | Otomatis atau manual sesuai konteks |
| **Q3** | **Berorientasi bisnis**, **mengkritisi produk** | Pengujian eksploratori, kegunaan, penerimaan pengguna (UAT) | Berorientasi pengguna dan sering manual |
| **Q4** | **Berorientasi teknologi**, **mengkritisi produk** | Smoke test dan uji nonfungsional *kecuali* kegunaan (kinerja, beban, keamanan, keandalan, portabilitas) | Sering diotomatisasi dengan alat khusus |

Catatan ujian klasik antara Q3 dan Q4: **uji kegunaan ada di Q3** (kritik berorientasi bisnis yang memerlukan sudut pandang manusia), sedangkan **uji nonfungsional lainnya** (beban, keamanan, stres, kompatibilitas) ada di **Q4** (kritik berorientasi teknologi).

:::warning Label kuadran menjelaskan tujuan, bukan urutan daftar periksa yang kaku
Tim tidak harus menyelesaikan seluruh Q1 lalu beralih berurutan ke Q2, Q3, dan Q4. Squad Agile menjalankan pemeriksaan Q1 dan Q2 terus-menerus saat membangun story, mengeksplorasi kegunaan Q3 saat bagian produk siap digunakan, dan menjalankan smoke test serta pemeriksaan nonfungsional Q4 secara berkala di pipeline CI dan staging.
:::

:::exam-lens Hal yang sering ditanyakan CTFL v4.0 pada Bagian 5.1.4 sampai 5.1.7
Harapkan setidaknya satu **perhitungan K3** tentang PERT tiga titik (`E=(a+4*m+b)/6` dan `SD=(b-a)/6`) atau rasio/ekstrapolasi. Untuk **prioritas (K3)**, mungkin ada tabel mini kasus uji dengan kendala risiko/cakupan/ketergantungan, lalu diminta urutan eksekusi sah yang mematuhi prasyarat. Pada **piramida pengujian**, kaitkan lapisan lebih tinggi dengan *isolasi lebih rendah, granularitas lebih rendah, eksekusi lebih lambat, dan jumlah uji lebih sedikit*. Pada **kuadran**, ingat **Q1 = teknologi/dukungan**, **Q2 = bisnis/dukungan**, **Q3 = bisnis/kritik (termasuk kegunaan)**, dan **Q4 = teknologi/kritik (smoke dan nonfungsional selain kegunaan)**.
:::
