# Security Policy

<!-- languages -->

**English** · [中文](../docs/zh/security-policy.md) · [Español](../docs/es/security-policy.md) · [Português (Brasil)](../docs/pt-BR/security-policy.md) · [日本語](../docs/ja/security-policy.md) · [Français](../docs/fr/security-policy.md) · [Русский](../docs/ru/security-policy.md) · [Deutsch](../docs/de/security-policy.md) · [한국어](../docs/ko/security-policy.md) · [Bahasa Indonesia](../docs/id/security-policy.md) · [Türkçe](../docs/tr/security-policy.md) · [Tiếng Việt](../docs/vi/security-policy.md)

<!-- /languages -->

A security problem is a mistake in url.vet that someone could use to do harm: to read private information, for example, or to take over a server. If you find one, thank you for telling us.

## Reporting a Vulnerability

**Please tell us privately. Don't open a public issue or pull request**, because others could use the problem before it's fixed.

- **Best way:** [report it on GitHub](https://github.com/urlvet/urlvet/security/advisories/new). Only the people who maintain url.vet can see it.
- **Or email** [hi@url.vet](mailto:hi@url.vet) with "Security" in the subject. If you hear nothing within 3 days, check your spam folder, then write again or use GitHub.

Please tell us:

- what the problem is, and what someone could do with it
- how to make it happen, step by step, with an example if you have one
- which version you tested, and how it was running (with Docker, behind Cloudflare and so on)

## What happens next

1. **Within 3 days,** we reply to say we've received it.
2. We try it ourselves and tell you what we find.
3. We fix it and keep you up to date. We aim to release the fix within 30 days of confirming the problem.
4. We publish a [security advisory](https://github.com/urlvet/urlvet/security/advisories), a public notice that explains the problem, and request an official number (CVE) if it's serious enough. We thank you by name, unless you'd rather we didn't.

Please keep the details to yourself until the advisory is out. After that, you're welcome to write about it.

## What counts

**Yes:** the backend, the website, the Chrome extension, and the Docker files in this repository.

**No:**

- Settings that the website shows on purpose, such as the `PUBLIC_*` values in `/_app/env.js`
- Problems that only happen when url.vet is set up incorrectly, unless our own docs told you to do it that way
- Flooding the site with traffic
- Reports from automatic scanning tools, without an example that really works

## If you run your own copy

- Keep it [up to date](../docs/deployment.md#6-updates). Use the latest version from the `main` branch.
- Put a proxy such as Caddy in front of it, and don't open ports `8080`, `3000`, `6379` or `9222` to the internet. [Deployment](../docs/deployment.md) shows how.
- If Cloudflare or another service connects straight to the backend, you need [one more setting](../docs/configuration.md#client-ip-and-rate-limiting).
- If you use `TRUSTED_PLATFORM`, make sure only that platform can reach the backend, for example with a firewall that allows only its IP ranges.
