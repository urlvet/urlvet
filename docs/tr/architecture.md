# url.vet nasıl çalışır

<!-- languages -->

[English](../architecture.md) · [中文](../zh/architecture.md) · [Español](../es/architecture.md) · [Português (Brasil)](../pt-BR/architecture.md) · [日本語](../ja/architecture.md) · [Français](../fr/architecture.md) · [Русский](../ru/architecture.md) · [Deutsch](../de/architecture.md) · [한국어](../ko/architecture.md) · [Bahasa Indonesia](../id/architecture.md) · **Türkçe** · [Tiếng Việt](../vi/architecture.md)

<!-- /languages -->

Bu sayfa, bir bağlantıyı kontrol ettiğinizde neler olduğunu, url.vet'in neler aradığını ve nasıl karar verdiğini anlatır. İlk yarısı herkes içindir. [Geliştiriciler için](#geliştiriciler-için) bölümü kodu anlatır.

Bilmediğiniz bir kelimeyle karşılaşırsanız [sözlüğe](glossary.md) bakın.

## Kısaca

url.vet'e bir bağlantı verirsiniz. Sayfayı sizin yerinize ziyaret eder, aynı anda 21 kontrol yapar ve bulduklarını toplar. Sonra size şunları verir:

- 0 ile 100 arasında bir **puan**; yüksek puan daha güvenlidir
- bir **karar**: Güvenli (Safe), Şüpheli (Suspicious) veya Riskli (Risky)
- **nedenler**, sade bir İngilizceyle

Kararı veren bir yapay zekâ yoktur. Her puan, insanların okuyabileceği bir kuraldan gelir.

## Parçalar

![url.vet mimarisi](../../assets/tr/architecture.png)

url.vet dört parçadan oluşur. Her biri kendi *konteynerinde*, yani programları birbirinden ayıran kapalı bir kutuda çalışır:

| Parça | Docker'daki adı | Ne yapar |
|---|---|---|
| Web sitesi | `urlvet-web` | Tarayıcınızda gördüğünüz sayfalar |
| Backend | `urlvet-backend` | Beyin. Kontrolleri çalıştırır ve puanı hesaplar |
| Chrome | `urlvet-chrome` | Penceresiz bir tarayıcı. Sonucun yanında gördüğünüz sayfa görüntüsünü alır |
| Önbellek | `urlvet-valkey` | Kısa süreli hafıza. Sonuçları 24 saat tutar; böylece aynı bağlantıyı yeniden kontrol ettiğinizde sonuç anında gelir |

Tarayıcınız web sitesini yükler, web sitesi de backend ile konuşur. [Chrome eklentisi](chrome-extension.md) ve başka programlar da backend ile konuşabilir.

**İnternete yalnızca backend erişebilir.** Chrome tehlikeli olabilecek sayfalar açtığı için kapalı tutulur: yüklediği her şey backend'deki bir filtreden geçer. Bkz. [Güvenlik](security.md#ssrf-koruması).

Backend, kontrollerini yapmak için şunlarla iletişim kurar:

- kontrol ettiğiniz web sitesi
- `example.com` gibi adları adreslere çeviren DNS sunucuları
- bir alan adının ne zaman kaydedildiğini söyleyen kayıt bilgileri (RDAP ve WHOIS)
- bilinen kötü bağlantıların listeleri. Bunlar önceden indirilir; böylece sahipleri hangi bağlantıları kontrol ettiğinizi öğrenmez
- Google; yalnızca sunucuyu işleten kişi bunu açtıysa. [Google'ın ne gördüğü](configuration.md#tehdit-listeleri-yine-serverenv) hizmete göre değişir

## Bir bağlantıyı kontrol ettiğinizde neler olur

![url.vet tarama akışı](../../assets/tr/pipeline.png)

1. **Bağlantı düzenlenir.** `example.com` yazdıysanız `https://example.com` olur.
2. **Önbelleğe bakılır.** Biri bu bağlantıyı son 24 saat içinde kontrol ettiyse o sonucu hemen alırsınız.
3. **Kısa bağlantılar izlenir.** `bit.ly/abc` gibi bir bağlantı nereye gittiği hakkında hiçbir şey söylemez. url.vet onu en fazla 10 adım izler ve sondaki sayfayı kontrol eder. Sonunu bulamazsa karar Şüpheli'den daha iyi olamaz.
4. **21 kontrol aynı anda çalışır.** 15 saniyeleri vardır. Biri çok yavaşsa sonuç hangisinin eksik olduğunu söyler.
5. **Yanlış alarmlar kaldırılır.** Bazı şeyler tuhaf görünür ama tanınmış sitelerde normaldir.
6. **Puan ve karar hesaplanır.**
7. **Bağlantı başka bir yere gidiyorsa izlenir.** Bazı bağlantılar sizi başka bir web sitesine yollar. Önemli olan sonunda nereye vardığınızdır; bu yüzden url.vet o sayfayı da kontrol eder. Baştaki ünlü bir web sitesi, sondaki kötü bir sayfayı güvenli gösteremez.
8. **Sonuç 24 saatliğine kaydedilir**; önemli bir kontrol başarısız olmadıysa.
9. **Sonuç size gösterilir.** Sayfanın görüntüsü ayrıca hazırlanır ve biraz sonra görünebilir.

## Puan nasıl hesaplanır

Her kontrol **güven puanı** (iyi işaretler) veya **risk puanı** (uyarı işaretleri) ekleyebilir. Her toplam 0 ile 100 arasındadır.

### Puan formülü

```
score = 50 + (trust − risk) ÷ 2
```

url.vet'in hakkında hiçbir şey bilmediği bir bağlantı tam ortadan, 50 alır. İyi işaretler puanı yukarı, uyarı işaretleri aşağı çeker.

| Puan | Karar | Anlamı |
|---|---|---|
| 65 - 100 | **Güvenli (Safe)** | Endişe verici bir şey bulunmadı ve iyi işaretler var |
| 30 - 64 | **Şüpheli (Suspicious)** | Dikkatli olun. Ters giden bir şey var ya da çok az şey biliniyor |
| 0 - 29 | **Riskli (Risky)** | Güçlü uyarı işaretleri var. Hiçbir bilgi girmeyin |

**Bir örnek.** Bir sitenin 80 güven puanı ve 10 risk puanı var. Puanı 50 + (80 − 10) ÷ 2 = 85 olur, yani Güvenli'dir.

**Web sitesi ne kadar güvenilir olursa olsun iki şey asla Güvenli olamaz:**

- **GitHub veya Google Drive gibi herkesin dosya yükleyebildiği bir siteden program indirme.** Site güvenilirdir, ama dosyayı yükleyen kişi olmayabilir
- **izlenemeyen bir kısa bağlantı**, çünkü nereye gittiğini kimse bilmez

Bunların puanı 64'te kalır.

## url.vet neleri kontrol eder

21 kontrol, yedi grupta 39 işaret arar.

**Bağlantının kendisi** (8 işaret). Bunlar internet bağlantısı gerektirmez.

1. Ad yerine çıplak bir numara (IP adresi) kullanıyor
2. *Punycode* kullanıyor; bu, yabancı harfleri yazmanın bir yoludur ve sahte bir adı gizleyebilir
3. Kısa bir bağlantı. Bu durumda onun yerine vardığı sayfa kontrol edilir
4. Çok uzun, 150 karakterin üzerinde
5. Çok parçalı, 6 klasörden daha derin
6. Kimlik avı bağlantılarında sık geçen `login`, `verify`, `secure` veya `update` gibi kelimeler içeriyor
7. `login.bank.secure.example.com` örneğinde olduğu gibi, alan adından önce çok fazla parça var
8. `аpple.com` adresindeki Rusça `а` gibi, normal harflere benzeyen yabancı harfler içeriyor

Tanınmış sitelerde 4. ve 5. işaretler aleyhte sayılmaz.

**İletişim** (4 işaret)

9. Varmadan önce birçok adres arasında sekiyor
10. Sonunda farklı bir web sitesine varıyor. Tanınmış bir site sizi başka bir tanınmış siteye veya kendi sitelerinden birine gönderiyorsa bu sayılmaz
11. Site güvenli iletişimde ısrar ediyor (HSTS)
12. Sayfa düzgün yükleniyor veya hata gösteriyor

**Alan adının adres kayıtları, DNS** (3 işaret)

13. Alan adının çalışan ad sunucuları var
14. E-posta alabiliyor
15. Ad gerçek bir adrese gidiyor

**Güvenlik sertifikası** (2 işaret). Tarayıcınızdaki asma kilidin arkasındaki şey budur.

16. Bir sertifika var ve bu web sitesi için hazırlanmış
17. Geçerli, süresi dolmamış, bilinen bir kurumdan alınmış ve herkese açık olarak kayıtlı

**Alan adının geçmişi ve adı** (6 işaret)

18. En çok ziyaret edilen bir milyon sitenin listesine göre sitenin ne kadar popüler olduğu. Listede olmamak, yalnızca site yeniyse veya yaşı bilinmiyorsa aleyhine sayılır
19. Uzantı, örneğin `.gov` (güvenilir) veya dolandırıcıların çok kullandığı bir uzantı. Ücretsiz barındırma da burada sayılır: `someone.github.io` gibi bir sayfa GitHub'ın itibarına göre değil, kendi başına değerlendirilir
20. Alan adının kaç yaşında olduğu. 90 günden yeni olması uyarı işaretidir, çünkü kimlik avı siteleri genellikle yepyenidir. Bir yıldan eski olması iyi işarettir; 3 ve 5 yıldan sonra daha da iyidir. Bazı ülkeler bunu yayımlamaz; o zaman ne lehine ne aleyhine sayılır
21. Adres kayıtlarının dijital olarak imzalanıp imzalanmadığı (DNSSEC)
22. Adın bilgisayarın ürettiği rastgele harflere benzeyip benzemediği
23. Adın bilinen bir adı taklit edip etmediği: en çok ziyaret edilen 5.000 siteden birinin yanlış yazımı (`paypa1.com`) veya 500'den fazla marka adından birine eklenmiş kelimeler (`paypal-login.com`)

**Sayfa** (12 işaret)

24. Yeni veya bilinmeyen bir sitede giriş yapmanızı istiyor
25. Kart bilgilerinizi istiyor
26. Kişisel bilgilerinizi istiyor
27. Tıklamaları veya parolaları çalmak için kullanılabilecek gizli bir çerçevesi var
28. Görünmez izleme görselleri var
29. Başlığında, alan adının sahibi olmayan bir markanın adı geçiyor. url.vet bankalardan kargo şirketlerine kadar 500'den fazla marka tanır
30. Bir form, yazdıklarınızı farklı bir web sitesine gönderiyor
31. Güvenli olmayan bir bağlantıda parola istiyor
32. Bir betik sizi başka bir web sitesine gönderiyor
33. Barındırma şirketi sayfanın yerine bir uyarı koymuş
34. Sayfa, WordPress'in kendi klasörlerinden birinde duruyor; suçlular ele geçirdikleri sitelerde sayfaları oraya gizler
35. Bir program indiriyor (`.exe`, `.msi`, `.apk`, `.dmg` vb.)

**Bilinen kötü bağlantı listeleri** (4 işaret)

36. Tam olarak bu bağlantı bildirilmiş. PhishTank'in listesi her zaman kullanılır; URLhaus ve OpenPhish açılabilir
37. Aynı sitedeki başka sayfalar bildirilmiş. Bu yalnızca sitenin tamamını tek bir kişi yönetiyorsa sayılır
38. Açıldıysa Google Safe Browsing veya Web Risk bu bağlantı için uyarıyor
39. Doğrudan sorulduğunda PhishTank bu bağlantıyı tanıyor. Bu yalnızca listesi yüklenene kadar olur

---

## Geliştiriciler için

### Kod nerede

```
server/                     backend, Go ile
├── cmd/urlvet/             programın başladığı yer
├── internal/
│   ├── analyzer/           kontrolleri çalıştırır ve sonucu puanlar
│   │   ├── analyze.go      adımların sırası, kısa bağlantılar, önbellek
│   │   ├── runner.go       kontrolleri aynı anda, süre sınırıyla çalıştırır
│   │   ├── tasks.go        21 kontrol
│   │   ├── exceptions.go   bilinen yanlış alarmlar, puanlamadan önce kaldırılır
│   │   ├── redirects.go    hangi hedeflerin izleneceği
│   │   └── result.go       puanlar, karar ve nedenler
│   ├── handler/            web adresleri (uç noktalar) ve döndürdükleri
│   │   ├── router.go       tüm uç noktaların listesi
│   │   └── middleware/     istek sınırı, yönetici girişi, metrikler, istek logu
│   ├── service/
│   │   ├── checks/         her kontrolün kodu ve güvenli bağlantılar
│   │   ├── screenshot/     sayfa önizlemeleri ve Chrome'un filtresi
│   │   ├── cache/          Valkey ile konuşur
│   │   ├── threatfeeds/    kötü bağlantı listeleri ve Google'ın hizmetleri
│   │   ├── typosquat/      benzer görünen adlar
│   │   ├── domaininfo/     alan adı yaşı ve kaydı
│   │   └── rank/           popülerlik
│   ├── constants/          markalar, kısa bağlantı hizmetleri, barındırma şirketleri, önbellek süreleri
│   ├── logger/             loglar, bağlantılar ve IP adresleri çıkarılmış halde
│   └── admintoken/         yönetici giriş token'ları
web/
├── website/                web sitesi, SvelteKit ile
└── chrome-extension/       Chrome eklentisi
docker/
├── dev/                    geliştirme sürümü
└── prod/                   normal sürüm
docs/                       bu sayfalar; diğer her dil için bir klasörle
```

### Bir tarama nasıl çalışır

- `GET /api/v1/analyze?url=…` isteği `handler/analyze.go` dosyasına gider; o da `analyzer.Analyze` işlevini çağırır.
- Her kontrol, kendi goroutine'inde çalışan bir *görevdir* (task). Görevler salt okunur bir `Input` paylaşır ve kilitle korunan bir `Output` içine yazar. Biri çökerse diğerleri devam eder.
- Taramanın tamamı için 15 saniye vardır. İzlenen bir hedefe kendi 12 saniyesi verilir ve en fazla iki hedef izlenir.
- Bir hedef izlendiğinde güven yalnızca bağlantının vardığı yerden gelir. Risk ise bağlantının kendisinden ve yoldaki duraklardan da gelir. Rapor bunları `redirected_from` ve `origin` içinde gösterir.
- `applyExceptions`, puanları veren ve nedenleri yazan `GenerateResult` işlevinden önce çalışır.
- Kararı değiştirebilecek bir kontrol başarısız olduysa sonuç önbelleğe alınmaz.

### İki sürüm

| | Geliştirme | Normal (üretim) |
|---|---|---|
| Başlatma | `make dev-start` | `make start` |
| Backend | Kodu düzenlediğinizde yeniden derlenir | Alpine Linux üzerinde tek bir derlenmiş program |
| Web sitesi | Vite, 5173 portunda | Caddy'nin 3000 portunda sunduğu hazır dosyalar |
| Önbellek portu 6379 | Kendi bilgisayarınıza açık | Kapalı |

Docker iki ağ kullanır. `urlvet-net` web sitesini, backend'i ve önbelleği birbirine bağlar. `urlvet-chrome-net` yalnızca Chrome ile backend'i bağlar ve internet erişimi yoktur.

İki sürümden birini çalıştırmak için [Kurulum](setup.md) sayfasına bakın. Bu seçimlerin nedenleri için [Tasarım kararları](design-decisions.md) sayfasına bakın.

<!-- translated from docs/architecture.md cf31c081ad68 -->
