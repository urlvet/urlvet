# Rendimiento

<!-- languages -->

[English](../performance.md) · [中文](../zh/performance.md) · **Español** · [Português (Brasil)](../pt-BR/performance.md) · [日本語](../ja/performance.md) · [Français](../fr/performance.md) · [Русский](../ru/performance.md) · [Deutsch](../de/performance.md) · [한국어](../ko/performance.md) · [Bahasa Indonesia](../id/performance.md) · [Türkçe](../tr/performance.md) · [Tiếng Việt](../vi/performance.md)

<!-- /languages -->

Esta página explica qué tan rápido es url.vet, qué necesita de tu servidor y qué puedes cambiar.

## Cuánto tarda una comprobación

| Situación | Tiempo habitual |
|---|---|
| Alguien comprobó el enlace en las últimas 24 horas | Instantáneo |
| Un sitio web normal | De menos de un segundo a unos pocos segundos |
| Un sitio web lento, o datos de registro lentos | Hasta 15 segundos |
| Un enlace corto | Unos segundos más, para averiguar adónde lleva |
| Un enlace que te envía a otro sitio web | Hasta 12 segundos más por cada sitio, como máximo dos |

Las 21 comprobaciones se hacen a la vez, así que el tiempo total es más o menos el de la más lenta. Normalmente es la consulta del registro del dominio o la carga de la página.

Después de 15 segundos, url.vet deja de esperar. Aun así recibes un resultado, que dice qué comprobaciones faltan.

La imagen de la página se hace por separado, así que nunca retrasa el veredicto.

## Qué necesita tu servidor

| Parte | Memoria que suele usar |
|---|---|
| Chrome (vistas previas de las páginas) | De 300 a 600 MB |
| Backend | De 60 a 170 MB |
| Caché | De 10 a 512 MB. Crece a medida que la gente comprueba enlaces y luego se detiene |
| Sitio web | De 20 a 50 MB |

Un servidor con 2 GB de memoria va holgado. Cuando nadie comprueba enlaces, url.vet casi no usa tiempo de procesador.

**¿Te falta memoria?** Chrome es lo que más usa, y solo para las vistas previas. Si puedes prescindir de ellas, detenlo:

```bash
docker stop urlvet-chrome
```

Las comprobaciones funcionan como antes, pero sin la imagen. El siguiente `make start` lo vuelve a encender.

## Cómo ayuda la caché

url.vet recuerda cada resultado terminado durante 24 horas. Durante una campaña de phishing, mucha gente comprueba el mismo enlace, y solo la primera persona tiene que esperar.

La caché puede usar hasta 512 MB. Cuando está llena, primero se eliminan los resultados que nadie ha pedido últimamente.

## Límite de solicitudes

Cada visitante puede hacer 20 solicitudes por minuto. Después, recibe un mensaje "too many requests" (demasiadas solicitudes) y tiene que esperar. Una comprobación en el sitio web usa dos solicitudes: una para el resultado y otra para la imagen.

Si a todo el mundo le llega al límite al mismo tiempo, consulta [IP del cliente y límite de solicitudes](configuration.md#ip-del-cliente-y-límite-de-solicitudes).

---

## Para desarrolladores

### Ajustes que puedes cambiar

| Para cambiar | Edita |
|---|---|
| Solicitudes por minuto | `RateLimiter(20, time.Minute)` en `server/internal/handler/router.go` |
| Cuánto tiempo se recuerdan los resultados | `server/internal/constants/ttls.go` |
| El límite de memoria de la caché | `maxmemory` en `docker/prod/valkey.conf` |
| Las conexiones a la caché | `CACHE_POOL_SIZE` y `CACHE_MIN_IDLE_CONNS` en `server/.env`. Súbelos si el servidor tiene mucho tráfico |

Después, ejecuta `make start`.

### Métricas de Prometheus

[Prometheus](https://prometheus.io) recoge cifras de los programas para que puedas dibujar gráficas con ellas. Las de url.vet están en `http://localhost:8080/metrics`, que solo se abre desde el mismo servidor o desde una red privada.

| Métrica | Separada por | Qué cuenta |
|---|---|---|
| `urlvet_task_duration_seconds` | `task` | Cuánto tarda cada comprobación |
| `urlvet_task_errors_total` | `task` | Errores en cada comprobación |
| `urlvet_cache_hits_total`, `urlvet_cache_misses_total` | `task` | Con qué frecuencia la caché tenía la respuesta, o no |
| `urlvet_http_requests_total` | `method`, `path`, `status` | Solicitudes |
| `urlvet_http_request_duration_seconds` | `method`, `path` | Cuánto tardan las solicitudes |
| `urlvet_risk_score`, `urlvet_trust_score` | | Cómo se reparten las puntuaciones |

### Encontrar código lento

Go tiene una herramienta integrada que muestra en qué gasta su tiempo un programa. Solo en desarrollo, añade esto a `server/cmd/urlvet/urlvet.go`:

```go
import _ "net/http/pprof"

go http.ListenAndServe("localhost:6060", nil)
```

Después, en otra terminal:

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30    # tiempo de procesador
go tool pprof http://localhost:6060/debug/pprof/heap                  # memoria
```

Ejecuta el backend [sin Docker](setup.md#sin-docker) para esto, porque el puerto 6060 no está abierto en la versión de Docker. Quita el código cuando termines.

<!-- translated from docs/performance.md 0e05372798a1 -->
