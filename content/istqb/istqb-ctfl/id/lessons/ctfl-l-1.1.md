---
id: ctfl-l-1.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.1]
lang: id
title: "Cakupan pengujian: tujuan, verifikasi, validasi, dan debugging"
summary: "Mendefinisikan pengujian perangkat lunak melampaui eksekusi pengujian, mengaitkan sembilan tujuan pengujian umum dengan konteks proyek, membedakan verifikasi dari validasi, dan memisahkan pengujian dari debugging."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Fundamentals of Testing
      - Business Outcomes
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - validation
      - confirmation
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Insiden promosi checkout di Northwind Shop
Dua jam setelah Northwind Shop menerapkan pembaruan checkout musiman, tim dukungan menerima 140 tiket dari pembeli yang kode promo 15%-nya hilang setiap kali mereka mengubah kecepatan pengiriman. Tim rekayasa bersikeras bahwa kode tersebut lulus semua asersi otomatis di pipeline pull request, sementara manajer produk menyebut tidak ada yang meninjau spesifikasi penumpukan promo yang telah direvisi sebelum pengembangan dimulai. Sebelum siapa pun mengubah kode produksi, tim memerlukan istilah bersama tentang apa yang seharusnya ditemukan pengujian, apa yang akan dilakukan debugging selanjutnya, dan keputusan apa yang sebenarnya perlu diambil pemangku kepentingan.
:::

## Lebih dari mengeklik tombol atau menjalankan asersi

Banyak tim menganggap pengujian perangkat lunak sebagai sinonim tahap akhir, yaitu menjalankan aplikasi lalu memeriksa penanda lulus atau gagal. Anggapan keliru ini mempersempit pengujian menjadi **eksekusi pengujian**, dan mengabaikan perencanaan, pemantauan, analisis, desain, implementasi, penyelesaian, serta pemeriksaan tanpa eksekusi seperti tinjauan persyaratan dan analisis kode statis. Dalam istilah ISTQB Foundation Level, pengujian perangkat lunak adalah rangkaian aktivitas terkoordinasi untuk mengungkap cacat dan menilai kualitas produk kerja perangkat lunak. Produk kerja yang sedang dievaluasi, baik cerita pengguna, skema OpenAPI, skrip migrasi basis data, maupun layanan checkout yang sudah diterapkan, disebut **objek pengujian**.

Pengujian memiliki dua bentuk umum. **Pengujian dinamis** menjalankan kode di lingkungan runtime, memberikan masukan, lalu membandingkan keluaran yang diamati dengan hasil yang diharapkan menggunakan teknik pengujian terstruktur. **Pengujian statis** memeriksa produk kerja tanpa menjalankannya. Tim dapat melakukan tinjauan terstruktur atas spesifikasi arsitektur atau menjalankan pemindai analisis statis pada kode sumber untuk menemukan kekurangan sebelum biner dikompilasi. Karena pengujian juga memerlukan penentuan prioritas risiko, perkiraan upaya, penjadwalan lingkungan, dan komunikasi status, pengujian merupakan disiplin teknis sekaligus aktivitas yang dikelola. Alat mempercepat eksekusi dan pelaporan, tetapi pengujian tetap merupakan pekerjaan intelektual yang menuntut pemahaman domain, penalaran analitis, pemikiran kritis, dan pemikiran sistem.

### Verifikasi dan validasi dalam rilis nyata

Kesalahpahaman umum lainnya menganggap pengujian hanya memeriksa apakah perangkat lunak cocok dengan spesifikasi tertulis. Hal ini mencakup **verifikasi**, yang menanyakan apakah objek pengujian memenuhi persyaratan yang ditentukan, kontrak antarmuka, dan aturan desain. **Validasi** melangkah lebih jauh: validasi menilai apakah perangkat lunak benar-benar memenuhi kebutuhan pengguna dan pemangku kepentingan dalam lingkungan operasional nyata.

Pertimbangkan insiden checkout Northwind Shop. Misalkan spesifikasi dengan jelas menyatakan bahwa pemilihan pengiriman ekspres menghapus kupon promo aktif, lalu insinyur menerapkan aturan tersebut persis tanpa kesalahan kode. Pemeriksaan otomatis lulus (**verifikasi berhasil**). Namun, pembeli sungguhan meninggalkan keranjang karena penghapusan diskon secara diam-diam mengejutkan mereka dan bertentangan dengan harapan pemasaran (**validasi gagal**). Kedua sudut pandang penting sebelum rilis diterapkan.

