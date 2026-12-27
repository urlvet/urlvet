# url.vet website

<!-- languages -->

**English** · [中文](../../docs/zh/website.md) · [Español](../../docs/es/website.md) · [Português (Brasil)](../../docs/pt-BR/website.md) · [日本語](../../docs/ja/website.md) · [Français](../../docs/fr/website.md) · [Русский](../../docs/ru/website.md) · [Deutsch](../../docs/de/website.md) · [한국어](../../docs/ko/website.md) · [Bahasa Indonesia](../../docs/id/website.md) · [Türkçe](../../docs/tr/website.md) · [Tiếng Việt](../../docs/vi/website.md)

<!-- /languages -->

This folder holds the code of the website you see at [url.vet](https://url.vet). You paste a link, and the website shows the verdict, the reasons and a picture of the page.

**You only need this page if you want to change the website.** To run url.vet, see [Setup](../../docs/setup.md).

The website doesn't check links itself. It sends them to the backend and shows the answer. It's built with SvelteKit 3, Svelte 5, Tailwind CSS 4 and TypeScript.

## Start it

The easy way is to run everything together. From the main `urlvet` folder:

```bash
make dev-start
```

[Setup: Develop](../../docs/setup.md#develop) explains the settings you need first. Then open [localhost:5173](http://localhost:5173). The page updates by itself when you edit the code.

If the backend is already running, you can start only the website. You need [Node.js](https://nodejs.org) 24:

```bash
cd web/website
npm install
npm run dev
```

## Settings

There's one setting, in a file called `.env` in this folder. Copy `.env.sample` to create it.

| Setting           | If you leave it out            | What it does                               |
| ----------------- | ------------------------------ | ------------------------------------------ |
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | The backend's address, ending in `/api/v1` |

The visitor's own browser uses this address, so on a public website it must work from the internet. With Docker, run `make start` after changing it.

Every visitor can see settings that start with `PUBLIC_`, so never put a secret in one.

## Commands

| Command           | What it does                                 |
| ----------------- | -------------------------------------------- |
| `npm run dev`     | Starts the website for development           |
| `npm run check`   | Looks for mistakes in the code               |
| `npm test`        | Runs the tests                               |
| `npm run test:ui` | Runs the tests and shows them in the browser |
| `npm run format`  | Tidies up the formatting                     |
| `npm run build`   | Builds the finished website                  |
| `npm run preview` | Shows the finished website on your computer  |

## Where things are

```
src/
├── env.ts                 the setting above
├── hooks.server.ts        the security headers sent with every page
├── routes/                one folder for each page
│   ├── +page.svelte       the home page and the results
│   ├── about/, how-it-works/, privacy/
│   ├── admin/             the admin page
│   └── og/                the pictures shown when someone shares a link
└── lib/
    ├── api.ts             talks to the backend
    ├── types.ts           describes what the backend sends back
    ├── components/        the building blocks of the pages
    │   ├── home/          the search bar and the rest of the home page
    │   ├── results/       the verdict and the report form
    │   ├── sections/      the details below the verdict
    │   ├── guide/         Vetty, the paperclip, and the tour
    │   └── admin/         the tabs of the admin page
    ├── results/           works out the notes shown with a result
    ├── data/              the FAQ, check descriptions, examples, taglines
    ├── admin/             talks to the backend for the admin page
    ├── server/og/         draws the share pictures
    └── ui/                shared colours, icons and text styles
```

It uses these addresses of the [API](../../docs/api.md):

- `/analyze` for the result
- `/screenshot` for the picture of the page
- `/report` when someone reports a wrong result
- `/admin/…` for the admin page

## Show something new in the results

1. Add it to `src/lib/types.ts`, so the code knows the backend sends it.
2. Show it in the right file in `src/lib/components/sections/`.
3. If something has to be worked out first, do that in `src/lib/results/` and add a test next to it, in a file ending in `.test.ts`.

## Style

- **Write simply.** Everyone should understand the text, not only technical people.
- **Think of dark mode.** Write the light colours first, then add a `dark:` version to each element.
- **Load scripts only from the website itself.** Browsers block any others. See [Security](../../docs/security.md#for-developers).

## Two ways to build it

- **With Docker**, the website becomes a folder of ready-made files, which a small program called Caddy serves. Share pictures don't work in this version, because they need a running server.
- **On url.vet**, it runs on a hosting service called Vercel, where share pictures do work.

Want to send us your change? See [Contributing](../../.github/CONTRIBUTING.md).
