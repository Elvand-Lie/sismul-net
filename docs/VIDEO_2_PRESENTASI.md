# Video 2: Presentasi Akhir SismulNet

**Target durasi:** sekitar 11 menit (slide sekitar 6 menit, demo sekitar 4,5 menit), dengan kecepatan bicara wajar (sekitar 140 kata per menit).
**Slide:** `SismulNet-Presentasi.pptx` (13 slide). Naskah di bawah sama dengan catatan pembicara (speaker notes) di setiap slide.
**Pembagian:** Danur membawakan slide 1 sampai 6 dan slide 13, Elvand membawakan slide 7 sampai 12 dan demo. Silakan ditukar.

## Cara merekam

- **Bagian slide:** di PowerPoint pilih **Slide Show > Record** (atau **Record > From Beginning**). Mode ini merekam suara per slide dan menampilkan catatan pembicara sebagai teleprompter, jadi naskah bisa dibaca tanpa terlihat di video. Hasilnya diekspor lewat **File > Export > Create a Video** (1080p).
- **Bagian demo:** rekam layar PC dengan OBS (sumber **Display Capture**, bukan Xbox Game Bar yang hanya merekam satu jendela), dan layar ponsel dengan perekam layar bawaan Android. Gabungkan di penyunting video, sisipkan setelah slide **Demo**.
- **Sebelum merekam demo:** buka https://sismul-net.vercel.app/healthz, pastikan hasilnya `"state":"operational"`. Pastikan aplikasi Android dan Windows sudah masuk akun. Jalankan SismulNet-PC.exe sebelum merekam (izin administrator dan peringatan SmartScreen tidak bisa direkam dengan baik). Matikan semua VPN. Tutup tab dan notifikasi pribadi. Jangan tampilkan kata sandi di layar.
- **Saat membuka situs pengecek IP:** tunggu sampai aplikasi menunjukkan "Jabat tangan … lalu", agar yang terekam IP Tokyo, bukan IP asli.
- **Setelah demo:** putuskan VPN di ponsel dan PC.

## 00:00 - 00:28 | Slide 1: Judul

**Pembicara:** Danur

**Ucapkan:**
> Halo semuanya. Kami dari Kelompok 14 kelas IT-02, I Made Danur Ari Artha dan Elvand Lie Nababan, dengan dosen pengampu Bapak Dr. Eng. Ir. Wikky Fawwaz Al Maki. Pada video ini kami mempresentasikan hasil akhir Tugas Besar Sistem Multimedia kami, yaitu SismulNet: aplikasi web untuk mengelola VPN WireGuard di beberapa wilayah sekaligus. Aplikasinya bisa dibuka kapan saja di sismul-net.vercel.app.

## 00:28 - 00:58 | Slide 2: Membuat VPN sendiri itu repot

**Pembicara:** Danur

**Ucapkan:**
> Kenapa kami membuat ini? Kalau kita membuat VPN sendiri dengan WireGuard, semuanya manual. Untuk setiap perangkat kita harus membuat pasangan kunci, menulis file konfigurasi, lalu masuk ke server lewat SSH untuk mendaftarkan perangkat itu. Kalau servernya ada di beberapa wilayah, langkah ini diulang di setiap server. Setelah itu pun kita tidak punya gambaran: perangkat mana yang masih tersambung, dan mana yang aksesnya sudah dicabut.

## 00:58 - 01:20 | Slide 3: SismulNet: kelola VPN dari satu dasbor

**Pembicara:** Danur

**Ucapkan:**
> SismulNet menggantikan semua langkah itu dengan satu dasbor. Pengguna cukup menambah perangkat, memilih wilayah, lalu memindai kode QR, dan status setiap perangkat langsung terlihat. Selain lewat web, SismulNet juga punya aplikasi Android dan aplikasi Windows yang menyambungkan VPN dengan satu ketukan atau satu klik.

## 01:20 - 01:53 | Slide 4: Pengelola terpisah dari jalur trafik

**Pembicara:** Danur

**Ucapkan:**
> Ini arsitekturnya. Pengguna membuka sismul-net.vercel.app. Vercel hanya meneruskan permintaan ke server pengelola kami, sebuah VM Azure di Tokyo yang menjalankan aplikasi Go dengan HTMX dan database PostgreSQL. Server pengelola mengatur tiga node, yaitu Tokyo, Auckland, dan Seoul, lewat SSH terbatas di dalam tunnel WireGuard khusus manajemen. Yang penting, trafik VPN pengguna langsung menuju node dan tidak melewati server pengelola. Jadi jika aplikasi pengelola berhenti, koneksi VPN yang sudah ada tetap berjalan.

## 01:53 - 02:21 | Slide 5: Tiga wilayah publik, aktif 24 jam

**Pembicara:** Danur

