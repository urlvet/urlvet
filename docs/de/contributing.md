# Bei url.vet mitmachen

<!-- languages -->

[English](../../.github/CONTRIBUTING.md) · [中文](../zh/contributing.md) · [Español](../es/contributing.md) · [Português (Brasil)](../pt-BR/contributing.md) · [日本語](../ja/contributing.md) · [Français](../fr/contributing.md) · [Русский](../ru/contributing.md) · **Deutsch** · [한국어](../ko/contributing.md) · [Bahasa Indonesia](../id/contributing.md) · [Türkçe](../tr/contributing.md) · [Tiếng Việt](../vi/contributing.md)

<!-- /languages -->

Danke, dass du helfen willst! Du musst nicht programmieren können.

## So kannst du helfen

| Du willst … | Dann mach das |
|---|---|
| uns sagen, dass ein Ergebnis falsch ist | Nutze den Melde-Knopf auf der Ergebnisseite, oder [eröffne ein Issue](https://github.com/urlvet/urlvet/issues) mit dem Link |
| einen Fehler melden | [Eröffne ein Issue](#einen-fehler-melden) |
| eine Idee vorschlagen oder etwas fragen | [Beginne eine Diskussion](https://github.com/urlvet/urlvet/discussions) |
| die Dokumentation übersetzen | Folge der [Anleitung für Übersetzungen](../translations.md) (auf Englisch) |
| einen Fehler in der Dokumentation oder Übersetzung verbessern | Öffne die Seite auf GitHub, klicke auf das Stift-Symbol und mach deine Änderung. GitHub führt dich durch den Rest |
| den Code ändern | [Folge den Schritten unten](#den-code-ändern) |
| ein Sicherheitsproblem melden | [Sag es uns vertraulich](security-policy.md). Bitte eröffne kein öffentliches Issue |

Du kannst Issues und Diskussionen auch auf Deutsch schreiben.

## Verhaltensregeln

Alle sollen sich hier sicher und willkommen fühlen, egal welches Alter, Geschlecht, welche Herkunft, Religion, Erfahrung oder sonstige Unterschiede.

- **Bitte so:** Sei freundlich und nutze Sprache, die niemanden ausschließt. Respektiere andere Meinungen, nimm sachliche Kritik offen an und achte darauf, was für das Projekt am besten ist.
- **Nicht in Ordnung:** Belästigung, beleidigende oder diskriminierende Witze, private Daten anderer ohne Erlaubnis veröffentlichen, absichtliches Provozieren oder Stören und unerwünschte sexuelle Aufmerksamkeit.

Wenn du so etwas siehst oder erlebst, schreib an [hi@url.vet](mailto:hi@url.vet). Wir behandeln das vertraulich. Die Betreuer dürfen Beiträge löschen, die gegen die Regeln verstoßen, und Menschen ausschließen, die schwer oder wiederholt dagegen verstoßen.

Das ist eine Zusammenfassung unserer englischen [Verhaltensregeln](../../.github/CODE_OF_CONDUCT.md). Sie beruhen auf dem [Contributor Covenant](https://www.contributor-covenant.org/de/version/2/1/code_of_conduct/) 2.1.

## Einen Fehler melden

1. [Durchsuche die Issues](https://github.com/urlvet/urlvet/issues), ob ihn schon jemand gemeldet hat.
2. Wenn nicht, eröffne ein neues und sag uns:
   - was du Schritt für Schritt getan hast
   - was du erwartet hast und was stattdessen passiert ist
   - welchen Browser und welches Betriebssystem du benutzt
   - einen Screenshot oder die Fehlermeldung, falls du sie hast. Entferne vorher Passwörter und andere private Angaben

## Den Code ändern

### 1. Eine eigene Kopie holen

Klicke oben auf der [Seite von url.vet auf GitHub](https://github.com/urlvet/urlvet) auf **Fork**. Lade dann deinen Fork herunter und lege einen Branch an, also einen eigenen Arbeitsstrang für deine Änderung:

```bash
git clone https://github.com/<dein-Benutzername>/urlvet.git
cd urlvet
git checkout -b my-change
```

### 2. Die Entwicklungsversion starten

Folge [Einrichtung: Entwickeln](setup.md#entwickeln). Sie aktualisiert sich selbst, während du Dateien bearbeitest.

Wo was liegt:

| Ordner | Was darin ist |
|---|---|
| `server/` | Das Backend, in Go geschrieben. Es macht die Prüfungen |
| `web/website/` | Die Website, mit Svelte geschrieben |
| `web/chrome-extension/` | Die Chrome-Erweiterung |
| `docker/` | Wie alles verpackt und gestartet wird |
| `docs/` | Die Dokumentation, mit einem Ordner für jede andere Sprache |

[So funktioniert url.vet](architecture.md) erklärt, wie die Teile zusammenpassen.

### 3. Deine Änderung machen

- Bleib bei einem Thema. Zwei kleine Änderungen sind leichter zu prüfen als eine große.
- Wenn du das Verhalten von etwas änderst, füge einen Test hinzu. Siehe [Tests](testing.md).
- Wenn du etwas änderst, das Nutzer bemerken, aktualisiere die Dokumentation und füge dem englischen [Änderungsprotokoll](../../CHANGELOG.md) eine kurze Zeile hinzu.
- Du musst die Übersetzungen nicht aktualisieren. `make check-docs` listet die auf, die es brauchen.
- Schreibe Dokumentation und Meldungen in einfachem Englisch, das jeder verstehen kann.

### 4. Deine Arbeit prüfen

```bash
make ci
```

Das räumt die Formatierung auf und führt alle Tests aus. Vorher ist eine [einmalige Installation](testing.md#alle-tests-ausführen) nötig.

### 5. Speichern

```bash
git add <die Dateien, die du geändert hast>
git commit -m "fix(api): correct the error for an empty link"
git push origin my-change
```

Schreibe die Nachricht auf Englisch. Beginne mit der Art der Änderung und in Klammern dem betroffenen Teil:

| Beginne mit | Für |
|---|---|
| `feat` | Etwas Neues |
| `fix` | Eine Fehlerbehebung |
| `docs` | Dokumentation |
| `chore` | Wartung, etwa eine Bibliothek aktualisieren |

Beim Commit läuft `make ci` noch einmal. Das dauert also etwa eine Minute.

### 6. Einen Pull Request eröffnen

Mit einem *Pull Request* bittest du uns, deine Änderung in url.vet aufzunehmen. Nach dem Push zeigt GitHub einen Knopf dafür. Prüfe vorher:

- [ ] `make ci` läuft ohne Fehler durch
- [ ] du hast erklärt, **was** du geändert hast und **warum**
- [ ] er enthält nur Änderungen, die zusammengehören
- [ ] du hast die [Lizenzvereinbarung für Mitwirkende](licensing.md#contributor-license-agreement-cla) gelesen und stimmst ihr zu

Die Vereinbarung gibt uns die Erlaubnis, deine Arbeit in url.vet zu verwenden. Indem du einen Pull Request eröffnest, bestätigst du, dass du sie annimmst.

## Versionsnummern

url.vet ist in der *Beta*: Es funktioniert, aber Dinge können sich noch ändern. Versionsnummern haben drei Teile, etwa `0.4.1`:

| Zahl, die sich ändert | Was sie bedeutet | Müssen Betreiber etwas tun? |
|---|---|---|
| Die letzte (`0.4.1` → `0.4.2`) | Fehlerbehebungen und kleine Verbesserungen | Nein |
| Die mittlere (`0.4` → `0.5`) | Eine größere Version, etwa alle 3 bis 6 Monate. Sie kann früher kommen, wenn sich eine Einstellung ändern muss | Vielleicht. Die Versionshinweise sagen, was |
| Die erste (`1.0`) | API und Einstellungen sind stabil, und wir versprechen, sie nicht zu brechen | |

Nach `0.9` kommt `0.10`, nicht `1.0`. Eine Version, die auf `-beta.1` oder `-rc.1` endet, dient zum Ausprobieren, bevor eine Version fertig ist.

### Eine Version veröffentlichen

Für die Betreuer. Die Seite url.vet läuft immer mit dem neuesten `main` und wartet nicht auf eine Version.

1. Aktualisiere das [Änderungsprotokoll](../../CHANGELOG.md).
2. Führe `dev` in `main` zusammen.
3. Setze ein Tag auf den Merge: `git tag -a v0.4.0 -m "v0.4.0 (beta)"`, dann `git push origin v0.4.0`.
4. Lege auf GitHub ein Release für das Tag an und markiere es als Pre-Release.

## Danke

Jede Meldung, Fehlerbehebung und Idee hilft url.vet, Menschen besser zu schützen.

<!-- translated from .github/CONTRIBUTING.md 4437f1416030 -->
