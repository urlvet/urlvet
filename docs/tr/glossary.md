# Sözlük

<!-- languages -->

[English](../glossary.md) · [中文](../zh/glossary.md) · [Español](../es/glossary.md) · [Português (Brasil)](../pt-BR/glossary.md) · [日本語](../ja/glossary.md) · [Français](../fr/glossary.md) · [Русский](../ru/glossary.md) · [Deutsch](../de/glossary.md) · [한국어](../ko/glossary.md) · [Bahasa Indonesia](../id/glossary.md) · **Türkçe** · [Tiếng Việt](../vi/glossary.md)

<!-- /languages -->

url.vet'te ve belgelerinde kullanılan kelimelerin kısa ve sade açıklamaları; İngilizce adlarına göre A'dan Z'ye sıralanmıştır.

## A

**Admin page (yönetici sayfası)**: `/admin` adresindeki, url.vet'i işleten kişinin son kontrolleri, hataları ve bildirimleri görebildiği özel sayfa. Parola ister.

**Analyzer (analiz bölümü)**: url.vet'in bir bağlantı üzerindeki tüm kontrolleri çalıştıran ve sonuçları toplayan bölümü.

**API**: bir programın başka bir programı kullanma yolu. url.vet web sitesi bağlantıları kontrol etmek için url.vet'in API'sini kullanır; kendi programlarınız da kullanabilir. Bkz. [API başvurusu](api.md).

**AGPL-3.0**: url.vet'in lisansı. url.vet'i ücretsiz kullanabilir, değiştirebilir ve paylaşabilirsiniz. Değiştirilmiş bir sürümü başkalarına hizmet olarak sunarsanız değişikliklerinizi onlarla paylaşmanız gerekir.

## B

**Backend**: url.vet'in sunucuda çalışan ve işi yapan bölümü. Onu doğrudan görmezsiniz.

**Brand mismatch (marka uyuşmazlığı)**: bir sayfanın başlığında bir şirketin adı geçtiği halde alan adının o şirkete ait olmaması. Örneğin `my-shop-site.com` adresinde "PayPal Login" başlıklı bir sayfa.

## C

**Cache (önbellek)**: kısa süreli hafıza. url.vet tamamlanmış sonuçları 24 saat tutar; böylece aynı bağlantıyı yeniden kontrol ettiğinizde sonuç anında gelir. *Cache hit*, sonucun zaten orada olduğu anlamına gelir. *Cache miss*, url.vet'in bağlantıyı kontrol etmesi gerektiği anlamına gelir.

**Caddy**: bir web sitesine gelen ziyaretçileri karşılayan ve onlara güvenli bir `https://` bağlantısı veren bir program.

**Certificate (TLS veya SSL sertifikası)**: bir web sitesinin dijital kimlik kartı. Tarayıcınızdaki asma kilidi mümkün kılar. Sertifikası olması bir sitenin dürüst olduğunu kanıtlamaz, çünkü dolandırıcılar da sertifika alabilir.

**Certificate Transparency (sertifika şeffaflığı, CT log)**: tüm sertifikaların herkese açık bir kaydı. Bu kayıtta olmayan bir sertifika biraz olağandışıdır.

**Combo-squatting**: sahte bir alan adını gerçek gibi göstermek için bir marka adına kelimeler eklemek, örneğin `paypal-login.com`. url.vet bu şekilde kullanılan 500'den fazla marka adını arar.

**Container (konteyner)**: bir programı ve ihtiyaç duyduğu her şeyi içinde tutan kapalı bir kutu. url.vet bunlardan dördünün içinde çalışır. Bkz. *Docker*.

**CORS**: hangi web sitelerinin bir API'yi kullanabileceğine dair bir tarayıcı kuralı. Kendi web siteniz izinli değilse kontrolleri başarısız olur. Bkz. [ilgili ayar](configuration.md#genel).

## D

