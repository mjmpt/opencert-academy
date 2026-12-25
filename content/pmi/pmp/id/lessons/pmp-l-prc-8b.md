---
id: pmp-l-prc-8b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: id
title: "Merencanakan dan mengelola jadwal: menganalisis dan mengendalikan"
summary: "Mengeksekusi rencana manajemen jadwal, menganalisis variasi, dan memulihkan jalur kritis."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["longest path through the project", "critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Skenario proyek
Pada akhir minggu status ke-30, tim peningkatan terminal meninjau dua keterlambatan jalur. Pembuatan derek (crane) diprakirakan selesai pada minggu ke-30. Pengiriman lalu memakan waktu enam minggu. Penguatan dan kesiapan dermaga adalah pendahulu paralel, juga direncanakan selesai pada minggu ke-36, namun prakiraan terbarunya adalah minggu ke-38, terlambat dua minggu. Pemasangan (erection) baru dapat dimulai setelah pengiriman maupun kesiapan dermaga selesai, lalu memakan waktu enam minggu, diikuti dua minggu komisioning. Pekerjaan pengerukan dan tambatan membentuk jalur terpisah sepanjang 42 minggu, dan serah terimanya terlambat tiga hari kerja. Gerbang komisioning yang disetujui adalah minggu ke-48. Gunakan lima hari kerja per minggu, tautan finish-to-start, tanpa lead atau lag, dan tanpa perataan sumber daya dalam model sederhana ini. Manajer proyek harus membedakan float jalur jaringan dari margin gerbang.
:::

## Menganalisis varians dan mengendalikan jadwal

### Analisis jalur kritis menemukan di mana keterlambatan benar-benar berdampak

**Analisis jalur kritis menemukan di mana keterlambatan benar-benar berdampak**: Analisis variasi jadwal dimulai dari logika jaringan, bukan dari aktivitas terlambat yang paling ramai dibahas. Urutan ketergantungannya tegas: pembuatan derek selesai pada minggu ke-30, lalu pengiriman berjalan hingga minggu ke-36. Penguatan dan kesiapan dermaga adalah pendahulu paralel dengan baseline selesai minggu ke-36 dan prakiraan saat ini minggu ke-38. Pemasangan menunggu kedua pendahulu tersebut, sehingga baru dimulai pada minggu ke-38, selesai minggu ke-44, dan komisioning selesai minggu ke-46. Jalur baseline yang disetujui adalah 30 + 6 + 6 + 2 = 44 minggu. Cabang kesiapan dermaga yang terlambat kini mengendalikan prakiraan pada minggu ke-46. Pengiriman memiliki dua minggu, atau 10 hari kerja, float relatif jaringan terhadap kesiapan dermaga. Prakiraan saat ini tetap memenuhi gerbang minggu ke-48 dengan sisa dua minggu, atau 10 hari kerja, margin gerbang. Keterlambatan yang sudah terjadi menghabiskan separuh dari margin awal 20 hari kerja, namun belum menggeser gerbang eksternal. Tambahan 10 hari kerja keterlambatan lagi akan menghabiskan sisa margin dan menempatkan prakiraan selesai tepat di gerbang; keterlambatan lebih jauh akan melanggar gerbang tanpa pemulihan atau perubahan gerbang yang disetujui. Keterlambatan pengerukan tiga hari berada di jalur lain dan tidak mengubah prakiraan pengendali ini selama float-nya tetap positif.

Nilailah analisis dengan memeriksa apakah dampak keterlambatan dihitung menelusuri jaringan, jalur demi jalur.

### Float adalah aset bersama yang dipakai secara sadar

**Float adalah aset bersama yang dipakai secara sadar**: Float wajib dilaporkan terhadap rujukan bernama. Untuk jalur derek dan dermaga, prakiraan selesai minggu ke-46 berjarak 10 hari kerja sebelum gerbang minggu ke-48. Cabang pengiriman selesai pada minggu ke-36, dua minggu sebelum kesiapan dermaga pada minggu ke-38, sehingga memiliki 10 hari kerja float relatif jaringan. Kedua angka itu terpisah: satu adalah ruang sebelum gerbang, satu lagi adalah ruang sebelum penerus dapat dimulai. Untuk jalur tambatan, baseline selesai minggu ke-42 ditambah keterlambatan tiga hari kerja memberi minggu ke-42,6. Jalur ini memiliki 27 hari kerja menuju gerbang minggu ke-48 dan 17 hari kerja relatif terhadap selesai pengendali minggu ke-46. Keterlambatan tersebut mengonsumsi tiga hari kerja dari masing-masing ukuran float tambatan. Memperbarui kedua perbandingan tiap minggu memperlihatkan kapan suatu jalur menjadi pengendali dan apakah gerbang tetap dapat dicapai. Float adalah sifat terhitung dari jaringan ini beserta batasannya yang dinyatakan, bukan cadangan yang boleh dibelanjakan masing-masing tim secara sepihak.

Nilailah pengelolaan float dengan memeriksa apakah konsumsi dilacak per jalur disertai ambang pantau yang disepakati.

### Opsi pemulihan dihitung biayanya terhadap gerbang

**Opsi pemulihan dihitung biayanya terhadap gerbang**: Memulihkan gerbang yang terancam berarti memilih di antara pengurutan ulang, penambahan sumber daya, penahapan lingkup, dan penerimaan pergeseran tanggal, masing-masing dihitung biayanya dalam konsekuensi uang, risiko, dan kualitas. Karena prakiraan saat ini adalah minggu ke-46, manajer tidak boleh menggambarkan gerbang sudah bergeser. Opsi harus menunjukkan apakah ia melindungi sebagian atau seluruh sisa 10 hari kerja. Tim dapat menelaah giliran kerja kedua untuk kesiapan dermaga, persiapan rekayasa dan inspeksi awal yang tidak melanggar logika mulai, atau komisioning bertahap jika kriteria penerimaan mengizinkannya. Tiap opsi membutuhkan pemeriksaan sumber daya, tambahan biaya, implikasi kualitas serta keselamatan, dan prakiraan selesai yang jelas. Fast tracking tidak bisa sekadar memulai pemasangan sebelum kedua pendahulu wajib selesai. Mempercepat (crashing) pekerjaan kritis tanpa menghitung risiko kualitas pada pengerasan beton dermaga hanya mengulang galat awal dalam bentuk baru. Opsi berharga memungkinkan operasi pelabuhan memilih secara sadar antara biaya, gangguan penahapan, dan pergeseran tanggal.

Nilailah pemulihan dengan memeriksa apakah opsi menyatakan efek gerbang, biaya, dan risiko kualitas sebelum keputusan diminta.

### Mengeksekusi rencana menjaga varians tetap terlihat mingguan

**Mengeksekusi rencana menjaga varians tetap terlihat mingguan**: Eksekusi jadwal di bawah rencana manajemen berarti pembaruan mingguan dari tanggal mulai dan selesai aktual, penghitungan ulang jaringan, dan pelaporan varians terhadap ambang baseline. Varians prakiraan kesiapan dermaga dua minggu melampaui ambang eskalasi lima hari kerja dalam rencana manajemen jadwal. Pada minggu ke-30, tim mencatat prakiraan selesai minggu ke-38, memeriksa asumsi pengiriman serta sumber daya, dan mengeskalasi sisa 10 hari kerja margin gerbang. Penghitungan ulang mingguan juga menangkap perubahan logika: jika satu pendahulu selesai lebih awal di luar urutan, penerusnya tidak otomatis ditarik maju tanpa pemeriksaan sumber daya. Disiplin ini menjaga jadwal tetap menjadi instrumen prakiraan alih-alih ritual pelaporan, dan setiap keputusan pemulihan baru memperbarui baseline melalui pengendalian perubahan, menjaga catatan varians awal utuh untuk lessons learned.

Nilailah eksekusi dengan memeriksa apakah penghitungan ulang mingguan menggerakkan keputusan pemulihan dalam satu siklus sejak pelanggaran ambang.


## Menggunakan crashing dan fast tracking secara aman

Analisis variasi jadwal terminal pada minggu ketiga puluh dan siapkan opsi pemulihan berbiaya untuk gerbang komisioning.

1. Hitung ulang jaringan dari realisasi dan hitung panjang jalur untuk mengidentifikasi jalur kritis.
2. Alokasikan keterlambatan dermaga dan keterlambatan pengerukan ke jalurnya masing-masing dan nyatakan efek gerbangnya secara terpisah.
3. Lacak konsumsi float per jalur dan tempatkan jalur mendekati kritis pada status pantau.
4. Hitung biaya opsi pemulihan: kerja malam, persiapan paralel, komisioning bertahap, pergeseran tanggal.
5. Sajikan opsi ke operasi pelabuhan lengkap dengan konsekuensi biaya, risiko, kualitas, dan float.
6. Catat pemulihan terpilih, perbarui prakiraan setiap minggu, dan pertahankan catatan varians baseline tetap utuh.

```text
Pemeriksaan jalur kritis (kutipan perhitungan)
Tanggal status: akhir minggu ke-30; gate komisioning yang disetujui: minggu ke-48
Kalender: 5 hari kerja/minggu; tautan finish-to-start; tanpa lead/lag; tanpa perataan sumber daya
Manufaktur derek: selesai minggu ke-30; pengiriman: 6 minggu, selesai minggu ke-36
Penguatan/kesiapan dermaga: baseline selesai minggu ke-36; prakiraan kini minggu ke-38, terlambat 2 minggu
Pendirian menunggu pengiriman dan kesiapan dermaga; 6 minggu dari minggu ke-38 sampai minggu ke-44
Komisioning: 2 minggu; penyelesaian pengendali saat ini minggu ke-46
Jalur pengendali baseline: 30 + max(6 pengiriman, 6 kesiapan dermaga) + 6 pendirian + 2 komisioning = 44 minggu
Margin gate baseline: 48 - 44 = 4 minggu = 20 hari kerja
Margin gate saat ini: 48 - 46 = 2 minggu = 10 hari kerja; keterlambatan saat ini menghabiskan 10 dari 20 hari
Tambahan 10 hari kerja mencapai minggu ke-48; keterlambatan lebih lanjut melanggar gate tanpa pemulihan/perubahan
Float relatif cabang pengiriman: minggu ke-38 - minggu ke-36 = 2 minggu = 10 hari kerja
Jalur dermaga: baseline minggu ke-42 + 3 hari kerja = prakiraan minggu ke-42.6
Float gate dermaga: 48 - 42.6 = 5.4 minggu = 27 hari kerja
Float relatif dermaga: 46 - 42.6 = 3.4 minggu = 17 hari kerja
```

Perhitungan tersebut menunjukkan keterlambatan dermaga menghabiskan separuh margin gerbang awal sembari menjaga milestone eksternal minggu ke-48 tetap utuh. Pengiriman dan kesiapan dermaga merupakan pendahulu paralel, sehingga selisih dua minggu antara prakiraan selesainya saat ini menjadi float relatif jaringan pada pengiriman. Jalur tambatan memiliki 27 hari kerja ke gerbang dan 17 hari kerja relatif terhadap selesai minggu ke-46 saat ini. Nilai-nilai ini memungkinkan dewan operasi menguji keterlambatan mana yang berpotensi menjadi pengendali berikutnya. Usulan pemulihan apa pun tetap memerlukan tinjauan sumber daya dan kualitas sebelum dikomitmenkan.

| Jalur | Panjang | Efek gerbang |
|---|---|---|
| Pengiriman dan kesiapan dermaga, paralel | Pengiriman minggu 36, dermaga siap minggu 38 | Cabang pengiriman punya 10 hari kerja float relatif |
| Pemasangan dan komisioning | Mulai minggu 38, selesai minggu 46 | Sisa 10 hari kerja ke gerbang minggu 48 |
| Pekerjaan tambatan | Baseline minggu 42, prakiraan minggu 42,6 | 17 hari kerja float relatif, 27 ke gerbang |
| Inkremen perangkat lunak | Selaras ke integrasi | Dilindungi opsi penahapan |

## Kesalahan umum yang perlu dihindari

- **Keterlambatan paling nyaring didahulukan.** Perhatian rapat mengikuti volume keluhan alih-alih logika jaringan.
- **Float dibelanjakan diam-diam.** Pemakaian tak terlacak mengubah jalur sehat menjadi kritis tanpa peringatan.
- **Pemulihan tanpa perhitungan biaya.** Crashing tanpa perhitungan biaya menukar risiko jadwal dengan kegagalan kualitas.
- **Hanya pembaruan bulanan.** Pelanggaran ambang yang ditemukan terlambat kehilangan jendela pemulihan murah.
- **Menghapus varians lewat baseline ulang.** Menghapus tanggal awal merusak akuntabilitas dan pembelajaran.

```oca-walkthrough
{
  "id": "pmp-l-prc-8b-schedule-control",
  "mode": "flow",
  "platform": "PMI Schedule Control",
  "title": "Alur pemantauan jalur kritis dan kompresi jadwal",
  "caption": "Melindungi milestone dengan melacak float, varians, dan opsi kompresi yang terkendali.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "cp",
      "label": "Jalur Kritis",
      "sub": "Float jalur dan gerbang"
    },
    {
      "id": "var",
      "label": "Varians Jadwal",
      "sub": "Aktual vs Baseline"
    },
    {
      "id": "comp",
      "label": "Opsi Kompresi",
      "sub": "Crash atau Fast Track"
    },
    {
      "id": "upd",
      "label": "Baseline Ulang / Pantau",
      "sub": "Cek risiko & biaya"
    }
  ],
  "steps": [
    {
      "label": "1. Pantau Jalur Kritis",
      "note": "Bandingkan jalur prakiraan terpanjang dengan gerbang minggu ke-48; selesai minggu ke-46 saat ini menyisakan 10 hari kerja margin gerbang.",
      "activeNodes": [
        "cp"
      ]
    },
    {
      "label": "2. Ukur Varians",
      "note": "Pada minggu ke-30, catat prakiraan siap dermaga minggu ke-38 terhadap baseline minggu ke-36 dan perbarui tanggal jalur.",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "3. Evaluasi Kompresi",
      "note": "Nilai crashing atau fast tracking hanya setelah memeriksa logika pendahulu, ketersediaan sumber daya, biaya, dan risiko pengerjaan ulang.",
      "activeNodes": [
        "comp"
      ]
    },
    {
      "label": "4. Perbarui & Komunikasikan",
      "note": "Prakiraan saat ini minggu ke-46 terhadap gerbang minggu ke-48 yang tidak berubah; eskalasi jika margin prakiraan mendekati nol.",
      "activeNodes": [
        "upd"
      ]
    }
  ]
}
```

:::predict Seorang sponsor menuntut pemulihan dua minggu pada peluncuran bertenggat tetap. Anda mempertimbangkan **fast tracking** dua fase berurutan (menjalankan tinjauan keamanan paralel dengan pengkodean fitur). Pertukaran apa yang wajib Anda tandai lebih dulu?
**Fast tracking** menghindari tambahan biaya tenaga langsung dibanding **crashing**, tetapi meningkatkan risiko **pengerjaan ulang, cacat, dan temuan kepatuhan yang terlewat**. Dokumentasikan kenaikan risiko tersebut dan dapatkan persetujuan sponsor sebelum melanjutkannya.
:::

:::warning Kompres hanya aktivitas pada jalur kritis
Menambah lembur atau sumber daya pada tugas dengan float berlimpah membelanjakan uang ekstra tanpa memendekkan tanggal selesai proyek satu hari pun.
:::

### Mengomunikasikan opsi pemulihan secara jujur

Saat pergeseran jalur kritis mengancam milestone yang dikomitmenkan, sajikan kepada sponsor alternatif pemulihan konkret yang membandingkan biaya ekstra (**crashing**), tambahan risiko pengerjaan ulang (**fast tracking**), pelepasan lingkup bertahap (**de-scoping**), atau tanggal baseline yang direvisi. Pertukaran yang transparan membangun kepercayaan jangka panjang dan mencegah jadwal lembur paksa yang tidak realistis.

:::exam-lens Apa yang diuji ECO Juli 2026
- Menganalisis variasi melalui logika jaringan dan panjang jalur terhitung.
- Melacak float per jalur sebagai aset bersama dengan ambang pantau.
- Menghitung biaya opsi pemulihan terhadap gerbang dengan risiko biaya dan kualitas dinyatakan.
- Memperbarui mingguan dari realisasi serta menjaga varians baseline tetap terlihat di bawah pengendalian perubahan.
:::


## Catatan sumber

[Scheduling 101 milik PMI](https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701) menguraikan jalur terpanjang melalui jaringan aktivitas dan perlunya meninjau jalur ber-slack rendah. Durasi terhitung dan gerbang dalam pelajaran ini merupakan asumsi kasus. Validasi kalender aktual, tautan, batasan, dan penugasan sumber daya dalam jadwal disetujui sebelum berkomitmen pada tanggal pemulihan.
