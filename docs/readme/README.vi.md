<div align="center">

# url.vet

**link đáng nghi? cứ đưa cho url.vet**

**Trang web: [url.vet](https://url.vet)**


Không chắc một liên kết có an toàn không? Hãy dán nó vào url.vet. Công cụ này mở trang thay bạn, tìm các dấu hiệu lừa đảo, rồi cho bạn biết điểm số, một kết luận rõ ràng và ảnh chụp trang, kèm mọi lý do bằng tiếng Anh đơn giản, dễ hiểu.

**Miễn phí và mã nguồn mở · Không cần đăng ký · Có trang web, tiện ích Chrome và API · Tự chạy bản của riêng bạn bằng Docker**

> Một lựa chọn mã nguồn mở thay cho VirusTotal, CheckPhish và URLScan.io mà bạn có thể tự chạy


[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Svelte](https://img.shields.io/badge/Svelte-5-orange?logo=svelte)](https://svelte.dev)
[![License](https://img.shields.io/badge/License-AGPL--3-blue.svg)](../../LICENSE)
[![GitHub stars](https://img.shields.io/github/stars/urlvet/urlvet?style=social)](https://github.com/urlvet/urlvet)
[![Last Commit](https://img.shields.io/github/last-commit/urlvet/urlvet)](https://github.com/urlvet/urlvet/commits/main)

<!-- languages -->

[English](../../README.md) · [中文](README.zh.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [日本語](README.ja.md) · [Français](README.fr.md) · [Русский](README.ru.md) · [Deutsch](README.de.md) · [한국어](README.ko.md) · [Bahasa Indonesia](README.id.md) · [Türkçe](README.tr.md) · **Tiếng Việt**

<!-- /languages -->

[⚡ Bắt đầu nhanh](#bắt-đầu-nhanh) · [⚙️ Cách hoạt động](#cách-hoạt-động) · [🏛 Các thành phần](#các-thành-phần) · [📚 Tài liệu](#tài-liệu) · [🤝 Đóng góp](#đóng-góp)

<sub>Còn được viết là URLvet · Tên trước đây là SafeSurf</sub>

</div>

---

## Xem thử

![Minh họa cách phát hiện lừa đảo](../../assets/demo.gif)

Dùng thử tại **[url.vet](https://url.vet)**. Miễn phí và không cần tài khoản.


## Bắt đầu nhanh

**Chỉ muốn kiểm tra một liên kết?** Hãy vào [url.vet](https://url.vet). Bạn không cần cài gì cả.

**Muốn chạy bản của riêng bạn?** Bạn cần [Docker](https://docs.docker.com/get-started/get-docker/), một chương trình miễn phí giúp chạy url.vet cùng mọi thứ nó cần. Sau đó mở terminal và làm theo các bước sau.

**1. Tải url.vet và tạo các tệp thiết lập:**

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

**2. Thêm hai chuỗi bí mật.** Chạy `openssl rand -hex 32` hai lần để tạo hai mật khẩu ngẫu nhiên. Đặt một cái sau `ADMIN_JWT_SECRET=` trong tệp `server/.env`, và cái còn lại sau `CACHE_PASSWORD=` trong tệp `docker/prod/.env`.

**3. Khởi động.** Lần đầu mất vài phút:

```bash
make start
```

**4. Mở [localhost:3000](http://localhost:3000)** trong trình duyệt và kiểm tra một liên kết.

Bạn mới làm quen với những thứ này? [Hướng dẫn cài đặt](../vi/setup.md) giải thích từng bước, kể cả trên Windows. Nếu có trục trặc, hãy xem [Khắc phục sự cố](../vi/troubleshooting.md). Để người khác dùng bản của bạn qua internet, hãy xem [Triển khai](../vi/deployment.md).


## Bạn nhận được gì

- **Câu trả lời rõ ràng:** An toàn (Safe), Đáng ngờ (Suspicious) hoặc Nguy hiểm (Risky), kèm điểm số từ 0 đến 100
- **Các lý do:** mọi điều url.vet tìm thấy, bằng tiếng Anh đơn giản, dễ hiểu
- **Ảnh chụp trang,** để bạn không phải tự mở trang đó
- **Kiểm tra trực tiếp:** url.vet xem trang ở thời điểm hiện tại, chứ không chỉ dựa vào các báo cáo cũ
- **Quyền riêng tư:** không tài khoản, không cookie, không trình theo dõi


## So sánh với các công cụ khác

| Tính năng | url.vet | VirusTotal | Google Safe Browsing | URLScan.io | CheckPhish |
|---------|----------|------------|----------------------|------------|------------|
| Kiểm tra trang trực tiếp, có kết quả nhanh | ✅ | Một phần | ❌ | Một phần | Một phần |
| Giải thích mọi kết luận | ✅ | Một phần | ❌ | Một phần | Một phần |
| Dễ dùng cho người mới | ✅ | Một phần | Một phần | Một phần | Một phần |
| Nhận ra biểu mẫu đăng nhập | ✅ | ❌ | ❌ | Một phần | ✅ |
| Đi theo chuyển hướng | ✅ | ✅ | ❌ | ✅ | ✅ |
| Hiển thị chi tiết kỹ thuật | ✅ | ❌ | ❌ | ✅ | Một phần |
| Ảnh chụp trang | ✅ | ❌ | ❌ | ✅ | ✅ |
| Dùng AI để quyết định | ❌ | ✅ | ✅ | Một phần | ✅ |
| Đối chiếu danh sách liên kết lừa đảo đã biết | ✅¹ | ✅ | ✅ | Một phần | Một phần |
| Kiểm tra nhiều liên kết cùng lúc | ❌ | ✅ | ✅ | ✅ | ✅ |
| Cảnh báo bạn ngay trong trình duyệt | ✅ | ✅ | ✅ | ✅ | ❌ |
| Mã nguồn mở | ✅ | ❌ | ❌ | ❌ | ❌ |

¹ PhishTank, URLhaus và Google Safe Browsing. Nếu bạn chạy bản của riêng mình, URLhaus và Safe Browsing cần khóa (key) miễn phí.

Một số công cụ, như Google Safe Browsing, tra liên kết trong một danh sách. Cách đó nhanh, nhưng một trang lừa đảo vừa xuất hiện thì chưa có trong danh sách, và bạn không biết vì sao một liên kết bị coi là xấu. Những công cụ khác, như URLScan.io, xem xét trang rất kỹ nhưng mất nhiều thời gian hơn. url.vet xem trang trực tiếp, trả lời trong vài giây và giải thích lý do.


## Dành cho ai

- **Bất kỳ ai** nhận được một liên kết lạ trong tin nhắn hoặc email
- **Người quan tâm đến quyền riêng tư.** Log của chúng tôi không ghi địa chỉ IP của bạn hay liên kết đầy đủ mà bạn kiểm tra. Trang web được kiểm tra chỉ thấy máy chủ của chúng tôi, không bao giờ thấy bạn
- **Lập trình viên** muốn kiểm tra liên kết trong chương trình của mình
- **Đội ngũ bảo mật và nhà nghiên cứu**


## Vetty

Vetty là chiếc kẹp giấy ở góc trang web. Bạn ấy dẫn bạn đi xem một vòng và giúp bạn hiểu kết quả. Vetty lấy cảm hứng từ Clippy, trợ lý kẹp giấy trong phần mềm văn phòng ngày xưa.


## Dùng từ chương trình của bạn

url.vet có API, tức là cách để các chương trình khác kiểm tra liên kết. Hãy gửi cho nó một liên kết:

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

Bạn sẽ nhận lại kết luận và các lý do, nằm trong `result`. Đây là ví dụ đã rút gọn:

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "good_reasons": ["Long-standing domain history (31 years 2 months)."],
      "neutral_reasons": ["No email server configured for this domain."],
      "bad_reasons": null
    }
  },
  "incomplete": false
}
```

Xem [tài liệu API](../vi/api.md) để biết mọi thứ nó trả về.


## Cách hoạt động

url.vet chạy 21 mục kiểm tra cùng lúc và tìm 39 dấu hiệu, cả tốt lẫn xấu. Mỗi dấu hiệu cộng thêm điểm tin cậy hoặc điểm rủi ro, và tất cả hợp lại thành điểm số:

| Điểm | Kết luận | Ý nghĩa |
|---|---|---|
| 65 đến 100 | **An toàn (Safe)** | Không tìm thấy điều gì đáng lo, và có các dấu hiệu tốt |
| 30 đến 64 | **Đáng ngờ (Suspicious)** | Hãy cẩn thận. Có điều gì đó không ổn, hoặc có quá ít thông tin |
| 0 đến 29 | **Nguy hiểm (Risky)** | Có dấu hiệu cảnh báo mạnh. Đừng nhập bất kỳ thông tin nào |

Một liên kết mà url.vet không biết gì về nó sẽ bắt đầu ở giữa, tức 50 điểm. Với liên kết rút gọn, chẳng hạn `bit.ly/abc`, url.vet đi theo nó trước rồi kiểm tra trang mà nó dẫn tới.

url.vet xem xét những điều sau:

| Nhóm | Ví dụ |
|---|---|
| **Bản thân liên kết** | Dùng số thay cho tên, chữ cái chỉ trông giống chữ thường, các từ như `login` hoặc `verify` |
| **Kết nối** | Bị chuyển sang trang web khác, kết nối bảo mật |
| **Bản ghi địa chỉ (DNS)** | Tên miền có được thiết lập đúng cách không |
| **Chứng chỉ bảo mật** | Chứng chỉ có hợp lệ và thuộc về trang web này không |
| **Tên miền** | Tên miền bao nhiêu tuổi, phổ biến đến đâu, và có bắt chước một trong hơn 500 thương hiệu không (`paypal-login.com`) |
| **Trang** | Biểu mẫu hỏi mật khẩu hoặc thông tin thẻ, tên thương hiệu không khớp với địa chỉ, phần bị ẩn, tải chương trình về máy |
| **Danh sách liên kết độc hại đã biết** | PhishTank, cùng với URLhaus, OpenPhish và Google nếu được bật |

Không có AI nào đưa ra kết luận. Mỗi điểm đều đến từ một quy tắc mà con người đọc được, nên url.vet luôn có thể cho bạn biết lý do. [Danh sách kiểm tra đầy đủ](../vi/architecture.md#urlvet-kiểm-tra-những-gì) giải thích cả 39 dấu hiệu.

![Quy trình quét của url.vet](../../assets/vi/pipeline.png)


## Những điều url.vet không làm được

- **Nó có thể sai.** Một trang web mới nhưng trung thực có thể trông đáng ngờ, còn một trang giả rất tinh vi có thể trông ổn.
- **"An toàn" (Safe) không phải là sự đảm bảo.** Nó chỉ có nghĩa là url.vet không tìm thấy điều gì đáng lo. Nếu một tin nhắn hối thúc bạn hoặc đòi tiền hay mật khẩu, dù sao vẫn hãy cẩn thận.


## Các thành phần

url.vet gồm bốn chương trình chạy cùng nhau trong Docker:

![Kiến trúc của url.vet](../../assets/vi/architecture.png)

| Thành phần | Nhiệm vụ |
|---|---|
| **Trang web** (`urlvet-web`) | Các trang mà bạn nhìn thấy. Làm bằng SvelteKit |
| **Backend** (`urlvet-backend`) | Chạy các mục kiểm tra và tính điểm. Viết bằng Go |
| **Chrome** (`urlvet-chrome`) | Chụp ảnh trang. Nó không tự truy cập internet được: mọi thứ nó tải đều đi qua một bộ lọc an toàn trong backend |
| **Cache** (`urlvet-valkey`) | Ghi nhớ kết quả trong 24 giờ, nên kiểm tra lại cùng một liên kết sẽ có kết quả ngay |

[Cách url.vet hoạt động](../vi/architecture.md) giải thích chi tiết hơn.


## Tài liệu

| Tôi muốn… | Hãy đọc |
|---|---|
| Chạy trên máy tính của mình | [Cài đặt](../vi/setup.md) |
| Đưa lên máy chủ cho người khác dùng | [Triển khai](../vi/deployment.md) |
| Sửa một sự cố | [Khắc phục sự cố](../vi/troubleshooting.md) |
| Thay đổi một thiết lập | [Cấu hình](../vi/configuration.md) |
| Đặt mật khẩu quản trị | [Bảo mật](../vi/security.md) |
| Sao lưu, đọc log | [Bảo trì](../vi/maintenance.md) |
| Hiểu cách url.vet đưa ra kết luận | [Cách hoạt động](../vi/architecture.md) |
| Tra nghĩa một từ | [Bảng thuật ngữ](../vi/glossary.md) |
| Dùng từ chương trình của mình | [Tài liệu API](../vi/api.md) |
| Thêm vào Chrome | [Tiện ích Chrome](../vi/chrome-extension.md) |
| Biết tốc độ, hoặc lý do đằng sau thiết kế | [Hiệu năng](../vi/performance.md) · [Quyết định thiết kế](../vi/design-decisions.md) |
| Chạy các bài kiểm thử | [Kiểm thử](../vi/testing.md) |

Thử API ngay trong trình duyệt: [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html)


## Trích dẫn

Nếu bạn dùng dự án này trong công trình học thuật hoặc nghiên cứu, vui lòng trích dẫn. Xem [CITATION.cff](../../CITATION.cff).

## Giấy phép

Copyright (C) 2021–2026 Abhishek K P

Bạn có thể chọn một trong hai giấy phép:

- **Miễn phí:** [GNU Affero General Public License v3.0](../../LICENSE) (AGPL-3.0). Bạn được dùng, sửa đổi và tự vận hành url.vet miễn phí. Nếu bạn cung cấp một phiên bản đã sửa đổi cho người khác qua internet, bạn phải chia sẻ mã nguồn của nó với họ.
- **Thương mại:** một [giấy phép](../../COMMERCIAL.md) trả phí dành cho các công ty không thể chia sẻ những thay đổi của mình.

Trang [Giải thích giấy phép](../vi/licensing.md) trình bày cả hai bằng lời lẽ đơn giản.


## Đóng góp

- Tìm thấy lỗi? → [Mở một issue](https://github.com/urlvet/urlvet/issues)
- Có câu hỏi hoặc ý tưởng? → [Bắt đầu một cuộc thảo luận](https://github.com/urlvet/urlvet/discussions)
- Muốn giúp? → [Hướng dẫn đóng góp](../vi/contributing.md). Bạn không cần phải là lập trình viên

Nếu bạn thấy dự án này hữu ích, hãy cân nhắc tặng nó một ngôi sao.

<!-- translated from README.md 697ad9c76d10 -->
