---
id: ctfl-l-4.5
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.5]
lang: id
title: "Pendekatan pengujian berbasis kolaborasi: user story, kriteria penerimaan, dan ATDD"
summary: "Beralih dari deteksi cacat ke pencegahan cacat melalui penulisan user story kolaboratif (3C dan INVEST), klasifikasikan kriteria penerimaan berbasis skenario dan aturan, serta turunkan kasus uji ATDD positif, negatif, dan nonfungsional sebelum pengodean."
origin: ai-draft
sources:
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect:
      - working software
      - customer collaboration
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect:
      - Product Backlog
      - Definition of Done
      - Scrum Team
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Traceability glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - traceability
      - requirements
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Tiga peran menemukan dua arti berbeda dari "pengembalian dana instan"
Seorang pemilik produk meminta *"pengembalian dana instan untuk pesanan yang dibatalkan."* Pengembang menafsirkan permintaan itu sebagai webhook pengembalian dana asinkron dalam lima menit. Penguji mengira dana harus muncul secara sinkron sebelum animasi tombol berhenti, sedangkan dukungan pelanggan berharap pengembalian sebagian juga didukung. Menulis pengujian hanya *setelah* pengodean akan menjamin pengerjaan ulang. Mempertemukan bisnis, pengembangan, dan pengujian *sebelum* implementasi memperjelas setiap aturan sejak awal dan mengubah contoh bersama menjadi pengujian yang dapat dijalankan.
:::

## Mencegah cacat melalui kolaborasi

Teknik black-box, white-box, dan berbasis pengalaman terutama berfokus pada **deteksi cacat** setelah spesifikasi atau build tersedia. **Pendekatan pengujian berbasis kolaborasi** menambahkan langkah yang lebih kuat: **pencegahan cacat**. Dengan mempertemukan perwakilan bisnis, pengembang, dan penguji sejak awal untuk memperjelas kebutuhan dan menyusun contoh konkret bersama, tim menghilangkan ambiguitas sebelum satu baris kode yang salah pun ditulis.

Perubahan ini bertumpu langsung pada prinsip Agile tentang **kolaborasi dengan pelanggan** dan kepemilikan bersama di antara **Scrum Team** dan **Product Backlog**.

## Penulisan user story kolaboratif (FL-4.5.1)

**User story** menjelaskan satu bagian fungsionalitas yang bernilai bagi pengguna atau pembeli sistem. Templat yang banyak digunakan memuat **siapa**, **apa**, dan **mengapa**:

> *"Sebagai [peran], saya ingin [tujuan/fitur], sehingga [nilai bisnis yang dihasilkan bagi peran tersebut]."*

Contoh: *"Sebagai pelanggan lama, saya ingin membatalkan sendiri pesanan yang belum dikirim, sehingga saya bisa memperbaiki kesalahan pemesanan tanpa menunggu dukungan."*

### 3C dalam setiap user story

**3C** dari Ron Jeffries mengingatkan tim bahwa tiket tertulis bukan keseluruhan kebutuhan:

| C | Makna | Artefak atau kegiatan praktis |
|---|---|---|
| **Card** | Media ringkas yang menjelaskan story | Kartu indeks, catatan tempel, atau item Product Backlog di pelacak |
| **Conversation** | Dialog berkelanjutan yang menjelaskan cara perangkat lunak akan digunakan | Penyempurnaan backlog, pemetaan contoh, curah pendapat, pemetaan pikiran (lisan atau terdokumentasi) |
| **Confirmation** | Kondisi konkret yang membuktikan story telah selesai | **Kriteria penerimaan** untuk validasi dan pengujian penerimaan |

Penulisan story kolaboratif sering menggunakan **curah pendapat** dan **pemetaan pikiran**. Menggabungkan **tiga sudut pandang** ("Three Amigos": **bisnis**, **pengembangan**, dan **pengujian**) membentuk pemahaman bersama. Bisnis menjelaskan nilai, pengembang menilai kelayakan dan batasan, sedangkan penguji menemukan jalur negatif dan celah keterujian yang terlewat.

