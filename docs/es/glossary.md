# Glosario

<!-- languages -->

[English](../glossary.md) · [中文](../zh/glossary.md) · **Español** · [Português (Brasil)](../pt-BR/glossary.md) · [日本語](../ja/glossary.md) · [Français](../fr/glossary.md) · [Русский](../ru/glossary.md) · [Deutsch](../de/glossary.md) · [한국어](../ko/glossary.md) · [Bahasa Indonesia](../id/glossary.md) · [Türkçe](../tr/glossary.md) · [Tiếng Việt](../vi/glossary.md)

<!-- /languages -->

Explicaciones cortas y sencillas de las palabras que se usan en url.vet y en su documentación, de la A a la Z.

## A

**AGPL-3.0**: la licencia de url.vet. Puedes usar, modificar y compartir url.vet gratis. Si ofreces una versión modificada como servicio para otras personas, debes compartir tus cambios con ellas.

**Alojamiento propio (self-hosting)**: ejecutar tu propia copia de un servicio en tu computadora o en tu servidor.

**Analizador (analyzer)**: la parte de url.vet que hace todas las comprobaciones de un enlace y reúne los resultados.

**Antigüedad del dominio**: cuánto tiempo hace que se registró un dominio. Los sitios de phishing suelen tener solo días o semanas. Menos de 90 días es una señal de alerta, y más de un año es una buena señal.

**API**: una forma de que un programa use otro. El sitio web de url.vet usa la API de url.vet para comprobar enlaces, y tus propios programas también pueden hacerlo. Consulta la [referencia de la API](api.md).

**Ataque homógrafo**: usar letras que se ven iguales para falsificar un nombre. En `аpple.com`, la primera letra es una `а` rusa, así que es un sitio web diferente.

## B

**Backend**: la parte de url.vet que se ejecuta en el servidor y hace el trabajo. No la ves directamente.

## C

**Caché**: una memoria a corto plazo. url.vet guarda los resultados terminados durante 24 horas, así que volver a comprobar el mismo enlace es instantáneo. Un *acierto de caché* (cache hit) significa que el resultado ya estaba ahí. Un *fallo de caché* (cache miss) significa que url.vet tiene que comprobar el enlace.

**Caddy**: un programa que recibe a los visitantes de un sitio web y les da una conexión segura `https://`.

**Certificado (certificado TLS o SSL)**: el documento de identidad digital de un sitio web. Hace posible el candado de tu navegador. Tener uno no demuestra que un sitio sea honesto, porque los estafadores también pueden conseguirlos.

**Certificate Transparency (registro CT)**: un registro público de todos los certificados. Que uno no aparezca en él es un poco inusual.

**Chrome sin ventana (headless Chrome)**: un navegador Chrome sin ventana. url.vet lo usa para tomar una imagen de una página, para que no tengas que abrirla.

**Combo-squatting**: añadir palabras al nombre de una marca para que un dominio falso parezca real, como `paypal-login.com`. url.vet busca más de 500 nombres de marcas usados de esta forma.

**Contenedor**: una caja sellada que contiene un programa y todo lo que necesita. url.vet se ejecuta en cuatro. Consulta *Docker*.

