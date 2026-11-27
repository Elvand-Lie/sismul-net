# Video 1 — Presentasi Progres SismulNet

**Durasi target** 9 menit 25 detik. Rekam aplikasi langsung di Microsoft Edge. Baca hanya bagian **Narasi**. Waktu di bawah ini adalah waktu video setelah jeda dan pemotongan. Gunakan jendela InPrivate untuk pengguna dan jendela Edge biasa untuk admin. Siapkan kedua jendela, kata sandi demo, penyimpanan `.conf`, dan terminal bukti sesuai [Checklist Rekaman](RECORDING_CHECKLIST.md).

## Sebelum menekan Record

- Jendela pengguna berada di `http://127.0.0.1:8081/about` dan belum login. Jendela admin sudah login di `http://127.0.0.1:8081/admin/users`, dengan halaman digulir ke **Create account**. Beri nama sumber rekaman `Pengguna`, `Admin`, dan `Bukti` jika perekam mendukung pergantian sumber. Tangkap hanya jendela aktif yang telah dipilih.
- Gunakan `video1.user@sismulnet.local`, nama tampilan `Demo Presentasi`, perangkat `Laptop Presentasi`, dan nama file `sismulnet-video1.conf`. Siapkan kata sandi sementara yang sama untuk pembuatan akun dan login. Setel unduhan agar Edge menanyakan lokasi penyimpanan. Terminal privat dan pengelola kata sandi selalu di luar tangkapan.
- Sebelum merekam, pastikan bisa sampai ke detail perangkat dan membuka **Nodes & drift**. Untuk grafik berisi data dari perangkat baru, langkah 04:25 memakai klien uji terisolasi yang sama dengan metode verifikasi proyek. Jika prasyarat koneksi tidak lulus, gunakan ucapan cadangan pada 04:25 dan 05:05 serta bukti tertulis pada 07:35.

### 00:00–00:45 — Pembukaan

**Halaman:** `http://127.0.0.1:8081/about` di jendela pengguna.

**Lokasi:** Judul **SismulNet** di kiri dan kartu **Developers — Kelompok 14 (IT-02)** di kanan pada tampilan desktop.

**Tindakan 1:** Mulai rekaman di bagian paling atas halaman. Arahkan kursor sebentar ke kartu anggota, lalu ke judul aplikasi.

**Narasi:**

> Halo, kami Kelompok 14 dari kelas IT-02, I Made Danur Ari Artha dan Elvand Lie Nababan. Untuk tugas besar Sistem Multimedia, kami membuat SismulNet, aplikasi web untuk mengelola perangkat VPN WireGuard. Saat perangkat dan server bertambah, pengaturan kunci, alamat, dan pencabutan akses jadi sulit dilacak kalau semuanya dikerjakan manual. SismulNet menyatukan pekerjaan itu dalam satu dashboard. Hari ini kami perlihatkan progresnya langsung dari aplikasi.

**Hasil yang diharapkan:** Judul, nama anggota, dan identitas mata kuliah terlihat. Kolom **Dosen supervisor** masih menampilkan placeholder.

**Tindakan berikutnya:** Pindah ke jendela admin. Di bilah navigasi atas klik **Nodes & drift**.

### 00:45–01:40 — Topologi dan node yang berjalan

**Halaman:** `http://127.0.0.1:8081/admin`.

**Lokasi:** Kartu ringkasan di bawah judul **Nodes & drift**, diagram **Topology** di bawahnya, lalu **Regions**.

**Tindakan 1:** Tunjuk kotak **Control plane**, garis putus-putus, lalu kotak `local-1`. Jika kartu region belum terlihat, gulir sedikit ke bawah.

**Narasi:**

> Bagian atas diagram adalah control plane. Aplikasi Go mengurus login, dashboard, dan perubahan perangkat. PostgreSQL menyimpan kondisi yang diinginkan, misalnya perangkat mana yang boleh terhubung. Garis putus-putus menunjukkan jalur pengelolaan lewat SSH terbatas. Kotak local-1 adalah data plane. Di situ WireGuard berjalan di kernel Ubuntu dan trafik perangkat mengalir langsung ke node tersebut.

