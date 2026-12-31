---
id: ctfl-l-2.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.1]
lang: id
title: "Pengujian di berbagai model SDLC: pendekatan test-first dan pipeline DevOps"
summary: "Jelaskan bagaimana siklus hidup sekuensial, iteratif, dan inkremental membentuk pengujian, ingat praktik baik SDLC yang universal, bedakan TDD, ATDD, dan BDD, serta nilai manfaat dan risiko DevOps bagi pengujian."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/software_development_life_cycle
    title: "Software Development Life Cycle (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - software development life cycle
  - url: https://dora.dev/capabilities/continuous-integration/
    title: "Continuous Integration (DORA)"
    checked: '2026-12-30'
    expect:
      - continuous integration
      - automated
      - trunk
  - url: https://dora.dev/capabilities/test-automation/
    title: "Test Automation (DORA)"
    checked: '2026-12-30'
    expect:
      - test automation
      - automated tests
      - feedback
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect:
      - working software
      - responding to change
      - customer collaboration
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Dua model pengiriman di satu perusahaan fintech, LedgerLink
LedgerLink mengoperasikan dua produk yang sangat berbeda. Gateway penyelesaian transfer utamanya dirilis dua kali setahun di bawah pengawasan perbankan yang ketat dengan siklus hidup sekuensial dan gerbang fase. Sementara itu, aplikasi web faktur untuk pelanggan dirilis beberapa kali sehari melalui pipeline CI/CD. Ketika direktur rekayasa yang baru dipromosikan memaksakan seremoni sprint, jadwal regresi, dan lembar persetujuan manual yang sama kepada kedua tim, aplikasi web melambat hingga terhenti dan tim penyelesaian khawatir gerbang keluar regulasi terlewat. Memahami bagaimana pilihan SDLC mengubah bentuk pengujian dapat mencegah ketidakcocokan ini.
:::

## Cara SDLC yang dipilih membentuk pengujian

Model **siklus hidup pengembangan perangkat lunak (SDLC)** menjelaskan tahap, urutan, dan irama umpan balik untuk mengubah gagasan menjadi perangkat lunak yang dirilis. Pilihan tim antara **model sekuensial** seperti Waterfall atau model V, **model iteratif** seperti pembuatan prototipe atau Spiral, dan **model inkremental/Agile** seperti Scrum atau Kanban secara langsung memengaruhi aspek pengujian berikut:

- **Cakupan dan waktu aktivitas pengujian**: Model sekuensial memusatkan pelaksanaan pengujian dinamis di akhir proyek setelah fase selesai. Model iteratif dan inkremental menjalankan aktivitas pengujian terus-menerus dalam setiap siklus pendek.
- **Tingkat perincian dokumentasi pengujian**: Proyek dengan gerbang fase biasanya menyimpan rencana pengujian terperinci sejak awal, matriks keterlacakan, dan laporan keluar formal. Tim Agile cenderung memakai dokumentasi hidup yang ringkas, kriteria cerita pengguna bersama, dan pemeriksaan otomatis yang dapat dijalankan.
- **Pemilihan teknik dan pendekatan pengujian**: Pengiriman sekuensial dengan jaminan tinggi menekankan desain formal berbasis spesifikasi dan bukti audit yang lengkap. Tim inkremental yang berubah cepat lebih mengandalkan pemeriksaan berbasis risiko, pengujian eksploratif, dan perlindungan regresi otomatis.
- **Tingkat otomatisasi pengujian**: Rilis yang sering membuat otomatisasi ekstensif penting agar rangkaian regresi selesai dalam hitungan menit, bukan hari. Build sekali pakai atau yang jarang berubah mungkin tidak memerlukan investasi otomatisasi sebesar itu.
- **Peran dan tanggung jawab penguji**: Dalam tim sekuensial, tim pengujian khusus sering bekerja pada fase terpisah setelah serah terima. Dalam tim Agile/DevOps, penguji menjadi anggota lintas fungsi, berpasangan saat membahas persyaratan, dan membimbing pengembang tentang praktik kualitas.

| Gaya SDLC | Irama pengiriman | Waktu pelaksanaan dinamis | Dokumentasi yang lazim | Strategi regresi |
|---|---|---|---|---|
| **Sekuensial (Waterfall / model V)** | Fase linear; rilis besar jarang | Setelah implementasi fase/build terkait | Rencana pengujian formal dan terperinci, matriks, persetujuan fase | Regresi manual atau otomatis terjadwal sebelum rilis besar |
| **Iteratif** | Siklus berulang untuk menyempurnakan sistem atau prototipe secara keseluruhan | Di dalam setiap iterasi saat fitur berkembang | Sedang, diperbarui saat prototipe matang | Rangkaian regresi yang diperluas pada alur kerja yang stabil |
| **Inkremental / Agile (Scrum, Kanban)** | Iterasi pendek dengan durasi tetap untuk mengirim inkremen yang siap dirilis | Berkelanjutan di setiap sprint; level pengujian saling tumpang tindih | Ringkas, dengan kriteria penerimaan dan dokumen hidup | Regresi CI yang banyak diotomatisasi pada setiap merge atau tiap malam |

