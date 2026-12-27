# Glosarium

<!-- languages -->

[English](../glossary.md) · [中文](../zh/glossary.md) · [Español](../es/glossary.md) · [Português (Brasil)](../pt-BR/glossary.md) · [日本語](../ja/glossary.md) · [Français](../fr/glossary.md) · [Русский](../ru/glossary.md) · [Deutsch](../de/glossary.md) · [한국어](../ko/glossary.md) · **Bahasa Indonesia** · [Türkçe](../tr/glossary.md) · [Tiếng Việt](../vi/glossary.md)

<!-- /languages -->

Penjelasan singkat dan sederhana tentang istilah yang dipakai di url.vet dan dokumentasinya, dari A sampai Z.

## A

**AGPL-3.0**: lisensi url.vet. Anda boleh memakai, mengubah, dan membagikan url.vet secara gratis. Jika Anda menjalankan versi yang sudah diubah sebagai layanan untuk orang lain, Anda wajib membagikan perubahan Anda kepada mereka.

**Alamat IP**: angka yang mengenali sebuah koneksi di internet, misalnya `93.184.216.34`. Situs web yang jujur memakai nama, jadi tautan yang hanya berisi angka adalah tanda peringatan.

**Alasan (reason)**: satu kalimat di dalam hasil yang menjelaskan sesuatu yang ditemukan url.vet. Bisa baik, buruk, atau netral.

**Analyzer (penganalisis)**: bagian url.vet yang menjalankan semua pemeriksaan pada sebuah tautan dan mengumpulkan hasilnya.

**API**: cara bagi satu program untuk memakai program lain. Situs web url.vet memakai API url.vet untuk memeriksa tautan, dan program Anda sendiri juga bisa. Lihat [Referensi API](api.md).

## B

**Backend**: bagian url.vet yang berjalan di server dan melakukan pekerjaannya. Anda tidak melihatnya secara langsung.

**Batas permintaan (rate limit)**: berapa banyak permintaan yang boleh dibuat satu pengunjung dalam waktu tertentu. Di url.vet, 20 per menit.

## C

**Cache**: ingatan jangka pendek. url.vet menyimpan hasil yang sudah selesai selama 24 jam, jadi memeriksa tautan yang sama lagi langsung selesai. *Cache hit* berarti hasilnya sudah ada. *Cache miss* berarti url.vet harus memeriksa tautannya.

**Caddy**: program yang menerima pengunjung sebuah situs web dan memberi mereka koneksi aman `https://`.

**Certificate Transparency (log CT)**: catatan publik tentang semua sertifikat. Sertifikat yang tidak ada di dalamnya agak tidak lazim.

**Combo-squatting**: menambahkan kata pada nama merek agar domain palsu tampak asli, misalnya `paypal-login.com`. url.vet mencari lebih dari 500 nama merek yang dipakai dengan cara ini.

**Container**: kotak tertutup berisi sebuah program dan semua yang dibutuhkannya. url.vet berjalan dalam empat container. Lihat *Docker*.

