# Security

## Admin Authentication

Access to `/admin` is protected by a password you set. The password is never stored in plain text — only a secure hash of it is kept.

### Setup

**Step 1 — Create your password hash**

Go to **https://argon2.online** and fill in:

| Field | Value |
|---|---|
| Plain Text Input | your chosen password |
| Salt | any random string (e.g. `openssl rand -base64 12`) |
| Parallelism Factor | `4` |
| Memory Cost | `65536` |
| Iterations | `3` |
| Hash Length | `32` |

Copy the **Encoded Form** output (starts with `$argon2id$`) into `server/.env`, wrapped in **single quotes** (required — the `$` signs would otherwise be interpreted as shell variables):

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

**Step 2 — Generate a signing secret**

```bash
openssl rand -hex 32
```

```
ADMIN_JWT_SECRET=<output>
```

### Logging in

Visit `/admin`, enter your password, and you'll get a session valid for 24 hours. Sessions are stored in the browser tab — closing the tab signs you out.

Login allows 5 attempts a minute per IP, separate from the API's general limit of 20 a minute. After that, it returns `429` until the minute is up. Use a long password anyway: the limit slows guessing, it doesn't stop it.

## SSRF Protection

Scanning means opening links anyone submits, so the backend must never be talked into opening an internal address: a cloud metadata service (`169.254.169.254`), the cache, or your local network.

- **The backend's own connections** (page fetches, redirects, TLS, RDAP, WHOIS) go through `SafeDialContext` in `server/internal/service/checks/safedial.go`. It resolves the name once, refuses anything that isn't a public address, and connects to the exact address it checked, so DNS can't change in between.
- **Chrome** opens connections itself, and a page can redirect or run scripts after it loads. So all its traffic goes through a small proxy inside the backend (`server/internal/service/screenshot/proxy.go`), which uses the same dialer. The proxy picks a free port and accepts connections only from Chrome.
- **The network** is a second barrier. In the Compose files Chrome sits on an internal network with no route to the internet, the cache or the metadata service. `--force-webrtc-ip-handling-policy=disable_non_proxied_udp` stops WebRTC from sending UDP around the proxy.

New code that connects to an address from a link, or from another server's answer, must use `SafeDialContext` or `NewSafeHTTPClient`.

If you run Chrome some other way, keep that flag, and make sure Chrome can reach the backend: `CHROME_URL` must point at Chrome directly, not through NAT or a load balancer. Otherwise screenshots fail (they never fall back to a direct connection).
