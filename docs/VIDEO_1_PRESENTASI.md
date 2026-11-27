# Video 1: Presentasi Progres SismulNet

**Target durasi** 9 menit 25 detik setelah bagian jeda dipotong. Rekam aplikasi di Microsoft Edge dan bacakan bagian **Narasi**. Pakai jendela InPrivate untuk pengguna dan jendela Edge biasa untuk admin. Siapkan akun demo, folder `.conf`, dan PowerShell sesuai [Checklist Rekaman](RECORDING_CHECKLIST.md).

## Sebelum menekan Record

- Jendela pengguna berada di `http://127.0.0.1:8081/about` dan belum login. Jendela admin sudah login di `http://127.0.0.1:8081/admin/users`, dengan halaman digulir ke **Create account**. Beri nama sumber rekaman `Pengguna`, `Admin`, dan `Bukti` jika perekam mendukung pergantian sumber. Tangkap hanya jendela aktif yang telah dipilih.
- Gunakan `video1.user@sismulnet.local`, nama tampilan `Demo Presentasi`, perangkat `Laptop Presentasi`, dan nama file `sismulnet-video1.conf`. Siapkan kata sandi sementara yang sama untuk pembuatan akun dan login. Setel unduhan agar Edge menanyakan lokasi penyimpanan. Terminal privat dan pengelola kata sandi selalu di luar tangkapan.
- Sebelum merekam, pastikan bisa sampai ke detail perangkat dan membuka **Nodes & drift**. Untuk grafik berisi data dari perangkat baru, langkah 04:25 memakai klien uji terisolasi yang sama dengan metode verifikasi proyek. Jika prasyarat koneksi tidak lulus, gunakan ucapan cadangan pada 04:25 dan 05:05 serta bukti tertulis pada 07:35.

### 00:00-00:45 Pembukaan

**Halaman:** `http://127.0.0.1:8081/about` di jendela pengguna.

**Lokasi:** Judul **SismulNet** di kiri dan kartu **Developers** di kanan pada tampilan desktop.

**Tindakan 1:** Mulai rekaman di bagian paling atas halaman. Arahkan kursor sebentar ke kartu anggota, lalu ke judul aplikasi.

**Narasi:**

> Halo, kami dari Kelompok 14, kelas IT-02. Anggotanya I Made Danur Ari Artha dan Elvand Lie Nababan. Untuk tugas besar Sistem Multimedia, kami membuat SismulNet. Misalnya kita punya beberapa perangkat yang pakai WireGuard. Kalau semuanya diatur lewat terminal, kita harus ingat perangkat mana pakai alamat yang mana dan akses mana yang sudah dicabut. Lewat SismulNet, kita bisa mengurus semuanya dari browser.

**Hasil yang diharapkan:** Judul, nama anggota, dan identitas mata kuliah terlihat. Kolom **Dosen supervisor** masih menampilkan placeholder.

**Tindakan berikutnya:** Pindah ke jendela admin. Di bilah navigasi atas klik **Nodes & drift**.

### 00:45-01:40 Topologi dan node yang berjalan

**Halaman:** `http://127.0.0.1:8081/admin`.

**Lokasi:** Kartu ringkasan di bawah judul **Nodes & drift**, diagram **Topology** di bawahnya, lalu **Regions**.

**Tindakan 1:** Tunjuk kotak **Control plane**, garis putus-putus, lalu kotak `local-1`. Jika kartu region belum terlihat, gulir sedikit ke bawah.

**Narasi:**

> Di diagram ini, kotak atas adalah control plane. Itu aplikasi Go yang sedang kita buka. Kalau kita menambah perangkat, aplikasinya mencatat di PostgreSQL bahwa perangkat itu boleh masuk. Garis putus-putus ini jalur SSH terbatas yang dipakai aplikasi untuk menerapkan perubahan ke local-1. Kotak bawah itu data plane. WireGuard berjalan di kernel Ubuntu di sana, dan trafik VPN dari perangkat langsung masuk ke node itu.

**Tindakan 2:** Tunjuk kartu **Local WSL2 prototype**, label **Internet egress**, dan nilai **Node**.

