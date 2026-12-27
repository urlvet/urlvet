# Cài đặt

<!-- languages -->

[English](../setup.md) · [中文](../zh/setup.md) · [Español](../es/setup.md) · [Português (Brasil)](../pt-BR/setup.md) · [日本語](../ja/setup.md) · [Français](../fr/setup.md) · [Русский](../ru/setup.md) · [Deutsch](../de/setup.md) · [한국어](../ko/setup.md) · [Bahasa Indonesia](../id/setup.md) · [Türkçe](../tr/setup.md) · **Tiếng Việt**

<!-- /languages -->

Trang này hướng dẫn bạn chạy bản url.vet của riêng mình trên máy tính. Bạn không cần phải là lập trình viên: hãy sao chép từng lệnh, dán vào terminal rồi nhấn Enter.

Việc này mất khoảng 10 phút, phần lớn là chờ tải về.

> **Chỉ muốn kiểm tra một liên kết?** Bạn không cần làm gì ở đây. Hãy vào [url.vet](https://url.vet).
>
> **Muốn người khác dùng bản của bạn qua internet?** Hãy làm theo trang [Triển khai](deployment.md).

## Trước khi bắt đầu

Bạn cần:

- **Terminal**, cửa sổ để bạn gõ lệnh. Trên Mac, mở ứng dụng tên là *Terminal*. Trên Linux, tìm *Terminal* hoặc *Console*.
- **Docker**, một chương trình miễn phí giúp chạy url.vet cùng mọi thứ nó cần, để bạn không phải tự cài từng phần. Tải [Docker Desktop](https://docs.docker.com/get-started/get-docker/) và mở nó một lần.
- **git**, **make** và **openssl**, ba công cụ nhỏ. Máy Mac sẽ đề nghị cài chúng khi bạn dùng lần đầu. Trên Linux hoặc WSL, chạy `sudo apt install git make openssl`.
- **Khoảng 1 GB bộ nhớ (RAM) còn trống.**

**Trên Windows**, bạn chỉ cần Docker Desktop và [git](https://git-scm.com/downloads/win). Hãy làm theo phần [Chạy trên Windows](#chạy-trên-windows) thay cho các bước bên dưới.

Để kiểm tra Docker đã sẵn sàng chưa, chạy:

```bash
docker compose version
```

Bạn sẽ thấy số phiên bản bắt đầu bằng `v2` hoặc cao hơn. Nếu thấy lỗi, hãy mở Docker Desktop rồi thử lại.

## Chạy url.vet

### Bước 1: Tải url.vet

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

Dòng đầu tải url.vet vào một thư mục tên là `urlvet`. Dòng thứ hai chuyển vào thư mục đó. Hãy chạy tất cả các lệnh còn lại từ đây.

### Bước 2: Tạo các tệp thiết lập

```bash
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

Các tệp tên là `.env` chứa thiết lập và mật khẩu của bạn. Hai lệnh này tạo bản riêng của bạn từ các tệp mẫu. Nếu bỏ qua bước này, các bước tiếp theo sẽ báo lỗi.

### Bước 3: Thêm hai chuỗi bí mật

url.vet cần hai mật khẩu dài và ngẫu nhiên. Bạn không bao giờ phải nhớ hay gõ lại chúng. Lệnh này tạo ra một mật khẩu:

```bash
openssl rand -hex 32
```

Nó in ra thứ gì đó giống như `9f2c1e…`. Hãy chạy lệnh hai lần để có hai chuỗi khác nhau, rồi đặt chúng vào đây:

| Mở tệp này | Tìm dòng này | Nó bảo vệ gì |
|---|---|---|
| `server/.env` | `ADMIN_JWT_SECRET=` | Việc đăng nhập vào trang quản trị |
| `docker/prod/.env` | `CACHE_PASSWORD=` | Cache, nơi url.vet lưu các kết quả gần đây |

Dán mỗi chuỗi ngay sau dấu `=`, không có dấu cách:

```
ADMIN_JWT_SECRET=9f2c1e…
```

Bạn có thể dùng bất kỳ trình soạn thảo văn bản nào. Để làm ngay trong terminal, chạy `nano server/.env`, chỉnh sửa, rồi nhấn `Ctrl+O` và `Enter` để lưu, và `Ctrl+X` để đóng.

Trong `server/.env` cũng có một dòng `CACHE_PASSWORD=`. Hãy để trống dòng đó. Bạn không cần thay đổi gì khác.

### Bước 4: Khởi động

```bash
make start
```

Lần đầu mất vài phút. Khi bạn thấy `Production started` là url.vet đang chạy.

### Bước 5: Kiểm tra xem đã hoạt động chưa

Mở **[localhost:3000](http://localhost:3000)** trong trình duyệt và kiểm tra một liên kết. `localhost` nghĩa là "máy tính này", nên chỉ bạn mới mở được địa chỉ đó.

Nếu trang không mở được hoặc việc kiểm tra bị lỗi, hãy xem [Khắc phục sự cố](troubleshooting.md).

## Chạy trên Windows

Mở Docker Desktop và đợi đến khi nó chạy xong. Sau đó mở **PowerShell** từ menu Start và chạy các lệnh sau.

**1. Tải url.vet và tạo các tệp thiết lập:**

```powershell
git clone https://github.com/urlvet/urlvet.git
cd urlvet
copy server/.env.example server/.env
copy docker/prod/.env.sample docker/prod/.env
```

**2. Tạo hai chuỗi bí mật.** Chạy lệnh này hai lần. Mỗi lần, nó in ra một mật khẩu dài và ngẫu nhiên:

```powershell
docker run --rm alpine/openssl rand -hex 32
```

**3. Lưu các chuỗi bí mật.** Mở từng tệp trong Notepad, dán một chuỗi ngay sau dấu `=`, rồi lưu lại:

```powershell
notepad server/.env
notepad docker/prod/.env
```

Trong tệp đầu tiên, đó là dòng `ADMIN_JWT_SECRET=`. Trong tệp thứ hai, đó là dòng `CACHE_PASSWORD=`.

**4. Khởi động url.vet.** Lần đầu mất vài phút:

```powershell
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
```

**5. Mở [localhost:3000](http://localhost:3000)** trong trình duyệt và kiểm tra một liên kết.

Windows không có lệnh `make` mà các trang tài liệu này sử dụng. Hãy dùng các lệnh sau thay thế, chạy từ thư mục `urlvet`:

| Thay cho | Chạy lệnh này |
|---|---|
| `make start` | `docker compose -f docker/prod/docker-compose.prod.yml up -d --build` |
| `make up` | `docker compose -f docker/prod/docker-compose.prod.yml up -d` |
| `make down` | `docker compose -f docker/prod/docker-compose.prod.yml down` |
| `make logs` | `docker compose -f docker/prod/docker-compose.prod.yml logs -f` |

Nếu bạn định thay đổi mã nguồn, hãy cài [WSL](https://learn.microsoft.com/windows/wsl/install). Nó cho bạn một terminal Linux, nơi mọi lệnh trong các trang này đều chạy được.

## Sử dụng hằng ngày

| Để làm việc này | Chạy lệnh này |
|---|---|
| Dừng url.vet (dữ liệu của bạn được giữ lại) | `make down` |
| Khởi động lại | `make up` |
| Xem nó đang làm gì | `make logs` (nhấn `Ctrl+C` để thoát) |
| Áp dụng thay đổi trong tệp thiết lập | `make start` |
| Lấy phiên bản mới nhất | `git pull`, rồi `make start` |

> **Hãy cẩn thận với `make clean`.** Lệnh này xóa dữ liệu của url.vet, kể cả các báo cáo mà người dùng đã gửi cho bạn. Nó cũng dọn các thành phần không dùng đến của những dự án Docker *khác* trên máy bạn. Để dừng url.vet, hãy dùng `make down`.

### Bật trang quản trị (không bắt buộc)

Trang quản trị hiển thị các lượt kiểm tra gần đây và báo cáo từ người dùng. Để dùng nó, hãy [đặt mật khẩu quản trị](security.md#đặt-mật-khẩu), rồi mở [localhost:3000/admin](http://localhost:3000/admin).

---

## Dành cho lập trình viên

Phần còn lại của trang này dành cho những ai muốn thay đổi mã nguồn của url.vet.

### Phát triển

Bản phát triển tự cập nhật khi bạn sửa mã nguồn. Nó có tệp thiết lập riêng cho mật khẩu cache:

```bash
cp docker/dev/.env.sample docker/dev/.env      # sau đó đặt CACHE_PASSWORD trong tệp này
make dev-start
```

Nó cũng dùng `server/.env` ở [Bước 2](#bước-2-tạo-các-tệp-thiết-lập), bao gồm cả `ADMIN_JWT_SECRET`.

| | Địa chỉ |
|---|---|
| Trang web | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| Trang thử API (Swagger) | http://localhost:8080/swagger/index.html |

Bản phát triển và bản thông thường đều dùng cổng 8080, nên hãy dừng bản này trước khi khởi động bản kia. Sau khi thay đổi `server/.env`, chạy `make dev-restart`.

### Không dùng Docker

Bạn cần [Go](https://go.dev/dl/) (đúng phiên bản ghi trong `server/go.mod`), [Air](https://github.com/air-verse/air), [Node.js](https://nodejs.org) 24, và Redis hoặc Valkey đang chạy trên máy tính.

Backend chỉ đọc tệp thiết lập khi chạy trong Docker. Ngoài Docker, trước tiên bạn phải nạp các thiết lập vào terminal.

Trong một terminal, khởi động backend:

```bash
set -a; . server/.env; set +a
export CACHE_ADDR=localhost:6379
make local-run-backend
```

Trong terminal thứ hai, khởi động trang web:

```bash
cd web/website && npm install && cd ../..
make local-run-frontend
```

Ảnh xem trước trang dùng Chrome hoặc Chromium trên máy tính của bạn. Nếu Redis hoặc Valkey không chạy, việc kiểm tra vẫn hoạt động, nhưng kết quả không được lưu và không có giới hạn số yêu cầu.

### Tất cả các lệnh

Chạy `make help` để xem mọi lệnh. Các lệnh chính:

| Lệnh | Tác dụng |
|---|---|
| `make start` / `make dev-start` | Build và khởi động |
| `make up` / `make dev-up` | Khởi động mà không build |
| `make down` / `make dev-down` | Dừng |
| `make logs` / `make dev-logs` | Hiển thị log |
| `make start-b` | Build và khởi động mọi thứ trừ trang web |
| `make dev-restart` | Khởi động lại bản phát triển |
| `make ps` | Liệt kê các container của bản phát triển |
| `make sh-backend` | Mở terminal bên trong backend của bản phát triển |
| `make doctor` | Kiểm tra xem Docker và Go đã được cài chưa |
| `make ci` | Chạy mọi mục kiểm tra và bài kiểm thử. Xem [Kiểm thử](testing.md) |

### Không dùng make

Nếu bạn không cài được `make`, hãy dùng các lệnh sau:

```bash
# Bản thông thường: khởi động, xem log, dừng
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
docker compose -f docker/prod/docker-compose.prod.yml logs -f
docker compose -f docker/prod/docker-compose.prod.yml down

# Bản phát triển: khởi động, xem log, dừng
docker compose -f docker/dev/docker-compose.dev.yml up -d --build
docker compose -f docker/dev/docker-compose.dev.yml logs -f
docker compose -f docker/dev/docker-compose.dev.yml down
```

### Tiện ích Chrome

Xem [hướng dẫn riêng của tiện ích](chrome-extension.md).

<!-- translated from docs/setup.md ca901f71b7a0 -->
