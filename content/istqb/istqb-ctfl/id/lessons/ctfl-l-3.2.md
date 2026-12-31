---
id: ctfl-l-3.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-3.2]
lang: id
title: "Umpan balik dan proses tinjauan: aktivitas, peran, jenis tinjauan, dan faktor keberhasilan"
summary: "Terapkan praktik umpan balik dini dari pemangku kepentingan, ikuti lima aktivitas proses tinjauan umum, bedakan enam peran utama, bandingkan empat jenis tinjauan berdasarkan formalitas dan tujuan, serta kenali faktor keberhasilan tinjauan."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Static Testing]
  - url: https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/reviewing-changes-in-pull-requests/about-pull-request-reviews
    title: "About pull request reviews (GitHub Docs)"
    checked: '2026-12-30'
    expect: [pull request, review, approve, request changes]
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [verification, confirmation]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Desain ulang peringatan klinis tanpa perawat di ruang tinjau
Tim perangkat lunak rumah sakit membuat layar peringatan dosis obat dalam tiga sprint dengan memakai dokumen spesifikasi lama. Saat demo, perawat klinis menunjukkan bahwa banner merah untuk kondisi kritis tampak sama dengan peringatan stok rutin dan memerlukan empat klik untuk ditutup saat keadaan darurat. Karena pemangku kepentingan tidak memberi umpan balik ketika mockup dan prototipe disusun, tim kehilangan satu siklus rilis untuk mengerjakan ulang antarmuka dan menguji ulang alur regulasi.
:::

## Manfaat umpan balik pemangku kepentingan yang dini dan sering (FL-3.2.1)

Membangun perangkat lunak tanpa pemeriksaan rutin dengan pemangku kepentingan membuka rangkaian kegagalan yang mudah diprediksi: kebutuhan disalahpahami, upaya rekayasa terbuang, pengerjaan ulang terlambat, tenggat terlewat, gesekan tim, bahkan pembatalan proyek. Umpan balik dini dan sering menutup jarak antara asumsi tim dan kebutuhan nyata pemangku kepentingan.

Ketika pemangku kepentingan terus meninjau spesifikasi, wireframe, cerita pengguna, kontrak API, dan inkremen yang berfungsi sepanjang SDLC, organisasi memperoleh manfaat operasional konkret:

- **Masalah kualitas terlihat lebih awal**: Potensi cacat, kasus tepi yang hilang, dan kelemahan kegunaan muncul saat artefak masih murah untuk direvisi.
- **Kesalahpahaman persyaratan dicegah**: Frasa ambigu diselesaikan lewat dialog, bukan tebakan diam-diam saat pengodean.
- **Kebutuhan yang berubah ditangani lebih cepat**: Saat peraturan, prioritas pasar, atau harapan pelanggan berubah, pertemuan rutin membantu tim menerima dan menerapkan perubahan lebih awal.
- **Pemahaman produk bersama**: Pengembang dan penguji mempelajari maksud bisnis di balik fitur, alih-alih memperlakukan tiket sebagai daftar periksa terpisah.
- **Fokus pada nilai dan risiko tertinggi**: Masukan berkelanjutan mengarahkan kapasitas rekayasa terbatas ke fitur dengan nilai pemangku kepentingan terbesar dan risiko paling kritis.

Umpan balik paling efektif sebagai irama rutin, bukan satu persetujuan di akhir proyek. Dalam konteks Agile, penyempurnaan backlog, tinjauan sprint, dan walkthrough mockup cepat melengkapi tinjauan verifikasi formal untuk hasil kerja yang diatur regulasi.

## Proses tinjauan umum (FL-3.2.2)

Standar **ISO/IEC 20246** menetapkan kerangka tinjauan fleksibel dengan lima aktivitas. Tim menyesuaikan ketatnya setiap aktivitas dengan konteksnya: tinjauan pull request cepat memerlukan perencanaan minimal, sedangkan inspeksi kritis keselamatan menjalankan semua langkah secara formal dengan kriteria keluar dan metrik terdokumentasi. Produk kerja besar sering dibagi ke beberapa siklus tinjauan agar peninjau tetap fokus.

Berikut lima aktivitas tinjauan umum:

```oca-walkthrough
{
  "id": "ctfl-l-3-2-review-flow",
  "mode": "flow",
  "platform": "Proses Tinjauan ISO/IEC 20246",
  "title": "Lima aktivitas proses tinjauan umum",
  "caption": "Setiap tinjauan menyesuaikan lima aktivitas berurutan ini, mulai dari pemeriksaan tim ringan hingga inspeksi formal.",
  "trademark": "ISTQB adalah merek dagang terdaftar milik International Software Testing Qualifications Board. OpenCert Academy independen dan tidak berafiliasi dengan atau didukung ISTQB.",
  "nodes": [
    {"id": "plan", "label": "1. Perencanaan", "sub": "Cakupan, tujuan, kriteria keluar"},
    {"id": "init", "label": "2. Inisiasi tinjauan", "sub": "Akses, peran, kesiapan"},
    {"id": "indiv", "label": "3. Tinjauan individual", "sub": "Periksa & catat anomali"},
    {"id": "comm", "label": "4. Komunikasi & analisis", "sub": "Bahas, klasifikasikan, putuskan"},
    {"id": "fix", "label": "5. Perbaikan & pelaporan", "sub": "Perbarui artefak & laporkan"}
  ],
  "steps": [
    {"label": "1. Perencanaan", "note": "Tentukan cakupan dan tujuan tinjauan, produk kerja sasaran, karakteristik kualitas, area fokus, kriteria keluar terukur, standar referensi, anggaran upaya, dan jadwal.", "activeNodes": ["plan"]},
    {"label": "2. Inisiasi tinjauan", "note": "Verifikasi kesiapan sebelum pekerjaan dimulai. Bagikan artefak dan referensi pendukung, pastikan izin akses, dan pastikan setiap peserta memahami peran yang ditugaskan.", "activeNodes": ["init"]},
    {"label": "3. Tinjauan individual", "note": "Setiap peninjau memeriksa artefak secara mandiri memakai teknik yang dipilih, seperti tinjauan berbasis daftar periksa atau skenario, lalu mencatat anomali, rekomendasi, dan pertanyaan.", "activeNodes": ["indiv"]},
    {"label": "4. Komunikasi dan analisis", "note": "Anomali yang dicatat belum otomatis merupakan cacat terkonfirmasi. Peserta membahas setiap butir untuk menetapkan status, pemilik, dan tindakan, lalu menilai kualitas keseluruhan serta kebutuhan tindak lanjut.", "activeNodes": ["comm"]},
    {"label": "5. Perbaikan dan pelaporan", "note": "Penulis atau pemilik memperbaiki cacat yang diterima, mencatat status cacat terbaru, memeriksa kriteria keluar, serta menerbitkan hasil dan metrik tinjauan kepada pemangku kepentingan.", "activeNodes": ["fix"]}
  ]
}
```

Perhatikan perbedaan penting pada langkah 4: **tidak setiap anomali yang dicatat benar-benar cacat**. Peninjau mungkin mengajukan pertanyaan karena konteks tidak tersedia, preferensi gaya yang tidak berbahaya, atau aturan bisnis yang disalahpahami. Komunikasi dan analisis memisahkan cacat nyata dari alarm palsu, menentukan siapa yang memperbaiki setiap butir yang diterima, dan memutuskan apakah artefak memenuhi kriteria keluar atau memerlukan tinjauan lanjutan.

Pada tim rekayasa modern, alur pull request mencerminkan siklus yang sama dalam skala kecil. Membuka pull request dengan cakupan jelas dan menautkan persyaratan mencerminkan perencanaan serta inisiasi; komentar baris per baris merupakan tinjauan individual; diskusi berutas yang meminta perubahan mengklasifikasikan anomali; persetujuan setelah commit dan pemeriksaan lulus menyelesaikan perbaikan serta pelaporan.

:::predict Dalam tinjauan individual spesifikasi API pembayaran, tiga peninjau secara mandiri menandai satu paragraf sebagai tidak jelas. Haruskah pencatat langsung mencatatnya sebagai tiga cacat terkonfirmasi?
Tidak. Dalam tinjauan individual, peninjau mencatat **anomali, rekomendasi, dan pertanyaan**. Konfirmasi apakah anomali merupakan cacat nyata berlangsung saat **komunikasi dan analisis**. Di sana, duplikat digabung dan tim menetapkan satu status, pemilik, serta tindakan yang jelas.
:::

## Peran utama dan tanggung jawab dalam tinjauan (FL-3.2.3)

