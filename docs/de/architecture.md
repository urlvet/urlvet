# So funktioniert url.vet

<!-- languages -->

[English](../architecture.md) · [中文](../zh/architecture.md) · [Español](../es/architecture.md) · [Português (Brasil)](../pt-BR/architecture.md) · [日本語](../ja/architecture.md) · [Français](../fr/architecture.md) · [Русский](../ru/architecture.md) · **Deutsch** · [한국어](../ko/architecture.md) · [Bahasa Indonesia](../id/architecture.md) · [Türkçe](../tr/architecture.md) · [Tiếng Việt](../vi/architecture.md)

<!-- /languages -->

Diese Seite erklärt, was passiert, wenn du einen Link prüfst, worauf url.vet achtet und wie es zu einem Urteil kommt. Die erste Hälfte ist für alle. In [Für die Entwicklung](#für-die-entwicklung) geht es um den Code.

Wenn du ein Wort nicht kennst, schau ins [Glossar](glossary.md).

## Kurz erklärt

Du gibst url.vet einen Link. Es besucht die Seite für dich, führt 21 Prüfungen gleichzeitig durch und rechnet zusammen, was es findet. Dann bekommst du:

- eine **Punktzahl** von 0 bis 100, wobei höher sicherer ist
- ein **Urteil**: Sicher (Safe), Verdächtig (Suspicious) oder Riskant (Risky)
- die **Gründe**, in einfachem Englisch

Keine künstliche Intelligenz trifft die Entscheidung. Jeder Punkt kommt aus einer Regel, die Menschen lesen können.

## Die Bestandteile

![Aufbau von url.vet](../../assets/de/architecture.png)

url.vet besteht aus vier Teilen. Jeder läuft in seinem eigenen *Container*, einer abgeschlossenen Kiste, die Programme voneinander trennt:

| Teil | Name in Docker | Was er macht |
|---|---|---|
| Website | `urlvet-web` | Die Seiten, die du im Browser siehst |
| Backend | `urlvet-backend` | Das Gehirn. Es führt die Prüfungen durch und berechnet die Punktzahl |
| Chrome | `urlvet-chrome` | Ein Browser ohne Fenster. Er macht das Bild der Seite, das du neben dem Ergebnis siehst |
| Cache | `urlvet-valkey` | Ein Kurzzeitgedächtnis. Er behält Ergebnisse 24 Stunden lang. Wenn du denselben Link noch einmal prüfst, ist das Ergebnis sofort da |

Dein Browser lädt die Website, und die Website spricht dann mit dem Backend. Auch die [Chrome-Erweiterung](chrome-extension.md) und andere Programme können mit dem Backend sprechen.

**Nur das Backend erreicht das Internet.** Chrome öffnet Seiten, die gefährlich sein können. Deshalb ist es eingesperrt: Alles, was es lädt, läuft durch einen Filter im Backend. Siehe [Sicherheit](security.md#schutz-vor-ssrf).

Für seine Prüfungen kontaktiert das Backend:

- die Website, die du prüfst
- DNS-Server, die Namen wie `example.com` in Adressen umwandeln
- Registrierungsdaten (RDAP und WHOIS), in denen steht, wann eine Domain registriert wurde
- Listen bekannter gefährlicher Links. Sie werden im Voraus heruntergeladen. Ihre Betreiber erfahren also nicht, welche Links du prüfst
- Google, aber nur, wenn der Betreiber des Servers das eingeschaltet hat. [Was Google sieht](configuration.md#bedrohungslisten-auch-serverenv), hängt vom Dienst ab

## Was passiert, wenn du einen Link prüfst

![Ablauf eines Scans bei url.vet](../../assets/de/pipeline.png)

1. **Den Link in Form bringen.** Wenn du `example.com` eingetippt hast, wird daraus `https://example.com`.
2. **Im Cache nachsehen.** Wenn jemand diesen Link in den letzten 24 Stunden geprüft hat, bekommst du dieses Ergebnis sofort.
3. **Kurzlinks verfolgen.** Ein Link wie `bit.ly/abc` verrät nicht, wohin er führt. url.vet folgt ihm, bis zu 10 Schritte weit, und prüft die Seite am Ende. Wenn es das Ende nicht findet, kann das Urteil nicht besser als Verdächtig sein.
4. **21 Prüfungen gleichzeitig durchführen.** Sie haben 15 Sekunden Zeit. Wenn eine zu langsam ist, steht im Ergebnis, welche fehlt.
5. **Fehlalarme entfernen.** Manches sieht seltsam aus, ist aber auf bekannten Websites normal.
6. **Punktzahl und Urteil berechnen.**
7. **Dem Link folgen, wenn er woandershin führt.** Manche Links schicken dich auf eine andere Website weiter. Entscheidend ist, wo du landest. Deshalb prüft url.vet auch diese Seite. Eine berühmte Website am Anfang kann eine gefährliche Seite am Ende nicht sicher aussehen lassen.
8. **Das Ergebnis 24 Stunden speichern**, außer eine wichtige Prüfung ist fehlgeschlagen.
9. **Dir das Ergebnis zeigen.** Das Bild der Seite wird getrennt erstellt und kann etwas später erscheinen.

## So entsteht die Punktzahl

Jede Prüfung kann **Vertrauenspunkte** (gute Anzeichen) oder **Risikopunkte** (Warnzeichen) hinzufügen. Beide Summen reichen von 0 bis 100.

### Formel für die Punktzahl

```
score = 50 + (trust − risk) ÷ 2
```

Dabei steht `score` für die Punktzahl, `trust` für die Vertrauenspunkte und `risk` für die Risikopunkte.

Ein Link, über den url.vet nichts weiß, bekommt 50, genau die Mitte. Gute Anzeichen heben die Punktzahl, Warnzeichen senken sie.

| Punktzahl | Urteil | Was es bedeutet |
|---|---|---|
| 65 bis 100 | **Sicher** (Safe) | Es wurde nichts Beunruhigendes gefunden, und es gibt gute Anzeichen |
| 30 bis 64 | **Verdächtig** (Suspicious) | Sei vorsichtig. Etwas stimmt nicht, oder es ist zu wenig bekannt |
| 0 bis 29 | **Riskant** (Risky) | Starke Warnzeichen. Gib keine Daten ein |

**Ein Beispiel.** Eine Website hat 80 Vertrauenspunkte und 10 Risikopunkte. Ihre Punktzahl ist 50 + (80 − 10) ÷ 2 = 85, also ist sie Sicher.

**Zwei Dinge können nie Sicher sein**, egal wie vertrauenswürdig die Website ist:

- **ein Programm-Download von einer Website, auf der jeder Dateien hochladen kann**, etwa GitHub oder Google Drive. Die Website ist vertrauenswürdig, aber die Person, die die Datei hochgeladen hat, ist es vielleicht nicht
- **ein Kurzlink, der sich nicht verfolgen lässt**, denn niemand weiß, wohin er führt

Ihre Punktzahl endet bei 64.

## Was url.vet prüft

Die 21 Prüfungen suchen nach 39 Anzeichen in sieben Gruppen.

**Der Link selbst** (8 Anzeichen). Dafür ist keine Internetverbindung nötig.

1. Er verwendet nur eine Nummer (eine IP-Adresse) statt eines Namens
2. Er verwendet *Punycode*, eine Schreibweise für fremde Buchstaben, die einen falschen Namen verstecken kann
3. Er ist ein Kurzlink. Dann wird stattdessen die Seite geprüft, zu der er führt
4. Er ist sehr lang, über 150 Zeichen
5. Er hat viele Teile, mehr als 6 Ordnerebenen
6. Er enthält Wörter, die in Phishing-Links oft vorkommen, wie `login`, `verify`, `secure` oder `update`
7. Er hat zu viele Teile vor dem Domainnamen, wie in `login.bank.secure.example.com`
8. Er hat fremde Buchstaben, die wie normale aussehen, zum Beispiel ein russisches `а` in `аpple.com`

Die Anzeichen 4 und 5 zählen bei bekannten Websites nicht negativ.

**Die Verbindung** (4 Anzeichen)

9. Er springt über viele Adressen, bevor er ankommt
10. Er endet auf einer anderen Website. Das zählt nicht, wenn eine bekannte Website dich auf eine andere bekannte oder auf eine ihrer eigenen schickt
11. Die Website besteht auf sicheren Verbindungen (HSTS)
12. Die Seite lädt richtig oder zeigt einen Fehler

**Die Adresseinträge der Domain, DNS** (3 Anzeichen)

13. Die Domain hat funktionierende Nameserver
14. Sie kann E-Mails empfangen
15. Der Name führt zu einer echten Adresse

**Das Sicherheitszertifikat** (2 Anzeichen). Es steckt hinter dem Schloss in deinem Browser.

16. Es gibt eines, und es wurde für diese Website ausgestellt
17. Es ist gültig, nicht abgelaufen, stammt von einem bekannten Aussteller und ist öffentlich verzeichnet

**Geschichte und Name der Domain** (6 Anzeichen)

18. Wie beliebt die Website ist, laut einer Liste der eine Million meistbesuchten. Nicht auf der Liste zu stehen zählt nur dann negativ, wenn die Website neu oder ihr Alter unbekannt ist
19. Die Endung, zum Beispiel `.gov` (vertrauenswürdig) oder eine, die Betrüger oft verwenden. Auch kostenloses Hosting zählt hier: Eine Seite wie `someone.github.io` wird für sich beurteilt, nicht nach dem guten Ruf von GitHub
20. Wie alt die Domain ist. Unter 90 Tagen ist ein Warnzeichen, denn Phishing-Websites sind meist ganz neu. Über ein Jahr ist ein gutes Zeichen, nach 3 und 5 Jahren noch mehr. Manche Länder veröffentlichen das nicht. Dann zählt es weder positiv noch negativ
21. Ob ihre Adresseinträge digital signiert sind (DNSSEC)
22. Ob der Name wie zufällige Buchstaben aussieht, die ein Computer erzeugt hat
23. Ob der Name einen bekannten nachahmt: eine falsche Schreibweise einer der 5.000 meistbesuchten Websites (`paypa1.com`) oder einen von über 500 Markennamen mit zusätzlichen Wörtern (`paypal-login.com`)

**Die Seite** (12 Anzeichen)

24. Sie fordert dich auf, dich anzumelden, und die Website ist neu oder unbekannt
25. Sie fragt nach Kartendaten
26. Sie fragt nach persönlichen Daten
27. Sie hat einen versteckten Rahmen, mit dem sich Klicks oder Passwörter stehlen lassen
28. Sie hat unsichtbare Tracking-Bilder
29. Ihr Titel nennt eine Marke, der die Domain nicht gehört. url.vet kennt über 500 Marken, von Banken bis zu Lieferdiensten
30. Ein Formular schickt deine Eingaben an eine andere Website
31. Sie fragt ohne sichere Verbindung nach einem Passwort
32. Ein Skript schickt dich auf eine andere Website weiter
33. Der Hosting-Anbieter hat die Seite durch eine Warnung ersetzt
34. Die Seite liegt in einem der eigenen Ordner von WordPress. Dort verstecken Kriminelle Seiten auf gehackten Websites
35. Sie lädt ein Programm herunter (`.exe`, `.msi`, `.apk`, `.dmg` und so weiter)

**Listen bekannter gefährlicher Links** (4 Anzeichen)

36. Genau dieser Link wurde gemeldet. Die Liste von PhishTank wird immer verwendet. URLhaus und OpenPhish lassen sich einschalten
37. Andere Seiten auf derselben Website wurden gemeldet. Das zählt nur dort, wo eine Person die ganze Website kontrolliert
38. Google Safe Browsing oder Web Risk warnt davor, falls eingeschaltet
39. PhishTank kennt den Link bei einer direkten Anfrage. Das passiert nur, bis die Liste geladen ist

---

## Für die Entwicklung

### Wo der Code liegt

```
server/                     das Backend, in Go
├── cmd/urlvet/             hier startet das Programm
├── internal/
│   ├── analyzer/           führt die Prüfungen durch und bewertet das Ergebnis
│   │   ├── analyze.go      Reihenfolge der Schritte, Kurzlinks, Cache
│   │   ├── runner.go       führt die Prüfungen gleichzeitig aus, mit Zeitlimit
│   │   ├── tasks.go        die 21 Prüfungen
│   │   ├── exceptions.go   bekannte Fehlalarme, vor der Bewertung entfernt
│   │   ├── redirects.go    welchen Zielen gefolgt wird
│   │   └── result.go       Punkte, Urteil und Gründe
│   ├── handler/            die Webadressen (Endpunkte) und was sie zurückgeben
│   │   ├── router.go       die Liste aller Endpunkte
│   │   └── middleware/     Anfragelimit, Admin-Anmeldung, Metriken, Anfrage-Log
│   ├── service/
│   │   ├── checks/         der Code hinter jeder Prüfung und sichere Verbindungen
│   │   ├── screenshot/     Seitenvorschau und der Filter für Chrome
│   │   ├── cache/          spricht mit Valkey
│   │   ├── threatfeeds/    Listen gefährlicher Links und die Dienste von Google
│   │   ├── typosquat/      ähnlich aussehende Namen
│   │   ├── domaininfo/     Alter und Registrierung der Domain
│   │   └── rank/           Beliebtheit
│   ├── constants/          Marken, Kurzlink-Dienste, Hosting-Anbieter, Cache-Zeiten
│   ├── logger/             Logs, ohne Links und IP-Adressen
│   └── admintoken/         Tokens für die Admin-Anmeldung
web/
├── website/                die Website, mit SvelteKit
└── chrome-extension/       die Chrome-Erweiterung
docker/
├── dev/                    Entwicklungsversion
└── prod/                   normale Version
docs/                       diese Seiten, mit einem Ordner für jede andere Sprache
```

### Wie ein Scan abläuft

- `GET /api/v1/analyze?url=…` geht an `handler/analyze.go`, das `analyzer.Analyze` aufruft.
- Jede Prüfung ist ein *Task*, der in seiner eigenen Goroutine läuft. Die Tasks teilen sich einen schreibgeschützten `Input` und schreiben in einen `Output`, der durch eine Sperre geschützt ist. Wenn einer abstürzt, laufen die anderen weiter.
- Der ganze Scan hat 15 Sekunden. Ein verfolgtes Ziel bekommt eigene 12 Sekunden, und höchstens zwei Zielen wird gefolgt.
- Bei einem verfolgten Ziel kommt das Vertrauen nur von dort, wo der Link endet. Das Risiko kommt auch vom Link selbst und von allen Zwischenstationen. Der Bericht zeigt sie in `redirected_from` und `origin`.
- `applyExceptions` läuft vor `GenerateResult`, das die Punkte vergibt und die Gründe schreibt.
- Ein Ergebnis kommt nicht in den Cache, wenn eine Prüfung fehlgeschlagen ist, die das Urteil ändern könnte.

### Die zwei Versionen

| | Entwicklung | Normal (Produktion) |
|---|---|---|
| Starten mit | `make dev-start` | `make start` |
| Backend | Baut sich neu, wenn du den Code bearbeitest | Ein fertig kompiliertes Programm auf Alpine Linux |
| Website | Vite, auf Port 5173 | Fertige Dateien, von Caddy ausgeliefert, auf Port 3000 |
| Cache-Port 6379 | Offen für deinen eigenen Computer | Geschlossen |

Docker verwendet zwei Netzwerke. `urlvet-net` verbindet die Website, das Backend und den Cache. `urlvet-chrome-net` verbindet nur Chrome und das Backend und hat keinen Internetzugang.

Wie du die beiden Versionen startest, steht unter [Einrichtung](setup.md). Die Gründe für diese Entscheidungen stehen unter [Designentscheidungen](design-decisions.md).

<!-- translated from docs/architecture.md cf31c081ad68 -->
