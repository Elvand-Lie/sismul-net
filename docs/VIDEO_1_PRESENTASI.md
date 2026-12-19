# Video 1: Presentasi Progress SismulNet

**Target durasi:** 8 - 9 menit.
**Gaya:** Demo langsung tanpa slide PowerPoint, dengan koneksi VPN nyata di klien terisolasi WSL2 sehingga grafik transfer, handshake, dan pencabutan terlihat bekerja live di layar. Tidak perlu jeda rekaman di tengah jalan.

---

## Persiapan 30 Detik Sebelum Tekan Record

Lakukan ini **sebelum** mulai merekam:

1. Pastikan layanan berjalan (jika belum, jalankan `cd C:\sismul-net` lalu `.\scripts\windows\Start-Demo.ps1` di PowerShell biasa sampai muncul `Demo ready.`).
2. Bersihkan namespace uji lama jika ada, lalu salin kata sandi admin ke clipboard secara diam-diam (tidak tampil di layar):

```powershell
wsl -d Ubuntu -u root -- bash /mnt/c/sismul-net/scripts/node/client-test.sh teardown 2>$null
$p = Join-Path $env:LOCALAPPDATA 'SismulNet\control-plane\admin-credentials.txt'
((Get-Content -LiteralPath $p | Where-Object { $_ -like 'password: *' } | Select-Object -First 1) -replace '^password: ', '') | Set-Clipboard
clear
```

3. Biarkan jendela PowerShell terbuka di belakang browser (nanti kita pakai sebentar untuk menyambungkan file `.conf` secara live).
4. Buka satu jendela browser biasa di halaman **Tentang**: `http://127.0.0.1:8081/about` dalam keadaan **belum login** (pojok kanan atas bertuliskan **Masuk**).
5. Maksimalkan browser, tutup notifikasi, lalu **mulai rekam**.

> **Catatan keamanan:** Perangkat `Laptop Presentasi` memakai node lokal WSL2 dan akan **langsung dicabut** di dalam video ini, lalu namespace uji dibersihkan dan file `sn-….conf` dihapus sesudah rekaman selesai.

---

## 00:00 - 00:50 | Pembukaan & Masalah yang Diselesaikan

**Halaman:** `http://127.0.0.1:8081/about` (sudah terbuka sejak awal).

**Lakukan:**
- Tunjuk judul **SismulNet** di kiri, lalu kartu **Pengembang (Kelompok 14, IT-02)** dan bagian **Dosen pengampu** di kanan.

**Ucapkan:**
> Halo semuanya, kami dari Kelompok 14 kelas IT-02, beranggotakan I Made Danur Ari Artha dan Elvand Lie Nababan. Pada video ini kami akan mempresentasikan progress proyek Tugas Besar Sistem Multimedia yang diampu oleh Bapak Dr. Eng. Ir. Wikky Fawwaz Al Maki, yaitu **SismulNet**.
>
> SismulNet adalah aplikasi web untuk mengelola jaringan VPN berbasis WireGuard. Masalah yang ingin kami selesaikan cukup nyata: kalau kita mengelola WireGuard secara manual lewat terminal, setiap kali menambah perangkat baru kita harus membuat pasangan kunci, mengatur alamat IP supaya tidak bentrok, dan mengedit konfigurasi server satu per satu. Saat perangkatnya banyak atau ada yang hilang, melacak aktivitas dan mencabut aksesnya jadi rawan salah. Lewat SismulNet, seluruh alur itu kami pusatkan dalam satu aplikasi web yang tetap terhubung ke WireGuard sungguhan.

---

## 00:50 - 01:30 | Masuk & Gambaran Dasbor

**Halaman:** Klik **Masuk** (`/login`) -> otomatis ke `/` (**Semua perangkat**).

