---
id: ctfl-l-2.1b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.1]
lang: id
title: "Pengujian shift left dan retrospektif untuk perbaikan berkelanjutan"
summary: "Terapkan praktik shift-left yang konkret untuk menemukan cacat lebih awal dalam SDLC, nilai upaya awal dibanding penghematan di tahap berikutnya, dan jalankan retrospektif produktif yang memperbaiki pengujian serta pengembangan."
origin: ai-draft
sources:
  - url: https://agilemanifesto.org/principles.html
    title: "Principles behind the Agile Manifesto"
    checked: '2026-12-30'
    expect:
      - continuous delivery
      - regular intervals
      - reflect
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide (Schwaber & Sutherland)"
    checked: '2026-12-30'
    expect:
      - Sprint Retrospective
      - empirical
      - Scrum Team
  - url: https://dora.dev/capabilities/trunk-based-development/
    title: "Trunk-Based Development (DORA)"
    checked: '2026-12-30'
    expect:
      - trunk-based development
      - continuous integration
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Krisis menjelang akhir di BrightCart Logistics
Setiap kuartal rilis di BrightCart Logistics mengikuti pola melelahkan yang sama: persyaratan dibahas selama empat minggu tanpa penguji, pengodean berlangsung enam minggu, lalu pengujian dipadatkan menjadi sepuluh hari penuh tekanan sebelum peluncuran. Ketidakcocokan skema yang kritis dan kasus tepi gudang yang terlewat muncul tepat sebelum persetujuan rilis, memaksa perbaikan lembur dan penundaan. Retrospektif pascarilis juga berakhir dengan janji samar seperti "kita harus berkomunikasi lebih baik" tanpa tindak lanjut nyata. Memajukan pengujian dan menyusun retrospektif berbasis bukti memutus kedua pola itu.
:::

## Makna shift left

Pendekatan **shift left** memindahkan aktivitas pengujian **lebih awal dalam siklus hidup pengembangan perangkat lunak**, ke sisi kiri garis waktu tradisional dari kiri ke kanan (persyaratan -> desain -> pengodean -> pengujian -> rilis). Alih-alih menunggu build selesai sebelum pengujian dimulai, shift left memasukkan evaluasi kualitas pada saat produk kerja sedang disusun.

Shift left **tidak berarti melewati atau menghapus level pengujian selanjutnya**, seperti pengujian sistem atau pengujian penerimaan. Pendekatan ini mencegah kejutan mahal pada tahap akhir dengan menemukan persyaratan yang hilang, cacat desain, dan bug integrasi ketika perbaikannya masih murah. Investasi awal sedikit meningkat karena pelatihan, sesi kolaborasi, dan penyiapan otomatisasi lebih dini. Namun, total biaya kualitas turun karena jauh lebih sedikit cacat yang merambat ke kode, skrip pengujian, dan insiden produksi.

### Praktik shift-left konkret yang digunakan tim sehari-hari

CTFL v4.0.1 menyoroti lima cara praktis untuk menerapkan shift left tanpa mengganti seluruh toolchain:

1. **Meninjau spesifikasi dari sudut pandang pengujian**: Penguji memeriksa draf cerita pengguna, PRD, dan kontrak API untuk menemukan ambiguitas, pertentangan, jalur negatif yang hilang, serta frasa yang tidak dapat diuji seperti "cepat", "mudah digunakan", atau "menangani kesalahan dengan baik" sebelum pengembang menulis kode.
2. **Menulis kasus pengujian sebelum kode tersedia**: Menentukan kondisi pengujian, pemeriksaan penerimaan yang dapat dijalankan, dan pengujian unit terlebih dahulu, misalnya dengan TDD, ATDD, atau BDD, memvalidasi pemahaman bersama sejak dini. Kode kemudian menjadi sasaran yang jelas untuk memenuhi ekspektasi yang telah disepakati.
3. **Menggunakan integrasi berkelanjutan dan pengiriman berkelanjutan (CI/CD)**: Menjalankan pemeriksaan unit, kontrak, dan analisis statis otomatis yang cepat pada setiap commit trunk berumur pendek mengungkap regresi dalam hitungan menit, bukan minggu.
4. **Menyelesaikan analisis statis sebelum pengujian dinamis**: Menjalankan linter, pemeriksa tipe, pemindai keamanan SAST, dan audit dependensi secara otomatis di IDE pengembang dan pull request menemukan cacat yang dapat diprediksi sebelum lingkungan runtime dijalankan.
5. **Melakukan pengujian nonfungsional lebih awal pada level komponen**: Mengukur anggaran waktu respons, alokasi memori, rencana kueri SQL, dan aturan otorisasi dalam pengujian komponen atau API awal mencegah hambatan arsitektur yang sulit dirancang ulang setelah integrasi sistem lengkap.