**Ucapkan:**
> Saat ini ada tiga wilayah publik: Tokyo, Auckland, dan Seoul. Wilayah ini berbeda dari rencana di proposal karena kami menyesuaikan dengan kuota cloud gratis untuk mahasiswa. Peta di dasbor menunjukkan lokasi dan kondisi setiap node, dan kartu wilayah menampilkan jumlah peer serta waktu sinkron terakhir. Setiap node diperiksa ulang setiap 30 detik, dan langsung diperiksa setiap kali ada perubahan.

## 02:21 - 03:01 | Slide 6: Tiga langkah untuk pengguna

**Pembicara:** Danur

**Ucapkan:**
> Dari sisi pengguna, alurnya hanya tiga langkah. Pertama, tambah perangkat: isi nama, pilih jenis perangkat, wilayah, dan apakah seluruh trafik internet lewat VPN atau hanya jaringan privat. Kedua, pindai kode QR dengan aplikasi WireGuard, atau unduh file konfigurasinya. Kunci privat hanya ditampilkan sekali dan tidak disimpan di server; jika file hilang, pengguna cukup membuat konfigurasi baru. Ketiga, status perangkat berubah sendiri menjadi Terdaftar tanpa memuat ulang halaman, dan di dasbor terlihat handshake terakhir serta jumlah data. Selanjutnya, Elvand akan menjelaskan bagaimana status ini dijaga tetap akurat.

## 03:01 - 03:38 | Slide 7: Status yang bisa dipercaya

**Pembicara:** Elvand

**Ucapkan:**
> Terima kasih, Danur. Lalu bagaimana status di dasbor bisa dipercaya? Kami memakai pola rekonsiliasi. Setiap permintaan disimpan dulu di PostgreSQL dengan status Menunggu. Untuk setiap node ada satu worker yang membandingkan isi database dengan peer yang benar-benar ada di node, lalu memasang atau mencabut peer satu per satu. Status baru berubah menjadi Terdaftar atau Dicabut setelah node mengonfirmasi perubahannya. Karena itu, node yang reboot atau sempat terputus pulih sendiri. Kami mengujinya dengan me-reboot node Seoul, dan 19 pemeriksaan verifikasi lulus.

## 03:38 - 04:01 | Slide 8: Unsur multimedia

**Pembicara:** Elvand

**Ucapkan:**
> Sebagai proyek Sistem Multimedia, tampilan juga kami perhatikan. Ada peta wilayah berbentuk SVG dengan warna status, kode QR, status yang diperbarui langsung dengan HTMX, grafik transfer per perangkat, ikon jenis perangkat dan animasi status yang mengikuti pengaturan reduced motion, serta tampilan responsif untuk desktop dan ponsel.

## 04:01 - 04:30 | Slide 9: Satu ketukan di ponsel, satu klik di PC

**Pembicara:** Elvand

**Ucapkan:**
> Untuk pengguna yang tidak mau repot dengan file konfigurasi, kami membuat aplikasi Android dan aplikasi Windows. Pengguna masuk dengan akun yang sama, memilih wilayah, lalu menekan satu tombol. Aplikasi membuat perangkat dan perangkat cadangannya sendiri lewat API. Jika server wilayah tidak merespons, aplikasi mengirim paket uji terlebih dahulu, dan baru pindah ke wilayah cadangan bila server tetap diam selama 30 detik.

## 04:30 - 04:54 | Slide 10: Terbukti lewat Tokyo

**Pembicara:** Elvand

**Ucapkan:**
> Semua ini sudah kami uji secara nyata. Saat terhubung ke Tokyo, situs web melihat alamat IP 130.33.99.47 dan lokasi kami terdeteksi di Jepang, baik dari ponsel Android maupun dari PC Windows. Node Seoul sudah diuji reboot, permintaan dari situs lain ditolak, dan tes otomatis dengan PostgreSQL nyata semuanya lulus.

## 04:54 - 05:24 | Slide 11: Admin dan keamanan

**Pembicara:** Elvand

**Ucapkan:**
> Untuk admin, ada halaman Node dan peer yang menampilkan kondisi setiap wilayah, halaman Pengguna untuk membuat dan menonaktifkan akun, serta Log audit. Dari sisi keamanan, server pengelola hanya bisa menjalankan program kecil wg-peerctl di node, yang menolak perubahan berbahaya. Kunci privat perangkat tidak pernah disimpan di server, setiap tindakan tercatat, dan akun dilindungi batas percobaan masuk, sesi 12 jam, serta token CSRF.

## 05:24 - 09:59 | Slide 12: Demo

**Pembicara:** Elvand

**Ucapkan:**
> Sekarang kita lihat demonya secara langsung.

Lalu potong ke rekaman demo:

### 05:29 - 05:59 | Demo: Masuk dan dasbor

**Lakukan:**
- Buka https://sismul-net.vercel.app/ dan masuk dengan akun **admin** (menu Node dan peer serta Log audit hanya ada untuk admin). Ketik kata sandi di luar rekaman, atau potong bagian itu saat menyunting.
- Tunjukkan tabel perangkat, lalu gulir ke peta wilayah dan kartu wilayah.