**Narasi:**

> Untuk demo ini kami pakai satu laptop. Aplikasi web jalan di Windows, dan Ubuntu di WSL2 menjalankan WireGuard. Jadi kami bisa menguji sambungan yang nyata sebelum punya VPS. Di kartu ini kelihatan bahwa local-1 sedang operational dan bisa meneruskan trafik IPv4 ke internet.

**Hasil yang diharapkan:** Ringkasan menunjukkan `1/1` **Nodes operational** dan diagram menampilkan satu node `local-1`. Kartu region menggunakan nama **Local WSL2 prototype**.

**Tindakan berikutnya:** Tekan `Ctrl+Home`, lalu klik **Users** di navbar atas. Tekan `Ctrl+End` untuk mencapai kartu terakhir dan gulir sedikit ke atas bila judul kartu terpotong.

### 01:40-02:25 Buat akun pengguna dan masuk

**Halaman:** Jendela admin `http://127.0.0.1:8081/admin/users`, lalu jendela pengguna `/about` dan `/login`.

**Lokasi:** Kartu **Create account** di bawah tabel akun. Pada halaman About, **Sign in** ada di kanan atas. Form login berada di kartu tengah.

**Tindakan 1:** Isi **Email** dengan `video1.user@sismulnet.local` dan **Display name** dengan `Demo Presentasi`. Di **Role** pilih `user`.

**Narasi:**

> Saya sedang di menu Users sebagai admin. Saya buat satu akun demo dan pilih role user. Nanti, kalau masuk dengan akun ini, yang bisa dibuka hanya perangkat milik akun itu. Menu seperti Nodes & drift dan Audit log ada di akun admin.

**Tindakan 2:** **JEDA REKAMAN.** Isi **Initial password** dengan kata sandi sementara yang sudah disiapkan, lalu klik **Create account** di bawah form. Abaikan tawaran browser untuk menyimpan kata sandi. Lanjutkan sejenak pada pemberitahuan **Account created**. Cari `video1.user@sismulnet.local` dengan `Ctrl+F`, `Enter`, `Esc`, lalu tunjuk baris `Demo Presentasi` berstatus **active** dan berperan `user`. Pindah ke jendela pengguna yang menampilkan About.

**Tindakan 3:** Klik **Sign in** di kanan atas. Isi **Email** di kartu tengah dengan `video1.user@sismulnet.local`. **JEDA**, masukkan kata sandi di **Password**, klik tombol biru **Sign in** di bawahnya, tutup prompt simpan kata sandi bila ada, lalu lanjutkan saat dashboard tampil.

**Narasi:**

> Saya masuk dengan akun yang baru dibuat. Daftarnya masih kosong. Di atas ada Dashboard, Add device, dan About. Kalau mau ganti kata sandi, klik nama akun di sebelah kanan.

**Hasil yang diharapkan:** Admin menerima pemberitahuan **Account created**. Jendela pengguna menampilkan **My devices**, ringkasan perangkat, pesan **No devices yet**, serta kartu **Regions** di bawah tabel.

**Tindakan berikutnya:** Klik tombol biru **+ Add device** di kanan judul **My devices**.

### 02:25-03:15 Daftarkan perangkat dan pilih region

**Halaman:** `http://127.0.0.1:8081/devices/new`.

**Lokasi:** Form **Add device** di tengah. Urutannya **Device name**, **Device type**, **Region**, **Traffic**, lalu **Create device** di kiri bawah form.

**Tindakan 1:** Ketik `Laptop Presentasi`. Pada **Device type**, klik kartu **Laptop** bergambar laptop, pilihan pertama. Di **Region**, klik **Local WSL2 prototype** dengan badge **Internet egress**. Gulir bila diperlukan dan pilih radio **All Internet traffic** pada **Traffic**.

**Narasi:**

> Saya beri nama Laptop Presentasi dan pilih ikon laptop. Ikon ini nanti ikut muncul di daftar perangkat. Untuk region, saya pilih Local WSL2 prototype. Di bagian Traffic, saya pilih All Internet traffic supaya trafik IPv4 klien uji keluar lewat node itu. Ada juga Private network only kalau yang dibutuhkan cuma rute VPN privat.

