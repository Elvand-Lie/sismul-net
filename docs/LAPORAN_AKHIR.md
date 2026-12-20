# Bahan laporan akhir dan presentasi SismulNet

Dokumen ini merangkum hasil akhir untuk bab penutup laporan dan slide presentasi.
Angka dan tanggal di bawah berasal dari pengujian nyata yang tercatat di
[status terhadap proposal](PROPOSAL_STATUS.md).

## 1. Ringkasan

SismulNet adalah aplikasi web untuk mengelola VPN WireGuard di beberapa wilayah.
Pengguna menambah perangkat, memilih wilayah dan jenis tunnel, lalu mendapat
konfigurasi lewat kode QR atau file. Admin memantau node, mengelola akun, dan melihat
log audit. Aplikasi Android dan aplikasi Windows menyederhanakan koneksi menjadi satu
ketukan atau satu klik, dan pindah ke wilayah cadangan bila server utama tidak merespons.

Alamat publik: **https://sismul-net.vercel.app/** (aktif 24 jam).

Tim: I Made Danur Ari Artha, Elvand Lie Nababan, Wikky Fawwaz Al Maki.

## 2. Arsitektur akhir

```
Pengguna (browser / aplikasi Android / aplikasi Windows)
   │ HTTPS
   ▼
Vercel ── sismul-net.vercel.app (hanya meneruskan permintaan)
   │ HTTPS
   ▼
VM Tokyo (Azure): Caddy → aplikasi Go (Gin, HTMX) → PostgreSQL
   │ SSH terbatas melalui tunnel manajemen WireGuard
   ├─ Node Tokyo   (10.8.2.0/24)
   ├─ Node Auckland (10.8.3.0/24)
   └─ Node Seoul   (10.8.4.0/24)
Trafik VPN pengguna langsung ke node, tidak melewati control plane.
```

Prinsip desain:
- **Control plane dan data plane terpisah.** Jika control plane mati, tunnel yang sudah
  ada tetap berjalan.
- **Rekonsiliasi.** PostgreSQL menyimpan keadaan yang diinginkan; satu worker per node
  mencocokkannya dengan keadaan nyata node setiap 30 detik, sehingga node yang reboot
  atau sempat tidak terjangkau pulih sendiri.
- **Hak minimum.** Node hanya menerima SSH dari alamat manajemen melalui tunnel, dengan
  dua akun terbatas (status dan pengelolaan) yang hanya bisa menjalankan perintah
  tertentu. Kunci host SSH disematkan, bukan dipercaya saat pertama kali.
- **Kunci privat tidak disimpan di server.** Konfigurasi hanya ditampilkan sekali; yang
  tersimpan di database hanya kunci publik.

## 3. Fitur akhir

**Pengguna:** masuk; menambah perangkat (laptop, ponsel, tablet, desktop); memilih
wilayah dan full tunnel atau split tunnel; kode QR dan unduhan `.conf`; status langsung
(menunggu, aktif, sedang dicabut, dicabut) dengan jabat tangan dan transfer; membuat
ulang konfigurasi; mencabut akses; pencarian, filter, dan halaman pada daftar perangkat;
peta wilayah; ganti kata sandi.

**Admin:** membuat dan menonaktifkan akun, mengatur ulang kata sandi; kartu wilayah
dengan status, sinkron terakhir, dan jumlah peer; uji koneksi SSH, sinkronkan sekarang,
buka atau tutup wilayah untuk perangkat baru; penanganan peer di luar pengelolaan
(drift); log audit.

**Aplikasi Android:** masuk dengan akun yang sama; pilih wilayah; tombol hubungkan
sekali ketuk; status jabat tangan dan transfer; pindah otomatis ke wilayah cadangan
(Auckland) bila server tidak merespons: aplikasi lebih dulu mengirim paket uji untuk
memancing handshake, dan baru pindah bila node tetap diam 30 detik; mode gelap.

**Aplikasi Windows:** tampilan dan cara kerja sama dengan aplikasi Android (masuk,
pilih wilayah, satu klik, status jabat tangan dan transfer, cadangan otomatis).
Aplikasi memakai WireGuard resmi untuk Windows sebagai tunnel `sismulnet` dan membuat
perangkat berjenis Komputer ("PC Tokyo") lewat API yang sama.

