# Installation

<!-- languages -->

[English](../setup.md) · [中文](../zh/setup.md) · [Español](../es/setup.md) · [Português (Brasil)](../pt-BR/setup.md) · [日本語](../ja/setup.md) · **Français** · [Русский](../ru/setup.md) · [Deutsch](../de/setup.md) · [한국어](../ko/setup.md) · [Bahasa Indonesia](../id/setup.md) · [Türkçe](../tr/setup.md) · [Tiếng Việt](../vi/setup.md)

<!-- /languages -->

Cette page vous montre comment faire tourner votre propre copie de url.vet sur votre ordinateur. Vous n'avez pas besoin d'être programmeur : copiez chaque commande, collez-la dans un terminal et appuyez sur Entrée.

Cela prend environ 10 minutes, passées surtout à attendre les téléchargements.

> **Vous voulez juste vérifier un lien ?** Vous n'avez besoin de rien de tout cela. Allez sur [url.vet](https://url.vet).
>
> **Vous voulez que d'autres personnes utilisent votre copie par Internet ?** Suivez plutôt le [Déploiement](deployment.md).

## Avant de commencer

Il vous faut :

- **Un terminal**, la fenêtre où l'on tape des commandes. Sur un Mac, ouvrez l'application appelée *Terminal*. Sous Linux, cherchez *Terminal* ou *Console*.
- **Docker**, un programme gratuit qui fait tourner url.vet et tout ce dont il a besoin, pour ne pas avoir à installer chaque élément vous-même. Installez [Docker Desktop](https://docs.docker.com/get-started/get-docker/) et ouvrez-le une fois.
- **git**, **make** et **openssl**, trois petits outils. Les Mac proposent de les installer la première fois que vous en utilisez un. Sous Linux ou WSL, lancez `sudo apt install git make openssl`.
- **Environ 1 Go de mémoire libre.**

**Sous Windows**, il vous faut seulement Docker Desktop et [git](https://git-scm.com/downloads/win). Suivez [Lancer url.vet sous Windows](#lancer-urlvet-sous-windows) au lieu des étapes ci-dessous.

Pour vérifier que Docker est prêt, lancez :

```bash
docker compose version
```

Vous devriez voir un numéro de version qui commence par `v2` ou plus. Si vous voyez une erreur, ouvrez Docker Desktop et réessayez.

## Lancer url.vet

### Étape 1 : Télécharger url.vet

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

La première ligne télécharge url.vet dans un dossier appelé `urlvet`. La deuxième entre dans ce dossier. Lancez toutes les autres commandes depuis cet endroit.

### Étape 2 : Créer vos fichiers de configuration

```bash
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

Les fichiers appelés `.env` contiennent vos paramètres et vos mots de passe. Ces commandes créent vos propres copies à partir des exemples. Si vous sautez cette étape, les suivantes échoueront.

### Étape 3 : Ajouter deux secrets

url.vet a besoin de deux longs mots de passe aléatoires. Vous n'aurez jamais à les retenir ni à les taper. Cette commande en crée un :

```bash
openssl rand -hex 32
```

Elle affiche quelque chose comme `9f2c1e…`. Lancez-la deux fois, pour en avoir deux différents, et placez-les ici :

| Ouvrez ce fichier | Trouvez cette ligne | Ce qu'il protège |
|---|---|---|
| `server/.env` | `ADMIN_JWT_SECRET=` | Les connexions à la page d'administration |
| `docker/prod/.env` | `CACHE_PASSWORD=` | Le cache, où url.vet garde les résultats récents |

Collez chacun juste après le `=`, sans espace :

```
ADMIN_JWT_SECRET=9f2c1e…
```

Vous pouvez utiliser n'importe quel éditeur de texte. Pour le faire dans le terminal, lancez `nano server/.env`, faites la modification, puis appuyez sur `Ctrl+O` et `Enter` (Entrée) pour enregistrer et sur `Ctrl+X` pour fermer.

`server/.env` contient aussi une ligne appelée `CACHE_PASSWORD=`. Laissez-la vide. Vous n'avez rien d'autre à modifier.

### Étape 4 : Démarrer url.vet

```bash
make start
```

La première fois, cela prend quelques minutes. Quand vous voyez `Production started`, url.vet est en marche.

### Étape 5 : Vérifier que tout fonctionne

Ouvrez **[localhost:3000](http://localhost:3000)** dans votre navigateur et vérifiez un lien. `localhost` veut dire « cet ordinateur » : vous seul pouvez donc ouvrir cette adresse.

Si la page ne s'ouvre pas ou si les vérifications échouent, consultez le [Dépannage](troubleshooting.md).

## Lancer url.vet sous Windows

Ouvrez Docker Desktop et attendez qu'il soit en marche. Ouvrez ensuite **PowerShell** depuis le menu Démarrer et lancez ces commandes.

**1. Téléchargez url.vet et créez vos fichiers de configuration :**

```powershell
git clone https://github.com/urlvet/urlvet.git
cd urlvet
copy server/.env.example server/.env
copy docker/prod/.env.sample docker/prod/.env
```

**2. Créez deux secrets.** Lancez ceci deux fois. À chaque fois, la commande affiche un long mot de passe aléatoire :

```powershell
docker run --rm alpine/openssl rand -hex 32
```

**3. Enregistrez les secrets.** Ouvrez chaque fichier dans le Bloc-notes, collez un secret juste après le `=`, puis enregistrez :

```powershell
notepad server/.env
notepad docker/prod/.env
```

Dans le premier fichier, la ligne est `ADMIN_JWT_SECRET=`. Dans le second, c'est `CACHE_PASSWORD=`.

**4. Démarrez url.vet.** La première fois, cela prend quelques minutes :

```powershell
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
```

**5. Ouvrez [localhost:3000](http://localhost:3000)** dans votre navigateur et vérifiez un lien.

Windows n'a pas la commande `make` utilisée dans ces pages. Utilisez celles-ci à la place, depuis le dossier `urlvet` :

| Au lieu de | Lancez ceci |
|---|---|
| `make start` | `docker compose -f docker/prod/docker-compose.prod.yml up -d --build` |
| `make up` | `docker compose -f docker/prod/docker-compose.prod.yml up -d` |
| `make down` | `docker compose -f docker/prod/docker-compose.prod.yml down` |
| `make logs` | `docker compose -f docker/prod/docker-compose.prod.yml logs -f` |

Si vous comptez modifier le code, installez [WSL](https://learn.microsoft.com/windows/wsl/install). Il vous donne un terminal Linux, où toutes les commandes de ces pages fonctionnent.

## Utilisation quotidienne

| Pour faire ceci | Lancez ceci |
|---|---|
| Arrêter url.vet (vos données sont conservées) | `make down` |
| Le redémarrer | `make up` |
| Voir ce qu'il fait | `make logs` (appuyez sur `Ctrl+C` pour quitter) |
| Appliquer une modification d'un fichier de configuration | `make start` |
| Obtenir la dernière version | `git pull`, puis `make start` |

> **Attention à `make clean`.** Cette commande supprime les données de url.vet, y compris les signalements que l'on vous a envoyés. Elle efface aussi les éléments inutilisés de vos *autres* projets Docker. Pour arrêter url.vet, utilisez `make down`.

### Activer la page d'administration (facultatif)

La page d'administration montre les vérifications récentes et les signalements des utilisateurs. Pour l'utiliser, [définissez un mot de passe administrateur](security.md#configuration), puis ouvrez [localhost:3000/admin](http://localhost:3000/admin).

---

## Pour les développeurs

Le reste de cette page s'adresse aux personnes qui veulent modifier le code de url.vet.

### Développer

La version de développement se met à jour toute seule quand vous modifiez le code. Elle a son propre fichier de configuration pour le mot de passe du cache :

```bash
cp docker/dev/.env.sample docker/dev/.env      # puis définissez-y CACHE_PASSWORD
make dev-start
```

Elle utilise aussi le fichier `server/.env` de l'[étape 2](#étape-2--créer-vos-fichiers-de-configuration), y compris `ADMIN_JWT_SECRET`.

| | Adresse |
|---|---|
| Site web | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| Page d'essai de l'API (Swagger) | http://localhost:8080/swagger/index.html |

La version de développement et la version normale utilisent toutes deux le port 8080 : arrêtez l'une avant de démarrer l'autre. Après avoir modifié `server/.env`, lancez `make dev-restart`.

### Sans Docker

Il vous faut [Go](https://go.dev/dl/) (la version indiquée dans `server/go.mod`), [Air](https://github.com/air-verse/air), [Node.js](https://nodejs.org) 24, et Redis ou Valkey en marche sur votre ordinateur.

Le backend ne lit son fichier de configuration que dans Docker. Hors de Docker, chargez d'abord les paramètres dans votre terminal.

Dans un terminal, démarrez le backend :

```bash
set -a; . server/.env; set +a
export CACHE_ADDR=localhost:6379
make local-run-backend
```

Dans un deuxième terminal, démarrez le site web :

```bash
cd web/website && npm install && cd ../..
make local-run-frontend
```

Les aperçus de page utilisent le Chrome ou le Chromium de votre ordinateur. Si Redis ou Valkey n'est pas en marche, les vérifications fonctionnent quand même, mais les résultats ne sont pas enregistrés et il n'y a pas de limite de requêtes.

### Toutes les commandes

Lancez `make help` pour voir toutes les commandes. Les principales :

| Commande | Ce qu'elle fait |
|---|---|
| `make start` / `make dev-start` | Construire et démarrer |
| `make up` / `make dev-up` | Démarrer sans construire |
| `make down` / `make dev-down` | Arrêter |
| `make logs` / `make dev-logs` | Afficher les journaux |
| `make start-b` | Construire et démarrer tout sauf le site web |
| `make dev-restart` | Redémarrer la version de développement |
| `make ps` | Lister les conteneurs de développement |
| `make sh-backend` | Ouvrir un terminal dans le backend de développement |
| `make doctor` | Vérifier que Docker et Go sont installés |
| `make ci` | Lancer toutes les vérifications et tous les tests. Voir [Tests](testing.md) |

### Sans make

Si vous ne pouvez pas installer `make`, utilisez ces commandes :

```bash
# Version normale : démarrer, afficher les journaux, arrêter
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
docker compose -f docker/prod/docker-compose.prod.yml logs -f
docker compose -f docker/prod/docker-compose.prod.yml down

# Version de développement : démarrer, afficher les journaux, arrêter
docker compose -f docker/dev/docker-compose.dev.yml up -d --build
docker compose -f docker/dev/docker-compose.dev.yml logs -f
docker compose -f docker/dev/docker-compose.dev.yml down
```

### Extension Chrome

Voir le [guide de l'extension](chrome-extension.md).

<!-- translated from docs/setup.md ca901f71b7a0 -->
