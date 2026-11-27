# Video 2 — Tutorial Penggunaan SismulNet

**Durasi target** 6 menit 55 detik setelah jeda dipotong. Baca hanya bagian **Narasi**. Gunakan `video2.user@sismulnet.local` (role `user`, nama `Demo Tutorial`), perangkat `Laptop Tutorial`, dan file `sismulnet-video2.conf`. Siapkan akun, penyimpanan, dan jendela sesuai [Checklist Rekaman](RECORDING_CHECKLIST.md). Tutorial memakai konfigurasi perangkat yang sama dari pendaftaran sampai uji pencabutan, melalui klien WireGuard terisolasi di Ubuntu WSL. Jendela Edge biasa untuk admin sudah login, sedangkan Edge InPrivate untuk pengguna masih kosong.

### 00:00–00:40 — Jalankan SismulNet dan buka browser

**Halaman:** PowerShell baru, lalu Edge InPrivate `http://127.0.0.1:8081/`.

**Lokasi:** Prompt PowerShell, lalu bilah alamat Edge.

**Tindakan 1:** Jalankan dua baris ini dari PowerShell biasa. Prasyaratnya layanan PostgreSQL dan tunnel manajemen `sismul-local` sudah `Running`. Mulai rekam setelah mengecek output aman. Jika peluncur perlu lebih lama, potong waktu tunggu dari video.

```powershell
Set-Location 'C:\sismul-net'
.\scripts\windows\Start-Demo.ps1
```

**Narasi:**

> Di tutorial ini kita akan memasang satu perangkat, mengecek koneksinya, lalu mencabut aksesnya. Buka PowerShell, masuk ke folder SismulNet, lalu jalankan Start-Demo. Setelah muncul Demo ready, buka alamat 127.0.0.1 port 8081 di browser.

**Tindakan 2:** Di Edge InPrivate tekan `Ctrl+L`, ketik `http://127.0.0.1:8081/`, tekan `Enter`.

**Hasil yang diharapkan:** Terminal menampilkan `PASS: http://127.0.0.1:8081 operational` dan `Demo ready.` Browser mengalihkan pengguna yang belum masuk ke `/login`.

**Tindakan berikutnya:** Pada halaman login, klik bidang **Email** di kartu tengah. Jika launcher gagal, jalankan pemeriksaan di checklist saat jeda. Untuk cuplikan startup cadangan, jalankan `Get-Content C:\sismul-net\tmp\final\launcher-final.log | Select-String 'PASS:|Demo ready'` di PowerShell biasa. Katakan, “Ini hasil startup yang tersimpan dari pengujian tanggal 27 November 2026.” Lanjutkan ke login jika web bisa dibuka.

### 00:40–01:25 — Login dan baca dashboard

**Halaman:** `http://127.0.0.1:8081/login`, lalu `http://127.0.0.1:8081/`.

**Lokasi:** **Email**, **Password**, tombol biru **Sign in** di tengah. Setelah login, **My devices** di kiri atas dan **+ Add device** di kanannya.

**Tindakan 1:** Isi **Email** dengan `video2.user@sismulnet.local`. **JEDA REKAMAN**, isi **Password** dengan kata sandi akun demo, klik **Sign in** di bawahnya dan tutup prompt simpan kata sandi jika muncul. Lanjutkan setelah dashboard terbuka.

**Narasi:**

> Masuk dengan email dan kata sandi akun yang diberikan admin. Setelah login, My devices berisi perangkat milik akun ini. Di atas ada ringkasan perangkat aktif dan permintaan yang masih pending. Menu Dashboard kembali ke halaman ini, Add device membuka form, dan nama akun di sebelah kanan membuka pengaturan kata sandi.

**Tindakan 2:** Tunjuk **No devices yet** dan gulir sedikit ke **Regions**. Tunjuk kartu **Local WSL2 prototype**. Tekan `Ctrl+Home` dan klik **+ Add device**.

**Hasil yang diharapkan:** Akun demo baru memiliki tabel kosong. Kartu `local-1` menampilkan **Internet egress** dan `operational`. Navbar pengguna hanya memuat menu yang sesuai perannya.

