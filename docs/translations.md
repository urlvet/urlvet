# Translations

This page is for people who translate url.vet's documentation, or who change the English pages. It explains where translations go and how to add a new language.

## The one rule

**A translation has to stand on its own.** Someone who reads only that language must be able to set up, use and understand url.vet without opening an English page. So every language has every page, and its links stay inside the same language.

Three things exist only in English: the legal texts, the changelog and the text on url.vet itself. Translations may link to the first two, but must explain what the reader needs to know. For the third, write the English button name and its meaning, such as *Trust this site*（信任此网站）.

## Where things go

English is the original. Each other language has a two-letter code, such as `zh` for Chinese. For Brazilian Portuguese or Traditional Chinese, use a longer one: `pt-BR`, `zh-TW`.

| What | English | Chinese |
|---|---|---|
| The project's front page | `README.md` | `docs/readme/README.zh.md` |
| The docs | `docs/` | `docs/zh/`, with the same file names |
| Contributing | `.github/CONTRIBUTING.md` | `docs/zh/contributing.md` |
| Security policy | `.github/SECURITY.md` | `docs/zh/security-policy.md` |
| Website | `web/website/README.md` | `docs/zh/website.md` |
| Chrome extension | `web/chrome-extension/README.md` | `docs/zh/chrome-extension.md` |
| Licences, explained simply | `COMMERCIAL.md`, `.github/CLA.md` | `docs/zh/licensing.md` |
| Diagrams | `assets/` | `assets/zh/` |

This page is only in English, because it's about working from the English pages.

## Add a language

You need [Node.js](https://nodejs.org) 24. The example adds Italian (`it`).

1. Open `scripts/check-docs.mjs` and add the language to the list near the top, using its own name:

   ```js
   const LANGUAGES = {
     zh: '中文',
     // …
     it: 'Italiano',
   };
   ```

2. See which pages it needs:

   ```bash
   make check-docs
   ```

3. Translate each page into the file named in the list. For `docs/readme/README.it.md`, keep the `<!-- languages -->` lines from `README.md`: that's where the language links go.
4. Translate the diagrams. Open `assets/architecture.excalidraw` and `assets/pipeline.excalidraw` at [excalidraw.com](https://excalidraw.com), change the text, and save each one in `assets/it/` as both `.excalidraw` and PNG. Use dark mode, with background, at 2x size. Look at the PNG afterwards: missing letters show up as empty boxes.
5. Add the language links to every page, and record which version of the English you translated:

   ```bash
   node scripts/check-docs.mjs --fix
   node scripts/check-docs.mjs --done it
   ```

6. Run `make check-docs` again. It should say `Docs OK`.

## Tips for translating

- **Write simply.** Use the words you'd use with a friend who isn't technical. Don't translate word for word.
- **Leave commands, settings, file names and addresses as they are.** Do translate comments in commands.
- **Keep the verdict names findable.** The website says *Safe*, *Suspicious* and *Risky*, so show the English word next to yours at least once on a page.
- **Links to a heading use the translated heading.** `#backup-and-restore` becomes `#备份与恢复`. `make check-docs` finds the ones you miss.

## When an English page changes

`make check-docs` lists the translations that are now out of date. It's a reminder, not an error, so you can change the English without knowing every language.

After updating the translation, run `node scripts/check-docs.mjs --done zh`. This marks **every** page in that language as up to date, so update all the pages in the list first.
