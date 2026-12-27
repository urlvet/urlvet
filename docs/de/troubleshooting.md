# Problemlösung

<!-- languages -->

[English](../troubleshooting.md) · [中文](../zh/troubleshooting.md) · [Español](../es/troubleshooting.md) · [Português (Brasil)](../pt-BR/troubleshooting.md) · [日本語](../ja/troubleshooting.md) · [Français](../fr/troubleshooting.md) · [Русский](../ru/troubleshooting.md) · **Deutsch** · [한국어](../ko/troubleshooting.md) · [Bahasa Indonesia](../id/troubleshooting.md) · [Türkçe](../tr/troubleshooting.md) · [Tiếng Việt](../vi/troubleshooting.md)

<!-- /languages -->

Such dein Problem unten heraus und folge den Schritten. Jede Überschrift ist das, was du auf dem Bildschirm siehst.

**Du weißt nicht, was los ist?** Sieh dir die Logs an. Das sind die Meldungen, die url.vet beim Laufen schreibt. Meist nennen die letzten Zeilen das Problem.

```bash
make logs        # mit Ctrl+C beenden
```

Für die Entwicklungsversion nimm `make dev-logs`.

## url.vet startet nicht

### `"/app/.env": not found`

**Warum:** Deine Einstellungsdatei fehlt.

