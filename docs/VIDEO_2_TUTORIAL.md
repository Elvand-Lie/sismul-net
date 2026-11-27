# Video 2: Tutorial Penggunaan SismulNet

**Target durasi** 6 menit 55 detik setelah bagian jeda dipotong. Bacakan bagian **Narasi**. Pakai `video2.user@sismulnet.local` (peran **Pengguna**, nama `Demo Tutorial`), perangkat `Laptop Tutorial`, dan file `sismulnet-video2.conf`. Masuk sebagai admin di Edge biasa sebelum merekam dan buka jendela InPrivate kosong untuk pengguna. Siapkan folder unduhan sesuai [Checklist Rekaman](RECORDING_CHECKLIST.md). Gunakan perangkat dan file yang sama sampai uji pencabutan selesai.

### 00:00-00:40 Jalankan SismulNet dan buka browser

**Halaman:** PowerShell baru, lalu Edge InPrivate `http://127.0.0.1:8081/`.

**Lokasi:** Prompt PowerShell, lalu bilah alamat Edge.

**Tindakan 1:** Jalankan dua baris ini dari PowerShell biasa. Prasyaratnya layanan PostgreSQL dan tunnel manajemen `sismul-local` sudah `Running`. Mulai rekam setelah mengecek output aman. Jika peluncur perlu lebih lama, potong waktu tunggu dari video.

```powershell
Set-Location 'C:\sismul-net'
.\scripts\windows\Start-Demo.ps1
```

**Narasi:**

> Di video ini saya akan menambah perangkat VPN dan mencoba koneksinya. Kita mulai di PowerShell. Masuk ke folder SismulNet, lalu jalankan Start-Demo. Kalau sudah muncul Demo ready, buka 127.0.0.1 port 8081 di browser.

**Tindakan 2:** Di Edge InPrivate tekan `Ctrl+L`, ketik `http://127.0.0.1:8081/`, tekan `Enter`.

**Hasil yang diharapkan:** Terminal menampilkan `PASS: http://127.0.0.1:8081 operational` dan `Demo ready.` Browser mengalihkan pengguna yang belum masuk ke `/login`.

**Tindakan berikutnya:** Pada halaman login, klik bidang **Email** di kartu tengah. Jika launcher gagal, jalankan pemeriksaan di checklist saat jeda. Untuk cuplikan startup cadangan, jalankan `Get-Content C:\sismul-net\tmp\final\launcher-final.log | Select-String 'PASS:|Demo ready'` di PowerShell biasa. Katakan, “Ini hasil startup yang tersimpan dari pengujian tanggal 27 November 2026.” Lanjutkan ke login jika web bisa dibuka.

### 00:40-01:25 Login dan baca dashboard

**Halaman:** `http://127.0.0.1:8081/login`, lalu `http://127.0.0.1:8081/`.

**Lokasi:** **Email**, **Kata sandi**, tombol biru **Masuk** di tengah. Setelah login, **Perangkat saya** di kiri atas dan **+ Tambah perangkat** di kanannya.

**Tindakan 1:** Isi **Email** dengan `video2.user@sismulnet.local`. **JEDA REKAMAN**, isi **Kata sandi** dengan kata sandi akun demo, klik **Masuk** di bawahnya dan tutup prompt simpan kata sandi jika muncul. Lanjutkan setelah dashboard terbuka.

**Narasi:**

> Masukkan email dan kata sandi dari admin. Setelah login kita sampai di Perangkat saya. Saya belum punya perangkat, jadi daftarnya kosong. Nanti perangkat yang aktif dan yang masih Menunggu dihitung di bagian atas. Klik Dasbor untuk balik ke daftar ini, atau klik nama akun di kanan kalau mau ganti kata sandi. Sekarang saya klik Tambah perangkat.

**Tindakan 2:** Tunjuk **Belum ada perangkat** dan gulir sedikit ke **Wilayah**. Tunjuk kartu **Prototipe WSL2 lokal**. Tekan `Ctrl+Home` dan klik **+ Tambah perangkat**.

**Hasil yang diharapkan:** Akun demo baru memiliki tabel kosong. Kartu `local-1` menampilkan **Akses internet** dan **Beroperasi**. Navbar pengguna hanya memuat menu yang sesuai perannya.

**Tindakan berikutnya:** Isi form **Tambah perangkat** mulai dari kotak paling atas.

### 01:25-02:10 Isi form perangkat

**Halaman:** `http://127.0.0.1:8081/devices/new`.

