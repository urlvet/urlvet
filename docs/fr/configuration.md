# Configuration

<!-- languages -->

[English](../configuration.md) · [中文](../zh/configuration.md) · [Español](../es/configuration.md) · [Português (Brasil)](../pt-BR/configuration.md) · [日本語](../ja/configuration.md) · **Français** · [Русский](../ru/configuration.md) · [Deutsch](../de/configuration.md) · [한국어](../ko/configuration.md) · [Bahasa Indonesia](../id/configuration.md) · [Türkçe](../tr/configuration.md) · [Tiếng Việt](../vi/configuration.md)

<!-- /languages -->

Cette page liste tous les paramètres que vous pouvez modifier. La plupart des gens n'en ont besoin que de quelques-uns : commencez par [les paramètres les plus importants](#les-paramètres-les-plus-importants) et ne touchez pas au reste.

## Comment fonctionnent les paramètres

Les paramètres se trouvent dans de petits fichiers texte appelés `.env`. Chaque ligne contient un nom, un signe égal et une valeur, sans espaces autour du `=` :

```
PORT=8080
```

Il y a trois fichiers :

| Fichier | À quoi il sert | À créer en copiant |
|---|---|---|
| `server/.env` | Le backend, qui fait les vérifications | `server/.env.example` |
| `docker/prod/.env` | Le mot de passe du cache | `docker/prod/.env.sample` |
| `web/website/.env` | Le site web | `web/website/.env.sample` |

La version de développement utilise `docker/dev/.env` au lieu de `docker/prod/.env`.

**Après avoir modifié un paramètre, lancez `make start`.** Les paramètres sont copiés quand url.vet est construit : un simple redémarrage ne suffit donc pas. Pour la version de développement, lancez `make dev-restart`.

Ces fichiers contiennent des secrets. Ne les partagez pas et ne les envoyez nulle part.

## Les paramètres les plus importants

| Paramètre | Fichier | Quand vous en avez besoin |
|---|---|---|
| `ADMIN_JWT_SECRET` | `server/.env` | Toujours. Le backend ne démarre pas sans lui |
| `CACHE_PASSWORD` | `docker/prod/.env` | Toujours |
| `ADMIN_PASSWORD_HASH` | `server/.env` | Pour utiliser la page d'administration |
| `CORS_ALLOWED_ORIGINS` | `server/.env` | Quand d'autres personnes utilisent votre copie par Internet |
| `PUBLIC_BASE_URL` | `web/website/.env` | Quand d'autres personnes utilisent votre copie par Internet |

Pour créer un secret aléatoire, lancez `openssl rand -hex 32`.

## Backend (`server/.env`)

### Général

| Paramètre | Si vous le laissez vide | Ce qu'il fait |
|---|---|---|
| `ENV` | Fonctionne en mode normal | `DEV` affiche des journaux plus détaillés et en couleur, et ajoute une page de test pour les développeurs. Utilisez `PROD` sur un vrai serveur |
| `PORT` | `8080` | Le port sur lequel le backend écoute. Docker le définit pour vous |
| `CORS_ALLOWED_ORIGINS` | Tous les sites web sont autorisés | Quels sites web peuvent utiliser votre backend. Écrivez l'adresse complète de votre site, comme `https://yourdomain.com`, sans `/` à la fin. Séparez-en plusieurs par des virgules. Si votre propre site n'est pas dans la liste, ses vérifications échouent |
| `CHROME_URL` | Utilise le Chrome du même ordinateur | Où trouver le Chrome qui prend les aperçus de page. Docker le définit pour vous |
| `REPORTS_FILE` | `data/reports.jsonl` | Où enregistrer les signalements « ce résultat est faux » que les gens envoient |

### Page d'administration

