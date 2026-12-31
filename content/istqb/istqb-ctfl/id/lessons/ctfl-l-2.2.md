---
id: ctfl-l-2.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.2]
lang: id
title: "Level dan jenis pengujian, pengujian konfirmasi, serta pengujian regresi"
summary: "Bedakan lima level pengujian CTFL v4.0.1, klasifikasikan empat jenis pengujian inti pada berbagai level, serta pisahkan pengujian konfirmasi dari pengujian regresi dalam alur kerja CI dan rilis nyata."
origin: ai-draft
sources:
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Testing for Reliability (Google SRE Book)"
    checked: '2026-12-30'
    expect: [unit test, integration test, system test, regression, hermetic]
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [black box testing, functional]
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [white box testing, internal]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Gangguan saat liburan di PeakGear Commerce
PeakGear Commerce memperbarui microservice reservasi inventaris menjelang obral musim dingin. Semua pengujian unit pengembang lulus, tetapi saat pengujian beban, toko web kehilangan 12% pesanan ketika berkomunikasi dengan API ERP gudang eksternal. Manajer bingung mengapa "pengujian lulus" jika kontrak API eksternal rusak, apakah pengujian kinerja termasuk pengujian unit atau sistem, dan mengapa tim mengulang pemeriksaan checkout lama setelah hanya memperbaiki satu baris kode reservasi. Memisahkan **level pengujian**, **jenis pengujian**, **pengujian konfirmasi**, dan **pengujian regresi** memperjelas masalah.
:::

## Lima level pengujian CTFL v4.0.1

**Level pengujian** adalah kelompok aktivitas pengujian yang dikelola bersama. Setiap level merupakan fase atau lapisan terpadu dengan atribut berbeda agar tim menghindari celah maupun tumpang tindih yang boros: **objek pengujian, tujuan pengujian, test basis, cacat/kegagalan lazim, serta pendekatan dan tanggung jawab**. Level pengujian sering **tumpang tindih waktunya**. Dalam sprint Agile, misalnya, pengujian komponen dan perencanaan pengujian penerimaan dapat berjalan bersamaan.

CTFL v4.0.1 menetapkan **lima level pengujian**, dengan pengujian integrasi dibagi secara eksplisit menjadi integrasi komponen dan integrasi sistem:

| Level pengujian | Objek pengujian | Fokus/tujuan utama | Test basis umum | Pemilik umum |
|---|---|---|---|---|
| **1. Pengujian komponen** *(pengujian unit)* | Modul, kelas, fungsi individual secara terisolasi | Memeriksa logika internal, perhitungan, penanganan kesalahan; menemukan cacat lebih awal | Desain terperinci, kode, spesifikasi komponen, model data | Pengembang, biasanya memakai framework dan harness unit |
| **2. Pengujian integrasi komponen** *(integrasi unit)* | Antarmuka dan interaksi antar-komponen internal | Menemukan ketidakcocokan antarmuka, bug format data, dan kesalahan urutan pemanggilan dengan strategi top-down, bottom-up, atau big-bang | Desain perangkat lunak/sistem, diagram urutan, kontrak API internal | Pengembang, sering memakai mock/stub untuk komponen sekitar |
| **3. Pengujian sistem** | Sistem atau produk lengkap yang terintegrasi | Memvalidasi perilaku menyeluruh, alur fungsional, dan kualitas nonfungsional di lingkungan representatif | Spesifikasi sistem, cerita pengguna, analisis risiko, dokumen arsitektur | Tim pengujian independen atau QA yang tertanam, dapat menyimulasikan subsistem eksternal |
| **4. Pengujian integrasi sistem** | Antarmuka antara sistem yang diuji dan sistem/layanan **eksternal** | Memverifikasi pertukaran data lintas sistem, autentikasi, percobaan ulang, dan timeout dengan ERP pihak ketiga, gateway pembayaran, atau API mitra | Spesifikasi antarmuka, skema OpenAPI/pesan, SLA, protokol jaringan | Tim pengujian/spesialis integrasi di lingkungan mirip produksi |
| **5. Pengujian penerimaan** | Sistem lengkap dari sudut pandang pengguna, bisnis, dan operasi | Validasi dan kesiapan deployment; membangun keyakinan pemangku kepentingan bahwa kebutuhan terpenuhi | Proses bisnis, kebutuhan pengguna, kontrak, peraturan, prosedur operasional | Pengguna yang dituju, pemilik produk, operasi, pelanggan, regulator |

### Bentuk pengujian penerimaan

CTFL v4.0.1 menyoroti enam bentuk umum pengujian penerimaan, bergantung pada pihak yang memvalidasi kesiapan:

