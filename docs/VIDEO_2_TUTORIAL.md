# Video 2: Tutorial Penggunaan SismulNet

**Target durasi:** 5,5 - 6,5 menit.
**Gaya:** Tutorial praktis langkah demi langkah, lengkap dengan koneksi VPN nyata di klien terisolasi sampai verifikasi akses terputus sesudah dicabut. Tanpa mengulang latar belakang dari Video 1 dan tanpa jeda rekaman di tengah jalan.

---

## Persiapan 30 Detik Sebelum Tekan Record

Lakukan ini **sebelum** mulai merekam:

1. Di PowerShell biasa (tidak perlu Administrator), bersihkan namespace uji lama jika ada, salin kata sandi admin ke clipboard secara diam-diam, lalu bersihkan layar terminal:

```powershell
cd C:\sismul-net
wsl -d Ubuntu -u root -- bash /mnt/c/sismul-net/scripts/node/client-test.sh teardown 2>$null
$p = Join-Path $env:LOCALAPPDATA 'SismulNet\control-plane\admin-credentials.txt'
((Get-Content -LiteralPath $p | Where-Object { $_ -like 'password: *' } | Select-Object -First 1) -replace '^password: ', '') | Set-Clipboard
clear
```

2. Di browser, buka `http://127.0.0.1:8081/login` (jika masih login, klik **Keluar** dulu agar tampil halaman **Masuk ke SismulNet**).
3. Taruh jendela PowerShell di depan, lalu **mulai rekam**.

> **Catatan keamanan:** Perangkat `Laptop Tutorial` langsung dicabut di dalam video, namespace uji dibersihkan dengan `teardown`, dan file `sn-….conf` di `Downloads` dihapus sesudah rekaman berhenti.

---

## 00:00 - 00:50 | Menjalankan SismulNet lewat PowerShell

**Halaman:** Jendela PowerShell biasa (tidak perlu Administrator) di `C:\sismul-net`.

**Lakukan:**
1. Jalankan perintah berikut:

```powershell
.\scripts\windows\Start-Demo.ps1
```

2. Tunggu ~5-10 detik sampai muncul baris `Reply from 10.8.1.1`, dua baris `PASS`, dan `Demo ready.`.

**Ucapkan:**
> Halo, di video tutorial ini kita akan langsung mempraktikkan cara menjalankan dan menggunakan SismulNet dari awal sampai selesai.
>
> Langkah pertama, buka PowerShell biasa, masuk ke folder `C:\sismul-net`, lalu jalankan `.\scripts\windows\Start-Demo.ps1`. Skrip ini otomatis mengecek Ubuntu WSL2, WireGuard, firewall, ping gateway `10.8.1.1`, PostgreSQL, dan aplikasi web di port 8081. Begitu muncul tulisan **Demo ready**, aplikasi sudah siap dipakai.

---

## 00:50 - 01:35 | Masuk & Mengenal Navigasi Dasbor

**Halaman:** Pindah ke browser di `http://127.0.0.1:8081/login` -> otomatis ke `/` (**Semua perangkat**).

**Lakukan:**
1. Pindah ke browser (`Alt+Tab`).
2. Isi **Email** dengan: `admin@sismulnet.local`
3. Klik **Kata sandi**, tekan `Ctrl+V` (tampil titik-titik), lalu klik tombol biru **Masuk**. (Tutup pop-up simpan kata sandi jika muncul.)
4. Tunjuk menu atas (`Dasbor`, `Tambah perangkat`, `Node dan peer`, `Pengguna`, `Log audit`, `Tentang`), 4 kartu statistik, tabel perangkat, dan kartu **Wilayah**.

**Ucapkan:**
> Sekarang buka browser ke `http://127.0.0.1:8081/login`, masukkan email dan kata sandi akun, lalu klik **Masuk**.
>
> Di dasbor utama ini kita bisa melihat ringkasan status perangkat, daftar seluruh perangkat yang terdaftar, dan status wilayah di bagian bawah. Menu navigasi di atas dipakai untuk berpindah ke halaman tambah perangkat serta halaman pengelolaan admin.

