# 安装

<!-- languages -->

[English](../setup.md) · **中文** · [Español](../es/setup.md) · [Português (Brasil)](../pt-BR/setup.md) · [日本語](../ja/setup.md) · [Français](../fr/setup.md) · [Русский](../ru/setup.md) · [Deutsch](../de/setup.md) · [한국어](../ko/setup.md) · [Bahasa Indonesia](../id/setup.md) · [Türkçe](../tr/setup.md) · [Tiếng Việt](../vi/setup.md)

<!-- /languages -->

本页教你如何在自己的电脑上运行 url.vet。你不需要会编程：复制每条命令，粘贴到终端，按回车键即可。

大约需要 10 分钟，其中大部分时间是在等待下载。

> **只想检查一个链接？** 不需要做这些，直接打开 [url.vet](https://url.vet)。
>
> **想让别人通过互联网使用你的版本？** 请改看[部署](deployment.md)。

## 开始之前

你需要：

- **终端**，也就是输入命令的窗口。在 Mac 上打开名为“终端”（Terminal）的应用；在 Linux 上查找“终端”、*Terminal* 或 *Console*。
- **Docker**，一个免费程序。它会替你运行 url.vet 及其所需的一切，你不必逐个安装。下载 [Docker Desktop](https://docs.docker.com/get-started/get-docker/) 并打开一次。
- **git**、**make** 和 **openssl**，三个小工具。在 Mac 上，第一次使用时系统会提示安装。在 Linux 或 WSL 上，运行 `sudo apt install git make openssl`。
- **约 1 GB 的空闲内存。**

**如果你用的是 Windows**，只需要 Docker Desktop 和 [git](https://git-scm.com/downloads/win)。请跳过下面的步骤，直接看[在 Windows 上运行](#在-windows-上运行)。

要检查 Docker 是否就绪，运行：

```bash
docker compose version
```

你应该看到以 `v2` 或更高数字开头的版本号。如果看到错误，请打开 Docker Desktop 再试一次。

## 运行

### 第 1 步：下载 url.vet

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

第一行把 url.vet 下载到名为 `urlvet` 的文件夹，第二行进入这个文件夹。之后的所有命令都在这里运行。

### 第 2 步：创建设置文件

```bash
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

名为 `.env` 的文件保存你的设置和密码。这两条命令根据示例文件生成你自己的副本。如果跳过这一步，后面的命令会失败。

### 第 3 步：填写两个密钥

url.vet 需要两个很长的随机密码。你不用记住它们，也不用手动输入。这条命令会生成一个：

```bash
openssl rand -hex 32
```

它会输出类似 `9f2c1e…` 的内容。运行两次，得到两个不同的密码，分别填到这里：

| 打开这个文件 | 找到这一行 | 它保护什么 |
|---|---|---|
| `server/.env` | `ADMIN_JWT_SECRET=` | 管理页面的登录 |
| `docker/prod/.env` | `CACHE_PASSWORD=` | 缓存，也就是 url.vet 保存近期结果的地方 |

把密码直接粘贴在 `=` 后面，不要有空格：

```
ADMIN_JWT_SECRET=9f2c1e…
```

用任何文本编辑器都可以。如果想在终端里操作，运行 `nano server/.env`，修改后按 `Ctrl+O` 和 `Enter` 保存，再按 `Ctrl+X` 关闭。

`server/.env` 里也有一行 `CACHE_PASSWORD=`，请让它保持为空。其他内容都不用改。

### 第 4 步：启动

```bash
make start
```

第一次需要几分钟。看到 `Production started` 就表示已经在运行了。

### 第 5 步：检查是否正常

在浏览器中打开 **[localhost:3000](http://localhost:3000)**，检查一个链接试试。`localhost` 的意思是“这台电脑”，所以只有你能打开这个地址。

如果页面打不开或检查失败，请看[故障排查](troubleshooting.md)。

## 在 Windows 上运行

打开 Docker Desktop，等它运行起来。然后从“开始”菜单打开 **PowerShell**，运行以下命令。

**1. 下载 url.vet 并创建设置文件：**

```powershell
git clone https://github.com/urlvet/urlvet.git
cd urlvet
copy server/.env.example server/.env
copy docker/prod/.env.sample docker/prod/.env
```

**2. 生成两个密钥。** 把这条命令运行两次，每次都会输出一个很长的随机密码：

```powershell
docker run --rm alpine/openssl rand -hex 32
```

**3. 保存密钥。** 用记事本打开每个文件，把一个密钥直接粘贴在 `=` 后面，然后保存：

```powershell
notepad server/.env
notepad docker/prod/.env
```

第一个文件中是 `ADMIN_JWT_SECRET=` 这一行，第二个文件中是 `CACHE_PASSWORD=` 这一行。

**4. 启动 url.vet。** 第一次需要几分钟：

```powershell
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
```

**5. 在浏览器中打开 [localhost:3000](http://localhost:3000)**，检查一个链接试试。

Windows 没有这些文档中使用的 `make` 命令。请在 `urlvet` 文件夹中改用下面的命令：

| 原命令 | 改为运行 |
|---|---|
| `make start` | `docker compose -f docker/prod/docker-compose.prod.yml up -d --build` |
| `make up` | `docker compose -f docker/prod/docker-compose.prod.yml up -d` |
| `make down` | `docker compose -f docker/prod/docker-compose.prod.yml down` |
| `make logs` | `docker compose -f docker/prod/docker-compose.prod.yml logs -f` |

如果你打算修改代码，请安装 [WSL](https://learn.microsoft.com/zh-cn/windows/wsl/install)。它提供一个 Linux 终端，文档中的所有命令都能在里面使用。

## 日常使用

| 要做的事 | 运行 |
|---|---|
| 停止 url.vet（数据会保留） | `make down` |
| 再次启动 | `make up` |
| 查看它正在做什么 | `make logs`（按 `Ctrl+C` 退出） |
| 让设置文件的修改生效 | `make start` |
| 更新到最新版本 | 先运行 `git pull`，再运行 `make start` |

> **小心使用 `make clean`。** 它会删除 url.vet 的数据，包括别人发给你的反馈，还会清理你*其他* Docker 项目中未使用的内容。要停止 url.vet，请用 `make down`。

### 启用管理页面（可选）

管理页面显示最近的检查记录和用户反馈。要使用它，先[设置管理员密码](security.md#设置密码)，然后打开 [localhost:3000/admin](http://localhost:3000/admin)。

---

## 面向开发者

本页其余部分写给想修改 url.vet 代码的人。

### 开发

开发版会在你修改代码后自动更新。它有自己的缓存密码设置文件：

```bash
cp docker/dev/.env.sample docker/dev/.env      # 然后在其中设置 CACHE_PASSWORD
make dev-start
```

它同样使用[第 2 步](#第-2-步创建设置文件)中的 `server/.env`，包括 `ADMIN_JWT_SECRET`。

| | 地址 |
|---|---|
| 网站 | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| API 测试页面（Swagger） | http://localhost:8080/swagger/index.html |

开发版和正式版都使用 8080 端口，所以启动其中一个之前要先停止另一个。修改 `server/.env` 后，运行 `make dev-restart`。

### 不使用 Docker

你需要 [Go](https://go.dev/dl/)（版本见 `server/go.mod`）、[Air](https://github.com/air-verse/air)、[Node.js](https://nodejs.org) 24，以及在电脑上运行的 Redis 或 Valkey。

后端只有在 Docker 中才会自己读取设置文件。在 Docker 之外，需要先把设置加载到终端。

在一个终端中启动后端：

```bash
set -a; . server/.env; set +a
export CACHE_ADDR=localhost:6379
make local-run-backend
```

在另一个终端中启动网站：

```bash
cd web/website && npm install && cd ../..
make local-run-frontend
```

页面截图使用你电脑上的 Chrome 或 Chromium。如果 Redis 或 Valkey 没有运行，检查仍然可以进行，但结果不会保存，请求次数也没有限制。

### 所有命令

运行 `make help` 可以查看全部命令。主要的有：

| 命令 | 作用 |
|---|---|
| `make start` / `make dev-start` | 构建并启动 |
| `make up` / `make dev-up` | 启动但不构建 |
| `make down` / `make dev-down` | 停止 |
| `make logs` / `make dev-logs` | 显示日志 |
| `make start-b` | 构建并启动除网站以外的所有部分 |
| `make dev-restart` | 重启开发版 |
| `make ps` | 列出开发版的容器 |
| `make sh-backend` | 在开发版后端容器中打开终端 |
| `make doctor` | 检查 Docker 和 Go 是否已安装 |
| `make ci` | 运行所有检查和测试，见[测试](testing.md) |

### 没有 make 时

如果无法安装 `make`，请改用：

```bash
# 正式版：启动、查看日志、停止
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
docker compose -f docker/prod/docker-compose.prod.yml logs -f
docker compose -f docker/prod/docker-compose.prod.yml down

# 开发版：启动、查看日志、停止
docker compose -f docker/dev/docker-compose.dev.yml up -d --build
docker compose -f docker/dev/docker-compose.dev.yml logs -f
docker compose -f docker/dev/docker-compose.dev.yml down
```

### Chrome 扩展

请看 [Chrome 扩展说明](chrome-extension.md)。

<!-- translated from docs/setup.md ca901f71b7a0 -->
