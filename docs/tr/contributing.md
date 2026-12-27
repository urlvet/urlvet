# url.vet'e katkıda bulunma

<!-- languages -->

[English](../../.github/CONTRIBUTING.md) · [中文](../zh/contributing.md) · [Español](../es/contributing.md) · [Português (Brasil)](../pt-BR/contributing.md) · [日本語](../ja/contributing.md) · [Français](../fr/contributing.md) · [Русский](../ru/contributing.md) · [Deutsch](../de/contributing.md) · [한국어](../ko/contributing.md) · [Bahasa Indonesia](../id/contributing.md) · **Türkçe** · [Tiếng Việt](../vi/contributing.md)

<!-- /languages -->

Yardım etmek istediğiniz için teşekkürler! Programcı olmanız gerekmez.

## Nasıl yardım edebilirsiniz

| Şunu yapmak istiyorsanız… | Şunu yapın |
|---|---|
| Bir sonucun yanlış olduğunu bize söylemek | Sonuç sayfasındaki bildirme düğmesini kullanın veya bağlantıyla birlikte [bir issue açın](https://github.com/urlvet/urlvet/issues) |
| Bir hata bildirmek | [Bir issue açın](#hata-bildirme) |
| Bir fikir önermek veya soru sormak | [Tartışma başlatın](https://github.com/urlvet/urlvet/discussions) |
| Belgeleri çevirmek | İngilizce [çeviri rehberini](../translations.md) izleyin |
| Belgelerdeki veya çevirideki bir yanlışı düzeltmek | Sayfayı GitHub'da açın, kalem simgesine tıklayın ve değişikliğinizi yapın. Gerisinde GitHub size yol gösterir |
| Kodu değiştirmek | [Aşağıdaki adımları izleyin](#kodu-değiştirme) |
| Bir güvenlik sorunu bildirmek | [Bize özel olarak söyleyin](security-policy.md). Lütfen herkese açık bir issue açmayın |

Issue ve tartışmaları Türkçe yazabilirsiniz.

## Davranış kuralları

Yaşı, cinsiyeti, milliyeti, dini, deneyimi veya başka herhangi bir farklılığı ne olursa olsun herkesin burada kendini güvende ve hoş karşılanmış hissetmesini istiyoruz.

- **Lütfen bunları yapın:** dostça ve kapsayıcı bir dil kullanın, farklı görüşlere saygı gösterin, yapıcı eleştiriyi olgunlukla kabul edin, proje için en iyi olana odaklanın.
- **Kabul edilemez:** taciz, hakaret veya ayrımcı şakalar, başkalarının özel bilgilerini izinsiz yayımlamak, trollük veya kasıtlı bozgunculuk, istenmeyen cinsel ilgi.

Böyle bir davranış görür veya yaşarsanız [hi@url.vet](mailto:hi@url.vet) adresine yazın; bildiriminiz gizli tutulur. Proje yöneticileri kurallara aykırı içeriği kaldırabilir ve ciddi ya da tekrarlanan ihlallerde bulunanları engelleyebilir.

Bu bölüm, [Contributor Covenant](https://www.contributor-covenant.org/) 2.1 sürümünden uyarlanan İngilizce [davranış kurallarının](../../.github/CODE_OF_CONDUCT.md) özetidir.

## Hata bildirme

1. Başka biri daha önce bildirmiş mi diye [issue'larda arayın](https://github.com/urlvet/urlvet/issues).
2. Bildirilmemişse yeni bir tane açın ve bize şunları söyleyin:
   - adım adım ne yaptığınızı
   - ne beklediğinizi ve onun yerine ne olduğunu
   - hangi tarayıcıyı ve işletim sistemini kullandığınızı
   - varsa bir ekran görüntüsü veya hata mesajı. Önce parolaları ve diğer özel bilgileri çıkarın

## Kodu değiştirme

### 1. Kendi kopyanızı alın

[GitHub'daki url.vet sayfasının](https://github.com/urlvet/urlvet) üstündeki **Fork** düğmesine tıklayın. Sonra fork'unuzu indirin ve bir dal (branch), yani değişikliğiniz için ayrı bir çalışma hattı oluşturun:

```bash
git clone https://github.com/<kullanıcı-adınız>/urlvet.git
cd urlvet
git checkout -b my-change
```

### 2. Geliştirme sürümünü başlatın

[Kurulum: Geliştirme](setup.md#geliştirme) bölümünü izleyin. Siz düzenledikçe kendiliğinden güncellenir.

Neyin nerede olduğu:

| Klasör | İçinde ne var |
|---|---|
| `server/` | Go ile yazılmış backend. Kontrolleri o yapar |
| `web/website/` | Svelte ile yazılmış web sitesi |
| `web/chrome-extension/` | Chrome eklentisi |
| `docker/` | Her şeyin nasıl paketlendiği ve başlatıldığı |
| `docs/` | Belgeler; diğer her dil için bir klasörle, örneğin `docs/tr/` |

[url.vet nasıl çalışır](architecture.md) sayfası parçaların birbirine nasıl uyduğunu anlatır.

### 3. Değişikliğinizi yapın

- Tek bir konuyla sınırlı tutun. İki küçük değişikliği incelemek, bir büyük değişikliği incelemekten daha kolaydır.
- Bir şeyin davranışını değiştiriyorsanız bir test ekleyin. Bkz. [Testler](testing.md).
- Kullanıcıların fark edeceği bir şeyi değiştiriyorsanız belgeleri güncelleyin ve İngilizce [değişiklik günlüğüne](../../CHANGELOG.md) kısa bir satır ekleyin.
- Çevirileri güncellemek zorunda değilsiniz. `make check-docs`, güncellenmesi gerekenleri listeler.
- Belgeleri ve mesajları herkesin anlayabileceği sade bir İngilizceyle yazın.

### 4. Çalışmanızı kontrol edin

```bash
make ci
```

Bu, biçimlendirmeyi düzenler ve tüm testleri çalıştırır. Önce [bir kereye mahsus bir kurulum](testing.md#tüm-testleri-çalıştırma) gerekir.

### 5. Kaydedin

```bash
git add <değiştirdiğiniz dosyalar>
git commit -m "fix(api): correct the error for an empty link"
git push origin my-change
```

Commit mesajını İngilizce yazın; değişikliğin türüyle ve parantez içinde dokunduğu bölümle başlayın:

| Şununla başlayın | Ne için |
|---|---|
| `feat` | Yeni bir şey |
| `fix` | Bir hata düzeltmesi |
| `docs` | Belgeler |
| `chore` | Bakım işleri, örneğin bir kütüphaneyi güncellemek |

Commit yaptığınızda `make ci` yeniden çalışır; bu yüzden yaklaşık bir dakika sürer.

### 6. Pull request açın

*Pull request*, değişikliğinizi url.vet'e eklememizi istemektir. Push yaptıktan sonra GitHub bunun için bir düğme gösterir. Açmadan önce şunları kontrol edin:

- [ ] `make ci` başarıyla geçiyor
- [ ] **neyi** ve **neden** değiştirdiğinizi açıkladınız
- [ ] yalnızca birbiriyle ilgili değişiklikler içeriyor
- [ ] [Katkıda Bulunan Lisans Sözleşmesi](licensing.md#katkıda-bulunan-lisans-sözleşmesi)'ni okudunuz ve kabul ediyorsunuz

Bu sözleşme, çalışmanızı url.vet'te kullanmamıza izin verir. Bir pull request açarak onu kabul ettiğinizi onaylarsınız.

## Sürüm numaraları

url.vet *beta* aşamasındadır: çalışır, ama bazı şeyler hâlâ değişebilir. Sürüm numaralarının üç bölümü vardır, örneğin `0.4.1`:

| Değişen numara | Anlamı | Barındıranların bir şey yapması gerekir mi? |
|---|---|---|
| Sonuncu (`0.4.1` → `0.4.2`) | Düzeltmeler ve küçük iyileştirmeler | Hayır |
| Ortadaki (`0.4` → `0.5`) | Daha büyük bir yayın, yaklaşık 3 ila 6 ayda bir. Bir ayarın değişmesi gerekiyorsa daha erken gelebilir | Belki. Sürüm notları neyin gerektiğini söyler |
| İlki (`1.0`) | API ve ayarlar kararlıdır ve onları bozmayacağımıza söz veririz | |

`0.9` sonrasında `1.0` değil `0.10` gelir. `-beta.1` veya `-rc.1` ile biten bir sürüm, bir yayını hazır olmadan önce denemek içindir.

### Yayın çıkarma

Proje yöneticileri içindir. url.vet'teki site her zaman en son `main` dalını çalıştırır ve bir yayını beklemez.

1. [Değişiklik günlüğünü](../../CHANGELOG.md) güncelleyin.
2. `dev` dalını `main` dalına birleştirin.
3. Birleştirmeyi etiketleyin: `git tag -a v0.4.0 -m "v0.4.0 (beta)"`, sonra `git push origin v0.4.0`.
4. Etiket için bir GitHub Release oluşturun ve onu ön yayın (pre-release) olarak işaretleyin.

## Teşekkürler

Her bildirim, düzeltme ve fikir, url.vet'in insanları güvende tutma işini daha iyi yapmasını sağlar.

<!-- translated from .github/CONTRIBUTING.md 4437f1416030 -->