---

## 01:35 - 02:55 | Daftarkan Perangkat Baru, Unduh `.conf`, & Kode QR

**Halaman:** Klik **+ Tambah perangkat** (`/devices/new`) -> Halaman Konfigurasi.

**Lakukan:**
1. Klik tombol biru **+ Tambah perangkat** di kanan atas daftar.
2. Isi formulir:
   - **Nama perangkat:** ketik `Laptop Tutorial` (kalau mengulang take, pakai `Laptop Tutorial 2`).
   - **Jenis perangkat:** klik ikon **Laptop**.
   - **Wilayah:** klik **Prototipe WSL2 lokal**.
   - **Trafik:** pilih **Seluruh trafik internet**.
3. Klik tombol biru **Buat perangkat**.
4. Di halaman Konfigurasi, tunjuk **Kode QR** di kiri, lalu klik tombol biru **Unduh .conf** di kanan (file `sn-….conf` otomatis masuk ke `Downloads`; jangan buka isinya) dan tunjuk tombol **Salin**.

**Ucapkan (saat mengisi form):**
> Untuk mendaftarkan perangkat baru, klik **Tambah perangkat**. Masukkan nama perangkat, misalnya **Laptop Tutorial**, pilih jenis **Laptop**, pilih wilayah **Prototipe WSL2 lokal**, lalu pilih mode trafik **Seluruh trafik internet** supaya seluruh trafik IPv4 klien lewat tunnel VPN. Setelah itu klik **Buat perangkat**.

**Ucapkan (di halaman konfigurasi):**
> SismulNet langsung membuat konfigurasi WireGuard sekali tampil. Kalau memakai HP, buka aplikasi WireGuard, tekan tombol tambah, lalu pindai **kode QR** di sebelah kiri. Untuk laptop, klik **Unduh .conf** seperti yang baru saya klik untuk menyimpan file konfigurasi dan mengimpornya lewat *Import tunnel from file*, atau klik **Salin**. Karena halaman ini tidak bisa dibuka ulang, pastikan file langsung disimpan.

---

## 02:55 - 04:10 | Hubungkan Klien Uji & Cek Status, Handshake, serta Transfer

**Langkah 1 - Hubungkan file `.conf` di PowerShell (simulasi perangkat kedua):**
1. Pindah ke PowerShell (`Alt+Tab`) dan jalankan perintah ini:

```powershell
$f = (Get-ChildItem "$env:USERPROFILE\Downloads\sn-*.conf" | Sort-Object LastWriteTime -Desc | Select-Object -First 1).Name
wsl -d Ubuntu -u root -- bash /mnt/c/sismul-net/scripts/node/client-test.sh teardown >$null 2>&1
wsl -d Ubuntu -u root -- bash /mnt/c/sismul-net/scripts/node/client-test.sh setup "/mnt/c/Users/$env:USERNAME/Downloads/$f"
wsl -d Ubuntu -u root -- bash /mnt/c/sismul-net/scripts/node/client-test.sh check
```

2. Tunggu ~10 detik sampai muncul seluruh baris **PASS** dan angka transfer.

**Ucapkan:**
> Di pemakaian sehari-hari pada perangkat terpisah, sampai langkah unduh `.conf` atau pindai QR tadi pengguna **sudah selesai** dan tidak perlu membuka terminal sama sekali, cukup impor file `.conf` di aplikasi WireGuard lalu klik aktifkan.
>
> Khusus di rekaman ini, karena laptop kita sekaligus menjalankan node WSL2 dan tunnel manajemen, saya jalankan skrip klien terisolasi `client-test.sh` di WSL2 sebagai pengganti perangkat kedua. Bisa dilihat di terminal, klien berhasil ping ke gateway VPN, mencatat handshake di node, mengirim permintaan DNS dan unduhan HTTPS 2 MB lewat tunnel, serta diblokir saat mencoba mengakses SSH node atau jaringan privat.

