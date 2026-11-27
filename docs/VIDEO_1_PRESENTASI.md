# Video 1: Presentasi Progres SismulNet

**Target durasi** 9 menit 25 detik setelah bagian jeda dipotong. Bacakan bagian **Narasi**. Ikuti persiapan di bawah sebelum mulai menghitung waktu video.

## Sebelum merekam (wajib, di luar video)

### 1. Masuk sebagai admin

1. Di **Edge biasa**, buka `http://127.0.0.1:8081/login`. Jika **Semua perangkat** dan label **Admin** sudah terlihat, lanjut ke bagian 2. Jika **Perangkat saya** tampil, klik **Keluar** di kanan atas. Di kartu **Masuk ke SismulNet**, isi **Email** dengan `admin@sismulnet.local`. Jika alamatnya belum bisa dibuka, tekan `Win+R`, ketik `powershell`, lalu `Enter`. Di PowerShell itu jalankan dua baris berikut, tunggu `Demo ready.`, lalu buka kembali URL login dan isi **Email**.

   ```powershell
   Set-Location 'C:\sismul-net'
   .\scripts\windows\Start-Demo.ps1
   ```

2. Dengan rekaman berhenti, buka pengaturan clipboard lewat `Win+R` → `ms-settings:clipboard` → `Enter`. Matikan riwayat dan sinkronisasi clipboard jika aktif. Buka **PowerShell privat** (`Win+R` → `powershell` → `Enter`) dan jalankan blok berikut. Kata sandi admin tersalin dari file lokal tanpa tampil di layar. Jika PowerShell melaporkan file atau entri tidak ada, selesaikan akses admin dulu. Akun demo belum bisa dibuat tanpa admin.

   ```powershell
   $adminFile = Join-Path $env:LOCALAPPDATA 'SismulNet\control-plane\admin-credentials.txt'
   $adminLine = Get-Content -LiteralPath $adminFile -ErrorAction Stop |
     Where-Object { $_ -like 'password: *' } | Select-Object -First 1
   if (!$adminLine) { throw 'Entri kata sandi admin tidak ditemukan.' }
   Set-Clipboard -Value ($adminLine -replace '^password: ', '')
   Remove-Variable adminLine
   ```

3. Kembali ke Edge biasa, klik **Kata sandi**, tekan `Ctrl+V`, lalu klik tombol biru **Masuk** di bawahnya. Abaikan tawaran browser untuk menyimpan kata sandi. Setelah berhasil, **Semua perangkat** dan label **Admin** tampil. Kembali ke PowerShell privat dan jalankan `Set-Clipboard -Value 'SismulNet demo'`. Biarkan jendela Edge admin terbuka. Jika **Semua perangkat** dan label **Admin** sudah tampil saat membuka URL, sesi admin sudah siap.

### 2. Siapkan akun yang akan dibuat pada menit 01:40

Di **PowerShell privat yang sama**, jalankan blok ini. Jika sudah masuk sebelum langkah 1, buka PowerShell privat dengan `Win+R` → `powershell` → `Enter` dan matikan riwayat serta sinkronisasi clipboard seperti di langkah 1. Catat email yang muncul dan gunakan sampai akhir video. Kata sandi tersimpan di `$demoPassword`. Biarkan PowerShell privat terbuka.

```powershell
$demoEmail = "video1.$(Get-Date -Format 'yyyyMMddHHmmssfff')@sismulnet.local"
$demoPassword = [Guid]::NewGuid().ToString('N')
Write-Host "Email demo Video 1: $demoEmail"
```

Nama tampilan yang akan dipakai **Demo Presentasi** dan pilihan **Peran** adalah **Pengguna**. Akunnya dibuat saat merekam di 01:40. Untuk pengambilan ulang, jalankan blok ini lagi untuk mendapatkan email baru agar dasbornya kosong. Akses akun dan perangkat dari pengambilan yang sudah selesai harus dicabut dengan langkah pembersihan di akhir naskah.

### 3. Siapkan tampilan dan file demo