**Lösung:** Lege sie an und trage dann deine geheimen Schlüssel ein, wie in [Einrichtung, Schritt 3](setup.md#schritt-3-zwei-geheime-schlüssel-eintragen) beschrieben.

```bash
cp server/.env.example server/.env
```

### `ADMIN_JWT_SECRET is not set`

**Warum:** Ein notwendiger geheimer Schlüssel ist leer. Deshalb stoppt das Backend und versucht es immer wieder von vorn.

**Lösung:** Führe `openssl rand -hex 32` aus, füge das Ergebnis in `server/.env` hinter `ADMIN_JWT_SECRET=` ein und führe `make start` aus.

### `permission denied` beim Verbinden mit Docker

**Warum:** Unter Linux dürfen nur bestimmte Benutzer Docker verwenden.

**Lösung:** Füge dich selbst zu dieser Gruppe hinzu. Melde dich dann ab und wieder an. Tu das nur für Personen, denen du vertraust, denn es gibt ihnen die volle Kontrolle über den Computer:

```bash
sudo usermod -aG docker $USER
```

### `Cannot connect to the Docker daemon`

**Warum:** Docker läuft nicht.

**Lösung:** Öffne Docker Desktop und warte, bis es anzeigt, dass es läuft. Führe auf einem Linux-Server `sudo systemctl start docker` aus.

### `port is already allocated`

**Warum:** Ein anderes Programm verwendet denselben Port. Ein Port ist wie eine Türnummer, und jede Nummer kann nur ein Programm verwenden. url.vet braucht 8080 und 3000.

**Lösung:** Oft ist es die andere Version von url.vet. Halte beide mit `make down` und `make dev-down` an und versuche es noch einmal. Wenn das nicht hilft, führe `docker ps` aus und suche in der Liste nach `8080` oder `3000`.

### Ich habe eine Einstellung geändert, und nichts ist passiert

**Warum:** Die Einstellungen werden beim Bauen von url.vet hineinkopiert. Ein Neustart reicht deshalb nicht.

**Lösung:** Führe `make start` aus. Das baut url.vet neu.

## Die Website öffnet sich, aber Prüfungen schlagen fehl

Prüfe zuerst, ob das Backend läuft:

```bash
curl http://localhost:8080/health
```

Wenn du nicht `{"status":"ok"}` siehst, schau in die Logs. Wenn du es siehst, erreicht die Website das Backend nicht. So findest du heraus, warum: Öffne die Website, drücke `F12`, wähle den Tab **Network** (Netzwerk) und prüfe einen Link. Die fehlgeschlagene Anfrage erscheint in Rot.

### Die rote Anfrage geht an `localhost`, aber die Website ist im Internet

**Warum:** Der Website wurde nie die Adresse deiner API mitgeteilt. Deshalb sucht sie auf dem Computer jedes Besuchers danach.

**Lösung:** Trage die Adresse in `web/website/.env` ein und führe `make start` aus. Siehe [Auf einem Server betreiben](deployment.md#1-herunterladen-und-einrichten).

### Dort steht `CORS` oder `403`

**Warum:** Das Backend nimmt nur Anfragen von Websites an, die auf seiner Liste stehen. Deine steht nicht darauf.

**Lösung:** Setze in `server/.env` `CORS_ALLOWED_ORIGINS` auf die Adresse deiner Website, zum Beispiel `https://yourdomain.com`. Schreibe `https://` mit dazu und lass den letzten `/` weg. Führe dann `make start` aus.

### Dort steht `mixed content`

**Warum:** Deine Website verwendet `https://`, aber die eingetragene API-Adresse beginnt mit `http://`. Browser blockieren das.

**Lösung:** Verwende in `web/website/.env` die `https://`-Adresse und führe dann `make start` aus.

## Ergebnisse

### Die Seitenvorschau fehlt

Das Urteil stimmt trotzdem, denn die Vorschau wird getrennt erstellt. Manche Websites blockieren automatische Besucher. Ein paar fehlende Vorschaubilder sind also normal.

Wenn *jede* Seitenvorschau fehlt, führe `docker ps` aus und prüfe, ob `urlvet-chrome` in der Liste steht. Wenn nicht, führe `make up` aus.

### Im Ergebnis steht, dass einige Prüfungen nicht fertig wurden

Eine Website oder ein Dienst hat zu lange für die Antwort gebraucht. Prüfe den Link noch einmal. Unvollständige Ergebnisse werden nicht gespeichert, du bekommst also ein neues.

Wenn das bei jedem Link passiert, blockiert vielleicht die Firewall deines Servers ausgehende Verbindungen. url.vet braucht die ausgehenden Ports 53, 80, 443 und 43.

### Ich habe eine Erkennungsregel geändert, aber das Ergebnis ist dasselbe

Ergebnisse werden 24 Stunden lang gespeichert. [Lösche die gespeicherten Ergebnisse](maintenance.md#cache-verwalten) und prüfe noch einmal.

### Das Urteil ist falsch

Das tut uns leid. Verwende den Knopf zum Melden auf der Ergebnisseite oder [sag uns auf GitHub Bescheid](https://github.com/urlvet/urlvet/issues) und gib den Link an.

## Limits

### Alle bekommen gleichzeitig „zu viele Anfragen“ (too many requests)

**Warum:** Das Backend hält alle deine Besucher für eine einzige Person. Meist liegt das daran, dass es die Adresse deines Proxys statt ihrer Adressen sieht.

**Lösung:** Siehe [Client-IP und Anfragelimit](configuration.md#client-ip-und-anfragelimit).

### In den Logs steht `rate limiting disabled`

**Warum:** Das Backend konnte beim Start den Cache nicht erreichen. Deshalb begrenzt es die Anfragen nicht.

**Lösung:** Führe `docker ps` aus und prüfe, ob bei `urlvet-valkey` `healthy` steht. Starte dann das Backend neu:

```bash
docker compose -f docker/prod/docker-compose.prod.yml restart backend
```

## Admin-Seite

### `admin access not configured`

Du hast noch kein Passwort festgelegt. Siehe [Sicherheit](security.md#einrichtung).

### Mein Passwort ist richtig, wird aber abgelehnt

Öffne `server/.env` und prüfe, ob der Hash in einfachen Anführungszeichen steht:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Korrigiere das bei Bedarf und führe dann `make start` aus.

## Es klappt immer noch nicht?

Frag in den [Diskussionen](https://github.com/urlvet/urlvet/discussions). Schreib uns, was du getan hast, was du erwartet hast und was passiert ist. Füge die letzten Zeilen der Logs hinzu. **Entferne vorher Passwörter und geheime Schlüssel.**

Wenn du glaubst, ein Sicherheitsproblem gefunden zu haben, [melde es bitte vertraulich](security-policy.md).

<!-- translated from docs/troubleshooting.md 417c98eb36f5 -->