| Dimensi | Verifikasi | Validasi |
|---|---|---|
| Pertanyaan utama | Apakah objek pengujian memenuhi persyaratan yang ditentukan? | Apakah objek pengujian menyelesaikan kebutuhan pemangku kepentingan dalam operasi nyata? |
| Bukti utama | Spesifikasi desain, skema API, kriteria penerimaan, aturan regulasi | Alur kerja pengguna, uji coba mirip produksi, umpan balik kegunaan, pengujian penerimaan |
| Pola kegagalan umum | Kode mengabaikan aturan tertulis, misalnya menolak format promo yang valid | Spesifikasinya sendiri keliru atau tidak lengkap, misalnya menghapus diskon saat pengiriman diubah |
| Waktu dalam penyampaian | Tinjauan dan pemeriksaan komponen/sistem sepanjang penyampaian | Demo awal kepada pemangku kepentingan serta pemeriksaan penerimaan dan kesiapan operasional |

:::exam-lens Redaksi verifikasi dan validasi
Soal CTFL sering menggambarkan sistem yang mengikuti persyaratan yang ditulis dengan buruk, lalu menanyakan tujuan apa yang terlewat. Perhatikan frasa seperti "memenuhi spesifikasi" untuk verifikasi, dibanding "sesuai kebutuhan operasional atau harapan pemangku kepentingan" untuk validasi.
:::

## Memetakan sembilan tujuan pengujian umum

Tim menguji perangkat lunak karena alasan tertentu, bukan sekadar untuk tetap sibuk sampai hari rilis. Menurut CTFL v4.0.1, sembilan tujuan pengujian umum memandu fokus tim selama proyek:

1. **Mengevaluasi produk kerja**, seperti persyaratan, cerita pengguna, diagram arsitektur, dan kode sumber sebelum eksekusi dimulai.
2. **Memicu kegagalan dan menemukan cacat** selama eksekusi dinamis agar masalah terlihat sebelum ditemui pelanggan.
3. **Memastikan cakupan yang diwajibkan** atas objek pengujian, misalnya mencakup semua aturan kelayakan diskon atau cabang kode sumber tertentu.
4. **Mengurangi tingkat risiko** kualitas perangkat lunak yang tidak memadai pada alur penting seperti penagihan pembayaran atau perhitungan pajak.
5. **Memverifikasi pemenuhan persyaratan yang ditentukan** melalui pemeriksaan yang dapat ditelusuri terhadap spesifikasi fungsional dan nonfungsional.
6. **Memverifikasi kepatuhan** terhadap kewajiban kontraktual, hukum, dan regulasi seperti penanganan pembayaran PCI DSS atau standar aksesibilitas.
7. **Memberikan informasi kepada pemangku kepentingan** agar pemimpin produk, rekayasa, dan operasi dapat memutuskan persetujuan rilis berdasarkan bukti.
8. **Membangun keyakinan** atas kualitas objek pengujian ketika pengujian berjalan andal pada skenario utama tanpa mengungkap masalah berat.
9. **Memvalidasi kelengkapan dan kesesuaian tujuan** agar produk berperilaku sesuai harapan pemangku kepentingan dalam penggunaan nyata.

Perhatikan bagaimana **konteks mengubah urutan prioritas** tujuan tersebut. Dalam pembaruan cepat dasbor administrasi internal, verifikasi penyelesaian alur inti dan pemberian umpan balik risiko dengan cepat mungkin menjadi prioritas. Dalam migrasi buku besar bank, verifikasi kepatuhan, cakupan yang didukung keterlacakan, dan keyakinan pemangku kepentingan menjadi utama. Siklus hidup pengembangan perangkat lunak (SDLC) yang dipilih, tingkat pengujian, profil risiko produk, struktur perusahaan, tekanan persaingan, dan tenggat waktu pemasaran semuanya membentuk bobot tiap tujuan.

:::predict API penjadwalan layanan kesehatan lulus 98% pemeriksaan fungsional, dan tim hukum meminta bukti audit bahwa penanda persetujuan pasien tidak dapat dilewati. Dua tujuan pengujian apa yang mendorong permintaan ini?
**Memverifikasi kepatuhan pada persyaratan hukum/regulasi** dan **memberikan informasi kepada pemangku kepentingan**, serta mengurangi risiko kualitas yang tidak memadai. Walaupun perilaku fungsional tampak baik, kewajiban regulasi menjadikan bukti kepatuhan sebagai syarat rilis.
:::

## Memisahkan pengujian dari debugging

Di tim rekayasa yang sibuk, orang sering berkata "saya sedang menguji bug" padahal mereka memasang debugger dan menelusuri stack frame. Pengujian dan debugging adalah aktivitas berbeda dengan tujuan, keterampilan, dan sering kali penanggung jawab yang berbeda.

