# Performans

<!-- languages -->

[English](../performance.md) · [中文](../zh/performance.md) · [Español](../es/performance.md) · [Português (Brasil)](../pt-BR/performance.md) · [日本語](../ja/performance.md) · [Français](../fr/performance.md) · [Русский](../ru/performance.md) · [Deutsch](../de/performance.md) · [한국어](../ko/performance.md) · [Bahasa Indonesia](../id/performance.md) · **Türkçe** · [Tiếng Việt](../vi/performance.md)

<!-- /languages -->

Bu sayfa url.vet'in ne kadar hızlı olduğunu, sunucunuzdan neler istediğini ve neleri değiştirebileceğinizi anlatır.

## Bir kontrol ne kadar sürer

| Durum | Olağan süre |
|---|---|
| Biri bağlantıyı son 24 saat içinde kontrol etmiş | Anında |
| Normal bir web sitesi | Bir saniyeden az ile birkaç saniye arası |
| Yavaş bir web sitesi veya yavaş kayıt bilgileri | 15 saniyeye kadar |
| Kısa bir bağlantı | Nereye gittiğini bulmak için birkaç saniye daha |
| Sizi başka bir web sitesine gönderen bir bağlantı | Her site için 12 saniyeye kadar daha, en fazla iki site |

21 kontrolün hepsi aynı anda çalışır; bu yüzden toplam süre yaklaşık olarak en yavaş kontrol kadardır. Bu genellikle alan adının kaydını sorgulamak veya sayfayı yüklemektir.

url.vet 15 saniye sonra beklemeyi bırakır. Yine de bir sonuç alırsınız ve sonuç hangi kontrollerin eksik olduğunu söyler.

Sayfanın görüntüsü ayrıca hazırlanır; bu yüzden kararı hiçbir zaman geciktirmez.

## Sunucunuzun neye ihtiyacı var

| Parça | Genellikle kullandığı bellek |
|---|---|
| Chrome (sayfa önizlemeleri) | 300 - 600 MB |
| Backend | 60 - 170 MB |
| Önbellek | 10 - 512 MB. İnsanlar bağlantı kontrol ettikçe büyür, sonra durur |
| Web sitesi | 20 - 50 MB |

2 GB belleği olan bir sunucu rahat rahat yeter. Kimse bağlantı kontrol etmiyorken url.vet neredeyse hiç işlemci zamanı kullanmaz.

**Belleğiniz mi az?** En çok belleği Chrome kullanır, o da yalnızca sayfa önizlemeleri için. Önizlemeler olmadan idare edebiliyorsanız onu durdurun:

```bash
docker stop urlvet-chrome
```

Kontroller eskisi gibi çalışır, ama görüntü olmaz. Bir sonraki `make start` onu yeniden açar.

## Önbellek nasıl yardımcı olur

url.vet tamamlanan her sonucu 24 saat hatırlar. Bir kimlik avı kampanyası sırasında birçok kişi aynı bağlantıyı kontrol eder ve yalnızca ilki beklemek zorunda kalır.

Önbellek 512 MB'a kadar kullanabilir. Dolduğunda, son zamanlarda kimsenin istemediği sonuçlar ilk olarak silinir.

## İstek sınırı

Her ziyaretçi dakikada 20 istek yapabilir. Sonrasında "too many requests" (çok fazla istek) mesajını alır ve beklemesi gerekir. Web sitesindeki bir kontrol iki istek kullanır: biri sonuç, biri görüntü için.

Herkes aynı anda sınıra takılıyorsa [Ziyaretçi IP adresi ve istek sınırı](configuration.md#ziyaretçi-ip-adresi-ve-istek-sınırı) bölümüne bakın.

---

## Geliştiriciler için

### Ayarlanabilir değerler

| Neyi değiştirmek | Nereyi düzenlemeli |
|---|---|
| Dakikadaki istek sayısı | `server/internal/handler/router.go` dosyasındaki `RateLimiter(20, time.Minute)` |
| Sonuçların ne kadar süre hatırlandığı | `server/internal/constants/ttls.go` |
| Önbelleğin bellek sınırı | `docker/prod/valkey.conf` dosyasındaki `maxmemory` |
| Önbelleğe açılan bağlantılar | `server/.env` dosyasındaki `CACHE_POOL_SIZE` ve `CACHE_MIN_IDLE_CONNS`. Çok yoğun bir sunucuda bunları artırın |

Sonra `make start` komutunu çalıştırın.

### Prometheus metrikleri

[Prometheus](https://prometheus.io), grafiklerini çizebilmeniz için programlardan sayılar toplar. url.vet'in sayıları `http://localhost:8080/metrics` adresindedir; bu adres yalnızca aynı sunucudan veya özel bir ağdan açılır.

| Metrik | Neye göre ayrılır | Ne sayar |
|---|---|---|
| `urlvet_task_duration_seconds` | `task` | Her kontrolün ne kadar sürdüğü |
| `urlvet_task_errors_total` | `task` | Her kontroldeki hatalar |
| `urlvet_cache_hits_total`, `urlvet_cache_misses_total` | `task` | Yanıtın önbellekte ne sıklıkla bulunduğu veya bulunmadığı |
| `urlvet_http_requests_total` | `method`, `path`, `status` | İstekler |
| `urlvet_http_request_duration_seconds` | `method`, `path` | İsteklerin ne kadar sürdüğü |
| `urlvet_risk_score`, `urlvet_trust_score` | | Puanların nasıl dağıldığı |

### Yavaş kodu bulma

Go'nun, bir programın zamanını nerede harcadığını gösteren yerleşik bir aracı vardır. Yalnızca geliştirme sırasında, `server/cmd/urlvet/urlvet.go` dosyasına şunu ekleyin:

```go
import _ "net/http/pprof"

go http.ListenAndServe("localhost:6060", nil)
```

Sonra başka bir terminalde:

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30    # işlemci zamanı
go tool pprof http://localhost:6060/debug/pprof/heap                  # bellek
```

Bunun için backend'i [Docker olmadan](setup.md#docker-olmadan) çalıştırın, çünkü 6060 portu Docker sürümünde açık değildir. İşiniz bitince kodu kaldırın.

<!-- translated from docs/performance.md 0e05372798a1 -->