**Lokasi:** **Nama perangkat** di bagian atas form. Di bawahnya berturut-turut **Jenis perangkat**, **Wilayah**, **Trafik**, dan tombol **Buat perangkat**.

**Tindakan 1:** Ketik `Laptop Tutorial`. Pada **Jenis perangkat**, klik kartu pertama **Laptop**. Pada **Wilayah**, pilih kartu **Prototipe WSL2 lokal** dengan kode `local-1`. Pada **Trafik**, klik radio **Seluruh trafik internet**.

**Narasi:**

> Saya isi Laptop Tutorial dan pilih jenis Laptop. Di sini region yang tersedia adalah Prototipe WSL2 lokal. Saya pilih Seluruh trafik internet supaya trafik internet IPv4 dari klien uji lewat node ini. Kalau cuma butuh rute VPN privat, pilih Hanya jaringan privat.

**Tindakan 2:** Arahkan kursor ke tombol biru **Buat perangkat** di kiri bawah kartu. Bacakan kalimat berikut, **JEDA**, lalu klik sekali.

**Narasi:**

> Klik Buat perangkat. Siapkan tempat menyimpan file karena konfigurasinya cuma ditampilkan sekali.

**Hasil yang diharapkan:** `http://127.0.0.1:8081/devices` menampilkan **Simpan konfigurasi ini sekarang.** dan QR/config asli. Rekaman tetap dijeda.

**Tindakan berikutnya:** Jangan tekan `Ctrl+R` atau Back. Samarkan QR dan konfigurasi sebelum melanjutkan.

### 02:10-03:05 Amankan QR dan simpan konfigurasi

**Halaman:** Halaman hasil pembuatan perangkat di `/devices`, lalu detail `/devices/<id>`.

**Lokasi:** **Pindai dengan aplikasi WireGuard** di kartu kiri. **File konfigurasi**, **Unduh .conf**, **Salin**, dan **Lihat perangkat** di kartu kanan pada desktop.

**Tindakan 1:** **MASIH JEDA.** Tekan `Ctrl+Shift+J` untuk membuka **Console** Edge. Jalankan baris ini, dengan mengetik manual jika penempelan diblokir. Tekan `Enter`, tutup DevTools dengan `F12`, dan pastikan QR maupun isi konfigurasi sama-sama kosong dari area tangkapan.

```javascript
document.querySelector('.sn-qr')?.style.setProperty('visibility','hidden'); document.querySelector('#client-config').style.setProperty('visibility','hidden');
```

**Tindakan 2:** Lanjutkan rekaman dengan kedua judul kartu dan tombol terlihat. Tunjuk petunjuk **Di ponsel: buka WireGuard, tekan +, lalu pilih opsi pindai kode QR.** Klik **Unduh .conf**, **JEDA**, lalu di **Save As** tekan `Alt+D`, masukkan `%LOCALAPPDATA%\SismulNet\recording`, dan tekan `Enter`. Isi **File name** dengan `sismulnet-video2.conf` dan klik **Save**. Jika unduhan langsung selesai tanpa dialog, ikuti langkah **Show in folder** pada checklist saat jeda. Tutup panel unduhan dan lanjutkan. Tunjuk tombol **Salin** tanpa menyalin lagi pada video ini.

**Narasi:**

> Kalau ponselnya bisa menjangkau server VPN, buka WireGuard, tekan tombol tambah, lalu pilih Scan from QR code. Di video ini QR saya tutup karena memuat kunci privat. Di laptop, saya klik Unduh .conf dan simpan filenya untuk klien uji. Tombol Salin menyalin konfigurasi yang sama. Isinya perlu disimpan privat.

**Tindakan 3:** Klik **Lihat perangkat**. Jika penyamaran gagal, simpan file dan klik tautan ini saat rekaman masih dijeda, lalu baca narasi di halaman detail. Pada detail, tunggu badge **Aktif** sampai 15 detik. Saat perangkat masih **Menunggu**, biarkan kartu memperbarui diri tanpa refresh.

**Hasil yang diharapkan:** Detail menampilkan `Laptop Tutorial`, provisioning **Aktif**, dan aktivitas **Belum pernah terdeteksi** sebelum klien menyambung. Tidak ada unduh ulang pada detail.

**Tindakan berikutnya:** Pertahankan detail terbuka. Pindah ke PowerShell untuk uji sambungan. Jika konfigurasi hilang, cabut perangkat tersebut, ulangi dengan nama `Laptop Tutorial Ulang`, dan gunakan nama file contoh yang sama setelah memastikan file lama tersingkir.

