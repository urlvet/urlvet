# Sitio web de url.vet

<!-- languages -->

[English](../../web/website/README.md) · [中文](../zh/website.md) · **Español** · [Português (Brasil)](../pt-BR/website.md) · [日本語](../ja/website.md) · [Français](../fr/website.md) · [Русский](../ru/website.md) · [Deutsch](../de/website.md) · [한국어](../ko/website.md) · [Bahasa Indonesia](../id/website.md) · [Türkçe](../tr/website.md) · [Tiếng Việt](../vi/website.md)

<!-- /languages -->

Esta carpeta contiene el código del sitio web que ves en [url.vet](https://url.vet). Pegas un enlace, y el sitio web muestra el veredicto, los motivos y una imagen de la página.

**Solo necesitas esta página si quieres cambiar el sitio web.** Para ejecutar url.vet, consulta [Instalación](setup.md).

El sitio web no comprueba los enlaces por sí mismo. Los envía al backend y muestra la respuesta. Está hecho con SvelteKit 3, Svelte 5, Tailwind CSS 4 y TypeScript.

## Inícialo

La forma fácil es ejecutarlo todo junto. Desde la carpeta principal `urlvet`:

```bash
make dev-start
```

[Instalación: Desarrollo](setup.md#desarrollo) explica los ajustes que necesitas primero. Después, abre [localhost:5173](http://localhost:5173). La página se actualiza sola cuando editas el código.

Si el backend ya está en ejecución, puedes iniciar solo el sitio web. Necesitas [Node.js](https://nodejs.org) 24:

```bash
cd web/website
npm install
npm run dev
```

## Ajustes

Hay un solo ajuste, en un archivo llamado `.env` dentro de esta carpeta. Copia `.env.sample` para crearlo.

| Ajuste | Si lo omites | Qué hace |
| ----------------- | ------------------------------ | ------------------------------------------ |
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | La dirección del backend, terminada en `/api/v1` |

El navegador del propio visitante usa esta dirección, así que en un sitio web público debe funcionar desde internet. Con Docker, ejecuta `make start` después de cambiarlo.

Cualquier visitante puede ver los ajustes que empiezan por `PUBLIC_`, así que nunca pongas un secreto en uno.

## Comandos

| Comando | Qué hace |
| ----------------- | -------------------------------------------- |
| `npm run dev` | Inicia el sitio web para desarrollo |
| `npm run check` | Busca errores en el código |
| `npm test` | Ejecuta las pruebas |
| `npm run test:ui` | Ejecuta las pruebas y las muestra en el navegador |
| `npm run format` | Ordena el formato |
| `npm run build` | Compila el sitio web terminado |
| `npm run preview` | Muestra el sitio web terminado en tu computadora |

## Dónde está cada cosa

```
src/
├── env.ts                 el ajuste de arriba
├── hooks.server.ts        los encabezados de seguridad que se envían con cada página
├── routes/                una carpeta para cada página
│   ├── +page.svelte       la página de inicio y los resultados
│   ├── about/, how-it-works/, privacy/
│   ├── admin/             la página de administración
│   └── og/                las imágenes que se muestran cuando alguien comparte un enlace
└── lib/
    ├── api.ts             habla con el backend
    ├── types.ts           describe lo que devuelve el backend
    ├── components/        las piezas con las que se arman las páginas
    │   ├── home/          la barra de búsqueda y el resto de la página de inicio
    │   ├── results/       el veredicto y el formulario para informar
    │   ├── sections/      los detalles debajo del veredicto
    │   ├── guide/         Vetty, el clip, y el recorrido guiado
    │   └── admin/         las pestañas de la página de administración
    ├── results/           calcula las notas que se muestran con un resultado
    ├── data/              las preguntas frecuentes, descripciones de las comprobaciones, ejemplos, lemas
    ├── admin/             habla con el backend para la página de administración
    ├── server/og/         dibuja las imágenes para compartir
    └── ui/                colores, iconos y estilos de texto compartidos
```

Usa estas direcciones de la [API](api.md):

- `/analyze` para el resultado
- `/screenshot` para la imagen de la página
- `/report` cuando alguien informa de un resultado incorrecto
- `/admin/…` para la página de administración

## Mostrar algo nuevo en los resultados

1. Añádelo a `src/lib/types.ts`, para que el código sepa que el backend lo envía.
2. Muéstralo en el archivo adecuado de `src/lib/components/sections/`.
3. Si hay que calcular algo antes, hazlo en `src/lib/results/` y añade una prueba al lado, en un archivo que termine en `.test.ts`.

## Estilo

- **Escribe de forma sencilla.** Todo el mundo debe entender el texto, no solo las personas técnicas.
- **Piensa en el modo oscuro.** Escribe primero los colores claros y luego añade una versión `dark:` a cada elemento.
- **Carga scripts solo desde el propio sitio web.** Los navegadores bloquean los demás. Consulta [Seguridad](security.md#para-desarrolladores).

## Dos maneras de compilarlo

- **Con Docker**, el sitio web se convierte en una carpeta de archivos ya preparados, que sirve un pequeño programa llamado Caddy. Las imágenes para compartir no funcionan en esta versión, porque necesitan un servidor en ejecución.
- **En url.vet**, se ejecuta en un servicio de alojamiento llamado Vercel, donde las imágenes para compartir sí funcionan.

¿Quieres enviarnos tu cambio? Consulta [Cómo contribuir](contributing.md).

<!-- translated from web/website/README.md 3d3fc0b6097a -->