### Kriteria kualitas INVEST

User story yang baik memenuhi akronim **INVEST** (Bill Wake):

| Huruf | Sifat | Pemeriksaan praktis saat penyempurnaan |
|---|---|---|
| **I** | **Independent** | Dapatkah story ini dibuat dan dirilis tanpa menunggu story lain yang belum dimulai? |
| **N** | **Negotiable** | Apakah hasil dijelaskan tanpa mengunci detail UI atau kode terlalu dini? |
| **V** | **Valuable** | Apakah story memberi manfaat jelas kepada pengguna akhir atau pembeli? |
| **E** | **Estimable** | Apakah tim cukup memahami cakupan untuk memperkirakan upaya? |
| **S** | **Small** | Apakah ukurannya cukup kecil untuk diselesaikan dalam satu iterasi? |
| **T** | **Testable** | Dapatkah pemangku kepentingan menjelaskan dengan jelas cara memverifikasi lulus atau gagal? |

Perhatikan sinyal peringatan dalam **Testable**: jika pemangku kepentingan tidak bisa menjelaskan cara menguji story, biasanya story itu **tidak jelas**, **tidak memiliki nilai nyata bagi pengguna**, atau menunjukkan bahwa pemangku kepentingan memerlukan panduan pengujian untuk merumuskan pemeriksaan konkret.

:::predict Sebuah item Product Backlog berbunyi: "Tingkatkan lapisan cache basis data agar skalabilitas lebih baik." Sifat INVEST mana yang paling lemah?
Item ini gagal pada **Valuable** (tidak ada manfaat bagi pengguna atau bisnis yang dikaitkan dengan suatu peran) dan **Testable** ("skalabilitas lebih baik" tidak memiliki ambang lulus/gagal terukur). Sifat **Small** dan **Estimable** juga mungkin gagal kecuali cakupannya dipersempit ke sasaran latensi atau throughput tertentu.
:::

## Format kriteria penerimaan (FL-4.5.2)

**Kriteria penerimaan** menetapkan kondisi tepat yang harus dipenuhi implementasi user story agar dapat diterima pemangku kepentingan. Dalam pengujian, kriteria ini mewakili **kondisi pengujian** yang diturunkan dari tahap **Conversation** pada story.

Kriteria penerimaan memiliki lima tujuan konkret:

1. **Menetapkan cakupan**: memperjelas hal yang termasuk dalam story dan hal yang menjadi tiket berikutnya.
2. **Membangun kesepakatan pemangku kepentingan**: menyelaraskan bisnis, pengembang, dan penguji pada satu sasaran yang tidak ambigu.
3. **Mencakup skenario positif dan negatif**: mencatat alur normal yang diharapkan serta penanganan kesalahan dan aturan penolakan.
4. **Mengarahkan pengujian penerimaan**: menjadi dasar langsung bagi uji penerimaan user story dan ATDD.
5. **Mendukung perencanaan dan estimasi yang akurat**: mengungkap kompleksitas tersembunyi sebelum komitmen sprint.

### Format berbasis skenario dan berbasis aturan

Tim biasanya mendokumentasikan kriteria penerimaan dengan salah satu dari dua gaya standar berikut (format khusus apa pun boleh dipakai selama jelas dan tidak ambigu):