**Lakukan:**
1. Klik tombol **Masuk** di pojok kanan atas.
2. Di kolom **Email**, ketik: `admin@sismulnet.local`
3. Klik kolom **Kata sandi**, tekan `Ctrl+V` (tampil titik-titik), lalu klik tombol biru **Masuk**. (Tutup pop-up simpan sandi jika muncul.)
4. Di halaman **Semua perangkat**, tunjuk 4 kartu ringkasan atas, tabel perangkat, dan kartu **Wilayah** di bawah.

**Ucapkan:**
> Sekarang saya masuk menggunakan akun admin. Autentikasi SismulNet memakai bcrypt dengan sesi yang disimpan di sisi server PostgreSQL.
>
> Di dasbor utama ini tampil halaman **Semua perangkat** beserta label **Admin** di kanan atas. Kalau masuk sebagai pengguna biasa, menunya lebih ringkas dan hanya menampilkan perangkat milik akun tersebut. Di bagian atas ada empat kartu ringkasan, di tengah ada tabel perangkat lengkap dengan ikon jenis perangkat, status, aktivitas, dan transfer data, lalu di bawah ada kartu **Wilayah** yang memperlihatkan node aktif.

---

## 01:30 - 03:35 | Demo Fitur Utama: Tambah Perangkat, QR, & Koneksi VPN Nyata

**Halaman:** Klik **+ Tambah perangkat** (`/devices/new`) -> Halaman Konfigurasi -> PowerShell (`client-test.sh`) -> Klik **Lihat perangkat** (`/devices/{id}`).

**Lakukan:**
1. Klik tombol biru **+ Tambah perangkat** di kanan atas judul.
2. Isi form dari atas ke bawah:
   - **Nama perangkat:** ketik `Laptop Presentasi` (jika mengulang take, pakai `Laptop Presentasi 2`).
   - **Jenis perangkat:** klik kartu ikon **Laptop**.
   - **Wilayah:** klik **Prototipe WSL2 lokal** (berlabel **Akses internet**).
   - **Trafik:** pilih **Seluruh trafik internet**.
3. Klik tombol biru **Buat perangkat**.

**Ucapkan (saat mengisi form):**
> Mari kita coba fitur utamanya, yaitu mendaftarkan perangkat baru. Saya beri nama **Laptop Presentasi**, pilih ikon **Laptop**, lalu pilih wilayah **Prototipe WSL2 lokal** yang sudah memiliki label **Akses internet**. Untuk mode trafik, saya pilih **Seluruh trafik internet** atau full tunnel agar seluruh trafik IPv4 klien melewati node sekaligus mencegah kebocoran DNS dan IPv6. Sekarang saya klik **Buat perangkat**.

**Lakukan:**
4. Di halaman Konfigurasi, tahan sebentar untuk menunjuk peringatan kuning, **Kode QR** di kiri, kotak **File konfigurasi** di kanan, lalu klik tombol biru **Unduh .conf** (biarkan file `sn-….conf` tersimpan di `Downloads`).

**Ucapkan (di halaman konfigurasi):**
> Begitu dibuat, SismulNet langsung menampilkan konfigurasi WireGuard dan kode QR-nya. Sesuai peringatan di atas, halaman ini hanya muncul sekali karena server tidak pernah menyimpan kunci privat perangkat di database.
>
> Dalam penggunaan normalnya di perangkat lain, pengguna **sama sekali tidak perlu menyentuh terminal**. Di HP cukup buka aplikasi WireGuard lalu pindai **kode QR** di kiri; di laptop lain cukup klik **Unduh .conf** seperti yang saya lakukan barusan, impor filenya di aplikasi WireGuard, lalu tekan aktifkan.
>
> Khusus di demo ini, karena kita hanya memakai satu laptop yang sekaligus menjadi server node WSL2 dan memegang tunnel manajemen, kita tidak bisa menyalakan tunnel kedua di aplikasi WireGuard Windows agar tidak bentrok. Jadi di sini saya pakai skrip klien terisolasi di WSL2 **hanya untuk mensimulasikan perangkat kedua yang terpisah**, supaya kita tetap bisa melihat trafik VPN yang benar-benar mengalir secara live.

