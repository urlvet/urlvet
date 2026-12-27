# API Reference

<!-- languages -->

**English** · [中文](zh/api.md) · [Español](es/api.md) · [Português (Brasil)](pt-BR/api.md) · [日本語](ja/api.md) · [Français](fr/api.md) · [Русский](ru/api.md) · [Deutsch](de/api.md) · [한국어](ko/api.md) · [Bahasa Indonesia](id/api.md) · [Türkçe](tr/api.md) · [Tiếng Việt](vi/api.md)

<!-- /languages -->

An *API* lets one program use another. With url.vet's API, your own program can check a link and get back the same result as the website.

You send a request to a web address, and you get an answer in JSON, a text format that programs can read easily. You don't need an account or a key.

This page is written for people who write code. If you only want to see what the API returns, [try it in your browser](#interactive-docs-swagger-ui).

**Which address to use:**

- **Your own copy:** `http://localhost:8080`, or your server's address. [Set one up](setup.md) for anything beyond trying it out.
- **The public one:** `https://api.url.vet`. It's meant for trying things out, not for building on. Each visitor can make 20 requests a minute.

The examples below use `localhost:8080`.

## Interactive Docs (Swagger UI)

Swagger is a web page that lists every address in the API and has a **Try it out** button for each.

| | Your server | Public instance |
|---|---|---|
| Swagger UI | `http://localhost:8080/swagger/index.html` | [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html) |
| Machine-readable description | `http://localhost:8080/swagger/doc.json` | |

**For url.vet developers:** the description is also in `server/internal/docs/swagger.yaml`. After you change the comments above a handler, generate it again:

```bash
cd server
swag init -g cmd/urlvet/urlvet.go -o internal/docs
```

Install the tool once with `go install github.com/swaggo/swag/cmd/swag@v1.16.4`.

---

## Analyze a URL

```
GET /api/v1/analyze?url=<url>
```

Runs every check on a link and returns one report. The website uses this too, and it's the only address most programs need.

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

**What you send**

| Name | Required | Notes |
|---|---|---|
| `url` | Yes | The link, such as `https://example.com/page` or just `example.com`. At most 2,048 characters. If the link contains `?`, `&` or `#`, [encode it](https://developer.mozilla.org/docs/Glossary/Percent-encoding) first |

**What you get back**

| Status | What happened | Answer |
|---|---|---|
| `200` | The link was checked | The report below |
| `400` | The link is missing or isn't valid | `{"error": "url query param is required"}` or `{"status": "ERROR", "error": "invalid url"}` |
| `422` | The link is written correctly, but has no website to check | `{"status": "ERROR", "error": "could not analyze this URL"}` |
| `429` | Too many requests. Wait a minute | `{"error": "too many requests", ...}` |

**How long it takes:** up to 15 seconds. Checks that aren't finished by then are left out, and the report [says which ones](#incomplete-scans). If the link leads to another website, add up to 12 seconds for each one, at most two. Set your program's time limit to at least 45 seconds.

**The picture of the page** isn't in the report. Ask for it separately at [`/api/v1/screenshot`](#utility).

### Reading the result

Most programs need only the part called `result`:

| Field | Meaning |
|---|---|
| `result.verdict` | `Safe`, `Suspicious` or `Risky` |
| `result.final_score` | 0 to 100, higher is safer. Below 30 is `Risky`, below 65 is `Suspicious`, 65 and up is `Safe` |
| `result.risk_score` / `result.trust_score` | The two sides of the score, each 0 to 100. See [how the score works](architecture.md#how-the-score-works) |
| `result.reasons.bad_reasons` | Warning signs, in plain English. `null` if there are none |
| `result.reasons.good_reasons` | Good signs. `null` if there are none |
| `result.reasons.neutral_reasons` | Other facts worth knowing. `null` if there are none |

The rest of the report holds the details behind those reasons. You can ignore it unless you want to show them or make your own decision:

| Field | What it holds |
|---|---|
| `url`, `domain` | The normalized URL that was scanned and its registrable domain. For a short link, this is where it leads (see `short_link`) |
| `redirected_from`, `origin` | Present only when the submitted link sent visitors on to another site. `redirected_from` has `url` (as submitted), `chain` and `target`; the rest of the report describes `target`. `origin` lists what the submitted link and the hops on the way add to the result (`bad_reasons`, `risk`, `confirmed`); these are already counted in `result` |
| `short_link` | Present only when the submitted link was on a URL shortener: `url` (as submitted), `chain` (every link followed), `target` and `resolved`. When `resolved` is `true`, the rest of the report describes `target`; when `false`, the destination couldn't be found and the verdict is capped at `Suspicious` |
| `features` | Popularity rank, TLD facts, and URL structure (shortener, raw IP, punycode, length, depth, subdomains, keywords, lookalike characters) |
| `infrastructure` | Resolved IPs, nameservers, mail servers |
| `domain_info` | Registration data from RDAP or WHOIS: registrar, created/expiry dates, age, DNSSEC. `null` if the lookup failed or the site sits on a hosting platform (`someone.github.io`). Some registries (.de, .eu) publish no creation date: then `age_known` is `false` and `age_days` is `null`, and `created` is the zero date `0001-01-01T00:00:00Z` |
| `analysis` | Redirect chain (`chain`, `final_url`, `has_domain_jump`), HTTP status, HSTS |
| `ssl_info`, `tls_info` | Certificate issuer, validity, age, Certificate Transparency, hostname match |
| `content_data` | What the page contains: forms (login, payment, personal data), where they submit, hidden iframes, trackers, and whether the page claims to be a brand that doesn't own this domain (`brand_check`). Also, when present: `script_redirect` (the page sends visitors on by script or meta refresh), `provider_block` (a host's or CDN's warning or takedown page, e.g. Cloudflare's phishing interstitial), and `content_type`/`file_name` for responses that aren't web pages, such as downloads. `null` if the page couldn't be fetched |
| `domain_randomness` | How machine-generated the domain name looks |
| `typosquat_result` | Whether the domain imitates a well-known one (`matched_domain`, `distance`) |
| `threat_feeds` | Match against the phishing and malware lists the server keeps (PhishTank by default; URLhaus and OpenPhish when enabled): `listed`, `match` (`url` for this exact link, `host` for another page on the same single-owner host), `sources` and `checked` (the lists that were loaded) |
| `safe_browsing`, `web_risk` | Google's verdict, when that service is configured: `listed` and `threat_types` (`SOCIAL_ENGINEERING`, `MALWARE`, `UNWANTED_SOFTWARE`, `POTENTIALLY_HARMFUL_APPLICATION`). Omitted when not configured. If you show Google's verdict, its terms require the attribution "Advisory provided by Google" |
| `phishing` | PhishTank's live API. Only called while PhishTank's list isn't loaded, so usually `null`; `threat_feeds` carries the PhishTank result instead |
| `performance` | Total time and per-check timings |

### Incomplete scans

Some checks depend on other servers, such as the website itself, and those can be slow or not answer. You still get a result, and these fields tell you what's missing.

| Field | Meaning |
|---|---|
| `incomplete` | `true` when a missing check could change the verdict. Treat the verdict with care and scan again later |
| `incomplete_checks` | Names of the checks that didn't finish, e.g. `["whois_lookup"]`. Omitted when everything ran. Can be non-empty while `incomplete` is `false`: a rate limit from PhishTank or Google is listed but doesn't make the result incomplete |
| `errors` | The underlying error messages, for debugging. `null` when there were none |

### Caching

url.vet remembers a finished result for 24 hours, so checking the same link again is instant and gives the same answer. Results with `incomplete` set to `true` aren't remembered, so you can try those again right away.

### Example response

`https://example.com`, scanned on a local server. `domain_info.raw` and `performance.timings` are shortened here.

<details>
<summary>Show the full response</summary>

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "features": {
    "rank": 167,
    "tld": {
      "tld": "com",
      "is_trusted_tld": false,
      "is_risky_tld": false,
      "is_icann": true,
      "is_hosting_platform": false
    },
    "url": {
      "url_shortener": false,
      "uses_ip": false,
      "contains_punycode": false,
      "too_long": false,
      "too_deep": false,
      "has_homoglyph": false,
      "subdomain_count": 0,
      "keywords": {
        "has_keywords": false,
        "found": null,
        "categories": null
      }
    }
  },
  "infrastructure": {
    "ip_addresses": [
      "104.20.23.154",
      "172.66.147.243",
      "2606:4700:10::ac42:93f3",
      "2606:4700:10::6814:179a"
    ],
    "nameservers_valid": true,
    "ns_hosts": [
      "hera.ns.cloudflare.com."
    ],
    "mx_records_valid": false,
    "mx_hosts": [
      "."
    ]
  },
  "domain_info": {
    "domain": "EXAMPLE.COM",
    "registrar": "RESERVED-Internet Assigned Numbers Authority",
    "created": "1995-08-14T04:00:00Z",
    "updated": "2026-08-14T08:01:43Z",
    "expiry": "2027-08-13T04:00:00Z",
    "nameservers": [
      "ELLIOTT.NS.CLOUDFLARE.COM",
      "HERA.NS.CLOUDFLARE.COM"
    ],
    "status": [
      "client delete prohibited",
      "client transfer prohibited",
      "client update prohibited"
    ],
    "dnssec": true,
    "age_known": true,
    "age_human": "31 years 2 months",
    "age_days": 11377,
    "raw": "…",
    "source": "RDAP"
  },
  "analysis": {
    "redirection_result": {
      "is_redirected": false,
      "chain_length": 1,
      "chain": [
        "https://example.com"
      ],
      "final_url": "https://example.com",
      "final_url_domain": "example.com",
      "has_domain_jump": false
    },
    "http_status": {
      "code": 200,
      "text": "OK",
      "success": true,
      "is_redirect": false
    },
    "is_hsts_supported": false
  },
  "ssl_info": {
    "Domain": "example.com",
    "HasTLS": true,
    "ChainValid": true,
    "Issuer": "Cloudflare TLS Issuing ECC CA 3",
    "NotBefore": "2026-09-26T22:49:11Z",
    "NotAfter": "2026-12-25T22:56:35Z",
    "AgeDays": 10,
    "Fingerprint": "85CA6AB068E9BCCE88B6C4AA3C47F7D17228134A457F870D3800E6223A0DF07A",
    "IsSuspicious": false,
    "Reasons": null,
    "CTLogged": true,
    "KnownBadChain": false
  },
  "tls_info": {
    "Present": true,
    "Issuer": "SSL Corporation",
    "AgeDays": 10,
    "HostnameMismatch": false
  },
  "content_data": {
    "url": "https://example.com",
    "title": "Example Domain",
    "has_forms": false,
    "has_login_form": false,
    "has_payment_form": false,
    "has_personal_form": false,
    "form_count": 0,
    "forms": null,
    "iframes": null,
    "has_hidden_iframe": false,
    "has_tracking": false,
    "fetch_duration": 204565569,
    "brand_check": {
      "brand_found": "",
      "is_mismatch": false,
      "detected_names": []
    }
  },
  "domain_randomness": {
    "Domain": "example.com",
    "Label": "example",
    "Length": 7,
    "Entropy": 2.521640636343318,
    "EntropyPerChar": 0.3602343766204741,
    "NormalizedEntropy": 0.06050092369175979,
    "VowelRatio": 0.42857142857142855,
    "DigitRatio": 0,
    "UniqueCharRatio": 0.8571428571428571,
    "LongestConsonantRun": 3,
    "BigramEnglishiness": 0.16666666666666666,
    "RandomnessScore": 0.3567918975896066,
    "IsSuspicious": false,
    "Reasons": []
  },
  "typosquat_result": {
    "is_suspicious": false
  },
  "phishing": null,
  "threat_feeds": {
    "listed": false,
    "checked": [
      "PhishTank",
      "URLhaus"
    ]
  },
  "safe_browsing": {
    "listed": false
  },
  "performance": {
    "total_time": "592.511205ms",
    "timings": [
      {
        "task": "safe_browsing_check",
        "time": "590.676581ms"
      },
      {
        "task": "dns_validity_check",
        "time": "234.826085ms"
      },
      {
        "task": "whois_lookup",
        "time": "228.641904ms"
      },
      {
        "task": "…",
        "time": "…"
      }
    ]
  },
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "neutral_reasons": [
        "Standard, officially recognized domain extension.",
        "No email server configured for this domain."
      ],
      "good_reasons": [
        "Global Giant: Ranked #167 worldwide.",
        "Long-standing domain history (31 years 2 months).",
        "Advanced DNS security enabled (DNSSEC)."
      ],
      "bad_reasons": null
    }
  },
  "incomplete": false,
  "errors": null
}
```

</details>

---

## Other Endpoints

Most of these run one single check and are mainly useful for testing. [Swagger](#interactive-docs-swagger-ui) shows exactly what each one returns.

Unless the description says otherwise, add the link as `?url=`, as above.

### Analysis

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/v1/analyze` | Runs every check and returns the full report |
| `POST` | `/api/v1/report` | Report a wrong result. JSON body: `url` (required), `verdict`, `score`, `expected_verdict` (`Safe`/`Suspicious`/`Risky`), `comment` (max 1000 chars). Appended as one JSON line to `REPORTS_FILE` (default `data/reports.jsonl`) |

