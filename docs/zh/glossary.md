# 词汇表

<!-- languages -->

[English](../glossary.md) · **中文** · [Español](../es/glossary.md) · [Português (Brasil)](../pt-BR/glossary.md) · [日本語](../ja/glossary.md) · [Français](../fr/glossary.md) · [Русский](../ru/glossary.md) · [Deutsch](../de/glossary.md) · [한국어](../ko/glossary.md) · [Bahasa Indonesia](../id/glossary.md) · [Türkçe](../tr/glossary.md) · [Tiếng Việt](../vi/glossary.md)

<!-- /languages -->

用简短、通俗的话解释 url.vet 及其文档中使用的词。英文术语按字母顺序排列，方便你对照网站上的英文。

## A

**Admin page（管理页面）**：位于 `/admin` 的私密页面，url.vet 的运营者可以在这里查看最近的检查、错误和反馈。需要密码。

**AGPL-3.0**：url.vet 的许可证。你可以免费使用、修改和分享 url.vet。如果你把修改后的版本作为服务提供给别人，就必须向他们公开你的修改。

**Analyzer（分析器）**：url.vet 中对链接运行所有检查并收集结果的部分。

**API**：一个程序使用另一个程序的方式。url.vet 网站通过 url.vet 的 API 检查链接，你自己的程序也可以。见 [API 参考](api.md)。

## B

**Backend（后端）**：url.vet 在服务器上运行、负责实际工作的部分。你不会直接看到它。

**Brand mismatch（品牌不符）**：页面标题提到某家公司，但域名不属于它。例如，`my-shop-site.com` 上标题为 “PayPal Login” 的页面。

## C

**Cache（缓存）**：短期记忆。url.vet 把完成的结果保存 24 小时，再次检查同一链接时立即返回。*缓存命中*（cache hit）表示结果已经存在；*缓存未命中*（cache miss）表示 url.vet 需要重新检查。

**Caddy**：接待网站访问者并提供安全 `https://` 连接的程序。

**Certificate（证书，TLS 或 SSL 证书）**：网站的数字身份证，浏览器中的小锁图标就来自它。有证书并不能证明网站诚实，因为骗子也能获得证书。

**Certificate Transparency（证书透明度，CT 日志）**：所有证书的公开记录。不在其中的证书有些不寻常。

**Combo-squatting（组合仿冒）**：在品牌名称上加词，让假域名看起来像真的，例如 `paypal-login.com`。url.vet 会查找以这种方式使用的 500 多个品牌名称。

**Container（容器）**：装有一个程序及其所需一切的密封盒子。url.vet 在四个容器中运行。见 *Docker*。

