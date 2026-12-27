# Maintenance

<!-- languages -->

**English** · [中文](zh/maintenance.md) · [Español](es/maintenance.md) · [Português (Brasil)](pt-BR/maintenance.md) · [日本語](ja/maintenance.md) · [Français](fr/maintenance.md) · [Русский](ru/maintenance.md) · [Deutsch](de/maintenance.md) · [한국어](ko/maintenance.md) · [Bahasa Indonesia](id/maintenance.md) · [Türkçe](tr/maintenance.md) · [Tiếng Việt](vi/maintenance.md)

<!-- /languages -->

This page covers the jobs that keep your copy of url.vet healthy: backups, updates, logs and clearing old results.

url.vet mostly looks after itself. If you do only one thing from this page, [make backups](#backup-and-restore).

| Job | How often |
|---|---|
| [Back up](#backup-and-restore) | Every week, and before big updates |
| [Update url.vet](#updates) | When a new version comes out |
| [Delete old logs](#delete-old-logs) | Set it up once and forget it |
| [Refresh the list of popular sites](#domain-rank-list) | Every few months |

Run the commands from the `urlvet` folder on your server.

---

## Backup and restore

### What to back up

| What | Where it is | Back it up? |
|---|---|---|
| Your settings | `server/.env`, `docker/prod/.env`, `web/website/.env` | **Yes.** Keep the copy private, because it holds your passwords |
| Reports from users, logs and threat lists | A Docker volume called `prod_backend_data` | **Yes.** Reports can't be recovered if they're lost |
| Saved results | A Docker volume called `prod_valkey_data` | No. They come back as people check links |

A *Docker volume* is a storage area that Docker looks after for you.

### Make a backup

First, check the volume's name:

```bash
docker volume ls
```

Look for `prod_backend_data`. If yours is different, use your name in the commands below. This matters: with a wrong name, Docker doesn't show an error. It quietly creates an empty volume and backs that up.

Then save everything into one file:

```bash
docker run --rm \
  -v prod_backend_data:/data:ro \
  -v "$PWD":/backup \
  alpine tar czf /backup/urlvet-data-$(date +%Y%m%d).tar.gz -C /data .
```

This creates a file such as `urlvet-data-20260131.tar.gz` in the folder you're in. Check that it isn't empty:

```bash
tar tzf urlvet-data-$(date +%Y%m%d).tar.gz | head
```

You should see names such as `./feeds/`, and `./reports.jsonl` if anyone has sent a report. Copy the file to another computer: a backup on the same server doesn't help if the server breaks.

### Restore a backup

This replaces the current files with the ones from the backup. Change `YYYYMMDD` to your backup's date:

```bash
docker stop urlvet-backend
docker run --rm \
  -v prod_backend_data:/data \
  -v "$PWD":/backup:ro \
  alpine tar xzf /backup/urlvet-data-YYYYMMDD.tar.gz -C /data
docker start urlvet-backend
```

---

## Updates

```bash
git pull
make start
```

Read [Deployment: Updates](deployment.md#6-updates) first for what to check.

The Chrome browser that takes page previews is updated separately. Update it now and then, because new versions fix security problems:

```bash
docker pull chromedp/headless-shell:latest
docker compose -f docker/prod/docker-compose.prod.yml up -d chrome
```

---

## Cache management

The *cache* is where url.vet remembers recent results, so checking the same link twice is instant. It empties itself over time. Clear it yourself when you've changed how url.vet detects things and want to see the difference right away.

### The easy way

Open `/admin` on your website, sign in and go to the **Cache** tab. You can delete one result or all of them. Deleting them is safe: url.vet just checks the links again.

### From the command line

This needs a small tool called `jq` (`sudo apt install jq`). First sign in, using your own admin password:

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" \
  -d '{"password":"your-password"}' | jq -r '.token')
```

Then delete everything:

```bash
curl -X DELETE http://localhost:8080/api/v1/admin/cache \
  -H "Authorization: Bearer $TOKEN"
```

Or only the result for one link:

```bash
curl -X DELETE "http://localhost:8080/api/v1/admin/cache/analyze_result:https://example.com" \
  -H "Authorization: Bearer $TOKEN"
```

### How long things are remembered

| What | How long | Name in the cache |
|---|---|---|
| Finished result | 24 hours | `analyze_result:` |
| Domain registration (age, registrar) | 24 hours | `whois_lookup:` |
| Security certificate | 24 hours | `tls_combined:` |
| Popularity rank | 24 hours | `domain_rank:` |
| Page content | 3 hours | `content_check:` |
| Redirects and page status | 3 hours | `http_combined:` |
| DNS records | 3 hours | `dns_validity:` |
| IP addresses | 3 hours | `ip_resolution:` |
| PhishTank's answer (asked only while its list isn't loaded) | 3 hours | `phishtank:` |
| Google Safe Browsing | 1 hour | `safe_browsing:` |
| Google Web Risk | 1 hour | `webrisk:` |

Developers can change these times in `server/internal/constants/ttls.go`.

### Looking inside the cache

For developers. This opens the cache's own command line:

```bash
docker exec -it urlvet-valkey redis-cli
```

```
SCAN 0 MATCH analyze_result:* COUNT 100      find saved results
TTL "analyze_result:https://example.com"     seconds until it's forgotten
DEL "analyze_result:https://example.com"     delete it
INFO memory                                  how much memory is used
```

---

## Log management

Logs are the messages url.vet writes while it runs. They help you find out what went wrong. IP addresses and full links are left out, to protect people's privacy.

### See the logs

```bash
make logs          # press Ctrl+C to leave
```

### Log files

If `LOG_DIR=data/logs` is set in `server/.env`, url.vet also saves one log file per day. To read today's:

```bash
docker exec urlvet-backend sh -c 'cat data/logs/$(date -u +%Y-%m/%d).log'
```

To copy all of them to the folder you're in:

```bash
docker cp urlvet-backend:/app/data/logs ./urlvet-logs
```

Use exactly `data/logs` on a server. Files saved anywhere else are lost at the next update. The development version can use `LOG_DIR=logs`, which saves them in `server/logs/`.

### Delete old logs

url.vet never deletes its log files, so they slowly fill the disk. This deletes files older than 30 days:

```bash
docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

To do it every night at 3:00, run `crontab -e` and add this line at the end:

```cron
0 3 * * * docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Docker keeps its own copy of the messages, which also grows. You can limit it with [Docker's log settings](https://docs.docker.com/engine/logging/configure/).

---

## Is everything working?

```bash
# Does the backend answer? You should see {"status":"ok"}
curl http://localhost:8080/health

# Are all four parts running?
docker compose -f docker/prod/docker-compose.prod.yml ps

# How much memory and processor time are they using?
docker stats --no-stream
```

---

## Updating data files

url.vet decides partly by comparing links with lists.

### Threat lists

These are lists of known phishing and malware links. **They update themselves**, so you don't have to do anything. To see when that last happened:

```bash
docker logs urlvet-backend 2>&1 | grep "threat feed"
```

If a download fails, url.vet keeps using the last copy and tries again after 30 minutes. To force a new download, delete the list's file and restart, for example for URLhaus:

```bash
docker exec urlvet-backend rm data/feeds/urlhaus.txt
docker restart urlvet-backend
```

Don't do this repeatedly for PhishTank. Without a key, it allows only a few downloads a day.

### Domain rank list

This is a list of the million most popular websites, from [Tranco](https://tranco-list.eu). Popular sites are less likely to be phishing. To get the latest list:

```bash
make update-ranks
make start-b
```

The first command downloads and checks the list. The second rebuilds the backend with it. Old ranks can stay in the cache for up to a day.

### Brand list

This and the next section are for developers.

The brand list helps url.vet notice pages that pretend to be a known company. It has more than 500 brands and lives in `server/internal/constants/brands.go`. After changing it, rebuild with `make start-b`; the development version reloads by itself.

Each brand can have:

- `TitleKeywords`: phrases that mean a page claims to be the brand, wherever they appear ("paypal", "banco santander", "vodafone login")
- `Names`: short names that ordinary sites use too ("vodafone", "amazon"). They count only on pages that ask for a login or payment, or on free hosting. If a brand's name is also an everyday word, a place or a kind of product, put it here and not in `TitleKeywords`
- `OfficialDomains`: the brand's main domains, including the ones for each country. If one is missing, the real site looks like a fake. url.vet also looks for these names inside other domains, so list only domains whose name *is* the brand
- `AlsoOfficial`: the brand's other domains, such as Google's `research.google`. They count as the brand's own, but url.vet doesn't look for their names elsewhere. Put a domain here if its name is an ordinary word, like "research"
- `Platforms`: places where the brand lets anyone publish, such as Google's `blogspot.com`. A page there doesn't count as the brand's own
- `ExactTitles`: whole page titles that belong to the brand's login page but are too general to match as part of a longer title ("Sign in to your account" is Microsoft's)
- `TitlePatterns`: regular expressions, for titles with a recognisable shape ("<name> :: Steam Profile")
- `OwnNames`: for groups whose members have their own domains, such as `sparkasse-hannover.de`

Changes to brands apply to page content that's already saved, but a finished result stays the same for up to 24 hours unless you clear it.

Looking for misspelled names (typosquatting) uses the 5,000 most popular sites from the rank list instead.

### Hosting, shortener and upload-host lists

Also in `server/internal/constants/`:

- `trusted_hosting_platforms.go` and `customer_site_hosts.go` — services whose subdomains belong to customers. A customer site doesn't inherit the provider's rank or age. Add a provider here when it isn't on the Public Suffix List; `ProviderSubdomains` keeps the provider's own subdomains (`account.squarespace.com`) as the provider's. `IPHostnameServices` (also in `customer_site_hosts.go`) are names that stand for an IP address (`1-2-3-4.sslip.io`, cPanel's `cprapid.com`), scored like a raw IP
- `provider_service_hosts.go` — a provider's own endpoints on those suffixes
- `user_upload_hosts.go` — where anyone can upload files
- `url_shorteners.go` — short-link services; `ShortLinkPaths` for sites where only some paths redirect (email click tracking, Flowcode QR codes); `UserPageHosts` for services that give each user a page under a path (`linktr.ee/someone`), which doesn't inherit the service's rank

To find providers missing from these lists, match a phishing feed against the top-1M rank list and look for ranked domains with many different subdomains, or many short random paths, in the feed.
