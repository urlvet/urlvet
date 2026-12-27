# Keputusan desain

<!-- languages -->

[English](../design-decisions.md) · [中文](../zh/design-decisions.md) · [Español](../es/design-decisions.md) · [Português (Brasil)](../pt-BR/design-decisions.md) · [日本語](../ja/design-decisions.md) · [Français](../fr/design-decisions.md) · [Русский](../ru/design-decisions.md) · [Deutsch](../de/design-decisions.md) · [한국어](../ko/design-decisions.md) · **Bahasa Indonesia** · [Türkçe](../tr/design-decisions.md) · [Tiếng Việt](../vi/design-decisions.md)

<!-- /languages -->

Halaman ini menjelaskan mengapa url.vet bekerja seperti ini. Setiap bagian menyebutkan apa yang kami pilih, alasannya, dan apa harganya bagi kami.

## Cara url.vet menilai tautan

### Tanpa kecerdasan buatan

**Apa:** url.vet memakai aturan yang ditulis orang. Tidak ada AI atau model machine learning yang menentukan kesimpulan.

**Mengapa:** kami ingin setiap kesimpulan disertai alasan yang bisa Anda pahami dan periksa. Model AI mungkin menangkap lebih banyak, tetapi sering kali tidak bisa mengatakan *mengapa* ia menandai sebuah tautan, sehingga Anda terpaksa percaya begitu saja.

**Harganya:** halaman phishing yang sangat cerdik dan tampak benar dalam segala hal bisa lolos. Jika suatu saat kami menambahkan machine learning, itu akan menjadi satu tanda tambahan di antara yang lain, bukan pengganti mereka.

### Tautan pendek: periksa tujuannya

**Apa:** untuk tautan pendek seperti `bit.ly/abc`, url.vet mencari halaman aslinya dan memeriksa halaman itu. Jika tidak bisa ditemukan, kesimpulannya tidak bisa lebih baik daripada Mencurigakan (Suspicious).

**Mengapa:** tautan pendek tidak memberi tahu apa pun tentang tujuannya. Dan karena bit.ly sendiri situs yang populer dan tepercaya, setiap tautan pendek akan tampak aman jika kami hanya menilai bit.ly.

### Pengalihan: nilai halaman tempat Anda berakhir

**Apa:** beberapa tautan membuka satu situs web lalu meneruskan Anda ke situs lain. url.vet mengambil tanda baik hanya dari halaman *terakhir*, tetapi tanda peringatan dari setiap langkah.

**Mengapa:** Anda mengetikkan kata sandi di halaman terakhir, jadi halaman itulah yang harus mendapatkan kepercayaan Anda. Tautan yang dimulai di google.com bisa berakhir di mana saja. Tetapi jika tautannya sendiri menyesatkan, halaman bersih di ujungnya tidak memaafkannya.

**Detail:**

- Berpindah di dalam satu situs atau perusahaan, misalnya dari zoom.us ke zoom.com, tidak dihitung sebagai keluar.
- Jika tautannya ada di daftar tautan berbahaya yang sudah dikenal, tautan itu Berisiko (Risky) di mana pun berakhirnya.
- Jika situs yang *tidak dikenal* meneruskan url.vet ke situs yang *terkenal*, url.vet tidak memercayainya. Penipu sengaja melakukan ini: mereka mengirim pemindai ke google.com dan orang sungguhan ke halaman palsu. Lompatan itu memberatkan tautannya.
- Jika satu situs tidak dikenal mengarah ke situs tidak dikenal lain, url.vet mengikutinya, dan persinggahan tambahan itu dihitung sebagai tanda peringatan.

### Beberapa hal tidak bisa disebut Aman

**Apa:** dua temuan menghentikan skor di 64 (Mencurigakan) alih-alih mengurangi poin: unduhan program dari situs tempat siapa saja bisa mengunggah, dan tautan pendek yang tidak bisa diikuti.

**Mengapa:** GitHub adalah situs tepercaya, tetapi program di GitHub hanya setepercaya orang asing yang mengunggahnya. Nama baik GitHub membawa begitu banyak poin sehingga mengurangi beberapa tidak akan mengubah apa pun. Sebuah batas mengatakan apa yang sebenarnya kami maksud: kami tidak bisa menjanjikan ini aman.

### Hosting gratis: nilai setiap situs sendiri

**Apa:** situs seperti `something.weebly.com` tidak mendapat nilai dari umur atau popularitas Weebly.

**Mengapa:** siapa pun bisa membuatnya dalam hitungan menit. Sebelum aturan ini ada, `xfinitylogin.weebly.com`, sebuah halaman login palsu, dinilai Aman karena Weebly sudah tua dan populer.

### Nama merek: ketat dan longgar

**Apa:** beberapa frasa, seperti "PayPal", dihitung di mana pun muncul di judul halaman. Yang lain, seperti "Santander" atau "Amazon", hanya dihitung jika halamannya meminta Anda login atau membayar, atau berada di hosting gratis.

**Mengapa:** "Facebook" di atas formulir login di situs tidak dikenal adalah tanda kuat phishing. Tetapi Santander juga nama kota, dan Amazon juga nama hutan hujan. Memisahkan nama-nama ini menangkap yang palsu tanpa menuduh blog perjalanan. Situs terkenal boleh menyebut merek apa pun, kecuali jika situs itu tempat siapa saja bisa menerbitkan.

