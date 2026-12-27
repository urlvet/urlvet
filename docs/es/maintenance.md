# Mantenimiento

<!-- languages -->

[English](../maintenance.md) · [中文](../zh/maintenance.md) · **Español** · [Português (Brasil)](../pt-BR/maintenance.md) · [日本語](../ja/maintenance.md) · [Français](../fr/maintenance.md) · [Русский](../ru/maintenance.md) · [Deutsch](../de/maintenance.md) · [한국어](../ko/maintenance.md) · [Bahasa Indonesia](../id/maintenance.md) · [Türkçe](../tr/maintenance.md) · [Tiếng Việt](../vi/maintenance.md)

<!-- /languages -->

Esta página trata las tareas que mantienen en buen estado tu copia de url.vet: copias de seguridad, actualizaciones, registros y borrado de resultados antiguos.

url.vet se cuida solo casi por completo. Si solo vas a hacer una cosa de esta página, [haz copias de seguridad](#copias-de-seguridad-y-restauración).

| Tarea | Cada cuánto |
|---|---|
| [Hacer una copia de seguridad](#copias-de-seguridad-y-restauración) | Cada semana y antes de actualizaciones grandes |
| [Actualizar url.vet](#actualizaciones) | Cuando sale una versión nueva |
| [Borrar los registros antiguos](#borrar-los-registros-antiguos) | Configúralo una vez y olvídate |
| [Renovar la lista de sitios populares](#lista-de-popularidad-de-dominios) | Cada pocos meses |

Ejecuta los comandos desde la carpeta `urlvet` de tu servidor.

---

## Copias de seguridad y restauración

### Qué guardar en la copia

| Qué | Dónde está | ¿Hay que copiarlo? |
|---|---|---|
| Tus ajustes | `server/.env`, `docker/prod/.env`, `web/website/.env` | **Sí.** Mantén la copia en privado, porque contiene tus contraseñas |
| Informes de los usuarios, registros y listas de amenazas | Un volumen de Docker llamado `prod_backend_data` | **Sí.** Los informes no se pueden recuperar si se pierden |
| Resultados guardados | Un volumen de Docker llamado `prod_valkey_data` | No. Vuelven a medida que la gente comprueba enlaces |

Un *volumen de Docker* es una zona de almacenamiento que Docker administra por ti.

### Hacer una copia de seguridad

Primero, comprueba el nombre del volumen:

```bash
docker volume ls
```

Busca `prod_backend_data`. Si el tuyo es diferente, usa tu nombre en los comandos siguientes. Esto es importante: con un nombre equivocado, Docker no muestra ningún error. Crea un volumen vacío sin avisar y hace la copia de ese.

Después, guarda todo en un solo archivo:

```bash
docker run --rm \
  -v prod_backend_data:/data:ro \
  -v "$PWD":/backup \
  alpine tar czf /backup/urlvet-data-$(date +%Y%m%d).tar.gz -C /data .
```

Esto crea un archivo como `urlvet-data-20260131.tar.gz` en la carpeta en la que estás. Comprueba que no está vacío:

```bash
tar tzf urlvet-data-$(date +%Y%m%d).tar.gz | head
```

Deberías ver nombres como `./feeds/`, y `./reports.jsonl` si alguien ha enviado un informe. Copia el archivo a otra computadora: una copia de seguridad en el mismo servidor no sirve si el servidor se estropea.

### Restaurar una copia de seguridad

Esto sustituye los archivos actuales por los de la copia de seguridad. Cambia `YYYYMMDD` por la fecha de tu copia:

```bash
docker stop urlvet-backend
docker run --rm \
  -v prod_backend_data:/data \
  -v "$PWD":/backup:ro \
  alpine tar xzf /backup/urlvet-data-YYYYMMDD.tar.gz -C /data
docker start urlvet-backend
```

---

## Actualizaciones

```bash
git pull
make start
```

Lee antes [Despliegue: Actualizaciones](deployment.md#6-actualizaciones) para saber qué revisar.

El navegador Chrome que toma las vistas previas de las páginas se actualiza por separado. Actualízalo de vez en cuando, porque las versiones nuevas corrigen problemas de seguridad:

```bash
docker pull chromedp/headless-shell:latest
docker compose -f docker/prod/docker-compose.prod.yml up -d chrome
```

---

## Gestión de la caché

La *caché* es donde url.vet recuerda los resultados recientes, así que comprobar dos veces el mismo enlace es instantáneo. Se vacía sola con el tiempo. Bórrala tú cuando hayas cambiado la forma en que url.vet detecta cosas y quieras ver la diferencia de inmediato.

### La forma fácil

Abre `/admin` en tu sitio web, inicia sesión y ve a la pestaña **Cache** (caché). Puedes borrar un resultado o todos. Borrarlos no tiene riesgo: url.vet simplemente vuelve a comprobar los enlaces.

### Desde la línea de comandos

Para esto necesitas una herramienta pequeña llamada `jq` (`sudo apt install jq`). Primero inicia sesión, con tu propia contraseña de administrador:

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" \
  -d '{"password":"tu-contraseña"}' | jq -r '.token')
```

Después, bórralo todo:

```bash
curl -X DELETE http://localhost:8080/api/v1/admin/cache \
  -H "Authorization: Bearer $TOKEN"
```

O solo el resultado de un enlace:

```bash
curl -X DELETE "http://localhost:8080/api/v1/admin/cache/analyze_result:https://example.com" \
  -H "Authorization: Bearer $TOKEN"
```

### Cuánto tiempo se recuerdan las cosas

| Qué | Cuánto tiempo | Nombre en la caché |
|---|---|---|
| Resultado terminado | 24 horas | `analyze_result:` |
| Registro del dominio (antigüedad, registrador) | 24 horas | `whois_lookup:` |
| Certificado de seguridad | 24 horas | `tls_combined:` |
| Puesto de popularidad | 24 horas | `domain_rank:` |
| Contenido de la página | 3 horas | `content_check:` |
| Redirecciones y estado de la página | 3 horas | `http_combined:` |
| Registros DNS | 3 horas | `dns_validity:` |
| Direcciones IP | 3 horas | `ip_resolution:` |
| Respuesta de PhishTank (solo se le pregunta mientras su lista no está cargada) | 3 horas | `phishtank:` |
| Google Safe Browsing | 1 hora | `safe_browsing:` |
| Google Web Risk | 1 hora | `webrisk:` |

Los desarrolladores pueden cambiar estos tiempos en `server/internal/constants/ttls.go`.

### Mirar dentro de la caché

Para desarrolladores. Esto abre la línea de comandos propia de la caché:

```bash
docker exec -it urlvet-valkey redis-cli
```

```
SCAN 0 MATCH analyze_result:* COUNT 100      busca resultados guardados
TTL "analyze_result:https://example.com"     segundos que faltan para que se olvide
DEL "analyze_result:https://example.com"     lo borra
INFO memory                                  cuánta memoria se usa
```

---

## Gestión de los registros

Los registros (*logs*) son los mensajes que escribe url.vet mientras funciona. Te ayudan a averiguar qué salió mal. No incluyen direcciones IP ni enlaces completos, para proteger la privacidad de las personas.

### Ver los registros

```bash
make logs          # pulsa Ctrl+C para salir
```

### Archivos de registro

Si `server/.env` contiene `LOG_DIR=data/logs`, url.vet también guarda un archivo de registro por día. Para leer el de hoy:

```bash
docker exec urlvet-backend sh -c 'cat data/logs/$(date -u +%Y-%m/%d).log'
```

Para copiarlos todos a la carpeta en la que estás:

```bash
docker cp urlvet-backend:/app/data/logs ./urlvet-logs
```

En un servidor, usa exactamente `data/logs`. Los archivos guardados en cualquier otro lugar se pierden en la siguiente actualización. La versión de desarrollo puede usar `LOG_DIR=logs`, que los guarda en `server/logs/`.

### Borrar los registros antiguos

url.vet nunca borra sus archivos de registro, así que poco a poco llenan el disco. Esto borra los archivos de más de 30 días:

```bash
docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Para hacerlo todas las noches a las 3:00, ejecuta `crontab -e` y añade esta línea al final:

```cron
0 3 * * * docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Docker guarda su propia copia de los mensajes, que también crece. Puedes limitarla con los [ajustes de registro de Docker](https://docs.docker.com/engine/logging/configure/).

---

## ¿Funciona todo?

```bash
# ¿Responde el backend? Deberías ver {"status":"ok"}
curl http://localhost:8080/health

# ¿Están en ejecución las cuatro partes?
docker compose -f docker/prod/docker-compose.prod.yml ps

# ¿Cuánta memoria y cuánto tiempo de procesador están usando?
docker stats --no-stream
```

---

## Actualizar los archivos de datos

Parte de lo que decide url.vet viene de comparar enlaces con listas.

### Listas de amenazas

Son listas de enlaces conocidos de phishing y malware. **Se actualizan solas**, así que no tienes que hacer nada. Para ver cuándo ocurrió por última vez:

```bash
docker logs urlvet-backend 2>&1 | grep "threat feed"
```

Si una descarga falla, url.vet sigue usando la última copia y lo intenta de nuevo a los 30 minutos. Para forzar una descarga nueva, borra el archivo de la lista y reinicia, por ejemplo para URLhaus:

```bash
docker exec urlvet-backend rm data/feeds/urlhaus.txt
docker restart urlvet-backend
```

No hagas esto repetidamente con PhishTank. Sin una clave, solo permite unas pocas descargas al día.

### Lista de popularidad de dominios

Es una lista del millón de sitios web más populares, de [Tranco](https://tranco-list.eu). Es menos probable que un sitio popular sea phishing. Para obtener la lista más reciente:

```bash
make update-ranks
make start-b
```

El primer comando descarga y comprueba la lista. El segundo reconstruye el backend con ella. Los puestos antiguos pueden seguir en la caché hasta un día.

### Lista de marcas

Esta sección y la siguiente son para desarrolladores.

La lista de marcas ayuda a url.vet a detectar páginas que se hacen pasar por una empresa conocida. Tiene más de 500 marcas y está en `server/internal/constants/brands.go`. Después de cambiarla, reconstruye con `make start-b`; la versión de desarrollo se recarga sola.

Cada marca puede tener:

- `TitleKeywords`: frases que significan que una página afirma ser la marca, aparezcan donde aparezcan ("paypal", "banco santander", "vodafone login")
- `Names`: nombres cortos que también usan los sitios comunes ("vodafone", "amazon"). Solo cuentan en páginas que piden iniciar sesión o pagar, o en alojamiento gratuito. Si el nombre de una marca es también una palabra cotidiana, un lugar o un tipo de producto, ponlo aquí y no en `TitleKeywords`
- `OfficialDomains`: los dominios principales de la marca, incluidos los de cada país. Si falta uno, el sitio real parece una falsificación. url.vet también busca estos nombres dentro de otros dominios, así que incluye solo dominios cuyo nombre *sea* la marca
- `AlsoOfficial`: los otros dominios de la marca, como `research.google`, de Google. Cuentan como propios de la marca, pero url.vet no busca sus nombres en otros sitios. Pon aquí un dominio si su nombre es una palabra común, como "research"
- `Platforms`: lugares donde la marca permite publicar a cualquiera, como `blogspot.com`, de Google. Una página ahí no cuenta como propia de la marca
- `ExactTitles`: títulos de página completos que pertenecen a la página de inicio de sesión de la marca, pero que son demasiado generales para buscarlos como parte de un título más largo ("Sign in to your account" es el de Microsoft)
- `TitlePatterns`: expresiones regulares, para títulos con una forma reconocible ("<nombre> :: Steam Profile")
- `OwnNames`: para grupos cuyos miembros tienen sus propios dominios, como `sparkasse-hannover.de`

Los cambios en las marcas se aplican también al contenido de páginas ya guardado, pero un resultado terminado sigue igual hasta 24 horas, a menos que lo borres.

La búsqueda de nombres mal escritos (typosquatting) usa, en cambio, los 5000 sitios más populares de la lista de popularidad.

### Listas de alojamiento, acortadores y sitios de subida de archivos

También en `server/internal/constants/`:

- `trusted_hosting_platforms.go` y `customer_site_hosts.go` — servicios cuyos subdominios pertenecen a sus clientes. El sitio de un cliente no hereda la popularidad ni la antigüedad del proveedor. Añade aquí un proveedor cuando no esté en la Public Suffix List; `ProviderSubdomains` mantiene como propios del proveedor sus subdominios (`account.squarespace.com`). `IPHostnameServices` (también en `customer_site_hosts.go`) son nombres que representan una dirección IP (`1-2-3-4.sslip.io`, `cprapid.com` de cPanel), y se puntúan como una IP directa
- `provider_service_hosts.go` — los endpoints propios de un proveedor en esos sufijos
- `user_upload_hosts.go` — lugares donde cualquiera puede subir archivos
- `url_shorteners.go` — servicios de enlaces cortos; `ShortLinkPaths` para sitios donde solo algunas rutas redirigen (seguimiento de clics en correos, códigos QR de Flowcode); `UserPageHosts` para servicios que dan a cada usuario una página dentro de una ruta (`linktr.ee/someone`), que no hereda la popularidad del servicio

Para encontrar proveedores que falten en estas listas, compara una lista de phishing con la lista del millón de sitios más populares y busca dominios con puesto en ella que tengan muchos subdominios diferentes, o muchas rutas cortas y aleatorias, en la lista de phishing.

<!-- translated from docs/maintenance.md 4b1fcdfd6f2e -->
