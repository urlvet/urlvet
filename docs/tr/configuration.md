# Ayarlar

<!-- languages -->

[English](../configuration.md) · [中文](../zh/configuration.md) · [Español](../es/configuration.md) · [Português (Brasil)](../pt-BR/configuration.md) · [日本語](../ja/configuration.md) · [Français](../fr/configuration.md) · [Русский](../ru/configuration.md) · [Deutsch](../de/configuration.md) · [한국어](../ko/configuration.md) · [Bahasa Indonesia](../id/configuration.md) · **Türkçe** · [Tiếng Việt](../vi/configuration.md)

<!-- /languages -->

Bu sayfa, değiştirebileceğiniz her ayarı listeler. Çoğu kişiye bunların yalnızca birkaçı gerekir: [en önemli ayarlarla](#en-önemli-ayarlar) başlayın ve gerisine dokunmayın.

## Ayarlar nasıl çalışır

Ayarlar, `.env` adlı küçük metin dosyalarında tutulur. Her satırda bir ad, bir eşittir işareti ve bir değer vardır; `=` işaretinin çevresinde boşluk olmaz:

```
PORT=8080
```

Üç dosya vardır:

| Dosya | Ne için | Şunu kopyalayarak oluşturun |
|---|---|---|
| `server/.env` | Kontrolleri yapan backend | `server/.env.example` |
| `docker/prod/.env` | Önbellek parolası | `docker/prod/.env.sample` |
| `web/website/.env` | Web sitesi | `web/website/.env.sample` |

Geliştirme sürümü, `docker/prod/.env` yerine `docker/dev/.env` dosyasını kullanır.

**Bir ayarı değiştirdikten sonra `make start` komutunu çalıştırın.** Ayarlar url.vet derlenirken içine kopyalanır; bu yüzden yeniden başlatmak yetmez. Geliştirme sürümü için `make dev-restart` komutunu çalıştırın.

Bu dosyalarda gizli bilgiler vardır. Onları paylaşmayın ve hiçbir yere yüklemeyin.

## En önemli ayarlar

| Ayar | Dosya | Ne zaman gerekir |
|---|---|---|
| `ADMIN_JWT_SECRET` | `server/.env` | Her zaman. Backend onsuz başlamaz |
| `CACHE_PASSWORD` | `docker/prod/.env` | Her zaman |
| `ADMIN_PASSWORD_HASH` | `server/.env` | Yönetici sayfasını kullanmak için |
| `CORS_ALLOWED_ORIGINS` | `server/.env` | Kopyanızı internet üzerinden başkaları kullanıyorsa |
| `PUBLIC_BASE_URL` | `web/website/.env` | Kopyanızı internet üzerinden başkaları kullanıyorsa |

Rastgele bir gizli anahtar üretmek için `openssl rand -hex 32` komutunu çalıştırın.

## Backend (`server/.env`)

### Genel

| Ayar | Boş bırakırsanız | Ne yapar |
|---|---|---|
| `ENV` | Normal modda çalışır | `DEV`, daha ayrıntılı ve renkli loglar gösterir ve geliştiriciler için bir deneme sayfası ekler. Gerçek bir sunucuda `PROD` kullanın |
| `PORT` | `8080` | Backend'in dinlediği port. Docker bunu sizin yerinize ayarlar |
| `CORS_ALLOWED_ORIGINS` | Her web sitesine izin verilir | Backend'inizi hangi web sitelerinin kullanabileceği. Web sitenizin tam adresini yazın, örneğin `https://yourdomain.com`; sonuna `/` koymayın. Birden fazlaysa virgülle ayırın. Kendi web siteniz listede değilse kontrolleri başarısız olur |
| `CHROME_URL` | Aynı bilgisayardaki Chrome'u kullanır | Sayfa önizlemelerini alan Chrome'un bulunduğu yer. Docker bunu sizin yerinize ayarlar |
| `REPORTS_FILE` | `data/reports.jsonl` | İnsanların gönderdiği "bu sonuç yanlış" bildirimlerinin kaydedileceği yer |

### Yönetici sayfası

| Ayar | Boş bırakırsanız | Ne yapar |
|---|---|---|
| `ADMIN_JWT_SECRET` | **Backend başlamaz** | Yönetici oturumlarını güvende tutan rastgele bir gizli anahtar |
| `ADMIN_PASSWORD_HASH` | Kimse giriş yapamaz | Yönetici parolasının karıştırılmış hali. [Nasıl oluşturulacağına](security.md#kurulum) bakın. Çevresindeki tek tırnakları silmeyin |

### Loglar

| Ayar | Boş bırakırsanız | Ne yapar |
|---|---|---|
| `LOG_DIR` | Log dosyası kaydedilmez | Log dosyalarının klasörü; her gün için bir dosya. Sunucuda `data/logs` kullanın: başka yerdeki dosyalar bir sonraki güncellemede kaybolur |
| `LOG_TIMEZONE` | `UTC` | Log saatlerinin saat dilimi, örneğin `Asia/Kolkata` veya `America/New_York` |

### Önbellek

Önbellek son sonuçları hatırlar; böylece aynı bağlantıyı yeniden kontrol ettiğinizde sonuç anında gelir. Redis ile aynı şekilde çalışan Valkey adlı bir programı kullanır.

Docker kullanıyorsanız bunları göz ardı edebilirsiniz. Docker ilk ikisini, `docker/prod/.env` dosyasındaki parolayı kullanarak kendisi ayarlar.

| Ayar | Boş bırakırsanız | Ne yapar |
|---|---|---|
| `CACHE_ADDR` | `urlvet-valkey-dev:6379` | Önbelleğin bulunduğu yer. Docker olmadan `localhost:6379` kullanın |
| `CACHE_PASSWORD` | Parola yok | Önbelleğin parolası |
| `CACHE_DB` | `0` | Kullanılacak veritabanı numarası |
| `CACHE_POOL_SIZE` | `50` | Önbelleğe aynı anda en fazla kaç bağlantı açılabileceği |
| `CACHE_MIN_IDLE_CONNS` | `10` | Kaç bağlantının hazır bekletileceği |

### Ziyaretçi IP adresi ve istek sınırı

Kötüye kullanımı önlemek için her ziyaretçi dakikada 20 istek yapabilir. url.vet ziyaretçileri IP adreslerinden, yani internetteki bir bağlantıyı tanımlayan numaradan ayırt eder.

**Çoğu kişinin burada bir şey değiştirmesi gerekmez.** Durumunuzu bulun:

| Durumunuz | Ne yapmalı |
|---|---|
| url.vet'i yalnızca kendi bilgisayarınızda kullanıyorsunuz | Hiçbir şey |
| Aynı sunucuda Caddy, nginx veya Traefik var | Hiçbir şey. nginx için ayarları [Sunucuya kurma](deployment.md#4-nginx-seçeneği) sayfasından kopyalayın |
| Caddy veya nginx'in önünde Cloudflare var | Burada hiçbir şey, ama [proxy'nizin ayarlarını değiştirin](deployment.md#cloudflare-arkasında) |
| Farklı bir makinede bir proxy var | Özel bir adresi varsa hiçbir şey. Yoksa `TRUSTED_PROXIES=<adresi>` |
| Cloudflare doğrudan backend'e bağlanıyor | `TRUSTED_PLATFORM=cloudflare`, ayrıca [bir güvenlik duvarı kurun](deployment.md#5-güvenlik-duvarı) |
| Fly.io veya Google App Engine | `TRUSTED_PLATFORM=flyio` veya `TRUSTED_PLATFORM=google-app-engine` |
| Hiç proxy yok | Hiçbir şey; daha katı olmak için `TRUSTED_PROXIES=none` |

**Proxy nedir?** Caddy veya nginx gibi, url.vet'in önünde duran ve ziyaretçileri ona ileten bir program.

**Bu ayar neden var?** Proxy arkasındayken her ziyaretçi proxy'nin adresinden geliyormuş gibi görünür. Bu yüzden proxy her isteğe, ziyaretçinin gerçek adresini yazan bir not (`X-Forwarded-For` veya `X-Real-IP` adlı bir başlık) ekler. Ama sahte bir notu herkes yazabilir ve her seferinde yeni bir ziyaretçiymiş gibi davranabilir. Bu yüzden url.vet yalnızca güvendiği proxy'lerin notlarına inanır.

| Ayar | Boş bırakırsanız | Ne yapar |
|---|---|---|
| `TRUSTED_PROXIES` | Bu bilgisayara ve özel ağlara güvenir | Hangi proxy'lere inanılacağı: virgülle ayrılmış IP adresleri veya aralıkları. `none` kimseye inanmaz. `all` herkese inanır; bu da herkesin sınırı aşmasına izin verir |
| `TRUSTED_PLATFORM` | Kullanılmaz | Backend'e *doğrudan* bağlanan Cloudflare gibi bir hizmet için: `cloudflare`, `flyio`, `google-app-engine` veya bir başlığın adı |

Bilmekte yarar var:

- **Herkes aynı anda sınıra takılıyorsa** backend, ziyaretçilerinizin adresi yerine proxy'nizin adresini görüyordur. Loglara bir uyarı da yazar. Proxy'nizi `TRUSTED_PROXIES` ayarına ekleyin.
- **`TRUSTED_PROXIES`, normal listeye ekleme yapmaz, onun yerine geçer**; bu yüzden kullandığınız her proxy'yi yazın.
- **`TRUSTED_PLATFORM` kullanıyorsanız backend'e yalnızca o platformun ulaşabildiğinden emin olun**; örneğin yalnızca onun IP aralıklarına izin veren bir güvenlik duvarıyla. Aksi halde doğrudan bağlanan herkes adresini taklit edebilir. Kiralık bir sunucuda [sağlayıcınızın güvenlik duvarını](deployment.md#5-güvenlik-duvarı) kullanın, çünkü Docker, Linux'un içindeki güvenlik duvarının (UFW) etrafından dolaşır.
- **Platform ile url.vet arasında sunucunuzda çalışan bir proxy varsa** `TRUSTED_PLATFORM` kullanmayın. Bunun yerine proxy'nin ayarlarını değiştirin.
- **Ev veya ofis ağınız da özel ağ sayılır.** Bu ağdaki biri adresini taklit edebilir. Bu sizi endişelendiriyorsa `TRUSTED_PROXIES` ayarına yalnızca proxy'nizin adresini yazın.

<details>
<summary>Teknik ayrıntılar</summary>

Varsayılan olarak güvenilen adresler `127.0.0.0/8`, `::1`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` ve `fc00::/7` adresleridir. Docker'ın çalıştığı makinedeki bir proxy, Docker ağ geçidinden (`172.17.0.1` veya benzeri) bağlanır; yani o da kapsanır.

`X-Forwarded-For` sağdan sola okunur. Backend güvenilen adresleri atlar ve güvenmediği ilk adresi kullanır; böylece bir ziyaretçinin başa eklediği hiçbir şeye sıra gelmez. Backend, başlarken hangi adreslere güvendiğini loglara yazar.

</details>

### Tehdit listeleri (yine `server/.env`)

Tehdit listeleri, kimlik avı veya kötü amaçlı yazılım olarak daha önce bildirilmiş bağlantıların listeleridir. url.vet bunları indirir ve her bağlantıyı bunlarla karşılaştırır. Google'a da sorabilir.

PhishTank hiçbir ayar yapmadan çalışır. Diğerleri isteğe bağlıdır ve **her birinin, kimlerin kullanabileceğine dair kendi kuralları vardır**; bu yüzden önce o sütuna bakın.

| Kaynak | Ayar | Ücret | Kimler kullanabilir |
|---|---|---|---|
| [PhishTank](https://phishtank.org) | `FEED_PHISHTANK`. Zaten açık; `0` kapatır | Ücretsiz, hesap gerekmez | Şirketler dahil herkes |
| [URLhaus](https://auth.abuse.ch) | `URLHAUS_AUTH_KEY`. Açmak için anahtarınızı ekleyin | Ücretsiz anahtar, kart gerekmez | Kâr amacı gütmeyen kullanım. Şirketlere Spamhaus aboneliği gerekir |
| Google Safe Browsing | `SAFE_BROWSING_API_KEY`. Açmak için anahtarınızı ekleyin | Ücretsiz, kart gerekmez | Yalnızca ticari olmayan kullanım |
| Google Web Risk | `WEBRISK_API_KEY`. Açmak için anahtarınızı ekleyin | Faturalandırma hesabı gerekir. Ayda 100.000 kontrol ücretsiz, sonrası 1.000 kontrol başına 0,50 $ | Şirketler dahil herkes |
| OpenPhish | `FEED_OPENPHISH`. `1` açar | Ücretsiz | Yalnızca kişisel veya akademik araştırma. Müşterileri korumak için kullanmak yazılı izinlerini gerektirir |

**Peki ya gizlilik?** PhishTank, URLhaus ve OpenPhish listeleri indirilir; bu yüzden hangi bağlantıları kontrol ettiğiniz kimseye söylenmez. Safe Browsing, her bağlantının yalnızca karıştırılmış kısa bir parçasını alır; bu, hangi bağlantı olduğunu anlamaya yetmez. **Web Risk ise bağlantının tamamını alır.** PhishTank'e bir bağlantı, yalnızca listesi henüz yüklenmemişken doğrudan sorulur.

Diğer ayarlar:

| Ayar | Boş bırakırsanız | Ne yapar |
|---|---|---|
| `PHISHTANK_API_KEY` | Liste 6 saatte bir güncellenir | Listeyi her saat günceller. PhishTank şu anda yeni hesap kabul etmiyor |
| `PHISHTANK_USER_AGENT` | Genel bir ad kullanılır | url.vet'in kendini nasıl tanıttığı. PhishTank `phishtank/<kullanıcı adınız>` biçimini ister |
| `FEEDS_DIR` | `data/feeds` | İndirilen listelerin kaydedileceği yer |
| `THREAT_LOOKUPS` | Yukarıdakilerin hepsi normal çalışır | `0`, url.vet'in kendi tespit yeteneğini test etmek için tüm listeleri ve tüm Google kontrollerini kapatır |

url.vet'i ticari lisansla kullansanız bile her kaynağın kendi kurallarına uymanız gerekir.

## Docker Compose (`docker/prod/.env`)

| Ayar | Ne yapar |
|---|---|
| `CACHE_PASSWORD` | Önbelleğin parolası. Docker bunu hem önbelleğe hem backend'e verir; yani belirlenecek tek yer burasıdır |

Geliştirme sürümü aynı ayarı `docker/dev/.env` dosyasından okur.

## Web sitesi (`web/website/.env`)

| Ayar | Boş bırakırsanız | Ne yapar |
|---|---|---|
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | Backend'inizin `/api/v1` ile biten adresi, örneğin `https://api.yourdomain.com/api/v1`. Bu adresi ziyaretçilerinizin tarayıcıları kullanır; bu yüzden internetten erişilebilir olmalıdır |

`PUBLIC_` ile başlayan ayarları her ziyaretçi görebilir; bu yüzden bunlara asla gizli bir bilgi yazmayın.

<!-- translated from docs/configuration.md eb1be69c6ed3 -->
