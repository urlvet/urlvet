# Sicherheit

<!-- languages -->

[English](../security.md) · [中文](../zh/security.md) · [Español](../es/security.md) · [Português (Brasil)](../pt-BR/security.md) · [日本語](../ja/security.md) · [Français](../fr/security.md) · [Русский](../ru/security.md) · **Deutsch** · [한국어](../ko/security.md) · [Bahasa Indonesia](../id/security.md) · [Türkçe](../tr/security.md) · [Tiếng Việt](../vi/security.md)

<!-- /languages -->

Auf dieser Seite geht es um zwei Dinge: wie du das Admin-Passwort festlegst und wie url.vet verhindert, dass gefährliche Links deinem Server schaden.

Du hast ein Sicherheitsproblem gefunden? Bitte [melde es vertraulich](security-policy.md).

## Anmeldung für Admins

Die Admin-Seite (`/admin` auf deiner Website) zeigt aktuelle Prüfungen, Fehler und Meldungen von Nutzern. Sie ist durch ein Passwort geschützt, das du festlegst.

url.vet speichert nie das Passwort selbst. Es speichert einen *Hash*: eine unkenntlich gemachte Version, mit der sich ein Passwort prüfen lässt, aus der man es aber nicht zurückgewinnen kann. Wenn jemand den Hash sieht, kennt er dein Passwort trotzdem nicht.

### Einrichtung

**Schritt 1: Mach aus deinem Passwort einen Hash**

Wähle ein langes Passwort. Vier oder mehr zufällige Wörter eignen sich gut. Such dir dann einen dieser zwei Wege aus. Beide ergeben die gleiche Art von Hash.

