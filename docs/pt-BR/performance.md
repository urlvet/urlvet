# Desempenho

<!-- languages -->

[English](../performance.md) · [中文](../zh/performance.md) · [Español](../es/performance.md) · **Português (Brasil)** · [日本語](../ja/performance.md) · [Français](../fr/performance.md) · [Русский](../ru/performance.md) · [Deutsch](../de/performance.md) · [한국어](../ko/performance.md) · [Bahasa Indonesia](../id/performance.md) · [Türkçe](../tr/performance.md) · [Tiếng Việt](../vi/performance.md)

<!-- /languages -->

Esta página explica a velocidade do url.vet, o que ele exige do seu servidor e o que você pode mudar.

## Quanto tempo leva uma verificação

| Situação | Tempo normal |
|---|---|
| Alguém verificou o link nas últimas 24 horas | Instantâneo |
| Um site normal | De menos de um segundo a alguns segundos |
| Um site lento, ou registros de domínio lentos | Até 15 segundos |
| Um link curto | Alguns segundos a mais, para descobrir aonde ele leva |
| Um link que manda você para outro site | Até 12 segundos a mais por site, no máximo dois |

As 21 verificações são feitas ao mesmo tempo, então o tempo total é mais ou menos o da mais lenta. Em geral, é a consulta ao registro do domínio ou o carregamento da página.

Depois de 15 segundos, o url.vet para de esperar. Você recebe um resultado mesmo assim, e ele diz quais verificações estão faltando.

A imagem da página é feita separadamente, então nunca atrasa o veredito.

## Do que seu servidor precisa

| Parte | Memória que costuma usar |
|---|---|
| Chrome (prévias das páginas) | 300 a 600 MB |
| Backend | 60 a 170 MB |
| Cache | 10 a 512 MB. Cresce conforme as pessoas verificam links, depois para |
| Site | 20 a 50 MB |

Um servidor com 2 GB de memória dá conta com folga. Quando ninguém está verificando links, o url.vet quase não usa o processador.

**Pouca memória?** O Chrome é o que mais usa, e só para as prévias das páginas. Se você puder ficar sem elas, pare-o:

```bash
docker stop urlvet-chrome
```

As verificações continuam funcionando como antes, só que sem a imagem. O próximo `make start` o liga de novo.

## Como o cache ajuda

O url.vet guarda cada resultado pronto por 24 horas. Durante uma campanha de phishing, muitas pessoas verificam o mesmo link, e só a primeira delas precisa esperar.

O cache pode usar até 512 MB. Quando fica cheio, os resultados que ninguém pediu ultimamente são removidos primeiro.

## Limite de requisições

Cada visitante pode fazer 20 requisições por minuto. Depois disso, recebe uma mensagem de "requisições demais" (*too many requests*) e precisa esperar. Uma verificação no site usa duas requisições: uma para o resultado e uma para a imagem.

Se todos atingirem o limite ao mesmo tempo, veja [IP do cliente e limite de requisições](configuration.md#ip-do-cliente-e-limite-de-requisições).

---

## Para desenvolvedores

### Ajustes

| Para mudar | Edite |
|---|---|
| Requisições por minuto | `RateLimiter(20, time.Minute)` em `server/internal/handler/router.go` |
| Por quanto tempo os resultados ficam guardados | `server/internal/constants/ttls.go` |
| O limite de memória do cache | `maxmemory` em `docker/prod/valkey.conf` |
| Conexões com o cache | `CACHE_POOL_SIZE` e `CACHE_MIN_IDLE_CONNS` em `server/.env`. Aumente-os em um servidor muito movimentado |

Depois, execute `make start`.

### Métricas do Prometheus

O [Prometheus](https://prometheus.io) coleta números de programas para que você possa criar gráficos com eles. Os do url.vet estão em `http://localhost:8080/metrics`, que só abre a partir do mesmo servidor ou de uma rede privada.

| Métrica | Dividida por | O que mede |
|---|---|---|
| `urlvet_task_duration_seconds` | `task` | Quanto tempo cada verificação leva |
| `urlvet_task_errors_total` | `task` | Erros em cada verificação |
| `urlvet_cache_hits_total`, `urlvet_cache_misses_total` | `task` | Quantas vezes o cache tinha a resposta, ou não tinha |
| `urlvet_http_requests_total` | `method`, `path`, `status` | Requisições |
| `urlvet_http_request_duration_seconds` | `method`, `path` | Quanto tempo as requisições levam |
| `urlvet_risk_score`, `urlvet_trust_score` | | Como as pontuações se distribuem |

### Como encontrar código lento

O Go tem uma ferramenta embutida que mostra onde um programa gasta seu tempo. Só em desenvolvimento, adicione isto a `server/cmd/urlvet/urlvet.go`:

```go
import _ "net/http/pprof"

go http.ListenAndServe("localhost:6060", nil)
```

Depois, em outro terminal:

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30    # tempo de processador
go tool pprof http://localhost:6060/debug/pprof/heap                  # memória
```

Para isso, rode o backend [sem o Docker](setup.md#sem-o-docker), porque a porta 6060 não fica aberta na versão com Docker. Remova o código quando terminar.

<!-- translated from docs/performance.md 0e05372798a1 -->