Kepemilikan peran yang jelas mencegah upaya ganda dan kebisuan yang canggung dalam rapat. Silabus CTFL v4.0 menyoroti enam peran inti:

| Peran | Tanggung jawab utama | Perbedaan atau batasan penting |
|---|---|---|
| **Manajer** | Memutuskan apa yang ditinjau, mengalokasikan waktu dan anggaran, memantau kemajuan, dan memastikan tinjauan selaras dengan prioritas proyek | Bertanggung jawab atas komitmen sumber daya, bukan fasilitasi rapat |
| **Penulis** | Membuat produk kerja yang ditinjau dan memperbaiki cacat yang diterima setelah analisis | Tidak boleh menjadi pemimpin tinjauan atau pencatat dalam inspeksi formal |
| **Moderator (fasilitator)** | Menjalankan rapat secara efektif, menjaga fokus diskusi, mengelola waktu, dan menyediakan ruang aman agar semua orang dapat berbicara bebas | Mengendalikan dinamika rapat tanpa mendominasi kritik teknis |
| **Pencatat** | Menghimpun anomali dari peninjau serta mendokumentasikan keputusan, tindakan, dan anomali baru selama rapat | Mencatat fakta objektif, bukan memperdebatkan perbaikan |
| **Peninjau** | Memeriksa produk kerja secara mandiri dan berpartisipasi dalam analisis; dapat berupa rekan, pakar materi, penguji, atau pemangku kepentingan lain | Membawa perspektif domain, teknis, atau pengguna |
| **Pemimpin tinjauan** | Memiliki tanggung jawab operasional keseluruhan, termasuk memilih peserta dan menjadwalkan waktu serta tempat | Mengoordinasikan logistik dan pelaksanaan menyeluruh |

Peran yang lebih rinci tersedia dalam **ISO/IEC 20246**, dan dalam tim kecil satu orang dapat menjalankan beberapa peran pada tinjauan informal. Inspeksi formal sengaja memisahkan tanggung jawab agar penulis tidak pernah menjadi pemimpin tinjauan atau pencatat, sehingga objektivitas dan akurasi metrik terlindungi.

## Membandingkan empat jenis tinjauan (FL-3.2.4)

Tinjauan berada pada rentang dari pemeriksaan meja santai hingga inspeksi terdokumentasi ketat. Pilihan jenis bergantung pada tujuan, model SDLC, kematangan proses, kompleksitas dan kekritisan artefak, kewajiban regulasi, kebutuhan jejak audit, sumber daya, risiko domain, dan budaya organisasi. Tim sering meninjau artefak yang sama dua kali: secara informal saat draf awal, lalu formal sebelum persetujuan baseline.

| Jenis tinjauan | Formalitas | Pemimpin umum | Tujuan utama | Persiapan dan hasil individual |
|---|---|---|---|---|
| **Tinjauan informal** | Paling rendah | Tidak wajib (pemeriksaan rekan/mitra) | Menemukan anomali dengan cepat dan murah | Tidak ada proses tertentu; hasil terdokumentasi tidak wajib |
| **Walkthrough** | Rendah hingga sedang | **Penulis** | Menilai kualitas, membangun keyakinan, mengedukasi peninjau, mencapai kesepakatan, menghasilkan gagasan, meningkatkan kemampuan penulis, menemukan anomali | Persiapan individual opsional; catatan atau tindakan sering dicatat |
| **Tinjauan teknis** | Sedang hingga tinggi | **Moderator** bersama rekan berkualifikasi teknis | Mencapai kesepakatan dan membuat keputusan tentang masalah teknis, serta menemukan anomali, menilai kualitas, menghasilkan gagasan, dan membangun keyakinan | Persiapan individual lazim; keputusan dan log cacat didokumentasikan |
| **Inspeksi** | Paling tinggi | **Pemimpin tinjauan** terlatih / moderator (**bukan penulis**) | Menemukan **jumlah anomali sebanyak mungkin**, menilai kualitas, membangun keyakinan, dan mengumpulkan metrik untuk memperbaiki SDLC serta proses tinjauan | Menjalankan kelima aktivitas umum secara lengkap; kriteria masuk/keluar formal, log, dan metrik wajib |

Hal yang sering diuji pada CTFL v4.0:

- **Walkthrough dipimpin penulis** dan secara khusus menekankan edukasi peserta serta penjelasan cara kerja artefak.
- **Tinjauan teknis** melibatkan rekan berkualifikasi teknis untuk mencari **kesepakatan dan keputusan teknis** dengan bantuan moderator.
- **Inspeksi** paling formal, mengumpulkan **metrik perbaikan proses**, menjalankan semua aktivitas proses umum, dan melarang penulis menjadi pemimpin tinjauan atau pencatat.
- **Tinjauan informal** tidak mewajibkan hasil terdokumentasi atau langkah proses kaku, sehingga cocok untuk umpan balik cepat seperti pemeriksaan pair programming atau kritik draf ad hoc.

:::warning Jangan gunakan tinjauan untuk menilai kinerja staf individu
Jika manajer memakai jumlah cacat tinjauan untuk menilai kinerja individu, penulis menjadi defensif, peninjau menahan kritik demi melindungi rekan, dan cacat kritis tetap tersembunyi. Tujuan tinjauan harus berfokus ketat pada **perbaikan produk kerja dan proses**, bukan penilaian pegawai.
:::

## Faktor keberhasilan yang membuat tinjauan efektif (FL-3.2.5)

Mengikuti daftar aktivitas saja tidak menjamin tinjauan bermanfaat. Tim yang berhasil secara konsisten memperkuat sembilan faktor pendukung:

1. **Tujuan jelas dan kriteria keluar terukur**: Tentukan sejak awal hasil yang harus dicapai tinjauan, misalnya tidak ada cacat kritis terbuka, dan jangan memasukkan evaluasi pegawai sebagai tujuan.
2. **Pemilihan jenis tinjauan yang sesuai**: Cocokkan formalitas dengan tujuan, jenis produk kerja, tingkat risiko, peserta, dan konteks organisasi; jangan mengadakan inspeksi berat untuk perubahan sepele.
3. **Bagian tinjauan berukuran kecil**: Pecah spesifikasi atau perubahan kode besar menjadi bagian kecil agar fokus peninjau terjaga saat persiapan dan rapat.
4. **Umpan balik yang dapat ditindaklanjuti bagi penulis dan pemangku kepentingan**: Tutup siklus dengan cepat agar tim belajar dari temuan dan memperbaiki artefak berikutnya.
5. **Waktu persiapan yang memadai**: Lindungi waktu kalender untuk tinjauan individual; rapat tanpa persiapan berubah menjadi sesi membaca bersama yang lambat.
6. **Dukungan aktif manajemen**: Pemimpin harus menganggarkan jam kerja nyata untuk tinjauan dan menghormati penundaan rilis jika kriteria keluar belum terpenuhi.
7. **Budaya organisasi yang mendukung**: Jadikan tinjauan kebiasaan belajar dan perbaikan yang normal agar pertanyaan dapat diajukan dengan aman dan konstruktif.
8. **Pelatihan peran bagi peserta**: Latih moderator untuk memfasilitasi, pencatat untuk membuat catatan jelas, dan peninjau untuk menggunakan teknik membaca terstruktur.
9. **Fasilitasi rapat yang terampil**: Jaga diskusi tetap konstruktif, dibatasi waktu, dan berorientasi solusi tanpa terseret debat desain yang tidak fokus.

:::exam-lens Jebakan bernilai tinggi dalam CTFL v4.0 Bab 3.2
- Cocokkan **dipimpin penulis** dengan **walkthrough**, **kesepakatan masalah teknis dengan rekan berkualifikasi** dengan **tinjauan teknis**, dan **deteksi anomali maksimum plus metrik serta pemisahan peran ketat** dengan **inspeksi**.
- Perhatikan siapa yang bertanggung jawab atas apa: **manajer** menentukan apa yang ditinjau dan menyediakan sumber daya; **pemimpin tinjauan** menentukan peserta serta jadwal/logistik; **moderator** memfasilitasi lingkungan rapat; **pencatat** merekam anomali dan keputusan.
- Waspadai opsi jebakan yang menyatakan tinjauan mengukur kinerja pengembang, persiapan individual wajib untuk walkthrough, atau semua anomali harus segera diperbaiki tanpa analisis. Ketiganya salah.
- Ingat urutan tepat lima aktivitas: **perencanaan**, **inisiasi tinjauan**, **tinjauan individual**, **komunikasi dan analisis**, **perbaikan dan pelaporan**.
:::
