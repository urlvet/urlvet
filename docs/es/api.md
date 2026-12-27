# Referencia de la API

<!-- languages -->

[English](../api.md) · [中文](../zh/api.md) · **Español** · [Português (Brasil)](../pt-BR/api.md) · [日本語](../ja/api.md) · [Français](../fr/api.md) · [Русский](../ru/api.md) · [Deutsch](../de/api.md) · [한국어](../ko/api.md) · [Bahasa Indonesia](../id/api.md) · [Türkçe](../tr/api.md) · [Tiếng Việt](../vi/api.md)

<!-- /languages -->

Una *API* permite que un programa use otro. Con la API de url.vet, tu propio programa puede comprobar un enlace y recibir el mismo resultado que da el sitio web.

Envías una solicitud a una dirección web y recibes una respuesta en JSON, un formato de texto que los programas leen fácilmente. No necesitas una cuenta ni una clave.

Esta página está escrita para quienes programan. Si solo quieres ver qué devuelve la API, [pruébala en tu navegador](#documentación-interactiva-swagger-ui).

**Qué dirección usar:**

- **Tu propia copia:** `http://localhost:8080`, o la dirección de tu servidor. [Instala una](setup.md) para cualquier cosa que vaya más allá de hacer pruebas.
- **La pública:** `https://api.url.vet`. Está pensada para hacer pruebas, no para construir sobre ella. Cada visitante puede hacer 20 solicitudes por minuto.

Los ejemplos siguientes usan `localhost:8080`.

## Documentación interactiva (Swagger UI)

Swagger es una página web que enumera todas las direcciones de la API y tiene un botón **Try it out** (pruébalo) para cada una.

| | Tu servidor | Instancia pública |
|---|---|---|
| Swagger UI | `http://localhost:8080/swagger/index.html` | [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html) |
| Descripción legible por máquinas | `http://localhost:8080/swagger/doc.json` | |

**Para quienes desarrollan url.vet:** la descripción también está en `server/internal/docs/swagger.yaml`. Después de cambiar los comentarios que hay encima de un handler, vuelve a generarla:

```bash
cd server
swag init -g cmd/urlvet/urlvet.go -o internal/docs
```

Instala la herramienta una vez con `go install github.com/swaggo/swag/cmd/swag@v1.16.4`.

---

## Analizar una URL

```
GET /api/v1/analyze?url=<url>
```

Hace todas las comprobaciones de un enlace y devuelve un único informe. El sitio web también usa esta dirección, y es la única que necesitan la mayoría de los programas.

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

**Qué envías**

| Nombre | Obligatorio | Notas |
|---|---|---|
| `url` | Sí | El enlace, como `https://example.com/page` o simplemente `example.com`. Como máximo 2.048 caracteres. Si el enlace contiene `?`, `&` o `#`, [codifícalo](https://developer.mozilla.org/docs/Glossary/Percent-encoding) primero |

**Qué recibes**

| Estado | Qué pasó | Respuesta |
|---|---|---|
| `200` | El enlace se comprobó | El informe que se describe abajo |
| `400` | Falta el enlace o no es válido | `{"error": "url query param is required"}` o `{"status": "ERROR", "error": "invalid url"}` |
| `422` | El enlace está bien escrito, pero no tiene ningún sitio web que comprobar | `{"status": "ERROR", "error": "could not analyze this URL"}` |
| `429` | Demasiadas solicitudes. Espera un minuto | `{"error": "too many requests", ...}` |

**Cuánto tarda:** hasta 15 segundos. Las comprobaciones que no hayan terminado para entonces se dejan fuera, y el informe [dice cuáles](#análisis-incompletos). Si el enlace lleva a otro sitio web, suma hasta 12 segundos por cada uno, como máximo dos. Pon el límite de tiempo de tu programa en al menos 45 segundos.

**La imagen de la página** no está en el informe. Pídela aparte en [`/api/v1/screenshot`](#utilidades).

### Cómo leer el resultado

La mayoría de los programas solo necesitan la parte llamada `result`:

| Campo | Significado |
|---|---|
| `result.verdict` | `Safe`, `Suspicious` o `Risky` |
| `result.final_score` | De 0 a 100; cuanto más alto, más seguro. Menos de 30 es `Risky`, menos de 65 es `Suspicious`, 65 o más es `Safe` |
| `result.risk_score` / `result.trust_score` | Los dos lados de la puntuación, cada uno de 0 a 100. Consulta [cómo se calcula la puntuación](architecture.md#cómo-se-calcula-la-puntuación) |
| `result.reasons.bad_reasons` | Señales de alerta, en inglés sencillo. `null` si no hay ninguna |
| `result.reasons.good_reasons` | Buenas señales. `null` si no hay ninguna |
| `result.reasons.neutral_reasons` | Otros datos que conviene saber. `null` si no hay ninguno |

El resto del informe contiene los detalles que hay detrás de esos motivos. Puedes ignorarlo, salvo que quieras mostrarlos o tomar tu propia decisión:

| Campo | Qué contiene |
|---|---|
| `url`, `domain` | La URL normalizada que se analizó y su dominio registrable. En un enlace corto, es adonde lleva (ver `short_link`) |
| `redirected_from`, `origin` | Solo aparecen cuando el enlace enviado mandó a los visitantes a otro sitio. `redirected_from` tiene `url` (tal como se envió), `chain` y `target`; el resto del informe describe `target`. `origin` enumera lo que el enlace enviado y las paradas del camino añaden al resultado (`bad_reasons`, `risk`, `confirmed`); eso ya está contado en `result` |
| `short_link` | Solo aparece cuando el enlace enviado era de un servicio de enlaces cortos: `url` (tal como se envió), `chain` (todos los enlaces seguidos), `target` y `resolved`. Cuando `resolved` es `true`, el resto del informe describe `target`; cuando es `false`, no se pudo encontrar el destino y el veredicto como máximo es `Suspicious` |
| `features` | Puesto de popularidad, datos del TLD y estructura de la URL (acortador, IP directa, punycode, longitud, profundidad, subdominios, palabras clave, caracteres parecidos) |
| `infrastructure` | IP resueltas, servidores de nombres, servidores de correo |
| `domain_info` | Datos de registro de RDAP o WHOIS: empresa registradora, fechas de creación y caducidad, antigüedad, DNSSEC. `null` si la consulta falló o el sitio está en una plataforma de alojamiento (`someone.github.io`). Algunos registros (.de, .eu) no publican la fecha de creación: entonces `age_known` es `false` y `age_days` es `null`, y `created` es la fecha cero `0001-01-01T00:00:00Z` |
| `analysis` | Cadena de redirecciones (`chain`, `final_url`, `has_domain_jump`), estado HTTP, HSTS |
| `ssl_info`, `tls_info` | Emisor del certificado, validez, antigüedad, Certificate Transparency, coincidencia del nombre de host |
| `content_data` | Qué contiene la página: formularios (inicio de sesión, pago, datos personales), adónde se envían, iframes ocultos, rastreadores y si la página dice ser una marca a la que no pertenece este dominio (`brand_check`). Además, cuando los hay: `script_redirect` (la página manda a los visitantes a otro lugar con un script o un meta refresh), `provider_block` (una página de aviso o de retirada de un proveedor de alojamiento o de un CDN, por ejemplo el aviso de phishing de Cloudflare), y `content_type`/`file_name` para respuestas que no son páginas web, como las descargas. `null` si no se pudo obtener la página |
| `domain_randomness` | Cuánto parece que el nombre de dominio lo generó una máquina |
| `typosquat_result` | Si el dominio imita a uno conocido (`matched_domain`, `distance`) |
| `threat_feeds` | Coincidencia con las listas de phishing y programas dañinos que guarda el servidor (PhishTank por defecto; URLhaus y OpenPhish cuando se activan): `listed`, `match` (`url` para este enlace exacto, `host` para otra página del mismo host de un solo dueño), `sources` y `checked` (las listas que se cargaron) |
| `safe_browsing`, `web_risk` | El veredicto de Google, cuando ese servicio está configurado: `listed` y `threat_types` (`SOCIAL_ENGINEERING`, `MALWARE`, `UNWANTED_SOFTWARE`, `POTENTIALLY_HARMFUL_APPLICATION`). Se omite si no está configurado. Si muestras el veredicto de Google, sus condiciones exigen la atribución "Advisory provided by Google" |
| `phishing` | La API en vivo de PhishTank. Solo se llama mientras la lista de PhishTank no está cargada, así que normalmente es `null`; `threat_feeds` lleva en su lugar el resultado de PhishTank |
| `performance` | Tiempo total y tiempos de cada comprobación |

### Análisis incompletos

Algunas comprobaciones dependen de otros servidores, como el propio sitio web, y estos pueden ser lentos o no responder. Aun así recibes un resultado, y estos campos te dicen qué falta.

| Campo | Significado |
|---|---|
| `incomplete` | `true` cuando una comprobación que falta podría cambiar el veredicto. Toma el veredicto con cautela y vuelve a analizar más tarde |
| `incomplete_checks` | Nombres de las comprobaciones que no terminaron, por ejemplo `["whois_lookup"]`. Se omite cuando se hizo todo. Puede no estar vacío mientras `incomplete` es `false`: un límite de solicitudes de PhishTank o Google aparece en la lista, pero no hace que el resultado esté incompleto |
| `errors` | Los mensajes de error originales, para depurar. `null` cuando no hubo ninguno |

### Caché

url.vet recuerda un resultado terminado durante 24 horas, así que volver a comprobar el mismo enlace es instantáneo y da la misma respuesta. Los resultados con `incomplete` en `true` no se guardan, así que puedes volver a intentarlos enseguida.

### Ejemplo de respuesta

`https://example.com`, analizado en un servidor local. `domain_info.raw` y `performance.timings` están abreviados aquí.

<details>
<summary>Ver la respuesta completa</summary>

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

## Otros endpoints

La mayoría de estos hacen una sola comprobación y sirven sobre todo para hacer pruebas. [Swagger](#documentación-interactiva-swagger-ui) muestra exactamente qué devuelve cada uno.

Salvo que la descripción diga otra cosa, añade el enlace como `?url=`, igual que arriba.

### Análisis

| Método | Ruta | Descripción |
|---|---|---|
| `GET` | `/api/v1/analyze` | Hace todas las comprobaciones y devuelve el informe completo |
| `POST` | `/api/v1/report` | Informa de un resultado incorrecto. Cuerpo JSON: `url` (obligatorio), `verdict`, `score`, `expected_verdict` (`Safe`/`Suspicious`/`Risky`), `comment` (máximo 1000 caracteres). Se añade como una línea JSON a `REPORTS_FILE` (por defecto `data/reports.jsonl`) |

### El enlace en sí

| Método | Ruta | Descripción |
|---|---|---|
| `GET` | `/api/v1/length` | ¿El enlace es inusualmente largo? |
| `GET` | `/api/v1/depth` | ¿Tiene un número inusual de partes? |
| `GET` | `/api/v1/punycode` | ¿Usa punycode, que puede ocultar un nombre falso? |
| `GET` | `/api/v1/ip/check` | ¿Usa un número (dirección IP) en lugar de un nombre? |
| `GET` | `/api/v1/url-shortener` | ¿Es un enlace corto? |
| `GET` | `/api/v1/trusted-tld` | ¿Tiene una terminación de confianza, como `.gov`? |
| `GET` | `/api/v1/risky-tld` | ¿Tiene una terminación que los estafadores usan mucho? |

### Dominio

| Método | Ruta | Descripción |
|---|---|---|
| `GET` | `/api/v1/ip/resolve` | ¿A qué direcciones IP lleva el dominio? |
| `GET` | `/api/v1/rank` | ¿Qué tan popular es el sitio web? |
| `GET` | `/api/v1/domain-info` | ¿Cuándo se registró el dominio y con qué empresa? |

### Conexión

| Método | Ruta | Descripción |
|---|---|---|
| `GET` | `/api/v1/hsts` | ¿El sitio exige conexiones seguras (HSTS)? |
| `GET` | `/api/v1/redirects` | ¿Adónde lleva el enlace, paso a paso? |
| `GET` | `/api/v1/status-code` | ¿La página carga o muestra un error? |

### Utilidades

| Método | Ruta | Descripción |
|---|---|---|
| `GET` | `/health` | ¿url.vet está en ejecución? |
| `GET` | `/api/v1/health` | Lo mismo, con versión |
| `GET` | `/api/v1/screenshot` | Una imagen de la página, en un archivo PNG. `400` si lleva a una dirección privada, `503` cuando hay demasiadas en curso |
| `GET` | `/metrics` | Cifras para la [supervisión](performance.md#métricas-de-prometheus). `404` salvo que el cliente esté en este host o en una red privada |
| `GET` | `/swagger/*` | La página de Swagger |

### Administración

Estas necesitan la contraseña de administrador. [Establece una](security.md#crear-la-contraseña) primero.

Inicia sesión para obtener un *token*, un pase temporal que dura 24 horas:

```bash
curl -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" -d '{"password":"tu-contraseña"}'
# {"token":"..."}
```

Después, envía el token con cada solicitud, en un encabezado: `Authorization: Bearer <token>`. Sin él, recibes un `401`.

| Método | Ruta | Descripción |
|---|---|---|
| `POST` | `/api/v1/admin/login` | Cuerpo JSON: `password`. Devuelve `token`. `401` si la contraseña es incorrecta, `503` cuando no hay contraseña configurada. Limitado a 5 intentos por minuto por IP |
| `GET` | `/api/v1/admin/stats` | Totales, porcentaje de aciertos de caché, duración media, dominios y veredictos más frecuentes, de los últimos 100 análisis |
| `GET` | `/api/v1/admin/recent` | Los últimos 100 análisis (`scans`), primero los más nuevos |
| `GET` | `/api/v1/admin/errors` | Los últimos 50 errores de comprobaciones (`errors`), primero los más nuevos |
| `GET` | `/api/v1/admin/reports` | Informes de «resultado incorrecto» de los usuarios (`reports`), primero los más nuevos |
| `DELETE` | `/api/v1/admin/reports/{id}` | Borra un informe |
| `GET` | `/api/v1/admin/cache` | Todas las entradas de la caché (`keys`), con su `prefix`, `ttl_seconds` y `value` |
| `DELETE` | `/api/v1/admin/cache/{key}` | Borra una entrada de la caché |
| `DELETE` | `/api/v1/admin/cache` | Borra todas las entradas de la caché |

Las estadísticas, los análisis recientes y los errores se guardan en memoria, así que empiezan vacíos después de un reinicio.

### Listas (para la extensión del navegador)

Un programa puede descargarlas y buscar los enlaces por su cuenta, sin enviarlos a ningún sitio. La [extensión de Chrome](chrome-extension.md) usa la lista de sitios conocidos para saltarse los que no necesita comprobar.

Las dos admiten `ETag`: devuelve el valor como `If-None-Match` y recibirás un breve `304 Not Modified`, salvo que la lista haya cambiado.

| Método | Ruta | Descripción |
|---|---|---|
| `GET` | `/api/v1/lists/threats` | Enlaces conocidos de phishing y programas dañinos (PhishTank, URLhaus; nunca OpenPhish, cuyas condiciones prohíben transmitirlos) como prefijos SHA-256 de 8 bytes ordenados, en base64 en `prefixes`. Cada enlace se convierte en hash en su forma normalizada: sin esquema, host en minúsculas sin `www.`, sin una barra final ni el fragmento, conservando la consulta. Los clientes calculan el hash de un enlace de la misma manera y lo buscan localmente, así que no se envía nada |
| `GET` | `/api/v1/lists/known-sites` | Los 10.000 sitios más populares (`sites`) y los hosts de esos sitios donde cualquiera puede publicar (`user_content`: Google Docs y Sites, GitHub Pages, almacenamiento en la nube…), que los clientes deben seguir comprobando |

---

## Límite de solicitudes

Cada visitante (dirección IP) puede hacer 20 solicitudes por minuto, en toda la API. Cada respuesta te dice cuántas quedan:

```
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 19
X-RateLimit-Reset: <unix timestamp>
```

`Reset` es una marca de tiempo Unix, el número de segundos desde 1970.

Al superar el límite, recibes el estado `429`, y `retry_after` dice cuántos segundos esperar. Si faltan estos encabezados, la caché no está en ejecución y tampoco hay límite.

En tu propio servidor puedes cambiar el límite: consulta [Rendimiento](performance.md#ajustes-que-puedes-cambiar).

---

## Errores

Si algo sale mal, el estado es 400 o superior y la respuesta explica el problema. Algunas respuestas también tienen `"status": "ERROR"`.

```json
{ "error": "description of the problem" }
```

<!-- translated from docs/api.md 394bbe1c3050 -->
