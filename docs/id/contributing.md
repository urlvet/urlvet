# Berkontribusi ke url.vet

<!-- languages -->

[English](../../.github/CONTRIBUTING.md) · [中文](../zh/contributing.md) · [Español](../es/contributing.md) · [Português (Brasil)](../pt-BR/contributing.md) · [日本語](../ja/contributing.md) · [Français](../fr/contributing.md) · [Русский](../ru/contributing.md) · [Deutsch](../de/contributing.md) · [한국어](../ko/contributing.md) · **Bahasa Indonesia** · [Türkçe](../tr/contributing.md) · [Tiếng Việt](../vi/contributing.md)

<!-- /languages -->

Terima kasih sudah ingin membantu! Anda tidak harus seorang programmer.

## Cara membantu

| Anda ingin… | Lakukan ini |
|---|---|
| Memberi tahu kami bahwa sebuah hasil salah | Gunakan tombol lapor di halaman hasil, atau [buat issue](https://github.com/urlvet/urlvet/issues) dan sertakan tautannya |
| Melaporkan bug | [Buat issue](#melaporkan-bug) |
| Mengusulkan ide atau bertanya | [Mulai diskusi](https://github.com/urlvet/urlvet/discussions) |
| Menerjemahkan dokumentasi | Ikuti [panduan terjemahan](../translations.md) (dalam bahasa Inggris) |
| Memperbaiki kesalahan di dokumentasi | Buka halamannya di GitHub, klik ikon pensil, lalu lakukan perubahan Anda. GitHub akan memandu sisanya |
| Mengubah kode | [Ikuti langkah-langkah di bawah](#mengubah-kode) |
| Melaporkan masalah keamanan | [Beri tahu kami secara pribadi](security-policy.md). Mohon jangan membuat issue publik |

Anda boleh menulis issue dan diskusi dalam bahasa Indonesia.

## Kode etik

Semua orang yang ikut serta mengikuti [Kode Etik](../../.github/CODE_OF_CONDUCT.md) kami. Kami ingin setiap orang merasa aman dan diterima di sini, tanpa memandang usia, jenis kelamin, kebangsaan, agama, pengalaman, atau perbedaan lainnya.

- **Lakukan ini:** gunakan bahasa yang ramah dan inklusif, hormati sudut pandang dan pengalaman yang berbeda, terima kritik yang membangun dengan lapang dada, dan utamakan yang terbaik bagi proyek.
- **Tidak bisa diterima:** pelecehan, hinaan, atau lelucon diskriminatif; menerbitkan informasi pribadi orang lain tanpa izin; trolling atau sengaja mengacau; perhatian atau rayuan seksual yang tidak diinginkan.

Jika Anda melihat atau mengalami perilaku seperti itu, laporkan lewat email ke [hi@url.vet](mailto:hi@url.vet). Laporan bersifat rahasia. Pengelola proyek berhak menghapus komentar, kode, atau kontribusi yang melanggar, serta memblokir kontributor yang melanggar secara serius atau berulang.

Ringkasan di atas berasal dari [Kode Etik](../../.github/CODE_OF_CONDUCT.md) berbahasa Inggris, yang diadaptasi dari [Contributor Covenant](https://www.contributor-covenant.org/) versi 2.1.

## Melaporkan bug

1. [Cari di daftar issue](https://github.com/urlvet/urlvet/issues) untuk melihat apakah sudah ada yang melaporkannya.
2. Jika belum, buat yang baru dan beri tahu kami:
   - apa yang Anda lakukan, langkah demi langkah
   - apa yang Anda harapkan, dan apa yang malah terjadi
   - browser dan sistem operasi yang Anda pakai
   - screenshot atau pesan kesalahan, jika ada. Hapus dulu kata sandi dan detail pribadi lainnya

## Mengubah kode

### 1. Dapatkan salinan Anda sendiri

Klik **Fork** di bagian atas [halaman url.vet di GitHub](https://github.com/urlvet/urlvet). Lalu unduh fork Anda dan buat branch, yaitu jalur kerja terpisah untuk perubahan Anda:

```bash
git clone https://github.com/<nama-pengguna-anda>/urlvet.git
cd urlvet
git checkout -b my-change
```

### 2. Jalankan versi pengembangan

Ikuti [Instalasi: Versi pengembangan](setup.md#versi-pengembangan). Versi ini memperbarui dirinya sendiri saat Anda mengedit.

Letak berbagai hal:

| Folder | Isinya |
|---|---|
| `server/` | Backend, ditulis dalam Go. Bagian ini yang melakukan pemeriksaan |
| `web/website/` | Situs web, ditulis dalam Svelte |
| `web/chrome-extension/` | Ekstensi Chrome |
| `docker/` | Cara semuanya dikemas dan dijalankan |
| `docs/` | Dokumentasi, dengan satu folder untuk tiap bahasa lain |

[Cara kerja url.vet](architecture.md) menjelaskan bagaimana bagian-bagiannya saling terhubung.

### 3. Lakukan perubahan Anda

- Batasi pada satu topik. Dua perubahan kecil lebih mudah ditinjau daripada satu perubahan besar.
- Jika Anda mengubah perilaku sesuatu, tambahkan tes. Lihat [Pengujian](testing.md).
- Jika Anda mengubah sesuatu yang akan dirasakan pengguna, perbarui dokumentasi dan tambahkan satu baris pendek ke [catatan perubahan](../../CHANGELOG.md) (dalam bahasa Inggris).
- Anda tidak harus memperbarui terjemahannya. `make check-docs` mendaftar mana yang perlu diperbarui.
- Tulis dokumentasi dan pesan dalam bahasa Inggris sederhana yang bisa diikuti siapa saja.

### 4. Periksa pekerjaan Anda

```bash
make ci
```

Perintah ini merapikan format dan menjalankan semua tes. Sebelumnya perlu [pemasangan sekali saja](testing.md#menjalankan-semua-tes).

### 5. Simpan

```bash
git add <file yang Anda ubah>
git commit -m "fix(api): correct the error for an empty link"
git push origin my-change
```

Tulis pesannya dalam bahasa Inggris, diawali jenis perubahan dan, dalam tanda kurung, bagian yang disentuh:

| Awali dengan | Untuk |
|---|---|
| `feat` | Sesuatu yang baru |
| `fix` | Perbaikan bug |
| `docs` | Dokumentasi |
| `chore` | Pemeliharaan, misalnya memperbarui sebuah pustaka |

`make ci` berjalan lagi saat Anda melakukan commit, jadi butuh sekitar satu menit.

### 6. Buka pull request

*Pull request* meminta kami menambahkan perubahan Anda ke url.vet. GitHub menampilkan tombol untuk itu setelah Anda melakukan push. Sebelum membukanya, pastikan:

- [ ] `make ci` lolos
- [ ] Anda sudah menjelaskan **apa** yang Anda ubah dan **mengapa**
- [ ] isinya hanya perubahan yang memang satu kesatuan
- [ ] Anda sudah membaca dan menyetujui [Perjanjian Lisensi Kontributor](licensing.md#perjanjian-lisensi-kontributor) (teks yang mengikat: [CLA](../../.github/CLA.md))

Perjanjian itu memberi kami izin untuk memakai karya Anda di url.vet. Dengan membuka pull request, Anda menyatakan menerimanya.

## Penomoran versi

url.vet masih dalam tahap *beta*: sudah berfungsi, tetapi masih bisa berubah. Nomor versi punya tiga bagian, misalnya `0.4.1`:

| Angka yang berubah | Artinya | Apakah yang menghostingnya perlu melakukan sesuatu? |
|---|---|---|
| Terakhir (`0.4.1` → `0.4.2`) | Perbaikan dan peningkatan kecil | Tidak |
| Tengah (`0.4` → `0.5`) | Rilis yang lebih besar, kira-kira setiap 3 sampai 6 bulan. Bisa lebih cepat jika ada pengaturan yang harus berubah | Mungkin. Catatan rilis akan menyebutkannya |
| Pertama (`1.0`) | API dan pengaturan sudah stabil, dan kami berjanji tidak akan merusaknya | |

Setelah `0.9` adalah `0.10`, bukan `1.0`. Versi yang diakhiri `-beta.1` atau `-rc.1` dipakai untuk mencoba sebuah rilis sebelum siap.

### Membuat rilis

Untuk para pengelola. Situs di url.vet selalu menjalankan `main` terbaru dan tidak menunggu rilis.

1. Perbarui [catatan perubahan](../../CHANGELOG.md).
2. Gabungkan `dev` ke `main`.
3. Beri tag pada hasil gabungan: `git tag -a v0.4.0 -m "v0.4.0 (beta)"`, lalu `git push origin v0.4.0`.
4. Buat GitHub Release untuk tag tersebut dan tandai sebagai pre-release.

## Terima kasih

Setiap laporan, perbaikan, dan ide membuat url.vet lebih baik dalam menjaga keamanan orang.

<!-- translated from .github/CONTRIBUTING.md 4437f1416030 -->
