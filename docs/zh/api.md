# API 参考

<!-- languages -->

[English](../api.md) · **中文** · [Español](../es/api.md) · [Português (Brasil)](../pt-BR/api.md) · [日本語](../ja/api.md) · [Français](../fr/api.md) · [Русский](../ru/api.md) · [Deutsch](../de/api.md) · [한국어](../ko/api.md) · [Bahasa Indonesia](../id/api.md) · [Türkçe](../tr/api.md) · [Tiếng Việt](../vi/api.md)

<!-- /languages -->

*API* 让一个程序可以使用另一个程序。通过 url.vet 的 API，你自己的程序可以检查链接，得到与网站相同的结果。

你向一个网址发送请求，会得到 JSON 格式的回答，这是一种程序容易读取的文本格式。不需要账号，也不需要密钥。

本页写给会写代码的人。如果只想看看 API 返回什么，可以[在浏览器中试用](#交互式文档swagger-ui)。

**使用哪个地址：**

- **你自己的版本：** `http://localhost:8080`，或你服务器的地址。除了简单试用以外，都请[自己安装一份](setup.md)。
- **公共版本：** `https://api.url.vet`。它用来试用，不适合作为你程序的基础。每位访问者每分钟可以发送 20 个请求。

下面的示例使用 `localhost:8080`。

## 交互式文档（Swagger UI）

Swagger 是一个网页，列出 API 的所有地址，每个地址都有一个 **Try it out**（试一试）按钮。

| | 你的服务器 | 公共版本 |
|---|---|---|
| Swagger UI | `http://localhost:8080/swagger/index.html` | [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html) |
| 供程序读取的描述 | `http://localhost:8080/swagger/doc.json` | |

**url.vet 开发者请注意：** 这份描述也保存在 `server/internal/docs/swagger.yaml` 中。修改处理函数上方的注释后，请重新生成：

```bash
cd server
swag init -g cmd/urlvet/urlvet.go -o internal/docs
```

工具只需安装一次：`go install github.com/swaggo/swag/cmd/swag@v1.16.4`。

---

## 分析 URL

```
GET /api/v1/analyze?url=<url>
```

对一个链接运行所有检查，返回一份报告。网站使用的也是它，大多数程序只需要这一个地址。

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

**发送的内容**

| 名称 | 必填 | 说明 |
|---|---|---|
| `url` | 是 | 要检查的链接，例如 `https://example.com/page`，或只写 `example.com`。最多 2,048 个字符。如果链接包含 `?`、`&` 或 `#`，请先[编码](https://developer.mozilla.org/zh-CN/docs/Glossary/Percent-encoding) |

**得到的回答**

| 状态码 | 发生了什么 | 回答 |
|---|---|---|
| `200` | 链接已检查 | 下面介绍的报告 |
| `400` | 缺少链接，或链接无效 | `{"error": "url query param is required"}` 或 `{"status": "ERROR", "error": "invalid url"}` |
| `422` | 链接格式正确，但没有可以检查的网站 | `{"status": "ERROR", "error": "could not analyze this URL"}` |
| `429` | 请求过多，请等一分钟 | `{"error": "too many requests", ...}` |

**需要多久：** 最多 15 秒。到时还没完成的检查会被略过，报告会[说明是哪些](#未完成的扫描)。如果链接通向其他网站，每个网站最多再加 12 秒，最多两个。请把你程序的超时时间设为至少 45 秒。

**页面截图**不在报告中，需要通过 [`/api/v1/screenshot`](#实用工具) 单独请求。

### 读懂结果

大多数程序只需要名为 `result` 的部分：

| 字段 | 含义 |
|---|---|
| `result.verdict` | `Safe`（安全）、`Suspicious`（可疑）或 `Risky`（高风险） |
| `result.final_score` | 0 到 100，越高越安全。低于 30 为 `Risky`，低于 65 为 `Suspicious`，65 及以上为 `Safe` |
| `result.risk_score` / `result.trust_score` | 评分的两个方面，各为 0 到 100。见[评分方式](architecture.md#评分方式) |
| `result.reasons.bad_reasons` | 危险迹象，用通俗的英文描述。没有时为 `null` |
| `result.reasons.good_reasons` | 好的迹象。没有时为 `null` |
| `result.reasons.neutral_reasons` | 其他值得了解的事实。没有时为 `null` |

报告的其余部分是这些原因背后的细节。除非你想展示它们，或自己作出判断，否则可以忽略：

| 字段 | 内容 |
|---|---|
| `url`、`domain` | 实际扫描的规范化 URL 及其可注册域名。对于短链接，这是它指向的地址（见 `short_link`） |
| `redirected_from`、`origin` | 仅当提交的链接把访问者送往另一个网站时出现。`redirected_from` 包含 `url`（提交时的链接）、`chain` 和 `target`；报告其余部分描述的是 `target`。`origin` 列出提交的链接和途经各站对结果的影响（`bad_reasons`、`risk`、`confirmed`），这些已经计入 `result` |
| `short_link` | 仅当提交的是短链接时出现：`url`（提交时的链接）、`chain`（途经的每个链接）、`target` 和 `resolved`。`resolved` 为 `true` 时，报告其余部分描述的是 `target`；为 `false` 时，表示找不到目标，结论最高只能是 `Suspicious` |
| `features` | 流行度排名、TLD 信息，以及 URL 结构（短链接、原始 IP、punycode、长度、深度、子域名、关键词、形似字符） |
| `infrastructure` | 解析到的 IP、域名服务器、邮件服务器 |
| `domain_info` | 来自 RDAP 或 WHOIS 的注册信息：注册商、创建和到期日期、年龄、DNSSEC。查询失败或网站位于托管平台（`someone.github.io`）时为 `null`。有些注册局（.de、.eu）不公布创建日期：这时 `age_known` 为 `false`，`age_days` 为 `null`，`created` 为零值日期 `0001-01-01T00:00:00Z` |
| `analysis` | 重定向链（`chain`、`final_url`、`has_domain_jump`）、HTTP 状态、HSTS |
| `ssl_info`、`tls_info` | 证书的签发机构、有效性、年龄、证书透明度、主机名是否匹配 |
| `content_data` | 页面包含的内容：表单（登录、付款、个人信息）、表单提交到哪里、隐藏的 iframe、跟踪器，以及页面是否自称属于某个并不拥有该域名的品牌（`brand_check`）。以下字段在适用时出现：`script_redirect`（页面通过脚本或 meta refresh 跳转）、`provider_block`（托管商或 CDN 的警告或下架页面，例如 Cloudflare 的钓鱼拦截页），以及非网页响应（如下载）的 `content_type`/`file_name`。无法获取页面时为 `null` |
| `domain_randomness` | 域名看起来有多像由机器生成 |
| `typosquat_result` | 域名是否模仿知名域名（`matched_domain`、`distance`） |
| `threat_feeds` | 与服务器保存的钓鱼和恶意软件列表比对的结果（默认 PhishTank；启用后包括 URLhaus 和 OpenPhish）：`listed`、`match`（`url` 表示正是这个链接，`host` 表示同一单一所有者主机上的另一个页面）、`sources` 和 `checked`（已加载的列表） |
| `safe_browsing`、`web_risk` | 配置了相应服务时 Google 的判断：`listed` 和 `threat_types`（`SOCIAL_ENGINEERING`、`MALWARE`、`UNWANTED_SOFTWARE`、`POTENTIALLY_HARMFUL_APPLICATION`）。未配置时省略。如果你展示 Google 的判断，其条款要求注明 “Advisory provided by Google” |
| `phishing` | PhishTank 的实时 API。仅在 PhishTank 列表尚未加载时调用，所以通常为 `null`；PhishTank 的结果在 `threat_feeds` 中 |
| `performance` | 总时间和每项检查的用时 |

### 未完成的扫描

有些检查依赖其他服务器，例如被检查的网站本身，它们可能很慢或没有响应。你仍会得到结果，以下字段会说明缺少什么。

| 字段 | 含义 |
|---|---|
| `incomplete` | 如果缺少的检查可能改变结论，则为 `true`。请谨慎对待结论，稍后重新扫描 |
| `incomplete_checks` | 未完成的检查名称，例如 `["whois_lookup"]`。全部完成时省略。`incomplete` 为 `false` 时也可能不为空：PhishTank 或 Google 的频率限制会列在这里，但不会让结果变成未完成 |
| `errors` | 底层错误信息，用于调试。没有时为 `null` |

### 缓存

url.vet 会把完成的结果保存 24 小时，再次检查同一个链接时立即返回同样的答案。`incomplete` 为 `true` 的结果不会保存，可以马上重试。

### 响应示例

在本地服务器上扫描 `https://example.com`。这里缩短了 `domain_info.raw` 和 `performance.timings`。

<details>
<summary>显示完整响应</summary>

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "features": {
    "rank": 167,
    "tld": {
      "tld": "com",
      "is_trusted_tld": false,
      "is_risky_tld": false,
      "is_icann": true,
      "is_hosting_platform": false
    },
    "url": {
      "url_shortener": false,
      "uses_ip": false,
      "contains_punycode": false,
      "too_long": false,
      "too_deep": false,
      "has_homoglyph": false,
      "subdomain_count": 0,
      "keywords": {
        "has_keywords": false,
        "found": null,
        "categories": null
      }
    }
  },
  "infrastructure": {
    "ip_addresses": [
      "104.20.23.154",
      "172.66.147.243",
      "2606:4700:10::ac42:93f3",
      "2606:4700:10::6814:179a"
    ],
    "nameservers_valid": true,
    "ns_hosts": [
      "hera.ns.cloudflare.com."
    ],
    "mx_records_valid": false,
    "mx_hosts": [
      "."
    ]
  },
  "domain_info": {
    "domain": "EXAMPLE.COM",
    "registrar": "RESERVED-Internet Assigned Numbers Authority",
    "created": "1995-08-14T04:00:00Z",
    "updated": "2026-08-14T08:01:43Z",
    "expiry": "2027-08-13T04:00:00Z",
    "nameservers": [
      "ELLIOTT.NS.CLOUDFLARE.COM",
      "HERA.NS.CLOUDFLARE.COM"
    ],
    "status": [
      "client delete prohibited",
      "client transfer prohibited",
      "client update prohibited"
    ],
    "dnssec": true,
    "age_known": true,
    "age_human": "31 years 2 months",
    "age_days": 11377,
    "raw": "…",
    "source": "RDAP"
  },
  "analysis": {
    "redirection_result": {
      "is_redirected": false,
      "chain_length": 1,
      "chain": [
        "https://example.com"
      ],
      "final_url": "https://example.com",
      "final_url_domain": "example.com",
      "has_domain_jump": false
    },
    "http_status": {
      "code": 200,
      "text": "OK",
      "success": true,
      "is_redirect": false
    },
    "is_hsts_supported": false
  },
  "ssl_info": {
    "Domain": "example.com",
    "HasTLS": true,
    "ChainValid": true,
    "Issuer": "Cloudflare TLS Issuing ECC CA 3",
    "NotBefore": "2026-09-26T22:49:11Z",
    "NotAfter": "2026-12-25T22:56:35Z",
    "AgeDays": 10,
    "Fingerprint": "85CA6AB068E9BCCE88B6C4AA3C47F7D17228134A457F870D3800E6223A0DF07A",
    "IsSuspicious": false,
    "Reasons": null,
    "CTLogged": true,
    "KnownBadChain": false
  },
  "tls_info": {
    "Present": true,
    "Issuer": "SSL Corporation",
    "AgeDays": 10,
    "HostnameMismatch": false
  },
  "content_data": {
    "url": "https://example.com",
    "title": "Example Domain",
    "has_forms": false,
    "has_login_form": false,
    "has_payment_form": false,
    "has_personal_form": false,
    "form_count": 0,
    "forms": null,
    "iframes": null,
    "has_hidden_iframe": false,
    "has_tracking": false,
    "fetch_duration": 204565569,
    "brand_check": {
      "brand_found": "",
      "is_mismatch": false,
      "detected_names": []
    }
  },
  "domain_randomness": {
    "Domain": "example.com",
    "Label": "example",
    "Length": 7,
    "Entropy": 2.521640636343318,
    "EntropyPerChar": 0.3602343766204741,
    "NormalizedEntropy": 0.06050092369175979,
    "VowelRatio": 0.42857142857142855,
    "DigitRatio": 0,
    "UniqueCharRatio": 0.8571428571428571,
    "LongestConsonantRun": 3,
    "BigramEnglishiness": 0.16666666666666666,
    "RandomnessScore": 0.3567918975896066,
    "IsSuspicious": false,
    "Reasons": []
  },
  "typosquat_result": {
    "is_suspicious": false
  },
  "phishing": null,
  "threat_feeds": {
    "listed": false,
    "checked": [
      "PhishTank",
      "URLhaus"
    ]
  },
  "safe_browsing": {
    "listed": false
  },
  "performance": {
    "total_time": "592.511205ms",
    "timings": [
      {
        "task": "safe_browsing_check",
        "time": "590.676581ms"
      },
      {
        "task": "dns_validity_check",
        "time": "234.826085ms"
      },
      {
        "task": "whois_lookup",
        "time": "228.641904ms"
      },
      {
        "task": "…",
        "time": "…"
      }
    ]
  },
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "neutral_reasons": [
        "Standard, officially recognized domain extension.",
        "No email server configured for this domain."
      ],
      "good_reasons": [
        "Global Giant: Ranked #167 worldwide.",
        "Long-standing domain history (31 years 2 months).",
        "Advanced DNS security enabled (DNSSEC)."
      ],
      "bad_reasons": null
    }
  },
  "incomplete": false,
  "errors": null
}
```

</details>

---

## 其他端点

其中大多数只运行一项检查，主要用于测试。[Swagger](#交互式文档swagger-ui) 会显示每个端点的确切返回内容。

除非说明中另有规定，都像上面那样用 `?url=` 传入链接。

### 分析

| 方法 | 路径 | 说明 |
|---|---|---|
| `GET` | `/api/v1/analyze` | 运行所有检查，返回完整报告 |
| `POST` | `/api/v1/report` | 报告错误的结果。JSON 正文：`url`（必填）、`verdict`、`score`、`expected_verdict`（`Safe`/`Suspicious`/`Risky`）、`comment`（最多 1000 个字符）。以一行 JSON 的形式追加到 `REPORTS_FILE`（默认 `data/reports.jsonl`） |

### 链接本身

| 方法 | 路径 | 说明 |
|---|---|---|
| `GET` | `/api/v1/length` | 链接是否异常地长？ |
| `GET` | `/api/v1/depth` | 链接的层级是否异常地多？ |
| `GET` | `/api/v1/punycode` | 是否使用了可能隐藏假名称的 punycode？ |
| `GET` | `/api/v1/ip/check` | 是否用数字（IP 地址）代替名称？ |
| `GET` | `/api/v1/url-shortener` | 是否是短链接？ |
| `GET` | `/api/v1/trusted-tld` | 是否有可信的后缀，例如 `.gov`？ |
| `GET` | `/api/v1/risky-tld` | 是否有骗子常用的后缀？ |

### 域名

| 方法 | 路径 | 说明 |
|---|---|---|
| `GET` | `/api/v1/ip/resolve` | 域名指向哪些 IP 地址？ |
| `GET` | `/api/v1/rank` | 网站有多受欢迎？ |
| `GET` | `/api/v1/domain-info` | 域名是什么时候、在哪家公司注册的？ |

### 连接

| 方法 | 路径 | 说明 |
|---|---|---|
| `GET` | `/api/v1/hsts` | 网站是否要求使用安全连接（HSTS）？ |
| `GET` | `/api/v1/redirects` | 链接一步步通向哪里？ |
| `GET` | `/api/v1/status-code` | 页面能正常加载，还是显示错误？ |

### 实用工具

| 方法 | 路径 | 说明 |
|---|---|---|
| `GET` | `/health` | url.vet 是否在运行？ |
| `GET` | `/api/v1/health` | 同上，带版本号 |
| `GET` | `/api/v1/screenshot` | 页面截图，PNG 文件。指向私有地址时返回 `400`，正在进行的截图过多时返回 `503` |
| `GET` | `/metrics` | 用于[监控](performance.md#prometheus-指标)的数据。除非客户端在本机或私有网络中，否则返回 `404` |
| `GET` | `/swagger/*` | Swagger 页面 |

### 管理

这些端点需要管理员密码。请先[设置密码](security.md#设置密码)。

登录后会得到一个*令牌*，即有效期 24 小时的临时通行证：

```bash
curl -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" -d '{"password":"your-password"}'
# {"token":"..."}
```

然后在每个请求的请求头中附上令牌：`Authorization: Bearer <token>`。没有它会返回 `401`。

| 方法 | 路径 | 说明 |
|---|---|---|
| `POST` | `/api/v1/admin/login` | JSON 正文：`password`。返回 `token`。密码错误时返回 `401`，未设置密码时返回 `503`。每个 IP 每分钟最多尝试 5 次 |
| `GET` | `/api/v1/admin/stats` | 最近 100 次扫描的数量、缓存命中率、平均用时、最常见的域名和结论 |
| `GET` | `/api/v1/admin/recent` | 最近 100 次扫描（`scans`），最新的在前 |
| `GET` | `/api/v1/admin/errors` | 最近 50 个检查错误（`errors`），最新的在前 |
| `GET` | `/api/v1/admin/reports` | 用户发来的“结果有误”反馈（`reports`），最新的在前 |
| `DELETE` | `/api/v1/admin/reports/{id}` | 删除一条反馈 |
| `GET` | `/api/v1/admin/cache` | 所有缓存条目（`keys`），包括 `prefix`、`ttl_seconds` 和 `value` |
| `DELETE` | `/api/v1/admin/cache/{key}` | 删除一个缓存条目 |
| `DELETE` | `/api/v1/admin/cache` | 删除所有缓存条目 |

统计、最近扫描和错误保存在内存中，所以重启后会清空。

### 列表（供浏览器扩展使用）

程序可以下载这些列表，自己在本地查询链接，而不必把链接发送到任何地方。[Chrome 扩展](chrome-extension.md)用知名网站列表来跳过不需要检查的网站。

两者都支持 `ETag`：把它的值作为 `If-None-Match` 发回，如果列表没有变化，就会得到简短的 `304 Not Modified`。

| 方法 | 路径 | 说明 |
|---|---|---|
| `GET` | `/api/v1/lists/threats` | 已知的钓鱼和恶意软件链接（PhishTank、URLhaus；绝不包含 OpenPhish，因为其条款禁止转发），以排序后的 8 字节 SHA-256 前缀表示，base64 编码在 `prefixes` 中。每个链接先规范化再计算哈希：去掉协议，主机名转为小写并去掉 `www.`，去掉一个末尾斜杠和片段，保留查询参数。客户端用同样的方式计算哈希并在本地查询，因此不会发送任何内容 |
| `GET` | `/api/v1/lists/known-sites` | 最受欢迎的 10,000 个网站（`sites`），以及其中任何人都能发布内容的主机（`user_content`：Google Docs 和 Sites、GitHub Pages、云存储等），客户端仍应检查后者 |

---

## 请求次数限制

每位访问者（IP 地址）每分钟可以向整个 API 发送 20 个请求。每个回答都会告诉你还剩多少次：

```
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 19
X-RateLimit-Reset: <unix 时间戳>
```

`Reset` 是 Unix 时间戳，即从 1970 年起的秒数。

超过限制后会返回状态码 `429`，`retry_after` 表示需要等待多少秒。如果没有这些响应头，说明缓存没有运行，也就没有限制。

在自己的服务器上可以修改限制，见[性能](performance.md#可调整的项目)。

---

## 错误

出错时，状态码为 400 或更高，回答中会说明问题。有些回答还包含 `"status": "ERROR"`。

```json
{ "error": "description of the problem" }
```

<!-- translated from docs/api.md 394bbe1c3050 -->