**Langkah - Jalankan klien uji di PowerShell:**
1. Pindah ke jendela PowerShell (`Alt+Tab`) dan jalankan perintah ini (otomatis mengambil file `sn-….conf` terbaru dari `Downloads`):

```powershell
$f = (Get-ChildItem "$env:USERPROFILE\Downloads\sn-*.conf" | Sort-Object LastWriteTime -Desc | Select-Object -First 1).Name
wsl -d Ubuntu -u root -- bash /mnt/c/sismul-net/scripts/node/client-test.sh teardown >$null 2>&1
wsl -d Ubuntu -u root -- bash /mnt/c/sismul-net/scripts/node/client-test.sh setup "/mnt/c/Users/$env:USERNAME/Downloads/$f"
wsl -d Ubuntu -u root -- bash /mnt/c/sismul-net/scripts/node/client-test.sh check
```

2. Tunggu ~10 detik sampai semua baris **PASS** tampil dan muncul `Client transfer`.

**Ucapkan (saat output `PASS` muncul di PowerShell):**
> Bisa dilihat di terminal, klien uji langsung tersambung ke WireGuard: ping ke gateway VPN lulus, handshake tercatat, akses ke port SSH node dan peer lain berhasil diblokir oleh firewall, serta DNS dan unduhan HTTPS 2 MB berhasil keluar ke internet lewat NAT node.

**Langkah - Cek status hidup & transfer di browser:**
1. Kembali ke browser (`Alt+Tab`), klik tautan **Lihat perangkat** di kanan bawah kartu konfigurasi (jika angka transfer masih `0 B`, tunggu 5 detik lalu tekan `F5` sekali).
2. Tunjuk status **Aktif**, label hijau **Baru aktif**, **Handshake terakhir**, dan angka **Transfer** (~2 MB) yang kini terisi nyata.

**Ucapkan (di halaman detail perangkat):**
> Sekarang kita kembali ke browser dan buka **Lihat perangkat**. Statusnya **Aktif**, indikator aktivitasnya langsung berubah hijau menjadi **Baru aktif**, waktu **Handshake terakhir** terbaca, dan angka **Transfer** di sini menampilkan data nyata yang barusan dikirim lewat node. Ini membuktikan SismulNet benar-benar mengendalikan tunnel WireGuard sungguhan.

---

## 03:35 - 05:25 | Demo Fitur Admin, Arsitektur, & Grafik Transfer Nyata

**Halaman:** Klik **Node dan peer** (`/admin`) -> **Pengguna** (`/admin/users`).

**Lakukan:**
1. Klik **Node dan peer** di menu atas.
2. Tunjuk 6 kartu angka di atas dan diagram **Topologi** (kotak **Server pengelola**, garis putus-putus, dan `local-1`).
3. Gulir ke bawah ke kartu **Wilayah**, grafik batang **Transfer per perangkat** di kiri (tunjuk batang **diterima node** dan **dikirim node** untuk `Laptop Presentasi`), lalu panel **Peer di luar pengelolaan** di kanan (tunjuk `10.8.1.2/32` berlabel **Dilindungi** dan riwayat hijau **Dihapus** / merah **Ditolak** di bawahnya).

