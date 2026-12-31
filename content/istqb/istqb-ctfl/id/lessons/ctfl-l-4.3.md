---
id: ctfl-l-4.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.3]
lang: id
title: "Pengujian kotak putih: cakupan pernyataan, cakupan cabang, dan nilai praktis"
summary: "Jelaskan pengujian pernyataan dan cabang dengan graf alur kontrol, buktikan mengapa cakupan cabang 100% menjamin cakupan pernyataan 100% tetapi tidak sebaliknya, pertimbangkan kekuatan dan titik buta pengujian kotak putih, serta berlatih mencapai cakupan cabang penuh di Python."
origin: ai-draft
sources:
  - url: https://coverage.readthedocs.io/en/latest/branch.html
    title: "Branch coverage documentation (coverage.py)"
    checked: '2026-12-30'
    expect: [branch coverage, statement, exit]
  - url: https://coverage.readthedocs.io/en/latest/
    title: "coverage.py overview documentation"
    checked: '2026-12-30'
    expect: [code coverage, branch coverage, coverage.py]
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [white box testing, internal]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Dasbor penagihan menunjukkan semua baris hijau 100% sebelum gangguan pajak
Tim rekayasa SaaS mewajibkan cakupan baris 100% di CI sebelum pull request digabungkan. Pengembang membuat helper yang menginisialisasi `tax_rate = 0`, memeriksa `if is_taxable:` untuk mengambil tarif negara bagian (tanpa cabang `else`), lalu membagi dengan `net_amount`. Satu uji unit mengirim `is_taxable = True` dan `net_amount = 100`, sehingga setiap baris yang dapat dijalankan hijau dengan cakupan pernyataan 100%. Ketika organisasi nirlaba bebas pajak mengirim pesanan, cabang implisit `False` yang tidak pernah diuji membocorkan cacat pembulatan ke produksi.
:::

## Pengujian pernyataan dan cakupan pernyataan (FL-4.3.1)

Teknik pengujian kotak putih (juga disebut teknik berbasis struktur) menganalisis **struktur internal** kode, bukan hanya spesifikasi eksternal. Dalam CTFL v4.0, dua teknik berbasis kode menjadi pengetahuan dasar: **pengujian pernyataan** dan **pengujian cabang**. Domain kritis keselamatan dan khusus menambahkan kriteria lebih ketat seperti MC/DC atau cakupan jaringan saraf, yang berada di luar lingkup Foundation Level.

Dalam **pengujian pernyataan**, **butir cakupan** adalah **pernyataan yang dapat dijalankan** dalam objek uji. Deklarasi, komentar, dan baris kosong bukan pernyataan yang dapat dieksekusi. Cakupan mengukur berapa banyak pernyataan itu dijalankan setidaknya sekali selama pengujian:

```text
Statement Coverage (%) = (Exercised executable statements / Total executable statements) * 100
```

Saat rangkaian uji mencapai **cakupan pernyataan 100%**, setiap pernyataan yang dapat dijalankan sudah berjalan setidaknya sekali. Jika baris mengandung bug sintaks atau logika tanpa syarat yang selalu melempar error ketika dijalankan, eksekusi baris itu akan mengungkapnya.

### Hal yang masih luput dari cakupan pernyataan 100%

Cakupan pernyataan 100% berguna, tetapi tidak pernah menjamin kode bebas cacat karena dua alasan:

1. **Cacat bergantung data**: baris seperti `ratio = total / count` dapat berjalan tanpa masalah saat pengujian memakai `count = 4`, sehingga cakupan pernyataan 100% tercapai sementara pembagian nol saat `count = 0` tersembunyi.
2. **Hasil keputusan belum diuji**: jika pernyataan `if` tidak memiliki blok `else`, satu pengujian dengan kondisi `True` dapat menjalankan setiap baris fungsi, tetapi **tidak pernah menguji kondisi `False`**.

:::predict Pertimbangkan fungsi tiga baris: `fee = 5`, `if amount < 50: fee = fee + 10`, `return fee`. Jika satu pengujian memanggil fungsi dengan `amount = 20`, berapa cakupan pernyataannya?
**Cakupan pernyataan 100%.** Semua baris yang dapat dieksekusi berjalan saat `amount = 20`. Namun jalur `False` implisit (saat `amount >= 50`) sama sekali belum dijalankan, sehingga setengah logika keputusan kondisional belum diuji.
:::

## Pengujian cabang dan cakupan cabang (FL-4.3.2)

Untuk memodelkan hasil keputusan secara ketat, tester kotak putih memetakan kode sebagai **graf alur kontrol (CFG)**. Simpul mewakili blok dasar pernyataan dan sisi berarah mewakili kemungkinan perpindahan kontrol.

**Cabang** adalah **perpindahan kontrol antara dua simpul** dalam graf alur kontrol. Ada dua bentuk cabang:

- **Cabang tanpa syarat**: alur lurus dari satu blok ke blok berikutnya tanpa keputusan.
- **Cabang kondisional**: perpindahan yang dikendalikan hasil keputusan, seperti hasil `True` dan `False` dari `if ... then` atau `if ... else`, lengan `case` individual (dan default) pada blok `switch`/`match`, serta keputusan untuk **masuk/melanjutkan** loop atau **keluar** dari loop.

Dalam **pengujian cabang**, **butir cakupan** adalah **cabang** pada graf alur kontrol:

```text
Branch Coverage (%) = (Exercised branches / Total branches) * 100
```

Saat rangkaian uji mencapai **cakupan cabang 100%**, setiap perpindahan kontrol kondisional dan tanpa syarat sudah dijalankan setidaknya sekali.

### Mengapa cakupan cabang 100% menjamin cakupan pernyataan 100%

Soal ujian kerap menguji hubungan **subsumsi** matematis antara dua metrik ini:

> **Cakupan cabang 100% menjamin cakupan pernyataan 100%, tetapi cakupan pernyataan 100% TIDAK menjamin cakupan cabang 100%.**

Alasannya mengikuti struktur alur kontrol. Setiap pernyataan yang dapat dijalankan dan dapat dijangkau berada dalam simpul CFG yang dicapai melalui setidaknya satu cabang. Jika pengujian menelusuri **setiap cabang**, pengujian pasti memasuki **setiap simpul** dan menjalankan **setiap pernyataan yang dapat dijangkau**. Kebalikannya gagal jika kondisi tidak memiliki isi `else` (cabang kosong tidak memiliki pernyataan tambahan, sehingga cakupan pernyataan bisa mencapai 100% sementara cakupan cabang tertahan di 50%).

### Contoh: membandingkan cakupan pernyataan dan cabang

Perhatikan fungsi diskon kecil dengan dua pernyataan `if` independen tanpa blok `else`:

```python
def apply_discount(amount, is_member):
    discount = 0             # S1
    if amount >= 100:        # S2 (decision D1: True -> S3, False -> S4)
        discount = 10        # S3
    if is_member:            # S4 (decision D2: True -> S5, False -> S6)
        discount = discount + 5  # S5
    return discount          # S6
```

Hitung hasil kondisional:
- Keputusan **D1** (`amount >= 100`): cabang `D1_T` (ke S3) dan `D1_F` (melewati S3 langsung ke S4).
- Keputusan **D2** (`is_member`): cabang `D2_T` (ke S5) dan `D2_F` (melewati S5 langsung ke S6).
- Total cabang kondisional: **4** (`D1_T`, `D1_F`, `D2_T`, `D2_F`).

| Masukan kasus uji | Pernyataan yang dijalankan (dari 6) | Cakupan pernyataan | Cabang yang dijalankan (dari 4) | Cakupan cabang |
|---|---|---|---|---|
| `TC1: (120, True)` | S1, S2, S3, S4, S5, S6 | **100%** (6/6) | `D1_T`, `D2_T` | **50%** (2/4) |
| `TC2: (80, False)` | S1, S2, S4, S6 | 66.7% (4/6) | `D1_F`, `D2_F` | **50%** (2/4) |
| **Gabungan TC1 + TC2** | S1 sampai S6 | **100%** (6/6) | `D1_T`, `D1_F`, `D2_T`, `D2_F` | **100%** (4/4) |

Matriks ini membuktikan kedua aturan:
- **1 kasus uji** (`TC1`) cukup untuk **cakupan pernyataan 100%**.
- **2 kasus uji** (`TC1` + `TC2`) adalah jumlah **minimum** untuk **cakupan cabang 100%**.
- Meski cakupan cabang 100%, beberapa **kombinasi jalur** seperti `(120, False)` dan `(80, True)` belum diuji. Karena itu, pengujian cabang tidak dapat menemukan semua bug yang memerlukan urutan beberapa cabang tertentu.

### Ringkasan cakupan pernyataan dibanding cabang

| Dimensi | Cakupan pernyataan | Cakupan cabang |
|---|---|---|
| **Butir cakupan** | Pernyataan yang dapat dijalankan | Perpindahan alur kontrol (kondisional dan tanpa syarat) |
| **`else` kosong implisit diuji?** | Tidak | Ya |
| **Mencakup metrik lain?** | Tidak, lebih lemah | Ya, cakupan cabang 100% berarti cakupan pernyataan 100% |
| **Menjamin penemuan cacat bergantung data (misalnya `/ 0`)?** | Tidak | Tidak |
| **Menjamin semua kombinasi jalur?** | Tidak | Tidak |
| **Alat umum** | `coverage.py`, JaCoCo, Istanbul/c8 | `coverage.py --branch`, JaCoCo, Istanbul/c8 |

## Lab Python interaktif: capai cakupan cabang 100%

Skrip berikut melacak apakah kedua keputusan kondisional (`amount >= 100` dan `is_member`) mencapai cabang `True` dan `False`. Saat ini `cases` hanya berisi satu kasus uji sehingga mencakup **2 dari 4 cabang (50%)**. Tambahkan satu kasus uji minimum agar semua **4 cabang (100%)** dijalankan.

