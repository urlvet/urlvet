# Sécurité

<!-- languages -->

[English](../security.md) · [中文](../zh/security.md) · [Español](../es/security.md) · [Português (Brasil)](../pt-BR/security.md) · [日本語](../ja/security.md) · **Français** · [Русский](../ru/security.md) · [Deutsch](../de/security.md) · [한국어](../ko/security.md) · [Bahasa Indonesia](../id/security.md) · [Türkçe](../tr/security.md) · [Tiếng Việt](../vi/security.md)

<!-- /languages -->

Cette page traite de deux sujets : comment définir le mot de passe administrateur, et comment url.vet empêche les liens dangereux de nuire à votre serveur.

Vous avez trouvé un problème de sécurité ? Merci de [le signaler en privé](security-policy.md).

## Authentification de l'administrateur

La page d'administration (`/admin` sur votre site web) montre les vérifications récentes, les erreurs et les signalements des utilisateurs. Elle est protégée par un seul mot de passe, que vous choisissez.

url.vet n'enregistre jamais le mot de passe lui-même. Il enregistre un *hash* : une version brouillée qui permet de contrôler un mot de passe, mais à partir de laquelle on ne peut pas le retrouver. Si quelqu'un voit le hash, il n'a toujours pas votre mot de passe.

### Configuration

**Étape 1 : Transformer votre mot de passe en hash**

Choisissez un long mot de passe ; quatre mots pris au hasard ou plus conviennent bien. Prenez ensuite l'une de ces deux méthodes. Toutes deux donnent le même type de hash.

