# Checklist Rekaman SismulNet (Deadline 23:59 WIB)

Kedua video berjalan dalam satu take lurus (tanpa jeda rekaman) dengan demo koneksi WireGuard nyata lewat klien terisolasi `client-test.sh` di WSL2, sehingga tidak mengganggu tunnel manajemen Windows `sismul-local`.

## 1. Persiapan Sebelum Mulai (Sekali Saja)

- [ ] **Nyalakan / cek layanan** di PowerShell biasa (tidak perlu Administrator):
  ```powershell
  cd C:\sismul-net
  .\scripts\windows\Start-Demo.ps1
  ```
  Pastikan muncul `Demo ready.`.
- [ ] **Bersihkan sisa uji & salin kata sandi admin ke clipboard** (diam-diam, tidak tampil di layar):
  ```powershell
  wsl -d Ubuntu -u root -- bash /mnt/c/sismul-net/scripts/node/client-test.sh teardown 2>$null
  $p = Join-Path $env:LOCALAPPDATA 'SismulNet\control-plane\admin-credentials.txt'
  ((Get-Content -LiteralPath $p | Where-Object { $_ -like 'password: *' } | Select-Object -First 1) -replace '^password: ', '') | Set-Clipboard
  clear
  ```
  - Email: `admin@sismulnet.local`
  - Kata sandi: cukup `Ctrl+V` di kolom **Kata sandi** (tampil titik-titik).
- [ ] **Pastikan dasbor bersih** dari perangkat uji coba sebelumnya (kalau masih ada perangkat seperti `Test`, cabut dulu lewat **Cabut akses**).
- [ ] **Atur tampilan:** resolusi **1920x1080**, zoom browser 100%-110%, tutup tab/notifikasi tidak relevan. Jangan buka `admin-credentials.txt` dan jangan aktifkan tunnel WireGuard baru di aplikasi desktop Windows.

## 2. Rekam Video 1 - Presentasi Progress (~8,5 menit)

- [ ] Buka [naskah Video 1](VIDEO_1_PRESENTASI.md) di monitor kedua.
- [ ] Buka browser di `http://127.0.0.1:8081/about` dalam keadaan **belum login** (tombol kanan atas **Masuk**), dengan PowerShell bersih di belakangnya.
- [ ] Rekam lurus `00:00` sampai `08:25` (nama perangkat: `Laptop Presentasi`).
- [ ] Setelah selesai rekam, hapus file `sn-….conf` di `Downloads`.

## 3. Reset 15 Detik Antara Video 1 dan Video 2

- [ ] Di browser, klik **Keluar** (pojok kanan atas) supaya kembali ke `http://127.0.0.1:8081/login`.
- [ ] Di PowerShell, jalankan ulang perintah persiapan bagian 1 (memastikan `teardown` bersih, kata sandi admin di clipboard, dan terminal bersih di `C:\sismul-net`).

## 4. Rekam Video 2 - Tutorial Penggunaan (~6 menit)

- [ ] Buka [naskah Video 2](VIDEO_2_TUTORIAL.md) di monitor kedua.
- [ ] Taruh jendela PowerShell di depan, browser di belakang (`http://127.0.0.1:8081/login`).
- [ ] Rekam lurus `00:00` sampai `06:00` (nama perangkat: `Laptop Tutorial`).
- [ ] Setelah selesai rekam, hapus file `sn-….conf` di `Downloads`.

## 5. Jika Terjadi Kendala Saat Rekam

- **Situs tidak bisa dibuka (`127.0.0.1:8081`):** jalankan `.\scripts\windows\Start-Demo.ps1` di PowerShell dan tunggu `Demo ready.`.
- **Angka transfer di detail perangkat masih `0 B` setelah `client-test.sh check`:** tunggu 5 detik lalu tekan `F5` sekali (interval polling node adalah beberapa detik).
- **`client-test.sh setup` bilang `namespace already exists`:** jalankan `wsl -d Ubuntu -u root -- bash /mnt/c/sismul-net/scripts/node/client-test.sh teardown`, lalu ulangi `setup` dan `check`.
- **Status lama di `Menunggu` / `Sedang dicabut` (>10 detik):** jangan klik tombol lagi; jelaskan permintaan sudah tersimpan di PostgreSQL dan menunggu konfirmasi node.

## 6. Cek Cepat Sebelum Unggah (Sebelum 23:59 WIB)

- [ ] Audio jelas, teks browser dan terminal terbaca tajam.
- [ ] Tidak ada file kata sandi yang terlihat di rekaman.
- [ ] Perangkat `Laptop Presentasi` dan `Laptop Tutorial` keduanya sudah berstatus **Dicabut**, namespace `sismul-client-test` sudah di-`teardown`, dan file `sn-….conf` di `Downloads` sudah dihapus.
- [ ] Unggah kedua video sebelum **23:59 WIB**.