**Tindakan 2:** Letakkan kursor pada **Create device** dan bacakan kalimat berikut. **JEDA REKAMAN sebelum mengklik** tombolnya karena respons berikut langsung memuat kunci privat dan QR asli. Klik sekali, lalu lanjutkan ke langkah penyamaran.

**Narasi:**

> Saat saya klik Create device, aplikasi simpan permintaannya sebagai pending di PostgreSQL. Setelah itu reconciler memasang peer di WireGuard dan mengecek apakah peer-nya sudah ada di node.

**Hasil yang diharapkan:** Halaman satu kali tampil di `http://127.0.0.1:8081/devices`, dengan peringatan **Save this configuration now.** Jangan muat ulang halaman ini.

**Tindakan berikutnya:** Tetap di halaman hasil dengan perekam dijeda.

### 03:15-04:25 QR, unduhan, salin, dan status

**Halaman:** Halaman hasil pembuatan di `http://127.0.0.1:8081/devices`.

**Lokasi:** Kartu **Scan with the WireGuard app** di kiri, **Configuration file** di kanan, tombol di bawah kotak teks, kartu status di bawah kedua kartu. Pada jendela sempit, susunannya menjadi vertikal.

**Tindakan 1:** **MASIH JEDA.** Tekan `Ctrl+Shift+J` di Edge. Pada **Console**, jalankan baris berikut. Ketik manual jika browser menolak penempelan. Tekan `Enter`, lalu tutup DevTools dengan `F12`. Pastikan gambar QR dan seluruh isi kotak konfigurasi tidak terlihat sebelum melanjutkan rekaman. Kedua judul kartu dan tombol tetap tampil. Jika satu saja masih terlihat, lakukan seluruh **Tindakan 2** dan klik **View device** saat dijeda. Bacakan narasi dari halaman detail yang aman.

```javascript
document.querySelector('.sn-qr')?.style.setProperty('visibility','hidden'); document.querySelector('#client-config').style.setProperty('visibility','hidden');
```

**Tindakan 2:** Tunjuk judul **Scan with the WireGuard app** dan petunjuk **Mobile: WireGuard app → + → Scan from QR code.** Di kartu kanan, klik **Copy** dan tunjuk label sesaat **Copied**. Jangan tempel isi clipboard. Klik **Download .conf**, **JEDA**, lalu di **Save As** tekan `Alt+D`, masukkan `%LOCALAPPDATA%\SismulNet\recording`, dan tekan `Enter`. Isi **File name** dengan `sismulnet-video1.conf` dan klik **Save**. Jika unduhan langsung selesai tanpa dialog, ikuti langkah **Show in folder** pada checklist saat jeda. Di terminal privat, jalankan `Set-Clipboard -Value 'SismulNet demo'`. Tutup panel unduhan sebelum melanjutkan rekaman.

**Narasi:**

> Begitu perangkat dibuat, halaman ini muncul sekali. Kalau pakai ponsel, kita bisa scan QR lewat aplikasi WireGuard. Kalau butuh file, klik Download .conf. Tombol Copy menyalin isi file yang sama. Saya tutup QR dan teksnya di video karena ada kunci privat. Kalau file terlanjur hilang, cabut perangkat lama dan buat perangkat baru.

**Tindakan 3:** Gulir ke kartu `Laptop Presentasi`; tunjuk badge `active` dan `never seen` jika keduanya sudah terlihat. Gulir kembali sedikit dan klik **View device** di bawah kartu kanan. Jika sudah berpindah ke detail saat jeda, lanjutkan dari kartu status di sana.

**Narasi:**

> Perhatikan dua status di kanan. Active berarti peer sudah terpasang di node. Never seen berarti perangkatnya belum pernah terlihat melakukan handshake. Selama statusnya masih pending, HTMX memperbarui kartu ini tanpa reload halaman.

**Hasil yang diharapkan:** Detail beralamat `/devices/<id>` dengan nama `Laptop Presentasi` dan tanpa QR atau kotak konfigurasi. Pada node sehat, `pending` bisa lewat sangat cepat. Kartu detail memperlihatkan alur provisioning, **Latest handshake**, **Traffic**, **Transfer**, dan **Recorded lifecycle**.