**CORS**: aturan browser tentang situs web mana yang boleh memakai sebuah API. Jika situs web Anda sendiri tidak diizinkan, pemeriksaannya gagal. Lihat [pengaturannya](configuration.md#umum).

## D

**Daftar ancaman (threat list / threat feed)**: daftar tautan yang sudah dilaporkan berbahaya.

**DNS**: buku telepon internet. DNS mengubah nama seperti `example.com` menjadi angka yang dipakai komputer.

**DNSSEC**: tanda tangan digital pada catatan DNS yang membuktikan tidak ada yang mengubahnya. Memilikinya adalah tanda baik. Tidak memilikinya tidak berarti apa-apa, karena kebanyakan situs jujur memang tidak punya.

**Docker**: program gratis yang menjalankan program lain dalam container, jadi Anda tidak perlu memasang setiap bagian sendiri.

**Domain**: nama sebuah situs web, misalnya `example.com`.

**Domain terdaftar (registrable domain)**: bagian dari alamat yang didaftarkan dan dimiliki seseorang. Pada `mail.google.co.uk`, itu adalah `google.co.uk`. Developer juga menyebutnya *eTLD+1*.

## E

**Endpoint**: satu alamat web dari sebuah API yang mengerjakan satu tugas. `/api/v1/analyze` memeriksa tautan.

**Entropi**: seberapa acak sebuah teks tampak. `xq2k9f.net` tampak lebih acak daripada `sunflower.net`. Penjahat sering membiarkan komputer mengarang nama domain mereka.

**eTLD+1**: lihat *Domain terdaftar*.

## F

**Firewall**: penjaga yang menentukan koneksi mana yang boleh mencapai sebuah komputer.

## G

**Goroutine**: tugas kecil di dalam program yang ditulis dengan Go. Banyak goroutine bisa berjalan sekaligus. url.vet memakai satu untuk setiap dari 21 pemeriksaannya.

## H

**Halaman admin**: halaman pribadi di `/admin` tempat pengelola url.vet bisa melihat pemeriksaan terbaru, kesalahan, dan laporan. Halaman ini memerlukan kata sandi.

**Hash**: versi teracak dari sebuah teks. Teks yang sama selalu menghasilkan hash yang sama, tetapi hash tidak bisa diubah kembali menjadi teksnya. url.vet menyimpan hash dari kata sandi admin, bukan kata sandinya.

**Headless Chrome**: browser Chrome tanpa jendela. url.vet memakainya untuk mengambil gambar halaman, jadi Anda tidak perlu membukanya sendiri.

**Homograph attack (serangan homograf)**: memakai huruf yang tampak sama untuk memalsukan nama. Pada `аpple.com`, huruf pertamanya adalah `а` Rusia, jadi itu situs web yang berbeda.

**Hosting platform (platform hosting)**: layanan tempat siapa saja bisa memasang situs web, seperti GitHub Pages, Vercel, atau Weebly. Setiap situs di sana punya nama sendiri, seperti `someone.github.io`. url.vet menilainya sendiri, bukan dari nama baik platformnya.

**HSTS**: cara bagi situs web untuk menyuruh browser selalu memakai koneksi aman. Memilikinya adalah tanda baik yang kecil.

## I

**iframe**: halaman yang ditampilkan di dalam halaman lain. iframe yang *tersembunyi* bisa dipakai untuk mencuri klik atau memuat sesuatu yang berbahaya tanpa Anda sadari.

## K

**Ketidakcocokan merek (brand mismatch)**: saat judul halaman menyebut sebuah perusahaan, tetapi domainnya bukan milik perusahaan itu. Misalnya, halaman berjudul "PayPal Login" di `my-shop-site.com`.

**Kesimpulan (verdict)**: jawaban url.vet tentang sebuah tautan:

| Skor | Kesimpulan |
|---|---|
| 65 sampai 100 | **Aman** (Safe) |
| 30 sampai 64 | **Mencurigakan** (Suspicious) |
| 0 sampai 29 | **Berisiko** (Risky) |

## L

**Localhost**: "komputer ini". `http://localhost:3000` membuka situs web yang berjalan di komputer yang sedang Anda pakai, dan orang lain tidak bisa membukanya.

**Log**: pesan yang ditulis sebuah program selama berjalan. Log membantu Anda mencari tahu apa yang salah.

**LRU (least recently used)**: aturan untuk cache yang penuh. Yang paling lama tidak dipakai dibuang lebih dulu.

## M

**Middleware**: kode yang berjalan sebelum atau sesudah setiap permintaan, misalnya untuk menghitung permintaan atau memeriksa kata sandi.

**MX record (catatan MX)**: menyebutkan di mana sebuah domain menerima email. Domain tanpa catatan ini tidak bisa menerima email, yang agak tidak lazim untuk perusahaan sungguhan.

## N

**Normalisasi (normalize)**: merapikan tautan agar alamat yang sama selalu ditulis dengan cara yang sama. `Example.com` menjadi `https://example.com`.

**NS record (catatan NS)**: menyebutkan server mana yang menyimpan catatan DNS sebuah domain. Jika tidak ada, domainnya rusak, kedaluwarsa, atau tidak dipakai.

## O

**OpenPhish**: daftar tautan phishing. Versi gratisnya hanya untuk penelitian pribadi atau akademis, jadi daftar ini mati kecuali Anda mengaktifkannya.

## P

**Pengalihan (redirect)**: saat satu alamat meneruskan Anda ke alamat lain. *Rantai pengalihan (redirect chain)* adalah daftar semua persinggahan di sepanjang jalan.

**Peringatan palsu (false positive)**: situs jujur yang ditandai url.vet sebagai Mencurigakan (Suspicious) atau Berisiko (Risky), sering kali karena situs itu baru.

**Peringkat (rank)**: seberapa populer sebuah situs web, dari daftar Tranco berisi satu juta situs yang paling banyak dikunjungi.

**Phishing**: menipu orang agar menyerahkan kata sandi, nomor kartu, atau informasi pribadi lain, biasanya lewat situs web palsu.

**PhishTank**: daftar publik tautan phishing yang dilaporkan dan diperiksa oleh relawan. url.vet mengunduhnya setiap 6 jam.

**Port**: pintu bernomor pada komputer. Setiap program memakai pintunya sendiri. Situs web url.vet memakai 3000 dan backend-nya 8080.

**Proxy**: program yang berdiri di antara pengunjung dan server dan meneruskan pesan. *Reverse proxy* seperti Caddy adalah pintu depan sebuah situs web.

**Punycode**: cara menulis nama berisi huruf seperti `ü` hanya dengan huruf biasa. `münchen.de` menjadi `xn--mnchen-3ya.de`. Ini berguna, tetapi juga bisa menyembunyikan nama palsu.

## R

**RDAP**: cara modern untuk mencari tahu kapan sebuah domain didaftarkan dan di perusahaan mana. Jika domain tidak punya catatan RDAP, url.vet memakai *WHOIS*.

**Repository (repo)**: folder yang menyimpan kode sebuah proyek beserta riwayatnya.

## S

**Safe Browsing**: daftar situs web berbahaya milik Google. url.vet bisa memakainya jika Anda menambahkan kunci gratis, hanya untuk penggunaan nonkomersial. Google hanya mendapat potongan pendek teracak dari tautan, bukan tautannya. Di mana pun jawabannya ditampilkan, Google mewajibkan teks "Advisory provided by Google".

**Self-hosting**: menjalankan salinan sebuah layanan di komputer atau server Anda sendiri.

**Sertifikat (sertifikat TLS atau SSL)**: kartu identitas digital sebuah situs web. Sertifikat inilah yang memunculkan ikon gembok di browser Anda. Memilikinya tidak membuktikan situs itu jujur, karena penipu juga bisa mendapatkannya.

**Signal (tanda)**: satu hal yang dilihat url.vet, misalnya "domain ini berumur 3 hari". Jumlahnya 39.

**Skor (score)**: angka dari 0 sampai 100. Makin tinggi makin aman. Lihat [cara menghitungnya](architecture.md#cara-kerja-skor).

**Skor kepercayaan (trust score)**: total semua tanda baik, dari 0 sampai 100.

**Skor risiko (risk score)**: total semua tanda peringatan, dari 0 sampai 100.

**SSRF (server-side request forgery)**: menipu server agar membuka alamat pribadi di dalam jaringannya sendiri. [Cara url.vet mencegahnya](security.md#perlindungan-ssrf).

**Subdomain**: nama di depan sebuah domain. Pada `mail.example.com`, itu adalah `mail`.

## T

**Task**: salah satu dari 21 pemeriksaan, sebagaimana disebut di dalam kode.

**Tautan pendek (short link)**: alamat pendek yang meneruskan Anda ke alamat yang lebih panjang, misalnya `bit.ly/abc`. Anda tidak bisa melihat tujuannya, jadi url.vet mengikutinya dan memeriksa halaman aslinya.

**TLD (top-level domain)**: akhiran sebuah domain, seperti `.com` atau `.org`. Sebagian, seperti `.gov`, hanya diberikan kepada organisasi tertentu, jadi dipercaya. Yang lain murah dan disukai penipu.

**TLS**: teknologi yang membuat koneksi menjadi pribadi. Inilah huruf "s" pada `https`.

**Token**: tanda masuk sementara. Setelah masuk sebagai admin, Anda mendapat token yang berlaku 24 jam.

**Typosquatting**: mendaftarkan versi salah eja dari nama terkenal, misalnya `paypa1.com`, dengan harapan tidak ada yang sadar.

## U

**Umur domain**: berapa lama sejak sebuah domain didaftarkan. Situs phishing biasanya baru berumur beberapa hari atau minggu. Di bawah 90 hari adalah tanda peringatan, dan lebih dari setahun adalah tanda baik.

**URL**: alamat web, misalnya `https://example.com/page`. Dalam bahasa sehari-hari, sebuah tautan.

**URL shortener (pemendek URL)**: layanan yang membuat tautan pendek. url.vet mengenal lebih dari 2.000.

**URLhaus**: daftar tautan yang menyebarkan program berbahaya. Kuncinya gratis untuk penggunaan nirlaba.

## V

**Valkey**: program yang dipakai url.vet sebagai cache. Cara kerjanya sama seperti Redis.

**Variabel lingkungan (environment variable)**: nama lain untuk pengaturan. url.vet membacanya dari file bernama `.env`. Lihat [Konfigurasi](configuration.md).

**Volume**: tempat penyimpanan yang diurus Docker. Isinya tetap ada saat sebuah container diganti.

## W

**Web Risk**: daftar situs web berbahaya milik Google untuk bisnis. Layanan ini memerlukan akun penagihan. Berbeda dengan Safe Browsing, Google mendapat tautan lengkapnya.

**WHOIS**: cara lama untuk mencari tahu kapan sebuah domain didaftarkan. Lihat *RDAP*.

<!-- translated from docs/glossary.md b9f4b4cd9c8a -->