1. Di Edge biasa, klik **Node dan peer**. Pastikan `local-1` **Beroperasi**. Dari Edge biasa tekan `Ctrl+Shift+N` untuk membuka jendela **InPrivate**. Di jendela itu buka `http://127.0.0.1:8081/about`. Jika terlihat tombol **Keluar** pada navbar, klik tombol itu lalu buka `/about` lagi. Sebelum mulai, jendela InPrivate harus menampilkan **Tentang** dengan tombol **Masuk** kanan atas.
2. Di PowerShell privat, jalankan blok ini untuk membuat folder unduhan dan memastikan namespace uji tersedia. Jika `sismul-client-test` tercantum, pakai narasi cadangan pada 04:25 dan 05:05 sampai namespace dari pengambilan lama sudah dibereskan. Jangan gunakan namespace yang asalnya belum diketahui.

   ```powershell
   $folder = Join-Path $env:LOCALAPPDATA 'SismulNet\recording'
   New-Item -ItemType Directory -Force -Path $folder | Out-Null
   wsl.exe -d Ubuntu -u root --exec ip netns list
   ```

3. Di Edge biasa buka tab `edge://settings/downloads`, aktifkan opsi yang meminta tindakan untuk setiap unduhan, lalu kembali ke tab **Node dan peer**. Konfigurasi nanti disimpan sebagai `sismulnet-video1.conf`.
4. Buka **PowerShell kedua** yang bersih untuk cuplikan bukti pada 07:35. Siapkan berkas yang akan ditampilkan dengan menjalankan `notepad.exe 'C:\sismul-net\docs\DEPLOYMENT.md'` dan `notepad.exe 'C:\sismul-net\docs\FINAL_VERIFICATION.md'`. Keluarkan PowerShell privat dari sumber tangkapan. Mulai video dari halaman **Tentang** di InPrivate.

### 00:00-00:45 Pembukaan

**Halaman:** `http://127.0.0.1:8081/about` di jendela pengguna.

**Lokasi:** Judul **SismulNet** di kiri dan kartu **Pengembang** di kanan pada tampilan desktop.

**Tindakan 1:** Mulai rekaman di bagian paling atas halaman. Arahkan kursor ke nama anggota, nama dosen pengampu, lalu judul aplikasi.

**Narasi:**

> Halo, kami dari Kelompok 14, kelas IT-02. Anggotanya I Made Danur Ari Artha dan Elvand Lie Nababan. Untuk tugas besar Sistem Multimedia yang diampu oleh Bapak Wikky Fawwaz Al Maki, kami membuat SismulNet. Kalau beberapa perangkat WireGuard diatur lewat terminal, kita harus ingat perangkat mana pakai alamat yang mana dan akses mana yang sudah dicabut. Lewat SismulNet, kita bisa mengurus semuanya dari browser.

**Hasil yang diharapkan:** Judul, nama anggota, dan identitas mata kuliah terlihat. Bagian **Dosen pengampu** menampilkan Dr. Eng. Ir. Wikky Fawwaz Al Maki, S.T., M.Eng.

**Tindakan berikutnya:** Pindah ke jendela admin. Di bilah navigasi atas klik **Node dan peer**.

### 00:45-01:40 Topologi dan node yang berjalan

**Halaman:** `http://127.0.0.1:8081/admin`.

**Lokasi:** Kartu ringkasan di bawah judul **Node dan peer**, diagram **Topologi** di bawahnya, lalu **Wilayah**.

**Tindakan 1:** Tunjuk kotak **Server pengelola**, garis putus-putus, lalu kotak `local-1`. Jika kartu region belum terlihat, gulir sedikit ke bawah.

**Narasi:**

> Kotak atas bertuliskan Server pengelola. Ini control plane, yaitu aplikasi Go yang sedang kita buka. Kalau kita menambah perangkat, aplikasinya menyimpan permintaan di PostgreSQL. Garis putus-putus ini jalur SSH terbatas untuk menerapkan perubahan ke local-1. Kotak bawah itu data plane. WireGuard berjalan di kernel Ubuntu di sana, dan trafik VPN dari perangkat langsung masuk ke node itu.

**Tindakan 2:** Tunjuk kartu **Prototipe WSL2 lokal**, label **Akses internet**, dan nilai **Node**.

**Narasi:**

> Untuk demo ini kami pakai satu laptop. Aplikasi web jalan di Windows, dan Ubuntu di WSL2 menjalankan WireGuard. Jadi kami bisa menguji sambungan yang nyata sebelum punya VPS. Di kartu ini kelihatan bahwa local-1 sedang beroperasi dan bisa meneruskan trafik IPv4 ke internet.

**Hasil yang diharapkan:** Ringkasan menunjukkan `1/1` **Node beroperasi** dan diagram menampilkan satu node `local-1`. Kartu region menggunakan nama **Prototipe WSL2 lokal**.

