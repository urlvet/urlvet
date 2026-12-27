# url.vet für Chrome

<!-- languages -->

[English](../../web/chrome-extension/README.md) · [中文](../zh/chrome-extension.md) · [Español](../es/chrome-extension.md) · [Português (Brasil)](../pt-BR/chrome-extension.md) · [日本語](../ja/chrome-extension.md) · [Français](../fr/chrome-extension.md) · [Русский](../ru/chrome-extension.md) · **Deutsch** · [한국어](../ko/chrome-extension.md) · [Bahasa Indonesia](../id/chrome-extension.md) · [Türkçe](../tr/chrome-extension.md) · [Tiếng Việt](../vi/chrome-extension.md)

<!-- /languages -->

Diese Erweiterung bringt url.vet in deinen Browser. Sie warnt dich beim Surfen vor gefährlichen Seiten und lässt dich jeden Link prüfen, ohne die Seite zu verlassen.

## Was sie macht

- **Warnt dich vor riskanten Seiten.** Wenn du eine Seite öffnest, prüft die Erweiterung sie und zeigt eine Warnung, wenn sie Riskant (Risky) ist. Du kannst wählen, auch vor Verdächtigen (Suspicious) Seiten gewarnt zu werden.
- **Hält dich davon ab, zurückzugehen.** Wenn eine Seite als Riskant erkannt wurde und du sie innerhalb einer Stunde noch einmal öffnest, siehst du eine Warnung statt der Seite.
- **Schützt deine Passwörter.** Wenn du auf einer Seite, die nicht Sicher (Safe) ist, ein Passwort eintippst, warnt sie dich vorher.
- **Prüft Links für dich.** Klicke auf das Symbol der Erweiterung, um die aktuelle Seite zu prüfen, oder füge einen Link oder eine ganze Nachricht ein. Du kannst auch mit der rechten Maustaste auf einen Link oder markierten Text klicken und *Check this link with url.vet* (diesen Link mit url.vet prüfen) wählen.
- **Zeigt einen farbigen Punkt** auf ihrem Symbol: grün, gelb oder rot. Gelb und Rot haben auch ein **!** oder **?**, sodass du die Farben nicht sehen musst. Grau bedeutet, dass die Seite nicht geprüft werden konnte.
- **Merkt sich Websites, denen du vertraust.** Klicke bei einer Warnung auf *Trust this site* (dieser Website vertrauen) oder füge eine Website in den Einstellungen hinzu. Dann wird sie nicht mehr geprüft.

Wenn ein Ergebnis falsch ist, kannst du es im selben Fenster melden.

### Deine Privatsphäre

Um eine Seite zu prüfen, schickt die Erweiterung deren Adresse an url.vet, aber sonst nichts von der Seite. Die 10.000 bekanntesten Websites werden beim Surfen nicht gesendet, außer Bereiche darauf, in denen jeder veröffentlichen kann, etwa Google Sites.

Bei der Installation sagt Chrome, dass sie „Daten auf allen Websites lesen und ändern“ kann. Das braucht sie, um die Seiten zu prüfen, die du öffnest, und darauf Warnungen zu zeigen. Die Warnungen auf Seiten und den Passwortschutz kannst du in den Einstellungen ausschalten.

## Installieren

Du baust die Erweiterung auf deinem Computer und fügst sie dann zu Chrome hinzu. Du brauchst [Node.js](https://nodejs.org) 24.

**1. Baue sie.** Im Hauptordner `urlvet`:

```bash
cd web/chrome-extension
npm install
npm run build
```

Das erstellt einen Ordner namens `dist`.

**2. Füge sie zu Chrome hinzu:**

1. Tippe `chrome://extensions` in die Adresszeile und drücke Enter.
2. Schalte oben rechts den **Developer mode** (Entwicklermodus) ein.
3. Klicke auf **Load unpacked** (entpackte Erweiterung laden) und wähle den Ordner `web/chrome-extension/dist`.

Die Erweiterung erscheint jetzt in Chrome. Wenn du ihr Symbol nicht siehst, klicke auf das Puzzleteil neben der Adresszeile und hefte sie an.

### Einen eigenen Server verwenden

Die Erweiterung nutzt den öffentlichen Server von url.vet. Um deinen eigenen zu verwenden, klicke auf ihr Symbol, öffne Settings (Einstellungen) und gib die Adresse ein. Wenn url.vet auf deinem Computer läuft, klicke einfach auf **Use localhost** (localhost verwenden).

---

## Für die Entwicklung

Führe `npm run watch` aus, damit beim Bearbeiten des Codes neu gebaut wird. Klicke nach jedem Build unter `chrome://extensions` auf den Pfeil zum Neuladen bei der Erweiterung und lade deine offenen Tabs neu.

So siehst du Fehlermeldungen:

- **Aus dem kleinen Fenster:** Klicke mit der rechten Maustaste auf das Symbol und wähle **Inspect popup** (Pop-up untersuchen).
- **Aus dem Hintergrund:** Klicke bei der Erweiterung auf **service worker**.

### Tests

```bash
npm test             # schnelle Tests
npm run test:e2e     # probiert jede Funktion in einem echten Browser aus
```

Für den zweiten muss url.vet auf deinem Computer laufen (`make dev-up`), und du brauchst ein vollständiges Chrome oder Chromium. Er nutzt das von Playwright, falls es installiert ist. Sonst setze `CHROME_PATH` auf deines. Er speichert Bilder in `e2e/shots/`.

Im Hauptordner kannst du auch `make test-extension` und `make test-extension-e2e` verwenden.

### Wo was liegt

| Datei oder Ordner | Was sie macht |
|---|---|
| `src/background.js` | Prüft Seiten, merkt sich Ergebnisse eine Stunde lang (oder bis Chrome geschlossen wird), blockiert riskante Seiten und steuert den Punkt und das Rechtsklick-Menü |
| `src/lists.js` | Weiß, welche Websites bekannt sind und auf welchen davon jeder Seiten veröffentlichen kann |
| `src/popup.js` | Das kleine Fenster, das sich öffnet, wenn du auf das Symbol klickst |
| `src/blocked.js` | Die Seite, die statt einer riskanten erscheint |
| `src/content/` | Die Warnung auf einer Seite und der Passwortschutz. Sie ist vom Code der Seite getrennt, sodass die Seite sie nicht ändern oder blockieren kann |
| `src/render.js` | Zeigt Urteil, Punktzahl und Gründe. Alles wird als reiner Text eingefügt, sodass eine schädliche Seite keinen Code einschleusen kann |
| `src/shared.js` | Einstellungen und Texte, die auch die Website verwendet |
| `public/` | Die Beschreibung der Erweiterung für Chrome, ihre Seiten, Symbole und Schriftarten (Geist, Geist Mono und Instrument Serif, unter der OFL-Lizenz) |

Die Liste bekannter Websites kommt vom Server, unter `/api/v1/lists/known-sites`.

<!-- translated from web/chrome-extension/README.md a3df165a4b10 -->
