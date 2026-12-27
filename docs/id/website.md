# Situs web url.vet

<!-- languages -->

[English](../../web/website/README.md) · [中文](../zh/website.md) · [Español](../es/website.md) · [Português (Brasil)](../pt-BR/website.md) · [日本語](../ja/website.md) · [Français](../fr/website.md) · [Русский](../ru/website.md) · [Deutsch](../de/website.md) · [한국어](../ko/website.md) · **Bahasa Indonesia** · [Türkçe](../tr/website.md) · [Tiếng Việt](../vi/website.md)

<!-- /languages -->

Folder ini berisi kode situs web yang Anda lihat di [url.vet](https://url.vet). Anda menempelkan tautan, dan situs web menampilkan kesimpulan, alasannya, dan gambar halamannya.

**Anda hanya memerlukan halaman ini jika ingin mengubah situs webnya.** Untuk menjalankan url.vet, lihat [Instalasi](setup.md).

Situs web tidak memeriksa tautan sendiri. Ia mengirimnya ke backend dan menampilkan jawabannya. Situs ini dibuat dengan SvelteKit 3, Svelte 5, Tailwind CSS 4, dan TypeScript.

## Menjalankannya

Cara mudahnya adalah menjalankan semuanya sekaligus. Dari folder utama `urlvet`:

```bash
make dev-start
```

[Instalasi: Versi pengembangan](setup.md#versi-pengembangan) menjelaskan pengaturan yang Anda perlukan lebih dulu. Lalu buka [localhost:5173](http://localhost:5173). Halaman memperbarui dirinya sendiri saat Anda mengedit kode.

Jika backend sudah berjalan, Anda bisa menjalankan situs webnya saja. Anda memerlukan [Node.js](https://nodejs.org) 24:

```bash
cd web/website
npm install
npm run dev
```

## Pengaturan

Hanya ada satu pengaturan, di file bernama `.env` di folder ini. Salin `.env.sample` untuk membuatnya.

| Pengaturan        | Jika dibiarkan kosong          | Fungsinya                                     |
| ----------------- | ------------------------------ | --------------------------------------------- |
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | Alamat backend, diakhiri `/api/v1`            |

Browser pengunjung sendiri yang memakai alamat ini, jadi di situs publik alamat itu harus bisa dijangkau dari internet. Dengan Docker, jalankan `make start` setelah mengubahnya.

Setiap pengunjung bisa melihat pengaturan yang diawali `PUBLIC_`, jadi jangan pernah menaruh kunci rahasia di dalamnya.

## Perintah

| Perintah          | Fungsinya                                       |
| ----------------- | ----------------------------------------------- |
| `npm run dev`     | Menjalankan situs web untuk pengembangan        |
| `npm run check`   | Mencari kesalahan di kode                       |
| `npm test`        | Menjalankan tes                                 |
| `npm run test:ui` | Menjalankan tes dan menampilkannya di browser   |
| `npm run format`  | Merapikan format                                |
| `npm run build`   | Membangun situs web jadi                        |
| `npm run preview` | Menampilkan situs web jadi di komputer Anda     |

## Letak berbagai hal

```
src/
├── env.ts                 pengaturan di atas
├── hooks.server.ts        header keamanan yang dikirim bersama setiap halaman
├── routes/                satu folder untuk setiap halaman
│   ├── +page.svelte       halaman utama dan hasil
│   ├── about/, how-it-works/, privacy/
│   ├── admin/             halaman admin
│   └── og/                gambar yang muncul saat seseorang membagikan tautan
└── lib/
    ├── api.ts             berbicara dengan backend
    ├── types.ts           menjelaskan apa yang dikirim balik backend
    ├── components/        blok penyusun halaman
    │   ├── home/          kotak pencarian dan sisa halaman utama
    │   ├── results/       kesimpulan dan formulir laporan
    │   ├── sections/      detail di bawah kesimpulan
    │   ├── guide/         Vetty, si klip kertas, dan turnya
    │   └── admin/         tab-tab halaman admin
    ├── results/           menyusun catatan yang ditampilkan bersama hasil
    ├── data/              FAQ, deskripsi pemeriksaan, contoh, slogan
    ├── admin/             berbicara dengan backend untuk halaman admin
    ├── server/og/         menggambar gambar untuk dibagikan
    └── ui/                warna, ikon, dan gaya teks bersama
```

Situs web memakai alamat [API](api.md) berikut:

- `/analyze` untuk hasil
- `/screenshot` untuk gambar halaman
- `/report` saat seseorang melaporkan hasil yang salah
- `/admin/…` untuk halaman admin

## Menampilkan hal baru di hasil

1. Tambahkan ke `src/lib/types.ts`, agar kode tahu bahwa backend mengirimnya.
2. Tampilkan di file yang sesuai di `src/lib/components/sections/`.
3. Jika ada yang harus dihitung dulu, lakukan di `src/lib/results/` dan tambahkan tes di sebelahnya, dalam file berakhiran `.test.ts`.

## Gaya

- **Tulis dengan sederhana.** Semua orang harus bisa memahami teksnya, bukan hanya orang teknis.
- **Pikirkan mode gelap.** Tulis warna terang dulu, lalu tambahkan versi `dark:` pada setiap elemen.
- **Muat skrip hanya dari situs web itu sendiri.** Browser memblokir yang lain. Lihat [Keamanan](security.md#untuk-developer).

## Dua cara membangunnya

- **Dengan Docker**, situs web menjadi folder berisi file siap pakai, yang disajikan oleh program kecil bernama Caddy. Gambar untuk dibagikan tidak berfungsi di versi ini, karena memerlukan server yang berjalan.
- **Di url.vet**, situs berjalan di layanan hosting bernama Vercel, tempat gambar untuk dibagikan berfungsi.

Ingin mengirimkan perubahan Anda kepada kami? Lihat [Berkontribusi](contributing.md).

<!-- translated from web/website/README.md 3d3fc0b6097a -->