| | Avantage |
|---|---|
| [Option A : un site web](#option-a--utiliser-un-site-web) | La méthode la plus simple. Aucune commande |
| [Option B : le terminal](#option-b--utiliser-le-terminal) | La méthode la plus confidentielle. Votre mot de passe ne quitte jamais votre ordinateur. Pour Mac, Linux et WSL |

#### Option A : utiliser un site web

> **Prenez un nouveau mot de passe, que vous n'utilisez nulle part ailleurs.** Vous le tapez dans un site web qui n'est pas géré par url.vet. Pour un serveur public, nous recommandons l'option B.

1. Ouvrez [argon2.online](https://argon2.online).
2. Remplissez le formulaire :

   | Champ | Ce qu'il faut saisir |
   |---|---|
   | Plain Text Input (texte en clair) | Votre mot de passe |
   | Salt (sel) | Environ 16 lettres et chiffres au hasard. Vous n'avez pas besoin de les retenir |
   | Parallelism Factor (parallélisme) | `4` |
   | Memory Cost (coût mémoire) | `65536` |
   | Iterations (itérations) | `3` |
   | Hash Length (longueur du hash) | `32` |

3. Si vous pouvez choisir un type, choisissez **Argon2id**.
4. Générez le hash et copiez la forme encodée (**Encoded Form**). Elle doit commencer par `$argon2id$`. Si elle commence par `$argon2i$` ou `$argon2d$`, changez le type pour Argon2id et recommencez.

Passez maintenant à l'étape 2.

#### Option B : utiliser le terminal

Lancez ces commandes une par une :

```bash
read -rs PW
```

Tapez votre mot de passe et appuyez sur Entrée. Rien n'apparaît à l'écran pendant que vous tapez. C'est normal.

```bash
printf %s "$PW" | docker run --rm -i alpine sh -c \
  'apk add -q argon2 && argon2 "$(head -c 16 /dev/urandom | base64)" -id -t 3 -m 16 -p 4 -l 32 -e'
```

Cette commande affiche le hash, une longue ligne qui commence par `$argon2id$`. Copiez-la en entier. Faites ensuite oublier votre mot de passe au terminal :

```bash
unset PW
```

**Étape 2 : Enregistrer le hash**

Ouvrez `server/.env`, trouvez `ADMIN_PASSWORD_HASH`, et collez le hash entre les guillemets simples :

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Gardez les guillemets simples. Sans eux, une partie du hash est perdue et votre mot de passe ne fonctionnera pas.

**Étape 3 : Vérifier que vous avez un secret de signature**

Dans le même fichier, `ADMIN_JWT_SECRET` doit avoir une valeur. Si vous avez suivi le [guide d'installation](setup.md#étape-3--ajouter-deux-secrets), c'est déjà le cas. Sinon, lancez `openssl rand -hex 32` et collez le résultat après le `=`.

url.vet utilise ce secret pour vous reconnaître une fois que vous êtes connecté. Si vous le changez plus tard, tout le monde est déconnecté.

**Étape 4 : Redémarrer avec les nouveaux paramètres**

```bash
make start
```

Sous Windows, utilisez la [commande pour Windows](setup.md#lancer-urlvet-sous-windows). Pour la version de développement, utilisez `make dev-restart`.

### Se connecter

Ouvrez `/admin` sur votre site web et saisissez votre mot de passe. Vous restez connecté pendant 24 heures, ou jusqu'à ce que vous fermiez l'onglet.

Après 5 tentatives en une minute, vous devez attendre la fin de la minute. Cela ralentit une personne qui essaie de deviner votre mot de passe, mais ne l'arrête pas : un long mot de passe reste donc important.

## Protection contre les SSRF

**Le danger.** url.vet ouvre des liens que lui envoient des inconnus. Quelqu'un pourrait envoyer un lien qui pointe *à l'intérieur* de votre réseau, comme la page de réglages de votre routeur, et essayer d'obtenir que url.vet lui montre quelque chose de privé. Cette technique s'appelle *server-side request forgery* (falsification de requête côté serveur), ou SSRF.

**La protection.** url.vet ne se connecte qu'à des adresses de l'Internet public. Il y a trois niveaux :

1. **Chaque connexion est contrôlée.** Avant de se connecter où que ce soit, le backend cherche l'adresse et refuse si elle est privée. Il se connecte ensuite exactement à l'adresse contrôlée : elle ne peut donc pas être remplacée entre-temps.
2. **Chrome est contrôlé aussi.** Les aperçus de page sont pris par un véritable navigateur Chrome, et une page peut essayer de charger d'autres adresses après son ouverture. Tout le trafic de Chrome passe par un filtre du backend qui applique la même règle.
3. **Chrome est enfermé.** Il tourne sur son propre réseau Docker privé, sans aucun moyen d'atteindre Internet, le cache ou vos autres services, sauf par ce filtre.

## Protection du site web

Le site web donne aux navigateurs deux règles supplémentaires :

- **Les autres sites ne peuvent pas afficher url.vet dans leurs propres pages.** Sinon, quelqu'un pourrait cacher la page d'administration sous l'une de ses pages et vous amener à cliquer dessus par ruse.
- **Seuls les scripts du site lui-même peuvent s'exécuter.** Si quelqu'un parvenait à glisser du code dans une page, le navigateur refuserait de l'exécuter.

## Pour les développeurs

- Le contrôle est fait par `SafeDialContext`, dans `server/internal/service/checks/safedial.go`. Tout nouveau code qui se connecte à une adresse tirée d'un lien, ou de la réponse d'un autre serveur, doit utiliser `SafeDialContext` ou `NewSafeHTTPClient`.
- Le filtre de Chrome est dans `server/internal/service/screenshot/proxy.go`. Il choisit un port libre et n'accepte que les connexions de Chrome.
- Si vous lancez Chrome vous-même, démarrez-le avec `--force-webrtc-ip-handling-policy=disable_non_proxied_udp`, qui empêche un type de trafic (WebRTC) de contourner le filtre.
- `CHROME_URL` doit pointer directement sur Chrome, sans passer par un NAT ni par un répartiteur de charge, car Chrome doit pouvoir se connecter en retour au backend. S'il ne le peut pas, les aperçus échouent. Ils ne se rabattent jamais sur une connexion non filtrée.
- Les en-têtes de sécurité du site web sont dans `web/website/src/hooks.server.ts`, et dans `docker/prod/Caddyfile` pour Docker. Gardez les deux identiques. La règle sur les scripts (CSP) est dans `web/website/vite.config.ts`. Si le site a un jour besoin d'un script venu d'ailleurs, ajoutez-y son adresse.

<!-- translated from docs/security.md da409a38b55e -->
