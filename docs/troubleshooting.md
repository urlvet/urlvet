# Troubleshooting

<!-- languages -->

**English** · [中文](zh/troubleshooting.md) · [Español](es/troubleshooting.md) · [Português (Brasil)](pt-BR/troubleshooting.md) · [日本語](ja/troubleshooting.md) · [Français](fr/troubleshooting.md) · [Русский](ru/troubleshooting.md) · [Deutsch](de/troubleshooting.md) · [한국어](ko/troubleshooting.md) · [Bahasa Indonesia](id/troubleshooting.md) · [Türkçe](tr/troubleshooting.md) · [Tiếng Việt](vi/troubleshooting.md)

<!-- /languages -->

Find your problem below and follow the steps. Each heading is what you see on the screen.

**Not sure what's wrong?** Look at the logs, the messages url.vet writes while it runs. The last few lines usually name the problem.

```bash
make logs        # press Ctrl+C to leave
```

For the development version, use `make dev-logs`.

## url.vet won't start

### `"/app/.env": not found`

**Why:** your settings file is missing.

**Fix:** create it, then add your secrets as described in [Setup, step 3](setup.md#step-3-add-two-secrets).

```bash
cp server/.env.example server/.env
```

### `ADMIN_JWT_SECRET is not set`

**Why:** a required secret is empty, so the backend stops and tries again, over and over.

**Fix:** run `openssl rand -hex 32`, paste the result after `ADMIN_JWT_SECRET=` in `server/.env`, then run `make start`.

### `permission denied` when connecting to Docker

**Why:** on Linux, only certain users may use Docker.

**Fix:** add yourself to that group, then sign out and in again. Do this only for people you trust, because it gives full control of the computer:

```bash
sudo usermod -aG docker $USER
```

### `Cannot connect to the Docker daemon`

**Why:** Docker isn't running.

**Fix:** open Docker Desktop and wait until it says it's running. On a Linux server, run `sudo systemctl start docker`.

### `port is already allocated`

**Why:** another program is using the same port. A port is like a door number, and only one program can use each one. url.vet needs 8080 and 3000.

**Fix:** it's often the other version of url.vet. Stop both with `make down` and `make dev-down`, then try again. If that doesn't help, run `docker ps` and look for `8080` or `3000` in the list.

### I changed a setting and nothing happened

**Why:** settings are copied in when url.vet is built, so restarting isn't enough.

**Fix:** run `make start`, which builds it again.

## The website opens, but checks fail

First, see if the backend is running:

```bash
curl http://localhost:8080/health
```

If you don't see `{"status":"ok"}`, look at the logs. If you do, the website can't reach the backend. To find out why, open the website, press `F12`, choose the **Network** tab and check a link. The failed request appears in red.

### The red request goes to `localhost`, but the site is on the internet

**Why:** the website was never told your API's address, so it looks for it on each visitor's own computer.

**Fix:** put the address in `web/website/.env`, then run `make start`. See [Deployment](deployment.md#1-clone-and-configure).

### It says `CORS`, or `403`

**Why:** the backend only accepts requests from websites on its list, and yours isn't on it.

**Fix:** in `server/.env`, set `CORS_ALLOWED_ORIGINS` to your website's address, such as `https://yourdomain.com`. Include `https://` and leave out the final `/`. Then run `make start`.

### It says `mixed content`

**Why:** your website uses `https://`, but it was given an API address starting with `http://`. Browsers block that.

**Fix:** use the `https://` address in `web/website/.env`, then run `make start`.

## Results

### The page preview is missing

The verdict is still correct, because previews are made separately. Some websites block automatic visitors, so a few missing previews are normal.

If *every* preview is missing, run `docker ps` and check that `urlvet-chrome` is in the list. If it isn't, run `make up`.

### The result says some checks didn't finish

A website or service took too long to answer. Check the link again; unfinished results aren't saved, so you'll get a fresh one.

If it happens with every link, your server's firewall may be blocking outgoing traffic. url.vet needs outgoing ports 53, 80, 443 and 43.

### I changed a detection rule, but the result is the same

Results are saved for 24 hours. [Clear the saved results](maintenance.md#cache-management) and check again.

### The verdict is wrong

Sorry about that. Use the report button on the result page, or [tell us on GitHub](https://github.com/urlvet/urlvet/issues) and include the link.

## Limits

### Everyone gets "too many requests" at the same time

**Why:** the backend thinks all your visitors are one person, usually because it sees your proxy's address instead of theirs.

**Fix:** see [Client IP and rate limiting](configuration.md#client-ip-and-rate-limiting).

### The logs say `rate limiting disabled`

**Why:** the backend couldn't reach the cache when it started, so it isn't limiting requests.

**Fix:** run `docker ps` and check that `urlvet-valkey` says `healthy`. Then restart the backend:

```bash
docker compose -f docker/prod/docker-compose.prod.yml restart backend
```

## Admin page

### `admin access not configured`

You haven't set a password yet. See [Security](security.md#setup).

### My password is correct, but it's rejected

Open `server/.env` and check that the hash has single quotes around it:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Fix it if needed, then run `make start`.

## Still stuck?

Ask in [Discussions](https://github.com/urlvet/urlvet/discussions). Tell us what you did, what you expected and what happened, and include the last lines of the logs. **Remove passwords and secrets first.**

If you think you've found a security problem, [report it privately](../.github/SECURITY.md) instead.
