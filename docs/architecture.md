# How url.vet works

<!-- languages -->

**English** · [中文](zh/architecture.md) · [Español](es/architecture.md) · [Português (Brasil)](pt-BR/architecture.md) · [日本語](ja/architecture.md) · [Français](fr/architecture.md) · [Русский](ru/architecture.md) · [Deutsch](de/architecture.md) · [한국어](ko/architecture.md) · [Bahasa Indonesia](id/architecture.md) · [Türkçe](tr/architecture.md) · [Tiếng Việt](vi/architecture.md)

<!-- /languages -->

This page explains what happens when you check a link, what url.vet looks for, and how it decides on a verdict. The first half is for everyone. [For developers](#for-developers) covers the code.

If you meet a word you don't know, look in the [glossary](glossary.md).

## The short version

You give url.vet a link. It visits the page for you, runs 21 checks at the same time, and adds up what it finds. Then it gives you:

- a **score** from 0 to 100, where higher is safer
- a **verdict**: Safe, Suspicious or Risky
- the **reasons**, in plain English

There's no artificial intelligence making the decision. Every point comes from a rule that people can read.

## The parts

![url.vet architecture](../assets/architecture.png)

url.vet is made of four parts. Each runs in its own *container*, a sealed box that keeps programs apart:

| Part | Name in Docker | What it does |
|---|---|---|
| Website | `urlvet-web` | The pages you see in your browser |
| Backend | `urlvet-backend` | The brain. It runs the checks and works out the score |
| Chrome | `urlvet-chrome` | A browser without a window. It takes the picture of the page that you see next to the result |
| Cache | `urlvet-valkey` | A short-term memory. It keeps results for 24 hours, so checking the same link again is instant |

Your browser loads the website, and the website then talks to the backend. The [Chrome extension](../web/chrome-extension/README.md) and other programs can talk to the backend too.

**Only the backend can reach the internet.** Chrome opens pages that may be dangerous, so it's locked in: everything it loads passes through a filter in the backend. See [Security](security.md#ssrf-protection).

To do its checks, the backend contacts:

- the website you're checking
- DNS servers, which turn names like `example.com` into addresses
- registration records (RDAP and WHOIS), which say when a domain was registered
- lists of known bad links. These are downloaded in advance, so their owners don't learn which links you check
- Google, only if whoever runs the server turned that on. [What Google sees](configuration.md#threat-feeds-also-serverenv) depends on the service

## What happens when you check a link

![url.vet scan pipeline](../assets/pipeline.png)

1. **Tidy up the link.** If you typed `example.com`, it becomes `https://example.com`.
2. **Look in the cache.** If someone checked this link in the last 24 hours, you get that result straight away.
3. **Follow short links.** A link like `bit.ly/abc` tells you nothing about where it goes. url.vet follows it, up to 10 steps, and checks the page at the end. If it can't find the end, the verdict can't be better than Suspicious.
4. **Run 21 checks at the same time.** They get 15 seconds. If one is too slow, the result says which one is missing.
5. **Remove false alarms.** Some things look odd but are normal on well-known sites.
6. **Work out the score and verdict.**
7. **Follow the link if it leads somewhere else.** Some links send you on to a different website. What matters is where you end up, so url.vet checks that page too. A famous website at the start can't make a bad page at the end look safe.
8. **Save the result** for 24 hours, unless an important check failed.
9. **Show you the result.** The picture of the page is made separately and can appear a little later.

## How the score works

Each check can add **trust points** (good signs) or **risk points** (warning signs). Each total goes from 0 to 100.

### Scoring formula

```
score = 50 + (trust − risk) ÷ 2
```

A link that url.vet knows nothing about gets 50, right in the middle. Good signs push the score up and warning signs push it down.

| Score | Verdict | What it means |
|---|---|---|
| 65 to 100 | **Safe** | Nothing worrying was found, and there are good signs |
| 30 to 64 | **Suspicious** | Be careful. Something is off, or too little is known |
| 0 to 29 | **Risky** | Strong warning signs. Don't enter any information |

**An example.** A site has 80 trust points and 10 risk points. Its score is 50 + (80 − 10) ÷ 2 = 85, so it's Safe.

**Two things can never be Safe**, however trusted the website is:

- **a program download from a site where anyone can upload files**, such as GitHub or Google Drive. The site is trustworthy, but the person who uploaded the file may not be
- **a short link that can't be followed**, because nobody knows where it goes

Their score stops at 64.

## What url.vet checks

The 21 checks look for 39 signs, in seven groups.

**The link itself** (8 signs). These need no internet connection.

1. It uses a bare number (an IP address) instead of a name
2. It uses *punycode*, a way of writing foreign letters that can hide a fake name
3. It's a short link. Then the page it leads to is checked instead
4. It's very long, over 150 characters
5. It has many parts, more than 6 folders deep
6. It contains words that phishing links often use, such as `login`, `verify`, `secure` or `update`
7. It has too many parts before the domain name, as in `login.bank.secure.example.com`
8. It has foreign letters that look like normal ones, such as a Russian `а` in `аpple.com`

Signs 4 and 5 don't count against well-known sites.

**The connection** (4 signs)

9. It bounces through many addresses before it arrives
10. It ends up on a different website. This doesn't count when a well-known site sends you to another well-known site or to one of its own
11. The site insists on secure connections (HSTS)
12. The page loads properly or shows an error

**The domain's address records, DNS** (3 signs)

13. The domain has working name servers
14. It can receive email
15. The name leads to a real address

**The security certificate** (2 signs). This is what's behind the padlock in your browser.

16. There is one, and it was made for this website
17. It's valid, hasn't expired, comes from a known issuer and is publicly recorded

**The domain's history and name** (6 signs)

18. How popular the site is, from a list of the million most visited. Not being on the list counts against a site only if it's new or its age is unknown
19. The ending, such as `.gov` (trusted) or one that scammers use a lot. Free hosting counts here too: a page like `someone.github.io` is judged on its own, not on GitHub's reputation
20. How old the domain is. Under 90 days is a warning sign, because phishing sites are usually brand new. Over a year is a good sign, and more so after 3 and 5 years. Some countries don't publish this, and then it counts neither way
21. Whether its address records are digitally signed (DNSSEC)
22. Whether the name looks like random letters made by a computer
23. Whether the name imitates a known one: a misspelling of one of the 5,000 most visited sites (`paypa1.com`), or one of 500+ brand names with extra words (`paypal-login.com`)

**The page** (12 signs)

24. It asks you to log in, on a site that's new or unknown
25. It asks for card details
26. It asks for personal information
27. It has a hidden frame, which can be used to steal clicks or passwords
28. It has invisible tracking images
29. Its title names a brand that doesn't own the domain. url.vet knows 500+ brands, from banks to delivery companies
30. A form sends what you type to a different website
31. It asks for a password without a secure connection
32. A script sends you on to another website
33. The hosting company has replaced the page with a warning
34. The page sits in one of WordPress's own folders, where criminals hide pages on hacked sites
35. It downloads a program (`.exe`, `.msi`, `.apk`, `.dmg` and so on)

**Lists of known bad links** (4 signs)

36. This exact link has been reported. PhishTank's list is always used; URLhaus and OpenPhish can be turned on
37. Other pages on the same site have been reported. This counts only where one person controls the whole site
38. Google Safe Browsing or Web Risk warns about it, if turned on
39. PhishTank knows it when asked directly. This happens only until its list has loaded

---

## For developers

### Where the code is

```
server/                     the backend, in Go
├── cmd/urlvet/             where the program starts
├── internal/
│   ├── analyzer/           runs the checks and scores the result
│   │   ├── analyze.go      the order of steps, short links, the cache
│   │   ├── runner.go       runs the checks at the same time, with a time limit
│   │   ├── tasks.go        the 21 checks
│   │   ├── exceptions.go   known false alarms, removed before scoring
│   │   ├── redirects.go    which destinations to follow
│   │   └── result.go       points, verdict and reasons
│   ├── handler/            the web addresses (endpoints) and what they return
│   │   ├── router.go       the list of all endpoints
│   │   └── middleware/     request limit, admin sign-in, metrics, request log
│   ├── service/
│   │   ├── checks/         the code behind each check, and safe connections
│   │   ├── screenshot/     page previews, and Chrome's filter
│   │   ├── cache/          talks to Valkey
│   │   ├── threatfeeds/    lists of bad links, and Google's services
│   │   ├── typosquat/      lookalike names
│   │   ├── domaininfo/     domain age and registration
│   │   └── rank/           popularity
│   ├── constants/          brands, short-link services, hosting companies, cache times
│   ├── logger/             logs, with links and IP addresses removed
│   └── admintoken/         admin sign-in tokens
web/
├── website/                the website, in SvelteKit
└── chrome-extension/       the Chrome extension
docker/
├── dev/                    development version
└── prod/                   normal version
docs/                       these pages, with a folder for each other language
```

### How a scan runs

- `GET /api/v1/analyze?url=…` goes to `handler/analyze.go`, which calls `analyzer.Analyze`.
- Each check is a *task* that runs in its own goroutine. Tasks share a read-only `Input` and write to an `Output` protected by a lock. If one crashes, the others carry on.
- The whole scan has 15 seconds. A followed destination gets its own 12 seconds, and at most two are followed.
- With a followed destination, trust comes only from where the link ends. Risk also comes from the link itself and any stops on the way. The report shows these in `redirected_from` and `origin`.
- `applyExceptions` runs before `GenerateResult`, which gives points and writes the reasons.
- A result isn't cached if a check that could change the verdict failed.

### The two versions

| | Development | Normal (production) |
|---|---|---|
| Start with | `make dev-start` | `make start` |
| Backend | Rebuilds when you edit the code | One compiled program, on Alpine Linux |
| Website | Vite, on port 5173 | Ready-made files served by Caddy, on port 3000 |
| Cache port 6379 | Open to your own computer | Closed |

Docker uses two networks. `urlvet-net` connects the website, backend and cache. `urlvet-chrome-net` connects only Chrome and the backend, and has no internet access.

To run either version, see [Setup](setup.md). For the reasons behind these choices, see [Design decisions](design-decisions.md).
