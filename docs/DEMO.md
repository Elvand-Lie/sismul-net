# Panduan demo SismulNet

Node demo berjalan di Ubuntu WSL2 pada laptop ini. Server pengelola tersedia di
**http://127.0.0.1:8081**. Pemantauan node ada di halaman admin. Selama demo,
jaga laptop tetap menyala dan hindari restart Docker atau perubahan jaringan.

## Jalankan dan periksa

Jalankan dari PowerShell di `C:\sismul-net`. PostgreSQL harus sudah berjalan.
Menjalankan layanan `postgresql-x64-17` memerlukan PowerShell sebagai administrator.

```powershell
.\scripts\windows\Start-Demo.ps1              # Jalankan komponen yang belum hidup, lalu periksa.
.\scripts\windows\Start-Demo.ps1 -CheckOnly   # Lakukan pemeriksaan saja.
.\scripts\windows\Start-Demo.ps1 -RestartApps # Muat ulang proses web setelah mendapat persetujuan.
```

Peluncur menjaga WSL tetap berjalan (`tmp/demo/wsl-keepalive.pid`). Peluncur
memeriksa layanan, identitas dan endpoint node, kunci host SSH yang sudah diverifikasi,
batasan perintah pengelolaan, serta tunnel Windows melalui ping, handshake, dan
penghitung trafik. Lalu peluncur menjalankan atau memakai ulang proses web dan mengecek
`/healthz`. Pemeriksaan ini tidak mengubah kunci, firewall, rute, atau endpoint.

Klik **Masuk** dan gunakan `admin@sismulnet.local`. Kata sandi ada di
`%LOCALAPPDATA%\SismulNet\control-plane\admin-credentials.txt`. Buka file ini di luar rekaman.

## Alur demo

1. Buka **Tentang** untuk memperkenalkan aplikasi, arsitektur, dan anggota tim.
2. Masuk sebagai admin dan buka **Node dan peer**. Tunjukkan topologi, kartu **Prototipe WSL2 lokal**, dan peer manajemen `.2` yang berlabel **Dilindungi**.
3. Dari **Pengguna**, buat akun demo. Masuk dengan akun itu di jendela privat dan klik **Tambah perangkat**. Pilih wilayah lokal dan **Seluruh trafik internet**.
4. Simpan konfigurasi saat rekaman dijeda. Tunjukkan pembaruan HTMX dari **Menunggu** ke **Aktif**. Rahasiakan kode QR dan isi konfigurasi.
5. Untuk menguji koneksi dari laptop yang sama, jalankan klien terisolasi sesuai [naskah tutorial](VIDEO_2_TUTORIAL.md). Selagi perangkat masih aktif, tunjukkan **Transfer per perangkat** sebagai admin.
6. Klik **Cabut akses**, konfirmasi, lalu tunggu **Dicabut**. Tunjukkan riwayat di **Log audit**.

Perintah untuk membaca kondisi node:

```powershell
wsl -d Ubuntu -u root --exec bash /mnt/c/sismul-net/scripts/node/verify-node.sh
wsl -d Ubuntu -u root --exec wg show wg0 allowed-ips
ssh -F "$env:LOCALAPPDATA/SismulNet/ssh/config" -T sismul-local-status status
```

## Pemulihan

Jalankan kembali `Start-Demo.ps1` terlebih dahulu. Peluncur bisa membawa kembali
WSL yang berhenti. Jika `wg0` lama masih tertinggal, konfigurasi tambahan wg-quick
di node membersihkannya dan memulihkan peer terkelola. Pemulihan ini pernah diuji
dengan `wsl --terminate` dan `wsl --shutdown`; hasilnya ada di
[laporan verifikasi](FINAL_VERIFICATION.md). Jika proses web perlu dimuat ulang,
gunakan `-RestartApps`. Permintaan yang tersimpan di PostgreSQL akan diproses kembali.

Periksa kondisi layanan tanpa memasang ulang:

```powershell
Get-Service postgresql-x64-17,'WireGuardTunnel$sismul-local'
wsl -d Ubuntu --exec systemctl status wg-quick@wg0 sismulnet-firewall sismulnet-sshd sismulnet-manager-sshd --no-pager
Get-Content tmp\demo\8081.stderr.log -Tail 20
.\scripts\windows\Get-NodeEndpoint.ps1
```

Untuk masalah akses node, periksa layanan dan validasi endpoint terlebih dahulu.
Penyiapan ulang akses memakai `Configure-NodeAccess.ps1 -Apply` setelah ditinjau
bersama pemilik. Pertahankan izin SSH dan `known_hosts`, dan jangan aktifkan tunnel
Windows kedua yang memakai rute yang sama.

Alamat `eth0` WSL bisa berubah karena WSL memakai jaringan NAT. Jika alamatnya berbeda
dari konfigurasi, peluncur berhenti dan menunjukkan pesan endpoint tidak cocok.

### Perbaikan endpoint (perlu ditinjau dan disetujui)

Setelah alamat WSL berubah, perintah deteksi memeriksa alamat dan kunci publik
server tanpa mengubah konfigurasi. Pertahankan kunci privat, peer `.2`, dan kunci
host SSH yang sudah diverifikasi. Usulan di bawah hanya mengubah endpoint klien
asli dan metadata endpoint aplikasi serta SQL. Tunnel tidak dimulai ulang dan rute
tetap sama. **Prosedur ini belum diuji maupun diterapkan setelah alamat WSL berubah.**
Tinjau alamat lama dan baru bersama pemilik. Gunakan alamat yang terdeteksi saat itu.

Setelah disetujui, jalankan di PowerShell sebagai administrator:

```powershell
$e = .\scripts\windows\Get-NodeEndpoint.ps1
$wg = Join-Path $env:ProgramFiles 'WireGuard/wg.exe'
& $wg set sismul-local peer $e.ServerPublicKey endpoint $e.ObservedEndpoint
if ($LASTEXITCODE -ne 0) { throw 'Runtime endpoint repair failed; stop here' }
ping.exe -n 3 10.8.1.1
if ($LASTEXITCODE -ne 0) { throw 'Tunnel still unavailable; stop before persisting changes' }

# Save only the Endpoint line; replace atomically in the protected external directory.
$path = Join-Path $env:LOCALAPPDATA 'SismulNet/clients/sismul-local/sismul-local.conf'
$text = [IO.File]::ReadAllText($path)
if ([regex]::Matches($text,'(?m)^Endpoint\s*=.*$').Count -ne 1) { throw 'Unexpected client config' }
$updated = [regex]::Replace($text,'(?m)^Endpoint\s*=([^\r\n]+)',('Endpoint = '+$e.ObservedEndpoint))
$temp = $path+'.endpoint-tmp'
if (Test-Path -LiteralPath $temp) { throw 'Existing recovery temp file needs inspection' }
[IO.File]::WriteAllText($temp,$updated,[Text.UTF8Encoding]::new($false))
[IO.File]::Replace($temp,$path,($path+'.before-endpoint-'+[Guid]::NewGuid().ToString('N')))

$appConfig = Join-Path $env:LOCALAPPDATA 'SismulNet/control-plane/application.json'
go run . -config $appConfig -refresh-endpoint $e.ObservedEndpoint # preview only
# Only after successful preview:
go run . -config $appConfig -refresh-endpoint $e.ObservedEndpoint -apply-endpoint
.\scripts\windows\Start-Demo.ps1 -CheckOnly
```

Perintah metadata memakai identitas SSH status yang sudah diverifikasi. Pembaruan SQL
memeriksa kunci server dan endpoint lama sebelum menyimpan. SQL disimpan terlebih
dahulu. Jika pembaruan file eksternal gagal, ulangi perintah yang sama. Pada file
klien yang sudah diunduh, cukup ubah `Endpoint`. Simpan cadangan rahasia di folder
terlindungi di luar Git. Gunakan kembali endpoint lama hanya jika deteksi memastikan
alamat itu masih milik node ini. Jika kunci host berbeda, periksa penyebabnya dan
pertahankan `known_hosts`. Berhenti jika peer `.2`, identitas server, atau izin berbeda.