**Tindakan berikutnya:** Tekan `Ctrl+Home`, lalu klik **Pengguna** di navbar atas. Tekan `Ctrl+End` untuk mencapai kartu terakhir dan gulir sedikit ke atas bila judul kartu terpotong.

### 01:40-02:25 Buat akun pengguna dan masuk

**Halaman:** Jendela admin `http://127.0.0.1:8081/admin/users`, lalu jendela pengguna `/about` dan `/login`.

**Lokasi:** Kartu **Buat akun** di bawah tabel akun. Pada halaman Tentang, **Masuk** ada di kanan atas. Form login berada di kartu tengah.

**Tindakan 1:** Di kartu **Buat akun**, isi **Email** dengan alamat `video1.…@sismulnet.local` yang dicetak PowerShell di persiapan. Isi **Nama tampilan** dengan `Demo Presentasi`. Buka **Peran** dan pilih **Pengguna**.

**Narasi:**

> Saya sedang di menu Pengguna sebagai admin. Saya buat satu akun demo dan pilih peran Pengguna. Nanti, kalau masuk dengan akun ini, yang terlihat hanya perangkat milik akun itu. Halaman Node dan peer serta Log audit hanya tersedia untuk admin.

**Tindakan 2:** **JEDA REKAMAN.** Di PowerShell privat, jalankan `Set-Clipboard -Value $demoPassword`. Kembali ke Edge admin, klik **Kata sandi awal**, tekan `Ctrl+V`, lalu klik tombol biru **Buat akun** di bagian bawah. Abaikan tawaran menyimpan kata sandi dan timpa clipboard dengan `Set-Clipboard -Value 'SismulNet demo'` di PowerShell privat. Lanjutkan rekaman setelah **Akun berhasil dibuat** muncul. Tekan `Ctrl+F`, ketik email demo yang tadi digunakan, lalu `Enter` dan `Esc`. Tunjukkan baris **Demo Presentasi** dengan status **Aktif** dan peran **Pengguna**.

**Tindakan 3:** Pindah ke jendela **InPrivate**, klik **Masuk** di kanan atas halaman **Tentang**, lalu isi **Email** dengan email demo yang baru dibuat. **JEDA REKAMAN**, jalankan `Set-Clipboard -Value $demoPassword` lagi dari PowerShell privat, kembali ke InPrivate, klik **Kata sandi**, tekan `Ctrl+V`, lalu klik tombol biru **Masuk**. Abaikan tawaran simpan kata sandi, timpa clipboard dari PowerShell privat dengan `Set-Clipboard -Value 'SismulNet demo'`, lalu lanjutkan rekaman saat **Perangkat saya** terlihat. Jika yang terlihat **Semua perangkat**, Anda berada di sesi admin. Beralih ke jendela InPrivate dan masuk dengan email demo.

**Narasi:**

> Saya masuk dengan akun yang baru dibuat. Daftarnya masih kosong. Di atas ada Dasbor, Tambah perangkat, dan Tentang. Kalau mau ganti kata sandi, klik nama akun di sebelah kanan.

**Hasil yang diharapkan:** Admin menerima pemberitahuan **Akun berhasil dibuat**. Jendela pengguna menampilkan **Perangkat saya**, ringkasan perangkat, pesan **Belum ada perangkat**, serta kartu **Wilayah** di bawah tabel.

**Tindakan berikutnya:** Klik tombol biru **+ Tambah perangkat** di kanan judul **Perangkat saya**.

### 02:25-03:15 Daftarkan perangkat dan pilih region

**Halaman:** `http://127.0.0.1:8081/devices/new`.

**Lokasi:** Form **Tambah perangkat** di tengah. Urutannya **Nama perangkat**, **Jenis perangkat**, **Wilayah**, **Trafik**, lalu **Buat perangkat** di kiri bawah form.

**Tindakan 1:** Ketik `Laptop Presentasi`. Pada **Jenis perangkat**, klik kartu **Laptop** bergambar laptop, pilihan pertama. Di **Wilayah**, klik **Prototipe WSL2 lokal** dengan badge **Akses internet**. Gulir bila diperlukan dan pilih radio **Seluruh trafik internet** pada **Trafik**.

**Narasi:**

> Saya beri nama Laptop Presentasi dan pilih ikon laptop. Ikon ini nanti ikut muncul di daftar perangkat. Untuk region, saya pilih Prototipe WSL2 lokal. Di bagian Trafik, saya pilih Seluruh trafik internet supaya trafik IPv4 klien uji keluar lewat node itu. Ada juga Hanya jaringan privat kalau yang dibutuhkan cuma rute VPN privat.