**Tindakan berikutnya:** Isi form **Add device** mulai dari kotak paling atas.

### 01:25–02:10 — Isi form perangkat

**Halaman:** `http://127.0.0.1:8081/devices/new`.

**Lokasi:** **Device name** di bagian atas form. Di bawahnya berturut-turut **Device type**, **Region**, **Traffic**, dan tombol **Create device**.

**Tindakan 1:** Ketik `Laptop Tutorial`. Pada **Device type**, klik kartu pertama **Laptop**. Pada **Region**, pilih kartu **Local WSL2 prototype** dengan kode `local-1`. Pada **Traffic**, klik radio **All Internet traffic**.

**Narasi:**

> Saya isi namanya Laptop Tutorial, lalu pilih jenis Laptop supaya ikonnya mudah dikenali. Pilih region Local WSL2 prototype. Untuk uji ini saya pilih All Internet traffic supaya koneksi internet IPv4 dari klien uji keluar lewat node. Pilihan Private network only bisa dipakai kalau hanya membutuhkan rute VPN yang terbatas.

**Tindakan 2:** Arahkan kursor ke tombol biru **Create device** di kiri bawah kartu. Bacakan kalimat berikut, **JEDA**, lalu klik sekali.

**Narasi:**

> Setelah klik Create device, langsung simpan konfigurasi pada halaman berikut. Halaman itu tampil satu kali saja.

**Hasil yang diharapkan:** `http://127.0.0.1:8081/devices` menampilkan **Save this configuration now.** dan QR/config asli. Rekaman tetap dijeda.

**Tindakan berikutnya:** Jangan tekan `Ctrl+R` atau Back. Samarkan QR dan konfigurasi sebelum melanjutkan.

### 02:10–03:05 — Amankan QR dan simpan konfigurasi

**Halaman:** Halaman hasil pembuatan perangkat di `/devices`, lalu detail `/devices/<id>`.

**Lokasi:** **Scan with the WireGuard app** di kartu kiri. **Configuration file**, **Download .conf**, **Copy**, dan **I saved it — view device** di kartu kanan pada desktop.

**Tindakan 1 — MASIH JEDA:** Tekan `Ctrl+Shift+J` untuk membuka **Console** Edge. Jalankan baris ini, dengan mengetik manual jika penempelan diblokir. Tekan `Enter`, tutup DevTools dengan `F12`, dan pastikan QR maupun isi konfigurasi sama-sama kosong dari area tangkapan.

```javascript
document.querySelector('.sn-qr')?.style.setProperty('visibility','hidden'); document.querySelector('#client-config').style.setProperty('visibility','hidden');
```

**Tindakan 2:** Lanjutkan rekaman dengan kedua judul kartu dan tombol terlihat. Tunjuk petunjuk **Mobile: WireGuard app → + → Scan from QR code.** Klik **Download .conf**, **JEDA**, lalu di **Save As** tekan `Alt+D`, masukkan `%LOCALAPPDATA%\SismulNet\recording`, dan tekan `Enter`. Isi **File name** dengan `sismulnet-video2.conf` dan klik **Save**. Jika unduhan langsung selesai tanpa dialog, ikuti langkah **Show in folder** pada checklist saat jeda. Tutup panel unduhan dan lanjutkan. Tunjuk tombol **Copy** tanpa menyalin lagi pada video ini.

**Narasi:**

> Untuk ponsel yang dapat mencapai endpoint, buka aplikasi WireGuard, tekan tombol tambah, lalu pilih Scan from QR code. QR saya tutup karena isinya termasuk kunci privat. Untuk tutorial di laptop ini saya pilih Download .conf, lalu memakai file yang sama di klien uji Ubuntu. Tombol Copy juga menyalin konfigurasi, jadi jangan tempel isinya ke chat atau rekaman.

**Tindakan 3:** Klik **I saved it — view device**. Jika penyamaran gagal, simpan file dan klik tautan ini saat rekaman masih dijeda, lalu baca narasi di halaman detail. Pada detail, tunggu badge `active` sampai 15 detik. Saat perangkat masih `pending`, biarkan kartu memperbarui diri tanpa refresh.

