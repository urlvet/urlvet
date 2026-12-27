# Deployment

<!-- languages -->

[English](../deployment.md) · [中文](../zh/deployment.md) · [Español](../es/deployment.md) · [Português (Brasil)](../pt-BR/deployment.md) · [日本語](../ja/deployment.md) · [Français](../fr/deployment.md) · [Русский](../ru/deployment.md) · [Deutsch](../de/deployment.md) · [한국어](../ko/deployment.md) · **Bahasa Indonesia** · [Türkçe](../tr/deployment.md) · [Tiếng Việt](../vi/deployment.md)

<!-- /languages -->

Halaman ini menunjukkan cara memasang url.vet di server, agar orang lain bisa memakainya di alamat web Anda sendiri dengan koneksi `https://` yang aman.

Prosesnya sekitar satu jam. Anda akan mengetik perintah di server, tetapi semuanya bisa disalin dari sini. Jika Anda hanya ingin url.vet di komputer Anda sendiri, ikuti [Instalasi](setup.md) saja.

## Yang Anda perlukan

- **Server.** Ini adalah komputer yang selalu menyala, disewa dari perusahaan seperti DigitalOcean atau Hetzner. Pilih yang memakai Ubuntu 22.04 (atau Debian 12) atau yang lebih baru, dengan memori minimal 2 GB.
- **Nama domain**, misalnya `yourdomain.com`.
- **Docker** di server, versi 24 atau yang lebih baru. Ikuti [petunjuk dari Docker](https://docs.docker.com/engine/install/).
- **git**, **make**, dan **openssl**: `sudo apt install -y git make openssl`

### Arahkan domain Anda ke server

Anda memerlukan dua alamat, satu untuk situs web dan satu untuk backend yang melakukan pemeriksaan:

| Alamat | Dipakai untuk |
|---|---|
| `yourdomain.com` | Situs web |
| `api.yourdomain.com` | Backend (API) |

Di tempat Anda mengelola domain, buka pengaturan DNS dan tambahkan **A record** untuk masing-masing alamat, dengan alamat IP server Anda sebagai nilainya. Perlu beberapa menit sampai satu jam hingga perubahan ini berlaku.

Di seluruh halaman ini, ganti `yourdomain.com` dengan domain Anda sendiri.

---

## 1. Unduh dan atur

Hubungkan ke server Anda dengan `ssh`, lalu unduh url.vet:

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

**Buat file pengaturan backend:**

```bash
cp server/.env.example server/.env
```

Buka dengan `nano server/.env` dan ubah lima baris ini. Biarkan yang lain apa adanya. Untuk menyimpan, tekan `Ctrl+O`, lalu `Enter`. Untuk menutup, tekan `Ctrl+X`.

```env
ENV=PROD
CORS_ALLOWED_ORIGINS=https://yourdomain.com
ADMIN_PASSWORD_HASH='<hash kata sandi Anda>'
ADMIN_JWT_SECRET=<kunci rahasia acak>
LOG_DIR=data/logs
```

| Pengaturan | Isinya |
|---|---|
| `ENV` | `PROD`, untuk server sungguhan |
| `CORS_ALLOWED_ORIGINS` | Alamat situs web Anda, dengan `https://` dan tanpa `/` di akhir |
| `ADMIN_PASSWORD_HASH` | Versi teracak dari kata sandi admin Anda. Lihat [cara membuatnya](security.md#mengatur-kata-sandi-admin) |
| `ADMIN_JWT_SECRET` | Hasil dari `openssl rand -hex 32` |
| `LOG_DIR` | `data/logs`, agar log Anda tetap tersimpan saat Anda memperbarui url.vet |

**Buat kata sandi untuk cache.** Perintah ini membuat kata sandi acak dan menyimpannya:

```bash
echo "CACHE_PASSWORD=$(openssl rand -hex 32)" > docker/prod/.env
```

**Beri tahu situs web di mana backend berada:**

```bash
echo "PUBLIC_BASE_URL=https://api.yourdomain.com/api/v1" > web/website/.env
```

Jangan lewati langkah ini. Tanpanya, situs web terbuka tetapi setiap pemeriksaan gagal.

**Tambahkan daftar ancaman lain (opsional).** url.vet sudah memakai daftar tautan phishing dari PhishTank. Anda bisa menambahkan daftar lain dengan kunci gratis. Lihat [Daftar ancaman](configuration.md#daftar-ancaman-juga-serverenv), dan periksa aturan masing-masing tentang siapa yang boleh memakainya.

> **Jaga kerahasiaan kunci rahasia Anda.** Pengaturan Anda disalin ke dalam image Docker saat url.vet dibangun. Jangan unggah image backend ke tempat umum seperti Docker Hub.

---

## 2. Jalankan url.vet

```bash
make start
```

Pertama kali, prosesnya butuh beberapa menit. Perintah ini menjalankan empat bagian yang disebut container: situs web, backend, cache, dan browser Chrome yang mengambil pratinjau halaman.

Pastikan keempatnya berjalan:

```bash
docker compose -f docker/prod/docker-compose.prod.yml ps
```

Anda akan melihat `urlvet-web`, `urlvet-backend`, `urlvet-valkey`, dan `urlvet-chrome`. Lalu pastikan backend menjawab:

```bash
curl http://localhost:8080/health
```

Anda akan melihat `{"status":"ok"}`. Jika tidak, lihat [Pemecahan masalah](troubleshooting.md).

---

## 3. Reverse proxy (Caddy)

Sekarang url.vet sudah berjalan, tetapi hanya di dalam server Anda. *Reverse proxy* adalah pintu depannya: ia menerima pengunjung di alamat web Anda, menyiapkan koneksi `https://` yang aman, dan meneruskan mereka ke url.vet.

Kami menyarankan [Caddy](https://caddyserver.com), karena Caddy mengambil dan memperpanjang sertifikat keamanan untuk Anda.

**Pasang Caddy** langsung di server, bukan di Docker:

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install caddy
```

**Beri tahu Caddy tentang kedua alamat Anda.** Buka pengaturannya dengan `sudo nano /etc/caddy/Caddyfile`, hapus isinya, dan tempelkan ini dengan domain Anda sendiri:

```
yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080
}
```

**Muat pengaturan baru:**

```bash
sudo systemctl reload caddy
```

Sekarang buka `https://yourdomain.com` dan periksa sebuah tautan. Kunjungan pertama bisa memakan waktu beberapa detik selama Caddy mengambil sertifikat.

Selanjutnya, [siapkan firewall](#5-firewall). Lewati bagian berikut kecuali Anda memakai Cloudflare.

### Di belakang Cloudflare

Anda hanya memerlukan bagian ini jika memakai Cloudflare dengan awan oranye dinyalakan.

**Alasannya:** pengunjung kemudian mencapai server Anda lewat Cloudflare, jadi Caddy melihat alamat Cloudflare, bukan alamat mereka. url.vet membatasi jumlah permintaan dari setiap alamat, sehingga orang-orang yang tidak saling kenal akan berbagi satu batas dan saling menghalangi. Pengaturan ini meneruskan alamat asli setiap pengunjung.

Gunakan ini sebagai seluruh isi Caddyfile Anda. Diperlukan Caddy 2.7 atau yang lebih baru:

```
{
    servers {
        # Rentang alamat Cloudflare dari https://www.cloudflare.com/ips/ (jarang
        # berubah; periksa halaman itu saat memperbarui).
        trusted_proxies static 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32
        client_ip_headers CF-Connecting-IP
    }
}

yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080 {
        # {client_ip} adalah CF-Connecting-IP untuk permintaan dari Cloudflare
        # dan alamat yang terhubung untuk yang lain, jadi permintaan yang
        # dikirim langsung ke server tidak bisa mengaku memakai IP lain.
        header_up X-Forwarded-For {client_ip}
    }
}
```

Lalu jalankan `sudo systemctl reload caddy`. Anda tidak perlu mengubah apa pun di url.vet.

- **Jangan atur `TRUSTED_PLATFORM=cloudflare`** dengan susunan ini. Siapa pun yang terhubung langsung ke server Anda jadi bisa memalsukan alamatnya.
- Daftar alamat Cloudflare jarang berubah, tetapi cocokkan dengan [halaman mereka](https://www.cloudflare.com/ips/) saat Anda memperbarui. Jika Anda membangun Caddy dengan modul [caddy-cloudflare-ip](https://github.com/WeidiDeng/caddy-cloudflare-ip), `trusted_proxies cloudflare` akan memperbarui daftar itu untuk Anda.

---

## 4. Alternatif: nginx

Lewati bagian ini jika Anda memakai Caddy. Jika Anda sudah memakai nginx, gunakan pengaturan ini:

```nginx
server {
    listen 80;
    server_name yourdomain.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

server {
    listen 443 ssl;
    server_name api.yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/api.yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        # Wajib: tanpa ini nginx meneruskan X-Forwarded-For apa pun yang
        # dikirim klien, dan backend membaca header itu lebih dulu.
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

Dapatkan sertifikatnya dengan [Certbot](https://certbot.eff.org), yang gratis:

```bash
sudo certbot --nginx -d yourdomain.com -d api.yourdomain.com
```

**Jika Anda memakai Cloudflare**, nginx juga perlu mengetahui alamat asli setiap pengunjung. Gunakan [modul realip](https://nginx.org/en/docs/http/ngx_http_realip_module.html): tambahkan satu baris `set_real_ip_from` untuk setiap [rentang alamat Cloudflare](https://www.cloudflare.com/ips/), lalu `real_ip_header CF-Connecting-IP;`.

---

## 5. Firewall

Firewall menentukan *port*, atau pintu, mana di server Anda yang terbuka ke internet. Pengunjung hanya memerlukan dua: **80** dan **443**. Anda juga memerlukan **22** untuk terhubung ke server sendiri. Yang lain sebaiknya ditutup.

**Gunakan firewall di panel kontrol perusahaan hosting Anda.** Izinkan lalu lintas masuk di port 22, 80, dan 443, dan blokir sisanya. Biarkan lalu lintas keluar terbuka, karena url.vet harus mengunjungi situs yang diperiksanya.

> **Firewall bawaan Linux (UFW) tidak cukup di sini.** Docker melewatinya, jadi port 8080 dan 3000 tetap terbuka meskipun UFW menyebutkan keduanya tertutup.

Jika perusahaan hosting Anda tidak punya firewall, tutup kedua port itu di `docker/prod/docker-compose.prod.yml`. Ubah `"8080:8080"` menjadi `"127.0.0.1:8080:8080"` dan `"3000:80"` menjadi `"127.0.0.1:3000:80"`, lalu jalankan `make start`. Caddy dan nginx tetap bisa menjangkaunya, karena berada di server yang sama. Jika nanti `git pull` memprotes file ini, jalankan `git stash`, `git pull`, dan `git stash pop` untuk memperbarui sekaligus mempertahankan perubahan Anda.

Anda juga bisa memakai UFW untuk semua yang ada di luar Docker. Izinkan port 22 dulu, atau Anda sendiri akan terkunci di luar:

```bash
sudo ufw allow 22/tcp    # koneksi Anda sendiri ke server
sudo ufw allow 80/tcp    # http
sudo ufw allow 443/tcp   # https
sudo ufw enable
```

**Jika Anda memakai `TRUSTED_PLATFORM`, pastikan hanya platform itu yang bisa menjangkau backend, misalnya dengan firewall yang hanya mengizinkan rentang IP-nya.** Kebanyakan orang tidak memakai pengaturan ini. Pengaturan ini berguna saat layanan seperti Cloudflare terhubung langsung ke backend, tanpa Caddy atau nginx di server Anda. Untuk Cloudflare, izinkan port 80 dan 443 hanya dari [alamat Cloudflare](https://www.cloudflare.com/ips/). Jika tidak, siapa pun yang menemukan alamat IP server Anda bisa memalsukan alamatnya dan mengakali batas permintaan.

---

## 6. Pembaruan

1. Baca [catatan perubahan](../../CHANGELOG.md) (dalam bahasa Inggris) untuk melihat apa yang baru.
2. Jika angka tengah versinya berubah, misalnya dari `0.4` ke `0.5`, [buat cadangan](maintenance.md#cadangan-dan-pemulihan) dulu. Versi seperti ini mungkin mengharuskan Anda mengubah pengaturan.
3. Perbarui:

```bash
git pull
make start
```

Situs tidak bisa diakses sebentar selama dimulai ulang.

Untuk memperbarui backend saja:

```bash
docker compose -f docker/prod/docker-compose.prod.yml up -d --build backend
```

---

## 7. Pemantauan

Untuk melihat apa yang sedang dilakukan url.vet, jalankan ini dan tekan `Ctrl+C` untuk keluar:

```bash
make logs
```

Jika Anda memakai [Prometheus](https://prometheus.io) untuk membuat grafik server Anda, Prometheus bisa membaca angka-angka url.vet dari `http://localhost:8080/metrics`. Alamat itu hanya berfungsi dari server itu sendiri atau jaringan pribadi; selain itu, yang muncul adalah halaman "tidak ditemukan". [Halaman Performa](performance.md#metrik-prometheus) memuat daftar angkanya.

## Selanjutnya

- [Pemeliharaan](maintenance.md): cadangan, log, dan menghapus hasil yang tersimpan
- [Pemecahan masalah](troubleshooting.md): jika ada yang tidak berfungsi

<!-- translated from docs/deployment.md 9452ddd9fb4c -->