| Format | Struktur | Paling sesuai untuk | Contoh (pembatalan pesanan mandiri) |
|---|---|---|---|
| **Berbasis skenario** *(misalnya Given/When/Then dari BDD)* | `Given` [prasyarat/konteks], `When` [tindakan/peristiwa], `Then` [hasil yang diharapkan] | Alur kerja pengguna, perilaku yang bergantung pada status, otomatisasi BDD yang dapat dijalankan | **Given** pesanan berstatus `Paid` dan belum dikirim, **When** pelanggan mengeklik `Cancel order`, **Then** status menjadi `Cancelled` dan pengembalian penuh masuk antrean |
| **Berbasis aturan** *(daftar butir atau tabel input-output)* | Aturan verifikasi berbentuk butir atau matriks kondisi/hasil ringkas | Aturan validasi, rumus bisnis, tabel parameter, aturan multi-kolom | Hanya pesanan berstatus `Draft` atau `Paid` yang dapat dibatalkan; pesanan `Shipped` atau `Delivered` menampilkan pesan yang mengarahkan pengguna ke Pengembalian |

Tim sering memadukan kedua format pada satu story: daftar aturan ringkas untuk batas kebijakan serta dua atau tiga skenario Given/When/Then untuk alur ujung-ke-ujung utama.

## Acceptance Test-Driven Development (ATDD) (FL-4.5.3)

**ATDD** adalah praktik kolaboratif **test-first**. Anggota tim dari berbagai sudut pandang (pelanggan/bisnis, pengembang, dan penguji) membuat kasus uji penerimaan **sebelum mengimplementasikan user story**.

### Alur kerja ATDD langkah demi langkah

1. **Lokakarya spesifikasi**: pihak bisnis, pengembang, dan penguji menganalisis user story lalu menyusun atau menyempurnakan kriteria penerimaannya bersama. Aturan yang hilang, pertentangan, dan ungkapan kabur diselesaikan langsung dalam percakapan ini.
2. **Membuat kasus uji (contoh)**: seluruh tim (atau penguji secara individual) mengubah kriteria penerimaan menjadi **kasus uji** konkret. Kasus ini sering disebut **contoh**, karena dalam ATDD contoh dan pengujian merupakan artefak yang sama. Teknik klasik (EP, BVA, tabel keputusan, transisi status, dan tebakan kesalahan) membantu memilih nilai yang tepat tanpa membuat pengujian berlebihan.
3. **Mengurutkan kasus uji secara strategis**:
   - Mulai dengan kasus uji **positif** untuk memastikan perilaku normal berjalan tanpa kesalahan.
   - Tambahkan kasus uji **negatif** untuk memverifikasi penolakan, status tidak valid, izin, dan kegagalan batas.
   - Tambahkan pemeriksaan kualitas **nonfungsional** yang relevan (misalnya batas waktu respons, aksesibilitas, atau aturan kegunaan).
4. **Menjaga cakupan tetap ketat dan tidak berulang**: nyatakan pengujian dalam bahasa alami yang dipahami semua pemangku kepentingan (prasyarat, input, pascakondisi). Setiap karakteristik user story harus tercakup, **tidak ada pengujian yang melampaui cakupan story**, dan **tidak ada dua pengujian yang memeriksa karakteristik sama secara berulang**.
5. **Mengimplementasikan dan mengotomatiskan**: jika dituangkan dalam format kerangka otomatisasi pengujian (seperti Gherkin/Cucumber atau spesifikasi tabular), pengembang menulis kode produksi dan glue otomatisasinya bersama. Uji penerimaan menjadi **kebutuhan yang dapat dijalankan** dan menjaga keterlacakan yang terus diperbarui antara aturan bisnis dan perangkat lunak yang berfungsi.

### Contoh ATDD: penukaran kupon e-commerce

**User story**: *"Sebagai pelanggan yang sudah masuk, saya ingin menerapkan kode promo persentase saat checkout, sehingga saya mendapat diskon yang memenuhi syarat pada subtotal pesanan."*

**Kriteria penerimaan berbasis aturan**:
- Kode aktif yang valid mengurangi subtotal barang (tidak termasuk ongkos kirim) untuk keranjang sekurangnya `$50.00`.
- Kode kedaluwarsa atau keranjang di bawah `$50.00` ditolak dengan alasan yang jelas dan jumlah total tidak berubah.
- Hanya satu kode promo yang berlaku untuk setiap pesanan.
- Validasi merespons dalam 500 ms pada beban normal.

