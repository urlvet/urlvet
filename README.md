<div align="center">

# url.vet

**sketchy link? just url.vet it**

**Website: [url.vet](https://url.vet)**


Not sure if a link is safe? Paste it into url.vet. It visits the page for you, looks for signs of a scam, and gives you a score, a clear verdict and a picture of the page, with every reason in plain English.

**Free and open source · No sign-up · Website, Chrome extension and API · Run your own copy with Docker**

> An open-source alternative to VirusTotal, CheckPhish and URLScan.io that you can run yourself


[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Svelte](https://img.shields.io/badge/Svelte-5-orange?logo=svelte)](https://svelte.dev)
[![License](https://img.shields.io/badge/License-AGPL--3-blue.svg)](LICENSE)
[![GitHub stars](https://img.shields.io/github/stars/urlvet/urlvet?style=social)](https://github.com/urlvet/urlvet)
[![Last Commit](https://img.shields.io/github/last-commit/urlvet/urlvet)](https://github.com/urlvet/urlvet/commits/main)

<!-- languages -->

**English** · [中文](docs/readme/README.zh.md) · [Español](docs/readme/README.es.md) · [Português (Brasil)](docs/readme/README.pt-BR.md) · [日本語](docs/readme/README.ja.md) · [Français](docs/readme/README.fr.md) · [Русский](docs/readme/README.ru.md) · [Deutsch](docs/readme/README.de.md) · [한국어](docs/readme/README.ko.md) · [Bahasa Indonesia](docs/readme/README.id.md) · [Türkçe](docs/readme/README.tr.md) · [Tiếng Việt](docs/readme/README.vi.md)

<!-- /languages -->

[⚡ Quick Start](#quick-start) · [⚙️ How It Works](#how-it-works) · [🏛 The Parts](#the-parts) · [📚 Docs](#documentation) · [🤝 Contributing](#contributing)

<sub>Also known as URLvet · Previously known as SafeSurf</sub>

</div>

---

## See It in Action

![Phishing Detection Demo](assets/demo.gif)

Try it at **[url.vet](https://url.vet)**. It's free, and you don't need an account.


## Quick Start

**Just want to check a link?** Go to [url.vet](https://url.vet). There's nothing to install.

**Want to run your own copy?** You need [Docker](https://docs.docker.com/get-started/get-docker/), a free program that runs url.vet and everything it needs. Then open a terminal and follow these steps.

**1. Download url.vet and create your settings files:**

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

**2. Add two secrets.** Run `openssl rand -hex 32` twice to make two random passwords. Put one after `ADMIN_JWT_SECRET=` in the file `server/.env`, and the other after `CACHE_PASSWORD=` in the file `docker/prod/.env`.

**3. Start it.** The first time takes a few minutes:

```bash
make start
```

**4. Open [localhost:3000](http://localhost:3000)** in your browser and check a link.

New to this? The [setup guide](docs/setup.md) explains every step, including Windows. If something goes wrong, see [Troubleshooting](docs/troubleshooting.md). To let others use your copy over the internet, see [Deployment](docs/deployment.md).


## What You Get

- **A clear answer:** Safe, Suspicious or Risky, with a score from 0 to 100
- **The reasons:** everything url.vet found, in plain English
- **A picture of the page,** so you don't have to open it yourself
- **Live checks:** url.vet looks at the page as it is now, not only at old reports
- **Privacy:** no account, no cookies, no trackers


## How It Compares

These tools are good at different things:

| | url.vet | VirusTotal | Google Safe Browsing | urlscan.io |
|---|---|---|---|---|
| **Best for** | Finding out if a link is safe, and why | Second opinions from many security companies | Automatic warnings while you browse | Studying exactly what a page does |
| **How it decides** | Rules anyone can read, plus threat lists | 70+ scanners and blocklists | Google's own lists | Its own scans and research, including AI |
| **What you get** | A verdict, with reasons in plain English | Each scanner's verdict, and technical details | The type of threat, if the link is listed | A detailed technical report |
| **Picture of the page** | ✅ | ❌ | ❌ | ✅ |
| **Privacy of your checks** | Never published. Saved results are deleted after 24 hours | Reports are shared with its community and partners | Apps can check without sending Google the full link | Depends on the visibility you choose |
| **Browser protection** | Chrome extension warns you about risky pages¹ | Extension checks links when you ask | Built into Chrome and other browsers | Extension for Chrome and Firefox |
| **Checks files too** | ❌ | ✅ | ❌ | ❌ |
| **Open source, and you can run your own** | ✅ | ❌ | ❌ | ❌ |

¹ Installed [from this repository](web/chrome-extension/README.md) for now.

**When to use something else:** choose VirusTotal to check a file or see what many scanners think, and urlscan.io to investigate a page in depth. Keep your browser's built-in protection on, whichever you use. For a link that really matters, check more than one.

<sub>Checked in December 2026 against the documentation of [VirusTotal](https://docs.virustotal.com/docs/how-it-works), [Safe Browsing](https://developers.google.com/safe-browsing/reference) and [urlscan.io](https://urlscan.io/about/). Something wrong or out of date? [Tell us](https://github.com/urlvet/urlvet/issues).</sub>


## Who It's For

- **Anyone** who got a strange link in a message or email
- **People who care about privacy.** Our logs leave out your IP address and the full links you check. The website you check sees our server, never you
- **Developers** who want to check links in their own programs
- **Security teams and researchers**


## Vetty

Vetty is the paperclip in the corner of the website. He shows you around and helps you understand your results. He's inspired by Clippy, the paperclip helper from old office software.


## Use It from Your Own Program

url.vet has an API, a way for other programs to check links. Send it a link:

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

You get back the verdict and the reasons, inside `result`. This is a shortened example:

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "good_reasons": ["Long-standing domain history (31 years 2 months)."],
      "neutral_reasons": ["No email server configured for this domain."],
      "bad_reasons": null
    }
  },
  "incomplete": false
}
```

See the [API reference](docs/api.md) for everything it returns.


## How It Works

url.vet runs 21 checks at the same time and looks for 39 signs, good and bad. Each one adds trust or risk, and together they make the score:

| Score | Verdict | What it means |
|---|---|---|
| 65 to 100 | **Safe** | Nothing worrying was found, and there are good signs |
| 30 to 64 | **Suspicious** | Be careful. Something is off, or too little is known |
| 0 to 29 | **Risky** | Strong warning signs. Don't enter any information |

A link that url.vet knows nothing about starts in the middle, at 50. Short links, such as `bit.ly/abc`, are followed first, and the page they lead to is checked.

Here's what it looks at:

| Group | Examples |
|---|---|
| **The link itself** | Numbers instead of a name, letters that only look normal, words like `login` or `verify` |
| **The connection** | Being sent on to other websites, secure connections |
| **Address records (DNS)** | Whether the domain is set up properly |
| **Security certificate** | Whether it's valid and belongs to this website |
| **The domain** | How old and how popular it is, and whether the name imitates one of 500+ brands (`paypal-login.com`) |
| **The page** | Forms asking for passwords or card details, a brand name that doesn't fit the address, hidden parts, program downloads |
| **Lists of known bad links** | PhishTank, plus URLhaus, OpenPhish and Google if turned on |

No AI decides the verdict. Every point comes from a rule that people can read, so url.vet can always tell you why. The [full list of checks](docs/architecture.md#what-urlvet-checks) explains all 39.

![url.vet scan pipeline](assets/pipeline.png)


## What It Can't Do

- **It can be wrong.** An honest new website may look suspicious, and a very clever fake may look fine.
- **"Safe" isn't a guarantee.** It means url.vet found nothing worrying. If a message pushes you to hurry or asks for money or passwords, be careful anyway.


## The Parts

url.vet is made of four programs that run together in Docker:

![url.vet architecture](assets/architecture.png)

| Part | What it does |
|---|---|
| **Website** (`urlvet-web`) | The pages you see. Made with SvelteKit |
| **Backend** (`urlvet-backend`) | Runs the checks and works out the score. Written in Go |
| **Chrome** (`urlvet-chrome`) | Takes the picture of the page. It has no internet access of its own: everything it loads goes through a safety filter in the backend |
| **Cache** (`urlvet-valkey`) | Remembers results for 24 hours, so checking the same link again is instant |

[How url.vet works](docs/architecture.md) goes into more detail.


## Documentation

| I want to… | Read this |
|---|---|
| Run it on my own computer | [Setup](docs/setup.md) |
| Put it on a server for others | [Deployment](docs/deployment.md) |
| Fix a problem | [Troubleshooting](docs/troubleshooting.md) |
| Change a setting | [Configuration](docs/configuration.md) |
| Set the admin password | [Security](docs/security.md) |
| Make backups, read logs | [Maintenance](docs/maintenance.md) |
| Understand how it decides | [How it works](docs/architecture.md) |
| Look up a word | [Glossary](docs/glossary.md) |
| Use it from my program | [API reference](docs/api.md) |
| Add it to Chrome | [Chrome extension](web/chrome-extension/README.md) |
| Know its speed, or the reasons behind it | [Performance](docs/performance.md) · [Design decisions](docs/design-decisions.md) |
| Run the tests | [Testing](docs/testing.md) |

Try the API in your browser: [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html)


## Citation

If you use this project in academic or research work, please cite it — see [CITATION.cff](CITATION.cff).

## License

Copyright (C) 2021–2026 Abhishek K P

You can choose between two licenses:

- **Free:** the [GNU Affero General Public License v3.0](LICENSE) (AGPL-3.0). You can use, change and host url.vet for free. If you offer a changed version to others over the internet, you must share its source code with them.
- **Commercial:** a paid [license](COMMERCIAL.md) for companies that can't share their changes.


## Contributing

- Found a bug? → [Open an issue](https://github.com/urlvet/urlvet/issues)
- Have a question or idea? → [Start a discussion](https://github.com/urlvet/urlvet/discussions)
- Want to help? → [Contributing guide](.github/CONTRIBUTING.md). You don't have to be a programmer

If you found this project helpful, consider giving it a star.




<!-- <div align="center">
  <a href="https://star-history.com/#urlvet/urlvet&Date">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=urlvet/urlvet&type=Date&theme=dark" />
      <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=urlvet/urlvet&type=Date" />
      <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=urlvet/urlvet&type=Date" />
    </picture>
  </a>
</div> -->

