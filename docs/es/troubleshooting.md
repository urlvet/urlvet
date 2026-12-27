# Solución de problemas

<!-- languages -->

[English](../troubleshooting.md) · [中文](../zh/troubleshooting.md) · **Español** · [Português (Brasil)](../pt-BR/troubleshooting.md) · [日本語](../ja/troubleshooting.md) · [Français](../fr/troubleshooting.md) · [Русский](../ru/troubleshooting.md) · [Deutsch](../de/troubleshooting.md) · [한국어](../ko/troubleshooting.md) · [Bahasa Indonesia](../id/troubleshooting.md) · [Türkçe](../tr/troubleshooting.md) · [Tiếng Việt](../vi/troubleshooting.md)

<!-- /languages -->

Busca tu problema en la lista y sigue los pasos. Cada título es lo que ves en la pantalla.

**¿No sabes qué falla?** Mira los registros (*logs*), los mensajes que escribe url.vet mientras funciona. Las últimas líneas suelen indicar el problema.

```bash
make logs        # pulsa Ctrl+C para salir
```

Para la versión de desarrollo, usa `make dev-logs`.

## url.vet no arranca

### `"/app/.env": not found`

**Por qué:** falta tu archivo de ajustes.

**Solución:** créalo y luego añade tus claves secretas como se describe en [Instalación, paso 3](setup.md#paso-3-añade-dos-claves-secretas).

```bash
cp server/.env.example server/.env
```

### `ADMIN_JWT_SECRET is not set`

**Por qué:** una clave secreta obligatoria está vacía, así que el backend se detiene y lo vuelve a intentar una y otra vez.

**Solución:** ejecuta `openssl rand -hex 32`, pega el resultado después de `ADMIN_JWT_SECRET=` en `server/.env` y ejecuta `make start`.

### `permission denied` al conectar con Docker

**Por qué:** en Linux, solo ciertos usuarios pueden usar Docker.

**Solución:** añádete a ese grupo, cierra la sesión y vuelve a iniciarla. Hazlo solo con personas de confianza, porque da control total de la computadora:

```bash
sudo usermod -aG docker $USER
```

### `Cannot connect to the Docker daemon`

**Por qué:** Docker no está en ejecución.

**Solución:** abre Docker Desktop y espera a que diga que está en marcha. En un servidor Linux, ejecuta `sudo systemctl start docker`.

### `port is already allocated`

**Por qué:** otro programa está usando el mismo puerto. Un puerto es como el número de una puerta, y cada uno solo lo puede usar un programa. url.vet necesita el 8080 y el 3000.

**Solución:** muchas veces es la otra versión de url.vet. Detén ambas con `make down` y `make dev-down`, e inténtalo de nuevo. Si eso no ayuda, ejecuta `docker ps` y busca `8080` o `3000` en la lista.

### Cambié un ajuste y no pasó nada

**Por qué:** los ajustes se copian cuando se construye url.vet, así que no basta con reiniciar.

**Solución:** ejecuta `make start`, que lo construye de nuevo.

## El sitio web se abre, pero las comprobaciones fallan

Primero, mira si el backend está en ejecución:

```bash
curl http://localhost:8080/health
```

Si no ves `{"status":"ok"}`, mira los registros. Si lo ves, el sitio web no puede llegar al backend. Para saber por qué, abre el sitio web, pulsa `F12`, elige la pestaña **Network** (Red) y comprueba un enlace. La solicitud que falló aparece en rojo.

### La solicitud en rojo va a `localhost`, pero el sitio está en internet

**Por qué:** nadie le indicó al sitio web la dirección de tu API, así que la busca en la propia computadora de cada visitante.

**Solución:** pon la dirección en `web/website/.env` y ejecuta `make start`. Consulta [Despliegue](deployment.md#1-clonar-y-configurar).

### Dice `CORS` o `403`

**Por qué:** el backend solo acepta solicitudes de los sitios web de su lista, y el tuyo no está en ella.

**Solución:** en `server/.env`, pon en `CORS_ALLOWED_ORIGINS` la dirección de tu sitio web, por ejemplo `https://yourdomain.com`. Incluye `https://` y no pongas la `/` final. Después, ejecuta `make start`.

### Dice `mixed content`

**Por qué:** tu sitio web usa `https://`, pero se le dio una dirección de la API que empieza por `http://`. Los navegadores bloquean eso.

**Solución:** usa la dirección `https://` en `web/website/.env` y ejecuta `make start`.

## Resultados

### Falta la vista previa de la página

El veredicto sigue siendo correcto, porque las vistas previas se hacen por separado. Algunos sitios web bloquean a los visitantes automáticos, así que es normal que falten algunas.

Si faltan *todas* las vistas previas, ejecuta `docker ps` y comprueba que `urlvet-chrome` está en la lista. Si no está, ejecuta `make up`.

### El resultado dice que algunas comprobaciones no terminaron

Un sitio web o un servicio tardó demasiado en responder. Comprueba el enlace otra vez; los resultados sin terminar no se guardan, así que obtendrás uno nuevo.

Si ocurre con todos los enlaces, puede que el firewall de tu servidor esté bloqueando el tráfico saliente. url.vet necesita los puertos de salida 53, 80, 443 y 43.

### Cambié una regla de detección, pero el resultado es el mismo

Los resultados se guardan durante 24 horas. [Borra los resultados guardados](maintenance.md#gestión-de-la-caché) y comprueba de nuevo.

### El veredicto es incorrecto

Lo sentimos. Usa el botón para informar en la página de resultados o [cuéntanoslo en GitHub](https://github.com/urlvet/urlvet/issues) e incluye el enlace.

## Límites

### A todo el mundo le sale «too many requests» (demasiadas solicitudes) al mismo tiempo

**Por qué:** el backend cree que todos tus visitantes son una sola persona, normalmente porque ve la dirección de tu proxy en lugar de las suyas.

**Solución:** consulta [IP del cliente y límite de solicitudes](configuration.md#ip-del-cliente-y-límite-de-solicitudes).

### Los registros dicen `rate limiting disabled`

**Por qué:** el backend no pudo conectar con la caché al arrancar, así que no está limitando las solicitudes.

**Solución:** ejecuta `docker ps` y comprueba que `urlvet-valkey` dice `healthy`. Después, reinicia el backend:

```bash
docker compose -f docker/prod/docker-compose.prod.yml restart backend
```

## Página de administración

### `admin access not configured`

Todavía no has establecido una contraseña. Consulta [Seguridad](security.md#crear-la-contraseña).

### Mi contraseña es correcta, pero la rechaza

Abre `server/.env` y comprueba que el hash está entre comillas simples:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Corrígelo si hace falta y ejecuta `make start`.

## ¿Sigues sin resolverlo?

Pregunta en [Discussions](https://github.com/urlvet/urlvet/discussions). Cuéntanos qué hiciste, qué esperabas y qué pasó, e incluye las últimas líneas de los registros. **Antes, borra las contraseñas y las claves secretas.**

Si crees que encontraste un problema de seguridad, [infórmanos en privado](security-policy.md).

<!-- translated from docs/troubleshooting.md 417c98eb36f5 -->
