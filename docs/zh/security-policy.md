# 安全政策

<!-- languages -->

[English](../../.github/SECURITY.md) · **中文** · [Español](../es/security-policy.md) · [Português (Brasil)](../pt-BR/security-policy.md) · [日本語](../ja/security-policy.md) · [Français](../fr/security-policy.md) · [Русский](../ru/security-policy.md) · [Deutsch](../de/security-policy.md) · [한국어](../ko/security-policy.md) · [Bahasa Indonesia](../id/security-policy.md) · [Türkçe](../tr/security-policy.md) · [Tiếng Việt](../vi/security-policy.md)

<!-- /languages -->

安全问题是指 url.vet 中可能被人利用来造成伤害的错误，例如读取私人信息或控制服务器。如果你发现了，感谢你告诉我们。

## 报告漏洞

**请私下告诉我们，不要公开提交 Issue 或拉取请求**，因为别人可能在修复之前利用这个问题。

- **最好的方式：** [在 GitHub 上报告](https://github.com/urlvet/urlvet/security/advisories/new)。只有 url.vet 的维护者能看到。
- **或发送电子邮件**至 [hi@url.vet](mailto:hi@url.vet)，主题中写上 “Security”。如果 3 天内没有收到回复，请查看垃圾邮件文件夹，然后再写一次或改用 GitHub。

请告诉我们：

- 问题是什么，别人能用它做什么
- 如何一步步重现，最好附上例子
- 你测试的是哪个版本，如何运行（使用 Docker、位于 Cloudflare 后面等）

## 接下来会怎样

1. **3 天内**，我们会回复确认收到。
2. 我们亲自验证，并告诉你结果。
3. 我们修复问题，并随时告知进展。目标是在确认问题后 30 天内发布修复。
4. 我们发布[安全公告](https://github.com/urlvet/urlvet/security/advisories)，公开说明问题；如果足够严重，还会申请正式编号（CVE）。除非你不愿意，我们会署名感谢你。

在公告发布之前，请不要公开细节。之后欢迎你撰文介绍。

## 哪些算安全问题

**算：** 后端、网站、Chrome 扩展，以及本仓库中的 Docker 文件。

**不算：**

- 网站有意公开的设置，例如 `/_app/env.js` 中的 `PUBLIC_*` 值
- 只有在 url.vet 设置错误时才会出现的问题，除非是我们自己的文档让你这样设置的
- 用大量流量冲击网站
- 自动扫描工具的报告，且没有真正有效的例子

## 如果你运行自己的版本

- 保持[最新版本](deployment.md#6-更新)。请使用 `main` 分支的最新版本。
- 在前面放置 Caddy 等代理，不要向互联网开放 `8080`、`3000`、`6379` 或 `9222` 端口。方法见[部署](deployment.md)。
- 如果 Cloudflare 或其他服务直接连接后端，你还需要[一个设置](configuration.md#客户端-ip-与请求限制)。
- 如果使用 `TRUSTED_PLATFORM`，请确保只有该平台能够访问后端，例如用防火墙只允许它的 IP 地址段。

<!-- translated from .github/SECURITY.md 9b18a62bbfa2 -->
