# Bakım

<!-- languages -->

[English](../maintenance.md) · [中文](../zh/maintenance.md) · [Español](../es/maintenance.md) · [Português (Brasil)](../pt-BR/maintenance.md) · [日本語](../ja/maintenance.md) · [Français](../fr/maintenance.md) · [Русский](../ru/maintenance.md) · [Deutsch](../de/maintenance.md) · [한국어](../ko/maintenance.md) · [Bahasa Indonesia](../id/maintenance.md) · **Türkçe** · [Tiếng Việt](../vi/maintenance.md)

<!-- /languages -->

Bu sayfa, url.vet kopyanızı sağlıklı tutan işleri anlatır: yedekleme, güncellemeler, loglar ve eski sonuçları temizleme.

url.vet çoğunlukla kendi başının çaresine bakar. Bu sayfadan yalnızca bir şey yapacaksanız [yedek alın](#yedekleme-ve-geri-yükleme).

| İş | Ne sıklıkla |
|---|---|
| [Yedek alın](#yedekleme-ve-geri-yükleme) | Her hafta ve büyük güncellemelerden önce |
| [url.vet'i güncelleyin](#güncellemeler) | Yeni bir sürüm çıktığında |
| [Eski logları silin](#eski-logları-silme) | Bir kez ayarlayın ve unutun |
| [Popüler siteler listesini yenileyin](#alan-adı-sıralama-listesi) | Birkaç ayda bir |

Komutları sunucunuzdaki `urlvet` klasöründen çalıştırın.

---

## Yedekleme ve geri yükleme

### Neler yedeklenmeli

| Ne | Nerede | Yedeklenmeli mi? |
|---|---|---|
| Ayarlarınız | `server/.env`, `docker/prod/.env`, `web/website/.env` | **Evet.** Kopyayı gizli tutun, çünkü parolalarınızı içerir |
| Kullanıcılardan gelen bildirimler, loglar ve tehdit listeleri | `prod_backend_data` adlı bir Docker volume'ü | **Evet.** Bildirimler kaybolursa geri getirilemez |
| Kaydedilmiş sonuçlar | `prod_valkey_data` adlı bir Docker volume'ü | Hayır. İnsanlar bağlantıları kontrol ettikçe yeniden oluşur |

*Docker volume'ü*, Docker'ın sizin için yönettiği bir depolama alanıdır.

### Yedek alma

Önce volume'ün adını kontrol edin:

```bash
docker volume ls
```

`prod_backend_data` adını arayın. Sizinki farklıysa aşağıdaki komutlarda kendi adınızı kullanın. Bu önemlidir: ad yanlışsa Docker hata göstermez. Sessizce boş bir volume oluşturur ve onu yedekler.

Sonra her şeyi tek bir dosyaya kaydedin:

```bash
docker run --rm \
  -v prod_backend_data:/data:ro \
  -v "$PWD":/backup \
  alpine tar czf /backup/urlvet-data-$(date +%Y%m%d).tar.gz -C /data .
```

Bu, bulunduğunuz klasörde `urlvet-data-20260131.tar.gz` gibi bir dosya oluşturur. Boş olmadığını kontrol edin:

```bash
tar tzf urlvet-data-$(date +%Y%m%d).tar.gz | head
```

`./feeds/` gibi adlar ve biri bildirim gönderdiyse `./reports.jsonl` görmelisiniz. Dosyayı başka bir bilgisayara kopyalayın: aynı sunucudaki bir yedek, sunucu bozulursa işe yaramaz.

### Yedeği geri yükleme

Bu, mevcut dosyaları yedekteki dosyalarla değiştirir. `YYYYMMDD` yerine yedeğinizin tarihini yazın:

```bash
docker stop urlvet-backend
docker run --rm \
  -v prod_backend_data:/data \
  -v "$PWD":/backup:ro \
  alpine tar xzf /backup/urlvet-data-YYYYMMDD.tar.gz -C /data
docker start urlvet-backend
```

---

## Güncellemeler

```bash
git pull
make start
```

Nelere bakmanız gerektiği için önce [Sunucuya kurma: Güncellemeler](deployment.md#6-güncellemeler) bölümünü okuyun.

Sayfa önizlemelerini alan Chrome tarayıcısı ayrıca güncellenir. Ara sıra güncelleyin, çünkü yeni sürümler güvenlik sorunlarını giderir:

```bash
docker pull chromedp/headless-shell:latest
docker compose -f docker/prod/docker-compose.prod.yml up -d chrome
```

---

## Önbellek yönetimi

*Önbellek*, url.vet'in son sonuçları hatırladığı yerdir; böylece aynı bağlantıyı iki kez kontrol ettiğinizde sonuç anında gelir. Zamanla kendiliğinden boşalır. url.vet'in tespit yöntemini değiştirdiyseniz ve farkı hemen görmek istiyorsanız kendiniz temizleyin.

### Kolay yol

Web sitenizde `/admin` sayfasını açın, giriş yapın ve **Cache** (önbellek) sekmesine gidin. Tek bir sonucu veya hepsini silebilirsiniz. Silmek güvenlidir: url.vet bağlantıları yeniden kontrol eder, o kadar.

### Komut satırından

Bunun için `jq` adlı küçük bir araç gerekir (`sudo apt install jq`). Önce kendi yönetici parolanızla giriş yapın:

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" \
  -d '{"password":"your-password"}' | jq -r '.token')
```

Sonra her şeyi silin:

```bash
curl -X DELETE http://localhost:8080/api/v1/admin/cache \
  -H "Authorization: Bearer $TOKEN"
```

Ya da yalnızca tek bir bağlantının sonucunu:

```bash
curl -X DELETE "http://localhost:8080/api/v1/admin/cache/analyze_result:https://example.com" \
  -H "Authorization: Bearer $TOKEN"
```

### Neler ne kadar süre hatırlanır

| Ne | Ne kadar süre | Önbellekteki adı |
|---|---|---|
| Tamamlanmış sonuç | 24 saat | `analyze_result:` |
| Alan adı kaydı (yaş, kayıt şirketi) | 24 saat | `whois_lookup:` |
| Güvenlik sertifikası | 24 saat | `tls_combined:` |
| Popülerlik sırası | 24 saat | `domain_rank:` |
| Sayfa içeriği | 3 saat | `content_check:` |
| Yönlendirmeler ve sayfa durumu | 3 saat | `http_combined:` |
| DNS kayıtları | 3 saat | `dns_validity:` |
| IP adresleri | 3 saat | `ip_resolution:` |
| PhishTank'in yanıtı (yalnızca listesi yüklenmemişken sorulur) | 3 saat | `phishtank:` |
| Google Safe Browsing | 1 saat | `safe_browsing:` |
| Google Web Risk | 1 saat | `webrisk:` |

Geliştiriciler bu süreleri `server/internal/constants/ttls.go` dosyasında değiştirebilir.

### Önbelleğin içine bakma

Geliştiriciler için. Bu, önbelleğin kendi komut satırını açar:

```bash
docker exec -it urlvet-valkey redis-cli
```

```
SCAN 0 MATCH analyze_result:* COUNT 100      kaydedilmiş sonuçları bul
TTL "analyze_result:https://example.com"     unutulmasına kaç saniye kaldı
DEL "analyze_result:https://example.com"     sil
INFO memory                                  ne kadar bellek kullanılıyor
```

---

## Log yönetimi

Loglar, url.vet'in çalışırken yazdığı mesajlardır. Neyin ters gittiğini bulmanıza yardım eder. İnsanların gizliliğini korumak için IP adresleri ve bağlantıların tamamı loglara yazılmaz.

### Logları görme

```bash
make logs          # çıkmak için Ctrl+C tuşlarına basın
```

### Log dosyaları

`server/.env` dosyasında `LOG_DIR=data/logs` ayarlıysa url.vet ayrıca her gün için bir log dosyası kaydeder. Bugünkünü okumak için:

```bash
docker exec urlvet-backend sh -c 'cat data/logs/$(date -u +%Y-%m/%d).log'
```

Hepsini bulunduğunuz klasöre kopyalamak için:

```bash
docker cp urlvet-backend:/app/data/logs ./urlvet-logs
```

Sunucuda tam olarak `data/logs` kullanın. Başka bir yere kaydedilen dosyalar bir sonraki güncellemede kaybolur. Geliştirme sürümü `LOG_DIR=logs` kullanabilir; bu, dosyaları `server/logs/` klasörüne kaydeder.

### Eski logları silme

url.vet log dosyalarını hiçbir zaman silmez; bu yüzden dosyalar yavaş yavaş diski doldurur. Bu komut 30 günden eski dosyaları siler:

```bash
docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Bunu her gece saat 3:00'te yapmak için `crontab -e` komutunu çalıştırın ve sona şu satırı ekleyin:

```cron
0 3 * * * docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Docker da mesajların kendi kopyasını tutar ve o da büyür. Bunu [Docker'ın log ayarlarıyla](https://docs.docker.com/engine/logging/configure/) sınırlayabilirsiniz.

---

## Her şey çalışıyor mu?

```bash
# Backend yanıt veriyor mu? {"status":"ok"} görmelisiniz
curl http://localhost:8080/health

# Dört parçanın hepsi çalışıyor mu?
docker compose -f docker/prod/docker-compose.prod.yml ps

# Ne kadar bellek ve işlemci zamanı kullanıyorlar?
docker stats --no-stream
```

---

## Veri dosyalarını güncelleme

url.vet, kararını kısmen bağlantıları listelerle karşılaştırarak verir.

### Tehdit listeleri

Bunlar, bilinen kimlik avı ve zararlı yazılım bağlantılarının listeleridir. **Kendi kendilerini güncellerler**, yani bir şey yapmanız gerekmez. En son ne zaman güncellendiklerini görmek için:

```bash
docker logs urlvet-backend 2>&1 | grep "threat feed"
```

Bir indirme başarısız olursa url.vet son kopyayı kullanmaya devam eder ve 30 dakika sonra yeniden dener. Yeni bir indirmeyi zorlamak için listenin dosyasını silip yeniden başlatın; örneğin URLhaus için:

```bash
docker exec urlvet-backend rm data/feeds/urlhaus.txt
docker restart urlvet-backend
```

Bunu PhishTank için tekrar tekrar yapmayın. Anahtar olmadan günde yalnızca birkaç indirmeye izin verir.

### Alan adı sıralama listesi

Bu, [Tranco](https://tranco-list.eu) kaynaklı, en popüler bir milyon web sitesinin listesidir. Popüler sitelerin kimlik avı sitesi olma olasılığı daha düşüktür. En son listeyi almak için:

```bash
make update-ranks
make start-b
```

İlk komut listeyi indirip kontrol eder. İkincisi backend'i bu listeyle yeniden derler. Eski sıralar önbellekte bir güne kadar kalabilir.

### Marka listesi

Bu ve sonraki bölüm geliştiriciler içindir.

Marka listesi, url.vet'in bilinen bir şirketmiş gibi davranan sayfaları fark etmesine yardım eder. 500'den fazla marka içerir ve `server/internal/constants/brands.go` dosyasındadır. Değiştirdikten sonra `make start-b` ile yeniden derleyin; geliştirme sürümü kendiliğinden yeniden yüklenir.

Her markanın şunları olabilir:

- `TitleKeywords`: nerede geçerse geçsin, sayfanın o marka olduğunu iddia ettiği anlamına gelen ifadeler ("paypal", "banco santander", "vodafone login")
- `Names`: sıradan sitelerin de kullandığı kısa adlar ("vodafone", "amazon"). Yalnızca giriş veya ödeme isteyen sayfalarda ya da ücretsiz barındırmada sayılır. Bir markanın adı aynı zamanda günlük bir kelime, bir yer veya bir ürün türüyse `TitleKeywords` içine değil buraya koyun
- `OfficialDomains`: her ülkeye ait olanlar dahil, markanın ana alan adları. Biri eksikse gerçek site sahte gibi görünür. url.vet bu adları başka alan adlarının içinde de arar; bu yüzden yalnızca adı markanın *kendisi* olan alan adlarını yazın
- `AlsoOfficial`: markanın diğer alan adları, örneğin Google'ın `research.google` adresi. Markanın kendisine ait sayılırlar, ama url.vet adlarını başka yerlerde aramaz. Adı "research" gibi sıradan bir kelime olan alan adını buraya koyun
- `Platforms`: markanın herkesin yayın yapmasına izin verdiği yerler, örneğin Google'ın `blogspot.com` adresi. Oradaki bir sayfa markanın kendisine ait sayılmaz
- `ExactTitles`: markanın giriş sayfasına ait olan, ama daha uzun bir başlığın parçası olarak eşleştirilemeyecek kadar genel tam sayfa başlıkları ("Sign in to your account" Microsoft'a aittir)
- `TitlePatterns`: tanınabilir bir biçimi olan başlıklar için düzenli ifadeler ("<ad> :: Steam Profile")
- `OwnNames`: üyelerinin kendi alan adları olan gruplar için, örneğin `sparkasse-hannover.de`

Markalardaki değişiklikler zaten kaydedilmiş sayfa içeriğine uygulanır, ama tamamlanmış bir sonuç, siz temizlemedikçe 24 saate kadar aynı kalır.

Yanlış yazılmış adların aranması (typosquatting) ise sıralama listesindeki en popüler 5.000 siteyi kullanır.

### Barındırma, kısaltma ve yükleme sitesi listeleri

Bunlar da `server/internal/constants/` klasöründedir:

- `trusted_hosting_platforms.go` ve `customer_site_hosts.go`: alt alan adları müşterilere ait olan hizmetler. Bir müşteri sitesi sağlayıcının sırasını veya yaşını devralmaz. Public Suffix List'te olmayan bir sağlayıcıyı buraya ekleyin; `ProviderSubdomains`, sağlayıcının kendi alt alan adlarının (`account.squarespace.com`) sağlayıcıya ait kalmasını sağlar. `IPHostnameServices` (o da `customer_site_hosts.go` dosyasında), bir IP adresinin yerine geçen adlardır (`1-2-3-4.sslip.io`, cPanel'in `cprapid.com` adresi); çıplak IP gibi puanlanır
- `provider_service_hosts.go`: bir sağlayıcının bu soneklerdeki kendi uç noktaları
- `user_upload_hosts.go`: herkesin dosya yükleyebildiği yerler
- `url_shorteners.go`: kısa bağlantı hizmetleri; yalnızca bazı yolları yönlendiren siteler için `ShortLinkPaths` (e-posta tıklama takibi, Flowcode QR kodları); her kullanıcıya bir yol altında sayfa veren hizmetler (`linktr.ee/someone`) için `UserPageHosts`; bu sayfalar hizmetin sırasını devralmaz

Bu listelerde eksik olan sağlayıcıları bulmak için bir kimlik avı akışını ilk 1 milyonluk sıralama listesiyle eşleştirin ve akışta çok sayıda farklı alt alan adı veya çok sayıda kısa rastgele yol bulunan sıralamalı alan adlarını arayın.

<!-- translated from docs/maintenance.md 4b1fcdfd6f2e -->
