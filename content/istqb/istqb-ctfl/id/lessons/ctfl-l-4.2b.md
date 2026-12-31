---
id: ctfl-l-4.2b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: id
title: "Pengujian tabel keputusan: tabel lengkap, gabungan, entri terbatas, dan entri diperluas"
summary: "Modelkan aturan bisnis multi-kondisi yang kompleks dengan tabel keputusan entri terbatas dan entri diperluas, buang aturan yang tidak mungkin, minimalkan kolom berulang, hitung cakupan aturan layak, dan berlatih memakai evaluator kebijakan checkout interaktif."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Test Analysis]
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [black box testing, functional]
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [validation, confirmation]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Promosi bertabrakan diam-diam saat checkout liburan
Tim e-commerce menetapkan tiga tiket promosi terpisah: anggota loyalitas mendapat potongan 10%, pesanan senilai `$100` atau lebih berhak mendapat pengiriman gratis, dan barang flash sale tidak boleh digabungkan dengan diskon anggota. Tidak ada yang memetakan ketiga aturan bersama-sama. Pada akhir pekan peluncuran, anggota loyalitas membeli elektronik flash sale senilai `$120` dan menerima diskon terlarang serta pengiriman ekspres gratis. Margin turun sampai bagian keuangan menghentikan promosi. Tabel keputusan mengubah aturan tertulis yang kusut menjadi matriks jelas yang memperlihatkan setiap kombinasi yang hilang atau bertentangan.
:::

## Kapan menggunakan pengujian tabel keputusan (FL-4.2.3)

Partisi ekuivalensi dan analisis nilai batas tepat untuk bidang dan rentang individual. Namun, perangkat lunak bisnis sering menggabungkan **beberapa kondisi yang saling berinteraksi** untuk menentukan tindakan. **Pengujian tabel keputusan** adalah teknik kotak hitam khusus untuk persyaratan yang hasilnya bergantung pada kombinasi kondisi.

Tiap tabel keputusan mengatur logika ke dalam baris dan kolom:

- **Baris atas (kondisi)**: masukan, flag, atau predikat bisnis yang dievaluasi sebelum tindakan.
- **Baris bawah (tindakan)**: hasil, perhitungan, izin, atau pembaruan status.
- **Kolom (aturan keputusan)**: satu kombinasi nilai kondisi unik beserta tindakan persis yang harus dijalankan.

Tabel keputusan juga berguna sebagai pemeriksaan **pengujian statis** saat menganalisis persyaratan: sel tindakan kosong mengungkap kelalaian, aturan duplikat dengan keluaran berbeda mengungkap kontradiksi, dan kolom yang tidak mungkin mengungkap redaksi yang ceroboh.

### Notasi tabel standar CTFL v4.0

