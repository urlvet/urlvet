# Instalación

<!-- languages -->

[English](../setup.md) · [中文](../zh/setup.md) · **Español** · [Português (Brasil)](../pt-BR/setup.md) · [日本語](../ja/setup.md) · [Français](../fr/setup.md) · [Русский](../ru/setup.md) · [Deutsch](../de/setup.md) · [한국어](../ko/setup.md) · [Bahasa Indonesia](../id/setup.md) · [Türkçe](../tr/setup.md) · [Tiếng Việt](../vi/setup.md)

<!-- /languages -->

Esta página te muestra cómo ejecutar tu propia copia de url.vet en tu computadora. No hace falta que sepas programar: copia cada comando, pégalo en una terminal y pulsa Enter.

Se tarda unos 10 minutos, y la mayor parte es esperar a que terminen las descargas.

> **¿Solo quieres comprobar un enlace?** No necesitas nada de esto. Ve a [url.vet](https://url.vet).
>
> **¿Quieres que otras personas usen tu copia por internet?** Sigue mejor la página [Despliegue](deployment.md).

## Antes de empezar

Necesitas:

- **Una terminal**, la ventana donde escribes comandos. En Mac, abre la aplicación llamada *Terminal*. En Linux, busca *Terminal* o *Consola*.
- **Docker**, un programa gratuito que ejecuta url.vet y todo lo que necesita, para que no tengas que instalar cada parte por separado. Descarga [Docker Desktop](https://docs.docker.com/get-started/get-docker/) y ábrelo una vez.
- **git**, **make** y **openssl**, tres herramientas pequeñas. Mac te ofrece instalarlas la primera vez que usas una. En Linux o WSL, ejecuta `sudo apt install git make openssl`.
- **Aproximadamente 1 GB de memoria libre.**

**En Windows**, solo necesitas Docker Desktop y [git](https://git-scm.com/downloads/win). Sigue [Ejecútalo en Windows](#ejecútalo-en-windows) en lugar de los pasos siguientes.

Para comprobar que Docker está listo, ejecuta:

```bash
docker compose version
```

Deberías ver un número de versión que empieza por `v2` o superior. Si ves un error, abre Docker Desktop e inténtalo de nuevo.

## Ejecútalo

### Paso 1: Descarga url.vet

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

La primera línea descarga url.vet en una carpeta llamada `urlvet`. La segunda entra en esa carpeta. Ejecuta todos los demás comandos desde ahí.

### Paso 2: Crea tus archivos de ajustes

```bash
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

Los archivos llamados `.env` guardan tus ajustes y contraseñas. Estos comandos crean tus propias copias a partir de los ejemplos. Si te saltas este paso, los siguientes fallarán.

### Paso 3: Añade dos claves secretas

url.vet necesita dos contraseñas largas y aleatorias. Nunca tendrás que recordarlas ni escribirlas. Este comando crea una:

```bash
openssl rand -hex 32
```

Muestra algo como `9f2c1e…`. Ejecútalo dos veces, para tener dos diferentes, y ponlas aquí:

| Abre este archivo | Busca esta línea | Qué protege |
|---|---|---|
| `server/.env` | `ADMIN_JWT_SECRET=` | Los inicios de sesión en la página de administración |
| `docker/prod/.env` | `CACHE_PASSWORD=` | La caché, donde url.vet guarda los resultados recientes |

Pega cada una justo después del `=`, sin espacios:

```
ADMIN_JWT_SECRET=9f2c1e…
```

Puedes usar cualquier editor de texto. Para hacerlo en la terminal, ejecuta `nano server/.env`, haz el cambio y luego pulsa `Ctrl+O` y `Enter` para guardar y `Ctrl+X` para cerrar.

`server/.env` también tiene una línea llamada `CACHE_PASSWORD=`. Déjala vacía. No tienes que cambiar nada más.

### Paso 4: Inícialo

```bash
make start
```

La primera vez tarda unos minutos. Cuando veas `Production started`, ya está funcionando.

### Paso 5: Comprueba que funciona

Abre **[localhost:3000](http://localhost:3000)** en tu navegador y comprueba un enlace. `localhost` significa «esta computadora», así que solo tú puedes abrir esa dirección.

Si la página no se abre o las comprobaciones fallan, consulta [Solución de problemas](troubleshooting.md).

## Ejecútalo en Windows

Abre Docker Desktop y espera a que esté en marcha. Después, abre **PowerShell** desde el menú Inicio y ejecuta estos comandos.

**1. Descarga url.vet y crea tus archivos de ajustes:**

```powershell
git clone https://github.com/urlvet/urlvet.git
cd urlvet
copy server/.env.example server/.env
copy docker/prod/.env.sample docker/prod/.env
```

**2. Crea dos claves secretas.** Ejecuta esto dos veces. Cada vez muestra una contraseña larga y aleatoria:

```powershell
docker run --rm alpine/openssl rand -hex 32
```

**3. Guarda las claves secretas.** Abre cada archivo en el Bloc de notas, pega una clave secreta justo después del `=` y guarda:

```powershell
notepad server/.env
notepad docker/prod/.env
```

En el primer archivo, la línea es `ADMIN_JWT_SECRET=`. En el segundo, es `CACHE_PASSWORD=`.

**4. Inicia url.vet.** La primera vez tarda unos minutos:

```powershell
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
```

**5. Abre [localhost:3000](http://localhost:3000)** en tu navegador y comprueba un enlace.

Windows no tiene el comando `make` que se usa en estas páginas. Usa estos en su lugar, desde la carpeta `urlvet`:

| En lugar de | Ejecuta esto |
|---|---|
| `make start` | `docker compose -f docker/prod/docker-compose.prod.yml up -d --build` |
| `make up` | `docker compose -f docker/prod/docker-compose.prod.yml up -d` |
| `make down` | `docker compose -f docker/prod/docker-compose.prod.yml down` |
| `make logs` | `docker compose -f docker/prod/docker-compose.prod.yml logs -f` |

Si piensas cambiar el código, instala [WSL](https://learn.microsoft.com/windows/wsl/install). Te da una terminal de Linux, donde funcionan todos los comandos de estas páginas.

## Uso diario

| Para hacer esto | Ejecuta esto |
|---|---|
| Detener url.vet (tus datos se conservan) | `make down` |
| Iniciarlo de nuevo | `make up` |
| Ver qué está haciendo | `make logs` (pulsa `Ctrl+C` para salir) |
| Aplicar un cambio en un archivo de ajustes | `make start` |
| Obtener la última versión | `git pull`, y luego `make start` |

> **Ten cuidado con `make clean`.** Borra los datos de url.vet, incluidos los informes que te haya enviado la gente. También elimina elementos sin usar de tus *otros* proyectos de Docker. Para detener url.vet, usa `make down`.

### Activar la página de administración (opcional)

La página de administración muestra las comprobaciones recientes y los informes de los usuarios. Para usarla, [establece una contraseña de administrador](security.md#crear-la-contraseña) y luego abre [localhost:3000/admin](http://localhost:3000/admin).

---

## Para desarrolladores

El resto de esta página es para quienes quieren cambiar el código de url.vet.

### Desarrollo

La versión de desarrollo se actualiza sola cuando editas el código. Tiene su propio archivo de ajustes para la contraseña de la caché:

```bash
cp docker/dev/.env.sample docker/dev/.env      # luego pon en él un valor para CACHE_PASSWORD
make dev-start
```

También usa el archivo `server/.env` del [Paso 2](#paso-2-crea-tus-archivos-de-ajustes), incluido `ADMIN_JWT_SECRET`.

| | Dirección |
|---|---|
| Sitio web | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| Página de prueba de la API (Swagger) | http://localhost:8080/swagger/index.html |

La versión de desarrollo y la normal usan el puerto 8080, así que detén una antes de iniciar la otra. Después de cambiar `server/.env`, ejecuta `make dev-restart`.

### Sin Docker

Necesitas [Go](https://go.dev/dl/) (la versión que indica `server/go.mod`), [Air](https://github.com/air-verse/air), [Node.js](https://nodejs.org) 24 y Redis o Valkey en ejecución en tu computadora.

El backend lee su archivo de ajustes solo dentro de Docker. Fuera de Docker, primero carga los ajustes en tu terminal.

En una terminal, inicia el backend:

```bash
set -a; . server/.env; set +a
export CACHE_ADDR=localhost:6379
make local-run-backend
```

En una segunda terminal, inicia el sitio web:

```bash
cd web/website && npm install && cd ../..
make local-run-frontend
```

Las vistas previas de las páginas usan el Chrome o Chromium de tu computadora. Si Redis o Valkey no está en ejecución, las comprobaciones siguen funcionando, pero los resultados no se guardan y no hay límite de solicitudes.

### Todos los comandos

Ejecuta `make help` para ver todos los comandos. Los principales son:

| Comando | Qué hace |
|---|---|
| `make start` / `make dev-start` | Construir e iniciar |
| `make up` / `make dev-up` | Iniciar sin construir |
| `make down` / `make dev-down` | Detener |
| `make logs` / `make dev-logs` | Mostrar los registros |
| `make start-b` | Construir e iniciar todo menos el sitio web |
| `make dev-restart` | Reiniciar la versión de desarrollo |
| `make ps` | Mostrar la lista de contenedores de desarrollo |
| `make sh-backend` | Abrir una terminal dentro del backend de desarrollo |
| `make doctor` | Comprobar que Docker y Go están instalados |
| `make ci` | Ejecutar todas las comprobaciones y pruebas. Consulta [Pruebas](testing.md) |

### Sin make

Si no puedes instalar `make`, usa estos comandos:

```bash
# Versión normal: iniciar, mostrar los registros, detener
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
docker compose -f docker/prod/docker-compose.prod.yml logs -f
docker compose -f docker/prod/docker-compose.prod.yml down

# Versión de desarrollo: iniciar, mostrar los registros, detener
docker compose -f docker/dev/docker-compose.dev.yml up -d --build
docker compose -f docker/dev/docker-compose.dev.yml logs -f
docker compose -f docker/dev/docker-compose.dev.yml down
```

### Extensión de Chrome

Consulta la [guía de la extensión](chrome-extension.md).

<!-- translated from docs/setup.md ca901f71b7a0 -->
