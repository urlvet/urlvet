# 测试

<!-- languages -->

[English](../testing.md) · **中文** · [Español](../es/testing.md) · [Português (Brasil)](../pt-BR/testing.md) · [日本語](../ja/testing.md) · [Français](../fr/testing.md) · [Русский](../ru/testing.md) · [Deutsch](../de/testing.md) · [한국어](../ko/testing.md) · [Bahasa Indonesia](../id/testing.md) · [Türkçe](../tr/testing.md) · [Tiếng Việt](../vi/testing.md)

<!-- /languages -->

测试是一些小程序，用来检查修改代码后 url.vet 是否仍然正常工作。本页写给修改代码的人，说明如何运行测试，以及如何添加自己的测试。

## 运行所有测试

首先安装网站和扩展测试所需的内容，只需要做一次：

```bash
cd web/website && npm install && cd ../..
cd web/chrome-extension && npm install && cd ../..
```

然后在 `urlvet` 主文件夹中运行：

```bash
make ci
```

它会整理代码格式、查找常见错误并运行测试，大约需要一分钟。如果有问题，它会停下来，并在输出的末尾附近显示问题。

每次提交时，同一条命令会自动运行，以便及早发现问题。

## 只运行部分测试

| 命令 | 测试什么 |
|---|---|
| `make test` | 后端 |
| `make test-frontend` | 网站 |
| `make test-extension` | Chrome 扩展 |
| `make test-extension-e2e` | 在真实浏览器中测试扩展。请先运行 `make dev-up` |
| `make check-docs` | 文档中的链接，以及每种语言是否完整 |

对于后端，还可以选择得更细：

```bash
cd server

go test ./internal/analyzer/                               # 一个文件夹
go test ./internal/analyzer/ -run TestGenerateResult -v    # 指定名称的测试
go test -race ./...                                        # 同时查找时序错误
```

查看测试覆盖了哪些代码行：

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 为检测规则添加测试

每条新规则都需要测试，这样以后的修改不会在不知不觉中破坏它。

1. **使用真实的例子。** 写明是哪个链接或模式让这条规则成为必要。
2. **同时加入一个正规网站。** 选一个看起来相似但*不应*被标记的网站。把真正的网站说成危险，比漏掉一个可疑网站更糟。
3. **放在正确的文件中：**
   - 如果规则会改变结论，放在 `server/internal/analyzer/feed_fixes_test.go` 或 `reports_test.go`
   - 如果规则用来发现页面或链接中的内容，放在 `server/internal/service/checks/feed_fixes_test.go`

这些文件中已有的测试是很好的参考。

## 添加其他测试

| 你修改了什么 | 测试放在哪里 |
|---|---|
| 评分 | `server/internal/analyzer/result_test.go` 中 `TestGenerateResult_Verdict` 的一个新用例。见[评分公式](architecture.md#评分公式) |
| API 地址 | `server/internal/handler/handler_test.go` |
| 网站 | 代码旁边以 `.test.ts` 结尾的文件 |
| 扩展 | `web/chrome-extension/test/` |

有两点可能会让你意外：

- url.vet 接受没有 `https://` 的 `example.com`，并会自动补上。它只拒绝毫无意义的链接，例如后面什么都没有的 `http://`。
- 链接中 `#` 后面的部分会保留，因为有些链接把目的地藏在那里。

## 测试覆盖的内容

**后端**（在 `server/internal/` 中）

| 文件夹 | 测试什么 |
|---|---|
| `analyzer` | 评分、结论、误报、重定向、时间限制，以及用真实链接发现的问题 |
| `handler` | 每个 API 地址、访问者的 IP 地址、反馈，以及谁能看到指标 |
| `handler/middleware`、`logger` | IP 地址和链接中的私人部分不会进入日志 |
| `service/checks` | 读取链接和页面、短链接、品牌名称，以及拒绝私有地址 |
| `service/screenshot` | Chrome 无法访问私有地址，旧截图会被删除 |
| `service/threatfeeds` | 读取恶意链接列表并进行比对 |
| `service/typosquat` | 形似名称 |
| `service/domaininfo`、`service/rank` | 域名年龄和流行度 |

**网站**（在 `web/website/src/` 中）：在粘贴的消息中查找链接、与结果一起显示的说明、常见问题，以及安全响应头。

**扩展**（在 `web/chrome-extension/` 中）：知名网站列表、结果的显示方式，以及在真实浏览器中的完整运行。

## 用真实的钓鱼链接测试扫描器

要了解 url.vet 自身规则的效果，请关闭已知恶意链接列表，否则答案就来自列表了。在 `server/.env` 中设置以下内容，然后运行 `make dev-restart`：

```
THREAT_LOOKUPS=0
```

完成后请删除它并再次重启，否则 url.vet 会继续忽略这些列表。

<!-- translated from docs/testing.md 8daedca90062 -->
