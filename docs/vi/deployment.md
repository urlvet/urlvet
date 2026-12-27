# Triển khai

<!-- languages -->

[English](../deployment.md) · [中文](../zh/deployment.md) · [Español](../es/deployment.md) · [Português (Brasil)](../pt-BR/deployment.md) · [日本語](../ja/deployment.md) · [Français](../fr/deployment.md) · [Русский](../ru/deployment.md) · [Deutsch](../de/deployment.md) · [한국어](../ko/deployment.md) · [Bahasa Indonesia](../id/deployment.md) · [Türkçe](../tr/deployment.md) · **Tiếng Việt**

<!-- /languages -->

Trang này hướng dẫn bạn đưa url.vet lên một máy chủ, để người khác có thể dùng nó tại địa chỉ web của riêng bạn với kết nối bảo mật `https://`.

Việc này mất khoảng một giờ. Bạn sẽ gõ lệnh trên máy chủ, nhưng có thể sao chép tất cả từ đây. Nếu bạn chỉ muốn dùng url.vet trên máy tính của mình, hãy làm theo trang [Cài đặt](setup.md).

## Bạn cần gì

- **Một máy chủ.** Đây là một máy tính luôn bật, thuê từ các công ty như DigitalOcean hoặc Hetzner. Hãy chọn máy chạy Ubuntu 22.04 (hoặc Debian 12) trở lên và có ít nhất 2 GB bộ nhớ.
- **Một tên miền**, chẳng hạn `yourdomain.com`.
- **Docker** trên máy chủ, phiên bản 24 trở lên. Làm theo [hướng dẫn của Docker](https://docs.docker.com/engine/install/).
- **git**, **make** và **openssl**: `sudo apt install -y git make openssl`

### Trỏ tên miền về máy chủ

Bạn cần hai địa chỉ, một cho trang web và một cho backend, phần thực hiện việc kiểm tra:

| Địa chỉ | Dùng cho |
|---|---|
| `yourdomain.com` | Trang web |
| `api.yourdomain.com` | Backend (API) |

Ở nơi bạn quản lý tên miền, mở phần thiết lập DNS và thêm một **bản ghi A** cho mỗi địa chỉ, với giá trị là địa chỉ IP của máy chủ. Có thể mất từ vài phút đến một giờ để có hiệu lực.

Ở mọi chỗ trên trang này, hãy thay `yourdomain.com` bằng tên miền của bạn.

---

## 1. Tải về và thiết lập

Kết nối tới máy chủ bằng `ssh`, rồi tải url.vet:

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

**Tạo tệp thiết lập của backend:**

```bash
cp server/.env.example server/.env
```

Mở tệp bằng `nano server/.env` và thay đổi năm dòng sau. Giữ nguyên các dòng khác. Để lưu, nhấn `Ctrl+O`, rồi `Enter`. Để đóng, nhấn `Ctrl+X`.

```env
ENV=PROD
CORS_ALLOWED_ORIGINS=https://yourdomain.com
ADMIN_PASSWORD_HASH='<mã băm mật khẩu của bạn>'
ADMIN_JWT_SECRET=<một chuỗi bí mật ngẫu nhiên>
LOG_DIR=data/logs
```

| Thiết lập | Điền gì vào đó |
|---|---|
| `ENV` | `PROD`, dành cho máy chủ thật |
| `CORS_ALLOWED_ORIGINS` | Địa chỉ trang web của bạn, có `https://` và không có `/` ở cuối |
| `ADMIN_PASSWORD_HASH` | Phiên bản đã xáo trộn của mật khẩu quản trị. Xem [cách tạo](security.md#đặt-mật-khẩu) |
| `ADMIN_JWT_SECRET` | Kết quả của lệnh `openssl rand -hex 32` |
| `LOG_DIR` | `data/logs`, để log được giữ lại khi bạn cập nhật |

**Tạo mật khẩu cho cache.** Lệnh này tạo một mật khẩu ngẫu nhiên và lưu lại:

```bash
echo "CACHE_PASSWORD=$(openssl rand -hex 32)" > docker/prod/.env
```

**Cho trang web biết backend ở đâu:**

```bash
echo "PUBLIC_BASE_URL=https://api.yourdomain.com/api/v1" > web/website/.env
```

Đừng bỏ qua bước này. Thiếu nó, trang web vẫn mở nhưng mọi lượt kiểm tra đều lỗi.

**Thêm các danh sách mối đe dọa khác (không bắt buộc).** url.vet đã dùng sẵn danh sách liên kết lừa đảo của PhishTank. Bạn có thể thêm các danh sách khác bằng khóa miễn phí. Xem [Danh sách mối đe dọa](configuration.md#danh-sách-mối-đe-dọa-cũng-trong-serverenv), và đọc quy định của từng nguồn về việc ai được phép dùng.

> **Giữ kín các chuỗi bí mật.** Các thiết lập của bạn được sao chép vào image Docker khi build url.vet. Đừng tải image của backend lên nơi công khai như Docker Hub.

---

## 2. Khởi động hệ thống

```bash
make start
```

Lần đầu mất vài phút. Lệnh này khởi động bốn phần, gọi là container: trang web, backend, cache và một trình duyệt Chrome để chụp ảnh xem trước trang.

Kiểm tra xem cả bốn có đang chạy không:

```bash
docker compose -f docker/prod/docker-compose.prod.yml ps
```

Bạn sẽ thấy `urlvet-web`, `urlvet-backend`, `urlvet-valkey` và `urlvet-chrome`. Sau đó kiểm tra xem backend có trả lời không:

```bash
curl http://localhost:8080/health
```

Bạn sẽ thấy `{"status":"ok"}`. Nếu không, hãy xem [Khắc phục sự cố](troubleshooting.md).

---

## 3. Reverse proxy (Caddy)

url.vet đang chạy, nhưng mới chỉ bên trong máy chủ của bạn. *Reverse proxy* giống như cửa trước: nó đón khách truy cập tại địa chỉ web của bạn, thiết lập kết nối bảo mật `https://` rồi chuyển họ đến url.vet.

Chúng tôi khuyên dùng [Caddy](https://caddyserver.com), vì nó tự lấy và gia hạn chứng chỉ bảo mật cho bạn.

**Cài Caddy** trực tiếp trên máy chủ, không phải trong Docker:

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install caddy
```

**Khai báo hai địa chỉ của bạn.** Mở tệp thiết lập của Caddy bằng `sudo nano /etc/caddy/Caddyfile`, xóa hết nội dung có sẵn rồi dán đoạn sau, thay bằng tên miền của bạn:

```
yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080
}
```

**Nạp thiết lập mới:**

```bash
sudo systemctl reload caddy
```

Bây giờ hãy mở `https://yourdomain.com` và kiểm tra một liên kết. Lần truy cập đầu tiên có thể mất vài giây trong lúc Caddy lấy chứng chỉ.

Tiếp theo, hãy [thiết lập tường lửa](#5-tường-lửa). Bỏ qua phần ngay sau đây, trừ khi bạn dùng Cloudflare.

### Khi dùng Cloudflare

Bạn chỉ cần phần này nếu dùng Cloudflare và đã bật biểu tượng đám mây màu cam.

**Lý do:** khi đó khách truy cập đến máy chủ của bạn thông qua Cloudflare, nên Caddy thấy địa chỉ của Cloudflare thay vì địa chỉ của họ. url.vet giới hạn số yêu cầu mà mỗi địa chỉ được gửi, nên những người xa lạ sẽ dùng chung một giới hạn và chặn lẫn nhau. Các thiết lập này chuyển tiếp địa chỉ thật của từng khách truy cập.

Dùng đoạn này làm toàn bộ Caddyfile. Nó cần Caddy 2.7 trở lên:

```
{
    servers {
        # Các dải địa chỉ của Cloudflare lấy từ https://www.cloudflare.com/ips/ (chúng hiếm khi
        # thay đổi; hãy xem lại trang đó khi nâng cấp).
        trusted_proxies static 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32
        client_ip_headers CF-Connecting-IP
    }
}

yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080 {
        # {client_ip} là CF-Connecting-IP với yêu cầu đến từ Cloudflare, và là
        # địa chỉ kết nối với mọi yêu cầu khác, nên một yêu cầu gửi thẳng
        # tới máy chủ không thể giả mạo IP khác.
        header_up X-Forwarded-For {client_ip}
    }
}
```

Sau đó chạy `sudo systemctl reload caddy`. Bạn không cần thay đổi gì trong url.vet.

- **Đừng đặt `TRUSTED_PLATFORM=cloudflare`** với cách thiết lập này. Nó sẽ cho phép bất kỳ ai kết nối thẳng tới máy chủ của bạn giả mạo địa chỉ của họ.
- Danh sách địa chỉ của Cloudflare hiếm khi thay đổi, nhưng hãy đối chiếu với [trang của họ](https://www.cloudflare.com/ips/) khi bạn cập nhật. Nếu bạn build Caddy kèm module [caddy-cloudflare-ip](https://github.com/WeidiDeng/caddy-cloudflare-ip), `trusted_proxies cloudflare` sẽ tự giữ danh sách luôn mới.

---

## 4. Dùng nginx thay thế

Bỏ qua phần này nếu bạn dùng Caddy. Nếu bạn đang dùng nginx, hãy dùng các thiết lập sau:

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
        # Bắt buộc: thiếu dòng này, nginx sẽ chuyển tiếp nguyên X-Forwarded-For
        # mà client gửi lên, và backend đọc giá trị đó trước tiên.
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

Lấy chứng chỉ bằng [Certbot](https://certbot.eff.org), công cụ miễn phí:

```bash
sudo certbot --nginx -d yourdomain.com -d api.yourdomain.com
```

**Nếu bạn dùng Cloudflare**, nginx cũng cần biết địa chỉ thật của từng khách truy cập. Hãy dùng [module realip](https://nginx.org/en/docs/http/ngx_http_realip_module.html) của nó: thêm một dòng `set_real_ip_from` cho mỗi [dải địa chỉ của Cloudflare](https://www.cloudflare.com/ips/), rồi thêm `real_ip_header CF-Connecting-IP;`.

---

## 5. Tường lửa

Tường lửa quyết định *cổng* nào, tức là cánh cửa nào, trên máy chủ của bạn được mở ra internet. Khách truy cập chỉ cần hai cổng: **80** và **443**. Bản thân bạn cũng cần cổng **22** để kết nối tới máy chủ. Mọi cổng khác nên được đóng.

**Hãy dùng tường lửa trong bảng điều khiển của công ty cho thuê máy chủ.** Cho phép lưu lượng đi vào ở các cổng 22, 80 và 443, và chặn phần còn lại. Để mở lưu lượng đi ra, vì url.vet phải truy cập các trang mà nó kiểm tra.

> **Tường lửa có sẵn của Linux (UFW) là không đủ ở đây.** Docker đi vòng qua nó, nên cổng 8080 và 3000 vẫn mở ngay cả khi UFW báo là đã đóng.

Nếu công ty cho thuê máy chủ không có tường lửa, hãy đóng hai cổng đó trong `docker/prod/docker-compose.prod.yml`. Đổi `"8080:8080"` thành `"127.0.0.1:8080:8080"` và `"3000:80"` thành `"127.0.0.1:3000:80"`, rồi chạy `make start`. Caddy và nginx vẫn truy cập được, vì chúng nằm trên cùng máy chủ. Nếu sau này `git pull` báo lỗi về tệp này, hãy chạy `git stash`, `git pull` và `git stash pop` để cập nhật mà vẫn giữ thay đổi của bạn.

Bạn cũng có thể dùng thêm UFW cho mọi thứ bên ngoài Docker. Hãy cho phép cổng 22 trước, nếu không bạn sẽ tự khóa mình ở ngoài:

```bash
sudo ufw allow 22/tcp    # kết nối của chính bạn tới máy chủ
sudo ufw allow 80/tcp    # http
sudo ufw allow 443/tcp   # https
sudo ufw enable
```

**Nếu bạn dùng `TRUSTED_PLATFORM`, hãy đảm bảo chỉ nền tảng đó mới truy cập được backend, chẳng hạn bằng một tường lửa chỉ cho phép các dải IP của nó.** Hầu hết mọi người không dùng thiết lập này. Nó dành cho trường hợp một dịch vụ như Cloudflare kết nối thẳng tới backend, không có Caddy hay nginx trên máy chủ của bạn. Với Cloudflare, chỉ cho phép cổng 80 và 443 từ [các địa chỉ của Cloudflare](https://www.cloudflare.com/ips/). Nếu không, bất kỳ ai tìm ra địa chỉ IP của máy chủ đều có thể giả mạo địa chỉ của họ và lách qua giới hạn số yêu cầu.

---

## 6. Cập nhật

1. Đọc [nhật ký thay đổi](../../CHANGELOG.md) (tiếng Anh) để biết có gì mới.
2. Nếu số ở giữa của phiên bản thay đổi, chẳng hạn `0.4` thành `0.5`, hãy [sao lưu](maintenance.md#sao-lưu-và-khôi-phục) trước. Những phiên bản này có thể yêu cầu bạn thay đổi một thiết lập.
3. Cập nhật:

```bash
git pull
make start
```

Trang web sẽ tạm ngừng trong chốc lát khi khởi động lại.

Để chỉ cập nhật backend:

```bash
docker compose -f docker/prod/docker-compose.prod.yml up -d --build backend
```

---

## 7. Giám sát

Để xem url.vet đang làm gì ngay lúc này, chạy lệnh sau và nhấn `Ctrl+C` để thoát:

```bash
make logs
```

Nếu bạn dùng [Prometheus](https://prometheus.io) để vẽ biểu đồ cho các máy chủ, nó có thể đọc số liệu của url.vet từ `http://localhost:8080/metrics`. Địa chỉ đó chỉ dùng được từ chính máy chủ hoặc từ mạng riêng; bất kỳ ai khác sẽ nhận được trang "không tìm thấy". [Trang Hiệu năng](performance.md#số-liệu-prometheus) liệt kê các số liệu.

## Tiếp theo là gì?

- [Bảo trì](maintenance.md): sao lưu, log và xóa kết quả đã lưu
- [Khắc phục sự cố](troubleshooting.md): khi có thứ gì đó không hoạt động

<!-- translated from docs/deployment.md 9452ddd9fb4c -->
