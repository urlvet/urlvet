# Bảng thuật ngữ

<!-- languages -->

[English](../glossary.md) · [中文](../zh/glossary.md) · [Español](../es/glossary.md) · [Português (Brasil)](../pt-BR/glossary.md) · [日本語](../ja/glossary.md) · [Français](../fr/glossary.md) · [Русский](../ru/glossary.md) · [Deutsch](../de/glossary.md) · [한국어](../ko/glossary.md) · [Bahasa Indonesia](../id/glossary.md) · [Türkçe](../tr/glossary.md) · **Tiếng Việt**

<!-- /languages -->

Giải thích ngắn gọn, dễ hiểu về các từ dùng trong url.vet và tài liệu của nó, xếp từ A đến Z theo thuật ngữ tiếng Anh.

## A

**Admin page (trang quản trị)**: trang riêng tại `/admin`, nơi người vận hành url.vet xem được các lượt kiểm tra gần đây, lỗi và báo cáo. Trang này cần mật khẩu.

**Analyzer (bộ phân tích)**: phần của url.vet chạy mọi mục kiểm tra trên một liên kết và thu thập kết quả.

**API**: cách để một chương trình sử dụng một chương trình khác. Trang web url.vet dùng API của url.vet để kiểm tra liên kết, và chương trình của bạn cũng làm được như vậy. Xem [tài liệu API](api.md).

**AGPL-3.0**: giấy phép của url.vet. Bạn được dùng, sửa đổi và chia sẻ url.vet miễn phí. Nếu bạn vận hành một phiên bản đã sửa đổi làm dịch vụ cho người khác, bạn phải chia sẻ các thay đổi của mình với họ.

## B

**Backend**: phần của url.vet chạy trên máy chủ và làm việc thật sự. Bạn không nhìn thấy nó trực tiếp.

**Brand mismatch (thương hiệu không khớp)**: khi tiêu đề trang nêu tên một công ty, nhưng tên miền không thuộc về công ty đó. Ví dụ, một trang có tiêu đề "PayPal Login" trên `my-shop-site.com`.

## C

**Cache (bộ nhớ đệm)**: trí nhớ ngắn hạn. url.vet giữ các kết quả hoàn chỉnh trong 24 giờ, nên kiểm tra lại cùng một liên kết sẽ có kết quả ngay. *Cache hit* nghĩa là đã có sẵn kết quả. *Cache miss* nghĩa là url.vet phải kiểm tra liên kết.

**Caddy**: chương trình đón khách truy cập vào một trang web và cho họ kết nối bảo mật `https://`.

**Certificate (chứng chỉ TLS hoặc SSL)**: thẻ căn cước số của một trang web. Nhờ nó mà trình duyệt hiện được biểu tượng ổ khóa. Có chứng chỉ không chứng minh trang đó trung thực, vì kẻ lừa đảo cũng lấy được chứng chỉ.

**Certificate Transparency (minh bạch chứng chỉ, CT log)**: hồ sơ công khai về mọi chứng chỉ. Một chứng chỉ không có trong đó thì hơi bất thường.

**Combo-squatting (ghép từ giả mạo)**: thêm từ vào tên thương hiệu để một tên miền giả trông như thật, chẳng hạn `paypal-login.com`. url.vet tìm hơn 500 tên thương hiệu bị dùng theo cách này.

**Container**: một chiếc hộp kín chứa một chương trình cùng mọi thứ nó cần. url.vet chạy trong bốn container. Xem *Docker*.

