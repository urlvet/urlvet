# url.vet for Chrome

<!-- languages -->

**English** · [中文](../../docs/zh/chrome-extension.md) · [Español](../../docs/es/chrome-extension.md) · [Português (Brasil)](../../docs/pt-BR/chrome-extension.md) · [日本語](../../docs/ja/chrome-extension.md) · [Français](../../docs/fr/chrome-extension.md) · [Русский](../../docs/ru/chrome-extension.md) · [Deutsch](../../docs/de/chrome-extension.md) · [한국어](../../docs/ko/chrome-extension.md) · [Bahasa Indonesia](../../docs/id/chrome-extension.md) · [Türkçe](../../docs/tr/chrome-extension.md) · [Tiếng Việt](../../docs/vi/chrome-extension.md)

<!-- /languages -->

This extension adds url.vet to your browser. It warns you about dangerous pages while you browse, and lets you check any link without leaving the page.

## What it does

- **Warns you about risky pages.** When you open a page, the extension checks it and shows a warning if it's Risky. You can choose to be warned about Suspicious pages too.
- **Stops you from going back.** If a page was found to be Risky and you open it again within an hour, you see a warning instead of the page.
- **Guards your passwords.** If you start typing a password on a page that isn't Safe, it warns you first.
- **Checks links for you.** Click the extension's icon to check the page you're on, or paste a link or a whole message. You can also right-click a link or selected text and choose *Check this link with url.vet*.
- **Shows a coloured dot** on its icon: green, yellow or red. Yellow and red also have a **!** or **?**, so you don't need to see the colours. Grey means the page couldn't be checked.
- **Remembers sites you trust.** Click *Trust this site* on a warning, or add a site in Settings, and it won't be checked again.

If a result is wrong, you can report it from the same window.

### Your privacy

To check a page, the extension sends its address to url.vet, but nothing else from the page. The 10,000 best-known websites aren't sent while you browse, except places on them where anyone can publish, such as Google Sites.

When you install it, Chrome says that it can "read and change data on all websites". It needs this to check the pages you open and show warnings on them. You can turn off the page warnings and the password guard in Settings.

## Install it

You build the extension on your computer and then add it to Chrome. You need [Node.js](https://nodejs.org) 24.

**1. Build it.** From the main `urlvet` folder:

```bash
cd web/chrome-extension
npm install
npm run build
```

This creates a folder called `dist`.

**2. Add it to Chrome:**

1. Type `chrome://extensions` in the address bar and press Enter.
2. Turn on **Developer mode**, in the top right corner.
3. Click **Load unpacked** and choose the folder `web/chrome-extension/dist`.

The extension now appears in Chrome. If you don't see its icon, click the puzzle piece next to the address bar and pin it.

### Use your own server

The extension uses url.vet's public server. To use your own, click its icon, open Settings and enter the address. If url.vet is running on your computer, just click **Use localhost**.

---

## For developers

Run `npm run watch` to rebuild when you edit the code. After each build, click the reload arrow on the extension's card in `chrome://extensions`, and refresh your open tabs.

To see error messages:

- **From the small window:** right-click the icon and choose **Inspect popup**.
- **From the background:** click **service worker** on the extension's card.

### Tests

```bash
npm test             # quick tests
npm run test:e2e     # tries every feature in a real browser
```

The second one needs url.vet running on your computer (`make dev-up`) and a full Chrome or Chromium. It uses the one from Playwright if that's installed; otherwise, set `CHROME_PATH` to yours. It saves pictures in `e2e/shots/`.

From the main folder, you can also use `make test-extension` and `make test-extension-e2e`.

### Where things are

| File or folder | What it does |
|---|---|
| `src/background.js` | Checks pages, remembers results for an hour (or until Chrome closes), blocks risky pages, and controls the dot and the right-click menu |
| `src/lists.js` | Knows which sites are well known, and which of those let anyone publish pages |
| `src/popup.js` | The small window that opens when you click the icon |
| `src/blocked.js` | The page shown instead of a risky one |
| `src/content/` | The warning shown on a page, and the password guard. It's kept apart from the page's own code, so the page can't change or block it |
| `src/render.js` | Shows the verdict, score and reasons. It adds everything as plain text, so a harmful page can't sneak code in |
| `src/shared.js` | Settings, plus wording shared with the website |
| `public/` | The extension's description for Chrome, its pages, icons and fonts (Geist, Geist Mono and Instrument Serif, under the OFL licence) |

The list of well-known sites comes from the server, at `/api/v1/lists/known-sites`.
