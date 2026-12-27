# Designentscheidungen

<!-- languages -->

[English](../design-decisions.md) · [中文](../zh/design-decisions.md) · [Español](../es/design-decisions.md) · [Português (Brasil)](../pt-BR/design-decisions.md) · [日本語](../ja/design-decisions.md) · [Français](../fr/design-decisions.md) · [Русский](../ru/design-decisions.md) · **Deutsch** · [한국어](../ko/design-decisions.md) · [Bahasa Indonesia](../id/design-decisions.md) · [Türkçe](../tr/design-decisions.md) · [Tiếng Việt](../vi/design-decisions.md)

<!-- /languages -->

Diese Seite erklärt, warum url.vet so funktioniert, wie es funktioniert. Jeder Abschnitt sagt, was wir gewählt haben, warum und was es uns kostet.

## Wie es Links beurteilt

### Keine künstliche Intelligenz

**Was:** url.vet verwendet Regeln, die Menschen geschrieben haben. Keine KI und kein Modell für maschinelles Lernen entscheidet über das Urteil.

**Warum:** Wir wollen, dass jedes Urteil Gründe mitbringt, die du verstehen und nachprüfen kannst. Ein KI-Modell würde vielleicht mehr erkennen, aber es kann oft nicht sagen, *warum* es einen Link markiert hat. Dann müsstest du ihm einfach glauben.

**Der Preis:** Sehr geschickte Phishing-Seiten, die in jeder Hinsicht richtig aussehen, können durchrutschen. Falls wir je maschinelles Lernen hinzufügen, wird es ein weiteres Anzeichen neben den anderen sein, kein Ersatz für sie.

### Kurzlinks: prüfen, wohin sie führen

**Was:** Bei einem Kurzlink wie `bit.ly/abc` sucht url.vet die echte Seite und prüft sie. Wenn es sie nicht findet, kann das Urteil nicht besser als Verdächtig (Suspicious) sein.

**Warum:** Ein Kurzlink verrät nichts über sein Ziel. Und weil bit.ly selbst eine beliebte, vertrauenswürdige Website ist, sähe jeder Kurzlink sicher aus, wenn wir nur bit.ly beurteilten.

### Weiterleitungen: die Seite beurteilen, auf der du landest

**Was:** Manche Links öffnen eine Website und schicken dich dann zu einer anderen. url.vet nimmt die guten Anzeichen nur von der *letzten* Seite, die Warnzeichen aber von jeder Station.

**Warum:** Du gibst dein Passwort auf der letzten Seite ein. Also muss sie sich dein Vertrauen verdienen. Ein Link, der bei google.com beginnt, kann überall enden. Wenn aber der Link selbst irreführend war, entschuldigt eine saubere Seite am Ende das nicht.

**Details:**

- Ein Wechsel innerhalb einer Website oder Firma, etwa von zoom.us zu zoom.com, zählt nicht als Verlassen.
- Wenn der Link auf einer Liste bekannter gefährlicher Links steht, ist er Riskant (Risky), egal wo er endet.
- Wenn eine *unbekannte* Website url.vet zu einer *berühmten* schickt, traut url.vet dem nicht. Betrüger machen das absichtlich: Sie schicken Scanner zu google.com und echte Menschen zur gefälschten Seite. Der Sprung zählt gegen den Link.
- Wenn eine unbekannte Website zu einer anderen führt, folgt url.vet ihr, und die zusätzliche Station zählt als Warnzeichen.

### Manches kann nicht Sicher heißen

**Was:** Zwei Funde stoppen die Punktzahl bei 64 (Verdächtig), statt Punkte abzuziehen: ein Programm-Download von einer Website, auf der jeder etwas hochladen kann, und ein Kurzlink, der sich nicht verfolgen lässt.

**Warum:** GitHub ist eine vertrauenswürdige Website, aber ein Programm auf GitHub ist nur so vertrauenswürdig wie die fremde Person, die es hochgeladen hat. Der gute Ruf von GitHub bringt so viele Punkte, dass ein paar Abzüge nichts ändern würden. Eine Obergrenze sagt, was wir wirklich meinen: Wir können nicht versprechen, dass das sicher ist.

### Kostenloses Hosting: jede Website für sich beurteilen

**Was:** Eine Website wie `something.weebly.com` bekommt keinen Bonus für das Alter oder die Beliebtheit von Weebly.

**Warum:** Jeder kann in wenigen Minuten eine erstellen. Vor dieser Regel wurde `xfinitylogin.weebly.com`, eine gefälschte Anmeldeseite, als Sicher (Safe) bewertet, weil Weebly alt und beliebt ist.

### Markennamen: streng und locker

**Was:** Manche Ausdrücke, etwa „PayPal“, zählen überall im Titel einer Seite. Andere, etwa „Santander“ oder „Amazon“, zählen nur, wenn die Seite dich auffordert, dich anzumelden oder zu bezahlen, oder wenn sie auf kostenlosem Hosting liegt.

**Warum:** „Facebook“ über einem Anmeldeformular auf einer unbekannten Website ist ein starkes Zeichen für Phishing. Aber Santander ist auch eine Stadt, und der Amazonas heißt auf Englisch wie die Firma Amazon. Die Namen aufzuteilen erwischt Fälschungen, ohne Reiseblogs zu beschuldigen. Bekannte Websites dürfen jede Marke erwähnen, außer sie sind Orte, an denen jeder veröffentlichen kann.

