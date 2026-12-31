---
id: ctfl-l-4.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.4]
lang: id
title: "Teknik pengujian berbasis pengalaman: prediksi kesalahan, pengujian eksploratif, dan daftar periksa"
summary: "Bedakan prediksi kesalahan dan serangan kesalahan, jalankan pengujian eksploratif berbasis sesi secara terstruktur dengan charter dan debrief, serta rancang daftar periksa ringkas bernilai tinggi yang melengkapi pengujian kotak hitam dan kotak putih formal."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Test Analysis]
  - url: https://csrc.nist.gov/glossary/term/defect
    title: "Defect glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [defect]
  - url: https://csrc.nist.gov/glossary/term/penetration_testing
    title: "Penetration testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [penetration testing, security]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Bug yang tidak pernah disebut spesifikasi
Alat unggah dokumen lolos setiap partisi ekuivalensi, nilai batas, dan pengujian cabang unit. Beberapa menit setelah peluncuran beta, teknisi QA berpengalaman menyeret PDF kosong bernama `Q4 report (final)%.pdf` ke pengunggah, kehilangan Wi-Fi di tengah proses, lalu menyambung kembali. Bilah kemajuan membeku selamanya di 99% dan mengunci folder draf pengguna. Spesifikasi formal jarang mencantumkan jaringan seluler yang tidak stabil atau nama berkas yang dikodekan dengan persen; teknik berbasis pengalaman menguji hal-hal tersebut secara sengaja.
:::

## Gambaran teknik berbasis pengalaman

**Teknik pengujian berbasis pengalaman** memanfaatkan pengetahuan domain, intuisi, pemahaman cacat terdahulu, dan keterampilan investigasi tester untuk merancang serta menjalankan pengujian. Teknik ini tidak menggantikan teknik kotak hitam atau kotak putih; teknik ini **melengkapi** keduanya dengan mengungkap mode kegagalan tak terduga yang luput dari model sistematis dan pemeriksaan struktur kode.

| Teknik | Mekanisme inti | Tingkat struktur | Kekuatan utama | Batasan utama |
|---|---|---|---|---|
| **Prediksi kesalahan** | Memperkirakan kekeliruan dan menyusun **serangan kesalahan** yang terarah | Rendah (atau dipandu daftar taksonomi kesalahan) | Cepat menyasar jebakan pemrograman umum dan kumpulan bug terdahulu | Sangat bergantung pada ingatan pribadi mengenai kegagalan sebelumnya |
| **Pengujian eksploratif** | **Secara bersamaan** merancang, menjalankan, dan mengevaluasi pengujian sambil belajar | Rendah sampai sedang (lebih tinggi jika berbasis sesi dengan charter) | Ideal untuk spesifikasi minim, perubahan cepat, atau tenggat ketat | Lebih sulit diulang persis; bergantung pada keterampilan tester |
| **Pengujian berbasis daftar periksa** | Mengikuti daftar kondisi/pertanyaan uji yang dikurasi berdasarkan pengalaman | Sedang | Pedoman yang dapat diulang tanpa skrip rinci yang lambat | Dapat usang, membengkak, atau tidak konsisten kedalamannya jika terlalu samar |

## Prediksi kesalahan dan serangan kesalahan (FL-4.4.1)

**Prediksi kesalahan** memperkirakan lokasi munculnya kesalahan, cacat, dan kegagalan berdasarkan tiga sumber pengetahuan utama:

1. **Riwayat perilaku aplikasi**, termasuk area dengan regresi berulang atau modul lama yang rapuh.
2. **Jenis kesalahan yang umum dilakukan pengembang**, seperti loop meleset satu angka, dereferensi null, asumsi zona waktu, atau pemeriksaan otorisasi yang hilang.
3. **Kegagalan pada aplikasi serupa**, seperti insiden industri, masalah browser, percobaan ulang webhook pembayaran, dan kondisi balapan penulisan serentak.

### Kategori umum serangan kesalahan

Silabus CTFL v4.0 menyoroti enam kategori berulang yang sering mengungkap cacat melalui prediksi kesalahan:

| Kategori | Contoh umum untuk diselidiki |
|---|---|
| **Masukan** | Masukan valid keliru ditolak, string kosong, parameter wajib hilang, Unicode atau emoji tak terduga, spasi awal/akhir |
| **Keluaran** | Pembulatan desimal terpotong, pengodean karakter rusak, format tanggal lokal salah, ringkasan cache usang |
| **Logika** | Kasus `else`/default hilang, kondisi Boolean terbalik, operator salah (`&&` dibanding `||`), pemeriksaan status dilewati |
| **Perhitungan** | Pembagian nol, integer overflow, pergeseran presisi floating-point (`0.1 + 0.2`), operand rumus pajak salah |
| **Antarmuka** | Jumlah/jenis parameter tidak cocok, argumen tertukar, token API kedaluwarsa, penanganan percobaan ulang HTTP `429` atau timeout yang keliru |
| **Data** | Nilai default tidak diinisialisasi, kunci utama duplikat, kunci asing tanpa induk, migrasi null ke nol yang rusak |

