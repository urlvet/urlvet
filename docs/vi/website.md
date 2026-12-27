# Trang web url.vet

<!-- languages -->

[English](../../web/website/README.md) · [中文](../zh/website.md) · [Español](../es/website.md) · [Português (Brasil)](../pt-BR/website.md) · [日本語](../ja/website.md) · [Français](../fr/website.md) · [Русский](../ru/website.md) · [Deutsch](../de/website.md) · [한국어](../ko/website.md) · [Bahasa Indonesia](../id/website.md) · [Türkçe](../tr/website.md) · **Tiếng Việt**

<!-- /languages -->

Thư mục này chứa mã nguồn của trang web bạn thấy tại [url.vet](https://url.vet). Bạn dán một liên kết, và trang web hiển thị kết luận, các lý do và ảnh chụp trang.

**Bạn chỉ cần trang này nếu muốn thay đổi trang web.** Để chạy url.vet, hãy xem [Cài đặt](setup.md).

Trang web không tự kiểm tra liên kết. Nó gửi liên kết tới backend và hiển thị câu trả lời. Nó được xây dựng bằng SvelteKit 3, Svelte 5, Tailwind CSS 4 và TypeScript.

## Khởi động

Cách dễ nhất là chạy tất cả cùng nhau. Từ thư mục chính `urlvet`:

```bash
make dev-start
```

[Cài đặt: Phát triển](setup.md#phát-triển) giải thích các thiết lập bạn cần làm trước. Sau đó mở [localhost:5173](http://localhost:5173). Trang tự cập nhật khi bạn sửa mã.

Nếu backend đã chạy sẵn, bạn có thể chỉ khởi động trang web. Bạn cần [Node.js](https://nodejs.org) 24:

```bash
cd web/website
npm install
npm run dev
```

## Thiết lập

Chỉ có một thiết lập, nằm trong tệp tên `.env` ở thư mục này. Sao chép `.env.sample` để tạo nó.

| Thiết lập         | Nếu bạn bỏ trống               | Tác dụng                                        |
| ----------------- | ------------------------------ | ----------------------------------------------- |
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | Địa chỉ của backend, kết thúc bằng `/api/v1`    |

Trình duyệt của chính khách truy cập dùng địa chỉ này, nên với trang web công khai, nó phải truy cập được từ internet. Với Docker, hãy chạy `make start` sau khi thay đổi.

Mọi khách truy cập đều xem được các thiết lập bắt đầu bằng `PUBLIC_`, nên đừng bao giờ đặt chuỗi bí mật vào đó.

## Các lệnh

| Lệnh              | Tác dụng                                           |
| ----------------- | -------------------------------------------------- |
| `npm run dev`     | Khởi động trang web để phát triển                  |
| `npm run check`   | Tìm lỗi trong mã nguồn                             |
| `npm test`        | Chạy các bài kiểm thử                              |
| `npm run test:ui` | Chạy các bài kiểm thử và hiển thị trong trình duyệt |
| `npm run format`  | Chỉnh lại định dạng                                |
| `npm run build`   | Build trang web hoàn chỉnh                         |
| `npm run preview` | Hiển thị trang web hoàn chỉnh trên máy của bạn     |

## Mọi thứ nằm ở đâu

```
src/
├── env.ts                 thiết lập nói ở trên
├── hooks.server.ts        các header bảo mật gửi kèm mọi trang
├── routes/                mỗi trang một thư mục
│   ├── +page.svelte       trang chủ và kết quả
│   ├── about/, how-it-works/, privacy/
│   ├── admin/             trang quản trị
│   └── og/                ảnh hiện ra khi ai đó chia sẻ liên kết
└── lib/
    ├── api.ts             nói chuyện với backend
    ├── types.ts           mô tả dữ liệu backend trả về
    ├── components/        các khối dựng nên trang
    │   ├── home/          thanh tìm kiếm và phần còn lại của trang chủ
    │   ├── results/       kết luận và biểu mẫu báo cáo
    │   ├── sections/      chi tiết bên dưới kết luận
    │   ├── guide/         Vetty, chiếc kẹp giấy, và phần hướng dẫn tham quan
    │   └── admin/         các thẻ của trang quản trị
    ├── results/           tính ra các ghi chú hiển thị cùng kết quả
    ├── data/              câu hỏi thường gặp, mô tả mục kiểm tra, ví dụ, khẩu hiệu
    ├── admin/             nói chuyện với backend cho trang quản trị
    ├── server/og/         vẽ ảnh chia sẻ
    └── ui/                màu sắc, biểu tượng và kiểu chữ dùng chung
```

Nó dùng các địa chỉ sau của [API](api.md):

- `/analyze` để lấy kết quả
- `/screenshot` để lấy ảnh chụp trang
- `/report` khi ai đó báo một kết quả sai
- `/admin/…` cho trang quản trị

## Hiển thị thêm thông tin mới trong kết quả

1. Thêm nó vào `src/lib/types.ts`, để mã biết rằng backend có gửi nó.
2. Hiển thị nó trong tệp phù hợp ở `src/lib/components/sections/`.
3. Nếu cần tính toán gì trước, hãy làm trong `src/lib/results/` và thêm bài kiểm thử bên cạnh, trong một tệp có đuôi `.test.ts`.

## Phong cách

- **Viết đơn giản.** Ai cũng phải hiểu được, không chỉ dân kỹ thuật.
- **Nhớ đến chế độ tối.** Viết màu cho chế độ sáng trước, rồi thêm phiên bản `dark:` cho từng phần tử.
- **Chỉ tải script từ chính trang web.** Trình duyệt chặn mọi script khác. Xem [Bảo mật](security.md#dành-cho-lập-trình-viên).

## Hai cách build

- **Bằng Docker**, trang web trở thành một thư mục gồm các tệp làm sẵn, do một chương trình nhỏ tên Caddy phục vụ. Ảnh chia sẻ không hoạt động trong bản này, vì chúng cần một máy chủ đang chạy.
- **Trên url.vet**, nó chạy trên dịch vụ hosting tên Vercel, nơi ảnh chia sẻ hoạt động được.

Muốn gửi thay đổi của bạn cho chúng tôi? Xem [Đóng góp](contributing.md).

<!-- translated from web/website/README.md 3d3fc0b6097a -->
