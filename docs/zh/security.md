# 安全

<!-- languages -->

[English](../security.md) · **中文** · [Español](../es/security.md) · [Português (Brasil)](../pt-BR/security.md) · [日本語](../ja/security.md) · [Français](../fr/security.md) · [Русский](../ru/security.md) · [Deutsch](../de/security.md) · [한국어](../ko/security.md) · [Bahasa Indonesia](../id/security.md) · [Türkçe](../tr/security.md) · [Tiếng Việt](../vi/security.md)

<!-- /languages -->

本页介绍两件事：如何设置管理员密码，以及 url.vet 如何防止危险链接损害你的服务器。

发现了安全问题？请[私下报告](security-policy.md)。

## 管理员登录

管理页面（你网站上的 `/admin`）显示最近的检查、错误和用户反馈。它由一个你自己选择的密码保护。

url.vet 从不保存密码本身，只保存它的*哈希*：一种经过加密处理的形式，可以用来核对密码，但无法还原成密码。即使有人看到哈希，也得不到你的密码。

### 设置密码

**第 1 步：把密码变成哈希**

选择一个长密码，四个或更多随机单词就很好。然后从下面两种方法中选一种，得到的哈希是一样的。

| | 适合 |
|---|---|
| [方法 A：使用网站](#方法-a使用网站) | 最简单，不需要命令 |
| [方法 B：使用终端](#方法-b使用终端) | 最私密，密码不会离开你的电脑。适用于 Mac、Linux 和 WSL |

#### 方法 A：使用网站

> **请使用一个没有在其他地方用过的新密码。** 你是在一个不由 url.vet 运营的网站上输入它。对于公开的服务器，我们推荐方法 B。

1. 打开 [argon2.online](https://argon2.online)。
2. 填写表单（网站是英文的，按下表对应填写）：

   | 栏目 | 填什么 |
   |---|---|
   | Plain Text Input（明文） | 你的密码 |
   | Salt（盐） | 大约 16 个随机字母和数字，不需要记住 |
   | Parallelism Factor（并行度） | `4` |
   | Memory Cost（内存开销） | `65536` |
   | Iterations（迭代次数） | `3` |
   | Hash Length（哈希长度） | `32` |

3. 如果可以选择类型，请选 **Argon2id**。
4. 生成哈希，复制 **Encoded Form**（编码形式）。它必须以 `$argon2id$` 开头。如果以 `$argon2i$` 或 `$argon2d$` 开头，请把类型改为 Argon2id 再试一次。

然后直接看第 2 步。

#### 方法 B：使用终端

逐条运行以下命令：

```bash
read -rs PW
```

输入你的密码并按回车键。输入时屏幕上不会显示任何内容，这是正常的。

```bash
printf %s "$PW" | docker run --rm -i alpine sh -c \
  'apk add -q argon2 && argon2 "$(head -c 16 /dev/urandom | base64)" -id -t 3 -m 16 -p 4 -l 32 -e'
```

它会输出哈希，也就是以 `$argon2id$` 开头的一长行。复制整行，然后让终端忘掉你的密码：

```bash
unset PW
```

**第 2 步：保存哈希**

打开 `server/.env`，找到 `ADMIN_PASSWORD_HASH`，把哈希粘贴到单引号之间：

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

请保留单引号。没有它们，哈希会丢失一部分，密码就无法使用。

**第 3 步：确认已有签名密钥**

在同一个文件中，`ADMIN_JWT_SECRET` 必须有值。如果你按照[安装指南](setup.md#第-3-步填写两个密钥)操作过，它已经有了。如果没有，运行 `openssl rand -hex 32`，把结果粘贴到 `=` 后面。

url.vet 用这个密钥在你登录后识别你。以后如果修改它，所有人都会被退出登录。

**第 4 步：用新设置重新启动**

```bash
make start
```

在 Windows 上，请使用 [Windows 命令](setup.md#在-windows-上运行)。开发版请使用 `make dev-restart`。

### 登录

打开你网站上的 `/admin`，输入密码。登录状态会保持 24 小时，或直到你关闭标签页。

一分钟内尝试 5 次后，必须等到这一分钟结束。这会减慢别人猜密码的速度，但不能完全阻止，所以长密码仍然很重要。

## SSRF 防护

**危险在哪里。** url.vet 会打开陌生人发来的链接。有人可能发送一个指向你网络*内部*的链接，例如路由器的设置页面，试图让 url.vet 显示不该公开的内容。这种手法叫*服务器端请求伪造*，简称 SSRF。

**如何防护。** url.vet 只连接公共互联网上的地址，共有三层保护：

1. **每个连接都要检查。** 后端在连接任何地方之前，先查出地址，如果是私有地址就拒绝。然后它连接的正是检查过的那个地址，所以地址不可能在中途被调换。
2. **Chrome 也要检查。** 页面截图由真正的 Chrome 浏览器完成，而页面打开后可能尝试加载其他地址。Chrome 的所有流量都要经过后端的过滤器，执行同样的规则。
3. **Chrome 被隔离。** 它运行在自己的私有 Docker 网络中，除了通过过滤器，无法访问互联网、缓存或你的其他服务。

## 网站的保护

网站会告诉浏览器两条额外的规则：

- **其他网站不能把 url.vet 嵌入自己的页面。** 否则，有人可以把管理页面藏在自己的网页下面，诱骗你点击。
- **只能运行网站自己的脚本。** 即使有人设法把代码混入页面，浏览器也会拒绝运行。

## 面向开发者

- 检查函数是 `server/internal/service/checks/safedial.go` 中的 `SafeDialContext`。如果新代码要连接的地址来自链接或其他服务器的回答，必须使用 `SafeDialContext` 或 `NewSafeHTTPClient`。
- Chrome 的过滤器在 `server/internal/service/screenshot/proxy.go` 中。它会选择一个空闲端口，只接受来自 Chrome 的连接。
- 如果你自己运行 Chrome，启动时请加上 `--force-webrtc-ip-handling-policy=disable_non_proxied_udp`，防止其中一种流量（WebRTC）绕过过滤器。
- `CHROME_URL` 必须直接指向 Chrome，不能经过 NAT 或负载均衡器，因为 Chrome 需要能反向连接后端。如果连不上，截图会失败，但绝不会改用未经过滤的连接。
- 网站的安全响应头在 `web/website/src/hooks.server.ts` 中，Docker 版本在 `docker/prod/Caddyfile` 中，两处要保持一致。脚本规则（CSP）在 `web/website/vite.config.ts` 中。如果网站要从其他地方加载脚本，必须在那里添加该地址。

<!-- translated from docs/security.md da409a38b55e -->
