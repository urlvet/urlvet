# Kurulum

<!-- languages -->

[English](../setup.md) · [中文](../zh/setup.md) · [Español](../es/setup.md) · [Português (Brasil)](../pt-BR/setup.md) · [日本語](../ja/setup.md) · [Français](../fr/setup.md) · [Русский](../ru/setup.md) · [Deutsch](../de/setup.md) · [한국어](../ko/setup.md) · [Bahasa Indonesia](../id/setup.md) · **Türkçe** · [Tiếng Việt](../vi/setup.md)

<!-- /languages -->

Bu sayfa, url.vet'in kendi kopyanızı bilgisayarınızda nasıl çalıştıracağınızı gösterir. Programcı olmanız gerekmez: her komutu kopyalayın, bir terminale yapıştırın ve Enter tuşuna basın.

Yaklaşık 10 dakika sürer; bunun çoğu indirmeleri beklemekle geçer.

> **Yalnızca bir bağlantıyı mı kontrol etmek istiyorsunuz?** Bunların hiçbirine ihtiyacınız yok. [url.vet](https://url.vet) adresine gidin.
>
> **Kopyanızı internet üzerinden başkalarının da kullanmasını mı istiyorsunuz?** Bunun yerine [Sunucuya kurma](deployment.md) sayfasını izleyin.

## Başlamadan önce

Şunlar gerekir:

- **Bir terminal**, yani komutları yazdığınız pencere. Mac'te *Terminal* adlı uygulamayı açın. Linux'ta *Terminal* veya *Konsol* adlı uygulamayı arayın.
- **Docker**, url.vet'i ve ihtiyaç duyduğu her şeyi çalıştıran ücretsiz bir program. Onun sayesinde her parçayı ayrı ayrı kurmanız gerekmez. [Docker Desktop](https://docs.docker.com/get-started/get-docker/) uygulamasını indirin ve bir kez açın.
- **git**, **make** ve **openssl**, üç küçük araç. Mac'ler, bunlardan birini ilk kullandığınızda kurmayı önerir. Linux veya WSL'de `sudo apt install git make openssl` komutunu çalıştırın.
- **Yaklaşık 1 GB boş bellek.**

**Windows'ta** yalnızca Docker Desktop ve [git](https://git-scm.com/downloads/win) gerekir. Aşağıdaki adımlar yerine [Windows'ta çalıştırma](#windowsta-çalıştırma) bölümünü izleyin.

Docker'ın hazır olup olmadığını görmek için şunu çalıştırın:

```bash
docker compose version
```

`v2` veya daha yüksek bir sayıyla başlayan bir sürüm numarası görmelisiniz. Hata görürseniz Docker Desktop'ı açın ve yeniden deneyin.

## Çalıştırma

### 1. Adım: url.vet'i indirin

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

İlk satır url.vet'i `urlvet` adlı bir klasöre indirir. İkinci satır o klasöre girer. Diğer tüm komutları oradan çalıştırın.

### 2. Adım: Ayar dosyalarınızı oluşturun

```bash
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

`.env` adlı dosyalar ayarlarınızı ve parolalarınızı tutar. Bu komutlar, örnek dosyalardan sizin kopyalarınızı oluşturur. Bu adımı atlarsanız sonrakiler başarısız olur.

### 3. Adım: Gizli anahtarları ekleyin

url.vet'e iki uzun, rastgele parola gerekir. Bunları hiçbir zaman hatırlamanız veya yazmanız gerekmez. Şu komut bir tane üretir:

```bash
openssl rand -hex 32
```

`9f2c1e…` gibi bir şey yazdırır. İki farklı parolanız olması için komutu iki kez çalıştırın ve parolaları şuralara koyun:

| Şu dosyayı açın | Şu satırı bulun | Neyi korur |
|---|---|---|
| `server/.env` | `ADMIN_JWT_SECRET=` | Yönetici sayfasındaki oturumları |
| `docker/prod/.env` | `CACHE_PASSWORD=` | Önbelleği, yani url.vet'in son sonuçları sakladığı yeri |

Her birini `=` işaretinin hemen arkasına, boşluk bırakmadan yapıştırın:

```
ADMIN_JWT_SECRET=9f2c1e…
```

Herhangi bir metin düzenleyici kullanabilirsiniz. Terminalde yapmak için `nano server/.env` komutunu çalıştırın, değişikliği yapın, sonra kaydetmek için `Ctrl+O` ve `Enter`, kapatmak için `Ctrl+X` tuşlarına basın.

`server/.env` dosyasında da `CACHE_PASSWORD=` adlı bir satır vardır. Onu boş bırakın. Başka bir şeyi değiştirmeniz gerekmez.

### 4. Adım: Başlatın

```bash
make start
```

İlk seferinde birkaç dakika sürer. `Production started` yazısını gördüğünüzde çalışıyor demektir.

### 5. Adım: Çalıştığını kontrol edin

Tarayıcınızda **[localhost:3000](http://localhost:3000)** adresini açın ve bir bağlantıyı kontrol edin. `localhost`, "bu bilgisayar" demektir; yani bu adresi yalnızca siz açabilirsiniz.

Sayfa açılmazsa veya kontroller başarısız olursa [Sorun giderme](troubleshooting.md) sayfasına bakın.

## Windows'ta çalıştırma

Docker Desktop'ı açın ve çalışır duruma gelene kadar bekleyin. Sonra Başlat menüsünden **PowerShell** uygulamasını açın ve şu komutları çalıştırın.

**1. url.vet'i indirin ve ayar dosyalarınızı oluşturun:**

```powershell
git clone https://github.com/urlvet/urlvet.git
cd urlvet
copy server/.env.example server/.env
copy docker/prod/.env.sample docker/prod/.env
```

**2. İki gizli anahtar üretin.** Bunu iki kez çalıştırın. Her seferinde uzun, rastgele bir parola yazdırır:

```powershell
docker run --rm alpine/openssl rand -hex 32
```

**3. Gizli anahtarları kaydedin.** Her dosyayı Not Defteri'nde açın, bir anahtarı `=` işaretinin hemen arkasına yapıştırın ve kaydedin:

```powershell
notepad server/.env
notepad docker/prod/.env
```

İlk dosyadaki satır `ADMIN_JWT_SECRET=`, ikincideki ise `CACHE_PASSWORD=` satırıdır.

**4. url.vet'i başlatın.** İlk seferinde birkaç dakika sürer:

```powershell
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
```

**5. Tarayıcınızda [localhost:3000](http://localhost:3000)** adresini açın ve bir bağlantıyı kontrol edin.

Bu sayfalarda kullanılan `make` komutu Windows'ta yoktur. `urlvet` klasöründen, yerine şunları kullanın:

| Bunun yerine | Bunu çalıştırın |
|---|---|
| `make start` | `docker compose -f docker/prod/docker-compose.prod.yml up -d --build` |
| `make up` | `docker compose -f docker/prod/docker-compose.prod.yml up -d` |
| `make down` | `docker compose -f docker/prod/docker-compose.prod.yml down` |
| `make logs` | `docker compose -f docker/prod/docker-compose.prod.yml logs -f` |

Kodu değiştirmeyi düşünüyorsanız [WSL](https://learn.microsoft.com/windows/wsl/install) kurun. Size bir Linux terminali verir; bu sayfalardaki her komut orada çalışır.

## Günlük kullanım

| Şunu yapmak için | Şunu çalıştırın |
|---|---|
| url.vet'i durdurmak (verileriniz korunur) | `make down` |
| Yeniden başlatmak | `make up` |
| Ne yaptığını görmek | `make logs` (çıkmak için `Ctrl+C` tuşlarına basın) |
| Ayar dosyasındaki bir değişikliği uygulamak | `make start` |
| En son sürümü almak | `git pull`, sonra `make start` |

> **`make clean` komutuna dikkat edin.** İnsanların size gönderdiği bildirimler dahil url.vet'in verilerini siler. *Diğer* Docker projelerinizin kullanılmayan öğelerini de temizler. url.vet'i durdurmak için `make down` kullanın.

### Yönetici sayfasını açma (isteğe bağlı)

Yönetici sayfası, son kontrolleri ve kullanıcılardan gelen bildirimleri gösterir. Kullanmak için [bir yönetici parolası belirleyin](security.md#kurulum), sonra [localhost:3000/admin](http://localhost:3000/admin) adresini açın.

---

## Geliştiriciler için

Sayfanın geri kalanı, url.vet'in kodunu değiştirmek isteyenler içindir.

### Geliştirme

Geliştirme sürümü, siz kodu düzenledikçe kendiliğinden güncellenir. Önbellek parolası için kendi ayar dosyası vardır:

```bash
cp docker/dev/.env.sample docker/dev/.env      # sonra içinde CACHE_PASSWORD değerini belirleyin
make dev-start
```

Ayrıca [2. Adımda](#2-adım-ayar-dosyalarınızı-oluşturun) oluşturduğunuz `server/.env` dosyasını, `ADMIN_JWT_SECRET` dahil, kullanır.

| | Adres |
|---|---|
| Web sitesi | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| API deneme sayfası (Swagger) | http://localhost:8080/swagger/index.html |

Geliştirme sürümü de normal sürüm de 8080 portunu kullanır; bu yüzden birini başlatmadan önce diğerini durdurun. `server/.env` dosyasını değiştirdikten sonra `make dev-restart` komutunu çalıştırın.

### Docker olmadan

[Go](https://go.dev/dl/) (`server/go.mod` dosyasında yazan sürüm), [Air](https://github.com/air-verse/air), [Node.js](https://nodejs.org) 24 ve bilgisayarınızda çalışan Redis veya Valkey gerekir.

Backend, ayar dosyasını yalnızca Docker içinde okur. Docker dışında önce ayarları terminalinize yükleyin.

Bir terminalde backend'i başlatın:

```bash
set -a; . server/.env; set +a
export CACHE_ADDR=localhost:6379
make local-run-backend
```

İkinci bir terminalde web sitesini başlatın:

```bash
cd web/website && npm install && cd ../..
make local-run-frontend
```

Sayfa önizlemeleri, bilgisayarınızdaki Chrome'u veya Chromium'u kullanır. Redis veya Valkey çalışmıyorsa kontroller yine çalışır, ama sonuçlar kaydedilmez ve istek sınırı olmaz.

### Tüm komutlar

Her komutu görmek için `make help` komutunu çalıştırın. Başlıcaları:

| Komut | Ne yapar |
|---|---|
| `make start` / `make dev-start` | Derler ve başlatır |
| `make up` / `make dev-up` | Derlemeden başlatır |
| `make down` / `make dev-down` | Durdurur |
| `make logs` / `make dev-logs` | Logları gösterir |
| `make start-b` | Web sitesi dışındaki her şeyi derler ve başlatır |
| `make dev-restart` | Geliştirme sürümünü yeniden başlatır |
| `make ps` | Geliştirme konteynerlerini listeler |
| `make sh-backend` | Geliştirme backend'inin içinde bir terminal açar |
| `make doctor` | Docker ve Go'nun kurulu olup olmadığına bakar |
| `make ci` | Tüm denetimleri ve testleri çalıştırır. Bkz. [Testler](testing.md) |

### make olmadan

`make` kuramıyorsanız bunun yerine şunları kullanın:

```bash
# Normal sürüm: başlat, logları göster, durdur
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
docker compose -f docker/prod/docker-compose.prod.yml logs -f
docker compose -f docker/prod/docker-compose.prod.yml down

# Geliştirme sürümü: başlat, logları göster, durdur
docker compose -f docker/dev/docker-compose.dev.yml up -d --build
docker compose -f docker/dev/docker-compose.dev.yml logs -f
docker compose -f docker/dev/docker-compose.dev.yml down
```

### Chrome eklentisi

[Eklentinin kendi rehberine](chrome-extension.md) bakın.

<!-- translated from docs/setup.md ca901f71b7a0 -->
