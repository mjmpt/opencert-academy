---
id: ctfl-l-1.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.2]
lang: id
title: "Mengapa pengujian bermanfaat: QA, kendali kualitas, dan akar penyebab"
summary: "Menjelaskan kontribusi pengujian terhadap keberhasilan proyek selain menemukan bug, membedakan pengujian dari penjaminan kualitas, serta menelusuri kesalahan melalui cacat, kegagalan, dan analisis akar penyebab."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/quality_assurance
    title: "Quality Assurance (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - quality assurance
      - requirements
  - url: https://csrc.nist.gov/glossary/term/defect
    title: "Defect (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - defect
  - url: https://csrc.nist.gov/glossary/term/root_cause_analysis
    title: "Root Cause Analysis (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - root cause analysis
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Insiden API tagihan ganda di HarborPay
Pada 22:10 UTC, mitra perbankan seluler mencoba ulang permintaan transfer yang kehabisan waktu ke API pembayaran HarborPay. Sebagian pelanggan melihat debit ganda di laporan rekening walaupun pengujian unit lulus dan manajer rekayasa bersikeras bahwa "QA menyetujui prosesnya kuartal lalu". Saat pimpinan mengadakan tinjauan pascainsiden, orang menggunakan "kesalahan", "cacat", "bug", "kegagalan", dan "akar penyebab" secara longgar seolah istilah itu sama, sehingga sulit memutuskan apakah kode harus ditambal, gerbang CI disesuaikan, atau spesifikasi tim diperbaiki.
:::

## Kontribusi pengujian terhadap keberhasilan proyek

Organisasi berinvestasi pada pengujian karena pengujian merupakan bentuk inti **kendali kualitas**, yang menjaga penyampaian tetap selaras dengan ruang lingkup, jadwal, kualitas, dan anggaran yang disepakati. Nilai pengujian tidak terbatas pada departemen QA khusus. Pengembang, analis produk, arsitek, dan teknisi dukungan ikut berkontribusi saat menerapkan keterampilan pengujian untuk menemukan masalah sejak awal.

ISTQB menyoroti empat cara konkret pengujian mendorong keberhasilan proyek:

- **Deteksi cacat yang hemat biaya**: Menemukan cacat sebelum penerapan jauh lebih murah daripada menangani gangguan produksi, mengeluarkan pengembalian dana, atau memperbaiki kepercayaan yang rusak. Pengujian tidak menghilangkan cacat, karena debugging yang melakukannya, tetapi pengujian secara tidak langsung meningkatkan kualitas produk dengan mengungkap cacat lebih dini.
- **Evaluasi kualitas langsung di sepanjang SDLC**: Hasil pengujian mengukur keadaan nyata produk kerja pada gerbang pencapaian seperti tinjauan sprint, kriteria keluar pengujian sistem, atau kesiapan rilis produksi. Manajer menggunakan pengukuran objektif ini, bukan dugaan, untuk memutuskan apakah rilis boleh maju.
- **Mewakili pengguna secara tidak langsung**: Kebanyakan proyek tidak mampu menempatkan kelompok pengguna akhir yang mewakili populasi secara statistik di setiap sprint. Tester terampil menjembatani kesenjangan itu dengan mengevaluasi perjalanan pengguna, keadaan kesalahan, kasus tepi, dan harapan kegunaan dari sudut pandang pelanggan selama pengembangan.
- **Kepatuhan kontraktual, hukum, dan regulasi**: Di sektor yang diatur seperti perbankan, penerbangan, kesehatan, atau pemrosesan pembayaran, pengujian terdokumentasi kerap diwajibkan untuk memenuhi kontrak tingkat layanan, mandat keselamatan hukum, atau audit eksternal.

Tanpa keempat kontribusi itu, HarborPay baru menemukan celah idempotensi setelah uang pelanggan berpindah dua kali. Pemeriksaan rekayasa yang murah pun berubah menjadi insiden kepatuhan yang mahal.

## Membedakan pengujian dari penjaminan kualitas (QA)

Jabatan seperti "QA Engineer" mengaburkan perbedaan penting yang berulang kali muncul dalam ujian CTFL. **Pengujian** dan **penjaminan kualitas (QA)** saling mendukung, tetapi menyasar lapisan penyampaian yang berbeda dan menggunakan pola pikir berbeda.

**Pengujian** adalah bentuk **kendali kualitas (QC)** yang **berorientasi pada produk dan korektif**. Pengujian memeriksa produk kerja tertentu, seperti persyaratan, kode, API, atau build, untuk menemukan cacat dan mengukur seberapa baik artefak tersebut mencapai tingkat kualitas sasaran. Bentuk kendali kualitas lain dapat berjalan bersama pengujian, termasuk metode formal seperti pemeriksaan model dan bukti matematis kebenaran, simulasi, serta pembuatan prototipe.

