# Seguridad

<!-- languages -->

[English](../security.md) · [中文](../zh/security.md) · **Español** · [Português (Brasil)](../pt-BR/security.md) · [日本語](../ja/security.md) · [Français](../fr/security.md) · [Русский](../ru/security.md) · [Deutsch](../de/security.md) · [한국어](../ko/security.md) · [Bahasa Indonesia](../id/security.md) · [Türkçe](../tr/security.md) · [Tiếng Việt](../vi/security.md)

<!-- /languages -->

Esta página trata dos temas: cómo establecer la contraseña de administrador y cómo url.vet impide que los enlaces peligrosos dañen tu servidor.

¿Encontraste un problema de seguridad? Por favor, [infórmanos en privado](security-policy.md).

## Acceso de administrador

La página de administración (`/admin` en tu sitio web) muestra las comprobaciones recientes, los errores y los informes de los usuarios. Está protegida por una sola contraseña, que eliges tú.

url.vet nunca guarda la contraseña en sí. Guarda un *hash*: una versión codificada que sirve para comprobar una contraseña, pero que no se puede volver a convertir en ella. Si alguien ve el hash, sigue sin tener tu contraseña.

### Crear la contraseña

**Paso 1: Convierte tu contraseña en un hash**

Elige una contraseña larga; cuatro o más palabras al azar funcionan bien. Después, elige una de estas dos formas. Ambas te dan el mismo tipo de hash.

| | Ideal para |
|---|---|
| [Opción A: un sitio web](#opción-a-usar-un-sitio-web) | La forma más fácil. Sin comandos |
| [Opción B: la terminal](#opción-b-usar-la-terminal) | La forma más privada. Tu contraseña nunca sale de tu computadora. Para Mac, Linux y WSL |

#### Opción A: usar un sitio web

> **Usa una contraseña nueva que no uses en ningún otro lugar.** La estás escribiendo en un sitio web que no administra url.vet. Para un servidor público, recomendamos la opción B.

1. Abre [argon2.online](https://argon2.online).
2. Rellena el formulario:

   | Campo | Qué escribir |
   |---|---|
   | Plain Text Input (texto original) | Tu contraseña |
   | Salt (sal) | Unas 16 letras y números al azar. No hace falta que los recuerdes |
   | Parallelism Factor (paralelismo) | `4` |
   | Memory Cost (uso de memoria) | `65536` |
   | Iterations (iteraciones) | `3` |
   | Hash Length (longitud del hash) | `32` |

3. Si puedes elegir un tipo, elige **Argon2id**.
4. Genera el hash y copia el **Encoded Form** (la forma codificada). Tiene que empezar por `$argon2id$`. Si empieza por `$argon2i$` o `$argon2d$`, cambia el tipo a Argon2id e inténtalo de nuevo.

Ahora ve al Paso 2.

#### Opción B: usar la terminal

Ejecuta estos comandos de uno en uno:

```bash
read -rs PW
```

Escribe tu contraseña y pulsa Enter. No aparece nada en la pantalla mientras escribes. Es normal.

```bash
printf %s "$PW" | docker run --rm -i alpine sh -c \
  'apk add -q argon2 && argon2 "$(head -c 16 /dev/urandom | base64)" -id -t 3 -m 16 -p 4 -l 32 -e'
```

Esto muestra el hash, una línea larga que empieza por `$argon2id$`. Cópiala entera. Después, haz que la terminal olvide tu contraseña:

```bash
unset PW
```

**Paso 2: Guarda el hash**

Abre `server/.env`, busca `ADMIN_PASSWORD_HASH` y pega el hash entre las comillas simples:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Conserva las comillas simples. Sin ellas, se pierde parte del hash y tu contraseña no funcionará.

**Paso 3: Comprueba que tienes una clave secreta para firmar**

En el mismo archivo, `ADMIN_JWT_SECRET` debe tener un valor. Si seguiste la [guía de instalación](setup.md#paso-3-añade-dos-claves-secretas), ya lo tiene. Si no, ejecuta `openssl rand -hex 32` y pega el resultado después del `=`.

url.vet usa esta clave secreta para reconocerte después de que inicies sesión. Si la cambias más adelante, se cierra la sesión de todo el mundo.

**Paso 4: Reinicia con los ajustes nuevos**

```bash
make start
```

En Windows, usa el [comando para Windows](setup.md#ejecútalo-en-windows). Para la versión de desarrollo, usa `make dev-restart`.

### Iniciar sesión

Abre `/admin` en tu sitio web y escribe tu contraseña. La sesión dura 24 horas, o hasta que cierres la pestaña.

Después de 5 intentos en un minuto, tienes que esperar a que termine ese minuto. Esto frena a quien intente adivinar tu contraseña, pero no lo detiene, así que una contraseña larga sigue siendo importante.

## Protección contra SSRF

**El peligro.** url.vet abre enlaces que le envían desconocidos. Alguien podría enviar un enlace que apunte *dentro* de tu red, por ejemplo a la página de ajustes de tu router, e intentar que url.vet le muestre algo privado. Este truco se llama *server-side request forgery* (falsificación de solicitudes del lado del servidor), o SSRF.

**La protección.** url.vet solo se conecta a direcciones de la internet pública. Hay tres capas:

1. **Se comprueba cada conexión.** Antes de conectarse a cualquier lugar, el backend consulta la dirección y se niega si es privada. Después se conecta exactamente a la dirección que comprobó, así que nadie puede cambiarla entre un paso y otro.
2. **Chrome también se comprueba.** Las vistas previas de las páginas las toma un navegador Chrome real, y una página puede intentar cargar otras direcciones después de abrirse. Todo el tráfico de Chrome pasa por un filtro en el backend que aplica la misma regla.
3. **Chrome está encerrado.** Se ejecuta en su propia red privada de Docker, sin ninguna forma de llegar a internet, a la caché ni a tus otros servicios, salvo a través de ese filtro.

## Protección del sitio web

El sitio web da a los navegadores dos reglas adicionales:

- **Otros sitios web no pueden mostrar url.vet dentro de sus propias páginas.** De lo contrario, alguien podría esconder la página de administración debajo de una página suya y engañarte para que hagas clic en ella.
- **Solo se pueden ejecutar los scripts del propio sitio web.** Si alguien lograra colar código en una página, el navegador se negaría a ejecutarlo.

## Para desarrolladores

- La comprobación es `SafeDialContext`, en `server/internal/service/checks/safedial.go`. El código nuevo que se conecte a una dirección tomada de un enlace, o de la respuesta de otro servidor, debe usar `SafeDialContext` o `NewSafeHTTPClient`.
- El filtro de Chrome está en `server/internal/service/screenshot/proxy.go`. Elige un puerto libre y solo acepta conexiones de Chrome.
- Si ejecutas Chrome por tu cuenta, inícialo con `--force-webrtc-ip-handling-policy=disable_non_proxied_udp`, que impide que un tipo de tráfico (WebRTC) esquive el filtro.
- `CHROME_URL` debe apuntar directamente a Chrome, no a través de NAT ni de un balanceador de carga, porque Chrome tiene que poder conectarse de vuelta al backend. Si no puede, las vistas previas fallan. Nunca recurren a una conexión sin filtrar.
- Los encabezados de seguridad del sitio web están en `web/website/src/hooks.server.ts` y, para Docker, en `docker/prod/Caddyfile`. Mantén los dos iguales. La regla de los scripts (CSP) está en `web/website/vite.config.ts`. Si alguna vez el sitio web necesita un script de otro lugar, añade ahí su dirección.

<!-- translated from docs/security.md da409a38b55e -->