**Tindakan 2:** Letakkan kursor pada **Buat perangkat** dan bacakan kalimat berikut. **JEDA REKAMAN sebelum mengklik** tombolnya karena respons berikut langsung memuat kunci privat dan QR asli. Klik sekali, lalu lanjutkan ke langkah penyamaran.

**Narasi:**

> Saat saya klik Buat perangkat, aplikasi simpan permintaannya dengan status Menunggu di PostgreSQL. Proses sinkronisasi kemudian memasang peer di WireGuard dan mengecek apakah peer-nya sudah ada di node.

**Hasil yang diharapkan:** Halaman satu kali tampil di `http://127.0.0.1:8081/devices`, dengan peringatan **Simpan konfigurasi ini sekarang.** Jangan muat ulang halaman ini.

**Tindakan berikutnya:** Tetap di halaman hasil dengan perekam dijeda.

### 03:15-04:25 QR, unduhan, salin, dan status

**Halaman:** Halaman hasil pembuatan di `http://127.0.0.1:8081/devices`.

**Lokasi:** Kartu **Pindai dengan aplikasi WireGuard** di kiri, **File konfigurasi** di kanan, tombol di bawah kotak teks, kartu status di bawah kedua kartu. Pada jendela sempit, susunannya menjadi vertikal.

**Tindakan 1:** **MASIH JEDA.** Tekan `Ctrl+Shift+J` di Edge. Pada **Console**, jalankan baris berikut. Ketik manual jika browser menolak penempelan. Tekan `Enter`, lalu tutup DevTools dengan `F12`. Pastikan gambar QR dan seluruh isi kotak konfigurasi tidak terlihat sebelum melanjutkan rekaman. Kedua judul kartu dan tombol tetap tampil. Jika satu saja masih terlihat, lakukan seluruh **Tindakan 2** dan klik **Lihat perangkat** saat dijeda. Bacakan narasi dari halaman detail yang aman.

```javascript
document.querySelector('.sn-qr')?.style.setProperty('visibility','hidden'); document.querySelector('#client-config').style.setProperty('visibility','hidden');
```

**Tindakan 2:** Tunjuk judul **Pindai dengan aplikasi WireGuard** dan petunjuk **Di ponsel: buka WireGuard, tekan +, lalu pilih opsi pindai kode QR.** Di kartu kanan, klik **Salin** dan tunjuk label sesaat **Tersalin**. Jangan tempel isi clipboard. Klik **Unduh .conf**, **JEDA**, lalu di **Save As** tekan `Alt+D`, masukkan `%LOCALAPPDATA%\SismulNet\recording`, dan tekan `Enter`. Isi **File name** dengan `sismulnet-video1.conf` dan klik **Save**. Jika file langsung terunduh, tekan `Ctrl+J` dan klik ikon **Show in folder** di samping unduhan `.conf` terbaru. Di File Explorer aktifkan **View → Show → File name extensions**, pilih file tersebut, tekan `F2`, ketik `sismulnet-video1.conf`, lalu `Enter`. Tekan `Ctrl+X`, lalu `Alt+D`, masukkan `%LOCALAPPDATA%\SismulNet\recording`, tekan `Enter`, dan `Ctrl+V`. Jangan buka file. Di PowerShell privat, jalankan `Set-Clipboard -Value 'SismulNet demo'`. Tutup panel unduhan sebelum melanjutkan rekaman.

**Narasi:**

> Begitu perangkat dibuat, halaman ini muncul sekali. Kalau pakai ponsel, kita bisa scan QR lewat aplikasi WireGuard. Kalau butuh file, klik Unduh .conf. Tombol Salin menyalin isi file yang sama. Saya tutup QR dan teksnya di video karena ada kunci privat. Kalau file terlanjur hilang, cabut perangkat lama dan buat perangkat baru.

**Tindakan 3:** Gulir ke kartu `Laptop Presentasi`; tunjuk badge **Aktif** dan **Belum pernah terdeteksi** jika keduanya sudah terlihat. Gulir kembali sedikit dan klik **Lihat perangkat** di bawah kartu kanan. Jika sudah berpindah ke detail saat jeda, lanjutkan dari kartu status di sana.

**Narasi:**

> Perhatikan dua status di kanan. Aktif berarti peer sudah terpasang di node. Belum pernah terdeteksi berarti perangkatnya belum pernah terlihat melakukan handshake. Selama statusnya masih Menunggu, HTMX memperbarui kartu ini tanpa reload halaman.

