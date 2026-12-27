# Contribuer à url.vet

<!-- languages -->

[English](../../.github/CONTRIBUTING.md) · [中文](../zh/contributing.md) · [Español](../es/contributing.md) · [Português (Brasil)](../pt-BR/contributing.md) · [日本語](../ja/contributing.md) · **Français** · [Русский](../ru/contributing.md) · [Deutsch](../de/contributing.md) · [한국어](../ko/contributing.md) · [Bahasa Indonesia](../id/contributing.md) · [Türkçe](../tr/contributing.md) · [Tiếng Việt](../vi/contributing.md)

<!-- /languages -->

Merci de vouloir aider ! Vous n'avez pas besoin d'être programmeur.

## Comment aider

| Vous voulez… | Faites ceci |
|---|---|
| Nous dire qu'un résultat est faux | Utilisez le bouton de signalement sur la page du résultat, ou [ouvrez une issue](https://github.com/urlvet/urlvet/issues) avec le lien |
| Signaler un bug | [Ouvrez une issue](#signaler-un-bug) |
| Proposer une idée ou poser une question | [Lancez une discussion](https://github.com/urlvet/urlvet/discussions) |
| Traduire la documentation | Suivez le [guide de traduction](../translations.md) (en anglais) |
| Corriger une erreur dans la documentation | Ouvrez la page sur GitHub, cliquez sur l'icône en forme de crayon et faites votre modification. GitHub vous guide pour la suite |
| Modifier le code | [Suivez les étapes ci-dessous](#modifier-le-code) |
| Signaler un problème de sécurité | [Prévenez-nous en privé](security-policy.md). Merci de ne pas ouvrir d'issue publique |

## Code de conduite

Nous voulons que chacun se sente ici en sécurité et bienvenu, quels que soient son âge, son apparence, son handicap, son origine, son identité de genre, son orientation sexuelle, sa religion, sa situation sociale ou son expérience.

- **Ce que nous attendons :** employez un langage accueillant et inclusif, respectez les points de vue différents, acceptez les critiques constructives et privilégiez ce qui est le mieux pour le projet.
- **Ce que nous n'acceptons pas :** le harcèlement, les insultes et les blagues discriminatoires, la publication d'informations privées sans autorisation, le trolling et les perturbations volontaires, ainsi que les avances ou attentions sexuelles non désirées.

Si vous êtes témoin ou victime d'un tel comportement, écrivez à [hi@url.vet](mailto:hi@url.vet). Votre message restera confidentiel. Les responsables du projet peuvent supprimer les commentaires, le code ou les contributions qui ne respectent pas ces règles, et exclure les personnes qui les enfreignent gravement ou à plusieurs reprises.

Ceci résume le [code de conduite](../../.github/CODE_OF_CONDUCT.md) (en anglais), adapté du [Contributor Covenant](https://www.contributor-covenant.org/) 2.1.

## Signaler un bug

1. [Cherchez parmi les issues](https://github.com/urlvet/urlvet/issues) pour voir si quelqu'un l'a déjà signalé.
2. Sinon, ouvrez-en une nouvelle et dites-nous :
   - ce que vous avez fait, étape par étape
   - ce que vous attendiez, et ce qui s'est passé à la place
   - quel navigateur et quel système d'exploitation vous utilisez
   - une capture d'écran ou le message d'erreur, si vous en avez. Retirez d'abord les mots de passe et les autres informations privées

## Modifier le code

### 1. Obtenir votre propre copie

Cliquez sur **Fork** en haut de la [page url.vet sur GitHub](https://github.com/urlvet/urlvet). Téléchargez ensuite votre fork et créez une branche, c'est-à-dire une ligne de travail à part pour votre modification :

```bash
git clone https://github.com/<votre-nom-d-utilisateur>/urlvet.git
cd urlvet
git checkout -b my-change
```

### 2. Démarrer la version de développement

Suivez [Installation : Développer](setup.md#développer). Elle se met à jour toute seule pendant que vous modifiez le code.

Où se trouvent les choses :

| Dossier | Ce qu'il contient |
|---|---|
| `server/` | Le backend, écrit en Go. C'est lui qui fait les vérifications |
| `web/website/` | Le site web, écrit en Svelte |
| `web/chrome-extension/` | L'extension Chrome |
| `docker/` | La façon dont tout est empaqueté et démarré |
| `docs/` | La documentation, avec un dossier pour chaque autre langue |

[Comment fonctionne url.vet](architecture.md) explique comment les éléments s'assemblent.

### 3. Faire votre modification

- Limitez-vous à un seul sujet. Deux petites modifications sont plus faciles à relire qu'une grosse.
- Si vous changez un comportement, ajoutez un test. Voir [Tests](testing.md).
- Si vous changez quelque chose que les utilisateurs remarquent, mettez la documentation à jour et ajoutez une courte ligne au [journal des modifications](../../CHANGELOG.md).
- Vous n'êtes pas obligé de mettre les traductions à jour. `make check-docs` liste celles qui en ont besoin.
- Écrivez la documentation et les messages dans un anglais simple que tout le monde peut suivre.

### 4. Vérifier votre travail

```bash
make ci
```

Cette commande met le code en forme et lance tous les tests. Elle demande d'abord [une installation à faire une seule fois](testing.md#lancer-tous-les-tests).

### 5. Enregistrer

```bash
git add <les fichiers modifiés>
git commit -m "fix(api): correct the error for an empty link"
git push origin my-change
```

Commencez le message par le type de modification et, entre parenthèses, la partie concernée :

| Commencez par | Pour |
|---|---|
| `feat` | Une nouveauté |
| `fix` | La correction d'un bug |
| `docs` | La documentation |
| `chore` | La maintenance, comme la mise à jour d'une bibliothèque |

`make ci` se relance quand vous faites un commit : cela prend donc environ une minute.

### 6. Ouvrir une pull request

Une *pull request* nous demande d'ajouter votre modification à url.vet. GitHub affiche un bouton pour cela après votre push. Avant de l'ouvrir, vérifiez que :

- [ ] `make ci` réussit
- [ ] vous avez expliqué **ce que** vous avez modifié et **pourquoi**
- [ ] elle ne contient que des modifications qui vont ensemble
- [ ] vous avez lu et accepté l'[accord de licence de contributeur](../../.github/CLA.md) (voir aussi [l'explication en français](licensing.md))

Cet accord nous donne la permission d'utiliser votre travail dans url.vet. En ouvrant une pull request, vous confirmez que vous l'acceptez.

## Numéros de version

url.vet est en *bêta* : il fonctionne, mais des choses peuvent encore changer. Les numéros de version ont trois parties, comme `0.4.1` :

| Numéro qui change | Ce que cela signifie | Les personnes qui l'hébergent doivent-elles faire quelque chose ? |
|---|---|---|
| Le dernier (`0.4.1` → `0.4.2`) | Des corrections et de petites améliorations | Non |
| Celui du milieu (`0.4` → `0.5`) | Une version plus importante, environ tous les 3 à 6 mois. Elle peut arriver plus tôt si un paramètre doit changer | Peut-être. Les notes de version précisent quoi |
| Le premier (`1.0`) | L'API et les paramètres sont stables, et nous promettons de ne pas les casser | |

Après `0.9` vient `0.10`, et non `1.0`. Une version qui se termine par `-beta.1` ou `-rc.1` sert à essayer une version avant qu'elle soit prête.

### Publier une version

Pour les mainteneurs. Le site url.vet fait toujours tourner la dernière version de `main` et n'attend pas de publication.

1. Mettez à jour le [journal des modifications](../../CHANGELOG.md).
2. Fusionnez `dev` dans `main`.
3. Étiquetez la fusion : `git tag -a v0.4.0 -m "v0.4.0 (beta)"`, puis `git push origin v0.4.0`.
4. Créez une Release GitHub pour cette étiquette et marquez-la comme préversion.

## Merci

Chaque signalement, correction et idée aide url.vet à mieux protéger les gens.

<!-- translated from .github/CONTRIBUTING.md 4437f1416030 -->
