# Tasarım kararları

<!-- languages -->

[English](../design-decisions.md) · [中文](../zh/design-decisions.md) · [Español](../es/design-decisions.md) · [Português (Brasil)](../pt-BR/design-decisions.md) · [日本語](../ja/design-decisions.md) · [Français](../fr/design-decisions.md) · [Русский](../ru/design-decisions.md) · [Deutsch](../de/design-decisions.md) · [한국어](../ko/design-decisions.md) · [Bahasa Indonesia](../id/design-decisions.md) · **Türkçe** · [Tiếng Việt](../vi/design-decisions.md)

<!-- /languages -->

Bu sayfa url.vet'in neden böyle çalıştığını anlatır. Her bölüm neyi seçtiğimizi, nedenini ve bunun bize neye mal olduğunu söyler.

## Bağlantıları nasıl değerlendirir

### Yapay zekâ yok

**Ne:** url.vet, insanların yazdığı kuralları kullanır. Karara hiçbir yapay zekâ veya makine öğrenmesi modeli karar vermez.

**Neden:** her kararın, anlayıp kontrol edebileceğiniz nedenlerle gelmesini istiyoruz. Bir yapay zekâ modeli daha fazlasını yakalayabilir, ama bir bağlantıyı *neden* işaretlediğini çoğu zaman söyleyemez ve o zaman ona inanmaktan başka çareniz kalmaz.

**Bedeli:** her bakımdan doğru görünen çok zekice kimlik avı sayfaları aradan sızabilir. Bir gün makine öğrenmesi eklersek, diğer işaretlerin yerini almayacak, onların arasında bir işaret daha olacak.

### Kısa bağlantılar: vardıkları yeri kontrol et

**Ne:** `bit.ly/abc` gibi kısa bir bağlantıda url.vet gerçek sayfayı bulur ve onu kontrol eder. Bulamazsa karar Şüpheli'den (Suspicious) daha iyi olamaz.

**Neden:** kısa bir bağlantı hedefi hakkında hiçbir şey söylemez. Üstelik bit.ly'nin kendisi popüler ve güvenilir bir site olduğu için, yalnızca bit.ly'yi değerlendirseydik her kısa bağlantı güvenli görünürdü.

### Yönlendirmeler: vardığınız sayfayı değerlendir

**Ne:** bazı bağlantılar bir web sitesini açar ve sonra sizi başka birine gönderir. url.vet iyi işaretleri yalnızca *son* sayfadan, uyarı işaretlerini ise her adımdan alır.

**Neden:** parolanızı son sayfaya yazarsınız; bu yüzden güveninizi kazanması gereken odur. google.com'da başlayan bir bağlantı herhangi bir yerde bitebilir. Ama bağlantının kendisi yanıltıcıysa, sondaki temiz bir sayfa onu aklamaz.

**Ayrıntılar:**

- Tek bir site veya şirket içinde yer değiştirmek, örneğin zoom.us'tan zoom.com'a geçmek, ayrılmak sayılmaz.
- Bağlantı bilinen kötü bağlantı listelerinden birindeyse, nerede biterse bitsin Riskli'dir (Risky).
- *Bilinmeyen* bir site url.vet'i *ünlü* bir siteye gönderirse url.vet buna güvenmez. Dolandırıcılar bunu bilerek yapar: tarayıcı programları google.com'a, gerçek insanları sahte sayfaya gönderirler. Bu atlama bağlantının aleyhine sayılır.
- Bilinmeyen bir site bilinmeyen başka bir siteye götürürse url.vet onu izler ve fazladan durak uyarı işareti sayılır.

### Bazı şeylere Güvenli denemez

**Ne:** iki bulgu puan düşürmek yerine puanı 64'te (Şüpheli) durdurur: herkesin yükleme yapabildiği bir siteden program indirme ve izlenemeyen bir kısa bağlantı.

**Neden:** GitHub güvenilir bir sitedir, ama GitHub'daki bir program ancak onu yükleyen yabancı kadar güvenilirdir. GitHub'ın iyi adı o kadar çok puan getirir ki birkaç puan düşmek hiçbir şeyi değiştirmez. Bir üst sınır, gerçekte demek istediğimizi söyler: bunun güvenli olduğuna söz veremeyiz.

### Ücretsiz barındırma: her siteyi kendi başına değerlendir

**Ne:** `something.weebly.com` gibi bir site, Weebly'nin yaşından veya popülerliğinden pay almaz.

**Neden:** herkes dakikalar içinde böyle bir site kurabilir. Bu kuraldan önce, sahte bir giriş sayfası olan `xfinitylogin.weebly.com`, Weebly eski ve popüler olduğu için Güvenli (Safe) sayılmıştı.

### Marka adları: sıkı ve gevşek

**Ne:** "PayPal" gibi bazı ifadeler bir sayfanın başlığında nerede geçerse geçsin sayılır. "Santander" veya "Amazon" gibi başkaları ise yalnızca sayfa giriş yapmanızı veya ödeme yapmanızı istiyorsa ya da ücretsiz barındırmadaysa sayılır.

**Neden:** bilinmeyen bir sitede giriş formunun üstündeki "Facebook" güçlü bir kimlik avı işaretidir. Ama Santander aynı zamanda bir şehir, Amazon ise aynı zamanda bir yağmur ormanıdır. Adları ikiye ayırmak, gezi bloglarını suçlamadan sahteleri yakalar. Tanınmış siteler, herkesin yayın yapabildiği yerler olmadıkça, herhangi bir markadan söz edebilir.