**Hasil yang diharapkan:** Detail beralamat `/devices/<id>` dengan nama `Laptop Presentasi` dan tanpa QR atau kotak konfigurasi. Pada node sehat, **Menunggu** bisa lewat sangat cepat. Kartu detail memperlihatkan alur provisioning, **Handshake terakhir**, **Trafik**, **Transfer**, dan **Riwayat status**.

**Tindakan berikutnya:** Biarkan detail terbuka. Buat trafik uji untuk mengisi kartu dan grafik pada langkah berikut.

### 04:25-05:05 Aktivitas nyata tanpa tunnel Windows tambahan

**Halaman:** Detail `Laptop Presentasi` dan PowerShell privat.

**Lokasi:** **Handshake terakhir** dan **Transfer** di tengah kartu detail; status aktivitas di kanan atas kartu.

**Tindakan 1:** **JEDA REKAMAN.** Pastikan provisioning **Aktif**. Jalankan blok berikut di PowerShell biasa. `-u root` memberi hak root hanya di Ubuntu WSL untuk klien uji. Jalankan setup satu kali dan lanjutkan ke `ping` hanya bila setup berhasil.

```powershell
$cfg = Join-Path $env:LOCALAPPDATA 'SismulNet\recording\sismulnet-video1.conf'
if (!(Test-Path -LiteralPath $cfg -PathType Leaf)) { throw 'File konfigurasi demo belum disimpan' }
$cfgWsl = (& wsl.exe -d Ubuntu --exec wslpath -a "$cfg").Trim()
if ($LASTEXITCODE -ne 0 -or !$cfgWsl) { throw 'Lokasi file tidak terbaca dari Ubuntu' }
wsl.exe -d Ubuntu -u root --exec bash /mnt/c/sismul-net/scripts/node/client-test.sh setup "$cfgWsl"
if ($LASTEXITCODE -ne 0) { throw 'Klien uji gagal dibuat' }
wsl.exe -d Ubuntu -u root --exec ip netns exec sismul-client-test ping -c 3 -W 2 10.8.1.1
```

**Tindakan 2:** Setelah muncul `Client namespace ready` dan balasan `bytes from 10.8.1.1`, tunggu sekitar 5 detik. Kembali ke detail, tekan `Ctrl+R`, lalu lanjutkan rekaman setelah **Transfer** menunjukkan data. Jika belum muncul, tunggu 5 detik lagi dan muat ulang sekali. Biarkan klien uji sampai segmen pencabutan.

**Narasi:**

> Tadi saya jalankan klien uji di jaringan terisolasi di Ubuntu. Sekarang ada waktu di Handshake terakhir, dan angka Transfer sudah terisi. Baru aktif muncul karena node baru melihat handshake. Kalau nanti perangkatnya diam, status aktivitas bisa berubah meskipun peer masih terpasang.

**Hasil yang diharapkan:** **Aktif** dan **Baru aktif**, waktu di **Handshake terakhir**, serta **Transfer** lebih dari nol. Jika koneksi tak bisa diuji, tetap rekam detail yang ada dan ganti narasi dengan kalimat berikut.

**Narasi cadangan:**

> Peer-nya sudah terpasang. Untuk rekaman ini saya lewati sambungannya, jadi handshake perangkat ini belum terlihat. Nanti saya tunjukkan hasil koneksi dari uji yang sudah kami jalankan.

**Tindakan berikutnya:** Pindah ke jendela admin, `Ctrl+Home`, klik **Node dan peer** dan cari `Transfer per perangkat` dengan `Ctrl+F`, `Enter`, lalu `Esc`.

### 05:05-06:00 Grafik, drift, dan pemantauan region

**Halaman:** `http://127.0.0.1:8081/admin`.

**Lokasi:** **Transfer per perangkat** dan **Peer di luar pengelolaan** di bawah **Wilayah**. Kartu **Kendala pemasangan dan pencabutan** dan **Aktivitas terbaru** ada lebih bawah.

**Tindakan 1:** Tunjuk nama `Laptop Presentasi` di grafik, batang, dan legenda **diterima node** / **dikirim node**. Jika data kosong, tunjuk teks **Belum ada transfer yang tercatat untuk perangkat terkelola.** dan gunakan kalimat cadangan.

**Narasi:**

> Di grafik ini ada Laptop Presentasi. Batang yang satu menunjukkan data yang diterima node, yang satu lagi data yang dikirim. Kalau ada beberapa perangkat yang punya trafik, admin bisa membandingkan sampai delapan perangkat di sini. Grafiknya diambil dari penghitung byte WireGuard, jadi isi trafiknya tidak dibaca.