**Tindakan 2:** Tunjuk kartu **Local WSL2 prototype**, label **Internet egress**, dan nilai **Node**.

**Narasi:**

> Kami memakai Ubuntu di WSL2 supaya alur ini bisa diuji dengan WireGuard sungguhan dari satu laptop. Node lokal ini berstatus operational dan bisa meneruskan trafik IPv4 ke internet. Untuk pengujian ini, control plane berjalan di Windows dan Ubuntu WSL2 menjalankan node VPN.

**Hasil yang diharapkan:** Ringkasan menunjukkan `1/1` **Nodes operational** dan diagram menampilkan satu node `local-1`. Kartu region menggunakan nama **Local WSL2 prototype**.

**Tindakan berikutnya:** Tekan `Ctrl+Home`, lalu klik **Users** di navbar atas. Tekan `Ctrl+End` untuk mencapai kartu terakhir dan gulir sedikit ke atas bila judul kartu terpotong.

### 01:40–02:25 — Buat akun pengguna dan masuk

**Halaman:** Jendela admin `http://127.0.0.1:8081/admin/users`, lalu jendela pengguna `/about` dan `/login`.

**Lokasi:** Kartu **Create account** di bawah tabel akun. Pada halaman About, **Sign in** ada di kanan atas. Form login berada di kartu tengah.

**Tindakan 1:** Isi **Email** dengan `video1.user@sismulnet.local` dan **Display name** dengan `Demo Presentasi`. Di **Role** pilih `user`.

**Narasi:**

> Administrator menyiapkan akun dari menu Users. Saya buat akun demo dengan peran user. Setelah masuk, akun ini hanya bisa membuka perangkatnya sendiri. Menu node, akun, dan audit tersedia untuk administrator.

**Tindakan 2 — JEDA REKAMAN:** Isi **Initial password** dengan kata sandi sementara yang sudah disiapkan, lalu klik **Create account** di bawah form. Abaikan tawaran browser untuk menyimpan kata sandi. Lanjutkan sejenak pada pemberitahuan **Account created**. Cari `video1.user@sismulnet.local` dengan `Ctrl+F`, `Enter`, `Esc`, lalu tunjuk baris `Demo Presentasi` berstatus **active** dan berperan `user`. Pindah ke jendela pengguna yang menampilkan About.

**Tindakan 3:** Klik **Sign in** di kanan atas. Isi **Email** di kartu tengah dengan `video1.user@sismulnet.local`. **JEDA**, masukkan kata sandi di **Password**, klik tombol biru **Sign in** di bawahnya, tutup prompt simpan kata sandi bila ada, lalu lanjutkan saat dashboard tampil.

**Narasi:**

> Pengguna masuk dengan akun yang tadi dibuat. Di atas ada Dashboard, Add device, dan About. Nama akun di kanan membuka pengaturan kata sandi.

**Hasil yang diharapkan:** Admin menerima pemberitahuan **Account created**. Jendela pengguna menampilkan **My devices**, ringkasan perangkat, pesan **No devices yet**, serta kartu **Regions** di bawah tabel.

**Tindakan berikutnya:** Klik tombol biru **+ Add device** di kanan judul **My devices**.

### 02:25–03:15 — Daftarkan perangkat dan pilih region

**Halaman:** `http://127.0.0.1:8081/devices/new`.

**Lokasi:** Form **Add device** di tengah. Urutannya **Device name**, **Device type**, **Region**, **Traffic**, lalu **Create device** di kiri bawah form.

**Tindakan 1:** Ketik `Laptop Presentasi`. Pada **Device type**, klik kartu **Laptop** bergambar laptop, pilihan pertama. Di **Region**, klik **Local WSL2 prototype** dengan badge **Internet egress**. Gulir bila diperlukan dan pilih radio **All Internet traffic** pada **Traffic**.

