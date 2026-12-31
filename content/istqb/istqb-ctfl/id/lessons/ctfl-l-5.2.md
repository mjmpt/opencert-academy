---
id: ctfl-l-5.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.2]
lang: id
title: "Manajemen risiko: risiko proyek, risiko produk, analisis, dan pengendalian"
summary: "Hitung tingkat risiko dari kemungkinan dan dampak, bedakan risiko proyek dari risiko produk, gunakan analisis risiko produk untuk menentukan cakupan dan ketelitian pengujian, serta pilih respons pengendalian termasuk mitigasi, penerimaan, transfer, dan kontingensi."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://csrc.nist.gov/glossary/term/risk_management
    title: "NIST CSRC Glossary: Risk Management"
    checked: '2026-12-30'
    expect: ["risk management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Triase di bawah tekanan tenggat pada platform telemedis
Penyedia telemedis meluncurkan modul perpanjangan resep yang diperbarui untuk 40 klinik. Dengan hanya lima hari pengujian tersisa, QA menemukan dua belas kemungkinan masalah: peringatan interaksi obat mungkin tidak muncul, resepsionis klinik mungkin bingung dengan modal konfirmasi, vendor gateway SMS staging terlambat dua hari, dan engineer otomatisasi utama mengambil cuti medis mendadak. Tidak mungkin menguji setiap layar dengan kedalaman sama. Manajemen risiko memberi tim cara disiplin untuk memisahkan ancaman penyampaian dari ancaman mutu perangkat lunak, lalu memusatkan jam pengujian terbatas pada dampak yang paling merugikan.
:::

## Atribut risiko dan cara kerja tingkat risiko

Dalam pengujian perangkat lunak, **risiko** adalah kejadian, bahaya, ancaman, atau situasi potensial di masa depan yang jika terjadi menimbulkan dampak buruk (FL-5.2.1, K1). Jika masalah sudah terjadi, itu bukan lagi risiko, melainkan **isu** aktif yang perlu ditangani.

Dua atribut mendasar menjelaskan setiap risiko:

- **Kemungkinan risiko:** probabilitas kejadian merugikan. Secara matematis, kemungkinan berada ketat di antara nol dan satu (0 < p < 1). Probabilitas 0 berarti mustahil, sedangkan probabilitas 1 berarti kepastian, bukan risiko yang belum pasti.
- **Dampak risiko (kerugian):** tingkat keparahan konsekuensi jika risiko terjadi, diukur dalam kerugian finansial, keterlambatan jadwal, gangguan pengguna, denda regulasi, kerusakan reputasi, atau bahaya keselamatan.

Penggabungan kemungkinan dan dampak menghasilkan **tingkat risiko**, skor prioritas untuk memutuskan urgensi dan ketelitian respons. Tingkat lebih tinggi membutuhkan penanganan lebih kuat dan perhatian lebih awal.

Tim menentukan tingkat risiko dengan tiga gaya:

- **Kuantitatif:** mengalikan nilai numerik kemungkinan dan dampak. Contohnya probabilitas 0.4 dikalikan biaya gangguan $50,000 menghasilkan eksposur harapan $20,000.
- **Kualitatif:** memetakan kategori seperti Rendah, Sedang, dan Tinggi ke **matriks risiko**. Kemungkinan Tinggi yang digabung dampak Tinggi, misalnya, menghasilkan tingkat Kritis.
- **Hibrida:** memakai skala angka (misalnya 1 sampai 5 untuk kemungkinan dan dampak) untuk menghitung skor 1 sampai 25, lalu membagi skor ke kategori warna Rendah, Sedang, Tinggi, Kritis untuk laporan eksekutif.

Penggunaan analisis dan pengendalian risiko untuk memilih, memprioritaskan, dan mengelola aktivitas uji disebut **pengujian berbasis risiko**. Pendekatan ini menerapkan prinsip bahwa pengujian menyeluruh mustahil dilakukan dengan mengarahkan verifikasi terdalam ke area yang kegagalannya paling merugikan.

## Risiko proyek dibanding risiko produk

ISTQB CTFL v4.0 membagi risiko pengujian menjadi dua kategori berbeda (FL-5.2.2, K2). Kebingungan di antaranya menghasilkan respons buruk karena kekurangan staf vendor tidak dapat diperbaiki dengan lebih banyak uji nilai batas.

| Dimensi | Risiko proyek | Risiko produk |
|---|---|---|
| **Fokus utama** | Manajemen dan kendali proyek pengujian serta proses penyampaian | Karakteristik mutu produk perangkat lunak itu sendiri (selaras dengan ISO/IEC 25010) |
| **Kategori umum** | Organisasi (hasil terlambat, estimasi tidak akurat, pemotongan anggaran); orang (kesenjangan keterampilan, konflik, pergantian staf, komunikasi buruk); teknis (perluasan cakupan, alat kurang memadai); pemasok (keterlambatan pihak ketiga, vendor bangkrut) | Cacat fungsional (fitur hilang/salah, kalkulasi keliru), keandalan (crash), efisiensi kinerja (respons lambat, algoritme buruk), kegunaan (UI membingungkan), keamanan (kerentanan), kemudahan pemeliharaan (arsitektur buruk) |
| **Konsekuensi saat terjadi** | Tenggat terlewat, anggaran membengkak, cakupan berkurang, tujuan uji tidak dapat diselesaikan | Pengguna tidak puas, pendapatan atau kepercayaan hilang, pihak ketiga terdampak, beban help desk, biaya pemeliharaan tinggi, denda regulasi, atau cedera/kematian pada sistem yang sangat kritis bagi keselamatan |
| **Contoh telemedis** | Vendor gateway SMS staging terlambat dua hari; engineer otomatisasi utama cuti | Peringatan interaksi obat tidak muncul; modal konfirmasi membingungkan staf klinik |
| **Pemilik mitigasi utama** | Manajer pengujian, manajer proyek, pemimpin penyampaian, atau pengadaan | Pengembang, arsitek, pemilik produk, engineer keamanan, dan penguji |

**Risiko proyek dapat menyebabkan risiko produk** jika tidak dikelola. Saat engineer otomatisasi cuti (risiko proyek) dan tidak ada pengganti untuk menjalankan regresi, bug kalkulasi yang tidak ditemukan dapat lolos ke produksi (risiko produk yang terwujud). Namun, pisahkan kedua kategori dalam daftar risiko karena tindakan mitigasi awalnya sangat berbeda.

:::predict Startup pembayaran menemukan dua risiko pada pagi yang sama: (1) lisensi alat uji beban cloud berakhir tiga hari sebelum pengujian musim puncak; dan (2) logika pembulatan mata uang mungkin menghilangkan pecahan sen pada pengembalian dana. Mana risiko proyek dan mana risiko produk?
Lisensi alat uji beban yang akan kedaluwarsa adalah **risiko proyek** (kategori teknis/pemasok) yang mengancam jadwal dan kemampuan eksekusi pengujian. Kesalahan pembulatan mata uang adalah **risiko produk** (ketepatan fungsional) yang berdampak pada pelanggan dan kepatuhan keuangan.
:::

## Analisis risiko produk: identifikasi dan penilaian

Manajemen risiko terbagi dalam dua fase berkelanjutan: **analisis risiko** (memahami risiko) dan **pengendalian risiko** (bertindak dan memeriksa hasilnya). Dalam pengujian, **analisis risiko produk** membangun kesadaran bersama agar tim memusatkan upaya uji di tempat yang paling efektif mengurangi risiko produk tersisa. Idealnya kegiatan dimulai sejak awal SDLC, pada pengumpulan kebutuhan atau perencanaan rilis, bukan menunggu kode selesai.

Analisis risiko produk terdiri atas dua aktivitas (FL-5.2.3, K2):

1. **Identifikasi risiko:** menyusun daftar menyeluruh tentang kemungkinan kegagalan produk. Tim mengumpulkan pandangan dari pemilik produk, pengembang, penguji, dukungan, kepatuhan, dan terkadang pengguna bidang terkait melalui curah pendapat, lokakarya, wawancara, tinjauan cacat historis, daftar periksa, atau diagram sebab-akibat.
2. **Penilaian risiko:** mengelompokkan risiko (misalnya keamanan, kinerja, akurasi penagihan), memberi nilai kemungkinan dan dampak, menghitung tingkat risiko, mengurutkan prioritas, dan mengusulkan opsi penanganan. Pengelompokan penting karena risiko dalam kategori sama sering memiliki strategi mitigasi bersama, seperti rangkaian keamanan API otomatis dan tinjauan matriks peran untuk risiko bypass otorisasi.

Setelah dinilai, analisis risiko produk membentuk **cakupan dan ketelitian pengujian** melalui enam cara:

- **Cakupan uji:** menentukan fitur, integrasi, dan alur pengguna yang wajib diuji serta area berisiko rendah yang cukup diperiksa ringan.
- **Tingkat dan jenis uji:** memilih tingkat yang tepat (komponen, integrasi, sistem, penerimaan) dan jenis yang sesuai, misalnya uji beban untuk risiko throughput atau uji penetrasi untuk risiko injeksi.
- **Teknik dan sasaran cakupan:** memilih teknik lebih ketat (misalnya BVA tiga nilai atau cakupan cabang dibanding cakupan pernyataan) untuk logika berisiko tinggi.
- **Estimasi upaya:** mengalokasikan lebih banyak jam dan kasus uji ke modul berisiko tinggi daripada halaman informasi statis.
- **Prioritas:** menjadwalkan risiko tertinggi lebih dahulu agar cacat kritis ditemukan saat masih ada waktu untuk memperbaikinya.
- **Aktivitas selain pengujian:** menentukan apakah perlindungan tambahan diperlukan, seperti desain ulang arsitektur, audit kode formal, deployment canary, atau pelatihan pengembang tambahan.

## Pengendalian risiko produk: mitigasi, penerimaan, transfer, dan kontingensi

Setelah menganalisis risiko produk, tim melakukan **pengendalian risiko produk** (FL-5.2.4, K2), yang menggabungkan **mitigasi risiko** (melaksanakan tindakan untuk menurunkan tingkat risiko) dengan **pemantauan risiko** (melacak keberhasilan tindakan, mengumpulkan data baru, dan menemukan risiko baru).

Empat respons strategis berlaku untuk risiko produk yang dianalisis:

1. **Mitigasi (pengurangan):** tindakan proaktif untuk menurunkan kemungkinan, dampak, atau keduanya. Pengujian terutama memitigasi risiko produk dengan menemukan cacat lebih awal agar diperbaiki sebelum rilis. Taktik khusus mencakup menugaskan penguji dengan keahlian sesuai, meningkatkan independensi pengujian, tinjauan dan analisis statis, teknik uji lebih kuat dan sasaran cakupan lebih tinggi, pengujian nonfungsional terarah, serta rangkaian dinamis dan regresi.
2. **Penerimaan:** memutuskan tidak menambah upaya mitigasi karena biayanya melebihi kerugian yang diharapkan atau risiko tersisa berada dalam toleransi pemangku kepentingan. Penerimaan harus disengaja, terdokumentasi, dan disetujui pihak yang bertanggung jawab, bukan terjadi karena kelalaian.
3. **Transfer:** memindahkan konsekuensi finansial atau operasional kepada pihak ketiga, misalnya membeli asuransi tanggung gugat siber, memakai pemroses pembayaran eksternal untuk menanggung paparan penyimpanan kartu PCI, atau memasukkan ganti rugi tingkat layanan ke kontrak pemasok. Transfer biasanya mengurangi dampak bagi organisasi, bukan menghapus cacat perangkat lunaknya.
4. **Perencanaan kontingensi:** menyiapkan prosedur cadangan yang aktif *hanya jika* risiko terjadi di produksi, seperti feature flag untuk rollback instan, circuit breaker untuk menonaktifkan widget rekomendasi yang kelebihan beban, atau alur faks manual ke apotek saat resep elektronik luring.

:::warning Pengujian mengurangi risiko produk, tetapi tidak menjamin risiko nol
Pengujian berbasis risiko yang teliti tetap menyisakan **risiko residual**. Pengujian mendeteksi cacat pada jalur dan kondisi yang diperiksa, tetapi tidak dapat membuktikan tidak adanya kegagalan untuk setiap input atau lingkungan masa depan. Padukan mitigasi lewat pengujian dengan pemantauan serta prosedur rollback atau kontingensi yang jelas untuk jalur produksi kritis.
:::

## Skenario interaktif: triase risiko produk telemedis

Telusuri dua keputusan terkait peluncuran perpanjangan resep telemedis dalam skenario keputusan interaktif berikut. Cocokkan respons dengan jenis dan tingkat risiko yang sebenarnya.

```oca-lab
{
  "id": "ctfl-l-5-2-risk-triage",
  "type": "branch",
  "title": "Triase analisis dan pengendalian risiko produk",
  "prompt": "Dengan lima hari pengujian tersisa sebelum peluncuran perpanjangan resep di 40 klinik, triase skenario berisiko tertinggi dan pilih strategi pengendalian risiko yang paling kuat.",
  "trademark": "ISTQB adalah merek dagang terdaftar dari International Software Testing Qualifications Board. OpenCert Academy independen dan tidak berafiliasi dengan atau didukung oleh ISTQB.",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "Empat risiko tertulis di papan. Mana yang perlu segera dimitigasi sebagai risiko produk melalui desain dan eksekusi pengujian lebih mendalam?",
      "choices": [
        {
          "label": "Vendor gateway SMS staging mengirim sandbox pengujian terlambat dua hari",
          "verdict": "avoid",
          "outcome": "Risiko proyek salah diklasifikasikan sebagai risiko produk",
          "explain": "Sandbox vendor yang terlambat adalah risiko proyek (masalah pemasok) yang mengancam jadwal. Eskalasi ke manajemen proyek atau gunakan stub gateway sementara, alih-alih menghabiskan jam desain uji klinis untuk menganggapnya risiko cacat perangkat lunak."
        },
        {
          "label": "Peringatan interaksi obat mungkin tidak muncul untuk obat yang saling bertentangan (kemungkinan sedang, dampak keselamatan pasien katastrofik)",
          "next": "control",
          "verdict": "best",
          "outcome": "Risiko produk tertinggi diprioritaskan lebih dahulu",
          "explain": "Bahkan dengan kemungkinan sedang, dampak keselamatan pasien yang katastrofik menghasilkan tingkat risiko Kritis. Dalam pengujian berbasis risiko, risiko produk ini mendapat prioritas utama, tinjauan klinis spesialis, dan cakupan uji paling ketat."
        },
        {
          "label": "Font banner pemasaran tampil 1 piksel lebih sempit di tablet lama (kemungkinan rendah, dampak kosmetik)",
          "verdict": "avoid",
          "outcome": "Risiko kosmetik berdampak rendah didahulukan daripada keselamatan pasien",
          "explain": "Kemungkinan rendah dan dampak yang dapat diabaikan menghasilkan tingkat risiko Rendah. Menghabiskan hari prarilis yang terbatas untuk hal ini bertentangan dengan pengujian berbasis risiko. Risiko ini cocok untuk penerimaan terdokumentasi atau penundaan."
        }
      ]
    },
    "control": {
      "prompt": "Pengembang menambal mesin peringatan interaksi, sementara tersisa tiga hari sebelum peluncuran. Kombinasi pengendalian risiko produk mana yang paling kuat?",
      "choices": [
        {
          "label": "Transfer risiko hanya lewat asuransi vendor dan lewati uji regresi agar tanggal peluncuran terpenuhi",
          "verdict": "avoid",
          "outcome": "Ketergantungan berbahaya pada transfer risiko",
          "explain": "Asuransi mungkin menutup biaya hukum setelah dampak terjadi, tetapi tidak mencegah pasien menerima obat yang bertentangan. Risiko keselamatan pasien tinggi memerlukan mitigasi aktif sebelum rilis."
        },
        {
          "label": "Tugaskan penguji independen yang berpengalaman di bidang terkait, jalankan analisis statis serta uji tabel keputusan dan batas untuk aturan interaksi, ulangi pemeriksaan regresi, dan siapkan rollback kontingensi dengan feature flag",
          "verdict": "best",
          "outcome": "Mitigasi berlapis disertai perencanaan kontingensi",
          "explain": "Pengendalian risiko produk yang kuat memadukan pemeriksaan statis preventif, pengujian dinamis terarah dengan cakupan tinggi oleh penguji terampil dan independen, serta rencana kontingensi konkret (rollback dan pemeriksaan klinisi manual) jika kasus tepi tak terduga muncul di produksi."
        },
        {
          "label": "Terima risiko tersisa secara lisan saat standup karena pengembang yakin dengan patch mereka",
          "verdict": "avoid",
          "outcome": "Penerimaan risiko informal tanpa verifikasi",
          "explain": "Keyakinan pengembang bukan bukti pengujian. Risiko keselamatan pasien Kritis memerlukan verifikasi formal dan tata kelola eksekutif, bukan persetujuan lisan informal."
        }
      ]
    }
  }
}
```

:::exam-lens Mengenali jebakan manajemen risiko pada CTFL v4.0
Pada soal Bagian 5.2, tentukan dahulu apakah situasi menggambarkan **risiko proyek** (penyampaian, anggaran, staf, vendor, alat, perluasan cakupan) atau **risiko produk** (kegagalan atribut mutu yang terlihat pengguna/pemangku kepentingan). Perhatikan istilah absolut: kemungkinan berada ketat di antara 0 dan 1, penerimaan risiko perlu evaluasi sadar pemangku kepentingan dan bukan sikap apatis, sedangkan transfer mengalihkan *konsekuensi*, bukan menghapus cacat. Terakhir, **pemantauan risiko** bukan kotak centang sekali saja; kegiatan ini memeriksa keberhasilan mitigasi dan mendeteksi risiko baru akibat perubahan kode terlambat.
:::
