# url.vet untuk Chrome

<!-- languages -->

[English](../../web/chrome-extension/README.md) · [中文](../zh/chrome-extension.md) · [Español](../es/chrome-extension.md) · [Português (Brasil)](../pt-BR/chrome-extension.md) · [日本語](../ja/chrome-extension.md) · [Français](../fr/chrome-extension.md) · [Русский](../ru/chrome-extension.md) · [Deutsch](../de/chrome-extension.md) · [한국어](../ko/chrome-extension.md) · **Bahasa Indonesia** · [Türkçe](../tr/chrome-extension.md) · [Tiếng Việt](../vi/chrome-extension.md)

<!-- /languages -->

Ekstensi ini menambahkan url.vet ke browser Anda. Ia memperingatkan Anda tentang halaman berbahaya saat Anda menjelajah, dan memungkinkan Anda memeriksa tautan apa pun tanpa meninggalkan halaman.

## Apa yang dilakukannya

- **Memperingatkan Anda tentang halaman berisiko.** Saat Anda membuka halaman, ekstensi memeriksanya dan menampilkan peringatan jika halaman itu Berisiko (Risky). Anda juga bisa memilih diperingatkan tentang halaman Mencurigakan (Suspicious).
- **Mencegah Anda kembali.** Jika sebuah halaman ternyata Berisiko dan Anda membukanya lagi dalam satu jam, yang Anda lihat adalah peringatan, bukan halamannya.
- **Menjaga kata sandi Anda.** Jika Anda mulai mengetik kata sandi di halaman yang tidak Aman (Safe), ia memperingatkan Anda dulu.
- **Memeriksa tautan untuk Anda.** Klik ikon ekstensi untuk memeriksa halaman yang sedang Anda buka, atau tempelkan sebuah tautan atau seluruh pesan. Anda juga bisa mengeklik kanan tautan atau teks yang disorot lalu memilih *Check this link with url.vet* (periksa tautan ini dengan url.vet).
- **Menampilkan titik berwarna** pada ikonnya: hijau, kuning, atau merah. Kuning dan merah juga punya **!** atau **?**, jadi Anda tidak perlu melihat warnanya. Abu-abu berarti halaman itu tidak bisa diperiksa.
- **Mengingat situs yang Anda percayai.** Klik *Trust this site* (percayai situs ini) pada sebuah peringatan, atau tambahkan situs di Settings (Pengaturan), maka situs itu tidak akan diperiksa lagi.

Jika sebuah hasil salah, Anda bisa melaporkannya dari jendela yang sama.

### Privasi Anda

Untuk memeriksa sebuah halaman, ekstensi mengirim alamatnya ke url.vet, tetapi tidak mengirim apa pun yang lain dari halaman itu. 10.000 situs web paling terkenal tidak dikirim saat Anda menjelajah, kecuali bagian di dalamnya tempat siapa saja bisa menerbitkan, seperti Google Sites.

Saat Anda memasangnya, Chrome mengatakan bahwa ekstensi ini bisa "membaca dan mengubah data di semua situs web". Izin ini diperlukan untuk memeriksa halaman yang Anda buka dan menampilkan peringatan di atasnya. Anda bisa mematikan peringatan halaman dan penjaga kata sandi di Settings.

## Memasangnya

Anda membangun ekstensi di komputer Anda, lalu menambahkannya ke Chrome. Anda memerlukan [Node.js](https://nodejs.org) 24.

**1. Bangun.** Dari folder utama `urlvet`:

```bash
cd web/chrome-extension
npm install
npm run build
```

Ini membuat folder bernama `dist`.

**2. Tambahkan ke Chrome:**

1. Ketik `chrome://extensions` di bilah alamat dan tekan Enter.
2. Aktifkan **Developer mode** (mode developer), di pojok kanan atas.
3. Klik **Load unpacked** (muat yang belum dikemas) dan pilih folder `web/chrome-extension/dist`.

Ekstensi sekarang muncul di Chrome. Jika ikonnya tidak terlihat, klik ikon potongan puzzle di sebelah bilah alamat lalu sematkan.

### Memakai server Anda sendiri

Ekstensi memakai server publik url.vet. Untuk memakai server Anda sendiri, klik ikonnya, buka Settings, dan masukkan alamatnya. Jika url.vet berjalan di komputer Anda, cukup klik **Use localhost** (gunakan localhost).

---

## Untuk developer

Jalankan `npm run watch` untuk membangun ulang saat Anda mengedit kode. Setelah setiap pembangunan, klik panah muat ulang pada kartu ekstensi di `chrome://extensions`, dan segarkan tab yang terbuka.

Untuk melihat pesan kesalahan:

- **Dari jendela kecil:** klik kanan ikonnya dan pilih **Inspect popup**.
- **Dari latar belakang:** klik **service worker** pada kartu ekstensi.

### Tes

```bash
npm test             # tes cepat
npm run test:e2e     # mencoba setiap fitur di browser sungguhan
```

Yang kedua memerlukan url.vet yang berjalan di komputer Anda (`make dev-up`) serta Chrome atau Chromium lengkap. Ia memakai milik Playwright jika sudah terpasang; jika tidak, isi `CHROME_PATH` dengan lokasi milik Anda. Gambarnya disimpan di `e2e/shots/`.

Dari folder utama, Anda juga bisa memakai `make test-extension` dan `make test-extension-e2e`.

### Letak berbagai hal

| File atau folder | Fungsinya |
|---|---|
| `src/background.js` | Memeriksa halaman, mengingat hasil selama satu jam (atau sampai Chrome ditutup), memblokir halaman berisiko, serta mengatur titik dan menu klik kanan |
| `src/lists.js` | Mengetahui situs mana yang terkenal, dan mana di antaranya yang mengizinkan siapa saja menerbitkan halaman |
| `src/popup.js` | Jendela kecil yang terbuka saat Anda mengeklik ikon |
| `src/blocked.js` | Halaman yang ditampilkan sebagai ganti halaman berisiko |
| `src/content/` | Peringatan yang ditampilkan di halaman, dan penjaga kata sandi. Dipisahkan dari kode halaman itu sendiri, jadi halaman tidak bisa mengubah atau memblokirnya |
| `src/render.js` | Menampilkan kesimpulan, skor, dan alasan. Semuanya ditambahkan sebagai teks biasa, jadi halaman berbahaya tidak bisa menyelundupkan kode |
| `src/shared.js` | Pengaturan, ditambah kalimat yang dipakai bersama dengan situs web |
| `public/` | Deskripsi ekstensi untuk Chrome, halaman, ikon, dan fontnya (Geist, Geist Mono, dan Instrument Serif, di bawah lisensi OFL) |

Daftar situs terkenal berasal dari server, di `/api/v1/lists/known-sites`.

<!-- translated from web/chrome-extension/README.md a3df165a4b10 -->
