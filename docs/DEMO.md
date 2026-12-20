# Panduan demo SismulNet (sistem akhir)

Sistem berjalan 24 jam di **https://sismul-net.vercel.app/**. Tidak ada yang perlu
dinyalakan di laptop. Control plane ada di VM Tokyo (`docs/CONTROL_PLANE.md`), node
VPN ada di Tokyo, Auckland, dan Seoul.

Panduan demo lama dengan node WSL2 di laptop ada di riwayat Git (sebelum 19 Desember
2026). Naskah [Video 1](VIDEO_1_PRESENTASI.md), [Video 2](VIDEO_2_TUTORIAL.md), dan
[checklist rekaman](RECORDING_CHECKLIST.md) adalah untuk rekaman progres dengan setup lama.

## Sebelum demo

- Buka https://sismul-net.vercel.app/healthz. Hasil `"state":"operational"` berarti
  ketiga wilayah sehat.
- Masuk sebagai `admin@sismulnet.local`. Kata sandi ada di
  `%LOCALAPPDATA%\SismulNet\codespace\admin-password`; buka di luar rekaman.
- Siapkan akun demo pengguna biasa di **Pengguna** (admin membuat akun).
- Pasang `SismulNet.apk` di ponsel Android (unduh dari GitHub Actions, workflow
  *Android app*) bila ingin demo aplikasi.
- Untuk demo di laptop: pasang WireGuard untuk Windows dan siapkan `SismulNet-PC.exe`
  (workflow *Windows app*). Matikan tunnel WireGuard lain sebelum demo.

## Alur demo (sekitar 9 menit)

1. **Tentang** (belum masuk): masalah yang diselesaikan, arsitektur, tim.
2. **Masuk** sebagai pengguna. Dasbor: peta wilayah (Tokyo, Auckland, Seoul) dengan
   status langsung, tabel perangkat dengan pencarian dan filter.
3. **Tambah perangkat** dari ponsel: pilih Tokyo, **Seluruh trafik internet**. Pindai
   kode QR di aplikasi WireGuard. Status berubah **Menunggu → Terdaftar** tanpa memuat ulang
   halaman (HTMX).
4. Buka ifconfig.me atau YouTube di ponsel: alamat IP Tokyo (130.33.99.47), tren
   YouTube Jepang. Di detail perangkat tampil jabat tangan dan transfer.
5. **Aplikasi Android sekali ketuk**: masuk, pilih wilayah, ketuk tombol besar.
   Aplikasi membuat konfigurasi sendiri lewat API dan menyimpannya, jadi koneksi
   berikutnya cukup satu ketukan.
6. **Aplikasi Windows**: jalankan `SismulNet-PC.exe`, pilih **Yes** pada izin
   administrator, masuk, pilih Tokyo, klik tombol besar. Perangkat "PC Tokyo" muncul di
   dasbor sebagai Komputer; whatismycountry.com menampilkan Jepang. Klik lagi untuk
   memutus.
7. **Cadangan otomatis**: di web, cabut perangkat "Android Tokyo". Dalam sekitar 3 menit
   aplikasi menampilkan "Tokyo tidak merespons, dialihkan ke Auckland" dan tetap
   terhubung lewat Auckland.
8. **Buat konfigurasi baru** untuk perangkat yang hilang konfigurasinya: kunci lama
   dicabut, kunci baru dibuat.
9. **Admin**: kartu wilayah dengan sinkron terakhir, **Uji koneksi SSH**,
   **Sinkronkan sekarang**, **Tutup untuk perangkat baru** (wilayah tidak bisa dipilih
   lagi di form), **Log audit** semua tindakan.
10. **Cabut akses** perangkat ponsel: internet lewat VPN langsung berhenti, peer hilang
   dari node.

## Jika ada kendala

- Halaman tidak terbuka: cek `/healthz`. Jika VM Tokyo mati, nyalakan dari Azure Portal
  (VM `sn-tokyo`); layanan menyala sendiri setelah boot.
- Status lama di **Menunggu**: permintaan tersimpan di PostgreSQL dan diproses ulang
  setiap 30 detik; jelaskan ini sebagai desain rekonsiliasi.
- Satu wilayah **Tidak terjangkau**: wilayah lain tetap jalan; ini contoh kegagalan yang
  terisolasi per wilayah.
