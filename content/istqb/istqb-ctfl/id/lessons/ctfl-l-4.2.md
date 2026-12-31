---
id: ctfl-l-4.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: id
title: "Partisi ekuivalensi dan analisis nilai batas (2 nilai dan 3 nilai)"
summary: "Partisikan masukan dan keluaran ke kelas ekuivalensi yang saling terpisah, hitung cakupan EP dan Each Choice, lalu turunkan pengujian BVA 2 nilai dan 3 nilai dengan perhitungan cakupan."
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
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest unit testing framework (Python Docs)"
    checked: '2026-12-30'
    expect: [test case, test suite]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Bug satu angka pada batas minimum pesanan untuk kupon
Layanan checkout ritel memberikan diskon loyalitas 10% untuk total pesanan bilangan bulat dari `$10` sampai `$50`, termasuk kedua batas. Pesanan di bawah `$10` tidak mendapat diskon, sedangkan pesanan di atas `$50` masuk tingkat lain. Pengembang keliru menulis `if total < 50:` alih-alih `if total <= 50:`. Uji cepat dengan `$25` lolos, tetapi setiap pelanggan yang memesan tepat `$50` mendapat tingkat yang salah. Partisi ekuivalensi mengelompokkan rentang secara sistematis, sedangkan analisis nilai batas menyasar tepi tempat bug satu angka sering tersembunyi.
:::

## Dasar partisi ekuivalensi (FL-4.2.1)

**Partisi ekuivalensi (EP)** membagi data menjadi subset yang disebut **partisi ekuivalensi**, berdasarkan dugaan bahwa objek uji memperlakukan setiap anggota partisi dengan cara sama. Jika menguji satu nilai wakil menemukan cacat, nilai lain dari partisi yang sama seharusnya menemukan cacat yang sama. Karena itu, satu nilai per partisi memberi cakupan luas dengan pengulangan minimal.

Partisi dapat menggambarkan hampir semua elemen data: masukan dan keluaran pengguna, parameter konfigurasi, status internal, interval waktu, atau bidang API. Partisi bisa:

- **Kontinu atau diskret**, misalnya rentang suhu atau kuantitas bilangan bulat.
- **Berurutan atau tak berurutan**, misalnya usia numerik atau kode metode pembayaran `CARD`, `BANK`, `CASH`.
- **Berhingga atau tak berhingga**, misalnya kode status HTTP valid atau semua bilangan bulat di atas `100`.

Dua aturan matematis berlaku untuk partisi valid: partisi harus **tidak kosong** dan **tidak boleh saling tumpang tindih**. Setiap nilai dalam domain termasuk tepat ke satu partisi.

### Partisi valid dan tidak valid

- **Partisi valid** berisi nilai yang menurut spesifikasi harus diterima dan diproses secara normal.
- **Partisi tidak valid** berisi nilai yang harus ditolak, diabaikan, atau ditangani melalui jalur kesalahan, atau nilai yang pemrosesannya tidak ditentukan dalam spesifikasi. Tim perlu menyepakati definisi valid dan tidak valid untuk tiap fitur. Satu organisasi dapat menganggap nol tidak valid untuk bidang kuantitas, sedangkan organisasi lain dapat menganggapnya sebagai tindakan mengosongkan keranjang yang valid.

### Contoh EP: kuantitas pesanan bilangan bulat (1 sampai 100)

Misalkan API gudang menerima bilangan bulat `quantity` antara `1` dan `100`, termasuk batasnya. Pesanan `1` sampai `10` membayar ongkos kirim standar, `11` sampai `100` memperoleh ongkos kirim grosir, dan nilai di luar `1..100` ditolak.

| ID partisi | Rentang/nilai | Validitas | Perilaku yang diharapkan | Nilai wakil |
|---|---|---|---|---|
| **P1** | `< 1` (misalnya `0`, `-5`) | Tidak valid | Mengembalikan `400 Bad Request` | `0` |
| **P2** | `1` sampai `10` | Valid | Terima dengan ongkos kirim standar | `5` |
| **P3** | `11` sampai `100` | Valid | Terima dengan ongkos kirim grosir | `42` |
| **P4** | `> 100` (misalnya `101`, `500`) | Tidak valid | Mengembalikan `400 Bad Request` | `150` |