**Narasi:**

> Saya beri nama Laptop Presentasi. Ikonnya membantu membedakan laptop, ponsel, dan perangkat lain di tabel. Saya pilih region Local WSL2 prototype, lalu All Internet traffic supaya trafik IPv4 perangkat uji keluar lewat node. Aplikasi juga menyediakan Private network only untuk rute VPN yang lebih terbatas.

**Tindakan 2:** Letakkan kursor pada **Create device** dan bacakan kalimat berikut. **JEDA REKAMAN sebelum mengklik** tombolnya karena respons berikut langsung memuat kunci privat dan QR asli. Klik sekali, lalu lanjutkan ke langkah penyamaran.

**Narasi:**

> Saat perangkat dibuat, permintaannya disimpan sebagai pending. Proses rekonsiliasi menyiapkan peer di WireGuard dan mengonfirmasi hasilnya ke aplikasi.

**Hasil yang diharapkan:** Halaman satu kali tampil di `http://127.0.0.1:8081/devices`, dengan peringatan **Save this configuration now.** Jangan muat ulang halaman ini.

**Tindakan berikutnya:** Tetap di halaman hasil dengan perekam dijeda.

### 03:15–04:25 — QR, unduhan, salin, dan status

**Halaman:** Halaman hasil pembuatan di `http://127.0.0.1:8081/devices`.

**Lokasi:** Kartu **Scan with the WireGuard app** di kiri, **Configuration file** di kanan, tombol di bawah kotak teks, kartu status di bawah kedua kartu. Pada jendela sempit, susunannya menjadi vertikal.

**Tindakan 1 — MASIH JEDA:** Tekan `Ctrl+Shift+J` di Edge. Pada **Console**, jalankan baris berikut. Ketik manual jika browser menolak penempelan. Tekan `Enter`, lalu tutup DevTools dengan `F12`. Pastikan gambar QR dan seluruh isi kotak konfigurasi tidak terlihat sebelum melanjutkan rekaman. Kedua judul kartu dan tombol tetap tampil. Jika satu saja masih terlihat, lakukan seluruh **Tindakan 2** dan klik **I saved it — view device** saat dijeda. Bacakan narasi dari halaman detail yang aman.

```javascript
document.querySelector('.sn-qr')?.style.setProperty('visibility','hidden'); document.querySelector('#client-config').style.setProperty('visibility','hidden');
```

**Tindakan 2:** Tunjuk judul **Scan with the WireGuard app** dan petunjuk **Mobile: WireGuard app → + → Scan from QR code.** Di kartu kanan, klik **Copy** dan tunjuk label sesaat **Copied**. Jangan tempel isi clipboard. Klik **Download .conf**, **JEDA**, lalu di **Save As** tekan `Alt+D`, masukkan `%LOCALAPPDATA%\SismulNet\recording`, dan tekan `Enter`. Isi **File name** dengan `sismulnet-video1.conf` dan klik **Save**. Jika unduhan langsung selesai tanpa dialog, ikuti langkah **Show in folder** pada checklist saat jeda. Di terminal privat, jalankan `Set-Clipboard -Value 'SismulNet demo'`. Tutup panel unduhan sebelum melanjutkan rekaman.

**Narasi:**

> Ini halaman konfigurasi yang muncul sekali. QR dipindai dari aplikasi WireGuard di ponsel. File bisa diunduh atau disalin dengan tombol Copy. QR dan isi konfigurasi kami tutup di rekaman karena keduanya membawa kunci privat. Kalau file hilang, pengguna perlu mencabut perangkat lama dan membuat yang baru.

**Tindakan 3:** Gulir ke kartu `Laptop Presentasi`; tunjuk badge `active` dan `never seen` jika keduanya sudah terlihat. Gulir kembali sedikit dan klik **I saved it — view device** di bawah kartu kanan. Jika sudah berpindah ke detail saat jeda, lanjutkan dari kartu status di sana.

