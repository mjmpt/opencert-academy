---
id: ctfl-l-5.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.4, ctfl-5.5]
lang: id
title: "Manajemen konfigurasi untuk testware dan alur kerja manajemen cacat"
summary: "Gunakan baseline manajemen konfigurasi, kontrol versi, dan keterlacakan agar testware konsisten, serta tulis laporan cacat lengkap dan dapat direproduksi yang dikelola melalui alur triase jelas."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "NIST CSRC Glossary: Configuration Management"
    checked: '2026-12-30'
    expect: ["configuration management", "control"]
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "NIST CSRC Glossary: Traceability"
    checked: '2026-12-30'
    expect: ["traceability", "requirements"]
  - url: https://git-scm.com/book/en/v2/Getting-Started-About-Version-Control
    title: "Pro Git: About Version Control"
    checked: '2026-12-30'
    expect: ["version control", "revision"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Kegagalan misterius di portal hasil laboratorium rumah sakit
Penguji integrasi menjalankan paket regresi pada build `v4.2.1-rc3` dan melihat laporan laboratorium PDF kehilangan kolom rentang rujukan. Ia membuat tiket singkat "PDF rusak, prioritas tinggi" tanpa ID build, versi browser, ID pesanan sampel, atau langkah reproduksi. Pengembang yang ditugaskan mengambil cabang `main` terbaru (`v4.2.2-dev`), melihat PDF pasien lain, menemukan kolom itu ada, lalu memberi status "Tidak Dapat Direproduksi". Dua hari kemudian, rumah sakit menolak kandidat rilis setelah dokter melaporkan kolom hilang pada data yang menyerupai produksi. **Manajemen konfigurasi** dan **manajemen cacat** sama-sama gagal dalam insiden ini.
:::

## Dukungan manajemen konfigurasi untuk pengujian

**Manajemen konfigurasi (CM)** menyediakan disiplin untuk mengidentifikasi, mengendalikan, dan melacak produk kerja selama pengembangan dan pengujian (FL-5.4.1, K2). Dalam pengujian, produk kerja terkendali disebut **item konfigurasi**. Contohnya rencana dan strategi pengujian, kondisi uji, kasus uji, skrip, kumpulan data, hasil, log, laporan, serta komponen perangkat lunak yang diuji (sering disebut **item uji**).

Aset kompleks seperti seluruh lingkungan staging juga dilacak sebagai item konfigurasi gabungan. CM mencatat tiap komponennya (versi mesin basis data, digest citra kontainer, tingkat patch OS, pengaturan feature flag, versi layanan tiruan), versi tepat, dan hubungannya.

Saat item konfigurasi ditinjau dan disetujui resmi untuk pengujian, item itu menjadi **baseline**. Sejak saat tersebut, setiap perubahan harus melalui proses perubahan terkendali, bukan suntingan ad hoc tanpa catatan. Karena CM mencatat tiap perpindahan dari satu baseline ke baseline berikutnya, tim dapat **kembali ke baseline sebelumnya** untuk mereproduksi hasil lama, memeriksa regresi, atau memenuhi audit regulasi eksternal.

CM mendukung pengujian dengan tiga jaminan:

- **Identifikasi unik dan kontrol versi:** setiap item konfigurasi (termasuk setiap item uji di dalam perangkat lunak yang diuji) memiliki ID dan nomor versi unik. Semua perubahan dilacak lewat kontrol versi.
- **Pelacakan perubahan dan pemetaan hubungan:** CM mencatat versi yang berubah, alasan, pelaku, dan hubungan artefak. Misalnya kebutuhan `REQ-214` dipetakan ke kasus uji `TC-089`, yang dijalankan pada layanan `pdf-renderer:4.2.1-rc3` menggunakan fixture `lab-panel-v2.json`. Ini menjaga **keterlacakan** sepanjang proses pengujian.
- **Rujukan tak ambigu dalam testware:** kasus uji, log, dan laporan cacat merujuk versi serta ID tepat, bukan label kabur seperti "staging terbaru" atau "spreadsheet yang dikirim John minggu lalu".

Dalam pipeline DevOps modern, CM otomatis terintegrasi dengan continuous integration, continuous delivery, dan continuous deployment. Commit Git memberi tag pada kode aplikasi dan skrip uji otomatis, registri kontainer mengunci digest citra yang tak berubah, dan templat infrastructure-as-code membuat ulang lingkungan uji sementara yang identik sesuai kebutuhan.

:::predict Penguji memperbarui skrip regresi otomatis agar sesuai dengan tombol checkout yang didesain ulang di cabang fitur, tetapi menjalankan skrip baru pada cabang rilis lama yang masih memakai tata letak sebelumnya. Semua pengujian gagal. Jaminan CM mana yang tidak berjalan?
**Penyelarasan versi dan rujukan tak ambigu antaritem konfigurasi.** Skrip uji dan item uji (cabang rilis aplikasi) perlu dikontrol versinya bersama atau dikunci ke baseline yang cocok agar revisi testware yang tepat berjalan pada build perangkat lunak yang cocok.
:::

## Alur kerja manajemen cacat dari penemuan sampai penutupan

Karena penemuan cacat adalah tujuan utama pengujian, tim memerlukan **proses manajemen cacat** bersama yang diikuti semua pemangku kepentingan (FL-5.5.1, K3). Catatan istilah CTFL: saat penguji pertama kali mencatat pengamatan tak terduga, istilah tepatnya **anomali** (ISO/IEC/IEEE 29119-3 menyebut laporan cacat sebagai *laporan insiden*). Dalam triase dan penyelidikan, anomali dapat terbukti sebagai cacat kode atau ternyata positif palsu akibat data uji buruk, gangguan lingkungan, kesalahpahaman pengguna, atau permintaan perubahan yang belum disetujui.

Anomali dapat dilaporkan pada fase SDLC mana pun. Temuan **pengujian statis** seperti peringatan analisis statis atau cacat tinjauan sebaiknya ditangani dengan alur sebanding agar tidak terlewat.

Sekurangnya, proses manajemen cacat menetapkan:

1. **Aturan klasifikasi** (keparahan, prioritas, komponen terdampak, kategori akar penyebab).
2. **Alur siklus hidup** yang membawa tiap laporan dari penemuan sampai penutupan:
   - **Catat (Baru/Terbuka):** rekam anomali dengan detail dan bukti yang cukup untuk direproduksi.
   - **Analisis dan klasifikasikan:** reproduksi perilaku, singkirkan duplikat atau positif palsu, tetapkan keparahan dan prioritas, lalu tautkan kebutuhan atau risiko terkait.
   - **Tentukan respons:** pilih perbaiki sekarang, tunda ke rilis berikutnya, tandai duplikat, tolak (bukan cacat/berfungsi sesuai rancangan), atau ubah menjadi permintaan perubahan.
   - **Perbaikan dan uji konfirmasi:** pengembang memperbaiki cacat; penguji menjalankan pengujian konfirmasi (uji ulang) pada build perbaikan serta uji regresi di area terdampak.
   - **Tutup (atau buka kembali):** tutup jika uji konfirmasi lulus; buka kembali dengan bukti baru jika kegagalan berlanjut.

Laporan cacat yang baik memiliki **tiga tujuan berbeda**: memberi bukti presisi agar engineer mendiagnosis dan memperbaiki masalah dengan cepat; menyediakan data objektif untuk melacak mutu produk kerja (jumlah terbuka, tren keparahan, kepadatan cacat); dan mengungkap pola untuk **peningkatan proses**, misalnya kesalahan konfigurasi berulang yang menunjukkan kurangnya otomatisasi CM atau kebutuhan yang ambigu.

## Anatomi laporan cacat lengkap

Perbandingan tiket kabur dengan laporan cacat pengujian dinamis CTFL v4.0 yang lengkap menunjukkan bagaimana kelengkapan memangkas waktu triase:

| Kolom laporan cacat | Tujuan | Contoh portal laboratorium |
|---|---|---|
| **Pengenal unik** | Melacak laporan secara tak ambigu lintas alat, commit, dan catatan rilis | `DEF-4812` |
| **Judul (ringkasan)** | Deskripsi satu baris yang menggabungkan komponen, kondisi, dan kegagalan | `PDF lab report omits reference-range column for chemistry panels with >12 analytes` |
| **Tanggal, organisasi penerbit, penulis dan peran** | Menetapkan akuntabilitas dan jejak audit | `2026-12-28`, Clinical IT QA, Maya Chen (Integration Tester) |
| **Objek uji dan lingkungan** | Versi/build tepat serta OS, browser, basis data, flag konfigurasi, dan perangkat keras | `pdf-renderer:4.2.1-rc3`, `portal-api:4.2.1-rc3`, Chrome 131 pada Windows 11, cluster staging `eu-west-2` |
| **Konteks cacat** | Kasus, aktivitas, fase SDLC, teknik, daftar periksa, atau data sintetis terkait | Uji integrasi sistem, `TC-PDF-014` (BVA >12 baris), fixture sintetis `chem-panel-15.json` |
| **Deskripsi dan bukti reproduksi** | Langkah reproduksi bernomor beserta log, dump DB, cuplikan layar, atau rekaman | 1. Masuk sebagai `clinician_qa` 2. Buka pesanan `ORD-9021` 3. Klik Export PDF. Lampiran: `def4812-missing-col.png`, `renderer-err.log` |
| **Hasil yang diharapkan dan aktual** | Menjelaskan alasan pengamatan dianggap gagal | **Diharapkan:** Kolom rentang rujukan tampil di halaman 1 dan berlanjut rapi ke halaman 2. **Aktual:** Judul kolom dan semua nilai rentang hilang saat jumlah baris melebihi 12. |
| **Keparahan (dampak)** | Besar dampak negatif pada pemangku kepentingan, operasi, atau kebutuhan | `High` (klinisi dapat salah membaca hasil lab di luar rentang tanpa pemeriksaan manual) |
| **Prioritas (urgensi perbaikan)** | Urgensi bisnis dan jadwal untuk menyelesaikan cacat | `Urgent / P1` (menghambat kandidat peluncuran rumah sakit) |
| **Status** | Kondisi terkini dalam alur kerja | `Open` (selanjutnya `Waiting to be fixed`, `Awaiting confirmation testing`, `Re-opened`, `Closed`, `Deferred`, `Duplicate`, atau `Rejected`) |
| **Rujukan** | Tautan ke kasus uji, kebutuhan, risiko, atau cacat terkait | `REQ-LAB-044`, `TC-PDF-014`, `RISK-09` |

:::warning Jangan samakan keparahan dengan prioritas
**Keparahan** mengukur *dampak* teknis atau bagi pemangku kepentingan; **prioritas** mengukur *seberapa cepat* tim harus memperbaiki cacat. Salah eja di footer admin internal kecil bisa berkeparahan dan berprioritas rendah, sementara salah eja nama perusahaan di layar pembuka peluncuran regulasi bisa berdampak teknis rendah tetapi prioritas bisnis tinggi. Sebaliknya, crash yang hanya muncul dalam skrip migrasi satu pelanggan yang sudah usang dapat berkeparahan tinggi tetapi prioritas rendah.
:::

## Skenario interaktif: kelengkapan dan triase laporan cacat

Telusuri insiden portal hasil laboratorium dan tentukan cara meneruskan laporan tanpa membuang waktu atau menyamarkan cacat yang menghambat rilis.

```oca-lab
{
  "id": "ctfl-l-5-4-defect-triage",
  "type": "branch",
  "title": "Kelengkapan laporan cacat dan alur triase",
  "prompt": "Penguji mengirim tiket dua kata ('PDF broken, high priority') dan pengembang di cabang lebih baru menjawab 'Cannot Reproduce'. Pandu proses triase dengan benar.",
  "trademark": "ISTQB adalah merek dagang terdaftar dari International Software Testing Qualifications Board. OpenCert Academy independen dan tidak berafiliasi dengan atau didukung oleh ISTQB.",
  "start": "intake",
  "nodes": {
    "intake": {
      "prompt": "Sebagai pemimpin triase yang melihat tiket tidak lengkap, apa tindakan langsung terbaik?",
      "choices": [
        {
          "label": "Segera tutup tiket dengan status Rejected agar tidak menaikkan metrik bug terbuka",
          "verdict": "avoid",
          "outcome": "Cacat klinis yang mungkin parah diabaikan tanpa penyelidikan",
          "explain": "Menutup anomali yang belum diselidiki hanya untuk membuat metrik tampak baik menyembunyikan risiko nyata. Kolom yang hilang berarti bukti tambahan diperlukan, bukan penolakan dini."
        },
        {
          "label": "Minta kolom CM dan reproduksi yang hilang: ID build/lingkungan tepat, fixture data uji, langkah bernomor, hasil diharapkan dibanding aktual, serta log/cuplik layar",
          "next": "retest",
          "verdict": "best",
          "outcome": "Bukti yang dapat direproduksi dikumpulkan terhadap baseline tepat",
          "explain": "Triase yang baik mempertahankan anomali agar terlihat sambil mengumpulkan rujukan versi tak ambigu (`pdf-renderer:4.2.1-rc3`), data uji (`chem-panel-15.json`), perilaku diharapkan dibanding aktual, dan log agar pengembang mereproduksi kegagalan yang sama."
        },
        {
          "label": "Tugaskan tiket sekaligus kepada semua pengembang backend dan tingkatkan prioritas menjadi P0 tanpa reproduksi",
          "verdict": "avoid",
          "outcome": "Banyak tim direpotkan tanpa detail yang dapat ditindaklanjuti",
          "explain": "Menaikkan prioritas tanpa ID build, langkah, atau log membuang waktu rekayasa lintas tim yang bahkan tidak dapat memastikan apakah baseline gagal mereka sama."
        }
      ]
    },
    "retest": {
      "prompt": "Pengembang mengambil baseline `pdf-renderer:4.2.1-rc3`, mereproduksi bug menggunakan `chem-panel-15.json`, lalu menggabungkan perbaikan ke `4.2.1-rc4`. Apa yang memindahkan laporan cacat ke Closed?",
      "choices": [
        {
          "label": "Langsung ubah laporan menjadi Closed saat pengembang menggabungkan pull request",
          "verdict": "avoid",
          "outcome": "Verifikasi konfirmasi dan regresi dilewati",
          "explain": "Penggabungan kode tidak membuktikan cacat telah diperbaiki pada item uji hasil build. Laporan harus berstatus 'Awaiting confirmation testing' sampai pengujian memverifikasi perbaikan di lingkungan target."
        },
        {
          "label": "Atur status menjadi 'Awaiting confirmation testing', jalankan ulang `TC-PDF-014` beserta uji regresi PDF terkait pada `4.2.1-rc4`, dan tutup hanya jika hasil yang diharapkan lulus",
          "verdict": "best",
          "outcome": "Penutupan terverifikasi dengan keterlacakan terjaga",
          "explain": "Uji konfirmasi pada baseline perbaikan yang tepat membuktikan kegagalan awal telah hilang, uji regresi menjaga tata letak terkait, dan pencatatan ID build yang lulus mempertahankan keterlacakan CM sebelum penutupan."
        }
      ]
    }
  }
}
```

:::exam-lens Hal yang diharapkan CTFL v4.0 pada Bagian 5.4 dan 5.5
Pada **manajemen konfigurasi (5.4)**, perhatikan kata kunci **item konfigurasi**, **baseline** (item disetujui yang hanya dapat diubah lewat kendali perubahan), **kembali untuk reproduksi**, dan **keterlacakan**. Pada **manajemen cacat (5.5, K3)**, siapkan diri untuk skenario yang meminta menemukan kolom penting yang hilang dalam draf laporan cacat (build/lingkungan, hasil diharapkan dibanding aktual, langkah reproduksi, keparahan dibanding prioritas, log/cuplik layar, atau rujukan) atau memilih status siklus hidup berikutnya yang tepat. Jangan menutup laporan sebelum uji konfirmasi lulus, dan triase anomali secara konsisten pada pengujian dinamis maupun statis.
:::