- **Pengujian penerimaan pengguna (UAT)**: Pengguna bisnis nyata atau representatif memeriksa apakah alur kerja harian sesuai kebutuhan operasi.
- **Pengujian penerimaan operasional (OAT)**: Tim operasi/SRE memvalidasi cadangan, pemulihan bencana, failover, peringatan pemantauan, pekerjaan pemeliharaan, dan patch keamanan.
- **Pengujian penerimaan kontraktual**: Memastikan hasil kerja memenuhi kriteria penerimaan eksplisit dalam kontrak vendor atau klien.
- **Pengujian penerimaan regulasi**: Menunjukkan kepatuhan terhadap peraturan hukum, industri, atau keselamatan, misalnya HIPAA, PCI DSS, dan aturan penerbangan.
- **Pengujian alfa**: Dilakukan calon/pengguna yang sudah ada atau kelompok independen di **organisasi pengembang** sebelum rilis luas.
- **Pengujian beta**: Dilakukan pelanggan atau pengguna eksternal di **lokasi mereka sendiri** dalam kondisi dunia nyata.

:::exam-lens Integrasi komponen dibanding integrasi sistem
Perhatikan **batas** yang disebutkan pada soal. Pengujian pemanggilan antara dua kelas internal PeakGear (`OrderService` -> `DiscountCalculator`) adalah **pengujian integrasi komponen**. Pengujian pemanggilan antara platform e-commerce PeakGear yang sudah selesai dan ERP gudang atau pemroses pembayaran **eksternal** adalah **pengujian integrasi sistem**.
:::

## Empat jenis pengujian inti dan penerapannya lintas level

**Level pengujian** menentukan *di mana dan seberapa luas* pengujian dilakukan. **Jenis pengujian** mengelompokkan aktivitas yang menargetkan **karakteristik kualitas** tertentu. Kebanyakan jenis pengujian dapat diterapkan pada **setiap level**, meskipun beberapa paling bermanfaat di level tertentu, seperti kegunaan pada level sistem atau penerimaan.

CTFL v4.0.1 membahas empat jenis pengujian inti:

1. **Pengujian fungsional** mengevaluasi *apa* yang seharusnya dilakukan perangkat lunak. Tujuan intinya adalah memeriksa **kelengkapan fungsional**, **ketepatan fungsional**, dan **kesesuaian fungsional**. Contohnya, memastikan PeakGear menghitung pajak penjualan dengan benar di berbagai negara bagian dan menolak jumlah negatif.
2. **Pengujian nonfungsional** mengevaluasi *seberapa baik* perangkat lunak bekerja dalam kondisi realistis, bukan sekadar apakah fitur tersedia. Contohnya efisiensi kinerja, keandalan, keamanan, kegunaan, kompatibilitas, kemudahan pemeliharaan, dan portabilitas, yang sering dipetakan ke karakteristik kualitas ISO/IEC 25010. Pemeriksaan kemampuan PeakGear menangani 5.000 pembeli liburan serentak adalah pengujian nonfungsional.
3. **Pengujian black-box** adalah pengujian berbasis spesifikasi yang menyusun pengujian dari **dokumentasi eksternal** seperti persyaratan, cerita pengguna, spesifikasi API, atau alur pengguna, **tanpa memeriksa struktur internal atau kode sumber**. Refaktor internal tidak mengubah ekspektasi black-box selama kontrak eksternal tetap sama.
4. **Pengujian white-box** adalah pengujian berbasis struktur yang menyusun pengujian dari **detail implementasi internal**, seperti cabang kode sumber, grafik alur kontrol, skema basis data, atau arsitektur sistem. Mengukur apakah pengujian unit mencakup setiap cabang `if/else` pada `DiscountCalculator` adalah pengujian white-box.

### Menggabungkan level dan jenis dalam matriks dua dimensi

Jangan menganggap jenis dan level pengujian saling eksklusif. Keduanya membentuk **kisi**:

| Level pengujian | Contoh fungsional | Contoh nonfungsional | Contoh black-box | Contoh white-box |
|---|---|---|---|---|
| **Komponen** | Kalkulator pajak menghasilkan 8% untuk ZIP contoh | Tolok ukur mikro memastikan loop berjalan di bawah 1 ms | Nilai batas dari docstring fungsi | Mencapai cakupan cabang 100% pada logika pajak |
| **Sistem** | Pembeli menyelesaikan checkout dengan kartu tersimpan | Uji beban bertahan pada 5.000 RPS dengan p95 di bawah 300 ms | Skenario checkout menyeluruh dari cerita pengguna | Memeriksa log yang mengonfirmasi jalur circuit-breaker percobaan ulang aktif |
| **Penerimaan** | Manajer gudang menyetujui alur retur massal | Audit aksesibilitas pembaca layar lulus WCAG | Daftar periksa alur bisnis dijalankan pengguna UAT | Jarang digunakan; biasanya berfokus pada nilai eksternal |

