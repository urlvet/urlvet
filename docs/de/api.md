# API-Referenz

<!-- languages -->

[English](../api.md) · [中文](../zh/api.md) · [Español](../es/api.md) · [Português (Brasil)](../pt-BR/api.md) · [日本語](../ja/api.md) · [Français](../fr/api.md) · [Русский](../ru/api.md) · **Deutsch** · [한국어](../ko/api.md) · [Bahasa Indonesia](../id/api.md) · [Türkçe](../tr/api.md) · [Tiếng Việt](../vi/api.md)

<!-- /languages -->

Über eine *API* kann ein Programm ein anderes nutzen. Mit der API von url.vet kann dein eigenes Programm einen Link prüfen und bekommt dasselbe Ergebnis wie auf der Website.

Du schickst eine Anfrage an eine Webadresse und bekommst eine Antwort in JSON, einem Textformat, das Programme leicht lesen können. Du brauchst weder ein Konto noch einen Schlüssel.

Diese Seite ist für Leute, die Code schreiben. Wenn du nur sehen willst, was die API zurückgibt, [probiere sie in deinem Browser aus](#interaktive-dokumentation-swagger-ui).

**Welche Adresse du verwendest:**

- **Deine eigene Kopie:** `http://localhost:8080` oder die Adresse deines Servers. [Richte eine ein](setup.md), sobald du mehr als nur ausprobieren willst.
- **Die öffentliche:** `https://api.url.vet`. Sie ist zum Ausprobieren gedacht, nicht als Grundlage für eigene Projekte. Jeder Besucher kann 20 Anfragen pro Minute stellen.

Die Beispiele unten verwenden `localhost:8080`.

## Interaktive Dokumentation (Swagger UI)

Swagger ist eine Webseite, die alle Adressen der API auflistet und für jede einen Knopf **Try it out** (ausprobieren) hat.

| | Dein Server | Öffentliche Instanz |
|---|---|---|
| Swagger UI | `http://localhost:8080/swagger/index.html` | [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html) |
| Maschinenlesbare Beschreibung | `http://localhost:8080/swagger/doc.json` | |

**Für die Entwicklung von url.vet:** Die Beschreibung steht auch in `server/internal/docs/swagger.yaml`. Wenn du die Kommentare über einem Handler änderst, erzeuge sie neu:

```bash
cd server
swag init -g cmd/urlvet/urlvet.go -o internal/docs
```

Installiere das Werkzeug einmal mit `go install github.com/swaggo/swag/cmd/swag@v1.16.4`.

---

## Eine URL prüfen

```
GET /api/v1/analyze?url=<url>
```

Führt alle Prüfungen für einen Link durch und gibt einen Bericht zurück. Auch die Website nutzt diese Adresse, und die meisten Programme brauchen nur sie.

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

**Was du schickst**

| Name | Pflicht | Hinweise |
|---|---|---|
| `url` | Ja | Der Link, etwa `https://example.com/page` oder nur `example.com`. Höchstens 2.048 Zeichen. Wenn der Link `?`, `&` oder `#` enthält, [kodiere ihn](https://developer.mozilla.org/docs/Glossary/Percent-encoding) zuerst |

**Was du zurückbekommst**

| Status | Was passiert ist | Antwort |
|---|---|---|
| `200` | Der Link wurde geprüft | Der Bericht unten |
| `400` | Der Link fehlt oder ist ungültig | `{"error": "url query param is required"}` oder `{"status": "ERROR", "error": "invalid url"}` |
| `422` | Der Link ist richtig geschrieben, hat aber keine Website, die man prüfen kann | `{"status": "ERROR", "error": "could not analyze this URL"}` |
| `429` | Zu viele Anfragen. Warte eine Minute | `{"error": "too many requests", ...}` |

**Wie lange es dauert:** bis zu 15 Sekunden. Prüfungen, die bis dahin nicht fertig sind, werden weggelassen, und im Bericht [steht, welche](#unvollständige-scans). Wenn der Link auf eine andere Website führt, kommen für jede bis zu 12 Sekunden hinzu, höchstens für zwei. Setze das Zeitlimit deines Programms auf mindestens 45 Sekunden.

**Das Bild der Seite** steht nicht im Bericht. Frage es getrennt unter [`/api/v1/screenshot`](#hilfsfunktionen) ab.

### Das Ergebnis lesen

Die meisten Programme brauchen nur den Teil namens `result`:

| Feld | Bedeutung |
|---|---|
| `result.verdict` | `Safe`, `Suspicious` oder `Risky`, also Sicher, Verdächtig oder Riskant |
| `result.final_score` | 0 bis 100, höher ist sicherer. Unter 30 ist `Risky`, unter 65 ist `Suspicious`, ab 65 `Safe` |
| `result.risk_score` / `result.trust_score` | Die zwei Seiten der Punktzahl, jeweils 0 bis 100. Siehe [wie die Punktzahl entsteht](architecture.md#so-entsteht-die-punktzahl) |
| `result.reasons.bad_reasons` | Warnzeichen, in einfachem Englisch. `null`, wenn es keine gibt |
| `result.reasons.good_reasons` | Gute Anzeichen. `null`, wenn es keine gibt |
| `result.reasons.neutral_reasons` | Weitere wissenswerte Fakten. `null`, wenn es keine gibt |

Der Rest des Berichts enthält die Details hinter diesen Gründen. Du kannst ihn ignorieren, außer du willst sie anzeigen oder selbst entscheiden:

| Feld | Was darin steht |
|---|---|
| `url`, `domain` | Die normalisierte URL, die geprüft wurde, und ihre registrierbare Domain. Bei einem Kurzlink ist es das Ziel (siehe `short_link`) |
| `redirected_from`, `origin` | Nur vorhanden, wenn der eingereichte Link Besucher auf eine andere Website weitergeschickt hat. `redirected_from` hat `url` (wie eingereicht), `chain` und `target`; der Rest des Berichts beschreibt `target`. `origin` listet auf, was der eingereichte Link und die Zwischenstationen zum Ergebnis beitragen (`bad_reasons`, `risk`, `confirmed`); das ist in `result` schon mitgezählt |
| `short_link` | Nur vorhanden, wenn der eingereichte Link bei einem Kurzlink-Dienst lag: `url` (wie eingereicht), `chain` (jeder verfolgte Link), `target` und `resolved`. Wenn `resolved` `true` ist, beschreibt der Rest des Berichts `target`; wenn es `false` ist, wurde das Ziel nicht gefunden, und das Urteil ist höchstens `Suspicious` |
| `features` | Beliebtheitsrang, Angaben zur TLD und Aufbau der URL (Kurzlink, reine IP, Punycode, Länge, Tiefe, Subdomains, Schlüsselwörter, ähnlich aussehende Zeichen) |
| `infrastructure` | Aufgelöste IPs, Nameserver, Mailserver |
| `domain_info` | Registrierungsdaten aus RDAP oder WHOIS: Registrar, Erstellungs- und Ablaufdatum, Alter, DNSSEC. `null`, wenn die Abfrage fehlschlug oder die Website auf einer Hosting-Plattform liegt (`someone.github.io`). Manche Registries (.de, .eu) veröffentlichen kein Erstellungsdatum: Dann ist `age_known` `false` und `age_days` `null`, und `created` ist das Nulldatum `0001-01-01T00:00:00Z` |
| `analysis` | Weiterleitungskette (`chain`, `final_url`, `has_domain_jump`), HTTP-Status, HSTS |
| `ssl_info`, `tls_info` | Aussteller des Zertifikats, Gültigkeit, Alter, Certificate Transparency, passender Hostname |
| `content_data` | Was die Seite enthält: Formulare (Anmeldung, Zahlung, persönliche Daten), wohin sie senden, versteckte iframes, Tracker und ob sich die Seite als Marke ausgibt, der diese Domain nicht gehört (`brand_check`). Außerdem, falls vorhanden: `script_redirect` (die Seite schickt Besucher per Skript oder Meta-Refresh weiter), `provider_block` (eine Warn- oder Sperrseite eines Hosters oder CDN, z. B. die Phishing-Warnseite von Cloudflare) und `content_type`/`file_name` für Antworten, die keine Webseiten sind, etwa Downloads. `null`, wenn die Seite nicht geladen werden konnte |
| `domain_randomness` | Wie sehr der Domainname nach Maschine aussieht |
| `typosquat_result` | Ob die Domain eine bekannte nachahmt (`matched_domain`, `distance`) |
| `threat_feeds` | Treffer in den Listen für Phishing und Schadsoftware, die der Server führt (standardmäßig PhishTank; URLhaus und OpenPhish, wenn eingeschaltet): `listed`, `match` (`url` für genau diesen Link, `host` für eine andere Seite auf demselben Host mit einem einzigen Besitzer), `sources` und `checked` (die Listen, die geladen waren) |
| `safe_browsing`, `web_risk` | Googles Urteil, wenn der Dienst eingerichtet ist: `listed` und `threat_types` (`SOCIAL_ENGINEERING`, `MALWARE`, `UNWANTED_SOFTWARE`, `POTENTIALLY_HARMFUL_APPLICATION`). Fehlt, wenn er nicht eingerichtet ist. Wenn du Googles Urteil anzeigst, verlangen die Bedingungen den Hinweis „Advisory provided by Google“ |
| `phishing` | Die Live-API von PhishTank. Sie wird nur aufgerufen, solange die Liste von PhishTank nicht geladen ist, deshalb meist `null`; das Ergebnis von PhishTank steht dann in `threat_feeds` |
| `performance` | Gesamtdauer und Dauer je Prüfung |

### Unvollständige Scans

Manche Prüfungen hängen von anderen Servern ab, etwa von der Website selbst, und die können langsam sein oder nicht antworten. Du bekommst trotzdem ein Ergebnis, und diese Felder sagen dir, was fehlt.

| Feld | Bedeutung |
|---|---|
| `incomplete` | `true`, wenn eine fehlende Prüfung das Urteil ändern könnte. Sei mit dem Urteil vorsichtig und prüfe später noch einmal |
| `incomplete_checks` | Namen der Prüfungen, die nicht fertig wurden, z. B. `["whois_lookup"]`. Fehlt, wenn alles gelaufen ist. Kann nicht leer sein, obwohl `incomplete` `false` ist: Ein Anfragelimit von PhishTank oder Google wird aufgeführt, macht das Ergebnis aber nicht unvollständig |
| `errors` | Die zugrunde liegenden Fehlermeldungen, zur Fehlersuche. `null`, wenn es keine gab |

### Caching

url.vet merkt sich ein fertiges Ergebnis 24 Stunden lang. Wenn du denselben Link noch einmal prüfst, ist die Antwort sofort da und gleich. Ergebnisse, bei denen `incomplete` auf `true` steht, werden nicht gespeichert. Die kannst du also gleich noch einmal versuchen.

### Beispielantwort

`https://example.com`, geprüft auf einem lokalen Server. `domain_info.raw` und `performance.timings` sind hier gekürzt.

<details>
<summary>Die ganze Antwort anzeigen</summary>

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "features": {
    "rank": 167,
    "tld": {
      "tld": "com",
      "is_trusted_tld": false,
      "is_risky_tld": false,
      "is_icann": true,
      "is_hosting_platform": false
    },
    "url": {
      "url_shortener": false,
      "uses_ip": false,
      "contains_punycode": false,
      "too_long": false,
      "too_deep": false,
      "has_homoglyph": false,
      "subdomain_count": 0,
      "keywords": {
        "has_keywords": false,
        "found": null,
        "categories": null
      }
    }
  },
  "infrastructure": {
    "ip_addresses": [
      "104.20.23.154",
      "172.66.147.243",
      "2606:4700:10::ac42:93f3",
      "2606:4700:10::6814:179a"
    ],
    "nameservers_valid": true,
    "ns_hosts": [
      "hera.ns.cloudflare.com."
    ],
    "mx_records_valid": false,
    "mx_hosts": [
      "."
    ]
  },
  "domain_info": {
    "domain": "EXAMPLE.COM",
    "registrar": "RESERVED-Internet Assigned Numbers Authority",
    "created": "1995-08-14T04:00:00Z",
    "updated": "2026-08-14T08:01:43Z",
    "expiry": "2027-08-13T04:00:00Z",
    "nameservers": [
      "ELLIOTT.NS.CLOUDFLARE.COM",
      "HERA.NS.CLOUDFLARE.COM"
    ],
    "status": [
      "client delete prohibited",
      "client transfer prohibited",
      "client update prohibited"
    ],
    "dnssec": true,
    "age_known": true,
    "age_human": "31 years 2 months",
    "age_days": 11377,
    "raw": "…",
    "source": "RDAP"
  },
  "analysis": {
    "redirection_result": {
      "is_redirected": false,
      "chain_length": 1,
      "chain": [
        "https://example.com"
      ],
      "final_url": "https://example.com",
      "final_url_domain": "example.com",
      "has_domain_jump": false
    },
    "http_status": {
      "code": 200,
      "text": "OK",
      "success": true,
      "is_redirect": false
    },
    "is_hsts_supported": false
  },
  "ssl_info": {
    "Domain": "example.com",
    "HasTLS": true,
    "ChainValid": true,
    "Issuer": "Cloudflare TLS Issuing ECC CA 3",
    "NotBefore": "2026-09-26T22:49:11Z",
    "NotAfter": "2026-12-25T22:56:35Z",
    "AgeDays": 10,
    "Fingerprint": "85CA6AB068E9BCCE88B6C4AA3C47F7D17228134A457F870D3800E6223A0DF07A",
    "IsSuspicious": false,
    "Reasons": null,
    "CTLogged": true,
    "KnownBadChain": false
  },
  "tls_info": {
    "Present": true,
    "Issuer": "SSL Corporation",
    "AgeDays": 10,
    "HostnameMismatch": false
  },
  "content_data": {
    "url": "https://example.com",
    "title": "Example Domain",
    "has_forms": false,
    "has_login_form": false,
    "has_payment_form": false,
    "has_personal_form": false,
    "form_count": 0,
    "forms": null,
    "iframes": null,
    "has_hidden_iframe": false,
    "has_tracking": false,
    "fetch_duration": 204565569,
    "brand_check": {
      "brand_found": "",
      "is_mismatch": false,
      "detected_names": []
    }
  },
  "domain_randomness": {
    "Domain": "example.com",
    "Label": "example",
    "Length": 7,
    "Entropy": 2.521640636343318,
    "EntropyPerChar": 0.3602343766204741,
    "NormalizedEntropy": 0.06050092369175979,
    "VowelRatio": 0.42857142857142855,
    "DigitRatio": 0,
    "UniqueCharRatio": 0.8571428571428571,
    "LongestConsonantRun": 3,
    "BigramEnglishiness": 0.16666666666666666,
    "RandomnessScore": 0.3567918975896066,
    "IsSuspicious": false,
    "Reasons": []
  },
  "typosquat_result": {
    "is_suspicious": false
  },
  "phishing": null,
  "threat_feeds": {
    "listed": false,
    "checked": [
      "PhishTank",
      "URLhaus"
    ]
  },
  "safe_browsing": {
    "listed": false
  },
  "performance": {
    "total_time": "592.511205ms",
    "timings": [
      {
        "task": "safe_browsing_check",
        "time": "590.676581ms"
      },
      {
        "task": "dns_validity_check",
        "time": "234.826085ms"
      },
      {
        "task": "whois_lookup",
        "time": "228.641904ms"
      },
      {
        "task": "…",
        "time": "…"
      }
    ]
  },
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "neutral_reasons": [
        "Standard, officially recognized domain extension.",
        "No email server configured for this domain."
      ],
      "good_reasons": [
        "Global Giant: Ranked #167 worldwide.",
        "Long-standing domain history (31 years 2 months).",
        "Advanced DNS security enabled (DNSSEC)."
      ],
      "bad_reasons": null
    }
  },
  "incomplete": false,
  "errors": null
}
```

</details>

---

## Weitere Endpunkte

Die meisten davon führen nur eine einzelne Prüfung durch und sind vor allem zum Testen nützlich. [Swagger](#interaktive-dokumentation-swagger-ui) zeigt genau, was jeder zurückgibt.

Wenn in der Beschreibung nichts anderes steht, hänge den Link wie oben als `?url=` an.

### Analyse

| Methode | Pfad | Beschreibung |
|---|---|---|
| `GET` | `/api/v1/analyze` | Führt alle Prüfungen durch und gibt den ganzen Bericht zurück |
| `POST` | `/api/v1/report` | Ein falsches Ergebnis melden. JSON im Body: `url` (Pflicht), `verdict`, `score`, `expected_verdict` (`Safe`/`Suspicious`/`Risky`), `comment` (höchstens 1000 Zeichen). Wird als eine JSON-Zeile an `REPORTS_FILE` angehängt (Standard `data/reports.jsonl`) |

### Der Link selbst

| Methode | Pfad | Beschreibung |
|---|---|---|
| `GET` | `/api/v1/length` | Ist der Link ungewöhnlich lang? |
| `GET` | `/api/v1/depth` | Hat er ungewöhnlich viele Teile? |
| `GET` | `/api/v1/punycode` | Verwendet er Punycode, der einen falschen Namen verstecken kann? |
| `GET` | `/api/v1/ip/check` | Verwendet er eine Nummer (IP-Adresse) statt eines Namens? |
| `GET` | `/api/v1/url-shortener` | Ist es ein Kurzlink? |
| `GET` | `/api/v1/trusted-tld` | Hat er eine vertrauenswürdige Endung, etwa `.gov`? |
| `GET` | `/api/v1/risky-tld` | Hat er eine Endung, die Betrüger oft verwenden? |

### Domain

| Methode | Pfad | Beschreibung |
|---|---|---|
| `GET` | `/api/v1/ip/resolve` | Zu welchen IP-Adressen führt die Domain? |
| `GET` | `/api/v1/rank` | Wie beliebt ist die Website? |
| `GET` | `/api/v1/domain-info` | Wann und bei welcher Firma wurde die Domain registriert? |

### Verbindung

| Methode | Pfad | Beschreibung |
|---|---|---|
| `GET` | `/api/v1/hsts` | Besteht die Website auf sicheren Verbindungen (HSTS)? |
| `GET` | `/api/v1/redirects` | Wohin führt der Link, Schritt für Schritt? |
| `GET` | `/api/v1/status-code` | Lädt die Seite oder zeigt sie einen Fehler? |

### Hilfsfunktionen

| Methode | Pfad | Beschreibung |
|---|---|---|
| `GET` | `/health` | Läuft url.vet? |
| `GET` | `/api/v1/health` | Dasselbe, mit Version im Pfad |
| `GET` | `/api/v1/screenshot` | Ein Bild der Seite als PNG-Datei. `400`, wenn sie zu einer privaten Adresse führt, `503`, wenn gerade zu viele laufen |
| `GET` | `/metrics` | Zahlen für die [Überwachung](performance.md#prometheus-metriken). `404`, außer der Client ist auf diesem Rechner oder in einem privaten Netzwerk |
| `GET` | `/swagger/*` | Die Swagger-Seite |

### Admin

Diese brauchen das Admin-Passwort. [Lege zuerst eines fest](security.md#einrichtung).

Melde dich an, um einen *Token* zu bekommen, einen befristeten Ausweis, der 24 Stunden gilt:

```bash
curl -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" -d '{"password":"your-password"}'
# {"token":"..."}
```

Schicke den Token dann bei jeder Anfrage in einem Header mit: `Authorization: Bearer <token>`. Ohne ihn bekommst du `401`.

| Methode | Pfad | Beschreibung |
|---|---|---|
| `POST` | `/api/v1/admin/login` | JSON im Body: `password`. Gibt `token` zurück. `401` bei falschem Passwort, `503`, wenn kein Passwort eingerichtet ist. Begrenzt auf 5 Versuche pro Minute und IP |
| `GET` | `/api/v1/admin/stats` | Anzahlen, Trefferquote des Caches, durchschnittliche Dauer, häufigste Domains und Urteile, über die letzten 100 Scans |
| `GET` | `/api/v1/admin/recent` | Die letzten 100 Scans (`scans`), die neuesten zuerst |
| `GET` | `/api/v1/admin/errors` | Die letzten 50 Fehler bei Prüfungen (`errors`), die neuesten zuerst |
| `GET` | `/api/v1/admin/reports` | Meldungen „falsches Ergebnis“ von Nutzern (`reports`), die neuesten zuerst |
| `DELETE` | `/api/v1/admin/reports/{id}` | Eine Meldung löschen |
| `GET` | `/api/v1/admin/cache` | Alle Einträge im Cache (`keys`), mit `prefix`, `ttl_seconds` und `value` |
| `DELETE` | `/api/v1/admin/cache/{key}` | Einen Eintrag im Cache löschen |
| `DELETE` | `/api/v1/admin/cache` | Alle Einträge im Cache löschen |

Statistiken, letzte Scans und Fehler liegen im Arbeitsspeicher. Nach einem Neustart sind sie also leer.

### Listen (für die Browser-Erweiterung)

Ein Programm kann diese herunterladen und Links selbst nachschlagen, ohne sie irgendwohin zu schicken. Die [Chrome-Erweiterung](chrome-extension.md) nutzt die Liste bekannter Websites, um die zu überspringen, die sie nicht prüfen muss.

Beide unterstützen `ETag`: Schicke den Wert als `If-None-Match` zurück, und du bekommst ein kurzes `304 Not Modified`, außer die Liste hat sich geändert.

| Methode | Pfad | Beschreibung |
|---|---|---|
| `GET` | `/api/v1/lists/threats` | Bekannte Links für Phishing und Schadsoftware (PhishTank, URLhaus; nie OpenPhish, dessen Bedingungen das Weitergeben verbieten) als sortierte 8 Byte lange SHA-256-Präfixe, base64 in `prefixes`. Jeder Link wird in normalisierter Form gehasht: ohne Schema, Host klein geschrieben und ohne `www.`, ein abschließender Schrägstrich und das Fragment entfernt, Query behalten. Clients hashen einen Link auf dieselbe Art und schlagen ihn lokal nach, es wird also nichts gesendet |
| `GET` | `/api/v1/lists/known-sites` | Die 10.000 beliebtesten Websites (`sites`) und die Hosts darauf, auf denen jeder veröffentlichen kann (`user_content`: Google Docs und Sites, GitHub Pages, Cloud-Speicher…), die Clients trotzdem prüfen sollten |

---

## Anfragelimit

Jeder Besucher (IP-Adresse) kann 20 Anfragen pro Minute stellen, über die ganze API. Jede Antwort sagt dir, wie viele noch übrig sind:

```
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 19
X-RateLimit-Reset: <unix timestamp>
```

`Reset` ist ein Unix-Zeitstempel, also die Anzahl der Sekunden seit 1970.

Nach dem Limit bekommst du Status `429`, und `retry_after` sagt, wie viele Sekunden du warten sollst. Wenn diese Header fehlen, läuft der Cache nicht, und dann gibt es auch kein Limit.

Auf deinem eigenen Server kannst du das Limit ändern: siehe [performance.md](performance.md#stellschrauben).

---

## Fehler

Wenn etwas schiefgeht, ist der Status 400 oder höher, und die Antwort erklärt das Problem. Manche Antworten haben auch `"status": "ERROR"`.

```json
{ "error": "description of the problem" }
```

<!-- translated from docs/api.md 394bbe1c3050 -->
