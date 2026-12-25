---
id: pmp-l-prc-8
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: id
title: "Merencanakan dan mengelola jadwal: menyusun dan menetapkan baseline"
summary: "Menyiapkan jadwal sesuai pendekatan yang dipilih, mengestimasi tugas, dan menetapkan baseline rencana."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Skenario proyek
Sebuah otoritas pelabuhan merencanakan perluasan terminal yang mencakup pekerjaan sipil, pengadaan derek (crane), dan sistem operasi baru. Pekerjaan sipil mengikuti jendela cuaca serta tabel pasang surut. Pembuatan derek direncanakan memakan waktu 30 minggu. Tim perangkat lunak bekerja dalam inkremen agile namun wajib berintegrasi dengan tanggal komisioning tetap. Manajer program harus menyusun satu jadwal yang menghormati tulang punggung prediktif, mengestimasi tugas berbasis bukti, berkoordinasi dengan operasi pelabuhan serta proyek pengerukan di sebelahnya, dan menetapkan baseline jadwal agar varians di kemudian hari memiliki tolok ukur yang jujur.
:::

## Menyusun dan menetapkan baseline jadwal proyek

### Penyusunan jadwal mengikuti pendekatan pengembangan

**Penyusunan jadwal mengikuti pendekatan pengembangan**: Menyiapkan jadwal dimulai dari pendekatan terpilih tiap komponen. Pekerjaan sipil memperoleh jaringan prediktif yang ditopang batasan pasang surut dan cuaca. Derek memperoleh milestone pengadaan mundur dari waktu tunggu pembuatannya. Inkremen perangkat lunak memperoleh rencana iterasi yang dipatok ke tanggal integrasi alih-alih berpura-pura lingkup fitur sudah tetap berkuartal-kuartal di muka. Koherensi hybrid hadir dari sambungannya: peristiwa integrasi perangkat lunak selaras dengan pengiriman derek dan kesiapan dermaga di tulang punggung jadwal. Satu artefak jadwal menampung ketiga irama tersebut dengan horizon perencanaan berbeda, rinci dalam jangka pendek dan berlevel milestone untuk jangka lebih jauh. Memaksakan rincian seragam di semua bagian memboroskan upaya perencanaan pada perangkat lunak jauh di depan dan kurang melindungi pekerjaan bergantung cuaca yang tanggalnya tidak memberi ampun.

Nilailah penyusunan dengan memeriksa apakah tiap irama jadwal komponen cocok dengan pendekatannya dan sambungannya selaras ke tanggal tulang punggung.

### Estimasi menggunakan tolok ukur, histori, dan tiga titik

**Estimasi menggunakan tolok ukur, histori, dan tiga titik**: Estimasi tugas menggabungkan durasi aktivitas, ketergantungan, milestone, dan bila relevan story point, berpijak pada data historis serta tolok ukur. Tim pelabuhan membandingkan pemasangan derek dengan dua terminal sebanding dan memakai estimasi tiga titik saat ketidakpastian lebar. Paket dengan optimis 10, paling mungkin 14, dan pesimis 18 minggu diestimasi pada 10 ditambah 4 kali 14 ditambah 18, seluruhnya dibagi 6, menghasilkan 14 minggu. Laju waktu henti pasang surut historis menyesuaikan durasi sipil alih-alih membiarkan cuaca sekadar catatan lisan. Estimasi yang dicatat beserta dasarnya memungkinkan varians kelak didiagnosis sebagai galat estimasi, keterlambatan eksekusi, atau perubahan lingkup, tiga penyebab yang membutuhkan tiga respons berbeda.

Nilailah estimasi dengan memeriksa apakah dasar, sumber historis, dan nilai tiga titik dicatat untuk setiap tugas penting.

### Ketergantungan dan koordinasi menyingkap kendala nyata

**Ketergantungan dan koordinasi menyingkap kendala nyata**: Membuat jadwal berarti mengurutkan menurut ketergantungan, termasuk yang bersifat eksternal: serah terima alur proyek pengerukan, penutupan tambatan oleh operasi pelabuhan, dan pengalihan utilitas milik pemerintah kota. Rapat koordinasi bersama operasi mengunci jendela penutupan sebelum jaringan mengeras di sekitar harapan belaka. Pemasangan derek menunggu pengiriman derek sekaligus penguatan dermaga paralel. Baseline menempatkan kedua pendahulu pada minggu ke-36. Pergeseran di salah satu cabang dapat menggeser awal pemasangan, jadi tetapkan pemilik pada masing-masing cabang dan pantau keduanya. Kejujuran ketergantungan sejak dini mengubah kejutan kelak menjadi risiko terpantau dengan pemilik yang sudah dinamai.

