# Choix de conception

<!-- languages -->

[English](../design-decisions.md) · [中文](../zh/design-decisions.md) · [Español](../es/design-decisions.md) · [Português (Brasil)](../pt-BR/design-decisions.md) · [日本語](../ja/design-decisions.md) · **Français** · [Русский](../ru/design-decisions.md) · [Deutsch](../de/design-decisions.md) · [한국어](../ko/design-decisions.md) · [Bahasa Indonesia](../id/design-decisions.md) · [Türkçe](../tr/design-decisions.md) · [Tiếng Việt](../vi/design-decisions.md)

<!-- /languages -->

Cette page explique pourquoi url.vet fonctionne ainsi. Chaque partie dit ce que nous avons choisi, pourquoi, et ce que cela nous coûte.

## Comment il juge les liens

### Pas d'intelligence artificielle

**Quoi :** url.vet utilise des règles écrites par des personnes. Aucune IA ni aucun modèle d'apprentissage automatique ne décide du verdict.

**Pourquoi :** nous voulons que chaque verdict soit accompagné de raisons que vous pouvez comprendre et vérifier. Un modèle d'IA en repérerait peut-être davantage, mais il est souvent incapable de dire *pourquoi* il a signalé un lien, et il faudrait alors le croire sur parole.

**Le prix à payer :** des pages de phishing très habiles, correctes à tous les points de vue, peuvent passer entre les mailles. Si nous ajoutons un jour l'apprentissage automatique, ce sera un signe de plus parmi les autres, pas un remplacement.

### Liens raccourcis : vérifier là où ils mènent

**Quoi :** pour un lien raccourci comme `bit.ly/abc`, url.vet trouve la vraie page et la vérifie. S'il ne la trouve pas, le verdict ne peut pas être meilleur que Suspect (*Suspicious*).

**Pourquoi :** un lien raccourci ne vous dit rien sur sa destination. Et comme bit.ly est lui-même un site populaire et de confiance, tous les liens raccourcis paraîtraient sûrs si nous ne jugions que bit.ly.

### Redirections : juger la page où l'on arrive

**Quoi :** certains liens ouvrent un site puis vous envoient vers un autre. url.vet ne retient les bons signes que de la *dernière* page, mais les signes d'alerte de chaque étape.

**Pourquoi :** vous tapez votre mot de passe sur la dernière page : c'est donc elle qui doit mériter votre confiance. Un lien qui commence sur google.com peut finir n'importe où. Mais si le lien lui-même était trompeur, une page propre à l'arrivée ne l'excuse pas.

**Détails :**

- Se déplacer au sein d'un même site ou d'une même entreprise, par exemple de zoom.us à zoom.com, ne compte pas comme un départ.
- Si le lien figure sur une liste de mauvais liens connus, il est Risqué (*Risky*), où qu'il aboutisse.
- Quand un site *inconnu* envoie url.vet vers un site *célèbre*, url.vet ne s'y fie pas. Les escrocs le font exprès : ils envoient les scanners vers google.com et les vraies personnes vers la fausse page. Ce saut compte contre le lien.
- Quand un site inconnu mène à un autre, url.vet le suit, et l'étape supplémentaire compte comme un signe d'alerte.

### Certaines choses ne peuvent pas être déclarées sûres

**Quoi :** deux constats plafonnent le score à 64 (Suspect, *Suspicious*) au lieu de retirer des points : un téléchargement de programme depuis un site où n'importe qui peut envoyer des fichiers, et un lien raccourci qu'on ne peut pas suivre.

**Pourquoi :** GitHub est un site de confiance, mais un programme sur GitHub n'est pas plus fiable que l'inconnu qui l'a mis en ligne. La bonne réputation de GitHub apporte tant de points qu'en retirer quelques-uns ne changerait rien. Un plafond dit ce que nous pensons vraiment : nous ne pouvons pas promettre que c'est sûr.

### Hébergement gratuit : juger chaque site pour lui-même

**Quoi :** un site comme `something.weebly.com` ne profite pas de l'ancienneté ni de la popularité de Weebly.

**Pourquoi :** n'importe qui peut en créer un en quelques minutes. Avant cette règle, `xfinitylogin.weebly.com`, une fausse page de connexion, était notée Sûr (*Safe*) parce que Weebly est ancien et populaire.

### Noms de marque : stricts et souples

**Quoi :** certaines expressions, comme « PayPal », comptent où qu'elles apparaissent dans le titre d'une page. D'autres, comme « Santander » ou « Amazon », ne comptent que si la page vous demande de vous connecter ou de payer, ou si elle est sur un hébergement gratuit.

**Pourquoi :** « Facebook » au-dessus d'un formulaire de connexion sur un site inconnu est un fort signe de phishing. Mais Santander est aussi une ville, et l'Amazone (Amazon en anglais) est aussi une forêt tropicale. Séparer les noms permet d'attraper les contrefaçons sans accuser les blogs de voyage. Les sites connus peuvent citer n'importe quelle marque, sauf s'il s'agit d'endroits où n'importe qui peut publier.

