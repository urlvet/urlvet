# Référence de l'API

<!-- languages -->

[English](../api.md) · [中文](../zh/api.md) · [Español](../es/api.md) · [Português (Brasil)](../pt-BR/api.md) · [日本語](../ja/api.md) · **Français** · [Русский](../ru/api.md) · [Deutsch](../de/api.md) · [한국어](../ko/api.md) · [Bahasa Indonesia](../id/api.md) · [Türkçe](../tr/api.md) · [Tiếng Việt](../vi/api.md)

<!-- /languages -->

Une *API* permet à un programme d'en utiliser un autre. Avec l'API de url.vet, votre propre programme peut vérifier un lien et obtenir le même résultat que le site web.

Vous envoyez une requête à une adresse web et vous recevez une réponse en JSON, un format de texte que les programmes lisent facilement. Vous n'avez besoin ni de compte ni de clé.

Cette page est écrite pour les personnes qui écrivent du code. Si vous voulez seulement voir ce que renvoie l'API, [essayez-la dans votre navigateur](#documentation-interactive-swagger-ui).

**Quelle adresse utiliser :**

- **Votre propre copie :** `http://localhost:8080`, ou l'adresse de votre serveur. [Installez-en une](setup.md) pour tout ce qui va au-delà d'un simple essai.
- **La version publique :** `https://api.url.vet`. Elle est faite pour essayer, pas pour bâtir un service dessus. Chaque visiteur peut faire 20 requêtes par minute.

Les exemples ci-dessous utilisent `localhost:8080`.

## Documentation interactive (Swagger UI)

Swagger est une page web qui liste toutes les adresses de l'API et propose un bouton **Try it out** (essayer) pour chacune.

| | Votre serveur | Instance publique |
|---|---|---|
| Swagger UI | `http://localhost:8080/swagger/index.html` | [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html) |
| Description lisible par une machine | `http://localhost:8080/swagger/doc.json` | |

**Pour les développeurs de url.vet :** la description se trouve aussi dans `server/internal/docs/swagger.yaml`. Après avoir modifié les commentaires au-dessus d'un handler, générez-la de nouveau :

```bash
cd server
swag init -g cmd/urlvet/urlvet.go -o internal/docs
```

Installez l'outil une seule fois avec `go install github.com/swaggo/swag/cmd/swag@v1.16.4`.

---

## Analyser une URL

```
GET /api/v1/analyze?url=<url>
```

Lance toutes les vérifications sur un lien et renvoie un seul rapport. Le site web l'utilise aussi, et c'est la seule adresse dont la plupart des programmes ont besoin.

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

**Ce que vous envoyez**

