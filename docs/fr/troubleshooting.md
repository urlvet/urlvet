# Dépannage

<!-- languages -->

[English](../troubleshooting.md) · [中文](../zh/troubleshooting.md) · [Español](../es/troubleshooting.md) · [Português (Brasil)](../pt-BR/troubleshooting.md) · [日本語](../ja/troubleshooting.md) · **Français** · [Русский](../ru/troubleshooting.md) · [Deutsch](../de/troubleshooting.md) · [한국어](../ko/troubleshooting.md) · [Bahasa Indonesia](../id/troubleshooting.md) · [Türkçe](../tr/troubleshooting.md) · [Tiếng Việt](../vi/troubleshooting.md)

<!-- /languages -->

Trouvez votre problème ci-dessous et suivez les étapes. Chaque titre correspond à ce que vous voyez à l'écran.

**Vous ne savez pas ce qui ne va pas ?** Regardez les journaux (*logs*), les messages que url.vet écrit pendant qu'il tourne. Les dernières lignes indiquent généralement le problème.

```bash
make logs        # appuyez sur Ctrl+C pour quitter
```

Pour la version de développement, utilisez `make dev-logs`.

## url.vet ne démarre pas

### `"/app/.env": not found`

**Pourquoi :** votre fichier de configuration est absent.

**Solution :** créez-le, puis ajoutez vos secrets comme décrit dans l'[Installation, étape 3](setup.md#étape-3--ajouter-deux-secrets).

```bash
cp server/.env.example server/.env
```

### `ADMIN_JWT_SECRET is not set`

**Pourquoi :** un secret obligatoire est vide : le backend s'arrête et réessaie, encore et encore.

**Solution :** lancez `openssl rand -hex 32`, collez le résultat après `ADMIN_JWT_SECRET=` dans `server/.env`, puis lancez `make start`.

### `permission denied` lors de la connexion à Docker

**Pourquoi :** sous Linux, seuls certains utilisateurs peuvent se servir de Docker.

**Solution :** ajoutez-vous à ce groupe, puis fermez votre session et rouvrez-la. Ne le faites que pour des personnes de confiance, car cela donne le contrôle total de l'ordinateur :

```bash
sudo usermod -aG docker $USER
```

### `Cannot connect to the Docker daemon`

**Pourquoi :** Docker n'est pas en marche.

**Solution :** ouvrez Docker Desktop et attendez qu'il indique qu'il est en marche. Sur un serveur Linux, lancez `sudo systemctl start docker`.

### `port is already allocated`

**Pourquoi :** un autre programme utilise le même port. Un port est comme un numéro de porte, et un seul programme peut utiliser chacun d'eux. url.vet a besoin des ports 8080 et 3000.

**Solution :** il s'agit souvent de l'autre version de url.vet. Arrêtez les deux avec `make down` et `make dev-down`, puis réessayez. Si cela ne suffit pas, lancez `docker ps` et cherchez `8080` ou `3000` dans la liste.

### J'ai modifié un paramètre et rien n'a changé

**Pourquoi :** les paramètres sont copiés quand url.vet est construit : un simple redémarrage ne suffit donc pas.

**Solution :** lancez `make start`, qui le reconstruit.

## Le site s'ouvre, mais les vérifications échouent

Voyez d'abord si le backend est en marche :

```bash
curl http://localhost:8080/health
```

Si vous ne voyez pas `{"status":"ok"}`, regardez les journaux. Si vous le voyez, c'est que le site web n'arrive pas à joindre le backend. Pour savoir pourquoi, ouvrez le site, appuyez sur `F12`, choisissez l'onglet **Network** (Réseau) et vérifiez un lien. La requête qui a échoué apparaît en rouge.

### La requête en rouge va vers `localhost`, mais le site est sur Internet

**Pourquoi :** le site web n'a jamais reçu l'adresse de votre API : il la cherche donc sur l'ordinateur de chaque visiteur.

**Solution :** mettez l'adresse dans `web/website/.env`, puis lancez `make start`. Voir [Déploiement](deployment.md#1-cloner-et-configurer).

### Le message contient `CORS` ou `403`

**Pourquoi :** le backend n'accepte que les requêtes des sites web de sa liste, et le vôtre n'y figure pas.

**Solution :** dans `server/.env`, donnez à `CORS_ALLOWED_ORIGINS` l'adresse de votre site web, comme `https://yourdomain.com`. Mettez bien `https://` et ne mettez pas de `/` à la fin. Lancez ensuite `make start`.

### Le message contient `mixed content`

**Pourquoi :** votre site web utilise `https://`, mais on lui a donné une adresse d'API qui commence par `http://`. Les navigateurs bloquent cela.

**Solution :** utilisez l'adresse en `https://` dans `web/website/.env`, puis lancez `make start`.

## Résultats

### L'aperçu de la page est absent

Le verdict reste correct, car les aperçus sont faits séparément. Certains sites bloquent les visiteurs automatiques : il est donc normal que quelques aperçus manquent.

Si *tous* les aperçus manquent, lancez `docker ps` et vérifiez que `urlvet-chrome` est dans la liste. S'il n'y est pas, lancez `make up`.

### Le résultat indique que certaines vérifications ne sont pas terminées

Un site ou un service a mis trop de temps à répondre. Vérifiez à nouveau le lien ; les résultats incomplets ne sont pas enregistrés, vous en obtiendrez donc un nouveau.

Si cela arrive avec tous les liens, le pare-feu de votre serveur bloque peut-être le trafic sortant. url.vet a besoin des ports sortants 53, 80, 443 et 43.

### J'ai modifié une règle de détection, mais le résultat est le même

Les résultats sont enregistrés pendant 24 heures. [Effacez les résultats enregistrés](maintenance.md#gestion-du-cache) et vérifiez à nouveau.

### Le verdict est faux

Nous en sommes désolés. Utilisez le bouton de signalement sur la page de résultat, ou [dites-le-nous sur GitHub](https://github.com/urlvet/urlvet/issues) en indiquant le lien.

## Limites

### Tout le monde reçoit « too many requests » en même temps

**Pourquoi :** le backend prend tous vos visiteurs pour une seule personne et leur répond « trop de requêtes », généralement parce qu'il voit l'adresse de votre proxy au lieu des leurs.

**Solution :** voir [IP du client et limite de requêtes](configuration.md#ip-du-client-et-limite-de-requêtes).

### Les journaux indiquent `rate limiting disabled`

**Pourquoi :** le backend n'a pas pu joindre le cache au démarrage : il ne limite donc pas les requêtes.

**Solution :** lancez `docker ps` et vérifiez que `urlvet-valkey` indique `healthy`. Redémarrez ensuite le backend :

```bash
docker compose -f docker/prod/docker-compose.prod.yml restart backend
```

## Page d'administration

### `admin access not configured`

Vous n'avez pas encore défini de mot de passe. Voir [Sécurité](security.md#configuration).

### Mon mot de passe est correct, mais il est refusé

Ouvrez `server/.env` et vérifiez que le hash est entouré de guillemets simples :

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Corrigez-le si nécessaire, puis lancez `make start`.

## Toujours bloqué ?

Posez votre question dans les [Discussions](https://github.com/urlvet/urlvet/discussions). Dites-nous ce que vous avez fait, ce que vous attendiez et ce qui s'est passé, et joignez les dernières lignes des journaux. **Retirez d'abord les mots de passe et les secrets.**

Si vous pensez avoir trouvé un problème de sécurité, [signalez-le plutôt en privé](security-policy.md).

<!-- translated from docs/troubleshooting.md 417c98eb36f5 -->