**Narasi cadangan untuk grafik kosong:**

> Grafiknya masih kosong karena belum ada perangkat yang punya trafik dan masih terdaftar. Nanti saya tunjukkan angka transfer yang tercatat di laporan uji.

**Tindakan 2:** Tunjuk **Peer di luar pengelolaan**, baris `10.8.1.2/32` dengan badge **Dilindungi**, dan **Permintaan penghapusan** jika terlihat. Jangan tekan **Hapus** pada baris apa pun. Gulir ke **Kendala pemasangan dan pencabutan**. Jika terlihat data akun pribadi atau detail tak dikenal di area yang akan ditangkap, samarkan area itu sebelum melanjutkan rekaman.

**Narasi:**

> Di sebelahnya ada Peer di luar pengelolaan. Itu daftar peer yang ditemukan di WireGuard dan tidak dikelola SismulNet. Biasanya admin bisa minta peer seperti itu dihapus. Khusus alamat .2, statusnya Dilindungi karena dipakai untuk jalur manajemen. Kalau pemasangan perangkat gagal, lihat Kendala pemasangan dan pencabutan di bawah untuk pesan error dan jumlah percobaan. Halaman ini memantau region yang sudah terpasang. Untuk menambah region, kami pakai file konfigurasi deployment.

**Hasil yang diharapkan:** Peer manajemen berlabel **Dilindungi**, tanpa tombol **Hapus** pada baris itu. Jika seluruh proses sedang sehat, **Kendala pemasangan dan pencabutan** menampilkan `Tidak ada kendala pemasangan atau pencabutan.`

**Tindakan berikutnya:** Kembali ke detail `Laptop Presentasi` di jendela pengguna. Tekan `Ctrl+Home` lalu klik **Dasbor** di navbar untuk demonstrasi tampilan sempit.

### 06:00-06:45 Tampilan sempit dan pencabutan akses

**Halaman:** Dasbor `http://127.0.0.1:8081/`, lalu detail `Laptop Presentasi`.

**Lokasi:** Menu hamburger kanan atas pada lebar 390 px. Tabel **Perangkat** dan **Status perangkat** di bawah ringkasan. **Cabut akses** di kiri, di bawah metadata pada halaman detail desktop.

**Tindakan 1:** **JEDA SAAT MENGATUR.** Di dashboard Edge tekan `Ctrl+Shift+I` dan `Ctrl+Shift+M`. Pada toolbar perangkat pilih **Responsive** atau **Dimensions: Responsive**, lalu atur lebar `390` dan tinggi `844`. Rekam hanya area halaman yang disimulasikan, tanpa panel DevTools. Lanjutkan, klik hamburger kanan atas, dan tunjuk tautan **Dasbor**, **Tambah perangkat**, serta dua kolom utama tabel. Jika perekam tidak bisa memotong panel, keluarkan mode perangkat saat jeda dan perkecil lebar jendela Edge sampai hamburger muncul. Setelah cuplikan, **JEDA** untuk kembalikan ukuran desktop dan tutup DevTools.

**Narasi:**

> Kalau layarnya selebar ponsel, menunya pindah ke tombol di kanan atas. Di tabel kita masih bisa lihat ikon, nama perangkat, dan statusnya. Untuk melihat handshake atau transfer, tinggal buka nama perangkatnya.

**Tindakan 2:** Pada tabel desktop klik nama `Laptop Presentasi` di kolom **Perangkat**. Di halaman detail klik **Cabut akses**. Pada dialog `Cabut akses Laptop Presentasi? Perangkat ini akan kehilangan akses VPN.` klik **OK**. Tunggu maksimal 15 detik di halaman yang sama.

**Narasi:**

> Sekarang saya cabut aksesnya. Klik Cabut akses, lalu OK. Kalau terlihat Sedang dicabut, berarti node masih mengerjakannya. Begitu peer sudah dihapus, statusnya jadi Dicabut. Kartu berubah sendiri, dan riwayatnya masih bisa dilihat di bawah.

**Hasil yang diharapkan:** HTMX mengganti kartu tanpa memuat ulang halaman. Badge akhir **Dicabut** dan **Peer sudah dihapus** tampil, tombol revoke hilang, dan **Riwayat status** tetap ada. Jika masih **Sedang dicabut**, katakan: “Pencabutan sudah diminta. Saya tunggu konfirmasi dari node sebelum menyatakan aksesnya selesai dicabut.”

