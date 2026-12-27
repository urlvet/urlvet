# Güvenlik

<!-- languages -->

[English](../security.md) · [中文](../zh/security.md) · [Español](../es/security.md) · [Português (Brasil)](../pt-BR/security.md) · [日本語](../ja/security.md) · [Français](../fr/security.md) · [Русский](../ru/security.md) · [Deutsch](../de/security.md) · [한국어](../ko/security.md) · [Bahasa Indonesia](../id/security.md) · **Türkçe** · [Tiếng Việt](../vi/security.md)

<!-- /languages -->

Bu sayfa iki konuyu ele alır: yönetici parolasını belirlemek ve url.vet'in tehlikeli bağlantıların sunucunuza zarar vermesini nasıl önlediği.

Bir güvenlik sorunu mu buldunuz? Lütfen [özel olarak bildirin](security-policy.md).

## Yönetici girişi

Yönetici sayfası (web sitenizde `/admin`), son kontrolleri, hataları ve kullanıcılardan gelen bildirimleri gösterir. Sizin seçtiğiniz tek bir parolayla korunur.

url.vet parolanın kendisini hiçbir zaman saklamaz. Bir *hash* saklar: parolanın, onu doğrulamak için kullanılabilen ama yeniden parolaya çevrilemeyen karıştırılmış hali. Biri hash'i görse bile parolanızı öğrenmiş olmaz.

### Kurulum

**1. Adım: Parolanızı hash'e dönüştürün**

Uzun bir parola seçin; dört veya daha fazla rastgele kelime iyi iş görür. Sonra şu iki yoldan birini seçin. İkisi de aynı türden bir hash verir.

