---
id: ctfl-l-4.2c
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: id
title: "Pengujian transisi status: diagram, tabel status, dan kriteria cakupan"
summary: "Modelkan siklus hidup sistem dengan status, peristiwa, guard, dan tindakan; ubah diagram status menjadi tabel status yang mengungkap transisi tidak valid; bandingkan cakupan semua status, transisi valid (0-switch), semua transisi, dan multi-switch."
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
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [verification, confirmation]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Pengembalian dana ganda dipicu transisi status ilegal
Toko daring memodelkan pesanan yang bergerak dari `Draft` ke `Paid`, `Shipped`, lalu `Delivered`, dengan tindakan `Cancel` yang tersedia sebelum pengiriman. Saat aplikasi seluler mengalami timeout, pelanggan mengetuk **Cancel** dua kali setelah petugas gudang menandai paket `Shipped`. Karena API tidak memblokir `Cancel` dari status `Shipped`, sistem memberikan pengembalian dana penuh sementara paket sudah berada di truk pengiriman. Pengujian transisi status memetakan jalur valid dan lompatan terlarang agar bug siklus hidup ditemukan sebelum rilis.
:::

## Komponen model transisi status (FL-4.2.4)

Banyak komponen perangkat lunak berperilaku berbeda menurut **riwayat**, bukan hanya masukan saat ini. Pemanggilan `cancel()` yang sama berhasil pada pesanan `Paid` dan harus gagal pada pesanan `Delivered`. **Pengujian transisi status** memodelkan perilaku yang bergantung pada riwayat menggunakan empat konsep:

- **Status**: keadaan atau mode saat sistem menunggu peristiwa, misalnya `Draft`, `Paid`, `Shipped`, `Delivered`, `Cancelled`.
- **Peristiwa**: pemicu eksternal atau internal yang dapat memulai transisi, misalnya `pay`, `ship`, `deliver`, `cancel`.
- **Kondisi guard**: kondisi Boolean dalam kurung siku (`[guard]`) yang harus bernilai benar agar transisi terjadi, misalnya `[payment approved]`, `[stock reserved]`.
- **Tindakan**: operasi yang dilakukan selama transisi, ditulis setelah garis miring (`/action`), seperti `/charge card` atau `/send receipt`.

Sintaks label transisi standar menggabungkan komponen ini:

```text
event [guard condition] / action
```

Guard dan tindakan bersifat opsional. Hilangkan jika tidak ada atau tidak membantu sasaran pengujian. Transisi dimodelkan sebagai perubahan seketika dari status sumber ke status tujuan.

### Panduan interaktif siklus hidup pesanan

Ikuti transisi valid siklus hidup pesanan e-commerce berikut:

```oca-walkthrough
{
  "id": "ctfl-l-4-2c-state-flow",
  "mode": "flow",
  "platform": "Mesin Status Siklus Hidup Pesanan",
  "title": "Status dan transisi valid untuk pesanan e-commerce",
  "caption": "Telusuri cara peristiwa, guard, dan tindakan membawa pesanan dari Draft ke Delivered atau Cancelled.",
  "trademark": "ISTQB adalah merek dagang terdaftar dari International Software Testing Qualifications Board. OpenCert Academy independen dan tidak berafiliasi dengan atau didukung oleh ISTQB.",
  "nodes": [
    {"id":"draft","label":"Draft","sub":"Keranjang dibuat"},
    {"id":"paid","label":"Paid","sub":"Dana diotorisasi"},
    {"id":"shipped","label":"Shipped","sub":"Diserahkan ke kurir"},
    {"id":"delivered","label":"Delivered","sub":"Penerimaan dikonfirmasi"},
    {"id":"cancelled","label":"Cancelled","sub":"Pesanan ditutup"}
  ],
  "steps": [
    {"label":"Draft -> Paid","note":"Peristiwa: submit_payment [card approved] / capture_funds. Memindahkan pesanan dari Draft ke Paid dan mengunci harga item.","activeNodes":["draft","paid"]},
    {"label":"Paid -> Shipped","note":"Peristiwa: dispatch [inventory picked] / notify_carrier. Setelah dikirim, pembatalan standar oleh pelanggan tidak diizinkan.","activeNodes":["paid","shipped"]},
    {"label":"Shipped -> Delivered","note":"Peristiwa: confirm_delivery / close_invoice. Menyelesaikan siklus pemenuhan pesanan.","activeNodes":["shipped","delivered"]},
    {"label":"Draft -> Cancelled","note":"Peristiwa: cancel / release_cart. Draf belum dibayar yang ditinggalkan atau ditarik berakhir tanpa perlu pengembalian dana.","activeNodes":["draft","cancelled"]},
    {"label":"Paid -> Cancelled","note":"Peristiwa: cancel [before pickup] / issue_refund. Membalik pembayaran dan mengisi ulang stok jika terjadi sebelum pengiriman.","activeNodes":["paid","cancelled"]}
  ]
}
```