**Tindakan berikutnya:** Biarkan detail terbuka. Buat trafik uji untuk mengisi kartu dan grafik pada langkah berikut.

### 04:25-05:05 Aktivitas nyata tanpa tunnel Windows tambahan

**Halaman:** Detail `Laptop Presentasi` dan PowerShell privat.

**Lokasi:** **Latest handshake** dan **Transfer** di tengah kartu detail; status aktivitas di kanan atas kartu.

**Tindakan 1:** **JEDA REKAMAN.** Pastikan provisioning `active`. Jalankan blok berikut di PowerShell biasa. `-u root` memberi hak root hanya di Ubuntu WSL untuk klien uji. Jalankan setup satu kali dan lanjutkan ke `ping` hanya bila setup berhasil.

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

> Tadi saya jalankan klien uji di jaringan terisolasi di Ubuntu. Sekarang ada waktu di Latest handshake, dan angka Transfer sudah terisi. Active recently muncul karena node baru melihat handshake. Kalau nanti perangkatnya diam, status aktivitas bisa berubah meskipun peer masih terpasang.

**Hasil yang diharapkan:** `active` dan `active recently`, waktu di **Latest handshake**, serta **Transfer** lebih dari nol. Jika koneksi tak bisa diuji, tetap rekam detail yang ada dan ganti narasi dengan kalimat berikut.

**Narasi cadangan:**

> Peer-nya sudah terpasang. Untuk rekaman ini saya lewati sambungannya, jadi handshake perangkat ini belum terlihat. Nanti saya tunjukkan hasil koneksi dari uji yang sudah kami jalankan.

**Tindakan berikutnya:** Pindah ke jendela admin, `Ctrl+Home`, klik **Nodes & drift** dan cari `Transfer per device` dengan `Ctrl+F`, `Enter`, lalu `Esc`.

### 05:05-06:00 Grafik, drift, dan pemantauan region

**Halaman:** `http://127.0.0.1:8081/admin`.

**Lokasi:** **Transfer per device** dan **Unmanaged drift** di bawah **Regions**. Kartu **Failing provisioning** dan **Recent audit events** ada lebih bawah.

**Tindakan 1:** Tunjuk nama `Laptop Presentasi` di grafik, batang, dan legenda **received by node** / **sent by node**. Jika data kosong, tunjuk teks **No transfer has been observed for managed devices yet.** dan gunakan kalimat cadangan.

**Narasi:**

> Di grafik ini ada Laptop Presentasi. Batang yang satu menunjukkan data yang diterima node, yang satu lagi data yang dikirim. Kalau ada beberapa perangkat yang punya trafik, admin bisa membandingkan sampai delapan perangkat di sini. Grafiknya diambil dari penghitung byte WireGuard, jadi isi trafiknya tidak dibaca.

**Narasi cadangan untuk grafik kosong:**

> Grafiknya masih kosong karena belum ada perangkat yang punya trafik dan masih terdaftar. Nanti saya tunjukkan angka transfer yang tercatat di laporan uji.

**Tindakan 2:** Tunjuk **Unmanaged drift**, baris `10.8.1.2/32` dengan badge **protected**, dan **Removal requests** jika terlihat. Jangan tekan **Remove** pada baris apa pun. Gulir ke **Failing provisioning**. Jika terlihat data akun pribadi atau detail tak dikenal di area yang akan ditangkap, samarkan area itu sebelum melanjutkan rekaman.

**Narasi:**

> Di sebelahnya ada Unmanaged drift. Itu daftar peer yang ditemukan di WireGuard dan tidak dikelola SismulNet. Biasanya admin bisa minta peer seperti itu dihapus. Khusus alamat .2, statusnya protected karena dipakai untuk jalur manajemen. Kalau pemasangan perangkat gagal, lihat Failing provisioning di bawah untuk pesan error dan jumlah percobaan. Halaman ini memantau region yang sudah terpasang. Untuk menambah region, kami pakai file konfigurasi deployment.

