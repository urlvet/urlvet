# url.vet 网站

<!-- languages -->

[English](../../web/website/README.md) · **中文** · [Español](../es/website.md) · [Português (Brasil)](../pt-BR/website.md) · [日本語](../ja/website.md) · [Français](../fr/website.md) · [Русский](../ru/website.md) · [Deutsch](../de/website.md) · [한국어](../ko/website.md) · [Bahasa Indonesia](../id/website.md) · [Türkçe](../tr/website.md) · [Tiếng Việt](../vi/website.md)

<!-- /languages -->

`web/website` 文件夹存放你在 [url.vet](https://url.vet) 看到的网站的代码。你粘贴一个链接，网站就会显示结论、原因和页面截图。

**只有想修改网站时才需要看本页。** 要运行 url.vet，见[安装](setup.md)。

网站自己不检查链接。它把链接发送给后端，再显示答案。它使用 SvelteKit 3、Svelte 5、Tailwind CSS 4 和 TypeScript 构建。

## 启动

最简单的方法是把所有部分一起运行。在 `urlvet` 主文件夹中：

```bash
make dev-start
```

[安装：开发](setup.md#开发)说明了需要先完成的设置。然后打开 [localhost:5173](http://localhost:5173)。修改代码后，页面会自动更新。

如果后端已经在运行，可以只启动网站。需要 [Node.js](https://nodejs.org) 24：

```bash
cd web/website
npm install
npm run dev
```

## 设置

只有一个设置，位于该文件夹中名为 `.env` 的文件里。复制 `.env.sample` 即可创建。

| 设置 | 留空时 | 作用 |
|---|---|---|
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | 后端的地址，以 `/api/v1` 结尾 |

访问者自己的浏览器会使用这个地址，所以在公开的网站上，它必须能从互联网访问。使用 Docker 时，修改后请运行 `make start`。

每位访问者都能看到以 `PUBLIC_` 开头的设置，所以绝不要在其中放密钥。

## 命令

| 命令 | 作用 |
|---|---|
| `npm run dev` | 启动用于开发的网站 |
| `npm run check` | 查找代码中的错误 |
| `npm test` | 运行测试 |
| `npm run test:ui` | 运行测试并在浏览器中显示 |
| `npm run format` | 整理格式 |
| `npm run build` | 构建最终的网站 |
| `npm run preview` | 在你的电脑上显示最终的网站 |

## 代码在哪里

```
src/
├── env.ts                 上面的设置
├── hooks.server.ts        每个页面附带的安全响应头
├── routes/                每个页面一个文件夹
│   ├── +page.svelte       首页和结果
│   ├── about/, how-it-works/, privacy/
│   ├── admin/             管理页面
│   └── og/                分享链接时显示的图片
└── lib/
    ├── api.ts             与后端通信
    ├── types.ts           描述后端发回的内容
    ├── components/        页面的组成部分
    │   ├── home/          搜索栏和首页的其他部分
    │   ├── results/       结论和反馈表单
    │   ├── sections/      结论下方的细节
    │   ├── guide/         回形针 Vetty 和导览
    │   └── admin/         管理页面的标签页
    ├── results/           计算与结果一起显示的说明
    ├── data/              常见问题、检查说明、示例、标语
    ├── admin/             为管理页面与后端通信
    ├── server/og/         绘制分享图片
    └── ui/                共用的颜色、图标和文字样式
```

它使用 [API](api.md) 的以下地址：

- `/analyze`：结果
- `/screenshot`：页面截图
- `/report`：有人反馈结果有误时
- `/admin/…`：管理页面

## 在结果中显示新内容

1. 把它加入 `src/lib/types.ts`，让代码知道后端会发送它。
2. 在 `src/lib/components/sections/` 中合适的文件里显示它。
3. 如果需要先计算，在 `src/lib/results/` 中进行，并在旁边添加以 `.test.ts` 结尾的测试文件。

## 风格

- **写得简单。** 所有人都应该看得懂，而不只是技术人员。
- **考虑深色模式。** 先写浅色，再为每个元素添加 `dark:` 版本。
- **只从网站自身加载脚本。** 浏览器会阻止来自其他地方的脚本。见[安全](security.md#面向开发者)。

## 两种构建方式

- **使用 Docker 时**，网站会变成一个现成文件的文件夹，由名为 Caddy 的小程序提供。这个版本不支持分享图片，因为它需要运行中的服务器。
- **在 url.vet 上**，它运行在名为 Vercel 的托管服务上，分享图片可以正常使用。

想把修改发给我们？见[贡献指南](contributing.md)。

<!-- translated from web/website/README.md 3d3fc0b6097a -->
