# Tests

<!-- languages -->

[English](../testing.md) · [中文](../zh/testing.md) · [Español](../es/testing.md) · [Português (Brasil)](../pt-BR/testing.md) · [日本語](../ja/testing.md) · [Français](../fr/testing.md) · [Русский](../ru/testing.md) · **Deutsch** · [한국어](../ko/testing.md) · [Bahasa Indonesia](../id/testing.md) · [Türkçe](../tr/testing.md) · [Tiếng Việt](../vi/testing.md)

<!-- /languages -->

Tests sind kleine Programme, die prüfen, ob url.vet noch funktioniert, nachdem jemand den Code geändert hat. Diese Seite ist für Leute, die ihn ändern. Sie erklärt, wie du die Tests ausführst und eigene hinzufügst.

## Alle Tests ausführen

Installiere zuerst, was die Tests für Website und Erweiterung brauchen. Das machst du nur einmal:

```bash
cd web/website && npm install && cd ../..
cd web/chrome-extension && npm install && cd ../..
```

Führe dann im Hauptordner `urlvet` aus:

```bash
make ci
```

Das räumt die Formatierung des Codes auf, sucht nach typischen Fehlern und führt die Tests aus. Es dauert etwa eine Minute. Wenn etwas nicht stimmt, hält es an und zeigt das Problem kurz vor dem Ende der Ausgabe.

Derselbe Befehl läuft bei jedem Commit von selbst, damit Probleme früh auffallen.

## Nur manche Tests ausführen

| Befehl | Was er testet |
|---|---|
| `make test` | Das Backend |
| `make test-frontend` | Die Website |
| `make test-extension` | Die Chrome-Erweiterung |
| `make test-extension-e2e` | Die Erweiterung in einem echten Browser. Führe zuerst `make dev-up` aus |
| `make check-docs` | Die Links in der Dokumentation und ob jede Sprache vollständig ist |

Beim Backend kannst du noch genauer wählen:

```bash
cd server

go test ./internal/analyzer/                               # ein Ordner
go test ./internal/analyzer/ -run TestGenerateResult -v    # Tests mit diesem Namen
go test -race ./...                                        # auch nach Timing-Fehlern suchen
```

So siehst du, welche Codezeilen die Tests erreichen:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Einen Test für eine Erkennungsregel hinzufügen

Jede neue Regel braucht einen Test, damit eine spätere Änderung sie nicht unbemerkt kaputt machen kann.

1. **Nimm ein echtes Beispiel.** Nenne den Link oder das Muster, das die Regel nötig gemacht hat.
2. **Füge auch eine ehrliche Website hinzu.** Wähle eine, die ähnlich aussieht, aber *nicht* markiert werden darf. Eine echte Website gefährlich zu nennen ist schlimmer, als eine verdächtige zu übersehen.
3. **Lege den Test in die richtige Datei:**
   - `server/internal/analyzer/feed_fixes_test.go` oder `reports_test.go`, wenn die Regel das Urteil ändert
   - `server/internal/service/checks/feed_fixes_test.go`, wenn sie etwas auf einer Seite oder in einem Link findet

Die Tests, die schon in diesen Dateien stehen, sind gute Vorlagen.

## Andere Tests hinzufügen

| Was du geändert hast | Wohin der Test gehört |
|---|---|
| Die Punktzahl | Ein neuer Fall in `TestGenerateResult_Verdict`, in `server/internal/analyzer/result_test.go`. Siehe [wie die Punktzahl entsteht](architecture.md#formel-für-die-punktzahl) |
| Eine API-Adresse | `server/internal/handler/handler_test.go` |
| Die Website | Eine Datei, die auf `.test.ts` endet, neben dem Code |
| Die Erweiterung | `web/chrome-extension/test/` |

Zwei Dinge, die dich überraschen könnten:

- url.vet akzeptiert `example.com` ohne `https://` und ergänzt es. Es lehnt nur Links ab, die keinen Sinn ergeben, etwa `http://` ohne etwas dahinter.
- Der Teil nach `#` in einem Link bleibt erhalten, weil manche Links dort ihr Ziel verstecken.

## Was die Tests abdecken

**Backend** (in `server/internal/`)

| Ordner | Was getestet wird |
|---|---|
| `analyzer` | Punktzahlen, Urteile, Fehlalarme, Weiterleitungen, Zeitlimits und Probleme, die mit echten Links gefunden wurden |
| `handler` | Jede API-Adresse, IP-Adressen der Besucher, Meldungen und wer die Metriken sehen darf |
| `handler/middleware`, `logger` | Dass IP-Adressen und private Teile von Links nicht in die Logs gelangen |
| `service/checks` | Links und Seiten lesen, Kurzlinks, Markennamen und das Ablehnen privater Adressen |
| `service/screenshot` | Dass Chrome keine privaten Adressen erreicht und alte Bilder gelöscht werden |
| `service/threatfeeds` | Die Listen gefährlicher Links lesen und mit ihnen abgleichen |
| `service/typosquat` | Ähnlich aussehende Namen |
| `service/domaininfo`, `service/rank` | Alter und Beliebtheit der Domain |

**Website** (in `web/website/src/`): Links in einer eingefügten Nachricht finden, die Hinweise, die bei einem Ergebnis erscheinen, die FAQ und die Sicherheits-Header.

**Erweiterung** (in `web/chrome-extension/`): die Liste bekannter Websites, wie Ergebnisse angezeigt werden und ein kompletter Durchlauf in einem echten Browser.

## Den Scanner an echten Phishing-Links ausprobieren

Um herauszufinden, wie gut die eigenen Regeln von url.vet funktionieren, schalte die Listen bekannter gefährlicher Links ab. Sonst verraten die Listen die Antwort. Setze das in `server/.env` und führe dann `make dev-restart` aus:

```
THREAT_LOOKUPS=0
```

Entferne es und starte noch einmal neu, wenn du fertig bist. Sonst ignoriert url.vet die Listen weiter.

<!-- translated from docs/testing.md 8daedca90062 -->
