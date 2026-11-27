# Video 2: Tutorial SismulNet

**Target 5 menit 30 detik.** Pakai satu jendela Edge biasa dan satu akun admin. Ikuti langkah dari atas. Bacakan bagian **Ucapkan**.

## 00:00-00:55 Buka situs dan masuk

**Lakukan.** Buka [halaman masuk](http://127.0.0.1:8081/login). Kalau situs sudah terbuka, langsung mulai rekaman. Jika browser tidak bisa menjangkaunya, jalankan ini dari PowerShell, tunggu `Demo ready.`, lalu buka URL login lagi.

```powershell
cd C:\sismul-net
.\scripts\windows\Start-Demo.ps1
```

Isi **Email** dengan `admin@sismulnet.local`. **Jeda rekaman.** Tekan `Win+R`, masukkan perintah berikut, lalu `Enter`.

```text
notepad "%LOCALAPPDATA%\SismulNet\control-plane\admin-credentials.txt"
```

Salin teks setelah `password: `. Tutup Notepad. Tempel di **Kata sandi**, klik tombol biru **Masuk**, dan tutup tawaran simpan kata sandi jika muncul. Lanjutkan rekaman di **Semua perangkat**. Jika halaman login langsung mengarah ke **Semua perangkat** karena admin sudah masuk, lanjutkan dari dasbor.

**Ucapkan.**

> Buka SismulNet di alamat 127.0.0.1 port 8081. Masuk dengan email dan kata sandi akun. Kita sampai di dasbor, tempat kita bisa melihat daftar perangkat, status, dan wilayah. Untuk menambah perangkat, klik tombol Tambah perangkat di kanan atas daftar.

## 00:55-01:55 Daftarkan perangkat

**Lakukan.** Klik **+ Tambah perangkat**. Isi **Nama perangkat** dengan `Laptop Tutorial`. Kalau mengulang pengambilan, gunakan `Laptop Tutorial 2` sampai selesai. Klik **Laptop**, pilih **Prototipe WSL2 lokal**, lalu pilih **Seluruh trafik internet**.

**Ucapkan.**

> Saya pakai nama Laptop Tutorial. Pilih jenis perangkat, lalu pilih wilayah tempat tunnel berakhir. Di laptop demo ini pilihannya Prototipe WSL2 lokal. Saya pilih Seluruh trafik internet agar trafik IPv4 klien melewati node. Setelah semua diisi, klik Buat perangkat.

**Lakukan.** **Jeda sebelum klik Buat perangkat.** Di halaman berikutnya, QR ada di kartu kiri. Klik **Unduh .conf** di kartu kanan. Jika browser menanyakan tempat penyimpanan, pilih **Downloads** lalu klik **Save**. Catat nama file `sn-….conf` yang muncul di daftar unduhan, lalu tutup daftar itu tanpa membuka file. Klik **Lihat perangkat** di kanan bawah kartu konfigurasi. Lanjutkan rekaman saat detail perangkat tampil.

**Ucapkan.**

> Tadi saya simpan file dari tombol Unduh .conf. Kalau memakai ponsel yang bisa menjangkau node, buka WireGuard, tekan tombol tambah, lalu pilih pindai kode QR. Untuk file, gunakan pilihan impor dari file di aplikasi WireGuard. Di video ini saya tutup halaman konfigurasi karena QR dan file memuat kunci privat. Kalau filenya hilang, cabut akses perangkat lama dan buat yang baru.

## 01:55-03:00 Cek status dan sambungan

**Lakukan.** Di detail **Laptop Tutorial**, tunjuk **Aktif**, **Belum pernah terdeteksi**, **Handshake terakhir**, dan **Transfer**. Jika masih **Menunggu**, tunggu beberapa detik. Tekan `Win+R`, jalankan `notepad "C:\sismul-net\docs\FINAL_VERIFICATION.md"`, lalu cari `Live end-to-end` dengan `Ctrl+F`. Tunjuk baris **PASS ping VPN gateway**, **PASS recent handshake**, dan **Client transfer**. Kembali ke Edge.

**Ucapkan.**

> Aktif berarti peer sudah dipasang di node. Belum pernah terdeteksi berarti perangkat yang baru dibuat belum melakukan handshake. Di video ini saya tidak mengaktifkan klien baru. Ini hasil uji sebelumnya dengan klien terisolasi. Gateway menjawab, handshake tercatat, dan WireGuard mengirim serta menerima data. Untuk perangkat yang sudah menyambung, waktu handshake terakhir dan angka transfer tadi bisa diperiksa dari halaman detail.

## 03:00-04:10 Cabut akses

**Lakukan.** Di detail **Laptop Tutorial**, klik **Cabut akses** di bawah informasi perangkat. Klik **OK**. Tunggu label **Dicabut** dan **Peer sudah dihapus**, lalu tunjuk **Riwayat status**. Pindah sebentar ke laporan yang sudah terbuka. Cari `revoked client can no longer reach` dan tunjuk baris **PASS**. Kembali ke Edge.

**Ucapkan.**

> Kalau perangkatnya sudah tidak dipakai, klik Cabut akses dan konfirmasi. Saat muncul Dicabut, node sudah menghapus peer. Riwayatnya tetap ada di bawah. Pada pengujian sebelumnya, klien yang awalnya bisa mencapai gateway kemudian kehilangan akses ke gateway dan internet lewat tunnel setelah peer dicabut.

Jika sesudah 15 detik masih **Sedang dicabut**, katakan, “Permintaan sudah masuk. Statusnya masih menunggu konfirmasi node.” Lanjutkan ke langkah berikutnya tanpa menekan tombol lagi.

## 04:10-05:30 Cek admin dan keluar

**Lakukan.** Klik **Log audit** di menu atas dan tunjuk kejadian **Dicabut** untuk **Laptop Tutorial** jika sudah muncul. Klik **Node dan peer** dan tunjuk **Node beroperasi**. Terakhir, klik **Keluar** di kanan atas. Tahan layar **Masuk ke SismulNet** sampai narasi selesai, lalu hentikan rekaman.

**Ucapkan.**

> Dari Log audit, admin bisa melihat kapan perangkat dibuat dan kapan aksesnya dicabut. Menu Node dan peer menunjukkan kondisi node yang dipakai. Terakhir, klik Keluar. Itu tadi alurnya dari menambah perangkat, menyimpan konfigurasi, membaca status, sampai mencabut akses. Terima kasih.

**Sesudah rekaman.** Tekan `Ctrl+J` di Edge. Pada file `sn-….conf` yang tadi diunduh, klik **Show in folder** lalu hapus file yang dipilih. Jangan buka isinya.
