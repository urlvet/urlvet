# 性能

<!-- languages -->

[English](../performance.md) · **中文** · [Español](../es/performance.md) · [Português (Brasil)](../pt-BR/performance.md) · [日本語](../ja/performance.md) · [Français](../fr/performance.md) · [Русский](../ru/performance.md) · [Deutsch](../de/performance.md) · [한국어](../ko/performance.md) · [Bahasa Indonesia](../id/performance.md) · [Türkçe](../tr/performance.md) · [Tiếng Việt](../vi/performance.md)

<!-- /languages -->

本页说明 url.vet 有多快、需要服务器提供什么，以及你可以调整什么。

## 检查需要多久

| 情况 | 通常用时 |
|---|---|
| 过去 24 小时内有人检查过这个链接 | 立即 |
| 普通网站 | 不到一秒到几秒 |
| 网站很慢，或注册记录响应很慢 | 最多 15 秒 |
| 短链接 | 多几秒，用来找出它通向哪里 |
| 会把你送往另一个网站的链接 | 每个网站最多再加 12 秒，最多两个 |

21 项检查同时运行，所以总时间大约等于最慢的那一项。通常是查询域名注册信息或加载页面。

15 秒后，url.vet 不再等待。你仍会得到结果，并会说明缺少哪些检查。

页面截图是单独生成的，所以不会拖慢结论。

## 服务器需要什么

| 部分 | 通常使用的内存 |
|---|---|
| Chrome（页面截图） | 300 到 600 MB |
| 后端 | 60 到 170 MB |
| 缓存 | 10 到 512 MB。随着人们检查链接而增长，到上限后停止 |
| 网站 | 20 到 50 MB |

2 GB 内存的服务器就很宽裕。没有人检查链接时，url.vet 几乎不占用处理器时间。

**内存不够？** Chrome 用得最多，而且只用于页面截图。如果可以不要截图，就停止它：

```bash
docker stop urlvet-chrome
```

检查照常进行，只是没有截图。下次运行 `make start` 会重新启动它。

## 缓存有什么帮助

url.vet 会把每个完成的结果保存 24 小时。在钓鱼活动期间，许多人会检查同一个链接，只有第一个人需要等待。

缓存最多可以使用 512 MB。装满后，最久没人查询的结果会最先被删除。

## 请求限制

每位访问者每分钟可以发送 20 个请求。超过后会看到“too many requests”（请求过多）的提示，需要等待。在网站上检查一次会用掉两个请求：一个用于结果，一个用于截图。

如果所有人同时达到限制，见[客户端 IP 与请求限制](configuration.md#客户端-ip-与请求限制)。

---

## 面向开发者

### 可调整的项目

| 要修改 | 编辑 |
|---|---|
| 每分钟请求数 | `server/internal/handler/router.go` 中的 `RateLimiter(20, time.Minute)` |
| 结果保存多久 | `server/internal/constants/ttls.go` |
| 缓存的内存上限 | `docker/prod/valkey.conf` 中的 `maxmemory` |
| 与缓存的连接数 | `server/.env` 中的 `CACHE_POOL_SIZE` 和 `CACHE_MIN_IDLE_CONNS`。非常繁忙的服务器可以调高 |

然后运行 `make start`。

### Prometheus 指标

[Prometheus](https://prometheus.io) 从程序收集数据，让你可以绘制图表。url.vet 的数据在 `http://localhost:8080/metrics`，只能从同一台服务器或私有网络打开。

| 指标 | 按什么区分 | 统计什么 |
|---|---|---|
| `urlvet_task_duration_seconds` | `task` | 每项检查的用时 |
| `urlvet_task_errors_total` | `task` | 每项检查的错误数 |
| `urlvet_cache_hits_total`、`urlvet_cache_misses_total` | `task` | 缓存中有答案或没有答案的次数 |
| `urlvet_http_requests_total` | `method`、`path`、`status` | 请求数 |
| `urlvet_http_request_duration_seconds` | `method`、`path` | 请求用时 |
| `urlvet_risk_score`、`urlvet_trust_score` | | 分数的分布 |

### 查找慢代码

Go 自带一个工具，可以显示程序把时间花在哪里。仅在开发时，把以下内容加入 `server/cmd/urlvet/urlvet.go`：

```go
import _ "net/http/pprof"

go http.ListenAndServe("localhost:6060", nil)
```

然后在另一个终端中运行：

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30    # 处理器时间
go tool pprof http://localhost:6060/debug/pprof/heap                  # 内存
```

此时请[不使用 Docker](setup.md#不使用-docker) 运行后端，因为 Docker 版本没有开放 6060 端口。完成后请删除这段代码。

<!-- translated from docs/performance.md 0e05372798a1 -->
