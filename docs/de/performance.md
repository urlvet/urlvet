# Leistung

<!-- languages -->

[English](../performance.md) · [中文](../zh/performance.md) · [Español](../es/performance.md) · [Português (Brasil)](../pt-BR/performance.md) · [日本語](../ja/performance.md) · [Français](../fr/performance.md) · [Русский](../ru/performance.md) · **Deutsch** · [한국어](../ko/performance.md) · [Bahasa Indonesia](../id/performance.md) · [Türkçe](../tr/performance.md) · [Tiếng Việt](../vi/performance.md)

<!-- /languages -->

Diese Seite erklärt, wie schnell url.vet ist, was es von deinem Server braucht und was du ändern kannst.

## Wie lange eine Prüfung dauert

| Situation | Übliche Dauer |
|---|---|
| Jemand hat den Link in den letzten 24 Stunden geprüft | Sofort |
| Eine normale Website | Von unter einer Sekunde bis zu ein paar Sekunden |
| Eine langsame Website oder langsame Registrierungsdaten | Bis zu 15 Sekunden |
| Ein Kurzlink | Ein paar Sekunden mehr, um herauszufinden, wohin er führt |
| Ein Link, der dich auf eine andere Website schickt | Bis zu 12 Sekunden mehr pro Website, höchstens zwei |

Alle 21 Prüfungen laufen gleichzeitig. Die Gesamtdauer ist also etwa so lang wie die langsamste. Meist ist das die Abfrage der Domain-Registrierung oder das Laden der Seite.

Nach 15 Sekunden wartet url.vet nicht mehr. Du bekommst trotzdem ein Ergebnis, und darin steht, welche Prüfungen fehlen.

Das Bild der Seite wird getrennt erstellt. Es verzögert also nie das Urteil.

## Was dein Server braucht

| Teil | Üblicher Arbeitsspeicher |
|---|---|
| Chrome (Seitenvorschau) | 300 bis 600 MB |
| Backend | 60 bis 170 MB |
| Cache | 10 bis 512 MB. Er wächst, während Leute Links prüfen, und hört dann auf |
| Website | 20 bis 50 MB |

Ein Server mit 2 GB Arbeitsspeicher reicht bequem. Wenn niemand Links prüft, verbraucht url.vet fast keine Prozessorzeit.

**Wenig Arbeitsspeicher?** Chrome braucht am meisten, und nur für die Seitenvorschau. Wenn du darauf verzichten kannst, halte Chrome an:

```bash
docker stop urlvet-chrome
```

Die Prüfungen funktionieren wie bisher, nur ohne Bild. Das nächste `make start` schaltet es wieder ein.

## Wie der Cache hilft

url.vet merkt sich jedes fertige Ergebnis 24 Stunden lang. Während einer Phishing-Welle prüfen viele Leute denselben Link, und nur die erste Person muss warten.

Der Cache kann bis zu 512 MB nutzen. Wenn er voll ist, werden zuerst die Ergebnisse entfernt, nach denen länger niemand gefragt hat.

## Anfragelimit

Jeder Besucher kann 20 Anfragen pro Minute stellen. Danach bekommt er die Meldung „too many requests“ (zu viele Anfragen) und muss warten. Eine Prüfung auf der Website verbraucht zwei Anfragen: eine für das Ergebnis und eine für das Bild.

Wenn alle gleichzeitig ans Limit stoßen, sieh unter [Client-IP und Anfragelimit](configuration.md#client-ip-und-anfragelimit) nach.

---

## Für die Entwicklung

### Stellschrauben

| Um das zu ändern | Bearbeite |
|---|---|
| Anfragen pro Minute | `RateLimiter(20, time.Minute)` in `server/internal/handler/router.go` |
| Wie lange Ergebnisse gespeichert werden | `server/internal/constants/ttls.go` |
| Das Speicherlimit des Caches | `maxmemory` in `docker/prod/valkey.conf` |
| Verbindungen zum Cache | `CACHE_POOL_SIZE` und `CACHE_MIN_IDLE_CONNS` in `server/.env`. Erhöhe sie bei einem sehr ausgelasteten Server |

Führe dann `make start` aus.

### Prometheus-Metriken

[Prometheus](https://prometheus.io) sammelt Zahlen von Programmen, damit du daraus Diagramme zeichnen kannst. Die von url.vet liegen unter `http://localhost:8080/metrics`. Diese Adresse lässt sich nur vom selben Server oder aus einem privaten Netzwerk öffnen.

| Metrik | Aufgeteilt nach | Was sie zählt |
|---|---|---|
| `urlvet_task_duration_seconds` | `task` | Wie lange jede Prüfung dauert |
| `urlvet_task_errors_total` | `task` | Fehler in jeder Prüfung |
| `urlvet_cache_hits_total`, `urlvet_cache_misses_total` | `task` | Wie oft der Cache die Antwort hatte oder nicht |
| `urlvet_http_requests_total` | `method`, `path`, `status` | Anfragen |
| `urlvet_http_request_duration_seconds` | `method`, `path` | Wie lange Anfragen dauern |
| `urlvet_risk_score`, `urlvet_trust_score` | | Wie sich die Punkte verteilen |

### Langsamen Code finden

Go hat ein eingebautes Werkzeug, das zeigt, wo ein Programm seine Zeit verbringt. Füge nur in der Entwicklung das zu `server/cmd/urlvet/urlvet.go` hinzu:

```go
import _ "net/http/pprof"

go http.ListenAndServe("localhost:6060", nil)
```

Führe dann in einem anderen Terminal aus:

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30    # Prozessorzeit
go tool pprof http://localhost:6060/debug/pprof/heap                  # Arbeitsspeicher
```

Starte dafür das Backend [ohne Docker](setup.md#ohne-docker), denn Port 6060 ist in der Docker-Version nicht offen. Entferne den Code, wenn du fertig bist.

<!-- translated from docs/performance.md 0e05372798a1 -->