Pisahkan **partisi tidak valid**, jangan gabungkan `< 1` dan `> 100` ke satu kelas tidak valid generik. Menguji `0` saja tidak membuktikan bahwa pemeriksaan penolakan batas atas tersedia.

### Mengukur cakupan EP dan Each Choice

Dalam EP, setiap partisi teridentifikasi, baik valid maupun tidak valid, adalah **butir cakupan**:

```text
EP Coverage (%) = (Number of exercised partitions / Total number of identified partitions) * 100
```

Jika rangkaian uji menjalankan `5` dan `42` dari tabel di atas (mencakup P2 dan P3, melewatkan P1 dan P4), cakupan EP adalah `2 / 4 * 100 = 50%`. Cakupan EP **100%** mengharuskan setiap partisi valid dan tidak valid diuji setidaknya sekali.

Jika fitur memiliki **beberapa parameter independen** (misalnya `quantity` dengan 4 partisi dan `region` dengan 3 partisi), kriteria gabungan paling sederhana adalah **cakupan Each Choice**. Setiap partisi dari tiap parameter harus muncul setidaknya dalam satu kasus uji. Dalam contoh ini, **4 kasus uji** cukup untuk cakupan Each Choice 100% (satu nilai region diulang pada kasus keempat), bukan semua `4 * 3 = 12` pasangan. Each Choice **tidak** memeriksa kombinasi parameter; gunakan tabel keputusan atau pendekatan pairwise jika interaksi berisiko.

:::predict Formulir pemesanan tiket menerima jumlah penumpang 1 sampai 6, termasuk batasnya (bilangan bulat), dan kelas kursi `Economy`, `Business`, atau `First`. Berapa **jumlah minimum** kasus uji untuk mencapai cakupan Each Choice 100% yang mencakup jumlah penumpang valid dan tidak valid?
Jumlah penumpang memiliki **3 partisi**: tidak valid rendah (`< 1`), valid (`1..6`), dan tidak valid tinggi (`> 6`). Kelas kursi memiliki **3 partisi valid** (ditambah 1 partisi tidak valid jika kode tak valid dimungkinkan). Dengan mengabaikan kelas kursi tak valid, **3 kasus uji** mencakup ketiga partisi penumpang dan ketiga kelas kursi secara paralel, misalnya `(0, Economy)`, `(3, Business)`, dan `(8, First)`. Dalam praktik, hindari menggabungkan dua masukan tidak valid dalam satu kasus jika pemeriksaan pertama menutupi pemeriksaan kedua.
:::

## Analisis nilai batas (FL-4.2.2)

**Analisis nilai batas (BVA)** memusatkan data uji pada tepi partisi ekuivalensi. Pengembang sering salah menempatkan operator relasional (`<` alih-alih `<=`, `>` alih-alih `>=`), membuat kesalahan indeks satu angka, atau menghilangkan pemeriksaan batas.

BVA hanya berlaku pada **partisi berurutan**, yaitu elemen memiliki urutan bermakna dan semua nilai di antaranya termasuk dalam partisi yang sama. BVA dapat digunakan untuk total numerik, usia, panjang string, dan tanggal kalender, tetapi **tidak** untuk himpunan tak berurutan seperti kode negara atau warna.

### BVA 2 nilai dan BVA 3 nilai

CTFL v4.0 menetapkan dua varian BVA yang berbeda pada butir cakupan tiap batas:

