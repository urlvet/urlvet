<div align="center">

# url.vet

**¿un enlace raro? pásalo por url.vet**

**Sitio web: [url.vet](https://url.vet)**


¿No sabes si un enlace es seguro? Pégalo en url.vet. Visita la página por ti, busca señales de estafa y te da una puntuación, un veredicto claro y una imagen de la página, con cada motivo explicado en inglés sencillo.

**Gratis y de código abierto · Sin registro · Sitio web, extensión de Chrome y API · Ejecuta tu propia copia con Docker**

> Una alternativa de código abierto a VirusTotal, CheckPhish y URLScan.io que puedes ejecutar por tu cuenta


[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Svelte](https://img.shields.io/badge/Svelte-5-orange?logo=svelte)](https://svelte.dev)
[![License](https://img.shields.io/badge/License-AGPL--3-blue.svg)](../../LICENSE)
[![GitHub stars](https://img.shields.io/github/stars/urlvet/urlvet?style=social)](https://github.com/urlvet/urlvet)
[![Last Commit](https://img.shields.io/github/last-commit/urlvet/urlvet)](https://github.com/urlvet/urlvet/commits/main)

<!-- languages -->

[English](../../README.md) · [中文](README.zh.md) · **Español** · [Português (Brasil)](README.pt-BR.md) · [日本語](README.ja.md) · [Français](README.fr.md) · [Русский](README.ru.md) · [Deutsch](README.de.md) · [한국어](README.ko.md) · [Bahasa Indonesia](README.id.md) · [Türkçe](README.tr.md) · [Tiếng Việt](README.vi.md)

<!-- /languages -->

[⚡ Inicio rápido](#inicio-rápido) · [⚙️ Cómo funciona](#cómo-funciona) · [🏛 Las partes](#las-partes) · [📚 Documentación](#documentación) · [🤝 Contribuir](#contribuir)

<sub>También conocido como URLvet · Antes se llamaba SafeSurf</sub>

</div>

---

## Míralo en acción

![Demostración de la detección de phishing](../../assets/demo.gif)

Pruébalo en **[url.vet](https://url.vet)**. Es gratis y no necesitas una cuenta.


## Inicio rápido

**¿Solo quieres comprobar un enlace?** Ve a [url.vet](https://url.vet). No hay nada que instalar.

**¿Quieres ejecutar tu propia copia?** Necesitas [Docker](https://docs.docker.com/get-started/get-docker/), un programa gratuito que ejecuta url.vet y todo lo que necesita. Después, abre una terminal y sigue estos pasos.

**1. Descarga url.vet y crea tus archivos de ajustes:**

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

**2. Añade dos claves secretas.** Ejecuta `openssl rand -hex 32` dos veces para crear dos contraseñas aleatorias. Pon una después de `ADMIN_JWT_SECRET=` en el archivo `server/.env`, y la otra después de `CACHE_PASSWORD=` en el archivo `docker/prod/.env`.

**3. Inícialo.** La primera vez tarda unos minutos:

```bash
make start
```

**4. Abre [localhost:3000](http://localhost:3000)** en tu navegador y comprueba un enlace.

¿Es tu primera vez? La [guía de instalación](../es/setup.md) explica cada paso, también para Windows. Si algo sale mal, consulta [Solución de problemas](../es/troubleshooting.md). Para que otras personas usen tu copia por internet, consulta [Despliegue](../es/deployment.md).


## Qué obtienes

- **Una respuesta clara:** Seguro (Safe), Sospechoso (Suspicious) o Peligroso (Risky), con una puntuación de 0 a 100
- **Los motivos:** todo lo que encontró url.vet, en inglés sencillo
- **Una imagen de la página,** para que no tengas que abrirla
- **Comprobaciones en vivo:** url.vet mira la página tal como está ahora, no solo informes antiguos
- **Privacidad:** sin cuenta, sin cookies y sin rastreadores


## Cómo se compara

Cada una de estas herramientas destaca en algo distinto:

| | url.vet | VirusTotal | Google Safe Browsing | urlscan.io |
|---|---|---|---|---|
| **Ideal para** | Saber si un enlace es seguro, y por qué | Conocer la opinión de muchas empresas de seguridad | Recibir avisos automáticos mientras navegas | Estudiar exactamente qué hace una página |
| **Cómo decide** | Reglas que cualquiera puede leer, más listas de amenazas | Más de 70 analizadores y listas de bloqueo | Las listas propias de Google | Sus propios análisis e investigación, incluida la IA |
| **Qué obtienes** | Un veredicto, con motivos en lenguaje sencillo | El veredicto de cada analizador y detalles técnicos | El tipo de amenaza, si el enlace está en la lista | Un informe técnico detallado |
| **Imagen de la página** | ✅ | ❌ | ❌ | ✅ |
| **Privacidad de tus comprobaciones** | Nunca se publican. Los resultados guardados se borran a las 24 horas | Los informes se comparten con su comunidad y sus socios | Las aplicaciones pueden comprobar sin enviar a Google el enlace completo | Depende de la visibilidad que elijas |
| **Protección en el navegador** | La extensión de Chrome te avisa de páginas peligrosas¹ | La extensión comprueba enlaces cuando se lo pides | Integrada en Chrome y otros navegadores | Extensión para Chrome y Firefox |
| **También comprueba archivos** | ❌ | ✅ | ❌ | ❌ |
| **Código abierto, y puedes ejecutar tu propia copia** | ✅ | ❌ | ❌ | ❌ |

¹ Por ahora se instala [desde este repositorio](../es/chrome-extension.md).

**Cuándo usar otra herramienta:** elige VirusTotal para comprobar un archivo o ver qué opinan muchos analizadores, y urlscan.io para investigar una página a fondo. Uses la que uses, mantén activada la protección integrada de tu navegador. Si un enlace es realmente importante, compruébalo con más de una.

<sub>Revisado en diciembre de 2026 con la documentación de [VirusTotal](https://docs.virustotal.com/docs/how-it-works), [Safe Browsing](https://developers.google.com/safe-browsing/reference) y [urlscan.io](https://urlscan.io/about/). ¿Hay algo incorrecto o desactualizado? [Cuéntanoslo](https://github.com/urlvet/urlvet/issues).</sub>

## Para quién es

- **Cualquier persona** que recibió un enlace extraño en un mensaje o un correo
- **Personas que cuidan su privacidad.** Nuestros registros no incluyen tu dirección IP ni los enlaces completos que compruebas. El sitio web que compruebas ve nuestro servidor, nunca a ti
- **Desarrolladores** que quieren comprobar enlaces en sus propios programas
- **Equipos de seguridad e investigadores**


## Vetty

Vetty es el clip de papel que está en la esquina del sitio web. Te muestra cómo funciona todo y te ayuda a entender tus resultados. Está inspirado en Clippy, el clip ayudante de los antiguos programas de oficina.


## Úsalo desde tu propio programa

url.vet tiene una API, una forma de que otros programas comprueben enlaces. Envíale un enlace:

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

Recibes el veredicto y los motivos, dentro de `result`. Este es un ejemplo abreviado:

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "good_reasons": ["Long-standing domain history (31 years 2 months)."],
      "neutral_reasons": ["No email server configured for this domain."],
      "bad_reasons": null
    }
  },
  "incomplete": false
}
```

Consulta la [referencia de la API](../es/api.md) para ver todo lo que devuelve.


## Cómo funciona

url.vet hace 21 comprobaciones al mismo tiempo y busca 39 señales, buenas y malas. Cada una suma confianza o riesgo, y juntas forman la puntuación:

| Puntuación | Veredicto | Qué significa |
|---|---|---|
| 65 a 100 | **Seguro** (Safe) | No se encontró nada preocupante y hay buenas señales |
| 30 a 64 | **Sospechoso** (Suspicious) | Ten cuidado. Algo no encaja o se sabe muy poco |
| 0 a 29 | **Peligroso** (Risky) | Señales de alerta fuertes. No escribas ningún dato |

Un enlace del que url.vet no sabe nada empieza en el medio, en 50. Los enlaces cortos, como `bit.ly/abc`, primero se siguen, y se comprueba la página a la que llevan.

Esto es lo que mira:

| Grupo | Ejemplos |
|---|---|
| **El propio enlace** | Números en lugar de un nombre, letras que solo parecen normales, palabras como `login` o `verify` |
| **La conexión** | Si te envía a otros sitios web, conexiones seguras |
| **Registros de direcciones (DNS)** | Si el dominio está bien configurado |
| **Certificado de seguridad** | Si es válido y pertenece a este sitio web |
| **El dominio** | Qué antigüedad y qué popularidad tiene, y si el nombre imita a una de más de 500 marcas (`paypal-login.com`) |
| **La página** | Formularios que piden contraseñas o datos de tarjetas, un nombre de marca que no encaja con la dirección, partes ocultas, descargas de programas |
| **Listas de enlaces maliciosos conocidos** | PhishTank, además de URLhaus, OpenPhish y Google si están activados |

Ninguna IA decide el veredicto. Cada punto viene de una regla que las personas pueden leer, así que url.vet siempre puede decirte por qué. La [lista completa de comprobaciones](../es/architecture.md#qué-comprueba-urlvet) explica las 39 señales.

![Proceso de análisis de url.vet](../../assets/es/pipeline.png)


## Qué no puede hacer

- **Puede equivocarse.** Un sitio web nuevo y honesto puede parecer sospechoso, y una falsificación muy hábil puede parecer correcta.
- **«Seguro» no es una garantía.** Significa que url.vet no encontró nada preocupante. Si un mensaje te mete prisa o te pide dinero o contraseñas, ten cuidado de todos modos.


## Las partes

url.vet está formado por cuatro programas que se ejecutan juntos en Docker:

![Arquitectura de url.vet](../../assets/es/architecture.png)

| Parte | Qué hace |
|---|---|
| **Sitio web** (`urlvet-web`) | Las páginas que ves. Hecho con SvelteKit |
| **Backend** (`urlvet-backend`) | Hace las comprobaciones y calcula la puntuación. Escrito en Go |
| **Chrome** (`urlvet-chrome`) | Toma la imagen de la página. No tiene acceso propio a internet: todo lo que carga pasa por un filtro de seguridad en el backend |
| **Caché** (`urlvet-valkey`) | Recuerda los resultados durante 24 horas, así que volver a comprobar el mismo enlace es instantáneo |

[Cómo funciona url.vet](../es/architecture.md) lo explica con más detalle.


## Documentación

| Quiero… | Lee esto |
|---|---|
| Ejecutarlo en mi propia computadora | [Instalación](../es/setup.md) |
| Ponerlo en un servidor para otras personas | [Despliegue](../es/deployment.md) |
| Resolver un problema | [Solución de problemas](../es/troubleshooting.md) |
| Cambiar un ajuste | [Configuración](../es/configuration.md) |
| Establecer la contraseña de administrador | [Seguridad](../es/security.md) |
| Hacer copias de seguridad, leer registros | [Mantenimiento](../es/maintenance.md) |
| Entender cómo decide | [Cómo funciona](../es/architecture.md) |
| Buscar una palabra | [Glosario](../es/glossary.md) |
| Usarlo desde mi programa | [Referencia de la API](../es/api.md) |
| Añadirlo a Chrome | [Extensión de Chrome](../es/chrome-extension.md) |
| Conocer su velocidad o las razones de su diseño | [Rendimiento](../es/performance.md) · [Decisiones de diseño](../es/design-decisions.md) |
| Ejecutar las pruebas | [Pruebas](../es/testing.md) |

Prueba la API en tu navegador: [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html)


## Cita

Si usas este proyecto en un trabajo académico o de investigación, cítalo, por favor. Consulta [CITATION.cff](../../CITATION.cff).

## Licencia

Copyright (C) 2021–2026 Abhishek K P

Puedes elegir entre dos licencias:

- **Gratuita:** la [GNU Affero General Public License v3.0](../../LICENSE) (AGPL-3.0). Puedes usar, modificar y alojar url.vet gratis. Si ofreces a otras personas una versión modificada por internet, debes compartir con ellas su código fuente.
- **Comercial:** una [licencia](../../COMMERCIAL.md) de pago para empresas que no pueden compartir sus cambios.

Consulta [Las licencias, explicadas](../es/licensing.md) para leer una explicación en español.


## Contribuir

- ¿Encontraste un error? → [Abre un issue](https://github.com/urlvet/urlvet/issues)
- ¿Tienes una pregunta o una idea? → [Inicia una conversación](https://github.com/urlvet/urlvet/discussions)
- ¿Quieres ayudar? → [Guía para contribuir](../es/contributing.md). No hace falta que sepas programar

Si este proyecto te resultó útil, piensa en darle una estrella.

<!-- translated from README.md 1b8341de958e -->
