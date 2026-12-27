# Auf einem Server betreiben

<!-- languages -->

[English](../deployment.md) · [中文](../zh/deployment.md) · [Español](../es/deployment.md) · [Português (Brasil)](../pt-BR/deployment.md) · [日本語](../ja/deployment.md) · [Français](../fr/deployment.md) · [Русский](../ru/deployment.md) · **Deutsch** · [한국어](../ko/deployment.md) · [Bahasa Indonesia](../id/deployment.md) · [Türkçe](../tr/deployment.md) · [Tiếng Việt](../vi/deployment.md)

<!-- /languages -->

Diese Seite zeigt dir, wie du url.vet auf einen Server stellst. Dann können andere es unter deiner eigenen Webadresse nutzen, mit einer sicheren `https://`-Verbindung.

Es dauert etwa eine Stunde. Du tippst Befehle in den Server ein, kannst sie aber alle von hier kopieren. Wenn du url.vet nur auf deinem eigenen Computer haben willst, folge stattdessen der [Einrichtung](setup.md).

## Was du brauchst

- **Einen Server.** Das ist ein Computer, der immer eingeschaltet ist und den du bei einer Firma wie DigitalOcean oder Hetzner mietest. Wähle einen mit Ubuntu 22.04 (oder Debian 12) oder neuer und mindestens 2 GB Arbeitsspeicher.
- **Einen Domainnamen**, zum Beispiel `yourdomain.com`.
- **Docker** auf dem Server, Version 24 oder neuer. Folge der [Anleitung von Docker](https://docs.docker.com/engine/install/).
- **git**, **make** und **openssl**: `sudo apt install -y git make openssl`

### Deine Domain auf den Server zeigen lassen

Du brauchst zwei Adressen, eine für die Website und eine für das Backend, das die Prüfungen durchführt:

| Adresse | Wofür sie ist |
|---|---|
| `yourdomain.com` | Die Website |
| `api.yourdomain.com` | Das Backend (die API) |

Öffne dort, wo du deine Domain verwaltest, die DNS-Einstellungen. Füge für jede Adresse einen **A-Eintrag** (A record) hinzu, mit der IP-Adresse deines Servers als Wert. Es kann ein paar Minuten bis eine Stunde dauern, bis das funktioniert.

Ersetze `yourdomain.com` überall auf dieser Seite durch deine eigene Domain.

---

## 1. Herunterladen und einrichten

Verbinde dich mit `ssh` mit deinem Server und lade url.vet herunter:

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

**Lege die Einstellungsdatei des Backends an:**

```bash
cp server/.env.example server/.env
```

Öffne sie mit `nano server/.env` und ändere diese fünf Zeilen. Lass die anderen, wie sie sind. Drücke zum Speichern `Ctrl+O` und dann `Enter`. Drücke zum Schließen `Ctrl+X`. (`Ctrl` heißt auf deutschen Tastaturen `Strg`.)

```env
ENV=PROD
CORS_ALLOWED_ORIGINS=https://yourdomain.com
ADMIN_PASSWORD_HASH='<dein Passwort-Hash>'
ADMIN_JWT_SECRET=<ein zufälliger geheimer Schlüssel>
LOG_DIR=data/logs
```

| Einstellung | Was du dort einträgst |
|---|---|
| `ENV` | `PROD`, für einen echten Server |
| `CORS_ALLOWED_ORIGINS` | Die Adresse deiner Website, mit `https://` und ohne `/` am Ende |
| `ADMIN_PASSWORD_HASH` | Eine unkenntlich gemachte Version deines Admin-Passworts. Siehe [So erzeugst du sie](security.md#einrichtung) |
| `ADMIN_JWT_SECRET` | Die Ausgabe von `openssl rand -hex 32` |
| `LOG_DIR` | `data/logs`, damit deine Logs bei einem Update erhalten bleiben |

**Lege ein Passwort für den Cache an.** Dieser Befehl erzeugt ein zufälliges Passwort und speichert es:

```bash
echo "CACHE_PASSWORD=$(openssl rand -hex 32)" > docker/prod/.env
```

**Sag der Website, wo das Backend ist:**

```bash
echo "PUBLIC_BASE_URL=https://api.yourdomain.com/api/v1" > web/website/.env
```

Lass diesen Schritt nicht aus. Ohne ihn öffnet sich die Website zwar, aber jede Prüfung schlägt fehl.

**Füge weitere Bedrohungslisten hinzu (optional).** url.vet verwendet bereits die Liste bekannter Phishing-Links von PhishTank. Mit kostenlosen Schlüsseln kannst du weitere hinzufügen. Siehe [Bedrohungslisten](configuration.md#bedrohungslisten-auch-serverenv). Prüfe bei jeder Liste die Regeln, wer sie nutzen darf.

> **Halte deine geheimen Schlüssel geheim.** Beim Bauen von url.vet werden deine Einstellungen in die Docker-Images kopiert. Lade das Backend-Image nicht an einen öffentlichen Ort wie Docker Hub hoch.

---

## 2. url.vet starten

```bash
make start
```

Beim ersten Mal dauert das ein paar Minuten. Der Befehl startet vier Teile, sogenannte Container: die Website, das Backend, den Cache und einen Chrome-Browser, der die Seitenvorschau aufnimmt.

Prüfe, ob alle vier laufen:

```bash
docker compose -f docker/prod/docker-compose.prod.yml ps
```

Du solltest `urlvet-web`, `urlvet-backend`, `urlvet-valkey` und `urlvet-chrome` sehen. Prüfe dann, ob das Backend antwortet:

```bash
curl http://localhost:8080/health
```

Du solltest `{"status":"ok"}` sehen. Wenn nicht, hilft die [Problemlösung](troubleshooting.md).

---

## 3. Reverse Proxy (Caddy)

url.vet läuft jetzt, aber nur innerhalb deines Servers. Ein *Reverse Proxy* ist die Eingangstür: Er empfängt Besucher unter deiner Webadresse, stellt die sichere `https://`-Verbindung her und reicht sie an url.vet weiter.

Wir empfehlen [Caddy](https://caddyserver.com), denn es holt und erneuert die Sicherheitszertifikate für dich.

**Installiere Caddy** direkt auf dem Server, nicht in Docker:

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install caddy
```

**Gib deine zwei Adressen an.** Öffne die Einstellungen von Caddy mit `sudo nano /etc/caddy/Caddyfile`, lösche den vorhandenen Inhalt und füge das hier mit deiner eigenen Domain ein:

```
yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080
}
```

**Lade die neuen Einstellungen:**

```bash
sudo systemctl reload caddy
```

Öffne jetzt `https://yourdomain.com` und prüfe einen Link. Der erste Besuch kann ein paar Sekunden dauern, weil Caddy das Zertifikat holt.

[Richte jetzt die Firewall ein](#5-firewall). Überspringe den nächsten Teil, außer du verwendest Cloudflare.

### Hinter Cloudflare

Das brauchst du nur, wenn du Cloudflare mit eingeschalteter orangefarbener Wolke verwendest.

**Warum:** Besucher erreichen deinen Server dann über Cloudflare. Deshalb sieht Caddy die Adressen von Cloudflare statt ihrer eigenen. url.vet begrenzt, wie viele Anfragen jede Adresse stellen darf. Fremde würden sich also ein gemeinsames Limit teilen und sich gegenseitig blockieren. Diese Einstellungen geben die echte Adresse jedes Besuchers weiter.

Verwende das hier als vollständiges Caddyfile. Es braucht Caddy 2.7 oder neuer:

```
{
    servers {
        # Adressbereiche von Cloudflare aus https://www.cloudflare.com/ips/ (sie
        # ändern sich selten; sieh beim Aktualisieren auf dieser Seite nach).
        trusted_proxies static 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32
        client_ip_headers CF-Connecting-IP
    }
}

yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080 {
        # {client_ip} ist bei Anfragen von Cloudflare CF-Connecting-IP und
        # bei allen anderen die Adresse der Verbindung. Eine Anfrage direkt
        # an den Server kann sich also nicht als andere IP ausgeben.
        header_up X-Forwarded-For {client_ip}
    }
}
```

Führe dann `sudo systemctl reload caddy` aus. In url.vet musst du nichts ändern.

- **Setze bei dieser Einrichtung nicht `TRUSTED_PLATFORM=cloudflare`.** Sonst könnte jeder, der sich direkt mit deinem Server verbindet, seine Adresse fälschen.
- Die Adressliste von Cloudflare ändert sich selten. Vergleiche sie trotzdem bei jedem Update mit [deren Seite](https://www.cloudflare.com/ips/). Wenn du Caddy mit dem Modul [caddy-cloudflare-ip](https://github.com/WeidiDeng/caddy-cloudflare-ip) baust, hält `trusted_proxies cloudflare` die Liste für dich aktuell.

---

## 4. Alternative: Nginx

Überspringe das, wenn du Caddy verwendest. Wenn du bereits nginx nutzt, nimm stattdessen diese Einstellungen:

```nginx
server {
    listen 80;
    server_name yourdomain.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

server {
    listen 443 ssl;
    server_name api.yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/api.yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        # Notwendig: Ohne diese Zeile gibt nginx jedes X-Forwarded-For weiter,
        # das der Client geschickt hat, und das Backend liest es zuerst.
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

Die Zertifikate bekommst du mit [Certbot](https://certbot.eff.org), das kostenlos ist:

```bash
sudo certbot --nginx -d yourdomain.com -d api.yourdomain.com
```

**Wenn du Cloudflare verwendest**, muss auch nginx die echte Adresse jedes Besuchers erfahren. Verwende dafür das [realip-Modul](https://nginx.org/en/docs/http/ngx_http_realip_module.html): Füge für jeden [Adressbereich von Cloudflare](https://www.cloudflare.com/ips/) eine Zeile mit `set_real_ip_from` hinzu und danach `real_ip_header CF-Connecting-IP;`.

---

## 5. Firewall

Eine Firewall entscheidet, welche *Ports*, also Türen, deines Servers zum Internet hin offen sind. Besucher brauchen nur zwei: **80** und **443**. Du selbst brauchst außerdem **22**, um dich mit dem Server zu verbinden. Alles andere sollte geschlossen sein.

**Verwende die Firewall in der Verwaltungsoberfläche deines Hosting-Anbieters.** Erlaube eingehende Verbindungen auf den Ports 22, 80 und 443 und blockiere den Rest. Lass ausgehende Verbindungen offen, denn url.vet muss die geprüften Websites besuchen.

> **Die Linux-eigene Firewall (UFW) reicht hier nicht.** Docker umgeht sie. Die Ports 8080 und 3000 bleiben deshalb offen, auch wenn UFW sie als geschlossen anzeigt.

Wenn dein Hosting-Anbieter keine Firewall hat, schließe die beiden Ports in `docker/prod/docker-compose.prod.yml`. Ändere `"8080:8080"` in `"127.0.0.1:8080:8080"` und `"3000:80"` in `"127.0.0.1:3000:80"`. Führe dann `make start` aus. Caddy und nginx erreichen sie weiterhin, weil sie auf demselben Server laufen. Wenn sich später ein `git pull` über diese Datei beschwert, führe `git stash`, `git pull` und `git stash pop` aus. So aktualisierst du url.vet und behältst deine Änderung.

Du kannst UFW zusätzlich verwenden, für alles außerhalb von Docker. Erlaube zuerst Port 22, sonst sperrst du dich selbst aus:

```bash
sudo ufw allow 22/tcp    # deine eigene Verbindung zum Server
sudo ufw allow 80/tcp    # http
sudo ufw allow 443/tcp   # https
sudo ufw enable
```

**Wenn du `TRUSTED_PLATFORM` verwendest, stelle sicher, dass nur diese Plattform das Backend erreichen kann, zum Beispiel mit einer Firewall, die nur deren IP-Bereiche erlaubt.** Die meisten brauchen diese Einstellung nicht. Sie ist für den Fall gedacht, dass sich ein Dienst wie Cloudflare direkt mit dem Backend verbindet, ohne Caddy oder nginx auf deinem Server. Erlaube bei Cloudflare die Ports 80 und 443 nur für die [Adressen von Cloudflare](https://www.cloudflare.com/ips/). Sonst kann jeder, der die IP-Adresse deines Servers findet, seine eigene fälschen und das Anfragelimit umgehen.

---

## 6. Updates

1. Lies im [Änderungsprotokoll](../../CHANGELOG.md) (auf Englisch) nach, was neu ist.
2. Wenn sich die mittlere Zahl der Version ändert, zum Beispiel von `0.4` auf `0.5`, [mache zuerst ein Backup](maintenance.md#backup-und-wiederherstellung). Bei diesen Versionen musst du vielleicht eine Einstellung ändern.
3. Aktualisiere:

```bash
git pull
make start
```

Während des Neustarts ist die Website kurz nicht erreichbar.

So aktualisierst du nur das Backend:

```bash
docker compose -f docker/prod/docker-compose.prod.yml up -d --build backend
```

---

## 7. Überwachung

Wenn du sehen willst, was url.vet gerade macht, führe das hier aus. Mit `Ctrl+C` beendest du die Anzeige:

```bash
make logs
```

Wenn du mit [Prometheus](https://prometheus.io) Diagramme deiner Server zeichnest, kann es die Zahlen von url.vet unter `http://localhost:8080/metrics` abrufen. Diese Adresse funktioniert nur vom Server selbst oder aus einem privaten Netzwerk. Alle anderen bekommen eine „Nicht gefunden“-Seite. Die Seite [Leistung](performance.md#prometheus-metriken) führt die Zahlen auf.

## Wie geht es weiter?

- [Wartung](maintenance.md): Backups, Logs und das Löschen gespeicherter Ergebnisse
- [Problemlösung](troubleshooting.md): wenn etwas nicht funktioniert

<!-- translated from docs/deployment.md 9452ddd9fb4c -->
