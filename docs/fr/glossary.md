# Glossaire

<!-- languages -->

[English](../glossary.md) · [中文](../zh/glossary.md) · [Español](../es/glossary.md) · [Português (Brasil)](../pt-BR/glossary.md) · [日本語](../ja/glossary.md) · **Français** · [Русский](../ru/glossary.md) · [Deutsch](../de/glossary.md) · [한국어](../ko/glossary.md) · [Bahasa Indonesia](../id/glossary.md) · [Türkçe](../tr/glossary.md) · [Tiếng Việt](../vi/glossary.md)

<!-- /languages -->

Des explications courtes et simples des mots utilisés dans url.vet et sa documentation, de A à Z.

## A

**Adresse IP** : le numéro qui identifie une connexion sur Internet, comme `93.184.216.34`. Les sites honnêtes utilisent un nom : un lien avec un simple numéro est donc un signe d'alerte.

**Âge du domaine** : depuis combien de temps un domaine est enregistré. Les sites de phishing n'ont généralement que quelques jours ou quelques semaines. Moins de 90 jours est un signe d'alerte, et plus d'un an est un bon signe.

**AGPL-3.0** : la licence de url.vet. Vous pouvez utiliser, modifier et partager url.vet gratuitement. Si vous faites tourner une version modifiée comme service pour d'autres personnes, vous devez partager vos modifications avec elles.

**Analyseur** (*analyzer*) : la partie de url.vet qui lance toutes les vérifications d'un lien et rassemble les résultats.

