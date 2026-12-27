# Cara kerja url.vet

<!-- languages -->

[English](../architecture.md) · [中文](../zh/architecture.md) · [Español](../es/architecture.md) · [Português (Brasil)](../pt-BR/architecture.md) · [日本語](../ja/architecture.md) · [Français](../fr/architecture.md) · [Русский](../ru/architecture.md) · [Deutsch](../de/architecture.md) · [한국어](../ko/architecture.md) · **Bahasa Indonesia** · [Türkçe](../tr/architecture.md) · [Tiếng Việt](../vi/architecture.md)

<!-- /languages -->

Halaman ini menjelaskan apa yang terjadi saat Anda memeriksa tautan, apa yang dicari url.vet, dan bagaimana ia menentukan kesimpulan. Paruh pertama untuk semua orang. Bagian [Untuk developer](#untuk-developer) membahas kodenya.

Jika Anda menemukan kata yang tidak Anda kenal, lihat [glosarium](glossary.md).

## Ringkasnya

Anda memberikan sebuah tautan kepada url.vet. Ia mengunjungi halamannya untuk Anda, menjalankan 21 pemeriksaan sekaligus, dan menjumlahkan temuannya. Lalu ia memberi Anda:

- **skor** dari 0 sampai 100, makin tinggi makin aman
- **kesimpulan**: Aman (Safe), Mencurigakan (Suspicious), atau Berisiko (Risky)
- **alasan**, dalam bahasa Inggris yang mudah dipahami

Tidak ada kecerdasan buatan yang mengambil keputusan. Setiap poin berasal dari aturan yang bisa dibaca orang.

## Bagian-bagiannya

![Arsitektur url.vet](../../assets/id/architecture.png)

url.vet terdiri dari empat bagian. Masing-masing berjalan dalam *container*-nya sendiri, yaitu kotak tertutup yang memisahkan program satu sama lain:

| Bagian | Nama di Docker | Fungsinya |
|---|---|---|
| Situs web | `urlvet-web` | Halaman yang Anda lihat di browser |
| Backend | `urlvet-backend` | Otaknya. Ia menjalankan pemeriksaan dan menghitung skor |
| Chrome | `urlvet-chrome` | Browser tanpa jendela. Ia mengambil gambar halaman yang Anda lihat di samping hasil |
| Cache | `urlvet-valkey` | Ingatan jangka pendek. Ia menyimpan hasil selama 24 jam, jadi memeriksa tautan yang sama lagi langsung selesai |

Browser Anda memuat situs web, lalu situs web berbicara dengan backend. [Ekstensi Chrome](chrome-extension.md) dan program lain juga bisa berbicara dengan backend.

**Hanya backend yang bisa menjangkau internet.** Chrome membuka halaman yang mungkin berbahaya, jadi ia dikurung: semua yang dimuatnya melewati filter di backend. Lihat [Keamanan](security.md#perlindungan-ssrf).

Untuk melakukan pemeriksaannya, backend menghubungi:

- situs web yang sedang Anda periksa
- server DNS, yang mengubah nama seperti `example.com` menjadi alamat
- catatan pendaftaran (RDAP dan WHOIS), yang menyebutkan kapan sebuah domain didaftarkan
- daftar tautan berbahaya yang sudah dikenal. Daftar ini diunduh lebih dulu, jadi pemiliknya tidak tahu tautan mana yang Anda periksa
- Google, hanya jika pengelola server mengaktifkannya. [Apa yang dilihat Google](configuration.md#daftar-ancaman-juga-serverenv) bergantung pada layanannya

## Yang terjadi saat Anda memeriksa tautan

![Alur pemindaian url.vet](../../assets/id/pipeline.png)

1. **Merapikan tautan.** Jika Anda mengetik `example.com`, itu menjadi `https://example.com`.
2. **Melihat cache.** Jika seseorang sudah memeriksa tautan ini dalam 24 jam terakhir, Anda langsung mendapat hasil itu.
3. **Mengikuti tautan pendek.** Tautan seperti `bit.ly/abc` tidak memberi tahu apa pun tentang tujuannya. url.vet mengikutinya, sampai 10 langkah, dan memeriksa halaman di ujungnya. Jika ujungnya tidak ditemukan, kesimpulannya tidak bisa lebih baik daripada Mencurigakan.
4. **Menjalankan 21 pemeriksaan sekaligus.** Waktunya 15 detik. Jika ada yang terlalu lambat, hasilnya menyebutkan mana yang tidak ada.
5. **Membuang peringatan palsu.** Beberapa hal tampak janggal tetapi wajar di situs terkenal.
6. **Menghitung skor dan kesimpulan.**
7. **Mengikuti tautan jika mengarah ke tempat lain.** Beberapa tautan meneruskan Anda ke situs web yang berbeda. Yang penting adalah tempat Anda akhirnya tiba, jadi url.vet memeriksa halaman itu juga. Situs terkenal di awal tidak bisa membuat halaman buruk di akhir tampak aman.
8. **Menyimpan hasil** selama 24 jam, kecuali ada pemeriksaan penting yang gagal.
9. **Menampilkan hasil kepada Anda.** Gambar halamannya dibuat terpisah dan bisa muncul sedikit belakangan.

## Cara kerja skor

Setiap pemeriksaan bisa menambahkan **poin kepercayaan** (tanda baik) atau **poin risiko** (tanda peringatan). Masing-masing totalnya berkisar dari 0 sampai 100.

### Rumus skor

```
score = 50 + (trust − risk) ÷ 2
```

Tautan yang sama sekali tidak dikenal url.vet mendapat 50, tepat di tengah. Tanda baik menaikkan skor dan tanda peringatan menurunkannya.

| Skor | Kesimpulan | Artinya |
|---|---|---|
| 65 sampai 100 | **Aman** (Safe) | Tidak ditemukan hal yang mengkhawatirkan, dan ada tanda-tanda baik |
| 30 sampai 64 | **Mencurigakan** (Suspicious) | Hati-hati. Ada yang janggal, atau terlalu sedikit yang diketahui |
| 0 sampai 29 | **Berisiko** (Risky) | Tanda peringatan yang kuat. Jangan memasukkan informasi apa pun |

**Contoh.** Sebuah situs punya 80 poin kepercayaan dan 10 poin risiko. Skornya 50 + (80 − 10) ÷ 2 = 85, jadi Aman.

**Dua hal tidak pernah bisa Aman**, sepercaya apa pun situs webnya:

- **unduhan program dari situs tempat siapa saja bisa mengunggah file**, seperti GitHub atau Google Drive. Situsnya bisa dipercaya, tetapi orang yang mengunggah file itu belum tentu
- **tautan pendek yang tidak bisa diikuti**, karena tidak ada yang tahu ke mana tujuannya

Skor keduanya berhenti di 64.

## Yang diperiksa url.vet

Ke-21 pemeriksaan mencari 39 tanda, dalam tujuh kelompok.

**Tautan itu sendiri** (8 tanda). Tanda-tanda ini tidak memerlukan koneksi internet.

1. Memakai angka mentah (alamat IP) sebagai pengganti nama
2. Memakai *punycode*, cara menulis huruf asing yang bisa menyembunyikan nama palsu
3. Merupakan tautan pendek. Maka halaman tujuannya yang diperiksa
4. Sangat panjang, lebih dari 150 karakter
5. Punya banyak bagian, lebih dari 6 tingkat folder
6. Memuat kata yang sering dipakai tautan phishing, seperti `login`, `verify`, `secure`, atau `update`
7. Terlalu banyak bagian di depan nama domain, seperti pada `login.bank.secure.example.com`
8. Memuat huruf asing yang tampak seperti huruf biasa, misalnya `а` Rusia pada `аpple.com`

Tanda 4 dan 5 tidak memberatkan situs terkenal.

**Koneksi** (4 tanda)

9. Melompat melewati banyak alamat sebelum sampai
10. Berakhir di situs web yang berbeda. Ini tidak dihitung jika situs terkenal meneruskan Anda ke situs terkenal lain atau ke salah satu situs miliknya sendiri
11. Situsnya mewajibkan koneksi aman (HSTS)
12. Halamannya termuat dengan baik atau menampilkan kesalahan

**Catatan alamat domain, DNS** (3 tanda)

13. Domain punya name server yang berfungsi
14. Domain bisa menerima email
15. Namanya mengarah ke alamat yang nyata

**Sertifikat keamanan** (2 tanda). Inilah yang ada di balik ikon gembok di browser Anda.

16. Sertifikatnya ada, dan dibuat untuk situs web ini
17. Sertifikatnya sah, belum kedaluwarsa, berasal dari penerbit yang dikenal, dan tercatat secara publik

**Riwayat dan nama domain** (6 tanda)

18. Seberapa populer situsnya, dari daftar satu juta situs yang paling banyak dikunjungi. Tidak ada di daftar hanya memberatkan situs jika situs itu baru atau umurnya tidak diketahui
19. Akhiran nama, seperti `.gov` (tepercaya) atau akhiran yang sering dipakai penipu. Hosting gratis juga dihitung di sini: halaman seperti `someone.github.io` dinilai sendiri, bukan dari reputasi GitHub
20. Seberapa tua domainnya. Di bawah 90 hari adalah tanda peringatan, karena situs phishing biasanya benar-benar baru. Lebih dari setahun adalah tanda baik, dan lebih baik lagi setelah 3 dan 5 tahun. Beberapa negara tidak menerbitkan informasi ini, dan dalam hal itu tidak dihitung ke mana pun
21. Apakah catatan alamatnya ditandatangani secara digital (DNSSEC)
22. Apakah namanya tampak seperti huruf acak buatan komputer
23. Apakah namanya meniru nama yang dikenal: salah eja dari salah satu 5.000 situs yang paling banyak dikunjungi (`paypa1.com`), atau salah satu dari 500+ nama merek dengan kata tambahan (`paypal-login.com`)

**Halaman** (12 tanda)

24. Meminta Anda login, di situs yang baru atau tidak dikenal
25. Meminta data kartu
26. Meminta informasi pribadi
27. Punya frame tersembunyi, yang bisa dipakai untuk mencuri klik atau kata sandi
28. Punya gambar pelacak yang tidak terlihat
29. Judulnya menyebut merek yang tidak memiliki domain itu. url.vet mengenal 500+ merek, dari bank sampai perusahaan pengiriman
30. Sebuah formulir mengirim ketikan Anda ke situs web lain
31. Meminta kata sandi tanpa koneksi aman
32. Sebuah skrip meneruskan Anda ke situs web lain
33. Perusahaan hosting sudah mengganti halamannya dengan peringatan
34. Halamannya berada di salah satu folder milik WordPress sendiri, tempat penjahat menyembunyikan halaman di situs yang diretas
35. Mengunduh program (`.exe`, `.msi`, `.apk`, `.dmg`, dan sebagainya)

**Daftar tautan berbahaya yang sudah dikenal** (4 tanda)

36. Tautan ini persis sudah dilaporkan. Daftar PhishTank selalu dipakai; URLhaus dan OpenPhish bisa diaktifkan
37. Halaman lain di situs yang sama sudah dilaporkan. Ini hanya dihitung jika satu orang mengendalikan seluruh situs
38. Google Safe Browsing atau Web Risk memperingatkannya, jika diaktifkan
39. PhishTank mengenalnya saat ditanya langsung. Ini hanya terjadi sampai daftarnya selesai dimuat

---

## Untuk developer

### Letak kodenya

```
server/                     backend, dalam Go
├── cmd/urlvet/             tempat program dimulai
├── internal/
│   ├── analyzer/           menjalankan pemeriksaan dan menilai hasil
│   │   ├── analyze.go      urutan langkah, tautan pendek, cache
│   │   ├── runner.go       menjalankan pemeriksaan sekaligus, dengan batas waktu
│   │   ├── tasks.go        ke-21 pemeriksaan
│   │   ├── exceptions.go   peringatan palsu yang sudah dikenal, dibuang sebelum dinilai
│   │   ├── redirects.go    tujuan mana yang diikuti
│   │   └── result.go       poin, kesimpulan, dan alasan
│   ├── handler/            alamat web (endpoint) dan apa yang dikembalikannya
│   │   ├── router.go       daftar semua endpoint
│   │   └── middleware/     batas permintaan, login admin, metrik, log permintaan
│   ├── service/
│   │   ├── checks/         kode di balik setiap pemeriksaan, dan koneksi aman
│   │   ├── screenshot/     pratinjau halaman, dan filter Chrome
│   │   ├── cache/          berbicara dengan Valkey
│   │   ├── threatfeeds/    daftar tautan berbahaya, dan layanan Google
│   │   ├── typosquat/      nama yang mirip
│   │   ├── domaininfo/     umur dan pendaftaran domain
│   │   └── rank/           popularitas
│   ├── constants/          merek, layanan tautan pendek, perusahaan hosting, waktu cache
│   ├── logger/             log, dengan tautan dan alamat IP dibuang
│   └── admintoken/         token login admin
web/
├── website/                situs web, dalam SvelteKit
└── chrome-extension/       ekstensi Chrome
docker/
├── dev/                    versi pengembangan
└── prod/                   versi biasa
docs/                       halaman-halaman ini, dengan satu folder untuk tiap bahasa lain
```

### Cara pemindaian berjalan

- `GET /api/v1/analyze?url=…` masuk ke `handler/analyze.go`, yang memanggil `analyzer.Analyze`.
- Setiap pemeriksaan adalah sebuah *task* yang berjalan di goroutine-nya sendiri. Semua task berbagi `Input` yang hanya bisa dibaca dan menulis ke `Output` yang dilindungi lock. Jika satu crash, yang lain tetap berjalan.
- Seluruh pemindaian punya waktu 15 detik. Tujuan yang diikuti mendapat 12 detik sendiri, dan paling banyak dua yang diikuti.
- Jika ada tujuan yang diikuti, kepercayaan hanya berasal dari tempat tautan berakhir. Risiko juga berasal dari tautan itu sendiri dan setiap persinggahan di jalan. Laporan menampilkannya di `redirected_from` dan `origin`.
- `applyExceptions` berjalan sebelum `GenerateResult`, yang memberikan poin dan menulis alasan.
- Hasil tidak disimpan di cache jika ada pemeriksaan gagal yang bisa mengubah kesimpulan.

### Dua versi

| | Pengembangan | Biasa (produksi) |
|---|---|---|
| Jalankan dengan | `make dev-start` | `make start` |
| Backend | Dibangun ulang saat Anda mengedit kode | Satu program hasil kompilasi, di Alpine Linux |
| Situs web | Vite, di port 5173 | File siap pakai yang disajikan Caddy, di port 3000 |
| Port cache 6379 | Terbuka untuk komputer Anda sendiri | Tertutup |

Docker memakai dua jaringan. `urlvet-net` menghubungkan situs web, backend, dan cache. `urlvet-chrome-net` hanya menghubungkan Chrome dan backend, dan tidak punya akses internet.

Untuk menjalankan salah satu versi, lihat [Instalasi](setup.md). Untuk alasan di balik pilihan-pilihan ini, lihat [Keputusan desain](design-decisions.md).

<!-- translated from docs/architecture.md cf31c081ad68 -->
