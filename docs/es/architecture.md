# Cómo funciona url.vet

<!-- languages -->

[English](../architecture.md) · [中文](../zh/architecture.md) · **Español** · [Português (Brasil)](../pt-BR/architecture.md) · [日本語](../ja/architecture.md) · [Français](../fr/architecture.md) · [Русский](../ru/architecture.md) · [Deutsch](../de/architecture.md) · [한국어](../ko/architecture.md) · [Bahasa Indonesia](../id/architecture.md) · [Türkçe](../tr/architecture.md) · [Tiếng Việt](../vi/architecture.md)

<!-- /languages -->

Esta página explica qué pasa cuando compruebas un enlace, qué busca url.vet y cómo decide el veredicto. La primera mitad es para todo el mundo. La sección [Para desarrolladores](#para-desarrolladores) trata del código.

Si encuentras una palabra que no conoces, búscala en el [glosario](glossary.md).

## La versión corta

Le das un enlace a url.vet. Visita la página por ti, hace 21 comprobaciones al mismo tiempo y suma lo que encuentra. Después te da:

- una **puntuación** de 0 a 100; cuanto más alta, más seguro
- un **veredicto**: Seguro (Safe), Sospechoso (Suspicious) o Peligroso (Risky)
- los **motivos**, en inglés sencillo

Ninguna inteligencia artificial toma la decisión. Cada punto viene de una regla que las personas pueden leer.

## Las partes

![Arquitectura de url.vet](../../assets/es/architecture.png)

url.vet está formado por cuatro partes. Cada una se ejecuta en su propio *contenedor*, una caja sellada que mantiene separados los programas:

| Parte | Nombre en Docker | Qué hace |
|---|---|---|
| Sitio web | `urlvet-web` | Las páginas que ves en tu navegador |
| Backend | `urlvet-backend` | El cerebro. Hace las comprobaciones y calcula la puntuación |
| Chrome | `urlvet-chrome` | Un navegador sin ventana. Toma la imagen de la página que ves junto al resultado |
| Caché | `urlvet-valkey` | Una memoria a corto plazo. Guarda los resultados durante 24 horas, así que volver a comprobar el mismo enlace es instantáneo |

Tu navegador carga el sitio web, y luego el sitio web habla con el backend. La [extensión de Chrome](chrome-extension.md) y otros programas también pueden hablar con el backend.

**Solo el backend puede llegar a internet.** Chrome abre páginas que pueden ser peligrosas, así que está encerrado: todo lo que carga pasa por un filtro en el backend. Consulta [Seguridad](security.md#protección-contra-ssrf).

Para hacer sus comprobaciones, el backend se comunica con:

- el sitio web que estás comprobando
- los servidores DNS, que convierten nombres como `example.com` en direcciones
- los datos de registro (RDAP y WHOIS), que dicen cuándo se registró un dominio
- las listas de enlaces maliciosos conocidos. Se descargan con antelación, así que sus dueños no se enteran de qué enlaces compruebas
- Google, solo si quien administra el servidor lo activó. [Lo que ve Google](configuration.md#listas-de-amenazas-también-en-serverenv) depende del servicio

## Qué pasa cuando compruebas un enlace

![Proceso de análisis de url.vet](../../assets/es/pipeline.png)

1. **Ordenar el enlace.** Si escribiste `example.com`, se convierte en `https://example.com`.
2. **Mirar en la caché.** Si alguien comprobó este enlace en las últimas 24 horas, recibes ese resultado al instante.
3. **Seguir los enlaces cortos.** Un enlace como `bit.ly/abc` no te dice nada sobre adónde va. url.vet lo sigue, hasta 10 pasos, y comprueba la página del final. Si no puede encontrar el final, el veredicto no puede ser mejor que Sospechoso.
4. **Hacer 21 comprobaciones al mismo tiempo.** Tienen 15 segundos. Si una es demasiado lenta, el resultado dice cuál falta.
5. **Quitar las falsas alarmas.** Algunas cosas parecen extrañas, pero son normales en sitios conocidos.
6. **Calcular la puntuación y el veredicto.**
7. **Seguir el enlace si lleva a otro lugar.** Algunos enlaces te envían a un sitio web diferente. Lo que importa es dónde terminas, así que url.vet también comprueba esa página. Un sitio web famoso al principio no puede hacer que una página mala al final parezca segura.
8. **Guardar el resultado** durante 24 horas, a menos que haya fallado una comprobación importante.
9. **Mostrarte el resultado.** La imagen de la página se hace por separado y puede aparecer un poco más tarde.

## Cómo se calcula la puntuación

Cada comprobación puede sumar **puntos de confianza** (buenas señales) o **puntos de riesgo** (señales de alerta). Cada total va de 0 a 100.

### Fórmula de la puntuación

```
puntuación = 50 + (confianza − riesgo) ÷ 2
```

Un enlace del que url.vet no sabe nada recibe 50, justo en el medio. Las buenas señales suben la puntuación y las señales de alerta la bajan.

| Puntuación | Veredicto | Qué significa |
|---|---|---|
| 65 a 100 | **Seguro** (Safe) | No se encontró nada preocupante y hay buenas señales |
| 30 a 64 | **Sospechoso** (Suspicious) | Ten cuidado. Algo no encaja o se sabe muy poco |
| 0 a 29 | **Peligroso** (Risky) | Señales de alerta fuertes. No escribas ningún dato |

**Un ejemplo.** Un sitio tiene 80 puntos de confianza y 10 puntos de riesgo. Su puntuación es 50 + (80 − 10) ÷ 2 = 85, así que es Seguro.

**Hay dos cosas que nunca pueden ser Seguras**, por mucha confianza que merezca el sitio web:

- **la descarga de un programa desde un sitio donde cualquiera puede subir archivos**, como GitHub o Google Drive. El sitio es de confianza, pero la persona que subió el archivo quizá no lo sea
- **un enlace corto que no se puede seguir**, porque nadie sabe adónde va

Su puntuación se detiene en 64.

## Qué comprueba url.vet

Las 21 comprobaciones buscan 39 señales, en siete grupos.

**El propio enlace** (8 señales). Estas no necesitan conexión a internet.

1. Usa un número a secas (una dirección IP) en lugar de un nombre
2. Usa *punycode*, una forma de escribir letras extranjeras que puede ocultar un nombre falso
3. Es un enlace corto. En ese caso, se comprueba la página a la que lleva
4. Es muy largo, de más de 150 caracteres
5. Tiene muchas partes, con más de 6 carpetas de profundidad
6. Contiene palabras que los enlaces de phishing usan a menudo, como `login`, `verify`, `secure` o `update`
7. Tiene demasiadas partes antes del nombre de dominio, como en `login.bank.secure.example.com`
8. Tiene letras extranjeras que parecen normales, como la `а` rusa en `аpple.com`

Las señales 4 y 5 no cuentan en contra de los sitios conocidos.

**La conexión** (4 señales)

9. Pasa por muchas direcciones antes de llegar
10. Termina en un sitio web diferente. Esto no cuenta cuando un sitio conocido te envía a otro sitio conocido o a uno propio
11. El sitio exige conexiones seguras (HSTS)
12. La página carga bien o muestra un error

**Los registros de direcciones del dominio, DNS** (3 señales)

13. El dominio tiene servidores de nombres que funcionan
14. Puede recibir correo electrónico
15. El nombre lleva a una dirección real

**El certificado de seguridad** (2 señales). Es lo que hay detrás del candado de tu navegador.

16. Existe, y se hizo para este sitio web
17. Es válido, no ha caducado, viene de un emisor conocido y está registrado públicamente

**La historia y el nombre del dominio** (6 señales)

18. Qué tan popular es el sitio, según una lista del millón más visitado. No estar en la lista cuenta en contra de un sitio solo si es nuevo o si no se conoce su antigüedad
19. La terminación, como `.gov` (de confianza) o una que los estafadores usan mucho. El alojamiento gratuito también cuenta aquí: una página como `someone.github.io` se juzga por sí misma, no por la reputación de GitHub
20. Qué antigüedad tiene el dominio. Menos de 90 días es una señal de alerta, porque los sitios de phishing suelen ser recién creados. Más de un año es una buena señal, y aún mejor después de 3 y 5 años. Algunos países no publican este dato, y entonces no cuenta ni a favor ni en contra
21. Si sus registros de direcciones están firmados digitalmente (DNSSEC)
22. Si el nombre parece un conjunto de letras al azar creado por una computadora
23. Si el nombre imita a uno conocido: uno de los 5000 sitios más visitados mal escrito (`paypa1.com`), o el nombre de una de más de 500 marcas con palabras añadidas (`paypal-login.com`)

**La página** (12 señales)

24. Te pide iniciar sesión, en un sitio nuevo o desconocido
25. Pide datos de tarjetas
26. Pide información personal
27. Tiene un marco oculto, que puede usarse para robar clics o contraseñas
28. Tiene imágenes de rastreo invisibles
29. Su título nombra una marca que no es dueña del dominio. url.vet conoce más de 500 marcas, desde bancos hasta empresas de envíos
30. Un formulario envía lo que escribes a un sitio web diferente
31. Pide una contraseña sin una conexión segura
32. Un script te envía a otro sitio web
33. La empresa de alojamiento ha sustituido la página por una advertencia
34. La página está en una de las carpetas propias de WordPress, donde los delincuentes esconden páginas en sitios hackeados
35. Descarga un programa (`.exe`, `.msi`, `.apk`, `.dmg`, etc.)

**Listas de enlaces maliciosos conocidos** (4 señales)

36. Este enlace exacto ha sido denunciado. Siempre se usa la lista de PhishTank; URLhaus y OpenPhish se pueden activar
37. Otras páginas del mismo sitio han sido denunciadas. Esto solo cuenta cuando una sola persona controla todo el sitio
38. Google Safe Browsing o Web Risk advierte sobre él, si están activados
39. PhishTank lo reconoce cuando se le pregunta directamente. Esto solo ocurre hasta que se carga su lista

---

## Para desarrolladores

### Dónde está el código

```
server/                     el backend, en Go
├── cmd/urlvet/             donde empieza el programa
├── internal/
│   ├── analyzer/           hace las comprobaciones y puntúa el resultado
│   │   ├── analyze.go      el orden de los pasos, los enlaces cortos, la caché
│   │   ├── runner.go       hace las comprobaciones a la vez, con un límite de tiempo
│   │   ├── tasks.go        las 21 comprobaciones
│   │   ├── exceptions.go   falsas alarmas conocidas, que se quitan antes de puntuar
│   │   ├── redirects.go    qué destinos seguir
│   │   └── result.go       puntos, veredicto y motivos
│   ├── handler/            las direcciones web (endpoints) y lo que devuelven
│   │   ├── router.go       la lista de todos los endpoints
│   │   └── middleware/     límite de solicitudes, inicio de sesión de administrador, métricas, registro de solicitudes
│   ├── service/
│   │   ├── checks/         el código de cada comprobación y las conexiones seguras
│   │   ├── screenshot/     las vistas previas y el filtro de Chrome
│   │   ├── cache/          habla con Valkey
│   │   ├── threatfeeds/    listas de enlaces maliciosos y los servicios de Google
│   │   ├── typosquat/      nombres parecidos
│   │   ├── domaininfo/     antigüedad y registro del dominio
│   │   └── rank/           popularidad
│   ├── constants/          marcas, servicios de enlaces cortos, empresas de alojamiento, tiempos de la caché
│   ├── logger/             registros, sin enlaces ni direcciones IP
│   └── admintoken/         tokens de inicio de sesión de administrador
web/
├── website/                el sitio web, en SvelteKit
└── chrome-extension/       la extensión de Chrome
docker/
├── dev/                    versión de desarrollo
└── prod/                   versión normal
docs/                       estas páginas, con una carpeta para cada idioma adicional
```

### Cómo se ejecuta un análisis

- `GET /api/v1/analyze?url=…` llega a `handler/analyze.go`, que llama a `analyzer.Analyze`.
- Cada comprobación es una *tarea* que se ejecuta en su propia goroutine. Las tareas comparten un `Input` de solo lectura y escriben en un `Output` protegido por un bloqueo. Si una falla, las demás continúan.
- El análisis completo tiene 15 segundos. Un destino al que se sigue tiene sus propios 12 segundos, y se siguen dos como máximo.
- Cuando se sigue un destino, la confianza viene solo de donde termina el enlace. El riesgo viene también del propio enlace y de las paradas del camino. El informe los muestra en `redirected_from` y `origin`.
- `applyExceptions` se ejecuta antes que `GenerateResult`, que asigna los puntos y escribe los motivos.
- Un resultado no se guarda en la caché si falló una comprobación que podría cambiar el veredicto.

### Las dos versiones

| | Desarrollo | Normal (producción) |
|---|---|---|
| Se inicia con | `make dev-start` | `make start` |
| Backend | Se reconstruye cuando editas el código | Un solo programa compilado, en Alpine Linux |
| Sitio web | Vite, en el puerto 5173 | Archivos ya preparados que sirve Caddy, en el puerto 3000 |
| Puerto 6379 de la caché | Abierto a tu propia computadora | Cerrado |

Docker usa dos redes. `urlvet-net` conecta el sitio web, el backend y la caché. `urlvet-chrome-net` conecta solo Chrome y el backend, y no tiene acceso a internet.

Para ejecutar cualquiera de las dos versiones, consulta [Instalación](setup.md). Para conocer las razones de estas elecciones, consulta [Decisiones de diseño](design-decisions.md).

<!-- translated from docs/architecture.md cf31c081ad68 -->
