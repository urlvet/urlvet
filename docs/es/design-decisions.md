# Decisiones de diseño

<!-- languages -->

[English](../design-decisions.md) · [中文](../zh/design-decisions.md) · **Español** · [Português (Brasil)](../pt-BR/design-decisions.md) · [日本語](../ja/design-decisions.md) · [Français](../fr/design-decisions.md) · [Русский](../ru/design-decisions.md) · [Deutsch](../de/design-decisions.md) · [한국어](../ko/design-decisions.md) · [Bahasa Indonesia](../id/design-decisions.md) · [Türkçe](../tr/design-decisions.md) · [Tiếng Việt](../vi/design-decisions.md)

<!-- /languages -->

Esta página explica por qué url.vet funciona como funciona. Cada parte dice qué elegimos, por qué y qué nos cuesta.

## Cómo juzga los enlaces

### Sin inteligencia artificial

**Qué:** url.vet usa reglas que escribieron personas. Ningún modelo de IA ni de aprendizaje automático decide el veredicto.

**Por qué:** queremos que cada veredicto venga con motivos que puedas entender y comprobar. Un modelo de IA podría detectar más, pero a menudo no puede decir *por qué* marcó un enlace, y entonces solo te quedaría creerle.

**El coste:** páginas de phishing muy ingeniosas, que parecen correctas en todo, pueden colarse. Si algún día añadimos aprendizaje automático, será una señal más entre las otras, no un sustituto.

### Enlaces cortos: comprobar adónde llevan

**Qué:** con un enlace corto como `bit.ly/abc`, url.vet busca la página real y la comprueba. Si no la encuentra, el veredicto no puede ser mejor que Sospechoso (Suspicious).

**Por qué:** un enlace corto no dice nada sobre su destino. Y como bit.ly en sí es un sitio popular y de confianza, todos los enlaces cortos parecerían seguros si solo juzgáramos bit.ly.

### Redirecciones: juzgar la página en la que terminas

**Qué:** algunos enlaces abren un sitio web y luego te envían a otro. url.vet toma las buenas señales solo de la *última* página, pero las señales de alerta de todos los pasos.

**Por qué:** escribes tu contraseña en la última página, así que esa es la que tiene que ganarse tu confianza. Un enlace que empieza en google.com puede terminar en cualquier parte. Pero si el propio enlace era engañoso, una página limpia al final no lo justifica.

**Detalles:**

- Moverse dentro de un mismo sitio o empresa, como de zoom.us a zoom.com, no cuenta como salir.
- Si el enlace está en una lista de enlaces maliciosos conocidos, es Peligroso (Risky) termine donde termine.
- Cuando un sitio *desconocido* envía a url.vet a uno *famoso*, url.vet no se fía. Los estafadores lo hacen a propósito: envían a los analizadores a google.com y a las personas reales a la página falsa. El salto cuenta en contra del enlace.
- Cuando un sitio desconocido lleva a otro, url.vet lo sigue, y la parada adicional cuenta como señal de alerta.

### Algunas cosas no pueden llamarse seguras

**Qué:** dos hallazgos detienen la puntuación en 64 (Sospechoso, Suspicious) en lugar de restar puntos: la descarga de un programa desde un sitio donde cualquiera puede subir archivos, y un enlace corto que no se puede seguir.

**Por qué:** GitHub es un sitio de confianza, pero un programa en GitHub solo es tan de fiar como el desconocido que lo subió. El buen nombre de GitHub aporta tantos puntos que restar unos pocos no cambiaría nada. Un tope dice lo que de verdad queremos decir: no podemos prometer que esto sea seguro.

### Alojamiento gratuito: juzgar cada sitio por sí mismo

**Qué:** un sitio como `something.weebly.com` no se beneficia de la antigüedad ni de la popularidad de Weebly.

**Por qué:** cualquiera puede crear uno en minutos. Antes de esta regla, `xfinitylogin.weebly.com`, una página de inicio de sesión falsa, se calificaba como Seguro (Safe) porque Weebly es antiguo y popular.

### Nombres de marcas: estrictos y flexibles

**Qué:** algunas expresiones, como "PayPal", cuentan en cualquier parte del título de una página. Otras, como "Santander" o "Amazon", cuentan solo si la página te pide iniciar sesión o pagar, o si está en un alojamiento gratuito.

**Por qué:** "Facebook" encima de un formulario de inicio de sesión en un sitio desconocido es una señal fuerte de phishing. Pero Santander también es una ciudad, y el Amazonas (Amazon en inglés) también es una selva. Separar los nombres detecta las falsificaciones sin acusar a los blogs de viajes. Los sitios conocidos pueden mencionar cualquier marca, salvo que sean lugares donde cualquiera puede publicar.