**Penjaminan kualitas (QA)** adalah disiplin **berorientasi pada proses dan preventif**. QA berfokus pada perancangan, penerapan, pengukuran, dan perbaikan proses rekayasa, penyampaian, dan pengujian itu sendiri. QA berangkat dari gagasan bahwa proses yang dirancang baik dan dijalankan secara konsisten menghasilkan perangkat lunak bermutu lebih tinggi dengan lebih sedikit cacat berulang. QA berlaku pada **proses pengembangan dan proses pengujian**, serta menjadi **tanggung jawab semua orang**, bukan hanya tim pengujian.

Kedua disiplin menggunakan hasil pengujian, tetapi dengan cara berbeda:

- Dalam **pengujian (QC)**, hasil pengujian menunjukkan cacat tertentu yang perlu diperbaiki dan apakah build saat ini memenuhi kriteria yang disepakati.
- Dalam **QA**, hasil pengujian yang sama menjadi sinyal umpan balik tentang kinerja proses pengembangan dan pengujian, misalnya mengungkap alasan celah persyaratan terus lolos sampai pengujian integrasi.

| Karakteristik | Pengujian (Kendali Kualitas) | Penjaminan Kualitas (QA) |
|---|---|---|
| Fokus utama | **Produk**: perangkat lunak, spesifikasi, API, build | **Proses**: alur kerja, standar, tinjauan, aturan CI |
| Orientasi | Korektif, mendeteksi cacat pada artefak | Preventif, mengurangi masuknya cacat di masa depan |
| Cakupan | Objek pengujian dan rilis tertentu | Seluruh siklus pengembangan dan pengujian |
| Tanggung jawab | Siapa pun yang melakukan tugas pengujian, termasuk tester, pengembang, dan pengguna | Semua orang yang terlibat dalam proyek dan organisasi |
| Penggunaan hasil pengujian | Memperbaiki cacat dan membantu keputusan rilis | Mengevaluasi dan meningkatkan proses pengembangan serta pengujian |
| Contoh di HarborPay | Menjalankan pengujian percobaan ulang duplikat serentak terhadap `/v2/payouts` | Mewajibkan kunci idempotensi di setiap templat desain API finansial dan daftar periksa PR |

:::exam-lens QC dan QA pada soal pilihan ganda
Jika soal bertanya tentang **audit kepatuhan terhadap standar kode, peningkatan daftar periksa tinjauan sprint, atau penyesuaian aturan percabangan CI**, pilih **penjaminan kualitas, berorientasi pada proses dan preventif**. Jika soal bertanya tentang **menjalankan kasus pengujian, memeriksa cacat pada cerita pengguna, atau memverifikasi patch**, pilih **pengujian/kendali kualitas, berorientasi pada produk dan korektif**.
:::

## Menelusuri rangkaian: kesalahan, cacat, kegagalan, dan akar penyebab

Ketelitian penting dalam tinjauan pascainsiden karena memperbaiki gejala saja dapat menyembunyikan pemicu mendasar. CTFL v4.0.1 membedakan empat mata rantai kualitas:

1. **Kesalahan (kekeliruan)**: Tindakan manusia yang menghasilkan keluaran yang salah. Orang dapat melakukan kesalahan karena tenggat ketat, kelelahan, tidak mengenal aturan domain, interaksi rumit, alat yang kurang memadai, atau dokumentasi yang membingungkan.
2. **Cacat (fault atau bug)**: Ketidaksempurnaan atau kekurangan dalam produk kerja yang membuatnya tidak memenuhi persyaratan atau spesifikasi. Cacat dapat berada di dokumen persyaratan, diagram arsitektur, kode sumber, skrip pengujian, manifest infrastruktur, atau berkas build. Cacat awal dalam persyaratan yang tidak diketahui sering menyebar ke desain, kode, dan skrip pengujian berikutnya.
3. **Kegagalan**: Peristiwa ketika sistem yang berjalan tidak menjalankan fungsi wajib dalam batas yang ditentukan, atau melakukan sesuatu yang seharusnya tidak dilakukan. **Eksekusi cacat tidak selalu langsung menyebabkan kegagalan**. Ada cacat yang memicu kegagalan pada setiap eksekusi, ada yang hanya muncul dalam kombinasi waktu, konkurensi, atau data yang jarang, dan ada pula yang tidak aktif selamanya jika cabang yang keliru tidak dijalankan.
4. **Akar penyebab**: Alasan mendasar terjadinya masalah, seperti kondisi atau celah proses yang mula-mula memicu kesalahan manusia. Tim mengungkap akar penyebab melalui **analisis akar penyebab (RCA)** setelah menemukan kelompok cacat atau kegagalan operasional. Menangani akar penyebab mencegah atau sangat mengurangi seluruh jenis kegagalan serupa di kemudian hari.

### Penyebab kegagalan dari lingkungan

