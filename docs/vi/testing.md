# Kiểm thử

<!-- languages -->

[English](../testing.md) · [中文](../zh/testing.md) · [Español](../es/testing.md) · [Português (Brasil)](../pt-BR/testing.md) · [日本語](../ja/testing.md) · [Français](../fr/testing.md) · [Русский](../ru/testing.md) · [Deutsch](../de/testing.md) · [한국어](../ko/testing.md) · [Bahasa Indonesia](../id/testing.md) · [Türkçe](../tr/testing.md) · **Tiếng Việt**

<!-- /languages -->

Bài kiểm thử (test) là những chương trình nhỏ kiểm tra xem url.vet còn hoạt động đúng sau khi ai đó thay đổi mã nguồn hay không. Trang này dành cho người thay đổi mã. Nó giải thích cách chạy các bài kiểm thử và cách viết thêm bài của riêng bạn.

## Chạy tất cả bài kiểm thử

Trước tiên, cài những thứ mà bài kiểm thử của trang web và tiện ích cần đến. Bạn chỉ phải làm việc này một lần:

```bash
cd web/website && npm install && cd ../..
cd web/chrome-extension && npm install && cd ../..
```

Sau đó, từ thư mục chính `urlvet`:

```bash
make ci
```

Lệnh này chỉnh lại định dạng mã nguồn, tìm các lỗi thường gặp và chạy các bài kiểm thử. Nó mất khoảng một phút. Nếu có gì sai, nó dừng lại và hiển thị vấn đề ở gần cuối phần kết quả in ra.

Lệnh này cũng tự chạy mỗi lần bạn commit, nên vấn đề được phát hiện sớm.

## Chỉ chạy một số bài kiểm thử

| Lệnh | Kiểm thử phần nào |
|---|---|
| `make test` | Backend |
| `make test-frontend` | Trang web |
| `make test-extension` | Tiện ích Chrome |
| `make test-extension-e2e` | Tiện ích trong trình duyệt thật. Chạy `make dev-up` trước |
| `make check-docs` | Các liên kết trong tài liệu, và mọi ngôn ngữ đều đầy đủ |

Với backend, bạn còn có thể chọn kỹ hơn nữa:

```bash
cd server

go test ./internal/analyzer/                               # một thư mục
go test ./internal/analyzer/ -run TestGenerateResult -v    # các bài kiểm thử có tên này
go test -race ./...                                        # tìm cả lỗi về thời điểm chạy
```

Để xem bài kiểm thử chạm tới những dòng mã nào:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Thêm bài kiểm thử cho một quy tắc phát hiện

Mỗi quy tắc mới đều cần một bài kiểm thử, để thay đổi về sau không thể âm thầm làm hỏng nó.

1. **Dùng ví dụ thật.** Nêu rõ liên kết hoặc mẫu đã khiến quy tắc này trở nên cần thiết.
2. **Thêm cả một trang trung thực.** Chọn một trang trông tương tự nhưng *không được* bị đánh dấu. Gọi một trang thật là nguy hiểm còn tệ hơn là bỏ sót một trang đáng ngờ.
3. **Đặt vào đúng tệp:**
   - `server/internal/analyzer/feed_fixes_test.go` hoặc `reports_test.go`, nếu quy tắc làm thay đổi kết luận
   - `server/internal/service/checks/feed_fixes_test.go`, nếu nó tìm ra điều gì đó trên trang hoặc trong liên kết

Các bài kiểm thử có sẵn trong những tệp đó là ví dụ tốt để làm theo.

## Thêm các bài kiểm thử khác

| Bạn đã thay đổi gì | Bài kiểm thử đặt ở đâu |
|---|---|
| Điểm số | Một trường hợp mới trong `TestGenerateResult_Verdict`, ở `server/internal/analyzer/result_test.go`. Xem [cách tính điểm](architecture.md#công-thức-tính-điểm) |
| Một địa chỉ API | `server/internal/handler/handler_test.go` |
| Trang web | Một tệp có đuôi `.test.ts`, đặt cạnh mã nguồn |
| Tiện ích | `web/chrome-extension/test/` |

Hai điều có thể làm bạn bất ngờ:

- url.vet chấp nhận `example.com` không có `https://` và tự thêm vào. Nó chỉ từ chối những liên kết vô nghĩa, chẳng hạn `http://` mà phía sau không có gì.
- Phần sau dấu `#` trong liên kết được giữ lại, vì một số liên kết giấu đích đến ở đó.

## Các bài kiểm thử bao quát những gì

**Backend** (trong `server/internal/`)

| Thư mục | Kiểm thử gì |
|---|---|
| `analyzer` | Điểm số, kết luận, cảnh báo nhầm, chuyển hướng, giới hạn thời gian, và các vấn đề phát hiện được từ liên kết thật |
| `handler` | Từng địa chỉ API, địa chỉ IP của khách truy cập, báo cáo, và ai xem được số liệu |
| `handler/middleware`, `logger` | Địa chỉ IP và phần riêng tư của liên kết không lọt vào log |
| `service/checks` | Đọc liên kết và trang, liên kết rút gọn, tên thương hiệu, và từ chối địa chỉ riêng |
| `service/screenshot` | Chrome không truy cập được địa chỉ riêng, và ảnh cũ được xóa |
| `service/threatfeeds` | Đọc các danh sách liên kết độc hại và đối chiếu với chúng |
| `service/typosquat` | Các tên giống nhau dễ nhầm |
| `service/domaininfo`, `service/rank` | Tuổi và độ phổ biến của tên miền |

**Trang web** (trong `web/website/src/`): tìm liên kết trong một tin nhắn được dán vào, các ghi chú hiển thị cùng kết quả, mục câu hỏi thường gặp, và các header bảo mật.

**Tiện ích** (trong `web/chrome-extension/`): danh sách các trang nổi tiếng, cách hiển thị kết quả, và một lượt chạy đầy đủ trong trình duyệt thật.

## Thử bộ quét trên liên kết lừa đảo thật

Để biết các quy tắc của riêng url.vet hoạt động tốt đến đâu, hãy tắt các danh sách liên kết độc hại đã biết. Nếu không, chính các danh sách sẽ cho ra đáp án. Đặt dòng này trong `server/.env`, rồi chạy `make dev-restart`:

```
THREAT_LOOKUPS=0
```

Khi xong việc, hãy xóa dòng này và khởi động lại, nếu không url.vet sẽ tiếp tục bỏ qua các danh sách.

<!-- translated from docs/testing.md 8daedca90062 -->
