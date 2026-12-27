# Wartung

<!-- languages -->

[English](../maintenance.md) · [中文](../zh/maintenance.md) · [Español](../es/maintenance.md) · [Português (Brasil)](../pt-BR/maintenance.md) · [日本語](../ja/maintenance.md) · [Français](../fr/maintenance.md) · [Русский](../ru/maintenance.md) · **Deutsch** · [한국어](../ko/maintenance.md) · [Bahasa Indonesia](../id/maintenance.md) · [Türkçe](../tr/maintenance.md) · [Tiếng Việt](../vi/maintenance.md)

<!-- /languages -->

Auf dieser Seite geht es um die Aufgaben, die deine Kopie von url.vet in Schuss halten: Backups, Updates, Logs und das Löschen alter Ergebnisse.

url.vet kümmert sich weitgehend um sich selbst. Wenn du nur eine Sache von dieser Seite machst, dann [mache Backups](#backup-und-wiederherstellung).

| Aufgabe | Wie oft |
|---|---|
| [Backup machen](#backup-und-wiederherstellung) | Jede Woche und vor großen Updates |
| [url.vet aktualisieren](#updates) | Wenn eine neue Version erscheint |
| [Alte Logs löschen](#alte-logs-löschen) | Einmal einrichten, dann vergessen |
| [Die Liste beliebter Websites auffrischen](#rangliste-der-domains) | Alle paar Monate |

Führe die Befehle im Ordner `urlvet` auf deinem Server aus.

---

## Backup und Wiederherstellung

### Was du sichern solltest

| Was | Wo es liegt | Sichern? |
|---|---|---|
| Deine Einstellungen | `server/.env`, `docker/prod/.env`, `web/website/.env` | **Ja.** Halte die Kopie geheim, denn sie enthält deine Passwörter |
| Meldungen von Nutzern, Logs und Bedrohungslisten | Ein Docker-Volume namens `prod_backend_data` | **Ja.** Verlorene Meldungen lassen sich nicht wiederherstellen |
| Gespeicherte Ergebnisse | Ein Docker-Volume namens `prod_valkey_data` | Nein. Sie kommen zurück, wenn wieder Links geprüft werden |

Ein *Docker-Volume* ist ein Speicherbereich, um den sich Docker für dich kümmert.

### Backup erstellen

Prüfe zuerst den Namen des Volumes:

```bash
docker volume ls
```

Suche nach `prod_backend_data`. Wenn es bei dir anders heißt, verwende deinen Namen in den Befehlen unten. Das ist wichtig: Bei einem falschen Namen zeigt Docker keinen Fehler an. Es legt stillschweigend ein leeres Volume an und sichert dieses.

Speichere dann alles in einer Datei:

```bash
docker run --rm \
  -v prod_backend_data:/data:ro \
  -v "$PWD":/backup \
  alpine tar czf /backup/urlvet-data-$(date +%Y%m%d).tar.gz -C /data .
```

Das erzeugt eine Datei wie `urlvet-data-20260131.tar.gz` in dem Ordner, in dem du gerade bist. Prüfe, dass sie nicht leer ist:

```bash
tar tzf urlvet-data-$(date +%Y%m%d).tar.gz | head
```

Du solltest Namen wie `./feeds/` sehen, und `./reports.jsonl`, falls jemand eine Meldung geschickt hat. Kopiere die Datei auf einen anderen Computer: Ein Backup auf demselben Server hilft nicht, wenn der Server kaputtgeht.

### Backup wiederherstellen

Das ersetzt die aktuellen Dateien durch die aus dem Backup. Ändere `YYYYMMDD` in das Datum deines Backups:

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

Lies vorher [Auf einem Server betreiben: Updates](deployment.md#6-updates). Dort steht, worauf du achten musst.

Der Chrome-Browser, der die Seitenvorschau aufnimmt, wird getrennt aktualisiert. Mach das ab und zu, denn neue Versionen beheben Sicherheitsprobleme:

```bash
docker pull chromedp/headless-shell:latest
docker compose -f docker/prod/docker-compose.prod.yml up -d chrome
```

---

## Cache verwalten

Im *Cache* merkt sich url.vet aktuelle Ergebnisse. Wenn du denselben Link zweimal prüfst, ist das zweite Ergebnis sofort da. Mit der Zeit leert er sich selbst. Leere ihn von Hand, wenn du geändert hast, wie url.vet Dinge erkennt, und den Unterschied sofort sehen willst.

### Der einfache Weg

Öffne `/admin` auf deiner Website, melde dich an und geh zum Tab **Cache**. Du kannst ein einzelnes Ergebnis oder alle löschen. Das Löschen ist ungefährlich: url.vet prüft die Links einfach noch einmal.

### Über die Befehlszeile

Dafür brauchst du ein kleines Werkzeug namens `jq` (`sudo apt install jq`). Melde dich zuerst mit deinem eigenen Admin-Passwort an:

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" \
  -d '{"password":"your-password"}' | jq -r '.token')
```

Ersetze dabei `your-password` durch dein Passwort. Lösche dann alles:

```bash
curl -X DELETE http://localhost:8080/api/v1/admin/cache \
  -H "Authorization: Bearer $TOKEN"
```

Oder nur das Ergebnis für einen Link:

```bash
curl -X DELETE "http://localhost:8080/api/v1/admin/cache/analyze_result:https://example.com" \
  -H "Authorization: Bearer $TOKEN"
```

### Wie lange sich url.vet etwas merkt

| Was | Wie lange | Name im Cache |
|---|---|---|
| Fertiges Ergebnis | 24 Stunden | `analyze_result:` |
| Registrierung der Domain (Alter, Registrar) | 24 Stunden | `whois_lookup:` |
| Sicherheitszertifikat | 24 Stunden | `tls_combined:` |
| Rang nach Beliebtheit | 24 Stunden | `domain_rank:` |
| Inhalt der Seite | 3 Stunden | `content_check:` |
| Weiterleitungen und Status der Seite | 3 Stunden | `http_combined:` |
| DNS-Einträge | 3 Stunden | `dns_validity:` |
| IP-Adressen | 3 Stunden | `ip_resolution:` |
| Antwort von PhishTank (wird nur gefragt, solange dessen Liste nicht geladen ist) | 3 Stunden | `phishtank:` |
| Google Safe Browsing | 1 Stunde | `safe_browsing:` |
| Google Web Risk | 1 Stunde | `webrisk:` |

Diese Zeiten lassen sich im Code in `server/internal/constants/ttls.go` ändern.

### In den Cache schauen

Für die Entwicklung. Das öffnet die eigene Befehlszeile des Caches:

```bash
docker exec -it urlvet-valkey redis-cli
```

```
SCAN 0 MATCH analyze_result:* COUNT 100      gespeicherte Ergebnisse suchen
TTL "analyze_result:https://example.com"     Sekunden, bis es vergessen wird
DEL "analyze_result:https://example.com"     es löschen
INFO memory                                  wie viel Speicher belegt ist
```

---

## Logs verwalten

Logs sind die Meldungen, die url.vet beim Laufen schreibt. Sie helfen dir herauszufinden, was schiefgegangen ist. IP-Adressen und vollständige Links werden zum Schutz der Privatsphäre weggelassen.

### Logs ansehen

```bash
make logs          # mit Ctrl+C beenden
```

### Logdateien

Wenn in `server/.env` `LOG_DIR=data/logs` gesetzt ist, speichert url.vet zusätzlich eine Logdatei pro Tag. So liest du die von heute:

```bash
docker exec urlvet-backend sh -c 'cat data/logs/$(date -u +%Y-%m/%d).log'
```

So kopierst du alle in den Ordner, in dem du gerade bist:

```bash
docker cp urlvet-backend:/app/data/logs ./urlvet-logs
```

Verwende auf einem Server genau `data/logs`. Dateien an jedem anderen Ort gehen beim nächsten Update verloren. Die Entwicklungsversion kann `LOG_DIR=logs` verwenden. Dann liegen die Dateien in `server/logs/`.

### Alte Logs löschen

url.vet löscht seine Logdateien nie. Sie füllen also langsam die Festplatte. Dieser Befehl löscht Dateien, die älter als 30 Tage sind:

```bash
docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Wenn das jede Nacht um 3:00 Uhr passieren soll, führe `crontab -e` aus und füge diese Zeile am Ende hinzu:

```cron
0 3 * * * docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Docker behält eine eigene Kopie der Meldungen, die ebenfalls wächst. Mit den [Log-Einstellungen von Docker](https://docs.docker.com/engine/logging/configure/) kannst du sie begrenzen.

---

## Funktioniert alles?

```bash
# Antwortet das Backend? Du solltest {"status":"ok"} sehen
curl http://localhost:8080/health

# Laufen alle vier Teile?
docker compose -f docker/prod/docker-compose.prod.yml ps

# Wie viel Arbeitsspeicher und Prozessorzeit verbrauchen sie?
docker stats --no-stream
```

---

## Datendateien aktualisieren

url.vet entscheidet zum Teil, indem es Links mit Listen vergleicht.

### Bedrohungslisten

Das sind Listen bekannter Phishing- und Schadsoftware-Links. **Sie aktualisieren sich selbst**, du musst also nichts tun. So siehst du, wann das zuletzt passiert ist:

```bash
docker logs urlvet-backend 2>&1 | grep "threat feed"
```

Wenn ein Download fehlschlägt, verwendet url.vet die letzte Kopie weiter und versucht es nach 30 Minuten noch einmal. Um einen neuen Download zu erzwingen, lösche die Datei der Liste und starte neu, hier zum Beispiel für URLhaus:

```bash
docker exec urlvet-backend rm data/feeds/urlhaus.txt
docker restart urlvet-backend
```

Mach das bei PhishTank nicht mehrmals hintereinander. Ohne Schlüssel erlaubt es nur wenige Downloads am Tag.

### Rangliste der Domains

Das ist eine Liste der eine Million beliebtesten Websites von [Tranco](https://tranco-list.eu). Bei beliebten Websites ist Phishing weniger wahrscheinlich. So holst du die neueste Liste:

```bash
make update-ranks
make start-b
```

Der erste Befehl lädt die Liste herunter und prüft sie. Der zweite baut das Backend damit neu. Alte Ränge können bis zu einem Tag im Cache bleiben.

### Markenliste

Dieser und der nächste Abschnitt sind für die Entwicklung.

Mit der Markenliste erkennt url.vet Seiten, die sich als bekannte Firma ausgeben. Sie enthält mehr als 500 Marken und steht in `server/internal/constants/brands.go`. Baue nach einer Änderung mit `make start-b` neu. Die Entwicklungsversion lädt sich selbst neu.

Jede Marke kann Folgendes haben:

- `TitleKeywords`: Ausdrücke, die bedeuten, dass sich eine Seite als die Marke ausgibt, egal wo sie vorkommen („paypal“, „banco santander“, „vodafone login“)
- `Names`: kurze Namen, die auch gewöhnliche Websites verwenden („vodafone“, „amazon“). Sie zählen nur auf Seiten, die nach einer Anmeldung oder Zahlung fragen, oder bei kostenlosem Hosting. Wenn der Name einer Marke auch ein Alltagswort, ein Ort oder eine Art von Produkt ist, trage ihn hier ein und nicht in `TitleKeywords`
- `OfficialDomains`: die wichtigsten Domains der Marke, auch die für jedes Land. Wenn eine fehlt, sieht die echte Website wie eine Fälschung aus. url.vet sucht diese Namen auch in anderen Domains. Trage also nur Domains ein, deren Name die Marke *ist*
- `AlsoOfficial`: die anderen Domains der Marke, zum Beispiel `research.google` von Google. Sie zählen als eigene Domains der Marke, aber url.vet sucht ihre Namen nirgendwo sonst. Trage eine Domain hier ein, wenn ihr Name ein gewöhnliches Wort ist, wie „research“
- `Platforms`: Orte, an denen die Marke jeden etwas veröffentlichen lässt, zum Beispiel `blogspot.com` von Google. Eine Seite dort zählt nicht als eigene Seite der Marke
- `ExactTitles`: ganze Seitentitel, die zur Anmeldeseite der Marke gehören, aber als Teil eines längeren Titels zu allgemein wären („Sign in to your account“ gehört Microsoft)
- `TitlePatterns`: reguläre Ausdrücke für Titel mit einer erkennbaren Form („<name> :: Steam Profile“)
- `OwnNames`: für Gruppen, deren Mitglieder eigene Domains haben, zum Beispiel `sparkasse-hannover.de`

Änderungen an Marken wirken auch auf bereits gespeicherte Seiteninhalte. Ein fertiges Ergebnis bleibt aber bis zu 24 Stunden gleich, außer du löschst es.

Für die Suche nach falsch geschriebenen Namen (Typosquatting) werden stattdessen die 5.000 beliebtesten Websites aus der Rangliste verwendet.

### Listen für Hosting, Kurzlinks und Uploads

Ebenfalls in `server/internal/constants/`:

- `trusted_hosting_platforms.go` und `customer_site_hosts.go`: Dienste, deren Subdomains Kunden gehören. Die Website eines Kunden erbt weder Rang noch Alter des Anbieters. Trage hier einen Anbieter ein, wenn er nicht auf der Public Suffix List steht. `ProviderSubdomains` ordnet die eigenen Subdomains des Anbieters (`account.squarespace.com`) weiterhin dem Anbieter zu. `IPHostnameServices` (auch in `customer_site_hosts.go`) sind Namen, die für eine IP-Adresse stehen (`1-2-3-4.sslip.io`, `cprapid.com` von cPanel). Sie werden wie eine reine IP bewertet
- `provider_service_hosts.go`: die eigenen Endpunkte eines Anbieters unter diesen Suffixen
- `user_upload_hosts.go`: Orte, an denen jeder Dateien hochladen kann
- `url_shorteners.go`: Kurzlink-Dienste. `ShortLinkPaths` ist für Websites, bei denen nur manche Pfade weiterleiten (Klick-Tracking in E-Mails, QR-Codes von Flowcode). `UserPageHosts` ist für Dienste, die jedem Nutzer eine Seite unter einem Pfad geben (`linktr.ee/someone`). Eine solche Seite erbt nicht den Rang des Dienstes

So findest du Anbieter, die in diesen Listen fehlen: Vergleiche eine Phishing-Liste mit der Rangliste der eine Million beliebtesten Websites. Suche nach Domains mit Rang, die in der Phishing-Liste mit vielen verschiedenen Subdomains oder vielen kurzen, zufälligen Pfaden vorkommen.

<!-- translated from docs/maintenance.md 4b1fcdfd6f2e -->
