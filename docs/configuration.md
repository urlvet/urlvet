# Configuration

<!-- languages -->

**English** · [中文](zh/configuration.md) · [Español](es/configuration.md) · [Português (Brasil)](pt-BR/configuration.md) · [日本語](ja/configuration.md) · [Français](fr/configuration.md) · [Русский](ru/configuration.md) · [Deutsch](de/configuration.md) · [한국어](ko/configuration.md) · [Bahasa Indonesia](id/configuration.md) · [Türkçe](tr/configuration.md) · [Tiếng Việt](vi/configuration.md)

<!-- /languages -->

This page lists every setting you can change. Most people need only a few of them: start with [the settings that matter most](#the-settings-that-matter-most) and leave the rest alone.

## How settings work

Settings are kept in small text files called `.env`. Each line has a name, an equals sign and a value, with no spaces around the `=`:

```
PORT=8080
```

There are three files:

| File | What it's for | Make it by copying |
|---|---|---|
| `server/.env` | The backend, which does the checking | `server/.env.example` |
| `docker/prod/.env` | The cache password | `docker/prod/.env.sample` |
| `web/website/.env` | The website | `web/website/.env.sample` |

The development version uses `docker/dev/.env` instead of `docker/prod/.env`.

**After changing a setting, run `make start`.** Settings are copied in when url.vet is built, so a restart isn't enough. For the development version, run `make dev-restart`.

These files contain secrets. Don't share them or upload them anywhere.

## The settings that matter most

| Setting | File | When you need it |
|---|---|---|
| `ADMIN_JWT_SECRET` | `server/.env` | Always. The backend won't start without it |
| `CACHE_PASSWORD` | `docker/prod/.env` | Always |
| `ADMIN_PASSWORD_HASH` | `server/.env` | To use the admin page |
| `CORS_ALLOWED_ORIGINS` | `server/.env` | When other people use your copy over the internet |
| `PUBLIC_BASE_URL` | `web/website/.env` | When other people use your copy over the internet |

To make a random secret, run `openssl rand -hex 32`.

## Backend (`server/.env`)

### General

| Setting | If you leave it empty | What it does |
|---|---|---|
| `ENV` | Runs in normal mode | `DEV` shows more detailed, coloured logs and adds a test page for developers. Use `PROD` on a real server |
| `PORT` | `8080` | The port the backend listens on. Docker sets this for you |
| `CORS_ALLOWED_ORIGINS` | Any website is allowed | Which websites may use your backend. Write your website's full address, such as `https://yourdomain.com`, without a `/` at the end. Separate several with commas. If your own website isn't listed, its checks fail |
| `CHROME_URL` | Uses the Chrome on the same computer | Where to find the Chrome that takes page previews. Docker sets this for you |
| `REPORTS_FILE` | `data/reports.jsonl` | Where to save the "this result is wrong" reports people send |

### Admin page

| Setting | If you leave it empty | What it does |
|---|---|---|
| `ADMIN_JWT_SECRET` | **The backend won't start** | A random secret that keeps admins signed in safely |
| `ADMIN_PASSWORD_HASH` | Nobody can sign in | A scrambled version of the admin password. See [how to make one](security.md#setup). Keep the single quotes around it |

### Logs

| Setting | If you leave it empty | What it does |
|---|---|---|
| `LOG_DIR` | No log files are saved | The folder for log files, one file per day. On a server use `data/logs`: files anywhere else are lost at the next update |
| `LOG_TIMEZONE` | `UTC` | The time zone for log times, such as `Asia/Kolkata` or `America/New_York` |

### Cache

The cache remembers recent results, so checking the same link again is instant. It runs on a program called Valkey, which works the same way as Redis.

With Docker you can ignore these. Docker sets the first two itself, using the password from `docker/prod/.env`.

| Setting | If you leave it empty | What it does |
|---|---|---|
| `CACHE_ADDR` | `urlvet-valkey-dev:6379` | Where the cache is. Without Docker, use `localhost:6379` |
| `CACHE_PASSWORD` | No password | The cache's password |
| `CACHE_DB` | `0` | Which database number to use |
| `CACHE_POOL_SIZE` | `50` | How many connections to the cache can be open at once |
| `CACHE_MIN_IDLE_CONNS` | `10` | How many connections to keep ready |

### Client IP and rate limiting

To stop abuse, each visitor can make 20 requests a minute. url.vet tells visitors apart by their IP address, the number that identifies a connection on the internet.

**Most people don't need to change anything here.** Find your situation:

| Your situation | What to do |
|---|---|
| You use url.vet only on your own computer | Nothing |
| Caddy, nginx or Traefik on the same server | Nothing. For nginx, copy the settings from [Deployment](deployment.md#4-nginx-alternative) |
| Cloudflare in front of Caddy or nginx | Nothing here, but [change your proxy's settings](deployment.md#behind-cloudflare) |
| A proxy on a different machine | Nothing if it has a private address. Otherwise `TRUSTED_PROXIES=<its address>` |
| Cloudflare connects straight to the backend | `TRUSTED_PLATFORM=cloudflare`, and [set up a firewall](deployment.md#5-firewall) |
| Fly.io or Google App Engine | `TRUSTED_PLATFORM=flyio` or `TRUSTED_PLATFORM=google-app-engine` |
| No proxy at all | Nothing, or `TRUSTED_PROXIES=none` to be strict |

**What's a proxy?** A program such as Caddy or nginx that stands in front of url.vet and passes visitors through to it.

**Why this setting exists.** Behind a proxy, every visitor seems to come from the proxy's address. So the proxy adds a note to each request (a header called `X-Forwarded-For` or `X-Real-IP`) with the visitor's real address. But anyone can write a fake note and pretend to be a new visitor every time. So url.vet only believes notes from proxies it trusts.

| Setting | If you leave it empty | What it does |
|---|---|---|
| `TRUSTED_PROXIES` | Trusts this computer and private networks | Which proxies to believe: IP addresses or ranges, separated by commas. `none` believes nobody. `all` believes everybody, which lets anyone get around the limit |
| `TRUSTED_PLATFORM` | Not used | For a service such as Cloudflare that connects *straight* to the backend: `cloudflare`, `flyio`, `google-app-engine`, or the name of a header |

Good to know:

- **If everyone hits the limit at the same time**, the backend is seeing your proxy's address instead of your visitors'. It also writes a warning in the logs. Add your proxy to `TRUSTED_PROXIES`.
- **`TRUSTED_PROXIES` replaces the normal list** instead of adding to it, so include every proxy you use.
- **If you use `TRUSTED_PLATFORM`, make sure only that platform can reach the backend**, for example with a firewall that allows only its IP ranges. Otherwise anyone who connects directly can fake their address. On a rented server, use [your provider's firewall](deployment.md#5-firewall), because Docker goes around the one built into Linux (UFW).
- **If a proxy on your server sits between the platform and url.vet**, don't use `TRUSTED_PLATFORM`. Change the proxy's settings instead.
- **Private networks include your home or office network.** Someone on it could fake their address. If that worries you, set `TRUSTED_PROXIES` to your proxy's address only.

<details>
<summary>Technical details</summary>

The addresses trusted by default are `127.0.0.0/8`, `::1`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` and `fc00::/7`. A proxy running on the Docker host connects from the Docker gateway (`172.17.0.1` or similar), so it's covered.

`X-Forwarded-For` is read from right to left. The backend skips trusted addresses and uses the first one it doesn't trust, so anything a visitor adds at the front is never reached. At startup, the backend logs which addresses it trusts.

</details>

### Threat feeds (also `server/.env`)

Threat feeds are lists of links already reported as phishing or malware. url.vet downloads them and compares every link against them. It can also ask Google.

PhishTank works without any setup. The others are optional, and **each has its own rules about who may use it**, so check that column first.

| Source | Setting | Cost | Who may use it |
|---|---|---|---|
| [PhishTank](https://phishtank.org) | `FEED_PHISHTANK`. On already; `0` turns it off | Free, no account | Anyone, including businesses |
| [URLhaus](https://auth.abuse.ch) | `URLHAUS_AUTH_KEY`. Add your key to turn it on | Free key, no card | Not-for-profit use. Businesses need a Spamhaus subscription |
| Google Safe Browsing | `SAFE_BROWSING_API_KEY`. Add your key to turn it on | Free, no card | Non-commercial use only |
| Google Web Risk | `WEBRISK_API_KEY`. Add your key to turn it on | Needs a billing account. 100,000 checks a month are free, then $0.50 per 1,000 | Anyone, including businesses |
| OpenPhish | `FEED_OPENPHISH`. `1` turns it on | Free | Personal or academic research only. Using it to protect customers needs their written permission |

**What about privacy?** PhishTank, URLhaus and OpenPhish lists are downloaded, so nobody is told which links you check. Safe Browsing gets only a short scrambled piece of each link, too little to tell which link it was. **Web Risk gets the whole link.** PhishTank is asked about a link directly only while its list hasn't loaded yet.

More settings:

| Setting | If you leave it empty | What it does |
|---|---|---|
| `PHISHTANK_API_KEY` | The list updates every 6 hours | Updates the list every hour. PhishTank isn't accepting new accounts at the moment |
| `PHISHTANK_USER_AGENT` | A general name is used | How url.vet introduces itself. PhishTank asks for `phishtank/<your username>` |
| `FEEDS_DIR` | `data/feeds` | Where downloaded lists are saved |
| `THREAT_LOOKUPS` | Everything above works normally | `0` turns off every list and every Google check, for testing url.vet's own detection |

If you use url.vet under a commercial licence, you still need to follow each source's own rules.

## Docker Compose (`docker/prod/.env`)

| Setting | What it does |
|---|---|
| `CACHE_PASSWORD` | The cache's password. Docker gives it to both the cache and the backend, so this is the only place to set it |

The development version reads the same setting from `docker/dev/.env`.

## Website (`web/website/.env`)

| Setting | If you leave it empty | What it does |
|---|---|---|
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | The address of your backend, ending in `/api/v1`, such as `https://api.yourdomain.com/api/v1`. Your visitors' browsers use it, so it must work from the internet |

Every visitor can see settings that start with `PUBLIC_`, so never put a secret in one.