**Ucapkan (di `Node dan peer`):**
> Sekarang kita lihat menu **Node dan peer** khusus admin. Enam kartu angka di atas nunjukin ringkasan cepat: berapa server yang beroperasi, berapa peer yang aktif, apakah ada antrean atau kendala, dan berapa peer di luar daftar aplikasi.
>
> Di bawahnya ada gambar **Topologi**. Intinya sistem ini terpisah: kotak atas adalah aplikasi web Go dan PostgreSQL buat mengelola data, sedangkan kotak bawah adalah server WireGuard di Ubuntu WSL2. Jadi koneksi VPN pengguna langsung ke server WireGuard, tidak lewat aplikasi web.
>
> Kalau kita scroll ke bawah, di sebelah kiri ada grafik **Transfer per perangkat** yang langsung nunjukin pemakaian **Laptop Presentasi** tadi. Dua batang ini membandingkan data yang diterima node dan data yang dikirim node ke perangkat, seperti hasil unduhan sekitar 2 MB tadi. Grafik ini cuma hitung ukuran byte-nya saja, tidak mengintip isi trafik pengguna.
>
> Di sebelah kanannya ada **Peer di luar pengelolaan**, yaitu daftar peer yang ada di WireGuard tapi tidak dibuat lewat form aplikasi. Alamat `.2` di situ adalah koneksi manajemen kami sendiri sehingga diberi label **Dilindungi** dan tidak punya tombol hapus. Lalu di bagian **Permintaan penghapusan** di bawahnya, itu adalah riwayat uji keamanan kami: badge hijau **Dihapus** artinya peer asing uji coba berhasil dihapus, sedangkan badge merah **Ditolak** adalah bukti bahwa percobaan menghapus peer manajemen `.2` langsung ditolak otomatis oleh server.

**Lakukan:**
4. Gulir ke atas dan klik **Pengguna** di menu navigasi atas. Tunjuk tabel akun, peran, tombol **Nonaktifkan**, dan gulir sekilas ke form **Buat akun**.

**Ucapkan (di `Pengguna`):**
> Di menu **Pengguna**, admin bisa membuat akun baru sebagai Pengguna atau Admin, serta menonaktifkan akun. Saat akun dinonaktifkan, sesinya langsung diakhiri dan seluruh akses perangkat miliknya otomatis dijadwalkan untuk dicabut.

---

## 05:25 - 06:40 | Demo Pencabutan Akses Live, Bukti Terputus, & Log Audit

**Langkah 1 - Cabut akses di browser:**
1. Klik **Dasbor** di menu atas, lalu klik **Laptop Presentasi** di kolom **Perangkat**.
2. Klik tombol merah **Cabut akses**, lalu klik **OK**.
3. Tunggu 1-2 detik (tanpa reload) sampai berubah menjadi **Dicabut** dan **Peer sudah dihapus**, lalu tunjuk **Riwayat status** di bawah.

**Ucapkan:**
> Sekarang kita uji pencabutan aksesnya. Saya buka kembali **Laptop Presentasi**, klik **Cabut akses**, lalu konfirmasi **OK**. Tanpa reload halaman berkat HTMX, statusnya langsung berpindah ke **Dicabut** dan **Peer sudah dihapus**, sementara riwayat transfer dan statusnya tetap tersimpan.

**Langkah 2 - Buktikan koneksi klien uji langsung putus di PowerShell:**
1. Pindah ke PowerShell (`Alt+Tab`).
2. Jalankan perintah ping **di dalam namespace klien uji** (`sismul-client-test`) ke gateway `10.8.1.1` (jangan pakai `ping 10.8.1.1` biasa dari Windows, karena Windows adalah peer manajemen `.2` yang memang tetap aktif):

```powershell
wsl -d Ubuntu -u root -- ip netns exec sismul-client-test ping -c 2 -W 2 10.8.1.1
```

3. Tunggu ~2 detik sampai muncul **`2 packets transmitted, 0 received, 100% packet loss`**.

**Ucapkan:**
> Sekarang kita tes lagi dari klien uji **Laptop Presentasi** tadi dengan ping ke gateway `10.8.1.1`. Bisa dilihat hasilnya langsung **0 received, 100% packet loss**. Artinya peer-nya benar-benar sudah dihapus dari WireGuard dan konfigurasi tadi sudah tidak bisa dipakai lagi.