Saat **pengujian dinamis** dijalankan, tugasnya memicu kegagalan akibat cacat yang mendasarinya dan mencatat bukti yang dapat diamati dengan jelas, termasuk masukan, lingkungan, serta hasil yang diharapkan dibanding hasil aktual. Setelah kegagalan diamati, **debugging** mengambil alih sebagai aktivitas pengembangan untuk menemukan, menganalisis, dan menghilangkan cacat. Urutan debugging dinamis biasanya terdiri atas tiga langkah:

1. **Mereproduksi kegagalan**: membuat ulang kondisi persis yang menyebabkan kode promo hilang.
2. **Diagnosis**: memeriksa log, jejak, dan jalur kode untuk mengisolasi cacat, misalnya reset state React saat pemilih pengiriman mengubah state keranjang.
3. **Memperbaiki cacat**: memperbarui implementasi agar perubahan kecepatan pengiriman mempertahankan kode promo yang memenuhi syarat.

Saat **pengujian statis** langsung menemukan cacat, misalnya pemeriksaan null yang hilang ditandai linter atau kalimat ambigu ditemukan saat tinjauan spesifikasi, **reproduksi dan diagnosis tidak diperlukan**. Cacat sudah terlihat dalam produk kerja, sehingga debugging langsung berfokus menghilangkannya.

Setelah perbaikan diterapkan, pengujian dilanjutkan dalam dua bentuk terarah. Pertama, **pengujian konfirmasi** menjalankan kembali pengujian yang sebelumnya gagal, idealnya oleh orang yang sama, untuk memastikan cacat benar-benar sudah diselesaikan. Kedua, **pengujian regresi** memeriksa bagian sistem yang tidak terdampak, seperti perhitungan pajak, penukaran kartu hadiah, dan email konfirmasi pesanan, untuk memastikan perbaikan tidak menimbulkan efek samping yang tidak diinginkan.

| Aktivitas | Pemicu utama | Tujuan inti | Penanggung jawab umum | Langkah berikut setelah selesai |
|---|---|---|---|---|
| Pengujian dinamis | Kasus pengujian atau charter pada perangkat lunak yang berjalan | Memicu kegagalan dan mengevaluasi kualitas | Tester atau pengembang | Laporkan kegagalan untuk debugging atau perbarui status rilis |
| Pengujian statis | Produk kerja yang sedang ditinjau atau dianalisis | Menemukan cacat langsung tanpa menjalankan kode | Peninjau, pengembang, atau alat statis | Hilangkan cacat langsung, tanpa perlu reproduksi |
| Debugging | Kegagalan yang dilaporkan pengujian dinamis atau temuan statis langsung | Mereproduksi, mendiagnosis, dan memperbaiki cacat | Pengembang | Serahkan build yang diperbarui untuk pengujian konfirmasi |
| Pengujian konfirmasi | Cacat yang diperbaiki tersedia dalam build baru | Memverifikasi bahwa kegagalan awal tidak lagi terjadi | Tester yang menemukan masalah, jika memungkinkan | Tutup cacat dan mulai pemeriksaan regresi |
| Pengujian regresi | Perbaikan atau perubahan di bagian mana pun dari sistem | Menemukan efek samping yang tidak diinginkan di area yang tidak berubah | Rangkaian otomatis atau tester | Laporkan kesiapan rilis atau cacat baru |

:::warning Jangan samakan pengujian konfirmasi dengan debugging
Pengembang yang menelusuri perbaikan lokal melalui IDE sedang melakukan debugging, bukan pengujian konfirmasi independen. Sampai skenario awal yang gagal dijalankan ulang pada build terintegrasi dan pemeriksaan regresi mencakup perilaku di sekitarnya, cacat tidak boleh dinyatakan selesai untuk rilis.
:::

## Lab interaktif: triase kegagalan checkout

Ikuti insiden Northwind Shop di bawah untuk membedakan tujuan pengujian, temuan statis dan dinamis, debugging, serta verifikasi setelah perbaikan.