| Aspek | BVA 2 nilai | BVA 3 nilai |
|---|---|---|
| **Butir cakupan per batas** | **2 butir**: nilai batas dan **tetangga terdekatnya** di partisi sebelah | **3 butir**: nilai batas dan **kedua** tetangga langsungnya, satu di dalam dan satu di luar |
| **Menyertakan butir nonbatas?** | Tidak, setiap butir tepat di tepi partisi | Ya, mencakup satu tetangga bagian dalam di tiap batas |
| **Ketelitian** | Standar, jumlah pengujian lebih sedikit | Lebih tinggi, menangkap mutasi relasional yang luput dari BVA 2 nilai |
| **Rumus cakupan** | `(Exercised 2-value items / Total 2-value items) * 100` | `(Exercised 3-value items / Total 3-value items) * 100` |

### Contoh hitung: rentang bilangan bulat `[10, 50]`

Misalkan ambang kode promo bilangan bulat: nilai `< 10` tidak valid/tidak memenuhi syarat, `10` sampai `50` memenuhi syarat, dan `> 50` berada di luar tingkat promo. Batas minimum partisi valid adalah `10`, dan maksimum adalah `50`.

| Titik batas | Butir cakupan BVA 2 nilai | Butir cakupan BVA 3 nilai |
|---|---|---|
| Tepi bawah (`10`, tetangga tidak valid `9`) | `9`, `10` | `9`, `10`, `11` |
| Tepi atas (`50`, tetangga tidak valid `51`) | `50`, `51` | `49`, `50`, `51` |
| **Total butir cakupan unik** | **4 butir**: `{9, 10, 50, 51}` | **6 butir**: `{9, 10, 11, 49, 50, 51}` |

Hitung contoh skor cakupan:

- Jika rangkaian uji menjalankan `{10, 25, 50}`:
  - Untuk **BVA 2 nilai**, butir yang tercakup adalah `{10, 50}` (`25` bukan butir batas). Cakupan = `2 / 4 * 100 = 50%`.
  - Untuk **BVA 3 nilai**, butir yang tercakup adalah `{10, 50}` (`25` bukan batas atau tetangga). Cakupan = `2 / 6 * 100 = 33.3%`.
- Jika rangkaian uji menjalankan `{9, 10, 50, 51}`:
  - Untuk **BVA 2 nilai**: `4 / 4 * 100 = 100%`.
  - Untuk **BVA 3 nilai**: `4 / 6 * 100 = 66.7%` (nilai `11` dan `49` belum ada).

### Mengapa BVA 3 nilai menangkap bug yang luput dari BVA 2 nilai

Misalkan spesifikasi menyatakan: *"Berikan kupon ketika `amount <= 10`."* Pengembang keliru menulis `if amount == 10:` alih-alih `if amount <= 10:`.

- **BVA 2 nilai** memilih `10` (batas `<= 10`) dan `11` (tetangga terdekat di `> 10`). Nilai `10` seharusnya diterima dan diterima (LULUS); `11` seharusnya ditolak dan ditolak (LULUS). Cacat **luput**.
- **BVA 3 nilai** memilih `9`, `10`, dan `11`. Nilai `9` seharusnya diterima, tetapi ditolak (GAGAL: cacat langsung ditemukan).

Ingat skenario ini: ketika operator yang salah mengubah uji rentang menjadi uji kesamaan (atau bergeser dua langkah), BVA 2 nilai dapat lolos begitu saja, sedangkan tetangga bagian dalam pada BVA 3 nilai dapat menangkapnya.

:::warning Perhatikan presisi data saat menghitung tetangga
"Tetangga terdekat" bergantung pada **inkremen tipe data**. Untuk dolar bilangan bulat, tetangga di bawah `10` adalah `9`. Untuk mata uang yang dibulatkan hingga dua desimal, tetangga tepat di bawah `10.00` adalah `9.99`, bukan `9.00`. Periksa tipe dan presisi data dalam spesifikasi sebelum memilih nilai batas.
:::

## Lab Python interaktif: membuat himpunan BVA 2 nilai dan 3 nilai

Perbaiki `bva_2(low, high)` dan `bva_3(low, high)` agar mengembalikan daftar butir cakupan batas 2 nilai dan 3 nilai yang tepat untuk partisi bilangan bulat tertutup `[10, 50]`. Klik **Run & Check** untuk menguji kode di browser.

