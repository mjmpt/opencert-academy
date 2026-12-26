# Pemberitahuan Privasi: edisi browser

Versi 2026-12-26. Pemberitahuan ini berlaku untuk edisi browser OpenCert Academy, yaitu versi situs yang berjalan di browser Anda dan menyimpan progres Anda di perangkat Anda sendiri.

> **Ringkasnya.**
>
> - **Tidak ada akun** dan tidak perlu masuk. Jika Anda memilih nama panggilan, nama itu hanya tersimpan di browser ini.
> - **Progres Anda tetap di browser Anda**, di perangkat Anda. Progres tidak pernah dikirim kepada kami, dan kami tidak dapat melihatnya.
> - **Tanpa iklan, tanpa analitik, tanpa pelacakan, tanpa cookie, tanpa skrip pihak ketiga.**
> - Situs ini di-hosting di **GitHub Pages**. Seperti layanan hosting web lainnya, GitHub menerima alamat IP Anda saat browser memuat halaman (bagian 4).
> - Anda dapat **menyimpan, memindahkan, dan menghapus** progres Anda sendiri kapan saja di halaman Progres saya.

## 1. Siapa yang mengelola situs ini

OpenCert Academy adalah proyek open source. Situs ini berupa kumpulan file biasa yang diterbitkan dari repositori proyek di GitHub. Di baliknya tidak ada server milik kami, tidak ada basis data, dan tidak ada sistem akun.

## 2. Apa yang tetap di perangkat Anda

Situs menyimpan beberapa item di penyimpanan browser Anda. Item ini tetap di perangkat Anda dan tidak pernah dikirim kepada kami atau siapa pun.

| Item | Isinya | Berapa lama |
|---|---|---|
| `oca:progress` | Pelajaran yang Anda tandai selesai, ujian latihan Anda (soal yang ditampilkan, jawaban, skor, tanggal), kursus terakhir yang Anda pelajari, dan kapan terakhir Anda menyimpan file cadangan. Rencana belajar, jalur pembelajaran, riwayat tinjauan, lab dan proyek yang selesai, markah dan catatan | Sampai Anda menghapusnya |
| `oca:labs` | ID lab yang selesai dan tanggal penyelesaian | Sampai Anda menghapusnya |
| `oca:sim:<id>` | Posisi Anda dalam ujian latihan yang belum selesai, agar memuat ulang halaman tidak menghilangkan apa pun | Sampai Anda menyelesaikan ujian, paling lama 2 hari |
| `oca:nickname`, `oca:rail` | Nama panggilan opsional dan tata letak menu samping | Sampai Anda menghapusnya |
| `oca:theme`, `oca:lang` | Tampilan dan bahasa yang Anda pilih | Sampai Anda menghapusnya |
| `oca:persist` | Apakah browser setuju menyimpan penyimpanan situs secara permanen | Sampai Anda menghapusnya |
| `oca:risk` | Bahwa peringatan penyimpanan sudah ditampilkan di tab ini | Sampai Anda menutup tab |
| `oca-pages`, `oca-assets` | Salinan halaman, file soal, font, dan gambar, agar situs dan kursus yang Anda simpan untuk penggunaan offline bisa dibuka tanpa internet | Sampai Anda menghapusnya atau situs menggantinya dengan salinan yang lebih baru |

Situs meminta browser Anda menyimpan penyimpanan ini secara permanen ("penyimpanan persisten"). Browser yang memutuskan, dan browser tetap dapat menghapusnya, misalnya di jendela pribadi atau saat Anda menghapus data penjelajahan.

## 3. File cadangan

Di halaman Progres saya, Anda dapat menyimpan progres ke sebuah file (`opencert-progress-<tanggal>.json`) dan memuatnya lagi di browser atau perangkat lain. File dibuat oleh browser Anda dan disimpan di tempat yang Anda pilih. File tidak pernah diunggah. Siapa pun yang memiliki file itu dapat membaca progres Anda, jadi simpanlah seperti file pribadi lainnya.

File ini berisi markah dan catatan Anda. Nama panggilan dan jawaban ujian latihan yang belum selesai tetap di browser asal.

## 4. Hosting: GitHub Pages

Situs ini disajikan oleh GitHub Pages, layanan dari GitHub, Inc. Saat browser meminta halaman, GitHub menerima permintaan itu, termasuk alamat IP Anda dan teks user-agent browser Anda. GitHub menyatakan bahwa mereka mencatat alamat IP pengunjung situs GitHub Pages untuk tujuan keamanan. GitHub memproses data ini sesuai pernyataan privasinya sendiri (docs.github.com, "GitHub General Privacy Statement"). Kami tidak menerima log tersebut dan tidak memakai layanan analitik apa pun, baik dari GitHub maupun pihak lain.

Service Worker yang membuat situs bisa dipakai offline hanya membaca file dari situs ini. Situs tidak memuat apa pun dari domain lain: font, gambar, dan skrip semuanya berasal dari alamat yang sama.

## 5. Tautan dan laporan masalah

Pelajaran menautkan ke dokumentasi vendor (misalnya halaman Microsoft, AWS, atau Cisco). Situs-situs tersebut memiliki kebijakan privasi sendiri.

Tautan "Laporkan masalah" membuka Issue baru di repositori proyek di GitHub, dengan soal atau pelajaran yang sudah terisi. Tidak ada yang dikirim sampai Anda sendiri mengirim Issue tersebut, dalam keadaan masuk ke akun GitHub Anda. Issue bersifat publik: jangan cantumkan data pribadi. Di sana berlaku pernyataan privasi GitHub.

## 6. Data yang tidak kami kumpulkan

Kami tidak mengumpulkan atau menyimpan data pribadi apa pun tentang Anda. Artinya: tidak ada akun, alamat email, alamat IP, statistik penggunaan, cookie, maupun fingerprinting. Kami tidak menjual data, tidak menampilkan iklan, dan tidak memakai data Anda untuk melatih model kecerdasan buatan.

## 7. Pilihan dan hak Anda

Karena kami tidak memegang data pribadi Anda, tidak ada yang dapat kami berikan, perbaiki, atau hapus. Semua yang disimpan situs ada di perangkat Anda, di bawah kendali Anda:

- **Melihat dan memindahkan**: simpan file cadangan di halaman Progres saya.
- **Menghapus**: gunakan "Hapus progres" di halaman Progres saya, atau hapus data situs di pengaturan browser Anda.
- **Menjaganya**: simpan file cadangan secara rutin. Jika data browser dihapus tanpa cadangan, progres Anda hilang selamanya.

Untuk data yang dimiliki GitHub tentang kunjungan Anda, hubungi GitHub sesuai petunjuk dalam pernyataan privasinya. Anda juga dapat menghubungi otoritas pelindungan data pribadi kapan saja.

## 8. Anak-anak

Kursus ini menyiapkan orang untuk sertifikasi TI profesional. Situs tidak mengumpulkan data dari siapa pun, berapa pun usianya.

## 9. Perubahan pemberitahuan ini

Jika edisi browser mulai memproses data dengan cara baru, kami akan memperbarui pemberitahuan ini terlebih dahulu. Versi di bagian atas menunjukkan pemberitahuan yang berlaku.

## 10. Pertanyaan

Ajukan pertanyaan tentang pemberitahuan ini di repositori proyek di GitHub (tautan "Laporkan masalah" di bagian bawah setiap halaman). Issue bersifat publik, jadi jangan cantumkan data pribadi.
