# Checklist Rekaman SismulNet

**Tenggat pengumpulan** 23:59 WIB. Rekam [Video 1: Presentasi Progres](VIDEO_1_PRESENTASI.md) sekitar 9:25 dan [Video 2: Tutorial Penggunaan](VIDEO_2_TUTORIAL.md) sekitar 6:55. Sisakan waktu untuk memeriksa hasil ekspor dan menyelesaikan unggahan sebelum tenggat.

## 1. Cek aplikasi dan klien uji

- [ ] Laptop tetap menyala dan tersambung daya. Gunakan instalasi yang ada. Hindari perubahan jaringan, restart Docker atau WSL, dan aktivasi tunnel Windows tambahan selama rekaman.
- [ ] Dari **PowerShell biasa**, cek layanan dan siapkan folder unduh privat di luar repo. Periksa bahwa `postgresql-x64-17` dan `WireGuardTunnel$sismul-local` berstatus **Running**. Layanan Ubuntu yang diperlukan adalah `wg-quick@wg0.service`, `sismulnet-firewall.service`, `sismulnet-sshd.service`, dan `sismulnet-manager-sshd.service`; launcher memeriksa keempatnya. Go dibutuhkan bila control plane perlu dibangun saat startup. Python tidak dibutuhkan untuk alur naskah.

```powershell
Set-Location 'C:\sismul-net'
Get-Service postgresql-x64-17,'WireGuardTunnel$sismul-local'
$recordingDir = Join-Path $env:LOCALAPPDATA 'SismulNet\recording'
New-Item -ItemType Directory -Force -Path $recordingDir | Out-Null
```

- [ ] Jika hanya PostgreSQL berhenti, buka **PowerShell sebagai administrator Windows**, jalankan `Start-Service -Name 'postgresql-x64-17'`, lalu tutup jendela tersebut. Jika tunnel asli berhenti, hentikan percobaan rekaman langsung dan tinjau bersama pemilik. Launcher tidak mengaktifkan tunnel Windows.
- [ ] Jalankan startup berikut di **PowerShell biasa** setelah layanan Windows berjalan. Tunggu `PASS: original tunnel`, `PASS: http://127.0.0.1:8081 operational`, dan `Demo ready.` Untuk pengambilan ulang saat aplikasi sudah hidup, perintah ini memakai ulang control plane yang berjalan. Cek tanpa startup dengan `.\scripts\windows\Start-Demo.ps1 -CheckOnly`.

```powershell
Set-Location 'C:\sismul-net'
.\scripts\windows\Start-Demo.ps1
```

- [ ] Buka `http://127.0.0.1:8081/healthz` di tab persiapan. Cari `"database":"ok"`, `"id":"local-1"`, `"state":"operational"`, `"observed":true`, dan `"simulated":false`. Lalu buka `/about` dan periksa bahwa tombolnya bertuliskan **Masuk**. Jika proses web masih memakai build lama, minta persetujuan pemilik, lalu jalankan `.\scripts\windows\Start-Demo.ps1 -RestartApps` sebelum merekam. Untuk rekaman admin, pastikan **Node dan peer** menunjukkan **Prototipe WSL2 lokal** dan `10.8.1.2/32` berlabel **Dilindungi**. Singapura, Frankfurt, dan Virginia ada di rencana deployment.
- [ ] Di PowerShell biasa, jalankan `wsl.exe -d Ubuntu -u root --exec ip netns list`. `sismul-client-test` harus absen sebelum klien uji dibuat. Jika ada karena pengambilan Anda sebelumnya, tutup pengambilan lama dengan prosedur pembersihan di bawah. Jika asalnya tidak jelas, gunakan bukti cadangan dan biarkan namespace itu. Perintah `-u root` memberi akses root di Ubuntu, bukan administrator Windows.

## 2. Siapkan akun dan jendela