## Diagram status dibandingkan tabel status

**Diagram status** memberi pemangku kepentingan gambaran visual cepat tentang jalur valid. Titik butanya adalah hal yang **tidak** digambar: transisi terlarang mudah luput karena tidak muncul sebagai panah.

**Tabel status** adalah representasi tabular yang setara. **Baris** mewakili status saat ini, **kolom** mewakili peristiwa (termasuk variasi guard jika relevan), dan **sel** menunjukkan status tujuan serta tindakan. Yang penting, **sel kosong secara eksplisit menampilkan transisi tidak valid** yang harus ditolak atau ditangani dengan baik.

| Status saat ini \ Peristiwa | `submit_payment` | `dispatch` | `confirm_delivery` | `cancel` |
|---|---|---|---|---|
| **Draft** | Paid / `capture_funds` | *(tidak valid)* | *(tidak valid)* | Cancelled / `release_cart` |
| **Paid** | *(tidak valid)* | Shipped / `notify_carrier` | *(tidak valid)* | Cancelled / `issue_refund` |
| **Shipped** | *(tidak valid)* | *(tidak valid)* | Delivered / `close_invoice` | *(tidak valid)* |
| **Delivered** | *(tidak valid)* | *(tidak valid)* | *(tidak valid)* | *(tidak valid)* |
| **Cancelled** | *(tidak valid)* | *(tidak valid)* | *(tidak valid)* | *(tidak valid)* |

Tabel cepat memperlihatkan jumlah masalah:

- **Jumlah status**: `5` (`Draft`, `Paid`, `Shipped`, `Delivered`, `Cancelled`).
- **Transisi valid**: `5` sel berisi (`Draft->Paid`, `Draft->Cancelled`, `Paid->Shipped`, `Paid->Cancelled`, `Shipped->Delivered`).
- **Transisi tidak valid**: `15` sel kosong (`5 * 4 = 20` total sel dikurangi `5` sel valid).

Kasus uji yang dibangun dari model status biasanya berupa **urutan peristiwa** dari status awal, dengan pemeriksaan status dan tindakan setelah setiap langkah. Satu kasus uji lazimnya menjalankan beberapa transisi berurutan. Contohnya, `Draft -> Paid -> Shipped -> Delivered` mencakup 3 transisi valid dalam satu alur ujung ke ujung.

:::warning Uji satu transisi tidak valid saja per kasus uji
Saat memeriksa transisi tidak valid, letakkan **hanya satu** percobaan peristiwa tidak valid di setiap kasus uji. Jika dua percobaan tidak valid dirangkai dan yang pertama membuat crash atau merusak status pesanan, belum tentu diketahui apakah pemeriksaan kedua berfungsi. Mengisolasi transisi mencegah **penutupan cacat**, saat satu cacat menyamarkan cacat lain.
:::

## Perbandingan kriteria cakupan

CTFL v4.0 berfokus pada tiga kriteria cakupan formal yang diurutkan dari terlemah hingga terkuat:

| Kriteria cakupan | Butir cakupan | Rumus | Kekuatan dan penggunaan umum |
|---|---|---|---|
| **Cakupan semua status** | Setiap status berbeda | `(States visited / Total states) * 100` | **Terlemah**: semua status dapat dikunjungi sementara beberapa panah valid dilewatkan |
| **Cakupan transisi valid** *(0-switch)* | Setiap transisi valid tunggal | `(Valid transitions exercised / Total valid transitions) * 100` | **Paling sering digunakan**: menjamin cakupan semua status 100% |
| **Cakupan semua transisi** | Setiap sel tabel status (valid + tidak valid) | `((Valid + attempted invalid transitions) / Total table cells) * 100` | **Terkuat**: menjamin semua status dan transisi valid tercakup; dasar untuk perangkat lunak kritis misi/keselamatan |