**Hasil yang diharapkan:** Detail menampilkan `Laptop Tutorial`, provisioning `active`, dan aktivitas `never seen` sebelum klien menyambung. Tidak ada unduh ulang pada detail.

**Tindakan berikutnya:** Pertahankan detail terbuka. Pindah ke PowerShell untuk uji sambungan. Jika konfigurasi hilang, cabut perangkat tersebut, ulangi dengan nama `Laptop Tutorial Ulang`, dan gunakan nama file contoh yang sama setelah memastikan file lama tersingkir.

### 03:05–04:05 — Impor konfigurasi dan uji koneksi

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

> Script ini memuat file ke antarmuka WireGuard di lingkungan jaringan terisolasi di Ubuntu. Kunci privat tidak dicetak. Tunnel manajemen Windows tetap berjalan. Kita cek apakah klien menjangkau gateway, melakukan handshake, dan berhasil mengirim DNS serta HTTPS melalui tunnel.

**Tindakan 2:** Tunjuk `Client namespace ready`, `PASS ping VPN gateway`, `PASS recent handshake on node for this key`, dan jika muncul, `PASS HTTPS to the Internet through tunnel`. Gulir pada terminal bila baris pertama sudah lewat. Biarkan klien berjalan sampai uji pencabutan.

**Hasil yang diharapkan:** Untuk sambungan lokal yang sehat, gateway menjawab dan handshake tercatat. Dengan akses internet saat pengambilan, cek NAT, DNS, dan HTTPS juga lulus. `Client transfer: rx=... tx=...` menampilkan hitungan klien. Bila hanya cek internet yang gagal, pakai hasil gateway dan katakan, “Gateway dan handshake berhasil. Uji internet pada pengambilan ini belum lulus.”

**Tindakan berikutnya:** Setelah perintah selesai, pindah ke Edge pengguna. Tunggu sekitar 5 detik lalu tekan `Ctrl+R` di halaman detail. Jika setup, ping awal, atau lingkungan untuk klien gagal, lanjutkan jalur cadangan pada bagian setelah 06:55. Jangan aktifkan VPN kedua di Windows.

### 04:05–04:50 — Cek aktivitas dan cabut akses

**Halaman:** Detail `Laptop Tutorial` di `http://127.0.0.1:8081/devices/<id>`.

**Lokasi:** Badge di kanan atas kartu. **Latest handshake**, **Traffic**, dan **Transfer** di tengah. **Revoke device** di kiri bawah data perangkat.

**Tindakan 1:** Tunjuk `active`, `active recently`, waktu **Latest handshake**, dan **Transfer**. Jika masih `never seen` setelah uji berhasil, tunggu 5 detik dan muat ulang detail sekali lagi. Data detail perangkat yang sudah `active` tidak dipoll seperti kartu yang masih `pending`.

**Narasi:**

> Active menunjukkan peer sudah dipasang di node. Active recently muncul ketika node baru melihat handshake. Latest handshake menampilkan waktunya, dan Transfer menampilkan byte yang diterima dan dikirim dari sudut pandang node.

**Tindakan 2:** Klik **Revoke device**. Di dialog `Revoke Laptop Tutorial? It will lose VPN access.` klik **OK**. Jangan tinggalkan halaman hingga `revoked` muncul. Tunggu sekitar 15 detik dan gunakan fallback jika status tertahan.

**Narasi:**

> Untuk menutup akses, klik Revoke device dan konfirmasi. Revoking berarti permintaan sedang diproses. Ketika muncul revoked dan peer removed, node sudah mengonfirmasi penghapusan peer.

**Hasil yang diharapkan:** Kartu berubah tanpa reload. **Revoke device** hilang, **Recorded lifecycle** berakhir pada `revoked`, dan angka transfer serta waktu handshake terakhir tetap terlihat sebagai riwayat. Jangan lanjut ke klaim pencabutan berhasil jika badge masih `revoking`.

