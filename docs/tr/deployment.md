# Sunucuya kurma

<!-- languages -->

[English](../deployment.md) · [中文](../zh/deployment.md) · [Español](../es/deployment.md) · [Português (Brasil)](../pt-BR/deployment.md) · [日本語](../ja/deployment.md) · [Français](../fr/deployment.md) · [Русский](../ru/deployment.md) · [Deutsch](../de/deployment.md) · [한국어](../ko/deployment.md) · [Bahasa Indonesia](../id/deployment.md) · **Türkçe** · [Tiếng Việt](../vi/deployment.md)

<!-- /languages -->

Bu sayfa, url.vet'i bir sunucuya nasıl koyacağınızı gösterir. Böylece başkaları onu sizin web adresinizde, güvenli bir `https://` bağlantısıyla kullanabilir.

Yaklaşık bir saat sürer. Sunucuya komutlar yazacaksınız, ama hepsini buradan kopyalayabilirsiniz. url.vet'i yalnızca kendi bilgisayarınızda istiyorsanız bunun yerine [Kurulum](setup.md) sayfasını izleyin.

## Neler gerekir

- **Bir sunucu.** Bu, DigitalOcean veya Hetzner gibi bir şirketten kiralanan, her zaman açık bir bilgisayardır. Ubuntu 22.04 (veya Debian 12) ya da daha yenisini çalıştıran ve en az 2 GB belleği olan birini seçin.
- **Bir alan adı**, örneğin `yourdomain.com`.
- Sunucuda **Docker**, sürüm 24 veya daha yenisi. [Docker'ın talimatlarını](https://docs.docker.com/engine/install/) izleyin.
- **git**, **make** ve **openssl**: `sudo apt install -y git make openssl`

### Alan adınızı sunucuya yönlendirin

Biri web sitesi, diğeri kontrolleri yapan backend için olmak üzere iki adres gerekir:

| Adres | Ne için kullanılır |
|---|---|
| `yourdomain.com` | Web sitesi |
| `api.yourdomain.com` | Backend (API) |

Alan adınızı yönettiğiniz yerde DNS ayarlarını açın ve her biri için bir **A kaydı** ekleyin; değer olarak sunucunuzun IP adresini yazın. Çalışmaya başlaması birkaç dakika ile bir saat arasında sürebilir.

Bu sayfanın her yerinde `yourdomain.com` yerine kendi alan adınızı yazın.

---

## 1. url.vet'i indirin ve ayarlayın

`ssh` ile sunucunuza bağlanın, sonra url.vet'i indirin:

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

**Backend'in ayar dosyasını oluşturun:**

```bash
cp server/.env.example server/.env
```

Dosyayı `nano server/.env` ile açın ve şu beş satırı değiştirin. Diğerlerini olduğu gibi bırakın. Kaydetmek için `Ctrl+O`, sonra `Enter` tuşuna basın. Kapatmak için `Ctrl+X` tuşlarına basın.

```env
ENV=PROD
CORS_ALLOWED_ORIGINS=https://yourdomain.com
ADMIN_PASSWORD_HASH='<parolanızın hash değeri>'
ADMIN_JWT_SECRET=<rastgele bir gizli anahtar>
LOG_DIR=data/logs
```

| Ayar | Ne yazılacak |
|---|---|
| `ENV` | Gerçek bir sunucu için `PROD` |
| `CORS_ALLOWED_ORIGINS` | Web sitenizin adresi; `https://` ile başlar, sonunda `/` olmaz |
| `ADMIN_PASSWORD_HASH` | Yönetici parolanızın karıştırılmış hali. [Nasıl oluşturulacağına](security.md#kurulum) bakın |
| `ADMIN_JWT_SECRET` | `openssl rand -hex 32` komutunun çıktısı |
| `LOG_DIR` | Güncellediğinizde loglarınız korunsun diye `data/logs` |

**Önbellek için bir parola oluşturun.** Bu komut rastgele bir parola üretir ve kaydeder:

```bash
echo "CACHE_PASSWORD=$(openssl rand -hex 32)" > docker/prod/.env
```

**Web sitesine backend'in nerede olduğunu söyleyin:**

```bash
echo "PUBLIC_BASE_URL=https://api.yourdomain.com/api/v1" > web/website/.env
```

Bunu atlamayın. Bu ayar olmadan web sitesi açılır, ama her kontrol başarısız olur.

**Daha fazla tehdit listesi ekleyin (isteğe bağlı).** url.vet, PhishTank'in bilinen kimlik avı bağlantıları listesini zaten kullanır. Ücretsiz anahtarlarla başkalarını da ekleyebilirsiniz. [Tehdit listeleri](configuration.md#tehdit-listeleri-yine-serverenv) bölümüne bakın ve her birini kimlerin kullanabileceğine dair kuralları kontrol edin.

> **Gizli anahtarlarınızı kimseyle paylaşmayın.** Ayarlarınız, url.vet derlenirken Docker imajlarının içine kopyalanır. Backend imajını Docker Hub gibi herkese açık bir yere yüklemeyin.

---

## 2. url.vet'i başlatın

```bash
make start
```

İlk seferinde birkaç dakika sürer. Konteyner denen dört parçayı başlatır: web sitesi, backend, önbellek ve sayfa önizlemelerini alan bir Chrome tarayıcısı.

Dördünün de çalıştığını kontrol edin:

```bash
docker compose -f docker/prod/docker-compose.prod.yml ps
```

`urlvet-web`, `urlvet-backend`, `urlvet-valkey` ve `urlvet-chrome` adlarını görmelisiniz. Sonra backend'in yanıt verdiğini kontrol edin:

```bash
curl http://localhost:8080/health
```

`{"status":"ok"}` görmelisiniz. Görmüyorsanız [Sorun giderme](troubleshooting.md) sayfasına bakın.

---

## 3. Ters proxy (Caddy)

url.vet artık çalışıyor, ama yalnızca sunucunuzun içinde. *Ters proxy* (reverse proxy) ön kapıdır: web adresinize gelen ziyaretçileri karşılar, güvenli `https://` bağlantısını kurar ve onları url.vet'e iletir.

[Caddy](https://caddyserver.com) kullanmanızı öneririz, çünkü güvenlik sertifikalarını sizin yerinize alır ve yeniler.

**Caddy'yi kurun**; Docker'ın içine değil, doğrudan sunucuya:

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install caddy
```

**Ona iki adresinizi tanıtın.** Ayarlarını `sudo nano /etc/caddy/Caddyfile` ile açın, içindekileri silin ve kendi alan adınızı kullanarak şunu yapıştırın:

```
yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080
}
```

**Yeni ayarları yükleyin:**

```bash
sudo systemctl reload caddy
```

Şimdi `https://yourdomain.com` adresini açın ve bir bağlantıyı kontrol edin. Caddy sertifikayı alırken ilk ziyaret birkaç saniye sürebilir.

Ardından [güvenlik duvarını ayarlayın](#5-güvenlik-duvarı). Cloudflare kullanmıyorsanız bir sonraki bölümü atlayın.

### Cloudflare arkasında

Bu yalnızca Cloudflare'i turuncu bulut açık olarak kullanıyorsanız gerekir.

**Neden:** bu durumda ziyaretçiler sunucunuza Cloudflare üzerinden ulaşır; Caddy de onların adresleri yerine Cloudflare'in adreslerini görür. url.vet her adresin yapabileceği istek sayısını sınırlar; bu yüzden birbirini tanımayan insanlar tek bir sınırı paylaşır ve birbirini engeller. Bu ayarlar her ziyaretçinin gerçek adresini iletir.

Caddyfile dosyanızın tamamı bu olsun. Caddy 2.7 veya daha yenisi gerekir:

```
{
    servers {
        # Cloudflare'in adres aralıkları, https://www.cloudflare.com/ips/ sayfasından
        # (nadiren değişir; güncelleme yaparken o sayfaya bakın).
        trusted_proxies static 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32
        client_ip_headers CF-Connecting-IP
    }
}

yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080 {
        # {client_ip}, Cloudflare'den gelen isteklerde CF-Connecting-IP, diğer
        # her şeyde bağlanan adrestir. Böylece doğrudan sunucuya gönderilen
        # bir istek başka bir IP'ye sahipmiş gibi davranamaz.
        header_up X-Forwarded-For {client_ip}
    }
}
```

Sonra `sudo systemctl reload caddy` komutunu çalıştırın. url.vet'te bir şey değiştirmeniz gerekmez.

- Bu kurulumla **`TRUSTED_PLATFORM=cloudflare` ayarını kullanmayın**. Sunucunuza doğrudan bağlanan herkesin adresini taklit etmesine izin verir.
- Cloudflare'in adres listesi nadiren değişir, ama güncelleme yaparken [onların sayfasıyla](https://www.cloudflare.com/ips/) karşılaştırın. Caddy'yi [caddy-cloudflare-ip](https://github.com/WeidiDeng/caddy-cloudflare-ip) modülüyle derlerseniz `trusted_proxies cloudflare` listeyi sizin yerinize güncel tutar.

---

## 4. Nginx seçeneği

Caddy kullanıyorsanız bunu atlayın. Zaten nginx kullanıyorsanız bunun yerine şu ayarları kullanın:

```nginx
server {
    listen 80;
    server_name yourdomain.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

server {
    listen 443 ssl;
    server_name api.yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/api.yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        # Zorunlu: bu satır olmazsa nginx, istemcinin gönderdiği X-Forwarded-For
        # değerini olduğu gibi iletir ve backend önce onu okur.
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

Sertifikaları ücretsiz olan [Certbot](https://certbot.eff.org) ile alın:

```bash
sudo certbot --nginx -d yourdomain.com -d api.yourdomain.com
```

**Cloudflare kullanıyorsanız** nginx'in de her ziyaretçinin gerçek adresini öğrenmesi gerekir. [realip modülünü](https://nginx.org/en/docs/http/ngx_http_realip_module.html) kullanın: her [Cloudflare aralığı](https://www.cloudflare.com/ips/) için bir `set_real_ip_from` satırı, ardından `real_ip_header CF-Connecting-IP;` ekleyin.

---

## 5. Güvenlik duvarı

Güvenlik duvarı, sunucunuzdaki hangi *portların*, yani kapıların internete açık olacağına karar verir. Ziyaretçilere yalnızca ikisi gerekir: **80** ve **443**. Sizin sunucuya bağlanmanız için **22** de gerekir. Geri kalan her şey kapalı olmalıdır.

**Barındırma şirketinizin kontrol panelindeki güvenlik duvarını kullanın.** 22, 80 ve 443 portlarına gelen trafiğe izin verin, gerisini engelleyin. Giden trafiği açık bırakın, çünkü url.vet'in kontrol ettiği siteleri ziyaret etmesi gerekir.

> **Linux'un kendi güvenlik duvarı (UFW) burada yeterli değildir.** Docker onun etrafından dolaşır; UFW kapalı olduklarını söylese bile 8080 ve 3000 portları açık kalır.

Barındırma şirketinizin güvenlik duvarı yoksa bu iki portu `docker/prod/docker-compose.prod.yml` dosyasında kapatın. `"8080:8080"` ifadesini `"127.0.0.1:8080:8080"`, `"3000:80"` ifadesini `"127.0.0.1:3000:80"` yapın, sonra `make start` komutunu çalıştırın. Caddy ve nginx aynı sunucuda oldukları için bu portlara yine ulaşabilir. Daha sonraki bir `git pull` bu dosyayla ilgili hata verirse, değişikliğinizi koruyarak güncellemek için `git stash`, `git pull` ve `git stash pop` komutlarını çalıştırın.

Docker dışındaki her şey için UFW'yi de kullanabilirsiniz. Önce 22 portuna izin verin, yoksa kendinizi dışarıda bırakırsınız:

```bash
sudo ufw allow 22/tcp    # sunucuya kendi bağlantınız
sudo ufw allow 80/tcp    # http
sudo ufw allow 443/tcp   # https
sudo ufw enable
```

**`TRUSTED_PLATFORM` kullanıyorsanız backend'e yalnızca o platformun ulaşabildiğinden emin olun; örneğin yalnızca onun IP aralıklarına izin veren bir güvenlik duvarıyla.** Çoğu kişi bu ayarı kullanmaz. Bu ayar, sunucunuzda Caddy veya nginx olmadan Cloudflare gibi bir hizmetin doğrudan backend'e bağlandığı durumlar içindir. Cloudflare için 80 ve 443 portlarına yalnızca [Cloudflare'in adreslerinden](https://www.cloudflare.com/ips/) izin verin. Aksi halde sunucunuzun IP adresini bulan herkes kendi adresini taklit edip istek sınırını aşabilir.

---

## 6. Güncellemeler

1. Yenilikleri görmek için [değişiklik günlüğünü](../../CHANGELOG.md) (İngilizce) okuyun.
2. Sürümün ortadaki sayısı değişiyorsa, örneğin `0.4` sürümünden `0.5` sürümüne geçiyorsanız, önce [yedek alın](maintenance.md#yedekleme-ve-geri-yükleme). Bu sürümler bir ayarı değiştirmenizi gerektirebilir.
3. Güncelleyin:

```bash
git pull
make start
```

Yeniden başlarken site kısa bir süre kullanılamaz.

Yalnızca backend'i güncellemek için:

```bash
docker compose -f docker/prod/docker-compose.prod.yml up -d --build backend
```

---

## 7. İzleme

url.vet'in şu anda ne yaptığını görmek için bunu çalıştırın; çıkmak için `Ctrl+C` tuşlarına basın:

```bash
make logs
```

Sunucularınızın grafiklerini çizmek için [Prometheus](https://prometheus.io) kullanıyorsanız url.vet'in sayılarını `http://localhost:8080/metrics` adresinden okuyabilir. Bu adres yalnızca sunucunun kendisinden veya özel bir ağdan çalışır; diğer herkes "bulunamadı" sayfası görür. Sayıların listesi [Performans sayfasındadır](performance.md#prometheus-metrikleri).

## Sırada ne var?

- [Bakım](maintenance.md): yedekler, loglar ve kayıtlı sonuçları temizleme
- [Sorun giderme](troubleshooting.md): bir şey çalışmadığında

<!-- translated from docs/deployment.md 9452ddd9fb4c -->