### Prediksi terstruktur dengan serangan kesalahan

**Serangan kesalahan** mengubah intuisi ad hoc menjadi praktik yang dapat diulang. Tester membuat atau menggunakan **daftar kesalahan, cacat, dan kegagalan yang masuk akal** berdasarkan:

- Pengalaman pengujian pribadi dan tim
- Pelacak cacat historis dan evaluasi pascainsiden produksi
- Pengetahuan umum tentang kegagalan (misalnya pola keamanan OWASP saat pengujian penetrasi dan tinjauan keamanan)

Untuk setiap entri daftar kesalahan, tester merancang kasus uji terarah guna memicu kesalahan itu atau mengungkap kegagalan terkait. Misalnya, serangan kesalahan pada pemilih tanggal secara sistematis menguji 29 Februari pada tahun kabisat dan bukan kabisat, jeda saat peralihan Daylight Saving Time, serta pergantian tanggal di tengah malam UTC.

:::predict Tim terus menemukan bug produksi akibat cache browser usang setelah deployment. Bagaimana mereka mengubah riwayat itu menjadi serangan kesalahan?
Tambahkan serangan invalidasi cache yang konkret ke daftar tim (misalnya: *"Muat aplikasi sebelum deploy, deploy perubahan payload API yang tidak kompatibel, lalu kirim formulir tanpa hard refresh"*). Jalankan serangan itu secara eksplisit pada setiap rilis utama agar pelajaran lama menjadi pencegahan terstruktur.
:::

## Pengujian eksploratif dan pengujian berbasis sesi (FL-4.4.2)

Dalam **pengujian eksploratif**, tester **secara bersamaan merancang, menjalankan, dan mengevaluasi pengujian** sambil aktif mempelajari perilaku perangkat lunak. Alih-alih mengikuti skrip langkah demi langkah yang dibekukan, tiap pengamatan mengarahkan eksperimen berikutnya. Tester dapat mencoba mengunggah CSV besar, melihat indikator pratinjau yang lambat, lalu segera menyelidiki pembatalan di tengah unggah atau membuka tab browser kedua pada data yang sama.

Pengujian eksploratif paling bernilai ketika:

- Spesifikasi **tidak ada, tidak lengkap, atau sering berubah**.
- Pengujian dilakukan dengan **tekanan waktu besar**.
- Tim ingin **melengkapi rangkaian skrip formal** dengan investigasi manusia yang segar.

Efektivitasnya bergantung pada **tester berpengalaman** yang menggabungkan pengetahuan domain, pemikiran analitis, rasa ingin tahu, dan kreativitas. Tester sering menerapkan teknik formal selama eksplorasi, misalnya melihat bidang bilangan bulat lalu langsung memeriksa nilai batas.

### Menata eksplorasi dengan pengujian berbasis sesi

Eksplorasi tanpa batas bisa kehilangan fokus atau membuat pemangku kepentingan tidak tahu apa yang telah dicakup. **Pengujian berbasis sesi** menambahkan struktur ringan tanpa menghilangkan kemampuan beradaptasi:

1. **Test charter**: pernyataan misi ringkas yang menetapkan **tujuan pengujian** yang jelas (dianggap sebagai kondisi pengujian tingkat tinggi).
2. **Batas waktu**: durasi tetap (biasanya 45 sampai 90 menit) untuk menjaga fokus tanpa gangguan.
3. **Lembar sesi pengujian**: catatan ringan mengenai langkah yang dieksplorasi, butir cakupan yang dijalankan, pertanyaan terbuka, cacat yang ditemukan, dan pembagian waktu.
4. **Debrief**: percakapan singkat setelah sesi ketika tester menyampaikan temuan, risiko, dan ide tindak lanjut kepada pemangku kepentingan seperti pengembang atau pemilik produk.

| Elemen charter | Contoh konkret (modul kupon checkout) |
|---|---|
| **Target/cakupan** | Bidang kode promo dan hitung ulang subtotal keranjang pada web seluler |
| **Sumber daya/alat** | Dua akun uji (tamu dan loyalitas), kode kedaluwarsa/valid/dapat ditumpuk, pembatasan jaringan |
| **Misi/tujuan** | Temukan kesalahan pembulatan, gangguan pengiriman ganda, dan pesan penolakan yang tidak jelas saat menambah atau menghapus kode promo |
| **Batas waktu** | 60 menit (ditambah debrief 10 menit dengan pengembang checkout) |