| | Gut für |
|---|---|
| [Option A: eine Website](#option-a-eine-website-verwenden) | Der einfachste Weg. Keine Befehle |
| [Option B: das Terminal](#option-b-das-terminal-verwenden) | Der vertraulichste Weg. Dein Passwort verlässt deinen Computer nie. Für Mac, Linux und WSL |

#### Option A: eine Website verwenden

> **Nimm ein neues Passwort, das du nirgendwo sonst verwendest.** Du tippst es in eine Website ein, die nicht von url.vet betrieben wird. Für einen öffentlichen Server empfehlen wir Option B.

1. Öffne [argon2.online](https://argon2.online).
2. Fülle das Formular aus:

   | Feld | Was du eingibst |
   |---|---|
   | Plain Text Input (Klartext) | Dein Passwort |
   | Salt | Etwa 16 zufällige Buchstaben und Zahlen. Du musst sie dir nicht merken |
   | Parallelism Factor (Parallelität) | `4` |
   | Memory Cost (Speicherbedarf) | `65536` |
   | Iterations (Durchläufe) | `3` |
   | Hash Length (Länge des Hashs) | `32` |

3. Wenn du einen Typ wählen kannst, wähle **Argon2id**.
4. Erzeuge den Hash und kopiere die **Encoded Form** (kodierte Form). Sie muss mit `$argon2id$` beginnen. Wenn sie mit `$argon2i$` oder `$argon2d$` beginnt, ändere den Typ auf Argon2id und versuche es noch einmal.

Mach jetzt mit Schritt 2 weiter.

#### Option B: das Terminal verwenden

Führe diese Befehle nacheinander einzeln aus:

```bash
read -rs PW
```

Tippe dein Passwort ein und drücke Enter. Während du tippst, erscheint nichts auf dem Bildschirm. Das ist normal.

```bash
printf %s "$PW" | docker run --rm -i alpine sh -c \
  'apk add -q argon2 && argon2 "$(head -c 16 /dev/urandom | base64)" -id -t 3 -m 16 -p 4 -l 32 -e'
```

Das gibt den Hash aus, eine lange Zeile, die mit `$argon2id$` beginnt. Kopiere sie ganz. Lass dann das Terminal dein Passwort vergessen:

```bash
unset PW
```

**Schritt 2: Speichere den Hash**

Öffne `server/.env`, suche `ADMIN_PASSWORD_HASH` und füge den Hash zwischen den einfachen Anführungszeichen ein:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Lass die einfachen Anführungszeichen stehen. Ohne sie geht ein Teil des Hashs verloren, und dein Passwort funktioniert nicht.

**Schritt 3: Prüfe, ob der geheime Schlüssel für Anmeldungen gesetzt ist**

In derselben Datei muss `ADMIN_JWT_SECRET` einen Wert haben. Wenn du der [Anleitung zur Einrichtung](setup.md#schritt-3-zwei-geheime-schlüssel-eintragen) gefolgt bist, ist das schon so. Wenn nicht, führe `openssl rand -hex 32` aus und füge das Ergebnis hinter dem `=` ein.

Mit diesem geheimen Schlüssel erkennt url.vet dich nach der Anmeldung wieder. Wenn du ihn später änderst, werden alle abgemeldet.

**Schritt 4: Starte mit den neuen Einstellungen neu**

```bash
make start
```

Verwende unter Windows den [Windows-Befehl](setup.md#unter-windows-starten). Verwende für die Entwicklungsversion `make dev-restart`.

### Anmelden

Öffne `/admin` auf deiner Website und gib dein Passwort ein. Du bleibst 24 Stunden lang angemeldet oder bis du den Tab schließt.

Nach 5 Versuchen in einer Minute musst du warten, bis die Minute vorbei ist. Das bremst jeden, der dein Passwort erraten will, hält ihn aber nicht auf. Ein langes Passwort ist also trotzdem wichtig.

## Schutz vor SSRF

**Die Gefahr.** url.vet öffnet Links, die Fremde ihm schicken. Jemand könnte einen Link schicken, der *in* dein Netzwerk zeigt, etwa auf die Einstellungsseite deines Routers. So könnte er versuchen, url.vet dazu zu bringen, ihm etwas Privates zu zeigen. Dieser Trick heißt *Server-Side Request Forgery*, kurz SSRF.

**Der Schutz.** url.vet verbindet sich nur mit Adressen im öffentlichen Internet. Es gibt drei Schichten:

1. **Jede Verbindung wird geprüft.** Bevor sich das Backend irgendwohin verbindet, schlägt es die Adresse nach und weigert sich, wenn sie privat ist. Dann verbindet es sich mit genau der Adresse, die es geprüft hat. So kann sie zwischendurch nicht ausgetauscht werden.
2. **Auch Chrome wird geprüft.** Die Seitenvorschau nimmt ein echter Chrome-Browser auf, und eine Seite kann nach dem Öffnen versuchen, weitere Adressen zu laden. Der gesamte Datenverkehr von Chrome läuft durch einen Filter im Backend, der dieselbe Regel anwendet.
3. **Chrome ist eingesperrt.** Es läuft in seinem eigenen privaten Docker-Netzwerk. Das Internet, den Cache und deine anderen Dienste erreicht es nur durch diesen Filter.

## Schutz der Website

Die Website gibt Browsern zwei zusätzliche Regeln:

- **Andere Websites dürfen url.vet nicht in ihren eigenen Seiten anzeigen.** Sonst könnte jemand die Admin-Seite unter einer eigenen Seite verstecken und dich dazu bringen, darauf zu klicken.
- **Nur die eigenen Skripte der Website dürfen laufen.** Wenn es jemandem gelänge, Code in eine Seite einzuschleusen, würde der Browser ihn nicht ausführen.

## Für die Entwicklung

- Die Prüfung ist `SafeDialContext` in `server/internal/service/checks/safedial.go`. Neuer Code, der sich mit einer Adresse aus einem Link oder aus der Antwort eines anderen Servers verbindet, muss `SafeDialContext` oder `NewSafeHTTPClient` verwenden.
- Der Filter für Chrome ist in `server/internal/service/screenshot/proxy.go`. Er sucht sich einen freien Port und nimmt nur Verbindungen von Chrome an.
- Wenn du Chrome selbst betreibst, starte es mit `--force-webrtc-ip-handling-policy=disable_non_proxied_udp`. Das verhindert, dass eine bestimmte Art von Datenverkehr (WebRTC) den Filter umgeht.
- `CHROME_URL` muss direkt auf Chrome zeigen, nicht über NAT oder einen Load Balancer, denn Chrome muss sich zum Backend zurückverbinden können. Wenn das nicht geht, schlägt die Seitenvorschau fehl. Sie weicht nie auf eine ungefilterte Verbindung aus.
- Die Sicherheits-Header der Website stehen in `web/website/src/hooks.server.ts` und für Docker in `docker/prod/Caddyfile`. Halte beide gleich. Die Regel für Skripte (CSP) steht in `web/website/vite.config.ts`. Wenn die Website je ein Skript von anderswo braucht, füge dessen Adresse dort hinzu.

<!-- translated from docs/security.md da409a38b55e -->
