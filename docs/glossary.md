# Glossary

<!-- languages -->

**English** · [中文](zh/glossary.md) · [Español](es/glossary.md) · [Português (Brasil)](pt-BR/glossary.md) · [日本語](ja/glossary.md) · [Français](fr/glossary.md) · [Русский](ru/glossary.md) · [Deutsch](de/glossary.md) · [한국어](ko/glossary.md) · [Bahasa Indonesia](id/glossary.md) · [Türkçe](tr/glossary.md) · [Tiếng Việt](vi/glossary.md)

<!-- /languages -->

Short, plain explanations of the words used in url.vet and its documentation, from A to Z.

## A

**Admin page**: a private page at `/admin` where whoever runs url.vet can see recent checks, errors and reports. It needs a password.

**Analyzer**: the part of url.vet that runs all the checks on a link and collects the results.

**API**: a way for one program to use another. The url.vet website uses url.vet's API to check links, and your own programs can too. See the [API reference](api.md).

**AGPL-3.0**: url.vet's licence. You can use, change and share url.vet for free. If you run a changed version as a service for others, you must share your changes with them.

## B

**Backend**: the part of url.vet that runs on the server and does the work. You don't see it directly.

**Brand mismatch**: when a page's title names a company, but the domain doesn't belong to it. For example, a page titled "PayPal Login" on `my-shop-site.com`.

## C

**Cache**: a short-term memory. url.vet keeps finished results for 24 hours, so checking the same link again is instant. A *cache hit* means the result was already there. A *cache miss* means url.vet has to check the link.

**Caddy**: a program that receives visitors to a website and gives them a secure `https://` connection.

**Certificate (TLS or SSL certificate)**: a website's digital ID card. It makes the padlock in your browser possible. Having one doesn't prove a site is honest, because scammers can get them too.

**Certificate Transparency (CT log)**: a public record of all certificates. One that's missing from it is a little unusual.

**Combo-squatting**: adding words to a brand name to make a fake domain look real, such as `paypal-login.com`. url.vet looks for more than 500 brand names used this way.

**Container**: a sealed box that holds a program and everything it needs. url.vet runs in four of them. See *Docker*.

**CORS**: a browser rule about which websites may use an API. If your own website isn't allowed, its checks fail. See [the setting](configuration.md#general).

## D

**DNS**: the internet's phone book. It turns a name like `example.com` into the number that computers use.

**DNSSEC**: a digital signature on DNS records that proves nobody changed them. Having it is a good sign. Not having it means nothing, since most honest sites don't.

**Docker**: a free program that runs other programs in containers, so you don't have to install each part yourself.

**Domain**: a website's name, such as `example.com`.

**Domain age**: how long ago a domain was registered. Phishing sites are usually only days or weeks old. Under 90 days is a warning sign, and over a year is a good one.

## E

**Endpoint**: one web address of an API that does one job. `/api/v1/analyze` checks a link.

**Entropy**: how random some text looks. `xq2k9f.net` looks more random than `sunflower.net`. Criminals often let a computer make up their domain names.

**Environment variable**: another name for a setting. url.vet reads them from files called `.env`. See [Configuration](configuration.md).

**eTLD+1**: see *Registrable domain*.

## F

**False positive**: a false alarm. An honest site that url.vet marks as Suspicious or Risky, often because it's new.

**Final URL**: the address you end up at after all redirects.

**Firewall**: a guard that decides which connections may reach a computer.

## G

**Goroutine**: a small task inside a program written in Go. Many can run at once. url.vet uses one for each of its 21 checks.

## H

**Hash**: a scrambled version of some text. The same text always gives the same hash, but you can't turn the hash back into the text. url.vet stores a hash of the admin password instead of the password.

**Headless Chrome**: a Chrome browser without a window. url.vet uses it to take a picture of a page, so you don't have to open it yourself.

**Homograph attack**: using letters that look the same to fake a name. In `аpple.com` the first letter is a Russian `а`, so it's a different website.

**Hosting platform**: a service where anyone can put a website, such as GitHub Pages, Vercel or Weebly. Each site there has its own name, like `someone.github.io`. url.vet judges it on its own, not on the platform's good name.

**HSTS**: a way for a website to tell browsers to always use a secure connection. Having it is a small good sign.

## I

**iframe**: a page shown inside another page. A *hidden* one can be used to steal clicks or load something harmful without you noticing.

**IP address**: the number that identifies a connection on the internet, such as `93.184.216.34`. Honest websites use a name, so a link with only a number is a warning sign.

## L

