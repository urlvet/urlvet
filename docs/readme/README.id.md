<div align="center">

# url.vet

**tautan mencurigakan? cek saja di url.vet**

**Situs web: [url.vet](https://url.vet)**


Tidak yakin sebuah tautan aman? Tempelkan ke url.vet. url.vet mengunjungi halamannya untuk Anda, mencari tanda-tanda penipuan, lalu memberi Anda skor, kesimpulan yang jelas, dan gambar halamannya, lengkap dengan semua alasannya dalam bahasa Inggris yang mudah dipahami.

**Gratis dan open source · Tanpa mendaftar · Situs web, ekstensi Chrome, dan API · Jalankan salinan Anda sendiri dengan Docker**

> Alternatif open source untuk VirusTotal, CheckPhish, dan URLScan.io yang bisa Anda jalankan sendiri


[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Svelte](https://img.shields.io/badge/Svelte-5-orange?logo=svelte)](https://svelte.dev)
[![Lisensi](https://img.shields.io/badge/License-AGPL--3-blue.svg)](../../LICENSE)
[![Bintang GitHub](https://img.shields.io/github/stars/urlvet/urlvet?style=social)](https://github.com/urlvet/urlvet)
[![Commit terakhir](https://img.shields.io/github/last-commit/urlvet/urlvet)](https://github.com/urlvet/urlvet/commits/main)

<!-- languages -->

[English](../../README.md) · [中文](README.zh.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [日本語](README.ja.md) · [Français](README.fr.md) · [Русский](README.ru.md) · [Deutsch](README.de.md) · [한국어](README.ko.md) · **Bahasa Indonesia** · [Türkçe](README.tr.md) · [Tiếng Việt](README.vi.md)

<!-- /languages -->

[⚡ Mulai cepat](#mulai-cepat) · [⚙️ Cara kerja](#cara-kerja) · [🏛 Bagian-bagiannya](#bagian-bagiannya) · [📚 Dokumentasi](#dokumentasi) · [🤝 Berkontribusi](#berkontribusi)

<sub>Juga dikenal sebagai URLvet · Dulu bernama SafeSurf</sub>

</div>

---

## Lihat cara pakainya

![Demo deteksi phishing](../../assets/demo.gif)

Coba di **[url.vet](https://url.vet)**. Gratis, dan Anda tidak perlu punya akun.


## Mulai cepat

**Hanya ingin memeriksa tautan?** Buka [url.vet](https://url.vet). Tidak ada yang perlu dipasang.

**Ingin menjalankan salinan Anda sendiri?** Anda memerlukan [Docker](https://docs.docker.com/get-started/get-docker/), program gratis yang menjalankan url.vet beserta semua yang dibutuhkannya. Kemudian buka terminal dan ikuti langkah-langkah ini.

**1. Unduh url.vet dan buat file pengaturan Anda:**

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

**2. Tambahkan dua kunci rahasia.** Jalankan `openssl rand -hex 32` dua kali untuk membuat dua kata sandi acak. Taruh yang satu setelah `ADMIN_JWT_SECRET=` di file `server/.env`, dan yang lain setelah `CACHE_PASSWORD=` di file `docker/prod/.env`.

**3. Jalankan.** Pertama kali, prosesnya butuh beberapa menit:

```bash
make start
```

**4. Buka [localhost:3000](http://localhost:3000)** di browser Anda dan periksa sebuah tautan.

Baru pertama kali? [Panduan instalasi](../id/setup.md) menjelaskan setiap langkah, termasuk untuk Windows. Jika ada yang tidak berjalan, lihat [Pemecahan masalah](../id/troubleshooting.md). Agar orang lain bisa memakai salinan Anda lewat internet, lihat [Deployment](../id/deployment.md).


## Yang Anda dapatkan

- **Jawaban yang jelas:** Aman (Safe), Mencurigakan (Suspicious), atau Berisiko (Risky), dengan skor dari 0 sampai 100
- **Alasannya:** semua yang ditemukan url.vet, dalam bahasa Inggris yang mudah dipahami
- **Gambar halamannya,** jadi Anda tidak perlu membukanya sendiri
- **Pemeriksaan langsung:** url.vet melihat halaman seperti keadaannya sekarang, bukan hanya laporan lama
- **Privasi:** tanpa akun, tanpa cookie, tanpa pelacak


## Perbandingan dengan alat lain

Setiap alat ini unggul dalam hal yang berbeda:

| | url.vet | VirusTotal | Google Safe Browsing | urlscan.io |
|---|---|---|---|---|
| **Paling cocok untuk** | Mengetahui apakah sebuah tautan aman, dan alasannya | Melihat pendapat banyak perusahaan keamanan | Mendapat peringatan otomatis saat menjelajah | Mempelajari dengan tepat apa yang dilakukan sebuah halaman |
| **Cara memutuskan** | Aturan yang bisa dibaca siapa saja, ditambah daftar ancaman | Lebih dari 70 pemindai dan daftar blokir | Daftar milik Google sendiri | Pemindaian dan riset sendiri, termasuk AI |
| **Yang Anda dapatkan** | Kesimpulan, dengan alasan dalam bahasa sederhana | Kesimpulan setiap pemindai dan detail teknis | Jenis ancaman, jika tautan ada di daftar | Laporan teknis yang terperinci |
| **Gambar halaman** | ✅ | ❌ | ❌ | ✅ |
| **Privasi pemeriksaan Anda** | Tidak pernah dipublikasikan. Hasil yang disimpan dihapus setelah 24 jam | Laporan dibagikan kepada komunitas dan mitranya | Aplikasi bisa memeriksa tanpa mengirim tautan lengkap ke Google | Tergantung visibilitas yang Anda pilih |
| **Perlindungan di browser** | Ekstensi Chrome memperingatkan Anda tentang halaman berisiko¹ | Ekstensi memeriksa tautan saat Anda memintanya | Sudah ada di Chrome dan browser lain | Ekstensi untuk Chrome dan Firefox |
| **Juga memeriksa file** | ❌ | ✅ | ❌ | ❌ |
| **Open source, dan Anda bisa menjalankan salinan sendiri** | ✅ | ❌ | ❌ | ❌ |

¹ Untuk saat ini dipasang [dari repositori ini](../id/chrome-extension.md).

**Kapan sebaiknya memakai alat lain:** pilih VirusTotal untuk memeriksa file atau melihat pendapat banyak pemindai, dan urlscan.io untuk menyelidiki halaman secara mendalam. Alat mana pun yang Anda pakai, biarkan perlindungan bawaan browser tetap aktif. Untuk tautan yang benar-benar penting, periksa dengan lebih dari satu alat.

<sub>Diperiksa pada Desember 2026 berdasarkan dokumentasi [VirusTotal](https://docs.virustotal.com/docs/how-it-works), [Safe Browsing](https://developers.google.com/safe-browsing/reference), dan [urlscan.io](https://urlscan.io/about/). Ada yang salah atau sudah usang? [Beri tahu kami](https://github.com/urlvet/urlvet/issues).</sub>

## Untuk siapa

- **Siapa saja** yang menerima tautan aneh lewat pesan atau email
- **Orang yang peduli privasi.** Log kami tidak memuat alamat IP Anda maupun tautan lengkap yang Anda periksa. Situs yang Anda periksa melihat server kami, bukan Anda
- **Developer** yang ingin memeriksa tautan di program mereka sendiri
- **Tim keamanan dan peneliti**


## Vetty

Vetty adalah klip kertas di sudut situs web. Ia mengajak Anda berkeliling dan membantu Anda memahami hasil pemeriksaan. Ia terinspirasi oleh Clippy, klip kertas pembantu dari perangkat lunak perkantoran zaman dulu.


## Pakai dari program Anda sendiri

url.vet punya API, cara bagi program lain untuk memeriksa tautan. Kirimkan sebuah tautan:

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

Anda akan menerima kesimpulan dan alasannya, di dalam `result`. Ini contoh yang dipersingkat:

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "good_reasons": ["Long-standing domain history (31 years 2 months)."],
      "neutral_reasons": ["No email server configured for this domain."],
      "bad_reasons": null
    }
  },
  "incomplete": false
}
```

Lihat [Referensi API](../id/api.md) untuk semua yang dikembalikannya.


## Cara kerja

url.vet menjalankan 21 pemeriksaan sekaligus dan mencari 39 tanda, yang baik maupun yang buruk. Setiap tanda menambah kepercayaan atau risiko, dan semuanya bersama-sama membentuk skor:

| Skor | Kesimpulan | Artinya |
|---|---|---|
| 65 sampai 100 | **Aman** (Safe) | Tidak ditemukan hal yang mengkhawatirkan, dan ada tanda-tanda baik |
| 30 sampai 64 | **Mencurigakan** (Suspicious) | Hati-hati. Ada yang janggal, atau terlalu sedikit yang diketahui |
| 0 sampai 29 | **Berisiko** (Risky) | Tanda peringatan yang kuat. Jangan memasukkan informasi apa pun |

Tautan yang sama sekali tidak dikenal url.vet mulai di tengah, yaitu 50. Tautan pendek, seperti `bit.ly/abc`, diikuti dulu, lalu halaman yang ditujunya yang diperiksa.

Inilah yang dilihatnya:

| Kelompok | Contoh |
|---|---|
| **Tautan itu sendiri** | Angka sebagai pengganti nama, huruf yang hanya tampak normal, kata seperti `login` atau `verify` |
| **Koneksi** | Apakah Anda diteruskan ke situs lain, koneksi aman |
| **Catatan alamat (DNS)** | Apakah domain disiapkan dengan benar |
| **Sertifikat keamanan** | Apakah sertifikatnya sah dan memang milik situs ini |
| **Domain** | Seberapa tua dan populer domainnya, dan apakah namanya meniru salah satu dari 500+ merek (`paypal-login.com`) |
| **Halaman** | Formulir yang meminta kata sandi atau data kartu, nama merek yang tidak cocok dengan alamatnya, bagian tersembunyi, unduhan program |
| **Daftar tautan berbahaya yang sudah dikenal** | PhishTank, ditambah URLhaus, OpenPhish, dan Google jika diaktifkan |

Tidak ada AI yang menentukan kesimpulan. Setiap poin berasal dari aturan yang bisa dibaca orang, jadi url.vet selalu bisa memberi tahu Anda alasannya. [Daftar lengkap pemeriksaan](../id/architecture.md#yang-diperiksa-urlvet) menjelaskan semua 39 tanda.

![Alur pemindaian url.vet](../../assets/id/pipeline.png)


## Yang tidak bisa dilakukannya

- **url.vet bisa salah.** Situs baru yang jujur mungkin tampak mencurigakan, dan tiruan yang sangat cerdik mungkin tampak baik-baik saja.
- **"Aman" (Safe) bukan jaminan.** Artinya, url.vet tidak menemukan hal yang mengkhawatirkan. Jika sebuah pesan mendesak Anda agar cepat-cepat, atau meminta uang atau kata sandi, tetaplah berhati-hati.


## Bagian-bagiannya

url.vet terdiri dari empat program yang berjalan bersama di Docker:

![Arsitektur url.vet](../../assets/id/architecture.png)

| Bagian | Fungsinya |
|---|---|
| **Situs web** (`urlvet-web`) | Halaman yang Anda lihat. Dibuat dengan SvelteKit |
| **Backend** (`urlvet-backend`) | Menjalankan pemeriksaan dan menghitung skor. Ditulis dalam Go |
| **Chrome** (`urlvet-chrome`) | Mengambil gambar halaman. Chrome ini tidak punya akses internet sendiri: semua yang dimuatnya melewati filter keamanan di backend |
| **Cache** (`urlvet-valkey`) | Mengingat hasil selama 24 jam, jadi memeriksa tautan yang sama lagi langsung selesai |

[Cara kerja url.vet](../id/architecture.md) membahasnya lebih rinci.


## Dokumentasi

| Saya ingin… | Baca ini |
|---|---|
| Menjalankannya di komputer saya sendiri | [Instalasi](../id/setup.md) |
| Memasangnya di server untuk orang lain | [Deployment](../id/deployment.md) |
| Memperbaiki masalah | [Pemecahan masalah](../id/troubleshooting.md) |
| Mengubah pengaturan | [Konfigurasi](../id/configuration.md) |
| Mengatur kata sandi admin | [Keamanan](../id/security.md) |
| Membuat cadangan, membaca log | [Pemeliharaan](../id/maintenance.md) |
| Memahami cara url.vet memutuskan | [Cara kerja](../id/architecture.md) |
| Mencari arti sebuah istilah | [Glosarium](../id/glossary.md) |
| Memakainya dari program saya | [Referensi API](../id/api.md) |
| Menambahkannya ke Chrome | [Ekstensi Chrome](../id/chrome-extension.md) |
| Mengetahui kecepatannya, atau alasan di baliknya | [Performa](../id/performance.md) · [Keputusan desain](../id/design-decisions.md) |
| Menjalankan tes | [Pengujian](../id/testing.md) |

Coba API-nya di browser Anda: [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html)


## Sitasi

Jika Anda memakai proyek ini dalam karya akademis atau penelitian, mohon cantumkan sitasinya. Lihat [CITATION.cff](../../CITATION.cff).

## Lisensi

Hak Cipta (C) 2021–2026 Abhishek K P

Anda bisa memilih salah satu dari dua lisensi:

- **Gratis:** [GNU Affero General Public License v3.0](../../LICENSE) (AGPL-3.0). Anda boleh memakai, mengubah, dan menghosting url.vet secara gratis. Jika Anda menyediakan versi yang sudah diubah kepada orang lain lewat internet, Anda wajib membagikan kode sumbernya kepada mereka.
- **Komersial:** [lisensi](../../COMMERCIAL.md) berbayar untuk perusahaan yang tidak bisa membagikan perubahannya.

[Penjelasan lisensi](../id/licensing.md) menerangkan keduanya dalam bahasa Indonesia yang sederhana.


## Berkontribusi

- Menemukan bug? → [Buat issue](https://github.com/urlvet/urlvet/issues)
- Punya pertanyaan atau ide? → [Mulai diskusi](https://github.com/urlvet/urlvet/discussions)
- Ingin membantu? → [Panduan kontribusi](../id/contributing.md). Anda tidak harus seorang programmer

Jika proyek ini bermanfaat bagi Anda, pertimbangkan untuk memberinya bintang.

<!-- translated from README.md 1b8341de958e -->
