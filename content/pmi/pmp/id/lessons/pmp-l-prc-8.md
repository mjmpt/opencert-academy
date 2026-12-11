---
id: pmp-l-prc-8
exam: pmp
lang: id
title: "Merencanakan dan mengelola jadwal: bangun dan baseline"
summary: "Siapkan jadwal untuk pendekatan terpilih, estimasikan tugas, dan baseline rencana."
---

## Skenario

Otoritas pelabuhan merencanakan ekspansi terminal yang mencakup pekerjaan sipil, pengadaan crane, dan sistem operasi baru. Pekerjaan sipil mengikuti jendela cuaca dan tabel pasang surut. Crane membawa waktu tunggu manufaktur delapan belas bulan. Tim perangkat lunak bekerja dalam increment agile tetapi harus terintegrasi dengan tanggal komisioning tetap. Manajer program harus membangun satu jadwal menghormati tulang punggung predictive, mengestimasi tugas dengan bukti, berkoordinasi dengan operasi pelabuhan dan proyek pengerukan tetangga, dan baseline jadwal agar varians kemudian memiliki sesuatu jujur untuk diukur.

## Hal yang perlu Anda ketahui

### Penyiapan jadwal mengikuti pendekatan pengembangan

**Penyiapan jadwal mengikuti pendekatan pengembangan**: Menyiapkan jadwal dimulai dari pendekatan terpilih per komponen. Pekerjaan sipil mendapat jaringan predictive didukung kendala pasang dan cuaca. Crane mendapat tonggak pengadaan mundur dari waktu tunggu manufaktur. Increment perangkat lunak mendapat rencana iterasi terpaku pada tanggal integrasi bukan berpura pura lingkup fitur tetap kuartal sebelumnya. Koherensi hybrid berasal dari jahitan: peristiwa integrasi perangkat lunak selaras dengan tanggal pengiriman crane dan kesiapan dermaga dalam tulang punggung. Satu artefak jadwal membawa ketiga ritme dengan horizon perencanaan berbeda mereka, rinci dekat dan tingkat tonggak lebih jauh. Meminta detail seragam di mana mana membuang upaya perencanaan pada perangkat lunak jauh dan mengomitmenkan kurang pekerjaan bergantung cuaca di mana tanggal tak kenal ampun.

Nilailah penyiapan dari apakah ritme jadwal setiap komponen cocok pendekatannya dan jahitan selaras tanggal tulang punggung.

### Estimasi menggunakan benchmark, riwayat, dan tiga titik

**Estimasi menggunakan benchmark, riwayat, dan tiga titik**: Estimasi tugas menggabungkan durasi aktivitas, ketergantungan, tonggak, dan bila relevan story point, berakar pada data historis dan benchmark. Tim pelabuhan membandingkan ereksi crane terhadap dua terminal sebanding dan menggunakan estimasi tiga titik di mana ketidakpastian lebar. Paket dengan optimistis 10, paling mungkin 14, dan pesimistis 18 minggu diestimasi 10 plus 4 kali 14 plus 18, semua dibagi 6, menghasilkan 14 minggu. Tingkat downtime pasang historis menyesuaikan durasi sipil bukan membiarkan cuaca sebagai caveat verbal. Estimasi dicatat dengan basisnya memungkinkan varians kemudian didiagnosis sebagai kesalahan estimasi, penundaan eksekusi, atau perubahan lingkup, tiga penyebab membutuhkan tiga respons berbeda.

Nilailah estimasi dari apakah basis, sumber historis, dan nilai tiga titik dicatat per tugas signifikan.

### Ketergantungan dan koordinasi mengekspos kendala nyata

