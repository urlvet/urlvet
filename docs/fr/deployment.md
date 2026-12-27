# Déploiement

<!-- languages -->

[English](../deployment.md) · [中文](../zh/deployment.md) · [Español](../es/deployment.md) · [Português (Brasil)](../pt-BR/deployment.md) · [日本語](../ja/deployment.md) · **Français** · [Русский](../ru/deployment.md) · [Deutsch](../de/deployment.md) · [한국어](../ko/deployment.md) · [Bahasa Indonesia](../id/deployment.md) · [Türkçe](../tr/deployment.md) · [Tiếng Việt](../vi/deployment.md)

<!-- /languages -->

Cette page vous montre comment mettre url.vet sur un serveur, pour que d'autres personnes puissent l'utiliser à votre propre adresse web, avec une connexion `https://` sécurisée.

Cela prend environ une heure. Vous taperez des commandes sur le serveur, mais vous pouvez toutes les copier d'ici. Si vous voulez url.vet seulement sur votre ordinateur, suivez plutôt l'[Installation](setup.md).

## Ce qu'il vous faut

- **Un serveur.** C'est un ordinateur toujours allumé, loué à une entreprise comme DigitalOcean ou Hetzner. Choisissez-en un avec Ubuntu 22.04 (ou Debian 12) ou plus récent et au moins 2 Go de mémoire.
- **Un nom de domaine**, comme `yourdomain.com`.
- **Docker** sur le serveur, en version 24 ou plus récente. Suivez les [instructions de Docker](https://docs.docker.com/engine/install/).
- **git**, **make** et **openssl** : `sudo apt install -y git make openssl`

### Faire pointer votre domaine vers le serveur

Il vous faut deux adresses, une pour le site web et une pour le backend qui fait les vérifications :

| Adresse | Sert à |
|---|---|
| `yourdomain.com` | Le site web |
| `api.yourdomain.com` | Le backend (l'API) |

Là où vous gérez votre domaine, ouvrez les réglages DNS et ajoutez un **enregistrement A** pour chacune, avec l'adresse IP de votre serveur comme valeur. Il faut de quelques minutes à une heure pour que cela fonctionne.

Partout sur cette page, remplacez `yourdomain.com` par votre propre domaine.

---

## 1. Cloner et configurer

Connectez-vous à votre serveur avec `ssh`, puis téléchargez url.vet :

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

**Créez le fichier de configuration du backend :**

```bash
cp server/.env.example server/.env
```

Ouvrez-le avec `nano server/.env` et modifiez ces cinq lignes. Laissez les autres telles quelles. Pour enregistrer, appuyez sur `Ctrl+O`, puis sur `Enter` (Entrée). Pour fermer, appuyez sur `Ctrl+X`.

```env
ENV=PROD
CORS_ALLOWED_ORIGINS=https://yourdomain.com
ADMIN_PASSWORD_HASH='<le hash de votre mot de passe>'
ADMIN_JWT_SECRET=<un secret aléatoire>
LOG_DIR=data/logs
```

| Paramètre | Ce qu'il faut y mettre |
|---|---|
| `ENV` | `PROD`, pour un vrai serveur |
| `CORS_ALLOWED_ORIGINS` | L'adresse de votre site web, avec `https://` et sans `/` à la fin |
| `ADMIN_PASSWORD_HASH` | Une version brouillée de votre mot de passe administrateur. Voir [comment la créer](security.md#configuration) |
| `ADMIN_JWT_SECRET` | Le résultat de `openssl rand -hex 32` |
| `LOG_DIR` | `data/logs`, pour que vos journaux soient conservés lors des mises à jour |

**Créez un mot de passe pour le cache.** Cette commande en crée un au hasard et l'enregistre :

```bash
echo "CACHE_PASSWORD=$(openssl rand -hex 32)" > docker/prod/.env
```

**Indiquez au site web où se trouve le backend :**

```bash
echo "PUBLIC_BASE_URL=https://api.yourdomain.com/api/v1" > web/website/.env
```

Ne sautez pas cette étape. Sans elle, le site web s'ouvre, mais toutes les vérifications échouent.

**Ajoutez d'autres listes de menaces (facultatif).** url.vet utilise déjà la liste de liens de phishing connus de PhishTank. Vous pouvez en ajouter d'autres avec des clés gratuites. Voir [Listes de menaces](configuration.md#listes-de-menaces-aussi-dans-serverenv), et vérifiez pour chacune qui a le droit de l'utiliser.

> **Gardez vos secrets pour vous.** Vos paramètres sont copiés dans les images Docker quand url.vet est construit. N'envoyez pas l'image du backend dans un endroit public comme Docker Hub.

---

## 2. Démarrer l'ensemble

```bash
make start
```

La première fois, cela prend quelques minutes. La commande démarre quatre composants, appelés conteneurs : le site web, le backend, le cache et un navigateur Chrome qui prend les aperçus de page.

Vérifiez que les quatre sont en marche :

```bash
docker compose -f docker/prod/docker-compose.prod.yml ps
```

Vous devriez voir `urlvet-web`, `urlvet-backend`, `urlvet-valkey` et `urlvet-chrome`. Vérifiez ensuite que le backend répond :

```bash
curl http://localhost:8080/health
```

Vous devriez voir `{"status":"ok"}`. Sinon, consultez le [Dépannage](troubleshooting.md).

---

## 3. Proxy inverse (Caddy)

url.vet est maintenant en marche, mais seulement à l'intérieur de votre serveur. Un *proxy inverse* (*reverse proxy*) est la porte d'entrée : il reçoit les visiteurs à votre adresse web, établit la connexion `https://` sécurisée et les transmet à url.vet.

Nous recommandons [Caddy](https://caddyserver.com), car il obtient et renouvelle les certificats de sécurité pour vous.

**Installez Caddy** sur le serveur lui-même, pas dans Docker :

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install caddy
```

**Indiquez-lui vos deux adresses.** Ouvrez sa configuration avec `sudo nano /etc/caddy/Caddyfile`, supprimez ce qui s'y trouve et collez ceci, avec votre propre domaine :

```
yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080
}
```

**Chargez la nouvelle configuration :**

```bash
sudo systemctl reload caddy
```

Ouvrez maintenant `https://yourdomain.com` et vérifiez un lien. La première visite peut prendre quelques secondes, le temps que Caddy obtienne le certificat.

Il reste à [configurer le pare-feu](#5-pare-feu). Sautez la partie suivante, sauf si vous utilisez Cloudflare.

### Derrière Cloudflare

Vous n'en avez besoin que si vous utilisez Cloudflare avec le nuage orange activé.

**Pourquoi :** les visiteurs atteignent alors votre serveur en passant par Cloudflare, et Caddy voit les adresses de Cloudflare au lieu des leurs. Comme url.vet limite le nombre de requêtes de chaque adresse, des inconnus partageraient la même limite et se bloqueraient les uns les autres. Cette configuration transmet la véritable adresse de chaque visiteur.

Utilisez ceci comme Caddyfile complet. Il faut Caddy 2.7 ou plus récent :

```
{
    servers {
        # Plages de Cloudflare, tirées de https://www.cloudflare.com/ips/ (elles
        # changent rarement ; consultez cette page lors des mises à jour).
        trusted_proxies static 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32
        client_ip_headers CF-Connecting-IP
    }
}

yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080 {
        # {client_ip} vaut CF-Connecting-IP pour les requêtes venant de
        # Cloudflare, et l'adresse de connexion pour toutes les autres : une
        # requête envoyée directement au serveur ne peut donc pas prétendre
        # avoir une autre IP.
        header_up X-Forwarded-For {client_ip}
    }
}
```

Lancez ensuite `sudo systemctl reload caddy`. Vous n'avez rien à modifier dans url.vet.

- **Ne définissez pas `TRUSTED_PLATFORM=cloudflare`** avec cette configuration. Toute personne qui se connecte directement à votre serveur pourrait alors falsifier son adresse.
- La liste d'adresses de Cloudflare change rarement, mais comparez-la avec [leur page](https://www.cloudflare.com/ips/) lors des mises à jour. Si vous construisez Caddy avec le module [caddy-cloudflare-ip](https://github.com/WeidiDeng/caddy-cloudflare-ip), `trusted_proxies cloudflare` tient la liste à jour pour vous.

---

## 4. Autre possibilité : Nginx

Sautez cette partie si vous utilisez Caddy. Si vous utilisez déjà nginx, prenez plutôt cette configuration :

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
        # Obligatoire : sans cette ligne, nginx transmet le X-Forwarded-For
        # envoyé par le client, quel qu'il soit, et le backend le lit en premier.
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

Obtenez les certificats avec [Certbot](https://certbot.eff.org), qui est gratuit :

```bash
sudo certbot --nginx -d yourdomain.com -d api.yourdomain.com
```

**Si vous utilisez Cloudflare**, nginx doit lui aussi connaître la véritable adresse de chaque visiteur. Utilisez son [module realip](https://nginx.org/en/docs/http/ngx_http_realip_module.html) : ajoutez une ligne `set_real_ip_from` pour chaque [plage de Cloudflare](https://www.cloudflare.com/ips/), puis `real_ip_header CF-Connecting-IP;`.

---

## 5. Pare-feu

Un pare-feu décide quels *ports*, ou portes, de votre serveur sont ouverts à Internet. Les visiteurs n'en ont besoin que de deux : **80** et **443**. Il vous faut aussi le port **22** pour vous connecter vous-même au serveur. Tout le reste doit être fermé.

**Utilisez le pare-feu du panneau de contrôle de votre hébergeur.** Autorisez le trafic entrant sur les ports 22, 80 et 443, et bloquez le reste. Laissez le trafic sortant ouvert, car url.vet doit visiter les sites qu'il vérifie.

> **Le pare-feu de Linux (UFW) ne suffit pas ici.** Docker le contourne : les ports 8080 et 3000 restent donc ouverts, même si UFW indique qu'ils sont fermés.

Si votre hébergeur n'a pas de pare-feu, fermez ces deux ports dans `docker/prod/docker-compose.prod.yml`. Remplacez `"8080:8080"` par `"127.0.0.1:8080:8080"` et `"3000:80"` par `"127.0.0.1:3000:80"`, puis lancez `make start`. Caddy et nginx peuvent toujours les atteindre, car ils sont sur le même serveur. Si, plus tard, `git pull` se plaint de ce fichier, lancez `git stash`, `git pull` et `git stash pop` pour mettre à jour en gardant votre modification.

Vous pouvez aussi utiliser UFW, pour tout ce qui est hors de Docker. Autorisez d'abord le port 22, sinon vous perdrez vous-même l'accès au serveur :

```bash
sudo ufw allow 22/tcp    # votre propre connexion au serveur
sudo ufw allow 80/tcp    # http
sudo ufw allow 443/tcp   # https
sudo ufw enable
```

**Si vous utilisez `TRUSTED_PLATFORM`, assurez-vous que seule cette plateforme peut atteindre le backend, par exemple avec un pare-feu qui n'autorise que ses plages d'IP.** La plupart des gens n'utilisent pas ce paramètre. Il sert quand un service comme Cloudflare se connecte directement au backend, sans Caddy ni nginx sur votre serveur. Pour Cloudflare, n'autorisez les ports 80 et 443 que depuis les [adresses de Cloudflare](https://www.cloudflare.com/ips/). Sinon, toute personne qui trouve l'adresse IP de votre serveur peut falsifier la sienne et contourner la limite de requêtes.

---

## 6. Mises à jour

1. Lisez le [journal des modifications](../../CHANGELOG.md) (en anglais) pour voir les nouveautés.
2. Si le numéro du milieu de la version change, par exemple de `0.4` à `0.5`, [faites d'abord une sauvegarde](maintenance.md#sauvegarder-et-restaurer). Ces versions peuvent vous demander de modifier un paramètre.
3. Mettez à jour :

```bash
git pull
make start
```

Le site est brièvement indisponible pendant le redémarrage.

Pour ne mettre à jour que le backend :

```bash
docker compose -f docker/prod/docker-compose.prod.yml up -d --build backend
```

---

## 7. Surveillance

Pour voir ce que url.vet fait en ce moment, lancez ceci et appuyez sur `Ctrl+C` pour quitter :

```bash
make logs
```

Si vous utilisez [Prometheus](https://prometheus.io) pour tracer des graphiques de vos serveurs, il peut lire les chiffres de url.vet à l'adresse `http://localhost:8080/metrics`. Cette adresse ne fonctionne que depuis le serveur lui-même ou un réseau privé ; toute autre personne obtient une page « introuvable ». La [page Performances](performance.md#métriques-prometheus) donne la liste de ces chiffres.

## Et ensuite ?

- [Maintenance](maintenance.md) : sauvegardes, journaux et effacement des résultats enregistrés
- [Dépannage](troubleshooting.md) : quand quelque chose ne fonctionne pas

<!-- translated from docs/deployment.md 9452ddd9fb4c -->
