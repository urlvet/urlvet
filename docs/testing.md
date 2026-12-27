# Testing

<!-- languages -->

**English** · [中文](zh/testing.md) · [Español](es/testing.md) · [Português (Brasil)](pt-BR/testing.md) · [日本語](ja/testing.md) · [Français](fr/testing.md) · [Русский](ru/testing.md) · [Deutsch](de/testing.md) · [한국어](ko/testing.md) · [Bahasa Indonesia](id/testing.md) · [Türkçe](tr/testing.md) · [Tiếng Việt](vi/testing.md)

<!-- /languages -->

Tests are small programs that check that url.vet still works after someone changes the code. This page is for people who change it. It explains how to run the tests and how to add your own.

## Run all the tests

First, install what the website and extension tests need. You only do this once:

```bash
cd web/website && npm install && cd ../..
cd web/chrome-extension && npm install && cd ../..
```

Then, from the main `urlvet` folder:

```bash
make ci
```

This tidies up the code's formatting, looks for common mistakes and runs the tests. It takes about a minute. If something is wrong, it stops and shows the problem near the end of the output.

The same command runs by itself every time you commit, so problems are caught early.

## Run only some tests

| Command | What it tests |
|---|---|
| `make test` | The backend |
| `make test-frontend` | The website |
| `make test-extension` | The Chrome extension |
| `make test-extension-e2e` | The extension in a real browser. Run `make dev-up` first |
| `make check-docs` | The links in the docs, and that every language is complete |

For the backend, you can choose even more closely:

```bash
cd server

go test ./internal/analyzer/                               # one folder
go test ./internal/analyzer/ -run TestGenerateResult -v    # tests with this name
go test -race ./...                                        # also look for timing bugs
```

To see which lines of code the tests reach:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Add a test for a detection rule

Every new rule needs a test, so that a later change can't quietly break it.

1. **Use a real example.** Name the link or pattern that made the rule necessary.
2. **Add an honest site too.** Choose one that looks similar but must *not* be flagged. Calling a real site dangerous is worse than missing a suspicious one.
3. **Put it in the right file:**
   - `server/internal/analyzer/feed_fixes_test.go` or `reports_test.go`, if the rule changes the verdict
   - `server/internal/service/checks/feed_fixes_test.go`, if it finds something on a page or in a link

The tests already in those files are good examples to copy.

## Add other tests

| What you changed | Where the test goes |
|---|---|
| The score | A new case in `TestGenerateResult_Verdict`, in `server/internal/analyzer/result_test.go`. See [how scoring works](architecture.md#scoring-formula) |
| An API address | `server/internal/handler/handler_test.go` |
| The website | A file ending in `.test.ts`, next to the code |
| The extension | `web/chrome-extension/test/` |

Two things that may surprise you:

- url.vet accepts `example.com` without `https://` and adds it. It rejects only links that make no sense, such as `http://` with nothing after it.
- The part after `#` in a link is kept, because some links hide their destination there.

## What the tests cover

**Backend** (in `server/internal/`)

| Folder | What's tested |
|---|---|
| `analyzer` | Scores, verdicts, false alarms, redirects, time limits, and problems found with real links |
| `handler` | Each API address, visitors' IP addresses, reports, and who can see the metrics |
| `handler/middleware`, `logger` | That IP addresses and private parts of links stay out of the logs |
| `service/checks` | Reading links and pages, short links, brand names, and refusing private addresses |
| `service/screenshot` | That Chrome can't reach private addresses, and that old pictures are deleted |
| `service/threatfeeds` | Reading the lists of bad links and matching against them |
| `service/typosquat` | Lookalike names |
| `service/domaininfo`, `service/rank` | Domain age and popularity |

**Website** (in `web/website/src/`): finding links in a pasted message, the notes shown with a result, the FAQ, and the security headers.

**Extension** (in `web/chrome-extension/`): the list of well-known sites, how results are shown, and a full run in a real browser.

## Try the scanner on real phishing links

To find out how well url.vet's own rules work, turn off the lists of known bad links. Otherwise the lists give the answer. Set this in `server/.env`, then run `make dev-restart`:

```
THREAT_LOOKUPS=0
```

Remove it and restart again when you've finished, or url.vet will keep ignoring the lists.
