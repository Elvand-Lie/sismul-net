# SismulNet

SismulNet adalah aplikasi web untuk mengelola VPN WireGuard di beberapa wilayah.
Pengguna bisa menambah perangkat, memilih wilayah, menyimpan konfigurasi
dan kode QR, serta mencabut akses. Admin bisa memantau node, mengelola akun, dan
melihat log audit.

```
Browser ─HTTP(S)─> Server pengelola Go (Gin, html/template, HTMX, Bootstrap 5) ─> PostgreSQL
                      │ Satu proses sinkronisasi per node
                      └─ SSH terbatas lewat tunnel manajemen ─> wg-peerctl (Go, wgctrl) ─> wg0
Perangkat ─WireGuard UDP 51820─> Node wilayah ─NAT─> Internet
```

Permintaan pemasangan (`pending`) dan pencabutan (`revoking`) dicatat di PostgreSQL.
Proses sinkronisasi menerapkannya lewat `NodeDriver` dan menunggu konfirmasi node
sebelum mencatat `active` atau `revoked`. Jika gagal, permintaan tetap tersimpan
untuk dicoba lagi. Peer yang tidak terdaftar dilaporkan ke admin. Penghapusan perlu
diminta secara eksplisit, dan node melindungi gateway, peer manajemen, serta kunci
yang dilindungi.

**Penerapan saat ini** memakai satu node Ubuntu 24.04 di WSL2 pada laptop
(`local-1`, `10.8.1.0/24`, dengan akses internet). Penerapan VPS di Singapura,
Frankfurt, dan Virginia masih memerlukan server sewaan dan domain. Template tersedia
di `deploy/`. Lihat [hasil verifikasi](docs/FINAL_VERIFICATION.md).

## Fitur

- Masuk dengan email dan kata sandi (bcrypt), sesi PostgreSQL dengan token yang di-hash,
  peran pengguna dan admin, perlindungan CSRF, pemeriksaan origin dan host, serta batas
  percobaan masuk.
- Ikon perangkat, alokasi alamat per wilayah, pilihan full tunnel atau split tunnel,
  konfigurasi dan kode QR sekali tampil, serta pembaruan status dan pencabutan via HTMX.
- Status perangkat (Menunggu, Aktif, Sedang dicabut, Dicabut) dan aktivitas berdasarkan
  handshake WireGuard terakhir.
- Menu admin untuk topologi, pemantauan wilayah, permintaan penghapusan peer yang tidak
  terdaftar, grafik transfer, pengelolaan akun, dan log audit.
- `wg-peerctl` dalam Go dengan `CAP_NET_ADMIN` tanpa sudo, penyiapan node yang bisa
  dijalankan ulang, isolasi antar-peer, pemblokiran jaringan privat, NAT, serta pemulihan
  peer saat node menyala.
- Subnet `10.8.x.0/24` per wilayah dan driver `fake` yang ditandai sebagai simulasi.
  Template dan aset disertakan dalam satu berkas biner.

## Menjalankan secara lokal di Windows

Siapkan Go 1.25.1 atau lebih baru, layanan PostgreSQL 17 (`postgresql-x64-17`),
klien OpenSSH, WireGuard untuk Windows, dan node WSL2.

```powershell
cd C:\sismul-net
.\scripts\windows\Start-Demo.ps1          # Periksa node dan tunnel, lalu jalankan web lokal.
.\scripts\windows\Start-Demo.ps1 -CheckOnly
```

Buka [SismulNet](http://127.0.0.1:8081) dan klik **Masuk**. Gunakan akun admin dari
`%LOCALAPPDATA%\SismulNet\control-plane\admin-credentials.txt`.

Perintah server pengelola menggunakan konfigurasi di luar repositori karena berisi kredensial.

```powershell
$config = "$env:LOCALAPPDATA/SismulNet/control-plane/application.json"
go run . -config $config                                   # Jalankan di 127.0.0.1:8081.
go run . -config $config -create-admin you@example.com     # Buat admin awal, kata sandi dari stdin.
go run . -config $config -reset-password you@example.com   # Atur ulang kata sandi dari terminal.
```

Opsi tiap node di `application.json` meliputi `subnet`, `driver` (`ssh` atau `fake`),
`egress`, `dns`, dan `mtu`. Opsi tingkat aplikasi meliputi `activity_window_seconds`
serta `secure_cookies`, `allowed_hosts`, dan `trusted_proxies` untuk TLS.
`GET /healthz` bisa diakses tanpa login. `GET /api/nodes` memberikan JSON khusus admin.

## Penerapan

[Panduan penerapan](docs/DEPLOYMENT.md) mencakup penyiapan node wilayah,
server pengelola di Linux dengan Caddy, penambahan wilayah, dan pemulihan basis data.

Dokumen lain: [panduan pengguna dan admin](docs/MANUAL.md),
[kebijakan akun dan data](docs/POLICIES.md),
[perbedaan dari proposal](docs/DEVIATIONS.md),
[bahan laporan akhir](docs/LAPORAN_AKHIR.md),
[aplikasi Android](android/) (APK dari workflow *Android app*),
[aplikasi Windows](cmd/sismulnet-desktop/) (EXE dari workflow *Windows app*, butuh WireGuard untuk Windows),
[control plane di VM Tokyo](docs/CONTROL_PLANE.md) (aktif 24 jam di https://sismul-net.vercel.app/), dan
[status terhadap proposal](docs/PROPOSAL_STATUS.md).

## Pengujian

```powershell
$env:SISMULNET_TEST_CONFIG = "$env:LOCALAPPDATA/SismulNet/control-plane/application.json"
go test ./... -count=1; go vet ./...; go build ./...
python scripts\live-e2e.py            # Uji trafik, isolasi, pencabutan, dan drift pada node nyata.
python scripts\restart-rehearsal.py   # Menghentikan WSL, perlu persetujuan pemilik.
```

Tes basis data memakai skema sementara di `sismulnet_test`. Tanpa
`SISMULNET_TEST_CONFIG`, tes tersebut dilewati. Node pertama pada konfigurasi tes harus
memakai subnet `10.8.1.0/24`, seperti `local-1`. Pemeriksaan node tersedia di
`scripts/node/verify-node.sh`.

## Struktur repositori

- `main.go` dan `application.go` menangani konfigurasi, startup, dan akun admin awal.
- `web.go`, `auth.go`, `devices.go`, dan `admin.go` berisi rute, sesi, dan halaman.
- `templates/` dan `static/` berisi HTML, Bootstrap 5, HTMX, CSS, dan JavaScript.
- `internal/store` menangani migrasi, data perangkat, akun, audit, dan permintaan penghapusan peer.
- `internal/reconcile` menangani sinkronisasi. `internal/node` berisi `NodeDriver`, SSH, dan simulasi.
- `internal/wireguard` menangani kunci dan konfigurasi klien. `cmd/wg-peerctl` berjalan di node.
- `cmd/db-init` dan `cmd/wg-client` dipakai untuk penyiapan basis data dan konfigurasi klien manual.
- `scripts/node` dan `scripts/windows` berisi penyiapan, pemeriksaan, dan pemulihan lokal.
- `deploy/` berisi template wilayah, server pengelola, Caddy, systemd, dan tunnel manajemen.

Simpan kunci privat, konfigurasi klien, dan kredensial di luar repositori.
