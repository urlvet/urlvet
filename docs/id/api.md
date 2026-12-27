# Referensi API

<!-- languages -->

[English](../api.md) · [中文](../zh/api.md) · [Español](../es/api.md) · [Português (Brasil)](../pt-BR/api.md) · [日本語](../ja/api.md) · [Français](../fr/api.md) · [Русский](../ru/api.md) · [Deutsch](../de/api.md) · [한국어](../ko/api.md) · **Bahasa Indonesia** · [Türkçe](../tr/api.md) · [Tiếng Việt](../vi/api.md)

<!-- /languages -->

*API* memungkinkan satu program memakai program lain. Dengan API url.vet, program Anda sendiri bisa memeriksa tautan dan mendapat hasil yang sama seperti di situs web.

Anda mengirim permintaan ke sebuah alamat web, lalu mendapat jawaban dalam JSON, format teks yang mudah dibaca program. Anda tidak memerlukan akun atau kunci.

Halaman ini ditulis untuk orang yang menulis kode. Jika Anda hanya ingin melihat apa yang dikembalikan API, [cobalah di browser Anda](#dokumentasi-interaktif-swagger-ui).

**Alamat mana yang dipakai:**

- **Salinan Anda sendiri:** `http://localhost:8080`, atau alamat server Anda. [Siapkan salinan sendiri](setup.md) untuk apa pun di luar sekadar mencoba.
- **Yang publik:** `https://api.url.vet`. Ini dimaksudkan untuk mencoba-coba, bukan untuk dijadikan dasar aplikasi. Setiap pengunjung bisa membuat 20 permintaan per menit.

Contoh di bawah memakai `localhost:8080`.

## Dokumentasi interaktif (Swagger UI)

Swagger adalah halaman web yang mendaftar setiap alamat di API dan menyediakan tombol **Try it out** (coba) untuk masing-masing.

| | Server Anda | Instans publik |
|---|---|---|
| Swagger UI | `http://localhost:8080/swagger/index.html` | [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html) |
| Deskripsi yang bisa dibaca mesin | `http://localhost:8080/swagger/doc.json` | |

**Untuk developer url.vet:** deskripsinya juga ada di `server/internal/docs/swagger.yaml`. Setelah mengubah komentar di atas sebuah handler, buat ulang:

```bash
cd server
swag init -g cmd/urlvet/urlvet.go -o internal/docs
```

Pasang alatnya sekali dengan `go install github.com/swaggo/swag/cmd/swag@v1.16.4`.

---

## Menganalisis URL

```
GET /api/v1/analyze?url=<url>
```

Menjalankan setiap pemeriksaan pada sebuah tautan dan mengembalikan satu laporan. Situs web juga memakai ini, dan inilah satu-satunya alamat yang dibutuhkan kebanyakan program.

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

**Yang Anda kirim**

| Nama | Wajib | Catatan |
|---|---|---|
| `url` | Ya | Tautannya, seperti `https://example.com/page` atau cukup `example.com`. Paling banyak 2.048 karakter. Jika tautannya memuat `?`, `&`, atau `#`, [enkode](https://developer.mozilla.org/docs/Glossary/Percent-encoding) dulu |

**Yang Anda terima**

| Status | Yang terjadi | Jawaban |
|---|---|---|
| `200` | Tautan sudah diperiksa | Laporan di bawah |
| `400` | Tautan tidak ada atau tidak valid | `{"error": "url query param is required"}` atau `{"status": "ERROR", "error": "invalid url"}` |
| `422` | Tautan ditulis dengan benar, tetapi tidak ada situs web untuk diperiksa | `{"status": "ERROR", "error": "could not analyze this URL"}` |
| `429` | Terlalu banyak permintaan. Tunggu satu menit | `{"error": "too many requests", ...}` |

**Berapa lama:** sampai 15 detik. Pemeriksaan yang belum selesai saat itu ditinggalkan, dan laporannya [menyebutkan yang mana](#pemindaian-tidak-lengkap). Jika tautannya mengarah ke situs web lain, tambahkan sampai 12 detik untuk tiap situs, paling banyak dua. Atur batas waktu program Anda minimal 45 detik.

**Gambar halaman** tidak ada di dalam laporan. Mintalah secara terpisah di [`/api/v1/screenshot`](#utilitas).

### Membaca hasil

Kebanyakan program hanya memerlukan bagian bernama `result`:

| Field | Arti |
|---|---|
| `result.verdict` | `Safe`, `Suspicious`, atau `Risky` |
| `result.final_score` | 0 sampai 100, makin tinggi makin aman. Di bawah 30 adalah `Risky`, di bawah 65 adalah `Suspicious`, 65 ke atas adalah `Safe` |
| `result.risk_score` / `result.trust_score` | Dua sisi skor, masing-masing 0 sampai 100. Lihat [cara kerja skor](architecture.md#cara-kerja-skor) |
| `result.reasons.bad_reasons` | Tanda peringatan, dalam bahasa Inggris sederhana. `null` jika tidak ada |
| `result.reasons.good_reasons` | Tanda baik. `null` jika tidak ada |
| `result.reasons.neutral_reasons` | Fakta lain yang perlu diketahui. `null` jika tidak ada |

Sisa laporan memuat detail di balik alasan-alasan itu. Anda bisa mengabaikannya, kecuali Anda ingin menampilkannya atau membuat keputusan sendiri:

| Field | Isinya |
|---|---|
| `url`, `domain` | URL yang sudah dinormalisasi dan dipindai, beserta domain terdaftarnya. Untuk tautan pendek, ini adalah tujuannya (lihat `short_link`) |
| `redirected_from`, `origin` | Hanya ada jika tautan yang dikirim meneruskan pengunjung ke situs lain. `redirected_from` memuat `url` (seperti yang dikirim), `chain`, dan `target`; sisa laporan menjelaskan `target`. `origin` mendaftar apa yang ditambahkan tautan yang dikirim dan lompatan di sepanjang jalan ke hasil (`bad_reasons`, `risk`, `confirmed`); semua ini sudah dihitung dalam `result` |
| `short_link` | Hanya ada jika tautan yang dikirim berada di pemendek URL: `url` (seperti yang dikirim), `chain` (setiap tautan yang diikuti), `target`, dan `resolved`. Jika `resolved` bernilai `true`, sisa laporan menjelaskan `target`; jika `false`, tujuannya tidak bisa ditemukan dan kesimpulannya dibatasi pada `Suspicious` |
| `features` | Peringkat popularitas, fakta TLD, dan struktur URL (pemendek, IP mentah, punycode, panjang, kedalaman, subdomain, kata kunci, karakter mirip) |
| `infrastructure` | IP hasil resolusi, nameserver, server email |
| `domain_info` | Data pendaftaran dari RDAP atau WHOIS: registrar, tanggal dibuat/kedaluwarsa, umur, DNSSEC. `null` jika pencarian gagal atau situsnya berada di platform hosting (`someone.github.io`). Beberapa registry (.de, .eu) tidak menerbitkan tanggal pembuatan: maka `age_known` bernilai `false` dan `age_days` bernilai `null`, dan `created` adalah tanggal nol `0001-01-01T00:00:00Z` |
| `analysis` | Rantai pengalihan (`chain`, `final_url`, `has_domain_jump`), status HTTP, HSTS |
| `ssl_info`, `tls_info` | Penerbit sertifikat, keabsahan, umur, Certificate Transparency, kecocokan hostname |
| `content_data` | Isi halaman: formulir (login, pembayaran, data pribadi), ke mana formulir mengirim data, iframe tersembunyi, pelacak, dan apakah halaman mengaku sebagai merek yang tidak memiliki domain ini (`brand_check`). Juga, jika ada: `script_redirect` (halaman meneruskan pengunjung lewat skrip atau meta refresh), `provider_block` (halaman peringatan atau penurunan dari host atau CDN, misalnya halaman sela phishing Cloudflare), dan `content_type`/`file_name` untuk respons yang bukan halaman web, seperti unduhan. `null` jika halaman tidak bisa diambil |
| `domain_randomness` | Seberapa mirip nama domainnya dengan buatan mesin |
| `typosquat_result` | Apakah domain meniru domain terkenal (`matched_domain`, `distance`) |
| `threat_feeds` | Kecocokan dengan daftar phishing dan malware yang disimpan server (PhishTank secara bawaan; URLhaus dan OpenPhish jika diaktifkan): `listed`, `match` (`url` untuk tautan ini persis, `host` untuk halaman lain di host yang sama milik satu pemilik), `sources`, dan `checked` (daftar yang sudah dimuat) |
| `safe_browsing`, `web_risk` | Kesimpulan Google, jika layanan itu dikonfigurasi: `listed` dan `threat_types` (`SOCIAL_ENGINEERING`, `MALWARE`, `UNWANTED_SOFTWARE`, `POTENTIALLY_HARMFUL_APPLICATION`). Tidak disertakan jika tidak dikonfigurasi. Jika Anda menampilkan kesimpulan Google, ketentuannya mewajibkan atribusi "Advisory provided by Google" |
| `phishing` | API langsung PhishTank. Hanya dipanggil selama daftar PhishTank belum dimuat, jadi biasanya `null`; sebagai gantinya, `threat_feeds` memuat hasil PhishTank |
| `performance` | Total waktu dan waktu tiap pemeriksaan |

### Pemindaian tidak lengkap

Beberapa pemeriksaan bergantung pada server lain, seperti situs web itu sendiri, dan server itu bisa lambat atau tidak menjawab. Anda tetap mendapat hasil, dan field berikut memberi tahu apa yang tidak ada.

| Field | Arti |
|---|---|
| `incomplete` | `true` jika pemeriksaan yang tidak ada bisa mengubah kesimpulan. Perlakukan kesimpulannya dengan hati-hati dan pindai lagi nanti |
| `incomplete_checks` | Nama pemeriksaan yang tidak selesai, misalnya `["whois_lookup"]`. Tidak disertakan jika semuanya berjalan. Bisa berisi sementara `incomplete` bernilai `false`: batas permintaan dari PhishTank atau Google dicantumkan tetapi tidak membuat hasil menjadi tidak lengkap |
| `errors` | Pesan kesalahan aslinya, untuk debugging. `null` jika tidak ada |

### Caching

url.vet mengingat hasil yang sudah selesai selama 24 jam, jadi memeriksa tautan yang sama lagi langsung selesai dan memberi jawaban yang sama. Hasil dengan `incomplete` bernilai `true` tidak diingat, jadi Anda bisa langsung mencobanya lagi.

### Contoh respons

`https://example.com`, dipindai di server lokal. `domain_info.raw` dan `performance.timings` dipersingkat di sini.

<details>
<summary>Tampilkan respons lengkap</summary>

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "features": {
    "rank": 167,
    "tld": {
      "tld": "com",
      "is_trusted_tld": false,
      "is_risky_tld": false,
      "is_icann": true,
      "is_hosting_platform": false
    },
    "url": {
      "url_shortener": false,
      "uses_ip": false,
      "contains_punycode": false,
      "too_long": false,
      "too_deep": false,
      "has_homoglyph": false,
      "subdomain_count": 0,
      "keywords": {
        "has_keywords": false,
        "found": null,
        "categories": null
      }
    }
  },
  "infrastructure": {
    "ip_addresses": [
      "104.20.23.154",
      "172.66.147.243",
      "2606:4700:10::ac42:93f3",
      "2606:4700:10::6814:179a"
    ],
    "nameservers_valid": true,
    "ns_hosts": [
      "hera.ns.cloudflare.com."
    ],
    "mx_records_valid": false,
    "mx_hosts": [
      "."
    ]
  },
  "domain_info": {
    "domain": "EXAMPLE.COM",
    "registrar": "RESERVED-Internet Assigned Numbers Authority",
    "created": "1995-08-14T04:00:00Z",
    "updated": "2026-08-14T08:01:43Z",
    "expiry": "2027-08-13T04:00:00Z",
    "nameservers": [
      "ELLIOTT.NS.CLOUDFLARE.COM",
      "HERA.NS.CLOUDFLARE.COM"
    ],
    "status": [
      "client delete prohibited",
      "client transfer prohibited",
      "client update prohibited"
    ],
    "dnssec": true,
    "age_known": true,
    "age_human": "31 years 2 months",
    "age_days": 11377,
    "raw": "…",
    "source": "RDAP"
  },
  "analysis": {
    "redirection_result": {
      "is_redirected": false,
      "chain_length": 1,
      "chain": [
        "https://example.com"
      ],
      "final_url": "https://example.com",
      "final_url_domain": "example.com",
      "has_domain_jump": false
    },
    "http_status": {
      "code": 200,
      "text": "OK",
      "success": true,
      "is_redirect": false
    },
    "is_hsts_supported": false
  },
  "ssl_info": {
    "Domain": "example.com",
    "HasTLS": true,
    "ChainValid": true,
    "Issuer": "Cloudflare TLS Issuing ECC CA 3",
    "NotBefore": "2026-09-26T22:49:11Z",
    "NotAfter": "2026-12-25T22:56:35Z",
    "AgeDays": 10,
    "Fingerprint": "85CA6AB068E9BCCE88B6C4AA3C47F7D17228134A457F870D3800E6223A0DF07A",
    "IsSuspicious": false,
    "Reasons": null,
    "CTLogged": true,
    "KnownBadChain": false
  },
  "tls_info": {
    "Present": true,
    "Issuer": "SSL Corporation",
    "AgeDays": 10,
    "HostnameMismatch": false
  },
  "content_data": {
    "url": "https://example.com",
    "title": "Example Domain",
    "has_forms": false,
    "has_login_form": false,
    "has_payment_form": false,
    "has_personal_form": false,
    "form_count": 0,
    "forms": null,
    "iframes": null,
    "has_hidden_iframe": false,
    "has_tracking": false,
    "fetch_duration": 204565569,
    "brand_check": {
      "brand_found": "",
      "is_mismatch": false,
      "detected_names": []
    }
  },
  "domain_randomness": {
    "Domain": "example.com",
    "Label": "example",
    "Length": 7,
    "Entropy": 2.521640636343318,
    "EntropyPerChar": 0.3602343766204741,
    "NormalizedEntropy": 0.06050092369175979,
    "VowelRatio": 0.42857142857142855,
    "DigitRatio": 0,
    "UniqueCharRatio": 0.8571428571428571,
    "LongestConsonantRun": 3,
    "BigramEnglishiness": 0.16666666666666666,
    "RandomnessScore": 0.3567918975896066,
    "IsSuspicious": false,
    "Reasons": []
  },
  "typosquat_result": {
    "is_suspicious": false
  },
  "phishing": null,
  "threat_feeds": {
    "listed": false,
    "checked": [
      "PhishTank",
      "URLhaus"
    ]
  },
  "safe_browsing": {
    "listed": false
  },
  "performance": {
    "total_time": "592.511205ms",
    "timings": [
      {
        "task": "safe_browsing_check",
        "time": "590.676581ms"
      },
      {
        "task": "dns_validity_check",
        "time": "234.826085ms"
      },
      {
        "task": "whois_lookup",
        "time": "228.641904ms"
      },
      {
        "task": "…",
        "time": "…"
      }
    ]
  },
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "neutral_reasons": [
        "Standard, officially recognized domain extension.",
        "No email server configured for this domain."
      ],
      "good_reasons": [
        "Global Giant: Ranked #167 worldwide.",
        "Long-standing domain history (31 years 2 months).",
        "Advanced DNS security enabled (DNSSEC)."
      ],
      "bad_reasons": null
    }
  },
  "incomplete": false,
  "errors": null
}
```

</details>

---

## Endpoint lainnya

Sebagian besar menjalankan satu pemeriksaan saja dan terutama berguna untuk pengujian. [Swagger](#dokumentasi-interaktif-swagger-ui) menunjukkan persis apa yang dikembalikan masing-masing.

Kecuali deskripsinya menyebutkan lain, tambahkan tautannya sebagai `?url=`, seperti di atas.

### Analisis

| Metode | Path | Deskripsi |
|---|---|---|
| `GET` | `/api/v1/analyze` | Menjalankan setiap pemeriksaan dan mengembalikan laporan lengkap |
| `POST` | `/api/v1/report` | Melaporkan hasil yang salah. Body JSON: `url` (wajib), `verdict`, `score`, `expected_verdict` (`Safe`/`Suspicious`/`Risky`), `comment` (maks. 1000 karakter). Ditambahkan sebagai satu baris JSON ke `REPORTS_FILE` (bawaan `data/reports.jsonl`) |

### Tautan itu sendiri

| Metode | Path | Deskripsi |
|---|---|---|
| `GET` | `/api/v1/length` | Apakah tautannya luar biasa panjang? |
| `GET` | `/api/v1/depth` | Apakah bagiannya luar biasa banyak? |
| `GET` | `/api/v1/punycode` | Apakah memakai punycode, yang bisa menyembunyikan nama palsu? |
| `GET` | `/api/v1/ip/check` | Apakah memakai angka (alamat IP) sebagai pengganti nama? |
| `GET` | `/api/v1/url-shortener` | Apakah ini tautan pendek? |
| `GET` | `/api/v1/trusted-tld` | Apakah akhirannya tepercaya, seperti `.gov`? |
| `GET` | `/api/v1/risky-tld` | Apakah akhirannya sering dipakai penipu? |

### Domain

| Metode | Path | Deskripsi |
|---|---|---|
| `GET` | `/api/v1/ip/resolve` | Alamat IP mana yang dituju domain ini? |
| `GET` | `/api/v1/rank` | Seberapa populer situs webnya? |
| `GET` | `/api/v1/domain-info` | Kapan domain didaftarkan, dan di perusahaan mana? |

### Koneksi

| Metode | Path | Deskripsi |
|---|---|---|
| `GET` | `/api/v1/hsts` | Apakah situsnya mewajibkan koneksi aman (HSTS)? |
| `GET` | `/api/v1/redirects` | Ke mana tautan ini mengarah, langkah demi langkah? |
| `GET` | `/api/v1/status-code` | Apakah halamannya termuat, atau menampilkan kesalahan? |

### Utilitas

| Metode | Path | Deskripsi |
|---|---|---|
| `GET` | `/health` | Apakah url.vet berjalan? |
| `GET` | `/api/v1/health` | Sama, dengan versi |
| `GET` | `/api/v1/screenshot` | Gambar halaman, sebagai file PNG. `400` jika mengarah ke alamat pribadi, `503` jika terlalu banyak yang sedang diproses |
| `GET` | `/metrics` | Angka untuk [pemantauan](performance.md#metrik-prometheus). `404` kecuali klien berada di host ini atau jaringan pribadi |
| `GET` | `/swagger/*` | Halaman Swagger |

### Admin

Endpoint ini memerlukan kata sandi admin. [Atur dulu](security.md#mengatur-kata-sandi-admin).

Masuklah untuk mendapat *token*, tanda masuk sementara yang berlaku 24 jam:

```bash
curl -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" -d '{"password":"your-password"}'
# {"token":"..."}
```

Lalu kirim token itu di setiap permintaan, dalam sebuah header: `Authorization: Bearer <token>`. Tanpanya, Anda mendapat `401`.

| Metode | Path | Deskripsi |
|---|---|---|
| `POST` | `/api/v1/admin/login` | Body JSON: `password`. Mengembalikan `token`. `401` jika kata sandi salah, `503` jika kata sandi belum dikonfigurasi. Dibatasi 5 percobaan per menit per IP |
| `GET` | `/api/v1/admin/stats` | Jumlah, rasio cache hit, rata-rata durasi, domain dan kesimpulan teratas, dari 100 pemindaian terakhir |
| `GET` | `/api/v1/admin/recent` | 100 pemindaian terakhir (`scans`), yang terbaru dulu |
| `GET` | `/api/v1/admin/errors` | 50 kesalahan pemeriksaan terakhir (`errors`), yang terbaru dulu |
| `GET` | `/api/v1/admin/reports` | Laporan "hasil salah" dari pengguna (`reports`), yang terbaru dulu |
| `DELETE` | `/api/v1/admin/reports/{id}` | Menghapus sebuah laporan |
| `GET` | `/api/v1/admin/cache` | Setiap entri cache (`keys`), dengan `prefix`, `ttl_seconds`, dan `value` |
| `DELETE` | `/api/v1/admin/cache/{key}` | Menghapus satu entri cache |
| `DELETE` | `/api/v1/admin/cache` | Menghapus semua entri cache |

Statistik, pemindaian terbaru, dan kesalahan disimpan di memori, jadi semuanya kosong lagi setelah dimulai ulang.

### Daftar (untuk ekstensi browser)

Sebuah program bisa mengunduh daftar ini dan mencari tautan sendiri, tanpa mengirimnya ke mana pun. [Ekstensi Chrome](chrome-extension.md) memakai daftar situs yang dikenal untuk melewati situs yang tidak perlu diperiksanya.

Keduanya mendukung `ETag`: kirim kembali nilainya sebagai `If-None-Match`, dan Anda mendapat jawaban pendek `304 Not Modified` kecuali daftarnya sudah berubah.

| Metode | Path | Deskripsi |
|---|---|---|
| `GET` | `/api/v1/lists/threats` | Tautan phishing dan malware yang dikenal (PhishTank, URLhaus; tidak pernah OpenPhish, karena ketentuannya melarang meneruskannya) sebagai prefiks SHA-256 8 byte yang terurut, dalam base64 di `prefixes`. Setiap tautan di-hash dalam bentuk ternormalisasi: tanpa skema, host huruf kecil tanpa `www.`, satu garis miring di akhir dan fragmen dibuang, query dipertahankan. Klien meng-hash tautan dengan cara yang sama dan mencarinya secara lokal, jadi tidak ada yang dikirim |
| `GET` | `/api/v1/lists/known-sites` | 10.000 situs paling populer (`sites`), dan host di dalamnya tempat siapa saja bisa menerbitkan (`user_content`: Google Docs dan Sites, GitHub Pages, penyimpanan cloud…), yang tetap harus diperiksa klien |

---

## Batas permintaan

Setiap pengunjung (alamat IP) bisa membuat 20 permintaan per menit, di seluruh API. Setiap jawaban memberi tahu berapa yang tersisa:

```
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 19
X-RateLimit-Reset: <unix timestamp>
```

`Reset` adalah Unix timestamp, yaitu jumlah detik sejak 1970.

Setelah batas terlampaui, Anda mendapat status `429`, dan `retry_after` menyebutkan berapa detik harus menunggu. Jika header ini tidak ada, berarti cache tidak berjalan, dan batas permintaan juga tidak ada.

Di server Anda sendiri, Anda bisa mengubah batasnya: lihat [performance.md](performance.md#pengaturan-yang-bisa-disetel).

---

## Kesalahan

Jika ada yang salah, statusnya 400 atau lebih, dan jawabannya menjelaskan masalahnya. Beberapa jawaban juga memuat `"status": "ERROR"`.

```json
{ "error": "description of the problem" }
```

<!-- translated from docs/api.md 394bbe1c3050 -->