| Bagian | Simbol | Arti |
|---|---|---|
| **Kondisi** | `T` | Kondisi benar/terpenuhi |
| **Kondisi** | `F` | Kondisi salah/tidak terpenuhi |
| **Kondisi** | `-` | **Tidak relevan** (don't care): nilai tidak memengaruhi hasil tindakan |
| **Kondisi** | `N/A` | **Tidak mungkin**: kondisi secara logika tidak dapat berlaku dalam aturan ini |
| **Tindakan** | `X` | Tindakan harus dilakukan |
| **Tindakan** | *(kosong)* | Tindakan **tidak** boleh dilakukan |

Tim boleh memakai simbol khusus seperti `Y`/`N` atau `Yes`/`No` selama keterangannya tidak ambigu.

## Tabel keputusan entri terbatas dan entri diperluas

Tabel keputusan memiliki dua bentuk struktur, bergantung pada apakah baris hanya memuat flag Boolean atau kategori bernilai banyak:

| Fitur | Tabel entri terbatas | Tabel entri diperluas |
|---|---|---|
| **Nilai kondisi** | Hanya Boolean (`T`, `F`, juga `-` atau `N/A`) | Banyak nilai (rentang, partisi, kode seperti `Gold`, `Silver`, `Guest`) |
| **Nilai tindakan** | Hanya Boolean (`X` atau kosong) | Banyak nilai (misalnya persentase diskon `0%`, `10%`, `20%`, atau tingkat pengiriman `Standard`, `Express`) |
| **Jumlah aturan tabel lengkap** | `2^n` untuk `n` kondisi Boolean | Hasil perkalian jumlah nilai (`k1 * k2 * ... * kn`) |
| **Paling sesuai** | Flag kebijakan biner, gerbang kelayakan, pemeriksaan akses | Harga bertingkat, bracket pajak, matriks pengiriman |

Sebagai contoh, tabel pengiriman **entri diperluas** dapat menyimpan satu baris `Order total` dengan nilai `< $50`, `$50 to $99`, `>= $100`, bukan tiga baris Boolean. Bentuk entri diperluas tetap ringkas ketika masukan mewakili partisi ekuivalensi yang jelas.

## Contoh: tabel keputusan lengkap dan gabungan

Pertimbangkan aturan checkout e-commerce dengan **tiga kondisi Boolean** (`n = 3`), yang menghasilkan `2^3 = 8` kolom dalam **tabel keputusan lengkap (belum diminimalkan)**:

- **C1**: Apakah pelanggan anggota **loyalitas**?
- **C2**: Apakah pesanan berisi **barang berbahaya atau terlalu besar**?
- **C3**: Apakah subtotal pesanan **`>= $100`**?

Aturan bisnis:
1. Barang berbahaya atau terlalu besar **tidak pernah** mendapat pengiriman gratis atau diskon ekspres (biaya pengiriman berlaku; diskon loyalitas 10% tetap berlaku untuk anggota yang memenuhi syarat).
2. Pesanan tanpa barang berbahaya senilai **`>= $100`** mendapat **pengiriman gratis**.
3. Anggota loyalitas mendapat **diskon 10%**, apa pun subtotalnya.

### Tabel keputusan entri terbatas lengkap (8 aturan)

| Kondisi / Tindakan | R1 | R2 | R3 | R4 | R5 | R6 | R7 | R8 |
|---|---|---|---|---|---|---|---|---|
| **C1: Anggota loyalitas?** | T | T | T | T | F | F | F | F |
| **C2: Berbahaya/terlalu besar?** | T | T | F | F | T | T | F | F |
| **C3: Subtotal >= $100?** | T | F | T | F | T | F | T | F |
| **A1: Terapkan diskon 10%** | X | X | X | X | | | | |
| **A2: Berikan pengiriman gratis** | | | X | | | | X | |
| **A3: Kenakan pengiriman standar** | X | X | | X | X | X | | X |

Perhatikan pasangan kolom yang hasilnya sama:

- **R1 dan R2** sama-sama menerapkan `A1` dan `A3` tanpa memedulikan C3 (`T` atau `F`). Gabungkan menjadi satu aturan dengan `C3 = -`.
- **R5 dan R6** sama-sama hanya menerapkan `A3` tanpa memedulikan C3 (`T` atau `F`). Keduanya juga dapat digabung dengan `C3 = -`.

### Tabel keputusan gabungan (diminimalkan, 6 aturan)

| Kondisi / Tindakan | R1+2 | R3 | R4 | R5+6 | R7 | R8 |
|---|---|---|---|---|---|---|
| **C1: Anggota loyalitas?** | T | T | T | F | F | F |
| **C2: Berbahaya/terlalu besar?** | T | F | F | T | F | F |
| **C3: Subtotal >= $100?** | `-` | T | F | `-` | T | F |
| **A1: Terapkan diskon 10%** | X | X | X | | | |
| **A2: Berikan pengiriman gratis** | | X | | | X | |
| **A3: Kenakan pengiriman standar** | X | | X | X | | X |

Menggabungkan kolom ketika kondisi tidak memengaruhi hasil mengurangi kasus uji dari **8 menjadi 6** tanpa kehilangan kelengkapan logika. (Algoritme minimisasi aljabar formal di luar cakupan silabus CTFL v4.0; pada ujian, gabungkan pasangan yang jelas secara visual.)

### Menangani kombinasi yang tidak mungkin

Misalkan aturan domain pada fitur checkout **lain** berbunyi: *"Akun tamu tidak dapat memiliki tingkat anggota loyalitas."* Jika C1 adalah `Logged-in user?` dan C2 adalah `Active loyalty tier?`, kombinasi `(C1 = F, C2 = T)` **mustahil secara logika** (aturan **tidak mungkin**).

- Tandai sel kondisi yang mustahil dengan `N/A` atau **hapus seluruh kolom** saat membuat rangkaian uji yang dapat dijalankan.
- Kolom tidak mungkin **dikeluarkan** dari penyebut cakupan karena tidak ada masukan uji valid yang dapat menjalankannya.

:::predict Tabel kebijakan dimulai dengan 4 kondisi Boolean (`2^4 = 16` kolom penuh). Analisis menemukan 4 kolom tidak mungkin. Berapa skor cakupan jika rangkaian uji menjalankan 9 kolom layak yang berbeda?
Penyebut hanya menghitung kolom layak: `16-4 = 12` kolom. Jadi cakupan adalah `9 / 12 * 100 = 75%` (bukan `9 / 16 = 56.25%`).
:::

## Perhitungan cakupan dan pertumbuhan eksponensial

Dalam pengujian tabel keputusan, **butir cakupan** adalah kolom dengan kombinasi kondisi **layak**:

```text
Decision Table Coverage (%) = (Exercised feasible columns / Total feasible columns) * 100
```

Cakupan **100%** berarti setidaknya satu kasus uji dijalankan untuk setiap kolom layak, baik pada tabel layak lengkap maupun bentuk gabungannya yang benar.

Tabel lengkap bertambah **secara eksponensial** sesuai jumlah kondisi Boolean (`2^n`):

| Kondisi Boolean (`n`) | Kolom tabel penuh (`2^n`) | Mitigasi praktis |
|---|---|---|
| 3 | 8 | Uji semua kolom layak secara langsung |
| 4 | 16 | Hapus aturan tidak mungkin; gabungkan kondisi tak relevan |
| 6 | 64 | Minimalkan dengan agresif dan prioritaskan aturan berisiko tinggi |
| 10 | 1,024 | Pisahkan sub-tabel independen atau pilih berdasarkan risiko |

Memecah tabel besar menjadi tabel lebih kecil dan padu (misalnya aturan harga terpisah dari aturan pengiriman) membuat pemeliharaan realistis sambil mempertahankan cakupan kuat.

## Lab interaktif: evaluasi aturan kebijakan diskon dan pengiriman checkout

Gunakan evaluator kebijakan di bawah untuk mensimulasikan aturan bisnis yang berinteraksi dan menghasilkan keputusan **ALLOW** atau **DENY** (evaluasi **deny-overrides**: aturan `DENY` eksplisit yang aktif mengungguli aturan `ALLOW`, sedangkan permintaan yang tidak cocok ditolak secara implisit). Ubah kotak centang agar setiap permintaan checkout memperoleh keputusan yang diharapkan.

```oca-lab
{
  "id": "ctfl-l-4-2b-decision-policy",
  "type": "policy",
  "title": "Evaluator aturan keputusan diskon dan pengiriman checkout",
  "prompt": "Atur kebijakan agar anggota loyalitas mendapat diskon dan pengiriman gratis pada pesanan standar, pesanan besar tamu mendapat pengiriman gratis, dan barang berbahaya serta diskon loyalitas tamu tetap diblokir.",
  "trademark": "ISTQB adalah merek dagang terdaftar dari International Software Testing Qualifications Board. OpenCert Academy independen dan tidak berafiliasi dengan atau didukung oleh ISTQB.",
  "rules": [
    {"id":"r1-member-discount","effect":"ALLOW","subject":"loyalty_member","action":"apply:Discount10","resource":"Cart*","enabled":true},
    {"id":"r2-member-free-ship","effect":"ALLOW","subject":"loyalty_member","action":"ship:FreeStandard","resource":"CartStandard","enabled":false},
    {"id":"r3-guest-large-free-ship","effect":"ALLOW","subject":"guest_over100","action":"ship:FreeStandard","resource":"CartStandard","enabled":false},
    {"id":"r4-block-hazardous-free","effect":"DENY","subject":"*","action":"ship:FreeStandard","resource":"CartHazardous","enabled":false},
    {"id":"r5-legacy-guest-discount","effect":"ALLOW","subject":"guest_over100","action":"apply:Discount10","resource":"Cart*","enabled":true}
  ],
  "requests": [
    {"label":"Anggota loyalitas membeli keranjang standar (diskon 10%)","subject":"loyalty_member","action":"apply:Discount10","resource":"CartStandard","expect":"ALLOW","explain":"Aturan loyalitas r1 yang aktif memberikan diskon anggota 10%."},
    {"label":"Anggota loyalitas mengirim keranjang standar >= $100 (pengiriman gratis)","subject":"loyalty_member","action":"ship:FreeStandard","resource":"CartStandard","expect":"ALLOW","explain":"Aktifkan r2 agar pesanan loyalitas yang memenuhi syarat mendapat pengiriman standar gratis."},
    {"label":"Tamu membeli keranjang standar >= $100 (pengiriman gratis)","subject":"guest_over100","action":"ship:FreeStandard","resource":"CartStandard","expect":"ALLOW","explain":"Aktifkan r3 untuk memberikan pengiriman standar gratis pada keranjang tamu yang memenuhi syarat."},
    {"label":"Anggota loyalitas meminta pengiriman gratis untuk keranjang berbahaya","subject":"loyalty_member","action":"ship:FreeStandard","resource":"CartHazardous","expect":"DENY","explain":"Aktifkan r4 agar aturan DENY eksplisit mengungguli fasilitas pengiriman untuk barang berbahaya."},
    {"label":"Tamu meminta diskon loyalitas 10% untuk keranjang standar","subject":"guest_over100","action":"apply:Discount10","resource":"CartStandard","expect":"DENY","explain":"Nonaktifkan aturan lama salah konfigurasi r5 agar tamu tidak dapat mengambil diskon anggota."}
  ]
}
```

Perhatikan bagaimana aturan `DENY` eksplisit untuk keranjang berbahaya memblokir pengiriman gratis meskipun aturan `ALLOW` cocok dengan tingkat pelanggan. Ini mencerminkan cara mesin kebijakan nyata mengodekan baris pengecualian dalam tabel keputusan gabungan.

:::warning Jangan gabungkan aturan dengan efek samping berbeda
Sebelum menggabungkan dua kolom, pastikan **setiap baris tindakan** sama, termasuk pencatatan log, notifikasi audit, atau pesan kesalahan. Menggabungkan kolom yang memiliki nilai pengembalian utama sama tetapi peringatan email berbeda akan menyembunyikan cacat.
:::

:::exam-lens Jebakan tabel keputusan CTFL v4.0 FL-4.2.3
- Ukuran tabel penuh untuk `n` kondisi Boolean adalah **`2^n`**. Periksa hitungan sebelum mengurangi kolom tidak mungkin.
- **Keluarkan aturan tidak mungkin** dari penyebut cakupan dan periksa apakah aturan gabungan `-` mewakili dua kolom yang disatukan saat memetakan kasus uji.
- Bedakan **entri terbatas** (`T`/`F`, `X`/kosong) dari **entri diperluas** (partisi mult nilai, rentang, atau hasil bernama).
- Tabel keputusan sangat baik untuk **menemukan kekosongan dan kontradiksi persyaratan**, sehingga berguna untuk tinjauan statis sekaligus desain pengujian dinamis.
:::
