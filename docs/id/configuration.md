# Konfigurasi

<!-- languages -->

[English](../configuration.md) · [中文](../zh/configuration.md) · [Español](../es/configuration.md) · [Português (Brasil)](../pt-BR/configuration.md) · [日本語](../ja/configuration.md) · [Français](../fr/configuration.md) · [Русский](../ru/configuration.md) · [Deutsch](../de/configuration.md) · [한국어](../ko/configuration.md) · **Bahasa Indonesia** · [Türkçe](../tr/configuration.md) · [Tiếng Việt](../vi/configuration.md)

<!-- /languages -->

Halaman ini memuat semua pengaturan yang bisa Anda ubah. Kebanyakan orang hanya memerlukan beberapa: mulailah dari [pengaturan terpenting](#pengaturan-terpenting) dan biarkan sisanya.

## Cara kerja pengaturan

Pengaturan disimpan di file teks kecil bernama `.env`. Setiap baris berisi nama, tanda sama dengan, dan nilai, tanpa spasi di sekitar `=`:

```
PORT=8080
```

Ada tiga file:

| File | Kegunaannya | Buat dengan menyalin |
|---|---|---|
| `server/.env` | Backend, yang melakukan pemeriksaan | `server/.env.example` |
| `docker/prod/.env` | Kata sandi cache | `docker/prod/.env.sample` |
| `web/website/.env` | Situs web | `web/website/.env.sample` |

Versi pengembangan memakai `docker/dev/.env`, bukan `docker/prod/.env`.

**Setelah mengubah pengaturan, jalankan `make start`.** Pengaturan disalin ke dalam saat url.vet dibangun, jadi memulai ulang saja tidak cukup. Untuk versi pengembangan, jalankan `make dev-restart`.

File-file ini berisi kunci rahasia. Jangan membagikannya atau mengunggahnya ke mana pun.

## Pengaturan terpenting

| Pengaturan | File | Kapan diperlukan |
|---|---|---|
| `ADMIN_JWT_SECRET` | `server/.env` | Selalu. Backend tidak mau berjalan tanpanya |
| `CACHE_PASSWORD` | `docker/prod/.env` | Selalu |
| `ADMIN_PASSWORD_HASH` | `server/.env` | Untuk memakai halaman admin |
| `CORS_ALLOWED_ORIGINS` | `server/.env` | Jika orang lain memakai salinan Anda lewat internet |
| `PUBLIC_BASE_URL` | `web/website/.env` | Jika orang lain memakai salinan Anda lewat internet |

Untuk membuat kunci rahasia acak, jalankan `openssl rand -hex 32`.

## Backend (`server/.env`)

### Umum

| Pengaturan | Jika dibiarkan kosong | Fungsinya |
|---|---|---|
| `ENV` | Berjalan dalam mode biasa | `DEV` menampilkan log berwarna yang lebih rinci dan menambahkan halaman uji untuk developer. Gunakan `PROD` di server sungguhan |
| `PORT` | `8080` | Port yang dipakai backend. Docker mengaturnya untuk Anda |
| `CORS_ALLOWED_ORIGINS` | Semua situs web diizinkan | Situs web mana yang boleh memakai backend Anda. Tulis alamat lengkap situs web Anda, misalnya `https://yourdomain.com`, tanpa `/` di akhir. Jika lebih dari satu, pisahkan dengan koma. Jika situs web Anda sendiri tidak tercantum, pemeriksaannya gagal |
| `CHROME_URL` | Memakai Chrome di komputer yang sama | Lokasi Chrome yang mengambil pratinjau halaman. Docker mengaturnya untuk Anda |
| `REPORTS_FILE` | `data/reports.jsonl` | Tempat menyimpan laporan "hasil ini salah" yang dikirim orang |

### Halaman admin

| Pengaturan | Jika dibiarkan kosong | Fungsinya |
|---|---|---|
| `ADMIN_JWT_SECRET` | **Backend tidak mau berjalan** | Kunci rahasia acak yang menjaga sesi masuk admin tetap aman |
| `ADMIN_PASSWORD_HASH` | Tidak ada yang bisa masuk | Versi teracak dari kata sandi admin. Lihat [cara membuatnya](security.md#mengatur-kata-sandi-admin). Biarkan tanda kutip tunggal yang mengapitnya |

### Log

| Pengaturan | Jika dibiarkan kosong | Fungsinya |
|---|---|---|
| `LOG_DIR` | File log tidak disimpan | Folder untuk file log, satu file per hari. Di server, gunakan `data/logs`: file di tempat lain akan hilang saat pembaruan berikutnya |
| `LOG_TIMEZONE` | `UTC` | Zona waktu untuk jam di log, misalnya `Asia/Kolkata` atau `America/New_York` |

### Cache

Cache mengingat hasil terbaru, jadi memeriksa tautan yang sama lagi langsung selesai. Cache berjalan pada program bernama Valkey, yang cara kerjanya sama seperti Redis.

Dengan Docker, Anda bisa mengabaikan pengaturan ini. Docker mengatur dua yang pertama sendiri, dengan kata sandi dari `docker/prod/.env`.

| Pengaturan | Jika dibiarkan kosong | Fungsinya |
|---|---|---|
| `CACHE_ADDR` | `urlvet-valkey-dev:6379` | Lokasi cache. Tanpa Docker, gunakan `localhost:6379` |
| `CACHE_PASSWORD` | Tanpa kata sandi | Kata sandi cache |
| `CACHE_DB` | `0` | Nomor database yang dipakai |
| `CACHE_POOL_SIZE` | `50` | Berapa banyak koneksi ke cache yang bisa terbuka sekaligus |
| `CACHE_MIN_IDLE_CONNS` | `10` | Berapa banyak koneksi yang selalu disiapkan |

### IP klien dan batas permintaan

Untuk mencegah penyalahgunaan, setiap pengunjung bisa membuat 20 permintaan per menit. url.vet membedakan pengunjung berdasarkan alamat IP mereka, yaitu angka yang mengenali sebuah koneksi di internet.

**Kebanyakan orang tidak perlu mengubah apa pun di sini.** Cari keadaan Anda:

| Keadaan Anda | Yang perlu dilakukan |
|---|---|
| Anda memakai url.vet hanya di komputer Anda sendiri | Tidak ada |
| Caddy, nginx, atau Traefik di server yang sama | Tidak ada. Untuk nginx, salin pengaturan dari [Deployment](deployment.md#4-alternatif-nginx) |
| Cloudflare di depan Caddy atau nginx | Tidak ada di sini, tetapi [ubah pengaturan proxy Anda](deployment.md#di-belakang-cloudflare) |
| Proxy di mesin yang berbeda | Tidak ada jika proxy itu punya alamat pribadi. Jika tidak, `TRUSTED_PROXIES=<alamatnya>` |
| Cloudflare terhubung langsung ke backend | `TRUSTED_PLATFORM=cloudflare`, dan [siapkan firewall](deployment.md#5-firewall) |
| Fly.io atau Google App Engine | `TRUSTED_PLATFORM=flyio` atau `TRUSTED_PLATFORM=google-app-engine` |
| Tanpa proxy sama sekali | Tidak ada, atau `TRUSTED_PROXIES=none` agar lebih ketat |

**Apa itu proxy?** Program seperti Caddy atau nginx yang berdiri di depan url.vet dan meneruskan pengunjung kepadanya.

**Mengapa pengaturan ini ada.** Di belakang proxy, setiap pengunjung tampak datang dari alamat proxy. Karena itu, proxy menambahkan catatan pada setiap permintaan (header bernama `X-Forwarded-For` atau `X-Real-IP`) berisi alamat asli pengunjung. Tetapi siapa pun bisa menulis catatan palsu dan berpura-pura menjadi pengunjung baru setiap kali. Jadi url.vet hanya memercayai catatan dari proxy yang dipercayainya.

| Pengaturan | Jika dibiarkan kosong | Fungsinya |
|---|---|---|
| `TRUSTED_PROXIES` | Memercayai komputer ini dan jaringan pribadi | Proxy mana yang dipercaya: alamat atau rentang IP, dipisahkan koma. `none` tidak memercayai siapa pun. `all` memercayai semua orang, sehingga siapa pun bisa mengakali batasnya |
| `TRUSTED_PLATFORM` | Tidak dipakai | Untuk layanan seperti Cloudflare yang terhubung *langsung* ke backend: `cloudflare`, `flyio`, `google-app-engine`, atau nama sebuah header |

Yang perlu diketahui:

- **Jika semua orang mencapai batas pada saat yang sama**, berarti backend melihat alamat proxy Anda, bukan alamat pengunjung. Backend juga menulis peringatan di log. Tambahkan proxy Anda ke `TRUSTED_PROXIES`.
- **`TRUSTED_PROXIES` menggantikan daftar bawaan**, bukan menambahkannya, jadi sertakan semua proxy yang Anda pakai.
- **Jika Anda memakai `TRUSTED_PLATFORM`, pastikan hanya platform itu yang bisa menjangkau backend**, misalnya dengan firewall yang hanya mengizinkan rentang IP-nya. Jika tidak, siapa pun yang terhubung langsung bisa memalsukan alamatnya. Di server sewaan, gunakan [firewall dari penyedia Anda](deployment.md#5-firewall), karena Docker melewati firewall bawaan Linux (UFW).
- **Jika ada proxy di server Anda di antara platform itu dan url.vet**, jangan gunakan `TRUSTED_PLATFORM`. Ubah pengaturan proxy-nya saja.
- **Jaringan pribadi mencakup jaringan rumah atau kantor Anda.** Seseorang di jaringan itu bisa memalsukan alamatnya. Jika itu membuat Anda khawatir, isi `TRUSTED_PROXIES` dengan alamat proxy Anda saja.

<details>
<summary>Detail teknis</summary>

Alamat yang dipercaya secara bawaan adalah `127.0.0.0/8`, `::1`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, dan `fc00::/7`. Proxy yang berjalan di host Docker terhubung dari gateway Docker (`172.17.0.1` atau yang serupa), jadi sudah tercakup.

`X-Forwarded-For` dibaca dari kanan ke kiri. Backend melewati alamat yang dipercaya dan memakai alamat pertama yang tidak dipercayainya, jadi apa pun yang ditambahkan pengunjung di bagian depan tidak pernah terbaca. Saat mulai berjalan, backend mencatat di log alamat mana saja yang dipercayainya.

</details>

### Daftar ancaman (juga `server/.env`)

Daftar ancaman (threat feed) adalah daftar tautan yang sudah dilaporkan sebagai phishing atau malware. url.vet mengunduhnya dan membandingkan setiap tautan dengan daftar itu. url.vet juga bisa bertanya kepada Google.

PhishTank berfungsi tanpa penyiapan apa pun. Yang lain opsional, dan **masing-masing punya aturan sendiri tentang siapa yang boleh memakainya**, jadi periksa kolom itu dulu.

| Sumber | Pengaturan | Biaya | Siapa yang boleh memakainya |
|---|---|---|---|
| [PhishTank](https://phishtank.org) | `FEED_PHISHTANK`. Sudah aktif; `0` mematikannya | Gratis, tanpa akun | Siapa saja, termasuk bisnis |
| [URLhaus](https://auth.abuse.ch) | `URLHAUS_AUTH_KEY`. Tambahkan kunci Anda untuk mengaktifkannya | Kunci gratis, tanpa kartu | Penggunaan nirlaba. Bisnis memerlukan langganan Spamhaus |
| Google Safe Browsing | `SAFE_BROWSING_API_KEY`. Tambahkan kunci Anda untuk mengaktifkannya | Gratis, tanpa kartu | Hanya penggunaan nonkomersial |
| Google Web Risk | `WEBRISK_API_KEY`. Tambahkan kunci Anda untuk mengaktifkannya | Memerlukan akun penagihan. 100.000 pemeriksaan per bulan gratis, lalu $0,50 per 1.000 | Siapa saja, termasuk bisnis |
| OpenPhish | `FEED_OPENPHISH`. `1` mengaktifkannya | Gratis | Hanya penelitian pribadi atau akademis. Memakainya untuk melindungi pelanggan memerlukan izin tertulis dari mereka |

**Bagaimana dengan privasi?** Daftar PhishTank, URLhaus, dan OpenPhish diunduh, jadi tidak ada yang diberi tahu tautan mana yang Anda periksa. Safe Browsing hanya mendapat potongan pendek teracak dari setiap tautan, terlalu sedikit untuk mengetahui tautan mana itu. **Web Risk mendapat tautan lengkapnya.** PhishTank ditanyai langsung tentang sebuah tautan hanya selama daftarnya belum dimuat.

Pengaturan lainnya:

| Pengaturan | Jika dibiarkan kosong | Fungsinya |
|---|---|---|
| `PHISHTANK_API_KEY` | Daftar diperbarui setiap 6 jam | Memperbarui daftar setiap jam. Saat ini PhishTank tidak menerima akun baru |
| `PHISHTANK_USER_AGENT` | Nama umum dipakai | Cara url.vet memperkenalkan diri. PhishTank meminta `phishtank/<nama pengguna Anda>` |
| `FEEDS_DIR` | `data/feeds` | Tempat menyimpan daftar yang diunduh |
| `THREAT_LOOKUPS` | Semua di atas berfungsi seperti biasa | `0` mematikan semua daftar dan semua pemeriksaan Google, untuk menguji deteksi url.vet sendiri |

Jika Anda memakai url.vet dengan lisensi komersial, Anda tetap harus mengikuti aturan setiap sumber.

## Docker Compose (`docker/prod/.env`)

| Pengaturan | Fungsinya |
|---|---|
| `CACHE_PASSWORD` | Kata sandi cache. Docker memberikannya ke cache dan backend, jadi hanya di sini Anda perlu mengisinya |

Versi pengembangan membaca pengaturan yang sama dari `docker/dev/.env`.

## Situs web (`web/website/.env`)

| Pengaturan | Jika dibiarkan kosong | Fungsinya |
|---|---|---|
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | Alamat backend Anda, diakhiri `/api/v1`, misalnya `https://api.yourdomain.com/api/v1`. Browser pengunjung Anda yang memakainya, jadi alamat ini harus bisa dijangkau dari internet |

Setiap pengunjung bisa melihat pengaturan yang diawali `PUBLIC_`, jadi jangan pernah menaruh kunci rahasia di dalamnya.

<!-- translated from docs/configuration.md eb1be69c6ed3 -->