**Hasil yang diharapkan:** Peer manajemen berlabel **protected**, tanpa tombol **Remove** pada baris itu. Jika seluruh proses sedang sehat, **Failing provisioning** menampilkan `Every pending or revoking peer is progressing normally.`

**Tindakan berikutnya:** Kembali ke detail `Laptop Presentasi` di jendela pengguna. Tekan `Ctrl+Home` lalu klik **Dashboard** di navbar untuk demonstrasi tampilan sempit.

### 06:00-06:45 Tampilan sempit dan pencabutan akses

**Halaman:** Dashboard `http://127.0.0.1:8081/`, lalu detail `Laptop Presentasi`.

**Lokasi:** Menu hamburger kanan atas pada lebar 390 px. Tabel **Device** dan **Provisioning** di bawah ringkasan. **Revoke device** di kiri, di bawah metadata pada halaman detail desktop.

**Tindakan 1:** **JEDA SAAT MENGATUR.** Di dashboard Edge tekan `Ctrl+Shift+I` dan `Ctrl+Shift+M`. Pada toolbar perangkat pilih **Responsive** atau **Dimensions: Responsive**, lalu atur lebar `390` dan tinggi `844`. Rekam hanya area halaman yang disimulasikan, tanpa panel DevTools. Lanjutkan, klik hamburger kanan atas, dan tunjuk tautan **Dashboard**, **Add device**, serta dua kolom utama tabel. Jika perekam tidak bisa memotong panel, keluarkan mode perangkat saat jeda dan perkecil lebar jendela Edge sampai hamburger muncul. Setelah cuplikan, **JEDA** untuk kembalikan ukuran desktop dan tutup DevTools.

**Narasi:**

> Kalau layarnya selebar ponsel, menunya pindah ke tombol di kanan atas. Di tabel kita masih bisa lihat ikon, nama perangkat, dan statusnya. Untuk melihat handshake atau transfer, tinggal buka nama perangkatnya.

**Tindakan 2:** Pada tabel desktop klik nama `Laptop Presentasi` di kolom **Device**. Di halaman detail klik **Revoke device**. Pada dialog `Revoke Laptop Presentasi? It will lose VPN access.` klik **OK**. Tunggu maksimal 15 detik di halaman yang sama.

**Narasi:**

> Sekarang saya cabut aksesnya. Klik Revoke device, lalu OK. Kalau terlihat revoking, berarti node masih mengerjakannya. Begitu peer sudah dihapus, statusnya jadi revoked. Kartu berubah sendiri, dan riwayatnya masih bisa dilihat di bawah.

**Hasil yang diharapkan:** HTMX mengganti kartu tanpa memuat ulang halaman. Badge akhir **revoked** dan **peer removed** tampil, tombol revoke hilang, dan **Recorded lifecycle** tetap ada. Jika masih `revoking`, katakan: “Pencabutan sudah diminta. Saya tunggu konfirmasi dari node sebelum menyatakan aksesnya selesai dicabut.”

**Tindakan berikutnya:** Pindah ke jendela admin. Tekan `Ctrl+Home` lalu klik **Audit log** di navbar.

### 06:45-07:35 Audit dan penonaktifan akun demo

**Halaman:** `http://127.0.0.1:8081/admin/audit`, kemudian `http://127.0.0.1:8081/admin/users`.

**Lokasi:** Tabel **Audit log** di bawah judul. **Users** ada di navbar. Tombol **Deactivate** berada di ujung kanan baris akun yang aktif.

**Tindakan 1:** Tunjuk kolom **Time**, **Actor**, **Event**, dan **Device**. Cari `Laptop Presentasi` dengan `Ctrl+F` jika barisnya turun, lalu tutup pencarian dengan `Esc`. Tunjuk `active`, `revoking`, dan `revoked` sesuai event yang muncul.

**Narasi:**

> Saya cari Laptop Presentasi di Audit log. Di tabel ini bisa kelihatan siapa yang bertindak, jamnya, dan perubahan yang terjadi. Untuk perangkat tadi ada catatan saat dibuat, saat dipasang, sampai saat dicabut. Isi trafik dan konfigurasi privat tidak dicatat di sini.