### 03:05-04:05 Impor konfigurasi dan uji koneksi

**Halaman:** PowerShell di Windows, lalu detail `Laptop Tutorial`.

**Lokasi:** Prompt PowerShell dan kartu detail di browser.

**Tindakan 1:** Jalankan blok berikut di PowerShell biasa. Perintah `-u root` berlaku di Ubuntu WSL untuk membuat antarmuka dan namespace klien uji. Namespace ini harus kosong sebelum mulai. Saat menjalankan blok, rekam hanya output terminal yang aman atau potong waktu tunggu.

```powershell
$cfg = Join-Path $env:LOCALAPPDATA 'SismulNet\recording\sismulnet-video2.conf'
if (!(Test-Path -LiteralPath $cfg -PathType Leaf)) { throw 'File konfigurasi demo belum disimpan' }
$cfgWsl = (& wsl.exe -d Ubuntu --exec wslpath -a "$cfg").Trim()
if ($LASTEXITCODE -ne 0 -or !$cfgWsl) { throw 'Lokasi file tidak terbaca dari Ubuntu' }
wsl.exe -d Ubuntu -u root --exec bash /mnt/c/sismul-net/scripts/node/client-test.sh setup "$cfgWsl"
if ($LASTEXITCODE -ne 0) { throw 'Klien uji gagal dibuat' }
wsl.exe -d Ubuntu -u root --exec bash /mnt/c/sismul-net/scripts/node/client-test.sh check
```

**Narasi:**

> Sekarang saya pakai file yang tadi diunduh. Perintah pertama menyiapkan klien WireGuard di jaringan terisolasi di Ubuntu. Tunnel manajemen di Windows tetap jalan. Perintah berikutnya mengecek apakah gateway menjawab, handshake tercatat, dan DNS serta HTTPS berhasil lewat tunnel.

**Tindakan 2:** Tunjuk `Client namespace ready`, `PASS ping VPN gateway`, `PASS recent handshake on node for this key`, dan jika muncul, `PASS HTTPS to the Internet through tunnel`. Gulir pada terminal bila baris pertama sudah lewat. Biarkan klien berjalan sampai uji pencabutan.

**Hasil yang diharapkan:** Untuk sambungan lokal yang sehat, gateway menjawab dan handshake tercatat. Dengan akses internet saat pengambilan, cek NAT, DNS, dan HTTPS juga lulus. `Client transfer: rx=... tx=...` menampilkan hitungan klien. Bila hanya cek internet yang gagal, pakai hasil gateway dan katakan, “Gateway dan handshake berhasil. Uji internet pada pengambilan ini belum lulus.”

**Tindakan berikutnya:** Setelah perintah selesai, pindah ke Edge pengguna. Tunggu sekitar 5 detik lalu tekan `Ctrl+R` di halaman detail. Jika setup, ping awal, atau lingkungan untuk klien gagal, lanjutkan jalur cadangan pada bagian setelah 06:55. Jangan aktifkan VPN kedua di Windows.

### 04:05-04:50 Cek aktivitas dan cabut akses

**Halaman:** Detail `Laptop Tutorial` di `http://127.0.0.1:8081/devices/<id>`.

**Lokasi:** Badge di kanan atas kartu. **Handshake terakhir**, **Trafik**, dan **Transfer** di tengah. **Cabut akses** di kiri bawah data perangkat.

**Tindakan 1:** Tunjuk **Aktif**, **Baru aktif**, waktu **Handshake terakhir**, dan **Transfer**. Jika masih **Belum pernah terdeteksi** setelah uji berhasil, tunggu 5 detik dan muat ulang detail sekali lagi. Data detail perangkat yang sudah **Aktif** tidak dipoll seperti kartu yang masih **Menunggu**.

**Narasi:**

> Saya muat ulang halaman detail. Label Aktif menunjukkan peer sudah terpasang. Di sebelahnya ada Baru aktif karena klien baru saja melakukan handshake. Waktunya ada di Handshake terakhir. Di bawahnya ada Transfer, yaitu jumlah data yang masuk dan keluar dari sisi node.

**Tindakan 2:** Klik **Cabut akses**. Di dialog `Cabut akses Laptop Tutorial? Perangkat ini akan kehilangan akses VPN.` klik **OK**. Jangan tinggalkan halaman hingga **Dicabut** muncul. Tunggu sekitar 15 detik dan gunakan fallback jika status tertahan.

