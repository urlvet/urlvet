# 为 url.vet 做贡献

<!-- languages -->

[English](../../.github/CONTRIBUTING.md) · **中文** · [Español](../es/contributing.md) · [Português (Brasil)](../pt-BR/contributing.md) · [日本語](../ja/contributing.md) · [Français](../fr/contributing.md) · [Русский](../ru/contributing.md) · [Deutsch](../de/contributing.md) · [한국어](../ko/contributing.md) · [Bahasa Indonesia](../id/contributing.md) · [Türkçe](../tr/contributing.md) · [Tiếng Việt](../vi/contributing.md)

<!-- /languages -->

感谢你愿意帮忙！你不一定要会编程。

## 可以怎样帮忙

| 你想…… | 这样做 |
|---|---|
| 告诉我们某个结果有误 | 使用结果页面上的反馈按钮，或[提交 Issue](https://github.com/urlvet/urlvet/issues) 并附上链接 |
| 报告错误 | [提交 Issue](#报告错误) |
| 提出想法或问题 | [发起讨论](https://github.com/urlvet/urlvet/discussions) |
| 把文档翻译成其他语言 | 见英文的[翻译说明](../translations.md) |
| 修正文档或翻译中的错误 | 在 GitHub 上打开该页面，点击铅笔图标并修改，GitHub 会引导你完成其余步骤 |
| 修改代码 | [按照下面的步骤](#修改代码) |
| 报告安全问题 | [私下告诉我们](security-policy.md)。请不要公开提交 Issue |

你可以用中文提交 Issue 和讨论。

## 行为准则

我们希望每个人都能在这里感到安全和受欢迎，无论年龄、性别、国籍、宗教、经验或其他任何差异。

- **请这样做：** 使用友善、包容的语言，尊重不同的观点，虚心接受建设性的批评，关注什么对项目最好。
- **不可接受：** 骚扰、侮辱或歧视性的玩笑，未经许可公开他人的私人信息，恶意挑衅或故意捣乱，不受欢迎的性关注。

如果你看到或遇到这类行为，请写信至 [hi@url.vet](mailto:hi@url.vet)，我们会保密处理。维护者可以删除违反准则的内容，并禁止严重或多次违反的人参与。

以上内容概括自英文版的[行为准则](../../.github/CODE_OF_CONDUCT.md)，它改编自 [Contributor Covenant](https://www.contributor-covenant.org/zh-cn/version/2/1/code_of_conduct/) 2.1 版。

## 报告错误

1. 先[搜索已有的 Issue](https://github.com/urlvet/urlvet/issues)，看看是否已经有人报告过。
2. 如果没有，新建一个并告诉我们：
   - 你一步步做了什么
   - 你期望什么，实际发生了什么
   - 你使用的浏览器和操作系统
   - 如果有的话，附上截图或错误信息。请先删除密码和其他私人信息

## 修改代码

### 1. 获取你自己的副本

在 [GitHub 上的 url.vet 页面](https://github.com/urlvet/urlvet)顶部点击 **Fork**。然后下载你的副本，并创建一个分支，也就是专门用于这次修改的独立工作线：

```bash
git clone https://github.com/<你的用户名>/urlvet.git
cd urlvet
git checkout -b my-change
```

### 2. 启动开发版

按照[安装：开发](setup.md#开发)操作。修改代码时它会自动更新。

各部分的位置：

| 文件夹 | 内容 |
|---|---|
| `server/` | 后端，使用 Go 编写，负责检查 |
| `web/website/` | 网站，使用 Svelte 编写 |
| `web/chrome-extension/` | Chrome 扩展 |
| `docker/` | 如何打包和启动所有部分 |
| `docs/` | 文档。英文版在最外层，其他语言各有一个文件夹，例如 `docs/zh/` |

[url.vet 的工作原理](architecture.md)解释了各部分如何配合。

### 3. 进行修改

- 每次只处理一个主题。两个小修改比一个大修改更容易审查。
- 如果改变了某项行为，请添加测试。见[测试](testing.md)。
- 如果改变了用户能注意到的内容，请更新文档，并在英文的[更新日志](../../CHANGELOG.md)中添加简短的一行。
- 不必更新其他语言的翻译。`make check-docs` 会列出需要更新的页面。
- 用任何人都能看懂的简单语言编写文档和提示信息。

### 4. 检查你的工作

```bash
make ci
```

它会整理格式并运行所有测试。使用前需要[安装一次依赖](testing.md#运行所有测试)。

### 5. 保存修改

```bash
git add <你修改的文件>
git commit -m "fix(api): correct the error for an empty link"
git push origin my-change
```

提交信息请用英文，以修改的类型开头，括号中写明涉及的部分：

| 开头 | 用于 |
|---|---|
| `feat` | 新功能 |
| `fix` | 修复错误 |
| `docs` | 文档 |
| `chore` | 日常维护，例如更新依赖库 |

提交时会再次运行 `make ci`，所以大约需要一分钟。

### 6. 提交拉取请求

*拉取请求*（pull request）是请我们把你的修改加入 url.vet。推送之后，GitHub 会显示相应的按钮。提交之前，请确认：

- [ ] `make ci` 通过
- [ ] 你已说明修改了**什么**以及**为什么**
- [ ] 其中只包含属于同一主题的修改
- [ ] 你已阅读并同意[贡献者许可协议](licensing.md#贡献者许可协议)

这份协议允许我们在 url.vet 中使用你的作品。提交拉取请求即表示你接受它。

## 版本号

url.vet 处于*测试阶段*（beta）：它可以使用，但仍可能变化。版本号有三个部分，例如 `0.4.1`：

| 变化的数字 | 含义 | 托管者需要做什么吗？ |
|---|---|---|
| 最后一个（`0.4.1` → `0.4.2`） | 修复和小改进 | 不需要 |
| 中间一个（`0.4` → `0.5`） | 较大的发布，大约每 3 到 6 个月一次。如果必须修改某个设置，可能会提前 | 也许需要，发布说明会告诉你 |
| 第一个（`1.0`） | API 和设置已稳定，我们承诺不会破坏它们 | |

`0.9` 之后是 `0.10`，而不是 `1.0`。以 `-beta.1` 或 `-rc.1` 结尾的版本用于在正式发布前试用。

### 发布版本

面向维护者。url.vet 网站始终运行最新的 `main`，不等待发布。

1. 更新[更新日志](../../CHANGELOG.md)。
2. 把 `dev` 合并到 `main`。
3. 为合并打标签：`git tag -a v0.4.0 -m "v0.4.0 (beta)"`，然后运行 `git push origin v0.4.0`。
4. 在 GitHub 上为该标签创建 Release，并标记为预发布。

## 谢谢你

每一份反馈、修复和想法，都让 url.vet 更好地保护大家的安全。

<!-- translated from .github/CONTRIBUTING.md 4437f1416030 -->