**Narasi:**

> Di sini provisioning dan aktivitas ditampilkan terpisah. Active berarti node sudah menerima peer. Never seen berarti node belum melihat handshake dari perangkat itu. Saat pending, HTMX memperbarui kartu ini sendiri, jadi kita bisa menunggu konfirmasi tanpa memuat ulang halaman.

**Hasil yang diharapkan:** Detail beralamat `/devices/<id>` dengan nama `Laptop Presentasi` dan tanpa QR atau kotak konfigurasi. Pada node sehat, `pending` bisa lewat sangat cepat. Kartu detail memperlihatkan alur provisioning, **Latest handshake**, **Traffic**, **Transfer**, dan **Recorded lifecycle**.

**Tindakan berikutnya:** Biarkan detail terbuka. Buat trafik uji untuk mengisi kartu dan grafik pada langkah berikut.

### 04:25–05:05 — Aktivitas nyata tanpa tunnel Windows tambahan

**Halaman:** Detail `Laptop Presentasi` dan PowerShell privat.

**Lokasi:** **Latest handshake** dan **Transfer** di tengah kartu detail; status aktivitas di kanan atas kartu.

**Tindakan 1 — JEDA REKAMAN:** Pastikan provisioning `active`. Jalankan blok berikut di PowerShell biasa. `-u root` memberi hak root hanya di Ubuntu WSL untuk klien uji. Jalankan setup satu kali dan lanjutkan ke `ping` hanya bila setup berhasil.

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

> Klien demo sudah mengirim trafik dari lingkungan uji terisolasi di Ubuntu. Sekarang terlihat waktu handshake terakhir dan jumlah byte yang tercatat di node. Indikator active recently berasal dari handshake tersebut. Indikator ini menunjukkan aktivitas terbaru dan tidak bisa dipakai untuk menyimpulkan apakah perangkat akan terus terhubung.

**Hasil yang diharapkan:** `active` dan `active recently`, waktu di **Latest handshake**, serta **Transfer** lebih dari nol. Jika koneksi tak bisa diuji, tetap rekam detail yang ada dan ganti narasi dengan kalimat berikut.

**Narasi cadangan:**

> Perangkat sudah terpasang. Pada pengambilan ini saya tidak menjalankan klien uji, jadi data aktivitas perangkat baru masih kosong. Untuk melihat hasil handshake dan trafik nyata, nanti saya buka laporan uji end-to-end.

**Tindakan berikutnya:** Pindah ke jendela admin, `Ctrl+Home`, klik **Nodes & drift** dan cari `Transfer per device` dengan `Ctrl+F`, `Enter`, lalu `Esc`.

### 05:05–06:00 — Grafik, drift, dan pemantauan region

**Halaman:** `http://127.0.0.1:8081/admin`.

**Lokasi:** **Transfer per device** dan **Unmanaged drift** di bawah **Regions**. Kartu **Failing provisioning** dan **Recent audit events** ada lebih bawah.

**Tindakan 1:** Tunjuk nama `Laptop Presentasi` di grafik, batang, dan legenda **received by node** / **sent by node**. Jika data kosong, tunjuk teks **No transfer has been observed for managed devices yet.** dan gunakan kalimat cadangan.

**Narasi:**

> Grafik ini merangkum sampai delapan perangkat terkelola yang masih tercatat dan punya trafik. Dua batang menunjukkan byte yang diterima dan dikirim dari sudut pandang node. Ini membantu admin membandingkan penggunaan tanpa perlu membuka satu per satu detail perangkat. Isi trafik tidak diperiksa.

**Narasi cadangan untuk grafik kosong:**

> Grafik ini terisi setelah ada trafik dari perangkat terkelola yang belum dicabut. Saat belum ada perangkat yang memenuhi syarat, panel menjelaskan kenapa grafiknya kosong. Hasil transfer nyata ada di laporan yang akan saya tampilkan.