**CORS**: una regla de los navegadores sobre qué sitios web pueden usar una API. Si tu propio sitio web no está permitido, sus comprobaciones fallan. Consulta [el ajuste](configuration.md#general).

## D

**Dirección IP**: el número que identifica una conexión en internet, como `93.184.216.34`. Los sitios web honestos usan un nombre, así que un enlace que solo tiene un número es una señal de alerta.

**DNS**: la guía telefónica de internet. Convierte un nombre como `example.com` en el número que usan las computadoras.

**DNSSEC**: una firma digital en los registros DNS que demuestra que nadie los cambió. Tenerla es una buena señal. No tenerla no significa nada, porque la mayoría de los sitios honestos no la tienen.

**Docker**: un programa gratuito que ejecuta otros programas en contenedores, para que no tengas que instalar cada parte por separado.

**Dominio**: el nombre de un sitio web, como `example.com`.

**Dominio registrable**: la parte de una dirección que alguien registró y que le pertenece. En `mail.google.co.uk` es `google.co.uk`. Los desarrolladores también lo llaman *eTLD+1*.

## E

**Endpoint**: una dirección web de una API que hace una sola tarea. `/api/v1/analyze` comprueba un enlace.

**Enlace corto**: una dirección corta que te envía a otra más larga, como `bit.ly/abc`. No puedes ver adónde va, así que url.vet lo sigue y comprueba la página real.

**Entropía**: qué tan aleatorio parece un texto. `xq2k9f.net` parece más aleatorio que `sunflower.net`. Los delincuentes suelen dejar que una computadora invente sus nombres de dominio.

**eTLD+1**: consulta *Dominio registrable*.

## F

**Falso positivo**: una falsa alarma. Un sitio honesto que url.vet marca como Sospechoso (Suspicious) o Peligroso (Risky), a menudo porque es nuevo.

**Firewall**: un guardián que decide qué conexiones pueden llegar a una computadora.

## G

**Goroutine**: una tarea pequeña dentro de un programa escrito en Go. Se pueden ejecutar muchas a la vez. url.vet usa una para cada una de sus 21 comprobaciones.

## H

**Hash**: una versión codificada de un texto. El mismo texto siempre da el mismo hash, pero no se puede volver a convertir el hash en el texto. url.vet guarda un hash de la contraseña de administrador en lugar de la contraseña.

**HSTS**: una forma de que un sitio web les diga a los navegadores que usen siempre una conexión segura. Tenerlo es una buena señal pequeña.

## I

**iframe**: una página que se muestra dentro de otra. Uno *oculto* puede usarse para robar clics o cargar algo dañino sin que te des cuenta.

**Incoincidencia de marca (brand mismatch)**: cuando el título de una página nombra a una empresa, pero el dominio no le pertenece. Por ejemplo, una página titulada "PayPal Login" en `my-shop-site.com`.

## L

**Límite de solicitudes (rate limit)**: cuántas solicitudes puede hacer un visitante en un tiempo determinado. En url.vet son 20 por minuto.

**Lista de amenazas (threat list o threat feed)**: una lista de enlaces que ya se han denunciado como peligrosos.

**Localhost**: «esta computadora». `http://localhost:3000` abre un sitio web que se ejecuta en la computadora que estás usando, y nadie más puede abrirlo.

**LRU (least recently used, «usado menos recientemente»)**: una regla para cuando la caché está llena. Primero se elimina lo que lleva más tiempo sin usarse.

## M

**Middleware**: código que se ejecuta antes o después de cada solicitud, por ejemplo para contar solicitudes o comprobar una contraseña.

**Motivo (reason)**: una frase del resultado que explica algo que encontró url.vet. Puede ser bueno, malo o neutral.

## N

**Normalizar**: ordenar un enlace para que la misma dirección se escriba siempre igual. `Example.com` se convierte en `https://example.com`.

## O

**OpenPhish**: una lista de enlaces de phishing. Su versión gratuita es solo para investigación personal o académica, así que está desactivada a menos que la actives.

## P

**Página de administración (admin page)**: una página privada en `/admin` donde quien administra url.vet puede ver las comprobaciones recientes, los errores y los informes. Necesita una contraseña.

**Phishing**: engañar a las personas para que entreguen contraseñas, números de tarjeta u otra información privada, normalmente con un sitio web falso.

**PhishTank**: una lista pública de enlaces de phishing que denuncian y revisan voluntarios. url.vet la descarga cada 6 horas.

**Plataforma de alojamiento**: un servicio donde cualquiera puede poner un sitio web, como GitHub Pages, Vercel o Weebly. Cada sitio tiene ahí su propio nombre, como `someone.github.io`. url.vet lo juzga por sí mismo, no por el buen nombre de la plataforma.

**Proxy**: un programa que está entre los visitantes y un servidor y transmite los mensajes. Un *proxy inverso* como Caddy es la puerta de entrada de un sitio web.

**Puerto**: una puerta numerada en una computadora. Cada programa usa la suya. El sitio web de url.vet usa la 3000 y su backend la 8080.

**Puesto (rank)**: qué tan popular es un sitio web, según la lista de Tranco del millón de sitios más visitados.

**Puntuación (score)**: un número de 0 a 100. Cuanto más alto, más seguro. Consulta [cómo se calcula](architecture.md#cómo-se-calcula-la-puntuación).

**Puntuación de confianza (trust score)**: el total de todas las buenas señales, de 0 a 100.

**Puntuación de riesgo (risk score)**: el total de todas las señales de alerta, de 0 a 100.

**Punycode**: una forma de escribir nombres con letras como `ü` usando solo letras simples. `münchen.de` se convierte en `xn--mnchen-3ya.de`. Es útil, pero también puede ocultar un nombre falso.

## R

**RDAP**: la forma moderna de consultar cuándo se registró un dominio y con qué empresa. Si un dominio no tiene datos en RDAP, url.vet usa *WHOIS*.

**Redirección**: cuando una dirección te envía a otra. Una *cadena de redirecciones* es la lista de todas las paradas del camino.

**Registro MX**: dice dónde recibe correo electrónico un dominio. Un dominio sin él no puede recibir correo, lo que es algo inusual en una empresa real.

**Registro NS**: dice qué servidores guardan los registros DNS de un dominio. Si falta, el dominio está estropeado, caducado o sin usar.

**Registros (logs)**: los mensajes que escribe un programa mientras funciona. Te ayudan a averiguar qué salió mal.

**Repositorio (repo)**: la carpeta que contiene el código de un proyecto y su historial.

## S

**Safe Browsing**: la lista de sitios web peligrosos de Google. url.vet puede usarla si añades una clave gratuita, solo para uso no comercial. Google recibe solo un fragmento corto y codificado del enlace, no el enlace en sí. Allí donde se muestre su respuesta, Google exige el texto "Advisory provided by Google" (aviso proporcionado por Google).

**Señal (signal)**: una cosa que mira url.vet, como «este dominio tiene 3 días». Hay 39.

**Servicio de enlaces cortos (URL shortener)**: un servicio que crea enlaces cortos. url.vet conoce más de 2000.

**SSRF (server-side request forgery)**: engañar a un servidor para que abra direcciones privadas dentro de su propia red. [Cómo lo evita url.vet](security.md#protección-contra-ssrf).

**Subdominio**: un nombre delante de un dominio. En `mail.example.com`, es `mail`.

## T

**Tarea (task)**: una de las 21 comprobaciones, tal como se llama en el código.

**TLD (dominio de nivel superior)**: la terminación de un dominio, como `.com` o `.org`. Algunas, como `.gov`, solo se dan a ciertas organizaciones, así que son de confianza. Otras son baratas y populares entre los estafadores.

**TLS**: la tecnología que hace privada una conexión. Es la «s» de `https`.

**Token**: un pase temporal. Después de iniciar sesión como administrador, recibes uno que dura 24 horas.

**Typosquatting**: registrar una versión mal escrita de un nombre famoso, como `paypa1.com`, y esperar que nadie se dé cuenta.

## U

**URL**: una dirección web, como `https://example.com/page`. En el lenguaje cotidiano, un enlace.

**URL final**: la dirección en la que terminas después de todas las redirecciones.

**URLhaus**: una lista de enlaces que propagan programas dañinos. La clave es gratuita para uso sin ánimo de lucro.

## V

**Valkey**: el programa que url.vet usa como caché. Funciona igual que Redis.

**Variable de entorno**: otro nombre para un ajuste. url.vet las lee de archivos llamados `.env`. Consulta [Configuración](configuration.md).

**Veredicto (verdict)**: la respuesta de url.vet sobre un enlace:

| Puntuación | Veredicto |
|---|---|
| 65 a 100 | **Seguro** (Safe) |
| 30 a 64 | **Sospechoso** (Suspicious) |
| 0 a 29 | **Peligroso** (Risky) |

**Volumen**: una zona de almacenamiento que administra Docker. Su contenido se conserva cuando se sustituye un contenedor.

## W

**Web Risk**: la lista de sitios web peligrosos de Google para empresas. Necesita una cuenta de facturación. A diferencia de Safe Browsing, Google recibe el enlace completo.

**WHOIS**: la forma más antigua de consultar cuándo se registró un dominio. Consulta *RDAP*.

<!-- translated from docs/glossary.md b9f4b4cd9c8a -->