```oca-lab
{
  "id": "ctfl-l-4-2-bva-lab",
  "type": "code",
  "lang": "python",
  "file": "bva_check.py",
  "title": "Buat butir cakupan BVA 2 nilai dan 3 nilai",
  "prompt": "Perbaiki bva_2 dan bva_3 agar menghasilkan butir 2 nilai terurut [9, 10, 50, 51] dan butir 3 nilai [9, 10, 11, 49, 50, 51] untuk rentang bilangan bulat tertutup [10, 50].",
  "trademark": "ISTQB adalah merek dagang terdaftar dari International Software Testing Qualifications Board. OpenCert Academy independen dan tidak berafiliasi dengan atau didukung oleh ISTQB.",
  "hint": "bva_2 mengembalikan [low-1, low, high, high+1]. bva_3 menambahkan tetangga bagian dalam low+1 dan high-1.",
  "starter": "def bva_2(low, high):\n    # TODO: include low-1, low, high, and high+1\n    return [low, high]\n\ndef bva_3(low, high):\n    # TODO: include both neighbors of low and both neighbors of high\n    return [low-1, low, high, high+1]\n\nprint(bva_2(10, 50))\nprint(bva_3(10, 50))\n",
  "diagnostics": [
    {"match": "TODO", "why": "Ganti kedua komentar TODO dan kembalikan daftar nilai batas lengkap."}
  ],
  "tests": [
    {"name": "Mencetak daftar BVA 2 nilai dan 3 nilai yang tepat", "expectOutput": "[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]", "okMsg": "Kumpulan BVA 2 nilai (4 butir) dan 3 nilai (6 butir) cocok untuk [10, 50].", "failMsg": "Keluaran yang diharapkan:\n[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]"},
    {"name": "Menghitung tetangga bagian dalam secara dinamis", "mustMatch": "low\\s*\\+\\s*1", "failMsg": "Gunakan low+1 dan high-1 di dalam bva_3, jangan angka yang ditulis langsung."},
    {"name": "Tidak memakai daftar keluaran yang ditulis langsung", "mustNotMatch": "\\[9,\\s*10,\\s*11", "failMsg": "Turunkan daftar dari parameter low dan high, bukan dengan menulis literal langsung."}
  ]
}
```

## Hindari penghitungan ganda pada batas bersama

Jika dua partisi bilangan bulat **valid** bersentuhan langsung (misalnya `P1 = 1..10` dan `P2 = 11..20`), nilai batasnya tumpang tindih pada BVA 3 nilai:

- Batas maksimum P1 (`10`) menghasilkan `{9, 10, 11}`.
- Batas minimum P2 (`11`) menghasilkan `{10, 11, 12}`.
- Himpunan butir cakupan **unik** di pertemuan ini adalah `{9, 10, 11, 12}` (4 nilai unik, bukan 6).

Hapus duplikasi nilai batas sebelum menghitung penyebut persentase cakupan BVA, karena setiap nilai di ruang masukan dihitung sekali sebagai butir cakupan berbeda.

:::exam-lens Pemeriksaan hitungan cepat CTFL v4.0 FL-4.2.1 dan FL-4.2.2
- Hitung **semua** partisi valid DAN tidak valid untuk soal cakupan EP. Periksa apakah nilai pada soal berada dalam partisi yang sama; duplikat hanya dihitung sekali.
- Pastikan datanya **berurutan atau tidak**: jika soal memberi warna, nama OS, atau metode pembayaran, BVA **tidak berlaku**.
- Untuk membedakan **BVA 2 nilai** dan **BVA 3 nilai**, periksa apakah soal menyebutnya secara eksplisit atau menggambarkan cacat `if x == 10` yang memerlukan tetangga bagian dalam (`9`).
- Selalu periksa **presisi** (`1` untuk bilangan bulat, `0.01` untuk sen, `0.1` untuk sepersepuluh) sebelum menghitung nilai berdekatan.
:::
