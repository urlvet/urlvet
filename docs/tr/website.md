# url.vet web sitesi

<!-- languages -->

[English](../../web/website/README.md) · [中文](../zh/website.md) · [Español](../es/website.md) · [Português (Brasil)](../pt-BR/website.md) · [日本語](../ja/website.md) · [Français](../fr/website.md) · [Русский](../ru/website.md) · [Deutsch](../de/website.md) · [한국어](../ko/website.md) · [Bahasa Indonesia](../id/website.md) · **Türkçe** · [Tiếng Việt](../vi/website.md)

<!-- /languages -->

Bu klasör, [url.vet](https://url.vet) adresinde gördüğünüz web sitesinin kodunu içerir. Bir bağlantı yapıştırırsınız; web sitesi kararı, nedenleri ve sayfanın görüntüsünü gösterir.

**Bu sayfaya yalnızca web sitesini değiştirmek istiyorsanız ihtiyacınız var.** url.vet'i çalıştırmak için [Kurulum](setup.md) sayfasına bakın.

Web sitesi bağlantıları kendisi kontrol etmez. Onları backend'e gönderir ve yanıtı gösterir. SvelteKit 3, Svelte 5, Tailwind CSS 4 ve TypeScript ile yapılmıştır.

## Başlatma

Kolay yol, her şeyi birlikte çalıştırmaktır. Ana `urlvet` klasöründen:

```bash
make dev-start
```

Önce gereken ayarları [Kurulum: Geliştirme](setup.md#geliştirme) bölümü anlatır. Sonra [localhost:5173](http://localhost:5173) adresini açın. Kodu düzenlediğinizde sayfa kendiliğinden güncellenir.

Backend zaten çalışıyorsa yalnızca web sitesini başlatabilirsiniz. [Node.js](https://nodejs.org) 24 gerekir:

```bash
cd web/website
npm install
npm run dev
```

## Ayarlar

Bu klasördeki `.env` adlı dosyada tek bir ayar vardır. Dosyayı oluşturmak için `.env.sample` dosyasını kopyalayın.

| Ayar              | Boş bırakırsanız               | Ne yapar                                        |
| ----------------- | ------------------------------ | ----------------------------------------------- |
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | Backend'in `/api/v1` ile biten adresi           |

Bu adresi ziyaretçinin kendi tarayıcısı kullanır; bu yüzden herkese açık bir web sitesinde internetten erişilebilir olmalıdır. Docker kullanıyorsanız değiştirdikten sonra `make start` komutunu çalıştırın.

Her ziyaretçi `PUBLIC_` ile başlayan ayarları görebilir; bu yüzden bunlara asla gizli bir bilgi koymayın.

## Komutlar

| Komut             | Ne yapar                                        |
| ----------------- | ----------------------------------------------- |
| `npm run dev`     | Web sitesini geliştirme için başlatır           |
| `npm run check`   | Koddaki hataları arar                           |
| `npm test`        | Testleri çalıştırır                             |
| `npm run test:ui` | Testleri çalıştırır ve tarayıcıda gösterir      |
| `npm run format`  | Biçimlendirmeyi düzenler                        |
| `npm run build`   | Web sitesinin bitmiş halini derler              |
| `npm run preview` | Bitmiş web sitesini bilgisayarınızda gösterir   |

## Neyin nerede olduğu

```
src/
├── env.ts                 yukarıdaki ayar
├── hooks.server.ts        her sayfayla gönderilen güvenlik başlıkları
├── routes/                her sayfa için bir klasör
│   ├── +page.svelte       ana sayfa ve sonuçlar
│   ├── about/, how-it-works/, privacy/
│   ├── admin/             yönetici sayfası
│   └── og/                biri bağlantı paylaştığında gösterilen görseller
└── lib/
    ├── api.ts             backend ile konuşur
    ├── types.ts           backend'in ne gönderdiğini tanımlar
    ├── components/        sayfaların yapı taşları
    │   ├── home/          arama çubuğu ve ana sayfanın geri kalanı
    │   ├── results/       karar ve bildirim formu
    │   ├── sections/      kararın altındaki ayrıntılar
    │   ├── guide/         ataç Vetty ve tanıtım turu
    │   └── admin/         yönetici sayfasının sekmeleri
    ├── results/           sonuçla birlikte gösterilen notları hazırlar
    ├── data/              SSS, kontrol açıklamaları, örnekler, sloganlar
    ├── admin/             yönetici sayfası için backend ile konuşur
    ├── server/og/         paylaşım görsellerini çizer
    └── ui/                ortak renkler, simgeler ve metin stilleri
```

[API](api.md)'nin şu adreslerini kullanır:

- sonuç için `/analyze`
- sayfanın görüntüsü için `/screenshot`
- biri yanlış bir sonuç bildirdiğinde `/report`
- yönetici sayfası için `/admin/…`

## Sonuçlarda yeni bir şey gösterme

1. Kodun, backend'in onu gönderdiğini bilmesi için `src/lib/types.ts` dosyasına ekleyin.
2. `src/lib/components/sections/` klasöründeki doğru dosyada gösterin.
3. Önce bir şeyin hesaplanması gerekiyorsa bunu `src/lib/results/` içinde yapın ve yanına `.test.ts` ile biten bir dosyada test ekleyin.

## Üslup

- **Sade yazın.** Metni yalnızca teknik kişiler değil, herkes anlamalı.
- **Koyu modu düşünün.** Önce açık renkleri yazın, sonra her öğeye bir `dark:` sürümü ekleyin.
- **Betikleri yalnızca web sitesinin kendisinden yükleyin.** Tarayıcılar diğerlerini engeller. Bkz. [Güvenlik](security.md#geliştiriciler-için).

## Derlemenin iki yolu

- **Docker ile** web sitesi, Caddy adlı küçük bir programın sunduğu hazır dosyalardan oluşan bir klasör olur. Paylaşım görselleri bu sürümde çalışmaz, çünkü çalışan bir sunucu gerektirir.
- **url.vet'te** Vercel adlı bir barındırma hizmetinde çalışır; orada paylaşım görselleri çalışır.

Değişikliğinizi bize göndermek mi istiyorsunuz? [Katkıda bulunma](contributing.md) sayfasına bakın.

<!-- translated from web/website/README.md 3d3fc0b6097a -->