```oca-lab
{
  "id": "ctfl-l-1-1-triage",
  "type": "branch",
  "title": "Kegagalan promo checkout: triase pengujian dan debugging",
  "prompt": "Kode promo pembeli hilang setiap kali kecepatan pengiriman berubah di Northwind Shop. Pilih tindakan yang tepat pada setiap langkah.",
  "trademark": "ISTQB adalah merek dagang terdaftar milik International Software Testing Qualifications Board. OpenCert Academy independen dan tidak berafiliasi dengan atau didukung oleh ISTQB.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "Tiket dukungan melaporkan promo 15% hilang setelah pengiriman standar diubah menjadi ekspres. Kode lulus pengujian unit CI. Apa langkah pertama untuk beralih dari tiket ke tindakan rekayasa?",
      "choices": [
        {
          "label": "Nyatakan masalah sebagai kegagalan pengujian karena pengujian unit lulus, lalu langsung terapkan hotfix",
          "verdict": "avoid",
          "outcome": "Melewatkan diagnosis dan berisiko memicu gangguan sekunder",
          "explain": "Lulus pengujian unit hanya mengurangi risiko, bukan membuktikan bahwa tidak ada cacat. Mengirim hotfix tanpa mereproduksi dan mendiagnosis kegagalan berisiko merusak logika pajak atau pembayaran."
        },
        {
          "label": "Reproduksi kegagalan dengan masukan keranjang dan perubahan pengiriman yang persis, lalu diagnosis mutasi state saat debugging",
          "next": "s2",
          "verdict": "best",
          "outcome": "Batas yang jelas antara kegagalan teramati dan debugging",
          "explain": "Pengujian dinamis mengungkap kegagalan; debugging kemudian mereproduksinya, menemukan cacat mendasar pada kode atau pengelolaan state, dan menerapkan perbaikan terarah."
        },
        {
          "label": "Hapus persyaratan fitur promo dari spesifikasi agar pengujian yang ada tetap lulus",
          "verdict": "avoid",
          "outcome": "Mengorbankan validasi demi dokumentasi",
          "explain": "Melemahkan persyaratan agar sesuai dengan perilaku cacat menyembunyikan kebutuhan nyata pemangku kepentingan. Pemeriksaan verifikasi menjadi lulus, tetapi validasi dipastikan gagal."
        }
      ]
    },
    "s2": {
      "prompt": "Saat diagnosis, insinyur juga menemukan kalimat ambigu dalam spesifikasi PR: 'recalculate discounts when cart updates', tanpa menjelaskan apakah promo harus dipertahankan. Jenis temuan apakah ini?",
      "choices": [
        {
          "label": "Kegagalan runtime dinamis yang perlu direproduksi di staging",
          "verdict": "avoid",
          "outcome": "Mencampuradukkan cacat produk kerja statis dengan kegagalan dinamis",
          "explain": "Kalimat ambigu dalam spesifikasi adalah cacat pada produk kerja statis. Tidak perlu menjalankan perangkat lunak atau mereproduksi kegagalan runtime untuk memperjelas dan memperbaikinya."
        },
        {
          "label": "Cacat yang ditemukan pada produk kerja statis dan dapat langsung dihilangkan tanpa reproduksi",
          "next": "s3",
          "verdict": "best",
          "outcome": "Penanganan pengujian statis yang tepat",
          "explain": "Pengujian statis langsung mengidentifikasi cacat dalam dokumen atau kode sumber. Karena itu debugging dapat langsung menghapus ambiguitas tanpa langkah reproduksi saat runtime."
        }
      ]
    },
    "s3": {
      "prompt": "Pengembang mengonfirmasi perbaikan yang mempertahankan kode promo valid saat pengiriman berubah. Pasangan pengujian apa yang harus dijalankan sebelum Northwind menerapkan patch?",
      "choices": [
        {
          "label": "Hanya pengembang menelusuri baris yang diubah secara lokal dengan debugger",
          "verdict": "avoid",
          "outcome": "Berhenti pada debugging tanpa konfirmasi independen",
          "explain": "Pemeriksaan lokal dengan debugger mengonfirmasi maksud pengembang, bukan kesiapan rilis. Cara itu melewatkan pengujian konfirmasi formal pada build dan regresi jalur checkout terkait."
        },
        {
          "label": "Pengujian konfirmasi untuk skenario promo awal yang gagal, idealnya oleh tester yang sama, ditambah pengujian regresi pajak, total pengiriman, dan kartu hadiah",
          "verdict": "best",
          "outcome": "Siklus pengujian lengkap setelah perbaikan",
          "explain": "Pengujian konfirmasi memeriksa bahwa cacat awal telah dihilangkan, sedangkan pengujian regresi memastikan perubahan state keranjang tidak memengaruhi perhitungan checkout di sekitarnya."
        }
      ]
    }
  }
}
```

## Menerapkan batas ini dalam tim penyampaian Anda

Sebelum memulai pengujian sprint atau rilis, tuliskan dua atau tiga tujuan pengujian utama secara eksplisit di dalam rencana pengujian atau catatan awal cerita. Padukan pemeriksaan dinamis pada build yang berjalan dengan pemeriksaan statis pada spesifikasi dan pull request, serta tetapkan aturan serah terima yang jelas: tester dan pemeriksaan otomatis menyediakan bukti kegagalan yang dapat direproduksi, pengembang melakukan debugging untuk menemukan dan menghilangkan cacat akar, lalu rangkaian konfirmasi dan regresi memvalidasi build hasilnya sebelum persetujuan rilis.