| Paramètre | Si vous le laissez vide | Ce qu'il fait |
|---|---|---|
| `ADMIN_JWT_SECRET` | **Le backend ne démarre pas** | Un secret aléatoire qui permet aux administrateurs de rester connectés en toute sécurité |
| `ADMIN_PASSWORD_HASH` | Personne ne peut se connecter | Une version brouillée du mot de passe administrateur. Voir [comment en créer une](security.md#configuration). Gardez les guillemets simples autour |

### Journaux

| Paramètre | Si vous le laissez vide | Ce qu'il fait |
|---|---|---|
| `LOG_DIR` | Aucun fichier journal n'est enregistré | Le dossier des fichiers journaux, à raison d'un fichier par jour. Sur un serveur, utilisez `data/logs` : partout ailleurs, les fichiers sont perdus à la mise à jour suivante |
| `LOG_TIMEZONE` | `UTC` | Le fuseau horaire des journaux, comme `Asia/Kolkata` ou `America/New_York` |

### Cache

Le cache garde les résultats récents : vérifier à nouveau le même lien est donc instantané. Il repose sur un programme appelé Valkey, qui fonctionne comme Redis.

Avec Docker, vous pouvez ignorer ces paramètres. Docker définit lui-même les deux premiers, avec le mot de passe de `docker/prod/.env`.

| Paramètre | Si vous le laissez vide | Ce qu'il fait |
|---|---|---|
| `CACHE_ADDR` | `urlvet-valkey-dev:6379` | Où se trouve le cache. Sans Docker, utilisez `localhost:6379` |
| `CACHE_PASSWORD` | Pas de mot de passe | Le mot de passe du cache |
| `CACHE_DB` | `0` | Le numéro de la base de données à utiliser |
| `CACHE_POOL_SIZE` | `50` | Combien de connexions au cache peuvent être ouvertes en même temps |
| `CACHE_MIN_IDLE_CONNS` | `10` | Combien de connexions garder prêtes |

### IP du client et limite de requêtes

Pour empêcher les abus, chaque visiteur peut faire 20 requêtes par minute. url.vet distingue les visiteurs par leur adresse IP, le numéro qui identifie une connexion sur Internet.

**La plupart des gens n'ont rien à modifier ici.** Trouvez votre situation :

| Votre situation | Ce qu'il faut faire |
|---|---|
| Vous utilisez url.vet seulement sur votre ordinateur | Rien |
| Caddy, nginx ou Traefik sur le même serveur | Rien. Pour nginx, copiez la configuration du [Déploiement](deployment.md#4-autre-possibilité--nginx) |
| Cloudflare devant Caddy ou nginx | Rien ici, mais [modifiez la configuration de votre proxy](deployment.md#derrière-cloudflare) |
| Un proxy sur une autre machine | Rien s'il a une adresse privée. Sinon, `TRUSTED_PROXIES=<son adresse>` |
| Cloudflare se connecte directement au backend | `TRUSTED_PLATFORM=cloudflare`, et [configurez un pare-feu](deployment.md#5-pare-feu) |
| Fly.io ou Google App Engine | `TRUSTED_PLATFORM=flyio` ou `TRUSTED_PLATFORM=google-app-engine` |
| Aucun proxy | Rien, ou `TRUSTED_PROXIES=none` pour être strict |

**Qu'est-ce qu'un proxy ?** Un programme comme Caddy ou nginx, placé devant url.vet, qui lui transmet les visiteurs.

**Pourquoi ce paramètre existe.** Derrière un proxy, tous les visiteurs semblent venir de l'adresse du proxy. Le proxy ajoute donc à chaque requête une note (un en-tête appelé `X-Forwarded-For` ou `X-Real-IP`) avec la véritable adresse du visiteur. Mais n'importe qui peut écrire une fausse note et se faire passer à chaque fois pour un nouveau visiteur. url.vet ne croit donc que les notes des proxys auxquels il fait confiance.

| Paramètre | Si vous le laissez vide | Ce qu'il fait |
|---|---|---|
| `TRUSTED_PROXIES` | Fait confiance à cet ordinateur et aux réseaux privés | Quels proxys croire : des adresses IP ou des plages, séparées par des virgules. `none` ne croit personne. `all` croit tout le monde, ce qui permet à n'importe qui de contourner la limite |
| `TRUSTED_PLATFORM` | Non utilisé | Pour un service comme Cloudflare qui se connecte *directement* au backend : `cloudflare`, `flyio`, `google-app-engine`, ou le nom d'un en-tête |

Bon à savoir :

- **Si tout le monde atteint la limite en même temps**, le backend voit l'adresse de votre proxy au lieu de celles de vos visiteurs. Il écrit aussi un avertissement dans les journaux. Ajoutez votre proxy à `TRUSTED_PROXIES`.
- **`TRUSTED_PROXIES` remplace la liste normale** au lieu de la compléter : indiquez donc tous les proxys que vous utilisez.
- **Si vous utilisez `TRUSTED_PLATFORM`, assurez-vous que seule cette plateforme peut atteindre le backend**, par exemple avec un pare-feu qui n'autorise que ses plages d'IP. Sinon, toute personne qui se connecte directement peut falsifier son adresse. Sur un serveur loué, utilisez [le pare-feu de votre hébergeur](deployment.md#5-pare-feu), car Docker contourne celui de Linux (UFW).
- **Si un proxy sur votre serveur se trouve entre la plateforme et url.vet**, n'utilisez pas `TRUSTED_PLATFORM`. Modifiez plutôt la configuration du proxy.
- **Les réseaux privés comprennent le réseau de votre domicile ou de votre bureau.** Une personne qui s'y trouve pourrait falsifier son adresse. Si cela vous inquiète, ne mettez dans `TRUSTED_PROXIES` que l'adresse de votre proxy.

<details>
<summary>Détails techniques</summary>

Les adresses de confiance par défaut sont `127.0.0.0/8`, `::1`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` et `fc00::/7`. Un proxy qui tourne sur la machine hôte de Docker se connecte depuis la passerelle Docker (`172.17.0.1` ou similaire) : il est donc couvert.

`X-Forwarded-For` est lu de droite à gauche. Le backend saute les adresses de confiance et utilise la première qui ne l'est pas : tout ce qu'un visiteur ajoute au début n'est donc jamais atteint. Au démarrage, le backend écrit dans les journaux à quelles adresses il fait confiance.

</details>

### Listes de menaces (aussi dans `server/.env`)

Les listes de menaces (*threat feeds*) contiennent des liens déjà signalés comme phishing ou logiciels malveillants. url.vet les télécharge et leur compare chaque lien. Il peut aussi interroger Google.

PhishTank fonctionne sans aucune configuration. Les autres sont facultatives, et **chacune a ses propres règles sur qui peut l'utiliser** : regardez donc d'abord cette colonne.

| Source | Paramètre | Coût | Qui peut l'utiliser |
|---|---|---|---|
| [PhishTank](https://phishtank.org) | `FEED_PHISHTANK`. Déjà activé ; `0` le désactive | Gratuit, sans compte | Tout le monde, y compris les entreprises |
| [URLhaus](https://auth.abuse.ch) | `URLHAUS_AUTH_KEY`. Ajoutez votre clé pour l'activer | Clé gratuite, sans carte bancaire | Usage à but non lucratif. Les entreprises ont besoin d'un abonnement Spamhaus |
| Google Safe Browsing | `SAFE_BROWSING_API_KEY`. Ajoutez votre clé pour l'activer | Gratuit, sans carte bancaire | Usage non commercial uniquement |
| Google Web Risk | `WEBRISK_API_KEY`. Ajoutez votre clé pour l'activer | Demande un compte de facturation. 100 000 vérifications par mois sont gratuites, puis 0,50 $ les 1 000 | Tout le monde, y compris les entreprises |
| OpenPhish | `FEED_OPENPHISH`. `1` l'active | Gratuit | Recherche personnelle ou universitaire uniquement. L'utiliser pour protéger des clients exige leur autorisation écrite |

**Et la vie privée ?** Les listes de PhishTank, URLhaus et OpenPhish sont téléchargées : personne n'est donc informé des liens que vous vérifiez. Safe Browsing ne reçoit qu'un court morceau brouillé de chaque lien, trop petit pour savoir de quel lien il s'agit. **Web Risk reçoit le lien entier.** PhishTank n'est interrogé directement sur un lien que tant que sa liste n'est pas encore chargée.

Autres paramètres :

| Paramètre | Si vous le laissez vide | Ce qu'il fait |
|---|---|---|
| `PHISHTANK_API_KEY` | La liste se met à jour toutes les 6 heures | Met la liste à jour toutes les heures. PhishTank n'accepte pas de nouveaux comptes en ce moment |
| `PHISHTANK_USER_AGENT` | Un nom général est utilisé | Comment url.vet se présente. PhishTank demande `phishtank/<votre nom d'utilisateur>` |
| `FEEDS_DIR` | `data/feeds` | Où sont enregistrées les listes téléchargées |
| `THREAT_LOOKUPS` | Tout ce qui précède fonctionne normalement | `0` désactive toutes les listes et toutes les vérifications auprès de Google, pour tester la détection propre à url.vet |

Si vous utilisez url.vet sous une licence commerciale, vous devez quand même respecter les règles de chaque source.

## Docker Compose (`docker/prod/.env`)

| Paramètre | Ce qu'il fait |
|---|---|
| `CACHE_PASSWORD` | Le mot de passe du cache. Docker le donne à la fois au cache et au backend : c'est donc le seul endroit où le définir |

La version de développement lit le même paramètre dans `docker/dev/.env`.

## Site web (`web/website/.env`)

| Paramètre | Si vous le laissez vide | Ce qu'il fait |
|---|---|---|
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | L'adresse de votre backend, qui se termine par `/api/v1`, comme `https://api.yourdomain.com/api/v1`. Ce sont les navigateurs de vos visiteurs qui l'utilisent : elle doit donc fonctionner depuis Internet |

Tous les visiteurs peuvent voir les paramètres qui commencent par `PUBLIC_` : n'y mettez donc jamais de secret.

<!-- translated from docs/configuration.md eb1be69c6ed3 -->
