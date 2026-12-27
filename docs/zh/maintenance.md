# 维护

<!-- languages -->

[English](../maintenance.md) · **中文** · [Español](../es/maintenance.md) · [Português (Brasil)](../pt-BR/maintenance.md) · [日本語](../ja/maintenance.md) · [Français](../fr/maintenance.md) · [Русский](../ru/maintenance.md) · [Deutsch](../de/maintenance.md) · [한국어](../ko/maintenance.md) · [Bahasa Indonesia](../id/maintenance.md) · [Türkçe](../tr/maintenance.md) · [Tiếng Việt](../vi/maintenance.md)

<!-- /languages -->

本页介绍让你的 url.vet 保持良好状态的工作：备份、更新、日志和清除旧结果。

url.vet 基本上能照顾好自己。如果只做本页中的一件事，请[做好备份](#备份与恢复)。

| 工作 | 多久一次 |
|---|---|
| [备份](#备份与恢复) | 每周一次，以及重大更新之前 |
| [更新 url.vet](#更新) | 有新版本时 |
| [删除旧日志](#删除旧日志) | 设置一次就不用管了 |
| [刷新热门网站列表](#域名排名列表) | 每隔几个月 |

请在服务器上的 `urlvet` 文件夹中运行这些命令。

---

## 备份与恢复

### 备份什么

| 内容 | 在哪里 | 需要备份吗？ |
|---|---|---|
| 你的设置 | `server/.env`、`docker/prod/.env`、`web/website/.env` | **需要。** 请妥善保管副本，因为其中有你的密码 |
| 用户反馈、日志和威胁列表 | 名为 `prod_backend_data` 的 Docker 卷 | **需要。** 反馈丢失后无法恢复 |
| 已保存的结果 | 名为 `prod_valkey_data` 的 Docker 卷 | 不需要。有人检查链接时会重新生成 |

*Docker 卷*是由 Docker 替你管理的存储空间。

### 进行备份

首先，确认卷的名称：

```bash
docker volume ls
```

查找 `prod_backend_data`。如果你的名称不同，请在下面的命令中使用你的名称。这很重要：名称写错时，Docker 不会报错，而是悄悄创建一个空卷并备份它。

然后把所有内容保存到一个文件：

```bash
docker run --rm \
  -v prod_backend_data:/data:ro \
  -v "$PWD":/backup \
  alpine tar czf /backup/urlvet-data-$(date +%Y%m%d).tar.gz -C /data .
```

这会在当前文件夹中创建一个文件，例如 `urlvet-data-20260131.tar.gz`。检查它是不是空的：

```bash
tar tzf urlvet-data-$(date +%Y%m%d).tar.gz | head
```

你应该看到 `./feeds/` 之类的名称；如果有人发送过反馈，还会有 `./reports.jsonl`。请把文件复制到另一台电脑：如果服务器坏了，同一台服务器上的备份毫无用处。

### 恢复备份

这会用备份中的文件替换当前文件。把 `YYYYMMDD` 换成你备份的日期：

```bash
docker stop urlvet-backend
docker run --rm \
  -v prod_backend_data:/data \
  -v "$PWD":/backup:ro \
  alpine tar xzf /backup/urlvet-data-YYYYMMDD.tar.gz -C /data
docker start urlvet-backend
```

---

## 更新

```bash
git pull
make start
```

请先阅读[部署：更新](deployment.md#6-更新)，了解需要检查什么。

负责页面截图的 Chrome 浏览器需要单独更新。请不时更新它，因为新版本会修复安全问题：

```bash
docker pull chromedp/headless-shell:latest
docker compose -f docker/prod/docker-compose.prod.yml up -d chrome
```

---

## 缓存管理

*缓存*是 url.vet 记住近期结果的地方，所以第二次检查同一链接时可以立即返回。它会随时间自动清空。如果你修改了 url.vet 的检测方式，想马上看到变化，可以自己清除它。

### 简单的方法

打开你网站上的 `/admin`，登录后进入 **Cache**（缓存）标签页。你可以删除一条或全部结果。删除是安全的：url.vet 只需重新检查链接。

### 使用命令行

这需要一个名为 `jq` 的小工具（`sudo apt install jq`）。首先用你自己的管理员密码登录：

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" \
  -d '{"password":"your-password"}' | jq -r '.token')
```

然后删除全部内容：

```bash
curl -X DELETE http://localhost:8080/api/v1/admin/cache \
  -H "Authorization: Bearer $TOKEN"
```

或只删除一个链接的结果：

```bash
curl -X DELETE "http://localhost:8080/api/v1/admin/cache/analyze_result:https://example.com" \
  -H "Authorization: Bearer $TOKEN"
```

### 各项内容保存多久

| 内容 | 多久 | 在缓存中的名称 |
|---|---|---|
| 完成的结果 | 24 小时 | `analyze_result:` |
| 域名注册信息（年龄、注册商） | 24 小时 | `whois_lookup:` |
| 安全证书 | 24 小时 | `tls_combined:` |
| 流行度排名 | 24 小时 | `domain_rank:` |
| 页面内容 | 3 小时 | `content_check:` |
| 重定向和页面状态 | 3 小时 | `http_combined:` |
| DNS 记录 | 3 小时 | `dns_validity:` |
| IP 地址 | 3 小时 | `ip_resolution:` |
| PhishTank 的回答（仅在其列表未加载时询问） | 3 小时 | `phishtank:` |
| Google Safe Browsing | 1 小时 | `safe_browsing:` |
| Google Web Risk | 1 小时 | `webrisk:` |

开发者可以在 `server/internal/constants/ttls.go` 中修改这些时间。

### 查看缓存内部

面向开发者。这会打开缓存自己的命令行：

```bash
docker exec -it urlvet-valkey redis-cli
```

```
SCAN 0 MATCH analyze_result:* COUNT 100      查找已保存的结果
TTL "analyze_result:https://example.com"     还有多少秒过期
DEL "analyze_result:https://example.com"     删除它
INFO memory                                  使用了多少内存
```

---

## 日志管理

日志是 url.vet 运行时写下的消息，帮助你找出哪里出了问题。为了保护隐私，其中不包含 IP 地址和完整链接。

### 查看日志

```bash
make logs          # 按 Ctrl+C 退出
```

### 日志文件

如果在 `server/.env` 中设置了 `LOG_DIR=data/logs`，url.vet 还会每天保存一个日志文件。查看今天的日志：

```bash
docker exec urlvet-backend sh -c 'cat data/logs/$(date -u +%Y-%m/%d).log'
```

把所有日志复制到当前文件夹：

```bash
docker cp urlvet-backend:/app/data/logs ./urlvet-logs
```

在服务器上请务必使用 `data/logs`。保存在其他位置的文件会在下次更新时丢失。开发版可以使用 `LOG_DIR=logs`，日志会保存在 `server/logs/` 中。

### 删除旧日志

url.vet 从不删除自己的日志文件，所以它们会慢慢占满磁盘。这条命令会删除 30 天以前的文件：

```bash
docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

如果想每天凌晨 3:00 自动执行，运行 `crontab -e`，在末尾添加这一行：

```cron
0 3 * * * docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Docker 也会保存一份消息副本，同样会不断增长。可以通过 [Docker 的日志设置](https://docs.docker.com/engine/logging/configure/)加以限制。

---

## 一切正常吗？

```bash
# 后端有响应吗？你应该看到 {"status":"ok"}
curl http://localhost:8080/health

# 四个部分都在运行吗？
docker compose -f docker/prod/docker-compose.prod.yml ps

# 它们使用了多少内存和处理器时间？
docker stats --no-stream
```

---

## 更新数据文件

url.vet 的判断部分依赖于把链接与列表比对。

### 威胁列表

这些是已知钓鱼和恶意软件链接的列表。**它们会自动更新**，你不需要做任何事。查看上次更新时间：

```bash
docker logs urlvet-backend 2>&1 | grep "threat feed"
```

如果下载失败，url.vet 会继续使用上一份副本，并在 30 分钟后重试。要强制重新下载，删除列表文件并重启，例如 URLhaus：

```bash
docker exec urlvet-backend rm data/feeds/urlhaus.txt
docker restart urlvet-backend
```

不要对 PhishTank 反复这样做。没有密钥时，它每天只允许下载几次。

### 域名排名列表

这是来自 [Tranco](https://tranco-list.eu) 的一百万个最受欢迎网站的列表。热门网站不太可能是钓鱼网站。获取最新列表：

```bash
make update-ranks
make start-b
```

第一条命令下载并检查列表，第二条用它重新构建后端。旧排名最多可能在缓存中保留一天。

### 品牌列表

本节和下一节面向开发者。

品牌列表帮助 url.vet 发现冒充知名公司的页面。它包含 500 多个品牌，位于 `server/internal/constants/brands.go`。修改后，用 `make start-b` 重新构建；开发版会自动重新加载。

每个品牌可以有：

- `TitleKeywords`：表示页面自称是该品牌的短语，出现在任何位置都算数（“paypal”、“banco santander”、“vodafone login”）
- `Names`：普通网站也会使用的短名称（“vodafone”、“amazon”）。只有在要求登录或付款的页面，或在免费托管平台上才算数。如果品牌名称也是日常词语、地名或产品种类，请放在这里，而不是 `TitleKeywords`
- `OfficialDomains`：品牌的主要域名，包括各个国家的域名。如果漏掉一个，真正的网站就会看起来像假的。url.vet 还会在其他域名中查找这些名称，所以只列出名称*就是*品牌的域名
- `AlsoOfficial`：品牌的其他域名，例如 Google 的 `research.google`。它们算作品牌自己的，但 url.vet 不会在别处查找其名称。如果域名是普通词语，例如 “research”，请放在这里
- `Platforms`：品牌允许任何人发布内容的地方，例如 Google 的 `blogspot.com`。那里的页面不算品牌自己的
- `ExactTitles`：属于品牌登录页面、但过于笼统、不适合作为长标题一部分匹配的完整页面标题（“Sign in to your account” 属于 Microsoft）
- `TitlePatterns`：正则表达式，用于具有可识别形式的标题（“<name> :: Steam Profile”）
- `OwnNames`：用于成员各有自己域名的集团，例如 `sparkasse-hannover.de`

品牌的修改会应用于已保存的页面内容，但完成的结果最多 24 小时内保持不变，除非你清除它。

查找错误拼写的名称（误植仿冒）使用的是排名列表中最受欢迎的 5,000 个网站。

### 托管、短链接和上传主机列表

同样位于 `server/internal/constants/`：

- `trusted_hosting_platforms.go` 和 `customer_site_hosts.go`：子域名属于客户的服务。客户网站不继承服务商的排名或年龄。如果服务商不在 Public Suffix List 中，请在这里添加；`ProviderSubdomains` 让服务商自己的子域名（`account.squarespace.com`）仍归服务商所有。`IPHostnameServices`（也在 `customer_site_hosts.go` 中）是代表 IP 地址的名称（`1-2-3-4.sslip.io`、cPanel 的 `cprapid.com`），按原始 IP 评分
- `provider_service_hosts.go`：服务商在这些后缀上的自有端点
- `user_upload_hosts.go`：任何人都能上传文件的地方
- `url_shorteners.go`：短链接服务；`ShortLinkPaths` 用于只有部分路径会跳转的网站（邮件点击跟踪、Flowcode 二维码）；`UserPageHosts` 用于在路径下为每个用户提供页面的服务（`linktr.ee/someone`），这类页面不继承服务的排名

要找出这些列表中缺少的服务商，可以把钓鱼情报源与前 100 万排名列表比对，查找在情报源中有许多不同子域名或许多随机短路径的上榜域名。

<!-- translated from docs/maintenance.md 4b1fcdfd6f2e -->