**Ketergantungan dan koordinasi mengekspos kendala nyata**: Membuat jadwal berarti mengurutkan berdasarkan ketergantungan, termasuk eksternal: serah terima kanal proyek pengerukan, penutupan dermaga operasi pelabuhan, dan pengalihan utilitas dimiliki kota. Rapat koordinasi dengan operasi menetapkan jendela penutupan sebelum jaringan mengeras di sekitar harapan. Rantai ketergantungan ereksi crane tak kenal ampun: manufaktur, pengiriman, penguatan dermaga, ereksi, komisioning. Memplot rantai itu mengungkap pekerjaan dermaga sebagai pendahulu penentu kecepatan, agar perhatian manajemen dan kontinjensi berada di sana alih alih menyebar merata. Kejujuran ketergantungan awal mengubah kejutan kemudian menjadi risiko terpantau dengan pemilik sudah dinamai.

Nilailah jaringan dari apakah ketergantungan eksternal membawa pemilik dan tanggal terkonfirmasi dari pemiliknya.

### Baselining membekukan referensi varians diukur terhadapnya

**Baselining membekukan referensi varians diukur terhadapnya**: Baselining jadwal mencatat tanggal disetujui sebagai referensi kinerja, setelah kesepakatan pemangku kepentingan (stakeholder) tentang tonggak dan kepemilikan float. Baseline pelabuhan mencakup minggu pengiriman crane, gerbang kesiapan dermaga, dan peristiwa integrasi perangkat lunak, berversi dan didistribusikan ke operasi dan proyek tetangga. Eksekusi lalu mengelola terhadap baseline dengan rencana manajemen jadwal menyatakan irama pembaruan, ambang varians, dan rute perubahan. Tanpa baseline, setiap percakapan perkiraan menegosiasikan ulang apa yang dijanjikan. Dengan satu baseline, keterlambatan adalah angka dengan penyebab, konsumsi float adalah properti bersama terlihat, dan opsi pemulihan dapat berharga terhadap komitmen asli.

Nilailah baselining dari apakah tanggal tonggak disetujui berversi, dibagikan ke pihak tergantung, dan dikendalikan perubahan.

Verifikasi membutuhkan observasi baru, bukan ingatan tentang tindakan yang baru saja diambil. Buka kembali catatan untuk jadwal terbaseline dengan estimasi dan ketergantungan serta bandingkan nilai sebelum, keputusan yang dibuat, dan nilai sesudah dalam bidang yang sama. Periksa persistensi serta hasil langsungnya: kesepakatan yang disimpan di tempat yang salah, tanggal revisi yang tidak pernah mencapai jadwal bersama, atau catatan pemangku kepentingan yang diajukan di bawah kelompok yang salah akan lolos sekilas dan gagal pada peninjauan berikutnya. Lihat juga ke samping pada tetangga. Jika sebuah rencana berubah, pastikan register, backlog, atau daftar komunikasi terkait masih menunjuk ke versi terkini. Catat sumber tepat yang dikonsultasikan, tanggalnya, dan bidang yang membuktikan keberhasilan, agar peninjau dapat mengulang pemeriksaan tanpa meminta Anda merekonstruksi penalaran. Kebiasaan itu mengubah jawaban yang masuk akal menjadi bukti, dan bukti adalah apa yang dihargai opsi skenario ketika dua pilihan terdengar membantu tetapi hanya satu yang cocok dengan tujuan, kendala, dan momen yang dinyatakan dalam siklus hidup proyek.

## Cara kerja dalam praktik

Bangun dan baseline jadwal ekspansi terminal antar pekerjaan sipil, crane, dan increment perangkat lunak.

1. Rencanakan ritme setiap komponen berdasarkan pendekatan, dengan hari dekat rinci dan horizon jauh tingkat tonggak.
2. Estimasi tugas signifikan dari benchmark dan riwayat, menggunakan nilai tiga titik di mana ketidakpastian lebar.
3. Urutkan ketergantungan termasuk serah terima pengerukan, penutupan dermaga, dan pengalihan utilitas dengan tanggal terkonfirmasi pemilik.
4. Lacak rantai crane untuk menemukan pendahulu penentu kecepatan dan konsentrasikan kontinjensi dan perhatian di sana.
5. Sepakati tonggak dan kepemilikan float dengan pemangku kepentingan, lalu baseline dan versi jadwal.
6. Terbitkan rencana manajemen jadwal: irama pembaruan, ambang varians, dan rute perubahan.

