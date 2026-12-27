# Glossar

<!-- languages -->

[English](../glossary.md) · [中文](../zh/glossary.md) · [Español](../es/glossary.md) · [Português (Brasil)](../pt-BR/glossary.md) · [日本語](../ja/glossary.md) · [Français](../fr/glossary.md) · [Русский](../ru/glossary.md) · **Deutsch** · [한국어](../ko/glossary.md) · [Bahasa Indonesia](../id/glossary.md) · [Türkçe](../tr/glossary.md) · [Tiếng Việt](../vi/glossary.md)

<!-- /languages -->

Kurze, einfache Erklärungen zu den Wörtern, die in url.vet und seiner Dokumentation vorkommen, von A bis Z.

## A

**Admin-Seite**: eine private Seite unter `/admin`, auf der die Person, die url.vet betreibt, aktuelle Prüfungen, Fehler und Meldungen sehen kann. Sie braucht ein Passwort.

**AGPL-3.0**: die Lizenz von url.vet. Du darfst url.vet kostenlos nutzen, ändern und weitergeben. Wenn du eine geänderte Version als Dienst für andere betreibst, musst du deine Änderungen an sie weitergeben.

**Analyzer**: der Teil von url.vet, der alle Prüfungen für einen Link durchführt und die Ergebnisse sammelt.

**Anfragelimit** (*Rate Limit*): wie viele Anfragen ein Besucher in einer bestimmten Zeit stellen kann. Bei url.vet sind es 20 pro Minute.

**Anzeichen** (*Signal*): eine Sache, die sich url.vet ansieht, etwa „diese Domain ist 3 Tage alt“. Es gibt 39 davon.

**API**: ein Weg, wie ein Programm ein anderes nutzen kann. Die Website von url.vet nutzt die API von url.vet, um Links zu prüfen, und deine eigenen Programme können das auch. Siehe die [API-Referenz](api.md).

## B

**Backend**: der Teil von url.vet, der auf dem Server läuft und die Arbeit macht. Du siehst ihn nicht direkt.

**Bedrohungsliste** (*Threat Feed*): eine Liste von Links, die schon als gefährlich gemeldet wurden.

## C

**Cache**: ein Kurzzeitgedächtnis. url.vet behält fertige Ergebnisse 24 Stunden lang. So ist das Ergebnis sofort da, wenn du denselben Link noch einmal prüfst. Ein *Cache-Treffer* (*Cache Hit*) heißt, das Ergebnis war schon da. Ein *Cache-Fehlschlag* (*Cache Miss*) heißt, url.vet muss den Link prüfen.

**Caddy**: ein Programm, das die Besucher einer Website empfängt und ihnen eine sichere `https://`-Verbindung gibt.

**Certificate Transparency (CT-Log)**: ein öffentliches Verzeichnis aller Zertifikate. Wenn eines darin fehlt, ist das etwas ungewöhnlich.

**Combo-Squatting**: Wörter an einen Markennamen hängen, damit eine falsche Domain echt aussieht, etwa `paypal-login.com`. url.vet sucht nach über 500 Markennamen, die so benutzt werden.

**Container**: eine abgeschlossene Kiste, in der ein Programm mit allem steckt, was es braucht. url.vet läuft in vier davon. Siehe *Docker*.

