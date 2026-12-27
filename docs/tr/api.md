# API başvurusu

<!-- languages -->

[English](../api.md) · [中文](../zh/api.md) · [Español](../es/api.md) · [Português (Brasil)](../pt-BR/api.md) · [日本語](../ja/api.md) · [Français](../fr/api.md) · [Русский](../ru/api.md) · [Deutsch](../de/api.md) · [한국어](../ko/api.md) · [Bahasa Indonesia](../id/api.md) · **Türkçe** · [Tiếng Việt](../vi/api.md)

<!-- /languages -->

*API*, bir programın başka bir programı kullanmasını sağlar. url.vet'in API'siyle kendi programınız bir bağlantıyı kontrol edebilir ve web sitesindekiyle aynı sonucu alabilir.

Bir web adresine istek gönderirsiniz ve programların kolayca okuyabildiği bir metin biçimi olan JSON olarak yanıt alırsınız. Hesaba veya anahtara ihtiyacınız yoktur.

Bu sayfa kod yazanlar için hazırlanmıştır. Yalnızca API'nin ne döndürdüğünü görmek istiyorsanız [tarayıcınızda deneyin](#etkileşimli-belgeler-swagger-ui).

**Hangi adres kullanılmalı:**

- **Kendi kopyanız:** `http://localhost:8080` veya sunucunuzun adresi. Denemekten öte bir şey için [bir kopya kurun](setup.md).
- **Herkese açık olan:** `https://api.url.vet`. Bir şeyler denemek içindir, üzerine bir şey inşa etmek için değil. Her ziyaretçi dakikada 20 istek yapabilir.

Aşağıdaki örnekler `localhost:8080` kullanır.

## Etkileşimli belgeler (Swagger UI)

Swagger, API'deki her adresi listeleyen ve her biri için bir **Try it out** (deneyin) düğmesi olan bir web sayfasıdır.

| | Sunucunuz | Herkese açık kopya |
|---|---|---|
| Swagger UI | `http://localhost:8080/swagger/index.html` | [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html) |
| Makinenin okuyabileceği açıklama | `http://localhost:8080/swagger/doc.json` | |

**url.vet geliştiricileri için:** açıklama `server/internal/docs/swagger.yaml` dosyasında da bulunur. Bir handler'ın üstündeki yorumları değiştirdikten sonra onu yeniden üretin:

```bash
cd server
swag init -g cmd/urlvet/urlvet.go -o internal/docs
```

Aracı bir kez `go install github.com/swaggo/swag/cmd/swag@v1.16.4` komutuyla kurun.

---

## Bir URL'yi analiz etme

```
GET /api/v1/analyze?url=<url>
```

Bir bağlantı üzerinde tüm kontrolleri çalıştırır ve tek bir rapor döndürür. Web sitesi de bunu kullanır ve programların çoğunun ihtiyaç duyduğu tek adres budur.

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

**Ne gönderirsiniz**