**Tindakan 2:** Tekan `Ctrl+Home`, klik **Users**, lalu cari `video1.user@sismulnet.local` dengan `Ctrl+F`, `Enter`, `Esc`. Pada baris akun itu saja, klik **Deactivate**, lalu **OK** pada `Deactivate this account and revoke its devices?`. Tunjuk badge **deactivated**. Kembali ke jendela pengguna, tekan `Ctrl+L`, buka `http://127.0.0.1:8081/`, dan tunjuk **Sign in to SismulNet** untuk memperlihatkan sesi pengguna berakhir.

**Narasi:**

> Saya nonaktifkan akun demo ini dari menu Users. Kalau akun masih punya perangkat aktif, akses perangkatnya ikut dijadwalkan untuk dicabut. Saat saya buka lagi dashboard pengguna, browser minta login karena sesinya sudah berakhir. Riwayat akun tadi masih ada.

**Hasil yang diharapkan:** Akun demo berstatus **deactivated** dan tombol pada baris berubah jadi **Reactivate**. Admin tetap login.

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

**Tindakan berikutnya:** Kembali ke jendela admin, klik **Nodes & drift** di navbar dan berhenti di **Topology** / **Regions**.

### 08:25-09:10 Progres dan rencana menuju hasil akhir

**Halaman:** `http://127.0.0.1:8081/admin`, lalu [DEPLOYMENT.md](DEPLOYMENT.md) di penampil Markdown.

**Lokasi:** **Topology** dan **Regions**. Di dokumen, bagian **1. Regional node** dan **2. Control-plane VPS (Linux)**.

**Tindakan 1:** Tunjuk satu node `local-1`. Pindah ke tab dokumen yang sudah disiapkan, tekan `Ctrl+F`, ketik `Region subnets`, `Enter`, `Esc`. Tunjuk tiga subnet rencana dan gulir sampai judul **Control-plane VPS (Linux)** muncul. Biarkan file konfigurasi lokal, kunci, dan akun tetap di luar layar.

**Narasi:**

> Yang berjalan sekarang baru node lokal di WSL2. VPS di Singapura, Frankfurt, dan Virginia, serta VPS untuk control plane, masih perlu disiapkan. File konfigurasi region dan subnetnya sudah ada. Kami juga sudah menguji dua region secara lokal untuk memastikan masalah di satu region tidak ikut menghambat region yang lain. Kalau server sudah tersedia, kami akan daftarkan tiap node dan coba koneksi ke masing-masing. Untuk webnya, sekarang masih HTTP lokal. Setelah dapat domain, kami akan pasang HTTPS dengan Caddy dan coba akses dari ponsel. Nama dosen supervisor di halaman About juga masih perlu diisi.

**Hasil yang diharapkan:** Dokumen memperlihatkan konfigurasi rencana. Singapura, Frankfurt, dan Virginia tidak muncul sebagai node aktif di aplikasi. Jika ada region uji di lingkungan berbeda, badge **Simulated · FakeDriver** berarti region itu tidak dapat menerima tunnel sungguhan.

**Tindakan berikutnya:** Kembali ke Edge dan klik **About** di navbar atas.

### 09:10-09:25 Penutup

**Halaman:** `http://127.0.0.1:8081/about`.

**Lokasi:** Judul di kiri dan kartu **Developers** di kanan.

**Tindakan 1:** Tahan tampilan About, tanpa membuka menu lain.

**Narasi:**

> Jadi, dari browser kita sudah bisa menambah perangkat, melihat aktivitasnya, dan mencabut aksesnya di node lokal. Berikutnya kami akan mencoba alur yang sama di VPS. Terima kasih.

**Hasil yang diharapkan:** Rekaman berakhir dengan judul aplikasi dan nama kelompok terlihat.

**Tindakan berikutnya:** Hentikan rekaman. Lakukan pembersihan Video 1 di checklist sebelum membuka Video 2. Bila koneksi gagal di tengah rekaman, jangan mengganti endpoint atau menyentuh tunnel Windows. Gunakan bukti yang sudah tersedia dan periksa status pencabutan di dashboard sebelum memulai pengambilan berikutnya.
