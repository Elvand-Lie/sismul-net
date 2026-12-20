# Panduan pengguna dan admin SismulNet

SismulNet mengelola akses VPN WireGuard di beberapa wilayah. Setiap perangkat Anda
mendapat satu konfigurasi WireGuard untuk satu wilayah. Lalu lintas VPN langsung menuju
node wilayah tersebut, tidak melewati server web SismulNet.

## Untuk pengguna

### Masuk

1. Buka alamat SismulNet yang diberikan admin.
2. Masukkan email dan kata sandi dari admin, lalu pilih **Masuk**.
3. Segera ganti kata sandi awal: klik nama Anda di kanan atas, lalu isi **Ubah kata sandi**.

Tidak ada pendaftaran mandiri. Jika lupa kata sandi, hubungi admin; admin akan
mengatur ulang kata sandi Anda (lihat [POLICIES.md](POLICIES.md)).

### Menambah perangkat

1. Di **Dasbor**, pilih **Tambah perangkat**.
2. Isi **Nama perangkat** (misalnya "Laptop kampus") dan pilih **Jenis perangkat**.
3. Pilih wilayah. Wilayah bertanda "Tidak menerima perangkat baru" sedang ditutup oleh
   admin dan tidak bisa dipilih.
4. Pilih jenis tunnel:
   - **Seluruh trafik internet**: semua lalu lintas keluar lewat node, sehingga situs web
     melihat alamat IP node.
   - **Hanya jaringan privat**: hanya alamat 10.8.x.x yang lewat VPN; internet tetap
     memakai koneksi biasa.
5. Pilih **Buat perangkat**.

Halaman berikutnya menampilkan konfigurasi **satu kali saja**:

- Di ponsel, buka aplikasi WireGuard, pilih tambah tunnel, lalu **pindai kode QR**.
- Di laptop, pilih **Unduh .conf** lalu impor file itu di aplikasi WireGuard, atau
  **Salin** isinya.

SismulNet tidak menyimpan kunci privat. Setelah halaman ditutup, konfigurasi tidak bisa
ditampilkan lagi.

Status perangkat berubah dari **Menunggu** menjadi **Terdaftar** setelah node memasang peer,
biasanya dalam beberapa detik. Baru setelah itu tunnel bisa tersambung.

### Aplikasi Android (sekali ketuk)

Pasang `SismulNet.apk`, lalu masuk dengan akun yang sama. Pilih wilayah dan ketuk
tombol besar. Saat pertama kali, Android meminta izin VPN; aplikasi lalu membuat dua
perangkat di dasbor ("Android Tokyo" dan "Android Auckland (cadangan)") dan
menyimpan konfigurasinya di ponsel. Berikutnya cukup satu ketukan, bahkan tanpa
masuk lagi. Jika server wilayah tidak merespons, aplikasi otomatis pindah ke wilayah
cadangan: bila handshake sudah lama, aplikasi lebih dulu mengirim paket uji ke node,
dan baru pindah bila node tetap diam selama 30 detik. Ponsel yang sekadar diam tidak
dianggap mati. Jika perangkat dicabut di web, ketuk **Buat ulang
konfigurasi perangkat** di aplikasi. **Keluar** menghapus konfigurasi dari ponsel;
perangkatnya tetap ada di dasbor sampai dicabut.

### Aplikasi Windows (sekali klik)

Untuk PC Windows ada `SismulNet-PC.exe`, dengan cara kerja yang sama seperti aplikasi
Android. Syaratnya, WireGuard untuk Windows sudah terpasang (wireguard.com/install).

1. Jalankan `SismulNet-PC.exe`. Berkas ini tidak bertanda tangan digital, jadi SmartScreen
   bisa menampilkan "Windows protected your PC": pilih **More info**, lalu **Run anyway**.
   Pilih **Yes** pada pertanyaan izin administrator (dibutuhkan untuk memasang tunnel
   WireGuard).
2. Masuk dengan akun yang sama, pilih wilayah, lalu klik tombol bundar besar.
3. Aplikasi membuat perangkat "PC <wilayah>" (jenis Komputer) dan satu cadangan,
   misalnya "PC Auckland (cadangan)", di dasbor, lalu memasang tunnel `sismulnet` di WireGuard.
   Tunnel itu juga tampil di aplikasi WireGuard.
4. Klik tombol lagi untuk memutus. Klik wilayah lain untuk pindah.

Jika server tidak merespons, aplikasi pindah ke wilayah cadangan dengan aturan yang sama
seperti di Android. Menutup jendela tidak memutus VPN: selama VPN aktif, aplikasi tetap
berjalan di latar belakang agar pindah otomatis tetap bekerja. Jalankan aplikasi lagi
untuk membuka jendelanya dan memutus VPN. **Buat ulang konfigurasi perangkat** dipakai
bila perangkat dicabut di web. Konfigurasi disimpan di
`%LOCALAPPDATA%\SismulNet\desktop`. **Keluar** memutus VPN dan menghapus konfigurasi dari PC.

