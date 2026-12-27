# Keamanan

<!-- languages -->

[English](../security.md) · [中文](../zh/security.md) · [Español](../es/security.md) · [Português (Brasil)](../pt-BR/security.md) · [日本語](../ja/security.md) · [Français](../fr/security.md) · [Русский](../ru/security.md) · [Deutsch](../de/security.md) · [한국어](../ko/security.md) · **Bahasa Indonesia** · [Türkçe](../tr/security.md) · [Tiếng Việt](../vi/security.md)

<!-- /languages -->

Halaman ini membahas dua hal: mengatur kata sandi admin, dan cara url.vet mencegah tautan berbahaya merusak server Anda.

Menemukan masalah keamanan? Mohon [laporkan secara pribadi](security-policy.md).

## Autentikasi admin

Halaman admin (`/admin` di situs web Anda) menampilkan pemeriksaan terbaru, kesalahan, dan laporan dari pengguna. Halaman ini dilindungi oleh satu kata sandi yang Anda pilih.

url.vet tidak pernah menyimpan kata sandi itu sendiri. Yang disimpan adalah *hash*: versi teracak yang bisa dipakai untuk memeriksa kata sandi, tetapi tidak bisa diubah kembali menjadi kata sandi. Jika seseorang melihat hash itu, ia tetap tidak mendapatkan kata sandi Anda.

### Mengatur kata sandi admin

**Langkah 1: Ubah kata sandi Anda menjadi hash**

Pilih kata sandi yang panjang; empat kata acak atau lebih sudah bagus. Lalu pilih salah satu dari dua cara ini. Keduanya menghasilkan jenis hash yang sama.