| Nom | Obligatoire | Remarques |
|---|---|---|
| `url` | Oui | Le lien, comme `https://example.com/page` ou simplement `example.com`. 2 048 caractères au maximum. Si le lien contient `?`, `&` ou `#`, [encodez-le](https://developer.mozilla.org/docs/Glossary/Percent-encoding) d'abord |

**Ce que vous recevez**

| Code | Ce qui s'est passé | Réponse |
|---|---|---|
| `200` | Le lien a été vérifié | Le rapport ci-dessous |
| `400` | Le lien est absent ou non valide | `{"error": "url query param is required"}` ou `{"status": "ERROR", "error": "invalid url"}` |
| `422` | Le lien est écrit correctement, mais il n'y a aucun site à vérifier | `{"status": "ERROR", "error": "could not analyze this URL"}` |
| `429` | Trop de requêtes. Attendez une minute | `{"error": "too many requests", ...}` |

**Combien de temps cela prend :** jusqu'à 15 secondes. Les vérifications qui ne sont pas terminées à ce moment-là sont laissées de côté, et le rapport [indique lesquelles](#analyses-incomplètes). Si le lien mène à un autre site, ajoutez jusqu'à 12 secondes pour chacun, avec deux au maximum. Réglez le délai maximal de votre programme à au moins 45 secondes.

**L'image de la page** n'est pas dans le rapport. Demandez-la à part à [`/api/v1/screenshot`](#utilitaires).

### Lire le résultat

La plupart des programmes n'ont besoin que de la partie appelée `result` :

| Champ | Signification |
|---|---|
| `result.verdict` | `Safe` (Sûr), `Suspicious` (Suspect) ou `Risky` (Risqué) |
| `result.final_score` | De 0 à 100, plus c'est élevé, plus c'est sûr. En dessous de 30, c'est `Risky` ; en dessous de 65, `Suspicious` ; à partir de 65, `Safe` |
| `result.risk_score` / `result.trust_score` | Les deux côtés du score, chacun de 0 à 100. Voir [comment fonctionne le score](architecture.md#comment-fonctionne-le-score) |
| `result.reasons.bad_reasons` | Les signes d'alerte, en anglais simple. `null` s'il n'y en a aucun |
| `result.reasons.good_reasons` | Les bons signes. `null` s'il n'y en a aucun |
| `result.reasons.neutral_reasons` | D'autres faits utiles à connaître. `null` s'il n'y en a aucun |

Le reste du rapport contient les détails derrière ces raisons. Vous pouvez l'ignorer, sauf si vous voulez les afficher ou prendre votre propre décision :

| Champ | Ce qu'il contient |
|---|---|
| `url`, `domain` | L'URL normalisée qui a été analysée et son domaine enregistrable. Pour un lien raccourci, c'est là où il mène (voir `short_link`) |
| `redirected_from`, `origin` | Présents seulement si le lien soumis a envoyé les visiteurs vers un autre site. `redirected_from` contient `url` (tel que soumis), `chain` et `target` ; le reste du rapport décrit `target`. `origin` liste ce que le lien soumis et les étapes intermédiaires ajoutent au résultat (`bad_reasons`, `risk`, `confirmed`) ; ces éléments sont déjà comptés dans `result` |
| `short_link` | Présent seulement si le lien soumis passait par un raccourcisseur d'URL : `url` (tel que soumis), `chain` (tous les liens suivis), `target` et `resolved`. Quand `resolved` vaut `true`, le reste du rapport décrit `target` ; quand il vaut `false`, la destination n'a pas pu être trouvée et le verdict est plafonné à `Suspicious` |
| `features` | Le rang de popularité, des informations sur le TLD et la structure de l'URL (raccourcisseur, adresse IP brute, punycode, longueur, profondeur, sous-domaines, mots-clés, caractères ressemblants) |
| `infrastructure` | Les adresses IP résolues, les serveurs de noms, les serveurs de messagerie |
| `domain_info` | Les données d'enregistrement issues de RDAP ou WHOIS : bureau d'enregistrement, dates de création et d'expiration, âge, DNSSEC. `null` si la recherche a échoué ou si le site est sur une plateforme d'hébergement (`someone.github.io`). Certains registres (.de, .eu) ne publient aucune date de création : `age_known` vaut alors `false`, `age_days` vaut `null`, et `created` contient la date zéro `0001-01-01T00:00:00Z` |
| `analysis` | La chaîne de redirections (`chain`, `final_url`, `has_domain_jump`), le code HTTP, HSTS |
| `ssl_info`, `tls_info` | L'émetteur du certificat, sa validité, son âge, Certificate Transparency, la correspondance avec le nom d'hôte |
| `content_data` | Le contenu de la page : les formulaires (connexion, paiement, données personnelles), leur destination, les iframes cachées, les traqueurs, et si la page prétend être une marque qui ne possède pas ce domaine (`brand_check`). Aussi, le cas échéant : `script_redirect` (la page envoie les visiteurs ailleurs par un script ou un meta refresh), `provider_block` (une page d'avertissement ou de retrait d'un hébergeur ou d'un CDN, par exemple la page interstitielle anti-phishing de Cloudflare), et `content_type`/`file_name` pour les réponses qui ne sont pas des pages web, comme les téléchargements. `null` si la page n'a pas pu être récupérée |
| `domain_randomness` | À quel point le nom de domaine semble généré par une machine |
| `typosquat_result` | Si le domaine imite un domaine connu (`matched_domain`, `distance`) |
| `threat_feeds` | La correspondance avec les listes de phishing et de logiciels malveillants que le serveur conserve (PhishTank par défaut ; URLhaus et OpenPhish s'ils sont activés) : `listed`, `match` (`url` pour ce lien exact, `host` pour une autre page sur le même hôte appartenant à un seul propriétaire), `sources` et `checked` (les listes qui ont été chargées) |
| `safe_browsing`, `web_risk` | Le verdict de Google, quand ce service est configuré : `listed` et `threat_types` (`SOCIAL_ENGINEERING`, `MALWARE`, `UNWANTED_SOFTWARE`, `POTENTIALLY_HARMFUL_APPLICATION`). Omis s'il n'est pas configuré. Si vous affichez le verdict de Google, ses conditions exigent la mention « Advisory provided by Google » (avis fourni par Google) |
| `phishing` | L'API en direct de PhishTank. Elle n'est appelée que tant que la liste de PhishTank n'est pas chargée, donc vaut généralement `null` ; `threat_feeds` porte alors le résultat de PhishTank |
| `performance` | La durée totale et la durée de chaque vérification |

### Analyses incomplètes

Certaines vérifications dépendent d'autres serveurs, comme le site lui-même, et ceux-ci peuvent être lents ou ne pas répondre. Vous obtenez quand même un résultat, et ces champs vous disent ce qui manque.

| Champ | Signification |
|---|---|
| `incomplete` | `true` quand une vérification manquante pourrait changer le verdict. Prenez le verdict avec prudence et refaites l'analyse plus tard |
| `incomplete_checks` | Les noms des vérifications qui ne sont pas terminées, par exemple `["whois_lookup"]`. Omis quand tout s'est exécuté. Peut ne pas être vide alors que `incomplete` vaut `false` : une limite de requêtes de PhishTank ou de Google est listée, mais ne rend pas le résultat incomplet |
| `errors` | Les messages d'erreur sous-jacents, pour le débogage. `null` quand il n'y en a pas eu |

### Mise en cache

url.vet retient un résultat terminé pendant 24 heures : vérifier à nouveau le même lien est donc instantané et donne la même réponse. Les résultats où `incomplete` vaut `true` ne sont pas retenus : vous pouvez donc réessayer tout de suite.

### Exemple de réponse

`https://example.com`, analysé sur un serveur local. `domain_info.raw` et `performance.timings` sont raccourcis ici.

<details>
<summary>Afficher la réponse complète</summary>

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

## Autres endpoints

La plupart lancent une seule vérification et servent surtout à tester. [Swagger](#documentation-interactive-swagger-ui) montre exactement ce que renvoie chacun.

Sauf indication contraire dans la description, ajoutez le lien sous la forme `?url=`, comme ci-dessus.

### Analyse

| Méthode | Chemin | Description |
|---|---|---|
| `GET` | `/api/v1/analyze` | Lance toutes les vérifications et renvoie le rapport complet |
| `POST` | `/api/v1/report` | Signaler un résultat erroné. Corps JSON : `url` (obligatoire), `verdict`, `score`, `expected_verdict` (`Safe`/`Suspicious`/`Risky`), `comment` (1000 caractères au maximum). Ajouté comme une ligne JSON à `REPORTS_FILE` (par défaut `data/reports.jsonl`) |

### Le lien lui-même

| Méthode | Chemin | Description |
|---|---|---|
| `GET` | `/api/v1/length` | Le lien est-il anormalement long ? |
| `GET` | `/api/v1/depth` | Comporte-t-il un nombre anormal de parties ? |
| `GET` | `/api/v1/punycode` | Utilise-t-il le punycode, qui peut cacher un faux nom ? |
| `GET` | `/api/v1/ip/check` | Utilise-t-il un numéro (adresse IP) au lieu d'un nom ? |
| `GET` | `/api/v1/url-shortener` | Est-ce un lien raccourci ? |
| `GET` | `/api/v1/trusted-tld` | A-t-il une terminaison de confiance, comme `.gov` ? |
| `GET` | `/api/v1/risky-tld` | A-t-il une terminaison très utilisée par les escrocs ? |

### Domaine

| Méthode | Chemin | Description |
|---|---|---|
| `GET` | `/api/v1/ip/resolve` | Vers quelles adresses IP mène le domaine ? |
| `GET` | `/api/v1/rank` | Quelle est la popularité du site ? |
| `GET` | `/api/v1/domain-info` | Quand le domaine a-t-il été enregistré, et auprès de quelle entreprise ? |

### Connexion

| Méthode | Chemin | Description |
|---|---|---|
| `GET` | `/api/v1/hsts` | Le site impose-t-il des connexions sécurisées (HSTS) ? |
| `GET` | `/api/v1/redirects` | Où mène le lien, étape par étape ? |
| `GET` | `/api/v1/status-code` | La page se charge-t-elle, ou affiche-t-elle une erreur ? |

### Utilitaires

| Méthode | Chemin | Description |
|---|---|---|
| `GET` | `/health` | url.vet est-il en marche ? |
| `GET` | `/api/v1/health` | Identique, avec numéro de version |
| `GET` | `/api/v1/screenshot` | Une image de la page, sous forme de fichier PNG. `400` si elle mène à une adresse privée, `503` quand trop d'aperçus sont en cours |
| `GET` | `/metrics` | Des chiffres pour la [surveillance](performance.md#métriques-prometheus). `404` sauf si le client est sur cet hôte ou sur un réseau privé |
| `GET` | `/swagger/*` | La page Swagger |

### Administration

Ces adresses demandent le mot de passe administrateur. [Définissez-en un](security.md#configuration) d'abord.

Connectez-vous pour obtenir un *jeton*, un laissez-passer temporaire qui dure 24 heures :

```bash
curl -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" -d '{"password":"votre-mot-de-passe"}'
# {"token":"..."}
```

Envoyez ensuite le jeton avec chaque requête, dans un en-tête : `Authorization: Bearer <jeton>`. Sans lui, vous obtenez un `401`.

| Méthode | Chemin | Description |
|---|---|---|
| `POST` | `/api/v1/admin/login` | Corps JSON : `password`. Renvoie `token`. `401` pour un mauvais mot de passe, `503` quand aucun mot de passe n'est configuré. Limité à 5 tentatives par minute et par IP |
| `GET` | `/api/v1/admin/stats` | Totaux, taux de succès du cache, durée moyenne, domaines et verdicts les plus fréquents, sur les 100 dernières analyses |
| `GET` | `/api/v1/admin/recent` | Les 100 dernières analyses (`scans`), la plus récente en premier |
| `GET` | `/api/v1/admin/errors` | Les 50 dernières erreurs de vérification (`errors`), la plus récente en premier |
| `GET` | `/api/v1/admin/reports` | Les signalements « résultat erroné » des utilisateurs (`reports`), le plus récent en premier |
| `DELETE` | `/api/v1/admin/reports/{id}` | Supprimer un signalement |
| `GET` | `/api/v1/admin/cache` | Toutes les entrées du cache (`keys`), avec leur `prefix`, `ttl_seconds` et `value` |
| `DELETE` | `/api/v1/admin/cache/{key}` | Supprimer une entrée du cache |
| `DELETE` | `/api/v1/admin/cache` | Supprimer toutes les entrées du cache |

Les statistiques, les analyses récentes et les erreurs sont gardées en mémoire : elles repartent donc de zéro après un redémarrage.

### Listes (pour l'extension de navigateur)

Un programme peut les télécharger et chercher les liens lui-même, sans les envoyer où que ce soit. L'[extension Chrome](chrome-extension.md) utilise la liste des sites connus pour ignorer ceux qu'elle n'a pas besoin de vérifier.

Les deux prennent en charge `ETag` : renvoyez la valeur dans `If-None-Match`, et vous recevez un court `304 Not Modified` tant que la liste n'a pas changé.

| Méthode | Chemin | Description |
|---|---|---|
| `GET` | `/api/v1/lists/threats` | Les liens connus de phishing et de logiciels malveillants (PhishTank, URLhaus ; jamais OpenPhish, dont les conditions interdisent la redistribution) sous forme de préfixes SHA-256 de 8 octets triés, en base64 dans `prefixes`. Chaque lien est haché sous sa forme normalisée : sans schéma, hôte en minuscules sans `www.`, une barre oblique finale et le fragment retirés, la requête conservée. Les clients hachent un lien de la même façon et le cherchent localement : rien n'est donc envoyé |
| `GET` | `/api/v1/lists/known-sites` | Les 10 000 sites les plus populaires (`sites`), et les hôtes parmi eux où n'importe qui peut publier (`user_content` : Google Docs et Sites, GitHub Pages, stockage en ligne…), que les clients doivent quand même vérifier |

---

## Limite de requêtes

Chaque visiteur (adresse IP) peut faire 20 requêtes par minute, sur l'ensemble de l'API. Chaque réponse vous indique combien il en reste :

```
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 19
X-RateLimit-Reset: <horodatage Unix>
```

`Reset` est un horodatage Unix, c'est-à-dire le nombre de secondes écoulées depuis 1970.

Une fois la limite atteinte, vous recevez le code `429`, et `retry_after` indique combien de secondes attendre. Si ces en-têtes sont absents, c'est que le cache ne tourne pas, et il n'y a alors pas de limite non plus.

Sur votre propre serveur, vous pouvez changer la limite : voir [performance.md](performance.md#réglages-possibles).

---

## Erreurs

Si quelque chose se passe mal, le code est 400 ou plus, et la réponse explique le problème. Certaines réponses contiennent aussi `"status": "ERROR"`.

```json
{ "error": "description du problème" }
```

<!-- translated from docs/api.md 394bbe1c3050 -->