**DNS**: internetin telefon rehberi. `example.com` gibi bir adı bilgisayarların kullandığı numaraya çevirir.

**DNSSEC**: DNS kayıtları üzerinde, kimsenin onları değiştirmediğini kanıtlayan dijital bir imza. Olması iyi bir işarettir. Olmaması bir anlam taşımaz, çünkü dürüst sitelerin çoğunda yoktur.

**Docker**: başka programları konteynerlerde çalıştıran ücretsiz bir program; böylece her parçayı kendiniz kurmanız gerekmez.

**Domain (alan adı)**: bir web sitesinin adı, örneğin `example.com`.

**Domain age (alan adı yaşı)**: bir alan adının ne kadar süre önce kaydedildiği. Kimlik avı siteleri genellikle yalnızca birkaç günlük veya haftalıktır. 90 günden az olması uyarı işaretidir, bir yıldan fazla olması iyi işarettir.

## E

**Endpoint (uç nokta)**: bir API'nin tek bir iş yapan bir web adresi. `/api/v1/analyze` bir bağlantıyı kontrol eder.

**Entropy (entropi)**: bir metnin ne kadar rastgele göründüğü. `xq2k9f.net`, `sunflower.net` adresinden daha rastgele görünür. Suçlular alan adlarını çoğu zaman bir bilgisayara uydurtur.

**Environment variable (ortam değişkeni)**: ayarın başka bir adı. url.vet bunları `.env` adlı dosyalardan okur. Bkz. [Ayarlar](configuration.md).

**eTLD+1**: bkz. *Registrable domain*.

## F

**False positive (yanlış alarm)**: url.vet'in dürüst bir siteyi, çoğu zaman yeni olduğu için, Şüpheli (Suspicious) veya Riskli (Risky) olarak işaretlemesi.

**Final URL (son URL)**: tüm yönlendirmelerden sonra vardığınız adres.

**Firewall (güvenlik duvarı)**: bir bilgisayara hangi bağlantıların ulaşabileceğine karar veren bir bekçi.

## G

**Goroutine**: Go ile yazılmış bir programın içindeki küçük bir görev. Birçoğu aynı anda çalışabilir. url.vet 21 kontrolünün her biri için bir tane kullanır.

## H

**Hash**: bir metnin karıştırılmış hali. Aynı metin her zaman aynı hash'i verir, ama hash'i yeniden metne çeviremezsiniz. url.vet yönetici parolasının kendisini değil, hash'ini saklar.

**Headless Chrome (penceresiz Chrome)**: penceresi olmayan bir Chrome tarayıcısı. url.vet bir sayfanın görüntüsünü almak için onu kullanır; böylece sayfayı kendiniz açmak zorunda kalmazsınız.

**Homograph attack (benzer harf saldırısı)**: bir adı taklit etmek için aynı görünen harfler kullanmak. `аpple.com` adresinde ilk harf Rusça `а` harfidir, yani farklı bir web sitesidir.

**Hosting platform (barındırma platformu)**: GitHub Pages, Vercel veya Weebly gibi, herkesin web sitesi kurabildiği bir hizmet. Oradaki her sitenin `someone.github.io` gibi kendi adı vardır. url.vet onu platformun iyi adına göre değil, kendi başına değerlendirir.

**HSTS**: bir web sitesinin tarayıcılara her zaman güvenli bağlantı kullanmalarını söyleme yolu. Olması küçük bir iyi işarettir.

## I

**iframe**: başka bir sayfanın içinde gösterilen sayfa. *Gizli* olanı, siz fark etmeden tıklamaları çalmak veya zararlı bir şey yüklemek için kullanılabilir.

**IP address (IP adresi)**: internetteki bir bağlantıyı tanımlayan numara, örneğin `93.184.216.34`. Dürüst web siteleri ad kullanır; bu yüzden yalnızca numaradan oluşan bir bağlantı uyarı işaretidir.

## L