## Privasi

### Daftar ancaman diunduh

**Apa:** url.vet mengunduh daftar tautan berbahaya yang sudah dikenal dan mencari di salinannya sendiri, alih-alih bertanya kepada pemilik daftar tentang setiap tautan.

**Mengapa:** hasilnya seketika, selalu berfungsi, dan tidak ada yang tahu tautan mana yang Anda periksa. Saat kami dulu bertanya kepada PhishTank tentang setiap tautan, ia menolak sekitar tiga dari empat permintaan karena terlalu sering.

**Harganya:** salinan kami bisa tertinggal sampai 6 jam, dan tidak memuat laporan yang belum dikonfirmasi PhishTank.

Hanya daftar yang aturannya mengizinkan yang aktif sejak awal. Lihat [siapa yang boleh memakai tiap daftar](configuration.md#daftar-ancaman-juga-serverenv).

### Google Safe Browsing tidak mendapat tautan Anda

**Apa:** url.vet hanya mengirim kepada Google beberapa karakter pertama dari versi teracak tautan. Google mengembalikan semua yang awalannya sama, dan url.vet mencari sendiri kecocokannya.

**Mengapa:** halaman privasi kami berjanji menyebutkan ke mana tautan Anda pergi. Dengan cara ini, Google tidak bisa tahu tautan mana yang Anda periksa. Membangunnya memerlukan lebih banyak kerja daripada mengirim tautannya, tetapi sepadan.

### Log tidak memuat semuanya

**Apa:** log url.vet hanya memuat nama situs, bukan tautan lengkap, dan tidak memuat alamat IP.

**Mengapa:** tautan lengkap bisa memuat informasi pribadi, misalnya kode pengaturan ulang kata sandi.

---

## Untuk developer

### Go untuk backend

Sebagian besar pemindaian adalah menunggu server lain. Go memudahkan menunggu banyak sekaligus dan tetap berjalan jika satu pemeriksaan crash. Hasilnya satu program kecil tanpa hal lain yang perlu dipasang.

### Ke-21 pemeriksaan dimulai bersama

Pemeriksaan paling lambat menentukan total waktu, apa pun urutannya. Menjalankan pemeriksaan cepat lebih dulu dan melewati yang lain akan membuat kode lebih sulit diikuti dan hanya sedikit menghemat.

Harganya, setiap pemindaian mengerjakan semuanya, meskipun pemeriksaan awal sudah memastikan hasilnya. Pratinjau halaman adalah pengecualian: itu permintaan terpisah, dibuat hanya jika ada yang menginginkannya.

### Satu permintaan untuk tiga pemeriksaan

Pengalihan, HSTS, dan status halaman semuanya berasal dari respons yang sama, jadi `httpCombinedTask` mengambilnya sekali. HSTS dibaca dari jawaban situs yang dipindai sendiri, bukan dari persinggahan terakhir, karena unduhan dari github.com berakhir di server penyimpanan yang tidak mengirimkannya.

### Valkey, bukan database

url.vet hanya perlu mencari "tautan ini → hasil ini" dengan cepat dan melupakannya setelah sehari. Cache melakukan persis itu. Harganya, tidak ada riwayat pemeriksaan jangka panjang. Itu memerlukan database, yang ada di daftar ide kami.

### SvelteKit untuk situs web

Kode yang sama bisa dibangun dengan dua cara. Jika Anda menghostingnya sendiri, hasilnya sebuah folder berisi file siap pakai yang disajikan Caddy, tanpa tambahan apa pun yang perlu dijalankan atau diperbarui. Di url.vet, situs berjalan di server, sehingga tautan yang dibagikan bisa menampilkan gambar pratinjau.

Bagaimanapun caranya, browser pengunjung berbicara langsung dengan backend. Karena itu backend harus mengizinkan alamat situs web (`CORS_ALLOWED_ORIGINS`).

### Chrome milik sendiri untuk pratinjau halaman

Kami menjalankan Chrome sendiri dan mengendalikannya dengan pustaka bernama chromedp, alih-alih membayar layanan screenshot. Tidak ada biaya per gambar, dan tidak ada perusahaan lain yang tahu halaman mana yang diperiksa. Harganya sekitar 300 MB memori atau lebih.

### Gin untuk API

Gin adalah pustaka Go yang banyak dipakai untuk menangani alamat web dan langkah bersama, seperti batas permintaan. Tanpanya, kami harus menulis semua itu sendiri.

### slog untuk log

`slog` adalah bagian dari Go, jadi tidak ada tambahan yang perlu dipasang. Semua pencatatan log melewati `internal/logger`, yang membuang detail pribadi di satu tempat. Log berupa teks berwarna saat pengembangan dan JSON di luar itu.

### Lisensi AGPL-3.0

Siapa pun boleh memakai dan mengubah url.vet secara gratis. Jika sebuah perusahaan menawarkan versi yang sudah diubah sebagai layanan, ia wajib membagikan perubahannya, sehingga perbaikan tetap tersedia bagi semua orang. Perusahaan yang tidak bisa melakukannya dapat membeli [lisensi komersial](../../COMMERCIAL.md).

<!-- translated from docs/design-decisions.md ebf5f0608ac1 -->