## Privacidad

### Las listas de amenazas se descargan

**Qué:** url.vet descarga listas de enlaces maliciosos conocidos y busca en su propia copia, en lugar de preguntar al dueño de la lista por cada enlace.

**Por qué:** es instantáneo, siempre funciona y nadie se entera de qué enlaces compruebas. Cuando preguntábamos a PhishTank por cada enlace, rechazaba unas tres de cada cuatro solicitudes por ser demasiado frecuentes.

**El coste:** nuestra copia puede tener hasta 6 horas de antigüedad y no incluye denuncias que PhishTank aún no ha confirmado.

Desde el principio solo están activadas las listas cuyas normas lo permiten. Consulta [quién puede usar cada lista](configuration.md#listas-de-amenazas-también-en-serverenv).

### Google Safe Browsing no recibe tu enlace

**Qué:** url.vet envía a Google solo los primeros caracteres de una versión codificada del enlace. Google devuelve todo lo que empieza igual, y url.vet busca la coincidencia por su cuenta.

**Por qué:** nuestra página de privacidad promete decir adónde van tus enlaces. De esta forma, Google no puede saber cuál comprobaste. Construirlo costó más trabajo que enviar el enlace, pero vale la pena.

### Los registros omiten cosas

**Qué:** los registros de url.vet contienen solo el nombre del sitio, no el enlace completo, y ninguna dirección IP.

**Por qué:** los enlaces completos pueden contener información privada, como un código para restablecer una contraseña.

---

## Para desarrolladores

### Go para el backend

La mayor parte de un análisis es esperar a otros servidores. Go facilita esperar a muchos a la vez y seguir adelante si una comprobación falla de golpe. El resultado es un único programa pequeño sin nada más que instalar.

### Las 21 comprobaciones empiezan juntas

La comprobación más lenta decide el tiempo total, sea cual sea el orden. Ejecutar primero las rápidas y saltarse otras haría el código más difícil de seguir y ahorraría poco.

El coste es que cada análisis hace todo el trabajo, incluso cuando una comprobación temprana ya lo ha resuelto. Las vistas previas de las páginas son la excepción: son una solicitud aparte, que solo se hace cuando alguien quiere una.

### Una solicitud para tres comprobaciones

Las redirecciones, HSTS y el estado de la página salen de la misma respuesta, así que `httpCombinedTask` la obtiene una sola vez. HSTS se lee de la respuesta del propio sitio analizado, no de la última parada, porque una descarga desde github.com termina en un servidor de almacenamiento que no lo envía.

### Valkey en lugar de una base de datos

url.vet solo necesita buscar rápido «este enlace → este resultado» y olvidarlo al cabo de un día. Una caché hace justo eso. El coste es que no hay un historial de comprobaciones a largo plazo. Para eso haría falta una base de datos, que está en nuestra lista de ideas.

### SvelteKit para el sitio web

El mismo código se puede compilar de dos maneras. Cuando lo alojas tú, es una carpeta de archivos ya preparados que sirve Caddy, sin nada adicional que ejecutar o actualizar. En url.vet se ejecuta en un servidor, lo que permite que los enlaces compartidos muestren una imagen de vista previa.

En ambos casos, el navegador del visitante habla directamente con el backend. Por eso el backend debe permitir la dirección del sitio web (`CORS_ALLOWED_ORIGINS`).

### Nuestro propio Chrome para las vistas previas

Ejecutamos Chrome nosotros mismos y lo controlamos con una biblioteca llamada chromedp, en lugar de pagar un servicio de capturas de pantalla. No cuesta nada por imagen, y ninguna otra empresa se entera de qué páginas se comprueban. El coste son unos 300 MB de memoria o más.

### Gin para la API

Gin es una biblioteca de Go muy usada que gestiona las direcciones web y los pasos comunes, como los límites de solicitudes. Sin ella, tendríamos que escribirlos nosotros.

### slog para los registros

`slog` forma parte de Go, así que no añade nada que instalar. Todo el registro pasa por `internal/logger`, que elimina los datos privados en un solo lugar. Los registros son texto en color en desarrollo y JSON en los demás casos.

### La licencia AGPL-3.0

Cualquiera puede usar y modificar url.vet gratis. Si una empresa ofrece una versión modificada como servicio, debe compartir sus cambios, así que las mejoras siguen al alcance de todo el mundo. Las empresas que no pueden hacerlo pueden comprar una [licencia comercial](../../COMMERCIAL.md).

<!-- translated from docs/design-decisions.md ebf5f0608ac1 -->