### Kehilangan konfigurasi

Buka perangkat dari daftar, lalu pilih **Buat konfigurasi baru**. Konfigurasi lama
langsung dicabut dari node dan konfigurasi baru ditampilkan satu kali. Hapus tunnel lama
dari aplikasi WireGuard dan gunakan yang baru.

### Mencabut akses

Buka perangkat, lalu pilih **Cabut akses**. Statusnya menjadi **Sedang dicabut**, lalu
**Dicabut** setelah node menghapus peer. Cabut akses perangkat yang hilang atau tidak
dipakai lagi.

### Mencari perangkat

Di atas daftar perangkat, ketik nama atau alamat di kolom **Cari**, atau saring menurut
**Status** dan **Wilayah**. Daftar menampilkan 20 perangkat per halaman. Tautan halaman
yang sedang dibuka bisa disimpan sebagai bookmark.

### Arti indikator

| Indikator | Arti |
|---|---|
| Menunggu / Terdaftar / Sedang dicabut / Dicabut | Status peer di node. **Terdaftar** berarti kunci perangkat ada di daftar izin node, bukan berarti sedang terhubung. |
| Baru aktif (titik hijau berdenyut) | Ada handshake WireGuard dalam beberapa menit terakhir. |
| Tidak aktif / Belum pernah terdeteksi | Peer terpasang, tetapi tidak ada handshake baru-baru ini, atau belum pernah sama sekali. |
| Belum terpantau | Node belum bisa dihubungi baru-baru ini, jadi aktivitas tidak diketahui. |
| Peta wilayah | Lokasi node. Hijau berarti beroperasi, kuning terganggu, merah tidak terjangkau atau bermasalah. |

## Untuk admin

Menu **Admin** hanya tampil untuk akun dengan peran admin.

### Mengelola pengguna

**Admin → Pengguna**:

- **Buat akun**: isi email, nama tampilan, peran dan **Kata sandi awal**. Berikan kata
  sandi itu kepada pengguna lewat jalur yang aman.
- **Nonaktifkan**: sesi pengguna langsung berakhir dan semua perangkatnya dicabut.
- **Aktifkan kembali**: pengguna bisa masuk lagi, tetapi perangkat lama tidak kembali.

Mengatur ulang kata sandi dilakukan di terminal server:

```
sismulnet -config <application.json> -reset-password pengguna@contoh.ac.id
```

### Memantau node

**Admin → Node dan peer** menampilkan peta, topologi, kartu tiap wilayah, grafik transfer,
dan daftar kendala. Setiap kartu wilayah memuat status node, jumlah peer, waktu
**Sinkron terakhir**, dan galat sinkronisasi terakhir jika ada.

Tombol pada kartu wilayah:

| Tombol | Fungsi |
|---|---|
| **Uji koneksi SSH** | Menghubungi node lewat akun SSH status (hanya baca). Berhasil berarti kunci host SSH cocok dengan yang disematkan, WireGuard berjalan, dan kunci publik node sama dengan catatan basis data. Tidak mengubah apa pun. |
| **Sinkronkan sekarang** | Membangunkan reconciler wilayah itu tanpa menunggu jadwal berikutnya. |
| **Tutup untuk perangkat baru** / **Buka untuk perangkat baru** | Menutup wilayah dari pilihan pengguna, misalnya sebelum perawatan node. Perangkat yang sudah ada tetap berjalan dan pencabutan tetap diproses. |

Semua tindakan ini tercatat di **Log audit**.

### Peer di luar pengelolaan

Peer yang ada di node tetapi tidak ada di basis data tampil di **Peer di luar
pengelolaan**. Peer yang dilindungi (misalnya peer manajemen) tidak bisa dihapus. Untuk
yang lain, pilih **Hapus**; penghapusan dicatat dan dijalankan oleh reconciler.

### Menambah wilayah

Ikuti [DEPLOYMENT.md](DEPLOYMENT.md): siapkan node dengan `scripts/node/provision-node.sh`,
periksa dengan `verify-node.sh`, lalu tambahkan satu entri node pada konfigurasi aplikasi
(`id`, `region`, `endpoint`, `public_key`, `subnet` 10.8.x.0/24 yang unik, dan target SSH).
Tambahkan `latitude` dan `longitude` agar node tampil di peta. Pada codespace, entri yang
sama ditambahkan ke secret `SISMULNET_NODES` ([CODESPACE.md](CODESPACE.md)).