| | Cocok untuk |
|---|---|
| [Opsi A: situs web](#opsi-a-lewat-situs-web) | Cara termudah. Tanpa perintah |
| [Opsi B: terminal](#opsi-b-lewat-terminal) | Cara paling pribadi. Kata sandi Anda tidak pernah meninggalkan komputer Anda. Untuk Mac, Linux, dan WSL |

#### Opsi A: lewat situs web

> **Gunakan kata sandi baru yang tidak Anda pakai di tempat lain.** Anda mengetiknya di situs web yang tidak dikelola url.vet. Untuk server publik, kami menyarankan Opsi B.

1. Buka [argon2.online](https://argon2.online).
2. Isi formulirnya:

   | Kolom | Yang diisikan |
   |---|---|
   | Plain Text Input | Kata sandi Anda |
   | Salt | Sekitar 16 huruf dan angka acak. Anda tidak perlu mengingatnya |
   | Parallelism Factor | `4` |
   | Memory Cost | `65536` |
   | Iterations | `3` |
   | Hash Length | `32` |

3. Jika Anda bisa memilih jenisnya, pilih **Argon2id**.
4. Buat hash-nya dan salin **Encoded Form**. Isinya harus diawali `$argon2id$`. Jika diawali `$argon2i$` atau `$argon2d$`, ubah jenisnya menjadi Argon2id dan coba lagi.

Sekarang lanjutkan ke Langkah 2.

#### Opsi B: lewat terminal

Jalankan perintah ini satu per satu:

```bash
read -rs PW
```

Ketik kata sandi Anda dan tekan Enter. Tidak ada yang muncul di layar saat Anda mengetik. Itu normal.

```bash
printf %s "$PW" | docker run --rm -i alpine sh -c \
  'apk add -q argon2 && argon2 "$(head -c 16 /dev/urandom | base64)" -id -t 3 -m 16 -p 4 -l 32 -e'
```

Perintah ini menampilkan hash, satu baris panjang yang diawali `$argon2id$`. Salin semuanya. Lalu buat terminal melupakan kata sandi Anda:

```bash
unset PW
```

**Langkah 2: Simpan hash**

Buka `server/.env`, cari `ADMIN_PASSWORD_HASH`, dan tempelkan hash di antara tanda kutip tunggal:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Biarkan tanda kutip tunggalnya. Tanpa tanda kutip itu, sebagian hash hilang dan kata sandi Anda tidak akan berfungsi.

**Langkah 3: Pastikan kunci rahasia untuk masuk sudah ada**

Di file yang sama, `ADMIN_JWT_SECRET` harus berisi nilai. Jika Anda mengikuti [panduan instalasi](setup.md#langkah-3-tambahkan-dua-kunci-rahasia), nilainya sudah ada. Jika belum, jalankan `openssl rand -hex 32` dan tempelkan hasilnya setelah `=`.

url.vet memakai kunci rahasia ini untuk mengenali Anda setelah masuk. Jika Anda mengubahnya nanti, semua orang akan dikeluarkan.

**Langkah 4: Mulai ulang dengan pengaturan baru**

```bash
make start
```

Di Windows, gunakan [perintah Windows](setup.md#menjalankan-di-windows). Untuk versi pengembangan, gunakan `make dev-restart`.

### Masuk

Buka `/admin` di situs web Anda dan masukkan kata sandi Anda. Anda tetap masuk selama 24 jam, atau sampai Anda menutup tab.

Setelah 5 percobaan dalam satu menit, Anda harus menunggu sampai menit itu berakhir. Ini memperlambat orang yang mencoba menebak kata sandi Anda, tetapi tidak menghentikannya, jadi kata sandi yang panjang tetap penting.

## Perlindungan SSRF

**Bahayanya.** url.vet membuka tautan yang dikirim orang tak dikenal. Seseorang bisa mengirim tautan yang mengarah ke *dalam* jaringan Anda, misalnya halaman pengaturan router Anda, dan mencoba membuat url.vet memperlihatkan sesuatu yang bersifat pribadi. Trik ini disebut *server-side request forgery*, atau SSRF.

**Perlindungannya.** url.vet hanya terhubung ke alamat di internet publik. Ada tiga lapisan:

1. **Setiap koneksi diperiksa.** Sebelum backend terhubung ke mana pun, ia mencari alamatnya dan menolak jika alamat itu pribadi. Kemudian ia terhubung tepat ke alamat yang sudah diperiksanya, jadi alamat itu tidak bisa ditukar di antaranya.
2. **Chrome juga diperiksa.** Pratinjau halaman diambil oleh browser Chrome sungguhan, dan sebuah halaman bisa mencoba memuat alamat lain setelah terbuka. Semua lalu lintas Chrome melewati filter di backend yang menerapkan aturan yang sama.
3. **Chrome dikurung.** Chrome berjalan di jaringan Docker pribadinya sendiri, tanpa jalan untuk mencapai internet, cache, atau layanan Anda yang lain kecuali melalui filter itu.

## Perlindungan situs web

Situs web memberi browser dua aturan tambahan:

- **Situs lain tidak bisa menampilkan url.vet di dalam halaman mereka.** Jika bisa, seseorang dapat menyembunyikan halaman admin di bawah halamannya sendiri dan menjebak Anda agar mengekliknya.
- **Hanya skrip milik situs web itu sendiri yang boleh berjalan.** Jika seseorang berhasil menyelundupkan kode ke sebuah halaman, browser akan menolak menjalankannya.

## Untuk developer

- Pemeriksaannya adalah `SafeDialContext` di `server/internal/service/checks/safedial.go`. Kode baru yang terhubung ke alamat yang diambil dari tautan, atau dari jawaban server lain, wajib memakai `SafeDialContext` atau `NewSafeHTTPClient`.
- Filter Chrome ada di `server/internal/service/screenshot/proxy.go`. Filter ini memilih port yang kosong dan hanya menerima koneksi dari Chrome.
- Jika Anda menjalankan Chrome sendiri, jalankan dengan `--force-webrtc-ip-handling-policy=disable_non_proxied_udp`, yang mencegah satu jenis lalu lintas (WebRTC) melewati jalan di luar filter.
- `CHROME_URL` harus mengarah langsung ke Chrome, tidak melalui NAT atau load balancer, karena Chrome harus bisa terhubung balik ke backend. Jika tidak bisa, pratinjau gagal. Pratinjau tidak pernah beralih ke koneksi tanpa filter.
- Header keamanan situs web ada di `web/website/src/hooks.server.ts`, dan di `docker/prod/Caddyfile` untuk Docker. Jaga agar keduanya sama. Aturan skrip (CSP) ada di `web/website/vite.config.ts`. Jika suatu saat situs web memerlukan skrip dari tempat lain, tambahkan alamatnya di sana.

<!-- translated from docs/security.md da409a38b55e -->
