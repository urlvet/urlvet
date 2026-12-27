# Performance

<!-- languages -->

**English** · [中文](zh/performance.md) · [Español](es/performance.md) · [Português (Brasil)](pt-BR/performance.md) · [日本語](ja/performance.md) · [Français](fr/performance.md) · [Русский](ru/performance.md) · [Deutsch](de/performance.md) · [한국어](ko/performance.md) · [Bahasa Indonesia](id/performance.md) · [Türkçe](tr/performance.md) · [Tiếng Việt](vi/performance.md)

<!-- /languages -->

This page explains how fast url.vet is, what it needs from your server, and what you can change.

## How long a check takes

| Situation | Usual time |
|---|---|
| Someone checked the link in the last 24 hours | Instant |
| A normal website | Under a second to a few seconds |
| A slow website, or slow registration records | Up to 15 seconds |
| A short link | A few seconds more, to find where it leads |
| A link that sends you to another website | Up to 12 seconds more for each site, at most two |

All 21 checks run at the same time, so the total time is about as long as the slowest one. That's usually looking up the domain's registration or loading the page.

After 15 seconds, url.vet stops waiting. You still get a result, and it says which checks are missing.

The picture of the page is made separately, so it never delays the verdict.

## What your server needs

| Part | Memory it usually uses |
|---|---|
| Chrome (page previews) | 300 to 600 MB |
| Backend | 60 to 170 MB |
| Cache | 10 to 512 MB. It grows as people check links, then stops |
| Website | 20 to 50 MB |

A server with 2 GB of memory is comfortable. When nobody is checking links, url.vet uses almost no processor time.

**Short on memory?** Chrome uses the most, and only for page previews. If you can do without them, stop it:

```bash
docker stop urlvet-chrome
```

Checks work as before, but without the picture. The next `make start` turns it on again.

## How the cache helps

url.vet remembers each finished result for 24 hours. During a phishing campaign, many people check the same link, and only the first of them has to wait.

The cache can use up to 512 MB. When it's full, the results that nobody has asked for lately are removed first.

## Request limit

Each visitor can make 20 requests a minute. After that, they get a "too many requests" message and have to wait. One check on the website uses two requests: one for the result and one for the picture.

If everyone hits the limit at the same time, see [Client IP and rate limiting](configuration.md#client-ip-and-rate-limiting).

---

## For developers

### Tuning knobs

| To change | Edit |
|---|---|
| Requests per minute | `RateLimiter(20, time.Minute)` in `server/internal/handler/router.go` |
| How long results are remembered | `server/internal/constants/ttls.go` |
| The cache's memory limit | `maxmemory` in `docker/prod/valkey.conf` |
| Connections to the cache | `CACHE_POOL_SIZE` and `CACHE_MIN_IDLE_CONNS` in `server/.env`. Raise them for a very busy server |

Then run `make start`.

### Prometheus metrics

[Prometheus](https://prometheus.io) collects numbers from programs so you can draw graphs of them. url.vet's are at `http://localhost:8080/metrics`, which opens only from the same server or a private network.

| Metric | Split by | What it counts |
|---|---|---|
| `urlvet_task_duration_seconds` | `task` | How long each check takes |
| `urlvet_task_errors_total` | `task` | Errors in each check |
| `urlvet_cache_hits_total`, `urlvet_cache_misses_total` | `task` | How often the cache had the answer, or didn't |
| `urlvet_http_requests_total` | `method`, `path`, `status` | Requests |
| `urlvet_http_request_duration_seconds` | `method`, `path` | How long requests take |
| `urlvet_risk_score`, `urlvet_trust_score` | | How scores are spread |

### Finding slow code

Go has a built-in tool that shows where a program spends its time. In development only, add this to `server/cmd/urlvet/urlvet.go`:

```go
import _ "net/http/pprof"

go http.ListenAndServe("localhost:6060", nil)
```

Then, in another terminal:

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30    # processor time
go tool pprof http://localhost:6060/debug/pprof/heap                  # memory
```

Run the backend [without Docker](setup.md#without-docker) for this, because port 6060 isn't open in the Docker version. Remove the code when you've finished.
