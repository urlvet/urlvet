# Khắc phục sự cố

<!-- languages -->

[English](../troubleshooting.md) · [中文](../zh/troubleshooting.md) · [Español](../es/troubleshooting.md) · [Português (Brasil)](../pt-BR/troubleshooting.md) · [日本語](../ja/troubleshooting.md) · [Français](../fr/troubleshooting.md) · [Русский](../ru/troubleshooting.md) · [Deutsch](../de/troubleshooting.md) · [한국어](../ko/troubleshooting.md) · [Bahasa Indonesia](../id/troubleshooting.md) · [Türkçe](../tr/troubleshooting.md) · **Tiếng Việt**

<!-- /languages -->

Tìm vấn đề của bạn bên dưới và làm theo các bước. Mỗi tiêu đề là điều bạn thấy trên màn hình.

**Không chắc có gì sai?** Hãy xem log, tức là các thông báo url.vet ghi lại trong lúc chạy. Vài dòng cuối thường cho biết vấn đề.

```bash
make logs        # nhấn Ctrl+C để thoát
```

Với bản phát triển, dùng `make dev-logs`.

## url.vet không khởi động được

### `"/app/.env": not found`

**Nguyên nhân:** thiếu tệp thiết lập.

**Cách sửa:** tạo tệp, rồi thêm các chuỗi bí mật như mô tả ở [Cài đặt, bước 3](setup.md#bước-3-thêm-hai-chuỗi-bí-mật).

```bash
cp server/.env.example server/.env
```

### `ADMIN_JWT_SECRET is not set`

**Nguyên nhân:** một chuỗi bí mật bắt buộc đang để trống, nên backend dừng rồi thử lại, lặp đi lặp lại.

**Cách sửa:** chạy `openssl rand -hex 32`, dán kết quả vào sau `ADMIN_JWT_SECRET=` trong `server/.env`, rồi chạy `make start`.

### `permission denied` khi kết nối tới Docker

**Nguyên nhân:** trên Linux, chỉ một số người dùng được phép dùng Docker.

**Cách sửa:** thêm chính bạn vào nhóm đó, rồi đăng xuất và đăng nhập lại. Chỉ làm việc này cho những người bạn tin tưởng, vì nó trao toàn quyền kiểm soát máy tính:

```bash
sudo usermod -aG docker $USER
```

### `Cannot connect to the Docker daemon`

**Nguyên nhân:** Docker không chạy.

**Cách sửa:** mở Docker Desktop và đợi đến khi nó báo đang chạy. Trên máy chủ Linux, chạy `sudo systemctl start docker`.

### `port is already allocated`

**Nguyên nhân:** một chương trình khác đang dùng cùng cổng đó. Cổng giống như số cửa, và mỗi cửa chỉ một chương trình dùng được. url.vet cần cổng 8080 và 3000.

**Cách sửa:** thường thì đó là bản còn lại của url.vet. Dừng cả hai bằng `make down` và `make dev-down`, rồi thử lại. Nếu vẫn không được, chạy `docker ps` và tìm `8080` hoặc `3000` trong danh sách.

### Tôi đã đổi một thiết lập nhưng không có gì xảy ra

**Nguyên nhân:** các thiết lập được sao chép vào khi build url.vet, nên chỉ khởi động lại là không đủ.

**Cách sửa:** chạy `make start`, lệnh này sẽ build lại.

## Trang web mở được, nhưng việc kiểm tra bị lỗi

Trước tiên, xem backend có đang chạy không:

```bash
curl http://localhost:8080/health
```

Nếu không thấy `{"status":"ok"}`, hãy xem log. Nếu thấy, nghĩa là trang web không liên lạc được với backend. Để tìm nguyên nhân, mở trang web, nhấn `F12`, chọn thẻ **Network** rồi kiểm tra một liên kết. Yêu cầu bị lỗi sẽ hiện màu đỏ.

### Yêu cầu màu đỏ đi tới `localhost`, nhưng trang web đang ở trên internet

**Nguyên nhân:** trang web chưa được cho biết địa chỉ API của bạn, nên nó tìm API trên chính máy tính của từng khách truy cập.

**Cách sửa:** đặt địa chỉ vào `web/website/.env`, rồi chạy `make start`. Xem [Triển khai](deployment.md#1-tải-về-và-thiết-lập).

### Báo `CORS`, hoặc `403`

**Nguyên nhân:** backend chỉ nhận yêu cầu từ các trang web có trong danh sách của nó, và trang của bạn không có trong đó.

**Cách sửa:** trong `server/.env`, đặt `CORS_ALLOWED_ORIGINS` là địa chỉ trang web của bạn, chẳng hạn `https://yourdomain.com`. Ghi cả `https://` và bỏ dấu `/` ở cuối. Sau đó chạy `make start`.

### Báo `mixed content`

**Nguyên nhân:** trang web của bạn dùng `https://`, nhưng lại được cho một địa chỉ API bắt đầu bằng `http://`. Trình duyệt chặn điều đó.

**Cách sửa:** dùng địa chỉ `https://` trong `web/website/.env`, rồi chạy `make start`.

## Kết quả

### Thiếu ảnh xem trước trang

Kết luận vẫn đúng, vì ảnh xem trước được tạo riêng. Một số trang web chặn khách truy cập tự động, nên thỉnh thoảng thiếu vài ảnh là bình thường.

Nếu *mọi* ảnh xem trước đều thiếu, chạy `docker ps` và kiểm tra xem `urlvet-chrome` có trong danh sách không. Nếu không có, chạy `make up`.

### Kết quả báo rằng một số mục kiểm tra chưa hoàn tất

Một trang web hoặc dịch vụ mất quá nhiều thời gian để trả lời. Hãy kiểm tra lại liên kết; kết quả chưa hoàn tất không được lưu, nên bạn sẽ nhận được kết quả mới.

Nếu điều này xảy ra với mọi liên kết, có thể tường lửa của máy chủ đang chặn lưu lượng đi ra. url.vet cần các cổng đi ra 53, 80, 443 và 43.

### Tôi đã đổi một quy tắc phát hiện, nhưng kết quả vẫn như cũ

Kết quả được lưu trong 24 giờ. Hãy [xóa các kết quả đã lưu](maintenance.md#quản-lý-cache) rồi kiểm tra lại.

### Kết luận bị sai

Chúng tôi xin lỗi vì điều đó. Hãy dùng nút báo cáo trên trang kết quả, hoặc [cho chúng tôi biết trên GitHub](https://github.com/urlvet/urlvet/issues) và gửi kèm liên kết.

## Giới hạn

### Mọi người đều gặp "too many requests" (quá nhiều yêu cầu) cùng lúc

**Nguyên nhân:** backend nghĩ rằng tất cả khách truy cập là một người, thường là vì nó thấy địa chỉ proxy của bạn thay vì địa chỉ của họ.

**Cách sửa:** xem [IP của khách truy cập và giới hạn yêu cầu](configuration.md#ip-của-khách-truy-cập-và-giới-hạn-yêu-cầu).

### Log ghi `rate limiting disabled`

**Nguyên nhân:** backend không kết nối được tới cache khi khởi động, nên nó không giới hạn số yêu cầu.

**Cách sửa:** chạy `docker ps` và kiểm tra xem `urlvet-valkey` có ghi `healthy` không. Sau đó khởi động lại backend:

```bash
docker compose -f docker/prod/docker-compose.prod.yml restart backend
```

## Trang quản trị

### `admin access not configured`

Bạn chưa đặt mật khẩu. Xem [Bảo mật](security.md#đặt-mật-khẩu).

### Mật khẩu của tôi đúng, nhưng bị từ chối

Mở `server/.env` và kiểm tra xem mã băm có nằm trong dấu nháy đơn không:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Sửa lại nếu cần, rồi chạy `make start`.

## Vẫn chưa giải quyết được?

Hãy hỏi trong [Discussions](https://github.com/urlvet/urlvet/discussions). Cho chúng tôi biết bạn đã làm gì, bạn mong đợi điều gì và điều gì đã xảy ra, kèm những dòng cuối của log. **Hãy xóa mật khẩu và chuỗi bí mật trước.**

Nếu bạn nghĩ mình đã tìm thấy một vấn đề bảo mật, hãy [báo cáo riêng tư](security-policy.md).

<!-- translated from docs/troubleshooting.md 417c98eb36f5 -->
