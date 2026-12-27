# Các quyết định thiết kế

<!-- languages -->

[English](../design-decisions.md) · [中文](../zh/design-decisions.md) · [Español](../es/design-decisions.md) · [Português (Brasil)](../pt-BR/design-decisions.md) · [日本語](../ja/design-decisions.md) · [Français](../fr/design-decisions.md) · [Русский](../ru/design-decisions.md) · [Deutsch](../de/design-decisions.md) · [한국어](../ko/design-decisions.md) · [Bahasa Indonesia](../id/design-decisions.md) · [Türkçe](../tr/design-decisions.md) · **Tiếng Việt**

<!-- /languages -->

Trang này giải thích vì sao url.vet hoạt động như vậy. Mỗi phần nêu chúng tôi đã chọn gì, vì sao, và cái giá phải trả.

## Cách nó đánh giá liên kết

### Không dùng trí tuệ nhân tạo

**Chọn gì:** url.vet dùng các quy tắc do con người viết. Không có AI hay mô hình học máy nào quyết định kết luận.

**Vì sao:** chúng tôi muốn mọi kết luận đều đi kèm lý do mà bạn hiểu và kiểm chứng được. Một mô hình AI có thể bắt được nhiều hơn, nhưng thường không nói được *vì sao* nó đánh dấu một liên kết, và khi đó bạn chỉ còn cách tin nó.

**Cái giá:** những trang lừa đảo rất tinh vi, nhìn mặt nào cũng ổn, có thể lọt qua. Nếu có lúc chúng tôi thêm học máy, nó sẽ chỉ là thêm một dấu hiệu bên cạnh các dấu hiệu khác, không thay thế chúng.

### Liên kết rút gọn: kiểm tra nơi chúng dẫn đến

**Chọn gì:** với một liên kết rút gọn như `bit.ly/abc`, url.vet tìm trang thật rồi kiểm tra trang đó. Nếu không tìm được, kết luận không thể tốt hơn Đáng ngờ (Suspicious).

**Vì sao:** liên kết rút gọn không cho bạn biết gì về đích đến. Và vì bản thân bit.ly là một trang phổ biến, đáng tin, mọi liên kết rút gọn sẽ trông an toàn nếu chúng tôi chỉ đánh giá bit.ly.

### Chuyển hướng: đánh giá trang bạn đến cuối cùng

**Chọn gì:** một số liên kết mở một trang web rồi chuyển bạn sang trang khác. url.vet chỉ lấy dấu hiệu tốt từ trang *cuối cùng*, nhưng lấy dấu hiệu cảnh báo từ mọi bước.

**Vì sao:** bạn gõ mật khẩu ở trang cuối, nên chính trang đó phải giành được lòng tin của bạn. Một liên kết bắt đầu ở google.com có thể kết thúc ở bất cứ đâu. Nhưng nếu bản thân liên kết đã gây hiểu lầm, một trang sạch ở cuối cũng không bào chữa được cho nó.

**Chi tiết:**

- Di chuyển trong cùng một trang web hoặc công ty, chẳng hạn từ zoom.us sang zoom.com, không tính là rời đi.
- Nếu liên kết nằm trong danh sách liên kết độc hại đã biết, nó là Nguy hiểm (Risky) dù kết thúc ở đâu.
- Khi một trang *không rõ* đưa url.vet đến một trang *nổi tiếng*, url.vet không tin điều đó. Kẻ lừa đảo làm vậy có chủ đích: chúng đưa bộ quét đến google.com còn người thật đến trang giả. Cú nhảy này bị tính là điểm trừ cho liên kết.
- Khi một trang không rõ dẫn đến một trang không rõ khác, url.vet đi theo, và chặng dừng thêm đó được tính là một dấu hiệu cảnh báo.

### Có những thứ không thể gọi là An toàn (Safe)

**Chọn gì:** có hai phát hiện chặn điểm số ở mức 64 (Đáng ngờ) thay vì trừ điểm: tải một chương trình từ trang mà ai cũng tải tệp lên được, và một liên kết rút gọn không đi theo được.

**Vì sao:** GitHub là trang đáng tin, nhưng một chương trình trên GitHub chỉ đáng tin bằng đúng người lạ đã tải nó lên. Tiếng tốt của GitHub mang lại nhiều điểm đến mức trừ đi vài điểm cũng chẳng thay đổi gì. Một mức trần nói đúng điều chúng tôi muốn nói: chúng tôi không thể cam đoan cái này an toàn.

### Hosting miễn phí: đánh giá riêng từng trang

**Chọn gì:** một trang như `something.weebly.com` không được hưởng nhờ tuổi đời hay độ phổ biến của Weebly.

**Vì sao:** ai cũng có thể tạo một trang như vậy trong vài phút. Trước khi có quy tắc này, `xfinitylogin.weebly.com`, một trang đăng nhập giả, được đánh giá là An toàn (Safe) vì Weebly lâu đời và phổ biến.

### Tên thương hiệu: chặt và lỏng

**Chọn gì:** một số cụm từ, chẳng hạn "PayPal", được tính dù xuất hiện ở đâu trong tiêu đề trang. Những cụm khác, như "Santander" hay "Amazon", chỉ được tính nếu trang yêu cầu bạn đăng nhập hoặc thanh toán, hoặc nằm trên hosting miễn phí.

**Vì sao:** chữ "Facebook" phía trên một biểu mẫu đăng nhập ở một trang không rõ là dấu hiệu lừa đảo mạnh. Nhưng Santander cũng là tên một thành phố, còn Amazon cũng là tên một khu rừng mưa. Chia tên ra hai loại giúp bắt được hàng giả mà không buộc oan các blog du lịch. Các trang nổi tiếng được nhắc đến bất kỳ thương hiệu nào, trừ khi đó là nơi ai cũng đăng bài được.

