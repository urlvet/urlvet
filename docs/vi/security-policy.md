# Chính sách bảo mật

<!-- languages -->

[English](../../.github/SECURITY.md) · [中文](../zh/security-policy.md) · [Español](../es/security-policy.md) · [Português (Brasil)](../pt-BR/security-policy.md) · [日本語](../ja/security-policy.md) · [Français](../fr/security-policy.md) · [Русский](../ru/security-policy.md) · [Deutsch](../de/security-policy.md) · [한국어](../ko/security-policy.md) · [Bahasa Indonesia](../id/security-policy.md) · [Türkçe](../tr/security-policy.md) · **Tiếng Việt**

<!-- /languages -->

Vấn đề bảo mật là một lỗi trong url.vet mà ai đó có thể lợi dụng để gây hại: chẳng hạn để đọc thông tin riêng tư, hoặc chiếm quyền một máy chủ. Nếu bạn tìm thấy, cảm ơn bạn đã cho chúng tôi biết.

## Báo cáo lỗ hổng

**Vui lòng báo riêng cho chúng tôi. Đừng mở issue hay pull request công khai**, vì người khác có thể lợi dụng vấn đề trước khi nó được sửa.

- **Cách tốt nhất:** [báo cáo trên GitHub](https://github.com/urlvet/urlvet/security/advisories/new). Chỉ những người bảo trì url.vet mới xem được.
- **Hoặc gửi email** tới [hi@url.vet](mailto:hi@url.vet) với chữ "Security" trong tiêu đề. Nếu sau 3 ngày chưa nhận được gì, hãy kiểm tra thư mục spam, rồi gửi lại hoặc dùng GitHub.

Vui lòng cho chúng tôi biết:

- vấn đề là gì, và người khác có thể làm gì với nó
- cách làm nó xảy ra, theo từng bước, kèm ví dụ nếu có
- bạn đã thử phiên bản nào, và nó đang chạy thế nào (bằng Docker, sau Cloudflare, v.v.)

## Điều gì xảy ra tiếp theo

1. **Trong vòng 3 ngày,** chúng tôi trả lời để xác nhận đã nhận được.
2. Chúng tôi tự thử lại và cho bạn biết kết quả.
3. Chúng tôi sửa và cập nhật tiến độ cho bạn. Mục tiêu là phát hành bản sửa trong vòng 30 ngày kể từ khi xác nhận vấn đề.
4. Chúng tôi công bố một [khuyến cáo bảo mật](https://github.com/urlvet/urlvet/security/advisories) (security advisory), tức thông báo công khai giải thích vấn đề, và xin cấp mã số chính thức (CVE) nếu đủ nghiêm trọng. Chúng tôi cảm ơn bạn bằng cách nêu tên, trừ khi bạn không muốn.

Xin giữ kín chi tiết cho đến khi khuyến cáo được công bố. Sau đó, bạn cứ thoải mái viết về nó.

## Những gì được tính

**Có:** backend, trang web, tiện ích Chrome, và các tệp Docker trong kho mã nguồn này.

**Không:**

- Những thiết lập mà trang web cố ý hiển thị, chẳng hạn các giá trị `PUBLIC_*` trong `/_app/env.js`
- Những vấn đề chỉ xảy ra khi url.vet được thiết lập sai, trừ khi chính tài liệu của chúng tôi bảo bạn làm như vậy
- Làm ngập trang bằng lượng truy cập lớn
- Báo cáo từ công cụ quét tự động mà không kèm ví dụ thực sự hoạt động

## Nếu bạn vận hành bản của riêng mình

- Luôn [giữ cho nó được cập nhật](deployment.md#6-cập-nhật). Dùng phiên bản mới nhất từ nhánh `main`.
- Đặt một proxy như Caddy phía trước, và đừng mở các cổng `8080`, `3000`, `6379` hay `9222` ra internet. Trang [Triển khai](deployment.md) hướng dẫn cách làm.
- Nếu Cloudflare hoặc dịch vụ khác kết nối thẳng tới backend, bạn cần [thêm một thiết lập](configuration.md#ip-của-khách-truy-cập-và-giới-hạn-yêu-cầu).
- Nếu bạn dùng `TRUSTED_PLATFORM`, hãy bảo đảm chỉ nền tảng đó kết nối được tới backend, chẳng hạn bằng tường lửa chỉ cho phép các dải IP của nó.

<!-- translated from .github/SECURITY.md 9b18a62bbfa2 -->
