# Hiệu năng

<!-- languages -->

[English](../performance.md) · [中文](../zh/performance.md) · [Español](../es/performance.md) · [Português (Brasil)](../pt-BR/performance.md) · [日本語](../ja/performance.md) · [Français](../fr/performance.md) · [Русский](../ru/performance.md) · [Deutsch](../de/performance.md) · [한국어](../ko/performance.md) · [Bahasa Indonesia](../id/performance.md) · [Türkçe](../tr/performance.md) · **Tiếng Việt**

<!-- /languages -->

Trang này giải thích url.vet nhanh đến đâu, cần gì ở máy chủ của bạn, và bạn có thể thay đổi những gì.

## Một lượt kiểm tra mất bao lâu

| Tình huống | Thời gian thường gặp |
|---|---|
| Đã có người kiểm tra liên kết này trong 24 giờ qua | Tức thì |
| Một trang web bình thường | Từ dưới một giây đến vài giây |
| Một trang web chậm, hoặc hồ sơ đăng ký phản hồi chậm | Tối đa 15 giây |
| Một liên kết rút gọn | Thêm vài giây, để tìm nơi nó dẫn đến |
| Một liên kết chuyển bạn sang trang web khác | Thêm tối đa 12 giây cho mỗi trang, nhiều nhất là hai trang |

Cả 21 mục kiểm tra chạy cùng lúc, nên tổng thời gian xấp xỉ bằng mục chậm nhất. Thường đó là việc tra thông tin đăng ký tên miền hoặc tải trang.

Sau 15 giây, url.vet không chờ nữa. Bạn vẫn nhận được kết quả, và kết quả cho biết còn thiếu những mục kiểm tra nào.

Ảnh chụp trang được tạo riêng, nên không bao giờ làm chậm kết luận.

## Máy chủ của bạn cần gì

| Thành phần | Bộ nhớ thường dùng |
|---|---|
| Chrome (ảnh xem trước trang) | 300 đến 600 MB |
| Backend | 60 đến 170 MB |
| Cache | 10 đến 512 MB. Nó lớn dần khi mọi người kiểm tra liên kết, rồi dừng lại |
| Trang web | 20 đến 50 MB |

Máy chủ có 2 GB bộ nhớ là thoải mái. Khi không ai kiểm tra liên kết, url.vet gần như không dùng đến bộ xử lý.

**Thiếu bộ nhớ?** Chrome dùng nhiều nhất, mà chỉ để tạo ảnh xem trước trang. Nếu không cần ảnh, hãy dừng nó:

```bash
docker stop urlvet-chrome
```

Việc kiểm tra vẫn hoạt động như trước, chỉ không có ảnh. Lần chạy `make start` tiếp theo sẽ bật nó lại.

## Cache giúp ích thế nào

url.vet ghi nhớ mỗi kết quả hoàn chỉnh trong 24 giờ. Trong một đợt lừa đảo, nhiều người kiểm tra cùng một liên kết, và chỉ người đầu tiên phải chờ.

Cache có thể dùng tới 512 MB. Khi đầy, những kết quả lâu nay không ai hỏi đến sẽ bị xóa trước.

## Giới hạn yêu cầu

Mỗi khách truy cập được gửi 20 yêu cầu mỗi phút. Quá mức đó, họ nhận thông báo "too many requests" (quá nhiều yêu cầu) và phải chờ. Một lượt kiểm tra trên trang web dùng hai yêu cầu: một cho kết quả và một cho ảnh.

Nếu mọi người cùng chạm giới hạn một lúc, hãy xem [IP của khách truy cập và giới hạn yêu cầu](configuration.md#ip-của-khách-truy-cập-và-giới-hạn-yêu-cầu).

---

## Dành cho lập trình viên

### Các chỗ tinh chỉnh

| Muốn thay đổi | Sửa ở đâu |
|---|---|
| Số yêu cầu mỗi phút | `RateLimiter(20, time.Minute)` trong `server/internal/handler/router.go` |
| Kết quả được ghi nhớ bao lâu | `server/internal/constants/ttls.go` |
| Giới hạn bộ nhớ của cache | `maxmemory` trong `docker/prod/valkey.conf` |
| Số kết nối đến cache | `CACHE_POOL_SIZE` và `CACHE_MIN_IDLE_CONNS` trong `server/.env`. Tăng chúng lên nếu máy chủ rất bận |

Sau đó chạy `make start`.

### Số liệu Prometheus

[Prometheus](https://prometheus.io) thu thập số liệu từ các chương trình để bạn vẽ biểu đồ. Số liệu của url.vet nằm ở `http://localhost:8080/metrics`, chỉ mở được từ chính máy chủ đó hoặc từ mạng riêng.

| Số liệu | Chia theo | Đếm cái gì |
|---|---|---|
| `urlvet_task_duration_seconds` | `task` | Mỗi mục kiểm tra mất bao lâu |
| `urlvet_task_errors_total` | `task` | Số lỗi trong mỗi mục kiểm tra |
| `urlvet_cache_hits_total`, `urlvet_cache_misses_total` | `task` | Cache có sẵn câu trả lời, hoặc không có, bao nhiêu lần |
| `urlvet_http_requests_total` | `method`, `path`, `status` | Số yêu cầu |
| `urlvet_http_request_duration_seconds` | `method`, `path` | Yêu cầu mất bao lâu |
| `urlvet_risk_score`, `urlvet_trust_score` | | Điểm số phân bố ra sao |

### Tìm mã chạy chậm

Go có sẵn một công cụ cho biết chương trình tốn thời gian ở đâu. Chỉ trong môi trường phát triển, thêm đoạn này vào `server/cmd/urlvet/urlvet.go`:

```go
import _ "net/http/pprof"

go http.ListenAndServe("localhost:6060", nil)
```

Sau đó, trong một terminal khác:

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30    # thời gian xử lý
go tool pprof http://localhost:6060/debug/pprof/heap                  # bộ nhớ
```

Để làm việc này, hãy chạy backend [không dùng Docker](setup.md#không-dùng-docker), vì cổng 6060 không mở trong bản Docker. Khi xong, hãy xóa đoạn mã đó.

<!-- translated from docs/performance.md 0e05372798a1 -->
