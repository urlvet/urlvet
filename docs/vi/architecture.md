# Cách url.vet hoạt động

<!-- languages -->

[English](../architecture.md) · [中文](../zh/architecture.md) · [Español](../es/architecture.md) · [Português (Brasil)](../pt-BR/architecture.md) · [日本語](../ja/architecture.md) · [Français](../fr/architecture.md) · [Русский](../ru/architecture.md) · [Deutsch](../de/architecture.md) · [한국어](../ko/architecture.md) · [Bahasa Indonesia](../id/architecture.md) · [Türkçe](../tr/architecture.md) · **Tiếng Việt**

<!-- /languages -->

Trang này giải thích điều gì xảy ra khi bạn kiểm tra một liên kết, url.vet tìm những gì, và nó đưa ra kết luận như thế nào. Nửa đầu dành cho mọi người. Phần [Dành cho lập trình viên](#dành-cho-lập-trình-viên) nói về mã nguồn.

Nếu gặp từ nào không hiểu, hãy tra trong [bảng thuật ngữ](glossary.md).

## Nói ngắn gọn

Bạn đưa cho url.vet một liên kết. Nó mở trang thay bạn, chạy 21 mục kiểm tra cùng lúc, rồi cộng lại những gì tìm được. Sau đó nó cho bạn:

- **điểm số** từ 0 đến 100, càng cao càng an toàn
- **kết luận**: An toàn (Safe), Đáng ngờ (Suspicious) hoặc Nguy hiểm (Risky)
- **các lý do**, bằng tiếng Anh đơn giản, dễ hiểu

Không có trí tuệ nhân tạo nào đưa ra quyết định. Mỗi điểm đều đến từ một quy tắc mà con người đọc được.

## Các thành phần

![Kiến trúc của url.vet](../../assets/vi/architecture.png)

url.vet gồm bốn thành phần. Mỗi thành phần chạy trong một *container* riêng, một chiếc hộp kín giúp tách biệt các chương trình:

| Thành phần | Tên trong Docker | Nhiệm vụ |
|---|---|---|
| Trang web | `urlvet-web` | Các trang bạn thấy trong trình duyệt |
| Backend | `urlvet-backend` | Bộ não. Nó chạy các mục kiểm tra và tính điểm |
| Chrome | `urlvet-chrome` | Một trình duyệt không có cửa sổ. Nó chụp ảnh trang mà bạn thấy bên cạnh kết quả |
| Cache | `urlvet-valkey` | Trí nhớ ngắn hạn. Nó giữ kết quả trong 24 giờ, nên kiểm tra lại cùng một liên kết sẽ có kết quả ngay |

Trình duyệt của bạn tải trang web, rồi trang web nói chuyện với backend. [Tiện ích Chrome](chrome-extension.md) và các chương trình khác cũng có thể nói chuyện với backend.

**Chỉ backend mới truy cập được internet.** Chrome mở những trang có thể nguy hiểm, nên nó bị cô lập: mọi thứ nó tải đều đi qua một bộ lọc trong backend. Xem [Bảo mật](security.md#chống-ssrf).

Để thực hiện việc kiểm tra, backend liên hệ với:

- trang web mà bạn đang kiểm tra
- các máy chủ DNS, nơi biến những tên như `example.com` thành địa chỉ
- hồ sơ đăng ký (RDAP và WHOIS), cho biết tên miền được đăng ký khi nào
- các danh sách liên kết độc hại đã biết. Chúng được tải về trước, nên chủ sở hữu danh sách không biết bạn kiểm tra liên kết nào
- Google, chỉ khi người vận hành máy chủ đã bật. [Google thấy những gì](configuration.md#danh-sách-mối-đe-dọa-cũng-trong-serverenv) tùy thuộc vào dịch vụ

## Điều gì xảy ra khi bạn kiểm tra một liên kết

![Quy trình quét của url.vet](../../assets/vi/pipeline.png)

1. **Chỉnh lại liên kết cho gọn.** Nếu bạn gõ `example.com`, nó trở thành `https://example.com`.
2. **Tìm trong cache.** Nếu ai đó đã kiểm tra liên kết này trong 24 giờ qua, bạn nhận được kết quả đó ngay.
3. **Đi theo liên kết rút gọn.** Một liên kết như `bit.ly/abc` không cho bạn biết nó dẫn tới đâu. url.vet đi theo nó, tối đa 10 bước, và kiểm tra trang ở cuối. Nếu không tìm được điểm cuối, kết luận không thể tốt hơn Đáng ngờ.
4. **Chạy 21 mục kiểm tra cùng lúc.** Chúng có 15 giây. Nếu mục nào quá chậm, kết quả sẽ cho biết mục nào còn thiếu.
5. **Loại bỏ cảnh báo nhầm.** Một số thứ trông lạ nhưng lại bình thường trên các trang nổi tiếng.
6. **Tính điểm và đưa ra kết luận.**
7. **Đi theo liên kết nếu nó dẫn sang nơi khác.** Một số liên kết chuyển bạn sang một trang web khác. Điều quan trọng là nơi bạn đến cuối cùng, nên url.vet kiểm tra cả trang đó. Một trang web nổi tiếng ở đầu không thể khiến một trang xấu ở cuối trông an toàn.
8. **Lưu kết quả** trong 24 giờ, trừ khi một mục kiểm tra quan trọng bị lỗi.
9. **Hiển thị kết quả cho bạn.** Ảnh chụp trang được tạo riêng và có thể hiện ra muộn hơn một chút.

## Điểm số được tính như thế nào

Mỗi mục kiểm tra có thể cộng **điểm tin cậy** (dấu hiệu tốt) hoặc **điểm rủi ro** (dấu hiệu cảnh báo). Tổng của mỗi loại đi từ 0 đến 100.

### Công thức tính điểm

```
điểm số = 50 + (tin cậy − rủi ro) ÷ 2
```

Một liên kết mà url.vet không biết gì về nó sẽ được 50, đúng ở giữa. Dấu hiệu tốt đẩy điểm lên, còn dấu hiệu cảnh báo kéo điểm xuống.

| Điểm | Kết luận | Ý nghĩa |
|---|---|---|
| 65 đến 100 | **An toàn (Safe)** | Không tìm thấy điều gì đáng lo, và có các dấu hiệu tốt |
| 30 đến 64 | **Đáng ngờ (Suspicious)** | Hãy cẩn thận. Có điều gì đó không ổn, hoặc có quá ít thông tin |
| 0 đến 29 | **Nguy hiểm (Risky)** | Có dấu hiệu cảnh báo mạnh. Đừng nhập bất kỳ thông tin nào |

**Ví dụ.** Một trang có 80 điểm tin cậy và 10 điểm rủi ro. Điểm số của nó là 50 + (80 − 10) ÷ 2 = 85, nên nó An toàn.

**Có hai thứ không bao giờ được coi là An toàn**, dù trang web đáng tin đến đâu:

- **chương trình tải về từ một trang nơi ai cũng có thể tải tệp lên**, chẳng hạn GitHub hoặc Google Drive. Trang đó đáng tin, nhưng người đã tải tệp lên thì chưa chắc
- **liên kết rút gọn mà không đi theo được**, vì không ai biết nó dẫn tới đâu

Điểm của chúng dừng ở 64.

## url.vet kiểm tra những gì

21 mục kiểm tra tìm 39 dấu hiệu, chia thành bảy nhóm.

**Bản thân liên kết** (8 dấu hiệu). Nhóm này không cần kết nối internet.

1. Dùng một con số trần (địa chỉ IP) thay cho tên
2. Dùng *punycode*, một cách viết chữ cái nước ngoài có thể che giấu một cái tên giả
3. Là liên kết rút gọn. Khi đó, trang mà nó dẫn tới sẽ được kiểm tra thay cho nó
4. Rất dài, hơn 150 ký tự
5. Có nhiều phần, sâu hơn 6 cấp thư mục
6. Chứa những từ mà liên kết lừa đảo hay dùng, chẳng hạn `login`, `verify`, `secure` hoặc `update`
7. Có quá nhiều phần trước tên miền, như trong `login.bank.secure.example.com`
8. Có chữ cái nước ngoài trông giống chữ thường, chẳng hạn chữ `а` tiếng Nga trong `аpple.com`

Dấu hiệu 4 và 5 không bị tính là xấu đối với các trang nổi tiếng.

**Kết nối** (4 dấu hiệu)

9. Đi vòng qua nhiều địa chỉ trước khi đến nơi
10. Kết thúc ở một trang web khác. Điều này không bị tính khi một trang nổi tiếng chuyển bạn sang một trang nổi tiếng khác hoặc sang một trang của chính nó
11. Trang bắt buộc dùng kết nối bảo mật (HSTS)
12. Trang tải bình thường hay báo lỗi

**Bản ghi địa chỉ của tên miền, DNS** (3 dấu hiệu)

13. Tên miền có máy chủ tên đang hoạt động
14. Có thể nhận email
15. Tên dẫn tới một địa chỉ có thật

**Chứng chỉ bảo mật** (2 dấu hiệu). Đây là thứ đứng sau biểu tượng ổ khóa trong trình duyệt.

16. Có chứng chỉ, và nó được cấp cho đúng trang web này
17. Chứng chỉ hợp lệ, chưa hết hạn, do một tổ chức có tiếng cấp và được ghi nhận công khai

**Lịch sử và tên của tên miền** (6 dấu hiệu)

18. Trang phổ biến đến đâu, theo danh sách một triệu trang được truy cập nhiều nhất. Không có trong danh sách chỉ bị tính là xấu nếu trang còn mới hoặc không rõ tuổi
19. Phần đuôi, chẳng hạn `.gov` (đáng tin) hoặc một đuôi mà kẻ lừa đảo hay dùng. Hosting miễn phí cũng tính ở đây: một trang như `someone.github.io` được đánh giá riêng, không dựa vào uy tín của GitHub
20. Tuổi của tên miền. Dưới 90 ngày là dấu hiệu cảnh báo, vì các trang lừa đảo thường mới tinh. Trên một năm là dấu hiệu tốt, và càng tốt hơn sau 3 năm và 5 năm. Một số quốc gia không công bố thông tin này, khi đó nó không được tính theo hướng nào
21. Bản ghi địa chỉ có được ký số hay không (DNSSEC)
22. Tên có giống các chữ cái ngẫu nhiên do máy tính tạo ra hay không
23. Tên có bắt chước một tên nổi tiếng hay không: viết sai chính tả một trong 5.000 trang được truy cập nhiều nhất (`paypa1.com`), hoặc ghép thêm từ vào một trong hơn 500 tên thương hiệu (`paypal-login.com`)

**Trang** (12 dấu hiệu)

24. Yêu cầu bạn đăng nhập, trên một trang mới hoặc không ai biết
25. Hỏi thông tin thẻ
26. Hỏi thông tin cá nhân
27. Có một khung ẩn, có thể dùng để đánh cắp lượt nhấp hoặc mật khẩu
28. Có ảnh theo dõi vô hình
29. Tiêu đề nêu tên một thương hiệu không sở hữu tên miền đó. url.vet biết hơn 500 thương hiệu, từ ngân hàng đến công ty giao hàng
30. Một biểu mẫu gửi những gì bạn gõ sang một trang web khác
31. Hỏi mật khẩu mà không có kết nối bảo mật
32. Một script chuyển bạn sang trang web khác
33. Công ty hosting đã thay trang bằng một cảnh báo
34. Trang nằm trong một thư mục của chính WordPress, nơi tội phạm giấu trang trên các trang web bị hack
35. Tải một chương trình về máy (`.exe`, `.msi`, `.apk`, `.dmg`, v.v.)

**Danh sách liên kết độc hại đã biết** (4 dấu hiệu)

36. Chính liên kết này đã bị báo cáo. Danh sách của PhishTank luôn được dùng; có thể bật thêm URLhaus và OpenPhish
37. Các trang khác trên cùng trang web đã bị báo cáo. Điều này chỉ được tính khi một người kiểm soát toàn bộ trang web đó
38. Google Safe Browsing hoặc Web Risk cảnh báo về nó, nếu được bật
39. PhishTank biết nó khi được hỏi trực tiếp. Điều này chỉ xảy ra khi danh sách của họ chưa tải xong

---

## Dành cho lập trình viên

### Mã nguồn nằm ở đâu

```
server/                     backend, viết bằng Go
├── cmd/urlvet/             nơi chương trình bắt đầu
├── internal/
│   ├── analyzer/           chạy các mục kiểm tra và chấm điểm kết quả
│   │   ├── analyze.go      thứ tự các bước, liên kết rút gọn, cache
│   │   ├── runner.go       chạy các mục kiểm tra cùng lúc, có giới hạn thời gian
│   │   ├── tasks.go        21 mục kiểm tra
│   │   ├── exceptions.go   các cảnh báo nhầm đã biết, được loại trước khi chấm điểm
│   │   ├── redirects.go    những đích đến nào cần đi theo
│   │   └── result.go       điểm, kết luận và lý do
│   ├── handler/            các địa chỉ web (endpoint) và thứ chúng trả về
│   │   ├── router.go       danh sách mọi endpoint
│   │   └── middleware/     giới hạn yêu cầu, đăng nhập quản trị, số liệu, log yêu cầu
│   ├── service/
│   │   ├── checks/         mã của từng mục kiểm tra, và kết nối an toàn
│   │   ├── screenshot/     ảnh xem trước trang, và bộ lọc của Chrome
│   │   ├── cache/          nói chuyện với Valkey
│   │   ├── threatfeeds/    danh sách liên kết độc hại, và các dịch vụ của Google
│   │   ├── typosquat/      các tên giống nhau dễ nhầm
│   │   ├── domaininfo/     tuổi và thông tin đăng ký tên miền
│   │   └── rank/           độ phổ biến
│   ├── constants/          thương hiệu, dịch vụ rút gọn liên kết, công ty hosting, thời gian lưu cache
│   ├── logger/             log, đã lược bỏ liên kết và địa chỉ IP
│   └── admintoken/         token đăng nhập quản trị
web/
├── website/                trang web, viết bằng SvelteKit
└── chrome-extension/       tiện ích Chrome
docker/
├── dev/                    bản phát triển
└── prod/                   bản thông thường
docs/                       các trang tài liệu này, mỗi ngôn ngữ khác có một thư mục riêng
```

### Một lượt quét chạy như thế nào

- `GET /api/v1/analyze?url=…` đi tới `handler/analyze.go`, nơi gọi `analyzer.Analyze`.
- Mỗi mục kiểm tra là một *task* chạy trong goroutine riêng. Các task dùng chung một `Input` chỉ đọc và ghi vào một `Output` được bảo vệ bằng khóa (lock). Nếu một task bị sập, các task khác vẫn chạy tiếp.
- Cả lượt quét có 15 giây. Mỗi đích đến được đi theo có thêm 12 giây riêng, và tối đa hai đích đến được đi theo.
- Khi có đích đến được đi theo, điểm tin cậy chỉ đến từ nơi liên kết kết thúc. Điểm rủi ro còn đến từ chính liên kết và mọi điểm dừng trên đường đi. Báo cáo thể hiện những điều này trong `redirected_from` và `origin`.
- `applyExceptions` chạy trước `GenerateResult`, hàm cho điểm và viết các lý do.
- Kết quả không được lưu vào cache nếu một mục kiểm tra có thể thay đổi kết luận bị lỗi.

### Hai bản

| | Phát triển | Thông thường (production) |
|---|---|---|
| Khởi động bằng | `make dev-start` | `make start` |
| Backend | Build lại khi bạn sửa mã | Một chương trình đã biên dịch, trên Alpine Linux |
| Trang web | Vite, ở cổng 5173 | Các tệp dựng sẵn do Caddy phục vụ, ở cổng 3000 |
| Cổng cache 6379 | Mở cho máy tính của bạn | Đóng |

Docker dùng hai mạng. `urlvet-net` nối trang web, backend và cache. `urlvet-chrome-net` chỉ nối Chrome với backend, và không truy cập được internet.

Để chạy một trong hai bản, xem [Cài đặt](setup.md). Để biết lý do đằng sau các lựa chọn này, xem [Quyết định thiết kế](design-decisions.md).

<!-- translated from docs/architecture.md cf31c081ad68 -->
