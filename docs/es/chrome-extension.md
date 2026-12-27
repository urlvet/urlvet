# url.vet para Chrome

<!-- languages -->

[English](../../web/chrome-extension/README.md) · [中文](../zh/chrome-extension.md) · **Español** · [Português (Brasil)](../pt-BR/chrome-extension.md) · [日本語](../ja/chrome-extension.md) · [Français](../fr/chrome-extension.md) · [Русский](../ru/chrome-extension.md) · [Deutsch](../de/chrome-extension.md) · [한국어](../ko/chrome-extension.md) · [Bahasa Indonesia](../id/chrome-extension.md) · [Türkçe](../tr/chrome-extension.md) · [Tiếng Việt](../vi/chrome-extension.md)

<!-- /languages -->

Esta extensión añade url.vet a tu navegador. Te avisa de las páginas peligrosas mientras navegas y te permite comprobar cualquier enlace sin salir de la página.

## Qué hace

- **Te avisa de las páginas peligrosas.** Cuando abres una página, la extensión la comprueba y muestra un aviso si es Peligroso (Risky). Puedes elegir recibir avisos también de las páginas Sospechoso (Suspicious).
- **Te impide volver.** Si se determinó que una página es Peligroso (Risky) y la vuelves a abrir en menos de una hora, ves un aviso en lugar de la página.
- **Protege tus contraseñas.** Si empiezas a escribir una contraseña en una página que no es Seguro (Safe), te avisa antes.
- **Comprueba enlaces por ti.** Haz clic en el icono de la extensión para comprobar la página en la que estás, o pega un enlace o un mensaje entero. También puedes hacer clic derecho en un enlace o en un texto seleccionado y elegir *Check this link with url.vet* (comprobar este enlace con url.vet).
- **Muestra un punto de color** en su icono: verde, amarillo o rojo. El amarillo y el rojo también tienen un **!** o un **?**, así que no necesitas distinguir los colores. El gris significa que no se pudo comprobar la página.
- **Recuerda los sitios en los que confías.** Haz clic en *Trust this site* (confiar en este sitio) en un aviso, o añade un sitio en Settings (ajustes), y no se volverá a comprobar.

Si un resultado es incorrecto, puedes informarlo desde la misma ventana.

### Tu privacidad

Para comprobar una página, la extensión envía su dirección a url.vet, pero nada más de la página. Los 10.000 sitios web más conocidos no se envían mientras navegas, excepto las partes de ellos donde cualquiera puede publicar, como Google Sites.

Cuando la instalas, Chrome dice que puede «leer y cambiar los datos de todos los sitios web». Lo necesita para comprobar las páginas que abres y mostrar avisos en ellas. Puedes desactivar los avisos en las páginas y la protección de contraseñas en Settings (ajustes).

## Instálala

Compilas la extensión en tu computadora y luego la añades a Chrome. Necesitas [Node.js](https://nodejs.org) 24.

**1. Compílala.** Desde la carpeta principal `urlvet`:

```bash
cd web/chrome-extension
npm install
npm run build
```

Esto crea una carpeta llamada `dist`.

**2. Añádela a Chrome:**

1. Escribe `chrome://extensions` en la barra de direcciones y pulsa Enter.
2. Activa **Developer mode** (modo de desarrollador), en la esquina superior derecha.
3. Haz clic en **Load unpacked** (cargar descomprimida) y elige la carpeta `web/chrome-extension/dist`.

La extensión aparece ahora en Chrome. Si no ves su icono, haz clic en la pieza de puzle junto a la barra de direcciones y fíjala.

### Usar tu propio servidor

La extensión usa el servidor público de url.vet. Para usar el tuyo, haz clic en su icono, abre Settings (ajustes) e introduce la dirección. Si url.vet se ejecuta en tu computadora, solo tienes que hacer clic en **Use localhost** (usar localhost).

---

## Para desarrolladores

Ejecuta `npm run watch` para volver a compilar cuando edites el código. Después de cada compilación, haz clic en la flecha de recargar de la tarjeta de la extensión en `chrome://extensions` y actualiza tus pestañas abiertas.

Para ver los mensajes de error:

- **De la ventana pequeña:** haz clic derecho en el icono y elige **Inspect popup** (inspeccionar ventana emergente).
- **Del fondo:** haz clic en **service worker** en la tarjeta de la extensión.

### Pruebas

```bash
npm test             # pruebas rápidas
npm run test:e2e     # prueba todas las funciones en un navegador real
```

La segunda necesita url.vet en ejecución en tu computadora (`make dev-up`) y un Chrome o Chromium completo. Usa el de Playwright si está instalado; si no, pon en `CHROME_PATH` el tuyo. Guarda imágenes en `e2e/shots/`.

Desde la carpeta principal, también puedes usar `make test-extension` y `make test-extension-e2e`.

### Dónde está cada cosa

| Archivo o carpeta | Qué hace |
|---|---|
| `src/background.js` | Comprueba las páginas, recuerda los resultados durante una hora (o hasta que se cierra Chrome), bloquea las páginas peligrosas y controla el punto y el menú del clic derecho |
| `src/lists.js` | Sabe qué sitios son conocidos y cuáles de ellos permiten que cualquiera publique páginas |
| `src/popup.js` | La ventana pequeña que se abre al hacer clic en el icono |
| `src/blocked.js` | La página que se muestra en lugar de una peligrosa |
| `src/content/` | El aviso que se muestra en una página y la protección de contraseñas. Se mantiene aparte del código de la propia página, para que la página no pueda cambiarlo ni bloquearlo |
| `src/render.js` | Muestra el veredicto, la puntuación y los motivos. Añade todo como texto sin formato, para que una página dañina no pueda colar código |
| `src/shared.js` | Ajustes, además de textos compartidos con el sitio web |
| `public/` | La descripción de la extensión para Chrome, sus páginas, iconos y tipografías (Geist, Geist Mono e Instrument Serif, bajo la licencia OFL) |

La lista de sitios conocidos viene del servidor, en `/api/v1/lists/known-sites`.

<!-- translated from web/chrome-extension/README.md a3df165a4b10 -->
