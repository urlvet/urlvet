# Bảo trì

<!-- languages -->

[English](../maintenance.md) · [中文](../zh/maintenance.md) · [Español](../es/maintenance.md) · [Português (Brasil)](../pt-BR/maintenance.md) · [日本語](../ja/maintenance.md) · [Français](../fr/maintenance.md) · [Русский](../ru/maintenance.md) · [Deutsch](../de/maintenance.md) · [한국어](../ko/maintenance.md) · [Bahasa Indonesia](../id/maintenance.md) · [Türkçe](../tr/maintenance.md) · **Tiếng Việt**

<!-- /languages -->

Trang này nói về những việc giúp bản url.vet của bạn luôn khỏe mạnh: sao lưu, cập nhật, log và xóa kết quả cũ.

url.vet hầu như tự lo được. Nếu bạn chỉ làm một việc trên trang này, hãy [sao lưu](#sao-lưu-và-khôi-phục).

| Việc | Bao lâu một lần |
|---|---|
| [Sao lưu](#sao-lưu-và-khôi-phục) | Mỗi tuần, và trước các bản cập nhật lớn |
| [Cập nhật url.vet](#cập-nhật) | Khi có phiên bản mới |
| [Xóa log cũ](#xóa-log-cũ) | Thiết lập một lần rồi không phải nghĩ tới nữa |
| [Làm mới danh sách trang phổ biến](#danh-sách-xếp-hạng-tên-miền) | Vài tháng một lần |

Chạy các lệnh từ thư mục `urlvet` trên máy chủ của bạn.

---

## Sao lưu và khôi phục

### Cần sao lưu những gì

| Thứ gì | Nằm ở đâu | Có cần sao lưu? |
|---|---|---|
| Các thiết lập của bạn | `server/.env`, `docker/prod/.env`, `web/website/.env` | **Có.** Giữ kín bản sao, vì nó chứa mật khẩu của bạn |
| Báo cáo từ người dùng, log và danh sách mối đe dọa | Một volume Docker tên là `prod_backend_data` | **Có.** Báo cáo bị mất thì không lấy lại được |
| Kết quả đã lưu | Một volume Docker tên là `prod_valkey_data` | Không. Chúng sẽ có lại khi mọi người kiểm tra liên kết |

*Volume Docker* là một vùng lưu trữ mà Docker trông coi giúp bạn.

### Tạo bản sao lưu

Trước tiên, kiểm tra tên của volume:

```bash
docker volume ls
```

Tìm `prod_backend_data`. Nếu tên của bạn khác, hãy dùng tên đó trong các lệnh bên dưới. Điều này quan trọng: nếu tên sai, Docker không báo lỗi. Nó lặng lẽ tạo một volume trống rồi sao lưu chính volume trống đó.

Sau đó lưu tất cả vào một tệp:

```bash
docker run --rm \
  -v prod_backend_data:/data:ro \
  -v "$PWD":/backup \
  alpine tar czf /backup/urlvet-data-$(date +%Y%m%d).tar.gz -C /data .
```

Lệnh này tạo một tệp như `urlvet-data-20260131.tar.gz` trong thư mục bạn đang đứng. Kiểm tra xem nó có bị trống không:

```bash
tar tzf urlvet-data-$(date +%Y%m%d).tar.gz | head
```

Bạn sẽ thấy các tên như `./feeds/`, và `./reports.jsonl` nếu đã có ai gửi báo cáo. Hãy chép tệp sang một máy tính khác: bản sao lưu nằm trên cùng máy chủ sẽ không giúp gì nếu máy chủ hỏng.

### Khôi phục bản sao lưu

Việc này thay các tệp hiện tại bằng các tệp trong bản sao lưu. Đổi `YYYYMMDD` thành ngày của bản sao lưu:

```bash
docker stop urlvet-backend
docker run --rm \
  -v prod_backend_data:/data \
  -v "$PWD":/backup:ro \
  alpine tar xzf /backup/urlvet-data-YYYYMMDD.tar.gz -C /data
docker start urlvet-backend
```

---

## Cập nhật

```bash
git pull
make start
```

Hãy đọc [Triển khai: Cập nhật](deployment.md#6-cập-nhật) trước để biết cần kiểm tra gì.

Trình duyệt Chrome dùng để chụp ảnh xem trước trang được cập nhật riêng. Thỉnh thoảng hãy cập nhật nó, vì các phiên bản mới sửa những vấn đề bảo mật:

```bash
docker pull chromedp/headless-shell:latest
docker compose -f docker/prod/docker-compose.prod.yml up -d chrome
```

---

## Quản lý cache

*Cache* là nơi url.vet ghi nhớ các kết quả gần đây, nên kiểm tra cùng một liên kết hai lần sẽ có kết quả ngay. Nó tự dọn dần theo thời gian. Hãy tự xóa cache khi bạn đã thay đổi cách url.vet phát hiện và muốn thấy sự khác biệt ngay lập tức.

### Cách dễ

Mở `/admin` trên trang web của bạn, đăng nhập và vào thẻ **Cache**. Bạn có thể xóa một kết quả hoặc tất cả. Việc xóa là an toàn: url.vet chỉ cần kiểm tra lại các liên kết.

### Từ dòng lệnh

Cách này cần một công cụ nhỏ tên là `jq` (`sudo apt install jq`). Trước tiên hãy đăng nhập, dùng mật khẩu quản trị của bạn:

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" \
  -d '{"password":"your-password"}' | jq -r '.token')
```

Sau đó xóa tất cả:

```bash
curl -X DELETE http://localhost:8080/api/v1/admin/cache \
  -H "Authorization: Bearer $TOKEN"
```

Hoặc chỉ xóa kết quả của một liên kết:

```bash
curl -X DELETE "http://localhost:8080/api/v1/admin/cache/analyze_result:https://example.com" \
  -H "Authorization: Bearer $TOKEN"
```

### Thông tin được ghi nhớ bao lâu

| Thông tin | Bao lâu | Tên trong cache |
|---|---|---|
| Kết quả hoàn chỉnh | 24 giờ | `analyze_result:` |
| Thông tin đăng ký tên miền (tuổi, nhà đăng ký) | 24 giờ | `whois_lookup:` |
| Chứng chỉ bảo mật | 24 giờ | `tls_combined:` |
| Thứ hạng phổ biến | 24 giờ | `domain_rank:` |
| Nội dung trang | 3 giờ | `content_check:` |
| Chuyển hướng và trạng thái trang | 3 giờ | `http_combined:` |
| Bản ghi DNS | 3 giờ | `dns_validity:` |
| Địa chỉ IP | 3 giờ | `ip_resolution:` |
| Câu trả lời của PhishTank (chỉ hỏi khi danh sách của nó chưa tải xong) | 3 giờ | `phishtank:` |
| Google Safe Browsing | 1 giờ | `safe_browsing:` |
| Google Web Risk | 1 giờ | `webrisk:` |

Lập trình viên có thể thay đổi các khoảng thời gian này trong `server/internal/constants/ttls.go`.

### Xem bên trong cache

Dành cho lập trình viên. Lệnh này mở dòng lệnh riêng của cache:

```bash
docker exec -it urlvet-valkey redis-cli
```

```
SCAN 0 MATCH analyze_result:* COUNT 100      tìm các kết quả đã lưu
TTL "analyze_result:https://example.com"     số giây trước khi bị quên
DEL "analyze_result:https://example.com"     xóa kết quả đó
INFO memory                                  đang dùng bao nhiêu bộ nhớ
```

---

## Quản lý log

Log là các thông báo url.vet ghi lại trong lúc chạy. Chúng giúp bạn tìm ra điều gì đã sai. Địa chỉ IP và liên kết đầy đủ được lược bỏ để bảo vệ quyền riêng tư của mọi người.

### Xem log

```bash
make logs          # nhấn Ctrl+C để thoát
```

### Tệp log

Nếu `LOG_DIR=data/logs` được đặt trong `server/.env`, url.vet cũng lưu mỗi ngày một tệp log. Để đọc tệp của hôm nay:

```bash
docker exec urlvet-backend sh -c 'cat data/logs/$(date -u +%Y-%m/%d).log'
```

Để chép tất cả về thư mục bạn đang đứng:

```bash
docker cp urlvet-backend:/app/data/logs ./urlvet-logs
```

Trên máy chủ, hãy dùng đúng `data/logs`. Tệp lưu ở bất kỳ nơi nào khác sẽ mất trong lần cập nhật tiếp theo. Bản phát triển có thể dùng `LOG_DIR=logs`, khi đó tệp được lưu trong `server/logs/`.

### Xóa log cũ

url.vet không bao giờ xóa các tệp log của mình, nên chúng dần dần làm đầy ổ đĩa. Lệnh này xóa các tệp cũ hơn 30 ngày:

```bash
docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Để làm việc này vào 3:00 mỗi đêm, chạy `crontab -e` và thêm dòng sau vào cuối:

```cron
0 3 * * * docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Docker giữ bản sao riêng của các thông báo, và bản sao đó cũng lớn dần. Bạn có thể giới hạn nó bằng [thiết lập log của Docker](https://docs.docker.com/engine/logging/configure/).

---

## Mọi thứ có đang hoạt động không?

```bash
# Backend có trả lời không? Bạn sẽ thấy {"status":"ok"}
curl http://localhost:8080/health

# Cả bốn phần có đang chạy không?
docker compose -f docker/prod/docker-compose.prod.yml ps

# Chúng đang dùng bao nhiêu bộ nhớ và thời gian xử lý?
docker stats --no-stream
```

---

## Cập nhật các tệp dữ liệu

url.vet đưa ra kết luận một phần nhờ so sánh liên kết với các danh sách.

### Danh sách mối đe dọa

Đây là các danh sách liên kết lừa đảo và phần mềm độc hại đã biết. **Chúng tự cập nhật**, nên bạn không phải làm gì. Để xem lần cập nhật gần nhất là khi nào:

```bash
docker logs urlvet-backend 2>&1 | grep "threat feed"
```

Nếu tải về thất bại, url.vet tiếp tục dùng bản gần nhất và thử lại sau 30 phút. Để buộc tải lại, hãy xóa tệp của danh sách rồi khởi động lại, ví dụ với URLhaus:

```bash
docker exec urlvet-backend rm data/feeds/urlhaus.txt
docker restart urlvet-backend
```

Đừng làm việc này nhiều lần với PhishTank. Khi không có khóa, nó chỉ cho phép vài lượt tải mỗi ngày.

### Danh sách xếp hạng tên miền

Đây là danh sách một triệu trang web phổ biến nhất, lấy từ [Tranco](https://tranco-list.eu). Các trang phổ biến ít có khả năng là lừa đảo hơn. Để lấy danh sách mới nhất:

```bash
make update-ranks
make start-b
```

Lệnh đầu tải danh sách về và kiểm tra nó. Lệnh thứ hai build lại backend với danh sách đó. Thứ hạng cũ có thể còn trong cache tối đa một ngày.

### Danh sách thương hiệu

Phần này và phần tiếp theo dành cho lập trình viên.

Danh sách thương hiệu giúp url.vet nhận ra các trang giả làm một công ty nổi tiếng. Nó có hơn 500 thương hiệu và nằm trong `server/internal/constants/brands.go`. Sau khi thay đổi, hãy build lại bằng `make start-b`; bản phát triển tự nạp lại.

Mỗi thương hiệu có thể có:

- `TitleKeywords`: các cụm từ cho thấy trang tự nhận là thương hiệu đó, dù chúng xuất hiện ở đâu ("paypal", "banco santander", "vodafone login")
- `Names`: các tên ngắn mà trang bình thường cũng dùng ("vodafone", "amazon"). Chúng chỉ được tính trên các trang yêu cầu đăng nhập hoặc thanh toán, hoặc trên hosting miễn phí. Nếu tên thương hiệu cũng là một từ thông dụng, một địa danh hay một loại sản phẩm, hãy đặt nó ở đây chứ không phải trong `TitleKeywords`
- `OfficialDomains`: các tên miền chính của thương hiệu, gồm cả tên miền của từng quốc gia. Nếu thiếu một cái, trang thật sẽ trông như giả. url.vet cũng tìm những tên này bên trong các tên miền khác, nên chỉ liệt kê những tên miền mà tên của nó *chính là* thương hiệu
- `AlsoOfficial`: các tên miền khác của thương hiệu, chẳng hạn `research.google` của Google. Chúng được tính là của thương hiệu, nhưng url.vet không tìm tên của chúng ở nơi khác. Hãy đặt tên miền vào đây nếu tên của nó là một từ thông thường, như "research"
- `Platforms`: những nơi mà thương hiệu cho phép bất kỳ ai đăng nội dung, chẳng hạn `blogspot.com` của Google. Một trang ở đó không được tính là của thương hiệu
- `ExactTitles`: toàn bộ tiêu đề trang thuộc về trang đăng nhập của thương hiệu nhưng quá chung chung để so khớp như một phần của tiêu đề dài hơn ("Sign in to your account" là của Microsoft)
- `TitlePatterns`: các biểu thức chính quy, dành cho tiêu đề có dạng dễ nhận ra ("<tên> :: Steam Profile")
- `OwnNames`: dành cho các nhóm mà thành viên có tên miền riêng, chẳng hạn `sparkasse-hannover.de`

Thay đổi về thương hiệu áp dụng cho cả nội dung trang đã lưu, nhưng một kết quả hoàn chỉnh vẫn giữ nguyên tối đa 24 giờ trừ khi bạn xóa nó.

Việc tìm các tên viết sai chính tả (typosquatting) thì dùng 5.000 trang phổ biến nhất trong danh sách xếp hạng.

### Danh sách dịch vụ hosting, rút gọn liên kết và tải tệp lên

Cũng nằm trong `server/internal/constants/`:

- `trusted_hosting_platforms.go` và `customer_site_hosts.go` — các dịch vụ có tên miền phụ thuộc về khách hàng. Trang của khách hàng không thừa hưởng thứ hạng hay tuổi của nhà cung cấp. Thêm nhà cung cấp vào đây khi nó không có trong Public Suffix List; `ProviderSubdomains` giữ cho các tên miền phụ của chính nhà cung cấp (`account.squarespace.com`) vẫn được tính là của họ. `IPHostnameServices` (cũng trong `customer_site_hosts.go`) là các tên đại diện cho một địa chỉ IP (`1-2-3-4.sslip.io`, `cprapid.com` của cPanel), được chấm điểm như một IP trần
- `provider_service_hosts.go` — các endpoint của chính nhà cung cấp trên những hậu tố đó
- `user_upload_hosts.go` — những nơi bất kỳ ai cũng có thể tải tệp lên
- `url_shorteners.go` — các dịch vụ liên kết rút gọn; `ShortLinkPaths` dành cho các trang chỉ chuyển hướng ở một số đường dẫn (theo dõi lượt nhấp trong email, mã QR của Flowcode); `UserPageHosts` dành cho các dịch vụ cấp cho mỗi người dùng một trang dưới một đường dẫn (`linktr.ee/someone`), trang này không thừa hưởng thứ hạng của dịch vụ

Để tìm các nhà cung cấp còn thiếu trong những danh sách này, hãy đối chiếu một danh sách lừa đảo với danh sách xếp hạng 1 triệu trang hàng đầu, rồi tìm các tên miền có thứ hạng mà trong danh sách lừa đảo lại có nhiều tên miền phụ khác nhau, hoặc nhiều đường dẫn ngắn ngẫu nhiên.

<!-- translated from docs/maintenance.md 4b1fcdfd6f2e -->
