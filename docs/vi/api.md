# Tài liệu tham khảo API

<!-- languages -->

[English](../api.md) · [中文](../zh/api.md) · [Español](../es/api.md) · [Português (Brasil)](../pt-BR/api.md) · [日本語](../ja/api.md) · [Français](../fr/api.md) · [Русский](../ru/api.md) · [Deutsch](../de/api.md) · [한국어](../ko/api.md) · [Bahasa Indonesia](../id/api.md) · [Türkçe](../tr/api.md) · **Tiếng Việt**

<!-- /languages -->

*API* cho phép một chương trình sử dụng một chương trình khác. Với API của url.vet, chương trình của bạn có thể kiểm tra một liên kết và nhận về kết quả giống như trên trang web.

Bạn gửi một yêu cầu đến một địa chỉ web và nhận câu trả lời ở dạng JSON, một định dạng văn bản mà chương trình đọc được dễ dàng. Bạn không cần tài khoản hay khóa.

Trang này dành cho người viết mã. Nếu bạn chỉ muốn xem API trả về gì, hãy [thử ngay trong trình duyệt](#tài-liệu-tương-tác-swagger-ui).

**Nên dùng địa chỉ nào:**

- **Bản của riêng bạn:** `http://localhost:8080`, hoặc địa chỉ máy chủ của bạn. Nếu muốn làm nhiều hơn là dùng thử, hãy [tự dựng một bản](setup.md).
- **Bản công khai:** `https://api.url.vet`. Nó dành để dùng thử, không phải để xây dựng sản phẩm dựa trên đó. Mỗi khách truy cập được gửi 20 yêu cầu mỗi phút.

Các ví dụ dưới đây dùng `localhost:8080`.

## Tài liệu tương tác (Swagger UI)

Swagger là một trang web liệt kê mọi địa chỉ trong API, mỗi địa chỉ có một nút **Try it out** (chạy thử).

| | Máy chủ của bạn | Bản công khai |
|---|---|---|
| Swagger UI | `http://localhost:8080/swagger/index.html` | [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html) |
| Bản mô tả cho máy đọc | `http://localhost:8080/swagger/doc.json` | |

**Dành cho lập trình viên của url.vet:** bản mô tả cũng có trong `server/internal/docs/swagger.yaml`. Sau khi thay đổi các chú thích phía trên một handler, hãy tạo lại nó:

```bash
cd server
swag init -g cmd/urlvet/urlvet.go -o internal/docs
```

Cài công cụ này một lần bằng `go install github.com/swaggo/swag/cmd/swag@v1.16.4`.

---

## Phân tích một URL

```
GET /api/v1/analyze?url=<url>
```

Chạy mọi mục kiểm tra trên một liên kết và trả về một báo cáo. Trang web cũng dùng địa chỉ này, và đó là địa chỉ duy nhất mà hầu hết chương trình cần đến.

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

**Bạn gửi gì**

| Tên | Bắt buộc | Ghi chú |
|---|---|---|
| `url` | Có | Liên kết, chẳng hạn `https://example.com/page` hoặc chỉ `example.com`. Tối đa 2,048 ký tự. Nếu liên kết có `?`, `&` hoặc `#`, hãy [mã hóa nó](https://developer.mozilla.org/docs/Glossary/Percent-encoding) trước |

**Bạn nhận về gì**

| Mã trạng thái | Chuyện gì đã xảy ra | Câu trả lời |
|---|---|---|
| `200` | Liên kết đã được kiểm tra | Báo cáo bên dưới |
| `400` | Thiếu liên kết hoặc liên kết không hợp lệ | `{"error": "url query param is required"}` hoặc `{"status": "ERROR", "error": "invalid url"}` |
| `422` | Liên kết viết đúng, nhưng không có trang web nào để kiểm tra | `{"status": "ERROR", "error": "could not analyze this URL"}` |
| `429` | Quá nhiều yêu cầu. Hãy đợi một phút | `{"error": "too many requests", ...}` |

**Mất bao lâu:** tối đa 15 giây. Những mục kiểm tra chưa xong vào lúc đó sẽ bị bỏ qua, và báo cáo [cho biết đó là những mục nào](#lượt-quét-chưa-hoàn-tất). Nếu liên kết dẫn sang một trang web khác, cộng thêm tối đa 12 giây cho mỗi trang, nhiều nhất là hai trang. Hãy đặt giới hạn thời gian của chương trình ít nhất là 45 giây.

**Ảnh chụp trang** không nằm trong báo cáo. Hãy yêu cầu riêng tại [`/api/v1/screenshot`](#tiện-ích).

### Đọc kết quả

Hầu hết chương trình chỉ cần phần có tên `result`:

| Trường | Ý nghĩa |
|---|---|
| `result.verdict` | `Safe` (An toàn), `Suspicious` (Đáng ngờ) hoặc `Risky` (Nguy hiểm) |
| `result.final_score` | 0 đến 100, càng cao càng an toàn. Dưới 30 là `Risky`, dưới 65 là `Suspicious`, từ 65 trở lên là `Safe` |
| `result.risk_score` / `result.trust_score` | Hai mặt của điểm số, mỗi mặt từ 0 đến 100. Xem [điểm số được tính như thế nào](architecture.md#điểm-số-được-tính-như-thế-nào) |
| `result.reasons.bad_reasons` | Các dấu hiệu cảnh báo, viết bằng tiếng Anh dễ hiểu. `null` nếu không có |
| `result.reasons.good_reasons` | Các dấu hiệu tốt. `null` nếu không có |
| `result.reasons.neutral_reasons` | Những thông tin khác đáng biết. `null` nếu không có |

Phần còn lại của báo cáo chứa chi tiết đằng sau các lý do đó. Bạn có thể bỏ qua, trừ khi muốn hiển thị chúng hoặc tự đưa ra quyết định:

| Trường | Chứa gì |
|---|---|
| `url`, `domain` | URL đã chuẩn hóa được quét và tên miền đăng ký được của nó. Với liên kết rút gọn, đây là nơi nó dẫn đến (xem `short_link`) |
| `redirected_from`, `origin` | Chỉ có khi liên kết được gửi đã chuyển khách truy cập sang một trang khác. `redirected_from` có `url` (như đã gửi), `chain` và `target`; phần còn lại của báo cáo mô tả `target`. `origin` liệt kê những gì liên kết được gửi và các chặng trên đường đi góp thêm vào kết quả (`bad_reasons`, `risk`, `confirmed`); những thứ này đã được tính trong `result` |
| `short_link` | Chỉ có khi liên kết được gửi thuộc một dịch vụ rút gọn URL: `url` (như đã gửi), `chain` (mọi liên kết đã đi qua), `target` và `resolved`. Khi `resolved` là `true`, phần còn lại của báo cáo mô tả `target`; khi là `false`, không tìm được đích đến và kết luận cao nhất chỉ là `Suspicious` |
| `features` | Thứ hạng phổ biến, thông tin về TLD và cấu trúc URL (dịch vụ rút gọn, IP trần, punycode, độ dài, độ sâu, tên miền phụ, từ khóa, ký tự trông giống nhau) |
| `infrastructure` | Các IP đã phân giải, máy chủ tên miền, máy chủ thư |
| `domain_info` | Dữ liệu đăng ký từ RDAP hoặc WHOIS: nhà đăng ký, ngày tạo/hết hạn, tuổi, DNSSEC. `null` nếu tra cứu thất bại hoặc trang nằm trên một nền tảng hosting (`someone.github.io`). Một số cơ quan quản lý tên miền (.de, .eu) không công bố ngày tạo: khi đó `age_known` là `false`, `age_days` là `null`, và `created` là ngày bằng không `0001-01-01T00:00:00Z` |
| `analysis` | Chuỗi chuyển hướng (`chain`, `final_url`, `has_domain_jump`), trạng thái HTTP, HSTS |
| `ssl_info`, `tls_info` | Đơn vị cấp chứng chỉ, thời hạn hiệu lực, tuổi, Certificate Transparency, tên máy chủ có khớp không |
| `content_data` | Trang chứa gì: biểu mẫu (đăng nhập, thanh toán, dữ liệu cá nhân), chúng gửi dữ liệu đi đâu, iframe ẩn, trình theo dõi, và trang có tự xưng là một thương hiệu không sở hữu tên miền này hay không (`brand_check`). Ngoài ra, khi có: `script_redirect` (trang chuyển khách truy cập đi bằng script hoặc meta refresh), `provider_block` (trang cảnh báo hoặc gỡ bỏ của đơn vị hosting hay CDN, ví dụ trang chặn lừa đảo của Cloudflare), và `content_type`/`file_name` với những phản hồi không phải trang web, chẳng hạn tệp tải về. `null` nếu không tải được trang |
| `domain_randomness` | Tên miền trông giống do máy tạo ra đến mức nào |
| `typosquat_result` | Tên miền có đang bắt chước một tên miền nổi tiếng không (`matched_domain`, `distance`) |
| `threat_feeds` | Kết quả đối chiếu với các danh sách lừa đảo và phần mềm độc hại mà máy chủ lưu giữ (mặc định là PhishTank; thêm URLhaus và OpenPhish khi được bật): `listed`, `match` (`url` nếu đúng liên kết này, `host` nếu là một trang khác trên cùng máy chủ của một chủ duy nhất), `sources` và `checked` (các danh sách đã được tải) |
| `safe_browsing`, `web_risk` | Kết luận của Google, khi dịch vụ đó được cấu hình: `listed` và `threat_types` (`SOCIAL_ENGINEERING`, `MALWARE`, `UNWANTED_SOFTWARE`, `POTENTIALLY_HARMFUL_APPLICATION`). Được lược bỏ khi chưa cấu hình. Nếu bạn hiển thị kết luận của Google, điều khoản của họ yêu cầu ghi nguồn "Advisory provided by Google" (Khuyến cáo do Google cung cấp) |
| `phishing` | API trực tiếp của PhishTank. Chỉ được gọi khi danh sách của PhishTank chưa được tải, nên thường là `null`; thay vào đó, `threat_feeds` chứa kết quả của PhishTank |
| `performance` | Tổng thời gian và thời gian của từng mục kiểm tra |

### Lượt quét chưa hoàn tất

Một số mục kiểm tra phụ thuộc vào máy chủ khác, chẳng hạn chính trang web đó, và các máy chủ này có thể chậm hoặc không trả lời. Bạn vẫn nhận được kết quả, và các trường sau cho biết còn thiếu gì.

| Trường | Ý nghĩa |
|---|---|
| `incomplete` | `true` khi một mục kiểm tra còn thiếu có thể làm thay đổi kết luận. Hãy thận trọng với kết luận này và quét lại sau |
| `incomplete_checks` | Tên các mục kiểm tra chưa xong, ví dụ `["whois_lookup"]`. Được lược bỏ khi mọi mục đều đã chạy. Có thể không rỗng trong khi `incomplete` là `false`: việc PhishTank hoặc Google giới hạn số yêu cầu được liệt kê nhưng không làm kết quả bị coi là chưa hoàn tất |
| `errors` | Các thông báo lỗi gốc, để gỡ lỗi. `null` khi không có lỗi |

### Lưu vào cache

url.vet ghi nhớ một kết quả hoàn chỉnh trong 24 giờ, nên kiểm tra lại cùng một liên kết sẽ có ngay và cho câu trả lời như cũ. Kết quả có `incomplete` là `true` không được ghi nhớ, nên bạn có thể thử lại ngay.

### Ví dụ phản hồi

`https://example.com`, quét trên một máy chủ cục bộ. `domain_info.raw` và `performance.timings` đã được rút ngắn ở đây.

<details>
<summary>Hiện toàn bộ phản hồi</summary>

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "features": {
    "rank": 167,
    "tld": {
      "tld": "com",
      "is_trusted_tld": false,
      "is_risky_tld": false,
      "is_icann": true,
      "is_hosting_platform": false
    },
    "url": {
      "url_shortener": false,
      "uses_ip": false,
      "contains_punycode": false,
      "too_long": false,
      "too_deep": false,
      "has_homoglyph": false,
      "subdomain_count": 0,
      "keywords": {
        "has_keywords": false,
        "found": null,
        "categories": null
      }
    }
  },
  "infrastructure": {
    "ip_addresses": [
      "104.20.23.154",
      "172.66.147.243",
      "2606:4700:10::ac42:93f3",
      "2606:4700:10::6814:179a"
    ],
    "nameservers_valid": true,
    "ns_hosts": [
      "hera.ns.cloudflare.com."
    ],
    "mx_records_valid": false,
    "mx_hosts": [
      "."
    ]
  },
  "domain_info": {
    "domain": "EXAMPLE.COM",
    "registrar": "RESERVED-Internet Assigned Numbers Authority",
    "created": "1995-08-14T04:00:00Z",
    "updated": "2026-08-14T08:01:43Z",
    "expiry": "2027-08-13T04:00:00Z",
    "nameservers": [
      "ELLIOTT.NS.CLOUDFLARE.COM",
      "HERA.NS.CLOUDFLARE.COM"
    ],
    "status": [
      "client delete prohibited",
      "client transfer prohibited",
      "client update prohibited"
    ],
    "dnssec": true,
    "age_known": true,
    "age_human": "31 years 2 months",
    "age_days": 11377,
    "raw": "…",
    "source": "RDAP"
  },
  "analysis": {
    "redirection_result": {
      "is_redirected": false,
      "chain_length": 1,
      "chain": [
        "https://example.com"
      ],
      "final_url": "https://example.com",
      "final_url_domain": "example.com",
      "has_domain_jump": false
    },
    "http_status": {
      "code": 200,
      "text": "OK",
      "success": true,
      "is_redirect": false
    },
    "is_hsts_supported": false
  },
  "ssl_info": {
    "Domain": "example.com",
    "HasTLS": true,
    "ChainValid": true,
    "Issuer": "Cloudflare TLS Issuing ECC CA 3",
    "NotBefore": "2026-09-26T22:49:11Z",
    "NotAfter": "2026-12-25T22:56:35Z",
    "AgeDays": 10,
    "Fingerprint": "85CA6AB068E9BCCE88B6C4AA3C47F7D17228134A457F870D3800E6223A0DF07A",
    "IsSuspicious": false,
    "Reasons": null,
    "CTLogged": true,
    "KnownBadChain": false
  },
  "tls_info": {
    "Present": true,
    "Issuer": "SSL Corporation",
    "AgeDays": 10,
    "HostnameMismatch": false
  },
  "content_data": {
    "url": "https://example.com",
    "title": "Example Domain",
    "has_forms": false,
    "has_login_form": false,
    "has_payment_form": false,
    "has_personal_form": false,
    "form_count": 0,
    "forms": null,
    "iframes": null,
    "has_hidden_iframe": false,
    "has_tracking": false,
    "fetch_duration": 204565569,
    "brand_check": {
      "brand_found": "",
      "is_mismatch": false,
      "detected_names": []
    }
  },
  "domain_randomness": {
    "Domain": "example.com",
    "Label": "example",
    "Length": 7,
    "Entropy": 2.521640636343318,
    "EntropyPerChar": 0.3602343766204741,
    "NormalizedEntropy": 0.06050092369175979,
    "VowelRatio": 0.42857142857142855,
    "DigitRatio": 0,
    "UniqueCharRatio": 0.8571428571428571,
    "LongestConsonantRun": 3,
    "BigramEnglishiness": 0.16666666666666666,
    "RandomnessScore": 0.3567918975896066,
    "IsSuspicious": false,
    "Reasons": []
  },
  "typosquat_result": {
    "is_suspicious": false
  },
  "phishing": null,
  "threat_feeds": {
    "listed": false,
    "checked": [
      "PhishTank",
      "URLhaus"
    ]
  },
  "safe_browsing": {
    "listed": false
  },
  "performance": {
    "total_time": "592.511205ms",
    "timings": [
      {
        "task": "safe_browsing_check",
        "time": "590.676581ms"
      },
      {
        "task": "dns_validity_check",
        "time": "234.826085ms"
      },
      {
        "task": "whois_lookup",
        "time": "228.641904ms"
      },
      {
        "task": "…",
        "time": "…"
      }
    ]
  },
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "neutral_reasons": [
        "Standard, officially recognized domain extension.",
        "No email server configured for this domain."
      ],
      "good_reasons": [
        "Global Giant: Ranked #167 worldwide.",
        "Long-standing domain history (31 years 2 months).",
        "Advanced DNS security enabled (DNSSEC)."
      ],
      "bad_reasons": null
    }
  },
  "incomplete": false,
  "errors": null
}
```

</details>

---

## Các endpoint khác

Phần lớn các endpoint này chỉ chạy một mục kiểm tra và chủ yếu hữu ích khi thử nghiệm. [Swagger](#tài-liệu-tương-tác-swagger-ui) cho thấy chính xác mỗi endpoint trả về gì.

Trừ khi phần mô tả nói khác, hãy thêm liên kết dưới dạng `?url=`, như ở trên.

### Phân tích

| Phương thức | Đường dẫn | Mô tả |
|---|---|---|
| `GET` | `/api/v1/analyze` | Chạy mọi mục kiểm tra và trả về báo cáo đầy đủ |
| `POST` | `/api/v1/report` | Báo cáo một kết quả sai. Nội dung JSON: `url` (bắt buộc), `verdict`, `score`, `expected_verdict` (`Safe`/`Suspicious`/`Risky`), `comment` (tối đa 1000 ký tự). Được ghi thêm thành một dòng JSON vào `REPORTS_FILE` (mặc định là `data/reports.jsonl`) |

### Bản thân liên kết

| Phương thức | Đường dẫn | Mô tả |
|---|---|---|
| `GET` | `/api/v1/length` | Liên kết có dài bất thường không? |
| `GET` | `/api/v1/depth` | Nó có nhiều phần một cách bất thường không? |
| `GET` | `/api/v1/punycode` | Nó có dùng punycode, thứ có thể che giấu một cái tên giả, không? |
| `GET` | `/api/v1/ip/check` | Nó có dùng con số (địa chỉ IP) thay cho tên không? |
| `GET` | `/api/v1/url-shortener` | Đó có phải liên kết rút gọn không? |
| `GET` | `/api/v1/trusted-tld` | Nó có phần đuôi đáng tin, chẳng hạn `.gov`, không? |
| `GET` | `/api/v1/risky-tld` | Nó có phần đuôi mà kẻ lừa đảo hay dùng không? |

### Tên miền

| Phương thức | Đường dẫn | Mô tả |
|---|---|---|
| `GET` | `/api/v1/ip/resolve` | Tên miền trỏ đến những địa chỉ IP nào? |
| `GET` | `/api/v1/rank` | Trang web phổ biến đến đâu? |
| `GET` | `/api/v1/domain-info` | Tên miền được đăng ký khi nào, và với công ty nào? |

### Kết nối

| Phương thức | Đường dẫn | Mô tả |
|---|---|---|
| `GET` | `/api/v1/hsts` | Trang có bắt buộc dùng kết nối bảo mật (HSTS) không? |
| `GET` | `/api/v1/redirects` | Liên kết dẫn đến đâu, theo từng bước? |
| `GET` | `/api/v1/status-code` | Trang tải được, hay báo lỗi? |

### Tiện ích

| Phương thức | Đường dẫn | Mô tả |
|---|---|---|
| `GET` | `/health` | url.vet có đang chạy không? |
| `GET` | `/api/v1/health` | Giống trên, có đánh phiên bản |
| `GET` | `/api/v1/screenshot` | Ảnh chụp trang, dạng tệp PNG. `400` nếu nó dẫn đến địa chỉ riêng, `503` khi có quá nhiều yêu cầu đang được xử lý |
| `GET` | `/metrics` | Số liệu để [giám sát](performance.md#số-liệu-prometheus). `404` trừ khi máy khách ở ngay trên máy chủ này hoặc trong mạng riêng |
| `GET` | `/swagger/*` | Trang Swagger |

### Quản trị

Các địa chỉ này cần mật khẩu quản trị. Trước tiên hãy [đặt mật khẩu](security.md#đặt-mật-khẩu).

Đăng nhập để nhận một *token*, thẻ ra vào tạm thời có hiệu lực 24 giờ:

```bash
curl -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" -d '{"password":"your-password"}'
# {"token":"..."}
```

Sau đó gửi token kèm theo mọi yêu cầu, trong một header: `Authorization: Bearer <token>`. Không có nó, bạn sẽ nhận `401`.

| Phương thức | Đường dẫn | Mô tả |
|---|---|---|
| `POST` | `/api/v1/admin/login` | Nội dung JSON: `password`. Trả về `token`. `401` nếu sai mật khẩu, `503` khi chưa cấu hình mật khẩu. Giới hạn 5 lần thử mỗi phút cho mỗi IP |
| `GET` | `/api/v1/admin/stats` | Số lượng, tỷ lệ trúng cache, thời gian trung bình, các tên miền và kết luận hàng đầu, tính trên 100 lượt quét gần nhất |
| `GET` | `/api/v1/admin/recent` | 100 lượt quét gần nhất (`scans`), mới nhất xếp trước |
| `GET` | `/api/v1/admin/errors` | 50 lỗi kiểm tra gần nhất (`errors`), mới nhất xếp trước |
| `GET` | `/api/v1/admin/reports` | Các báo cáo "kết quả sai" từ người dùng (`reports`), mới nhất xếp trước |
| `DELETE` | `/api/v1/admin/reports/{id}` | Xóa một báo cáo |
| `GET` | `/api/v1/admin/cache` | Mọi mục trong cache (`keys`), kèm `prefix`, `ttl_seconds` và `value` |
| `DELETE` | `/api/v1/admin/cache/{key}` | Xóa một mục trong cache |
| `DELETE` | `/api/v1/admin/cache` | Xóa mọi mục trong cache |

Số liệu thống kê, các lượt quét gần đây và lỗi được giữ trong bộ nhớ, nên sẽ trống sau khi khởi động lại.

### Danh sách (cho tiện ích trình duyệt)

Một chương trình có thể tải các danh sách này về và tự tra cứu liên kết, không cần gửi chúng đi đâu. [Tiện ích Chrome](chrome-extension.md) dùng danh sách các trang nổi tiếng để bỏ qua những trang không cần kiểm tra.

Cả hai đều hỗ trợ `ETag`: gửi lại giá trị đó dưới dạng `If-None-Match`, bạn sẽ nhận một phản hồi ngắn `304 Not Modified`, trừ khi danh sách đã thay đổi.

| Phương thức | Đường dẫn | Mô tả |
|---|---|---|
| `GET` | `/api/v1/lists/threats` | Các liên kết lừa đảo và phần mềm độc hại đã biết (PhishTank, URLhaus; không bao giờ có OpenPhish, vì điều khoản của họ cấm chuyển tiếp) dưới dạng các tiền tố SHA-256 dài 8 byte đã sắp xếp, mã hóa base64 trong `prefixes`. Mỗi liên kết được băm ở dạng chuẩn hóa: không có giao thức, tên máy chủ viết thường và bỏ `www.`, bỏ một dấu gạch chéo ở cuối và phần fragment, giữ lại phần truy vấn. Chương trình phía người dùng băm liên kết theo cùng cách đó rồi tra cứu tại chỗ, nên không có gì được gửi đi |
| `GET` | `/api/v1/lists/known-sites` | 10.000 trang phổ biến nhất (`sites`), và các máy chủ thuộc những trang đó nơi bất kỳ ai cũng đăng được nội dung (`user_content`: Google Docs và Sites, GitHub Pages, lưu trữ đám mây…), những nơi này chương trình phía người dùng vẫn nên kiểm tra |

---

## Giới hạn yêu cầu

Mỗi khách truy cập (địa chỉ IP) được gửi 20 yêu cầu mỗi phút, tính trên toàn bộ API. Mỗi câu trả lời cho bạn biết còn lại bao nhiêu:

```
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 19
X-RateLimit-Reset: <dấu thời gian unix>
```

`Reset` là dấu thời gian Unix, tức số giây tính từ năm 1970.

Vượt quá giới hạn, bạn nhận mã trạng thái `429`, và `retry_after` cho biết cần đợi bao nhiêu giây. Nếu không thấy các header này, nghĩa là cache không chạy, và cũng không có giới hạn nào.

Trên máy chủ của riêng mình, bạn có thể đổi giới hạn: xem [performance.md](performance.md#các-chỗ-tinh-chỉnh).

---

## Lỗi

Nếu có gì trục trặc, mã trạng thái là 400 trở lên và câu trả lời giải thích vấn đề. Một số câu trả lời còn có `"status": "ERROR"`.

```json
{ "error": "description of the problem" }
```

<!-- translated from docs/api.md 394bbe1c3050 -->
