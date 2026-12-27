# Testler

<!-- languages -->

[English](../testing.md) · [中文](../zh/testing.md) · [Español](../es/testing.md) · [Português (Brasil)](../pt-BR/testing.md) · [日本語](../ja/testing.md) · [Français](../fr/testing.md) · [Русский](../ru/testing.md) · [Deutsch](../de/testing.md) · [한국어](../ko/testing.md) · [Bahasa Indonesia](../id/testing.md) · **Türkçe** · [Tiếng Việt](../vi/testing.md)

<!-- /languages -->

Testler, biri kodu değiştirdikten sonra url.vet'in hâlâ çalıştığını kontrol eden küçük programlardır. Bu sayfa kodu değiştirenler içindir. Testlerin nasıl çalıştırılacağını ve kendi testinizi nasıl ekleyeceğinizi anlatır.

## Tüm testleri çalıştırma

Önce web sitesi ve eklenti testlerinin ihtiyaç duyduklarını kurun. Bunu yalnızca bir kez yaparsınız:

```bash
cd web/website && npm install && cd ../..
cd web/chrome-extension && npm install && cd ../..
```

Sonra ana `urlvet` klasöründen:

```bash
make ci
```

Bu, kodun biçimini düzenler, sık yapılan hataları arar ve testleri çalıştırır. Yaklaşık bir dakika sürer. Bir şey yanlışsa durur ve sorunu çıktının sonuna doğru gösterir.

Aynı komut her commit yaptığınızda kendiliğinden çalışır; böylece sorunlar erkenden yakalanır.

## Yalnızca bazı testleri çalıştırma

| Komut | Neyi test eder |
|---|---|
| `make test` | Backend |
| `make test-frontend` | Web sitesi |
| `make test-extension` | Chrome eklentisi |
| `make test-extension-e2e` | Eklentiyi gerçek bir tarayıcıda. Önce `make dev-up` komutunu çalıştırın |
| `make check-docs` | Belgelerdeki bağlantıları ve her dilin eksiksiz olduğunu |

Backend için daha da dar bir seçim yapabilirsiniz:

```bash
cd server

go test ./internal/analyzer/                               # tek klasör
go test ./internal/analyzer/ -run TestGenerateResult -v    # bu adı taşıyan testler
go test -race ./...                                        # zamanlama hatalarını da ara
```

Testlerin kodun hangi satırlarına ulaştığını görmek için:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Bir tespit kuralı için test ekleme

Her yeni kurala bir test gerekir; böylece sonraki bir değişiklik onu sessizce bozamaz.

1. **Gerçek bir örnek kullanın.** Kuralı gerekli kılan bağlantıyı veya kalıbı belirtin.
2. **Dürüst bir site de ekleyin.** Benzer görünen ama *işaretlenmemesi* gereken bir site seçin. Gerçek bir siteye tehlikeli demek, şüpheli bir siteyi kaçırmaktan daha kötüdür.
3. **Doğru dosyaya koyun:**
   - kural kararı değiştiriyorsa `server/internal/analyzer/feed_fixes_test.go` veya `reports_test.go`
   - bir sayfada veya bağlantıda bir şey buluyorsa `server/internal/service/checks/feed_fixes_test.go`

Bu dosyalardaki mevcut testler, kopyalamak için iyi örneklerdir.

## Başka testler ekleme

| Neyi değiştirdiniz | Test nereye yazılır |
|---|---|
| Puanı | `server/internal/analyzer/result_test.go` dosyasındaki `TestGenerateResult_Verdict` içine yeni bir durum. Bkz. [puan nasıl hesaplanır](architecture.md#puan-formülü) |
| Bir API adresini | `server/internal/handler/handler_test.go` |
| Web sitesini | Kodun yanında, `.test.ts` ile biten bir dosya |
| Eklentiyi | `web/chrome-extension/test/` |

Sizi şaşırtabilecek iki şey:

- url.vet, `https://` olmadan yazılan `example.com` adresini kabul eder ve başına `https://` ekler. Yalnızca anlamsız bağlantıları reddeder; örneğin arkasında hiçbir şey olmayan `http://`.
- Bir bağlantıda `#` işaretinden sonraki bölüm korunur, çünkü bazı bağlantılar hedeflerini orada gizler.

## Testler neleri kapsar

**Backend** (`server/internal/` içinde)

| Klasör | Ne test edilir |
|---|---|
| `analyzer` | Puanlar, kararlar, yanlış alarmlar, yönlendirmeler, süre sınırları ve gerçek bağlantılarda bulunan sorunlar |
| `handler` | Her API adresi, ziyaretçilerin IP adresleri, bildirimler ve metrikleri kimin görebildiği |
| `handler/middleware`, `logger` | IP adreslerinin ve bağlantıların özel bölümlerinin loglara yazılmadığı |
| `service/checks` | Bağlantıların ve sayfaların okunması, kısa bağlantılar, marka adları ve özel adreslerin reddedilmesi |
| `service/screenshot` | Chrome'un özel adreslere ulaşamadığı ve eski görüntülerin silindiği |
| `service/threatfeeds` | Kötü bağlantı listelerinin okunması ve bunlarla eşleştirme |
| `service/typosquat` | Benzer görünen adlar |
| `service/domaininfo`, `service/rank` | Alan adı yaşı ve popülerlik |

**Web sitesi** (`web/website/src/` içinde): yapıştırılan bir mesajdaki bağlantıları bulma, sonuçla birlikte gösterilen notlar, SSS ve güvenlik başlıkları.

**Eklenti** (`web/chrome-extension/` içinde): tanınmış siteler listesi, sonuçların nasıl gösterildiği ve gerçek bir tarayıcıda baştan sona bir çalıştırma.

## Tarayıcıyı gerçek kimlik avı bağlantılarında deneme

url.vet'in kendi kurallarının ne kadar iyi çalıştığını görmek için bilinen kötü bağlantı listelerini kapatın. Aksi halde yanıtı listeler verir. `server/.env` dosyasında şunu ayarlayın, sonra `make dev-restart` komutunu çalıştırın:

```
THREAT_LOOKUPS=0
```

İşiniz bitince bunu kaldırıp yeniden başlatın; yoksa url.vet listeleri göz ardı etmeyi sürdürür.

<!-- translated from docs/testing.md 8daedca90062 -->