**Langkah 2 - Cek status hidup & transfer di browser:**
1. Pindah kembali ke browser (`Alt+Tab`) dan klik **Lihat perangkat** di kanan bawah kartu konfigurasi (jika angka transfer masih `0 B`, tunggu 5 detik lalu tekan `F5` sekali).
2. Tunjuk badge **Aktif**, label hijau **Baru aktif**, **Handshake terakhir**, dan angka **Transfer** (~2 MB).

**Ucapkan:**
> Sekarang kita kembali ke browser dan klik **Lihat perangkat**. Di sini statusnya **Aktif**, aktivitasnya langsung hijau bertuliskan **Baru aktif**, waktu **Handshake terakhir** tampil, dan jumlah data **Transfer** sudah terisi nyata dari node.

---

## 04:10 - 05:15 | Cabut Akses & Verifikasi Koneksi Benar-Benar Terputus

**Langkah 1 - Cabut akses di browser:**
1. Di halaman detail **Laptop Tutorial**, klik tombol merah **Cabut akses**, lalu klik **OK**.
2. Tunggu 1-2 detik hingga badge berubah menjadi **Dicabut** dan **Peer sudah dihapus**, lalu tunjuk **Riwayat status** di bawah.

**Ucapkan:**
> Kalau perangkat sudah tidak dipakai atau file konfigurasinya hilang, klik **Cabut akses** lalu konfirmasi **OK**. Statusnya otomatis berubah menjadi **Dicabut** dan **Peer sudah dihapus** tanpa perlu refresh, dengan seluruh riwayat status tercatat di bawah.

**Langkah 2 - Buktikan ping dari klien uji gagal & bersihkan namespace:**
1. Pindah ke PowerShell (`Alt+Tab`) dan jalankan ping dari dalam namespace `sismul-client-test`:

```powershell
wsl -d Ubuntu -u root -- ip netns exec sismul-client-test ping -c 2 -W 2 10.8.1.1
```

2. Tunggu ~2 detik sampai muncul **`0 received, 100% packet loss`**, lalu jalankan `teardown`:

```powershell
wsl -d Ubuntu -u root -- bash /mnt/c/sismul-net/scripts/node/client-test.sh teardown
```

**Ucapkan:**
> Untuk memverifikasi bahwa aksesnya benar-benar terputus, saya coba ping lagi ke `10.8.1.1` dari klien uji yang sama di terminal. Hasilnya **0 received, 100% packet loss** karena peer sudah dihapus dari WireGuard. Setelah itu kita jalankan `teardown` untuk membersihkan lingkungan ujinya.

---

## 05:15 - 06:00 | Cek Menu Admin & Keluar

**Langkah 1 - Cek Log audit & Node dan peer:**
1. Kembali ke browser (`Alt+Tab`), klik **Log audit** di menu atas, dan tunjuk catatan terbaru untuk **Laptop Tutorial** (`Dicabut`, `Sedang dicabut`, `Aktif`, `Menunggu`).
2. Klik **Node dan peer** di menu atas dan tunjuk **Node beroperasi** (`1/1`) serta kartu **Topologi**.

**Ucapkan:**
> Terakhir, admin bisa mengecek **Log audit** untuk memastikan seluruh siklus pembuatan dan pencabutan **Laptop Tutorial** tercatat, serta memantau kondisi node di menu **Node dan peer**.

**Langkah 2 - Keluar & tutup video:**
1. Klik tombol **Keluar** di pojok kanan atas.
2. Tahan di layar **Masuk ke SismulNet** sampai selesai berbicara, lalu hentikan rekaman.

**Ucapkan:**
> Setelah selesai, klik **Keluar** di pojok kanan atas untuk mengakhiri sesi. Itu tadi tutorial lengkap penggunaan SismulNet dari menyalakan sistem, mendaftarkan perangkat, menghubungkan tunnel, memantau trafik, sampai mencabut akses. Terima kasih sudah menonton.

---

## Sesudah Rekaman Berhenti (10 Detik)

- Buka folder `Downloads` (atau tekan `Ctrl+J` di browser) dan **hapus file `sn-….conf`** yang tadi diunduh.
