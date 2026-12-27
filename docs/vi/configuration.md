# Cấu hình

<!-- languages -->

[English](../configuration.md) · [中文](../zh/configuration.md) · [Español](../es/configuration.md) · [Português (Brasil)](../pt-BR/configuration.md) · [日本語](../ja/configuration.md) · [Français](../fr/configuration.md) · [Русский](../ru/configuration.md) · [Deutsch](../de/configuration.md) · [한국어](../ko/configuration.md) · [Bahasa Indonesia](../id/configuration.md) · [Türkçe](../tr/configuration.md) · **Tiếng Việt**

<!-- /languages -->

Trang này liệt kê mọi thiết lập bạn có thể thay đổi. Hầu hết mọi người chỉ cần vài cái: hãy bắt đầu với [những thiết lập quan trọng nhất](#những-thiết-lập-quan-trọng-nhất) và để yên phần còn lại.

## Cách hoạt động của các thiết lập

Các thiết lập nằm trong những tệp văn bản nhỏ tên là `.env`. Mỗi dòng có một tên, dấu bằng và một giá trị, không có dấu cách quanh dấu `=`:

```
PORT=8080
```

Có ba tệp:

| Tệp | Dùng cho | Tạo bằng cách sao chép |
|---|---|---|
| `server/.env` | Backend, phần thực hiện việc kiểm tra | `server/.env.example` |
| `docker/prod/.env` | Mật khẩu của cache | `docker/prod/.env.sample` |
| `web/website/.env` | Trang web | `web/website/.env.sample` |

Bản phát triển dùng `docker/dev/.env` thay cho `docker/prod/.env`.

**Sau khi đổi một thiết lập, hãy chạy `make start`.** Các thiết lập được sao chép vào khi build url.vet, nên chỉ khởi động lại là không đủ. Với bản phát triển, chạy `make dev-restart`.

Các tệp này chứa chuỗi bí mật. Đừng chia sẻ hay tải chúng lên bất kỳ đâu.

## Những thiết lập quan trọng nhất

| Thiết lập | Tệp | Khi nào bạn cần |
|---|---|---|
| `ADMIN_JWT_SECRET` | `server/.env` | Luôn luôn. Thiếu nó, backend không khởi động |
| `CACHE_PASSWORD` | `docker/prod/.env` | Luôn luôn |
| `ADMIN_PASSWORD_HASH` | `server/.env` | Để dùng trang quản trị |
| `CORS_ALLOWED_ORIGINS` | `server/.env` | Khi người khác dùng bản của bạn qua internet |
| `PUBLIC_BASE_URL` | `web/website/.env` | Khi người khác dùng bản của bạn qua internet |

Để tạo một chuỗi bí mật ngẫu nhiên, chạy `openssl rand -hex 32`.

## Backend (`server/.env`)

### Thiết lập chung

| Thiết lập | Nếu để trống | Tác dụng |
|---|---|---|
| `ENV` | Chạy ở chế độ thông thường | `DEV` hiển thị log chi tiết hơn, có màu, và thêm một trang thử nghiệm cho lập trình viên. Dùng `PROD` trên máy chủ thật |
| `PORT` | `8080` | Cổng mà backend lắng nghe. Docker đặt sẵn cho bạn |
| `CORS_ALLOWED_ORIGINS` | Cho phép mọi trang web | Những trang web nào được dùng backend của bạn. Ghi địa chỉ đầy đủ của trang web, chẳng hạn `https://yourdomain.com`, không có `/` ở cuối. Ngăn cách nhiều địa chỉ bằng dấu phẩy. Nếu trang web của chính bạn không có trong danh sách, việc kiểm tra trên đó sẽ lỗi |
| `CHROME_URL` | Dùng Chrome trên cùng máy tính | Nơi tìm Chrome dùng để chụp ảnh xem trước trang. Docker đặt sẵn cho bạn |
| `REPORTS_FILE` | `data/reports.jsonl` | Nơi lưu các báo cáo "kết quả này sai" mà mọi người gửi |

### Trang quản trị

| Thiết lập | Nếu để trống | Tác dụng |
|---|---|---|
| `ADMIN_JWT_SECRET` | **Backend không khởi động** | Chuỗi bí mật ngẫu nhiên giúp quản trị viên duy trì đăng nhập một cách an toàn |
| `ADMIN_PASSWORD_HASH` | Không ai đăng nhập được | Phiên bản đã xáo trộn của mật khẩu quản trị. Xem [cách tạo](security.md#đặt-mật-khẩu). Giữ lại hai dấu nháy đơn bao quanh nó |

### Log

| Thiết lập | Nếu để trống | Tác dụng |
|---|---|---|
| `LOG_DIR` | Không lưu tệp log nào | Thư mục chứa các tệp log, mỗi ngày một tệp. Trên máy chủ, dùng `data/logs`: tệp ở bất kỳ nơi nào khác sẽ mất trong lần cập nhật tiếp theo |
| `LOG_TIMEZONE` | `UTC` | Múi giờ cho thời gian trong log, chẳng hạn `Asia/Kolkata` hoặc `America/New_York` |

### Cache

Cache (bộ nhớ đệm) ghi nhớ các kết quả gần đây, nên kiểm tra lại cùng một liên kết sẽ có kết quả ngay. Nó chạy trên một chương trình tên là Valkey, hoạt động giống như Redis.

Với Docker, bạn có thể bỏ qua các thiết lập này. Docker tự đặt hai thiết lập đầu, dùng mật khẩu trong `docker/prod/.env`.

| Thiết lập | Nếu để trống | Tác dụng |
|---|---|---|
| `CACHE_ADDR` | `urlvet-valkey-dev:6379` | Vị trí của cache. Khi không dùng Docker, đặt là `localhost:6379` |
| `CACHE_PASSWORD` | Không có mật khẩu | Mật khẩu của cache |
| `CACHE_DB` | `0` | Dùng cơ sở dữ liệu số mấy |
| `CACHE_POOL_SIZE` | `50` | Số kết nối tới cache có thể mở cùng lúc |
| `CACHE_MIN_IDLE_CONNS` | `10` | Số kết nối luôn giữ sẵn |

### IP của khách truy cập và giới hạn yêu cầu

Để ngăn lạm dụng, mỗi khách truy cập được gửi 20 yêu cầu mỗi phút. url.vet phân biệt các khách truy cập bằng địa chỉ IP, con số nhận diện một kết nối trên internet.

**Hầu hết mọi người không cần thay đổi gì ở đây.** Hãy tìm trường hợp của bạn:

| Trường hợp của bạn | Cần làm gì |
|---|---|
| Bạn chỉ dùng url.vet trên máy tính của mình | Không cần làm gì |
| Caddy, nginx hoặc Traefik trên cùng máy chủ | Không cần làm gì. Với nginx, sao chép thiết lập từ trang [Triển khai](deployment.md#4-dùng-nginx-thay-thế) |
| Cloudflare đứng trước Caddy hoặc nginx | Không cần làm gì ở đây, nhưng hãy [thay đổi thiết lập của proxy](deployment.md#khi-dùng-cloudflare) |
| Proxy nằm trên một máy khác | Không cần làm gì nếu nó có địa chỉ riêng. Nếu không, đặt `TRUSTED_PROXIES=<địa chỉ của proxy>` |
| Cloudflare kết nối thẳng tới backend | `TRUSTED_PLATFORM=cloudflare`, và [thiết lập tường lửa](deployment.md#5-tường-lửa) |
| Fly.io hoặc Google App Engine | `TRUSTED_PLATFORM=flyio` hoặc `TRUSTED_PLATFORM=google-app-engine` |
| Hoàn toàn không có proxy | Không cần làm gì, hoặc đặt `TRUSTED_PROXIES=none` nếu muốn nghiêm ngặt |

**Proxy là gì?** Một chương trình như Caddy hoặc nginx, đứng trước url.vet và chuyển khách truy cập đến url.vet.

**Vì sao có thiết lập này.** Khi đứng sau proxy, mọi khách truy cập đều có vẻ đến từ địa chỉ của proxy. Vì vậy proxy thêm một ghi chú vào mỗi yêu cầu (một header tên là `X-Forwarded-For` hoặc `X-Real-IP`) có địa chỉ thật của khách truy cập. Nhưng ai cũng có thể viết một ghi chú giả và lần nào cũng giả làm khách mới. Vì thế url.vet chỉ tin ghi chú từ các proxy mà nó tin cậy.

| Thiết lập | Nếu để trống | Tác dụng |
|---|---|---|
| `TRUSTED_PROXIES` | Tin cậy máy tính này và các mạng riêng | Những proxy nào đáng tin: các địa chỉ hoặc dải IP, ngăn cách bằng dấu phẩy. `none` không tin ai cả. `all` tin tất cả, khiến ai cũng lách được giới hạn |
| `TRUSTED_PLATFORM` | Không dùng | Dành cho dịch vụ như Cloudflare kết nối *thẳng* tới backend: `cloudflare`, `flyio`, `google-app-engine`, hoặc tên của một header |

Những điều nên biết:

- **Nếu mọi người cùng chạm giới hạn một lúc**, backend đang thấy địa chỉ proxy của bạn thay vì địa chỉ của khách truy cập. Nó cũng ghi một cảnh báo trong log. Hãy thêm proxy của bạn vào `TRUSTED_PROXIES`.
- **`TRUSTED_PROXIES` thay thế danh sách mặc định** chứ không thêm vào đó, nên hãy ghi mọi proxy bạn dùng.
- **Nếu bạn dùng `TRUSTED_PLATFORM`, hãy đảm bảo chỉ nền tảng đó mới truy cập được backend**, chẳng hạn bằng một tường lửa chỉ cho phép các dải IP của nó. Nếu không, bất kỳ ai kết nối trực tiếp đều có thể giả mạo địa chỉ. Trên máy chủ thuê, hãy dùng [tường lửa của nhà cung cấp](deployment.md#5-tường-lửa), vì Docker đi vòng qua tường lửa có sẵn trong Linux (UFW).
- **Nếu có một proxy trên máy chủ của bạn nằm giữa nền tảng và url.vet**, đừng dùng `TRUSTED_PLATFORM`. Thay vào đó, hãy thay đổi thiết lập của proxy.
- **Mạng riêng bao gồm cả mạng ở nhà hoặc văn phòng của bạn.** Ai đó trong mạng đó có thể giả mạo địa chỉ. Nếu bạn lo ngại, hãy đặt `TRUSTED_PROXIES` chỉ gồm địa chỉ proxy của bạn.

<details>
<summary>Chi tiết kỹ thuật</summary>

Các địa chỉ được tin cậy mặc định là `127.0.0.0/8`, `::1`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` và `fc00::/7`. Một proxy chạy trên máy chứa Docker kết nối từ gateway của Docker (`172.17.0.1` hoặc tương tự), nên cũng nằm trong số này.

`X-Forwarded-For` được đọc từ phải sang trái. Backend bỏ qua các địa chỉ được tin cậy và dùng địa chỉ đầu tiên mà nó không tin cậy, nên những gì khách truy cập thêm vào phía trước không bao giờ được đọc tới. Khi khởi động, backend ghi vào log những địa chỉ mà nó tin cậy.

</details>

### Danh sách mối đe dọa (cũng trong `server/.env`)

Đây là các danh sách (threat feed) liên kết đã bị báo cáo là lừa đảo hoặc chứa phần mềm độc hại. url.vet tải chúng về và so sánh mọi liên kết với chúng. Nó cũng có thể hỏi Google.

PhishTank hoạt động mà không cần thiết lập gì. Các nguồn khác là tùy chọn, và **mỗi nguồn có quy định riêng về việc ai được phép dùng**, nên hãy xem cột đó trước.

| Nguồn | Thiết lập | Chi phí | Ai được phép dùng |
|---|---|---|---|
| [PhishTank](https://phishtank.org) | `FEED_PHISHTANK`. Đã bật sẵn; `0` để tắt | Miễn phí, không cần tài khoản | Bất kỳ ai, kể cả doanh nghiệp |
| [URLhaus](https://auth.abuse.ch) | `URLHAUS_AUTH_KEY`. Thêm khóa của bạn để bật | Khóa miễn phí, không cần thẻ | Mục đích phi lợi nhuận. Doanh nghiệp cần đăng ký gói Spamhaus |
| Google Safe Browsing | `SAFE_BROWSING_API_KEY`. Thêm khóa của bạn để bật | Miễn phí, không cần thẻ | Chỉ dùng phi thương mại |
| Google Web Risk | `WEBRISK_API_KEY`. Thêm khóa của bạn để bật | Cần tài khoản thanh toán. Miễn phí 100.000 lượt kiểm tra mỗi tháng, sau đó 0,50 USD cho mỗi 1.000 lượt | Bất kỳ ai, kể cả doanh nghiệp |
| OpenPhish | `FEED_OPENPHISH`. `1` để bật | Miễn phí | Chỉ dùng cá nhân hoặc nghiên cứu học thuật. Dùng nó để bảo vệ khách hàng thì cần họ cho phép bằng văn bản |

**Còn quyền riêng tư thì sao?** Danh sách của PhishTank, URLhaus và OpenPhish được tải về, nên không ai biết bạn kiểm tra liên kết nào. Safe Browsing chỉ nhận một mẩu ngắn đã xáo trộn của mỗi liên kết, quá ít để biết đó là liên kết nào. **Web Risk nhận toàn bộ liên kết.** PhishTank chỉ được hỏi trực tiếp về một liên kết khi danh sách của nó chưa tải xong.

Các thiết lập khác:

| Thiết lập | Nếu để trống | Tác dụng |
|---|---|---|
| `PHISHTANK_API_KEY` | Danh sách cập nhật mỗi 6 giờ | Cập nhật danh sách mỗi giờ. Hiện PhishTank không nhận tài khoản mới |
| `PHISHTANK_USER_AGENT` | Dùng một tên chung | Cách url.vet tự giới thiệu. PhishTank yêu cầu dạng `phishtank/<tên người dùng của bạn>` |
| `FEEDS_DIR` | `data/feeds` | Nơi lưu các danh sách đã tải |
| `THREAT_LOOKUPS` | Mọi thứ ở trên hoạt động bình thường | `0` tắt mọi danh sách và mọi lượt hỏi Google, để thử khả năng phát hiện của chính url.vet |

Nếu bạn dùng url.vet theo giấy phép thương mại, bạn vẫn phải tuân theo quy định riêng của từng nguồn.

## Docker Compose (`docker/prod/.env`)

| Thiết lập | Tác dụng |
|---|---|
| `CACHE_PASSWORD` | Mật khẩu của cache. Docker đưa nó cho cả cache lẫn backend, nên đây là nơi duy nhất cần đặt |

Bản phát triển đọc thiết lập này từ `docker/dev/.env`.

## Trang web (`web/website/.env`)

| Thiết lập | Nếu để trống | Tác dụng |
|---|---|---|
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | Địa chỉ backend của bạn, kết thúc bằng `/api/v1`, chẳng hạn `https://api.yourdomain.com/api/v1`. Trình duyệt của khách truy cập dùng địa chỉ này, nên nó phải truy cập được từ internet |

Mọi khách truy cập đều thấy được các thiết lập bắt đầu bằng `PUBLIC_`, nên đừng bao giờ đặt chuỗi bí mật vào đó.

<!-- translated from docs/configuration.md eb1be69c6ed3 -->