**Langkah 3 - Bersihkan namespace uji, lalu cek Log audit di browser:**
1. Jalankan `teardown` di PowerShell untuk membersihkan namespace uji:

```powershell
wsl -d Ubuntu -u root -- bash /mnt/c/sismul-net/scripts/node/client-test.sh teardown
```

2. Pindah kembali ke browser (`Alt+Tab`), klik **Log audit** di menu atas, lalu tunjuk baris terbaru untuk **Laptop Presentasi** (`Menunggu`, `Aktif`, `Sedang dicabut`, `Dicabut`).

**Ucapkan:**
> Setelah kita bersihkan lingkungan ujinya, kita kembali ke aplikasi dan buka menu **Log audit**. Di sini seluruh jejak aktivitas **Laptop Presentasi** tercatat berurutan mulai dari dibuat, aktif, sampai dicabut, tanpa pernah mencatat kunci privat atau isi trafik.

---

## 06:40 - 07:35 | Unsur Multimedia, Responsivitas, & Kelebihan Aplikasi

**Halaman:** Klik **Dasbor** (`/`), perkecil jendela browser sebentar lalu maksimalkan lagi.

**Lakukan:**
1. Klik **Dasbor** di menu atas.
2. Kecilkan jendela browser sebentar (klik tombol kotak di pojok kanan atas browser di sebelah `X`, lalu tarik tepi kanan jendela ke kiri sampai selebar layar HP hingga menu atas berubah jadi ikon garis tiga `☰`), tunjuk sekilas, lalu besarkan lagi.

**Ucapkan:**
> Dari sisi Sistem Multimedia, tampilan SismulNet menggabungkan berbagai elemen visual supaya gampang dipahami: ada ikon perangkat, kode QR, diagram topologi, grafik transfer, indikator warna status, dan update otomatis tanpa reload halaman. Tampilannya juga responsif: kalau jendela saya perkecil seperti layar HP, menu atas langsung berubah jadi tombol garis tiga dan tabelnya tetap rapi.
>
> Jadi singkatnya, kelebihan utama SismulNet ada tiga. Pertama, benar-benar terhubung ke WireGuard asli, bukan cuma simulasi. Kedua, datanya tersimpan di PostgreSQL dan otomatis sinkron ulang kalau server sempat mati, yang sudah lulus uji restart 19 dari 19 cek. Ketiga, keamanannya berlapis: antar-pengguna saling terisolasi, kunci privat cuma tampil sekali, dan server dikelola lewat SSH terbatas tanpa sudo.

---

## 07:35 - 08:25 | Bagian yang Belum Selesai, Rencana Pengembangan, & Penutup

**Halaman:** Klik **Tentang** (`/about`).

**Lakukan:**
1. Klik **Tentang** di menu atas dan diamkan layar sampai selesai berbicara, lalu hentikan rekaman.

**Ucapkan:**
> Terakhir, secara jujur ada beberapa bagian yang belum selesai karena bergantung pada infrastruktur eksternal. Saat ini node nyata baru satu di Ubuntu WSL2 lokal. Deployment ke tiga VPS publik di Singapura, Frankfurt, dan Virginia, serta deployment server pengelola publik dengan domain dan HTTPS Caddy masih menunggu penyewaan server dan domain.
>
> Meski begitu, dari sisi kode dan otomatisasi semuanya sudah siap: arsitektur multi-region dengan subnet terpisah, skrip provisioning otomatis `provision-node.sh`, sampai konfigurasi Caddy dan systemd yang sudah lolos validasi. Rencana kami sebelum deadline akhir adalah menyewa VPS dan domain, menerapkan provisioning di tiap region, mengaktifkan HTTPS, dan menguji koneksi langsung dari ponsel.
>
> Sekian presentasi progress SismulNet dari Kelompok 14. Terima kasih banyak atas perhatiannya.

---

## Sesudah Rekaman Berhenti (10 Detik)

- Hapus file `sn-….conf` di folder `Downloads`.
