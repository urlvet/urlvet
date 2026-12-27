<div align="center">

# url.vet

**un lien louche ? passez-le à url.vet**

**Site web : [url.vet](https://url.vet)**


Vous n'êtes pas sûr qu'un lien soit sans danger ? Collez-le dans url.vet. Il visite la page à votre place, cherche des signes d'arnaque, puis vous donne un score, un verdict clair et une image de la page, avec chaque raison expliquée en anglais simple.

**Gratuit et open source · Sans inscription · Site web, extension Chrome et API · Votre propre copie avec Docker**

> Une alternative open source à VirusTotal, CheckPhish et URLScan.io, que vous pouvez faire tourner vous-même


[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Svelte](https://img.shields.io/badge/Svelte-5-orange?logo=svelte)](https://svelte.dev)
[![License](https://img.shields.io/badge/License-AGPL--3-blue.svg)](../../LICENSE)
[![GitHub stars](https://img.shields.io/github/stars/urlvet/urlvet?style=social)](https://github.com/urlvet/urlvet)
[![Last Commit](https://img.shields.io/github/last-commit/urlvet/urlvet)](https://github.com/urlvet/urlvet/commits/main)

<!-- languages -->

[English](../../README.md) · [中文](README.zh.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · [日本語](README.ja.md) · **Français** · [Русский](README.ru.md) · [Deutsch](README.de.md) · [한국어](README.ko.md) · [Bahasa Indonesia](README.id.md) · [Türkçe](README.tr.md) · [Tiếng Việt](README.vi.md)

<!-- /languages -->

[⚡ Démarrage rapide](#démarrage-rapide) · [⚙️ Comment ça marche](#comment-ça-marche) · [🏛 Les composants](#les-composants) · [📚 Documentation](#documentation) · [🤝 Contribuer](#contribuer)

<sub>Aussi appelé URLvet · Anciennement SafeSurf</sub>

</div>

---

## Voir url.vet en action

![Démonstration de la détection de phishing](../../assets/demo.gif)

Essayez-le sur **[url.vet](https://url.vet)**. C'est gratuit et vous n'avez pas besoin de compte.


## Démarrage rapide

**Vous voulez juste vérifier un lien ?** Allez sur [url.vet](https://url.vet). Il n'y a rien à installer.

**Vous voulez votre propre copie ?** Il vous faut [Docker](https://docs.docker.com/get-started/get-docker/), un programme gratuit qui fait tourner url.vet et tout ce dont il a besoin. Ouvrez ensuite un terminal et suivez ces étapes.

**1. Téléchargez url.vet et créez vos fichiers de configuration :**

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

**2. Ajoutez deux secrets.** Lancez deux fois `openssl rand -hex 32` pour créer deux mots de passe aléatoires. Placez l'un après `ADMIN_JWT_SECRET=` dans le fichier `server/.env`, et l'autre après `CACHE_PASSWORD=` dans le fichier `docker/prod/.env`.

**3. Démarrez-le.** La première fois, cela prend quelques minutes :

```bash
make start
```

**4. Ouvrez [localhost:3000](http://localhost:3000)** dans votre navigateur et vérifiez un lien.

Vous débutez ? Le [guide d'installation](../fr/setup.md) explique chaque étape, y compris sous Windows. Si quelque chose ne va pas, consultez le [Dépannage](../fr/troubleshooting.md). Pour que d'autres personnes utilisent votre copie par Internet, consultez le [Déploiement](../fr/deployment.md).


## Ce que vous obtenez

- **Une réponse claire :** Sûr (*Safe*), Suspect (*Suspicious*) ou Risqué (*Risky*), avec un score de 0 à 100
- **Les raisons :** tout ce que url.vet a trouvé, en anglais simple
- **Une image de la page,** pour ne pas avoir à l'ouvrir vous-même
- **Des vérifications en direct :** url.vet regarde la page telle qu'elle est maintenant, pas seulement d'anciens signalements
- **Le respect de la vie privée :** ni compte, ni cookies, ni traceurs


## Comparaison

Chacun de ces outils a ses points forts :

| | url.vet | VirusTotal | Google Safe Browsing | urlscan.io |
|---|---|---|---|---|
| **Idéal pour** | Savoir si un lien est sûr, et pourquoi | Obtenir l'avis de nombreuses entreprises de sécurité | Être averti automatiquement pendant la navigation | Étudier précisément ce que fait une page |
| **Comment il décide** | Des règles que chacun peut lire, et des listes de menaces | Plus de 70 analyseurs et listes de blocage | Les propres listes de Google | Ses propres analyses et recherches, IA comprise |
| **Ce que vous obtenez** | Un verdict, avec des raisons en langage simple | Le verdict de chaque analyseur et des détails techniques | Le type de menace, si le lien est dans la liste | Un rapport technique détaillé |
| **Image de la page** | ✅ | ❌ | ❌ | ✅ |
| **Confidentialité de vos vérifications** | Jamais publiées. Les résultats enregistrés sont supprimés après 24 heures | Les rapports sont partagés avec sa communauté et ses partenaires | Les applications peuvent vérifier sans envoyer le lien complet à Google | Dépend de la visibilité que vous choisissez |
| **Protection dans le navigateur** | L'extension Chrome vous avertit des pages risquées¹ | L'extension vérifie les liens à votre demande | Intégrée à Chrome et à d'autres navigateurs | Extension pour Chrome et Firefox |
| **Vérifie aussi les fichiers** | ❌ | ✅ | ❌ | ❌ |
| **Open source, et vous pouvez faire tourner votre propre copie** | ✅ | ❌ | ❌ | ❌ |

¹ Pour l'instant, à installer [depuis ce dépôt](../fr/chrome-extension.md).

**Quand utiliser un autre outil :** choisissez VirusTotal pour vérifier un fichier ou voir l'avis de nombreux analyseurs, et urlscan.io pour examiner une page en profondeur. Dans tous les cas, gardez activée la protection intégrée à votre navigateur. Si un lien est vraiment important, vérifiez-le avec plusieurs outils.

<sub>Vérifié en décembre 2026 dans la documentation de [VirusTotal](https://docs.virustotal.com/docs/how-it-works), [Safe Browsing](https://developers.google.com/safe-browsing/reference) et [urlscan.io](https://urlscan.io/about/). Une erreur ou une information dépassée ? [Dites-le-nous](https://github.com/urlvet/urlvet/issues).</sub>

## À qui s'adresse url.vet

- **À toute personne** qui a reçu un lien étrange dans un message ou un e-mail
- **Aux personnes attachées à leur vie privée.** Nos journaux ne contiennent ni votre adresse IP ni les liens complets que vous vérifiez. Le site que vous vérifiez voit notre serveur, jamais vous
- **Aux développeurs** qui veulent vérifier des liens dans leurs propres programmes
- **Aux équipes de sécurité et aux chercheurs**


## Vetty

Vetty est le trombone dans le coin du site. Il vous fait visiter et vous aide à comprendre vos résultats. Il s'inspire de Clippy, le trombone assistant d'anciens logiciels de bureautique.


## L'utiliser depuis votre propre programme

url.vet a une API, un moyen pour d'autres programmes de vérifier des liens. Envoyez-lui un lien :

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

Vous recevez le verdict et les raisons, dans `result`. Voici un exemple raccourci :

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "good_reasons": ["Long-standing domain history (31 years 2 months)."],
      "neutral_reasons": ["No email server configured for this domain."],
      "bad_reasons": null
    }
  },
  "incomplete": false
}
```

La [référence de l'API](../fr/api.md) décrit tout ce qu'elle renvoie.


## Comment ça marche

url.vet lance 21 vérifications en même temps et cherche 39 signes, bons ou mauvais. Chacun ajoute de la confiance ou du risque, et l'ensemble donne le score :

| Score | Verdict | Ce que cela veut dire |
|---|---|---|
| 65 à 100 | **Sûr** (*Safe*) | Rien d'inquiétant n'a été trouvé, et il y a de bons signes |
| 30 à 64 | **Suspect** (*Suspicious*) | Soyez prudent. Quelque chose cloche, ou l'on en sait trop peu |
| 0 à 29 | **Risqué** (*Risky*) | Signes d'alerte forts. Ne saisissez aucune information |

Un lien dont url.vet ne sait rien commence au milieu, à 50. Les liens raccourcis, comme `bit.ly/abc`, sont d'abord suivis, puis c'est la page à laquelle ils mènent qui est vérifiée.

Voici ce qu'il examine :

| Groupe | Exemples |
|---|---|
| **Le lien lui-même** | Des chiffres à la place d'un nom, des lettres qui ont seulement l'air normales, des mots comme `login` ou `verify` |
| **La connexion** | Le renvoi vers d'autres sites, les connexions sécurisées |
| **Les enregistrements d'adresse (DNS)** | Si le domaine est correctement configuré |
| **Le certificat de sécurité** | S'il est valide et appartient bien à ce site |
| **Le domaine** | Son âge, sa popularité, et si son nom imite l'une de plus de 500 marques (`paypal-login.com`) |
| **La page** | Les formulaires qui demandent un mot de passe ou des données de carte, un nom de marque qui ne correspond pas à l'adresse, des parties cachées, des téléchargements de programmes |
| **Les listes de mauvais liens connus** | PhishTank, plus URLhaus, OpenPhish et Google s'ils sont activés |

Aucune IA ne décide du verdict. Chaque point vient d'une règle que l'on peut lire : url.vet peut donc toujours vous dire pourquoi. La [liste complète des vérifications](../fr/architecture.md#ce-que-urlvet-vérifie) explique les 39 signes.

![Les étapes d'une analyse url.vet](../../assets/fr/pipeline.png)


## Ce que url.vet ne peut pas faire

- **Il peut se tromper.** Un nouveau site honnête peut paraître suspect, et une contrefaçon très habile peut paraître correcte.
- **« Sûr » n'est pas une garantie.** Cela veut dire que url.vet n'a rien trouvé d'inquiétant. Si un message vous presse ou vous demande de l'argent ou des mots de passe, restez prudent malgré tout.


## Les composants

url.vet se compose de quatre programmes qui tournent ensemble dans Docker :

![Architecture de url.vet](../../assets/fr/architecture.png)

| Composant | Ce qu'il fait |
|---|---|
| **Site web** (`urlvet-web`) | Les pages que vous voyez. Réalisé avec SvelteKit |
| **Backend** (`urlvet-backend`) | Lance les vérifications et calcule le score. Écrit en Go |
| **Chrome** (`urlvet-chrome`) | Prend l'image de la page. Il n'a pas d'accès direct à Internet : tout ce qu'il charge passe par un filtre de sécurité dans le backend |
| **Cache** (`urlvet-valkey`) | Garde les résultats pendant 24 heures : vérifier à nouveau le même lien est instantané |

[Comment fonctionne url.vet](../fr/architecture.md) donne plus de détails.


## Documentation

| Je veux… | À lire |
|---|---|
| Le faire tourner sur mon ordinateur | [Installation](../fr/setup.md) |
| Le mettre sur un serveur pour d'autres personnes | [Déploiement](../fr/deployment.md) |
| Résoudre un problème | [Dépannage](../fr/troubleshooting.md) |
| Modifier un paramètre | [Configuration](../fr/configuration.md) |
| Définir le mot de passe administrateur | [Sécurité](../fr/security.md) |
| Faire des sauvegardes, lire les journaux | [Maintenance](../fr/maintenance.md) |
| Comprendre comment il décide | [Comment ça marche](../fr/architecture.md) |
| Chercher un mot | [Glossaire](../fr/glossary.md) |
| L'utiliser depuis mon programme | [Référence de l'API](../fr/api.md) |
| L'ajouter à Chrome | [Extension Chrome](../fr/chrome-extension.md) |
| Connaître sa vitesse, ou les raisons de sa conception | [Performances](../fr/performance.md) · [Choix de conception](../fr/design-decisions.md) |
| Lancer les tests | [Tests](../fr/testing.md) |

Essayez l'API dans votre navigateur : [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html)


## Citation

Si vous utilisez ce projet dans un travail universitaire ou de recherche, merci de le citer : voir [CITATION.cff](../../CITATION.cff).

## Licence

Copyright (C) 2021–2026 Abhishek K P

Vous avez le choix entre deux licences :

- **Gratuite :** la [GNU Affero General Public License v3.0](../../LICENSE) (AGPL-3.0). Vous pouvez utiliser, modifier et héberger url.vet gratuitement. Si vous proposez à d'autres une version modifiée par Internet, vous devez partager son code source avec eux.
- **Commerciale :** une [licence](../../COMMERCIAL.md) payante pour les entreprises qui ne peuvent pas partager leurs modifications.

La page [Licences](../fr/licensing.md) explique les deux en français.


## Contribuer

- Vous avez trouvé un bug ? → [Ouvrez un ticket](https://github.com/urlvet/urlvet/issues)
- Vous avez une question ou une idée ? → [Lancez une discussion](https://github.com/urlvet/urlvet/discussions)
- Vous voulez aider ? → [Guide de contribution](../fr/contributing.md). Vous n'avez pas besoin d'être programmeur

Si ce projet vous a été utile, pensez à lui donner une étoile.

<!-- translated from README.md 1b8341de958e -->
