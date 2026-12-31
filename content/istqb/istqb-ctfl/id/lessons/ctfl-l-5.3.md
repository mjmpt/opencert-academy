---
id: ctfl-l-5.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.3]
lang: id
title: "Pemantauan, pengendalian, penyelesaian, metrik, dan pelaporan pengujian"
summary: "Hubungkan data pemantauan pengujian dengan arahan pengendalian, ingat tujuh kategori metrik pengujian, bandingkan laporan progres dan penyelesaian pengujian, serta pilih kanal komunikasi status yang sesuai bagi audiens."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://docs.gitlab.com/ci/testing/unit_test_reports/
    title: "Unit test reports (GitLab Docs)"
    checked: '2026-12-30'
    expect: ["unit test", "junit", "pipeline", "report"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Sinyal progres menyimpang di tim SaaS penggajian
Di tengah sprint dua minggu, tim platform penggajian melihat grafik eksekusi pengujian otomatis naik stabil dari 40% ke 75%. Pimpinan mengira rilis jauh di depan jadwal. Sementara itu, dasbor CI menunjukkan 14 cacat baru berkeparahan tinggi pada perhitungan pajak menunggu triase, dua lingkungan pengujian pemblokir gagal semalam, dan belum ada skrip pajak negara bagian berisiko tinggi yang dijalankan karena penguji mendahulukan pemeriksaan alur normal yang cepat. Persentase eksekusi mentah tampak meyakinkan, tetapi pemilihan metrik yang buruk dan pelaporan lemah menyembunyikan risiko rilis sampai akhir sprint.
:::

## Menutup siklus: pemantauan, pengendalian, dan penyelesaian

Tiga aktivitas manajemen terkait menjaga pengujian tetap selaras dengan tujuan proyek sepanjang siklus hidup:

- **Pemantauan pengujian** terus mengumpulkan data faktual tentang progres pengujian, mutu produk, risiko, cacat, dan penggunaan sumber daya. Tujuannya mengukur perbandingan pengujian aktual dengan rencana serta memeriksa pemenuhan kriteria keluar, seperti cakupan risiko, cakupan kebutuhan, atau sasaran kriteria penerimaan.
- **Pengendalian pengujian** bertindak berdasarkan data pemantauan dengan menerbitkan **arahan pengendalian**, yaitu panduan atau penyesuaian korektif khusus untuk mengarahkan pengujian kembali ke hasil yang efektif dan efisien. Contohnya mengurutkan ulang pengujian saat risiko menjadi masalah aktif, menilai ulang kelayakan kriteria masuk setelah pengerjaan ulang berulang, mengubah jadwal karena lingkungan terlambat, menambah penguji spesialis untuk mengatasi hambatan, atau meminta pimpinan merevisi kriteria keluar jika cakupan memang berubah.
- **Penyelesaian pengujian** terjadi pada akhir tonggak, iterasi, tingkat pengujian, atau proyek. Kegiatannya mengumpulkan dan mengarsipkan testware, memastikan cacat ditangani atau ditunda dengan benar, mencatat pelajaran untuk rilis mendatang, mengevaluasi pengujian terhadap rencana awal, dan menghasilkan laporan ringkasan akhir.

Tanpa pemantauan, pengendalian menjadi tebak-tebakan. Tanpa pengendalian, pemantauan hanya menghasilkan grafik yang tidak ditindaklanjuti.

## Metrik yang digunakan dalam pengujian

Untuk pemantauan objektif, tim mengumpulkan **metrik pengujian** kuantitatif, bukan hanya mengandalkan perasaan (FL-5.3.1, K1). CTFL v4.0 menyoroti tujuh keluarga metrik utama:

| Kategori metrik | Pertanyaan utama | Contoh umum |
|---|---|---|
| **Progres proyek** | Apakah pekerjaan proyek secara keseluruhan berjalan sesuai rencana? | Tingkat penyelesaian tugas, pemakaian sumber daya, upaya terpakai dibanding anggaran |
| **Progres pengujian** | Seberapa jauh aktivitas pengujian terencana telah berjalan? | Persentase kasus uji yang dijalankan, jumlah lulus/gagal/terblokir, persentase pengujian terencana yang diotomatisasi |
| **Mutu produk** | Seberapa baik perangkat lunak memenuhi sasaran mutu? | Ketersediaan, rata-rata waktu respons, indeks keandalan, rata-rata waktu antar kegagalan |
| **Cacat** | Berapa jumlah dan tren cacat serta efektivitas deteksinya? | Jumlah cacat ditemukan dibanding diperbaiki, kepadatan cacat (cacat per KLOC atau story point), defect detection percentage (DDP), cacat terbuka per keparahan |
| **Risiko** | Berapa banyak risiko produk yang belum ditangani? | Tingkat risiko tersisa, jumlah area berisiko tinggi yang belum diuji, persentase risiko kritis yang dimitigasi |
| **Cakupan** | Seberapa menyeluruh basis pengujian atau kode telah dijalankan? | Cakupan kebutuhan, cakupan user story/kriteria penerimaan, cakupan pernyataan, cakupan cabang |
| **Biaya** | Apakah anggaran pengujian digunakan secara ekonomis? | Total biaya pengujian, biaya per cacat ditemukan, biaya mutu organisasi (pencegahan, penilaian, kegagalan internal/eksternal) |

Jebakan umum tampak pada kasus SaaS penggajian: mengandalkan **satu metrik pencitraan**. Menjalankan 75% kasus uji tidak banyak memberi informasi jika yang tercakup adalah layar berisiko rendah sementara tidak ada pengujian perhitungan pajak negara bagian. Memadukan metrik progres dengan **risiko**, **cacat**, dan **cakupan** menghasilkan gambaran seimbang. Menghitung "bug ditemukan" tanpa memperhatikan keparahan atau **defect detection percentage** juga dapat memberi insentif pada pencatatan salah ketik sepele sekaligus menyembunyikan gangguan yang lolos ke produksi.

:::predict Tim menyatakan uji unit CI otomatis mencapai cakupan pernyataan kode 92%, tetapi pelanggan tetap melaporkan pemotongan gaji yang salah setiap bulan. Dua perspektif metrik apa yang mungkin hilang?
Pertama, **cakupan kebutuhan dan risiko** mungkin tidak lengkap jika cabang aturan pajak atau kasus tepi tidak pernah masuk spesifikasi maupun pengujian. Kedua, **metrik cacat** seperti defect detection percentage (DDP) dan cacat produksi yang lolos menunjukkan apakah pengujian benar-benar menangkap kesalahan bermakna, bukan sekadar menjalankan baris kode dengan assertion lemah.
:::

## Laporan progres dibanding laporan penyelesaian pengujian

Pelaporan mengubah metrik mentah menjadi narasi terstruktur untuk keputusan manusia (FL-5.3.2, K2). CTFL v4.0 membedakan dua jenis laporan utama. Dalam ISO/IEC/IEEE 29119-3, laporan progres disebut *test status reports*.

| Atribut | Laporan progres pengujian | Laporan penyelesaian pengujian |
|---|---|---|
| **Waktu dibuat** | Berkala selama pemantauan dan pengendalian aktif, harian, per sprint, atau mingguan | Sekali saat proyek, rilis, tingkat pengujian, atau siklus selesai, idealnya setelah kriteria keluar terpenuhi |
| **Tujuan utama** | Mendukung **pengendalian pengujian** berkelanjutan: menandai penyimpangan lebih awal agar jadwal, staf, cakupan, atau rencana dapat disesuaikan | Merangkum upaya pengujian yang selesai, mengevaluasi mutu terhadap tujuan/kriteria keluar awal, dan memberi masukan untuk siklus mendatang |
| **Sumber data** | Alat pelacakan terkini, dasbor CI, pelacak cacat, catatan lingkungan harian | Laporan progres gabungan, backlog cacat akhir, cuplikan cakupan, catatan retrospektif |
| **Isi inti** | Periode pelaporan; progres dibanding rencana dan penyimpangan penting; hambatan aktif dan solusinya; metrik terkini; risiko baru/berubah; pengujian periode selanjutnya | Ringkasan eksekutif; evaluasi mutu dan pengujian terhadap tujuan/kriteria keluar; penyimpangan jadwal, durasi, dan upaya; hambatan dan solusi; metrik gabungan; risiko yang belum dimitigasi dan cacat belum diperbaiki; **pelajaran yang dipetik** |
| **Formalitas dan frekuensi** | Sering, biasanya ringan atau informal dalam tim Agile yang sama (atau ringkasan singkat untuk manajer) | Templat formal, dibuat sekali per tonggak, diarsipkan untuk audit dan estimasi historis |

Kedua laporan memiliki beberapa unsur yang sama, seperti metrik, hambatan/solusi, dan penyimpangan. Karena itu soal sering menguji **pembeda khusus**. Hanya **laporan progres** yang melihat ke depan dan menjelaskan pengujian untuk *periode pelaporan berikutnya* agar arahan pengendalian langsung dapat dibuat. Sebaliknya, hanya **laporan penyelesaian** yang mengevaluasi pencapaian akhir kriteria keluar untuk seluruh siklus, mencantumkan risiko belum dimitigasi dan cacat belum diperbaiki yang dibawa keluar siklus, serta mencatat **pelajaran yang dipetik** untuk meningkatkan estimasi dan proses berikutnya.

## Menyesuaikan komunikasi status dengan audiens

Laporan akurat pun gagal jika format atau frekuensinya keliru, atau isinya dipenuhi jargon yang diabaikan pembaca (FL-5.3.3, K2). Tim menyampaikan status pengujian lewat lima kanal utama:

1. **Komunikasi lisan**: standup, pairing di meja, huddle singkat, dan tinjauan sprint. Cepat dan interaktif untuk memperjelas nuansa, tetapi mudah terlupakan kecuali keputusan penting dicatat setelahnya.
2. **Dasbor**: tampilan pipeline CI/CD langsung, widget laporan uji unit JUnit, papan tugas Kanban, dan grafik burn-down sprint. Baik untuk transparansi berkelanjutan dan mendeteksi regresi mendadak jika semua orang memahami arti hijau dan merah.
3. **Kanal elektronik**: thread chat, pesan instan, dan ringkasan email. Efektif untuk pembaruan asinkron lintas sif atau eskalasi hambatan, tetapi bising jika tidak dikurasi.
4. **Dokumentasi daring**: wiki bersama, ringkasan pengujian berversi, dan halaman kesiapan rilis. Menjadi sumber kebenaran tunggal yang menghubungkan cacat, keputusan risiko, dan bukti pengujian.
5. **Laporan pengujian formal**: dokumen progres dan penyelesaian terstruktur sesuai ISO/IEC/IEEE 29119-3 atau templat industri teregulasi (layanan kesehatan, keuangan, otomotif).

Pemilihan kanal dan tingkat detail bergantung pada **kebutuhan audiens**, strategi pengujian organisasi, kewajiban regulasi, dan susunan tim:

- **Rekan tim (pengembang dan penguji lain)** terbantu oleh dasbor CI waktu nyata, pembaruan lisan ringkas, dan tautan langsung ke log uji gagal agar akar masalah dapat diperbaiki dalam hitungan menit.
- **Pemilik produk dan pemangku kepentingan bisnis** peduli pada kesiapan fitur, cacat yang terlihat pengguna, risiko produk tersisa, dan kelulusan kriteria penerimaan, bukan stack trace mentah atau jumlah uji unit.
- **Eksekutif dan dewan tata kelola rilis** memerlukan tren ringkas: status lanjut/tunda terhadap kriteria keluar, selisih biaya/jadwal, risiko kritis belum dimitigasi, dan bukti kepatuhan regulasi.
- **Tim tersebar atau lintas zona waktu** lebih mengandalkan ringkasan elektronik tertulis, dokumentasi daring terstruktur, dan laporan formal karena kabar informal di lorong tidak menjangkau rekan yang sedang tidur di zona waktu lain.

:::warning Jadikan metrik alat diagnosis, bukan hukuman
Jika bonus atau penilaian kinerja tim langsung dikaitkan dengan jumlah cacat atau kecepatan eksekusi, perilaku segera berubah: pengembang berhenti mencatat cacat secara terbuka dan penguji memecah alur sederhana menjadi rangkaian besar demi menaikkan jumlah lulus. Sajikan setiap metrik sebagai bukti pendukung keputusan untuk mengurangi risiko dan memperbaiki sistem penyampaian.
:::

## Menulis ulang pembaruan sprint penggajian

Untuk tim SaaS penggajian, laporan progres tengah sprint yang jujur mengganti judul menyesatkan "75% dijalankan" dengan fakta yang dapat ditindaklanjuti:

- **Status dibanding rencana:** Eksekusi keseluruhan mencapai 75% berdasarkan jumlah pengujian, tetapi **tertinggal pada cakupan berisiko tinggi** karena skrip pajak negara bagian (0% dijalankan) terhambat oleh dua lingkungan.
- **Metrik utama:** 14 cacat pajak baru berkeparahan tinggi masih terbuka; rata-rata perbaikan 36 jam; cakupan kebutuhan untuk perhitungan pajak inti 22%.
- **Hambatan dan solusi:** Pekerjaan sinkronisasi basis data staging gagal semalam; DevOps memulihkan snapshot sebelum pukul 13:00, sementara penguji menjalankan pemeriksaan kalkulasi stateless secara lokal.
- **Risiko baru/berubah:** Pengujian pajak negara bagian yang terlambat meningkatkan risiko salah hitung pemotongan triwulanan; mitigasi memerlukan pemulihan lingkungan dan prioritas ulang segera.
- **Rencana periode berikutnya/arahan:** Hentikan sementara pemeriksaan UI berisiko rendah, alihkan dua penguji ke verifikasi pajak setelah staging pulih, dan nilai ulang kesiapan rilis 48 jam sebelum cutover.

Pembaruan setengah halaman ini memberi pimpinan bukti untuk menyetujui arahan pengendalian, bukan memasuki hari peluncuran tanpa persiapan.

:::exam-lens Pembeda penting pada Bagian 5.3
Soal CTFL v4.0 sering memasangkan **pemantauan pengujian** (mengumpulkan informasi) dengan **pengendalian pengujian** (menerbitkan arahan korektif). Jika pilihan menjelaskan perubahan urutan uji, penambahan sumber daya, atau revisi kriteria keluar, itu **pengendalian pengujian**, bukan pemantauan. Untuk membandingkan laporan, cari **rencana pengujian periode berikutnya** (laporan progres) versus **pelajaran yang dipetik dan evaluasi kriteria keluar** (laporan penyelesaian). Pada soal komunikasi (FL-5.3.3), pilih jawaban yang menyesuaikan kanal, formalitas, dan rincian metrik dengan **audiens dan sebaran geografis**.
:::
