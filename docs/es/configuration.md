# Configuración

<!-- languages -->

[English](../configuration.md) · [中文](../zh/configuration.md) · **Español** · [Português (Brasil)](../pt-BR/configuration.md) · [日本語](../ja/configuration.md) · [Français](../fr/configuration.md) · [Русский](../ru/configuration.md) · [Deutsch](../de/configuration.md) · [한국어](../ko/configuration.md) · [Bahasa Indonesia](../id/configuration.md) · [Türkçe](../tr/configuration.md) · [Tiếng Việt](../vi/configuration.md)

<!-- /languages -->

Esta página enumera todos los ajustes que puedes cambiar. La mayoría de la gente solo necesita unos pocos: empieza por [los ajustes más importantes](#los-ajustes-más-importantes) y deja el resto como está.

## Cómo funcionan los ajustes

Los ajustes se guardan en pequeños archivos de texto llamados `.env`. Cada línea tiene un nombre, un signo igual y un valor, sin espacios alrededor del `=`:

```
PORT=8080
```

Hay tres archivos:

| Archivo | Para qué sirve | Créalo copiando |
|---|---|---|
| `server/.env` | El backend, que hace las comprobaciones | `server/.env.example` |
| `docker/prod/.env` | La contraseña de la caché | `docker/prod/.env.sample` |
| `web/website/.env` | El sitio web | `web/website/.env.sample` |

La versión de desarrollo usa `docker/dev/.env` en lugar de `docker/prod/.env`.

**Después de cambiar un ajuste, ejecuta `make start`.** Los ajustes se copian cuando se construye url.vet, así que no basta con reiniciar. Para la versión de desarrollo, ejecuta `make dev-restart`.

Estos archivos contienen claves secretas. No los compartas ni los subas a ningún sitio.

## Los ajustes más importantes

| Ajuste | Archivo | Cuándo lo necesitas |
|---|---|---|
| `ADMIN_JWT_SECRET` | `server/.env` | Siempre. El backend no arranca sin él |
| `CACHE_PASSWORD` | `docker/prod/.env` | Siempre |
| `ADMIN_PASSWORD_HASH` | `server/.env` | Para usar la página de administración |
| `CORS_ALLOWED_ORIGINS` | `server/.env` | Cuando otras personas usan tu copia por internet |
| `PUBLIC_BASE_URL` | `web/website/.env` | Cuando otras personas usan tu copia por internet |

Para crear una clave secreta aleatoria, ejecuta `openssl rand -hex 32`.

## Backend (`server/.env`)

### General

| Ajuste | Si lo dejas vacío | Qué hace |
|---|---|---|
| `ENV` | Funciona en modo normal | `DEV` muestra registros más detallados y en color, y añade una página de prueba para desarrolladores. Usa `PROD` en un servidor real |
| `PORT` | `8080` | El puerto en el que escucha el backend. Docker lo configura por ti |
| `CORS_ALLOWED_ORIGINS` | Se permite cualquier sitio web | Qué sitios web pueden usar tu backend. Escribe la dirección completa de tu sitio web, por ejemplo `https://yourdomain.com`, sin `/` al final. Separa varias con comas. Si tu propio sitio web no está en la lista, sus comprobaciones fallan |
| `CHROME_URL` | Usa el Chrome de la misma computadora | Dónde encontrar el Chrome que toma las vistas previas de las páginas. Docker lo configura por ti |
| `REPORTS_FILE` | `data/reports.jsonl` | Dónde guardar los informes de «este resultado es incorrecto» que envía la gente |

### Página de administración

| Ajuste | Si lo dejas vacío | Qué hace |
|---|---|---|
| `ADMIN_JWT_SECRET` | **El backend no arranca** | Una clave secreta aleatoria que mantiene segura la sesión de los administradores |
| `ADMIN_PASSWORD_HASH` | Nadie puede iniciar sesión | Una versión codificada de la contraseña de administrador. Consulta [cómo crearla](security.md#crear-la-contraseña). Conserva las comillas simples que la rodean |

### Registros

| Ajuste | Si lo dejas vacío | Qué hace |
|---|---|---|
| `LOG_DIR` | No se guardan archivos de registro | La carpeta de los archivos de registro, un archivo por día. En un servidor, usa `data/logs`: los archivos que estén en cualquier otro lugar se pierden en la siguiente actualización |
| `LOG_TIMEZONE` | `UTC` | La zona horaria de las horas de los registros, por ejemplo `Asia/Kolkata` o `America/New_York` |

### Caché

La caché recuerda los resultados recientes, así que volver a comprobar el mismo enlace es instantáneo. Funciona con un programa llamado Valkey, que trabaja igual que Redis.

Con Docker puedes ignorar estos ajustes. Docker configura los dos primeros por su cuenta, con la contraseña de `docker/prod/.env`.

| Ajuste | Si lo dejas vacío | Qué hace |
|---|---|---|
| `CACHE_ADDR` | `urlvet-valkey-dev:6379` | Dónde está la caché. Sin Docker, usa `localhost:6379` |
| `CACHE_PASSWORD` | Sin contraseña | La contraseña de la caché |
| `CACHE_DB` | `0` | Qué número de base de datos usar |
| `CACHE_POOL_SIZE` | `50` | Cuántas conexiones con la caché pueden estar abiertas a la vez |
| `CACHE_MIN_IDLE_CONNS` | `10` | Cuántas conexiones mantener listas |

### IP del cliente y límite de solicitudes

Para evitar abusos, cada visitante puede hacer 20 solicitudes por minuto. url.vet distingue a los visitantes por su dirección IP, el número que identifica una conexión en internet.

**La mayoría de la gente no tiene que cambiar nada aquí.** Busca tu situación:

| Tu situación | Qué hacer |
|---|---|
| Usas url.vet solo en tu propia computadora | Nada |
| Caddy, nginx o Traefik en el mismo servidor | Nada. Para nginx, copia los ajustes de [Despliegue](deployment.md#4-alternativa-con-nginx) |
| Cloudflare delante de Caddy o nginx | Aquí nada, pero [cambia los ajustes de tu proxy](deployment.md#detrás-de-cloudflare) |
| Un proxy en otra máquina | Nada si tiene una dirección privada. Si no, `TRUSTED_PROXIES=<su dirección>` |
| Cloudflare se conecta directamente al backend | `TRUSTED_PLATFORM=cloudflare`, y [configura un firewall](deployment.md#5-firewall) |
| Fly.io o Google App Engine | `TRUSTED_PLATFORM=flyio` o `TRUSTED_PLATFORM=google-app-engine` |
| Sin ningún proxy | Nada, o `TRUSTED_PROXIES=none` si quieres ser estricto |

**¿Qué es un proxy?** Un programa como Caddy o nginx que se coloca delante de url.vet y le pasa los visitantes.

**Por qué existe este ajuste.** Detrás de un proxy, todos los visitantes parecen venir de la dirección del proxy. Por eso, el proxy añade a cada solicitud una nota (un encabezado llamado `X-Forwarded-For` o `X-Real-IP`) con la dirección real del visitante. Pero cualquiera puede escribir una nota falsa y fingir que es un visitante nuevo cada vez. Así que url.vet solo cree las notas de los proxies en los que confía.

| Ajuste | Si lo dejas vacío | Qué hace |
|---|---|---|
| `TRUSTED_PROXIES` | Confía en esta computadora y en las redes privadas | En qué proxies confiar: direcciones IP o rangos, separados por comas. `none` no cree a nadie. `all` cree a todo el mundo, lo que permite que cualquiera se salte el límite |
| `TRUSTED_PLATFORM` | No se usa | Para un servicio como Cloudflare que se conecta *directamente* al backend: `cloudflare`, `flyio`, `google-app-engine` o el nombre de un encabezado |

Conviene saber:

- **Si todo el mundo llega al límite al mismo tiempo**, el backend está viendo la dirección de tu proxy en lugar de la de tus visitantes. También escribe un aviso en los registros. Añade tu proxy a `TRUSTED_PROXIES`.
- **`TRUSTED_PROXIES` sustituye la lista normal** en lugar de ampliarla, así que incluye todos los proxies que uses.
- **Si usas `TRUSTED_PLATFORM`, asegúrate de que solo esa plataforma pueda llegar al backend**, por ejemplo con un firewall que permita únicamente sus rangos de IP. De lo contrario, cualquiera que se conecte directamente puede falsificar su dirección. En un servidor alquilado, usa [el firewall de tu proveedor](deployment.md#5-firewall), porque Docker esquiva el que viene incluido en Linux (UFW).
- **Si hay un proxy en tu servidor entre la plataforma y url.vet**, no uses `TRUSTED_PLATFORM`. Cambia mejor los ajustes del proxy.
- **Las redes privadas incluyen la red de tu casa u oficina.** Alguien conectado a ella podría falsificar su dirección. Si eso te preocupa, pon en `TRUSTED_PROXIES` solo la dirección de tu proxy.

<details>
<summary>Detalles técnicos</summary>

Las direcciones en las que se confía de forma predeterminada son `127.0.0.0/8`, `::1`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` y `fc00::/7`. Un proxy que se ejecuta en la máquina donde está Docker se conecta desde la puerta de enlace de Docker (`172.17.0.1` o similar), así que está incluido.

`X-Forwarded-For` se lee de derecha a izquierda. El backend se salta las direcciones de confianza y usa la primera en la que no confía, así que nunca llega a lo que un visitante haya añadido al principio. Al arrancar, el backend escribe en los registros en qué direcciones confía.

</details>

### Listas de amenazas (también en `server/.env`)

Las listas de amenazas contienen enlaces que ya se han denunciado como phishing o malware. url.vet las descarga y compara cada enlace con ellas. También puede consultar a Google.

PhishTank funciona sin configurar nada. Las demás son opcionales, y **cada una tiene sus propias reglas sobre quién puede usarla**, así que revisa primero esa columna.

| Fuente | Ajuste | Precio | Quién puede usarla |
|---|---|---|---|
| [PhishTank](https://phishtank.org) | `FEED_PHISHTANK`. Ya está activada; `0` la desactiva | Gratis, sin cuenta | Cualquiera, incluidas las empresas |
| [URLhaus](https://auth.abuse.ch) | `URLHAUS_AUTH_KEY`. Añade tu clave para activarla | Clave gratuita, sin tarjeta | Uso sin ánimo de lucro. Las empresas necesitan una suscripción a Spamhaus |
| Google Safe Browsing | `SAFE_BROWSING_API_KEY`. Añade tu clave para activarla | Gratis, sin tarjeta | Solo uso no comercial |
| Google Web Risk | `WEBRISK_API_KEY`. Añade tu clave para activarla | Necesita una cuenta de facturación. 100 000 comprobaciones al mes son gratis; después, 0.50 USD por cada 1000 | Cualquiera, incluidas las empresas |
| OpenPhish | `FEED_OPENPHISH`. `1` la activa | Gratis | Solo investigación personal o académica. Usarla para proteger a clientes requiere su permiso por escrito |

**¿Y la privacidad?** Las listas de PhishTank, URLhaus y OpenPhish se descargan, así que nadie se entera de qué enlaces compruebas. Safe Browsing solo recibe un fragmento corto y codificado de cada enlace, demasiado pequeño para saber qué enlace era. **Web Risk recibe el enlace completo.** A PhishTank solo se le pregunta directamente por un enlace mientras su lista todavía no se ha cargado.

Más ajustes:

| Ajuste | Si lo dejas vacío | Qué hace |
|---|---|---|
| `PHISHTANK_API_KEY` | La lista se actualiza cada 6 horas | Actualiza la lista cada hora. PhishTank no acepta cuentas nuevas por el momento |
| `PHISHTANK_USER_AGENT` | Se usa un nombre general | Cómo se presenta url.vet. PhishTank pide `phishtank/<tu nombre de usuario>` |
| `FEEDS_DIR` | `data/feeds` | Dónde se guardan las listas descargadas |
| `THREAT_LOOKUPS` | Todo lo anterior funciona con normalidad | `0` desactiva todas las listas y todas las consultas a Google, para probar la detección propia de url.vet |

Si usas url.vet con una licencia comercial, también tienes que cumplir las reglas propias de cada fuente.

## Docker Compose (`docker/prod/.env`)

| Ajuste | Qué hace |
|---|---|
| `CACHE_PASSWORD` | La contraseña de la caché. Docker se la da tanto a la caché como al backend, así que este es el único lugar donde hay que ponerla |

La versión de desarrollo lee el mismo ajuste de `docker/dev/.env`.

## Sitio web (`web/website/.env`)

| Ajuste | Si lo dejas vacío | Qué hace |
|---|---|---|
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | La dirección de tu backend, que termina en `/api/v1`, por ejemplo `https://api.yourdomain.com/api/v1`. La usan los navegadores de tus visitantes, así que tiene que funcionar desde internet |

Todos los visitantes pueden ver los ajustes que empiezan por `PUBLIC_`, así que nunca pongas una clave secreta en uno de ellos.

<!-- translated from docs/configuration.md eb1be69c6ed3 -->
