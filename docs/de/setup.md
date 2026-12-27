# Einrichtung

<!-- languages -->

[English](../setup.md) · [中文](../zh/setup.md) · [Español](../es/setup.md) · [Português (Brasil)](../pt-BR/setup.md) · [日本語](../ja/setup.md) · [Français](../fr/setup.md) · [Русский](../ru/setup.md) · **Deutsch** · [한국어](../ko/setup.md) · [Bahasa Indonesia](../id/setup.md) · [Türkçe](../tr/setup.md) · [Tiếng Việt](../vi/setup.md)

<!-- /languages -->

Diese Seite zeigt dir, wie du deine eigene Kopie von url.vet auf deinem Computer betreibst. Du musst nicht programmieren können: Kopiere jeden Befehl, füge ihn in ein Terminal ein und drücke Enter.

Es dauert etwa 10 Minuten. Die meiste Zeit wartest du auf Downloads.

> **Du willst nur einen Link prüfen?** Dann brauchst du nichts davon. Geh auf [url.vet](https://url.vet).
>
> **Andere sollen deine Kopie über das Internet nutzen?** Folge stattdessen [Auf einem Server betreiben](deployment.md).

## Bevor du anfängst

Du brauchst:

- **Ein Terminal**, also das Fenster, in das du Befehle eintippst. Öffne auf einem Mac die App *Terminal*. Suche unter Linux nach *Terminal* oder *Konsole*.
- **Docker**, ein kostenloses Programm, das url.vet und alles Nötige ausführt. So musst du nicht jeden Teil einzeln installieren. Hol dir [Docker Desktop](https://docs.docker.com/get-started/get-docker/) und öffne es einmal.
- **git**, **make** und **openssl**, drei kleine Werkzeuge. Ein Mac bietet dir die Installation an, wenn du eines davon zum ersten Mal benutzt. Führe unter Linux oder WSL `sudo apt install git make openssl` aus.
- **Etwa 1 GB freien Arbeitsspeicher.**

**Unter Windows** brauchst du nur Docker Desktop und [git](https://git-scm.com/downloads/win). Folge dann [Unter Windows starten](#unter-windows-starten) statt den Schritten unten.

Prüfe so, ob Docker bereit ist:

```bash
docker compose version
```

Du solltest eine Versionsnummer sehen, die mit `v2` oder höher beginnt. Wenn du einen Fehler siehst, öffne Docker Desktop und versuche es noch einmal.

## url.vet starten

### Schritt 1: url.vet herunterladen

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

Die erste Zeile lädt url.vet in einen Ordner namens `urlvet` herunter. Die zweite Zeile wechselt in diesen Ordner. Führe alle weiteren Befehle dort aus.

### Schritt 2: Einstellungsdateien anlegen

```bash
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

Dateien namens `.env` enthalten deine Einstellungen und Passwörter. Diese Befehle erstellen deine eigenen Kopien aus den Beispielen. Wenn du diesen Schritt auslässt, schlagen die nächsten fehl.

### Schritt 3: Zwei geheime Schlüssel eintragen

url.vet braucht zwei lange, zufällige Passwörter, die geheimen Schlüssel. Du musst sie dir nie merken und nie eintippen. Dieser Befehl erzeugt eines:

```bash
openssl rand -hex 32
```

Er gibt etwas aus wie `9f2c1e…`. Führe ihn zweimal aus, damit du zwei verschiedene hast, und trage sie hier ein:

| Öffne diese Datei | Suche diese Zeile | Was der Schlüssel schützt |
|---|---|---|
| `server/.env` | `ADMIN_JWT_SECRET=` | Anmeldungen auf der Admin-Seite |
| `docker/prod/.env` | `CACHE_PASSWORD=` | Den Cache, in dem url.vet aktuelle Ergebnisse aufbewahrt |

Füge jeden direkt hinter dem `=` ein, ohne Leerzeichen:

```
ADMIN_JWT_SECRET=9f2c1e…
```

Du kannst jeden Texteditor verwenden. Im Terminal geht es so: Führe `nano server/.env` aus und mache deine Änderung. Drücke dann `Ctrl+O` und `Enter` zum Speichern und `Ctrl+X` zum Schließen. (`Ctrl` heißt auf deutschen Tastaturen `Strg`.)

In `server/.env` gibt es auch eine Zeile namens `CACHE_PASSWORD=`. Lass sie leer. Mehr musst du nicht ändern.

### Schritt 4: Starten

```bash
make start
```

Beim ersten Mal dauert das ein paar Minuten. Wenn du `Production started` siehst, läuft url.vet.

### Schritt 5: Prüfen, ob es funktioniert

Öffne **[localhost:3000](http://localhost:3000)** in deinem Browser und prüfe einen Link. `localhost` bedeutet „dieser Computer“. Deshalb kannst nur du diese Adresse öffnen.

Wenn die Seite nicht aufgeht oder Prüfungen fehlschlagen, sieh unter [Problemlösung](troubleshooting.md) nach.

## Unter Windows starten

Öffne Docker Desktop und warte, bis es läuft. Öffne dann die **PowerShell** über das Startmenü und führe diese Befehle aus.

**1. Lade url.vet herunter und lege deine Einstellungsdateien an:**

```powershell
git clone https://github.com/urlvet/urlvet.git
cd urlvet
copy server/.env.example server/.env
copy docker/prod/.env.sample docker/prod/.env
```

**2. Erzeuge zwei geheime Schlüssel.** Führe diesen Befehl zweimal aus. Jedes Mal gibt er ein langes, zufälliges Passwort aus:

```powershell
docker run --rm alpine/openssl rand -hex 32
```

**3. Speichere die geheimen Schlüssel.** Öffne jede Datei im Editor (Notepad), füge je einen Schlüssel direkt hinter dem `=` ein und speichere:

```powershell
notepad server/.env
notepad docker/prod/.env
```

In der ersten Datei heißt die Zeile `ADMIN_JWT_SECRET=`. In der zweiten heißt sie `CACHE_PASSWORD=`.

**4. Starte url.vet.** Beim ersten Mal dauert das ein paar Minuten:

```powershell
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
```

**5. Öffne [localhost:3000](http://localhost:3000)** in deinem Browser und prüfe einen Link.

Windows kennt den Befehl `make` nicht, der auf diesen Seiten vorkommt. Verwende stattdessen diese Befehle, und zwar im Ordner `urlvet`:

| Statt | Führe das aus |
|---|---|
| `make start` | `docker compose -f docker/prod/docker-compose.prod.yml up -d --build` |
| `make up` | `docker compose -f docker/prod/docker-compose.prod.yml up -d` |
| `make down` | `docker compose -f docker/prod/docker-compose.prod.yml down` |
| `make logs` | `docker compose -f docker/prod/docker-compose.prod.yml logs -f` |

Wenn du den Code ändern willst, installiere [WSL](https://learn.microsoft.com/windows/wsl/install). Damit bekommst du ein Linux-Terminal, in dem jeder Befehl auf diesen Seiten funktioniert.

## Im Alltag

| Was du tun willst | Führe das aus |
|---|---|
| url.vet anhalten (deine Daten bleiben erhalten) | `make down` |
| url.vet wieder starten | `make up` |
| Sehen, was url.vet gerade macht | `make logs` (mit `Ctrl+C` beenden) |
| Eine geänderte Einstellungsdatei übernehmen | `make start` |
| Die neueste Version holen | `git pull`, dann `make start` |

> **Vorsicht mit `make clean`.** Der Befehl löscht die Daten von url.vet, auch alle Meldungen, die dir jemand geschickt hat. Außerdem entfernt er unbenutzte Dinge aus deinen *anderen* Docker-Projekten. Um url.vet anzuhalten, nimm `make down`.

### Admin-Seite einschalten (optional)

Die Admin-Seite zeigt aktuelle Prüfungen und Meldungen von Nutzern. Um sie zu verwenden, [lege ein Admin-Passwort fest](security.md#einrichtung) und öffne dann [localhost:3000/admin](http://localhost:3000/admin).

---

## Für die Entwicklung

Der Rest dieser Seite ist für alle, die den Code von url.vet ändern wollen.

### Entwickeln

Die Entwicklungsversion aktualisiert sich selbst, wenn du den Code bearbeitest. Sie hat ihre eigene Einstellungsdatei für das Cache-Passwort:

```bash
cp docker/dev/.env.sample docker/dev/.env      # danach darin CACHE_PASSWORD setzen
make dev-start
```

Sie verwendet auch `server/.env` aus [Schritt 2](#schritt-2-einstellungsdateien-anlegen), einschließlich `ADMIN_JWT_SECRET`.

| | Adresse |
|---|---|
| Website | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| Testseite der API (Swagger) | http://localhost:8080/swagger/index.html |

Die Entwicklungsversion und die normale Version verwenden beide Port 8080. Halte also die eine an, bevor du die andere startest. Wenn du `server/.env` geändert hast, führe `make dev-restart` aus.

### Ohne Docker

Du brauchst [Go](https://go.dev/dl/) (in der Version, die in `server/go.mod` steht), [Air](https://github.com/air-verse/air), [Node.js](https://nodejs.org) 24 und Redis oder Valkey, das auf deinem Computer läuft.

Das Backend liest seine Einstellungsdatei nur innerhalb von Docker. Außerhalb von Docker musst du die Einstellungen zuerst in dein Terminal laden.

Starte in einem Terminal das Backend:

```bash
set -a; . server/.env; set +a
export CACHE_ADDR=localhost:6379
make local-run-backend
```

Starte in einem zweiten Terminal die Website:

```bash
cd web/website && npm install && cd ../..
make local-run-frontend
```

Für die Seitenvorschau wird das Chrome oder Chromium auf deinem Computer verwendet. Wenn Redis oder Valkey nicht läuft, funktionieren die Prüfungen trotzdem. Dann werden aber keine Ergebnisse gespeichert, und es gibt kein Anfragelimit.

### Alle Befehle

Mit `make help` siehst du alle Befehle. Die wichtigsten:

| Befehl | Was er macht |
|---|---|
| `make start` / `make dev-start` | Bauen und starten |
| `make up` / `make dev-up` | Starten, ohne zu bauen |
| `make down` / `make dev-down` | Anhalten |
| `make logs` / `make dev-logs` | Die Logs anzeigen |
| `make start-b` | Alles außer der Website bauen und starten |
| `make dev-restart` | Die Entwicklungsversion neu starten |
| `make ps` | Die Container der Entwicklungsversion auflisten |
| `make sh-backend` | Ein Terminal im Backend der Entwicklungsversion öffnen |
| `make doctor` | Prüfen, ob Docker und Go installiert sind |
| `make ci` | Alle Kontrollen und Tests ausführen. Siehe [Tests](testing.md) |

### Ohne make

Wenn du `make` nicht installieren kannst, nimm stattdessen diese Befehle:

```bash
# Normale Version: starten, Logs anzeigen, anhalten
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
docker compose -f docker/prod/docker-compose.prod.yml logs -f
docker compose -f docker/prod/docker-compose.prod.yml down

# Entwicklungsversion: starten, Logs anzeigen, anhalten
docker compose -f docker/dev/docker-compose.dev.yml up -d --build
docker compose -f docker/dev/docker-compose.dev.yml logs -f
docker compose -f docker/dev/docker-compose.dev.yml down
```

### Chrome-Erweiterung

Siehe die [eigene Anleitung der Erweiterung](chrome-extension.md).

<!-- translated from docs/setup.md ca901f71b7a0 -->
