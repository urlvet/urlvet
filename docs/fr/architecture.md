# Comment fonctionne url.vet

<!-- languages -->

[English](../architecture.md) · [中文](../zh/architecture.md) · [Español](../es/architecture.md) · [Português (Brasil)](../pt-BR/architecture.md) · [日本語](../ja/architecture.md) · **Français** · [Русский](../ru/architecture.md) · [Deutsch](../de/architecture.md) · [한국어](../ko/architecture.md) · [Bahasa Indonesia](../id/architecture.md) · [Türkçe](../tr/architecture.md) · [Tiếng Việt](../vi/architecture.md)

<!-- /languages -->

Cette page explique ce qui se passe quand vous vérifiez un lien, ce que url.vet cherche et comment il décide d'un verdict. La première moitié s'adresse à tout le monde. La partie [Pour les développeurs](#pour-les-développeurs) traite du code.

Si vous rencontrez un mot inconnu, cherchez-le dans le [glossaire](glossary.md).

## En bref

Vous donnez un lien à url.vet. Il visite la page à votre place, lance 21 vérifications en même temps et additionne ce qu'il trouve. Il vous donne ensuite :

- un **score** de 0 à 100 ; plus il est élevé, plus c'est sûr
- un **verdict** : Sûr (*Safe*), Suspect (*Suspicious*) ou Risqué (*Risky*)
- les **raisons**, en anglais simple

Aucune intelligence artificielle ne prend la décision. Chaque point vient d'une règle que l'on peut lire.

## Les composants

![Architecture de url.vet](../../assets/fr/architecture.png)

url.vet se compose de quatre éléments. Chacun tourne dans son propre *conteneur*, une boîte fermée qui sépare les programmes les uns des autres :

| Composant | Nom dans Docker | Ce qu'il fait |
|---|---|---|
| Site web | `urlvet-web` | Les pages que vous voyez dans votre navigateur |
| Backend | `urlvet-backend` | Le cerveau. Il lance les vérifications et calcule le score |
| Chrome | `urlvet-chrome` | Un navigateur sans fenêtre. Il prend l'image de la page que vous voyez à côté du résultat |
| Cache | `urlvet-valkey` | Une mémoire à court terme. Il garde les résultats pendant 24 heures : vérifier à nouveau le même lien est instantané |

Votre navigateur charge le site web, qui communique ensuite avec le backend. L'[extension Chrome](chrome-extension.md) et d'autres programmes peuvent aussi communiquer avec le backend.

**Seul le backend peut atteindre Internet.** Chrome ouvre des pages potentiellement dangereuses, il est donc enfermé : tout ce qu'il charge passe par un filtre du backend. Voir [Sécurité](security.md#protection-contre-les-ssrf).

Pour faire ses vérifications, le backend contacte :

- le site web que vous vérifiez
- des serveurs DNS, qui transforment les noms comme `example.com` en adresses
- les registres de domaines (RDAP et WHOIS), qui indiquent quand un domaine a été enregistré
- des listes de mauvais liens connus. Elles sont téléchargées à l'avance : leurs propriétaires n'apprennent donc pas quels liens vous vérifiez
- Google, seulement si la personne qui gère le serveur l'a activé. [Ce que Google voit](configuration.md#listes-de-menaces-aussi-dans-serverenv) dépend du service

## Ce qui se passe quand vous vérifiez un lien

![Les étapes d'une analyse url.vet](../../assets/fr/pipeline.png)

1. **Mettre le lien au propre.** Si vous avez tapé `example.com`, il devient `https://example.com`.
2. **Regarder dans le cache.** Si quelqu'un a vérifié ce lien au cours des dernières 24 heures, vous obtenez ce résultat immédiatement.
3. **Suivre les liens raccourcis.** Un lien comme `bit.ly/abc` ne dit rien de l'endroit où il mène. url.vet le suit, sur 10 étapes au maximum, et vérifie la page à l'arrivée. S'il ne trouve pas l'arrivée, le verdict ne peut pas être meilleur que Suspect.
4. **Lancer 21 vérifications en même temps.** Elles disposent de 15 secondes. Si l'une est trop lente, le résultat indique laquelle manque.
5. **Écarter les fausses alertes.** Certaines choses paraissent étranges, mais sont normales sur des sites connus.
6. **Calculer le score et le verdict.**
7. **Suivre le lien s'il mène ailleurs.** Certains liens vous renvoient vers un autre site. Ce qui compte, c'est l'endroit où vous arrivez : url.vet vérifie donc aussi cette page. Un site célèbre au départ ne peut pas faire paraître sûre une mauvaise page à l'arrivée.
8. **Enregistrer le résultat** pendant 24 heures, sauf si une vérification importante a échoué.
9. **Vous montrer le résultat.** L'image de la page est faite séparément et peut apparaître un peu plus tard.

## Comment fonctionne le score

Chaque vérification peut ajouter des **points de confiance** (bons signes) ou des **points de risque** (signes d'alerte). Chaque total va de 0 à 100.

### Formule de calcul

```
score = 50 + (confiance − risque) ÷ 2
```

Un lien dont url.vet ne sait rien obtient 50, exactement au milieu. Les bons signes font monter le score et les signes d'alerte le font baisser.

| Score | Verdict | Ce que cela veut dire |
|---|---|---|
| 65 à 100 | **Sûr** (*Safe*) | Rien d'inquiétant n'a été trouvé, et il y a de bons signes |
| 30 à 64 | **Suspect** (*Suspicious*) | Soyez prudent. Quelque chose cloche, ou l'on en sait trop peu |
| 0 à 29 | **Risqué** (*Risky*) | Signes d'alerte forts. Ne saisissez aucune information |

**Un exemple.** Un site a 80 points de confiance et 10 points de risque. Son score est 50 + (80 − 10) ÷ 2 = 85 : il est donc Sûr.

**Deux choses ne peuvent jamais être Sûres**, même si le site est très fiable :

- **un programme à télécharger depuis un site où n'importe qui peut envoyer des fichiers**, comme GitHub ou Google Drive. Le site est digne de confiance, mais la personne qui a envoyé le fichier ne l'est peut-être pas
- **un lien raccourci que l'on ne peut pas suivre**, car personne ne sait où il mène

Leur score s'arrête à 64.

## Ce que url.vet vérifie

Les 21 vérifications cherchent 39 signes, en sept groupes.

**Le lien lui-même** (8 signes). Aucune connexion à Internet n'est nécessaire.

1. Il utilise un simple numéro (une adresse IP) à la place d'un nom
2. Il utilise le *punycode*, une façon d'écrire les lettres étrangères qui peut cacher un faux nom
3. C'est un lien raccourci. Dans ce cas, c'est la page à laquelle il mène qui est vérifiée
4. Il est très long, plus de 150 caractères
5. Il a beaucoup de parties, plus de 6 dossiers de profondeur
6. Il contient des mots souvent utilisés par les liens de phishing, comme `login`, `verify`, `secure` ou `update`
7. Il a trop de parties avant le nom de domaine, comme dans `login.bank.secure.example.com`
8. Il contient des lettres étrangères qui ressemblent aux lettres normales, comme un `а` russe dans `аpple.com`

Les signes 4 et 5 ne comptent pas contre les sites connus.

**La connexion** (4 signes)

9. Il passe par de nombreuses adresses avant d'arriver
10. Il aboutit sur un autre site. Cela ne compte pas quand un site connu vous envoie vers un autre site connu ou vers l'un des siens
11. Le site exige des connexions sécurisées (HSTS)
12. La page se charge correctement ou affiche une erreur

**Les enregistrements d'adresse du domaine, DNS** (3 signes)

13. Le domaine a des serveurs de noms qui fonctionnent
14. Il peut recevoir des e-mails
15. Le nom mène à une adresse réelle

**Le certificat de sécurité** (2 signes). C'est ce qui se cache derrière le cadenas de votre navigateur.

16. Il y en a un, et il a été fait pour ce site
17. Il est valide, n'a pas expiré, vient d'un émetteur connu et figure dans un registre public

**L'histoire et le nom du domaine** (6 signes)

18. La popularité du site, d'après une liste du million de sites les plus visités. Ne pas y figurer ne compte contre un site que s'il est récent ou si son âge est inconnu
19. La terminaison, comme `.gov` (fiable) ou une autre que les escrocs utilisent beaucoup. L'hébergement gratuit compte ici aussi : une page comme `someone.github.io` est jugée pour elle-même, pas sur la réputation de GitHub
20. L'âge du domaine. Moins de 90 jours est un signe d'alerte, car les sites de phishing sont généralement tout neufs. Plus d'un an est un bon signe, encore meilleur après 3 puis 5 ans. Certains pays ne publient pas cette information : elle ne compte alors dans aucun sens
21. Si ses enregistrements d'adresse sont signés numériquement (DNSSEC)
22. Si le nom ressemble à des lettres au hasard produites par un ordinateur
23. Si le nom en imite un connu : une faute d'orthographe dans l'un des 5 000 sites les plus visités (`paypa1.com`), ou l'un de plus de 500 noms de marque avec des mots en plus (`paypal-login.com`)

**La page** (12 signes)

24. Elle vous demande de vous connecter, sur un site récent ou inconnu
25. Elle demande des données de carte bancaire
26. Elle demande des informations personnelles
27. Elle a un cadre caché, qui peut servir à voler des clics ou des mots de passe
28. Elle a des images de suivi invisibles
29. Son titre cite une marque à laquelle le domaine n'appartient pas. url.vet connaît plus de 500 marques, des banques aux sociétés de livraison
30. Un formulaire envoie ce que vous tapez à un autre site
31. Elle demande un mot de passe sans connexion sécurisée
32. Un script vous renvoie vers un autre site
33. L'hébergeur a remplacé la page par un avertissement
34. La page se trouve dans l'un des dossiers internes de WordPress, où des criminels cachent des pages sur des sites piratés
35. Elle télécharge un programme (`.exe`, `.msi`, `.apk`, `.dmg`, etc.)

**Les listes de mauvais liens connus** (4 signes)

36. Ce lien précis a été signalé. La liste de PhishTank est toujours utilisée ; URLhaus et OpenPhish peuvent être activés
37. D'autres pages du même site ont été signalées. Cela ne compte que lorsqu'une seule personne contrôle tout le site
38. Google Safe Browsing ou Web Risk met en garde contre lui, si ces services sont activés
39. PhishTank le connaît quand on l'interroge directement. Cela n'arrive que tant que sa liste n'est pas chargée

---

## Pour les développeurs

### Où se trouve le code

```
server/                     le backend, en Go
├── cmd/urlvet/             là où le programme démarre
├── internal/
│   ├── analyzer/           lance les vérifications et note le résultat
│   │   ├── analyze.go      l'ordre des étapes, les liens raccourcis, le cache
│   │   ├── runner.go       lance les vérifications en même temps, avec une limite de temps
│   │   ├── tasks.go        les 21 vérifications
│   │   ├── exceptions.go   les fausses alertes connues, écartées avant la notation
│   │   ├── redirects.go    quelles destinations suivre
│   │   └── result.go       points, verdict et raisons
│   ├── handler/            les adresses web (endpoints) et ce qu'elles renvoient
│   │   ├── router.go       la liste de tous les endpoints
│   │   └── middleware/     limite de requêtes, connexion admin, métriques, journal des requêtes
│   ├── service/
│   │   ├── checks/         le code de chaque vérification, et les connexions sûres
│   │   ├── screenshot/     les aperçus de page, et le filtre de Chrome
│   │   ├── cache/          communique avec Valkey
│   │   ├── threatfeeds/    les listes de mauvais liens, et les services de Google
│   │   ├── typosquat/      les noms ressemblants
│   │   ├── domaininfo/     l'âge et l'enregistrement du domaine
│   │   └── rank/           la popularité
│   ├── constants/          marques, raccourcisseurs de liens, hébergeurs, durées du cache
│   ├── logger/             les journaux, sans les liens ni les adresses IP
│   └── admintoken/         les jetons de connexion admin
web/
├── website/                le site web, en SvelteKit
└── chrome-extension/       l'extension Chrome
docker/
├── dev/                    version de développement
└── prod/                   version normale
docs/                       ces pages, avec un dossier pour chaque autre langue
```

### Comment se déroule une analyse

- `GET /api/v1/analyze?url=…` arrive dans `handler/analyze.go`, qui appelle `analyzer.Analyze`.
- Chaque vérification est une *tâche* qui tourne dans sa propre goroutine. Les tâches partagent un `Input` en lecture seule et écrivent dans un `Output` protégé par un verrou. Si l'une plante, les autres continuent.
- L'analyse complète dispose de 15 secondes. Une destination suivie a ses propres 12 secondes, et deux au plus sont suivies.
- Quand une destination est suivie, la confiance ne vient que de l'endroit où le lien aboutit. Le risque vient aussi du lien lui-même et des étapes intermédiaires. Le rapport les montre dans `redirected_from` et `origin`.
- `applyExceptions` s'exécute avant `GenerateResult`, qui attribue les points et rédige les raisons.
- Un résultat n'est pas mis en cache si une vérification qui pourrait changer le verdict a échoué.

### Les deux versions

| | Développement | Normale (production) |
|---|---|---|
| Démarrer avec | `make dev-start` | `make start` |
| Backend | Se reconstruit quand vous modifiez le code | Un seul programme compilé, sur Alpine Linux |
| Site web | Vite, sur le port 5173 | Des fichiers prêts à l'emploi servis par Caddy, sur le port 3000 |
| Port 6379 du cache | Ouvert à votre propre ordinateur | Fermé |

Docker utilise deux réseaux. `urlvet-net` relie le site web, le backend et le cache. `urlvet-chrome-net` ne relie que Chrome et le backend, et n'a pas accès à Internet.

Pour lancer l'une ou l'autre version, voir [Installation](setup.md). Pour les raisons de ces choix, voir [Choix de conception](design-decisions.md).

<!-- translated from docs/architecture.md cf31c081ad68 -->
