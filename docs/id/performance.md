# Performa

<!-- languages -->

[English](../performance.md) · [中文](../zh/performance.md) · [Español](../es/performance.md) · [Português (Brasil)](../pt-BR/performance.md) · [日本語](../ja/performance.md) · [Français](../fr/performance.md) · [Русский](../ru/performance.md) · [Deutsch](../de/performance.md) · [한국어](../ko/performance.md) · **Bahasa Indonesia** · [Türkçe](../tr/performance.md) · [Tiếng Việt](../vi/performance.md)

<!-- /languages -->

Halaman ini menjelaskan seberapa cepat url.vet, apa yang dibutuhkannya dari server Anda, dan apa yang bisa Anda ubah.

## Berapa lama sebuah pemeriksaan

| Situasi | Waktu biasanya |
|---|---|
| Seseorang sudah memeriksa tautan itu dalam 24 jam terakhir | Seketika |
| Situs web biasa | Kurang dari satu detik sampai beberapa detik |
| Situs web lambat, atau catatan pendaftaran lambat | Sampai 15 detik |
| Tautan pendek | Beberapa detik lebih lama, untuk mencari tujuannya |
| Tautan yang meneruskan Anda ke situs web lain | Sampai 12 detik lebih lama untuk tiap situs, paling banyak dua |

Ke-21 pemeriksaan berjalan sekaligus, jadi total waktunya kira-kira selama pemeriksaan yang paling lambat. Biasanya itu pencarian pendaftaran domain atau pemuatan halaman.

Setelah 15 detik, url.vet berhenti menunggu. Anda tetap mendapat hasil, dan hasil itu menyebutkan pemeriksaan mana yang tidak ada.

Gambar halaman dibuat secara terpisah, jadi tidak pernah menunda kesimpulan.

## Yang dibutuhkan server Anda

| Bagian | Memori yang biasanya dipakai |
|---|---|
| Chrome (pratinjau halaman) | 300 sampai 600 MB |
| Backend | 60 sampai 170 MB |
| Cache | 10 sampai 512 MB. Bertambah seiring orang memeriksa tautan, lalu berhenti |
| Situs web | 20 sampai 50 MB |

Server dengan memori 2 GB sudah nyaman. Saat tidak ada yang memeriksa tautan, url.vet hampir tidak memakai waktu prosesor.

**Memori terbatas?** Chrome memakai paling banyak, dan hanya untuk pratinjau halaman. Jika Anda bisa tanpanya, hentikan:

```bash
docker stop urlvet-chrome
```

Pemeriksaan tetap berfungsi seperti biasa, hanya tanpa gambar. `make start` berikutnya akan menyalakannya lagi.

## Bagaimana cache membantu

url.vet mengingat setiap hasil yang sudah selesai selama 24 jam. Saat sebuah kampanye phishing berlangsung, banyak orang memeriksa tautan yang sama, dan hanya yang pertama yang harus menunggu.

Cache bisa memakai sampai 512 MB. Saat penuh, hasil yang belakangan ini tidak diminta siapa pun dibuang lebih dulu.

## Batas permintaan

Setiap pengunjung bisa membuat 20 permintaan per menit. Setelah itu, mereka mendapat pesan "too many requests" (terlalu banyak permintaan) dan harus menunggu. Satu pemeriksaan di situs web memakai dua permintaan: satu untuk hasil dan satu untuk gambar.

Jika semua orang mencapai batas pada saat yang sama, lihat [IP klien dan batas permintaan](configuration.md#ip-klien-dan-batas-permintaan).

---

## Untuk developer

### Pengaturan yang bisa disetel

| Untuk mengubah | Edit |
|---|---|
| Permintaan per menit | `RateLimiter(20, time.Minute)` di `server/internal/handler/router.go` |
| Berapa lama hasil diingat | `server/internal/constants/ttls.go` |
| Batas memori cache | `maxmemory` di `docker/prod/valkey.conf` |
| Koneksi ke cache | `CACHE_POOL_SIZE` dan `CACHE_MIN_IDLE_CONNS` di `server/.env`. Naikkan untuk server yang sangat sibuk |

Lalu jalankan `make start`.

### Metrik Prometheus

[Prometheus](https://prometheus.io) mengumpulkan angka dari program agar Anda bisa membuat grafiknya. Angka milik url.vet ada di `http://localhost:8080/metrics`, yang hanya bisa dibuka dari server yang sama atau jaringan pribadi.

| Metrik | Dipecah menurut | Yang dihitung |
|---|---|---|
| `urlvet_task_duration_seconds` | `task` | Berapa lama tiap pemeriksaan |
| `urlvet_task_errors_total` | `task` | Kesalahan di tiap pemeriksaan |
| `urlvet_cache_hits_total`, `urlvet_cache_misses_total` | `task` | Seberapa sering cache punya jawabannya, atau tidak |
| `urlvet_http_requests_total` | `method`, `path`, `status` | Permintaan |
| `urlvet_http_request_duration_seconds` | `method`, `path` | Berapa lama permintaan berlangsung |
| `urlvet_risk_score`, `urlvet_trust_score` | | Bagaimana skor tersebar |

### Mencari kode yang lambat

Go punya alat bawaan yang menunjukkan di mana sebuah program menghabiskan waktunya. Hanya di lingkungan pengembangan, tambahkan ini ke `server/cmd/urlvet/urlvet.go`:

```go
import _ "net/http/pprof"

go http.ListenAndServe("localhost:6060", nil)
```

Lalu, di terminal lain:

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30    # waktu prosesor
go tool pprof http://localhost:6060/debug/pprof/heap                  # memori
```

Untuk ini, jalankan backend [tanpa Docker](setup.md#tanpa-docker), karena port 6060 tidak terbuka di versi Docker. Hapus kodenya setelah Anda selesai.

<!-- translated from docs/performance.md 0e05372798a1 -->
