# 配置

<!-- languages -->

[English](../configuration.md) · **中文** · [Español](../es/configuration.md) · [Português (Brasil)](../pt-BR/configuration.md) · [日本語](../ja/configuration.md) · [Français](../fr/configuration.md) · [Русский](../ru/configuration.md) · [Deutsch](../de/configuration.md) · [한국어](../ko/configuration.md) · [Bahasa Indonesia](../id/configuration.md) · [Türkçe](../tr/configuration.md) · [Tiếng Việt](../vi/configuration.md)

<!-- /languages -->

本页列出所有可以修改的设置。大多数人只需要其中几个：先看[最重要的设置](#最重要的设置)，其他的保持不变即可。

## 设置的工作方式

设置保存在名为 `.env` 的小文本文件中。每行包含名称、等号和值，`=` 两边没有空格：

```
PORT=8080
```

一共有三个文件：

| 文件 | 用途 | 从哪个文件复制 |
|---|---|---|
| `server/.env` | 后端，负责检查链接 | `server/.env.example` |
| `docker/prod/.env` | 缓存密码 | `docker/prod/.env.sample` |
| `web/website/.env` | 网站 | `web/website/.env.sample` |

开发版使用 `docker/dev/.env`，而不是 `docker/prod/.env`。

**修改设置后，请运行 `make start`。** 设置是在构建 url.vet 时复制进去的，只重启是不够的。开发版请运行 `make dev-restart`。

这些文件包含密钥。不要分享，也不要上传到任何地方。

## 最重要的设置

| 设置 | 文件 | 什么时候需要 |
|---|---|---|
| `ADMIN_JWT_SECRET` | `server/.env` | 始终需要。没有它，后端无法启动 |
| `CACHE_PASSWORD` | `docker/prod/.env` | 始终需要 |
| `ADMIN_PASSWORD_HASH` | `server/.env` | 使用管理页面时 |
| `CORS_ALLOWED_ORIGINS` | `server/.env` | 别人通过互联网使用你的版本时 |
| `PUBLIC_BASE_URL` | `web/website/.env` | 别人通过互联网使用你的版本时 |

要生成随机密钥，运行 `openssl rand -hex 32`。

## 后端（`server/.env`）

### 常规

| 设置 | 留空时 | 作用 |
|---|---|---|
| `ENV` | 以普通模式运行 | `DEV` 会显示更详细的彩色日志，并为开发者增加一个测试页面。在正式服务器上使用 `PROD` |
| `PORT` | `8080` | 后端监听的端口。使用 Docker 时会自动设置 |
| `CORS_ALLOWED_ORIGINS` | 允许任何网站 | 哪些网站可以使用你的后端。填写网站的完整地址，例如 `https://yourdomain.com`，末尾不要有 `/`。多个地址用逗号分隔。如果你自己的网站不在其中，它的检查会失败 |
| `CHROME_URL` | 使用同一台电脑上的 Chrome | 负责页面截图的 Chrome 在哪里。使用 Docker 时会自动设置 |
| `REPORTS_FILE` | `data/reports.jsonl` | 用户发来的“结果有误”反馈保存在哪里 |

### 管理页面设置

| 设置 | 留空时 | 作用 |
|---|---|---|
| `ADMIN_JWT_SECRET` | **后端无法启动** | 用来安全保持管理员登录状态的随机密钥 |
| `ADMIN_PASSWORD_HASH` | 没有人能登录 | 经过加密处理的管理员密码。见[如何生成](security.md#设置密码)。请保留两边的单引号 |

### 日志

| 设置 | 留空时 | 作用 |
|---|---|---|
| `LOG_DIR` | 不保存日志文件 | 日志文件所在的文件夹，每天一个文件。在服务器上请使用 `data/logs`：保存在其他位置的文件会在下次更新时丢失 |
| `LOG_TIMEZONE` | `UTC` | 日志时间使用的时区，例如 `Asia/Shanghai` 或 `America/New_York` |

### 缓存

缓存会记住近期的结果，再次检查同一个链接时可以立即返回。它由名为 Valkey 的程序提供，用法与 Redis 相同。

使用 Docker 时可以忽略这些设置。Docker 会自动设置前两项，密码取自 `docker/prod/.env`。

| 设置 | 留空时 | 作用 |
|---|---|---|
| `CACHE_ADDR` | `urlvet-valkey-dev:6379` | 缓存的地址。不使用 Docker 时填 `localhost:6379` |
| `CACHE_PASSWORD` | 没有密码 | 缓存的密码 |
| `CACHE_DB` | `0` | 使用几号数据库 |
| `CACHE_POOL_SIZE` | `50` | 最多同时打开多少个缓存连接 |
| `CACHE_MIN_IDLE_CONNS` | `10` | 保持多少个备用连接 |

### 客户端 IP 与请求限制

为了防止滥用，每位访问者每分钟可以发送 20 个请求。url.vet 通过 IP 地址区分访问者，IP 地址是互联网上标识一个连接的数字。

**大多数人不需要修改这里的任何内容。** 找到你的情况：

| 你的情况 | 该怎么做 |
|---|---|
| 只在自己的电脑上使用 url.vet | 什么都不用做 |
| Caddy、nginx 或 Traefik 在同一台服务器上 | 什么都不用做。使用 nginx 时，请复制[部署](deployment.md#4-改用-nginx)中的设置 |
| Cloudflare 在 Caddy 或 nginx 前面 | 这里不用改，但要[修改代理的设置](deployment.md#使用-cloudflare-时) |
| 代理在另一台机器上 | 如果它使用私有地址，什么都不用做。否则设置 `TRUSTED_PROXIES=<它的地址>` |
| Cloudflare 直接连接后端 | `TRUSTED_PLATFORM=cloudflare`，并[设置防火墙](deployment.md#5-防火墙) |
| Fly.io 或 Google App Engine | `TRUSTED_PLATFORM=flyio` 或 `TRUSTED_PLATFORM=google-app-engine` |
| 完全没有代理 | 什么都不用做；想更严格，可以设置 `TRUSTED_PROXIES=none` |

**什么是代理？** 像 Caddy 或 nginx 这样的程序，站在 url.vet 前面，把访问者的请求转交给它。

**为什么需要这个设置。** 在代理后面，所有访问者看起来都来自代理的地址。所以代理会在每个请求上附一张“便条”（名为 `X-Forwarded-For` 或 `X-Real-IP` 的请求头），写明访问者的真实地址。但任何人都可以伪造便条，每次都假装成新的访问者。因此，url.vet 只相信它信任的代理写的便条。

| 设置 | 留空时 | 作用 |
|---|---|---|
| `TRUSTED_PROXIES` | 信任本机和私有网络 | 相信哪些代理：IP 地址或地址段，用逗号分隔。`none` 表示谁都不信。`all` 表示谁都信，这样任何人都能绕过限制 |
| `TRUSTED_PLATFORM` | 不使用 | 用于 Cloudflare 这类*直接*连接后端的服务：`cloudflare`、`flyio`、`google-app-engine`，或某个请求头的名称 |

需要知道的几点：

- **如果所有人同时达到限制**，说明后端看到的是代理的地址，而不是访问者的地址。它还会在日志中写入警告。请把你的代理加入 `TRUSTED_PROXIES`。
- **`TRUSTED_PROXIES` 会替换默认名单**，而不是在其基础上增加，所以要写上你使用的每一个代理。
- **如果使用 `TRUSTED_PLATFORM`，请确保只有该平台能够访问后端**，例如用防火墙只允许它的 IP 地址段。否则，任何直接连接的人都可以伪造自己的地址。在租用的服务器上，请使用[服务商提供的防火墙](deployment.md#5-防火墙)，因为 Docker 会绕过 Linux 自带的防火墙（UFW）。
- **如果平台和 url.vet 之间还有你服务器上的代理**，不要使用 `TRUSTED_PLATFORM`，请改为修改代理的设置。
- **私有网络包括你家里或办公室的网络。** 其中的人可能伪造地址。如果担心这一点，请把 `TRUSTED_PROXIES` 只设为你的代理地址。

<details>
<summary>技术细节</summary>

默认信任的地址是 `127.0.0.0/8`、`::1`、`10.0.0.0/8`、`172.16.0.0/12`、`192.168.0.0/16` 和 `fc00::/7`。运行在 Docker 主机上的代理从 Docker 网关（`172.17.0.1` 之类）连接，因此已包含在内。

`X-Forwarded-For` 从右向左读取。后端跳过受信任的地址，使用第一个不受信任的地址，所以访问者在最前面添加的任何内容都不会被读到。启动时，后端会在日志中写明它信任哪些地址。

</details>

### 威胁情报源（同样在 `server/.env`）

威胁情报源是已被举报为钓鱼或恶意软件的链接列表。url.vet 会下载这些列表，并把每个链接与之比对。它也可以向 Google 查询。

PhishTank 无需任何设置即可使用。其他来源都是可选的，而且**各自规定了谁可以使用**，请先看最后一列。

| 来源 | 设置 | 费用 | 谁可以使用 |
|---|---|---|---|
| [PhishTank](https://phishtank.org) | `FEED_PHISHTANK`。默认开启；`0` 表示关闭 | 免费，无需账号 | 任何人，包括企业 |
| [URLhaus](https://auth.abuse.ch) | `URLHAUS_AUTH_KEY`。填写密钥即可开启 | 密钥免费，无需银行卡 | 非营利用途。企业需要订阅 Spamhaus |
| Google Safe Browsing | `SAFE_BROWSING_API_KEY`。填写密钥即可开启 | 免费，无需银行卡 | 仅限非商业用途 |
| Google Web Risk | `WEBRISK_API_KEY`。填写密钥即可开启 | 需要结算账号。每月 100,000 次查询免费，之后每 1,000 次 0.50 美元 | 任何人，包括企业 |
| OpenPhish | `FEED_OPENPHISH`。`1` 表示开启 | 免费 | 仅限个人或学术研究。用它保护客户需要书面许可 |

**隐私方面如何？** PhishTank、URLhaus 和 OpenPhish 的列表是下载到本地的，所以没有人会知道你检查了哪些链接。Safe Browsing 只收到每个链接加密后的一小段，不足以看出是哪个链接。**Web Risk 会收到完整的链接。** 只有在 PhishTank 的列表尚未加载时，才会直接向它查询链接。

更多设置：

| 设置 | 留空时 | 作用 |
|---|---|---|
| `PHISHTANK_API_KEY` | 列表每 6 小时更新一次 | 让列表每小时更新一次。PhishTank 目前不接受新账号 |
| `PHISHTANK_USER_AGENT` | 使用通用名称 | url.vet 如何介绍自己。PhishTank 要求使用 `phishtank/<你的用户名>` |
| `FEEDS_DIR` | `data/feeds` | 下载的列表保存在哪里 |
| `THREAT_LOOKUPS` | 以上所有功能正常工作 | `0` 会关闭所有列表和所有 Google 查询，用于测试 url.vet 自身的检测能力 |

即使你按商业许可证使用 url.vet，仍需遵守每个来源自己的规定。

## Docker Compose（`docker/prod/.env`）

| 设置 | 作用 |
|---|---|
| `CACHE_PASSWORD` | 缓存的密码。Docker 会把它同时交给缓存和后端，所以只需要在这里设置 |

开发版从 `docker/dev/.env` 读取同一个设置。

## 网站（`web/website/.env`）

| 设置 | 留空时 | 作用 |
|---|---|---|
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | 后端的地址，以 `/api/v1` 结尾，例如 `https://api.yourdomain.com/api/v1`。访问者的浏览器会使用它，所以必须能从互联网访问 |

每位访问者都能看到以 `PUBLIC_` 开头的设置，所以绝不要在其中放密钥。

<!-- translated from docs/configuration.md eb1be69c6ed3 -->