## Praktik pengujian baik yang berlaku di semua SDLC

Walaupun irama dan alatnya berbeda, **empat praktik pengujian baik berlaku pada semua model SDLC**, baik sekuensial, Agile, maupun DevOps:

1. **Setiap aktivitas pengembangan perangkat lunak memiliki aktivitas pengujian yang terkait**, sehingga setiap artefak yang dibuat diperiksa kualitasnya, mulai dari persyaratan awal hingga paket deployment.
2. **Setiap level pengujian memiliki tujuan pengujian yang khusus untuk level tersebut**. Misalnya, pengujian komponen mengisolasi fungsi tunggal, sedangkan pengujian penerimaan memvalidasi kesiapan bagi pengguna bisnis sebenarnya. Ini mencegah area luput dan duplikasi yang tidak perlu.
3. **Analisis dan desain pengujian untuk suatu level dimulai selama aktivitas pengembangan yang terkait**. Ini penerapan nyata shift left: menyusun kondisi pengujian sistem saat spesifikasi sistem ditulis, bukan setelah kode selesai.
4. **Penguji ikut meninjau produk kerja segera setelah draf tersedia**, sehingga ambiguitas, kasus tepi yang hilang, dan masalah kemudahan pengujian ditemukan saat perubahan masih murah.

:::exam-lens Praktik baik dibanding pilihan khusus SDLC
Jika soal CTFL menanyakan praktik pengujian yang berlaku pada **semua model SDLC**, ingat empat prinsip universal tersebut: aktivitas pengujian berpasangan dengan aktivitas pengembangan, tujuan khusus untuk tiap level, analisis/desain dini yang selaras dengan fase pengembangan, dan keterlibatan penguji saat draf ditinjau. Dokumentasi tebal dan seremoni Scrum **bergantung konteks**, bukan aturan universal.
:::

## Pendekatan test-first: TDD, ATDD, dan BDD

Tiga pendekatan pengembangan yang umum memakai pengujian untuk **mengarahkan** pengodean dan desain, alih-alih menulis pengujian sebagai pekerjaan tambahan setelah implementasi selesai. Ketiganya menerapkan **prinsip pengujian dini** dan **shift left**, karena tim menetapkan ekspektasi yang dapat dijalankan *sebelum* menulis kode produksi.

### Test-Driven Development (TDD)

**TDD** bekerja pada level pengembang/komponen melalui siklus red-green-refactor yang rapat:
1. Tulis pengujian otomatis kecil yang menjelaskan perilaku yang diinginkan dan saat ini gagal (red).
2. Tulis kode produksi secukupnya agar pengujian itu lulus (green).
3. Refaktor kode agar lebih rapi sambil memastikan semua pengujian tetap lulus.

TDD mendorong desain kode yang lebih bersih dan modular, sekaligus menghasilkan rangkaian pengujian regresi level komponen yang cepat.

### Acceptance Test-Driven Development (ATDD)

**ATDD** mempertemukan pengembang, penguji, dan pemangku kepentingan bisnis ("three amigos") *sebelum* pengodean cerita pengguna dimulai. Bersama-sama mereka menyusun kriteria penerimaan konkret dan pengujian penerimaan yang dapat dijalankan untuk menjelaskan perilaku fitur bagi pengguna sebenarnya. Implementasi mengacu pada pengujian bersama tersebut sehingga kesalahpahaman antara harapan bisnis dan kode berkurang.

### Behavior-Driven Development (BDD)

**BDD** menyatakan perilaku aplikasi yang diinginkan dalam **bahasa alami yang sederhana dan terstruktur**, sering memakai sintaks Given/When/Then. Pemangku kepentingan nonteknis, pemilik produk, penguji, dan pengembang dapat membaca serta menyepakatinya. Skenario yang mudah dibaca itu sering dapat langsung diubah menjadi pengujian penerimaan otomatis dan menjadi dokumentasi hidup tentang perilaku sistem.

| Pendekatan | Level fokus utama | Kolaborator utama | Artefak inti yang ditulis lebih dahulu | Manfaat utama |
|---|---|---|---|---|
| **TDD** | Perilaku kode/komponen | Pengembang | Pengujian unit/komponen yang gagal | Desain modular yang bersih dan umpan balik cepat bagi pengembang |
| **ATDD** | Cerita pengguna/penerimaan | Bisnis, pengembangan, dan pengujian | Pengujian penerimaan bersama dari kriteria cerita | Menghilangkan kesalahpahaman persyaratan sebelum pengodean |
| **BDD** | Perilaku sistem dalam istilah domain | Pemangku kepentingan, produk, pengembangan, pengujian | Skenario bahasa alami terstruktur, misalnya Given/When/Then | Pemahaman bersama dengan bahasa sederhana dan dokumentasi hidup |

