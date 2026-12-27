# Pengujian

<!-- languages -->

[English](../testing.md) · [中文](../zh/testing.md) · [Español](../es/testing.md) · [Português (Brasil)](../pt-BR/testing.md) · [日本語](../ja/testing.md) · [Français](../fr/testing.md) · [Русский](../ru/testing.md) · [Deutsch](../de/testing.md) · [한국어](../ko/testing.md) · **Bahasa Indonesia** · [Türkçe](../tr/testing.md) · [Tiếng Việt](../vi/testing.md)

<!-- /languages -->

Tes adalah program kecil yang memastikan url.vet masih berfungsi setelah seseorang mengubah kodenya. Halaman ini untuk orang yang mengubah kode. Di sini dijelaskan cara menjalankan tes dan cara menambahkan tes Anda sendiri.

## Menjalankan semua tes

Pertama, pasang yang dibutuhkan tes situs web dan ekstensi. Ini cukup sekali saja:

```bash
cd web/website && npm install && cd ../..
cd web/chrome-extension && npm install && cd ../..
```

Lalu, dari folder utama `urlvet`:

```bash
make ci
```

Perintah ini merapikan format kode, mencari kesalahan umum, dan menjalankan tes. Waktunya sekitar satu menit. Jika ada yang salah, perintah ini berhenti dan menampilkan masalahnya di dekat akhir keluaran.

Perintah yang sama berjalan sendiri setiap kali Anda melakukan commit, jadi masalah tertangkap lebih awal.

## Menjalankan sebagian tes saja

| Perintah | Yang diuji |
|---|---|
| `make test` | Backend |
| `make test-frontend` | Situs web |
| `make test-extension` | Ekstensi Chrome |
| `make test-extension-e2e` | Ekstensi di browser sungguhan. Jalankan `make dev-up` dulu |
| `make check-docs` | Tautan di dokumentasi, dan kelengkapan setiap bahasa |

Untuk backend, Anda bisa memilih lebih spesifik lagi:

```bash
cd server

go test ./internal/analyzer/                               # satu folder
go test ./internal/analyzer/ -run TestGenerateResult -v    # tes dengan nama ini
go test -race ./...                                        # juga cari bug waktu (timing)
```

Untuk melihat baris kode mana yang dijangkau tes:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Menambahkan tes untuk aturan deteksi

Setiap aturan baru memerlukan tes, agar perubahan di kemudian hari tidak diam-diam merusaknya.

1. **Gunakan contoh nyata.** Sebutkan tautan atau pola yang membuat aturan itu diperlukan.
2. **Tambahkan juga situs yang jujur.** Pilih yang tampak mirip tetapi *tidak boleh* ditandai. Menyebut situs asli berbahaya lebih buruk daripada melewatkan situs yang mencurigakan.
3. **Taruh di file yang tepat:**
   - `server/internal/analyzer/feed_fixes_test.go` atau `reports_test.go`, jika aturan itu mengubah kesimpulan
   - `server/internal/service/checks/feed_fixes_test.go`, jika aturan itu menemukan sesuatu di halaman atau di tautan

Tes yang sudah ada di file-file itu adalah contoh bagus untuk ditiru.

## Menambahkan tes lain

| Yang Anda ubah | Tempat tesnya |
|---|---|
| Skor | Kasus baru di `TestGenerateResult_Verdict`, di `server/internal/analyzer/result_test.go`. Lihat [cara kerja skor](architecture.md#rumus-skor) |
| Alamat API | `server/internal/handler/handler_test.go` |
| Situs web | File berakhiran `.test.ts`, di sebelah kodenya |
| Ekstensi | `web/chrome-extension/test/` |

Dua hal yang mungkin mengejutkan Anda:

- url.vet menerima `example.com` tanpa `https://` dan menambahkannya sendiri. Ia hanya menolak tautan yang tidak masuk akal, seperti `http://` tanpa apa pun sesudahnya.
- Bagian setelah `#` pada tautan dipertahankan, karena beberapa tautan menyembunyikan tujuannya di sana.

## Apa saja yang dicakup tes

**Backend** (di `server/internal/`)

| Folder | Yang diuji |
|---|---|
| `analyzer` | Skor, kesimpulan, peringatan palsu, pengalihan, batas waktu, dan masalah yang ditemukan dari tautan nyata |
| `handler` | Setiap alamat API, alamat IP pengunjung, laporan, dan siapa yang bisa melihat metrik |
| `handler/middleware`, `logger` | Bahwa alamat IP dan bagian pribadi dari tautan tidak masuk ke log |
| `service/checks` | Membaca tautan dan halaman, tautan pendek, nama merek, dan menolak alamat pribadi |
| `service/screenshot` | Bahwa Chrome tidak bisa menjangkau alamat pribadi, dan gambar lama dihapus |
| `service/threatfeeds` | Membaca daftar tautan berbahaya dan mencocokkan dengannya |
| `service/typosquat` | Nama yang mirip |
| `service/domaininfo`, `service/rank` | Umur dan popularitas domain |

**Situs web** (di `web/website/src/`): menemukan tautan di dalam pesan yang ditempelkan, catatan yang ditampilkan bersama hasil, FAQ, dan header keamanan.

**Ekstensi** (di `web/chrome-extension/`): daftar situs terkenal, cara hasil ditampilkan, dan uji penuh di browser sungguhan.

## Mencoba pemindai pada tautan phishing asli

Untuk mengetahui seberapa baik aturan url.vet sendiri bekerja, matikan daftar tautan berbahaya yang sudah dikenal. Kalau tidak, daftar itulah yang memberi jawabannya. Isi ini di `server/.env`, lalu jalankan `make dev-restart`:

```
THREAT_LOOKUPS=0
```

Hapus baris itu dan mulai ulang lagi setelah Anda selesai, atau url.vet akan terus mengabaikan daftar-daftar itu.

<!-- translated from docs/testing.md 8daedca90062 -->