**API** : un moyen pour un programme d'en utiliser un autre. Le site web de url.vet utilise l'API de url.vet pour vérifier des liens, et vos propres programmes le peuvent aussi. Voir la [référence de l'API](api.md).

**Attaque par homographes** : l'utilisation de lettres qui se ressemblent pour imiter un nom. Dans `аpple.com`, la première lettre est un `а` russe : c'est donc un autre site.

**Auto-hébergement** (*self-hosting*) : faire tourner votre propre copie d'un service sur votre ordinateur ou votre serveur.

## B

**Backend** : la partie de url.vet qui tourne sur le serveur et fait le travail. Vous ne la voyez pas directement.

## C

**Cache** : une mémoire à court terme. url.vet garde les résultats terminés pendant 24 heures : vérifier à nouveau le même lien est donc instantané. Un *cache hit* veut dire que le résultat était déjà là. Un *cache miss* veut dire que url.vet doit vérifier le lien.

**Caddy** : un programme qui reçoit les visiteurs d'un site web et leur donne une connexion `https://` sécurisée.

**Certificat (certificat TLS ou SSL)** : la carte d'identité numérique d'un site web. C'est lui qui rend possible le cadenas de votre navigateur. En avoir un ne prouve pas qu'un site est honnête, car les escrocs peuvent en obtenir aussi.

**Certificate Transparency (journal CT)** : un registre public de tous les certificats. Un certificat qui n'y figure pas est un peu inhabituel.

**Chrome sans fenêtre** (*headless Chrome*) : un navigateur Chrome qui n'affiche pas de fenêtre. url.vet l'utilise pour prendre une image de la page, pour que vous n'ayez pas à l'ouvrir vous-même.

**Combo-squatting** : l'ajout de mots à un nom de marque pour qu'un faux domaine paraisse vrai, comme `paypal-login.com`. url.vet cherche plus de 500 noms de marque utilisés de cette façon.

**Conteneur** : une boîte fermée qui contient un programme et tout ce dont il a besoin. url.vet tourne dans quatre conteneurs. Voir *Docker*.

**CORS** : une règle des navigateurs sur les sites web autorisés à utiliser une API. Si votre propre site n'est pas autorisé, ses vérifications échouent. Voir [le paramètre](configuration.md#général).

## D

**Dépôt** (*repository*, *repo*) : le dossier qui contient le code d'un projet et son historique.

**DNS** : l'annuaire téléphonique d'Internet. Il transforme un nom comme `example.com` en numéro utilisé par les ordinateurs.

**DNSSEC** : une signature numérique sur les enregistrements DNS, qui prouve que personne ne les a modifiés. En avoir une est un bon signe. Ne pas en avoir ne veut rien dire, car la plupart des sites honnêtes n'en ont pas.

**Docker** : un programme gratuit qui fait tourner d'autres programmes dans des conteneurs, pour ne pas avoir à installer chaque élément vous-même.

**Domaine** : le nom d'un site web, comme `example.com`.

**Domaine enregistrable** : la partie d'une adresse que quelqu'un a enregistrée et possède. Dans `mail.google.co.uk`, c'est `google.co.uk`. Les développeurs l'appellent aussi *eTLD+1*.

## E

**Endpoint** (point d'accès) : une adresse web d'une API qui remplit une fonction. `/api/v1/analyze` vérifie un lien.

**Enregistrement MX** : indique où un domaine reçoit ses e-mails. Un domaine qui n'en a pas ne peut pas en recevoir, ce qui est légèrement inhabituel pour une vraie entreprise.

**Enregistrement NS** : indique quels serveurs contiennent les enregistrements DNS d'un domaine. S'il est absent, le domaine est mal configuré, expiré ou inutilisé.

**Entropie** : à quel point un texte paraît aléatoire. `xq2k9f.net` paraît plus aléatoire que `sunflower.net`. Les criminels laissent souvent un ordinateur inventer leurs noms de domaine.

**eTLD+1** : voir *Domaine enregistrable*.

## F

**Faux positif** : une fausse alerte. Un site honnête que url.vet juge Suspect (*Suspicious*) ou Risqué (*Risky*), souvent parce qu'il est récent.

## G

**Goroutine** : une petite tâche dans un programme écrit en Go. Beaucoup peuvent tourner en même temps. url.vet en utilise une pour chacune de ses 21 vérifications.

## H

**Hash** : une version brouillée d'un texte. Le même texte donne toujours le même hash, mais on ne peut pas retrouver le texte à partir du hash. url.vet enregistre un hash du mot de passe administrateur au lieu du mot de passe.

**HSTS** : un moyen pour un site web de dire aux navigateurs de toujours utiliser une connexion sécurisée. En disposer est un petit bon signe.

## I

**iframe** : une page affichée à l'intérieur d'une autre page. Une iframe *cachée* peut servir à voler des clics ou à charger quelque chose de nuisible sans que vous le remarquiez.

**Incohérence de marque** (*brand mismatch*) : quand le titre d'une page cite une entreprise, mais que le domaine ne lui appartient pas. Par exemple, une page intitulée « PayPal Login » sur `my-shop-site.com`.

## J

**Jeton** (*token*) : un laissez-passer temporaire. Quand vous vous connectez comme administrateur, vous en recevez un qui dure 24 heures.

**Journaux** (*logs*) : les messages qu'un programme écrit pendant qu'il tourne. Ils vous aident à comprendre ce qui n'a pas marché.

## L

**Lien raccourci** : une adresse courte qui vous envoie vers une plus longue, comme `bit.ly/abc`. Vous ne voyez pas où il mène : url.vet le suit donc et vérifie la vraie page.

**Limite de requêtes** (*rate limit*) : le nombre de requêtes qu'un visiteur peut faire en un certain temps. Dans url.vet, c'est 20 par minute.

**Liste de menaces** (*threat feed*) : une liste de liens déjà signalés comme dangereux.

**Localhost** : « cet ordinateur ». `http://localhost:3000` ouvre un site web qui tourne sur l'ordinateur que vous utilisez, et personne d'autre ne peut l'ouvrir.

**LRU (least recently used, « le moins récemment utilisé »)** : une règle pour un cache plein. Ce qui n'a pas servi depuis le plus longtemps est supprimé en premier.

## M

**Middleware** : du code qui s'exécute avant ou après chaque requête, par exemple pour compter les requêtes ou contrôler un mot de passe.

## N

**Normaliser** : mettre un lien au propre pour que la même adresse soit toujours écrite de la même façon. `Example.com` devient `https://example.com`.

## O

**OpenPhish** : une liste de liens de phishing. Sa version gratuite est réservée à la recherche personnelle ou universitaire : elle est donc désactivée, sauf si vous l'activez.

## P

**Page d'administration** : une page privée, à l'adresse `/admin`, où la personne qui gère url.vet peut voir les vérifications récentes, les erreurs et les signalements. Elle demande un mot de passe.

**Pare-feu** (*firewall*) : un gardien qui décide quelles connexions peuvent atteindre un ordinateur.

**Phishing** (hameçonnage) : le fait d'amener des gens par la ruse à donner des mots de passe, des numéros de carte ou d'autres informations privées, généralement avec un faux site web.

**PhishTank** : une liste publique de liens de phishing que des bénévoles signalent et contrôlent. url.vet la télécharge toutes les 6 heures.

**Plateforme d'hébergement** : un service où n'importe qui peut mettre un site web en ligne, comme GitHub Pages, Vercel ou Weebly. Chaque site y a son propre nom, comme `someone.github.io`. url.vet le juge pour lui-même, pas sur la bonne réputation de la plateforme.

**Port** : une porte numérotée sur un ordinateur. Chaque programme utilise la sienne. Le site web de url.vet utilise le port 3000 et son backend le port 8080.

**Proxy** : un programme placé entre les visiteurs et un serveur, qui transmet les messages. Un *proxy inverse* (*reverse proxy*) comme Caddy est la porte d'entrée d'un site web.

**Punycode** : une façon d'écrire les noms contenant des lettres comme `ü` avec seulement des lettres simples. `münchen.de` devient `xn--mnchen-3ya.de`. C'est utile, mais cela peut aussi cacher un faux nom.

## R

**Raccourcisseur d'URL** : un service qui crée des liens raccourcis. url.vet en connaît plus de 2 000.

**Raison** : une phrase du résultat qui explique quelque chose que url.vet a trouvé. Elle peut être bonne, mauvaise ou neutre.

**Rang** : la popularité d'un site web, d'après la liste Tranco du million de sites les plus visités.

**RDAP** : le moyen moderne de savoir quand un domaine a été enregistré et auprès de quelle entreprise. Si un domaine n'a pas de fiche RDAP, url.vet utilise *WHOIS*.

**Redirection** : quand une adresse vous renvoie vers une autre. Une *chaîne de redirections* est la liste de toutes les étapes du trajet.

## S

**Safe Browsing** : la liste de sites dangereux de Google. url.vet peut l'utiliser si vous ajoutez une clé gratuite, pour un usage non commercial uniquement. Google ne reçoit qu'un court morceau brouillé du lien, pas le lien lui-même. Partout où sa réponse est affichée, Google exige le texte « Advisory provided by Google » (avis fourni par Google).

**Score** : un nombre de 0 à 100. Plus il est élevé, plus c'est sûr. Voir [comment il est calculé](architecture.md#comment-fonctionne-le-score).

**Score de confiance** : le total de tous les bons signes, de 0 à 100.

**Score de risque** : le total de tous les signes d'alerte, de 0 à 100.

**Signe** (*signal*) : une chose que url.vet examine, comme « ce domaine a 3 jours ». Il y en a 39.

**Sous-domaine** : un nom placé devant un domaine. Dans `mail.example.com`, c'est `mail`.

**SSRF (server-side request forgery, falsification de requête côté serveur)** : le fait d'amener un serveur par la ruse à ouvrir des adresses privées dans son propre réseau. [Comment url.vet l'empêche](security.md#protection-contre-les-ssrf).

## T

**Tâche** (*task*) : le nom donné dans le code à l'une des 21 vérifications.

**TLD (domaine de premier niveau)** : la terminaison d'un domaine, comme `.com` ou `.org`. Certaines, comme `.gov`, ne sont données qu'à certaines organisations : elles inspirent donc confiance. D'autres sont bon marché et appréciées des escrocs.

**TLS** : la technologie qui rend une connexion privée. C'est le « s » de `https`.

**Typosquatting** : l'enregistrement d'une version mal orthographiée d'un nom célèbre, comme `paypa1.com`, en espérant que personne ne le remarque.

## U

**URL** : une adresse web, comme `https://example.com/page`. Dans la langue courante, un lien.

**URL finale** : l'adresse à laquelle vous arrivez après toutes les redirections.

**URLhaus** : une liste de liens qui diffusent des programmes nuisibles. La clé est gratuite pour un usage à but non lucratif.

## V

**Valkey** : le programme que url.vet utilise comme cache. Il fonctionne comme Redis.

**Variable d'environnement** : un autre nom pour un paramètre. url.vet les lit dans des fichiers appelés `.env`. Voir [Configuration](configuration.md).

**Verdict** : la réponse de url.vet à propos d'un lien :

| Score | Verdict |
|---|---|
| 65 à 100 | **Sûr** (*Safe*) |
| 30 à 64 | **Suspect** (*Suspicious*) |
| 0 à 29 | **Risqué** (*Risky*) |

**Volume** : un espace de stockage dont Docker s'occupe. Son contenu reste quand un conteneur est remplacé.

## W

**Web Risk** : la liste de sites dangereux de Google destinée aux entreprises. Elle demande un compte de facturation. Contrairement à Safe Browsing, Google reçoit le lien entier.

**WHOIS** : l'ancien moyen de savoir quand un domaine a été enregistré. Voir *RDAP*.

<!-- translated from docs/glossary.md b9f4b4cd9c8a -->
