# Sicherheitsrichtlinie

<!-- languages -->

[English](../../.github/SECURITY.md) · [中文](../zh/security-policy.md) · [Español](../es/security-policy.md) · [Português (Brasil)](../pt-BR/security-policy.md) · [日本語](../ja/security-policy.md) · [Français](../fr/security-policy.md) · [Русский](../ru/security-policy.md) · **Deutsch** · [한국어](../ko/security-policy.md) · [Bahasa Indonesia](../id/security-policy.md) · [Türkçe](../tr/security-policy.md) · [Tiếng Việt](../vi/security-policy.md)

<!-- /languages -->

Ein Sicherheitsproblem ist ein Fehler in url.vet, mit dem jemand Schaden anrichten könnte: etwa private Daten lesen oder einen Server übernehmen. Wenn du eines findest: Danke, dass du es uns sagst.

## Eine Schwachstelle melden

**Bitte sag es uns vertraulich. Eröffne kein öffentliches Issue und keinen öffentlichen Pull Request**, denn andere könnten das Problem ausnutzen, bevor es behoben ist.

- **Am besten:** [Melde es auf GitHub](https://github.com/urlvet/urlvet/security/advisories/new). Nur die Leute, die url.vet betreuen, können es sehen.
- **Oder per E-Mail** an [hi@url.vet](mailto:hi@url.vet) mit „Security“ im Betreff. Wenn du innerhalb von 3 Tagen nichts hörst, sieh in deinem Spam-Ordner nach, schreib dann noch einmal oder nutze GitHub.

Bitte sag uns:

- was das Problem ist und was jemand damit tun könnte
- wie man es Schritt für Schritt auslöst, mit einem Beispiel, falls du eines hast
- welche Version du getestet hast und wie sie lief (mit Docker, hinter Cloudflare und so weiter)

## Wie es weitergeht

1. **Innerhalb von 3 Tagen** antworten wir und bestätigen den Eingang.
2. Wir probieren es selbst aus und sagen dir, was wir finden.
3. Wir beheben es und halten dich auf dem Laufenden. Wir wollen die Korrektur innerhalb von 30 Tagen, nachdem wir das Problem bestätigt haben, veröffentlichen.
4. Wir veröffentlichen einen [Sicherheitshinweis](https://github.com/urlvet/urlvet/security/advisories) (Security Advisory), eine öffentliche Mitteilung, die das Problem erklärt, und beantragen eine offizielle Nummer (CVE), wenn es schwer genug ist. Wir danken dir namentlich, außer du möchtest das nicht.

Bitte behalte die Details für dich, bis der Hinweis veröffentlicht ist. Danach darfst du gern darüber schreiben.

## Was zählt

**Ja:** das Backend, die Website, die Chrome-Erweiterung und die Docker-Dateien in diesem Repository.

**Nein:**

- Einstellungen, die die Website absichtlich zeigt, etwa die `PUBLIC_*`-Werte in `/_app/env.js`
- Probleme, die nur auftreten, wenn url.vet falsch eingerichtet ist, außer unsere eigene Dokumentation hat dir gesagt, es so zu machen
- Die Seite mit Anfragen zu überfluten
- Berichte aus automatischen Scan-Werkzeugen ohne ein Beispiel, das wirklich funktioniert

## Wenn du eine eigene Kopie betreibst

- Halte sie [aktuell](deployment.md#6-updates). Verwende die neueste Version aus dem Branch `main`.
- Setze einen Proxy wie Caddy davor und öffne die Ports `8080`, `3000`, `6379` und `9222` nicht zum Internet. [Auf einem Server betreiben](deployment.md) zeigt, wie das geht.
- Wenn Cloudflare oder ein anderer Dienst sich direkt mit dem Backend verbindet, brauchst du [eine weitere Einstellung](configuration.md#client-ip-und-anfragelimit).
- Wenn du `TRUSTED_PLATFORM` verwendest, stelle sicher, dass nur diese Plattform das Backend erreicht, zum Beispiel mit einer Firewall, die nur ihre IP-Bereiche zulässt.

<!-- translated from .github/SECURITY.md 9b18a62bbfa2 -->
