# Le site web url.vet

<!-- languages -->

[English](../../web/website/README.md) · [中文](../zh/website.md) · [Español](../es/website.md) · [Português (Brasil)](../pt-BR/website.md) · [日本語](../ja/website.md) · **Français** · [Русский](../ru/website.md) · [Deutsch](../de/website.md) · [한국어](../ko/website.md) · [Bahasa Indonesia](../id/website.md) · [Türkçe](../tr/website.md) · [Tiếng Việt](../vi/website.md)

<!-- /languages -->

Ce dossier contient le code du site web que vous voyez à l'adresse [url.vet](https://url.vet). Vous collez un lien, et le site affiche le verdict, les raisons et une image de la page.

**Vous n'avez besoin de cette page que si vous voulez modifier le site web.** Pour faire tourner url.vet, voir [Installation](setup.md).

Le site web ne vérifie pas les liens lui-même. Il les envoie au backend et affiche la réponse. Il est construit avec SvelteKit 3, Svelte 5, Tailwind CSS 4 et TypeScript.

## Le démarrer

La façon simple est de tout lancer ensemble. Depuis le dossier principal `urlvet` :

```bash
make dev-start
```

[Installation : Développer](setup.md#développer) explique les paramètres à définir d'abord. Ouvrez ensuite [localhost:5173](http://localhost:5173). La page se met à jour toute seule quand vous modifiez le code.

Si le backend tourne déjà, vous pouvez démarrer seulement le site web. Il vous faut [Node.js](https://nodejs.org) 24 :

```bash
cd web/website
npm install
npm run dev
```

## Paramètres

Il n'y a qu'un paramètre, dans un fichier appelé `.env` dans ce dossier. Copiez `.env.sample` pour le créer.

| Paramètre         | Si vous l'omettez              | Ce qu'il fait                                    |
| ----------------- | ------------------------------ | ------------------------------------------------ |
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | L'adresse du backend, qui se termine par `/api/v1` |

C'est le navigateur du visiteur lui-même qui utilise cette adresse : sur un site public, elle doit donc fonctionner depuis Internet. Avec Docker, lancez `make start` après l'avoir modifiée.

Chaque visiteur peut voir les paramètres qui commencent par `PUBLIC_` : n'y mettez donc jamais de secret.

## Commandes

| Commande          | Ce qu'elle fait                                  |
| ----------------- | ------------------------------------------------ |
| `npm run dev`     | Démarre le site pour le développement            |
| `npm run check`   | Cherche des erreurs dans le code                 |
| `npm test`        | Lance les tests                                  |
| `npm run test:ui` | Lance les tests et les affiche dans le navigateur |
| `npm run format`  | Met le code en forme                             |
| `npm run build`   | Construit le site définitif                      |
| `npm run preview` | Affiche le site définitif sur votre ordinateur   |

## Où se trouvent les choses

```
src/
├── env.ts                 le paramètre ci-dessus
├── hooks.server.ts        les en-têtes de sécurité envoyés avec chaque page
├── routes/                un dossier par page
│   ├── +page.svelte       la page d'accueil et les résultats
│   ├── about/, how-it-works/, privacy/
│   ├── admin/             la page d'administration
│   └── og/                les images affichées quand quelqu'un partage un lien
└── lib/
    ├── api.ts             communique avec le backend
    ├── types.ts           décrit ce que renvoie le backend
    ├── components/        les briques des pages
    │   ├── home/          la barre de recherche et le reste de la page d'accueil
    │   ├── results/       le verdict et le formulaire de signalement
    │   ├── sections/      les détails sous le verdict
    │   ├── guide/         Vetty, le trombone, et la visite guidée
    │   └── admin/         les onglets de la page d'administration
    ├── results/           calcule les remarques affichées avec un résultat
    ├── data/              la FAQ, la description des vérifications, les exemples, les slogans
    ├── admin/             communique avec le backend pour la page d'administration
    ├── server/og/         dessine les images de partage
    └── ui/                couleurs, icônes et styles de texte communs
```

Il utilise ces adresses de l'[API](api.md) :

- `/analyze` pour le résultat
- `/screenshot` pour l'image de la page
- `/report` quand quelqu'un signale un résultat erroné
- `/admin/…` pour la page d'administration

## Afficher quelque chose de nouveau dans les résultats

1. Ajoutez-le à `src/lib/types.ts`, pour que le code sache que le backend l'envoie.
2. Affichez-le dans le bon fichier de `src/lib/components/sections/`.
3. Si quelque chose doit d'abord être calculé, faites-le dans `src/lib/results/` et ajoutez un test à côté, dans un fichier se terminant par `.test.ts`.

## Style

- **Écrivez simplement.** Tout le monde doit comprendre le texte, pas seulement les techniciens.
- **Pensez au mode sombre.** Écrivez d'abord les couleurs claires, puis ajoutez une version `dark:` à chaque élément.
- **Ne chargez des scripts que depuis le site lui-même.** Les navigateurs bloquent tous les autres. Voir [Sécurité](security.md#pour-les-développeurs).

## Deux façons de le construire

- **Avec Docker**, le site devient un dossier de fichiers tout prêts, qu'un petit programme appelé Caddy sert. Les images de partage ne fonctionnent pas dans cette version, car elles ont besoin d'un serveur en marche.
- **Sur url.vet**, il tourne sur un service d'hébergement appelé Vercel, où les images de partage fonctionnent.

Vous voulez nous envoyer votre modification ? Voir [Contribuer](contributing.md).

<!-- translated from web/website/README.md 3d3fc0b6097a -->
