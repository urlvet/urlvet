<div align="center">

# url.vet

**链接看起来可疑？就用 url.vet 检测一下。**

**网站：[url.vet](https://url.vet)**

不确定一个链接是否安全？把它粘贴到 url.vet。它会替你访问页面、寻找诈骗的迹象，然后给出评分、明确的结论和页面截图，并用通俗的语言说明每一条原因。

**免费开源 · 无需注册 · 网站、Chrome 扩展和 API · 可用 Docker 运行自己的版本**

[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Svelte](https://img.shields.io/badge/Svelte-5-orange?logo=svelte)](https://svelte.dev)
[![License](https://img.shields.io/badge/License-AGPL--3-blue.svg)](../../LICENSE)
[![GitHub stars](https://img.shields.io/github/stars/urlvet/urlvet?style=social)](https://github.com/urlvet/urlvet)
[![Last Commit](https://img.shields.io/github/last-commit/urlvet/urlvet)](https://github.com/urlvet/urlvet/commits/main)

<!-- languages -->

[English](../../README.md) · **中文** · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [日本語](README.ja.md) · [Français](README.fr.md) · [Русский](README.ru.md) · [Deutsch](README.de.md) · [한국어](README.ko.md) · [Bahasa Indonesia](README.id.md) · [Türkçe](README.tr.md) · [Tiếng Việt](README.vi.md)

<!-- /languages -->

[⚡ 快速开始](#快速开始) · [⚙️ 工作原理](#工作原理) · [🏛 组成部分](#组成部分) · [📚 文档](#文档) · [🤝 贡献](#贡献)

<sub>英文名 URLvet · 原名 SafeSurf</sub>

</div>

---

## 效果演示

![钓鱼检测演示](../../assets/demo.gif)

在 [url.vet](https://url.vet) 上免费使用，无需注册。

## 快速开始

**只想检查一个链接？** 直接打开 [url.vet](https://url.vet)，无需安装任何东西。

**想运行自己的版本？** 你需要 [Docker](https://docs.docker.com/get-started/get-docker/)，这是一个免费程序，会替你运行 url.vet 及其所需的一切。然后打开终端，按以下步骤操作。

**1. 下载 url.vet 并创建配置文件：**

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

**2. 填写两个密钥。** 运行两次 `openssl rand -hex 32`，生成两个随机密码。一个填在 `server/.env` 文件的 `ADMIN_JWT_SECRET=` 后面，另一个填在 `docker/prod/.env` 文件的 `CACHE_PASSWORD=` 后面。

**3. 启动。** 第一次需要几分钟：

```bash
make start
```

**4. 在浏览器中打开 [localhost:3000](http://localhost:3000)**，检查一个链接试试。

第一次接触这些？[安装指南](../zh/setup.md)逐步讲解，包括 Windows。遇到问题请看[故障排查](../zh/troubleshooting.md)。想让别人通过互联网使用，请看[部署指南](../zh/deployment.md)。

## 你能得到什么

- **明确的结论**：安全、可疑或高风险，并给出 0 到 100 的评分
- **具体原因**：用通俗的语言说明 url.vet 发现了什么
- **页面截图**：不用自己打开页面
- **实时检查**：查看页面当前的样子，而不只是翻查旧记录
- **保护隐私**：无需账号，没有 Cookie，也没有追踪器

## 横向对比

这些工具各有所长：

| | url.vet | VirusTotal | Google Safe Browsing | urlscan.io |
|---|---|---|---|---|
| **最适合** | 判断链接是否安全，并了解原因 | 参考多家安全公司的意见 | 浏览网页时自动警告 | 仔细研究页面做了什么 |
| **如何判断** | 任何人都能阅读的规则，加上威胁列表 | 70 多个扫描器和黑名单 | Google 自己的列表 | 自己的扫描和研究，包括 AI |
| **你会得到** | 结论，以及用通俗语言说明的原因 | 每个扫描器的结论和技术细节 | 威胁类型（如果链接在列表中） | 详细的技术报告 |
| **页面截图** | ✅ | ❌ | ❌ | ✅ |
| **检查的隐私** | 从不公开。保存的结果会在 24 小时后删除 | 报告会与其社区和合作伙伴共享 | 应用可以在不向 Google 发送完整链接的情况下检查 | 取决于你选择的可见范围 |
| **浏览器保护** | Chrome 扩展会对高风险页面发出警告¹ | 扩展在你要求时检查链接 | 内置于 Chrome 和其他浏览器 | 提供 Chrome 和 Firefox 扩展 |
| **也能检查文件** | ❌ | ✅ | ❌ | ❌ |
| **开源，并且可以自己运行** | ✅ | ❌ | ❌ | ❌ |

¹ 目前需要[从本仓库安装](../zh/chrome-extension.md)。

**什么时候该用其他工具：** 要检查文件，或想看看许多扫描器的意见，请选择 VirusTotal；要深入调查一个页面，请选择 urlscan.io。无论使用哪一个，都请保持浏览器自带的保护功能开启。如果链接非常重要，请用多个工具检查。

<sub>2026 年 12 月根据 [VirusTotal](https://docs.virustotal.com/docs/how-it-works)、[Safe Browsing](https://developers.google.com/safe-browsing/reference) 和 [urlscan.io](https://urlscan.io/about/) 的文档核对。发现错误或过时的内容？[告诉我们](https://github.com/urlvet/urlvet/issues)。</sub>

## 适用人群

- 普通用户：检测可疑链接
- 注重隐私的用户：无需账号，没有 Cookie 和追踪器，日志中不记录你的 IP 和完整链接。你检测的网站只会看到我们的服务器，永远看不到你
- 开发者：集成 URL 分析能力
- 安全团队：构建检测流水线
- 安全研究人员

## Vetty

Vetty 是网站角落里的回形针。他会带你熟悉网站，并帮助你理解检查结果。他的灵感来自旧版办公软件中的回形针助手 Clippy。

## 在你自己的程序中使用

url.vet 提供 API，让其他程序也能检查链接。向它发送一个链接：

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

返回的结论和原因都在 `result` 中。以下是删减后的示例：

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "good_reasons": ["Long-standing domain history (31 years 2 months)."],
      "neutral_reasons": ["No email server configured for this domain."],
      "bad_reasons": null
    }
  },
  "incomplete": false
}
```

完整的返回内容请看 [API 参考](../zh/api.md)。

## 工作原理

url.vet 同时运行 21 项检查，寻找 39 种好的或坏的迹象。每一种都会增加信任或风险，合起来就是评分：

| 评分 | 结论 | 含义 |
|---|---|---|
| 65 到 100 | **安全** | 没有发现令人担心的问题，并且有好的迹象 |
| 30 到 64 | **可疑** | 请小心。有不对劲的地方，或者已知信息太少 |
| 0 到 29 | **高风险** | 有明显的危险迹象。不要输入任何信息 |

如果 url.vet 对一个链接一无所知，评分就是中间值 50。像 `bit.ly/abc` 这样的短链接会先被追踪，实际检查的是它指向的页面。

检查的内容包括：

| 类别 | 例子 |
|---|---|
| **链接本身** | 用数字代替域名、看起来正常但其实不同的字母、`login` 或 `verify` 之类的词 |
| **连接** | 是否跳转到其他网站、是否使用安全连接 |
| **地址记录（DNS）** | 域名的设置是否正常 |
| **安全证书** | 是否有效，是否属于这个网站 |
| **域名** | 注册了多久、有多少人访问，以及名称是否模仿 500 多个品牌之一（`paypal-login.com`） |
| **页面** | 要求输入密码或银行卡信息的表单、与网址不符的品牌名、隐藏内容、程序下载 |
| **已知恶意链接列表** | PhishTank；也可启用 URLhaus、OpenPhish 和 Google |

结论不由 AI 决定。每一分都来自人能读懂的规则，所以 url.vet 总能告诉你原因。

<details>
<summary>查看全部 39 种迹象</summary>

**URL 信号**（8 项检测）

1. 以原始 IP 地址作为主机名（常见规避手法）
2. Punycode / IDN 编码（同形域名欺骗）
3. URL 缩短服务（追踪至目标页面；无法追踪的最高只判为可疑）
4. URL 长度过长（超过 150 个字符；知名网站不计）
5. URL 路径深度过深（超过 6 级路径；知名网站不计）
6. URL 路径中包含钓鱼关键词（login、verify、secure、update……）
7. 子域名数量过多
8. 主机名中包含非 ASCII Unicode 字符（IDN 同形攻击，例如使用西里尔字母 а 的 аpple.com）

**HTTP / 网络**（4 项检测，单次 HTTP 请求）

9. 重定向链跳转次数（仅在跳出本站时计入）
10. 跨域重定向（最终目标与源域名不同，同一品牌的域名除外）
11. HSTS 支持（读取被扫描网站本身的响应，而非最后一跳）
12. HTTP 状态码

**DNS**（3 项检测）

13. NS 记录有效性
14. MX 记录有效性
15. IP 解析

**TLS / SSL**（2 项检测，单次 TLS 握手）

16. TLS 存在性，以及证书是否签发给其他主机名
17. 证书链——有效性、过期时间、签发机构、CT 日志状态、已知恶意指纹

**域名情报**（6 项检测）

18. 域名排名（在全球 Top 100 万列表中的位置）
19. TLD 信任度 / 风险度 / ICANN 状态（托管平台与建站服务上的子域名单独评估，不继承平台的声誉）
20. 通过 RDAP/WHOIS 获取域名注册时间（90 天内 = 风险；超过 1、3、5 年 = 信任逐步增加）
21. DNSSEC（DNS 响应的加密完整性）
22. Shannon 熵值评分（标记算法生成的域名）
23. 仿冒域名检测（访问量前 5,000 的网站）与组合仿冒检测（500 多个精选品牌）

**内容分析**（12 项检测）

24. 未排名或新注册域名上的登录表单
25. 支付表单（信用卡、CVV 字段）
26. 个人信息表单
27. 隐藏的 `<iframe>`（凭据窃取 / 点击劫持载体）
28. 跟踪像素（1×1 隐藏图片）
29. 页面标题中声称的品牌与托管域名对比（500 多个品牌；同形字母会先还原）
30. 表单提交至外部域名
31. 未加密 HTTP 上的密码字段
32. 脚本或 meta refresh 跳转（跳至原始 IP 或其他网站）
33. 托管商或 CDN 的警告页面（Cloudflare 钓鱼拦截页、451 下架）
34. 位于 WordPress 系统目录中的页面（被入侵网站上的钓鱼工具包）
35. 程序下载（在任何人都可上传的平台上最高只判为可疑）

**威胁情报**（4 项检测）

36. 本地威胁列表（默认 PhishTank；URLhaus、OpenPhish 需手动启用）
37. 同一单一所有者主机上的其他页面已被列入
38. Google Safe Browsing / Web Risk（需手动启用；Safe Browsing 只接收哈希前缀）
39. PhishTank API（仅在其列表未加载时使用）

</details>

![url.vet 分析器流水线](../../assets/zh/pipeline.png)

## 局限性

- **它可能出错。** 正规的新网站可能看起来可疑，非常高明的假网站也可能看起来正常。
- **“安全”不等于保证。** 它只表示 url.vet 没有发现令人担心的问题。如果有消息催促你尽快操作，或向你索要钱财或密码，仍然要小心。

## 组成部分

url.vet 由四个在 Docker 中一起运行的程序组成：

![url.vet 架构图](../../assets/zh/architecture.png)

| 部分 | 作用 |
|---|---|
| **网站**（`urlvet-web`） | 你看到的页面，使用 SvelteKit 制作 |
| **后端**（`urlvet-backend`） | 运行检查并计算评分，使用 Go 编写 |
| **Chrome**（`urlvet-chrome`） | 为页面截图。它自身无法访问互联网，加载的所有内容都要经过后端的安全过滤 |
| **缓存**（`urlvet-valkey`） | 将结果保存 24 小时，再次检查同一链接时立即返回 |

更多内容请看[工作原理](../zh/architecture.md)。

## 文档

| 我想…… | 请看 |
|---|---|
| 在自己的电脑上运行 | [安装](../zh/setup.md) |
| 放到服务器上供他人使用 | [部署](../zh/deployment.md) |
| 解决问题 | [故障排查](../zh/troubleshooting.md) |
| 修改设置 | [配置](../zh/configuration.md) |
| 设置管理员密码 | [安全](../zh/security.md) |
| 备份、查看日志 | [运维](../zh/maintenance.md) |
| 了解它如何判断 | [工作原理](../zh/architecture.md) |
| 查一个词的意思 | [词汇表](../zh/glossary.md) |
| 在自己的程序中使用 | [API 参考](../zh/api.md) |
| 添加到 Chrome | [Chrome 扩展](../zh/chrome-extension.md) |
| 了解速度或设计原因 | [性能](../zh/performance.md) · [设计决策](../zh/design-decisions.md) |
| 运行测试 | [测试](../zh/testing.md) |
| 了解许可证 | [许可证说明](../zh/licensing.md) |

交互式 API 文档（Swagger UI）：[api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html)

## 引用

如果您在学术或研究工作中使用了本项目，请引用 — 参见 [CITATION.cff](../../CITATION.cff)。

## 许可证

Copyright (C) 2021–2026 Abhishek K P

url.vet 采用双重许可：

- **社区版** — [GNU Affero General Public License v3.0](../../LICENSE)。可免费使用、修改和自托管。任何通过网络运行的修改版本必须向用户开放其源代码。
- **商业版** — 为无法遵守 AGPL-3.0 的组织（如闭源 SaaS）提供单独的商业许可证。

[许可证说明](../zh/licensing.md)用通俗的中文解释了两者的区别。

## 贡献

- 发现 Bug？→ [提交 Issue](https://github.com/urlvet/urlvet/issues)
- 有问题或想法？→ [发起讨论](https://github.com/urlvet/urlvet/discussions)
- 想帮忙？→ [贡献指南](../zh/contributing.md)。不会编程也可以

如果这个项目对您有帮助，欢迎点个 Star ⭐

<!-- translated from README.md 1b8341de958e -->