**Localhost**: "bu bilgisayar". `http://localhost:3000`, kullandığınız bilgisayarda çalışan bir web sitesini açar ve başka kimse onu açamaz.

**Logs (loglar)**: bir programın çalışırken yazdığı mesajlar. Neyin ters gittiğini bulmanıza yardım eder.

**LRU (least recently used, en uzun süredir kullanılmayan)**: dolu bir önbellek için bir kural. En uzun süredir kullanılmayan şey ilk olarak silinir.

## M

**MX record (MX kaydı)**: bir alan adının e-postayı nerede aldığını söyler. Bu kaydı olmayan bir alan adı e-posta alamaz; gerçek bir şirket için bu biraz olağandışıdır.

**Middleware**: her istekten önce veya sonra çalışan kod; örneğin istekleri saymak veya parolayı kontrol etmek için.

## N

**NS record (NS kaydı)**: bir alan adının DNS kayıtlarını hangi sunucuların tuttuğunu söyler. Yoksa alan adı bozuktur, süresi dolmuştur veya kullanılmıyordur.

**Normalize (düzenlemek)**: aynı adresin her zaman aynı şekilde yazılması için bir bağlantıyı düzene sokmak. `Example.com`, `https://example.com` olur.

## O

**OpenPhish**: bir kimlik avı bağlantıları listesi. Ücretsiz sürümü yalnızca kişisel veya akademik araştırma içindir; bu yüzden siz açmadıkça kapalıdır.

## P

**Phishing (kimlik avı)**: genellikle sahte bir web sitesiyle insanları kandırıp parolalarını, kart numaralarını veya başka özel bilgilerini almak.

**PhishTank**: gönüllülerin bildirdiği ve kontrol ettiği kimlik avı bağlantılarının herkese açık listesi. url.vet onu 6 saatte bir indirir.

**Port**: bir bilgisayardaki numaralı bir kapı. Her program kendi kapısını kullanır. url.vet'in web sitesi 3000, backend'i 8080 portunu kullanır.

**Proxy**: ziyaretçilerle sunucu arasında duran ve mesajları ileten bir program. Caddy gibi bir *ters proxy* (reverse proxy), bir web sitesinin giriş kapısıdır.

**Punycode**: `ü` gibi harfler içeren adları yalnızca sade harflerle yazmanın bir yolu. `münchen.de`, `xn--mnchen-3ya.de` olur. Yararlıdır, ama sahte bir adı da gizleyebilir.

## R

**Rank (popülerlik sırası)**: Tranco'nun en çok ziyaret edilen bir milyon site listesine göre bir web sitesinin ne kadar popüler olduğu.

**Rate limit (istek sınırı)**: bir ziyaretçinin belirli bir sürede kaç istek yapabileceği. url.vet'te dakikada 20'dir.

**RDAP**: bir alan adının ne zaman ve hangi şirkete kaydedildiğini öğrenmenin modern yolu. Alan adının RDAP kaydı yoksa url.vet *WHOIS* kullanır.

**Reason (neden)**: sonuçta, url.vet'in bulduğu bir şeyi açıklayan tek bir cümle. İyi, kötü veya nötr olabilir.

**Redirect (yönlendirme)**: bir adresin sizi başka bir adrese göndermesi. *Yönlendirme zinciri*, yoldaki tüm durakların listesidir.

**Registrable domain (kaydedilebilir alan adı)**: adresin, birinin kaydettiği ve sahip olduğu bölümü. `mail.google.co.uk` adresinde bu `google.co.uk` olur. Geliştiriciler buna *eTLD+1* de der.

**Repository (repo, kod deposu)**: bir projenin kodunu ve geçmişini tutan klasör.

**Risk score (risk puanı)**: tüm uyarı işaretlerinin toplamı; 0 ile 100 arasındadır.

## S