| | Kimler için uygun |
|---|---|
| [A seçeneği: bir web sitesi](#a-seçeneği-bir-web-sitesi-kullanın) | En kolay yol. Komut gerekmez |
| [B seçeneği: terminal](#b-seçeneği-terminali-kullanın) | Gizliliği en iyi koruyan yol. Parolanız bilgisayarınızdan hiç çıkmaz. Mac, Linux ve WSL için |

#### A seçeneği: bir web sitesi kullanın

> **Başka hiçbir yerde kullanmadığınız yeni bir parola kullanın.** Onu, url.vet'in işletmediği bir web sitesine yazıyorsunuz. Herkese açık bir sunucu için B seçeneğini öneririz.

1. [argon2.online](https://argon2.online) adresini açın.
2. Formu doldurun:

   | Alan | Ne yazılacak |
   |---|---|
   | Plain Text Input | Parolanız |
   | Salt | Yaklaşık 16 rastgele harf ve rakam. Bunları hatırlamanız gerekmez |
   | Parallelism Factor | `4` |
   | Memory Cost | `65536` |
   | Iterations | `3` |
   | Hash Length | `32` |

3. Tür seçebiliyorsanız **Argon2id** seçin.
4. Hash'i oluşturun ve **Encoded Form** değerini kopyalayın. `$argon2id$` ile başlamalıdır. `$argon2i$` veya `$argon2d$` ile başlıyorsa türü Argon2id yapın ve yeniden deneyin.

Şimdi 2. Adıma geçin.

#### B seçeneği: terminali kullanın

Bu komutları tek tek çalıştırın:

```bash
read -rs PW
```

Parolanızı yazın ve Enter tuşuna basın. Yazarken ekranda hiçbir şey görünmez. Bu normaldir.

```bash
printf %s "$PW" | docker run --rm -i alpine sh -c \
  'apk add -q argon2 && argon2 "$(head -c 16 /dev/urandom | base64)" -id -t 3 -m 16 -p 4 -l 32 -e'
```

Bu, hash'i yazdırır: `$argon2id$` ile başlayan tek bir uzun satır. Tamamını kopyalayın. Sonra terminalin parolanızı unutmasını sağlayın:

```bash
unset PW
```

**2. Adım: Hash'i kaydedin**

`server/.env` dosyasını açın, `ADMIN_PASSWORD_HASH` satırını bulun ve hash'i tek tırnakların arasına yapıştırın:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Tek tırnakları silmeyin. Onlar olmazsa hash'in bir kısmı kaybolur ve parolanız çalışmaz.

**3. Adım: Oturumlar için bir gizli anahtarınız olduğundan emin olun**

Aynı dosyada `ADMIN_JWT_SECRET` ayarının bir değeri olmalıdır. [Kurulum rehberini](setup.md#3-adım-gizli-anahtarları-ekleyin) izlediyseniz zaten vardır. Yoksa `openssl rand -hex 32` komutunu çalıştırın ve sonucu `=` işaretinden sonra yapıştırın.

url.vet, giriş yaptıktan sonra sizi tanımak için bu gizli anahtarı kullanır. Onu daha sonra değiştirirseniz herkesin oturumu kapanır.

**4. Adım: Yeni ayarlarla yeniden başlatın**

```bash
make start
```

Windows'ta [Windows komutunu](setup.md#windowsta-çalıştırma) kullanın. Geliştirme sürümü için `make dev-restart` kullanın.

### Giriş yapma

Web sitenizde `/admin` sayfasını açın ve parolanızı girin. Oturumunuz 24 saat veya siz sekmeyi kapatana kadar açık kalır.

Bir dakika içinde 5 denemeden sonra o dakikanın bitmesini beklemeniz gerekir. Bu, parolanızı tahmin etmeye çalışan birini yavaşlatır ama durdurmaz; bu yüzden uzun bir parola yine de önemlidir.

## SSRF koruması

**Tehlike.** url.vet, yabancıların gönderdiği bağlantıları açar. Biri, yönlendiricinizin (router) ayar sayfası gibi, ağınızın *içini* gösteren bir bağlantı gönderip url.vet'in ona özel bir şey göstermesini sağlamaya çalışabilir. Bu hileye *sunucu taraflı istek sahteciliği* (server-side request forgery), kısaca SSRF denir.

**Koruma.** url.vet yalnızca herkese açık internetteki adreslere bağlanır. Üç koruma katmanı vardır:

1. **Her bağlantı kontrol edilir.** Backend bir yere bağlanmadan önce adresi sorgular ve özel bir adresse reddeder. Sonra tam olarak kontrol ettiği adrese bağlanır; böylece arada adres değiştirilemez.
2. **Chrome da kontrol edilir.** Sayfa önizlemelerini gerçek bir Chrome tarayıcısı alır ve bir sayfa, açıldıktan sonra başka adresleri yüklemeye çalışabilir. Chrome'un tüm trafiği, backend'de aynı kuralı uygulayan bir filtreden geçer.
3. **Chrome kapalı tutulur.** Kendi özel Docker ağında çalışır; o filtre dışında internete, önbelleğe veya diğer hizmetlerinize ulaşmasının hiçbir yolu yoktur.

## Web sitesi koruması

Web sitesi, tarayıcılara iki ek kural verir:

- **Başka web siteleri url.vet'i kendi sayfalarının içinde gösteremez.** Aksi halde biri, yönetici sayfasını kendi sayfasının altına gizleyip sizi ona tıklamanız için kandırabilirdi.
- **Yalnızca web sitesinin kendi betikleri çalışabilir.** Biri bir sayfaya gizlice kod sokmayı başarsa bile tarayıcı onu çalıştırmayı reddeder.

## Geliştiriciler için

- Kontrol, `server/internal/service/checks/safedial.go` dosyasındaki `SafeDialContext` işlevidir. Bir bağlantıdan veya başka bir sunucunun yanıtından alınan bir adrese bağlanan yeni kod, `SafeDialContext` veya `NewSafeHTTPClient` kullanmak zorundadır.
- Chrome'un filtresi `server/internal/service/screenshot/proxy.go` dosyasındadır. Boş bir port seçer ve yalnızca Chrome'dan gelen bağlantıları kabul eder.
- Chrome'u kendiniz çalıştırıyorsanız `--force-webrtc-ip-handling-policy=disable_non_proxied_udp` seçeneğiyle başlatın; bu, bir trafik türünün (WebRTC) filtrenin etrafından dolaşmasını önler.
- `CHROME_URL`, NAT veya yük dengeleyici üzerinden değil, doğrudan Chrome'u göstermelidir, çünkü Chrome'un backend'e geri bağlanabilmesi gerekir. Bağlanamazsa önizlemeler başarısız olur. Hiçbir zaman filtresiz bir bağlantıya geçmezler.
- Web sitesinin güvenlik başlıkları `web/website/src/hooks.server.ts` dosyasında, Docker için ise `docker/prod/Caddyfile` dosyasındadır. İkisini aynı tutun. Betik kuralı (CSP) `web/website/vite.config.ts` dosyasındadır. Web sitesine bir gün başka bir yerden betik gerekirse adresini oraya ekleyin.

<!-- translated from docs/security.md da409a38b55e -->
