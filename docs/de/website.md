# Die Website von url.vet

<!-- languages -->

[English](../../web/website/README.md) · [中文](../zh/website.md) · [Español](../es/website.md) · [Português (Brasil)](../pt-BR/website.md) · [日本語](../ja/website.md) · [Français](../fr/website.md) · [Русский](../ru/website.md) · **Deutsch** · [한국어](../ko/website.md) · [Bahasa Indonesia](../id/website.md) · [Türkçe](../tr/website.md) · [Tiếng Việt](../vi/website.md)

<!-- /languages -->

Dieser Ordner enthält den Code der Website, die du unter [url.vet](https://url.vet) siehst. Du fügst einen Link ein, und die Website zeigt das Urteil, die Gründe und ein Bild der Seite.

**Du brauchst diese Seite nur, wenn du die Website ändern willst.** Um url.vet zu betreiben, siehe [Einrichtung](setup.md).

Die Website prüft Links nicht selbst. Sie schickt sie an das Backend und zeigt die Antwort. Sie ist mit SvelteKit 3, Svelte 5, Tailwind CSS 4 und TypeScript gebaut.

## Starten

Am einfachsten startest du alles zusammen. Im Hauptordner `urlvet`:

```bash
make dev-start
```

[Einrichtung: Entwickeln](setup.md#entwickeln) erklärt, welche Einstellungen du vorher brauchst. Öffne dann [localhost:5173](http://localhost:5173). Die Seite aktualisiert sich selbst, wenn du den Code bearbeitest.

Wenn das Backend schon läuft, kannst du nur die Website starten. Du brauchst [Node.js](https://nodejs.org) 24:

```bash
cd web/website
npm install
npm run dev
```

## Einstellungen

Es gibt eine Einstellung, in einer Datei namens `.env` in diesem Ordner. Kopiere `.env.sample`, um sie anzulegen.

| Einstellung | Wenn du sie weglässt | Was sie macht |
| --- | --- | --- |
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | Die Adresse des Backends, mit `/api/v1` am Ende |

Der Browser des Besuchers verwendet diese Adresse selbst. Auf einer öffentlichen Website muss sie also aus dem Internet erreichbar sein. Führe mit Docker `make start` aus, nachdem du sie geändert hast.

Jeder Besucher kann Einstellungen sehen, die mit `PUBLIC_` beginnen. Trage dort also nie ein Geheimnis ein.

## Befehle

| Befehl | Was er macht |
| --- | --- |
| `npm run dev` | Startet die Website für die Entwicklung |
| `npm run check` | Sucht Fehler im Code |
| `npm test` | Führt die Tests aus |
| `npm run test:ui` | Führt die Tests aus und zeigt sie im Browser |
| `npm run format` | Räumt die Formatierung auf |
| `npm run build` | Baut die fertige Website |
| `npm run preview` | Zeigt die fertige Website auf deinem Computer |

## Wo was liegt

```
src/
├── env.ts                 die Einstellung oben
├── hooks.server.ts        die Sicherheits-Header, die mit jeder Seite gesendet werden
├── routes/                ein Ordner für jede Seite
│   ├── +page.svelte       die Startseite und die Ergebnisse
│   ├── about/, how-it-works/, privacy/
│   ├── admin/             die Admin-Seite
│   └── og/                die Bilder, die beim Teilen eines Links erscheinen
└── lib/
    ├── api.ts             spricht mit dem Backend
    ├── types.ts           beschreibt, was das Backend zurückschickt
    ├── components/        die Bausteine der Seiten
    │   ├── home/          die Suchleiste und der Rest der Startseite
    │   ├── results/       das Urteil und das Meldeformular
    │   ├── sections/      die Details unter dem Urteil
    │   ├── guide/         Vetty, die Büroklammer, und die Tour
    │   └── admin/         die Reiter der Admin-Seite
    ├── results/           ermittelt die Hinweise, die bei einem Ergebnis erscheinen
    ├── data/              FAQ, Beschreibungen der Prüfungen, Beispiele, Slogans
    ├── admin/             spricht für die Admin-Seite mit dem Backend
    ├── server/og/         zeichnet die Bilder zum Teilen
    └── ui/                gemeinsame Farben, Symbole und Textstile
```

Sie nutzt diese Adressen der [API](api.md):

- `/analyze` für das Ergebnis
- `/screenshot` für das Bild der Seite
- `/report`, wenn jemand ein falsches Ergebnis meldet
- `/admin/…` für die Admin-Seite

## Etwas Neues im Ergebnis anzeigen

1. Füge es in `src/lib/types.ts` hinzu, damit der Code weiß, dass das Backend es schickt.
2. Zeige es in der passenden Datei in `src/lib/components/sections/` an.
3. Wenn vorher etwas berechnet werden muss, mach das in `src/lib/results/` und lege daneben einen Test an, in einer Datei, die auf `.test.ts` endet.

## Stil

- **Schreibe einfach.** Alle sollen den Text verstehen, nicht nur Technikprofis.
- **Denk an den dunklen Modus.** Schreibe zuerst die hellen Farben und gib dann jedem Element eine `dark:`-Variante.
- **Lade Skripte nur von der Website selbst.** Browser blockieren alle anderen. Siehe [Sicherheit](security.md#für-die-entwicklung).

## Zwei Arten, sie zu bauen

- **Mit Docker** wird die Website zu einem Ordner mit fertigen Dateien, die ein kleines Programm namens Caddy ausliefert. Die Bilder zum Teilen funktionieren in dieser Version nicht, weil sie einen laufenden Server brauchen.
- **Bei url.vet** läuft sie bei einem Hosting-Dienst namens Vercel, wo die Bilder zum Teilen funktionieren.

Willst du uns deine Änderung schicken? Siehe [Mitmachen](contributing.md).

<!-- translated from web/website/README.md 3d3fc0b6097a -->