## Datenschutz

### Bedrohungslisten werden heruntergeladen

**Was:** url.vet lädt Listen bekannter gefährlicher Links herunter und sucht in seiner eigenen Kopie, statt den Betreiber der Liste nach jedem Link zu fragen.

**Warum:** Es geht sofort, es funktioniert immer, und niemand erfährt, welche Links du prüfst. Als wir PhishTank nach jedem Link gefragt haben, lehnte es etwa drei von vier Anfragen ab, weil sie zu häufig kamen.

**Der Preis:** Unsere Kopie kann bis zu 6 Stunden alt sein, und sie enthält keine Meldungen, die PhishTank noch nicht bestätigt hat.

Von Anfang an sind nur Listen eingeschaltet, deren Regeln das erlauben. Siehe [wer welche Liste nutzen darf](configuration.md#bedrohungslisten-auch-serverenv).

### Google Safe Browsing bekommt deinen Link nicht

**Was:** url.vet schickt Google nur die ersten paar Zeichen einer unkenntlich gemachten Version des Links. Google schickt alles zurück, was genauso beginnt, und url.vet findet den Treffer selbst.

**Warum:** Unsere Datenschutzseite verspricht zu sagen, wohin deine Links gehen. So kann Google nicht erkennen, welchen du geprüft hast. Das zu bauen war mehr Arbeit, als den Link zu schicken, aber es lohnt sich.

### Logs lassen Dinge weg

**Was:** Die Logs von url.vet enthalten nur den Namen der Website, nicht den ganzen Link, und keine IP-Adressen.

**Warum:** Ganze Links können private Daten enthalten, etwa einen Code zum Zurücksetzen eines Passworts.

---

## Für die Entwicklung

### Go für das Backend

Ein Scan besteht vor allem aus Warten auf andere Server. Mit Go ist es leicht, auf viele gleichzeitig zu warten und weiterzumachen, wenn eine Prüfung abstürzt. Das Ergebnis ist ein kleines Programm, zu dem man nichts weiter installieren muss.

### Alle 21 Prüfungen starten gleichzeitig

Die langsamste Prüfung bestimmt die Gesamtdauer, egal in welcher Reihenfolge. Schnelle Prüfungen zuerst zu starten und andere auszulassen würde den Code schwerer verständlich machen und wenig sparen.

Der Preis: Jeder Scan macht die ganze Arbeit, auch wenn eine frühe Prüfung die Sache schon entschieden hat. Die Seitenvorschau ist die Ausnahme: Sie ist eine eigene Anfrage, die nur gestellt wird, wenn jemand eine will.

### Eine Anfrage für drei Prüfungen

Weiterleitungen, HSTS und der Status der Seite kommen aus derselben Antwort. Deshalb holt `httpCombinedTask` sie nur einmal. HSTS wird aus der Antwort der geprüften Website selbst gelesen, nicht aus der letzten Station, denn ein Download von github.com endet auf einem Speicherserver, der es nicht sendet.

### Valkey statt einer Datenbank

url.vet muss nur schnell „dieser Link → dieses Ergebnis“ nachschlagen und es nach einem Tag vergessen. Genau das macht ein Cache. Der Preis: Es gibt keinen langfristigen Verlauf der Prüfungen. Dafür bräuchte es eine Datenbank, und die steht auf unserer Ideenliste.

### SvelteKit für die Website

Derselbe Code lässt sich auf zwei Arten bauen. Wenn du selbst hostest, ist es ein Ordner mit fertigen Dateien, die Caddy ausliefert. Nichts Zusätzliches muss laufen oder aktualisiert werden. Bei url.vet läuft es auf einem Server, sodass geteilte Links ein Vorschaubild zeigen.

In beiden Fällen spricht der Browser des Besuchers direkt mit dem Backend. Deshalb muss das Backend die Adresse der Website erlauben (`CORS_ALLOWED_ORIGINS`).

### Eigenes Chrome für die Seitenvorschau

Wir betreiben Chrome selbst und steuern es mit einer Bibliothek namens chromedp, statt für einen Screenshot-Dienst zu bezahlen. Jedes Bild kostet nichts, und keine andere Firma erfährt, welche Seiten geprüft werden. Der Preis sind etwa 300 MB Arbeitsspeicher oder mehr.

### Gin für die API

Gin ist eine weit verbreitete Go-Bibliothek, die Webadressen und gemeinsame Schritte wie Anfragelimits übernimmt. Ohne sie müssten wir das selbst schreiben.

### slog für Logs

`slog` gehört zu Go, es muss also nichts zusätzlich installiert werden. Alle Logs laufen über `internal/logger`, das private Daten an einer Stelle entfernt. In der Entwicklung sind die Logs farbiger Text, sonst JSON.

### Die Lizenz AGPL-3.0

Jeder darf url.vet kostenlos nutzen und ändern. Wenn eine Firma eine geänderte Version als Dienst anbietet, muss sie ihre Änderungen weitergeben. So bleiben Verbesserungen für alle verfügbar. Firmen, die das nicht können, können eine [kommerzielle Lizenz](../../COMMERCIAL.md) kaufen.

<!-- translated from docs/design-decisions.md ebf5f0608ac1 -->