**CORS**：浏览器的一条规则，决定哪些网站可以使用某个 API。如果你自己的网站没有被允许，它的检查会失败。见[相关设置](configuration.md#常规)。

## D

**DNS**：互联网的电话簿。它把 `example.com` 这样的名称变成电脑使用的数字。

**DNSSEC**：DNS 记录上的数字签名，证明没有人改动过。有它是好的迹象；没有也不说明什么，因为大多数正规网站都没有。

**Docker**：在容器中运行其他程序的免费程序，省去你逐个安装的麻烦。

**Domain（域名）**：网站的名称，例如 `example.com`。

**Domain age（域名年龄）**：域名注册了多久。钓鱼网站通常只有几天或几周。不到 90 天是危险迹象，超过一年是好的迹象。

## E

**Endpoint（端点）**：API 中完成一项任务的一个网址。`/api/v1/analyze` 用来检查链接。

**Entropy（熵）**：一段文字看起来有多随机。`xq2k9f.net` 看起来比 `sunflower.net` 更随机。犯罪分子常让电脑编造域名。

**Environment variable（环境变量）**：设置的另一种说法。url.vet 从名为 `.env` 的文件中读取它们。见[配置](configuration.md)。

**eTLD+1**：见 *Registrable domain*。

## F

**False positive（误报）**：虚惊一场。正规网站被 url.vet 标为“可疑”或“高风险”，常常是因为网站很新。

**Final URL（最终 URL）**：经过所有重定向后到达的地址。

**Firewall（防火墙）**：决定哪些连接可以到达电脑的守卫。

## G

**Goroutine**：用 Go 编写的程序中的小任务，可以同时运行很多个。url.vet 为 21 项检查各用一个。

## H

**Hash（哈希）**：文字经过加密处理的形式。同样的文字总是得到同样的哈希，但无法从哈希还原文字。url.vet 保存的是管理员密码的哈希，而不是密码本身。

**Headless Chrome（无头 Chrome）**：没有窗口的 Chrome 浏览器。url.vet 用它为页面截图，这样你不必自己打开页面。

**Homograph attack（同形字攻击）**：用看起来一样的字母伪造名称。在 `аpple.com` 中，第一个字母是俄文的 `а`，所以它是另一个网站。

**Hosting platform（托管平台）**：任何人都能放置网站的服务，例如 GitHub Pages、Vercel 或 Weebly。其中每个网站都有自己的名称，例如 `someone.github.io`。url.vet 会单独评判它，不借用平台的好名声。

**HSTS**：网站告诉浏览器始终使用安全连接的方式。有它是一个小小的好迹象。

## I

**iframe（内嵌框架）**：显示在另一个页面中的页面。*隐藏*的 iframe 可能在你不知情时窃取点击或加载有害内容。

**IP address（IP 地址）**：互联网上标识一个连接的数字，例如 `93.184.216.34`。正规网站使用名称，所以只有数字的链接是危险迹象。

## L

**Localhost（本机）**：意思是“这台电脑”。`http://localhost:3000` 打开的是运行在你正在使用的电脑上的网站，别人无法打开。

**Logs（日志）**：程序运行时写下的消息，帮助你找出哪里出了问题。

**LRU（最近最少使用）**：缓存已满时的规则：最久没有使用的内容最先被删除。

## M

**Middleware（中间件）**：在每个请求之前或之后运行的代码，例如统计请求次数或检查密码。

**MX record（MX 记录）**：说明域名在哪里接收电子邮件。没有它的域名无法收信，这对真正的公司来说有些不寻常。

## N

**Normalize（规范化）**：整理链接，让同一个地址始终用同样的方式书写。`Example.com` 会变成 `https://example.com`。

**NS record（NS 记录）**：说明哪些服务器保存着域名的 DNS 记录。如果没有它，说明域名损坏、过期或没有使用。

## O

**OpenPhish**：一份钓鱼链接列表。免费版仅限个人或学术研究，所以除非你启用，否则是关闭的。

## P

**Phishing（钓鱼）**：骗人交出密码、银行卡号或其他私人信息，通常通过假网站进行。

**PhishTank**：由志愿者举报和核实的公开钓鱼链接列表。url.vet 每 6 小时下载一次。

**Port（端口）**：电脑上带编号的门。每个程序使用自己的门。url.vet 的网站使用 3000，后端使用 8080。

**Proxy（代理）**：站在访问者和服务器之间传递消息的程序。像 Caddy 这样的*反向代理*是网站的大门。

**Punycode**：只用普通字母书写含有 `ü` 等字母（以及中文）的名称的方式。`münchen.de` 会变成 `xn--mnchen-3ya.de`。它很有用，但也可能隐藏假名称。

## R

**Rank（排名）**：网站有多受欢迎，来自 Tranco 的访问量最高的一百万个网站列表。

**Rate limit（请求限制）**：一位访问者在一定时间内可以发送多少请求。在 url.vet 中是每分钟 20 个。

**RDAP**：查询域名注册时间和注册公司的现代方式。如果域名没有 RDAP 记录，url.vet 会使用 *WHOIS*。

**Reason（原因）**：结果中的一句话，解释 url.vet 发现的一件事。可以是好的、坏的或中性的。

**Redirect（重定向）**：一个地址把你送到另一个地址。*重定向链*是途经各站的列表。

**Registrable domain（可注册域名）**：地址中由某人注册并拥有的部分。在 `mail.google.co.uk` 中是 `google.co.uk`。开发者也称之为 *eTLD+1*。

**Repository（仓库，repo）**：存放项目代码及其历史的文件夹。

**Risk score（风险分）**：所有危险迹象的总和，0 到 100。

**Risky（高风险）**：url.vet 最严重的结论。见 *Verdict*。

## S

**Safe（安全）**：url.vet 最好的结论。见 *Verdict*。

**Safe Browsing**：Google 的危险网站列表。填写免费密钥后，url.vet 就可以使用它，仅限非商业用途。Google 只收到链接加密后的一小段，而不是链接本身。Google 要求在显示其答案的地方注明 “Advisory provided by Google”。

**Score（评分）**：0 到 100 的数字，越高越安全。见[计算方式](architecture.md#评分方式)。

**Self-hosting（自托管）**：在自己的电脑或服务器上运行某项服务的副本。

**Short link（短链接）**：把你送到更长地址的短地址，例如 `bit.ly/abc`。你看不出它通向哪里，所以 url.vet 会追踪它并检查真正的页面。

**Signal（迹象）**：url.vet 查看的一件事，例如“这个域名只有 3 天”。共有 39 种。

**SSRF（服务器端请求伪造）**：诱骗服务器打开自己网络内部的私有地址。[url.vet 如何防范](security.md#ssrf-防护)。

**Subdomain（子域名）**：域名前面的名称。在 `mail.example.com` 中是 `mail`。

**Suspicious（可疑）**：介于“安全”和“高风险”之间的结论。见 *Verdict*。

## T

**Task（任务）**：代码中对 21 项检查之一的称呼。

**Threat list（威胁列表，威胁情报源）**：已被举报为危险的链接列表。

**TLD（顶级域名）**：域名的后缀，例如 `.com` 或 `.org`。有些后缀，例如 `.gov`，只发给特定机构，所以值得信任。另一些很便宜，受到骗子青睐。

**TLS**：让连接保持私密的技术，也就是 `https` 中的 “s”。

**Token（令牌）**：临时通行证。以管理员身份登录后，你会得到一个有效期 24 小时的令牌。

**Trust score（信任分）**：所有好的迹象的总和，0 到 100。

**Typosquatting（误植仿冒）**：注册著名名称的错误拼写，例如 `paypa1.com`，希望没人注意到。

## U

**URL**：网址，例如 `https://example.com/page`。日常语言中就是“链接”。

**URL shortener（短链接服务）**：生成短链接的服务。url.vet 认识 2,000 多个。

**URLhaus**：传播有害程序的链接列表。非营利用途的密钥是免费的。

## V

**Valkey**：url.vet 用作缓存的程序，用法与 Redis 相同。

**Verdict（结论）**：url.vet 对链接的回答：

| 评分 | 网站上显示 | 意思 |
|---|---|---|
| 65 到 100 | **Safe** | 安全 |
| 30 到 64 | **Suspicious** | 可疑 |
| 0 到 29 | **Risky** | 高风险 |

**Volume（卷）**：由 Docker 管理的存储空间。替换容器时，其中的内容会保留。

## W

**Web Risk**：Google 面向企业的危险网站列表，需要结算账号。与 Safe Browsing 不同，Google 会收到完整的链接。

**WHOIS**：查询域名注册时间的旧方式。见 *RDAP*。

<!-- translated from docs/glossary.md b9f4b4cd9c8a -->
