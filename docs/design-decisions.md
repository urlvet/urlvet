# Design decisions

<!-- languages -->

**English** · [中文](zh/design-decisions.md) · [Español](es/design-decisions.md) · [Português (Brasil)](pt-BR/design-decisions.md) · [日本語](ja/design-decisions.md) · [Français](fr/design-decisions.md) · [Русский](ru/design-decisions.md) · [Deutsch](de/design-decisions.md) · [한국어](ko/design-decisions.md) · [Bahasa Indonesia](id/design-decisions.md) · [Türkçe](tr/design-decisions.md) · [Tiếng Việt](vi/design-decisions.md)

<!-- /languages -->

This page explains why url.vet works the way it does. Each part says what we chose, why, and what it costs us.

## How it judges links

### No artificial intelligence

**What:** url.vet uses rules that people wrote. No AI or machine-learning model decides the verdict.

**Why:** we want every verdict to come with reasons you can understand and check. An AI model might catch more, but it often can't say *why* it flagged a link, and then you'd just have to believe it.

**The cost:** very clever phishing pages that look right in every way can slip through. If we ever add machine learning, it will be one more sign among the others, not a replacement for them.

### Short links: check where they lead

**What:** for a short link such as `bit.ly/abc`, url.vet finds the real page and checks that. If it can't find it, the verdict can't be better than Suspicious.

**Why:** a short link tells you nothing about its destination. And because bit.ly itself is a popular, trusted site, every short link would look safe if we judged only bit.ly.

### Redirects: judge the page you end up on

**What:** some links open one website and then send you to another. url.vet takes the good signs only from the *last* page, but the warning signs from every step.

**Why:** you type your password on the last page, so that's the one that has to earn your trust. A link that starts at google.com can end anywhere. But if the link itself was misleading, a clean page at the end doesn't excuse it.

**Details:**

- Moving within one site or company, such as from zoom.us to zoom.com, doesn't count as leaving.
- If the link is on a list of known bad links, it's Risky wherever it ends.
- When an *unknown* site sends url.vet to a *famous* one, url.vet doesn't trust that. Scammers do it on purpose: they send scanners to google.com and real people to the fake page. The jump counts against the link.
- When one unknown site leads to another, url.vet follows it, and the extra stop counts as a warning sign.

### Some things can't be called Safe

**What:** two findings stop the score at 64 (Suspicious) instead of taking points away: a program download from a site where anyone can upload, and a short link that can't be followed.

**Why:** GitHub is a trusted site, but a program on GitHub is only as trustworthy as the stranger who uploaded it. GitHub's good name brings so many points that taking a few away would change nothing. A limit says what we really mean: we can't promise this is safe.

### Free hosting: judge each site on its own

**What:** a site such as `something.weebly.com` doesn't get credit for Weebly's age or popularity.

**Why:** anyone can make one in minutes. Before this rule, `xfinitylogin.weebly.com`, a fake login page, was rated Safe because Weebly is old and popular.

### Brand names: strict and loose

**What:** some phrases, such as "PayPal", count wherever they appear in a page's title. Others, such as "Santander" or "Amazon", count only if the page asks you to log in or pay, or is on free hosting.

**Why:** "Facebook" above a login form on an unknown site is a strong sign of phishing. But Santander is also a city, and the Amazon is also a rainforest. Splitting the names catches fakes without accusing travel blogs. Well-known sites may mention any brand, unless they're places where anyone can publish.

## Privacy

### Threat lists are downloaded

**What:** url.vet downloads lists of known bad links and searches its own copy, instead of asking the list's owner about every link.

**Why:** it's instant, it always works, and nobody learns which links you check. When we asked PhishTank about each link, it refused about three out of four requests for being too frequent.

**The cost:** our copy can be up to 6 hours old, and it doesn't include reports that PhishTank hasn't confirmed yet.

Only lists whose rules allow it are on from the start. See [who may use each list](configuration.md#threat-feeds-also-serverenv).

### Google Safe Browsing doesn't get your link

**What:** url.vet sends Google only the first few characters of a scrambled version of the link. Google returns everything that starts the same way, and url.vet finds the match itself.

**Why:** our privacy page promises to say where your links go. This way, Google can't tell which one you checked. It took more work to build than sending the link, but it's worth it.

### Logs leave things out

**What:** url.vet's logs contain only the site's name, not the full link, and no IP addresses.

**Why:** full links can contain private information, such as a password-reset code.

---

## For developers

### Go for the backend

Most of a scan is waiting for other servers. Go makes it easy to wait for many at once and to keep going if one check crashes. The result is one small program with nothing else to install.

### All 21 checks start together

The slowest check decides the total time, whatever the order. Running quick checks first and skipping others would make the code harder to follow and save little.

The cost is that every scan does all the work, even when an early check has already settled it. Page previews are the exception: they're a separate request, made only when someone wants one.

### One request for three checks

Redirects, HSTS and the page's status all come from the same response, so `httpCombinedTask` fetches it once. HSTS is read from the scanned site's own answer, not from the last stop, because a download from github.com ends on a storage server that doesn't send it.

### Valkey instead of a database

url.vet only needs to look up "this link → this result" quickly and forget it after a day. A cache does exactly that. The cost is that there's no long-term history of checks. That would need a database, which is on our list of ideas.

### SvelteKit for the website

The same code can be built in two ways. When you host it yourself, it's a folder of ready-made files that Caddy serves, with nothing extra to run or update. On url.vet it runs on a server, which lets shared links show a preview picture.

Either way, the visitor's browser talks to the backend directly. That's why the backend must allow the website's address (`CORS_ALLOWED_ORIGINS`).

### Our own Chrome for page previews

We run Chrome ourselves and control it with a library called chromedp, instead of paying a screenshot service. It costs nothing per picture, and no other company learns which pages are checked. The cost is about 300 MB of memory or more.

### Gin for the API

Gin is a widely used Go library that handles web addresses and shared steps, such as request limits. Without it, we'd have to write those ourselves.

### slog for logs

`slog` is part of Go, so it adds nothing to install. All logging goes through `internal/logger`, which removes private details in one place. Logs are coloured text in development and JSON otherwise.

### The AGPL-3.0 licence

Anyone can use and change url.vet for free. If a company offers a changed version as a service, it must share its changes, so improvements stay available to everyone. Companies that can't do that can buy a [commercial licence](../COMMERCIAL.md).
