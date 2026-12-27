# Despliegue

<!-- languages -->

[English](../deployment.md) · [中文](../zh/deployment.md) · **Español** · [Português (Brasil)](../pt-BR/deployment.md) · [日本語](../ja/deployment.md) · [Français](../fr/deployment.md) · [Русский](../ru/deployment.md) · [Deutsch](../de/deployment.md) · [한국어](../ko/deployment.md) · [Bahasa Indonesia](../id/deployment.md) · [Türkçe](../tr/deployment.md) · [Tiếng Việt](../vi/deployment.md)

<!-- /languages -->

Esta página te muestra cómo poner url.vet en un servidor, para que otras personas puedan usarlo en tu propia dirección web con una conexión segura `https://`.

Se tarda aproximadamente una hora. Escribirás comandos en el servidor, pero puedes copiarlos todos de aquí. Si solo quieres tener url.vet en tu propia computadora, sigue mejor la página [Instalación](setup.md).

## Qué necesitas

- **Un servidor.** Es una computadora que está siempre encendida, alquilada a una empresa como DigitalOcean o Hetzner. Elige uno con Ubuntu 22.04 (o Debian 12) o posterior y al menos 2 GB de memoria.
- **Un nombre de dominio**, como `yourdomain.com`.
- **Docker** en el servidor, versión 24 o posterior. Sigue las [instrucciones de Docker](https://docs.docker.com/engine/install/).
- **git**, **make** y **openssl**: `sudo apt install -y git make openssl`

### Apunta tu dominio al servidor

Necesitas dos direcciones, una para el sitio web y otra para el backend, que hace las comprobaciones:

| Dirección | Para qué se usa |
|---|---|
| `yourdomain.com` | El sitio web |
| `api.yourdomain.com` | El backend (la API) |

En el lugar donde administras tu dominio, abre los ajustes de DNS y añade un **registro A** para cada una, con la dirección IP de tu servidor como valor. Puede tardar entre unos minutos y una hora en funcionar.

En toda esta página, sustituye `yourdomain.com` por tu propio dominio.

---

## 1. Clonar y configurar

Conéctate a tu servidor con `ssh` y descarga url.vet:

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

**Crea el archivo de ajustes del backend:**

```bash
cp server/.env.example server/.env
```

Ábrelo con `nano server/.env` y cambia estas cinco líneas. Deja las demás como están. Para guardar, pulsa `Ctrl+O` y luego `Enter`. Para cerrar, pulsa `Ctrl+X`.

```env
ENV=PROD
CORS_ALLOWED_ORIGINS=https://yourdomain.com
ADMIN_PASSWORD_HASH='<el hash de tu contraseña>'
ADMIN_JWT_SECRET=<una clave secreta aleatoria>
LOG_DIR=data/logs
```

| Ajuste | Qué poner |
|---|---|
| `ENV` | `PROD`, para un servidor real |
| `CORS_ALLOWED_ORIGINS` | La dirección de tu sitio web, con `https://` y sin `/` al final |
| `ADMIN_PASSWORD_HASH` | Una versión codificada de tu contraseña de administrador. Consulta [cómo crearla](security.md#crear-la-contraseña) |
| `ADMIN_JWT_SECRET` | Lo que muestra `openssl rand -hex 32` |
| `LOG_DIR` | `data/logs`, para que tus registros se conserven cuando actualices |

**Crea una contraseña para la caché.** Este comando crea una aleatoria y la guarda:

```bash
echo "CACHE_PASSWORD=$(openssl rand -hex 32)" > docker/prod/.env
```

**Dile al sitio web dónde está el backend:**

```bash
echo "PUBLIC_BASE_URL=https://api.yourdomain.com/api/v1" > web/website/.env
```

No te saltes este paso. Sin él, el sitio web se abre, pero todas las comprobaciones fallan.

**Añade más listas de amenazas (opcional).** url.vet ya usa la lista de enlaces de phishing conocidos de PhishTank. Puedes añadir otras con claves gratuitas. Consulta [Listas de amenazas](configuration.md#listas-de-amenazas-también-en-serverenv) y revisa las reglas de cada una sobre quién puede usarla.

> **Mantén en privado tus claves secretas.** Tus ajustes se copian en las imágenes de Docker cuando se construye url.vet. No subas la imagen del backend a un lugar público como Docker Hub.

---

## 2. Iniciar url.vet

```bash
make start
```

La primera vez tarda unos minutos. Inicia cuatro partes, llamadas contenedores: el sitio web, el backend, la caché y un navegador Chrome que toma las vistas previas de las páginas.

Comprueba que las cuatro están en ejecución:

```bash
docker compose -f docker/prod/docker-compose.prod.yml ps
```

Deberías ver `urlvet-web`, `urlvet-backend`, `urlvet-valkey` y `urlvet-chrome`. Después, comprueba que el backend responde:

```bash
curl http://localhost:8080/health
```

Deberías ver `{"status":"ok"}`. Si no, consulta [Solución de problemas](troubleshooting.md).

---

## 3. Proxy inverso (Caddy)

url.vet ya está funcionando, pero solo dentro de tu servidor. Un *proxy inverso* es la puerta de entrada: recibe a los visitantes en tu dirección web, establece la conexión segura `https://` y los pasa a url.vet.

Recomendamos [Caddy](https://caddyserver.com), porque obtiene y renueva los certificados de seguridad por ti.

**Instala Caddy** en el propio servidor, no en Docker:

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install caddy
```

**Indícale tus dos direcciones.** Abre sus ajustes con `sudo nano /etc/caddy/Caddyfile`, borra lo que haya y pega esto, con tu propio dominio:

```
yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080
}
```

**Carga los ajustes nuevos:**

```bash
sudo systemctl reload caddy
```

Ahora abre `https://yourdomain.com` y comprueba un enlace. La primera visita puede tardar unos segundos mientras Caddy obtiene el certificado.

A continuación, [configura el firewall](#5-firewall). Sáltate la siguiente parte, a menos que uses Cloudflare.

### Detrás de Cloudflare

Solo necesitas esto si usas Cloudflare con la nube naranja activada.

**Por qué:** en ese caso, los visitantes llegan a tu servidor a través de Cloudflare, así que Caddy ve las direcciones de Cloudflare en lugar de las suyas. url.vet limita cuántas solicitudes puede hacer cada dirección, de modo que personas que no se conocen compartirían un mismo límite y se bloquearían entre sí. Estos ajustes transmiten la dirección real de cada visitante.

Usa esto como tu Caddyfile completo. Necesita Caddy 2.7 o posterior:

```
{
    servers {
        # Rangos de Cloudflare, de https://www.cloudflare.com/ips/ (casi nunca
        # cambian; revisa esa página cuando actualices).
        trusted_proxies static 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32
        client_ip_headers CF-Connecting-IP
    }
}

yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080 {
        # {client_ip} es CF-Connecting-IP en las solicitudes que llegan de
        # Cloudflare, y la dirección que se conecta en todas las demás. Así, una
        # solicitud enviada directamente al servidor no puede fingir otra IP.
        header_up X-Forwarded-For {client_ip}
    }
}
```

Después, ejecuta `sudo systemctl reload caddy`. No tienes que cambiar nada en url.vet.

- **No uses `TRUSTED_PLATFORM=cloudflare`** con esta configuración. Permitiría que cualquiera que se conecte directamente a tu servidor falsifique su dirección.
- La lista de direcciones de Cloudflare casi nunca cambia, pero compárala con [su página](https://www.cloudflare.com/ips/) cuando actualices. Si compilas Caddy con el módulo [caddy-cloudflare-ip](https://github.com/WeidiDeng/caddy-cloudflare-ip), `trusted_proxies cloudflare` mantiene la lista al día por ti.

---

## 4. Alternativa con nginx

Sáltate esto si usas Caddy. Si ya usas nginx, utiliza estos ajustes en su lugar:

```nginx
server {
    listen 80;
    server_name yourdomain.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

server {
    listen 443 ssl;
    server_name api.yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/api.yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        # Obligatorio: sin esto, nginx transmite cualquier X-Forwarded-For que
        # haya enviado el cliente, y el backend lee ese encabezado primero.
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

Obtén los certificados con [Certbot](https://certbot.eff.org), que es gratuito:

```bash
sudo certbot --nginx -d yourdomain.com -d api.yourdomain.com
```

**Si usas Cloudflare**, nginx también necesita conocer la dirección real de cada visitante. Usa su [módulo realip](https://nginx.org/en/docs/http/ngx_http_realip_module.html): añade una línea `set_real_ip_from` por cada [rango de Cloudflare](https://www.cloudflare.com/ips/) y luego `real_ip_header CF-Connecting-IP;`.

---

## 5. Firewall

Un firewall decide qué *puertos* de tu servidor, es decir, qué puertas, están abiertos a internet. Los visitantes solo necesitan dos: **80** y **443**. Tú también necesitas el **22** para conectarte al servidor. Todo lo demás debe estar cerrado.

**Usa el firewall del panel de control de tu empresa de alojamiento.** Permite el tráfico entrante en los puertos 22, 80 y 443, y bloquea el resto. Deja abierto el tráfico saliente, porque url.vet tiene que visitar los sitios que comprueba.

> **El firewall propio de Linux (UFW) no basta aquí.** Docker lo esquiva, así que los puertos 8080 y 3000 siguen abiertos aunque UFW diga que están cerrados.

Si tu empresa de alojamiento no tiene firewall, cierra esos dos puertos en `docker/prod/docker-compose.prod.yml`. Cambia `"8080:8080"` por `"127.0.0.1:8080:8080"` y `"3000:80"` por `"127.0.0.1:3000:80"`, y ejecuta `make start`. Caddy y nginx todavía pueden llegar a ellos, porque están en el mismo servidor. Si más adelante un `git pull` se queja de este archivo, ejecuta `git stash`, `git pull` y `git stash pop` para actualizar y conservar tu cambio.

También puedes usar UFW para todo lo que está fuera de Docker. Permite primero el puerto 22, o te quedarás fuera de tu propio servidor:

```bash
sudo ufw allow 22/tcp    # tu propia conexión al servidor
sudo ufw allow 80/tcp    # http
sudo ufw allow 443/tcp   # https
sudo ufw enable
```

**Si usas `TRUSTED_PLATFORM`, asegúrate de que solo esa plataforma pueda llegar al backend, por ejemplo con un firewall que permita únicamente sus rangos de IP.** La mayoría de la gente no usa este ajuste. Es para cuando un servicio como Cloudflare se conecta directamente al backend, sin Caddy ni nginx en tu servidor. Para Cloudflare, permite los puertos 80 y 443 solo desde [las direcciones de Cloudflare](https://www.cloudflare.com/ips/). De lo contrario, cualquiera que descubra la dirección IP de tu servidor puede falsificar la suya y saltarse el límite de solicitudes.

---

## 6. Actualizaciones

1. Lee el [registro de cambios](../../CHANGELOG.md) (en inglés) para ver las novedades.
2. Si cambia el número del medio de la versión, por ejemplo de `0.4` a `0.5`, primero [haz una copia de seguridad](maintenance.md#copias-de-seguridad-y-restauración). Puede que estas versiones te pidan cambiar algún ajuste.
3. Actualiza:

```bash
git pull
make start
```

El sitio deja de estar disponible un momento mientras se reinicia.

Para actualizar solo el backend:

```bash
docker compose -f docker/prod/docker-compose.prod.yml up -d --build backend
```

---

## 7. Supervisión

Para ver qué está haciendo url.vet ahora mismo, ejecuta esto y pulsa `Ctrl+C` para salir:

```bash
make logs
```

Si usas [Prometheus](https://prometheus.io) para dibujar gráficos de tus servidores, puede leer los números de url.vet en `http://localhost:8080/metrics`. Esa dirección solo funciona desde el propio servidor o desde una red privada; cualquier otra persona recibe una página de «no encontrado». La [página de rendimiento](performance.md#métricas-de-prometheus) enumera esos números.

## ¿Y ahora qué?

- [Mantenimiento](maintenance.md): copias de seguridad, registros y borrado de resultados guardados
- [Solución de problemas](troubleshooting.md): cuando algo no funciona

<!-- translated from docs/deployment.md 9452ddd9fb4c -->