**Narasi:**

> Sekarang saya klik Cabut akses dan tekan OK. Kalau masih Sedang dicabut, tunggu sebentar. Begitu muncul Dicabut dan Peer sudah dihapus, peer-nya sudah dihapus dari node.

**Hasil yang diharapkan:** Kartu berubah tanpa reload. **Cabut akses** hilang, **Riwayat status** berakhir pada **Dicabut**, dan angka transfer serta waktu handshake terakhir tetap terlihat sebagai riwayat. Jangan lanjut ke klaim pencabutan berhasil jika badge masih **Sedang dicabut**.

**Tindakan berikutnya:** Pindah ke terminal yang tadi dipakai. Biarkan antarmuka klien uji tetap ada sampai pemeriksaan berikut selesai.

### 04:50-05:30 Buktikan akses sudah berhenti

**Halaman:** PowerShell biasa. `-u root` memberi hak root untuk menjalankan ping dari dalam namespace Ubuntu yang sama.

**Lokasi:** Prompt terminal, lalu baris ringkasan hasil ping.

**Tindakan 1:** Setelah melihat **Dicabut**, jalankan perintah berikut. Jika ping masih menjawab atau terminal melaporkan namespace tidak ditemukan, jangan gunakan hasilnya sebagai bukti. Periksa detail, pastikan uji awal lulus dari namespace yang sama, dan pakai laporan cadangan bila perlu.

```powershell
wsl.exe -d Ubuntu -u root --exec ip netns exec sismul-client-test ping -c 3 -W 2 10.8.1.1
```

**Narasi:**

> Kita ping lagi dari klien yang sama. Alamatnya juga sama. Tadi ada balasan, sekarang tiga paket semuanya gagal. Jadi setelah peer dicabut, klien ini sudah tidak bisa menjangkau gateway VPN.

**Hasil yang diharapkan:** `3 packets transmitted, 0 received, 100% packet loss`. Jika alamat masih menjawab, jeda dan cek bahwa perangkat yang dicabut adalah `Laptop Tutorial`; jangan membersihkan namespace untuk membuat uji terlihat berhasil.

**Tindakan 2:** **JEDA REKAMAN.** Setelah uji selesai, bersihkan hanya klien demo dan file yang barusan diunduh. Jalankan dari PowerShell biasa. Jika klien tidak pernah dibuat pada jalur cadangan, lewati baris `teardown`.

```powershell
wsl.exe -d Ubuntu -u root --exec bash /mnt/c/sismul-net/scripts/node/client-test.sh teardown
$cfg = Join-Path $env:LOCALAPPDATA 'SismulNet\recording\sismulnet-video2.conf'
if (Test-Path -LiteralPath $cfg) { Remove-Item -LiteralPath $cfg }
Set-Clipboard -Value 'SismulNet demo'
```

**Tindakan berikutnya:** Saat terminal menampilkan `Client test removed.`, kembali ke jendela Edge pengguna dan lanjutkan rekaman. Klik **Keluar** di kanan atas.

### 05:30-06:30 Admin mengecek kejadian dan kesehatan node

**Halaman:** Setelah logout pengguna, jendela Edge biasa di `http://127.0.0.1:8081/admin/audit`, lalu `/admin` dan `/admin/users`.

**Lokasi:** **Keluar** di kanan atas jendela pengguna. Di jendela admin, **Log audit**, **Node dan peer**, dan **Pengguna** berada di navbar.

**Tindakan 1:** Tahan halaman login pengguna sesaat setelah klik **Keluar**. Pindah ke jendela admin dan klik **Log audit**. Cari `Laptop Tutorial` dengan `Ctrl+F`, `Enter`, `Esc`, lalu tunjuk baris **Dicabut** untuk perangkat tersebut.

**Narasi:**

> Saya keluar dari akun pengguna lewat Keluar, lalu pindah ke jendela admin. Di Log audit, saya cari Laptop Tutorial. Ini baris Dicabut dari pencabutan yang barusan kita lakukan.

**Tindakan 2:** Tekan `Ctrl+Home` dan klik **Node dan peer**. Tunjuk **Node beroperasi** dan `local-1` pada grafik topologi. Lalu klik **Pengguna** di navbar, tekan `Ctrl+F`, ketik `video2.user@sismulnet.local`, lalu `Enter` dan `Esc`. Pada baris itu saja, klik **Nonaktifkan**, kemudian **OK** pada `Nonaktifkan akun ini dan cabut akses perangkatnya?`. Jika ada akun atau rincian pribadi di layar, samarkan area itu saat jeda.

