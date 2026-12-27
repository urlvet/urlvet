# Instalasi

<!-- languages -->

[English](../setup.md) · [中文](../zh/setup.md) · [Español](../es/setup.md) · [Português (Brasil)](../pt-BR/setup.md) · [日本語](../ja/setup.md) · [Français](../fr/setup.md) · [Русский](../ru/setup.md) · [Deutsch](../de/setup.md) · [한국어](../ko/setup.md) · **Bahasa Indonesia** · [Türkçe](../tr/setup.md) · [Tiếng Việt](../vi/setup.md)

<!-- /languages -->

Halaman ini menunjukkan cara menjalankan salinan url.vet Anda sendiri di komputer Anda. Anda tidak harus seorang programmer: salin setiap perintah, tempelkan ke terminal, lalu tekan Enter.

Prosesnya sekitar 10 menit, sebagian besar untuk menunggu unduhan.

> **Hanya ingin memeriksa tautan?** Anda tidak memerlukan semua ini. Buka [url.vet](https://url.vet).
>
> **Ingin orang lain memakai salinan Anda lewat internet?** Ikuti [Deployment](deployment.md) saja.

## Sebelum mulai

Anda memerlukan:

- **Terminal**, yaitu jendela tempat Anda mengetik perintah. Di Mac, buka aplikasi bernama *Terminal*. Di Linux, cari *Terminal* atau *Console*.
- **Docker**, program gratis yang menjalankan url.vet beserta semua yang dibutuhkannya, jadi Anda tidak perlu memasang setiap bagian sendiri. Unduh [Docker Desktop](https://docs.docker.com/get-started/get-docker/) dan buka sekali.
- **git**, **make**, dan **openssl**, tiga alat kecil. Mac akan menawarkan untuk memasangnya saat Anda pertama kali memakainya. Di Linux atau WSL, jalankan `sudo apt install git make openssl`.
- **Memori kosong sekitar 1 GB.**

**Di Windows**, Anda hanya memerlukan Docker Desktop dan [git](https://git-scm.com/downloads/win). Ikuti [Menjalankan di Windows](#menjalankan-di-windows), bukan langkah-langkah di bawah ini.

Untuk memastikan Docker sudah siap, jalankan:

```bash
docker compose version
```

Anda akan melihat nomor versi yang diawali `v2` atau lebih tinggi. Jika muncul pesan kesalahan, buka Docker Desktop dan coba lagi.

## Menjalankan url.vet

### Langkah 1: Unduh url.vet

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

Baris pertama mengunduh url.vet ke folder bernama `urlvet`. Baris kedua masuk ke folder itu. Jalankan semua perintah lain dari sana.

### Langkah 2: Buat file pengaturan

```bash
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

File bernama `.env` menyimpan pengaturan dan kata sandi Anda. Perintah ini membuat salinan milik Anda dari file contoh. Jika langkah ini dilewati, langkah berikutnya akan gagal.

### Langkah 3: Tambahkan dua kunci rahasia

url.vet memerlukan dua kata sandi acak yang panjang. Anda tidak perlu mengingat atau mengetiknya. Perintah ini membuat satu:

```bash
openssl rand -hex 32
```

Hasilnya seperti `9f2c1e…`. Jalankan dua kali agar Anda punya dua yang berbeda, lalu taruh di sini:

| Buka file ini | Cari baris ini | Yang dilindunginya |
|---|---|---|
| `server/.env` | `ADMIN_JWT_SECRET=` | Proses masuk ke halaman admin |
| `docker/prod/.env` | `CACHE_PASSWORD=` | Cache, tempat url.vet menyimpan hasil terbaru |

Tempelkan masing-masing tepat setelah `=`, tanpa spasi:

```
ADMIN_JWT_SECRET=9f2c1e…
```

Anda bisa memakai editor teks apa pun. Untuk melakukannya di terminal, jalankan `nano server/.env`, lakukan perubahan, lalu tekan `Ctrl+O` dan `Enter` untuk menyimpan, dan `Ctrl+X` untuk menutup.

`server/.env` juga punya baris bernama `CACHE_PASSWORD=`. Biarkan baris itu kosong. Anda tidak perlu mengubah yang lain.

### Langkah 4: Jalankan

```bash
make start
```

Pertama kali, prosesnya butuh beberapa menit. Jika muncul `Production started`, url.vet sudah berjalan.

### Langkah 5: Pastikan berfungsi

Buka **[localhost:3000](http://localhost:3000)** di browser Anda dan periksa sebuah tautan. `localhost` berarti "komputer ini", jadi hanya Anda yang bisa membuka alamat itu.

Jika halamannya tidak terbuka atau pemeriksaan gagal, lihat [Pemecahan masalah](troubleshooting.md).

## Menjalankan di Windows

Buka Docker Desktop dan tunggu sampai berjalan. Lalu buka **PowerShell** dari menu Start dan jalankan perintah-perintah ini.

**1. Unduh url.vet dan buat file pengaturan Anda:**

```powershell
git clone https://github.com/urlvet/urlvet.git
cd urlvet
copy server/.env.example server/.env
copy docker/prod/.env.sample docker/prod/.env
```

**2. Buat dua kunci rahasia.** Jalankan ini dua kali. Setiap kali, perintah ini menampilkan kata sandi acak yang panjang:

```powershell
docker run --rm alpine/openssl rand -hex 32
```

**3. Simpan kunci rahasia itu.** Buka setiap file di Notepad, tempelkan satu kunci rahasia tepat setelah `=`, lalu simpan:

```powershell
notepad server/.env
notepad docker/prod/.env
```

Di file pertama, barisnya adalah `ADMIN_JWT_SECRET=`. Di file kedua, `CACHE_PASSWORD=`.

**4. Jalankan url.vet.** Pertama kali, prosesnya butuh beberapa menit:

```powershell
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
```

**5. Buka [localhost:3000](http://localhost:3000)** di browser Anda dan periksa sebuah tautan.

Windows tidak punya perintah `make` yang dipakai di halaman-halaman ini. Gunakan perintah berikut sebagai gantinya, dari folder `urlvet`:

| Sebagai ganti | Jalankan ini |
|---|---|
| `make start` | `docker compose -f docker/prod/docker-compose.prod.yml up -d --build` |
| `make up` | `docker compose -f docker/prod/docker-compose.prod.yml up -d` |
| `make down` | `docker compose -f docker/prod/docker-compose.prod.yml down` |
| `make logs` | `docker compose -f docker/prod/docker-compose.prod.yml logs -f` |

Jika Anda berencana mengubah kodenya, pasang [WSL](https://learn.microsoft.com/windows/wsl/install). WSL memberi Anda terminal Linux, tempat semua perintah di halaman-halaman ini berfungsi.

## Penggunaan sehari-hari

| Untuk melakukan ini | Jalankan ini |
|---|---|
| Menghentikan url.vet (data Anda tetap tersimpan) | `make down` |
| Menjalankannya lagi | `make up` |
| Melihat apa yang sedang dilakukannya | `make logs` (tekan `Ctrl+C` untuk keluar) |
| Menerapkan perubahan pada file pengaturan | `make start` |
| Mendapatkan versi terbaru | `git pull`, lalu `make start` |

> **Hati-hati dengan `make clean`.** Perintah ini menghapus data url.vet, termasuk laporan yang dikirim orang kepada Anda. Perintah ini juga membersihkan item yang tidak dipakai dari proyek Docker Anda yang *lain*. Untuk menghentikan url.vet, gunakan `make down`.

### Mengaktifkan halaman admin (opsional)

Halaman admin menampilkan pemeriksaan terbaru dan laporan dari pengguna. Untuk memakainya, [atur kata sandi admin](security.md#mengatur-kata-sandi-admin), lalu buka [localhost:3000/admin](http://localhost:3000/admin).

---

## Untuk developer

Bagian selanjutnya di halaman ini ditujukan bagi orang yang ingin mengubah kode url.vet.

### Versi pengembangan

Versi pengembangan memperbarui dirinya sendiri saat Anda mengedit kode. Versi ini punya file pengaturan sendiri untuk kata sandi cache:

```bash
cp docker/dev/.env.sample docker/dev/.env      # lalu isi CACHE_PASSWORD di dalamnya
make dev-start
```

Versi ini juga memakai `server/.env` dari [Langkah 2](#langkah-2-buat-file-pengaturan), termasuk `ADMIN_JWT_SECRET`.

| | Alamat |
|---|---|
| Situs web | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| Halaman uji API (Swagger) | http://localhost:8080/swagger/index.html |

Versi pengembangan dan versi biasa sama-sama memakai port 8080, jadi hentikan yang satu sebelum menjalankan yang lain. Setelah mengubah `server/.env`, jalankan `make dev-restart`.

### Tanpa Docker

Anda memerlukan [Go](https://go.dev/dl/) (versi yang tertulis di `server/go.mod`), [Air](https://github.com/air-verse/air), [Node.js](https://nodejs.org) 24, serta Redis atau Valkey yang berjalan di komputer Anda.

Backend membaca file pengaturannya hanya di dalam Docker. Di luar Docker, muat dulu pengaturannya ke terminal Anda.

Di satu terminal, jalankan backend:

```bash
set -a; . server/.env; set +a
export CACHE_ADDR=localhost:6379
make local-run-backend
```

Di terminal kedua, jalankan situs web:

```bash
cd web/website && npm install && cd ../..
make local-run-frontend
```

Pratinjau halaman memakai Chrome atau Chromium di komputer Anda. Jika Redis atau Valkey tidak berjalan, pemeriksaan tetap berfungsi, tetapi hasilnya tidak disimpan dan tidak ada batas permintaan.

### Semua perintah

Jalankan `make help` untuk melihat semua perintah. Ini yang utama:

| Perintah | Fungsinya |
|---|---|
| `make start` / `make dev-start` | Membangun dan menjalankan |
| `make up` / `make dev-up` | Menjalankan tanpa membangun |
| `make down` / `make dev-down` | Menghentikan |
| `make logs` / `make dev-logs` | Menampilkan log |
| `make start-b` | Membangun dan menjalankan semuanya kecuali situs web |
| `make dev-restart` | Memulai ulang versi pengembangan |
| `make ps` | Menampilkan daftar container pengembangan |
| `make sh-backend` | Membuka terminal di dalam backend pengembangan |
| `make doctor` | Memeriksa apakah Docker dan Go sudah terpasang |
| `make ci` | Menjalankan semua pemeriksaan dan tes. Lihat [Pengujian](testing.md) |

### Tanpa make

Jika Anda tidak bisa memasang `make`, gunakan perintah ini:

```bash
# Versi biasa: jalankan, tampilkan log, hentikan
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
docker compose -f docker/prod/docker-compose.prod.yml logs -f
docker compose -f docker/prod/docker-compose.prod.yml down

# Versi pengembangan: jalankan, tampilkan log, hentikan
docker compose -f docker/dev/docker-compose.dev.yml up -d --build
docker compose -f docker/dev/docker-compose.dev.yml logs -f
docker compose -f docker/dev/docker-compose.dev.yml down
```

### Ekstensi Chrome

Lihat [panduan khusus ekstensi](chrome-extension.md).

<!-- translated from docs/setup.md ca901f71b7a0 -->
