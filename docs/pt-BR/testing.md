# Testes

<!-- languages -->

[English](../testing.md) · [中文](../zh/testing.md) · [Español](../es/testing.md) · **Português (Brasil)** · [日本語](../ja/testing.md) · [Français](../fr/testing.md) · [Русский](../ru/testing.md) · [Deutsch](../de/testing.md) · [한국어](../ko/testing.md) · [Bahasa Indonesia](../id/testing.md) · [Türkçe](../tr/testing.md) · [Tiếng Việt](../vi/testing.md)

<!-- /languages -->

Testes são pequenos programas que conferem se o url.vet continua funcionando depois que alguém altera o código. Esta página é para quem o altera. Ela explica como executar os testes e como adicionar os seus.

## Execute todos os testes

Primeiro, instale o que os testes do site e da extensão precisam. Você só faz isto uma vez:

```bash
cd web/website && npm install && cd ../..
cd web/chrome-extension && npm install && cd ../..
```

Depois, na pasta principal `urlvet`:

```bash
make ci
```

Este comando arruma a formatação do código, procura erros comuns e executa os testes. Leva cerca de um minuto. Se algo estiver errado, ele para e mostra o problema perto do final da saída.

O mesmo comando é executado sozinho a cada commit, então os problemas são pegos cedo.

## Execute só alguns testes

| Comando | O que ele testa |
|---|---|
| `make test` | O backend |
| `make test-frontend` | O site |
| `make test-extension` | A extensão do Chrome |
| `make test-extension-e2e` | A extensão em um navegador de verdade. Execute `make dev-up` antes |
| `make check-docs` | Os links da documentação, e se todos os idiomas estão completos |

No backend, você pode escolher com ainda mais precisão:

```bash
cd server

go test ./internal/analyzer/                               # uma pasta
go test ./internal/analyzer/ -run TestGenerateResult -v    # testes com este nome
go test -race ./...                                        # também procura erros de concorrência
```

Para ver quais linhas de código os testes alcançam:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Adicione um teste para uma regra de detecção

Toda regra nova precisa de um teste, para que uma mudança futura não a quebre sem ninguém perceber.

1. **Use um exemplo real.** Cite o link ou padrão que tornou a regra necessária.
2. **Adicione também um site honesto.** Escolha um que seja parecido, mas que *não* deva ser marcado. Chamar um site real de perigoso é pior do que deixar passar um suspeito.
3. **Coloque-o no arquivo certo:**
   - `server/internal/analyzer/feed_fixes_test.go` ou `reports_test.go`, se a regra muda o veredito
   - `server/internal/service/checks/feed_fixes_test.go`, se ela encontra algo em uma página ou em um link

Os testes que já estão nesses arquivos são bons exemplos para copiar.

## Adicione outros testes

| O que você alterou | Onde fica o teste |
|---|---|
| A pontuação | Um novo caso em `TestGenerateResult_Verdict`, em `server/internal/analyzer/result_test.go`. Veja [como a pontuação é calculada](architecture.md#fórmula-da-pontuação) |
| Um endereço da API | `server/internal/handler/handler_test.go` |
| O site | Um arquivo terminado em `.test.ts`, ao lado do código |
| A extensão | `web/chrome-extension/test/` |

Duas coisas que podem surpreender você:

- O url.vet aceita `example.com` sem `https://` e o acrescenta. Ele só recusa links que não fazem sentido, como `http://` sem nada depois.
- A parte depois do `#` em um link é mantida, porque alguns links escondem o destino ali.

## O que os testes cobrem

**Backend** (em `server/internal/`)

| Pasta | O que é testado |
|---|---|
| `analyzer` | Pontuações, vereditos, alarmes falsos, redirecionamentos, limites de tempo e problemas encontrados com links reais |
| `handler` | Cada endereço da API, os endereços IP dos visitantes, os relatos e quem pode ver as métricas |
| `handler/middleware`, `logger` | Que endereços IP e partes privadas dos links fiquem fora dos logs |
| `service/checks` | Leitura de links e páginas, links curtos, nomes de marcas e recusa de endereços privados |
| `service/screenshot` | Que o Chrome não alcance endereços privados e que as imagens antigas sejam apagadas |
| `service/threatfeeds` | Leitura das listas de links perigosos e comparação com elas |
| `service/typosquat` | Nomes parecidos com os de outros sites |
| `service/domaininfo`, `service/rank` | Idade e popularidade dos domínios |

**Site** (em `web/website/src/`): encontrar links em uma mensagem colada, as observações mostradas com um resultado, as perguntas frequentes e os cabeçalhos de segurança.

**Extensão** (em `web/chrome-extension/`): a lista de sites conhecidos, como os resultados são mostrados e uma execução completa em um navegador de verdade.

## Teste o verificador com links de phishing reais

Para descobrir se as regras do próprio url.vet funcionam bem, desative as listas de links perigosos conhecidos. Caso contrário, são as listas que dão a resposta. Defina isto em `server/.env` e execute `make dev-restart`:

```
THREAT_LOOKUPS=0
```

Quando terminar, remova essa linha e reinicie de novo, ou o url.vet vai continuar ignorando as listas.

<!-- translated from docs/testing.md 8daedca90062 -->