**Unsur multimedia dan pengalaman pengguna:** peta wilayah SVG dengan indikator status,
kode QR, pembaruan langsung tanpa memuat ulang (HTMX), tampilan responsif desktop dan
ponsel, animasi status yang menghormati pengaturan *reduced motion*, antarmuka
berbahasa Indonesia.

## 4. Hasil pengujian

| Pengujian | Hasil |
|---|---|
| Tes otomatis (Go, PostgreSQL nyata) | Semua lulus, termasuk API aplikasi Android dan Windows |
| Ponsel Android nyata lewat Tokyo | IP terlihat 130.33.99.47, YouTube menampilkan tren Jepang, node mencatat 5,1 MB ke ponsel |
| Tiga wilayah publik | Perangkat dibuat dan dicabut di Tokyo, Auckland, Seoul melalui sismul-net.vercel.app |
| Reboot node Seoul | Peer kembali dalam menit pertama setelah boot, 19 pemeriksaan `verify-node.sh` lulus |
| Perlindungan lintas situs | Permintaan dari situs lain ditolak (403) |
| Tutup/buka wilayah | Wilayah tertutup tidak bisa dipilih; dibuka kembali normal; tercatat di log audit |
| Aplikasi Android 1.2 | Diuji di ponsel (20 Des 2026): satu ketukan tersambung ke Tokyo, situs web dan YouTube melihat Jepang, tidak ada pindah wilayah palsu saat ponsel diam |
| Aplikasi Windows | Diuji di PC (20 Des 2026): satu klik tersambung ke Tokyo, situs web dan Google melihat Jepang (130.33.99.47), dasbor menampilkan "PC Tokyo" Baru aktif, putus koneksi menghapus tunnel. Failover di PC memakai aturan yang sama dengan ponsel, tetapi belum dipicu dalam uji ini |

## 5. Perbedaan dari proposal

Ringkasnya (rincian di [DEVIATIONS.md](DEVIATIONS.md)): wilayah menjadi Tokyo,
Auckland, dan Seoul karena kuota cloud gratis untuk mahasiswa; control plane berjalan di
VM Tokyo dan diakses lewat Vercel karena Vercel tidak bisa menjalankan proses yang terus
hidup atau WireGuard; sertifikat memakai nama gratis `sslip.io` sehingga tidak perlu
membeli domain.

## 6. Kesimpulan

1. Pengelolaan VPN multi-wilayah bisa dibuat sederhana bagi pengguna: tambah perangkat,
   pindai QR atau ketuk satu tombol, selesai.
2. Pola rekonsiliasi membuat sistem tahan terhadap node yang reboot atau terputus,
   tanpa campur tangan admin.
3. Memisahkan control plane dari jalur trafik membuat kegagalan server pengelola tidak
   memutus koneksi pengguna, dan kegagalan satu wilayah tidak mengganggu wilayah lain.
4. Seluruh sistem berjalan dengan biaya hampir nol memakai layanan gratis untuk
   mahasiswa (Azure for Students, Vercel, Let's Encrypt).

## 7. Saran pengembangan

- **Control plane cadangan** di wilayah kedua, agar dasbor tetap ada saat Tokyo mati.
- **Relay serverless** untuk menambah wilayah tanpa VM (misalnya fungsi di edge yang
  meneruskan trafik ke node terdekat); saat ini belum mungkin karena platform serverless
  tidak mendukung UDP WireGuard.
- **Aplikasi iOS** dan rilis aplikasi Android di Play Store.
- **Domain sendiri** dan login dengan Google atau akun kampus.
- **Kuota dan statistik pemakaian** per pengguna.

## 8. Kerangka slide presentasi (10 slide)

1. Judul, nama tim, alamat https://sismul-net.vercel.app/
2. Masalah: VPN manual itu rumit (kunci, konfigurasi, server di banyak wilayah)
3. Solusi: SismulNet dalam satu kalimat dan tangkapan layar dasbor
4. Arsitektur (diagram bagian 2)
5. Fitur pengguna (tambah perangkat, QR, status langsung, peta)
6. Aplikasi Android (sekali ketuk) dan Windows (sekali klik), serta cadangan otomatis
7. Fitur admin dan keamanan (SSH terbatas, kunci privat tidak disimpan, log audit)
8. Demo langsung (alur di [DEMO.md](DEMO.md))
9. Hasil pengujian (tabel bagian 4)
10. Kesimpulan dan saran pengembangan
