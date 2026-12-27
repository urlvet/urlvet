# Güvenlik politikası

<!-- languages -->

[English](../../.github/SECURITY.md) · [中文](../zh/security-policy.md) · [Español](../es/security-policy.md) · [Português (Brasil)](../pt-BR/security-policy.md) · [日本語](../ja/security-policy.md) · [Français](../fr/security-policy.md) · [Русский](../ru/security-policy.md) · [Deutsch](../de/security-policy.md) · [한국어](../ko/security-policy.md) · [Bahasa Indonesia](../id/security-policy.md) · **Türkçe** · [Tiếng Việt](../vi/security-policy.md)

<!-- /languages -->

Güvenlik sorunu, url.vet'te birinin zarar vermek için kullanabileceği bir hatadır: örneğin özel bilgileri okumak veya bir sunucuyu ele geçirmek için. Böyle bir sorun bulursanız bize bildirdiğiniz için teşekkür ederiz.

## Güvenlik açığı bildirme

**Lütfen bize özel olarak söyleyin. Herkese açık bir issue veya pull request açmayın**, çünkü sorun düzeltilmeden önce başkaları onu kullanabilir.

- **En iyi yol:** [GitHub üzerinden bildirin](https://github.com/urlvet/urlvet/security/advisories/new). Onu yalnızca url.vet'in yöneticileri görebilir.
- **Ya da e-posta gönderin:** konu kısmına "Security" yazarak [hi@url.vet](mailto:hi@url.vet) adresine. 3 gün içinde bir yanıt almazsanız spam klasörünüze bakın, sonra yeniden yazın veya GitHub'ı kullanın.

Lütfen bize şunları söyleyin:

- sorunun ne olduğunu ve birinin onunla ne yapabileceğini
- sorunun adım adım nasıl ortaya çıkarılacağını; varsa bir örnekle
- hangi sürümü test ettiğinizi ve nasıl çalıştığını (Docker ile, Cloudflare arkasında vb.)

## Sonra ne olur

1. **3 gün içinde** bildiriminizi aldığımızı yanıtlarız.
2. Sorunu kendimiz deneriz ve ne bulduğumuzu size söyleriz.
3. Sorunu düzeltir ve sizi bilgilendiririz. Sorunu doğruladıktan sonra 30 gün içinde düzeltmeyi yayımlamayı hedefleriz.
4. Sorunu açıklayan herkese açık bir duyuru olan [güvenlik bildirimi](https://github.com/urlvet/urlvet/security/advisories) (security advisory) yayımlarız ve sorun yeterince ciddiyse resmi bir numara (CVE) isteriz. İstemediğinizi söylemedikçe size adınızla teşekkür ederiz.

Lütfen bildirim yayımlanana kadar ayrıntıları kendinize saklayın. Sonrasında bu konuda yazabilirsiniz.

## Neler kapsamdadır

**Evet:** bu depodaki backend, web sitesi, Chrome eklentisi ve Docker dosyaları.

**Hayır:**

- Web sitesinin bilerek gösterdiği ayarlar, örneğin `/_app/env.js` içindeki `PUBLIC_*` değerleri
- Yalnızca url.vet yanlış kurulduğunda ortaya çıkan sorunlar; kendi belgelerimiz böyle yapmanızı söylemediyse
- Siteyi trafiğe boğmak
- Gerçekten çalışan bir örneği olmayan otomatik tarama aracı raporları

## Kendi kopyanızı çalıştırıyorsanız

- Onu [güncel tutun](deployment.md#6-güncellemeler). `main` dalındaki en son sürümü kullanın.
- Önüne Caddy gibi bir proxy koyun ve `8080`, `3000`, `6379` veya `9222` portlarını internete açmayın. Nasıl yapılacağını [Sunucuya kurma](deployment.md) sayfası gösterir.
- Cloudflare veya başka bir hizmet doğrudan backend'e bağlanıyorsa [bir ayar daha](configuration.md#ziyaretçi-ip-adresi-ve-istek-sınırı) gerekir.
- `TRUSTED_PLATFORM` kullanıyorsanız backend'e yalnızca o platformun ulaşabildiğinden emin olun; örneğin yalnızca onun IP aralıklarına izin veren bir güvenlik duvarıyla.

<!-- translated from .github/SECURITY.md 9b18a62bbfa2 -->