**Tindakan 2:** Tunjuk **Unmanaged drift**, baris `10.8.1.2/32` dengan badge **protected**, dan **Removal requests** jika terlihat. Jangan tekan **Remove** pada baris apa pun. Gulir ke **Failing provisioning**. Jika terlihat data akun pribadi atau detail tak dikenal di area yang akan ditangkap, samarkan area itu sebelum melanjutkan rekaman.

**Narasi:**

> Drift adalah peer yang ada di WireGuard tetapi tidak dikelola lewat SismulNet. Penghapusan peer seperti itu perlu permintaan admin. Peer .2 dipakai untuk jalur manajemen dan dilindungi. Kalau ada proses provisioning yang gagal, panel di bawah ini menampilkan perangkat, percobaan, dan pesan kesalahannya. Region baru disiapkan melalui konfigurasi deployment, sementara halaman ini dipakai untuk memantau region yang terpasang.

**Hasil yang diharapkan:** Peer manajemen berlabel **protected**, tanpa tombol **Remove** pada baris itu. Jika seluruh proses sedang sehat, **Failing provisioning** menampilkan `Every pending or revoking peer is progressing normally.`

**Tindakan berikutnya:** Kembali ke detail `Laptop Presentasi` di jendela pengguna. Tekan `Ctrl+Home` lalu klik **Dashboard** di navbar untuk demonstrasi tampilan sempit.

### 06:00–06:45 — Tampilan sempit dan pencabutan akses

**Halaman:** Dashboard `http://127.0.0.1:8081/`, lalu detail `Laptop Presentasi`.

**Lokasi:** Menu hamburger kanan atas pada lebar 390 px. Tabel **Device** dan **Provisioning** di bawah ringkasan. **Revoke device** di kiri, di bawah metadata pada halaman detail desktop.

**Tindakan 1 — JEDA SAAT MENGATUR:** Di dashboard Edge tekan `Ctrl+Shift+I` dan `Ctrl+Shift+M`. Pada toolbar perangkat pilih **Responsive** atau **Dimensions: Responsive**, lalu atur lebar `390` dan tinggi `844`. Rekam hanya area halaman yang disimulasikan, tanpa panel DevTools. Lanjutkan, klik hamburger kanan atas, dan tunjuk tautan **Dashboard**, **Add device**, serta dua kolom utama tabel. Jika perekam tidak bisa memotong panel, keluarkan mode perangkat saat jeda dan perkecil lebar jendela Edge sampai hamburger muncul. Setelah cuplikan, **JEDA** untuk kembalikan ukuran desktop dan tutup DevTools.

**Narasi:**

> Di lebar ponsel, navigasi masuk ke menu lipat. Nama perangkat dan status provisioning tetap terbaca, sementara rincian seperti handshake dan transfer bisa dibuka dari nama perangkat. Badge warna, ikon, dan teks membantu kita membaca status dengan cepat.

**Tindakan 2:** Pada tabel desktop klik nama `Laptop Presentasi` di kolom **Device**. Di halaman detail klik **Revoke device**. Pada dialog `Revoke Laptop Presentasi? It will lose VPN access.` klik **OK**. Tunggu maksimal 15 detik di halaman yang sama.

**Narasi:**

> Setelah perangkat tidak diperlukan, klik Revoke device dan konfirmasi. Status berubah ke revoking sementara node memproses permintaannya. Setelah node mengonfirmasi penghapusan peer, kartu berubah ke revoked. Riwayat pada halaman ini tetap tersedia.

**Hasil yang diharapkan:** HTMX mengganti kartu tanpa memuat ulang halaman. Badge akhir **revoked** dan **peer removed** tampil, tombol revoke hilang, dan **Recorded lifecycle** tetap ada. Jika masih `revoking`, katakan: “Pencabutan sudah diminta. Saya tunggu konfirmasi dari node sebelum menyatakan aksesnya selesai dicabut.”