### The link itself

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/v1/length` | Is the link unusually long? |
| `GET` | `/api/v1/depth` | Does it have unusually many parts? |
| `GET` | `/api/v1/punycode` | Does it use punycode, which can hide a fake name? |
| `GET` | `/api/v1/ip/check` | Does it use a number (IP address) instead of a name? |
| `GET` | `/api/v1/url-shortener` | Is it a short link? |
| `GET` | `/api/v1/trusted-tld` | Does it have a trusted ending, such as `.gov`? |
| `GET` | `/api/v1/risky-tld` | Does it have an ending that scammers use a lot? |

### Domain

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/v1/ip/resolve` | Which IP addresses does the domain lead to? |
| `GET` | `/api/v1/rank` | How popular is the website? |
| `GET` | `/api/v1/domain-info` | When was the domain registered, and with which company? |

### Connection

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/v1/hsts` | Does the site insist on secure connections (HSTS)? |
| `GET` | `/api/v1/redirects` | Where does the link lead, step by step? |
| `GET` | `/api/v1/status-code` | Does the page load, or show an error? |

### Utility

| Method | Path | Description |
|---|---|---|
| `GET` | `/health` | Is url.vet running? |
| `GET` | `/api/v1/health` | Same, versioned |
| `GET` | `/api/v1/screenshot` | A picture of the page, as a PNG file. `400` if it leads to a private address, `503` when too many are in progress |
| `GET` | `/metrics` | Numbers for [monitoring](performance.md#prometheus-metrics). `404` unless the client is on this host or a private network |
| `GET` | `/swagger/*` | The Swagger page |

### Admin

These need the admin password. [Set one](security.md#setup) first.

Sign in to get a *token*, a temporary pass that lasts 24 hours:

```bash
curl -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" -d '{"password":"your-password"}'
# {"token":"..."}
```

Then send the token with every request, in a header: `Authorization: Bearer <token>`. Without it, you get a `401`.

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/v1/admin/login` | JSON body: `password`. Returns `token`. `401` for a wrong password, `503` when no password is configured. Limited to 5 attempts a minute per IP |
| `GET` | `/api/v1/admin/stats` | Counts, cache hit rate, average duration, top domains and verdicts, over the last 100 scans |
| `GET` | `/api/v1/admin/recent` | The last 100 scans (`scans`), newest first |
| `GET` | `/api/v1/admin/errors` | The last 50 check errors (`errors`), newest first |
| `GET` | `/api/v1/admin/reports` | "Wrong result" reports from users (`reports`), newest first |
| `DELETE` | `/api/v1/admin/reports/{id}` | Delete a report |
| `GET` | `/api/v1/admin/cache` | Every cache entry (`keys`), with its `prefix`, `ttl_seconds` and `value` |
| `DELETE` | `/api/v1/admin/cache/{key}` | Delete one cache entry |
| `DELETE` | `/api/v1/admin/cache` | Delete every cache entry |

Stats, recent scans and errors are kept in memory, so they start empty after a restart.

### Lists (for the browser extension)

A program can download these and look links up by itself, without sending them anywhere. The [Chrome extension](../web/chrome-extension/README.md) uses the list of known sites to skip the ones it doesn't need to check.

Both support `ETag`: send the value back as `If-None-Match`, and you get a short `304 Not Modified` unless the list has changed.

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/v1/lists/threats` | Known phishing and malware links (PhishTank, URLhaus; never OpenPhish, whose terms forbid passing it on) as sorted 8-byte SHA-256 prefixes, base64 in `prefixes`. Each link is hashed in its normalized form: no scheme, lowercase host without `www.`, one trailing slash and the fragment removed, query kept. Clients hash a link the same way and look it up locally, so nothing is sent |
| `GET` | `/api/v1/lists/known-sites` | The 10,000 most popular sites (`sites`), and the hosts on them where anyone can publish (`user_content`: Google Docs and Sites, GitHub Pages, cloud storage…), which clients should still check |

---

## Request Limit

Each visitor (IP address) can make 20 requests a minute, across the whole API. Every answer tells you how many are left:

```
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 19
X-RateLimit-Reset: <unix timestamp>
```

`Reset` is a Unix timestamp, the number of seconds since 1970.

After the limit, you get status `429`, and `retry_after` says how many seconds to wait. If these headers are missing, the cache isn't running, and there's no limit either.

On your own server you can change the limit: see [performance.md](performance.md#tuning-knobs).

---

## Errors

If something goes wrong, the status is 400 or higher, and the answer explains the problem. Some answers also have `"status": "ERROR"`.

```json
{ "error": "description of the problem" }
```
