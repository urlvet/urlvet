# Pemecahan masalah

<!-- languages -->

[English](../troubleshooting.md) · [中文](../zh/troubleshooting.md) · [Español](../es/troubleshooting.md) · [Português (Brasil)](../pt-BR/troubleshooting.md) · [日本語](../ja/troubleshooting.md) · [Français](../fr/troubleshooting.md) · [Русский](../ru/troubleshooting.md) · [Deutsch](../de/troubleshooting.md) · [한국어](../ko/troubleshooting.md) · **Bahasa Indonesia** · [Türkçe](../tr/troubleshooting.md) · [Tiếng Việt](../vi/troubleshooting.md)

<!-- /languages -->

Cari masalah Anda di bawah ini dan ikuti langkah-langkahnya. Setiap judul adalah hal yang Anda lihat di layar.

**Tidak yakin apa yang salah?** Lihat log, yaitu pesan yang ditulis url.vet selama berjalan. Beberapa baris terakhir biasanya menyebutkan masalahnya.

```bash
make logs        # tekan Ctrl+C untuk keluar
```

Untuk versi pengembangan, gunakan `make dev-logs`.

## url.vet tidak mau berjalan

### `"/app/.env": not found`

**Penyebab:** file pengaturan Anda tidak ada.

**Solusi:** buat filenya, lalu tambahkan kunci rahasia Anda seperti dijelaskan di [Instalasi, langkah 3](setup.md#langkah-3-tambahkan-dua-kunci-rahasia).

```bash
cp server/.env.example server/.env
```

### `ADMIN_JWT_SECRET is not set`

**Penyebab:** kunci rahasia yang wajib diisi masih kosong, jadi backend berhenti lalu mencoba lagi, berulang-ulang.

**Solusi:** jalankan `openssl rand -hex 32`, tempelkan hasilnya setelah `ADMIN_JWT_SECRET=` di `server/.env`, lalu jalankan `make start`.

### `permission denied` saat terhubung ke Docker

**Penyebab:** di Linux, hanya pengguna tertentu yang boleh memakai Docker.

**Solusi:** tambahkan diri Anda ke grup tersebut, lalu keluar dari akun dan masuk lagi. Lakukan ini hanya untuk orang yang Anda percaya, karena ini memberi kendali penuh atas komputer:

```bash
sudo usermod -aG docker $USER
```

### `Cannot connect to the Docker daemon`

**Penyebab:** Docker tidak berjalan.

**Solusi:** buka Docker Desktop dan tunggu sampai ada keterangan bahwa Docker sudah berjalan. Di server Linux, jalankan `sudo systemctl start docker`.

### `port is already allocated`

**Penyebab:** program lain sedang memakai port yang sama. Port itu seperti nomor pintu, dan setiap nomor hanya bisa dipakai oleh satu program. url.vet memerlukan 8080 dan 3000.

**Solusi:** sering kali penyebabnya adalah versi url.vet yang satunya. Hentikan keduanya dengan `make down` dan `make dev-down`, lalu coba lagi. Jika tidak membantu, jalankan `docker ps` dan cari `8080` atau `3000` di daftarnya.

### Saya mengubah pengaturan, tetapi tidak ada yang berubah

**Penyebab:** pengaturan disalin ke dalam saat url.vet dibangun, jadi memulai ulang saja tidak cukup.

**Solusi:** jalankan `make start`, yang akan membangunnya lagi.

## Situs web terbuka, tetapi pemeriksaan gagal

Pertama, lihat apakah backend berjalan:

```bash
curl http://localhost:8080/health
```

Jika Anda tidak melihat `{"status":"ok"}`, lihat log. Jika Anda melihatnya, berarti situs web tidak bisa menjangkau backend. Untuk mengetahui sebabnya, buka situs web, tekan `F12`, pilih tab **Network**, lalu periksa sebuah tautan. Permintaan yang gagal tampil berwarna merah.

### Permintaan merah menuju `localhost`, padahal situsnya ada di internet

**Penyebab:** situs web tidak pernah diberi tahu alamat API Anda, jadi ia mencarinya di komputer masing-masing pengunjung.

**Solusi:** taruh alamatnya di `web/website/.env`, lalu jalankan `make start`. Lihat [Deployment](deployment.md#1-unduh-dan-atur).

### Muncul tulisan `CORS`, atau `403`

**Penyebab:** backend hanya menerima permintaan dari situs web yang ada di daftarnya, dan situs Anda tidak ada di sana.

**Solusi:** di `server/.env`, isi `CORS_ALLOWED_ORIGINS` dengan alamat situs web Anda, misalnya `https://yourdomain.com`. Sertakan `https://` dan jangan tulis `/` di akhir. Lalu jalankan `make start`.

### Muncul tulisan `mixed content`

**Penyebab:** situs web Anda memakai `https://`, tetapi diberi alamat API yang diawali `http://`. Browser memblokirnya.

**Solusi:** gunakan alamat `https://` di `web/website/.env`, lalu jalankan `make start`.

## Hasil

### Pratinjau halaman tidak muncul

Kesimpulannya tetap benar, karena pratinjau dibuat secara terpisah. Beberapa situs memblokir pengunjung otomatis, jadi beberapa pratinjau yang tidak muncul itu wajar.

Jika *semua* pratinjau tidak muncul, jalankan `docker ps` dan periksa apakah `urlvet-chrome` ada di daftarnya. Jika tidak ada, jalankan `make up`.

### Hasilnya menyebutkan ada pemeriksaan yang tidak selesai

Sebuah situs atau layanan terlalu lama menjawab. Periksa tautannya lagi; hasil yang tidak lengkap tidak disimpan, jadi Anda akan mendapat hasil baru.

Jika ini terjadi pada setiap tautan, mungkin firewall server Anda memblokir lalu lintas keluar. url.vet memerlukan port keluar 53, 80, 443, dan 43.

### Saya mengubah aturan deteksi, tetapi hasilnya sama

Hasil disimpan selama 24 jam. [Hapus hasil yang tersimpan](maintenance.md#mengelola-cache) dan periksa lagi.

### Kesimpulannya salah

Mohon maaf. Gunakan tombol lapor di halaman hasil, atau [beri tahu kami di GitHub](https://github.com/urlvet/urlvet/issues) dan sertakan tautannya.

## Batas

### Semua orang mendapat pesan "too many requests" (terlalu banyak permintaan) pada saat yang sama

**Penyebab:** backend mengira semua pengunjung Anda adalah satu orang, biasanya karena yang terlihat adalah alamat proxy Anda, bukan alamat mereka.

**Solusi:** lihat [IP klien dan batas permintaan](configuration.md#ip-klien-dan-batas-permintaan).

### Log menyebutkan `rate limiting disabled`

**Penyebab:** backend tidak bisa menjangkau cache saat mulai berjalan, jadi permintaan tidak dibatasi.

**Solusi:** jalankan `docker ps` dan pastikan `urlvet-valkey` berstatus `healthy`. Lalu mulai ulang backend:

```bash
docker compose -f docker/prod/docker-compose.prod.yml restart backend
```

## Halaman admin

### `admin access not configured`

Anda belum mengatur kata sandi. Lihat [Keamanan](security.md#mengatur-kata-sandi-admin).

### Kata sandi saya benar, tetapi ditolak

Buka `server/.env` dan pastikan hash-nya diapit tanda kutip tunggal:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Perbaiki jika perlu, lalu jalankan `make start`.

## Masih buntu?

Bertanyalah di [Discussions](https://github.com/urlvet/urlvet/discussions). Ceritakan apa yang Anda lakukan, apa yang Anda harapkan, dan apa yang terjadi, lalu sertakan baris-baris terakhir log. **Hapus dulu kata sandi dan kunci rahasia.**

Jika Anda merasa menemukan masalah keamanan, [laporkan secara pribadi](security-policy.md) saja.

<!-- translated from docs/troubleshooting.md 417c98eb36f5 -->