| Ad | Zorunlu | Notlar |
|---|---|---|
| `url` | Evet | Bağlantı, örneğin `https://example.com/page` veya yalnızca `example.com`. En fazla 2.048 karakter. Bağlantıda `?`, `&` veya `#` varsa önce [kodlayın](https://developer.mozilla.org/docs/Glossary/Percent-encoding) |

**Ne alırsınız**

| Durum | Ne oldu | Yanıt |
|---|---|---|
| `200` | Bağlantı kontrol edildi | Aşağıdaki rapor |
| `400` | Bağlantı eksik veya geçerli değil | `{"error": "url query param is required"}` veya `{"status": "ERROR", "error": "invalid url"}` |
| `422` | Bağlantı doğru yazılmış, ama kontrol edilecek bir web sitesi yok | `{"status": "ERROR", "error": "could not analyze this URL"}` |
| `429` | Çok fazla istek. Bir dakika bekleyin | `{"error": "too many requests", ...}` |

**Ne kadar sürer:** 15 saniyeye kadar. O zamana kadar bitmeyen kontroller dışarıda bırakılır ve rapor [hangileri olduğunu söyler](#eksik-taramalar). Bağlantı başka bir web sitesine götürüyorsa her biri için 12 saniyeye kadar ekleyin, en fazla iki tane. Programınızın zaman aşımı süresini en az 45 saniye yapın.

**Sayfanın görüntüsü** raporda yoktur. Onu [`/api/v1/screenshot`](#yardımcı-adresler) adresinden ayrıca isteyin.

### Sonucu okuma

Programların çoğuna yalnızca `result` adlı bölüm yeter:

| Alan | Anlamı |
|---|---|
| `result.verdict` | `Safe`, `Suspicious` veya `Risky` |
| `result.final_score` | 0 ile 100 arası; yüksek olan daha güvenlidir. 30'un altı `Risky`, 65'in altı `Suspicious`, 65 ve üstü `Safe` |
| `result.risk_score` / `result.trust_score` | Puanın iki yanı; her biri 0 ile 100 arası. Bkz. [puan nasıl hesaplanır](architecture.md#puan-nasıl-hesaplanır) |
| `result.reasons.bad_reasons` | Uyarı işaretleri, sade İngilizceyle. Yoksa `null` |
| `result.reasons.good_reasons` | İyi işaretler. Yoksa `null` |
| `result.reasons.neutral_reasons` | Bilmeye değer diğer bilgiler. Yoksa `null` |

Raporun geri kalanı bu nedenlerin ayrıntılarını içerir. Bunları göstermek veya kendi kararınızı vermek istemiyorsanız yok sayabilirsiniz:

| Alan | Ne içerir |
|---|---|
| `url`, `domain` | Taranan, düzenlenmiş URL ve onun kaydedilebilir alan adı. Kısa bağlantıda bu, bağlantının vardığı yerdir (bkz. `short_link`) |
| `redirected_from`, `origin` | Yalnızca gönderilen bağlantı ziyaretçileri başka bir siteye yolladıysa bulunur. `redirected_from` içinde `url` (gönderildiği gibi), `chain` ve `target` vardır; raporun geri kalanı `target` adresini anlatır. `origin`, gönderilen bağlantının ve yoldaki atlamaların sonuca ne eklediğini listeler (`bad_reasons`, `risk`, `confirmed`); bunlar `result` içinde zaten sayılmıştır |
| `short_link` | Yalnızca gönderilen bağlantı bir kısaltma hizmetindeyse bulunur: `url` (gönderildiği gibi), `chain` (izlenen her bağlantı), `target` ve `resolved`. `resolved` değeri `true` ise raporun geri kalanı `target` adresini anlatır; `false` ise hedef bulunamamıştır ve karar en fazla `Suspicious` olur |
| `features` | Popülerlik sırası, TLD bilgileri ve URL yapısı (kısaltıcı, çıplak IP, punycode, uzunluk, derinlik, alt alan adları, anahtar kelimeler, benzer görünen karakterler) |
| `infrastructure` | Çözümlenen IP'ler, ad sunucuları, e-posta sunucuları |
| `domain_info` | RDAP veya WHOIS'ten kayıt bilgileri: kayıt şirketi, oluşturulma/bitiş tarihleri, yaş, DNSSEC. Sorgu başarısız olduysa veya site bir barındırma platformundaysa (`someone.github.io`) `null`. Bazı kayıt kurumları (.de, .eu) oluşturulma tarihi yayımlamaz: o zaman `age_known` değeri `false`, `age_days` değeri `null` olur ve `created` sıfır tarihtir (`0001-01-01T00:00:00Z`) |
| `analysis` | Yönlendirme zinciri (`chain`, `final_url`, `has_domain_jump`), HTTP durumu, HSTS |
| `ssl_info`, `tls_info` | Sertifikayı veren kurum, geçerlilik, yaş, Certificate Transparency, ana makine adı eşleşmesi |
| `content_data` | Sayfanın içinde ne olduğu: formlar (giriş, ödeme, kişisel veri), nereye gönderdikleri, gizli iframe'ler, izleyiciler ve sayfanın bu alan adının sahibi olmayan bir marka olduğunu iddia edip etmediği (`brand_check`). Varsa ayrıca: `script_redirect` (sayfa ziyaretçileri betik veya meta refresh ile başka yere gönderiyor), `provider_block` (barındırma şirketinin veya CDN'in uyarı ya da kaldırma sayfası, örneğin Cloudflare'in kimlik avı ara sayfası) ve indirmeler gibi web sayfası olmayan yanıtlar için `content_type`/`file_name`. Sayfa getirilemediyse `null` |
| `domain_randomness` | Alan adının ne kadar makine üretimi gibi göründüğü |
| `typosquat_result` | Alan adının tanınmış bir alan adını taklit edip etmediği (`matched_domain`, `distance`) |
| `threat_feeds` | Sunucunun tuttuğu kimlik avı ve zararlı yazılım listeleriyle eşleşme (varsayılan olarak PhishTank; açıldıysa URLhaus ve OpenPhish): `listed`, `match` (tam olarak bu bağlantı için `url`, sahibi tek olan aynı ana makinedeki başka bir sayfa için `host`), `sources` ve `checked` (yüklenmiş listeler) |
| `safe_browsing`, `web_risk` | O hizmet ayarlanmışsa Google'ın kararı: `listed` ve `threat_types` (`SOCIAL_ENGINEERING`, `MALWARE`, `UNWANTED_SOFTWARE`, `POTENTIALLY_HARMFUL_APPLICATION`). Ayarlanmamışsa yer almaz. Google'ın kararını gösterirseniz koşulları "Advisory provided by Google" ibaresini zorunlu tutar |
| `phishing` | PhishTank'in canlı API'si. Yalnızca PhishTank'in listesi yüklenmemişken çağrılır, bu yüzden genellikle `null` olur; PhishTank sonucu bunun yerine `threat_feeds` içindedir |
| `performance` | Toplam süre ve her kontrolün süresi |

### Eksik taramalar

Bazı kontroller, web sitesinin kendisi gibi başka sunuculara bağlıdır; bunlar yavaş olabilir veya yanıt vermeyebilir. Yine de bir sonuç alırsınız ve neyin eksik olduğunu şu alanlar söyler.

| Alan | Anlamı |
|---|---|
| `incomplete` | Eksik bir kontrol kararı değiştirebilecekse `true`. Karara temkinli yaklaşın ve daha sonra yeniden tarayın |
| `incomplete_checks` | Bitmeyen kontrollerin adları, örneğin `["whois_lookup"]`. Her şey çalıştıysa yer almaz. `incomplete` değeri `false` iken dolu olabilir: PhishTank veya Google'ın istek sınırı listelenir ama sonucu eksik yapmaz |
| `errors` | Hata ayıklama için asıl hata mesajları. Hata yoksa `null` |

### Önbelleğe alma

url.vet tamamlanmış bir sonucu 24 saat hatırlar; bu yüzden aynı bağlantıyı yeniden kontrol etmek anında olur ve aynı yanıtı verir. `incomplete` değeri `true` olan sonuçlar hatırlanmaz; böylece onları hemen yeniden deneyebilirsiniz.

### Örnek yanıt

Yerel bir sunucuda taranan `https://example.com`. `domain_info.raw` ve `performance.timings` burada kısaltılmıştır.

<details>
<summary>Yanıtın tamamını göster</summary>

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "features": {
    "rank": 167,
    "tld": {
      "tld": "com",
      "is_trusted_tld": false,
      "is_risky_tld": false,
      "is_icann": true,
      "is_hosting_platform": false
    },
    "url": {
      "url_shortener": false,
      "uses_ip": false,
      "contains_punycode": false,
      "too_long": false,
      "too_deep": false,
      "has_homoglyph": false,
      "subdomain_count": 0,
      "keywords": {
        "has_keywords": false,
        "found": null,
        "categories": null
      }
    }
  },
  "infrastructure": {
    "ip_addresses": [
      "104.20.23.154",
      "172.66.147.243",
      "2606:4700:10::ac42:93f3",
      "2606:4700:10::6814:179a"
    ],
    "nameservers_valid": true,
    "ns_hosts": [
      "hera.ns.cloudflare.com."
    ],
    "mx_records_valid": false,
    "mx_hosts": [
      "."
    ]
  },
  "domain_info": {
    "domain": "EXAMPLE.COM",
    "registrar": "RESERVED-Internet Assigned Numbers Authority",
    "created": "1995-08-14T04:00:00Z",
    "updated": "2026-08-14T08:01:43Z",
    "expiry": "2027-08-13T04:00:00Z",
    "nameservers": [
      "ELLIOTT.NS.CLOUDFLARE.COM",
      "HERA.NS.CLOUDFLARE.COM"
    ],
    "status": [
      "client delete prohibited",
      "client transfer prohibited",
      "client update prohibited"
    ],
    "dnssec": true,
    "age_known": true,
    "age_human": "31 years 2 months",
    "age_days": 11377,
    "raw": "…",
    "source": "RDAP"
  },
  "analysis": {
    "redirection_result": {
      "is_redirected": false,
      "chain_length": 1,
      "chain": [
        "https://example.com"
      ],
      "final_url": "https://example.com",
      "final_url_domain": "example.com",
      "has_domain_jump": false
    },
    "http_status": {
      "code": 200,
      "text": "OK",
      "success": true,
      "is_redirect": false
    },
    "is_hsts_supported": false
  },
  "ssl_info": {
    "Domain": "example.com",
    "HasTLS": true,
    "ChainValid": true,
    "Issuer": "Cloudflare TLS Issuing ECC CA 3",
    "NotBefore": "2026-09-26T22:49:11Z",
    "NotAfter": "2026-12-25T22:56:35Z",
    "AgeDays": 10,
    "Fingerprint": "85CA6AB068E9BCCE88B6C4AA3C47F7D17228134A457F870D3800E6223A0DF07A",
    "IsSuspicious": false,
    "Reasons": null,
    "CTLogged": true,
    "KnownBadChain": false
  },
  "tls_info": {
    "Present": true,
    "Issuer": "SSL Corporation",
    "AgeDays": 10,
    "HostnameMismatch": false
  },
  "content_data": {
    "url": "https://example.com",
    "title": "Example Domain",
    "has_forms": false,
    "has_login_form": false,
    "has_payment_form": false,
    "has_personal_form": false,
    "form_count": 0,
    "forms": null,
    "iframes": null,
    "has_hidden_iframe": false,
    "has_tracking": false,
    "fetch_duration": 204565569,
    "brand_check": {
      "brand_found": "",
      "is_mismatch": false,
      "detected_names": []
    }
  },
  "domain_randomness": {
    "Domain": "example.com",
    "Label": "example",
    "Length": 7,
    "Entropy": 2.521640636343318,
    "EntropyPerChar": 0.3602343766204741,
    "NormalizedEntropy": 0.06050092369175979,
    "VowelRatio": 0.42857142857142855,
    "DigitRatio": 0,
    "UniqueCharRatio": 0.8571428571428571,
    "LongestConsonantRun": 3,
    "BigramEnglishiness": 0.16666666666666666,
    "RandomnessScore": 0.3567918975896066,
    "IsSuspicious": false,
    "Reasons": []
  },
  "typosquat_result": {
    "is_suspicious": false
  },
  "phishing": null,
  "threat_feeds": {
    "listed": false,
    "checked": [
      "PhishTank",
      "URLhaus"
    ]
  },
  "safe_browsing": {
    "listed": false
  },
  "performance": {
    "total_time": "592.511205ms",
    "timings": [
      {
        "task": "safe_browsing_check",
        "time": "590.676581ms"
      },
      {
        "task": "dns_validity_check",
        "time": "234.826085ms"
      },
      {
        "task": "whois_lookup",
        "time": "228.641904ms"
      },
      {
        "task": "…",
        "time": "…"
      }
    ]
  },
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "neutral_reasons": [
        "Standard, officially recognized domain extension.",
        "No email server configured for this domain."
      ],
      "good_reasons": [
        "Global Giant: Ranked #167 worldwide.",
        "Long-standing domain history (31 years 2 months).",
        "Advanced DNS security enabled (DNSSEC)."
      ],
      "bad_reasons": null
    }
  },
  "incomplete": false,
  "errors": null
}
```

</details>

---

## Diğer uç noktalar

Bunların çoğu tek bir kontrol çalıştırır ve daha çok test için yararlıdır. Her birinin tam olarak ne döndürdüğünü [Swagger](#etkileşimli-belgeler-swagger-ui) gösterir.

Açıklamada aksi söylenmedikçe bağlantıyı yukarıdaki gibi `?url=` olarak ekleyin.

### Analiz

| Metot | Yol | Açıklama |
|---|---|---|
| `GET` | `/api/v1/analyze` | Tüm kontrolleri çalıştırır ve raporun tamamını döndürür |
| `POST` | `/api/v1/report` | Yanlış bir sonucu bildirin. JSON gövdesi: `url` (zorunlu), `verdict`, `score`, `expected_verdict` (`Safe`/`Suspicious`/`Risky`), `comment` (en fazla 1000 karakter). `REPORTS_FILE` dosyasına (varsayılan `data/reports.jsonl`) tek bir JSON satırı olarak eklenir |

### Bağlantının kendisi

| Metot | Yol | Açıklama |
|---|---|---|
| `GET` | `/api/v1/length` | Bağlantı olağandışı uzun mu? |
| `GET` | `/api/v1/depth` | Olağandışı çok parçası var mı? |
| `GET` | `/api/v1/punycode` | Sahte bir adı gizleyebilen punycode kullanıyor mu? |
| `GET` | `/api/v1/ip/check` | Ad yerine numara (IP adresi) kullanıyor mu? |
| `GET` | `/api/v1/url-shortener` | Kısa bir bağlantı mı? |
| `GET` | `/api/v1/trusted-tld` | `.gov` gibi güvenilir bir uzantısı var mı? |
| `GET` | `/api/v1/risky-tld` | Dolandırıcıların çok kullandığı bir uzantısı var mı? |

### Alan adı

| Metot | Yol | Açıklama |
|---|---|---|
| `GET` | `/api/v1/ip/resolve` | Alan adı hangi IP adreslerine gidiyor? |
| `GET` | `/api/v1/rank` | Web sitesi ne kadar popüler? |
| `GET` | `/api/v1/domain-info` | Alan adı ne zaman ve hangi şirkete kaydedilmiş? |

### Bağlantı kurma

| Metot | Yol | Açıklama |
|---|---|---|
| `GET` | `/api/v1/hsts` | Site güvenli iletişimde ısrar ediyor mu (HSTS)? |
| `GET` | `/api/v1/redirects` | Bağlantı adım adım nereye gidiyor? |
| `GET` | `/api/v1/status-code` | Sayfa yükleniyor mu, yoksa hata mı gösteriyor? |

### Yardımcı adresler

| Metot | Yol | Açıklama |
|---|---|---|
| `GET` | `/health` | url.vet çalışıyor mu? |
| `GET` | `/api/v1/health` | Aynısı, sürümlü |
| `GET` | `/api/v1/screenshot` | Sayfanın PNG dosyası olarak görüntüsü. Özel bir adrese gidiyorsa `400`, aynı anda çok fazla istek işleniyorsa `503` |
| `GET` | `/metrics` | [İzleme](performance.md#prometheus-metrikleri) için sayılar. İstemci bu ana makinede veya özel bir ağda değilse `404` |
| `GET` | `/swagger/*` | Swagger sayfası |

### Yönetici

Bunlar yönetici parolası ister. Önce [bir parola belirleyin](security.md#kurulum).

24 saat geçerli geçici bir geçiş izni olan *token*'ı almak için giriş yapın:

```bash
curl -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" -d '{"password":"your-password"}'
# {"token":"..."}
```

Sonra token'ı her istekte bir başlık içinde gönderin: `Authorization: Bearer <token>`. O olmadan `401` alırsınız.

| Metot | Yol | Açıklama |
|---|---|---|
| `POST` | `/api/v1/admin/login` | JSON gövdesi: `password`. `token` döndürür. Parola yanlışsa `401`, hiç parola ayarlanmamışsa `503`. Her IP için dakikada 5 denemeyle sınırlıdır |
| `GET` | `/api/v1/admin/stats` | Son 100 tarama üzerinden sayılar, önbellek isabet oranı, ortalama süre, en sık alan adları ve kararlar |
| `GET` | `/api/v1/admin/recent` | Son 100 tarama (`scans`), en yenisi başta |
| `GET` | `/api/v1/admin/errors` | Son 50 kontrol hatası (`errors`), en yenisi başta |
| `GET` | `/api/v1/admin/reports` | Kullanıcılardan gelen "yanlış sonuç" bildirimleri (`reports`), en yenisi başta |
| `DELETE` | `/api/v1/admin/reports/{id}` | Bir bildirimi siler |
| `GET` | `/api/v1/admin/cache` | Her önbellek kaydı (`keys`); `prefix`, `ttl_seconds` ve `value` alanlarıyla |
| `DELETE` | `/api/v1/admin/cache/{key}` | Tek bir önbellek kaydını siler |
| `DELETE` | `/api/v1/admin/cache` | Tüm önbellek kayıtlarını siler |

İstatistikler, son taramalar ve hatalar bellekte tutulur; bu yüzden yeniden başlatmadan sonra boş başlar.

### Listeler (tarayıcı eklentisi için)

Bir program bunları indirip bağlantıları hiçbir yere göndermeden kendisi arayabilir. [Chrome eklentisi](chrome-extension.md), kontrol etmesi gerekmeyen siteleri atlamak için bilinen siteler listesini kullanır.

İkisi de `ETag` destekler: değeri `If-None-Match` olarak geri gönderin; liste değişmediyse kısa bir `304 Not Modified` alırsınız.

| Metot | Yol | Açıklama |
|---|---|---|
| `GET` | `/api/v1/lists/threats` | Bilinen kimlik avı ve zararlı yazılım bağlantıları (PhishTank, URLhaus; koşulları başkasına aktarmayı yasakladığı için OpenPhish asla dahil değildir), sıralanmış 8 baytlık SHA-256 önekleri olarak, `prefixes` içinde base64 biçiminde. Her bağlantı düzenlenmiş haliyle hash'lenir: şema yok, `www.` olmadan küçük harfli ana makine adı, sondaki tek bir eğik çizgi ve parça (fragment) kaldırılmış, sorgu korunmuş. İstemciler bir bağlantıyı aynı şekilde hash'leyip yerelde arar; böylece hiçbir şey gönderilmez |
| `GET` | `/api/v1/lists/known-sites` | En popüler 10.000 site (`sites`) ve bunlar arasında herkesin yayın yapabildiği, istemcilerin yine de kontrol etmesi gereken ana makineler (`user_content`: Google Docs ve Sites, GitHub Pages, bulut depolama…) |

---

## İstek sınırı

Her ziyaretçi (IP adresi), API'nin tamamında dakikada 20 istek yapabilir. Her yanıt kaç hakkınız kaldığını söyler:

```
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 19
X-RateLimit-Reset: <unix timestamp>
```

`Reset` bir Unix zaman damgasıdır, yani 1970'ten beri geçen saniye sayısı.

Sınırdan sonra `429` durumunu alırsınız ve `retry_after` kaç saniye beklemeniz gerektiğini söyler. Bu başlıklar yoksa önbellek çalışmıyordur; sınır da yoktur.

Kendi sunucunuzda sınırı değiştirebilirsiniz: bkz. [performance.md](performance.md#ayarlanabilir-değerler).

---

## Hatalar

Bir şeyler ters giderse durum kodu 400 veya üzeridir ve yanıt sorunu açıklar. Bazı yanıtlarda `"status": "ERROR"` de bulunur.

```json
{ "error": "description of the problem" }
```

<!-- translated from docs/api.md 394bbe1c3050 -->