| Praktik | Kebiasaan tradisional yang menggeser pengujian ke akhir | Kebiasaan shift left | Perubahan biaya cacat |
|---|---|---|---|
| **Kualitas persyaratan** | Spesifikasi tidak jelas langsung diserahkan ke pengembang; bug muncul saat UAT | Tinjauan bersama dari sisi kemudahan pengujian saat spesifikasi masih berupa draf | Ambiguitas diperbaiki dalam hitungan menit tanpa menulis ulang kode |
| **Penulisan pengujian** | Pengujian baru ditulis setelah fitur dibekukan | Kasus/kondisi pengujian disusun sebelum pengodean dengan TDD/ATDD/BDD | Mencegah logika disalahpahami sebelum implementasi |
| **Analisis statis** | Pemindaian keamanan/lint dijalankan sekali sebelum rilis triwulanan | Pemeriksaan otomatis di IDE dan setiap pull request | Menghapus bug jelas sebelum merge atau pengujian dinamis |
| **Pemeriksaan nonfungsional** | Pengujian beban dilakukan beberapa hari sebelum peluncuran | Tolok ukur komponen dan pemeriksaan rencana kueri dimasukkan ke CI | Menemukan batas penskalaan sebelum perlu mendesain ulang sistem |
| **Umpan balik integrasi** | Cabang fitur berumur panjang digabung sekali sebulan | Commit kecil berbasis trunk diuji terus-menerus di CI | Membatasi perubahan yang merusak ke satu commit kecil |

### Panduan interaktif: siklus umpan balik shift-left

Ikuti cara BrightCart memajukan pemeriksaan statis, penulisan test-first, otomatisasi CI, dan pemeriksaan nonfungsional awal, lalu menutup siklusnya dengan retrospektif.

```oca-walkthrough
{
  "id": "ctfl-l-2-1b-shiftleft",
  "mode": "flow",
  "title": "Pengujian shift-left dan siklus umpan balik berkelanjutan",
  "caption": "Pemeriksaan kualitas lebih awal mengurangi pengerjaan ulang pada persyaratan, desain, pengodean, integrasi CI, dan retrospektif rilis.",
  "trademark": "Skema ilustratif yang selaras dengan terminologi ISTQB CTFL Syllabus v4.0.1. OpenCert Academy independen dan tidak berafiliasi dengan atau didukung ISTQB.",
  "nodes": [
    {"id": "req", "label": "1. Draf Spesifikasi", "sub": "Tinjauan kemudahan uji"},
    {"id": "tfirst", "label": "2. Desain Test-First", "sub": "TDD / ATDD / BDD"},
    {"id": "static", "label": "3. Pemeriksaan Statis", "sub": "Linter, SAST, tinjauan PR"},
    {"id": "ci", "label": "4. Gerbang CI Cepat", "sub": "Unit + pemeriksaan NFR awal"},
    {"id": "sys", "label": "5. Sistem & UAT", "sub": "E2E, eksploratif, nilai"},
    {"id": "retro", "label": "6. Retrospektif", "sub": "Terapkan pelajaran lebih awal"}
  ],
  "steps": [
    {"label": "Tinjau spesifikasi sebelum pengodean", "note": "Penguji dan pemilik produk menghapus aturan gudang yang ambigu serta jalur kesalahan yang hilang dari draf cerita pengguna.", "activeNodes": ["req"]},
    {"label": "Tulis pengujian sebelum kode", "note": "Tentukan pengujian unit, skenario Given/When/Then, dan ekspektasi kontrak API agar implementasi memiliki sasaran perilaku yang jelas.", "activeNodes": ["tfirst", "req"]},
    {"label": "Terapkan gerbang statis pada pull request", "note": "Jalankan pemeriksa tipe, linter, pemindai SAST, dan tinjauan sejawat sebelum merge agar cacat tidak masuk ke lingkungan dinamis.", "activeNodes": ["static"]},
    {"label": "Jalankan CI cepat dan pemeriksaan NFR awal", "note": "Verifikasi perilaku komponen, kontrak integrasi, dan batas dasar latensi/memori pada setiap commit trunk.", "activeNodes": ["ci"]},
    {"label": "Validasi kesiapan sistem lengkap", "note": "Pertahankan pengujian sistem, sesi eksploratif, dan penerimaan pengguna untuk alur kerja nyata, bukan untuk mencari salah ketik dasar dalam kode.", "activeNodes": ["sys"]},
    {"label": "Terapkan perbaikan retrospektif lebih awal", "note": "Ubah cacat yang lolos dan hambatan menjadi pembaruan konkret pada templat, daftar periksa, atau gerbang CI untuk siklus berikutnya.", "activeNodes": ["retro", "req"]}
  ]
}
```

:::exam-lens Mengenali kompromi shift-left
Soal CTFL sering menanyakan **potensi kelemahan atau prasyarat** shift left. Ingat, pendekatan ini **mungkin memerlukan pelatihan, upaya, dan biaya tambahan lebih awal**, serta **memerlukan dukungan pemangku kepentingan dan kesiapan tim**. Penguji perlu dilibatkan sejak awal dan pengembang mungkin perlu mempelajari kebiasaan test-first. Namun, pendekatan ini diharapkan **menghemat waktu dan biaya secara keseluruhan** pada tahap SDLC berikutnya.
:::

## Retrospektif sebagai mesin perbaikan proses