**Narasi:**

> Di Node dan peer, local-1 masih beroperasi. Sekarang saya buka menu Pengguna dan nonaktifkan akun Demo Tutorial karena sudah selesai dipakai. Riwayat perangkatnya masih bisa dibuka dari audit.

**Hasil yang diharapkan:** Admin tetap masuk. `Demo Tutorial` muncul sebagai **Nonaktif** dengan tombol **Aktifkan kembali**. Grafik transfer dapat kosong setelah perangkat dicabut. Riwayat perangkat yang dicabut tetap dapat dibuka dari audit.

**Tindakan berikutnya:** Tekan `Ctrl+Home` dan arahkan kursor ke **Keluar** di ujung kanan navbar admin.

### 06:30-06:55 Keluar dan penutup

**Halaman:** Jendela admin `/admin/users`, lalu `http://127.0.0.1:8081/login`.

**Lokasi:** Tombol **Keluar** di kanan atas, di samping badge **Admin**.

**Tindakan 1:** Klik **Keluar**. Tahan halaman **Masuk ke SismulNet** hingga narasi selesai.

**Narasi:**

> Terakhir, klik Keluar di jendela admin. Tadi kita sudah membuat perangkat, mencoba tersambung, dan mengecek bahwa aksesnya berhenti setelah dicabut. Terima kasih.

**Hasil yang diharapkan:** Halaman login tampil dengan field kata sandi kosong. Akun dan klien uji sudah dibersihkan sesuai alur.

**Tindakan berikutnya:** Hentikan rekaman dan periksa potongan login, unduhan, QR, serta terminal sebelum ekspor.

## Pengganti bila sambungan langsung gagal

Gunakan bagian ini untuk menggantikan uji terminal pada 03:05 dan 04:50. Jika setelah 15 detik perangkat masih **Menunggu** atau **Sedang dicabut**, baca status yang terlihat. Beri node sampai sekitar 30 detik lagi saat perekam dijeda, lalu cek **Node dan peer** sebagai admin. Jangan menekan **Buat perangkat** atau **Cabut akses** berulang kali.

**Halaman dan lokasi:** PowerShell **Bukti**, di `C:\sismul-net`. Jalankan blok berikut di PowerShell biasa. Ini hanya membaca hasil uji yang tersimpan.

```powershell
Set-Location 'C:\sismul-net'
Get-Content .\tmp\final\live-e2e-final.txt | Select-String 'PASS ping VPN gateway|PASS recent handshake|HTTPS to the Internet|Client transfer:|reconciler confirms removal|revoked client can no longer|40/40 checks passed' | ForEach-Object Line
```

**Tindakan dan hasil:** Tunjuk hasil handshake, transfer dan akses ditolak. Jika file tidak ada, tampilkan bagian **Live end-to-end** di [FINAL_VERIFICATION.md](FINAL_VERIFICATION.md). Untuk memperlihatkan riwayat dari UI, buka `/admin/audit` sebagai admin, cari `E2E laptop` melalui `Ctrl+F`, dan klik tautan nama perangkat pada baris **Dicabut** jika ada. Tunjuk **Handshake terakhir**, **Transfer**, dan **Riwayat status**. Perangkat yang baru didaftarkan tetap harus di-revoke jika masih aktif.

**Narasi cadangan sebelum revoke:**

> Saya belum berhasil menguji koneksi perangkat yang baru dibuat untuk rekaman ini. Yang di layar adalah hasil tes sebelumnya dari perangkat uji lain. Di tes itu, handshake, DNS, dan HTTPS lewat tunnel berhasil. Sekarang saya tunjukkan cara mencabut perangkat yang baru kita buat.

**Narasi cadangan setelah revoke:**

> Di tes yang sama, gateway dan internet lewat tunnel tidak bisa dijangkau setelah peer dihapus. Untuk perangkat di rekaman ini, kita bisa cek hasil pencabutannya di badge provisioning.

**Tindakan berikutnya:** Lanjutkan dari 05:30. Jika namespace sempat dibuat untuk demo ini, bersihkan dengan `teardown` setelah pengecekan dan hapus file demo. Jika keadaan node belum pulih, jangan mengklaim pencabutan selesai sampai statusnya **Dicabut**.
