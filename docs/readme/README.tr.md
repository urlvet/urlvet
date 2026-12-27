<div align="center">

# url.vet

**tuhaf bir bağlantı mı? url.vet'e sorun**

**Web sitesi: [url.vet](https://url.vet)**


Bir bağlantının güvenli olup olmadığından emin değil misiniz? url.vet'e yapıştırın. Sayfayı sizin yerinize ziyaret eder, dolandırıcılık işaretleri arar ve size bir puan, net bir karar ve sayfanın görüntüsünü verir. Her nedeni de sade bir İngilizceyle açıklar.

**Ücretsiz ve açık kaynak · Üyelik gerekmez · Web sitesi, Chrome eklentisi ve API · Docker ile kendi kopyanızı çalıştırın**

> VirusTotal, CheckPhish ve URLScan.io'ya, kendiniz çalıştırabileceğiniz açık kaynaklı bir alternatif


[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Svelte](https://img.shields.io/badge/Svelte-5-orange?logo=svelte)](https://svelte.dev)
[![License](https://img.shields.io/badge/License-AGPL--3-blue.svg)](../../LICENSE)
[![GitHub stars](https://img.shields.io/github/stars/urlvet/urlvet?style=social)](https://github.com/urlvet/urlvet)
[![Last Commit](https://img.shields.io/github/last-commit/urlvet/urlvet)](https://github.com/urlvet/urlvet/commits/main)

<!-- languages -->

[English](../../README.md) · [中文](README.zh.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [日本語](README.ja.md) · [Français](README.fr.md) · [Русский](README.ru.md) · [Deutsch](README.de.md) · [한국어](README.ko.md) · [Bahasa Indonesia](README.id.md) · **Türkçe** · [Tiếng Việt](README.vi.md)

<!-- /languages -->

[⚡ Hızlı Başlangıç](#hızlı-başlangıç) · [⚙️ Nasıl Çalışır](#nasıl-çalışır) · [🏛 Parçalar](#parçalar) · [📚 Belgeler](#belgeler) · [🤝 Katkıda Bulunma](#katkıda-bulunma)

<sub>URLvet olarak da bilinir · Eski adı SafeSurf</sub>

</div>

---

## Nasıl Göründüğüne Bakın

![Kimlik avı tespiti demosu](../../assets/demo.gif)

**[url.vet](https://url.vet)** adresinde deneyin. Ücretsizdir ve hesap açmanız gerekmez.


## Hızlı Başlangıç

**Yalnızca bir bağlantıyı mı kontrol etmek istiyorsunuz?** [url.vet](https://url.vet) adresine gidin. Kurmanız gereken bir şey yok.

**Kendi kopyanızı mı çalıştırmak istiyorsunuz?** [Docker](https://docs.docker.com/get-started/get-docker/) gerekir. Docker, url.vet'i ve ihtiyaç duyduğu her şeyi çalıştıran ücretsiz bir programdır. Sonra bir terminal açın ve şu adımları izleyin.

**1. url.vet'i indirin ve ayar dosyalarınızı oluşturun:**

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

**2. İki gizli anahtar ekleyin.** `openssl rand -hex 32` komutunu iki kez çalıştırarak rastgele iki parola üretin. Birini `server/.env` dosyasında `ADMIN_JWT_SECRET=` ifadesinden sonra, diğerini `docker/prod/.env` dosyasında `CACHE_PASSWORD=` ifadesinden sonra yazın.

**3. Başlatın.** İlk seferinde birkaç dakika sürer:

```bash
make start
```

**4. Tarayıcınızda [localhost:3000](http://localhost:3000)** adresini açın ve bir bağlantıyı kontrol edin.

Bu konularda yeni misiniz? [Kurulum rehberi](../tr/setup.md), Windows dahil her adımı açıklar. Bir sorun çıkarsa [Sorun giderme](../tr/troubleshooting.md) sayfasına bakın. Kopyanızı internet üzerinden başkalarının kullanımına açmak için [Sunucuya kurma](../tr/deployment.md) sayfasına bakın.


## Neler Sunar

- **Net bir yanıt:** Güvenli (Safe), Şüpheli (Suspicious) veya Riskli (Risky) kararı ve 0 ile 100 arasında bir puan
- **Nedenler:** url.vet'in bulduğu her şey, sade bir İngilizceyle
- **Sayfanın görüntüsü,** böylece sayfayı kendiniz açmak zorunda kalmazsınız
- **Canlı kontroller:** url.vet yalnızca eski bildirimlere değil, sayfanın şu anki haline bakar
- **Gizlilik:** hesap yok, çerez yok, izleyici yok


## Diğerleriyle Karşılaştırma

Bu araçların her biri farklı bir konuda iyidir:

| | url.vet | VirusTotal | Google Safe Browsing | urlscan.io |
|---|---|---|---|---|
| **En uygun olduğu iş** | Bir bağlantının güvenli olup olmadığını ve nedenini öğrenmek | Birçok güvenlik şirketinin görüşünü almak | Gezinirken otomatik uyarı almak | Bir sayfanın tam olarak ne yaptığını incelemek |
| **Nasıl karar verir** | Herkesin okuyabileceği kurallar ve tehdit listeleri | 70'ten fazla tarayıcı motoru ve engelleme listesi | Google'ın kendi listeleri | Yapay zekâ dahil kendi taramaları ve araştırmaları |
| **Ne elde edersiniz** | Karar ve sade bir dille nedenleri | Her tarama motorunun kararı ve teknik ayrıntılar | Bağlantı listedeyse tehdidin türü | Ayrıntılı bir teknik rapor |
| **Sayfanın görüntüsü** | ✅ | ❌ | ❌ | ✅ |
| **Kontrollerinizin gizliliği** | Asla yayımlanmaz. Kaydedilen sonuçlar 24 saat sonra silinir | Raporlar topluluğu ve iş ortaklarıyla paylaşılır | Uygulamalar, bağlantının tamamını Google'a göndermeden kontrol edebilir | Seçtiğiniz görünürlüğe bağlıdır |
| **Tarayıcı koruması** | Chrome eklentisi riskli sayfalar için sizi uyarır¹ | Eklenti, siz istediğinizde bağlantıları kontrol eder | Chrome'da ve başka tarayıcılarda yerleşiktir | Chrome ve Firefox eklentisi |
| **Dosyaları da kontrol eder** | ❌ | ✅ | ❌ | ❌ |
| **Açık kaynak, kendi kopyanızı çalıştırabilirsiniz** | ✅ | ❌ | ❌ | ❌ |

¹ Şimdilik [bu depodan](../tr/chrome-extension.md) kurulur.

**Ne zaman başka bir araç kullanmalı:** Bir dosyayı kontrol etmek veya birçok tarama motorunun görüşünü görmek için VirusTotal'ı, bir sayfayı derinlemesine araştırmak için urlscan.io'yu seçin. Hangisini kullanırsanız kullanın, tarayıcınızın yerleşik korumasını açık tutun. Gerçekten önemli bir bağlantıyı birden fazla araçla kontrol edin.

<sub>Aralık 2026'da şu belgelere göre kontrol edildi: [VirusTotal](https://docs.virustotal.com/docs/how-it-works), [Safe Browsing](https://developers.google.com/safe-browsing/reference) ve [urlscan.io](https://urlscan.io/about/). Yanlış veya güncel olmayan bir şey mi var? [Bize bildirin](https://github.com/urlvet/urlvet/issues).</sub>

## Kimler İçin

- Mesajla veya e-postayla tuhaf bir bağlantı alan **herkes**
- **Gizliliğine önem verenler.** Loglarımızda ne IP adresiniz ne de kontrol ettiğiniz bağlantıların tamamı yer alır. Kontrol ettiğiniz web sitesi bizim sunucumuzu görür, sizi asla görmez
- Kendi programlarında bağlantı kontrol etmek isteyen **geliştiriciler**
- **Güvenlik ekipleri ve araştırmacılar**


## Vetty

Vetty, web sitesinin köşesindeki ataştır. Size etrafı gezdirir ve sonuçlarınızı anlamanıza yardım eder. İlhamını, eski ofis yazılımlarındaki yardımcı ataş Clippy'den alır.


## Kendi Programınızdan Kullanın

url.vet'in bir API'si vardır; yani başka programlar da onunla bağlantı kontrol edebilir. Ona bir bağlantı gönderin:

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

Karar ve nedenler, `result` içinde geri gelir. Bu, kısaltılmış bir örnektir:

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "good_reasons": ["Long-standing domain history (31 years 2 months)."],
      "neutral_reasons": ["No email server configured for this domain."],
      "bad_reasons": null
    }
  },
  "incomplete": false
}
```

Döndürdüğü her şey için [API başvurusuna](../tr/api.md) bakın.


## Nasıl Çalışır

url.vet aynı anda 21 kontrol yapar ve iyi ya da kötü 39 işaret arar. Her işaret güven veya risk ekler; puan bunların toplamından çıkar:

| Puan | Karar | Anlamı |
|---|---|---|
| 65 - 100 | **Güvenli (Safe)** | Endişe verici bir şey bulunmadı ve iyi işaretler var |
| 30 - 64 | **Şüpheli (Suspicious)** | Dikkatli olun. Ters giden bir şey var ya da çok az şey biliniyor |
| 0 - 29 | **Riskli (Risky)** | Güçlü uyarı işaretleri var. Hiçbir bilgi girmeyin |

url.vet'in hakkında hiçbir şey bilmediği bir bağlantı ortadan, 50'den başlar. `bit.ly/abc` gibi kısa bağlantılar önce izlenir ve vardıkları sayfa kontrol edilir.

Baktığı şeyler şunlardır:

| Grup | Örnekler |
|---|---|
| **Bağlantının kendisi** | Ad yerine sayılar, yalnızca normal görünen harfler, `login` veya `verify` gibi kelimeler |
| **İletişim** | Başka web sitelerine yönlendirilme, güvenli iletişim |
| **Adres kayıtları (DNS)** | Alan adının düzgün ayarlanıp ayarlanmadığı |
| **Güvenlik sertifikası** | Geçerli olup olmadığı ve bu web sitesine ait olup olmadığı |
| **Alan adı** | Ne kadar eski ve popüler olduğu, adının 500'den fazla markadan birini taklit edip etmediği (`paypal-login.com`) |
| **Sayfa** | Parola veya kart bilgisi isteyen formlar, adrese uymayan bir marka adı, gizli bölümler, program indirmeleri |
| **Bilinen kötü bağlantı listeleri** | PhishTank ve açıldıysa URLhaus, OpenPhish ve Google |

Karara hiçbir yapay zekâ karışmaz. Her puan, insanların okuyabileceği bir kuraldan gelir; bu yüzden url.vet size nedenini her zaman söyleyebilir. [Kontrollerin tam listesi](../tr/architecture.md#urlvet-neleri-kontrol-eder) 39 işaretin hepsini açıklar.

![url.vet tarama akışı](../../assets/tr/pipeline.png)


## Neleri Yapamaz

- **Yanılabilir.** Dürüst ama yeni bir web sitesi şüpheli görünebilir, çok zekice hazırlanmış bir sahte site de sorunsuz görünebilir.
- **"Güvenli" kararı garanti değildir.** url.vet'in endişe verici bir şey bulmadığı anlamına gelir. Bir mesaj sizi acele etmeye zorluyor ya da para veya parola istiyorsa yine de dikkatli olun.


## Parçalar

url.vet, Docker'da birlikte çalışan dört programdan oluşur:

![url.vet mimarisi](../../assets/tr/architecture.png)

| Parça | Ne yapar |
|---|---|
| **Web sitesi** (`urlvet-web`) | Gördüğünüz sayfalar. SvelteKit ile yapıldı |
| **Backend** (`urlvet-backend`) | Kontrolleri çalıştırır ve puanı hesaplar. Go ile yazıldı |
| **Chrome** (`urlvet-chrome`) | Sayfanın görüntüsünü alır. Kendi başına internete erişemez: yüklediği her şey backend'deki bir güvenlik filtresinden geçer |
| **Önbellek** (`urlvet-valkey`) | Sonuçları 24 saat hatırlar; böylece aynı bağlantıyı yeniden kontrol ettiğinizde sonuç anında gelir |

[url.vet nasıl çalışır](../tr/architecture.md) sayfası daha ayrıntılıdır.


## Belgeler

| Şunu yapmak istiyorum… | Şunu okuyun |
|---|---|
| Kendi bilgisayarımda çalıştırmak | [Kurulum](../tr/setup.md) |
| Başkaları için bir sunucuya koymak | [Sunucuya kurma](../tr/deployment.md) |
| Bir sorunu çözmek | [Sorun giderme](../tr/troubleshooting.md) |
| Bir ayarı değiştirmek | [Ayarlar](../tr/configuration.md) |
| Yönetici parolasını belirlemek | [Güvenlik](../tr/security.md) |
| Yedek almak, logları okumak | [Bakım](../tr/maintenance.md) |
| Nasıl karar verdiğini anlamak | [Nasıl çalışır](../tr/architecture.md) |
| Bir kelimenin anlamına bakmak | [Sözlük](../tr/glossary.md) |
| Kendi programımdan kullanmak | [API başvurusu](../tr/api.md) |
| Chrome'a eklemek | [Chrome eklentisi](../tr/chrome-extension.md) |
| Hızını veya ardındaki nedenleri öğrenmek | [Performans](../tr/performance.md) · [Tasarım kararları](../tr/design-decisions.md) |
| Testleri çalıştırmak | [Testler](../tr/testing.md) |

API'yi tarayıcınızda deneyin: [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html)


## Atıf

Bu projeyi akademik bir çalışmada veya araştırmada kullanırsanız lütfen kaynak gösterin: [CITATION.cff](../../CITATION.cff).

## Lisans

Telif hakkı (C) 2021–2026 Abhishek K P

İki lisanstan birini seçebilirsiniz:

- **Ücretsiz:** [GNU Affero Genel Kamu Lisansı v3.0](../../LICENSE) (AGPL-3.0). url.vet'i ücretsiz kullanabilir, değiştirebilir ve barındırabilirsiniz. Değiştirilmiş bir sürümü internet üzerinden başkalarına sunarsanız kaynak kodunu onlarla paylaşmanız gerekir.
- **Ticari:** değişikliklerini paylaşamayan şirketler için ücretli bir [lisans](../../COMMERCIAL.md).

İkisinin de Türkçe açıklaması [Lisanslar](../tr/licensing.md) sayfasındadır.


## Katkıda Bulunma

- Bir hata mı buldunuz? → [Issue açın](https://github.com/urlvet/urlvet/issues)
- Bir sorunuz veya fikriniz mi var? → [Tartışma başlatın](https://github.com/urlvet/urlvet/discussions)
- Yardım etmek mi istiyorsunuz? → [Katkı rehberi](../tr/contributing.md). Programcı olmanız gerekmez

Bu projeyi yararlı bulduysanız yıldız vermeyi düşünün.

<!-- translated from README.md 1b8341de958e -->