**CORS**: eine Regel im Browser, welche Websites eine API nutzen dürfen. Wenn deine eigene Website nicht erlaubt ist, schlagen ihre Prüfungen fehl. Siehe [die Einstellung](configuration.md#allgemein).

## D

**DNS**: das Telefonbuch des Internets. Es macht aus einem Namen wie `example.com` die Nummer, die Computer verwenden.

**DNSSEC**: eine digitale Unterschrift auf DNS-Einträgen, die beweist, dass niemand sie verändert hat. Sie zu haben ist ein gutes Zeichen. Sie nicht zu haben bedeutet nichts, denn die meisten ehrlichen Websites haben sie nicht.

**Docker**: ein kostenloses Programm, das andere Programme in Containern ausführt. So musst du nicht jeden Teil selbst installieren.

**Domain**: der Name einer Website, etwa `example.com`.

**Domain-Alter**: wie lange es her ist, dass eine Domain registriert wurde. Phishing-Websites sind meist nur Tage oder Wochen alt. Unter 90 Tagen ist ein Warnzeichen, über ein Jahr ein gutes Zeichen.

## E

**Endpunkt**: eine Webadresse einer API, die eine Aufgabe erledigt. `/api/v1/analyze` prüft einen Link.

**Entropie**: wie zufällig ein Text aussieht. `xq2k9f.net` sieht zufälliger aus als `sunflower.net`. Kriminelle lassen ihre Domainnamen oft von einem Computer erfinden.

**eTLD+1**: siehe *Registrierbare Domain*.

## F

**Fehlalarm** (*False Positive*): eine ehrliche Website, die url.vet als Verdächtig (Suspicious) oder Riskant (Risky) markiert, oft weil sie neu ist.

**Firewall**: ein Wächter, der entscheidet, welche Verbindungen einen Computer erreichen dürfen.

## G

**Goroutine**: eine kleine Aufgabe in einem Programm, das in Go geschrieben ist. Viele können gleichzeitig laufen. url.vet verwendet eine für jede seiner 21 Prüfungen.

**Grund**: ein Satz im Ergebnis, der etwas erklärt, was url.vet gefunden hat. Er kann gut, schlecht oder neutral sein.

## H

**Hash**: eine unkenntlich gemachte Version eines Textes. Derselbe Text ergibt immer denselben Hash, aber aus dem Hash lässt sich der Text nicht zurückgewinnen. url.vet speichert statt des Admin-Passworts einen Hash davon.

**Headless Chrome**: ein Chrome-Browser ohne Fenster. url.vet verwendet ihn, um ein Bild einer Seite zu machen, damit du sie nicht selbst öffnen musst.

**Homograph-Angriff**: gleich aussehende Buchstaben verwenden, um einen Namen zu fälschen. In `аpple.com` ist der erste Buchstabe ein russisches `а`, also ist es eine andere Website.

**Hosting-Plattform**: ein Dienst, auf dem jeder eine Website einstellen kann, etwa GitHub Pages, Vercel oder Weebly. Jede Website dort hat ihren eigenen Namen, wie `someone.github.io`. url.vet beurteilt sie für sich, nicht nach dem guten Ruf der Plattform.

**HSTS**: ein Weg, wie eine Website Browsern sagt, immer eine sichere Verbindung zu verwenden. Das ist ein kleines gutes Zeichen.

## I

**iframe**: eine Seite, die innerhalb einer anderen Seite angezeigt wird. Ein *versteckter* kann dazu dienen, Klicks zu stehlen oder unbemerkt etwas Schädliches zu laden.

**IP-Adresse**: die Nummer, die eine Verbindung im Internet kennzeichnet, etwa `93.184.216.34`. Ehrliche Websites verwenden einen Namen. Ein Link, der nur aus einer Nummer besteht, ist deshalb ein Warnzeichen.

## K

**Kurzlink**: eine kurze Adresse, die dich zu einer längeren schickt, etwa `bit.ly/abc`. Du siehst nicht, wohin sie führt. Deshalb folgt url.vet ihr und prüft die echte Seite.

**Kurzlink-Dienst** (*URL Shortener*): ein Dienst, der Kurzlinks erstellt. url.vet kennt mehr als 2.000.

## L

**Localhost**: „dieser Computer“. `http://localhost:3000` öffnet eine Website, die auf dem Computer läuft, den du gerade benutzt, und niemand sonst kann sie öffnen.

**Logs**: Meldungen, die ein Programm schreibt, während es läuft. Sie helfen dir herauszufinden, was schiefgelaufen ist.

**LRU (least recently used)**: eine Regel für einen vollen Cache. Was am längsten nicht benutzt wurde, wird zuerst entfernt.

## M

**Markenwiderspruch** (*Brand Mismatch*): wenn der Titel einer Seite eine Firma nennt, die Domain ihr aber nicht gehört. Zum Beispiel eine Seite mit dem Titel „PayPal Login“ auf `my-shop-site.com`.

**Middleware**: Code, der vor oder nach jeder Anfrage läuft, zum Beispiel um Anfragen zu zählen oder ein Passwort zu prüfen.

**MX-Eintrag**: sagt, wo eine Domain E-Mails empfängt. Eine Domain ohne ihn kann keine empfangen, was bei einer echten Firma etwas ungewöhnlich ist.

## N

**Normalisieren**: einen Link in Form bringen, sodass dieselbe Adresse immer gleich geschrieben wird. Aus `Example.com` wird `https://example.com`.

**NS-Eintrag**: sagt, welche Server die DNS-Einträge einer Domain haben. Wenn er fehlt, ist die Domain kaputt, abgelaufen oder unbenutzt.

## O

**OpenPhish**: eine Liste von Phishing-Links. Die kostenlose Version ist nur für persönliche oder wissenschaftliche Forschung. Deshalb ist sie ausgeschaltet, bis du sie einschaltest.

## P

**Phishing**: Menschen dazu bringen, Passwörter, Kartennummern oder andere private Daten preiszugeben, meist mit einer gefälschten Website.

**PhishTank**: eine öffentliche Liste von Phishing-Links, die Freiwillige melden und prüfen. url.vet lädt sie alle 6 Stunden herunter.

**Port**: eine nummerierte Tür an einem Computer. Jedes Programm verwendet seine eigene. Die Website von url.vet nutzt 3000 und sein Backend 8080.

**Proxy**: ein Programm, das zwischen Besuchern und einem Server steht und Nachrichten weiterreicht. Ein *Reverse Proxy* wie Caddy ist die Eingangstür einer Website.

**Punktzahl**: eine Zahl von 0 bis 100. Höher ist sicherer. Siehe [wie sie berechnet wird](architecture.md#so-entsteht-die-punktzahl).

**Punycode**: eine Schreibweise, die Namen mit Buchstaben wie `ü` nur mit einfachen Buchstaben darstellt. Aus `münchen.de` wird `xn--mnchen-3ya.de`. Das ist nützlich, kann aber auch einen falschen Namen verstecken.

## R

**Rang**: wie beliebt eine Website ist, laut der Liste von Tranco mit der eine Million meistbesuchten.

**RDAP**: die moderne Art nachzuschlagen, wann und bei welcher Firma eine Domain registriert wurde. Wenn eine Domain keinen RDAP-Eintrag hat, verwendet url.vet *WHOIS*.

**Registrierbare Domain**: der Teil einer Adresse, den jemand registriert hat und besitzt. In `mail.google.co.uk` ist es `google.co.uk`. Entwickler nennen das auch *eTLD+1*.

**Repository (Repo)**: der Ordner, der den Code eines Projekts und seine Geschichte enthält.

**Risikopunkte** (*Risk Score*): die Summe aller Warnzeichen, von 0 bis 100.

## S

**Safe Browsing**: Googles Liste gefährlicher Websites. url.vet kann sie nutzen, wenn du einen kostenlosen Schlüssel einträgst, nur für nicht kommerzielle Zwecke. Google bekommt nur ein kurzes, unkenntlich gemachtes Stück des Links, nicht den Link selbst. Überall, wo Googles Antwort angezeigt wird, verlangt Google den Text „Advisory provided by Google“.

**Selbst hosten** (*Self-Hosting*): eine eigene Kopie eines Dienstes auf dem eigenen Computer oder Server betreiben.

**SSRF (server-side request forgery)**: einen Server dazu bringen, private Adressen in seinem eigenen Netzwerk zu öffnen. [Wie url.vet das verhindert](security.md#schutz-vor-ssrf).

**Subdomain**: ein Name vor einer Domain. In `mail.example.com` ist es `mail`.

## T

**Task**: eine der 21 Prüfungen, so wie sie im Code heißt.

**TLD (Top-Level-Domain)**: die Endung einer Domain, etwa `.com` oder `.org`. Manche, wie `.gov`, werden nur an bestimmte Organisationen vergeben und gelten deshalb als vertrauenswürdig. Andere sind billig und bei Betrügern beliebt.

**TLS**: die Technik, die eine Verbindung privat macht. Sie ist das „s“ in `https`.

**Token**: ein befristeter Ausweis. Wenn du dich als Admin anmeldest, bekommst du einen, der 24 Stunden gilt.

**Typosquatting**: eine falsch geschriebene Version eines berühmten Namens registrieren, etwa `paypa1.com`, und hoffen, dass es niemand merkt.

## U

**Umgebungsvariable**: ein anderes Wort für eine Einstellung. url.vet liest sie aus Dateien namens `.env`. Siehe [Konfiguration](configuration.md).

**URL**: eine Webadresse, etwa `https://example.com/page`. Im Alltag: ein Link.

**URLhaus**: eine Liste von Links, die schädliche Programme verbreiten. Der Schlüssel ist für nicht gewinnorientierte Nutzung kostenlos.

**Urteil** (*Verdict*): die Antwort von url.vet zu einem Link:

| Punktzahl | Urteil |
|---|---|
| 65 bis 100 | **Sicher** (Safe) |
| 30 bis 64 | **Verdächtig** (Suspicious) |
| 0 bis 29 | **Riskant** (Risky) |

## V

**Valkey**: das Programm, das url.vet als Cache verwendet. Es funktioniert genauso wie Redis.

**Vertrauenspunkte** (*Trust Score*): die Summe aller guten Anzeichen, von 0 bis 100.

**Volume**: ein Speicherbereich, um den sich Docker kümmert. Sein Inhalt bleibt erhalten, wenn ein Container ersetzt wird.

## W

**Web Risk**: Googles Liste gefährlicher Websites für Unternehmen. Sie braucht ein Abrechnungskonto. Anders als bei Safe Browsing bekommt Google den ganzen Link.

**Weiterleitung** (*Redirect*): wenn eine Adresse dich zu einer anderen schickt. Eine *Weiterleitungskette* ist die Liste aller Stationen auf dem Weg.

**WHOIS**: die ältere Art nachzuschlagen, wann eine Domain registriert wurde. Siehe *RDAP*.

## Z

**Zertifikat (TLS- oder SSL-Zertifikat)**: der digitale Ausweis einer Website. Es macht das Schloss in deinem Browser möglich. Ein Zertifikat beweist nicht, dass eine Website ehrlich ist, denn auch Betrüger bekommen eines.

**Ziel-URL** (*Final URL*): die Adresse, bei der du nach allen Weiterleitungen landest.

<!-- translated from docs/glossary.md b9f4b4cd9c8a -->