**Tindakan berikutnya:** Pindah ke jendela admin. Tekan `Ctrl+Home` lalu klik **Audit log** di navbar.

### 06:45–07:35 — Audit dan penonaktifan akun demo

**Halaman:** `http://127.0.0.1:8081/admin/audit`, kemudian `http://127.0.0.1:8081/admin/users`.

**Lokasi:** Tabel **Audit log** di bawah judul. **Users** ada di navbar. Tombol **Deactivate** berada di ujung kanan baris akun yang aktif.

**Tindakan 1:** Tunjuk kolom **Time**, **Actor**, **Event**, dan **Device**. Cari `Laptop Presentasi` dengan `Ctrl+F` jika barisnya turun, lalu tutup pencarian dengan `Esc`. Tunjuk `active`, `revoking`, dan `revoked` sesuai event yang muncul.

**Narasi:**

> Dari audit log, admin bisa melihat siapa yang melakukan tindakan, kapan waktunya, dan perangkat mana yang berubah. Pembuatan, penerapan, dan pencabutan tercatat sebagai event yang bisa dilacak. Log ini menyimpan tindakan dan status, tanpa isi trafik atau konfigurasi privat.

**Tindakan 2:** Tekan `Ctrl+Home`, klik **Users**, lalu cari `video1.user@sismulnet.local` dengan `Ctrl+F`, `Enter`, `Esc`. Pada baris akun itu saja, klik **Deactivate**, lalu **OK** pada `Deactivate this account and revoke its devices?`. Tunjuk badge **deactivated**. Kembali ke jendela pengguna, tekan `Ctrl+L`, buka `http://127.0.0.1:8081/`, dan tunjuk **Sign in to SismulNet** untuk memperlihatkan sesi pengguna berakhir.

**Narasi:**

> Saya nonaktifkan akun demo dari baris yang sama. Penonaktifan mengakhiri sesi akun dan menjadwalkan pencabutan perangkatnya yang masih digunakan. Riwayatnya dipertahankan untuk audit.

**Hasil yang diharapkan:** Akun demo berstatus **deactivated** dan tombol pada baris berubah jadi **Reactivate**. Admin tetap login.

**Tindakan berikutnya:** Pindah ke jendela PowerShell **Bukti** yang telah disiapkan dan jalankan blok bukti berikut.

### 07:35–08:25 — Bukti internet, isolasi, dan pemulihan

**Halaman:** PowerShell **Bukti** di `C:\sismul-net`. Ini hasil verifikasi 27 November 2026 yang tersimpan.

**Lokasi:** Output terminal, diawali baris `PASS`. Gunakan font terminal cukup besar. Jalankan di PowerShell biasa, tanpa hak administrator. Blok ini hanya membaca log yang sudah ada.

**Tindakan 1:** Jalankan blok berikut. Tunjuk hasil `HTTPS`, `NAT`, isolasi `.2`, kegagalan akses setelah revoke, `40/40`, kemudian `19/19`.

```powershell
Set-Location 'C:\sismul-net'
Get-Content .\tmp\final\live-e2e-final.txt | Select-String 'peer isolation:|DNS lookup through tunnel|HTTPS to the Internet|NAT counter increased|IPv6 does not leave|Client transfer:|revoked client can no longer|40/40 checks passed' | ForEach-Object Line
Get-Content .\tmp\final\restart-rehearsal-final2.txt | Select-String 'pending device becomes active|revoking device becomes revoked|state persisted|19/19 checks passed' | ForEach-Object Line
```

**Narasi:**

> Ini hasil pengujian yang sudah dijalankan sebelumnya di sistem lokal. Uji end-to-end lulus 40 dari 40 cek. Klien uji melewatkan DNS dan HTTPS melalui WireGuard, dengan sekitar 2,1 megabita diterima klien dan penghitung NAT bertambah. Klien dibatasi dari peer manajemen dan jaringan privat. Setelah peer dicabut, klien kehilangan akses ke gateway dan internet lewat tunnel itu. Uji pemulihan lulus 19 dari 19 cek. Perubahan yang tertunda tetap tersimpan di PostgreSQL dan dilanjutkan begitu node kembali.

