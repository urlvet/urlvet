# Đóng góp cho url.vet

<!-- languages -->

[English](../../.github/CONTRIBUTING.md) · [中文](../zh/contributing.md) · [Español](../es/contributing.md) · [Português (Brasil)](../pt-BR/contributing.md) · [日本語](../ja/contributing.md) · [Français](../fr/contributing.md) · [Русский](../ru/contributing.md) · [Deutsch](../de/contributing.md) · [한국어](../ko/contributing.md) · [Bahasa Indonesia](../id/contributing.md) · [Türkçe](../tr/contributing.md) · **Tiếng Việt**

<!-- /languages -->

Cảm ơn bạn đã muốn giúp một tay! Bạn không cần phải là lập trình viên.

## Những cách giúp đỡ

| Bạn muốn… | Hãy làm thế này |
|---|---|
| Báo cho chúng tôi một kết quả bị sai | Dùng nút báo cáo trên trang kết quả, hoặc [mở một issue](https://github.com/urlvet/urlvet/issues) kèm theo liên kết |
| Báo lỗi | [Mở một issue](#báo-lỗi) |
| Đề xuất ý tưởng hoặc đặt câu hỏi | [Bắt đầu một cuộc thảo luận](https://github.com/urlvet/urlvet/discussions) |
| Dịch tài liệu | Làm theo [hướng dẫn dịch](../translations.md) |
| Sửa lỗi trong tài liệu | Mở trang đó trên GitHub, nhấp vào biểu tượng cây bút và sửa. GitHub sẽ hướng dẫn bạn phần còn lại |
| Thay đổi mã nguồn | [Làm theo các bước bên dưới](#thay-đổi-mã-nguồn) |
| Báo một vấn đề bảo mật | [Báo riêng cho chúng tôi](security-policy.md). Xin đừng mở issue công khai |

## Quy tắc ứng xử

Chúng tôi muốn mọi người đều cảm thấy an toàn và được chào đón ở đây, bất kể tuổi tác, ngoại hình, khuyết tật, nguồn gốc, bản dạng giới, xu hướng tính dục, tôn giáo, hoàn cảnh xã hội hay kinh nghiệm.

- **Nên làm:** dùng ngôn ngữ thân thiện và hòa nhập, tôn trọng những quan điểm khác biệt, sẵn lòng đón nhận góp ý mang tính xây dựng và hướng đến điều tốt nhất cho dự án.
- **Không được chấp nhận:** quấy rối, xúc phạm hoặc đùa cợt mang tính phân biệt đối xử; công khai thông tin riêng tư của người khác khi chưa được phép; cố tình khiêu khích hoặc gây rối; tán tỉnh hoặc có hành vi tình dục không mong muốn.

Nếu bạn chứng kiến hoặc gặp phải hành vi như vậy, hãy viết thư đến [hi@url.vet](mailto:hi@url.vet). Báo cáo của bạn sẽ được giữ kín. Người quản lý dự án có thể xóa bình luận, mã nguồn hoặc đóng góp vi phạm các quy tắc này, và cấm những người vi phạm nghiêm trọng hoặc nhiều lần.

Đây là bản tóm tắt [Quy tắc ứng xử](../../.github/CODE_OF_CONDUCT.md) (bằng tiếng Anh), được phỏng theo [Contributor Covenant](https://www.contributor-covenant.org/) 2.1.

## Báo lỗi

1. [Tìm trong các issue](https://github.com/urlvet/urlvet/issues) xem đã có ai báo lỗi đó chưa.
2. Nếu chưa, hãy mở issue mới và cho chúng tôi biết:
   - bạn đã làm gì, theo từng bước
   - bạn mong đợi điều gì, và thực tế đã xảy ra gì
   - bạn dùng trình duyệt và hệ điều hành nào
   - ảnh chụp màn hình hoặc thông báo lỗi, nếu có. Hãy xóa mật khẩu và các thông tin riêng tư khác trước

## Thay đổi mã nguồn

### 1. Lấy bản sao của riêng bạn

Nhấp **Fork** ở đầu [trang url.vet trên GitHub](https://github.com/urlvet/urlvet). Sau đó tải bản fork của bạn về và tạo một nhánh (branch), tức một dòng công việc riêng cho thay đổi của bạn:

```bash
git clone https://github.com/<tên-người-dùng-của-bạn>/urlvet.git
cd urlvet
git checkout -b my-change
```

### 2. Khởi động bản phát triển

Làm theo [Cài đặt: Phát triển](setup.md#phát-triển). Nó tự cập nhật khi bạn sửa.

Mọi thứ nằm ở đâu:

| Thư mục | Bên trong có gì |
|---|---|
| `server/` | Backend, viết bằng Go. Đây là phần thực hiện việc kiểm tra |
| `web/website/` | Trang web, viết bằng Svelte |
| `web/chrome-extension/` | Tiện ích Chrome |
| `docker/` | Cách đóng gói và khởi động mọi thứ |
| `docs/` | Tài liệu, mỗi ngôn ngữ khác có một thư mục riêng |

[Cách url.vet hoạt động](architecture.md) giải thích các phần ghép với nhau ra sao.

### 3. Thực hiện thay đổi

- Chỉ tập trung vào một chủ đề. Hai thay đổi nhỏ dễ xem xét hơn một thay đổi lớn.
- Nếu bạn thay đổi cách một thứ hoạt động, hãy thêm bài kiểm thử. Xem [Kiểm thử](testing.md).
- Nếu bạn thay đổi điều người dùng nhận thấy được, hãy cập nhật tài liệu và thêm một dòng ngắn vào [nhật ký thay đổi](../../CHANGELOG.md).
- Bạn không bắt buộc phải cập nhật các bản dịch. `make check-docs` liệt kê những bản cần cập nhật.
- Viết tài liệu và thông báo bằng tiếng Anh đơn giản mà ai cũng theo được.

### 4. Kiểm tra lại công việc

```bash
make ci
```

Lệnh này chỉnh lại định dạng và chạy mọi bài kiểm thử. Trước đó nó cần được [cài đặt một lần](testing.md#chạy-tất-cả-bài-kiểm-thử).

### 5. Lưu lại

```bash
git add <các tệp bạn đã sửa>
git commit -m "fix(api): correct the error for an empty link"
git push origin my-change
```

Bắt đầu thông điệp bằng loại thay đổi và, trong ngoặc đơn, phần mà nó đụng đến:

| Bắt đầu bằng | Dùng cho |
|---|---|
| `feat` | Tính năng mới |
| `fix` | Sửa lỗi |
| `docs` | Tài liệu |
| `chore` | Bảo trì, chẳng hạn cập nhật một thư viện |

`make ci` chạy lại khi bạn commit, nên việc này mất khoảng một phút.

### 6. Mở pull request

*Pull request* là lời đề nghị chúng tôi đưa thay đổi của bạn vào url.vet. Sau khi bạn push, GitHub hiện một nút để mở nó. Trước khi mở, hãy kiểm tra rằng:

- [ ] `make ci` chạy thành công
- [ ] bạn đã giải thích mình thay đổi **gì** và **vì sao**
- [ ] nó chỉ chứa những thay đổi thuộc cùng một việc
- [ ] bạn đã đọc và đồng ý với [Thỏa thuận cấp phép cho người đóng góp](../../.github/CLA.md) (xem [bản giải thích](licensing.md#thỏa-thuận-cấp-phép-cho-người-đóng-góp))

Thỏa thuận này cho phép chúng tôi dùng công sức của bạn trong url.vet. Khi mở pull request, bạn xác nhận rằng mình chấp nhận thỏa thuận.

## Đánh số phiên bản

url.vet đang ở giai đoạn *beta*: nó hoạt động được, nhưng mọi thứ vẫn có thể thay đổi. Số phiên bản gồm ba phần, chẳng hạn `0.4.1`:

| Số thay đổi | Ý nghĩa | Người tự vận hành có cần làm gì không? |
|---|---|---|
| Số cuối (`0.4.1` → `0.4.2`) | Sửa lỗi và cải tiến nhỏ | Không |
| Số giữa (`0.4` → `0.5`) | Một đợt phát hành lớn hơn, khoảng 3 đến 6 tháng một lần. Có thể đến sớm hơn nếu cần đổi một thiết lập | Có thể. Ghi chú phát hành sẽ nói rõ cần làm gì |
| Số đầu (`1.0`) | API và các thiết lập đã ổn định, và chúng tôi cam kết không làm hỏng chúng | |

Sau `0.9` là `0.10`, không phải `1.0`. Phiên bản kết thúc bằng `-beta.1` hoặc `-rc.1` dùng để thử một bản phát hành trước khi nó sẵn sàng.

### Tạo bản phát hành

Dành cho người bảo trì. Trang url.vet luôn chạy mã mới nhất trên `main` và không đợi đến đợt phát hành.

1. Cập nhật [nhật ký thay đổi](../../CHANGELOG.md).
2. Gộp `dev` vào `main`.
3. Gắn thẻ cho lần gộp: `git tag -a v0.4.0 -m "v0.4.0 (beta)"`, rồi `git push origin v0.4.0`.
4. Tạo một GitHub Release cho thẻ đó và đánh dấu là bản phát hành thử (pre-release).

## Cảm ơn bạn

Mỗi báo cáo, bản sửa và ý tưởng đều giúp url.vet bảo vệ mọi người tốt hơn.

<!-- translated from .github/CONTRIBUTING.md 4437f1416030 -->
