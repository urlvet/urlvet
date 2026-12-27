# Contributing to url.vet

<!-- languages -->

**English** · [中文](../docs/zh/contributing.md) · [Español](../docs/es/contributing.md) · [Português (Brasil)](../docs/pt-BR/contributing.md) · [日本語](../docs/ja/contributing.md) · [Français](../docs/fr/contributing.md) · [Русский](../docs/ru/contributing.md) · [Deutsch](../docs/de/contributing.md) · [한국어](../docs/ko/contributing.md) · [Bahasa Indonesia](../docs/id/contributing.md) · [Türkçe](../docs/tr/contributing.md) · [Tiếng Việt](../docs/vi/contributing.md)

<!-- /languages -->

Thank you for wanting to help! You don't have to be a programmer.

## Ways to help

| You want to… | Do this |
|---|---|
| Tell us a result is wrong | Use the report button on the result page, or [open an issue](https://github.com/urlvet/urlvet/issues) with the link |
| Report a bug | [Open an issue](#report-a-bug) |
| Suggest an idea or ask a question | [Start a discussion](https://github.com/urlvet/urlvet/discussions) |
| Translate the docs | Follow the [translation guide](../docs/translations.md) |
| Fix a mistake in the docs | Open the page on GitHub, click the pencil icon and make your change. GitHub guides you through the rest |
| Change the code | [Follow the steps below](#change-the-code) |
| Report a security problem | [Tell us privately](SECURITY.md). Please don't open a public issue |

Everyone taking part follows our [Code of Conduct](CODE_OF_CONDUCT.md).

## Report a bug

1. [Search the issues](https://github.com/urlvet/urlvet/issues) to see if someone has already reported it.
2. If not, open a new one and tell us:
   - what you did, step by step
   - what you expected, and what happened instead
   - which browser and operating system you use
   - a screenshot or the error message, if you have one. Remove passwords and other private details first

## Change the code

### 1. Get your own copy

Click **Fork** at the top of the [url.vet page on GitHub](https://github.com/urlvet/urlvet). Then download your fork and make a branch, a separate line of work for your change:

```bash
git clone https://github.com/<your-username>/urlvet.git
cd urlvet
git checkout -b my-change
```

### 2. Start the development version

Follow [Setup: Develop](../docs/setup.md#develop). It updates by itself as you edit.

Where things are:

| Folder | What's in it |
|---|---|
| `server/` | The backend, written in Go. It does the checking |
| `web/website/` | The website, written in Svelte |
| `web/chrome-extension/` | The Chrome extension |
| `docker/` | How everything is packaged and started |
| `docs/` | The documentation, with a folder for each other language |

[How url.vet works](../docs/architecture.md) explains how the parts fit together.

### 3. Make your change

- Keep it to one topic. Two small changes are easier to review than one big one.
- If you change how something behaves, add a test. See [Testing](../docs/testing.md).
- If you change something users notice, update the docs and add one short line to the [changelog](../CHANGELOG.md).
- You don't have to update the translations. `make check-docs` lists the ones that need it.
- Write docs and messages in simple English that anyone can follow.

### 4. Check your work

```bash
make ci
```

This tidies the formatting and runs all the tests. It needs [a one-time install](../docs/testing.md#run-all-the-tests) first.

### 5. Save it

```bash
git add <the files you changed>
git commit -m "fix(api): correct the error for an empty link"
git push origin my-change
```

Start the message with the kind of change and, in brackets, the part it touches:

| Start with | For |
|---|---|
| `feat` | Something new |
| `fix` | A bug fix |
| `docs` | Documentation |
| `chore` | Maintenance, such as updating a library |

`make ci` runs again when you commit, so it takes about a minute.

### 6. Open a pull request

A *pull request* asks us to add your change to url.vet. GitHub shows a button for it after you push. Before you open it, check that:

- [ ] `make ci` passes
- [ ] you've explained **what** you changed and **why**
- [ ] it contains only changes that belong together
- [ ] you've read and agree to the [Contributor License Agreement](CLA.md)

The agreement gives us permission to use your work in url.vet. By opening a pull request, you confirm that you accept it.

## Versioning

url.vet is in *beta*: it works, but things can still change. Version numbers have three parts, such as `0.4.1`:

| Number that changes | What it means | Do people who host it need to do anything? |
|---|---|---|
| The last (`0.4.1` → `0.4.2`) | Fixes and small improvements | No |
| The middle (`0.4` → `0.5`) | A bigger release, about every 3 to 6 months. It can come sooner if a setting has to change | Maybe. The release notes say what |
| The first (`1.0`) | The API and settings are stable, and we promise not to break them | |

After `0.9` comes `0.10`, not `1.0`. A version ending in `-beta.1` or `-rc.1` is for trying out a release before it's ready.

### Making a release

For maintainers. The site at url.vet always runs the latest `main` and doesn't wait for a release.

1. Update the [changelog](../CHANGELOG.md).
2. Merge `dev` into `main`.
3. Tag the merge: `git tag -a v0.4.0 -m "v0.4.0 (beta)"`, then `git push origin v0.4.0`.
4. Create a GitHub Release for the tag and mark it as a pre-release.

## Thank you

Every report, fix and idea makes url.vet better at keeping people safe.