**Safe Browsing**: Google'ın tehlikeli web siteleri listesi. url.vet, ücretsiz bir anahtar eklerseniz bunu kullanabilir; yalnızca ticari olmayan kullanım içindir. Google bağlantının kendisini değil, yalnızca kısa, karıştırılmış bir parçasını alır. Google, yanıtının gösterildiği her yerde "Advisory provided by Google" metninin yer almasını şart koşar.

**Score (puan)**: 0 ile 100 arasında bir sayı. Yüksek olan daha güvenlidir. Bkz. [nasıl hesaplandığı](architecture.md#puan-nasıl-hesaplanır).

**Self-hosting (kendi sunucunuzda barındırma)**: bir hizmetin kendi kopyanızı kendi bilgisayarınızda veya sunucunuzda çalıştırmak.

**Short link (kısa bağlantı)**: sizi daha uzun bir adrese gönderen kısa bir adres, örneğin `bit.ly/abc`. Nereye gittiğini göremezsiniz; bu yüzden url.vet onu izler ve gerçek sayfayı kontrol eder.

**Signal (işaret)**: url.vet'in baktığı tek bir şey, örneğin "bu alan adı 3 günlük". 39 tane vardır.

**SSRF (server-side request forgery, sunucu taraflı istek sahteciliği)**: bir sunucuyu kandırıp kendi ağının içindeki özel adresleri açtırmak. [url.vet bunu nasıl önler](security.md#ssrf-koruması).

**Subdomain (alt alan adı)**: alan adının önündeki ad. `mail.example.com` adresinde bu `mail` olur.

## T

**Task (görev)**: 21 kontrolden birinin koddaki adı.

**Threat list (tehdit listesi, threat feed)**: daha önce tehlikeli olarak bildirilmiş bağlantıların listesi.

**TLD (üst düzey alan adı)**: bir alan adının uzantısı, örneğin `.com` veya `.org`. `.gov` gibi bazıları yalnızca belirli kurumlara verilir; bu yüzden güvenilirdir. Bazıları ise ucuzdur ve dolandırıcılar arasında yaygındır.

**TLS**: bir bağlantıyı gizli kılan teknoloji. `https` içindeki "s" budur.

**Token**: geçici bir geçiş izni. Yönetici olarak giriş yaptığınızda 24 saat geçerli bir tane alırsınız.

**Trust score (güven puanı)**: tüm iyi işaretlerin toplamı; 0 ile 100 arasındadır.

**Typosquatting**: ünlü bir adın yanlış yazılmış halini, örneğin `paypa1.com`, kimsenin fark etmeyeceğini umarak kaydetmek.

## U

**URL**: `https://example.com/page` gibi bir web adresi. Günlük dilde bağlantı.

**URL shortener (bağlantı kısaltma hizmeti)**: kısa bağlantılar oluşturan bir hizmet. url.vet 2.000'den fazlasını tanır.

**URLhaus**: zararlı programlar yayan bağlantıların listesi. Anahtar, kâr amacı gütmeyen kullanım için ücretsizdir.

## V

**Valkey**: url.vet'in önbellek olarak kullandığı program. Redis ile aynı şekilde çalışır.

**Verdict (karar)**: url.vet'in bir bağlantı hakkındaki yanıtı:

| Puan | Karar |
|---|---|
| 65 - 100 | **Güvenli (Safe)** |
| 30 - 64 | **Şüpheli (Suspicious)** |
| 0 - 29 | **Riskli (Risky)** |

**Volume**: Docker'ın yönettiği bir depolama alanı. Bir konteyner değiştirildiğinde içindekiler kalır.

## W

**Web Risk**: Google'ın işletmeler için tehlikeli web siteleri listesi. Faturalandırma hesabı gerektirir. Safe Browsing'den farklı olarak Google bağlantının tamamını alır.

**WHOIS**: bir alan adının ne zaman kaydedildiğini öğrenmenin eski yolu. Bkz. *RDAP*.

<!-- translated from docs/glossary.md b9f4b4cd9c8a -->