**CORS**: quy tắc của trình duyệt về việc những trang web nào được dùng một API. Nếu trang web của chính bạn không được cho phép, việc kiểm tra trên đó sẽ lỗi. Xem [thiết lập này](configuration.md#thiết-lập-chung).

## D

**DNS**: danh bạ điện thoại của internet. Nó biến một cái tên như `example.com` thành con số mà máy tính sử dụng.

**DNSSEC**: chữ ký số trên các bản ghi DNS, chứng minh không ai sửa đổi chúng. Có nó là dấu hiệu tốt. Không có thì chẳng nói lên điều gì, vì hầu hết các trang trung thực đều không có.

**Docker**: chương trình miễn phí chạy các chương trình khác trong container, để bạn không phải tự cài từng phần.

**Domain (tên miền)**: tên của một trang web, chẳng hạn `example.com`.

**Domain age (tuổi tên miền)**: tên miền đã được đăng ký cách đây bao lâu. Các trang lừa đảo thường chỉ mới vài ngày hoặc vài tuần tuổi. Dưới 90 ngày là dấu hiệu cảnh báo, còn trên một năm là dấu hiệu tốt.

## E

**Endpoint**: một địa chỉ web của API, làm một việc nhất định. `/api/v1/analyze` kiểm tra một liên kết.

**Entropy (độ ngẫu nhiên)**: một đoạn văn bản trông ngẫu nhiên đến đâu. `xq2k9f.net` trông ngẫu nhiên hơn `sunflower.net`. Tội phạm thường để máy tính tự nghĩ ra tên miền.

**Environment variable (biến môi trường)**: tên gọi khác của một thiết lập. url.vet đọc chúng từ các tệp tên là `.env`. Xem [Cấu hình](configuration.md).

**eTLD+1**: xem *Registrable domain*.

## F

**False positive (cảnh báo nhầm)**: một trang trung thực mà url.vet đánh dấu là Đáng ngờ hoặc Nguy hiểm, thường vì trang đó còn mới.

**Final URL (URL cuối cùng)**: địa chỉ mà bạn đến sau mọi lần chuyển hướng.

**Firewall (tường lửa)**: người gác cổng quyết định kết nối nào được đến một máy tính.

## G

**Goroutine**: một việc nhỏ bên trong chương trình viết bằng Go. Nhiều goroutine có thể chạy cùng lúc. url.vet dùng một goroutine cho mỗi mục trong 21 mục kiểm tra.

## H

**Hash (mã băm)**: phiên bản đã xáo trộn của một đoạn văn bản. Cùng một văn bản luôn cho cùng một mã băm, nhưng bạn không thể biến mã băm ngược lại thành văn bản. url.vet lưu mã băm của mật khẩu quản trị thay vì chính mật khẩu.

**Headless Chrome (Chrome không giao diện)**: trình duyệt Chrome không có cửa sổ. url.vet dùng nó để chụp ảnh trang, nên bạn không phải tự mở trang đó.

**Homograph attack (tấn công bằng chữ giống nhau)**: dùng những chữ cái trông giống hệt nhau để giả một cái tên. Trong `аpple.com`, chữ cái đầu tiên là chữ `а` tiếng Nga, nên đó là một trang web khác.

**Hosting platform (nền tảng hosting)**: dịch vụ nơi bất kỳ ai cũng có thể đặt một trang web, chẳng hạn GitHub Pages, Vercel hoặc Weebly. Mỗi trang ở đó có tên riêng, như `someone.github.io`. url.vet đánh giá riêng trang đó, không dựa vào tiếng tốt của nền tảng.

**HSTS**: cách để một trang web yêu cầu trình duyệt luôn dùng kết nối bảo mật. Có nó là một dấu hiệu tốt nhỏ.

## I

**iframe**: một trang được hiển thị bên trong trang khác. Một iframe *ẩn* có thể bị dùng để đánh cắp lượt nhấp hoặc tải thứ gì đó có hại mà bạn không hay biết.

**IP address (địa chỉ IP)**: con số nhận diện một kết nối trên internet, chẳng hạn `93.184.216.34`. Các trang web trung thực dùng tên, nên một liên kết chỉ có số là dấu hiệu cảnh báo.

## L

**Localhost**: "máy tính này". `http://localhost:3000` mở một trang web chạy trên chính máy tính bạn đang dùng, và không ai khác mở được nó.

**Logs (nhật ký)**: các thông báo mà chương trình ghi lại trong lúc chạy. Chúng giúp bạn tìm ra điều gì đã sai.

**LRU (least recently used, lâu nhất chưa dùng)**: quy tắc cho một cache đã đầy. Thứ nào lâu nhất chưa được dùng đến sẽ bị xóa trước.

## M

**MX record (bản ghi MX)**: cho biết tên miền nhận email ở đâu. Tên miền không có bản ghi này thì không nhận được email, điều hơi bất thường với một công ty thật.

**Middleware**: đoạn mã chạy trước hoặc sau mỗi yêu cầu, chẳng hạn để đếm số yêu cầu hoặc kiểm tra mật khẩu.

## N

**NS record (bản ghi NS)**: cho biết máy chủ nào giữ các bản ghi DNS của một tên miền. Nếu thiếu, tên miền đó bị hỏng, hết hạn hoặc không được dùng.

**Normalize (chuẩn hóa)**: chỉnh lại liên kết cho gọn để cùng một địa chỉ luôn được viết theo cùng một cách. `Example.com` trở thành `https://example.com`.

## O

**OpenPhish**: một danh sách liên kết lừa đảo. Bản miễn phí chỉ dành cho cá nhân hoặc nghiên cứu học thuật, nên nó bị tắt cho đến khi bạn bật.

## P

**Phishing (lừa đảo trực tuyến)**: lừa mọi người tiết lộ mật khẩu, số thẻ hoặc thông tin riêng tư khác, thường bằng một trang web giả.

**PhishTank**: danh sách công khai các liên kết lừa đảo do tình nguyện viên báo cáo và kiểm tra. url.vet tải danh sách này mỗi 6 giờ.

**Port (cổng)**: một cánh cửa được đánh số trên máy tính. Mỗi chương trình dùng cửa riêng của mình. Trang web của url.vet dùng cổng 3000, còn backend dùng cổng 8080.

**Proxy**: chương trình đứng giữa khách truy cập và máy chủ để chuyển tiếp thông điệp. Một *reverse proxy* như Caddy là cửa trước của một trang web.

**Punycode**: cách viết những tên có chữ cái như `ü` chỉ bằng các chữ cái cơ bản. `münchen.de` trở thành `xn--mnchen-3ya.de`. Nó hữu ích, nhưng cũng có thể che giấu một cái tên giả.

## R

**Rank (thứ hạng)**: một trang web phổ biến đến đâu, theo danh sách của Tranco gồm một triệu trang được truy cập nhiều nhất.

**Rate limit (giới hạn số yêu cầu)**: số yêu cầu một khách truy cập được gửi trong một khoảng thời gian. Với url.vet, con số đó là 20 mỗi phút.

**RDAP**: cách hiện đại để tra xem tên miền được đăng ký khi nào và với công ty nào. Nếu tên miền không có hồ sơ RDAP, url.vet dùng *WHOIS*.

**Reason (lý do)**: một câu trong kết quả giải thích điều url.vet tìm thấy. Lý do có thể là tốt, xấu hoặc trung tính.

**Redirect (chuyển hướng)**: khi một địa chỉ chuyển bạn sang địa chỉ khác. *Chuỗi chuyển hướng* (redirect chain) là danh sách mọi điểm dừng trên đường đi.

**Registrable domain (tên miền đăng ký được)**: phần địa chỉ mà ai đó đã đăng ký và sở hữu. Trong `mail.google.co.uk`, đó là `google.co.uk`. Lập trình viên còn gọi nó là *eTLD+1*.

**Repository (kho mã nguồn, repo)**: thư mục chứa mã nguồn của một dự án và lịch sử của nó.

**Risk score (điểm rủi ro)**: tổng của mọi dấu hiệu cảnh báo, từ 0 đến 100.

## S

**Safe Browsing**: danh sách các trang web nguy hiểm của Google. url.vet dùng được nó nếu bạn thêm khóa miễn phí, chỉ cho mục đích phi thương mại. Google chỉ nhận một mẩu ngắn đã xáo trộn của liên kết, không phải chính liên kết đó. Ở bất kỳ nơi nào hiển thị câu trả lời của mình, Google yêu cầu có dòng chữ "Advisory provided by Google" (Khuyến cáo do Google cung cấp).

**Score (điểm số)**: một số từ 0 đến 100. Càng cao càng an toàn. Xem [cách tính](architecture.md#điểm-số-được-tính-như-thế-nào).

**Self-hosting (tự vận hành)**: chạy bản riêng của một dịch vụ trên máy tính hoặc máy chủ của chính bạn.

**Short link (liên kết rút gọn)**: địa chỉ ngắn chuyển bạn tới một địa chỉ dài hơn, chẳng hạn `bit.ly/abc`. Bạn không thấy được nó dẫn tới đâu, nên url.vet đi theo nó và kiểm tra trang thật.

**Signal (dấu hiệu)**: một điều mà url.vet xem xét, chẳng hạn "tên miền này mới 3 ngày tuổi". Có 39 dấu hiệu.

**SSRF (server-side request forgery, giả mạo yêu cầu từ phía máy chủ)**: lừa một máy chủ mở các địa chỉ riêng bên trong mạng của chính nó. [Cách url.vet ngăn chặn](security.md#chống-ssrf).

**Subdomain (tên miền phụ)**: tên đứng trước một tên miền. Trong `mail.example.com`, đó là `mail`.

## T

**Task**: một trong 21 mục kiểm tra, theo cách gọi trong mã nguồn.

**Threat list (danh sách mối đe dọa, threat feed)**: danh sách các liên kết đã bị báo cáo là nguy hiểm.

**TLD (top-level domain, tên miền cấp cao nhất)**: phần đuôi của tên miền, chẳng hạn `.com` hoặc `.org`. Một số đuôi, như `.gov`, chỉ được cấp cho những tổ chức nhất định nên đáng tin. Những đuôi khác thì rẻ và được kẻ lừa đảo ưa dùng.

**TLS**: công nghệ giúp kết nối được riêng tư. Đó là chữ "s" trong `https`.

**Token**: thẻ ra vào tạm thời. Sau khi đăng nhập làm quản trị viên, bạn nhận được một token có hiệu lực 24 giờ.

**Trust score (điểm tin cậy)**: tổng của mọi dấu hiệu tốt, từ 0 đến 100.

**Typosquatting (giả mạo bằng lỗi chính tả)**: đăng ký một phiên bản viết sai của tên nổi tiếng, chẳng hạn `paypa1.com`, và mong không ai để ý.

## U

**URL**: một địa chỉ web, chẳng hạn `https://example.com/page`. Trong ngôn ngữ hằng ngày, đó là liên kết (link).

**URL shortener (dịch vụ rút gọn liên kết)**: dịch vụ tạo ra các liên kết rút gọn. url.vet biết hơn 2.000 dịch vụ như vậy.

**URLhaus**: danh sách các liên kết phát tán chương trình độc hại. Khóa được cấp miễn phí cho mục đích phi lợi nhuận.

## V

**Valkey**: chương trình url.vet dùng làm cache. Nó hoạt động giống như Redis.

**Verdict (kết luận)**: câu trả lời của url.vet về một liên kết:

| Điểm | Kết luận |
|---|---|
| 65 đến 100 | **An toàn (Safe)** |
| 30 đến 64 | **Đáng ngờ (Suspicious)** |
| 0 đến 29 | **Nguy hiểm (Risky)** |

**Volume**: vùng lưu trữ do Docker trông coi. Nội dung của nó vẫn còn khi một container được thay thế.

## W

**Web Risk**: danh sách các trang web nguy hiểm của Google dành cho doanh nghiệp. Nó cần tài khoản thanh toán. Khác với Safe Browsing, ở đây Google nhận toàn bộ liên kết.

**WHOIS**: cách cũ hơn để tra xem tên miền được đăng ký khi nào. Xem *RDAP*.

<!-- translated from docs/glossary.md b9f4b4cd9c8a -->