```oca-lab
{
  "id": "ctfl-l-4-3-branch-cov",
  "type": "code",
  "lang": "python",
  "file": "branch_cov.py",
  "title": "Capai cakupan cabang 100% dengan masukan uji minimum",
  "prompt": "Tambahkan satu kasus uji ke daftar cases agar amount >= 100 dan is_member masing-masing mengambil cabang True dan False, dengan hasil cetak: 4 100",
  "trademark": "ISTQB adalah merek dagang terdaftar dari International Software Testing Qualifications Board. OpenCert Academy independen dan tidak berafiliasi dengan atau didukung oleh ISTQB.",
  "hint": "Pertahankan [120, True] dan tambahkan [80, False] ke cases agar kedua keputusan kondisional menjalankan hasil True dan False.",
  "starter": "def hit_amount(amount):\n    if amount >= 100:\n        return 1\n    return 0\n\ndef hit_member(is_member):\n    if is_member:\n        return 1\n    return 0\n\na_true = 0\na_false = 0\nm_true = 0\nm_false = 0\n# TODO: add a second [amount, is_member] pair for the False outcomes\ncases = [[120, True]]\nfor c in cases:\n    if hit_amount(c[0]) == 1:\n        a_true = 1\n    else:\n        a_false = 1\n    if hit_member(c[1]) == 1:\n        m_true = 1\n    else:\n        m_false = 1\n\ncovered = a_true + a_false + m_true + m_false\nprint(covered, int(covered * 100 / 4))\n",
  "diagnostics": [{"match":"TODO","why":"Hapus komentar TODO setelah menambahkan kasus uji kedua ke cases."}],
  "tests": [
    {"name":"Mencapai 4 dari 4 cabang (100%)","expectOutput":"4 100","okMsg":"Semua 4 cabang kondisional telah dijalankan (cakupan cabang 100%).","failMsg":"Keluaran yang diharapkan '4 100'. Tambahkan kasus saat amount < 100 dan is_member bernilai False."},
    {"name":"Menggunakan fungsi hit_member","mustMatch":"hit_member\\(c\\[1\\]\\)","failMsg":"Panggil hit_member(c[1]), jangan menetapkan covered = 4 langsung."}
  ]
}
```

## Nilai lebih luas dan batas pengujian kotak putih (FL-4.3.3)

Pengujian kotak putih memberi tiga manfaat rekayasa yang tidak dapat diperoleh dari pengujian kotak hitam saja:

1. **Tetap dapat digunakan ketika spesifikasi lemah atau usang**: karena teknik ini memeriksa implementasi, tester dapat menganalisis cabang, loop, dan penangan kesalahan meskipun dokumen persyaratan tertinggal dari kode aktual.
2. **Pengukuran cakupan objektif**: pengujian kotak hitam saja tidak menunjukkan seberapa banyak kode sumber dijalankan. Alat cakupan melaporkan baris dan cabang konkret yang belum diuji, membantu tester menargetkan titik buta.
3. **Dapat diterapkan secara statis dalam dry run**: tim tidak perlu menunggu build yang dapat dijalankan. Meninjau pseudocode, diagram alur desain, atau kode yang belum siap dikompilasi melalui dry run mental menerapkan penalaran kotak putih dalam pengujian statis.

Namun, pengujian kotak putih memiliki titik buta struktural utama: **cacat akibat penghilangan**. Jika persyaratan menyatakan *"terapkan biaya tambahan 5% untuk pesanan internasional"* dan pengembang lupa menulis pernyataan `if` itu, alat cakupan cabang akan melaporkan 100% pada kode yang tidak memuat fitur tersebut. Karena itu teknik kotak putih dan kotak hitam harus digabungkan dalam satu strategi pengujian.

:::warning Mengejar cakupan 100% tanpa asersi bermakna hanya menjadi pertunjukan
Pengujian yang menjalankan setiap cabang tanpa memeriksa nilai hasil, pengecualian, atau efek samping dapat mencapai cakupan cabang 100% dengan deteksi cacat 0%. Ukur cakupan kode untuk menemukan **area yang belum diuji**, jangan jadikan pengganti asersi kuat dan pemeriksaan kotak hitam berbasis risiko.
:::

:::exam-lens Pemeriksaan penting CTFL v4.0 untuk Bab 4.3
- **Cakupan cabang mencakup cakupan pernyataan**: cabang 100% -> pernyataan 100%; pernyataan 100% **tidak** menjamin cabang 100%.
- Ingat **cacat akibat penghilangan**: pengujian kotak putih memeriksa hal yang **ada** dalam kode, sehingga sulit menemukan **persyaratan yang sama sekali tidak diterapkan**.
- Ingat **penggunaan statis**: penalaran kotak putih berlaku pada **dry run** pseudocode atau kode yang belum siap saat tinjauan.
- Pada soal CFG yang menanyakan jumlah minimum kasus uji, telusuri apakah blok `if` **berurutan** (sering dapat dipasangkan menjadi 2 uji: semua-True dan semua-False) atau **bersarang** (hitung setiap lengan cabang berbeda).
:::