## Confidentialité

### Les listes de menaces sont téléchargées

**Quoi :** url.vet télécharge des listes de mauvais liens connus et cherche dans sa propre copie, au lieu d'interroger le propriétaire de la liste à propos de chaque lien.

**Pourquoi :** c'est instantané, cela fonctionne toujours, et personne n'apprend quels liens vous vérifiez. Quand nous interrogions PhishTank pour chaque lien, il refusait environ trois requêtes sur quatre parce qu'elles étaient trop fréquentes.

**Le prix à payer :** notre copie peut avoir jusqu'à 6 heures de retard, et elle ne contient pas les signalements que PhishTank n'a pas encore confirmés.

Seules les listes dont les règles le permettent sont actives dès le départ. Voir [qui peut utiliser chaque liste](configuration.md#listes-de-menaces-aussi-dans-serverenv).

### Google Safe Browsing ne reçoit pas votre lien

**Quoi :** url.vet n'envoie à Google que les premiers caractères d'une version brouillée du lien. Google renvoie tout ce qui commence de la même façon, et url.vet trouve lui-même la correspondance.

**Pourquoi :** notre page de confidentialité promet de dire où vont vos liens. De cette façon, Google ne peut pas savoir lequel vous avez vérifié. C'était plus long à construire que d'envoyer le lien, mais cela en vaut la peine.

### Les journaux laissent des choses de côté

**Quoi :** les journaux de url.vet ne contiennent que le nom du site, pas le lien complet, et aucune adresse IP.

**Pourquoi :** les liens complets peuvent contenir des informations privées, comme un code de réinitialisation de mot de passe.

---

## Pour les développeurs

### Go pour le backend

L'essentiel d'une analyse consiste à attendre d'autres serveurs. Go permet d'en attendre facilement plusieurs à la fois et de continuer si une vérification plante. Le résultat est un seul petit programme, sans rien d'autre à installer.

### Les 21 vérifications démarrent ensemble

C'est la vérification la plus lente qui fixe la durée totale, quel que soit l'ordre. Lancer d'abord les vérifications rapides et sauter les autres rendrait le code plus difficile à suivre pour un gain minime.

Le prix à payer est que chaque analyse fait tout le travail, même quand une vérification précoce a déjà tranché. Les aperçus de page font exception : c'est une requête à part, faite seulement quand quelqu'un en veut un.

### Une requête pour trois vérifications

Les redirections, HSTS et le code de la page proviennent tous de la même réponse : `httpCombinedTask` ne la récupère donc qu'une fois. HSTS est lu dans la propre réponse du site analysé, pas à la dernière étape, car un téléchargement depuis github.com aboutit sur un serveur de stockage qui ne l'envoie pas.

### Valkey au lieu d'une base de données

url.vet a seulement besoin de retrouver rapidement « ce lien → ce résultat » et de l'oublier au bout d'un jour. Un cache fait exactement cela. Le prix à payer est qu'il n'y a pas d'historique à long terme des vérifications. Il faudrait pour cela une base de données, qui figure sur notre liste d'idées.

### SvelteKit pour le site web

Le même code peut être construit de deux façons. Quand vous l'hébergez vous-même, c'est un dossier de fichiers tout prêts que Caddy sert, sans rien de plus à faire tourner ou à mettre à jour. Sur url.vet, il tourne sur un serveur, ce qui permet aux liens partagés d'afficher une image d'aperçu.

Dans les deux cas, le navigateur du visiteur parle directement au backend. C'est pourquoi le backend doit autoriser l'adresse du site web (`CORS_ALLOWED_ORIGINS`).

### Notre propre Chrome pour les aperçus de page

Nous faisons tourner Chrome nous-mêmes et le pilotons avec une bibliothèque appelée chromedp, au lieu de payer un service de captures d'écran. Cela ne coûte rien par image, et aucune autre entreprise n'apprend quelles pages sont vérifiées. Le prix à payer est d'environ 300 Mo de mémoire ou plus.

### Gin pour l'API

Gin est une bibliothèque Go très répandue qui gère les adresses web et les étapes communes, comme les limites de requêtes. Sans elle, il nous faudrait les écrire nous-mêmes.

### slog pour les journaux

`slog` fait partie de Go : il n'ajoute donc rien à installer. Toute la journalisation passe par `internal/logger`, qui retire les informations privées à un seul endroit. Les journaux sont du texte en couleur en développement et du JSON sinon.

### La licence AGPL-3.0

N'importe qui peut utiliser et modifier url.vet gratuitement. Si une entreprise propose une version modifiée sous forme de service, elle doit partager ses modifications, pour que les améliorations restent disponibles à tous. Les entreprises qui ne peuvent pas le faire peuvent acheter une [licence commerciale](../../COMMERCIAL.md).

<!-- translated from docs/design-decisions.md ebf5f0608ac1 -->
