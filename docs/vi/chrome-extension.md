# url.vet cho Chrome

<!-- languages -->

[English](../../web/chrome-extension/README.md) · [中文](../zh/chrome-extension.md) · [Español](../es/chrome-extension.md) · [Português (Brasil)](../pt-BR/chrome-extension.md) · [日本語](../ja/chrome-extension.md) · [Français](../fr/chrome-extension.md) · [Русский](../ru/chrome-extension.md) · [Deutsch](../de/chrome-extension.md) · [한국어](../ko/chrome-extension.md) · [Bahasa Indonesia](../id/chrome-extension.md) · [Türkçe](../tr/chrome-extension.md) · **Tiếng Việt**

<!-- /languages -->

Tiện ích này đưa url.vet vào trình duyệt của bạn. Nó cảnh báo bạn về các trang nguy hiểm trong lúc bạn lướt web, và cho bạn kiểm tra bất kỳ liên kết nào mà không phải rời trang.

## Nó làm được gì

- **Cảnh báo bạn về trang nguy hiểm.** Khi bạn mở một trang, tiện ích kiểm tra nó và hiện cảnh báo nếu trang là Nguy hiểm (Risky). Bạn có thể chọn được cảnh báo cả với trang Đáng ngờ (Suspicious).
- **Ngăn bạn quay lại.** Nếu một trang đã bị xác định là Nguy hiểm và bạn mở lại trong vòng một giờ, bạn sẽ thấy cảnh báo thay vì trang đó.
- **Canh giữ mật khẩu của bạn.** Nếu bạn bắt đầu gõ mật khẩu trên một trang không phải An toàn (Safe), nó cảnh báo bạn trước.
- **Kiểm tra liên kết giúp bạn.** Nhấp vào biểu tượng tiện ích để kiểm tra trang bạn đang xem, hoặc dán một liên kết hay cả một tin nhắn. Bạn cũng có thể nhấp chuột phải vào liên kết hoặc đoạn văn bản đã bôi đen rồi chọn *Check this link with url.vet* (kiểm tra liên kết này bằng url.vet).
- **Hiện một chấm màu** trên biểu tượng: xanh lá, vàng hoặc đỏ. Chấm vàng và đỏ còn có dấu **!** hoặc **?**, nên bạn không cần phân biệt được màu. Màu xám nghĩa là không kiểm tra được trang.
- **Ghi nhớ các trang bạn tin tưởng.** Nhấp *Trust this site* (tin tưởng trang này) trên cảnh báo, hoặc thêm trang trong Settings (cài đặt), và trang đó sẽ không bị kiểm tra nữa.

Nếu một kết quả bị sai, bạn có thể báo cáo ngay trong cùng cửa sổ đó.

### Quyền riêng tư của bạn

Để kiểm tra một trang, tiện ích gửi địa chỉ của trang đến url.vet, không gửi gì khác từ trang đó. 10.000 trang web nổi tiếng nhất không được gửi đi khi bạn lướt web, trừ những chỗ trên đó mà ai cũng đăng được nội dung, chẳng hạn Google Sites.

Khi bạn cài tiện ích, Chrome thông báo rằng nó có thể "read and change data on all websites" (đọc và thay đổi dữ liệu trên mọi trang web). Nó cần quyền này để kiểm tra các trang bạn mở và hiện cảnh báo trên đó. Bạn có thể tắt cảnh báo trên trang và tính năng canh giữ mật khẩu trong Settings.

## Cài đặt

Bạn build tiện ích trên máy tính rồi thêm nó vào Chrome. Bạn cần [Node.js](https://nodejs.org) 24.

**1. Build tiện ích.** Từ thư mục chính `urlvet`:

```bash
cd web/chrome-extension
npm install
npm run build
```

Lệnh này tạo ra một thư mục tên là `dist`.

**2. Thêm vào Chrome:**

1. Gõ `chrome://extensions` vào thanh địa chỉ rồi nhấn Enter.
2. Bật **Developer mode** (chế độ nhà phát triển), ở góc trên bên phải.
3. Nhấp **Load unpacked** (tải tiện ích đã giải nén) và chọn thư mục `web/chrome-extension/dist`.

Tiện ích giờ đã xuất hiện trong Chrome. Nếu không thấy biểu tượng, hãy nhấp vào hình mảnh ghép cạnh thanh địa chỉ rồi ghim nó.

### Dùng máy chủ của riêng bạn

Tiện ích dùng máy chủ công khai của url.vet. Để dùng máy chủ của bạn, nhấp vào biểu tượng của nó, mở Settings và nhập địa chỉ. Nếu url.vet đang chạy trên máy tính của bạn, chỉ cần nhấp **Use localhost** (dùng localhost).

---

## Dành cho lập trình viên

Chạy `npm run watch` để tự build lại khi bạn sửa mã. Sau mỗi lần build, nhấp mũi tên tải lại trên thẻ của tiện ích trong `chrome://extensions`, rồi tải lại các tab đang mở.

Để xem thông báo lỗi:

- **Từ cửa sổ nhỏ:** nhấp chuột phải vào biểu tượng và chọn **Inspect popup**.
- **Từ phần chạy nền:** nhấp **service worker** trên thẻ của tiện ích.

### Bài kiểm thử

```bash
npm test             # các bài kiểm thử nhanh
npm run test:e2e     # thử mọi tính năng trong trình duyệt thật
```

Lệnh thứ hai cần url.vet đang chạy trên máy tính của bạn (`make dev-up`) và một bản Chrome hoặc Chromium đầy đủ. Nó dùng bản đi kèm Playwright nếu đã cài; nếu chưa, hãy đặt `CHROME_PATH` trỏ tới bản của bạn. Nó lưu ảnh vào `e2e/shots/`.

Từ thư mục chính, bạn cũng có thể dùng `make test-extension` và `make test-extension-e2e`.

### Mọi thứ nằm ở đâu

| Tệp hoặc thư mục | Tác dụng |
|---|---|
| `src/background.js` | Kiểm tra trang, ghi nhớ kết quả trong một giờ (hoặc đến khi Chrome đóng), chặn trang nguy hiểm, và điều khiển chấm màu cùng menu chuột phải |
| `src/lists.js` | Biết những trang nào nổi tiếng, và trong số đó trang nào cho phép bất kỳ ai đăng trang |
| `src/popup.js` | Cửa sổ nhỏ mở ra khi bạn nhấp vào biểu tượng |
| `src/blocked.js` | Trang hiện ra thay cho một trang nguy hiểm |
| `src/content/` | Cảnh báo hiện trên trang, và phần canh giữ mật khẩu. Nó được tách khỏi mã của chính trang, nên trang không thể thay đổi hay chặn nó |
| `src/render.js` | Hiển thị kết luận, điểm số và lý do. Nó thêm mọi thứ dưới dạng văn bản thuần, nên trang độc hại không thể lén đưa mã vào |
| `src/shared.js` | Các thiết lập, cùng câu chữ dùng chung với trang web |
| `public/` | Bản mô tả tiện ích cho Chrome, các trang, biểu tượng và phông chữ của nó (Geist, Geist Mono và Instrument Serif, theo giấy phép OFL) |

Danh sách các trang nổi tiếng lấy từ máy chủ, tại `/api/v1/lists/known-sites`.

<!-- translated from web/chrome-extension/README.md a3df165a4b10 -->