**Tindakan berikutnya:** Pindah ke terminal yang tadi dipakai. Biarkan antarmuka klien uji tetap ada sampai pemeriksaan berikut selesai.

### 04:50–05:30 — Buktikan akses sudah berhenti

**Halaman:** PowerShell biasa. `-u root` memberi hak root untuk menjalankan ping dari dalam namespace Ubuntu yang sama.

**Lokasi:** Prompt terminal, lalu baris ringkasan hasil ping.

**Tindakan 1:** Setelah melihat `revoked`, jalankan perintah berikut. Jika ping masih menjawab atau terminal melaporkan namespace tidak ditemukan, jangan gunakan hasilnya sebagai bukti. Periksa detail, pastikan uji awal lulus dari namespace yang sama, dan pakai laporan cadangan bila perlu.

```powershell
wsl.exe -d Ubuntu -u root --exec ip netns exec sismul-client-test ping -c 3 -W 2 10.8.1.1
```

**Narasi:**

> Saya coba gateway yang tadi berhasil dijangkau dari klien yang sama. Kali ini tiga paket tidak mendapat balasan. Itu membuktikan akses klien uji ke gateway sudah terputus setelah peer dicabut.

**Hasil yang diharapkan:** `3 packets transmitted, 0 received, 100% packet loss`. Jika alamat masih menjawab, jeda dan cek bahwa perangkat yang dicabut adalah `Laptop Tutorial`; jangan membersihkan namespace untuk membuat uji terlihat berhasil.

**Tindakan 2 — JEDA REKAMAN:** Setelah uji selesai, bersihkan hanya klien demo dan file yang barusan diunduh. Jalankan dari PowerShell biasa. Jika klien tidak pernah dibuat pada jalur cadangan, lewati baris `teardown`.

```powershell
wsl.exe -d Ubuntu -u root --exec bash /mnt/c/sismul-net/scripts/node/client-test.sh teardown
$cfg = Join-Path $env:LOCALAPPDATA 'SismulNet\recording\sismulnet-video2.conf'
if (Test-Path -LiteralPath $cfg) { Remove-Item -LiteralPath $cfg }
Set-Clipboard -Value 'SismulNet demo'
```

**Tindakan berikutnya:** Saat terminal menampilkan `Client test removed.`, kembali ke jendela Edge pengguna dan lanjutkan rekaman. Klik **Sign out** di kanan atas.

### 05:30–06:30 — Admin mengecek kejadian dan kesehatan node

**Halaman:** Setelah logout pengguna, jendela Edge biasa di `http://127.0.0.1:8081/admin/audit`, lalu `/admin` dan `/admin/users`.

**Lokasi:** **Sign out** di kanan atas jendela pengguna. Di jendela admin, **Audit log**, **Nodes & drift**, dan **Users** berada di navbar.

**Tindakan 1:** Tahan halaman login pengguna sesaat setelah klik **Sign out**. Pindah ke jendela admin dan klik **Audit log**. Cari `Laptop Tutorial` dengan `Ctrl+F`, `Enter`, `Esc`, lalu tunjuk baris `revoked` untuk perangkat tersebut.

**Narasi:**

> Setelah pekerjaan selesai, pengguna bisa keluar lewat Sign out. Saya pindah ke akun admin untuk memeriksa pencabutannya. Di Audit log, cari nama perangkat. Baris revoked mencatat bahwa pencabutan sudah dikonfirmasi.

**Tindakan 2:** Tekan `Ctrl+Home` dan klik **Nodes & drift**. Tunjuk **Nodes operational** dan `local-1` pada grafik topologi. Lalu klik **Users** di navbar, tekan `Ctrl+F`, ketik `video2.user@sismulnet.local`, lalu `Enter` dan `Esc`. Pada baris itu saja, klik **Deactivate**, kemudian **OK** pada `Deactivate this account and revoke its devices?`. Jika ada akun atau rincian pribadi di layar, samarkan area itu saat jeda.

**Narasi:**

> Di Nodes & drift, admin bisa mengecek apakah node lokal masih operational. Di Users, saya nonaktifkan akun khusus tutorial ini. Akun demo berhenti dipakai dan riwayat perangkatnya tetap ada.

