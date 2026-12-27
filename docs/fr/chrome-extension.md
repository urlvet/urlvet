# url.vet pour Chrome

<!-- languages -->

[English](../../web/chrome-extension/README.md) · [中文](../zh/chrome-extension.md) · [Español](../es/chrome-extension.md) · [Português (Brasil)](../pt-BR/chrome-extension.md) · [日本語](../ja/chrome-extension.md) · **Français** · [Русский](../ru/chrome-extension.md) · [Deutsch](../de/chrome-extension.md) · [한국어](../ko/chrome-extension.md) · [Bahasa Indonesia](../id/chrome-extension.md) · [Türkçe](../tr/chrome-extension.md) · [Tiếng Việt](../vi/chrome-extension.md)

<!-- /languages -->

Cette extension ajoute url.vet à votre navigateur. Elle vous prévient des pages dangereuses pendant que vous naviguez, et vous permet de vérifier n'importe quel lien sans quitter la page.

## Ce qu'elle fait

- **Elle vous prévient des pages risquées.** Quand vous ouvrez une page, l'extension la vérifie et affiche un avertissement si elle est Risquée (*Risky*). Vous pouvez choisir d'être aussi prévenu pour les pages Suspectes (*Suspicious*).
- **Elle vous empêche d'y retourner.** Si une page a été jugée Risquée (*Risky*) et que vous la rouvrez dans l'heure, vous voyez un avertissement à la place de la page.
- **Elle protège vos mots de passe.** Si vous commencez à taper un mot de passe sur une page qui n'est pas Sûre (*Safe*), elle vous prévient d'abord.
- **Elle vérifie les liens pour vous.** Cliquez sur l'icône de l'extension pour vérifier la page où vous êtes, ou collez un lien ou un message entier. Vous pouvez aussi faire un clic droit sur un lien ou un texte sélectionné et choisir *Check this link with url.vet* (vérifier ce lien avec url.vet).
- **Elle affiche un point de couleur** sur son icône : vert, jaune ou rouge. Le jaune et le rouge portent aussi un **!** ou un **?**, pour que vous n'ayez pas besoin de voir les couleurs. Le gris signifie que la page n'a pas pu être vérifiée.
- **Elle retient les sites auxquels vous faites confiance.** Cliquez sur *Trust this site* (faire confiance à ce site) dans un avertissement, ou ajoutez un site dans les réglages, et il ne sera plus vérifié.

Si un résultat est faux, vous pouvez le signaler depuis la même fenêtre.

### Votre vie privée

Pour vérifier une page, l'extension envoie son adresse à url.vet, mais rien d'autre de la page. Les 10 000 sites les plus connus ne sont pas envoyés pendant que vous naviguez, sauf les endroits de ces sites où n'importe qui peut publier, comme Google Sites.

Quand vous l'installez, Chrome indique qu'elle peut « lire et modifier les données de tous les sites web ». Elle en a besoin pour vérifier les pages que vous ouvrez et y afficher des avertissements. Vous pouvez désactiver les avertissements sur les pages et la protection des mots de passe dans les réglages.

## L'installer

Vous construisez l'extension sur votre ordinateur, puis vous l'ajoutez à Chrome. Il vous faut [Node.js](https://nodejs.org) 24.

**1. Construisez-la.** Depuis le dossier principal `urlvet` :

```bash
cd web/chrome-extension
npm install
npm run build
```

Cela crée un dossier appelé `dist`.

**2. Ajoutez-la à Chrome :**

1. Tapez `chrome://extensions` dans la barre d'adresse et appuyez sur Entrée.
2. Activez le **Developer mode** (mode développeur), en haut à droite.
3. Cliquez sur **Load unpacked** (charger l'extension non empaquetée) et choisissez le dossier `web/chrome-extension/dist`.

L'extension apparaît alors dans Chrome. Si vous ne voyez pas son icône, cliquez sur la pièce de puzzle à côté de la barre d'adresse et épinglez-la.

### Utiliser votre propre serveur

L'extension utilise le serveur public de url.vet. Pour utiliser le vôtre, cliquez sur son icône, ouvrez les réglages et saisissez l'adresse. Si url.vet tourne sur votre ordinateur, cliquez simplement sur **Use localhost** (utiliser localhost).

---

## Pour les développeurs

Lancez `npm run watch` pour reconstruire quand vous modifiez le code. Après chaque construction, cliquez sur la flèche d'actualisation de la carte de l'extension dans `chrome://extensions`, puis rechargez vos onglets ouverts.

Pour voir les messages d'erreur :

- **Depuis la petite fenêtre :** faites un clic droit sur l'icône et choisissez **Inspect popup** (inspecter la fenêtre pop-up).
- **Depuis l'arrière-plan :** cliquez sur **service worker** sur la carte de l'extension.

### Tests

```bash
npm test             # tests rapides
npm run test:e2e     # essaie toutes les fonctions dans un vrai navigateur
```

La seconde commande exige que url.vet tourne sur votre ordinateur (`make dev-up`) et qu'un Chrome ou un Chromium complet soit disponible. Elle utilise celui de Playwright s'il est installé ; sinon, indiquez le vôtre dans `CHROME_PATH`. Elle enregistre des images dans `e2e/shots/`.

Depuis le dossier principal, vous pouvez aussi utiliser `make test-extension` et `make test-extension-e2e`.

### Où se trouvent les choses

| Fichier ou dossier | Ce qu'il fait |
|---|---|
| `src/background.js` | Vérifie les pages, retient les résultats pendant une heure (ou jusqu'à la fermeture de Chrome), bloque les pages risquées, et gère le point et le menu du clic droit |
| `src/lists.js` | Sait quels sites sont connus, et lesquels d'entre eux laissent n'importe qui publier des pages |
| `src/popup.js` | La petite fenêtre qui s'ouvre quand vous cliquez sur l'icône |
| `src/blocked.js` | La page affichée à la place d'une page risquée |
| `src/content/` | L'avertissement affiché sur une page, et la protection des mots de passe. Il est séparé du code de la page, pour que celle-ci ne puisse ni le modifier ni le bloquer |
| `src/render.js` | Affiche le verdict, le score et les raisons. Il ajoute tout sous forme de texte brut, pour qu'une page malveillante ne puisse pas y glisser du code |
| `src/shared.js` | Les réglages, ainsi que les formulations communes avec le site web |
| `public/` | La description de l'extension pour Chrome, ses pages, ses icônes et ses polices (Geist, Geist Mono et Instrument Serif, sous licence OFL) |

La liste des sites connus vient du serveur, à l'adresse `/api/v1/lists/known-sites`.

<!-- translated from web/chrome-extension/README.md a3df165a4b10 -->