```text
schedule baseline extract (extract)
civil berth works: predictive network, tide windows, milestone week 40
crane chain: manufacture 30 weeks, ship 6, quay ready week 34, erect weeks 38 to 44
commissioning gate: week 48, shared with port operations
software: increments every 3 weeks, integration event week 44
three point example: (10 + 4x14 + 18) / 6 = 14 weeks
baseline version 1.0, dependent dredging project notified
```

Ekstrak baseline menunjukkan perencanaan hybrid bekerja sebagai satu artefak. Detail perangkat lunak agile tetap dekat sedangkan peristiwa integrasinya terkunci ke rantai crane, agar tidak ada sisi berpura pura ritme lain hilang. Perhitungan tiga titik dicatat dengan inputnya, membuat estimasi empat belas minggu dapat diaudit ketika aktual tiba. Memberitahu proyek pengerukan tetangga saat baseline mengubah koordinasi dari penemuan kemudian menjadi ketergantungan terkelola.

| Komponen | Ritme | Jangkar kunci |
|---|---|---|
| Pekerjaan sipil | Jaringan predictive | Tonggak pasang minggu 40 |
| Crane | Tonggak pengadaan | Dermaga siap minggu 34 |
| Perangkat lunak | Increment 3 minggu | Integrasi minggu 44 |

## Kesalahan umum

- **Detail seragam di mana mana.** Perangkat lunak jauh terlalu direncanakan, pekerjaan cuaca kurang dilindungi, upaya terbuang dua arah.
- **Estimasi tanpa basis.** Varians tak terdiagnosis kemudian membuang percakapan pemulihan.
- **Ketergantungan eksternal diasumsikan.** Tanggal serah terima tak terkonfirmasi dari tetangga menjadi kejutan kritis.
- **Kontinjensi menyebar merata.** Pendahulu penentu kecepatan membutuhkan perlindungan, bukan saham setara untuk semua tugas.
- **Tanpa baseline.** Keterlambatan menjadi opini karena tidak ada yang ditetapkan untuk diukur.

## Fokus ujian

- Siapkan ritme jadwal per pendekatan dengan jahitan selaras pada satu artefak.
- Estimasi dari riwayat dan benchmark, dengan nilai tiga titik dicatat.
- Konfirmasi ketergantungan eksternal dengan pemilik dan tanggal sebelum baselining.
- Baseline tonggak disetujui di bawah kontrol perubahan dengan rencana manajemen.

## Ringkasan

- Penyiapan jadwal mengikuti pendekatan pengembangan: pertahankan pemilik yang dinamai, bukti terkini, dan titik peninjauan berikutnya bersama dalam satu catatan.
- Estimasi menggunakan benchmark, riwayat, dan tiga titik: pertahankan pemilik yang dinamai, bukti terkini, dan titik peninjauan berikutnya bersama dalam satu catatan.
- Ketergantungan dan koordinasi mengekspos kendala nyata: pertahankan pemilik yang dinamai, bukti terkini, dan titik peninjauan berikutnya bersama dalam satu catatan.
- Baselining membekukan referensi varians diukur terhadapnya: pertahankan pemilik yang dinamai, bukti terkini, dan titik peninjauan berikutnya bersama dalam satu catatan.
- Kerjakan jadwal terbaseline dengan estimasi dan ketergantungan dalam urutan tetap: amati, putuskan bersama orang yang tepat, catat, lalu verifikasi dengan pembacaan baru.
- Pilih opsi yang melindungi tujuan proyek dan orang yang harus menggunakan hasilnya, bukan opsi yang hanya tampak aktif.