Nilailah jaringan dengan memeriksa apakah ketergantungan eksternal mencantumkan pemilik dan tanggal terkonfirmasi dari pemiliknya.

### Penetapan baseline membekukan rujukan pembanding varians

**Penetapan baseline membekukan rujukan pembanding varians**: Menetapkan baseline jadwal merekam tanggal disetujui sebagai rujukan kinerja, setelah pemangku kepentingan menyepakati milestone dan kepemilikan float. Baseline pelabuhan memuat minggu pengiriman derek, gerbang kesiapan dermaga, dan peristiwa integrasi perangkat lunak, diberi versi lalu dibagikan ke operasi serta proyek tetangga. Eksekusi kemudian dikelola terhadap baseline melalui rencana manajemen jadwal yang menyatakan irama pembaruan, ambang varians, dan jalur perubahan. Tanpa baseline, setiap percakapan prakiraan menegosiasikan ulang apa yang pernah dijanjikan. Dengan baseline, keterlambatan adalah angka berpenyebab jelas, pemakaian float menjadi aset bersama yang terlihat, dan opsi pemulihan dapat dihitung biayanya terhadap komitmen awal.

Nilailah penetapan baseline dengan memeriksa apakah tanggal milestone disetujui diberi versi, dibagikan ke pihak bergantung, dan dikendalikan perubahannya.


## Memetakan jalur kritis dan milestone

Susun dan tetapkan baseline jadwal perluasan terminal melintasi pekerjaan sipil, derek, dan inkremen perangkat lunak.

1. Rencanakan irama tiap komponen sesuai pendekatan, rinci pada jangka pendek dan berlevel milestone untuk horizon jauh.
2. Estimasi tugas penting dari tolok ukur dan histori, memakai nilai tiga titik saat ketidakpastian lebar.
3. Urutkan ketergantungan mencakup serah terima pengerukan, penutupan tambatan, dan pengalihan utilitas dengan tanggal terkonfirmasi pemiliknya.
4. Telusuri rantai derek untuk menemukan pendahulu penentu laju lalu pusatkan kontinjensi dan perhatian di sana.
5. Sepakati milestone dan kepemilikan float bersama pemangku kepentingan, lalu tetapkan baseline dan beri versi jadwal.
6. Publikasikan rencana manajemen jadwal: irama pembaruan, ambang varians, dan jalur perubahan.

```text
Kutipan baseline jadwal
Pekerjaan sipil dermaga: jaringan prediktif, jendela pasang surut, milestone minggu ke-40
Derek: manufaktur selesai minggu ke-30, pengiriman selesai minggu ke-36
Penguatan dermaga paralel: siap minggu ke-36
Pendirian minggu ke-36 sampai 42, lalu komisioning hingga minggu ke-44
Gate komisioning: minggu ke-48, dipakai bersama operasi pelabuhan
Perangkat lunak: inkremen setiap 3 minggu, acara integrasi minggu ke-44
Contoh tiga titik: (10 + 4x14 + 18) / 6 = 14 minggu
Versi baseline 1.0, proyek pengerukan yang bergantung sudah diberi tahu
```

Kutipan baseline tersebut memperlihatkan perencanaan hybrid bekerja sebagai satu artefak. Rincian perangkat lunak agile tetap berhorizon dekat sementara peristiwa integrasinya mengunci ke rantai derek, sehingga tidak ada sisi yang mengabaikan irama sisi lain. Perhitungan tiga titik tercatat bersama masukannya, menjadikan estimasi empat belas minggu dapat diaudit saat realisasi tiba. Pemberitahuan ke proyek pengerukan tetangga saat penetapan baseline mengubah koordinasi dari temuan belakangan menjadi ketergantungan terkelola.

| Komponen | Irama | Jangkar kunci |
|---|---|---|
| Pekerjaan sipil | Jaringan prediktif | Milestone pasang surut minggu 40 |
| Derek | Milestone pengadaan | Pengiriman & dermaga siap minggu 36 |
| Perangkat lunak | Inkremen 3 minggu | Integrasi minggu 44 |

## Waspadai jebakan pengiriman berikut