| Keperluan | Akun, tab, atau data awal |
| --- | --- |
| Admin | Edge biasa. Login di `http://127.0.0.1:8081/login` sebagai `admin@sismulnet.local`. Untuk Video 1, siapkan tab `http://127.0.0.1:8081/admin/users` di kartu **Buat akun**. Untuk Video 2, biarkan admin login dan siap di `http://127.0.0.1:8081/admin`. |
| Video 1 | Edge InPrivate (`Ctrl+Shift+N` dari Edge biasa), belum login, buka `http://127.0.0.1:8081/about`. Buat `video1.user@sismulnet.local` / `Demo Presentasi` dengan peran **Pengguna** saat segmen 01:40. Isi perangkat `Laptop Presentasi`, tipe **Laptop**, region **Prototipe WSL2 lokal**, **Seluruh trafik internet**. Simpan `sismulnet-video1.conf`. |
| Video 2 | Edge InPrivate baru, belum login, mulai dengan tab kosong. Sebelum rekaman, admin buka **Pengguna** → gulir ke **Buat akun** → isi `video2.user@sismulnet.local`, `Demo Tutorial`, **Kata sandi awal**, pilih peran **Pengguna**, klik **Buat akun**. Konfirmasi baris `Demo Tutorial` aktif. Isi perangkat `Laptop Tutorial`, tipe **Laptop**, region **Prototipe WSL2 lokal**, **Seluruh trafik internet**. Simpan `sismulnet-video2.conf`. |
| Laporan cadangan | Buka `C:\sismul-net\docs\FINAL_VERIFICATION.md` pada bagian **Live end-to-end**. Buka juga `C:\sismul-net\docs\DEPLOYMENT.md` untuk Video 1. Gunakan penampil Markdown yang sudah ada. Jika tidak tersedia, buka dengan `notepad.exe 'C:\sismul-net\docs\FINAL_VERIFICATION.md'` atau `notepad.exe 'C:\sismul-net\docs\DEPLOYMENT.md'` dari PowerShell biasa. |
| PowerShell privat | Jendela khusus kata sandi, penyamaran, dan persiapan. Keluarkan dari tangkapan. |
| PowerShell rekaman | Jendela bersih tanpa riwayat perintah privat, untuk launcher, cek klien uji, dan log bukti. Tidak perlu jendela Ubuntu terpisah. |

- [ ] Ambil kata sandi admin dari `%LOCALAPPDATA%\SismulNet\control-plane\admin-credentials.txt` hanya di layar privat atau pengelola kata sandi. Jangan buka file itu pada sumber yang direkam. Jangan tampilkan `application.json`, konfigurasi, direktori SSH, atau pengelola kata sandi.
- [ ] Untuk membuat kata sandi sekali pakai tanpa mencetaknya, buka PowerShell privat dan biarkan jendela ini terbuka. Saat rekaman dijeda, salin kata sandi yang sesuai, tempel di field **Kata sandi awal** atau **Kata sandi**, dan timpa clipboard sesudahnya. Matikan **Clipboard history** dan sinkronisasi clipboard antarperangkat di pengaturan Windows sebelum memakai tombol **Salin** pada konfigurasi.

```powershell
$pw1 = [Guid]::NewGuid().ToString('N')
$pw2 = [Guid]::NewGuid().ToString('N')
# Pilih salah satu sebelum mengisi form, saat rekaman dijeda.
Set-Clipboard -Value $pw1  # Video 1
# Set-Clipboard -Value $pw2  # Video 2, jalankan baris ini tanpa awalan komentar
# Setelah menempel di form atau mendemokan Salin:
# Set-Clipboard -Value 'SismulNet demo'
```

- [ ] Pastikan akun dua video berbeda dari akun pengecekan atau anggota tim. Jika akun contoh sudah ada, di **Pengguna** cari email persis dengan `Ctrl+F`, gunakan **Aktifkan kembali** hanya untuk akun demo milik Anda yang kata sandinya diketahui. Jika tidak tahu kata sandinya, buat `video1.ulang@sismulnet.local` atau `video2.ulang@sismulnet.local`, dan gunakan email pengganti itu untuk semua langkah pengambilan yang bersangkutan. Bila ada perangkat dari percobaan sebelumnya, cabut dengan membuka namanya di **Dasbor**, klik **Cabut akses**, lalu **OK**. Riwayat lama akan tetap ada.
- [ ] Edge → buka `edge://settings/downloads` di jendela biasa. Aktifkan opsi yang meminta tindakan untuk setiap unduhan. Saat **Save As** terbuka dan perekam dijeda, tekan `Alt+D`, ketik `%LOCALAPPDATA%\SismulNet\recording`, lalu `Enter`. Isi **File name** dengan nama persis dari naskah dan klik **Save**. Jika browser langsung mengunduh, tekan `Ctrl+J`, pada unduhan `.conf` yang baru klik ikon **Show in folder**, gunakan `F2` untuk mengganti nama dan pindahkan dengan `Ctrl+X` / `Ctrl+V` ke folder privat. Jangan klik nama unduhan untuk membukanya. Verifikasi file yang tepat ada sebelum menjalankan `setup`.

