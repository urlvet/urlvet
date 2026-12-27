# Pemeliharaan

<!-- languages -->

[English](../maintenance.md) · [中文](../zh/maintenance.md) · [Español](../es/maintenance.md) · [Português (Brasil)](../pt-BR/maintenance.md) · [日本語](../ja/maintenance.md) · [Français](../fr/maintenance.md) · [Русский](../ru/maintenance.md) · [Deutsch](../de/maintenance.md) · [한국어](../ko/maintenance.md) · **Bahasa Indonesia** · [Türkçe](../tr/maintenance.md) · [Tiếng Việt](../vi/maintenance.md)

<!-- /languages -->

Halaman ini membahas pekerjaan yang menjaga salinan url.vet Anda tetap sehat: cadangan, pembaruan, log, dan menghapus hasil lama.

url.vet sebagian besar mengurus dirinya sendiri. Jika Anda hanya akan melakukan satu hal dari halaman ini, [buatlah cadangan](#cadangan-dan-pemulihan).

| Pekerjaan | Seberapa sering |
|---|---|
| [Membuat cadangan](#cadangan-dan-pemulihan) | Setiap minggu, dan sebelum pembaruan besar |
| [Memperbarui url.vet](#pembaruan) | Saat versi baru keluar |
| [Menghapus log lama](#menghapus-log-lama) | Atur sekali, lalu lupakan |
| [Menyegarkan daftar situs populer](#daftar-peringkat-domain) | Setiap beberapa bulan |

Jalankan perintah-perintahnya dari folder `urlvet` di server Anda.

---

## Cadangan dan pemulihan

### Apa yang perlu dicadangkan

| Apa | Letaknya | Perlu dicadangkan? |
|---|---|---|
| Pengaturan Anda | `server/.env`, `docker/prod/.env`, `web/website/.env` | **Ya.** Jaga kerahasiaan salinannya, karena berisi kata sandi Anda |
| Laporan dari pengguna, log, dan daftar ancaman | Volume Docker bernama `prod_backend_data` | **Ya.** Laporan tidak bisa dipulihkan jika hilang |
| Hasil yang tersimpan | Volume Docker bernama `prod_valkey_data` | Tidak. Hasilnya akan terisi lagi saat orang memeriksa tautan |

*Volume Docker* adalah tempat penyimpanan yang diurus Docker untuk Anda.

### Membuat cadangan

Pertama, periksa nama volumenya:

```bash
docker volume ls
```

Cari `prod_backend_data`. Jika nama milik Anda berbeda, pakai nama Anda di perintah-perintah di bawah. Ini penting: jika namanya salah, Docker tidak menampilkan kesalahan. Ia diam-diam membuat volume kosong dan mencadangkan volume itu.

Lalu simpan semuanya ke satu file:

```bash
docker run --rm \
  -v prod_backend_data:/data:ro \
  -v "$PWD":/backup \
  alpine tar czf /backup/urlvet-data-$(date +%Y%m%d).tar.gz -C /data .
```

Perintah ini membuat file seperti `urlvet-data-20260131.tar.gz` di folder tempat Anda berada. Pastikan file itu tidak kosong:

```bash
tar tzf urlvet-data-$(date +%Y%m%d).tar.gz | head
```

Anda akan melihat nama seperti `./feeds/`, dan `./reports.jsonl` jika ada orang yang pernah mengirim laporan. Salin file itu ke komputer lain: cadangan di server yang sama tidak menolong jika server itu rusak.

### Memulihkan cadangan

Ini mengganti file yang ada sekarang dengan file dari cadangan. Ganti `YYYYMMDD` dengan tanggal cadangan Anda:

```bash
docker stop urlvet-backend
docker run --rm \
  -v prod_backend_data:/data \
  -v "$PWD":/backup:ro \
  alpine tar xzf /backup/urlvet-data-YYYYMMDD.tar.gz -C /data
docker start urlvet-backend
```

---

## Pembaruan

```bash
git pull
make start
```

Baca dulu [Deployment: Pembaruan](deployment.md#6-pembaruan) untuk mengetahui apa yang perlu diperiksa.

Browser Chrome yang mengambil pratinjau halaman diperbarui secara terpisah. Perbarui sesekali, karena versi baru memperbaiki masalah keamanan:

```bash
docker pull chromedp/headless-shell:latest
docker compose -f docker/prod/docker-compose.prod.yml up -d chrome
```

---

## Mengelola cache

*Cache* adalah tempat url.vet mengingat hasil terbaru, jadi memeriksa tautan yang sama dua kali langsung selesai. Cache mengosongkan dirinya seiring waktu. Kosongkan sendiri jika Anda sudah mengubah cara url.vet mendeteksi dan ingin langsung melihat bedanya.

### Cara mudah

Buka `/admin` di situs web Anda, masuk, lalu buka tab **Cache**. Anda bisa menghapus satu hasil atau semuanya. Menghapusnya aman: url.vet hanya akan memeriksa tautan itu lagi.

### Dari baris perintah

Ini memerlukan alat kecil bernama `jq` (`sudo apt install jq`). Pertama masuk, dengan kata sandi admin Anda sendiri:

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" \
  -d '{"password":"your-password"}' | jq -r '.token')
```

Lalu hapus semuanya:

```bash
curl -X DELETE http://localhost:8080/api/v1/admin/cache \
  -H "Authorization: Bearer $TOKEN"
```

Atau hanya hasil untuk satu tautan:

```bash
curl -X DELETE "http://localhost:8080/api/v1/admin/cache/analyze_result:https://example.com" \
  -H "Authorization: Bearer $TOKEN"
```

### Berapa lama sesuatu diingat

| Apa | Berapa lama | Nama di cache |
|---|---|---|
| Hasil yang sudah selesai | 24 jam | `analyze_result:` |
| Pendaftaran domain (umur, registrar) | 24 jam | `whois_lookup:` |
| Sertifikat keamanan | 24 jam | `tls_combined:` |
| Peringkat popularitas | 24 jam | `domain_rank:` |
| Isi halaman | 3 jam | `content_check:` |
| Pengalihan dan status halaman | 3 jam | `http_combined:` |
| Catatan DNS | 3 jam | `dns_validity:` |
| Alamat IP | 3 jam | `ip_resolution:` |
| Jawaban PhishTank (hanya ditanyakan selama daftarnya belum dimuat) | 3 jam | `phishtank:` |
| Google Safe Browsing | 1 jam | `safe_browsing:` |
| Google Web Risk | 1 jam | `webrisk:` |

Developer bisa mengubah waktu-waktu ini di `server/internal/constants/ttls.go`.

### Melihat isi cache

Untuk developer. Ini membuka baris perintah milik cache:

```bash
docker exec -it urlvet-valkey redis-cli
```

```
SCAN 0 MATCH analyze_result:* COUNT 100      cari hasil yang tersimpan
TTL "analyze_result:https://example.com"     berapa detik lagi sampai dilupakan
DEL "analyze_result:https://example.com"     hapus
INFO memory                                  berapa memori yang dipakai
```

---

## Mengelola log

Log adalah pesan yang ditulis url.vet selama berjalan. Log membantu Anda mencari tahu apa yang salah. Alamat IP dan tautan lengkap tidak dicantumkan, untuk melindungi privasi orang.

### Melihat log

```bash
make logs          # tekan Ctrl+C untuk keluar
```

### File log

Jika `LOG_DIR=data/logs` diisi di `server/.env`, url.vet juga menyimpan satu file log per hari. Untuk membaca log hari ini:

```bash
docker exec urlvet-backend sh -c 'cat data/logs/$(date -u +%Y-%m/%d).log'
```

Untuk menyalin semuanya ke folder tempat Anda berada:

```bash
docker cp urlvet-backend:/app/data/logs ./urlvet-logs
```

Di server, gunakan persis `data/logs`. File yang disimpan di tempat lain akan hilang saat pembaruan berikutnya. Versi pengembangan bisa memakai `LOG_DIR=logs`, yang menyimpannya di `server/logs/`.

### Menghapus log lama

url.vet tidak pernah menghapus file lognya, jadi file-file itu pelan-pelan memenuhi disk. Perintah ini menghapus file yang lebih tua dari 30 hari:

```bash
docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Untuk melakukannya setiap malam pukul 3.00, jalankan `crontab -e` dan tambahkan baris ini di bagian akhir:

```cron
0 3 * * * docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Docker menyimpan salinan pesannya sendiri, yang juga terus membesar. Anda bisa membatasinya lewat [pengaturan log Docker](https://docs.docker.com/engine/logging/configure/).

---

## Apakah semuanya berfungsi?

```bash
# Apakah backend menjawab? Anda akan melihat {"status":"ok"}
curl http://localhost:8080/health

# Apakah keempat bagiannya berjalan?
docker compose -f docker/prod/docker-compose.prod.yml ps

# Berapa memori dan waktu prosesor yang mereka pakai?
docker stats --no-stream
```

---

## Memperbarui file data

url.vet memutuskan sebagian dengan membandingkan tautan dengan daftar-daftar.

### Daftar ancaman

Ini adalah daftar tautan phishing dan malware yang sudah dikenal. **Daftar ini memperbarui dirinya sendiri**, jadi Anda tidak perlu melakukan apa pun. Untuk melihat kapan terakhir kali itu terjadi:

```bash
docker logs urlvet-backend 2>&1 | grep "threat feed"
```

Jika unduhan gagal, url.vet tetap memakai salinan terakhir dan mencoba lagi setelah 30 menit. Untuk memaksa unduhan baru, hapus file daftarnya dan mulai ulang, misalnya untuk URLhaus:

```bash
docker exec urlvet-backend rm data/feeds/urlhaus.txt
docker restart urlvet-backend
```

Jangan lakukan ini berulang-ulang untuk PhishTank. Tanpa kunci, PhishTank hanya mengizinkan beberapa unduhan per hari.

### Daftar peringkat domain

Ini adalah daftar satu juta situs web paling populer, dari [Tranco](https://tranco-list.eu). Situs populer lebih kecil kemungkinannya merupakan phishing. Untuk mendapatkan daftar terbaru:

```bash
make update-ranks
make start-b
```

Perintah pertama mengunduh dan memeriksa daftarnya. Perintah kedua membangun ulang backend dengan daftar itu. Peringkat lama bisa tetap ada di cache sampai satu hari.

### Daftar merek

Bagian ini dan bagian berikutnya ditujukan untuk developer.

Daftar merek membantu url.vet mengenali halaman yang berpura-pura menjadi perusahaan yang dikenal. Daftar ini berisi lebih dari 500 merek dan ada di `server/internal/constants/brands.go`. Setelah mengubahnya, bangun ulang dengan `make start-b`; versi pengembangan memuat ulang sendiri.

Setiap merek bisa punya:

- `TitleKeywords`: frasa yang berarti sebuah halaman mengaku sebagai merek itu, di mana pun frasa itu muncul ("paypal", "banco santander", "vodafone login")
- `Names`: nama pendek yang juga dipakai situs biasa ("vodafone", "amazon"). Nama ini hanya dihitung di halaman yang meminta login atau pembayaran, atau di hosting gratis. Jika nama sebuah merek juga merupakan kata sehari-hari, nama tempat, atau jenis produk, taruh di sini, bukan di `TitleKeywords`
- `OfficialDomains`: domain utama merek, termasuk domain untuk tiap negara. Jika ada yang terlewat, situs aslinya akan tampak palsu. url.vet juga mencari nama-nama ini di dalam domain lain, jadi cantumkan hanya domain yang namanya *memang* mereknya
- `AlsoOfficial`: domain lain milik merek, misalnya `research.google` milik Google. Domain ini dihitung sebagai milik merek, tetapi url.vet tidak mencari namanya di tempat lain. Taruh domain di sini jika namanya kata biasa, seperti "research"
- `Platforms`: tempat merek mengizinkan siapa saja menerbitkan, misalnya `blogspot.com` milik Google. Halaman di sana tidak dihitung sebagai milik merek
- `ExactTitles`: judul halaman utuh yang merupakan milik halaman login merek, tetapi terlalu umum untuk dicocokkan sebagai bagian dari judul yang lebih panjang ("Sign in to your account" adalah milik Microsoft)
- `TitlePatterns`: ekspresi reguler, untuk judul dengan bentuk yang khas ("<name> :: Steam Profile")
- `OwnNames`: untuk kelompok yang anggotanya punya domain sendiri, seperti `sparkasse-hannover.de`

Perubahan pada merek berlaku untuk isi halaman yang sudah tersimpan, tetapi hasil yang sudah selesai tetap sama sampai 24 jam kecuali Anda menghapusnya.

Pencarian nama yang salah eja (typosquatting) memakai 5.000 situs paling populer dari daftar peringkat.

### Daftar hosting, pemendek tautan, dan host unggahan

Juga ada di `server/internal/constants/`:

- `trusted_hosting_platforms.go` dan `customer_site_hosts.go` — layanan yang subdomainnya milik pelanggan. Situs pelanggan tidak mewarisi peringkat atau umur penyedianya. Tambahkan penyedia di sini jika ia tidak ada di Public Suffix List; `ProviderSubdomains` menjaga subdomain milik penyedia sendiri (`account.squarespace.com`) tetap sebagai milik penyedia. `IPHostnameServices` (juga di `customer_site_hosts.go`) adalah nama yang mewakili alamat IP (`1-2-3-4.sslip.io`, `cprapid.com` milik cPanel), dinilai seperti IP mentah
- `provider_service_hosts.go` — endpoint milik penyedia sendiri pada akhiran-akhiran itu
- `user_upload_hosts.go` — tempat siapa saja bisa mengunggah file
- `url_shorteners.go` — layanan tautan pendek; `ShortLinkPaths` untuk situs yang hanya sebagian path-nya mengalihkan (pelacakan klik email, kode QR Flowcode); `UserPageHosts` untuk layanan yang memberi setiap pengguna halaman di bawah sebuah path (`linktr.ee/someone`), yang tidak mewarisi peringkat layanan itu

Untuk menemukan penyedia yang belum ada di daftar-daftar ini, cocokkan sebuah feed phishing dengan daftar peringkat satu juta teratas, lalu cari domain berperingkat yang punya banyak subdomain berbeda, atau banyak path acak pendek, di dalam feed itu.

<!-- translated from docs/maintenance.md 4b1fcdfd6f2e -->
