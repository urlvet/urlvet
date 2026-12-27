# Cómo contribuir a url.vet

<!-- languages -->

[English](../../.github/CONTRIBUTING.md) · [中文](../zh/contributing.md) · **Español** · [Português (Brasil)](../pt-BR/contributing.md) · [日本語](../ja/contributing.md) · [Français](../fr/contributing.md) · [Русский](../ru/contributing.md) · [Deutsch](../de/contributing.md) · [한국어](../ko/contributing.md) · [Bahasa Indonesia](../id/contributing.md) · [Türkçe](../tr/contributing.md) · [Tiếng Việt](../vi/contributing.md)

<!-- /languages -->

¡Gracias por querer ayudar! No hace falta que sepas programar.

## Formas de ayudar

| Si quieres… | Haz esto |
|---|---|
| Decirnos que un resultado es incorrecto | Usa el botón para informar en la página del resultado, o [abre un issue](https://github.com/urlvet/urlvet/issues) con el enlace |
| Informar de un error | [Abre un issue](#informar-de-un-error) |
| Proponer una idea o hacer una pregunta | [Inicia una conversación](https://github.com/urlvet/urlvet/discussions) |
| Traducir la documentación | Sigue la [guía de traducción](../translations.md) (en inglés) |
| Corregir un error en la documentación | Abre la página en GitHub, haz clic en el icono del lápiz y haz tu cambio. GitHub te guía en el resto |
| Cambiar el código | [Sigue los pasos de abajo](#cambiar-el-código) |
| Informar de un problema de seguridad | [Cuéntanoslo en privado](security-policy.md). Por favor, no abras un issue público |

## Código de conducta

Queremos que todo el mundo se sienta seguro y bienvenido aquí, sin importar su edad, género, nacionalidad, religión, experiencia ni ninguna otra diferencia.

- **Haz esto:** usa un lenguaje amable e inclusivo, respeta los distintos puntos de vista, acepta con buena disposición las críticas constructivas y céntrate en lo mejor para el proyecto.
- **No se acepta:** el acoso, los insultos o los chistes discriminatorios, publicar información privada de otras personas sin permiso, el troleo o las interrupciones deliberadas y la atención sexual no deseada.

Si ves o sufres este tipo de comportamiento, escribe a [hi@url.vet](mailto:hi@url.vet); lo trataremos de forma confidencial. Quienes mantienen el proyecto pueden eliminar contenido que incumpla estas normas y expulsar a quien las incumpla de forma grave o repetida.

Esto resume el [Código de conducta](../../.github/CODE_OF_CONDUCT.md), en inglés, que adapta el [Contributor Covenant](https://www.contributor-covenant.org/es/version/2/1/code_of_conduct/) 2.1.

## Informar de un error

1. [Busca en los issues](https://github.com/urlvet/urlvet/issues) para ver si alguien ya informó de él.
2. Si no, abre uno nuevo y cuéntanos:
   - qué hiciste, paso a paso
   - qué esperabas y qué pasó en su lugar
   - qué navegador y sistema operativo usas
   - una captura de pantalla o el mensaje de error, si lo tienes. Quita antes las contraseñas y otros datos privados

## Cambiar el código

### 1. Consigue tu propia copia

Haz clic en **Fork** en la parte superior de la [página de url.vet en GitHub](https://github.com/urlvet/urlvet). Después, descarga tu fork y crea una rama, una línea de trabajo aparte para tu cambio:

```bash
git clone https://github.com/<tu-nombre-de-usuario>/urlvet.git
cd urlvet
git checkout -b my-change
```

### 2. Inicia la versión de desarrollo

Sigue [Instalación: Desarrollo](setup.md#desarrollo). Se actualiza sola mientras editas.

Dónde está cada cosa:

| Carpeta | Qué contiene |
|---|---|
| `server/` | El backend, escrito en Go. Hace las comprobaciones |
| `web/website/` | El sitio web, escrito en Svelte |
| `web/chrome-extension/` | La extensión de Chrome |
| `docker/` | Cómo se empaqueta y se inicia todo |
| `docs/` | La documentación, con una carpeta para cada idioma adicional |

[Cómo funciona url.vet](architecture.md) explica cómo encajan las partes.

### 3. Haz tu cambio

- Limítalo a un solo tema. Dos cambios pequeños son más fáciles de revisar que uno grande.
- Si cambias cómo se comporta algo, añade una prueba. Consulta [Pruebas](testing.md).
- Si cambias algo que notan los usuarios, actualiza la documentación y añade una línea corta al [registro de cambios](../../CHANGELOG.md).
- No tienes que actualizar las traducciones. `make check-docs` enumera las que lo necesitan.
- Escribe la documentación y los mensajes en un inglés sencillo que cualquiera pueda seguir.

### 4. Comprueba tu trabajo

```bash
make ci
```

Esto ordena el formato y ejecuta todas las pruebas. Primero necesita [una instalación que se hace una sola vez](testing.md#ejecutar-todas-las-pruebas).

### 5. Guárdalo

```bash
git add <los archivos que cambiaste>
git commit -m "fix(api): correct the error for an empty link"
git push origin my-change
```

Empieza el mensaje (en inglés) con el tipo de cambio y, entre paréntesis, la parte que toca:

| Empieza con | Para |
|---|---|
| `feat` | Algo nuevo |
| `fix` | La corrección de un error |
| `docs` | Documentación |
| `chore` | Mantenimiento, como actualizar una biblioteca |

`make ci` se vuelve a ejecutar cuando haces el commit, así que tarda aproximadamente un minuto.

### 6. Abre un pull request

Un *pull request* nos pide que añadamos tu cambio a url.vet. GitHub muestra un botón para ello después de hacer push. Antes de abrirlo, comprueba que:

- [ ] `make ci` pasa
- [ ] has explicado **qué** cambiaste y **por qué**
- [ ] solo contiene cambios que van juntos
- [ ] has leído y aceptas el [Acuerdo de licencia de colaborador](licensing.md#acuerdo-de-licencia-de-colaborador)

El acuerdo nos da permiso para usar tu trabajo en url.vet. Al abrir un pull request, confirmas que lo aceptas.

## Versiones

url.vet está en *beta*: funciona, pero las cosas todavía pueden cambiar. Los números de versión tienen tres partes, como `0.4.1`:

| Número que cambia | Qué significa | ¿Tienen que hacer algo quienes lo alojan? |
|---|---|---|
| El último (`0.4.1` → `0.4.2`) | Correcciones y pequeñas mejoras | No |
| El del medio (`0.4` → `0.5`) | Una versión más grande, cada 3 a 6 meses aproximadamente. Puede llegar antes si hay que cambiar un ajuste | Quizá. Las notas de la versión dicen qué |
| El primero (`1.0`) | La API y los ajustes son estables, y prometemos no romperlos | |

Después de `0.9` viene `0.10`, no `1.0`. Una versión que termina en `-beta.1` o `-rc.1` es para probar una versión antes de que esté lista.

### Publicar una versión

Para quienes mantienen el proyecto. El sitio de url.vet siempre ejecuta el `main` más reciente y no espera a una versión publicada.

1. Actualiza el [registro de cambios](../../CHANGELOG.md).
2. Fusiona `dev` en `main`.
3. Etiqueta la fusión: `git tag -a v0.4.0 -m "v0.4.0 (beta)"`, y luego `git push origin v0.4.0`.
4. Crea una GitHub Release para la etiqueta y márcala como versión preliminar (pre-release).

## Gracias

Cada informe, corrección e idea hace que url.vet proteja mejor a las personas.

<!-- translated from .github/CONTRIBUTING.md 4437f1416030 -->