**Hasil yang diharapkan:** Keluaran berakhir dengan `19/19 checks passed`. Jika file log tidak tersedia, buka [FINAL_VERIFICATION.md](FINAL_VERIFICATION.md) yang sudah disiapkan di penampil Markdown. Cari `Live end-to-end`, tunjuk `40/40` dan blok PASS, lalu cari `Restart-recovery rehearsal` dan tunjuk `19/19`. Jangan jalankan ulang uji penuh atau restart WSL untuk cuplikan ini.

**Tindakan berikutnya:** Kembali ke jendela admin, klik **Nodes & drift** di navbar dan berhenti di **Topology** / **Regions**.

### 08:25–09:10 — Progres dan rencana menuju hasil akhir

**Halaman:** `http://127.0.0.1:8081/admin`, lalu [DEPLOYMENT.md](DEPLOYMENT.md) di penampil Markdown.

**Lokasi:** **Topology** dan **Regions**. Di dokumen, bagian **1. Regional node** dan **2. Control-plane VPS (Linux)**.

**Tindakan 1:** Tunjuk satu node `local-1`. Pindah ke tab dokumen yang sudah disiapkan, tekan `Ctrl+F`, ketik `Region subnets`, `Enter`, `Esc`. Tunjuk tiga subnet rencana dan gulir sampai judul **Control-plane VPS (Linux)** muncul. Biarkan file konfigurasi lokal, kunci, dan akun tetap di luar layar.

**Narasi:**

> Implementasi lokalnya sudah berjalan. Yang belum dilakukan adalah pemasangan node VPS di Singapura, Frankfurt, dan Virginia, ditambah VPS untuk control plane. Template region sudah ada, setiap region punya subnet sendiri, dan pengujian lokal sudah memeriksa bahwa dua region dapat ditangani secara independen. Begitu infrastrukturnya tersedia, kami akan menyiapkan node, mendaftarkan endpoint dan identitasnya, lalu menguji tunnel dari masing-masing lokasi. Berikutnya, kami perlu domain publik, mengaktifkan HTTPS lewat Caddy, dan menguji akses dari ponsel sungguhan. Saat ini web berjalan lewat HTTP di alamat lokal, dan nama dosen supervisor masih perlu dilengkapi.

**Hasil yang diharapkan:** Dokumen memperlihatkan konfigurasi rencana. Singapura, Frankfurt, dan Virginia tidak muncul sebagai node aktif di aplikasi. Jika ada region uji di lingkungan berbeda, badge **Simulated · FakeDriver** berarti region itu tidak dapat menerima tunnel sungguhan.

**Tindakan berikutnya:** Kembali ke Edge dan klik **About** di navbar atas.

### 09:10–09:25 — Penutup

**Halaman:** `http://127.0.0.1:8081/about`.

**Lokasi:** Judul di kiri dan kartu **Developers — Kelompok 14 (IT-02)** di kanan.

**Tindakan 1:** Tahan tampilan About, tanpa membuka menu lain.

**Narasi:**

> Sampai tahap ini, kami sudah bisa membuat, memantau, dan mencabut akses WireGuard dari satu dashboard. Tahap berikutnya adalah membuktikan alur yang sama di VPS regional. Terima kasih sudah menyimak.

**Hasil yang diharapkan:** Rekaman berakhir dengan judul aplikasi dan nama kelompok terlihat.

**Tindakan berikutnya:** Hentikan rekaman. Lakukan pembersihan Video 1 di checklist sebelum membuka Video 2. Bila koneksi gagal di tengah rekaman, jangan mengganti endpoint atau menyentuh tunnel Windows. Gunakan bukti yang sudah tersedia dan periksa status pencabutan di dashboard sebelum memulai pengambilan berikutnya.
