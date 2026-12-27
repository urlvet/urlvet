# Bảo mật

<!-- languages -->

[English](../security.md) · [中文](../zh/security.md) · [Español](../es/security.md) · [Português (Brasil)](../pt-BR/security.md) · [日本語](../ja/security.md) · [Français](../fr/security.md) · [Русский](../ru/security.md) · [Deutsch](../de/security.md) · [한국어](../ko/security.md) · [Bahasa Indonesia](../id/security.md) · [Türkçe](../tr/security.md) · **Tiếng Việt**

<!-- /languages -->

Trang này nói về hai việc: đặt mật khẩu quản trị, và cách url.vet ngăn các liên kết nguy hiểm gây hại cho máy chủ của bạn.

Bạn tìm thấy một vấn đề bảo mật? Vui lòng [báo cáo riêng tư](security-policy.md).

## Xác thực quản trị viên

Trang quản trị (`/admin` trên trang web của bạn) hiển thị các lượt kiểm tra gần đây, lỗi và báo cáo từ người dùng. Nó được bảo vệ bằng một mật khẩu do bạn chọn.

url.vet không bao giờ lưu chính mật khẩu đó. Nó lưu một *mã băm* (hash): phiên bản đã xáo trộn, dùng để kiểm tra mật khẩu được nhưng không thể biến ngược lại thành mật khẩu. Nếu ai đó nhìn thấy mã băm, họ vẫn không có mật khẩu của bạn.

### Đặt mật khẩu

**Bước 1: Biến mật khẩu thành mã băm**

Hãy chọn một mật khẩu dài; bốn từ ngẫu nhiên trở lên là cách hay. Sau đó chọn một trong hai cách sau. Cả hai đều cho cùng một loại mã băm.

