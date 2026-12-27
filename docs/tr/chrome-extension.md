# Chrome için url.vet

<!-- languages -->

[English](../../web/chrome-extension/README.md) · [中文](../zh/chrome-extension.md) · [Español](../es/chrome-extension.md) · [Português (Brasil)](../pt-BR/chrome-extension.md) · [日本語](../ja/chrome-extension.md) · [Français](../fr/chrome-extension.md) · [Русский](../ru/chrome-extension.md) · [Deutsch](../de/chrome-extension.md) · [한국어](../ko/chrome-extension.md) · [Bahasa Indonesia](../id/chrome-extension.md) · **Türkçe** · [Tiếng Việt](../vi/chrome-extension.md)

<!-- /languages -->

Bu eklenti url.vet'i tarayıcınıza ekler. Gezinirken tehlikeli sayfalar konusunda sizi uyarır ve sayfadan ayrılmadan istediğiniz bağlantıyı kontrol etmenizi sağlar.

## Neler yapar

- **Riskli sayfalar konusunda uyarır.** Bir sayfa açtığınızda eklenti onu kontrol eder ve Riskli (Risky) ise bir uyarı gösterir. Şüpheli (Suspicious) sayfalar için de uyarılmayı seçebilirsiniz.
- **Geri dönmenizi engeller.** Bir sayfanın Riskli olduğu belirlenmişse ve onu bir saat içinde yeniden açarsanız sayfa yerine bir uyarı görürsünüz.
- **Parolalarınızı korur.** Güvenli (Safe) olmayan bir sayfada parola yazmaya başlarsanız önce sizi uyarır.
- **Bağlantıları sizin için kontrol eder.** Bulunduğunuz sayfayı kontrol etmek, bir bağlantı veya bütün bir mesaj yapıştırmak için eklentinin simgesine tıklayın. Bir bağlantıya veya seçili metne sağ tıklayıp *Check this link with url.vet* (bu bağlantıyı url.vet ile kontrol et) seçeneğini de seçebilirsiniz.
- Simgesinde **renkli bir nokta gösterir**: yeşil, sarı veya kırmızı. Sarı ve kırmızıda ayrıca **!** veya **?** bulunur; yani renkleri görmeniz gerekmez. Gri, sayfanın kontrol edilemediği anlamına gelir.
- **Güvendiğiniz siteleri hatırlar.** Bir uyarıda *Trust this site* (bu siteye güven) düğmesine tıklayın veya Ayarlar'dan bir site ekleyin; o site yeniden kontrol edilmez.

Bir sonuç yanlışsa aynı pencereden bildirebilirsiniz.

### Gizliliğiniz

Bir sayfayı kontrol etmek için eklenti, sayfanın adresini url.vet'e gönderir; sayfadan başka hiçbir şey göndermez. En tanınmış 10.000 web sitesi siz gezinirken gönderilmez; Google Sites gibi, bu sitelerde herkesin yayın yapabildiği yerler hariç.

Eklentiyi kurduğunuzda Chrome, eklentinin "tüm web sitelerindeki verileri okuyup değiştirebileceğini" söyler. Açtığınız sayfaları kontrol edip üzerlerinde uyarı göstermek için buna ihtiyaç duyar. Sayfa uyarılarını ve parola korumasını Ayarlar'dan kapatabilirsiniz.

## Kurma

Eklentiyi kendi bilgisayarınızda derler, sonra Chrome'a eklersiniz. [Node.js](https://nodejs.org) 24 gerekir.

**1. Derleyin.** Ana `urlvet` klasöründen:

```bash
cd web/chrome-extension
npm install
npm run build
```

Bu, `dist` adlı bir klasör oluşturur.

**2. Chrome'a ekleyin:**

1. Adres çubuğuna `chrome://extensions` yazın ve Enter tuşuna basın.
2. Sağ üst köşedeki **Developer mode** (geliştirici modu) seçeneğini açın.
3. **Load unpacked** (paketlenmemiş öğe yükle) düğmesine tıklayın ve `web/chrome-extension/dist` klasörünü seçin.

Eklenti artık Chrome'da görünür. Simgesini görmüyorsanız adres çubuğunun yanındaki yapboz parçasına tıklayın ve eklentiyi sabitleyin.

### Kendi sunucunuzu kullanma

Eklenti url.vet'in herkese açık sunucusunu kullanır. Kendi sunucunuzu kullanmak için simgesine tıklayın, Ayarlar'ı açın ve adresi girin. url.vet kendi bilgisayarınızda çalışıyorsa **Use localhost** (localhost kullan) düğmesine tıklamanız yeterlidir.

---

## Geliştiriciler için

Kodu düzenlerken yeniden derlenmesi için `npm run watch` komutunu çalıştırın. Her derlemeden sonra `chrome://extensions` sayfasında eklentinin kartındaki yenileme okuna tıklayın ve açık sekmelerinizi yenileyin.

Hata mesajlarını görmek için:

- **Küçük pencereden:** simgeye sağ tıklayın ve **Inspect popup** seçeneğini seçin.
- **Arka plandan:** eklentinin kartındaki **service worker** bağlantısına tıklayın.

### Testler

```bash
npm test             # hızlı testler
npm run test:e2e     # her özelliği gerçek bir tarayıcıda dener
```

İkincisi için url.vet'in bilgisayarınızda çalışıyor olması (`make dev-up`) ve tam bir Chrome veya Chromium gerekir. Kuruluysa Playwright'ınkini kullanır; değilse `CHROME_PATH` değerini sizinkine ayarlayın. Görüntüleri `e2e/shots/` klasörüne kaydeder.

Ana klasörden `make test-extension` ve `make test-extension-e2e` komutlarını da kullanabilirsiniz.

### Neyin nerede olduğu

| Dosya veya klasör | Ne yapar |
|---|---|
| `src/background.js` | Sayfaları kontrol eder, sonuçları bir saat (veya Chrome kapanana kadar) hatırlar, riskli sayfaları engeller, noktayı ve sağ tıklama menüsünü yönetir |
| `src/lists.js` | Hangi sitelerin tanınmış olduğunu ve bunlardan hangilerinin herkese sayfa yayımlatabildiğini bilir |
| `src/popup.js` | Simgeye tıkladığınızda açılan küçük pencere |
| `src/blocked.js` | Riskli bir sayfanın yerine gösterilen sayfa |
| `src/content/` | Sayfa üzerinde gösterilen uyarı ve parola koruması. Sayfanın kendi kodundan ayrı tutulur; böylece sayfa onu değiştiremez veya engelleyemez |
| `src/render.js` | Kararı, puanı ve nedenleri gösterir. Her şeyi düz metin olarak ekler; böylece zararlı bir sayfa gizlice kod sokamaz |
| `src/shared.js` | Ayarlar ve web sitesiyle ortak ifadeler |
| `public/` | Eklentinin Chrome için tanımı, sayfaları, simgeleri ve yazı tipleri (OFL lisansı altında Geist, Geist Mono ve Instrument Serif) |

Tanınmış siteler listesi sunucudan, `/api/v1/lists/known-sites` adresinden gelir.

<!-- translated from web/chrome-extension/README.md a3df165a4b10 -->
