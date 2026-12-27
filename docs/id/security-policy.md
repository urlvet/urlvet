# Kebijakan Keamanan

<!-- languages -->

[English](../../.github/SECURITY.md) · [中文](../zh/security-policy.md) · [Español](../es/security-policy.md) · [Português (Brasil)](../pt-BR/security-policy.md) · [日本語](../ja/security-policy.md) · [Français](../fr/security-policy.md) · [Русский](../ru/security-policy.md) · [Deutsch](../de/security-policy.md) · [한국어](../ko/security-policy.md) · **Bahasa Indonesia** · [Türkçe](../tr/security-policy.md) · [Tiếng Việt](../vi/security-policy.md)

<!-- /languages -->

Masalah keamanan adalah kesalahan di url.vet yang bisa dipakai seseorang untuk berbuat jahat: misalnya membaca informasi pribadi, atau mengambil alih server. Jika Anda menemukannya, terima kasih sudah memberi tahu kami.

## Melaporkan kerentanan

**Mohon beri tahu kami secara pribadi. Jangan membuat issue atau pull request publik**, karena orang lain bisa memanfaatkan masalah itu sebelum diperbaiki.

- **Cara terbaik:** [laporkan di GitHub](https://github.com/urlvet/urlvet/security/advisories/new). Hanya pengelola url.vet yang bisa melihatnya.
- **Atau kirim email** ke [hi@url.vet](mailto:hi@url.vet) dengan "Security" di subjek. Jika tidak ada kabar dalam 3 hari, periksa folder spam Anda, lalu kirim lagi atau gunakan GitHub.

Mohon beri tahu kami:

- apa masalahnya, dan apa yang bisa dilakukan seseorang dengannya
- cara memunculkannya, langkah demi langkah, dengan contoh jika ada
- versi mana yang Anda uji, dan bagaimana menjalankannya (dengan Docker, di belakang Cloudflare, dan sebagainya)

## Apa yang terjadi selanjutnya

1. **Dalam 3 hari,** kami membalas untuk memberi tahu bahwa laporan sudah diterima.
2. Kami mencobanya sendiri dan memberi tahu Anda temuan kami.
3. Kami memperbaikinya dan terus mengabari Anda. Kami berupaya merilis perbaikan dalam 30 hari setelah masalahnya dikonfirmasi.
4. Kami menerbitkan [security advisory](https://github.com/urlvet/urlvet/security/advisories), pemberitahuan publik yang menjelaskan masalahnya, dan meminta nomor resmi (CVE) jika cukup serius. Kami berterima kasih kepada Anda dengan menyebut nama, kecuali Anda lebih suka tidak.

Mohon simpan detailnya untuk diri Anda sendiri sampai advisory diterbitkan. Setelah itu, Anda boleh menulis tentangnya.

## Apa yang termasuk

**Ya:** backend, situs web, ekstensi Chrome, dan file Docker di repository ini.

**Tidak:**

- Pengaturan yang memang sengaja ditampilkan situs web, seperti nilai `PUBLIC_*` di `/_app/env.js`
- Masalah yang hanya terjadi saat url.vet disiapkan dengan keliru, kecuali dokumentasi kami sendiri yang menyuruh Anda melakukannya begitu
- Membanjiri situs dengan lalu lintas
- Laporan dari alat pemindai otomatis, tanpa contoh yang benar-benar berfungsi

## Jika Anda menjalankan salinan sendiri

- Jaga agar [selalu terbaru](deployment.md#6-pembaruan). Gunakan versi terbaru dari branch `main`.
- Pasang proxy seperti Caddy di depannya, dan jangan membuka port `8080`, `3000`, `6379`, atau `9222` ke internet. [Deployment](deployment.md) menunjukkan caranya.
- Jika Cloudflare atau layanan lain terhubung langsung ke backend, Anda memerlukan [satu pengaturan lagi](configuration.md#ip-klien-dan-batas-permintaan).
- Jika Anda memakai `TRUSTED_PLATFORM`, pastikan hanya platform itu yang bisa menjangkau backend, misalnya dengan firewall yang hanya mengizinkan rentang IP-nya.

<!-- translated from .github/SECURITY.md 9b18a62bbfa2 -->
