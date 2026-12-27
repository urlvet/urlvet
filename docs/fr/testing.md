# Tests

<!-- languages -->

[English](../testing.md) · [中文](../zh/testing.md) · [Español](../es/testing.md) · [Português (Brasil)](../pt-BR/testing.md) · [日本語](../ja/testing.md) · **Français** · [Русский](../ru/testing.md) · [Deutsch](../de/testing.md) · [한국어](../ko/testing.md) · [Bahasa Indonesia](../id/testing.md) · [Türkçe](../tr/testing.md) · [Tiếng Việt](../vi/testing.md)

<!-- /languages -->

Les tests sont de petits programmes qui vérifient que url.vet fonctionne toujours après qu'une personne a modifié le code. Cette page s'adresse à celles et ceux qui le modifient. Elle explique comment lancer les tests et comment ajouter les vôtres.

## Lancer tous les tests

Installez d'abord ce dont les tests du site web et de l'extension ont besoin. Vous ne le faites qu'une fois :

```bash
cd web/website && npm install && cd ../..
cd web/chrome-extension && npm install && cd ../..
```

Puis, depuis le dossier principal `urlvet` :

```bash
make ci
```

Cette commande met en forme le code, cherche les erreurs courantes et lance les tests. Cela prend environ une minute. S'il y a un problème, elle s'arrête et l'affiche vers la fin de la sortie.

La même commande se lance toute seule à chaque commit : les problèmes sont donc repérés tôt.

## Lancer seulement certains tests

| Commande | Ce qu'elle teste |
|---|---|
| `make test` | Le backend |
| `make test-frontend` | Le site web |
| `make test-extension` | L'extension Chrome |
| `make test-extension-e2e` | L'extension dans un vrai navigateur. Lancez d'abord `make dev-up` |
| `make check-docs` | Les liens de la documentation, et que chaque langue est complète |

Pour le backend, vous pouvez être encore plus précis :

```bash
cd server

go test ./internal/analyzer/                               # un seul dossier
go test ./internal/analyzer/ -run TestGenerateResult -v    # les tests portant ce nom
go test -race ./...                                        # chercher aussi les bugs de synchronisation
```

Pour voir quelles lignes de code les tests atteignent :

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Ajouter un test pour une règle de détection

Chaque nouvelle règle a besoin d'un test, pour qu'une modification ultérieure ne puisse pas la casser sans qu'on le remarque.

1. **Prenez un exemple réel.** Nommez le lien ou le motif qui a rendu la règle nécessaire.
2. **Ajoutez aussi un site honnête.** Choisissez-en un qui ressemble au précédent, mais qui ne doit *pas* être signalé. Qualifier de dangereux un vrai site est pire que laisser passer un site suspect.
3. **Placez-le dans le bon fichier :**
   - `server/internal/analyzer/feed_fixes_test.go` ou `reports_test.go`, si la règle change le verdict
   - `server/internal/service/checks/feed_fixes_test.go`, si elle trouve quelque chose dans une page ou dans un lien

Les tests déjà présents dans ces fichiers sont de bons exemples à copier.

## Ajouter d'autres tests

| Ce que vous avez modifié | Où va le test |
|---|---|
| Le score | Un nouveau cas dans `TestGenerateResult_Verdict`, dans `server/internal/analyzer/result_test.go`. Voir [comment le score est calculé](architecture.md#formule-de-calcul) |
| Une adresse de l'API | `server/internal/handler/handler_test.go` |
| Le site web | Un fichier se terminant par `.test.ts`, à côté du code |
| L'extension | `web/chrome-extension/test/` |

Deux choses qui peuvent vous surprendre :

- url.vet accepte `example.com` sans `https://` et l'ajoute. Il ne refuse que les liens qui n'ont aucun sens, comme `http://` sans rien derrière.
- La partie après `#` dans un lien est conservée, car certains liens y cachent leur destination.

## Ce que couvrent les tests

**Backend** (dans `server/internal/`)

| Dossier | Ce qui est testé |
|---|---|
| `analyzer` | Les scores, les verdicts, les fausses alertes, les redirections, les limites de temps et les problèmes trouvés avec de vrais liens |
| `handler` | Chaque adresse de l'API, les adresses IP des visiteurs, les signalements, et qui peut voir les métriques |
| `handler/middleware`, `logger` | Que les adresses IP et les parties privées des liens n'apparaissent pas dans les journaux |
| `service/checks` | La lecture des liens et des pages, les liens raccourcis, les noms de marque et le refus des adresses privées |
| `service/screenshot` | Que Chrome ne peut pas atteindre les adresses privées, et que les anciennes images sont supprimées |
| `service/threatfeeds` | La lecture des listes de mauvais liens et la comparaison avec elles |
| `service/typosquat` | Les noms ressemblants |
| `service/domaininfo`, `service/rank` | L'âge et la popularité du domaine |

**Site web** (dans `web/website/src/`) : la recherche de liens dans un message collé, les remarques affichées avec un résultat, la FAQ et les en-têtes de sécurité.

**Extension** (dans `web/chrome-extension/`) : la liste des sites connus, l'affichage des résultats et un déroulement complet dans un vrai navigateur.

## Essayer le scanner sur de vrais liens de phishing

Pour savoir si les règles de url.vet fonctionnent bien par elles-mêmes, désactivez les listes de mauvais liens connus. Sinon, ce sont les listes qui donnent la réponse. Définissez ceci dans `server/.env`, puis lancez `make dev-restart` :

```
THREAT_LOOKUPS=0
```

Retirez-le et redémarrez quand vous avez fini, sinon url.vet continuera d'ignorer les listes.

<!-- translated from docs/testing.md 8daedca90062 -->