**Ucapkan:**
> Ini SismulNet yang berjalan di sismul-net.vercel.app. Setelah masuk, dasbor menampilkan semua perangkat beserta status dan aktivitasnya, dan di bawahnya ada peta tiga wilayah.

### 05:59 - 06:49 | Demo: Tambah perangkat dan pindai QR

**Lakukan:**
- Klik **Tambah perangkat**. Nama "Ponsel demo", jenis **Ponsel**, wilayah **Tokyo**, trafik **Seluruh trafik internet**, lalu **Buat perangkat**.
- Langsung tunjuk kartu status di bagian bawah halaman: dalam beberapa detik berubah dari **Menunggu** ke **Terdaftar** tanpa memuat ulang.
- Di ponsel: aplikasi WireGuard, tekan **+**, pindai kode QR di layar, beri nama, lalu aktifkan tunnel. Rekam layar ponsel atau arahkan kamera ke ponsel.

**Ucapkan:**
> Kami tambah perangkat baru bernama Ponsel demo di wilayah Tokyo, dengan seluruh trafik internet lewat VPN. Konfigurasi dan kode QR langsung muncul, dan di bawahnya status berubah dari Menunggu menjadi Terdaftar tanpa memuat ulang halaman. Kode QR ini kami pindai dengan aplikasi WireGuard di ponsel, lalu tunnel diaktifkan.

### 06:49 - 07:29 | Demo: Aktivitas di dasbor

**Lakukan:**
- Klik **Dasbor**. Tabel diperbarui sendiri setiap 5 detik; dalam sekitar 30 detik baris Ponsel demo menjadi **Baru aktif** dengan handshake terakhir dan transfer. Jika belum, potong bagian menunggu saat menyunting.
- Di ponsel, tunggu sampai tunnel menunjukkan handshake, lalu buka whatismycountry.com: tampil Jepang dan IP 130.33.99.47.

**Ucapkan:**
> Di dasbor, tanpa memuat ulang halaman, aktivitas Ponsel demo menjadi Baru aktif, lengkap dengan handshake terakhir dan jumlah data. Di ponsel, situs whatismycountry sekarang melihat kami berada di Jepang.

### 07:29 - 08:44 | Demo: Aplikasi Android dan Windows

**Lakukan:**
- Matikan tunnel WireGuard di ponsel. Buka aplikasi SismulNet, pilih Tokyo, ketuk tombol besar sampai **Terhubung ke Tokyo** dan muncul "Jabat tangan … lalu".
- Di PC (aplikasi sudah dibuka sebelum merekam): pilih Tokyo, klik tombol besar, tunggu "Jabat tangan … lalu", lalu buka whatismycountry.com (Jepang). Klik tombol lagi untuk memutus.

**Ucapkan:**
> Cara yang lebih mudah adalah aplikasi SismulNet. Di ponsel cukup satu ketukan, dan di PC cukup satu klik. Aplikasi Windows ini memakai WireGuard resmi, dan situs web melihat PC kami berada di Jepang.

### 08:44 - 09:19 | Demo: Halaman admin

**Lakukan:**
- Buka **Node dan peer**: kartu ringkasan, topologi, kartu wilayah, lalu gulir ke grafik **Transfer per perangkat**. Lalu buka **Log audit**: tindakan barusan sudah tercatat.

**Ucapkan:**
> Sebagai admin, halaman Node dan peer menampilkan kondisi ketiga wilayah, topologi, dan grafik transfer per perangkat, dan Log audit mencatat semua tindakan yang barusan kami lakukan.

### 09:19 - 09:59 | Demo: Cabut akses

**Lakukan:**
- Buka perangkat **Ponsel demo**, klik **Cabut akses** dan konfirmasi. Status menjadi **Sedang dicabut** lalu **Dicabut**.
- Putuskan dulu aplikasi SismulNet di ponsel. Jika tunnel WireGuard Ponsel demo diaktifkan lagi, internet lewat tunnel itu tidak jalan.

**Ucapkan:**
> Terakhir, kami cabut akses Ponsel demo. Statusnya berubah menjadi Sedang dicabut lalu Dicabut, dan node menghapus perangkat itu, sehingga tunnel tersebut tidak bisa dipakai lagi. Demikian demonya. Selanjutnya, kesimpulan akan disampaikan oleh Danur.

## 09:59 - 10:30 | Slide 13: Kesimpulan dan pengembangan

**Pembicara:** Danur

**Ucapkan:**
> Terima kasih, Elvand. Sebagai kesimpulan, pengelolaan VPN multi-wilayah bisa dibuat sesederhana menambah perangkat dan memindai kode QR. Pola rekonsiliasi membuat sistem pulih sendiri, dan pemisahan server pengelola dari jalur trafik membuat satu kegagalan tidak memutus semua koneksi. Ke depannya, SismulNet bisa dikembangkan dengan server pengelola cadangan di wilayah kedua, aplikasi iOS, serta domain sendiri dengan login akun kampus. Sekian presentasi dari Kelompok 14. Terima kasih.