Tidak semua kegagalan bermula dari kesalahan manusia dalam kode sumber. **Kondisi lingkungan** dapat memicu kegagalan secara terpisah. Contohnya, radiasi kosmik atau medan elektromagnetik kuat membalik bit dalam memori firmware tertanam, disk yang rusak merusak halaman cache, atau pembatasan termal membuat pengendali waktu nyata kekurangan sumber daya. Saat menyelidiki perilaku tak terduga pada sistem terdistribusi atau yang berdekatan dengan perangkat keras, jangan buru-buru mengesampingkan pemicu lingkungan.

### Menelusuri debit ganda HarborPay dari awal hingga akhir

Memetakan insiden HarborPay ke empat mata rantai mengubah percakapan saling menyalahkan yang samar menjadi tindakan rekayasa dan proses yang konkret:

| Mata rantai | Contoh HarborPay | Tindakan |
|---|---|---|
| **Akar penyebab** | Daftar periksa desain API tidak mewajibkan idempotensi untuk endpoint yang mengubah state; tenggat peluncuran ketat menghambat tinjauan desain lintas tim | Perbarui templat desain API dan wajibkan persetujuan sejawat sebelum penulisan kode dimulai (**QA**) |
| **Kesalahan (kekeliruan)** | Karena tekanan tenggat, insinyur mengira klien seluler tidak akan pernah mencoba ulang permintaan POST yang kehabisan waktu | Berpasangan untuk endpoint pembayaran penting dan kurangi serah terima solo yang terburu-buru |
| **Cacat (fault/bug)** | `POST /v2/payouts` menulis baris buku besar baru pada setiap panggilan tanpa memeriksa kunci idempotensi | Tambahkan penyimpanan kunci idempotensi dan pemeriksaan deduplikasi di kode handler (**debugging**) |
| **Kegagalan** | Pada koneksi seluler yang tidak stabil, klien mencoba ulang setelah batas waktu 5 s dan mendebit rekening pelanggan dua kali | Konfirmasikan perbaikan dengan pengujian percobaan ulang serentak dan pantau peringatan transfer duplikat langsung (**pengujian/QC**) |

:::predict Pengembang tidak sengaja memasukkan batas waktu API staging yang ditetapkan permanen sebesar 200 ms ke berkas konfigurasi produksi. Tidak ada yang menyadarinya sampai lalu lintas Black Friday menyebabkan lonjakan latensi dan kegagalan checkout berantai. Klasifikasikan kekeliruan penulisan kode, nilai konfigurasi yang salah, dan kesalahan checkout yang dialami pelanggan.
- **Kekeliruan penulisan kode, tindakan manusia:** Kesalahan.
- **Nilai 200 ms yang salah di berkas konfigurasi:** Cacat. Cacat bisa berada di berkas konfigurasi, bukan hanya kode aplikasi.
- **Batas waktu checkout yang dialami pelanggan saat beban puncak:** Kegagalan. Cacat tetap tidak aktif saat lalu lintas rendah dan baru muncul ketika latensi respons melewati 200 ms.
:::

:::warning Menangani gejala alih-alih akar penyebab
Sekadar menaikkan batas waktu endpoint pembayaran dari 5 detik menjadi 30 detik menyembunyikan gejala HarborPay saat perlambatan sedang. Tindakan itu tidak memperbaiki cacat idempotensi yang hilang maupun celah akar penyebab pada daftar periksa desain API. Debit ganda akan kembali saat gangguan jaringan nyata berlangsung lebih dari 30 detik.
:::

## Menggabungkan QC, QA, dan RCA dalam praktik

Tim berkinerja tinggi memperlakukan setiap cacat parah atau insiden sebagai umpan balik ganda. Pertama, **pengujian dan debugging** menutup celah produk langsung: reproduksi kegagalan, perbaiki cacat, jalankan pengujian konfirmasi, dan perluas rangkaian regresi. Untuk HarborPay, ini berarti menambahkan pengujian otomatis percobaan ulang serentak ke CI. Kedua, **QA dan analisis akar penyebab** menutup celah proses: tanyakan mengapa cacat dibuat dan mengapa tinjauan atau pengujian sebelumnya melewatkannya, lalu sesuaikan templat, daftar periksa tinjauan berpasangan, atau pemeriksaan statis otomatis agar layanan berikutnya yang dibangun tim mendapat perlindungan tersebut secara otomatis.

Ingat pemeriksaan sederhana untuk ujian: **manusia melakukan kesalahan, kesalahan menghasilkan cacat pada produk kerja, eksekusi cacat atau faktor lingkungan berat dapat menyebabkan kegagalan, dan analisis akar penyebab menghilangkan pemicu mendasar di balik kesalahan tersebut**. Pemeriksaan yang berfokus pada produk menemukan apa yang rusak hari ini; QA yang berfokus pada proses mengurangi kemungkinan kesalahan yang sama terulang pada kuartal berikutnya.
