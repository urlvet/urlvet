# Performances

<!-- languages -->

[English](../performance.md) · [中文](../zh/performance.md) · [Español](../es/performance.md) · [Português (Brasil)](../pt-BR/performance.md) · [日本語](../ja/performance.md) · **Français** · [Русский](../ru/performance.md) · [Deutsch](../de/performance.md) · [한국어](../ko/performance.md) · [Bahasa Indonesia](../id/performance.md) · [Türkçe](../tr/performance.md) · [Tiếng Việt](../vi/performance.md)

<!-- /languages -->

Cette page explique la vitesse de url.vet, ce qu'il demande à votre serveur et ce que vous pouvez modifier.

## Combien de temps prend une vérification

| Situation | Durée habituelle |
|---|---|
| Quelqu'un a vérifié le lien dans les dernières 24 heures | Instantané |
| Un site web normal | De moins d'une seconde à quelques secondes |
| Un site lent, ou des informations d'enregistrement lentes à obtenir | Jusqu'à 15 secondes |
| Un lien raccourci | Quelques secondes de plus, pour trouver où il mène |
| Un lien qui vous envoie vers un autre site | Jusqu'à 12 secondes de plus pour chaque site, avec deux au maximum |

Les 21 vérifications s'exécutent toutes en même temps : la durée totale est donc à peu près celle de la plus lente. C'est généralement la recherche de l'enregistrement du domaine ou le chargement de la page.

Au bout de 15 secondes, url.vet arrête d'attendre. Vous obtenez quand même un résultat, qui indique quelles vérifications manquent.

L'image de la page est préparée à part : elle ne retarde donc jamais le verdict.

## Ce qu'il faut à votre serveur

| Composant | Mémoire habituellement utilisée |
|---|---|
| Chrome (aperçus de page) | De 300 à 600 Mo |
| Backend | De 60 à 170 Mo |
| Cache | De 10 à 512 Mo. Il grossit à mesure que les gens vérifient des liens, puis s'arrête |
| Site web | De 20 à 50 Mo |

Un serveur avec 2 Go de mémoire est confortable. Quand personne ne vérifie de liens, url.vet n'utilise presque pas le processeur.

**Vous manquez de mémoire ?** C'est Chrome qui en utilise le plus, et seulement pour les aperçus de page. Si vous pouvez vous en passer, arrêtez-le :

```bash
docker stop urlvet-chrome
```

Les vérifications fonctionnent comme avant, mais sans l'image. Le prochain `make start` le réactive.

## Comment le cache aide

url.vet retient chaque résultat terminé pendant 24 heures. Pendant une campagne de phishing, beaucoup de gens vérifient le même lien, et seul le premier doit attendre.

Le cache peut utiliser jusqu'à 512 Mo. Quand il est plein, les résultats que personne n'a demandés récemment sont supprimés en premier.

## Limite de requêtes

Chaque visiteur peut faire 20 requêtes par minute. Au-delà, il reçoit un message « too many requests » (trop de requêtes) et doit attendre. Une vérification sur le site web utilise deux requêtes : une pour le résultat et une pour l'image.

Si tout le monde atteint la limite en même temps, voir [IP du client et limite de requêtes](configuration.md#ip-du-client-et-limite-de-requêtes).

---

## Pour les développeurs

### Réglages possibles

| Pour changer | Modifiez |
|---|---|
| Le nombre de requêtes par minute | `RateLimiter(20, time.Minute)` dans `server/internal/handler/router.go` |
| La durée de conservation des résultats | `server/internal/constants/ttls.go` |
| La limite de mémoire du cache | `maxmemory` dans `docker/prod/valkey.conf` |
| Les connexions au cache | `CACHE_POOL_SIZE` et `CACHE_MIN_IDLE_CONNS` dans `server/.env`. Augmentez-les pour un serveur très sollicité |

Lancez ensuite `make start`.

### Métriques Prometheus

[Prometheus](https://prometheus.io) collecte des chiffres auprès des programmes pour que vous puissiez en tracer des graphiques. Ceux de url.vet se trouvent à `http://localhost:8080/metrics`, qui ne s'ouvre que depuis le même serveur ou un réseau privé.

| Métrique | Ventilée par | Ce qu'elle compte |
|---|---|---|
| `urlvet_task_duration_seconds` | `task` | La durée de chaque vérification |
| `urlvet_task_errors_total` | `task` | Les erreurs de chaque vérification |
| `urlvet_cache_hits_total`, `urlvet_cache_misses_total` | `task` | Combien de fois le cache avait la réponse, ou non |
| `urlvet_http_requests_total` | `method`, `path`, `status` | Les requêtes |
| `urlvet_http_request_duration_seconds` | `method`, `path` | La durée des requêtes |
| `urlvet_risk_score`, `urlvet_trust_score` | | La répartition des scores |

### Trouver le code lent

Go dispose d'un outil intégré qui montre où un programme passe son temps. En développement uniquement, ajoutez ceci à `server/cmd/urlvet/urlvet.go` :

```go
import _ "net/http/pprof"

go http.ListenAndServe("localhost:6060", nil)
```

Puis, dans un autre terminal :

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30    # temps processeur
go tool pprof http://localhost:6060/debug/pprof/heap                  # mémoire
```

Pour cela, faites tourner le backend [sans Docker](setup.md#sans-docker), car le port 6060 n'est pas ouvert dans la version Docker. Retirez le code quand vous avez fini.

<!-- translated from docs/performance.md 0e05372798a1 -->
