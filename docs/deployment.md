# Deployment

<!-- languages -->

**English** · [中文](zh/deployment.md) · [Español](es/deployment.md) · [Português (Brasil)](pt-BR/deployment.md) · [日本語](ja/deployment.md) · [Français](fr/deployment.md) · [Русский](ru/deployment.md) · [Deutsch](de/deployment.md) · [한국어](ko/deployment.md) · [Bahasa Indonesia](id/deployment.md) · [Türkçe](tr/deployment.md) · [Tiếng Việt](vi/deployment.md)

<!-- /languages -->

This page shows you how to put url.vet on a server, so other people can use it at your own web address with a secure `https://` connection.

It takes about an hour. You'll type commands into the server, but you can copy all of them from here. If you only want url.vet on your own computer, follow [Setup](setup.md) instead.

## What you need

- **A server.** This is a computer that's always on, rented from a company such as DigitalOcean or Hetzner. Choose one with Ubuntu 22.04 (or Debian 12) or newer and at least 2 GB of memory.
- **A domain name**, such as `yourdomain.com`.
- **Docker** on the server, version 24 or newer. Follow [Docker's instructions](https://docs.docker.com/engine/install/).
- **git**, **make** and **openssl**: `sudo apt install -y git make openssl`

### Point your domain at the server

You need two addresses, one for the website and one for the backend that does the checking:

| Address | Used for |
|---|---|
| `yourdomain.com` | The website |
| `api.yourdomain.com` | The backend (the API) |

Where you manage your domain, open the DNS settings and add an **A record** for each one, with your server's IP address as the value. It can take a few minutes to an hour to work.

Everywhere on this page, replace `yourdomain.com` with your own domain.

---

## 1. Clone and configure

Connect to your server with `ssh`, then download url.vet:

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

**Create the backend's settings file:**

```bash
cp server/.env.example server/.env
```

Open it with `nano server/.env` and change these five lines. Leave the others as they are. To save, press `Ctrl+O`, then `Enter`. To close, press `Ctrl+X`.

```env
ENV=PROD
CORS_ALLOWED_ORIGINS=https://yourdomain.com
ADMIN_PASSWORD_HASH='<your password hash>'
ADMIN_JWT_SECRET=<a random secret>
LOG_DIR=data/logs
```

| Setting | What to put there |
|---|---|
| `ENV` | `PROD`, for a real server |
| `CORS_ALLOWED_ORIGINS` | Your website's address, with `https://` and without a `/` at the end |
| `ADMIN_PASSWORD_HASH` | A scrambled version of your admin password. See [how to make it](security.md#setup) |
| `ADMIN_JWT_SECRET` | The output of `openssl rand -hex 32` |
| `LOG_DIR` | `data/logs`, so your logs are kept when you update |

**Create a password for the cache.** This command makes a random one and saves it:

```bash
echo "CACHE_PASSWORD=$(openssl rand -hex 32)" > docker/prod/.env
```

**Tell the website where the backend is:**

```bash
echo "PUBLIC_BASE_URL=https://api.yourdomain.com/api/v1" > web/website/.env
```

Don't skip this one. Without it, the website opens but every check fails.

**Add more threat lists (optional).** url.vet already uses PhishTank's list of known phishing links. You can add others with free keys. See [Threat feeds](configuration.md#threat-feeds-also-serverenv), and check each one's rules on who may use it.

> **Keep your secrets private.** Your settings are copied into the Docker images when url.vet is built. Don't upload the backend image to a public place such as Docker Hub.

---

## 2. Start the stack

```bash
make start
```

The first time takes a few minutes. It starts four parts, called containers: the website, the backend, the cache, and a Chrome browser that takes page previews.

Check that all four are running:

```bash
docker compose -f docker/prod/docker-compose.prod.yml ps
```

You should see `urlvet-web`, `urlvet-backend`, `urlvet-valkey` and `urlvet-chrome`. Then check that the backend answers:

```bash
curl http://localhost:8080/health
```

You should see `{"status":"ok"}`. If not, see [Troubleshooting](troubleshooting.md).

---

## 3. Reverse proxy (Caddy)

url.vet is now running, but only inside your server. A *reverse proxy* is the front door: it receives visitors at your web address, sets up the secure `https://` connection and passes them to url.vet.

We recommend [Caddy](https://caddyserver.com), because it gets and renews the security certificates for you.

**Install Caddy** on the server itself, not in Docker:

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install caddy
```

**Tell it about your two addresses.** Open its settings with `sudo nano /etc/caddy/Caddyfile`, delete what's there and paste this, using your own domain:

```
yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080
}
```

**Load the new settings:**

```bash
sudo systemctl reload caddy
```

Now open `https://yourdomain.com` and check a link. The first visit can take a few seconds while Caddy gets the certificate.

Now [set up the firewall](#5-firewall). Skip the next part unless you use Cloudflare.

### Behind Cloudflare

You only need this if you use Cloudflare with the orange cloud switched on.

**Why:** visitors then reach your server through Cloudflare, so Caddy sees Cloudflare's addresses instead of theirs. url.vet limits how many requests each address can make, so strangers would share one limit and block each other. These settings pass on each visitor's real address.

Use this as your whole Caddyfile. It needs Caddy 2.7 or newer:

```
{
    servers {
        # Cloudflare's ranges from https://www.cloudflare.com/ips/ (they rarely
        # change; check that page when upgrading).
        trusted_proxies static 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32
        client_ip_headers CF-Connecting-IP
    }
}

yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080 {
        # {client_ip} is CF-Connecting-IP for requests from Cloudflare and
        # the connecting address for anything else, so a request sent
        # straight to the server can't claim another IP.
        header_up X-Forwarded-For {client_ip}
    }
}
```

Then run `sudo systemctl reload caddy`. You don't need to change anything in url.vet.

- **Don't set `TRUSTED_PLATFORM=cloudflare`** with this setup. It would let anyone who connects straight to your server fake their address.
- Cloudflare's address list rarely changes, but compare it with [their page](https://www.cloudflare.com/ips/) when you update. If you build Caddy with the [caddy-cloudflare-ip](https://github.com/WeidiDeng/caddy-cloudflare-ip) module, `trusted_proxies cloudflare` keeps the list up to date for you.

---

## 4. Nginx alternative

Skip this if you use Caddy. If you already use nginx, use these settings instead:

```nginx
server {
    listen 80;
    server_name yourdomain.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

server {
    listen 443 ssl;
    server_name api.yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/api.yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        # Required: without it nginx passes on whatever X-Forwarded-For the
        # client sent, and the backend reads that first.
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

Get the certificates with [Certbot](https://certbot.eff.org), which is free:

```bash
sudo certbot --nginx -d yourdomain.com -d api.yourdomain.com
```

**If you use Cloudflare**, nginx also needs to learn each visitor's real address. Use its [realip module](https://nginx.org/en/docs/http/ngx_http_realip_module.html): add one `set_real_ip_from` line for each [Cloudflare range](https://www.cloudflare.com/ips/), then `real_ip_header CF-Connecting-IP;`.

---

## 5. Firewall

A firewall decides which *ports*, or doors, on your server are open to the internet. Visitors need only two: **80** and **443**. You also need **22** to connect to the server yourself. Everything else should be closed.

**Use the firewall in your hosting company's control panel.** Allow incoming traffic on ports 22, 80 and 443, and block the rest. Leave outgoing traffic open, because url.vet has to visit the sites it checks.

> **Linux's own firewall (UFW) isn't enough here.** Docker goes around it, so ports 8080 and 3000 stay open even if UFW says they're closed.

If your hosting company has no firewall, close those two ports in `docker/prod/docker-compose.prod.yml`. Change `"8080:8080"` to `"127.0.0.1:8080:8080"` and `"3000:80"` to `"127.0.0.1:3000:80"`, then run `make start`. Caddy and nginx can still reach them, because they're on the same server. If a later `git pull` complains about this file, run `git stash`, `git pull` and `git stash pop` to update and keep your change.

You can use UFW as well, for everything outside Docker. Allow port 22 first, or you'll lock yourself out:

```bash
sudo ufw allow 22/tcp    # your own connection to the server
sudo ufw allow 80/tcp    # http
sudo ufw allow 443/tcp   # https
sudo ufw enable
```

**If you use `TRUSTED_PLATFORM`, make sure only that platform can reach the backend, for example with a firewall that allows only its IP ranges.** Most people don't use this setting. It's for when a service such as Cloudflare connects straight to the backend, with no Caddy or nginx on your server. For Cloudflare, allow ports 80 and 443 only from [Cloudflare's addresses](https://www.cloudflare.com/ips/). Otherwise anyone who finds your server's IP address can fake theirs and get around the request limit.

---

## 6. Updates

1. Read the [changelog](../CHANGELOG.md) to see what's new.
2. If the middle number of the version changes, such as `0.4` to `0.5`, [make a backup](maintenance.md#backup-and-restore) first. These versions may need you to change a setting.
3. Update:

```bash
git pull
make start
```

The site is briefly unavailable while it restarts.

To update only the backend:

```bash
docker compose -f docker/prod/docker-compose.prod.yml up -d --build backend
```

---

## 7. Monitoring

To see what url.vet is doing right now, run this and press `Ctrl+C` to leave:

```bash
make logs
```

If you use [Prometheus](https://prometheus.io) to draw graphs of your servers, it can read url.vet's numbers from `http://localhost:8080/metrics`. That address works only from the server itself or a private network; anyone else gets a "not found" page. The [Performance page](performance.md#prometheus-metrics) lists the numbers.

## What next?

- [Maintenance](maintenance.md): backups, logs and clearing saved results
- [Troubleshooting](troubleshooting.md): when something doesn't work