## 3. Atur tangkapan dan cek materi

- [ ] Rekam 1920 × 1080, 30 fps, zoom browser 100% (`Ctrl+0`), jendela browser dimaksimalkan. Letakkan naskah di monitor kedua atau perangkat lain. Gunakan mode tangkap jendela dan pilih sumber **Pengguna**, **Admin**, atau **Bukti** sesuai naskah. Matikan notifikasi Windows dan preview pengelola kata sandi. Cek mikrofon dengan klip pendek.
- [ ] Jeda sebelum memasukkan kata sandi, membuka dialog penyimpanan/unduhan, membuka DevTools, beralih ke terminal privat, dan sebelum menekan **Buat perangkat**. Setiap kali kembali ke halaman konfigurasi, cek lagi bahwa QR dan seluruh kotak konfigurasi benar-benar tertutup. Jangan merekam QR yang bisa dipindai walaupun perangkat itu rencananya akan dicabut. QR, clipboard, isi `.conf`, password, cookie, token, dan kunci privat harus berada di luar hasil video.
- [ ] Pada halaman konfigurasi, **Lihat perangkat** adalah tautan paling kanan di bawah kotak teks.
- [ ] Di **Pengguna**, **Log audit**, dan daftar perangkat admin, lihat terlebih dahulu apakah ada email pribadi atau detail non-demo. Gulir ke baris demo atau potong area lain. Pada cuplikan tampilan sempit, tangkap area halaman saja, tanpa panel DevTools yang bisa menunjukkan data sesi.
- [ ] Pastikan laporan cadangan bisa dibuka. Di PowerShell rekaman, cek file `tmp\final\live-e2e-final.txt`, `tmp\final\restart-rehearsal-final2.txt`, dan `tmp\final\launcher-final.log`. Jika log lokal tidak tersedia, siapkan teks **Live end-to-end**, **Restart-recovery rehearsal**, dan **Jalankan dan periksa** dari dokumen. Sebut sebagai hasil pengujian terdahulu, terutama bila koneksi hari ini gagal. Jangan menjalankan `scripts\live-e2e.py` atau `scripts\restart-rehearsal.py` saat rekaman.

## 4. Bersihkan setelah Video 1 dan Video 2

- [ ] Pada detail perangkat demo, pastikan **Dicabut** dan **Peer sudah dihapus**. Jika **Sedang dicabut**, beri node waktu untuk mengonfirmasi dan lihat **Kendala pemasangan dan pencabutan**. Sebelum login admin ditutup, buka **Pengguna**, temukan akun demo berdasarkan email persis, dan jika masih aktif klik **Nonaktifkan** → **OK**. Akun lain, peer `.2`, dan database tetap digunakan sebagaimana konfigurasi yang ada.
- [ ] Setelah pengujian pencabutan, jalankan `teardown` hanya jika namespace uji dibuat oleh pengambilan Anda. Jalankan blok ini di **PowerShell biasa** untuk membersihkan klien WSL dan file yang selesai dipakai.

```powershell
wsl.exe -d Ubuntu -u root --exec bash /mnt/c/sismul-net/scripts/node/client-test.sh teardown
$cfg = Join-Path $env:LOCALAPPDATA 'SismulNet\recording\sismulnet-video1.conf'
if (Test-Path -LiteralPath $cfg) { Remove-Item -LiteralPath $cfg }
Set-Clipboard -Value 'SismulNet demo'
```