## Gizlilik

### Tehdit listeleri indirilir

**Ne:** url.vet, her bağlantıyı listenin sahibine sormak yerine bilinen kötü bağlantı listelerini indirir ve kendi kopyasında arar.

**Neden:** anında sonuç verir, her zaman çalışır ve hangi bağlantıları kontrol ettiğinizi kimse öğrenmez. PhishTank'e her bağlantıyı sorduğumuzda, istekler çok sık olduğu için yaklaşık dörtte üçünü reddediyordu.

**Bedeli:** kopyamız 6 saate kadar eski olabilir ve PhishTank'in henüz onaylamadığı bildirimleri içermez.

Baştan açık olanlar yalnızca kuralları buna izin veren listelerdir. [Her listeyi kimlerin kullanabileceğine](configuration.md#tehdit-listeleri-yine-serverenv) bakın.

### Google Safe Browsing bağlantınızı almaz

**Ne:** url.vet, Google'a bağlantının karıştırılmış halinin yalnızca ilk birkaç karakterini gönderir. Google aynı şekilde başlayan her şeyi döndürür ve url.vet eşleşmeyi kendisi bulur.

**Neden:** gizlilik sayfamız, bağlantılarınızın nereye gittiğini söyleyeceğimize söz verir. Bu yolla Google hangisini kontrol ettiğinizi anlayamaz. Bunu yapmak bağlantıyı göndermekten daha çok emek istedi, ama buna değer.

### Loglar bazı şeyleri dışarıda bırakır

**Ne:** url.vet'in loglarında bağlantının tamamı değil yalnızca sitenin adı bulunur, IP adresi de bulunmaz.

**Neden:** bağlantıların tamamı, parola sıfırlama kodu gibi özel bilgiler içerebilir.

---

## Geliştiriciler için

### Backend için Go

Bir taramanın çoğu başka sunucuları beklemekle geçer. Go, birçoğunu aynı anda beklemeyi ve bir kontrol çökse bile devam etmeyi kolaylaştırır. Sonuç, başka hiçbir şey kurmayı gerektirmeyen tek bir küçük programdır.

### 21 kontrolün hepsi birlikte başlar

Sıra ne olursa olsun toplam süreyi en yavaş kontrol belirler. Önce hızlı kontrolleri çalıştırıp diğerlerini atlamak kodu takip etmeyi zorlaştırır ve pek az kazandırır.

Bedeli, erken bir kontrol sonucu çoktan belli etse bile her taramanın tüm işi yapmasıdır. Sayfa önizlemeleri istisnadır: ayrı bir istektir ve yalnızca biri istediğinde yapılır.

### Üç kontrol için tek istek

Yönlendirmeler, HSTS ve sayfanın durumu aynı yanıttan gelir; bu yüzden `httpCombinedTask` onu bir kez getirir. HSTS son duraktan değil, taranan sitenin kendi yanıtından okunur, çünkü github.com'dan yapılan bir indirme, bu başlığı göndermeyen bir depolama sunucusunda biter.

### Veritabanı yerine Valkey

url.vet'in yalnızca "bu bağlantı → bu sonuç" bilgisini hızlıca bulması ve bir gün sonra unutması gerekir. Önbellek tam olarak bunu yapar. Bedeli, kontrollerin uzun vadeli bir geçmişinin olmamasıdır. Bunun için bir veritabanı gerekir; o da fikir listemizdedir.

### Web sitesi için SvelteKit

Aynı kod iki şekilde derlenebilir. Kendiniz barındırdığınızda, Caddy'nin sunduğu hazır dosyalardan oluşan bir klasördür; ayrıca çalıştıracak veya güncelleyecek bir şey yoktur. url.vet'te ise bir sunucuda çalışır; bu da paylaşılan bağlantıların bir önizleme görseli göstermesini sağlar.

Her iki durumda da ziyaretçinin tarayıcısı backend ile doğrudan konuşur. Backend'in web sitesinin adresine izin vermesi gerekmesinin nedeni budur (`CORS_ALLOWED_ORIGINS`).

### Sayfa önizlemeleri için kendi Chrome'umuz

Bir ekran görüntüsü hizmetine para ödemek yerine Chrome'u kendimiz çalıştırır ve chromedp adlı bir kütüphaneyle yönetiriz. Görüntü başına hiçbir maliyeti yoktur ve hangi sayfaların kontrol edildiğini başka hiçbir şirket öğrenmez. Bedeli yaklaşık 300 MB veya daha fazla bellektir.

### API için Gin

Gin, web adreslerini ve istek sınırı gibi ortak adımları yöneten, yaygın kullanılan bir Go kütüphanesidir. O olmasaydı bunları kendimiz yazmak zorunda kalırdık.

### Loglar için slog

`slog` Go'nun bir parçasıdır; bu yüzden kurulacak bir şey eklemez. Tüm loglama, özel ayrıntıları tek bir yerde çıkaran `internal/logger` üzerinden geçer. Loglar geliştirme sırasında renkli metin, diğer durumlarda JSON'dur.

### AGPL-3.0 lisansı

Herkes url.vet'i ücretsiz kullanabilir ve değiştirebilir. Bir şirket değiştirilmiş bir sürümü hizmet olarak sunarsa değişikliklerini paylaşmak zorundadır; böylece iyileştirmeler herkese açık kalır. Bunu yapamayan şirketler [ticari lisans](../../COMMERCIAL.md) satın alabilir.

<!-- translated from docs/design-decisions.md ebf5f0608ac1 -->