- **Rincian seragam di mana saja.** Perangkat lunak jangka jauh direncanakan berlebihan, pekerjaan cuaca kurang terlindungi, upaya terbuang di dua arah.
- **Estimasi tanpa dasar.** Varians yang tak dapat didiagnosis kelak membuang percakapan pemulihan.
- **Ketergantungan eksternal diasumsikan.** Tanggal serah terima tak terkonfirmasi dari tetangga berubah menjadi kejutan kritis.
- **Kontinjensi disebar merata.** Pendahulu penentu laju membutuhkan perlindungan, bukan porsi rata bagi semua tugas.
- **Tanpa baseline.** Keterlambatan menjadi opini karena tidak ada rujukan tetap untuk diukur.

:::predict Tugas C memiliki 6 hari **total float** dan 2 hari **free float**. Tugas itu meleset 4 hari. Apakah tanggal selesai proyek ikut bergeser?
Tidak. Karena keterlambatan 4 hari tetap berada di dalam **total float** 6 hari milik Tugas C, tanggal akhir proyek keseluruhan tidak terpengaruh, meskipun melampaui **free float** 2 hari sehingga menunda tugas penerus langsungnya selama 2 hari.
:::

:::warning Awasi juga jalur mendekati kritis
Jalur dengan float hanya 1 atau 2 hari dapat berubah menjadi jalur kritis baru setelah keterlambatan kecil pemasok. Pantau baik aktivitas ber-float nol maupun yang mendekati kritis di setiap siklus pelaporan.
:::

### Memeriksa kewajaran ketergantungan jadwal dan penyangga

Sebelum menerbitkan jadwal ber-baseline, uji durasi optimistis dengan data historis tim serta estimasi tiga titik di tempat ketidakpastian tinggi. Pastikan lead, lag, milestone vendor eksternal, dan jendela persetujuan regulasi tampil eksplisit di diagram jaringan agar jalur kritis terhitung mencerminkan kendala operasional nyata.

### Pemeriksaan cepat di lingkungan prediktif, agile, dan hybrid

### Tutup keputusan float tanpa menggeser tanggal yang keliru

Untuk pemeriksaan float, penyusun jadwal memegang perhitungan jaringan dan pemilik aktivitas mengonfirmasi selesai aktualnya. Catat enam hari total float tugas terpisah dari dua hari free float-nya sebelum menyetujui respons pemulihan apa pun. Keterlambatan empat hari menghabiskan seluruh dua hari free float, sehingga penerus langsungnya diprakirakan mundur dua hari. Keterlambatan yang sama tetap berada di dalam total float enam hari tugas tersebut, menyisakan dua hari total float; di bawah asumsi jaringan yang dinyatakan, hal itu tidak menggeser tanggal selesai proyek. Manajer proyek harus memperbarui prakiraan penerus, menghitung ulang jalurnya, dan memberi tahu pemilik tersebut, namun tidak boleh melaporkan akhir proyek terlambat empat hari.

Bukti penerimaannya adalah kutipan jadwal bertanggal yang memperlihatkan tanggal baseline dan prakiraan, kedua nilai float, varians empat hari, serta tanggal penerus yang dihasilkan. Penyusun jadwal mencatat perhitungan; pemilik tugas memvalidasi durasi aktual dan sisa durasi; pemilik penerus mengonfirmasi dampak serah terima. Manajer lalu memeriksa jalur serta batasan lain sebelum menerbitkan status, sebab batasan terpisah atau logika yang berubah dapat memengaruhi prakiraan selesai. Pembedaan ini juga cocok dengan kasus jadwal terminal pada pelajaran 8b, saat 10 hari kerja float relatif jaringan milik pengiriman dan 10 hari kerja margin gerbang merupakan ukuran yang berbeda. Pembaruan mingguan harus mempertahankan baseline, menampilkan float mana yang terpakai, dan menugaskan keputusan pemulihan hanya apabila prakiraan terhitung ulang mengancam gerbang yang disetujui.

:::exam-lens Apa yang diuji ECO Juli 2026
- Menyiapkan irama jadwal per pendekatan dengan sambungan selaras di satu artefak.
- Mengestimasi dari histori dan tolok ukur dengan nilai tiga titik tercatat.
- Mengonfirmasi ketergantungan eksternal beserta pemilik dan tanggalnya sebelum penetapan baseline.
- Menetapkan baseline milestone disetujui di bawah pengendalian perubahan bersama rencana manajemen jadwal.
:::