- [ ] Untuk Video 2, pakai nama `sismulnet-video2.conf` pada `$cfg` jika belum dihapus di naskah. Jangan gunakan wildcard. Cek `wsl.exe -d Ubuntu -u root --exec ip netns list` untuk memastikan klien uji sudah hilang. Tutup jendela pengguna InPrivate bekas dan buka jendela baru untuk pengambilan selanjutnya. Antara kedua rekaman, biarkan admin login di Edge biasa. Setelah Video 2, klik **Keluar** dari admin.

## 5. Jika ada masalah saat merekam

| Gejala | Tindakan saat rekaman dijeda |
| --- | --- |
| Halaman tidak terbuka | Cek `http://127.0.0.1:8081/healthz`. Jalankan `.\scripts\windows\Start-Demo.ps1 -CheckOnly` dari `C:\sismul-net`. Jika PostgreSQL saja berhenti, jalankan perintah layanan di bagian 1. Bila webnya saja belum berjalan, jalankan startup biasa sekali. Jika launcher melapor endpoint, host key, tunnel, atau izin bermasalah, gunakan bahan bukti yang sudah ada dan eskalasi ke pemilik sebelum perbaikan infrastruktur. |
| Butuh melihat status Ubuntu | Di terminal privat jalankan `wsl.exe -d Ubuntu --exec systemctl status wg-quick@wg0 sismulnet-firewall sismulnet-sshd sismulnet-manager-sshd --no-pager`. Jangan tampilkan log mentah, konfigurasi, atau kunci pada rekaman. |
| Login gagal | Cek URL, jendela, email, kata sandi, dan badge **Aktif** di **Pengguna**. Jangan berkali-kali mencoba kata sandi. Jika akun tertukar, keluar dari jendela itu dan login dengan akun yang benar saat jeda. |
| Respons satu kali sudah tertutup | Dari **Dasbor** klik nama perangkat, **Cabut akses** → **OK**. Buat ulang dengan nama contoh ditambah `Ulang`, dan ikuti halaman simpan sejak awal. |
| **Menunggu** atau **Sedang dicabut** tertahan | Tunggu 15 detik untuk HTMX, lalu maksimal sekitar 30 detik lagi saat jeda. Di **Node dan peer** lihat **Kendala pemasangan dan pencabutan** dan `local-1`. Hindari klik ganda. Jika belum terkonfirmasi, tampilkan status yang sebenarnya dan gunakan narasi cadangan. |
| Setup klien atau tes trafik gagal | Pastikan file demo tersimpan, peer **Aktif**, dan namespace khusus demo tersedia. Jika klien gagal atau perebutan namespace terjadi, gunakan bukti `40/40` sesuai naskah. Untuk gateway yang sehat tetapi HTTPS gagal, laporkan gateway dan handshake saja. Jangan mencoba memperbaiki rute, firewall, endpoint, atau mengaktifkan tunnel Windows lain. |

## 6. Sebelum unggah

- [ ] Putar awal, bagian tengah, dan akhir kedua video. Pastikan suara jelas, teks dan badge terbaca, browser sungguhan tampil, kedua video punya pembukaan/penutup, dan semua jeda rahasia terpotong.
- [ ] Periksa potongan sekitar login, klik **Buat perangkat**, panel konfigurasi, dialog unduhan, pergantian jendela, dan terminal, bingkai demi bingkai jika perlu. Cari QR yang bisa dipindai, teks konfigurasi, kata sandi, isi clipboard, kunci, maupun email pribadi sebelum ekspor.
- [ ] Pastikan ucapan menyebut WSL2 lokal sebagai node nyata. Ucapkan `40/40` dan `19/19` sebagai pengujian sebelumnya. Konfirmasi penjelasan bahwa VPS regional, VPS control plane, domain, dan TLS publik masih menunggu deployment.
- [ ] Ekspor dan beri nama yang mudah dibedakan, misalnya `Kelompok14_SismulNet_Video1_Progres.mp4` dan `Kelompok14_SismulNet_Video2_Tutorial.mp4`, kecuali pengajar menetapkan penamaan lain. Unggah kedua berkas ke kanal yang ditentukan, pastikan keduanya bisa diputar atau tautannya dapat diakses pengajar, dan simpan konfirmasi pengumpulan sebelum 23:59 WIB.
