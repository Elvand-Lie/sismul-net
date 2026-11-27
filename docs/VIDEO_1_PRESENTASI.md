# Video 1: Presentasi SismulNet

**Target 7 menit 30 detik.** Pakai satu jendela Edge biasa dan satu akun admin. Ikuti urutan di bawah. Bacakan bagian **Ucapkan**.

## 00:00-00:45 Buka aplikasi

**Lakukan.** Buka [Tentang](http://127.0.0.1:8081/about). Mulai rekaman. Tunjuk judul **SismulNet** di kiri dan kartu **Pengembang** di kanan. Nama dosen ada di bagian **Dosen pengampu**.

**Ucapkan.**

> Halo, kami dari Kelompok 14, kelas IT-02. Anggotanya I Made Danur Ari Artha dan Elvand Lie Nababan. Ini SismulNet, proyek kami untuk mata kuliah Sistem Multimedia yang diampu Bapak Wikky Fawwaz Al Maki. Kalau banyak perangkat memakai WireGuard, pengaturan alamat dan pencabutan akses bisa susah dilacak lewat terminal. Kami buat satu aplikasi web untuk menambah perangkat, melihat aktivitasnya, dan mencabut akses saat sudah tidak dipakai.

## 00:45-01:25 Masuk

**Lakukan.** Klik **Masuk** di kanan atas. Kalau sudah ada label **Admin**, klik **Dasbor** dan langsung bacakan narasi segmen ini. Kalau ada tombol **Keluar** tanpa label **Admin**, klik **Keluar** untuk membuka formulir masuk. Isi **Email** dengan `admin@sismulnet.local`. **Jeda rekaman.** Tekan `Win+R`, masukkan baris ini dan tekan `Enter`.

```text
notepad "%LOCALAPPDATA%\SismulNet\control-plane\admin-credentials.txt"
```

Salin teks setelah `password: `. Tutup Notepad. Tempel di **Kata sandi**, klik tombol biru **Masuk**, dan tutup tawaran simpan kata sandi jika muncul. Lanjutkan setelah terlihat **Semua perangkat** dan label **Admin**.

**Ucapkan.**

> Saya masuk sebagai admin. Di dasbor ini kita bisa lihat nama perangkat, wilayah, status, dan aktivitas. Admin bisa melihat semua perangkat. Kalau masuk sebagai pengguna biasa, daftarnya hanya menampilkan perangkat milik akun itu.

## 01:25-02:20 Tambah perangkat

**Lakukan.** Klik **+ Tambah perangkat** di kanan judul. Isi form dari atas ke bawah:

1. **Nama perangkat:** `Laptop Presentasi`. Kalau mengulang pengambilan, gunakan `Laptop Presentasi 2` dan pakai nama itu sampai selesai.
2. **Jenis perangkat:** klik ikon **Laptop**.
3. **Wilayah:** klik **Prototipe WSL2 lokal**.
4. **Trafik:** pilih **Seluruh trafik internet**.

**Ucapkan.**

> Saya beri nama Laptop Presentasi dan pilih ikon laptop supaya mudah dikenali di daftar. Wilayah yang tersedia saat ini adalah Prototipe WSL2 lokal. Kalau pilih Seluruh trafik internet, trafik IPv4 dari klien bisa keluar lewat node ini. Ada juga pilihan Hanya jaringan privat.

**Lakukan.** Arahkan kursor ke **Buat perangkat** di bawah form. **Jeda sebelum klik.** Pada halaman konfigurasi, lihat QR di kiri dan tombol **Unduh .conf** serta **Salin** di kanan. Buka detail dengan **Lihat perangkat**, tautan paling kanan di bawah kotak konfigurasi. Lanjutkan rekaman pada halaman detail. Untuk video presentasi ini, langsung pindah ke detail agar tidak ada file atau kunci yang perlu dibersihkan.

**Ucapkan.**

> SismulNet baru saja membuat konfigurasi WireGuard. Halaman tadi berisi kode QR untuk ponsel, tombol Unduh .conf untuk menyimpan file, dan tombol Salin. Halaman itu hanya muncul sekali. Kami lewati di rekaman karena QR dan file berisi kunci privat.

## 02:20-03:00 Baca status perangkat

**Lakukan.** Di kartu **Laptop Presentasi**, tunjuk label di kanan atas, lalu **Handshake terakhir**, **Transfer**, dan **Riwayat status** di bawahnya. Beri waktu beberapa detik bila status masih **Menunggu**. Jangan cabut perangkat dulu.

**Ucapkan.**

> Menunggu berarti aplikasi masih menunggu konfirmasi dari node. Begitu labelnya Aktif, peer sudah dipasang di WireGuard. Kartu bisa berubah sendiri lewat HTMX. Di sebelahnya ada Belum pernah terdeteksi, karena kita belum menyambungkan klien ini. Kalau klien sudah terhubung, waktu handshake dan angka transfer bisa diperiksa dari sini.

**Lakukan.** Klik **Dasbor**. Klik tombol **Restore** di antara tombol minimalkan dan tutup di pojok kanan atas Edge. Tarik sisi kanan jendela ke kiri sampai menu berubah menjadi tombol tiga garis. Tunjuk tabel yang lebih sempit, lalu maksimalkan Edge lagi.

**Ucapkan.**

> Kalau layar dipersempit, menu masuk ke tombol tiga garis. Nama dan status perangkat masih terlihat. Rincian lainnya bisa dibuka dari nama perangkat.

## 03:00-04:50 Tunjukkan halaman admin

**Lakukan.** Klik **Node dan peer** di menu atas. Tunjuk kotak **Server pengelola**, garis putus-putus, lalu `local-1` pada **Topologi**. Gulir ke kartu **Prototipe WSL2 lokal** dan label **Akses internet**.

**Ucapkan.**

> Kotak atas adalah aplikasi Go yang sedang kita buka. PostgreSQL menyimpan perangkat mana yang boleh terhubung. Aplikasi membandingkan catatan itu dengan keadaan di WireGuard dan menerapkan perubahan lewat SSH terbatas. Kalau percobaan gagal, permintaannya tetap tersimpan. Kotak bawah adalah Ubuntu di WSL2, tempat WireGuard berjalan. Trafik VPN langsung menuju node, jadi server web hanya mengurus pengelolaannya.

**Lakukan.** Gulir ke **Transfer per perangkat** dan **Peer di luar pengelolaan**. Tunjuk baris `10.8.1.2/32` yang berlabel **Dilindungi**. Gulir sedikit lagi ke **Kendala pemasangan dan pencabutan**. Setelah itu tekan `Ctrl+Home` dan klik **Pengguna** di menu atas. Tunjuk peran akun dalam tabel. Tekan `Ctrl+End` untuk melihat formulir **Buat akun**.

**Ucapkan.**

> Grafik transfer membandingkan data yang diterima dan dikirim node. Perangkat kita belum terhubung, jadi belum punya trafik untuk ditampilkan. Di sampingnya ada daftar peer yang ditemukan di WireGuard tanpa catatan di SismulNet. Alamat .2 dilindungi karena dipakai untuk akses manajemen. Kalau pemasangan gagal, admin bisa lihat kesalahannya di bawah. Di menu Pengguna, admin bisa membuat akun dengan peran Pengguna atau Admin, dan menonaktifkan akun saat aksesnya sudah tidak diperlukan.

## 04:50-05:45 Cabut perangkat dan lihat audit

**Lakukan.** Tekan `Ctrl+Home`. Klik **Dasbor**, lalu klik **Laptop Presentasi** pada kolom **Perangkat**. Di kartu detail klik **Cabut akses**, lalu **OK**. Tunggu sampai muncul **Dicabut** dan **Peer sudah dihapus**. Klik **Log audit** di menu atas dan tunjuk baris **Dicabut** dengan nama perangkat itu.

**Ucapkan.**

> Untuk mencabut akses, saya buka perangkat, klik Cabut akses, lalu konfirmasi. Status Sedang dicabut berarti permintaannya sedang diproses. Status Dicabut muncul sesudah node mengonfirmasi bahwa peer sudah dihapus. Riwayat perangkat masih ada. Di Log audit, kita bisa lihat siapa yang meminta perubahan, waktunya, dan kapan node selesai menerapkannya.

Jika status masih **Sedang dicabut** setelah 15 detik, tunjuk status itu dan katakan, “Permintaannya sudah masuk. Saya masih menunggu konfirmasi node.” Jangan klik lagi. Lanjut ke bukti sebelumnya.

## 05:45-06:40 Tunjukkan bukti uji sebelumnya

**Lakukan.** Tekan `Win+R`, masukkan `notepad "C:\sismul-net\docs\FINAL_VERIFICATION.md"` dan tekan `Enter`. Cari `Live end-to-end` dengan `Ctrl+F`. Tunjuk **40/40**, lalu gulir ke baris **PASS** untuk DNS, HTTPS, NAT, isolasi, dan akses terputus setelah dicabut. Cari `Restart-recovery rehearsal` dan tunjuk **19/19**.

**Ucapkan.**

> Ini hasil pengujian sebelumnya di node WSL2. Dari 40 cek, semuanya lulus. Klien uji berhasil mengirim DNS dan HTTPS lewat WireGuard. Trafiknya keluar lewat NAT. Klien juga diblokir dari jaringan privat dan peer manajemen. Setelah akses dicabut, klien yang sama tidak bisa lagi mencapai gateway dan internet lewat tunnel. Uji pemulihan lulus 19 dari 19 cek. Permintaan yang tertunda diproses kembali saat node hidup.

## 06:40-07:30 Sisa pekerjaan dan penutup

**Lakukan.** Kembali ke Edge. Klik **Node dan peer** dan tunjuk satu node `local-1`. Pada akhir narasi, klik **Tentang**. Hentikan rekaman.

**Ucapkan.**

> Saat ini ada satu node nyata di laptop, yaitu Ubuntu WSL2. Rencana VPS di Singapura, Frankfurt, dan Virginia masih menunggu server, begitu juga VPS untuk aplikasi web. Konfigurasi per wilayah sudah disiapkan dan desainnya memakai subnet yang berbeda. Kalau server dan domain tersedia, kami akan pasang node, menguji koneksi di tiap wilayah, lalu mengaktifkan HTTPS dengan Caddy. Untuk versi sekarang, alur tambah perangkat, pemantauan, dan pencabutan sudah bisa ditunjukkan langsung dari aplikasi. Terima kasih.
