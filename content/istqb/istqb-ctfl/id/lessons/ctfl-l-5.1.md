---
id: ctfl-l-5.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: id
title: "Perencanaan pengujian, kontribusi iterasi, serta kriteria masuk dan keluar"
summary: "Susun rencana pengujian yang mencakup cakupan, jadwal, risiko, dan pendekatan; jelaskan kontribusi penguji saat perencanaan rilis dan iterasi; serta bedakan kriteria masuk (Definition of Ready) dari kriteria keluar (Definition of Done)."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect: ["Definition of Done", "Product Backlog", "Increment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Perselisihan kesiapan rilis di operator transit regional
Operator kereta komuter merencanakan pembaruan triwulanan aplikasi tiket selulernya, dengan fitur pembatas tarif tap nirkontak dan validasi tiket luring. Tiga minggu sebelum cutover terjadwal, pemimpin pengembangan menyatakan pembekuan fitur selesai dan meminta QA menyetujui rilis produksi. Pemimpin pengujian menolak karena perangkat keras validator tarif untuk staging baru tiba dua hari lalu, tiga story API utama belum memiliki kriteria penerimaan yang disepakati, dan otomatisasi regresi untuk sinkronisasi luring belum dijalankan. Kedua tim telah bekerja keras, tetapi tidak ada rencana tertulis bersama yang menetapkan kondisi sebelum pengujian dimulai atau sebelum pengujian rilis dapat diakhiri.
:::

## Alasan rencana pengujian dibuat sebelum eksekusi

**Rencana pengujian** mencatat tujuan, sumber daya, jadwal, risiko, dan pendekatan keseluruhan untuk proyek atau rilis pengujian. Menuliskannya memaksa tim menghadapi pertanyaan praktis yang sulit lebih awal, saat masih ada waktu untuk merekrut spesialis, menyediakan perangkat keras, menegosiasikan cakupan, atau menyesuaikan tonggak.

Dalam ISTQB CTFL v4.0 (tujuan pembelajaran FL-5.1.1, K2), rencana pengujian memiliki empat tujuan inti:

1. **Mencatat cara dan jadwal untuk memenuhi tujuan pengujian.** Alih-alih mengandalkan kesepakatan lisan di lorong, tim mendokumentasikan aktivitas tiap fase, penanggung jawab, dan waktu kesiapan lingkungan atau data.
2. **Menunjukkan keselarasan pengujian dengan kebijakan dan strategi.** Organisasi sering memiliki kebijakan pengujian tingkat tinggi dan strategi lintas produk. Rencana proyek menunjukkan cara inisiatif ini mengikuti standar atau mendokumentasikan dan membenarkan penyimpangan secara eksplisit, misalnya melewatkan matriks kompatibilitas formal karena aplikasi hanya menargetkan satu revisi perangkat keras kios.
3. **Menyelaraskan harapan pemangku kepentingan.** Manajer produk, pengembang, petugas kepatuhan, engineer operasi, dan vendor eksternal dapat memiliki arti berbeda untuk kata "diuji" jika rencana tidak menerjemahkan tujuan menjadi hasil kerja, tonggak, dan jadwal pelaporan konkret.
4. **Memeriksa apakah aktivitas pengujian dapat memenuhi kriteria yang disepakati.** Dengan menghubungkan tingkat pengujian, sasaran cakupan, dan staf langsung ke kriteria masuk dan keluar, rencana memberi pemeriksaan realistis apakah jadwal mendukung ambang mutu.

Proses penyusunan rencana sering sama berharganya dengan dokumen akhirnya. Dalam program Waterfall, rencana dapat berupa satu dokumen baseline berdasarkan templat yang selaras dengan ISO/IEC/IEEE 29119-3. Dalam tim Agile, perencanaannya lebih ringan dan berkelanjutan: sebagian rencana ada di wiki bersama, papan rilis, atau konfigurasi pipeline CI, lalu diperbarui saat tim mempelajari produk dan risikonya. Apa pun bentuknya, proses berpikir di balik rencana tidak boleh dilewati.

## Anatomi rencana pengujian lengkap

Tim menyesuaikan kedalaman dan format dengan konteks, tetapi rencana lengkap biasanya membahas tujuh area. Daftar ini mencegah celah, misalnya menganggarkan jam eksekusi tetapi melupakan anonimisasi data pengujian atau waktu penyegaran lingkungan.

| Bagian rencana | Pertanyaan yang dijawab | Contoh konkret (aplikasi tiket seluler) |
|---|---|---|
| **Konteks pengujian** | Apa yang termasuk dan tidak termasuk, apa tujuannya, dan apa yang menjadi basis pengujian? | Cakupan: pembatas tarif tap dan validasi QR luring; di luar cakupan: firmware gerbang stasiun; basis: spesifikasi tarif v3.2 dan catatan PCI DSS. |
| **Asumsi dan kendala** | Hal apa yang harus benar agar rencana berjalan dan batas apa yang membatasi eksekusi? | Diasumsikan terminal validator staging mencerminkan firmware produksi; dibatasi jendela enam minggu sebelum perubahan jadwal musim gugur. |
| **Pemangku kepentingan** | Siapa yang terlibat, apa perannya, dan apakah perlu pelatihan atau perekrutan? | Pemimpin QA, engineer iOS/Android, arsitek keamanan transit, dan dua penguji aksesibilitas kontrak yang memerlukan pelatihan pembaca layar. |
| **Komunikasi** | Seberapa sering status dibagikan, melalui kanal apa, dan dengan templat apa? | Triase cacat harian pukul 09:30 di chat, dasbor CI otomatis untuk smoke run, dan ringkasan progres mingguan lewat email kepada direktur operasi. |
| **Daftar risiko** | Risiko produk dan proyek apa yang mengancam mutu, jadwal, atau kepatuhan? | Risiko produk: komuter ditagih dua kali setelah koneksi seluler terputus; risiko proyek: vendor terlambat mengirim kartu uji NFC tersertifikasi. |
| **Pendekatan pengujian** | Tingkat, jenis, teknik, hasil kerja, independensi, kriteria masuk/keluar, metrik, data, dan lingkungan apa yang dibutuhkan? | Pemeriksaan kontrak API dalam CI, partisi ekuivalensi dan analisis nilai batas untuk pembatas tarif, uji penetrasi independen, serta profil komuter sintetis. |
| **Anggaran dan jadwal** | Berapa upaya dan biaya yang dialokasikan, dan kapan tonggak utama terjadi? | 480 jam penguji, kuota cloud device-farm senilai $14,000, dan jendela UAT ditetapkan pada 12 sampai 19 Oktober. |

Bagian **pendekatan pengujian** adalah inti operasional rencana. Bagian ini menghubungkan strategi pengujian organisasi (panduan umum tentang otomatisasi, independensi, dan perkakas) dengan risiko khusus rilis saat ini. Di sinilah **penyimpangan** dari kebijakan atau strategi pengujian harus dicatat bersama pihak yang menyetujuinya.

:::predict Sebuah tim memilih menyimpan rencana pengujiannya di halaman Confluence ringkas yang terus diperbarui, bukan PDF bertanda tangan sepanjang 40 halaman. Apakah ini tetap dapat disebut rencana pengujian yang valid menurut CTFL v4.0?
Ya. Rencana pengujian didefinisikan oleh isi dan tujuannya, bukan format berkas atau jumlah halaman. Selama rencana mencatat tujuan, cakupan, pendekatan, risiko, kriteria, peran, komunikasi, dan jadwal, dokumen hidup yang ringan (atau papan terstruktur yang ditautkan ke konfigurasi CI) sesuai untuk konteks iteratif dan DevOps.
:::

## Kontribusi penguji dalam perencanaan rilis dan iterasi

Dalam SDLC iteratif dan Agile, perencanaan berlangsung pada dua rentang waktu yang saling bertingkat (FL-5.1.2, K1): **perencanaan rilis** melihat beberapa iterasi ke depan menuju increment produk yang siap dikirim atau tonggak besar, sedangkan **perencanaan iterasi** berfokus pada pekerjaan yang akan diselesaikan dalam satu sprint atau iterasi berikutnya.

Penguji tidak seharusnya menunggu sampai perencanaan selesai untuk menerima daftar tiket. Menunggu membuat pengujian menjadi hambatan dan menyembunyikan ambiguitas sampai kode tersedia. Keterlibatan langsung keahlian pengujian dalam kedua rentang waktu menggeser pencegahan cacat ke tahap lebih awal:

- **Dalam perencanaan rilis**, penguji membantu membentuk Product Backlog menjadi user story yang jelas dan dapat diuji beserta kriteria penerimaan konkret. Mereka bekerja dengan pemilik produk dan arsitek untuk menemukan risiko produk dan proyek tingkat tinggi sejak awal, memperkirakan upaya pengujian yang terkait item backlog mendatang, membantu menetapkan pendekatan pengujian rilis keseluruhan, dan merencanakan aktivitas lintas iterasi seperti baseline kinerja, tinjauan keamanan, atau persetujuan regulasi.
- **Dalam perencanaan iterasi**, penguji menelaah story kandidat dengan lebih terperinci. Mereka menganalisis risiko tiap story, mempertanyakan ungkapan yang tidak dapat diuji (seperti "checkout cepat" atau "pesan kesalahan intuitif"), menguraikan story menjadi tugas rekayasa dan pengujian yang eksplisit (penyiapan data, pemeriksaan otomatis, charter eksploratori, audit aksesibilitas), memperkirakan upaya tiap tugas, serta memperjelas kebutuhan fungsional dan nonfungsional sebelum pengodean.

Untuk story pembatas tarif aplikasi kereta, saat perencanaan rilis penguji menanyakan apakah batas harian direset pada tengah malam waktu lokal atau pukul 03:00 saat pergantian hari layanan transit. Menjawabnya di tahap rilis mencegah pengerjaan ulang arsitektur tiga sprint kemudian. Saat perencanaan iterasi, penguji mengurai story itu menjadi tugas konkret: menulis pemeriksaan unit/batas pada 02:59:59 dan 03:00:00, menyiapkan rangkaian tap sintetis yang melewati perubahan waktu musim panas, dan memverifikasi rekonsiliasi sinkronisasi luring saat dua tap tiba tidak berurutan.

## Kriteria masuk dan keluar: menjaga mutu di kedua ujung

Setiap tingkat dan aktivitas pengujian berjalan lebih baik jika dibatasi **kriteria masuk** dan **kriteria keluar** yang eksplisit (FL-5.1.3, K2). Kriteria masuk menyatakan prasyarat untuk memulai aktivitas dengan bertanggung jawab. Kriteria keluar menyatakan kondisi yang harus dipenuhi sebelum aktivitas itu dinyatakan selesai.

| Dimensi | Kriteria masuk | Kriteria keluar |
|---|---|---|
| **Pertanyaan inti** | Apakah kita siap memulai aktivitas ini tanpa membuang upaya? | Apakah bukti yang terkumpul cukup untuk menyelesaikan aktivitas secara bertanggung jawab? |
| **Padanan Agile** | **Definition of Ready (DoR)** untuk user story yang masuk ke pengembangan atau pengujian | **Definition of Done (DoD)** yang menetapkan ambang mutu objektif bagi increment yang siap dirilis |
| **Fokus** | Kesiapan input, personel, perkakas, data, lingkungan, dan stabilitas baseline build | Ketuntasan pengujian, tingkat risiko tersisa, status cacat, dan penyelesaian hasil kerja |
| **Contoh umum** | Kebutuhan atau story dapat diuji dan disetujui; lingkungan tersedia; data uji anonim dimuat; rangkaian smoke test lulus; kasus uji ditinjau | Cakupan kebutuhan atau kode sasaran tercapai; tidak ada cacat kritis terbuka; seluruh tinjauan statis direncanakan selesai; regresi otomatis dan lulus; semua cacat tercatat |
| **Akibat jika diabaikan** | Pekerjaan sering terhenti, cacat menumpuk sebagai pengerjaan ulang, biaya pengujian naik, dan jadwal meleset tanpa kepastian | Risiko yang belum diverifikasi lolos ke tingkat uji berikutnya atau pelanggan produksi sehingga memicu hotfix mahal atau gangguan layanan |

Tim sering menyusun kriteria keluar dengan dua gaya yang saling melengkapi:

- **Ukuran ketuntasan** melacak ambang numerik, seperti cakupan pernyataan atau cabang yang tercapai, kepadatan cacat di bawah ambang, jumlah cacat belum selesai per tingkat keparahan, atau persentase kasus gagal yang sudah ditangani.
- **Kriteria biner (ya atau tidak)** melacak titik pemeriksaan penyelesaian yang tidak ambigu, seperti apakah setiap kasus uji yang direncanakan sudah dijalankan, tinjauan statis telah dilakukan, semua anomali yang ditemukan telah dicatat dalam pelacak cacat, atau pemeriksaan regresi otomatis lulus di CI.

Satu aturan CTFL yang halus: **kehabisan waktu atau anggaran juga dapat menjadi kriteria keluar yang valid.** Mengakhiri pengujian lebih awal karena tanggal peluncuran regulasi tiba atau dana habis memang tidak diinginkan. Namun, hal itu dapat diterima secara profesional *hanya jika pemangku kepentingan meninjau celah cakupan dan cacat yang belum selesai, memahami risiko tersisa, lalu secara resmi menerima risiko untuk melanjutkan tanpa pengujian tambahan*.

:::warning Jangan memperlakukan Definition of Ready sebagai tembok birokratis yang kaku
Dalam Scrum dan kerangka iteratif sejenis, **Definition of Done** merupakan komitmen formal untuk menjaga mutu Increment, sedangkan **Definition of Ready** adalah daftar periksa bersama yang membantu penyempurnaan backlog. Jika tim menolak berkolaborasi pada story mendesak hanya karena satu kotak belum dicentang, kriteria masuk menghambat alur kerja. Gunakan kriteria itu untuk mengungkap risiko dan memicu percakapan cepat, bukan sebagai alasan berlindung di balik aturan proses.
:::

## Menerapkan kriteria masuk dan keluar pada perselisihan aplikasi transit

Kembali ke perselisihan peluncuran kereta komuter, nilai praktis perencanaan pengujian menjadi jelas. Seandainya kedua tim menyepakati rencana pengujian rilis ringkas enam minggu sebelumnya, tiga fakta akan segera tampak:

1. **Kriteria masuk untuk pengujian sistem belum terpenuhi.** Kriteria penerimaan yang belum ada untuk tiga story API berarti basis pengujian belum lengkap, dan terlambatnya perangkat validator NFC berarti prasyarat lingkungan belum terpenuhi. Alih-alih berpura-pura pengujian "sesuai jadwal", tim akan segera mencatat risiko proyek.
2. **Kriteria keluar membedakan penyelesaian pengujian dari pembekuan kode.** Selesainya pembekuan kode pengembangan memenuhi kondisi *masuk* untuk pengujian regresi sistem, bukan kondisi *keluar* untuk rilis produksi.
3. **Keputusan risiko berada pada pemangku kepentingan.** Jika pimpinan bersikeras mempertahankan tanggal cutover meski regresi sinkronisasi luring belum lengkap, pemimpin pengujian mencatat kriteria keluar yang belum terpenuhi, mengukur risiko penagihan ganda kepada komuter, lalu meminta pemilik produk dan direktur operasi menunda rilis atau secara eksplisit menyetujui penerimaan risiko tersisa.

:::exam-lens Cara CTFL v4.0 menguji Bagian 5.1.1 sampai 5.1.3
Harapkan soal skenario yang menanyakan bagian rencana pengujian untuk artefak tertentu. Misalnya, penyimpangan dari strategi organisasi masuk ke **pendekatan pengujian**, sedangkan keterlambatan perangkat vendor masuk ke **daftar risiko** atau **asumsi dan kendala**. Soal K2 juga membedakan **perencanaan rilis** (rentang panjang, Product Backlog, pendekatan pengujian umum) dari **perencanaan iterasi** (satu sprint, keterujian story, perincian tugas), serta **Definition of Ready** (kriteria masuk) dari **Definition of Done** (kriteria keluar). Jika ditanya apakah pengujian boleh dihentikan sebelum 100% kriteria keluar terpenuhi, cari pilihan yang menyebut kehabisan waktu atau anggaran dapat menghentikan pengujian *dengan syarat pemangku kepentingan meninjau dan menerima risikonya*.
:::