Pengujian berbasis sesi memberi manajer laporan kemajuan yang transparan sambil membebaskan tester terampil untuk menindaklanjuti anomali begitu muncul.

:::warning Jangan samakan pengujian eksploratif dengan klik acak
Klik acak tidak memiliki charter, siklus pembelajaran, catatan, atau debrief. **Pengujian eksploratif** yang efektif adalah investigasi disiplin berbasis hipotesis, dipandu tujuan uji jelas dan pencatatan temuan.
:::

## Pengujian berbasis daftar periksa (FL-4.4.3)

Dalam **pengujian berbasis daftar periksa**, tester merancang, menerapkan, dan menjalankan pengujian yang mencakup **kondisi uji yang berasal dari daftar periksa**. Daftar periksa merangkum pengetahuan yang diperoleh dengan susah payah tentang hal yang penting bagi pengguna, hal yang sering rusak, atau heuristik kualitas yang berlaku pada fitur serupa, misalnya heuristik kegunaan atau pemeriksaan aksesibilitas.

Daftar periksa membantu pengujian **fungsional** maupun **nonfungsional**:

- **Daftar periksa validasi formulir**: *"Apakah pemangkasan spasi mempertahankan masukan valid? Apakah pesan kesalahan dapat diakses melalui keyboard?"*
- **Daftar periksa keamanan rilis**: *"Apakah setiap endpoint terautentikasi mengembalikan `403` saat diakses dengan ID sumber daya milik tenant lain?"*
- **Daftar periksa kegunaan**: *"Apakah antarmuka menunjukkan langkah pemulihan yang jelas ketika tindakan destruktif gagal?"*

### Aturan menulis daftar periksa yang efektif

Daftar periksa yang dirancang baik mengikuti disiplin editorial:

- **Rumuskan butir sebagai pertanyaan langsung** yang dapat diperiksa sendiri-sendiri dan tidak ambigu. Hindari pengingat samar seperti *"Uji keamanan"*.
- **Keluarkan pemeriksaan otomatis**: jangan habiskan perhatian tester pada aturan yang sudah ditegakkan dengan andal oleh linter CI atau pengujian otomatis.
- **Keluarkan kriteria masuk dan keluar**: simpan gerbang kesiapan dalam rencana pengujian, bukan daftar kondisi uji.
- **Buat butir ringkas dan mutakhir**: hapus butir yang tak lagi menemukan cacat setelah kebiasaan terbentuk, lalu tambahkan butir untuk cacat serius baru.
- **Cegah daftar membengkak**: daftar terlalu panjang menyebabkan kelelahan dan dibaca sekilas; pisahkan menurut area fitur atau tingkat risiko.

### Pertukaran variasi dan keterulangan

Jika kasus uji skrip terperinci tidak tersedia, daftar periksa memberi arahan praktis dan konsistensi dasar antar tester. Namun, **daftar periksa tingkat tinggi membuka ruang interpretasi**: dua tester yang menjalankan butir sama (*"Periksa perilaku keadaan kosong"*) dapat mencoba masukan dan alur berbeda.

- **Kelebihan**: eksplorasi yang lebih beragam sering menghasilkan **cakupan cacat keseluruhan yang lebih luas** di seluruh tim.
- **Kekurangan**: **keterulangan lebih rendah** dan perbandingan langkah demi langkah antar siklus rilis tidak seidentik skrip rinci.

Jika kepatuhan hukum atau audit mensyaratkan langkah identik setiap kali, padukan daftar periksa dengan kasus uji formal berskrip.

:::exam-lens Mengenali teknik berbasis pengalaman di CTFL v4.0 FL-4.4
- **Desain, eksekusi, dan evaluasi serentak** -> **Pengujian eksploratif**.
- **Batas waktu + test charter + lembar sesi + debrief** -> **Pengujian berbasis sesi**.
- **Mengantisipasi kesalahan/cacat umum + daftar kesalahan terkurasi** -> **Prediksi kesalahan / serangan kesalahan**.
- **Pertanyaan langsung yang dapat diperiksa, diperbarui rutin, tanpa butir otomatis/masuk-keluar, variasi cakupan lebih tinggi** -> **Pengujian berbasis daftar periksa**.
- Ingat: teknik ini **tidak** menggantikan metode kotak hitam atau kotak putih dalam konteks yang diatur; teknik ini melengkapi pendekatan formal dan unggul saat spesifikasi tidak lengkap atau jadwal ketat.
:::