:::predict Pengembang memeriksa blok `catch` pada fungsi percobaan ulang pembayaran internal dan menulis pengujian untuk menjalankan setiap cabang penanganan kesalahan agar latensi tetap di bawah 50 ms saat timeout. Level pengujian dan jenis pengujian apa yang berlaku?
**Pengujian komponen**, karena satu fungsi diuji secara terisolasi. Ini menggabungkan **pengujian white-box**, yang berasal dari struktur cabang `catch` internal, dengan **pengujian nonfungsional**, yang mengukur anggaran latensi/efisiensi kinerja, serta perilaku fungsional penanganan kesalahan.
:::

## Pengujian konfirmasi dibanding pengujian regresi

Setiap kali perubahan kode diterapkan, baik untuk memperbaiki cacat maupun menambahkan fitur, dua pemeriksaan terkait perubahan yang berbeda melindungi kualitas rilis:

| Aspek | Pengujian konfirmasi *(pengujian ulang)* | Pengujian regresi |
|---|---|---|
| **Tujuan utama** | Memastikan **cacat awal benar-benar diperbaiki** | Memastikan perubahan **tidak merusak bagian perangkat lunak atau sistem terhubung yang tidak berubah** |
| **Pengujian yang dijalankan** | Pengujian persis yang sebelumnya **gagal**, ditambah pengujian baru yang mereproduksi bug jika ada | Pengujian yang sebelumnya **lulus** untuk area terdampak, dependensi bersama, dan alur penting |
| **Cakupan** | Sempit, terarah pada cacat tertentu yang telah diperbaiki | Lebih luas, meliputi komponen yang berubah, modul sekitar, dan terkadang sistem eksternal yang terhubung |
| **Manfaat otomatisasi** | Berguna jika bug dapat direproduksi dalam skrip otomatis, meski sering dijalankan manual sekali untuk verifikasi | **Sangat cocok untuk otomatisasi**: rangkaian dijalankan berulang dan terus bertambah di setiap rilis |
| **Peran analisis dampak** | Biasanya tidak diperlukan karena cacat sasaran sudah diketahui | Penting untuk memilih subset yang tepat saat seluruh rangkaian terlalu lambat dijalankan pada setiap commit |

Di PeakGear Commerce, perbaikan pesanan reservasi ERP yang hilang memicu **keduanya**:
1. **Pengujian konfirmasi**: jalankan kembali skenario timeout ERP yang menghilangkan 12% pesanan dan pastikan tidak ada pesanan yang hilang.
2. **Pengujian regresi**: jalankan rangkaian otomatis yang lebih luas untuk total keranjang, penerapan promosi bertumpuk, penarikan pembayaran, tanda terima email, dan pengisian ulang inventaris. Pastikan patch percobaan ulang tidak membuat reservasi ganda atau memperlambat checkout.

:::warning Ingat Prinsip 5 saat rangkaian regresi bertambah
Rangkaian regresi biasanya bertambah pada setiap rilis, sehingga menjalankan semua pengujian secara manual segera menjadi terlalu mahal. Otomatiskan pengujian regresi stabil bernilai tinggi di CI/CD, terutama dalam DevOps, lalu gunakan **analisis dampak** dan prioritas risiko untuk memusatkan pengujian mendalam pada perubahan yang memiliki cakupan dampak nyata.
:::

:::exam-lens Perhatikan istilah "uji ulang"
CTFL memakai **pengujian konfirmasi** untuk memverifikasi bahwa perbaikan *cacat yang diketahui* berhasil. Memeriksa apakah *fitur lain tetap berfungsi* setelah perbaikan itu selalu merupakan **pengujian regresi**. Jika soal menjelaskan pengulangan rangkaian pengujian setelah patch lingkungan atau OS untuk mencari efek samping, itu adalah **pengujian regresi** dan bagian dari pengujian pemeliharaan, yang dibahas berikutnya.
:::

## Menyelaraskan level, jenis, dan pengujian perubahan

Istilah yang jelas langsung menyelesaikan kebingungan PeakGear: pengujian unit tetap berfokus pada logika terisolasi yang cepat dengan ketelitian white-box tinggi; pengujian integrasi sistem menjaga kontrak ERP eksternal; uji beban nonfungsional mengukur kapasitas puncak liburan; pengujian penerimaan memastikan kesiapan operasi nyata; dan pipeline CI menjalankan rangkaian konfirmasi serta regresi secara otomatis pada setiap patch.