### Contoh hitungan cakupan pada tabel pesanan

Misalkan tim menjalankan **dua** kasus uji dari `Draft`:

- **TC1**: `submit_payment` -> `dispatch` -> `confirm_delivery` (mengunjungi `Draft`, `Paid`, `Shipped`, `Delivered`; mencakup 3 transisi valid).
- **TC2**: `cancel` (mengunjungi `Draft`, `Cancelled`; mencakup 1 transisi valid: `Draft->Cancelled`).

Hitung tiap kriteria:

1. **Cakupan semua status**: mengunjungi `{Draft, Paid, Shipped, Delivered, Cancelled}` = `5 / 5 * 100 = 100%`.
2. **Cakupan transisi valid (0-switch)**: mencakup `4` dari `5` transisi valid (melewatkan `Paid->Cancelled`!). Cakupan = `4 / 5 * 100 = 80%`.
3. **Cakupan semua transisi**: mencakup `4` valid + `0` tidak valid = `4 / 20 * 100 = 20%`.

Untuk menaikkan **cakupan transisi valid ke 100%**, tambahkan **TC3**: `submit_payment` -> `cancel` (`Draft->Paid->Cancelled`) untuk menjalankan transisi `Paid->Cancelled` yang hilang. TC3 membuat cakupan transisi valid `5 / 5 = 100%` dan cakupan semua transisi `5 / 20 = 25%`. Cakupan **semua transisi 100%** juga mengharuskan percobaan atas masing-masing 15 sel kosong (biasanya satu kasus uji negatif terpisah per sel tidak valid, dengan pemeriksaan pesan kesalahan dan status pesanan tetap).

:::predict Mengapa cakupan 0-switch (transisi valid) secara ketat lebih kuat daripada cakupan semua status?
Untuk mencapai cakupan transisi valid 100% pada model terhubung, pengujian harus menelusuri setiap panah, yang pasti mengunjungi setiap status setidaknya sekali. Kebalikannya tidak berlaku. TC1 dan TC2 di atas mengunjungi semua 5 status, tetapi jalur pengembalian dana `Paid->Cancelled` tetap belum diuji.
:::

### Di luar 0-switch: catatan singkat tentang urutan 1-switch

Dalam literatur pengujian yang lebih luas (di luar tiga kriteria inti CTFL v4.0), **0-switch** berarti menguji transisi valid tunggal (`A -> B`), sedangkan **1-switch** menguji **pasangan transisi valid berurutan** (`A -> B -> C`). Pengujian 1-switch menangkap cacat sisa status, seperti pesanan `Draft -> Paid -> Cancelled` yang tidak menghapus flag kupon saat checkout baru dimulai. Untuk ujian CTFL v4.0, ketahui bahwa **cakupan transisi valid sama dengan cakupan 0-switch** dan fokuskan hitungan pada tiga kriteria silabus: semua status, transisi valid, dan semua transisi.

## Kiat praktis: perhatikan panah ganda yang bergantung pada guard

Jika dua transisi memiliki status sumber dan nama peristiwa sama, tetapi memakai **guard yang saling eksklusif** (misalnya `submit_payment [card valid]` -> `Paid` dan `submit_payment [card declined]` -> `PaymentFailed`), perlakukan keduanya sebagai **dua transisi valid terpisah** dalam diagram dan tabel status. Pisahkan judul kolom atau tuliskan setiap kondisi guard agar cabang tidak hilang saat menghitung cakupan.

:::exam-lens Pemeriksaan ujian CTFL v4.0 untuk FL-4.2.4
- Hafalkan sintaks standar: **`event [guard] / action`**.
- **Diagram status** menyembunyikan transisi tidak valid; **tabel status** menampilkannya secara eksplisit sebagai sel kosong.
- Cegah **penutupan cacat** dengan menguji **satu transisi tidak valid per kasus uji**, bukan merangkai lompatan tidak valid.
- Ingat hierarki: **semua transisi 100%** berarti **transisi valid (0-switch) 100%**, yang berarti **semua status 100%**.
- Periksa apakah soal menanyakan jumlah minimum **kasus uji** (urutan peristiwa dari status awal) atau jumlah **butir cakupan** (status atau transisi).
:::