**Localhost**: "this computer". `http://localhost:3000` opens a website running on the computer you're using, and nobody else can open it.

**Logs**: messages a program writes while it runs. They help you find out what went wrong.

**LRU (least recently used)**: a rule for a full cache. Whatever hasn't been used for the longest time is removed first.

## M

**MX record**: says where a domain receives email. A domain without one can't receive any, which is slightly unusual for a real company.

**Middleware**: code that runs before or after each request, for example to count requests or check a password.

## N

**NS record**: says which servers hold a domain's DNS records. If it's missing, the domain is broken, expired or unused.

**Normalize**: to tidy up a link so the same address is always written the same way. `Example.com` becomes `https://example.com`.

## O

**OpenPhish**: a list of phishing links. Its free version is only for personal or academic research, so it's off unless you turn it on.

## P

**Phishing**: tricking people into giving away passwords, card numbers or other private information, usually with a fake website.

**PhishTank**: a public list of phishing links that volunteers report and check. url.vet downloads it every 6 hours.

**Port**: a numbered door on a computer. Each program uses its own. url.vet's website uses 3000 and its backend 8080.

**Proxy**: a program that stands between visitors and a server and passes messages on. A *reverse proxy* such as Caddy is the front door to a website.

**Punycode**: a way to write names with letters like `ü` using only plain ones. `münchen.de` becomes `xn--mnchen-3ya.de`. It's useful, but it can also hide a fake name.

## R

**Rank**: how popular a website is, from Tranco's list of the million most visited.

**Rate limit**: how many requests one visitor can make in a certain time. In url.vet it's 20 a minute.

**RDAP**: the modern way to look up when a domain was registered and with which company. If a domain has no RDAP record, url.vet uses *WHOIS*.

**Reason**: one sentence in the result that explains something url.vet found. It can be good, bad or neutral.

**Redirect**: when one address sends you on to another. A *redirect chain* is the list of all the stops on the way.

**Registrable domain**: the part of an address that someone registered and owns. In `mail.google.co.uk` it's `google.co.uk`. Developers also call it *eTLD+1*.

**Repository (repo)**: the folder that holds a project's code and its history.

**Risk score**: the total of all the warning signs, from 0 to 100.

## S

**Safe Browsing**: Google's list of dangerous websites. url.vet can use it if you add a free key, for non-commercial use only. Google gets only a short scrambled piece of the link, not the link itself. Wherever its answer is shown, Google requires the text "Advisory provided by Google".

**Score**: a number from 0 to 100. Higher is safer. See [how it's worked out](architecture.md#how-the-score-works).

**Self-hosting**: running your own copy of a service on your own computer or server.

**Short link**: a short address that sends you to a longer one, such as `bit.ly/abc`. You can't see where it goes, so url.vet follows it and checks the real page.

**Signal**: one thing that url.vet looks at, such as "this domain is 3 days old". There are 39.

**SSRF (server-side request forgery)**: tricking a server into opening private addresses inside its own network. [How url.vet prevents it](security.md#ssrf-protection).

**Subdomain**: a name in front of a domain. In `mail.example.com`, it's `mail`.

## T

**Task**: one of the 21 checks, as it's called in the code.

**Threat list (threat feed)**: a list of links already reported as dangerous.

**TLD (top-level domain)**: the ending of a domain, such as `.com` or `.org`. Some, such as `.gov`, are only given to certain organisations, so they're trusted. Others are cheap and popular with scammers.

**TLS**: the technology that makes a connection private. It's the "s" in `https`.

**Token**: a temporary pass. After you sign in as admin, you get one that lasts 24 hours.

**Trust score**: the total of all the good signs, from 0 to 100.

**Typosquatting**: registering a misspelled version of a famous name, such as `paypa1.com`, and hoping nobody notices.

## U

**URL**: a web address, such as `https://example.com/page`. In everyday language, a link.

**URL shortener**: a service that makes short links. url.vet knows more than 2,000.

**URLhaus**: a list of links that spread harmful programs. The key is free for not-for-profit use.

## V

**Valkey**: the program url.vet uses as its cache. It works the same way as Redis.

**Verdict**: url.vet's answer about a link:

| Score | Verdict |
|---|---|
| 65 to 100 | **Safe** |
| 30 to 64 | **Suspicious** |
| 0 to 29 | **Risky** |

**Volume**: a storage area that Docker looks after. Its contents stay when a container is replaced.

## W

**Web Risk**: Google's list of dangerous websites for businesses. It needs a billing account. Unlike with Safe Browsing, Google gets the whole link.

**WHOIS**: the older way to look up when a domain was registered. See *RDAP*.
