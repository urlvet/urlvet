# Maintenance

<!-- languages -->

[English](../maintenance.md) · [中文](../zh/maintenance.md) · [Español](../es/maintenance.md) · [Português (Brasil)](../pt-BR/maintenance.md) · [日本語](../ja/maintenance.md) · **Français** · [Русский](../ru/maintenance.md) · [Deutsch](../de/maintenance.md) · [한국어](../ko/maintenance.md) · [Bahasa Indonesia](../id/maintenance.md) · [Türkçe](../tr/maintenance.md) · [Tiếng Việt](../vi/maintenance.md)

<!-- /languages -->

Cette page décrit les tâches qui gardent votre copie de url.vet en bon état : sauvegardes, mises à jour, journaux et effacement des anciens résultats.

url.vet s'occupe en grande partie de lui-même. Si vous ne faites qu'une chose de cette page, [faites des sauvegardes](#sauvegarder-et-restaurer).

| Tâche | Fréquence |
|---|---|
| [Sauvegarder](#sauvegarder-et-restaurer) | Chaque semaine, et avant les grosses mises à jour |
| [Mettre à jour url.vet](#mises-à-jour) | Quand une nouvelle version sort |
| [Supprimer les anciens journaux](#supprimer-les-anciens-journaux) | À configurer une fois, puis à oublier |
| [Actualiser la liste des sites populaires](#classement-des-domaines) | Tous les quelques mois |

Lancez les commandes depuis le dossier `urlvet` de votre serveur.

---

## Sauvegarder et restaurer

### Que sauvegarder

| Quoi | Où | À sauvegarder ? |
|---|---|---|
| Vos paramètres | `server/.env`, `docker/prod/.env`, `web/website/.env` | **Oui.** Gardez la copie privée, car elle contient vos mots de passe |
| Les signalements des utilisateurs, les journaux et les listes de menaces | Un volume Docker appelé `prod_backend_data` | **Oui.** Les signalements perdus ne peuvent pas être récupérés |
| Les résultats enregistrés | Un volume Docker appelé `prod_valkey_data` | Non. Ils reviennent à mesure que les gens vérifient des liens |

Un *volume Docker* est un espace de stockage dont Docker s'occupe pour vous.

### Faire une sauvegarde

Vérifiez d'abord le nom du volume :

```bash
docker volume ls
```

Cherchez `prod_backend_data`. Si le vôtre est différent, utilisez son nom dans les commandes ci-dessous. C'est important : avec un mauvais nom, Docker n'affiche pas d'erreur. Il crée sans rien dire un volume vide et sauvegarde celui-là.

Enregistrez ensuite le tout dans un seul fichier :

```bash
docker run --rm \
  -v prod_backend_data:/data:ro \
  -v "$PWD":/backup \
  alpine tar czf /backup/urlvet-data-$(date +%Y%m%d).tar.gz -C /data .
```

Cela crée un fichier comme `urlvet-data-20260131.tar.gz` dans le dossier où vous êtes. Vérifiez qu'il n'est pas vide :

```bash
tar tzf urlvet-data-$(date +%Y%m%d).tar.gz | head
```

Vous devriez voir des noms comme `./feeds/`, et `./reports.jsonl` si quelqu'un a envoyé un signalement. Copiez le fichier sur un autre ordinateur : une sauvegarde sur le même serveur ne sert à rien si le serveur tombe en panne.

### Restaurer une sauvegarde

Cette opération remplace les fichiers actuels par ceux de la sauvegarde. Remplacez `YYYYMMDD` par la date de votre sauvegarde (année, mois, jour) :

```bash
docker stop urlvet-backend
docker run --rm \
  -v prod_backend_data:/data \
  -v "$PWD":/backup:ro \
  alpine tar xzf /backup/urlvet-data-YYYYMMDD.tar.gz -C /data
docker start urlvet-backend
```

---

## Mises à jour

```bash
git pull
make start
```

Lisez d'abord [Déploiement : Mises à jour](deployment.md#6-mises-à-jour) pour savoir quoi vérifier.

Le navigateur Chrome qui prend les aperçus de page se met à jour séparément. Mettez-le à jour de temps en temps, car les nouvelles versions corrigent des problèmes de sécurité :

```bash
docker pull chromedp/headless-shell:latest
docker compose -f docker/prod/docker-compose.prod.yml up -d chrome
```

---

## Gestion du cache

Le *cache* est l'endroit où url.vet garde les résultats récents : vérifier deux fois le même lien est donc instantané. Il se vide tout seul avec le temps. Videz-le vous-même si vous avez modifié la façon dont url.vet détecte les choses et que vous voulez voir la différence tout de suite.

### La méthode simple

Ouvrez `/admin` sur votre site web, connectez-vous et allez dans l'onglet **Cache**. Vous pouvez supprimer un résultat ou tous les résultats. C'est sans risque : url.vet vérifiera simplement les liens à nouveau.

### En ligne de commande

Il faut un petit outil appelé `jq` (`sudo apt install jq`). Connectez-vous d'abord, avec votre propre mot de passe administrateur :

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" \
  -d '{"password":"votre-mot-de-passe"}' | jq -r '.token')
```

Supprimez ensuite tout :

```bash
curl -X DELETE http://localhost:8080/api/v1/admin/cache \
  -H "Authorization: Bearer $TOKEN"
```

Ou seulement le résultat d'un lien :

```bash
curl -X DELETE "http://localhost:8080/api/v1/admin/cache/analyze_result:https://example.com" \
  -H "Authorization: Bearer $TOKEN"
```

### Combien de temps les choses sont gardées

| Quoi | Durée | Nom dans le cache |
|---|---|---|
| Résultat terminé | 24 heures | `analyze_result:` |
| Enregistrement du domaine (âge, bureau d'enregistrement) | 24 heures | `whois_lookup:` |
| Certificat de sécurité | 24 heures | `tls_combined:` |
| Rang de popularité | 24 heures | `domain_rank:` |
| Contenu de la page | 3 heures | `content_check:` |
| Redirections et état de la page | 3 heures | `http_combined:` |
| Enregistrements DNS | 3 heures | `dns_validity:` |
| Adresses IP | 3 heures | `ip_resolution:` |
| Réponse de PhishTank (interrogé seulement tant que sa liste n'est pas chargée) | 3 heures | `phishtank:` |
| Google Safe Browsing | 1 heure | `safe_browsing:` |
| Google Web Risk | 1 heure | `webrisk:` |

Les développeurs peuvent modifier ces durées dans `server/internal/constants/ttls.go`.

### Regarder dans le cache

Pour les développeurs. Cette commande ouvre la ligne de commande du cache :

```bash
docker exec -it urlvet-valkey redis-cli
```

```
SCAN 0 MATCH analyze_result:* COUNT 100      trouver les résultats enregistrés
TTL "analyze_result:https://example.com"     secondes restantes avant l'oubli
DEL "analyze_result:https://example.com"     le supprimer
INFO memory                                  quantité de mémoire utilisée
```

---

## Gestion des journaux

Les journaux (*logs*) sont les messages que url.vet écrit pendant qu'il tourne. Ils vous aident à comprendre ce qui n'a pas marché. Les adresses IP et les liens complets n'y figurent pas, pour protéger la vie privée des gens.

### Voir les journaux

```bash
make logs          # appuyez sur Ctrl+C pour quitter
```

### Fichiers journaux

Si `LOG_DIR=data/logs` est défini dans `server/.env`, url.vet enregistre aussi un fichier journal par jour. Pour lire celui d'aujourd'hui :

```bash
docker exec urlvet-backend sh -c 'cat data/logs/$(date -u +%Y-%m/%d).log'
```

Pour les copier tous dans le dossier où vous êtes :

```bash
docker cp urlvet-backend:/app/data/logs ./urlvet-logs
```

Sur un serveur, utilisez exactement `data/logs`. Les fichiers enregistrés ailleurs sont perdus à la mise à jour suivante. La version de développement peut utiliser `LOG_DIR=logs`, qui les enregistre dans `server/logs/`.

### Supprimer les anciens journaux

url.vet ne supprime jamais ses fichiers journaux : ils remplissent donc lentement le disque. Cette commande supprime les fichiers de plus de 30 jours :

```bash
docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Pour le faire toutes les nuits à 3 h 00, lancez `crontab -e` et ajoutez cette ligne à la fin :

```cron
0 3 * * * docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Docker garde sa propre copie des messages, qui grossit aussi. Vous pouvez la limiter avec les [réglages des journaux de Docker](https://docs.docker.com/engine/logging/configure/).

---

## Est-ce que tout fonctionne ?

```bash
# Le backend répond-il ? Vous devriez voir {"status":"ok"}
curl http://localhost:8080/health

# Les quatre composants sont-ils en marche ?
docker compose -f docker/prod/docker-compose.prod.yml ps

# Combien de mémoire et de temps processeur utilisent-ils ?
docker stats --no-stream
```

---

## Mettre à jour les fichiers de données

url.vet décide en partie en comparant les liens avec des listes.

### Listes de menaces

Ce sont des listes de liens connus de phishing et de logiciels malveillants. **Elles se mettent à jour toutes seules** : vous n'avez rien à faire. Pour voir quand cela s'est produit pour la dernière fois :

```bash
docker logs urlvet-backend 2>&1 | grep "threat feed"
```

Si un téléchargement échoue, url.vet continue d'utiliser la dernière copie et réessaie après 30 minutes. Pour forcer un nouveau téléchargement, supprimez le fichier de la liste et redémarrez, par exemple pour URLhaus :

```bash
docker exec urlvet-backend rm data/feeds/urlhaus.txt
docker restart urlvet-backend
```

Ne le faites pas à répétition pour PhishTank. Sans clé, il n'autorise que quelques téléchargements par jour.

### Classement des domaines

C'est la liste du million de sites web les plus populaires, fournie par [Tranco](https://tranco-list.eu). Les sites populaires ont moins de chances d'être du phishing. Pour obtenir la dernière liste :

```bash
make update-ranks
make start-b
```

La première commande télécharge la liste et la contrôle. La seconde reconstruit le backend avec elle. Les anciens rangs peuvent rester dans le cache jusqu'à un jour.

### Liste des marques

Cette partie et la suivante s'adressent aux développeurs.

La liste des marques aide url.vet à repérer les pages qui se font passer pour une entreprise connue. Elle contient plus de 500 marques et se trouve dans `server/internal/constants/brands.go`. Après l'avoir modifiée, reconstruisez avec `make start-b` ; la version de développement se recharge toute seule.

Chaque marque peut avoir :

- `TitleKeywords` : des expressions qui signifient qu'une page prétend être la marque, où qu'elles apparaissent (« paypal », « banco santander », « vodafone login »)
- `Names` : des noms courts que des sites ordinaires utilisent aussi (« vodafone », « amazon »). Ils ne comptent que sur les pages qui demandent une connexion ou un paiement, ou sur un hébergement gratuit. Si le nom d'une marque est aussi un mot courant, un lieu ou un type de produit, mettez-le ici et pas dans `TitleKeywords`
- `OfficialDomains` : les domaines principaux de la marque, y compris ceux de chaque pays. S'il en manque un, le vrai site ressemble à un faux. url.vet cherche aussi ces noms à l'intérieur d'autres domaines : n'indiquez donc que des domaines dont le nom *est* la marque
- `AlsoOfficial` : les autres domaines de la marque, comme `research.google` pour Google. Ils comptent comme appartenant à la marque, mais url.vet ne cherche pas leurs noms ailleurs. Mettez un domaine ici si son nom est un mot ordinaire, comme « research »
- `Platforms` : les endroits où la marque laisse n'importe qui publier, comme `blogspot.com` pour Google. Une page qui s'y trouve ne compte pas comme appartenant à la marque
- `ExactTitles` : des titres de page complets qui appartiennent à la page de connexion de la marque, mais trop généraux pour être recherchés dans un titre plus long (« Sign in to your account » est celui de Microsoft)
- `TitlePatterns` : des expressions régulières, pour les titres dont la forme est reconnaissable (« <nom> :: Steam Profile »)
- `OwnNames` : pour les groupes dont les membres ont leurs propres domaines, comme `sparkasse-hannover.de`

Les modifications des marques s'appliquent au contenu de page déjà enregistré, mais un résultat terminé reste le même jusqu'à 24 heures, sauf si vous l'effacez.

La recherche de noms mal orthographiés (typosquatting) utilise à la place les 5 000 sites les plus populaires du classement.

### Listes des hébergeurs, des raccourcisseurs et des sites d'envoi de fichiers

Aussi dans `server/internal/constants/` :

- `trusted_hosting_platforms.go` et `customer_site_hosts.go` : les services dont les sous-domaines appartiennent à des clients. Le site d'un client n'hérite ni du rang ni de l'âge du fournisseur. Ajoutez un fournisseur ici s'il n'est pas dans la Public Suffix List ; `ProviderSubdomains` conserve au fournisseur ses propres sous-domaines (`account.squarespace.com`). `IPHostnameServices` (aussi dans `customer_site_hosts.go`) contient des noms qui représentent une adresse IP (`1-2-3-4.sslip.io`, `cprapid.com` de cPanel), notés comme une IP brute
- `provider_service_hosts.go` : les points d'accès propres à un fournisseur sur ces suffixes
- `user_upload_hosts.go` : les endroits où n'importe qui peut envoyer des fichiers
- `url_shorteners.go` : les services de liens raccourcis ; `ShortLinkPaths` pour les sites où seuls certains chemins redirigent (suivi des clics dans les e-mails, codes QR Flowcode) ; `UserPageHosts` pour les services qui donnent à chaque utilisateur une page sous un chemin (`linktr.ee/someone`), laquelle n'hérite pas du rang du service

Pour trouver des fournisseurs absents de ces listes, croisez une liste de phishing avec le classement du million de sites et cherchez-y les domaines classés qui ont beaucoup de sous-domaines différents, ou beaucoup de chemins courts et aléatoires.

<!-- translated from docs/maintenance.md 4b1fcdfd6f2e -->