**Tindakan berikutnya:** Pindah ke jendela admin. Tekan `Ctrl+Home` lalu klik **Log audit** di navbar.

### 06:45-07:35 Audit dan penonaktifan akun demo

**Halaman:** `http://127.0.0.1:8081/admin/audit`, kemudian `http://127.0.0.1:8081/admin/users`.

**Lokasi:** Tabel **Log audit** di bawah judul. **Pengguna** ada di navbar. Tombol **Nonaktifkan** berada di ujung kanan baris akun yang aktif.

**Tindakan 1:** Tunjuk kolom **Waktu**, **Pelaku**, **Kejadian**, dan **Perangkat**. Cari `Laptop Presentasi` dengan `Ctrl+F` jika barisnya turun, lalu tutup pencarian dengan `Esc`. Tunjuk **Aktif**, **Sedang dicabut**, dan **Dicabut** sesuai event yang muncul.

**Narasi:**

> Saya cari Laptop Presentasi di Log audit. Di tabel ini bisa kelihatan siapa yang bertindak, jamnya, dan perubahan yang terjadi. Untuk perangkat tadi ada catatan saat dibuat, saat dipasang, sampai saat dicabut. Isi trafik dan konfigurasi privat tidak dicatat di sini.

**Tindakan 2:** Tekan `Ctrl+Home`, klik **Pengguna**, lalu cari email demo Video 1 yang Anda catat dengan `Ctrl+F`, `Enter`, `Esc`. Pada baris akun itu saja, klik **Nonaktifkan**, lalu **OK** pada `Nonaktifkan akun ini dan cabut akses perangkatnya?`. Tunjuk badge **Nonaktif**. Kembali ke jendela pengguna, tekan `Ctrl+L`, buka `http://127.0.0.1:8081/`, dan tunjuk **Masuk ke SismulNet** untuk memperlihatkan sesi pengguna berakhir.

**Narasi:**

> Saya nonaktifkan akun demo ini dari menu Pengguna. Kalau akun masih punya perangkat aktif, akses perangkatnya ikut dijadwalkan untuk dicabut. Saat saya buka lagi dashboard pengguna, browser minta login karena sesinya sudah berakhir. Riwayat akun tadi masih ada.

**Hasil yang diharapkan:** Akun demo berstatus **Nonaktif** dan tombol pada baris berubah jadi **Aktifkan kembali**. Admin tetap login.

**Tindakan berikutnya:** Pindah ke jendela PowerShell **Bukti** yang telah disiapkan dan jalankan blok bukti berikut.

### 07:35-08:25 Bukti internet, isolasi, dan pemulihan

**Halaman:** PowerShell **Bukti** di `C:\sismul-net`. Ini hasil verifikasi 27 November 2026 yang tersimpan.

**Lokasi:** Output terminal, diawali baris `PASS`. Gunakan font terminal cukup besar. Jalankan di PowerShell biasa, tanpa hak administrator. Blok ini hanya membaca log yang sudah ada.

**Tindakan 1:** Jalankan blok berikut. Tunjuk hasil `HTTPS`, `NAT`, isolasi `.2`, kegagalan akses setelah revoke, `40/40`, kemudian `19/19`.

```powershell
Set-Location 'C:\sismul-net'
Get-Content .\tmp\final\live-e2e-final.txt | Select-String 'peer isolation:|DNS lookup through tunnel|HTTPS to the Internet|NAT counter increased|IPv6 does not leave|Client transfer:|revoked client can no longer|40/40 checks passed' | ForEach-Object Line
Get-Content .\tmp\final\restart-rehearsal-final2.txt | Select-String 'pending device becomes active|revoking device becomes revoked|state persisted|19/19 checks passed' | ForEach-Object Line
```

**Narasi:**

> Ini hasil tes yang kami jalankan sebelumnya. Ada 40 cek dan semuanya lulus. DNS dan HTTPS berhasil lewat WireGuard. Klien menerima sekitar 2,1 megabita dan penghitung NAT di node naik. Dari klien itu kami juga mencoba mengakses peer manajemen dan jaringan privat. Keduanya diblokir. Setelah peer dicabut, gateway dan internet lewat tunnel sudah tidak bisa dijangkau. Di tes pemulihan, 19 dari 19 cek lulus. Permintaan yang belum selesai tetap ada di PostgreSQL dan diproses lagi begitu node hidup.

