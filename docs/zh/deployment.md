# 部署

<!-- languages -->

[English](../deployment.md) · **中文** · [Español](../es/deployment.md) · [Português (Brasil)](../pt-BR/deployment.md) · [日本語](../ja/deployment.md) · [Français](../fr/deployment.md) · [Русский](../ru/deployment.md) · [Deutsch](../de/deployment.md) · [한국어](../ko/deployment.md) · [Bahasa Indonesia](../id/deployment.md) · [Türkçe](../tr/deployment.md) · [Tiếng Việt](../vi/deployment.md)

<!-- /languages -->

本页教你如何把 url.vet 放到服务器上，让别人通过你自己的网址、使用安全的 `https://` 连接来访问。

大约需要一小时。你要在服务器上输入命令，但所有命令都可以从这里复制。如果只想在自己的电脑上使用，请改看[安装](setup.md)。

## 你需要什么

- **一台服务器。** 也就是一台一直开着的电脑，可以向 DigitalOcean 或 Hetzner 等公司租用。请选择 Ubuntu 22.04（或 Debian 12）或更新版本，内存至少 2 GB。
- **一个域名**，例如 `yourdomain.com`。
- 服务器上装有 **Docker** 24 或更新版本。请按照 [Docker 的说明](https://docs.docker.com/engine/install/)安装。
- **git**、**make** 和 **openssl**：`sudo apt install -y git make openssl`

### 让域名指向服务器

你需要两个地址，一个给网站，一个给负责检查的后端：

| 地址 | 用途 |
|---|---|
| `yourdomain.com` | 网站 |
| `api.yourdomain.com` | 后端（API） |

在你管理域名的地方打开 DNS 设置，为每个地址添加一条 **A 记录**，值填服务器的 IP 地址。生效可能需要几分钟到一小时。

本页中所有的 `yourdomain.com` 都要换成你自己的域名。

---

## 1. 下载和设置

用 `ssh` 连接服务器，然后下载 url.vet：

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

**创建后端的设置文件：**

```bash
cp server/.env.example server/.env
```

用 `nano server/.env` 打开它，修改下面五行，其他保持不变。按 `Ctrl+O` 再按 `Enter` 保存，按 `Ctrl+X` 关闭。

```env
ENV=PROD
CORS_ALLOWED_ORIGINS=https://yourdomain.com
ADMIN_PASSWORD_HASH='<你的密码哈希>'
ADMIN_JWT_SECRET=<随机密钥>
LOG_DIR=data/logs
```

| 设置 | 填什么 |
|---|---|
| `ENV` | `PROD`，表示正式服务器 |
| `CORS_ALLOWED_ORIGINS` | 你网站的地址，包含 `https://`，末尾不要有 `/` |
| `ADMIN_PASSWORD_HASH` | 经过加密处理的管理员密码。见[如何生成](security.md#设置密码) |
| `ADMIN_JWT_SECRET` | `openssl rand -hex 32` 的输出 |
| `LOG_DIR` | `data/logs`，这样更新时日志不会丢失 |

**为缓存创建密码。** 这条命令会生成一个随机密码并保存：

```bash
echo "CACHE_PASSWORD=$(openssl rand -hex 32)" > docker/prod/.env
```

**告诉网站后端在哪里：**

```bash
echo "PUBLIC_BASE_URL=https://api.yourdomain.com/api/v1" > web/website/.env
```

不要跳过这一步。否则网站能打开，但所有检查都会失败。

**添加更多威胁列表（可选）。** url.vet 已经在使用 PhishTank 的已知钓鱼链接列表。你可以用免费密钥添加其他列表。见[威胁情报源](configuration.md#威胁情报源同样在-serverenv)，并留意每个来源对使用者的规定。

> **保管好你的密钥。** 构建 url.vet 时，你的设置会被复制到 Docker 镜像中。不要把后端镜像上传到 Docker Hub 等公开的地方。

---

## 2. 启动

```bash
make start
```

第一次需要几分钟。它会启动四个部分，也叫容器：网站、后端、缓存，以及负责页面截图的 Chrome 浏览器。

检查四个部分是否都在运行：

```bash
docker compose -f docker/prod/docker-compose.prod.yml ps
```

你应该看到 `urlvet-web`、`urlvet-backend`、`urlvet-valkey` 和 `urlvet-chrome`。然后检查后端是否有响应：

```bash
curl http://localhost:8080/health
```

你应该看到 `{"status":"ok"}`。如果没有，请看[故障排查](troubleshooting.md)。

---

## 3. 反向代理（Caddy）

url.vet 现在已经在运行，但只能在服务器内部访问。*反向代理*就像大门：它在你的网址上接待访问者，建立安全的 `https://` 连接，再把请求转交给 url.vet。

我们推荐 [Caddy](https://caddyserver.com)，因为它会自动为你申请和续期安全证书。

**安装 Caddy**，直接装在服务器上，而不是 Docker 里：

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install caddy
```

**告诉它你的两个地址。** 用 `sudo nano /etc/caddy/Caddyfile` 打开它的设置，删除原有内容，粘贴以下内容，并换成你自己的域名：

```
yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080
}
```

**加载新设置：**

```bash
sudo systemctl reload caddy
```

现在打开 `https://yourdomain.com`，检查一个链接试试。第一次访问可能需要几秒钟，因为 Caddy 正在申请证书。

接下来请[设置防火墙](#5-防火墙)。除非你使用 Cloudflare，否则跳过下一部分。

### 使用 Cloudflare 时

只有在使用 Cloudflare 并打开了橙色云朵时才需要这一步。

**原因：** 这时访问者会先经过 Cloudflare 再到达你的服务器，所以 Caddy 看到的是 Cloudflare 的地址，而不是访问者的地址。url.vet 会限制每个地址的请求次数，于是互不相识的人会共用一个限额，互相影响。下面的设置会把每位访问者的真实地址传递过去。

把下面的内容作为完整的 Caddyfile。需要 Caddy 2.7 或更新版本：

```
{
    servers {
        # Cloudflare 的地址段，来自 https://www.cloudflare.com/ips/
        #（很少变化；升级时请查看该页面）。
        trusted_proxies static 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32
        client_ip_headers CF-Connecting-IP
    }
}

yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080 {
        # 对来自 Cloudflare 的请求，{client_ip} 是 CF-Connecting-IP；
        # 对其他请求，则是实际连接的地址。因此直接发到服务器的请求
        # 无法冒充别的 IP。
        header_up X-Forwarded-For {client_ip}
    }
}
```

然后运行 `sudo systemctl reload caddy`。url.vet 本身不需要任何修改。

- 采用这种方式时，**不要设置 `TRUSTED_PLATFORM=cloudflare`**，否则任何直接连接你服务器的人都可以伪造地址。
- Cloudflare 的地址列表很少变化，但更新时请与[官方页面](https://www.cloudflare.com/ips/)核对。如果你在构建 Caddy 时加入了 [caddy-cloudflare-ip](https://github.com/WeidiDeng/caddy-cloudflare-ip) 模块，`trusted_proxies cloudflare` 会自动保持列表最新。

---

## 4. 改用 nginx

如果使用 Caddy，请跳过这部分。如果你已经在用 nginx，请改用以下设置：

```nginx
server {
    listen 80;
    server_name yourdomain.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

server {
    listen 443 ssl;
    server_name api.yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/api.yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        # 必需：没有这一行，nginx 会原样传递客户端发来的
        # X-Forwarded-For，而后端会优先读取它。
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

用免费的 [Certbot](https://certbot.eff.org) 获取证书：

```bash
sudo certbot --nginx -d yourdomain.com -d api.yourdomain.com
```

**如果使用 Cloudflare**，nginx 也需要知道每位访问者的真实地址。请使用它的 [realip 模块](https://nginx.org/en/docs/http/ngx_http_realip_module.html)：为每个 [Cloudflare 地址段](https://www.cloudflare.com/ips/)添加一行 `set_real_ip_from`，再加上 `real_ip_header CF-Connecting-IP;`。

---

## 5. 防火墙

防火墙决定服务器上的哪些*端口*（也就是“门”）对互联网开放。访问者只需要两个：**80** 和 **443**。你自己连接服务器还需要 **22**。其他端口都应该关闭。

**请使用服务器提供商控制面板中的防火墙。** 允许端口 22、80 和 443 的入站流量，阻止其他入站流量。出站流量保持开放，因为 url.vet 需要访问它检查的网站。

> **Linux 自带的防火墙（UFW）在这里不够用。** Docker 会绕过它，所以即使 UFW 显示 8080 和 3000 端口已关闭，它们实际上仍然是开放的。

如果你的服务器提供商没有防火墙，请在 `docker/prod/docker-compose.prod.yml` 中关闭这两个端口。把 `"8080:8080"` 改为 `"127.0.0.1:8080:8080"`，把 `"3000:80"` 改为 `"127.0.0.1:3000:80"`，然后运行 `make start`。Caddy 和 nginx 仍然可以访问它们，因为它们在同一台服务器上。如果以后运行 `git pull` 时提示这个文件有冲突，依次运行 `git stash`、`git pull` 和 `git stash pop`，就能在更新的同时保留你的修改。

你也可以同时使用 UFW 来保护 Docker 以外的部分。请先允许 22 端口，否则你会把自己锁在外面：

```bash
sudo ufw allow 22/tcp    # 你自己与服务器的连接
sudo ufw allow 80/tcp    # http
sudo ufw allow 443/tcp   # https
sudo ufw enable
```

**如果使用 `TRUSTED_PLATFORM`，请确保只有该平台能够访问后端，例如用防火墙只允许它的 IP 地址段。** 大多数人不需要这个设置。它用于 Cloudflare 这类服务直接连接后端、而你的服务器上没有 Caddy 或 nginx 的情况。对于 Cloudflare，只允许来自 [Cloudflare 地址](https://www.cloudflare.com/ips/)的 80 和 443 端口流量。否则，任何找到你服务器 IP 地址的人都可以伪造自己的地址，绕过请求限制。

---

## 6. 更新

1. 阅读[更新日志](../../CHANGELOG.md)（英文），了解新内容。
2. 如果版本号中间的数字变了，例如从 `0.4` 到 `0.5`，请先[备份](maintenance.md#备份与恢复)。这类版本可能需要你修改某个设置。
3. 更新：

```bash
git pull
make start
```

重启期间，网站会短暂无法访问。

只更新后端：

```bash
docker compose -f docker/prod/docker-compose.prod.yml up -d --build backend
```

---

## 7. 监控

要查看 url.vet 此刻在做什么，运行下面的命令，按 `Ctrl+C` 退出：

```bash
make logs
```

如果你使用 [Prometheus](https://prometheus.io) 为服务器绘制图表，它可以从 `http://localhost:8080/metrics` 读取 url.vet 的数据。这个地址只能从服务器本身或私有网络访问，其他人会看到“未找到”页面。[性能](performance.md#prometheus-指标)页面列出了所有指标。

## 接下来

- [维护](maintenance.md)：备份、日志和清除已保存的结果
- [故障排查](troubleshooting.md)：遇到问题时

<!-- translated from docs/deployment.md 9452ddd9fb4c -->