| | Phù hợp khi |
|---|---|
| [Cách A: một trang web](#cách-a-dùng-một-trang-web) | Bạn muốn cách dễ nhất. Không cần gõ lệnh |
| [Cách B: terminal](#cách-b-dùng-terminal) | Bạn muốn cách riêng tư nhất. Mật khẩu không bao giờ rời khỏi máy tính của bạn. Dành cho Mac, Linux và WSL |

#### Cách A: dùng một trang web

> **Hãy dùng một mật khẩu mới mà bạn không dùng ở bất kỳ nơi nào khác.** Bạn đang gõ nó vào một trang web không do url.vet vận hành. Với máy chủ công khai, chúng tôi khuyên dùng Cách B.

1. Mở [argon2.online](https://argon2.online).
2. Điền vào biểu mẫu:

   | Ô | Nhập gì |
   |---|---|
   | Plain Text Input (văn bản gốc) | Mật khẩu của bạn |
   | Salt (chuỗi ngẫu nhiên trộn thêm) | Khoảng 16 chữ cái và chữ số ngẫu nhiên. Bạn không cần nhớ chúng |
   | Parallelism Factor (mức song song) | `4` |
   | Memory Cost (lượng bộ nhớ) | `65536` |
   | Iterations (số vòng lặp) | `3` |
   | Hash Length (độ dài mã băm) | `32` |

3. Nếu được chọn loại, hãy chọn **Argon2id**.
4. Tạo mã băm và sao chép phần **Encoded Form** (dạng đã mã hóa). Nó phải bắt đầu bằng `$argon2id$`. Nếu nó bắt đầu bằng `$argon2i$` hoặc `$argon2d$`, hãy đổi loại thành Argon2id rồi thử lại.

Bây giờ chuyển sang Bước 2.

#### Cách B: dùng terminal

Chạy lần lượt từng lệnh sau:

```bash
read -rs PW
```

Gõ mật khẩu rồi nhấn Enter. Màn hình không hiện gì trong lúc bạn gõ. Điều đó là bình thường.

```bash
printf %s "$PW" | docker run --rm -i alpine sh -c \
  'apk add -q argon2 && argon2 "$(head -c 16 /dev/urandom | base64)" -id -t 3 -m 16 -p 4 -l 32 -e'
```

Lệnh này in ra mã băm, một dòng dài bắt đầu bằng `$argon2id$`. Hãy sao chép toàn bộ. Sau đó làm cho terminal quên mật khẩu của bạn:

```bash
unset PW
```

**Bước 2: Lưu mã băm**

Mở `server/.env`, tìm `ADMIN_PASSWORD_HASH`, và dán mã băm vào giữa hai dấu nháy đơn:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Hãy giữ lại hai dấu nháy đơn. Thiếu chúng, một phần mã băm sẽ bị mất và mật khẩu của bạn sẽ không dùng được.

**Bước 3: Kiểm tra xem bạn đã có chuỗi bí mật dùng để ký chưa**

Trong cùng tệp đó, `ADMIN_JWT_SECRET` phải có giá trị. Nếu bạn đã làm theo [hướng dẫn cài đặt](setup.md#bước-3-thêm-hai-chuỗi-bí-mật) thì đã có rồi. Nếu chưa, chạy `openssl rand -hex 32` và dán kết quả vào sau dấu `=`.

url.vet dùng chuỗi bí mật này để nhận ra bạn sau khi bạn đăng nhập. Nếu sau này bạn đổi nó, mọi người sẽ bị đăng xuất.

**Bước 4: Khởi động lại với thiết lập mới**

```bash
make start
```

Trên Windows, dùng [lệnh dành cho Windows](setup.md#chạy-trên-windows). Với bản phát triển, dùng `make dev-restart`.

### Đăng nhập

Mở `/admin` trên trang web của bạn và nhập mật khẩu. Bạn sẽ được giữ đăng nhập trong 24 giờ, hoặc cho đến khi bạn đóng thẻ trình duyệt.

Sau 5 lần thử trong một phút, bạn phải đợi đến hết phút đó. Điều này làm chậm những kẻ cố đoán mật khẩu của bạn, nhưng không ngăn được họ, nên mật khẩu dài vẫn quan trọng.

## Chống SSRF

**Mối nguy.** url.vet mở các liên kết do người lạ gửi đến. Ai đó có thể gửi một liên kết trỏ vào *bên trong* mạng của bạn, chẳng hạn trang thiết lập của router, để tìm cách khiến url.vet cho họ xem thứ gì đó riêng tư. Thủ thuật này gọi là *server-side request forgery* (giả mạo yêu cầu từ phía máy chủ), viết tắt là SSRF.

**Cách bảo vệ.** url.vet chỉ kết nối tới các địa chỉ trên internet công cộng. Có ba lớp bảo vệ:

1. **Mọi kết nối đều được kiểm tra.** Trước khi backend kết nối tới bất kỳ đâu, nó tra địa chỉ và từ chối nếu đó là địa chỉ riêng. Sau đó nó kết nối tới đúng địa chỉ vừa kiểm tra, nên không ai tráo được địa chỉ ở giữa chừng.
2. **Chrome cũng được kiểm tra.** Ảnh xem trước trang do một trình duyệt Chrome thật chụp, và một trang có thể tìm cách tải các địa chỉ khác sau khi mở. Toàn bộ lưu lượng của Chrome đi qua một bộ lọc trong backend áp dụng cùng quy tắc.
3. **Chrome bị cô lập.** Nó chạy trong một mạng Docker riêng, không có cách nào truy cập internet, cache hay các dịch vụ khác của bạn ngoài con đường đi qua bộ lọc đó.

## Bảo vệ trang web

Trang web đưa ra cho trình duyệt thêm hai quy tắc:

- **Các trang web khác không thể hiển thị url.vet bên trong trang của họ.** Nếu không, ai đó có thể giấu trang quản trị bên dưới một trang của họ và lừa bạn nhấp vào.
- **Chỉ các script của chính trang web mới được chạy.** Nếu ai đó lén chèn được mã vào một trang, trình duyệt sẽ từ chối chạy nó.

## Dành cho lập trình viên

- Phần kiểm tra này là `SafeDialContext` trong `server/internal/service/checks/safedial.go`. Mã mới kết nối tới một địa chỉ lấy từ liên kết, hoặc từ câu trả lời của máy chủ khác, phải dùng `SafeDialContext` hoặc `NewSafeHTTPClient`.
- Bộ lọc của Chrome nằm trong `server/internal/service/screenshot/proxy.go`. Nó chọn một cổng còn trống và chỉ nhận kết nối từ Chrome.
- Nếu bạn tự chạy Chrome, hãy khởi động nó với `--force-webrtc-ip-handling-policy=disable_non_proxied_udp`, để một loại lưu lượng (WebRTC) không đi vòng qua bộ lọc.
- `CHROME_URL` phải trỏ trực tiếp tới Chrome, không qua NAT hay bộ cân bằng tải, vì Chrome phải kết nối ngược lại được tới backend. Nếu không được, ảnh xem trước sẽ lỗi. Chúng không bao giờ chuyển sang dùng kết nối không qua bộ lọc.
- Các header bảo mật của trang web nằm trong `web/website/src/hooks.server.ts`, và trong `docker/prod/Caddyfile` đối với Docker. Hãy giữ hai nơi này giống nhau. Quy tắc về script (CSP) nằm trong `web/website/vite.config.ts`. Nếu có lúc trang web cần một script từ nơi khác, hãy thêm địa chỉ của nó vào đó.

<!-- translated from docs/security.md da409a38b55e -->