**Hasil yang diharapkan:** Admin tetap masuk. `Demo Tutorial` muncul sebagai **deactivated** dengan tombol **Reactivate**. Grafik transfer dapat kosong setelah perangkat dicabut. Riwayat perangkat yang dicabut tetap dapat dibuka dari audit.

**Tindakan berikutnya:** Tekan `Ctrl+Home` dan arahkan kursor ke **Sign out** di ujung kanan navbar admin.

### 06:30–06:55 — Sign out dan penutup

**Halaman:** Jendela admin `/admin/users`, lalu `http://127.0.0.1:8081/login`.

**Lokasi:** Tombol **Sign out** di kanan atas, di samping badge `admin`.

**Tindakan 1:** Klik **Sign out**. Tahan halaman **Sign in to SismulNet** hingga narasi selesai.

**Narasi:**

> Terakhir, keluar dari akun admin. Itu tadi alurnya, mulai dari menambah perangkat, menyimpan konfigurasi, memeriksa koneksi, sampai mencabut akses. Terima kasih sudah mengikuti tutorial ini.

**Hasil yang diharapkan:** Halaman login tampil dengan field kata sandi kosong. Akun dan klien uji sudah dibersihkan sesuai alur.

**Tindakan berikutnya:** Hentikan rekaman dan periksa potongan login, unduhan, QR, serta terminal sebelum ekspor.

## Pengganti bila sambungan langsung gagal

Gunakan bagian ini untuk menggantikan uji terminal pada 03:05 dan 04:50. Jika setelah 15 detik perangkat masih `pending` atau `revoking`, baca status yang terlihat. Beri node sampai sekitar 30 detik lagi saat perekam dijeda, lalu cek **Nodes & drift** sebagai admin. Jangan menekan **Create device** atau **Revoke device** berulang kali.

**Halaman dan lokasi:** PowerShell **Bukti**, di `C:\sismul-net`. Jalankan blok berikut di PowerShell biasa. Ini hanya membaca hasil uji yang tersimpan.

```powershell
Set-Location 'C:\sismul-net'
Get-Content .\tmp\final\live-e2e-final.txt | Select-String 'PASS ping VPN gateway|PASS recent handshake|HTTPS to the Internet|Client transfer:|reconciler confirms removal|revoked client can no longer|40/40 checks passed' | ForEach-Object Line
```

**Tindakan dan hasil:** Tunjuk hasil handshake, transfer dan akses ditolak. Jika file tidak ada, tampilkan bagian **Live end-to-end** di [FINAL_VERIFICATION.md](FINAL_VERIFICATION.md). Untuk memperlihatkan riwayat dari UI, buka `/admin/audit` sebagai admin, cari `E2E laptop` melalui `Ctrl+F`, dan klik tautan nama perangkat pada baris `revoked` jika ada. Tunjuk **Latest handshake**, **Transfer**, dan **Recorded lifecycle**. Perangkat yang baru didaftarkan tetap harus di-revoke jika masih aktif.

**Narasi cadangan sebelum revoke:**

> Koneksi perangkat baru belum bisa saya uji pada pengambilan ini. Ini hasil pengujian lokal yang sudah dilakukan sebelumnya dengan perangkat sekali pakai. Di sana, handshake, DNS, dan HTTPS lewat tunnel berhasil. Saya akan lanjut menunjukkan cara mencabut perangkat yang baru kita buat.

**Narasi cadangan setelah revoke:**

> Hasil pengujian sebelumnya juga menunjukkan bahwa klien kehilangan akses gateway dan internet setelah node menghapus peer. Di halaman saat ini, status perangkat demo bisa dicek lewat badge provisioning.

**Tindakan berikutnya:** Lanjutkan dari 05:30. Jika namespace sempat dibuat untuk demo ini, bersihkan dengan `teardown` setelah pengecekan dan hapus file demo. Jika keadaan node belum pulih, jangan mengklaim pencabutan selesai sampai statusnya `revoked`.
