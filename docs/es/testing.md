# Pruebas

<!-- languages -->

[English](../testing.md) · [中文](../zh/testing.md) · **Español** · [Português (Brasil)](../pt-BR/testing.md) · [日本語](../ja/testing.md) · [Français](../fr/testing.md) · [Русский](../ru/testing.md) · [Deutsch](../de/testing.md) · [한국어](../ko/testing.md) · [Bahasa Indonesia](../id/testing.md) · [Türkçe](../tr/testing.md) · [Tiếng Việt](../vi/testing.md)

<!-- /languages -->

Las pruebas son pequeños programas que comprueban que url.vet sigue funcionando después de que alguien cambie el código. Esta página es para quienes lo cambian. Explica cómo ejecutar las pruebas y cómo añadir las tuyas.

## Ejecutar todas las pruebas

Primero, instala lo que necesitan las pruebas del sitio web y de la extensión. Solo hay que hacerlo una vez:

```bash
cd web/website && npm install && cd ../..
cd web/chrome-extension && npm install && cd ../..
```

Después, desde la carpeta principal `urlvet`:

```bash
make ci
```

Esto ordena el formato del código, busca errores comunes y ejecuta las pruebas. Tarda aproximadamente un minuto. Si algo va mal, se detiene y muestra el problema cerca del final de la salida.

El mismo comando se ejecuta solo cada vez que haces un commit, así que los problemas se detectan pronto.

## Ejecutar solo algunas pruebas

| Comando | Qué prueba |
|---|---|
| `make test` | El backend |
| `make test-frontend` | El sitio web |
| `make test-extension` | La extensión de Chrome |
| `make test-extension-e2e` | La extensión en un navegador real. Ejecuta `make dev-up` primero |
| `make check-docs` | Los enlaces de la documentación y que todos los idiomas estén completos |

En el backend, puedes afinar aún más:

```bash
cd server

go test ./internal/analyzer/                               # una carpeta
go test ./internal/analyzer/ -run TestGenerateResult -v    # pruebas con este nombre
go test -race ./...                                        # busca también errores de sincronización
```

Para ver a qué líneas de código llegan las pruebas:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Añadir una prueba para una regla de detección

Cada regla nueva necesita una prueba, para que un cambio posterior no pueda romperla sin que nadie lo note.

1. **Usa un ejemplo real.** Indica el enlace o el patrón que hizo necesaria la regla.
2. **Añade también un sitio honesto.** Elige uno que se parezca, pero que *no* deba marcarse. Llamar peligroso a un sitio real es peor que pasar por alto uno sospechoso.
3. **Ponla en el archivo correcto:**
   - `server/internal/analyzer/feed_fixes_test.go` o `reports_test.go`, si la regla cambia el veredicto
   - `server/internal/service/checks/feed_fixes_test.go`, si encuentra algo en una página o en un enlace

Las pruebas que ya hay en esos archivos son buenos ejemplos para copiar.

## Añadir otras pruebas

| Qué cambiaste | Dónde va la prueba |
|---|---|
| La puntuación | Un caso nuevo en `TestGenerateResult_Verdict`, en `server/internal/analyzer/result_test.go`. Consulta [cómo funciona la puntuación](architecture.md#fórmula-de-la-puntuación) |
| Una dirección de la API | `server/internal/handler/handler_test.go` |
| El sitio web | Un archivo que termine en `.test.ts`, junto al código |
| La extensión | `web/chrome-extension/test/` |

Dos cosas que quizá te sorprendan:

- url.vet acepta `example.com` sin `https://` y se lo añade. Solo rechaza los enlaces que no tienen sentido, como `http://` sin nada detrás.
- La parte que va después de `#` en un enlace se conserva, porque algunos enlaces esconden ahí su destino.

## Qué cubren las pruebas

**Backend** (en `server/internal/`)

| Carpeta | Qué se prueba |
|---|---|
| `analyzer` | Puntuaciones, veredictos, falsas alarmas, redirecciones, límites de tiempo y problemas encontrados con enlaces reales |
| `handler` | Cada dirección de la API, las direcciones IP de los visitantes, los informes y quién puede ver las métricas |
| `handler/middleware`, `logger` | Que las direcciones IP y las partes privadas de los enlaces no lleguen a los registros |
| `service/checks` | La lectura de enlaces y páginas, los enlaces cortos, los nombres de marcas y el rechazo de direcciones privadas |
| `service/screenshot` | Que Chrome no pueda llegar a direcciones privadas y que las imágenes antiguas se borren |
| `service/threatfeeds` | La lectura de las listas de enlaces maliciosos y las coincidencias con ellas |
| `service/typosquat` | Nombres parecidos |
| `service/domaininfo`, `service/rank` | Antigüedad y popularidad del dominio |

**Sitio web** (en `web/website/src/`): encontrar enlaces en un mensaje pegado, las notas que se muestran con un resultado, las preguntas frecuentes y los encabezados de seguridad.

**Extensión** (en `web/chrome-extension/`): la lista de sitios conocidos, cómo se muestran los resultados y una ejecución completa en un navegador real.

## Probar el analizador con enlaces de phishing reales

Para saber qué tan bien funcionan las reglas propias de url.vet, desactiva las listas de enlaces maliciosos conocidos. Si no, las listas dan la respuesta. Pon esto en `server/.env` y luego ejecuta `make dev-restart`:

```
THREAT_LOOKUPS=0
```

Quítalo y vuelve a reiniciar cuando termines, o url.vet seguirá ignorando las listas.

<!-- translated from docs/testing.md 8daedca90062 -->