**Hasil yang diharapkan:** Keluaran berakhir dengan `19/19 checks passed`. Jika file log tidak tersedia, buka [FINAL_VERIFICATION.md](FINAL_VERIFICATION.md) yang sudah disiapkan di penampil Markdown. Cari `Live end-to-end`, tunjuk `40/40` dan blok PASS, lalu cari `Restart-recovery rehearsal` dan tunjuk `19/19`. Jangan jalankan ulang uji penuh atau restart WSL untuk cuplikan ini.

**Tindakan berikutnya:** Kembali ke jendela admin, klik **Node dan peer** di navbar dan berhenti di **Topologi** / **Wilayah**.

### 08:25-09:10 Progres dan rencana menuju hasil akhir

**Halaman:** `http://127.0.0.1:8081/admin`, lalu [DEPLOYMENT.md](DEPLOYMENT.md) di penampil Markdown.

**Lokasi:** **Topologi** dan **Wilayah**. Di dokumen, bagian **1. Regional node** dan **2. Control-plane VPS (Linux)**.

**Tindakan 1:** Tunjuk satu node `local-1`. Pindah ke tab dokumen yang sudah disiapkan, tekan `Ctrl+F`, ketik `Region subnets`, `Enter`, `Esc`. Tunjuk tiga subnet rencana dan gulir sampai judul **Control-plane VPS (Linux)** muncul. Biarkan file konfigurasi lokal, kunci, dan akun tetap di luar layar.

**Narasi:**

> Yang berjalan sekarang baru node lokal di WSL2. VPS di Singapura, Frankfurt, dan Virginia, serta VPS untuk control plane, masih perlu disiapkan. File konfigurasi region dan subnetnya sudah ada. Kami juga sudah menguji dua region secara lokal untuk memastikan masalah di satu region tidak ikut menghambat region yang lain. Kalau server sudah tersedia, kami akan daftarkan tiap node dan coba koneksi ke masing-masing. Untuk webnya, sekarang masih HTTP lokal. Setelah dapat domain, kami akan pasang HTTPS dengan Caddy dan coba akses dari ponsel.

**Hasil yang diharapkan:** Dokumen memperlihatkan konfigurasi rencana. Singapura, Frankfurt, dan Virginia tidak muncul sebagai node aktif di aplikasi. Jika ada region uji di lingkungan berbeda, badge **Simulasi · FakeDriver** berarti region itu tidak dapat menerima tunnel sungguhan.

**Tindakan berikutnya:** Kembali ke Edge dan klik **Tentang** di navbar atas.

### 09:10-09:25 Penutup

**Halaman:** `http://127.0.0.1:8081/about`.

**Lokasi:** Judul di kiri dan kartu **Pengembang** di kanan.

**Tindakan 1:** Tahan tampilan **Tentang**, tanpa membuka menu lain.

**Narasi:**

> Jadi, dari browser kita sudah bisa menambah perangkat, melihat aktivitasnya, dan mencabut aksesnya di node lokal. Berikutnya kami akan mencoba alur yang sama di VPS. Terima kasih.

**Hasil yang diharapkan:** Rekaman berakhir dengan judul aplikasi dan nama kelompok terlihat.

**Tindakan berikutnya:** Hentikan rekaman, lalu ikuti pembersihan di bawah sebelum membuka Video 2.

## Setelah berhenti merekam

1. Di Edge admin, klik **Pengguna** dan cari email demo Video 1. Jika masih **Aktif**, klik **Nonaktifkan** pada barisnya, lalu **OK**. Di **Dasbor** admin, buka `Laptop Presentasi` jika langkah pencabutan belum selesai. Jika tombol **Cabut akses** masih ada, klik tombol itu dan konfirmasi **OK**. Tunggu **Dicabut**.
2. Jika Anda membuat `sismul-client-test` pada menit 04:25, jalankan baris `teardown` berikut di PowerShell privat. Jika klien tidak dibuat, lewati baris pertama. Hapus hanya file Video 1 dan bersihkan clipboard. Tutup jendela InPrivate lama setelahnya. Jendela admin boleh tetap terbuka untuk Video 2.

   ```powershell
   wsl.exe -d Ubuntu -u root --exec bash /mnt/c/sismul-net/scripts/node/client-test.sh teardown
   $cfg = Join-Path $env:LOCALAPPDATA 'SismulNet\recording\sismulnet-video1.conf'
   if (Test-Path -LiteralPath $cfg) { Remove-Item -LiteralPath $cfg }
   Set-Clipboard -Value 'SismulNet demo'
   ```
