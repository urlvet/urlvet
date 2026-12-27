# Sorun giderme

<!-- languages -->

[English](../troubleshooting.md) · [中文](../zh/troubleshooting.md) · [Español](../es/troubleshooting.md) · [Português (Brasil)](../pt-BR/troubleshooting.md) · [日本語](../ja/troubleshooting.md) · [Français](../fr/troubleshooting.md) · [Русский](../ru/troubleshooting.md) · [Deutsch](../de/troubleshooting.md) · [한국어](../ko/troubleshooting.md) · [Bahasa Indonesia](../id/troubleshooting.md) · **Türkçe** · [Tiếng Việt](../vi/troubleshooting.md)

<!-- /languages -->

Sorununuzu aşağıda bulun ve adımları izleyin. Her başlık, ekranda gördüğünüz şeydir.

**Sorunun ne olduğundan emin değil misiniz?** Loglara, yani url.vet'in çalışırken yazdığı mesajlara bakın. Son birkaç satır genellikle sorunun adını söyler.

```bash
make logs        # çıkmak için Ctrl+C tuşlarına basın
```

Geliştirme sürümü için `make dev-logs` kullanın.

## url.vet başlamıyor

### `"/app/.env": not found`

**Neden:** ayar dosyanız eksik.

**Çözüm:** dosyayı oluşturun, sonra gizli anahtarlarınızı [Kurulum sayfasının 3. adımında](setup.md#3-adım-gizli-anahtarları-ekleyin) anlatıldığı gibi ekleyin.

```bash
cp server/.env.example server/.env
```

### `ADMIN_JWT_SECRET is not set`

**Neden:** zorunlu bir gizli anahtar boş; bu yüzden backend duruyor ve tekrar tekrar başlamayı deniyor.

**Çözüm:** `openssl rand -hex 32` komutunu çalıştırın, sonucu `server/.env` dosyasında `ADMIN_JWT_SECRET=` ifadesinden sonra yapıştırın, sonra `make start` komutunu çalıştırın.

### Docker'a bağlanırken `permission denied`

**Neden:** Linux'ta Docker'ı yalnızca belirli kullanıcılar kullanabilir.

**Çözüm:** kendinizi o gruba ekleyin, sonra oturumunuzu kapatıp yeniden açın. Bunu yalnızca güvendiğiniz kişiler için yapın, çünkü bilgisayar üzerinde tam denetim sağlar:

```bash
sudo usermod -aG docker $USER
```

### `Cannot connect to the Docker daemon`

**Neden:** Docker çalışmıyor.

**Çözüm:** Docker Desktop'ı açın ve çalıştığını söyleyene kadar bekleyin. Linux sunucuda `sudo systemctl start docker` komutunu çalıştırın.

### `port is already allocated`

**Neden:** başka bir program aynı portu kullanıyor. Port, kapı numarası gibidir ve her birini yalnızca bir program kullanabilir. url.vet'e 8080 ve 3000 gerekir.

**Çözüm:** bu çoğu zaman url.vet'in diğer sürümüdür. `make down` ve `make dev-down` ile ikisini de durdurun, sonra yeniden deneyin. İşe yaramazsa `docker ps` komutunu çalıştırın ve listede `8080` veya `3000` arayın.

### Bir ayarı değiştirdim ama hiçbir şey olmadı

**Neden:** ayarlar url.vet derlenirken içine kopyalanır; bu yüzden yeniden başlatmak yetmez.

**Çözüm:** `make start` komutunu çalıştırın; bu, url.vet'i yeniden derler.

## Web sitesi açılıyor ama kontroller başarısız oluyor

Önce backend'in çalışıp çalışmadığına bakın:

```bash
curl http://localhost:8080/health
```

`{"status":"ok"}` görmüyorsanız loglara bakın. Görüyorsanız web sitesi backend'e ulaşamıyor demektir. Nedenini bulmak için web sitesini açın, `F12` tuşuna basın, **Network** (Ağ) sekmesini seçin ve bir bağlantıyı kontrol edin. Başarısız istek kırmızı görünür.

### Kırmızı istek `localhost` adresine gidiyor, ama site internette

**Neden:** web sitesine API'nizin adresi hiç söylenmemiş; bu yüzden onu her ziyaretçinin kendi bilgisayarında arıyor.

**Çözüm:** adresi `web/website/.env` dosyasına yazın, sonra `make start` komutunu çalıştırın. Bkz. [Sunucuya kurma](deployment.md#1-urlveti-indirin-ve-ayarlayın).

### `CORS` veya `403` yazıyor

**Neden:** backend yalnızca listesindeki web sitelerinden gelen istekleri kabul eder ve sizinki listede yok.

**Çözüm:** `server/.env` dosyasında `CORS_ALLOWED_ORIGINS` ayarına web sitenizin adresini yazın, örneğin `https://yourdomain.com`. `https://` kısmını ekleyin, sondaki `/` işaretini yazmayın. Sonra `make start` komutunu çalıştırın.

### `mixed content` yazıyor

**Neden:** web siteniz `https://` kullanıyor, ama ona `http://` ile başlayan bir API adresi verilmiş. Tarayıcılar bunu engeller.

**Çözüm:** `web/website/.env` dosyasında `https://` adresini kullanın, sonra `make start` komutunu çalıştırın.

## Sonuçlar

### Sayfa önizlemesi yok

Karar yine de doğrudur, çünkü önizlemeler ayrıca hazırlanır. Bazı web siteleri otomatik ziyaretçileri engeller; bu yüzden birkaç önizlemenin eksik olması normaldir.

*Hiçbir* önizleme yoksa `docker ps` komutunu çalıştırın ve listede `urlvet-chrome` olup olmadığına bakın. Yoksa `make up` komutunu çalıştırın.

### Sonuç, bazı kontrollerin bitmediğini söylüyor

Bir web sitesi veya hizmet çok geç yanıt verdi. Bağlantıyı yeniden kontrol edin; tamamlanmamış sonuçlar kaydedilmez, bu yüzden yeni bir sonuç alırsınız.

Her bağlantıda oluyorsa sunucunuzun güvenlik duvarı giden trafiği engelliyor olabilir. url.vet'e giden yönde 53, 80, 443 ve 43 portları gerekir.

### Bir tespit kuralını değiştirdim ama sonuç aynı

Sonuçlar 24 saat saklanır. [Kayıtlı sonuçları temizleyin](maintenance.md#önbellek-yönetimi) ve yeniden kontrol edin.

### Karar yanlış

Bunun için üzgünüz. Sonuç sayfasındaki bildirim düğmesini kullanın veya [GitHub'da bize yazın](https://github.com/urlvet/urlvet/issues) ve bağlantıyı ekleyin.

## Sınırlar

### Herkes aynı anda "too many requests" (çok fazla istek) mesajını alıyor

**Neden:** backend tüm ziyaretçilerinizi tek bir kişi sanıyor. Bunun nedeni genellikle, onların adresi yerine proxy'nizin adresini görmesidir.

**Çözüm:** [Ziyaretçi IP adresi ve istek sınırı](configuration.md#ziyaretçi-ip-adresi-ve-istek-sınırı) bölümüne bakın.

### Loglarda `rate limiting disabled` yazıyor

**Neden:** backend başlarken önbelleğe ulaşamadı; bu yüzden istekleri sınırlamıyor.

**Çözüm:** `docker ps` komutunu çalıştırın ve `urlvet-valkey` için `healthy` yazdığından emin olun. Sonra backend'i yeniden başlatın:

```bash
docker compose -f docker/prod/docker-compose.prod.yml restart backend
```

## Yönetici sayfası

### `admin access not configured`

Henüz bir parola belirlemediniz. [Güvenlik](security.md#kurulum) sayfasına bakın.

### Parolam doğru ama kabul edilmiyor

`server/.env` dosyasını açın ve hash'in tek tırnak içinde olduğundan emin olun:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Gerekiyorsa düzeltin, sonra `make start` komutunu çalıştırın.

## Sorun hâlâ sürüyor mu?

[Tartışmalar](https://github.com/urlvet/urlvet/discussions) bölümünde sorun. Ne yaptığınızı, ne beklediğinizi ve ne olduğunu yazın, logların son satırlarını da ekleyin. **Önce parolaları ve gizli anahtarları silin.**

Bir güvenlik sorunu bulduğunuzu düşünüyorsanız bunun yerine [özel olarak bildirin](security-policy.md).

<!-- translated from docs/troubleshooting.md 417c98eb36f5 -->