:::predict Tim faktur LedgerLink ingin manajer produk, analis kepatuhan, dan engineer menyepakati aturan persetujuan faktur dalam bahasa Inggris sederhana sebelum kode API ditulis, lalu mengotomatisasi skenario yang sama. Pendekatan test-first mana yang paling sesuai?
**Behavior-Driven Development (BDD)**, yang sering dipadukan dengan kolaborasi ATDD. BDD memakai skenario bahasa alami yang dipahami pemangku kepentingan teknis maupun nonteknis dan dapat diotomatisasi oleh alat sebagai pemeriksaan yang dapat dijalankan.
:::

## DevOps dan dampaknya pada pengujian

**DevOps** adalah pendekatan organisasi dan budaya yang menyelaraskan pengembangan, termasuk pengujian, dengan operasi untuk mencapai sasaran pengiriman bersama. DevOps tidak memperlakukan QA dan operasi sebagai penjaga terpisah setelah pengodean selesai. Pendekatan ini menekankan **otonomi tim, siklus umpan balik cepat, rangkaian alat terintegrasi, integrasi berkelanjutan (CI), dan pengiriman berkelanjutan (CD)**.

### Manfaat DevOps bagi pengujian

- **Umpan balik cepat tentang kualitas kode**: Build CI otomatis menjalankan pengujian unit, komponen, analisis statis, dan integrasi pada setiap commit ke trunk. Regresi dapat ditemukan dalam hitungan menit.
- **Shift left yang lebih kuat**: Pengembang mengajukan kode berkualitas lebih tinggi beserta pemeriksaan otomatis sebelum merge, sehingga build rusak tidak menghambat rekan satu tim.
- **Pipeline pengiriman otomatis dan lingkungan yang dapat diulang**: Infrastructure as Code dan otomatisasi deployment menghilangkan perbedaan antara lingkungan pengujian dan produksi yang membuat sesuatu hanya "berjalan di laptop saya".
- **Visibilitas nonfungsional**: Pipeline otomatis memperlihatkan metrik kinerja, keamanan, dan keandalan secara terus-menerus, bukan menunggu siklus pengujian menjelang peluncuran.
- **Pengurangan risiko regresi berulang**: Menjalankan rangkaian regresi otomatis dengan sering menurunkan kemungkinan commit kecil merusak fitur yang sudah matang.

### Risiko dan tantangan pengujian yang diperkenalkan DevOps

DevOps bukan solusi tanpa biaya. CTFL menyoroti kompromi nyata yang perlu dikelola dengan sengaja:

- **Biaya penyiapan dan pemeliharaan pipeline**: Merancang, mengamankan, dan menjaga pipeline pengiriman CI/CD yang andal tetap berjalan memerlukan investasi rekayasa khusus.
- **Tuntutan alat integrasi berkelanjutan**: Tim perlu memperkenalkan, mengonfigurasi, dan memelihara kerangka kerja pengujian otomatis, lingkungan sementara, dan registri artefak.
- **Upaya otomatisasi besar dan flakiness**: Rangkaian yang cepat dan tepercaya membutuhkan pemeliharaan pengujian yang disiplin. Pengujian otomatis yang dirancang buruk menimbulkan alarm palsu dan memperlambat setiap merge.
- **Pengujian manual tetap penting**: Otomatisasi tinggi **tidak** menghilangkan kebutuhan akan pengujian eksploratif manual, penilaian kegunaan, atau evaluasi alur kerja kompleks yang menghadap pengguna, terutama saat persyaratan cepat berubah.

:::warning Pipeline CI hijau bukan berarti pengujian manual tidak diperlukan
Tim faktur LedgerLink kadang merayakan otomatisasi pipeline 100% sambil mengabaikan sesi eksploratif. Pemeriksaan otomatis sangat baik untuk menemukan regresi yang diketahui dengan cepat. Penguji berpengalaman tetap dibutuhkan untuk mengungkap hambatan alur kerja yang tidak terduga, pesan kesalahan yang membingungkan, dan kasus tepi tanpa skrip.
:::

## Menyesuaikan strategi dengan dua produk LedgerLink

Setelah memahami cara SDLC mengarahkan pengujian, LedgerLink berhenti memaksakan satu templat kaku untuk kedua produknya. Gateway penyelesaian transfer yang dirilis dua kali setahun mempertahankan keterlacakan model V yang terstruktur, laporan keluar fase formal, dan pemeriksaan penerimaan regulasi. Tim tetap memajukan tinjauan statis dan analisis pengujian ke tahap penyusunan persyaratan. Aplikasi web faktur menggunakan TDD, skenario BDD, gerbang regresi CI/CD otomatis, dan pengujian eksploratif terarah dalam inkremen pendek. Kedua produk mengikuti empat praktik pengujian SDLC universal dengan irama dan kedalaman yang sesuai konteks masing-masing.
