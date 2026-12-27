# Security

<!-- languages -->

**English** · [中文](zh/security.md) · [Español](es/security.md) · [Português (Brasil)](pt-BR/security.md) · [日本語](ja/security.md) · [Français](fr/security.md) · [Русский](ru/security.md) · [Deutsch](de/security.md) · [한국어](ko/security.md) · [Bahasa Indonesia](id/security.md) · [Türkçe](tr/security.md) · [Tiếng Việt](vi/security.md)

<!-- /languages -->

This page covers two things: setting the admin password, and how url.vet stops dangerous links from harming your server.

Found a security problem? Please [report it privately](../.github/SECURITY.md).

## Admin Authentication

The admin page (`/admin` on your website) shows recent checks, errors and reports from users. It's protected by one password that you choose.

url.vet never stores the password itself. It stores a *hash*: a scrambled version that can be used to check a password but can't be turned back into it. If someone sees the hash, they still don't have your password.

### Setup

**Step 1: Turn your password into a hash**

Choose a long password; four or more random words work well. Then pick one of these two ways. Both give you the same kind of hash.

| | Good for |
|---|---|
| [Option A: a website](#option-a-use-a-website) | The easiest way. No commands |
| [Option B: the terminal](#option-b-use-the-terminal) | The most private way. Your password never leaves your computer. For Mac, Linux and WSL |

#### Option A: use a website

> **Use a new password that you don't use anywhere else.** You're typing it into a website that url.vet doesn't run. For a public server, we recommend Option B.

1. Open [argon2.online](https://argon2.online).
2. Fill in the form:

   | Field | What to enter |
   |---|---|
   | Plain Text Input | Your password |
   | Salt | About 16 random letters and numbers. You don't need to remember them |
   | Parallelism Factor | `4` |
   | Memory Cost | `65536` |
   | Iterations | `3` |
   | Hash Length | `32` |

3. If you can choose a type, choose **Argon2id**.
4. Generate the hash and copy the **Encoded Form**. It must start with `$argon2id$`. If it starts with `$argon2i$` or `$argon2d$`, change the type to Argon2id and try again.

Now go to Step 2.

#### Option B: use the terminal

Run these commands one at a time:

```bash
read -rs PW
```

Type your password and press Enter. Nothing appears on the screen while you type. That's normal.

```bash
printf %s "$PW" | docker run --rm -i alpine sh -c \
  'apk add -q argon2 && argon2 "$(head -c 16 /dev/urandom | base64)" -id -t 3 -m 16 -p 4 -l 32 -e'
```

This prints the hash, one long line starting with `$argon2id$`. Copy all of it. Then make the terminal forget your password:

```bash
unset PW
```

**Step 2: Save the hash**

Open `server/.env`, find `ADMIN_PASSWORD_HASH`, and paste the hash between the single quotes:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Keep the single quotes. Without them, part of the hash is lost and your password won't work.

**Step 3: Check that you have a signing secret**

In the same file, `ADMIN_JWT_SECRET` must have a value. If you followed the [setup guide](setup.md#step-3-add-two-secrets), it already does. If not, run `openssl rand -hex 32` and paste the result after the `=`.

url.vet uses this secret to recognise you after you sign in. If you change it later, everyone is signed out.

**Step 4: Restart with the new settings**

```bash
make start
```

On Windows, use the [Windows command](setup.md#run-it-on-windows). For the development version, use `make dev-restart`.

### Logging in

Open `/admin` on your website and enter your password. You stay signed in for 24 hours, or until you close the tab.

After 5 attempts in a minute, you have to wait until the minute is over. This slows down anyone trying to guess your password, but it doesn't stop them, so a long password still matters.

## SSRF Protection

**The danger.** url.vet opens links that strangers send it. Someone could send a link that points *inside* your network, such as your router's settings page, and try to make url.vet show them something private. This trick is called *server-side request forgery*, or SSRF.

**The protection.** url.vet only connects to addresses on the public internet. There are three layers:

1. **Every connection is checked.** Before the backend connects anywhere, it looks up the address and refuses if it's private. It then connects to exactly the address it checked, so the address can't be swapped in between.
2. **Chrome is checked too.** Page previews are taken by a real Chrome browser, and a page can try to load other addresses after it opens. All of Chrome's traffic goes through a filter in the backend that applies the same rule.
3. **Chrome is locked in.** It runs on its own private Docker network, with no way to reach the internet, the cache or your other services except through that filter.

## Website protection

The website gives browsers two extra rules:

- **Other websites can't show url.vet inside their own pages.** Otherwise, someone could hide the admin page under a page of theirs and trick you into clicking it.
- **Only the website's own scripts may run.** If someone managed to sneak code into a page, the browser would refuse to run it.

## For developers

- The check is `SafeDialContext` in `server/internal/service/checks/safedial.go`. New code that connects to an address taken from a link, or from another server's answer, must use `SafeDialContext` or `NewSafeHTTPClient`.
- Chrome's filter is in `server/internal/service/screenshot/proxy.go`. It picks a free port and accepts connections only from Chrome.
- If you run Chrome yourself, start it with `--force-webrtc-ip-handling-policy=disable_non_proxied_udp`, which stops one kind of traffic (WebRTC) from going around the filter.
- `CHROME_URL` must point directly at Chrome, not through NAT or a load balancer, because Chrome has to be able to connect back to the backend. If it can't, previews fail. They never fall back to an unfiltered connection.
- The website's security headers are in `web/website/src/hooks.server.ts`, and in `docker/prod/Caddyfile` for Docker. Keep the two the same. The script rule (CSP) is in `web/website/vite.config.ts`. If the website ever needs a script from somewhere else, add its address there.