**Kasus uji ATDD turunan (urutan positif -> negatif -> nonfungsional)**:

| ID | Jenis | Teknik yang diterapkan | Given (prasyarat) | When (input/tindakan) | Then (pascakondisi/hasil yang diharapkan) |
|---|---|---|---|---|---|
| **AT-1** | Positif | EP (valid) | Pengguna masuk, subtotal `$100.00`, kode aktif 10% `SAVE10` | Menerapkan `SAVE10` | Diskon `$10.00` ditampilkan; subtotal menjadi `$90.00`; ongkos kirim tidak berubah |
| **AT-2** | Positif (batas) | BVA 2 nilai | Pengguna masuk, subtotal tepat `$50.00`, kode aktif `SAVE10` | Menerapkan `SAVE10` | Diskon `$5.00` ditampilkan; subtotal menjadi `$45.00` |
| **AT-3** | Negatif | BVA 2 nilai | Pengguna masuk, subtotal `$49.99`, kode aktif `SAVE10` | Menerapkan `SAVE10` | Ditolak dengan pesan minimum belanja; total tetap `$49.99` |
| **AT-4** | Negatif | EP (tidak valid) | Pengguna masuk, subtotal `$100.00`, kode kedaluwarsa `OLD20` | Menerapkan `OLD20` | Ditolak dengan pesan kode kedaluwarsa; diskon tetap `$0.00` |
| **AT-5** | Negatif | Aturan / tebakan kesalahan | Pengguna masuk, keranjang `$100.00` dengan `SAVE10` sudah diterapkan | Mencoba menerapkan kode kedua `BONUS5` | Ditolak atau diminta mengikuti aturan penggantian; kedua diskon tidak pernah ditumpuk |
| **AT-6** | Nonfungsional | Pemeriksaan kinerja | Pengguna masuk, keranjang `$100.00`, kode aktif `SAVE10` | Mengirim kode promo | Respons diskon muncul dalam `500 ms` |

Contoh ini memenuhi semua aturan ATDD dengan jelas: pemangku kepentingan bisa membaca setiap baris, ketepatan black-box (`$50.00` dibanding `$49.99`) mencegah bug batas sebelum pengodean, tidak ada pengujian yang mengulang aturan lain, dan tidak ada bagian yang keluar dari cakupan story kupon (misalnya pengembalian dana kartu hadiah ditangani pada story terpisah).

:::warning Jangan mengubah lokakarya ATDD menjadi skrip klik UI yang berlebihan
Tulis uji penerimaan untuk **perilaku bisnis** (prasyarat, input, pascakondisi yang diharapkan), bukan pemilih CSS yang rapuh atau koordinat piksel. Mengikat kebutuhan yang dapat dijalankan pada tata letak UI tingkat rendah menimbulkan banyak pekerjaan pemeliharaan setiap kali posisi tombol berubah.
:::

:::exam-lens Jebakan ujian CTFL v4.0 untuk Bab 4.5
- **Pencegahan cacat dibanding deteksi cacat**: pendekatan berbasis kolaborasi berfokus pada **pencegahan cacat** melalui pemahaman bersama, berbeda dari teknik yang semata-mata berorientasi deteksi.
- **3C**: **Card**, **Conversation**, **Confirmation**. Kriteria penerimaan adalah **Confirmation**.
- **INVEST**: **Independent, Negotiable, Valuable, Estimable, Small, Testable**.
- **Format kriteria penerimaan**: **Berbasis skenario** (`Given/When/Then`) dibanding **berbasis aturan** (butir atau pemetaan input-output dalam tabel).
- **Urutan dan ketelitian ATDD**: lokakarya spesifikasi lebih dahulu -> pengujian **positif**, lalu **negatif**, lalu **nonfungsional**. Hindari pengujian berulang dan cakupan di luar user story.
:::