Tim jarang menerapkan shift left dengan sempurna pada sprint pertama. **Retrospektif** menyediakan siklus umpan balik terstruktur yang mengubah hasil proyek nyata menjadi perbaikan terukur pada proses pengembangan dan pengujian.

Tim biasanya mengadakan retrospektif **di akhir iterasi**, misalnya Sprint Retrospective, pada tonggak rilis, saat proyek selesai, atau ketika ada kebutuhan khusus, misalnya setelah insiden produksi dengan tingkat keparahan tinggi. Dalam CTFL, retrospektif berguna pada **siklus hidup apa pun**, bukan hanya Scrum.

### Hal yang ditinjau dalam retrospektif produktif

Agar rapat tidak berubah menjadi sesi keluhan samar, peserta seperti penguji, pengembang, arsitek, pemilik produk, analis bisnis, dan perwakilan operasi memeriksa fakta konkret untuk menjawab tiga pertanyaan utama:

- **Apa yang berjalan baik dan perlu dipertahankan?** Praktik yang menemukan cacat lebih awal atau mempercepat pengiriman yang andal.
- **Apa yang tidak berjalan baik dan perlu diperbaiki?** Hambatan, lingkungan yang tidak stabil, persyaratan yang terlewat, dan serah terima yang terburu-buru.
- **Bagaimana perbaikan konkret akan diterapkan dan keberhasilan dipertahankan?** Tetapkan pemilik, tenggat, dan indikator yang dapat diukur.

Retrospektif bergantung pada **bukti empiris**. Tingkat kelulusan CI, jumlah cacat yang lolos, waktu penyelesaian tinjauan, dan catatan waktu henti lingkungan menggantikan tebakan. Setiap butir tindakan harus dicatat, memiliki penanggung jawab, dan ditinjau kembali dalam retrospektif berikutnya agar perbaikan benar-benar bertahan.

### Manfaat umum retrospektif efektif bagi pengujian

Ketika pengujian terlibat aktif dalam retrospektif, tim memperoleh lima manfaat yang berulang:

1. **Efektivitas dan efisiensi pengujian meningkat**: Kasus pengujian yang tidak stabil dikarantina atau ditulis ulang, daftar periksa manual yang lambat diubah menjadi pemeriksaan CI cepat, dan pengujian berulang dihapus.
2. **Kualitas testware meningkat**: Rencana pengujian, skrip, templat laporan bug, dan fixture yang disiapkan tetap akurat serta lebih mudah dipelihara.
3. **Ikatan dan pembelajaran tim menguat**: Pengembang, penguji, dan operasi berbagi sudut pandang dengan aman, mengungkap asumsi tersembunyi tanpa menyalahkan individu.
4. **Kualitas test basis meningkat**: Temuan berulang tentang spesifikasi yang tidak jelas mendorong tim memperketat daftar periksa Definition of Ready sebelum pengodean.
5. **Kerja sama pengembangan dan pengujian membaik**: Butir tindakan bersama menyelaraskan gerbang pull request, ekspektasi tinjauan, dan kepemilikan lingkungan di antara berbagai peran.

:::predict Dalam retrospektif terbaru BrightCart, engineer menemukan bahwa 40% bug gudang yang lolos berasal dari aturan "pengiriman palet parsial" yang tidak jelas. Bandingkan dua tindakan berikut: (A) "Penguji harus menguji lebih keras pada sprint berikutnya." (B) "Tambahkan pemeriksaan contoh pengiriman parsial ke templat cerita dan mulai undang QA ke penyempurnaan backlog pada hari Selasa; tinjau jumlah bug lolos dalam 2 sprint." Mana yang sesuai dengan panduan retrospektif CTFL?
**Opsi B.** Retrospektif efektif mengubah bukti empiris tentang akar penyebab menjadi perbaikan proses yang spesifik, memiliki penanggung jawab, dan terukur. Tindakan ini memperbarui Definition of Ready/praktik penyempurnaan dan mengukur hasilnya. Opsi A menyalahkan orang dan tidak mengubah proses yang mendasari masalah.
:::

:::warning Mengabaikan tindak lanjut merusak kepercayaan pada retrospektif
Jika tim berulang kali membahas gangguan lingkungan atau rangkaian CI yang tidak stabil tanpa menuntaskan tindakan yang ditugaskan, peserta berhenti berbicara jujur dan retrospektif menjadi sandiwara kosong. Batasi setiap siklus pada **satu hingga tiga perbaikan berdampak tinggi yang memiliki penanggung jawab**, lalu tunjukkan kemajuannya sebelum menambahkan tindakan lain.
:::

## Menggabungkan shift left dan retrospektif

Anggap **shift left** sebagai memindahkan jaring deteksi cacat lebih dekat ke tempat kesalahan terjadi, sedangkan **retrospektif** memperbaiki dan menyesuaikan jaring itu setelah setiap iterasi. Dengan menggabungkan tinjauan spesifikasi awal, kolaborasi test-first, pemeriksaan statis otomatis, dan gerbang CI cepat dengan retrospektif yang disiplin, tanpa menyalahkan, serta berbasis bukti, BrightCart mengubah krisis rilis tahap akhir menjadi siklus pengiriman yang tenang dan dapat diulang.
