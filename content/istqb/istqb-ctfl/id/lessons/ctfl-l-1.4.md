---
id: ctfl-l-1.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.4]
lang: id
title: "Aktivitas proses pengujian, testware, keterlacakan, dan peran inti pengujian"
summary: "Menghubungkan tujuh aktivitas inti pengujian, menyesuaikan proses pengujian dengan konteks proyek, mengatur produk kerja testware, mempertahankan keterlacakan dua arah, serta membedakan manajemen pengujian dari peran pengujian."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Traceability (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - traceability
      - requirements
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration Management (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - configuration management
      - control
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest: Unit testing framework (Python Documentation)"
    checked: '2026-12-30'
    expect:
      - test fixture
      - test case
      - test suite
      - test runner
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Peluncuran langganan multiregion di CloudNote
CloudNote meluncurkan penagihan bertingkat untuk perusahaan di Amerika Utara dan Uni Eropa. Empat regu berkontribusi secara bersamaan: backend penagihan, antarmuka web admin, identitas SSO, dan pembuatan PDF faktur. Di tengah siklus rilis, aturan pembebasan pajak berubah di Jira, tetapi tak seorang pun tahu rangkaian pengujian otomatis mana yang mencakup aturan itu, fixture staging mana yang masih valid, atau apakah pimpinan pengujian atau SDET senior bertanggung jawab memperbarui kriteria keluar dan melaporkan risiko residual. Proses pengujian yang dapat diulang dengan testware dan keterlacakan yang jelas mengubah kekacauan itu menjadi pelaksanaan rilis yang terprediksi.
:::

## Tujuh aktivitas inti pengujian

Pengujian sangat bervariasi menurut domain dan siklus hidup, tetapi kebanyakan proses pengujian matang mengatur pekerjaan menjadi **tujuh kelompok aktivitas pengujian utama**. Diagram sering menampilkannya berurutan, tetapi di tim penyampaian nyata aktivitas berjalan **secara iteratif dan paralel**. Misalnya, pemantauan dan kendali pengujian berlangsung terus dari awal hingga penutupan, sementara analisis dan desain untuk cerita berikutnya berlangsung bersama eksekusi build saat ini.

1. **Perencanaan pengujian**: Menentukan tujuan pengujian, memilih pendekatan yang sesuai konteks proyek, mengalokasikan sumber daya dan jadwal, serta menetapkan kriteria masuk/keluar sesuai batasan proyek.
2. **Pemantauan dan kendali pengujian**: *Pemantauan* membandingkan kemajuan aktual dengan rencana secara berkelanjutan, termasuk cacat yang ditemukan, cakupan yang dicapai, dan penghambat lingkungan. *Kendali* mengambil tindakan korektif saat ada penyimpangan, seperti memprioritaskan ulang fitur berisiko, memindahkan tester, atau mengeskalasi lingkungan pengujian yang terlambat.
3. **Analisis pengujian**: Memeriksa **basis pengujian**, seperti persyaratan, cerita pengguna, spesifikasi API, dan daftar risiko, untuk mengidentifikasi fitur yang dapat diuji, menemukan anomali atau ambiguitas, menetapkan **kondisi pengujian** atau "apa yang diuji", serta mengevaluasi kemampuan pengujiannya. Analisis sering menggunakan teknik pengujian terstruktur.
4. **Desain pengujian**: Menguraikan kondisi pengujian menjadi kasus pengujian tingkat tinggi dan charter pengujian atau "bagaimana menguji", mengidentifikasi **data pengujian** yang diperlukan, merancang **lingkungan pengujian** dan infrastruktur atau alat yang dibutuhkan, serta menentukan **butir cakupan**.
5. **Implementasi pengujian**: Membuat atau memperoleh **testware** konkret untuk eksekusi: skrip pengujian terperinci, baik manual maupun otomatis, rangkaian pengujian yang disusun menjadi jadwal eksekusi logis, data pengujian yang disiapkan, lingkungan yang diverifikasi, serta fixture atau stub pendukung.
6. **Eksekusi pengujian**: Menjalankan rangkaian pengujian terhadap objek pengujian secara manual atau melalui runner CI otomatis, membandingkan hasil aktual dengan hasil yang diharapkan, mencatat hasil, menyelidiki anomali seperti batas waktu jaringan yang tidak stabil dibanding cacat produk sungguhan, melaporkan cacat terkonfirmasi, dan melacak kemajuan eksekusi.
7. **Penyelesaian pengujian**: Dilakukan pada tonggak seperti peluncuran rilis, penutupan sprint, atau penghentian proyek. Tim mengarsipkan testware yang dapat digunakan kembali, menyerahkan aset yang disetujui kepada tim pemeliharaan, mencatat cacat yang belum selesai sebagai permintaan perubahan atau item backlog, merangkum pelajaran untuk perbaikan mendatang, dan menerbitkan **laporan penyelesaian pengujian**.

### Panduan interaktif: alur proses pengujian CTFL

Telusuri ketujuh aktivitas di bawah untuk melihat hubungan perencanaan, pemantauan/kendali berkelanjutan, tugas rekayasa teknis, dan penyelesaian sepanjang siklus rilis.

```oca-walkthrough
{
  "id": "ctfl-l-1-4-process-flow",
  "mode": "flow",
  "title": "Aktivitas proses pengujian CTFL v4.0.1",
  "caption": "Alur iteratif yang menghubungkan perencanaan pengujian, pemantauan dan kendali berkelanjutan, analisis, desain, implementasi, eksekusi, dan penyelesaian.",
  "trademark": "Skema ilustratif yang mengikuti terminologi ISTQB CTFL Syllabus v4.0.1. OpenCert Academy independen dan tidak berafiliasi dengan atau didukung oleh ISTQB.",
  "nodes": [
    {"id": "plan", "label": "1. Perencanaan Pengujian", "sub": "Tujuan, cakupan, pendekatan"},
    {"id": "mon", "label": "2. Pemantauan dan Kendali", "sub": "Lacak kemajuan, sesuaikan rencana"},
    {"id": "an", "label": "3. Analisis Pengujian", "sub": "Apa yang diuji (kondisi)"},
    {"id": "des", "label": "4. Desain Pengujian", "sub": "Cara menguji (kasus, data)"},
    {"id": "imp", "label": "5. Implementasi Pengujian", "sub": "Susun rangkaian, fixture, lingkungan"},
    {"id": "exe", "label": "6. Eksekusi Pengujian", "sub": "Jalankan pengujian, catat cacat"},
    {"id": "comp", "label": "7. Penyelesaian Pengujian", "sub": "Laporkan, arsipkan, tingkatkan"}
  ],
  "steps": [
    {"label": "Rencanakan cakupan rilis", "note": "Tentukan tujuan pengujian CloudNote, prioritas risiko, jadwal, kriteria masuk/keluar, dan peran tim sebelum eksekusi dimulai.", "activeNodes": ["plan"]},
    {"label": "Pantau dan arahkan terus-menerus", "note": "Lacak kemajuan pengujian terhadap rencana sepanjang siklus hidup dan jalankan tindakan kendali saat risiko atau penghambat berubah.", "activeNodes": ["mon"]},
    {"label": "Analisis basis pengujian", "note": "Tinjau cerita pengguna penagihan, spesifikasi VAT, dan skema OpenAPI untuk menemukan ambiguitas sejak dini dan menurunkan kondisi pengujian yang diprioritaskan.", "activeNodes": ["an", "mon"]},
    {"label": "Rancang kasus dan data", "note": "Ubah kondisi pengujian menjadi kasus pengujian, charter eksploratif, butir cakupan, definisi data pengujian, dan persyaratan lingkungan.", "activeNodes": ["des", "mon"]},
    {"label": "Implementasikan testware yang dapat dijalankan", "note": "Bangun skrip otomatis, prosedur manual, fixture, mock, dan rangkaian pengujian berurutan yang siap dieksekusi dengan andal.", "activeNodes": ["imp", "mon"]},
    {"label": "Jalankan dan catat hasil", "note": "Jalankan rangkaian terjadwal di CI dan staging, bandingkan hasil aktual dengan hasil yang diharapkan, analisis anomali, dan ajukan laporan cacat yang dapat direproduksi.", "activeNodes": ["exe", "mon"]},
    {"label": "Tutup pekerjaan dan catat pelajaran", "note": "Terbitkan laporan penyelesaian, tutup atau tunda cacat tersisa, arsipkan rangkaian regresi yang dapat digunakan kembali, dan teruskan pelajaran ke siklus berikutnya.", "activeNodes": ["comp"]}
  ]
}
```

## Menyesuaikan proses pengujian dengan konteks proyek

Pengujian tidak berlangsung dalam ruang hampa. Tingkat formalitas, urutan, dan bobot dokumentasi dari tujuh aktivitas tersebut sangat bergantung pada **faktor kontekstual**:

- **Pemangku kepentingan**: sponsor eksekutif, pemilik produk, petugas kepatuhan, dan pengguna akhir memiliki kebutuhan serta toleransi risiko berbeda.
- **Anggota tim**: jumlah orang, keterampilan, keahlian domain, dan alat yang tersedia memengaruhi apa yang diotomatisasi dibanding dieksplorasi manual.
- **Domain bisnis**: avionik yang kritis terhadap keselamatan atau buku besar perbankan menuntut bukti dan keterlacakan lebih ketat dibanding situs mikro penjadwalan acara internal.
- **Faktor teknis**: arsitektur sistem, API pihak ketiga, jenis perangkat lunak, dan pipeline CI/CD yang tersedia membentuk lingkungan pengujian serta kecepatan eksekusi.
- **Batasan proyek**: ruang lingkup, anggaran, jadwal, dan irama rilis menentukan aktivitas yang dapat digabung atau dipersingkat.
- **Faktor organisasi**: struktur perusahaan, kebijakan tata kelola, kewajiban regulasi, dan SDLC pilihan, baik berurutan, Agile, maupun DevOps.

Dalam rilis pajak Uni Eropa CloudNote, sprint Scrum dua minggu menangani perencanaan pengujian secara ringan di dalam perencanaan sprint dan menyimpan kondisi pengujian langsung dalam tiket Jira. Sebaliknya, audit SOC 2 tahunan memicu laporan penyelesaian formal dan pengarsipan log eksekusi.

## Mengatur produk kerja testware berdasarkan aktivitas

Setiap aktivitas pengujian menghasilkan keluaran nyata yang secara kolektif disebut **testware**. Menjaga testware di bawah kendali versi dan manajemen konfigurasi mencegah tim menjalankan skrip usang terhadap build yang sudah diperbarui.

| Aktivitas pengujian | Contoh testware yang dihasilkan | Contoh penagihan CloudNote |
|---|---|---|
| **Perencanaan pengujian** | Rencana pengujian, jadwal pengujian, daftar risiko, kriteria masuk dan keluar | Rencana pengujian penagihan Uni Eropa dengan matriks risiko VAT dan ambang keputusan lanjut/tidak |
| **Pemantauan dan kendali pengujian** | Laporan kemajuan pengujian, arahan, informasi risiko | Grafik burn-up mingguan pengujian SSO yang terhambat beserta arahan realokasi |
| **Analisis pengujian** | Kondisi pengujian yang diprioritaskan, laporan cacat pada basis pengujian | Daftar aturan pembebasan VAT dan penanda tiket untuk spesifikasi pembulatan yang hilang |
| **Desain pengujian** | Kasus pengujian, charter pengujian, butir cakupan, persyaratan data dan lingkungan pengujian | Kasus batas untuk faktur 0 EUR, 99.99 EUR, dan reverse-charge Uni Eropa |
| **Implementasi pengujian** | Prosedur, skrip otomatis, rangkaian pengujian, data, jadwal eksekusi, item lingkungan seperti stub, driver, fixture | Rangkaian Python `unittest` dengan webhook Stripe yang di-mock dan fixture tenant yang diisi awal |
| **Eksekusi pengujian** | Log pengujian, laporan cacat | Log keluaran CI JUnit dan laporan bug untuk baris pajak PDF duplikat |
| **Penyelesaian pengujian** | Laporan penyelesaian, tindakan perbaikan, pelajaran terdokumentasi, permintaan perubahan | Ringkasan rilis yang mencatat cakupan risiko 94% dan bug ekspor lama yang ditunda |

:::exam-lens Analisis pengujian dibanding desain dan implementasi pengujian
Hafalkan ringkasan singkat ini untuk soal ujian CTFL:
- **Analisis** = *"apa yang diuji"*, yaitu kondisi pengujian yang diturunkan dari basis pengujian.
- **Desain** = *"bagaimana menguji"*, yaitu kasus pengujian, charter, butir cakupan, serta definisi data/lingkungan.
- **Implementasi** = *"bangun dan susun"*, yaitu skrip, rangkaian, jadwal eksekusi, data terisi, dan fixture/lingkungan yang dikonfigurasi.
:::

## Keterlacakan dua arah antara basis pengujian dan testware

Saat aturan pembebasan pajak berubah di tengah sprint CloudNote, tim memerlukan visibilitas cepat terhadap perubahan di hilir. **Keterlacakan** membangun tautan eksplisit antara elemen **basis pengujian**, seperti persyaratan, cerita, risiko, dan klausul regulasi, dengan **testware** hasilnya, seperti kondisi pengujian, kasus pengujian, skrip otomatis, hasil eksekusi, dan cacat.

Mempertahankan **keterlacakan dua arah yang akurat** memberi lima manfaat praktis:

- **Verifikasi cakupan**: Menautkan kasus pengujian kembali ke persyaratan memastikan setiap aturan penting memiliki pengujian yang sesuai.
- **Evaluasi risiko residual**: Menghubungkan hasil pengujian dengan risiko yang diidentifikasi menunjukkan seberapa besar risiko yang belum dikurangi sebelum peluncuran.
- **Analisis dampak perubahan**: Saat persyaratan berubah, tautan maju langsung mengidentifikasi kasus pengujian, fixture, dan skrip terdampak yang perlu diperbarui.
- **Audit dan tata kelola TI**: Auditor eksternal dapat memverifikasi secara independen bahwa kontrol wajib benar-benar diuji dan lulus.
- **Pelaporan pemangku kepentingan yang lebih jelas**: Laporan kemajuan dan penyelesaian lebih mudah dipahami jika status lulus/gagal ditampilkan langsung terhadap fitur bisnis atau persyaratan, bukan jumlah skrip yang sulit ditafsirkan.

:::predict Pemilik produk mengubah kebijakan pembatalan langganan dua hari sebelum pembekuan kode. Tim bertanya pengujian otomatis yang ada mana yang harus diperbarui dan apakah persyaratan yang dihadapi pelanggan akan kehilangan cakupan. Praktik apa yang langsung menjawab kedua pertanyaan?
**Keterlacakan dua arah** antara basis pengujian, yaitu persyaratan pembatalan, dan testware, yaitu kondisi pengujian, kasus pengujian, skrip otomatis, serta hasil pengujian. Tanpa tautan maju dan balik, insinyur hanya menebak skrip yang terdampak dan berisiko mengirim asersi usang.
:::

## Peran manajemen pengujian dan peran pengujian

CTFL v4.0.1 berfokus pada **dua peran utama**, bukan menetapkan bagan jabatan perusahaan yang kaku. Pembagian tugas nyata berubah menurut konteks, ukuran tim, dan kombinasi keterampilan.

| Peran utama | Fokus inti | Aktivitas pengujian utama | Pemegang peran yang mungkin |
|---|---|---|---|
| **Peran manajemen pengujian** | Tanggung jawab menyeluruh atas proses dan tim pengujian serta kepemimpinan pengujian | Perencanaan, pemantauan, kendali, dan penyelesaian pengujian | Manajer pengujian, pimpinan tim, manajer pengembangan, tim Scrum secara bersama dalam Agile, atau pimpinan pengujian lintas tim |
| **Peran pengujian** | Tanggung jawab menyeluruh atas aspek rekayasa teknis pengujian | Analisis, desain, implementasi, dan eksekusi pengujian | QA engineer, analis pengujian, SDET, pengembang perangkat lunak, atau analis bisnis |

Yang penting, **orang berbeda dapat memegang peran ini pada waktu berbeda**, dan dalam tim kecil **satu orang dapat menjalankan kedua peran sekaligus**. Dalam regu Agile CloudNote, pengembang dan tester berkolaborasi setiap hari dalam peran pengujian, berbagi pemantauan pengujian tingkat sprint dalam rapat harian, dan mengandalkan manajer pengujian chapter di luar regu untuk mengoordinasikan tata kelola rilis lintas tim.

:::warning Jabatan bukan sekat
Anggapan bahwa hanya orang dengan jabatan "Test Manager" yang dapat melakukan perencanaan atau penyelesaian membuat tim Agile kehilangan kepemimpinan. CTFL mendefinisikan peran berdasarkan **aktivitas dan tanggung jawab**, bukan jabatan HR atau jumlah karyawan.
:::

Dengan menjaga tujuh aktivitas tetap terlihat, memberi versi pada testware, memperbarui tautan keterlacakan, dan menetapkan kedua peran secara eksplisit, perubahan persyaratan mendadak di tengah sprint tidak akan menggagalkan persetujuan rilis.
