# url.vet Chrome 扩展

<!-- languages -->

[English](../../web/chrome-extension/README.md) · **中文** · [Español](../es/chrome-extension.md) · [Português (Brasil)](../pt-BR/chrome-extension.md) · [日本語](../ja/chrome-extension.md) · [Français](../fr/chrome-extension.md) · [Русский](../ru/chrome-extension.md) · [Deutsch](../de/chrome-extension.md) · [한국어](../ko/chrome-extension.md) · [Bahasa Indonesia](../id/chrome-extension.md) · [Türkçe](../tr/chrome-extension.md) · [Tiếng Việt](../vi/chrome-extension.md)

<!-- /languages -->

这个扩展把 url.vet 加入你的浏览器。它会在你浏览时警告危险页面，也让你无需离开当前页面就能检查任何链接。

扩展的界面目前是英文的，所以下面的按钮名称保留英文，并附上中文意思。

## 它能做什么

- **警告高风险页面。** 你打开页面时，扩展会检查它，如果是“高风险”（Risky）就显示警告。你也可以选择对“可疑”（Suspicious）页面发出警告。
- **阻止你再次进入。** 如果某个页面被判定为“高风险”，而你在一小时内再次打开，会看到警告而不是页面。
- **保护密码。** 如果你在不“安全”（Safe）的页面上开始输入密码，它会先警告你。
- **替你检查链接。** 点击扩展图标可以检查当前页面，也可以粘贴一个链接或整条消息。还可以右键点击链接或选中的文字，选择 *Check this link with url.vet*（用 url.vet 检查此链接）。
- 在图标上**显示彩色圆点**：绿色、黄色或红色。黄色和红色还带有 **!** 或 **?**，所以看不清颜色也没关系。灰色表示无法检查该页面。
- **记住你信任的网站。** 在警告中点击 *Trust this site*（信任此网站），或在 Settings（设置）中添加网站，之后就不再检查它。

如果结果有误，可以在同一个窗口中反馈。

### 你的隐私

为了检查页面，扩展会把页面的地址发送给 url.vet，但不会发送页面中的其他内容。浏览时，最知名的 10,000 个网站不会被发送，除非是其中任何人都能发布内容的地方，例如 Google Sites。

安装时，Chrome 会提示它可以“读取和更改所有网站上的数据”。它需要这个权限来检查你打开的页面并显示警告。你可以在 Settings 中关闭页面警告和密码保护。

## 安装

你需要在自己的电脑上构建扩展，然后添加到 Chrome。需要 [Node.js](https://nodejs.org) 24。

**1. 构建。** 在 `urlvet` 主文件夹中运行：

```bash
cd web/chrome-extension
npm install
npm run build
```

这会创建一个名为 `dist` 的文件夹。

**2. 添加到 Chrome：**

1. 在地址栏输入 `chrome://extensions` 并按回车键。
2. 打开右上角的 **开发者模式**（Developer mode）。
3. 点击 **加载已解压的扩展程序**（Load unpacked），选择文件夹 `web/chrome-extension/dist`。

扩展现在会出现在 Chrome 中。如果看不到图标，点击地址栏旁边的拼图图标，把它固定住。

### 使用你自己的服务器

扩展默认使用 url.vet 的公共服务器。要使用自己的服务器，点击扩展图标，打开 Settings，输入地址。如果 url.vet 运行在你的电脑上，直接点击 **Use localhost**（使用本机）即可。

---

## 面向开发者

运行 `npm run watch`，修改代码后会自动重新构建。每次构建后，在 `chrome://extensions` 中点击扩展卡片上的刷新箭头，并刷新已打开的标签页。

查看错误信息：

- **来自小窗口：** 右键点击图标，选择 **审查弹出内容**（Inspect popup）。
- **来自后台：** 点击扩展卡片上的 **service worker**。

### 运行测试

```bash
npm test             # 快速测试
npm run test:e2e     # 在真实浏览器中试用每项功能
```

第二条命令需要 url.vet 正在你的电脑上运行（`make dev-up`），以及完整的 Chrome 或 Chromium。如果安装了 Playwright，会使用它自带的浏览器；否则请把 `CHROME_PATH` 设为你的浏览器路径。截图保存在 `e2e/shots/` 中。

在主文件夹中，也可以使用 `make test-extension` 和 `make test-extension-e2e`。

### 代码在哪里

| 文件或文件夹 | 作用 |
|---|---|
| `src/background.js` | 检查页面，把结果保存一小时（或直到 Chrome 关闭），阻止高风险页面，控制圆点和右键菜单 |
| `src/lists.js` | 知道哪些网站是知名网站，以及其中哪些允许任何人发布页面 |
| `src/popup.js` | 点击图标时打开的小窗口 |
| `src/blocked.js` | 代替高风险页面显示的页面 |
| `src/content/` | 在页面上显示的警告和密码保护。它与页面自身的代码隔离，页面无法修改或阻止它 |
| `src/render.js` | 显示结论、评分和原因。所有内容都以纯文本添加，有害页面无法混入代码 |
| `src/shared.js` | 设置，以及与网站共用的文字 |
| `public/` | 扩展给 Chrome 的描述、页面、图标和字体（Geist、Geist Mono 和 Instrument Serif，采用 OFL 许可证） |

知名网站列表来自服务器的 `/api/v1/lists/known-sites`。

<!-- translated from web/chrome-extension/README.md a3df165a4b10 -->
