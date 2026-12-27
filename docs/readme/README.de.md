<div align="center">

# url.vet

**Komischer Link? Einfach mit url.vet prüfen**

**Website: [url.vet](https://url.vet)**


Du bist dir nicht sicher, ob ein Link sicher ist? Füge ihn bei url.vet ein. url.vet besucht die Seite für dich, sucht nach Anzeichen für Betrug und gibt dir eine Punktzahl, ein klares Urteil und ein Bild der Seite. Jeder Grund wird in einfachem Englisch erklärt.

**Kostenlos und Open Source · Keine Anmeldung · Website, Chrome-Erweiterung und API · Betreibe deine eigene Kopie mit Docker**

> Eine Open-Source-Alternative zu VirusTotal, CheckPhish und URLScan.io, die du selbst betreiben kannst


[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Svelte](https://img.shields.io/badge/Svelte-5-orange?logo=svelte)](https://svelte.dev)
[![Lizenz](https://img.shields.io/badge/License-AGPL--3-blue.svg)](../../LICENSE)
[![GitHub-Sterne](https://img.shields.io/github/stars/urlvet/urlvet?style=social)](https://github.com/urlvet/urlvet)
[![Letzter Commit](https://img.shields.io/github/last-commit/urlvet/urlvet)](https://github.com/urlvet/urlvet/commits/main)

<!-- languages -->

[English](../../README.md) · [中文](README.zh.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [日本語](README.ja.md) · [Français](README.fr.md) · [Русский](README.ru.md) · **Deutsch** · [한국어](README.ko.md) · [Bahasa Indonesia](README.id.md) · [Türkçe](README.tr.md) · [Tiếng Việt](README.vi.md)

<!-- /languages -->

[⚡ Schnellstart](#schnellstart) · [⚙️ So funktioniert es](#so-funktioniert-es) · [🏛 Die Bestandteile](#die-bestandteile) · [📚 Dokumentation](#dokumentation) · [🤝 Mitmachen](#mitmachen)

<sub>Auch bekannt als URLvet · Früher bekannt als SafeSurf</sub>

</div>

---

## url.vet in Aktion

![Demo der Phishing-Erkennung](../../assets/demo.gif)

Probiere es auf **[url.vet](https://url.vet)** aus. Es ist kostenlos und du brauchst kein Konto.


## Schnellstart

**Du willst nur einen Link prüfen?** Geh auf [url.vet](https://url.vet). Du musst nichts installieren.

**Du willst deine eigene Kopie betreiben?** Du brauchst [Docker](https://docs.docker.com/get-started/get-docker/). Das ist ein kostenloses Programm, das url.vet und alles Nötige ausführt. Öffne dann ein Terminal und folge diesen Schritten.

**1. Lade url.vet herunter und lege deine Einstellungsdateien an:**

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

**2. Trage zwei geheime Schlüssel ein.** Führe `openssl rand -hex 32` zweimal aus, um zwei zufällige Passwörter zu erzeugen. Setze eines in der Datei `server/.env` hinter `ADMIN_JWT_SECRET=` und das andere in der Datei `docker/prod/.env` hinter `CACHE_PASSWORD=`.

**3. Starte url.vet.** Beim ersten Mal dauert das ein paar Minuten:

```bash
make start
```

**4. Öffne [localhost:3000](http://localhost:3000)** in deinem Browser und prüfe einen Link.

Ist das neu für dich? Die [Anleitung zur Einrichtung](../de/setup.md) erklärt jeden Schritt, auch für Windows. Wenn etwas schiefgeht, hilft die [Problemlösung](../de/troubleshooting.md). Wenn andere deine Kopie über das Internet nutzen sollen, lies [Auf einem Server betreiben](../de/deployment.md).


## Was du bekommst

- **Eine klare Antwort:** Sicher (Safe), Verdächtig (Suspicious) oder Riskant (Risky), mit einer Punktzahl von 0 bis 100
- **Die Gründe:** alles, was url.vet gefunden hat, in einfachem Englisch
- **Ein Bild der Seite,** damit du sie nicht selbst öffnen musst
- **Live-Prüfungen:** url.vet sieht sich die Seite so an, wie sie jetzt ist, und nicht nur alte Berichte
- **Datenschutz:** kein Konto, keine Cookies, keine Tracker


## Der Vergleich

Jedes dieser Werkzeuge hat andere Stärken:

| | url.vet | VirusTotal | Google Safe Browsing | urlscan.io |
|---|---|---|---|---|
| **Am besten geeignet, um** | herauszufinden, ob ein Link sicher ist, und warum | die Meinung vieler Sicherheitsfirmen einzuholen | beim Surfen automatisch gewarnt zu werden | genau zu untersuchen, was eine Seite tut |
| **So wird entschieden** | Regeln, die jeder lesen kann, und Bedrohungslisten | Über 70 Scanner und Sperrlisten | Googles eigene Listen | Eigene Scans und Forschung, auch mit KI |
| **Das bekommst du** | Ein Urteil mit Gründen in einfacher Sprache | Das Urteil jedes Scanners und technische Details | Die Art der Bedrohung, wenn der Link auf der Liste steht | Einen ausführlichen technischen Bericht |
| **Bild der Seite** | ✅ | ❌ | ❌ | ✅ |
| **Privatsphäre deiner Prüfungen** | Nie veröffentlicht. Gespeicherte Ergebnisse werden nach 24 Stunden gelöscht | Berichte werden mit der Community und Partnern geteilt | Apps können prüfen, ohne Google den ganzen Link zu senden | Hängt von der gewählten Sichtbarkeit ab |
| **Schutz im Browser** | Die Chrome-Erweiterung warnt dich vor riskanten Seiten¹ | Die Erweiterung prüft Links, wenn du es möchtest | In Chrome und andere Browser eingebaut | Erweiterung für Chrome und Firefox |
| **Prüft auch Dateien** | ❌ | ✅ | ❌ | ❌ |
| **Open Source, und du kannst deine eigene Kopie betreiben** | ✅ | ❌ | ❌ | ❌ |

¹ Wird derzeit [aus diesem Repository](../de/chrome-extension.md) installiert.

**Wann ein anderes Werkzeug besser passt:** Nimm VirusTotal, um eine Datei zu prüfen oder die Meinung vieler Scanner zu sehen, und urlscan.io, um eine Seite gründlich zu untersuchen. Lass in jedem Fall den eingebauten Schutz deines Browsers eingeschaltet. Wenn ein Link wirklich wichtig ist, prüfe ihn mit mehr als einem Werkzeug.

<sub>Geprüft im Dezember 2026 anhand der Dokumentation von [VirusTotal](https://docs.virustotal.com/docs/how-it-works), [Safe Browsing](https://developers.google.com/safe-browsing/reference) und [urlscan.io](https://urlscan.io/about/). Ist etwas falsch oder veraltet? [Sag uns Bescheid](https://github.com/urlvet/urlvet/issues).</sub>

## Für wen url.vet ist

- **Alle,** die einen seltsamen Link in einer Nachricht oder E-Mail bekommen haben
- **Menschen, denen Datenschutz wichtig ist.** Unsere Logs enthalten weder deine IP-Adresse noch die vollständigen Links, die du prüfst. Die geprüfte Website sieht unseren Server, niemals dich
- **Entwickler,** die Links in ihren eigenen Programmen prüfen wollen
- **Sicherheitsteams und Forschende**


## Vetty

Vetty ist die Büroklammer in der Ecke der Website. Er führt dich herum und hilft dir, deine Ergebnisse zu verstehen. Sein Vorbild ist Clippy, die hilfsbereite Büroklammer aus alter Bürosoftware.


## In deinem eigenen Programm nutzen

url.vet hat eine API. Darüber können andere Programme Links prüfen. Schicke ihr einen Link:

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

Du bekommst das Urteil und die Gründe zurück, und zwar in `result`. Dies ist ein gekürztes Beispiel:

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

In der [API-Referenz](../de/api.md) steht alles, was zurückkommt.


## So funktioniert es

url.vet führt 21 Prüfungen gleichzeitig durch und sucht nach 39 Anzeichen, guten und schlechten. Jedes davon erhöht das Vertrauen oder das Risiko. Zusammen ergeben sie die Punktzahl:

| Punktzahl | Urteil | Was es bedeutet |
|---|---|---|
| 65 bis 100 | **Sicher** (Safe) | Es wurde nichts Beunruhigendes gefunden, und es gibt gute Anzeichen |
| 30 bis 64 | **Verdächtig** (Suspicious) | Sei vorsichtig. Etwas stimmt nicht, oder es ist zu wenig bekannt |
| 0 bis 29 | **Riskant** (Risky) | Starke Warnzeichen. Gib keine Daten ein |

Ein Link, über den url.vet nichts weiß, beginnt in der Mitte, bei 50. Kurzlinks wie `bit.ly/abc` werden zuerst verfolgt. Geprüft wird dann die Seite, zu der sie führen.

Darauf achtet url.vet:

| Gruppe | Beispiele |
|---|---|
| **Der Link selbst** | Zahlen statt eines Namens, Buchstaben, die nur normal aussehen, Wörter wie `login` oder `verify` |
| **Die Verbindung** | Weiterleitungen auf andere Websites, sichere Verbindungen |
| **Adresseinträge (DNS)** | Ob die Domain richtig eingerichtet ist |
| **Sicherheitszertifikat** | Ob es gültig ist und zu dieser Website gehört |
| **Die Domain** | Wie alt und wie beliebt sie ist, und ob der Name eine von über 500 Marken nachahmt (`paypal-login.com`) |
| **Die Seite** | Formulare, die nach Passwörtern oder Kartendaten fragen, ein Markenname, der nicht zur Adresse passt, versteckte Teile, Programm-Downloads |
| **Listen bekannter gefährlicher Links** | PhishTank, dazu URLhaus, OpenPhish und Google, falls eingeschaltet |

Keine KI entscheidet über das Urteil. Jeder Punkt kommt aus einer Regel, die Menschen lesen können. Deshalb kann url.vet dir immer sagen, warum. Die [vollständige Liste der Prüfungen](../de/architecture.md#was-urlvet-prüft) erklärt alle 39.

![Ablauf eines Scans bei url.vet](../../assets/de/pipeline.png)


## Was url.vet nicht kann

- **Es kann sich irren.** Eine ehrliche neue Website kann verdächtig wirken, und eine sehr geschickte Fälschung kann unauffällig aussehen.
- **„Sicher“ (Safe) ist keine Garantie.** Es bedeutet, dass url.vet nichts Beunruhigendes gefunden hat. Wenn eine Nachricht dich zur Eile drängt oder nach Geld oder Passwörtern fragt, sei trotzdem vorsichtig.


## Die Bestandteile

url.vet besteht aus vier Programmen, die zusammen in Docker laufen:

![Aufbau von url.vet](../../assets/de/architecture.png)

| Teil | Was er macht |
|---|---|
| **Website** (`urlvet-web`) | Die Seiten, die du siehst. Mit SvelteKit gebaut |
| **Backend** (`urlvet-backend`) | Führt die Prüfungen durch und berechnet die Punktzahl. In Go geschrieben |
| **Chrome** (`urlvet-chrome`) | Macht das Bild der Seite. Es hat keinen eigenen Internetzugang: Alles, was es lädt, läuft durch einen Sicherheitsfilter im Backend |
| **Cache** (`urlvet-valkey`) | Merkt sich Ergebnisse 24 Stunden lang. Wenn du denselben Link noch einmal prüfst, ist das Ergebnis sofort da |

Mehr Einzelheiten stehen in [So funktioniert url.vet](../de/architecture.md).


## Dokumentation

| Ich möchte … | Lies das |
|---|---|
| url.vet auf meinem eigenen Computer betreiben | [Einrichtung](../de/setup.md) |
| url.vet für andere auf einen Server stellen | [Auf einem Server betreiben](../de/deployment.md) |
| ein Problem beheben | [Problemlösung](../de/troubleshooting.md) |
| eine Einstellung ändern | [Konfiguration](../de/configuration.md) |
| das Admin-Passwort festlegen | [Sicherheit](../de/security.md) |
| Backups machen, Logs lesen | [Wartung](../de/maintenance.md) |
| verstehen, wie url.vet entscheidet | [So funktioniert es](../de/architecture.md) |
| ein Wort nachschlagen | [Glossar](../de/glossary.md) |
| url.vet aus meinem Programm nutzen | [API-Referenz](../de/api.md) |
| url.vet zu Chrome hinzufügen | [Chrome-Erweiterung](../de/chrome-extension.md) |
| wissen, wie schnell es ist oder warum es so gebaut ist | [Leistung](../de/performance.md) · [Designentscheidungen](../de/design-decisions.md) |
| die Tests ausführen | [Tests](../de/testing.md) |

Probiere die API in deinem Browser aus: [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html)


## Zitieren

Wenn du dieses Projekt in einer wissenschaftlichen Arbeit verwendest, zitiere es bitte. Siehe [CITATION.cff](../../CITATION.cff).

## Lizenz

Copyright (C) 2021–2026 Abhishek K P

Du kannst zwischen zwei Lizenzen wählen:

- **Kostenlos:** die [GNU Affero General Public License v3.0](../../LICENSE) (AGPL-3.0). Du kannst url.vet kostenlos nutzen, ändern und hosten. Wenn du anderen eine geänderte Version über das Internet anbietest, musst du ihnen deren Quellcode zugänglich machen.
- **Kommerziell:** eine kostenpflichtige [Lizenz](../../COMMERCIAL.md) für Unternehmen, die ihre Änderungen nicht offenlegen können.

Beide Lizenzen werden in [Die Lizenzen einfach erklärt](../de/licensing.md) auf Deutsch beschrieben.


## Mitmachen

- Fehler gefunden? → [Issue eröffnen](https://github.com/urlvet/urlvet/issues)
- Frage oder Idee? → [Diskussion starten](https://github.com/urlvet/urlvet/discussions)
- Du willst helfen? → [Anleitung zum Mitmachen](../de/contributing.md). Du musst nicht programmieren können

Wenn dir dieses Projekt geholfen hat, gib ihm gern einen Stern.

<!-- translated from README.md 1b8341de958e -->
