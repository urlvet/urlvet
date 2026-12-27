# 故障排查

<!-- languages -->

[English](../troubleshooting.md) · **中文** · [Español](../es/troubleshooting.md) · [Português (Brasil)](../pt-BR/troubleshooting.md) · [日本語](../ja/troubleshooting.md) · [Français](../fr/troubleshooting.md) · [Русский](../ru/troubleshooting.md) · [Deutsch](../de/troubleshooting.md) · [한국어](../ko/troubleshooting.md) · [Bahasa Indonesia](../id/troubleshooting.md) · [Türkçe](../tr/troubleshooting.md) · [Tiếng Việt](../vi/troubleshooting.md)

<!-- /languages -->

在下面找到你遇到的问题，按步骤操作。每个标题就是你在屏幕上看到的内容。

**不确定哪里出了问题？** 看看日志，也就是 url.vet 运行时写下的消息。最后几行通常会说明问题所在。

```bash
make logs        # 按 Ctrl+C 退出
```

开发版请用 `make dev-logs`。

## url.vet 无法启动

### `"/app/.env": not found`

**原因：** 缺少设置文件。

**解决方法：** 创建它，然后按照[安装的第 3 步](setup.md#第-3-步填写两个密钥)填写密钥。

```bash
cp server/.env.example server/.env
```

### `ADMIN_JWT_SECRET is not set`

**原因：** 必填的密钥是空的，所以后端停止后又重试，不断循环。

**解决方法：** 运行 `openssl rand -hex 32`，把结果粘贴到 `server/.env` 中 `ADMIN_JWT_SECRET=` 的后面，然后运行 `make start`。

### 连接 Docker 时出现 `permission denied`

**原因：** 在 Linux 上，只有特定用户可以使用 Docker。

**解决方法：** 把自己加入该用户组，然后注销并重新登录。只对你信任的人这样做，因为它相当于给予这台电脑的完全控制权：

```bash
sudo usermod -aG docker $USER
```

### `Cannot connect to the Docker daemon`

**原因：** Docker 没有运行。

**解决方法：** 打开 Docker Desktop，等它显示正在运行。在 Linux 服务器上，运行 `sudo systemctl start docker`。

### `port is already allocated`

**原因：** 另一个程序正在使用同一个端口。端口就像门牌号，每个号码只能给一个程序使用。url.vet 需要 8080 和 3000。

**解决方法：** 通常是 url.vet 的另一个版本占用了端口。用 `make down` 和 `make dev-down` 把两个版本都停止，再试一次。如果仍然不行，运行 `docker ps`，在列表中查找 `8080` 或 `3000`。

### 我改了设置，但没有任何变化

**原因：** 设置是在构建 url.vet 时复制进去的，只重启是不够的。

**解决方法：** 运行 `make start`，它会重新构建。

## 网站能打开，但检查失败

首先看看后端是否在运行：

```bash
curl http://localhost:8080/health
```

如果没有看到 `{"status":"ok"}`，请查看日志。如果看到了，说明网站连不上后端。要找出原因，打开网站，按 `F12`，选择 **Network**（网络）标签页，然后检查一个链接。失败的请求会显示为红色。

### 红色请求指向 `localhost`，但网站在互联网上

**原因：** 网站不知道你的 API 地址，所以会在每位访问者自己的电脑上寻找它。

**解决方法：** 把地址写入 `web/website/.env`，然后运行 `make start`。见[部署](deployment.md#1-下载和设置)。

### 提示 `CORS` 或 `403`

**原因：** 后端只接受名单中网站发来的请求，而你的网站不在名单里。

**解决方法：** 在 `server/.env` 中，把 `CORS_ALLOWED_ORIGINS` 设为你网站的地址，例如 `https://yourdomain.com`。要包含 `https://`，末尾不要有 `/`。然后运行 `make start`。

### 提示 `mixed content`

**原因：** 你的网站使用 `https://`，但填写的 API 地址以 `http://` 开头。浏览器会阻止这种情况。

**解决方法：** 在 `web/website/.env` 中使用 `https://` 地址，然后运行 `make start`。

## 检查结果

### 没有页面截图

结论仍然是正确的，因为截图是单独生成的。有些网站会阻止自动访问，所以偶尔缺少截图很正常。

如果*所有*截图都没有，运行 `docker ps`，看看列表中有没有 `urlvet-chrome`。如果没有，运行 `make up`。

### 结果提示部分检查没有完成

某个网站或服务响应太慢。请重新检查这个链接；未完成的结果不会保存，所以你会得到新的结果。

如果每个链接都这样，可能是服务器的防火墙阻止了出站流量。url.vet 需要出站端口 53、80、443 和 43。

### 我改了检测规则，但结果没变

结果会保存 24 小时。[清除已保存的结果](maintenance.md#缓存管理)后再检查一次。

### 结论是错的

很抱歉。请使用结果页面上的反馈按钮，或者[在 GitHub 上告诉我们](https://github.com/urlvet/urlvet/issues)，并附上链接。

## 请求限制

### 所有人同时看到“too many requests”（请求过多）

**原因：** 后端把所有访问者当成了同一个人，通常是因为它看到的是代理的地址，而不是访问者的地址。

**解决方法：** 见[客户端 IP 与请求限制](configuration.md#客户端-ip-与请求限制)。

### 日志中出现 `rate limiting disabled`

**原因：** 后端启动时连不上缓存，所以没有限制请求次数。

**解决方法：** 运行 `docker ps`，确认 `urlvet-valkey` 显示 `healthy`。然后重启后端：

```bash
docker compose -f docker/prod/docker-compose.prod.yml restart backend
```

## 管理页面

### `admin access not configured`

你还没有设置密码。见[安全](security.md#设置密码)。

### 密码是对的，却被拒绝

打开 `server/.env`，检查哈希值两边是否有单引号：

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

如果没有，请补上，然后运行 `make start`。

## 还是没解决？

在 [Discussions](https://github.com/urlvet/urlvet/discussions) 中提问。请说明你做了什么、期望什么、实际发生了什么，并附上日志的最后几行。**请先删除其中的密码和密钥。**

如果你认为发现了安全问题，请改为[私下报告](security-policy.md)。

<!-- translated from docs/troubleshooting.md 417c98eb36f5 -->
