# Konfiguration

<!-- languages -->

[English](../configuration.md) · [中文](../zh/configuration.md) · [Español](../es/configuration.md) · [Português (Brasil)](../pt-BR/configuration.md) · [日本語](../ja/configuration.md) · [Français](../fr/configuration.md) · [Русский](../ru/configuration.md) · **Deutsch** · [한국어](../ko/configuration.md) · [Bahasa Indonesia](../id/configuration.md) · [Türkçe](../tr/configuration.md) · [Tiếng Việt](../vi/configuration.md)

<!-- /languages -->

Diese Seite führt alle Einstellungen auf, die du ändern kannst. Die meisten brauchen nur ein paar davon: Beginne mit [den wichtigsten Einstellungen](#die-wichtigsten-einstellungen) und lass den Rest, wie er ist.

## So funktionieren die Einstellungen

Einstellungen stehen in kleinen Textdateien namens `.env`. Jede Zeile besteht aus einem Namen, einem Gleichheitszeichen und einem Wert, ohne Leerzeichen um das `=`:

```
PORT=8080
```

Es gibt drei Dateien:

| Datei | Wofür sie ist | Lege sie als Kopie an von |
|---|---|---|
| `server/.env` | Das Backend, das die Prüfungen durchführt | `server/.env.example` |
| `docker/prod/.env` | Das Cache-Passwort | `docker/prod/.env.sample` |
| `web/website/.env` | Die Website | `web/website/.env.sample` |

Die Entwicklungsversion verwendet `docker/dev/.env` statt `docker/prod/.env`.

**Führe nach dem Ändern einer Einstellung `make start` aus.** Einstellungen werden beim Bauen von url.vet hineinkopiert. Ein Neustart reicht deshalb nicht. Führe bei der Entwicklungsversion `make dev-restart` aus.

Diese Dateien enthalten geheime Schlüssel. Gib sie nicht weiter und lade sie nirgends hoch.

## Die wichtigsten Einstellungen

| Einstellung | Datei | Wann du sie brauchst |
|---|---|---|
| `ADMIN_JWT_SECRET` | `server/.env` | Immer. Ohne sie startet das Backend nicht |
| `CACHE_PASSWORD` | `docker/prod/.env` | Immer |
| `ADMIN_PASSWORD_HASH` | `server/.env` | Um die Admin-Seite zu verwenden |
| `CORS_ALLOWED_ORIGINS` | `server/.env` | Wenn andere deine Kopie über das Internet nutzen |
| `PUBLIC_BASE_URL` | `web/website/.env` | Wenn andere deine Kopie über das Internet nutzen |

Einen zufälligen geheimen Schlüssel erzeugst du mit `openssl rand -hex 32`.

## Backend (`server/.env`)

### Allgemein

| Einstellung | Wenn du sie leer lässt | Was sie macht |
|---|---|---|
| `ENV` | Läuft im normalen Modus | `DEV` zeigt ausführlichere, farbige Logs und fügt eine Testseite für die Entwicklung hinzu. Verwende auf einem echten Server `PROD` |
| `PORT` | `8080` | Der Port, auf dem das Backend Anfragen annimmt. Docker setzt ihn für dich |
| `CORS_ALLOWED_ORIGINS` | Jede Website ist erlaubt | Welche Websites dein Backend verwenden dürfen. Schreibe die vollständige Adresse deiner Website, zum Beispiel `https://yourdomain.com`, ohne `/` am Ende. Trenne mehrere mit Kommas. Wenn deine eigene Website nicht dabei ist, schlagen ihre Prüfungen fehl |
| `CHROME_URL` | Verwendet das Chrome auf demselben Computer | Wo das Chrome zu finden ist, das die Seitenvorschau aufnimmt. Docker setzt das für dich |
| `REPORTS_FILE` | `data/reports.jsonl` | Wo die Meldungen über falsche Ergebnisse gespeichert werden |

### Admin-Seite

| Einstellung | Wenn du sie leer lässt | Was sie macht |
|---|---|---|
| `ADMIN_JWT_SECRET` | **Das Backend startet nicht** | Ein zufälliger geheimer Schlüssel, der Admins sicher angemeldet hält |
| `ADMIN_PASSWORD_HASH` | Niemand kann sich anmelden | Eine unkenntlich gemachte Version des Admin-Passworts. Siehe [So erzeugst du sie](security.md#einrichtung). Lass die einfachen Anführungszeichen darum stehen |

### Logs

| Einstellung | Wenn du sie leer lässt | Was sie macht |
|---|---|---|
| `LOG_DIR` | Es werden keine Logdateien gespeichert | Der Ordner für Logdateien, eine Datei pro Tag. Verwende auf einem Server `data/logs`: Dateien an jedem anderen Ort gehen beim nächsten Update verloren |
| `LOG_TIMEZONE` | `UTC` | Die Zeitzone für die Uhrzeiten in den Logs, zum Beispiel `Asia/Kolkata` oder `America/New_York` |

### Cache

Der Cache merkt sich aktuelle Ergebnisse. Wenn du denselben Link noch einmal prüfst, ist das Ergebnis deshalb sofort da. Er läuft mit einem Programm namens Valkey, das genauso funktioniert wie Redis.

Mit Docker kannst du diese Einstellungen ignorieren. Docker setzt die ersten beiden selbst und verwendet dafür das Passwort aus `docker/prod/.env`.

| Einstellung | Wenn du sie leer lässt | Was sie macht |
|---|---|---|
| `CACHE_ADDR` | `urlvet-valkey-dev:6379` | Wo der Cache ist. Verwende ohne Docker `localhost:6379` |
| `CACHE_PASSWORD` | Kein Passwort | Das Passwort des Caches |
| `CACHE_DB` | `0` | Welche Datenbanknummer verwendet wird |
| `CACHE_POOL_SIZE` | `50` | Wie viele Verbindungen zum Cache gleichzeitig offen sein können |
| `CACHE_MIN_IDLE_CONNS` | `10` | Wie viele Verbindungen bereitgehalten werden |

### Client-IP und Anfragelimit

Um Missbrauch zu verhindern, darf jeder Besucher 20 Anfragen pro Minute stellen. url.vet unterscheidet Besucher anhand ihrer IP-Adresse. Das ist die Nummer, die eine Verbindung im Internet kennzeichnet.

**Die meisten müssen hier nichts ändern.** Such deine Situation heraus:

| Deine Situation | Was zu tun ist |
|---|---|
| Du nutzt url.vet nur auf deinem eigenen Computer | Nichts |
| Caddy, nginx oder Traefik auf demselben Server | Nichts. Für nginx kopiere die Einstellungen aus [Auf einem Server betreiben](deployment.md#4-alternative-nginx) |
| Cloudflare vor Caddy oder nginx | Hier nichts, aber [ändere die Einstellungen deines Proxys](deployment.md#hinter-cloudflare) |
| Ein Proxy auf einem anderen Rechner | Nichts, wenn er eine private Adresse hat. Sonst `TRUSTED_PROXIES=<seine Adresse>` |
| Cloudflare verbindet sich direkt mit dem Backend | `TRUSTED_PLATFORM=cloudflare`, und [richte eine Firewall ein](deployment.md#5-firewall) |
| Fly.io oder Google App Engine | `TRUSTED_PLATFORM=flyio` oder `TRUSTED_PLATFORM=google-app-engine` |
| Überhaupt kein Proxy | Nichts, oder `TRUSTED_PROXIES=none`, wenn du es streng willst |

**Was ist ein Proxy?** Ein Programm wie Caddy oder nginx, das vor url.vet steht und Besucher weiterreicht.

**Warum es diese Einstellung gibt.** Hinter einem Proxy scheint jeder Besucher von der Adresse des Proxys zu kommen. Deshalb hängt der Proxy an jede Anfrage eine Notiz mit der echten Adresse des Besuchers (einen Header namens `X-Forwarded-For` oder `X-Real-IP`). Aber jeder kann eine falsche Notiz schreiben und sich jedes Mal als neuer Besucher ausgeben. Darum glaubt url.vet nur den Notizen von Proxys, denen es vertraut.

| Einstellung | Wenn du sie leer lässt | Was sie macht |
|---|---|---|
| `TRUSTED_PROXIES` | Vertraut diesem Computer und privaten Netzwerken | Welchen Proxys geglaubt wird: IP-Adressen oder Adressbereiche, mit Kommas getrennt. `none` glaubt niemandem. `all` glaubt allen, und dann kann jeder das Limit umgehen |
| `TRUSTED_PLATFORM` | Wird nicht verwendet | Für einen Dienst wie Cloudflare, der sich *direkt* mit dem Backend verbindet: `cloudflare`, `flyio`, `google-app-engine` oder der Name eines Headers |

Gut zu wissen:

- **Wenn alle gleichzeitig das Limit erreichen**, sieht das Backend die Adresse deines Proxys statt der Adressen deiner Besucher. Es schreibt dann auch eine Warnung in die Logs. Trage deinen Proxy in `TRUSTED_PROXIES` ein.
- **`TRUSTED_PROXIES` ersetzt die normale Liste** und ergänzt sie nicht. Gib also jeden Proxy an, den du verwendest.
- **Wenn du `TRUSTED_PLATFORM` verwendest, stelle sicher, dass nur diese Plattform das Backend erreichen kann**, zum Beispiel mit einer Firewall, die nur deren IP-Bereiche erlaubt. Sonst kann jeder, der sich direkt verbindet, seine Adresse fälschen. Verwende auf einem gemieteten Server [die Firewall deines Anbieters](deployment.md#5-firewall), denn Docker umgeht die in Linux eingebaute (UFW).
- **Wenn ein Proxy auf deinem Server zwischen der Plattform und url.vet steht**, verwende `TRUSTED_PLATFORM` nicht. Ändere stattdessen die Einstellungen des Proxys.
- **Zu den privaten Netzwerken gehört auch dein Netzwerk zu Hause oder im Büro.** Jemand darin könnte seine Adresse fälschen. Wenn dir das Sorgen macht, setze `TRUSTED_PROXIES` nur auf die Adresse deines Proxys.

<details>
<summary>Technische Einzelheiten</summary>

Standardmäßig wird den Adressen `127.0.0.0/8`, `::1`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` und `fc00::/7` vertraut. Ein Proxy, der auf dem Docker-Host läuft, verbindet sich über das Docker-Gateway (`172.17.0.1` oder ähnlich) und ist damit abgedeckt.

`X-Forwarded-For` wird von rechts nach links gelesen. Das Backend überspringt vertrauenswürdige Adressen und nimmt die erste, der es nicht vertraut. Alles, was ein Besucher vorne hinzufügt, wird also nie erreicht. Beim Start schreibt das Backend in die Logs, welchen Adressen es vertraut.

</details>

### Bedrohungslisten (auch `server/.env`)

Bedrohungslisten (englisch: threat feeds) sind Listen von Links, die bereits als Phishing oder Schadsoftware gemeldet wurden. url.vet lädt sie herunter und vergleicht jeden Link damit. Es kann auch Google fragen.

PhishTank funktioniert ohne Einrichtung. Die anderen sind optional, und **jede hat eigene Regeln, wer sie nutzen darf**. Sieh dir also zuerst diese Spalte an.

| Quelle | Einstellung | Kosten | Wer sie nutzen darf |
|---|---|---|---|
| [PhishTank](https://phishtank.org) | `FEED_PHISHTANK`. Bereits eingeschaltet; `0` schaltet sie aus | Kostenlos, kein Konto | Alle, auch Unternehmen |
| [URLhaus](https://auth.abuse.ch) | `URLHAUS_AUTH_KEY`. Trage deinen Schlüssel ein, um sie einzuschalten | Kostenloser Schlüssel, keine Karte | Nicht gewinnorientierte Nutzung. Unternehmen brauchen ein Abo von Spamhaus |
| Google Safe Browsing | `SAFE_BROWSING_API_KEY`. Trage deinen Schlüssel ein, um es einzuschalten | Kostenlos, keine Karte | Nur nicht kommerzielle Nutzung |
| Google Web Risk | `WEBRISK_API_KEY`. Trage deinen Schlüssel ein, um es einzuschalten | Braucht ein Rechnungskonto. 100.000 Prüfungen im Monat sind kostenlos, danach 0,50 $ pro 1.000 | Alle, auch Unternehmen |
| OpenPhish | `FEED_OPENPHISH`. `1` schaltet sie ein | Kostenlos | Nur private oder akademische Forschung. Wer damit Kunden schützen will, braucht die schriftliche Erlaubnis von OpenPhish |

**Und der Datenschutz?** Die Listen von PhishTank, URLhaus und OpenPhish werden heruntergeladen. Niemand erfährt also, welche Links du prüfst. Safe Browsing bekommt nur ein kurzes, unkenntlich gemachtes Stück jedes Links. Das ist zu wenig, um den Link zu erkennen. **Web Risk bekommt den ganzen Link.** PhishTank wird nur dann direkt nach einem Link gefragt, wenn seine Liste noch nicht geladen ist.

Weitere Einstellungen:

| Einstellung | Wenn du sie leer lässt | Was sie macht |
|---|---|---|
| `PHISHTANK_API_KEY` | Die Liste wird alle 6 Stunden aktualisiert | Aktualisiert die Liste jede Stunde. PhishTank nimmt zurzeit keine neuen Konten an |
| `PHISHTANK_USER_AGENT` | Ein allgemeiner Name wird verwendet | Wie sich url.vet vorstellt. PhishTank bittet um `phishtank/<dein Benutzername>` |
| `FEEDS_DIR` | `data/feeds` | Wo heruntergeladene Listen gespeichert werden |
| `THREAT_LOOKUPS` | Alles oben funktioniert normal | `0` schaltet alle Listen und alle Google-Prüfungen aus, um die eigene Erkennung von url.vet zu testen |

Auch wenn du url.vet mit einer kommerziellen Lizenz nutzt, musst du die eigenen Regeln jeder Quelle einhalten.

## Docker Compose (`docker/prod/.env`)

| Einstellung | Was sie macht |
|---|---|
| `CACHE_PASSWORD` | Das Passwort des Caches. Docker gibt es an den Cache und an das Backend weiter. Du musst es also nur hier setzen |

Die Entwicklungsversion liest dieselbe Einstellung aus `docker/dev/.env`.

## Website (`web/website/.env`)

| Einstellung | Wenn du sie leer lässt | Was sie macht |
|---|---|---|
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | Die Adresse deines Backends, mit `/api/v1` am Ende, zum Beispiel `https://api.yourdomain.com/api/v1`. Die Browser deiner Besucher verwenden sie, sie muss also aus dem Internet erreichbar sein |

Jeder Besucher kann Einstellungen sehen, die mit `PUBLIC_` beginnen. Trage dort also nie etwas Geheimes ein.

<!-- translated from docs/configuration.md eb1be69c6ed3 -->
