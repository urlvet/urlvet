# Política de seguridad

<!-- languages -->

[English](../../.github/SECURITY.md) · [中文](../zh/security-policy.md) · **Español** · [Português (Brasil)](../pt-BR/security-policy.md) · [日本語](../ja/security-policy.md) · [Français](../fr/security-policy.md) · [Русский](../ru/security-policy.md) · [Deutsch](../de/security-policy.md) · [한국어](../ko/security-policy.md) · [Bahasa Indonesia](../id/security-policy.md) · [Türkçe](../tr/security-policy.md) · [Tiếng Việt](../vi/security-policy.md)

<!-- /languages -->

Un problema de seguridad es un error en url.vet que alguien podría usar para hacer daño: por ejemplo, para leer información privada o para tomar el control de un servidor. Si encuentras uno, gracias por avisarnos.

## Cómo informar de una vulnerabilidad

**Por favor, cuéntanoslo en privado. No abras un issue ni un pull request públicos**, porque otras personas podrían aprovechar el problema antes de que se corrija.

- **La mejor forma:** [infórmalo en GitHub](https://github.com/urlvet/urlvet/security/advisories/new). Solo pueden verlo las personas que mantienen url.vet.
- **O escribe un correo** a [hi@url.vet](mailto:hi@url.vet) con "Security" en el asunto. Si no recibes respuesta en 3 días, revisa la carpeta de spam y luego vuelve a escribir o usa GitHub.

Por favor, cuéntanos:

- cuál es el problema y qué podría hacer alguien con él
- cómo provocarlo, paso a paso, con un ejemplo si lo tienes
- qué versión probaste y cómo se estaba ejecutando (con Docker, detrás de Cloudflare, etc.)

## Qué pasa después

1. **En un plazo de 3 días,** respondemos para decir que lo hemos recibido.
2. Lo probamos nosotros mismos y te contamos lo que encontramos.
3. Lo corregimos y te mantenemos al tanto. Nuestro objetivo es publicar la corrección en los 30 días siguientes a la confirmación del problema.
4. Publicamos un [aviso de seguridad](https://github.com/urlvet/urlvet/security/advisories), una notificación pública que explica el problema, y pedimos un número oficial (CVE) si es lo bastante grave. Te damos las gracias por tu nombre, salvo que prefieras que no.

Por favor, guarda los detalles para ti hasta que se publique el aviso. Después, puedes escribir sobre ello con toda libertad.

## Qué cuenta

**Sí:** el backend, el sitio web, la extensión de Chrome y los archivos de Docker de este repositorio.

**No:**

- Los ajustes que el sitio web muestra a propósito, como los valores `PUBLIC_*` en `/_app/env.js`
- Los problemas que solo ocurren cuando url.vet está mal configurado, salvo que nuestra propia documentación te dijera que lo hicieras así
- Inundar el sitio con tráfico
- Los informes de herramientas de análisis automático, sin un ejemplo que funcione de verdad

## Si ejecutas tu propia copia

- Mantenla [actualizada](deployment.md#6-actualizaciones). Usa la última versión de la rama `main`.
- Pon delante un proxy como Caddy y no abras a internet los puertos `8080`, `3000`, `6379` ni `9222`. [Despliegue](deployment.md) muestra cómo.
- Si Cloudflare u otro servicio se conecta directamente al backend, necesitas [un ajuste más](configuration.md#ip-del-cliente-y-límite-de-solicitudes).
- Si usas `TRUSTED_PLATFORM`, asegúrate de que solo esa plataforma pueda llegar al backend, por ejemplo con un firewall que solo permita sus rangos de IP.

<!-- translated from .github/SECURITY.md 9b18a62bbfa2 -->