## Quyền riêng tư

### Danh sách mối đe dọa được tải về

**Chọn gì:** url.vet tải các danh sách liên kết độc hại đã biết về và tìm trong bản sao của mình, thay vì hỏi chủ danh sách về từng liên kết.

**Vì sao:** nhanh tức thì, luôn hoạt động, và không ai biết bạn kiểm tra liên kết nào. Khi chúng tôi hỏi PhishTank về từng liên kết, khoảng ba trong bốn yêu cầu bị từ chối vì gửi quá dày.

**Cái giá:** bản sao của chúng tôi có thể cũ đến 6 giờ, và không có những báo cáo mà PhishTank chưa xác nhận.

Chỉ những danh sách có quy định cho phép mới được bật sẵn. Xem [ai được dùng danh sách nào](configuration.md#danh-sách-mối-đe-dọa-cũng-trong-serverenv).

### Google Safe Browsing không nhận được liên kết của bạn

**Chọn gì:** url.vet chỉ gửi cho Google vài ký tự đầu của một phiên bản đã xáo trộn của liên kết. Google trả về mọi mục bắt đầu giống vậy, và url.vet tự tìm mục khớp.

**Vì sao:** trang quyền riêng tư của chúng tôi cam kết nói rõ liên kết của bạn đi đâu. Theo cách này, Google không biết bạn đã kiểm tra liên kết nào. Làm vậy tốn công hơn gửi thẳng liên kết, nhưng đáng.

### Log lược bỏ bớt thông tin

**Chọn gì:** log của url.vet chỉ chứa tên trang, không chứa liên kết đầy đủ, và không có địa chỉ IP.

**Vì sao:** liên kết đầy đủ có thể chứa thông tin riêng tư, chẳng hạn mã đặt lại mật khẩu.

---

## Dành cho lập trình viên

### Go cho backend

Phần lớn một lượt quét là chờ các máy chủ khác. Go giúp chờ nhiều nơi cùng lúc một cách dễ dàng và vẫn chạy tiếp nếu một mục kiểm tra bị sập. Kết quả là một chương trình nhỏ, không cần cài thêm gì khác.

### Cả 21 mục kiểm tra khởi động cùng lúc

Mục chậm nhất quyết định tổng thời gian, bất kể thứ tự. Chạy các mục nhanh trước rồi bỏ qua những mục khác sẽ làm mã khó theo dõi hơn mà tiết kiệm chẳng bao nhiêu.

Cái giá là lượt quét nào cũng làm toàn bộ công việc, ngay cả khi một mục kiểm tra sớm đã đủ kết luận. Ảnh xem trước trang là ngoại lệ: đó là một yêu cầu riêng, chỉ được thực hiện khi có người muốn xem.

### Một yêu cầu cho ba mục kiểm tra

Chuyển hướng, HSTS và trạng thái của trang đều đến từ cùng một phản hồi, nên `httpCombinedTask` chỉ tải một lần. HSTS được đọc từ câu trả lời của chính trang được quét, không phải từ chặng dừng cuối, vì một tệp tải từ github.com kết thúc ở một máy chủ lưu trữ không gửi HSTS.

### Valkey thay cho cơ sở dữ liệu

url.vet chỉ cần tra nhanh "liên kết này → kết quả này" và quên nó sau một ngày. Cache làm đúng việc đó. Cái giá là không có lịch sử kiểm tra dài hạn. Muốn có thì cần cơ sở dữ liệu, việc này nằm trong danh sách ý tưởng của chúng tôi.

### SvelteKit cho trang web

Cùng một mã nguồn có thể được build theo hai cách. Khi bạn tự vận hành, đó là một thư mục gồm các tệp làm sẵn do Caddy phục vụ, không có gì thêm phải chạy hay cập nhật. Trên url.vet, nó chạy trên máy chủ, nhờ đó liên kết được chia sẻ hiện được ảnh xem trước.

Dù theo cách nào, trình duyệt của khách truy cập cũng nói chuyện trực tiếp với backend. Vì vậy backend phải cho phép địa chỉ của trang web (`CORS_ALLOWED_ORIGINS`).

### Chrome của riêng mình cho ảnh xem trước trang

Chúng tôi tự chạy Chrome và điều khiển nó bằng thư viện chromedp, thay vì trả tiền cho dịch vụ chụp màn hình. Mỗi ảnh không tốn đồng nào, và không công ty nào khác biết trang nào được kiểm tra. Cái giá là khoảng 300 MB bộ nhớ trở lên.

### Gin cho API

Gin là thư viện Go được dùng rộng rãi, lo việc xử lý địa chỉ web và các bước dùng chung, chẳng hạn giới hạn yêu cầu. Không có nó, chúng tôi phải tự viết những phần đó.

### slog cho log

`slog` là một phần của Go, nên không phải cài thêm gì. Mọi việc ghi log đều đi qua `internal/logger`, nơi các thông tin riêng tư được loại bỏ ở một chỗ duy nhất. Log là văn bản có màu trong môi trường phát triển và là JSON trong các trường hợp khác.

### Giấy phép AGPL-3.0

Bất kỳ ai cũng được dùng và sửa đổi url.vet miễn phí. Nếu một công ty cung cấp phiên bản đã sửa đổi dưới dạng dịch vụ, họ phải chia sẻ các thay đổi, nhờ đó các cải tiến luôn đến được với mọi người. Công ty nào không làm được điều đó có thể mua [giấy phép thương mại](../../COMMERCIAL.md).

<!-- translated from docs/design-decisions.md ebf5f0608ac1 -->
