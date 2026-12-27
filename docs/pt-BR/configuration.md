# Configuração

<!-- languages -->

[English](../configuration.md) · [中文](../zh/configuration.md) · [Español](../es/configuration.md) · **Português (Brasil)** · [日本語](../ja/configuration.md) · [Français](../fr/configuration.md) · [Русский](../ru/configuration.md) · [Deutsch](../de/configuration.md) · [한국어](../ko/configuration.md) · [Bahasa Indonesia](../id/configuration.md) · [Türkçe](../tr/configuration.md) · [Tiếng Việt](../vi/configuration.md)

<!-- /languages -->

Esta página lista todas as configurações que você pode mudar. A maioria das pessoas só precisa de algumas: comece pelas [configurações que mais importam](#as-configurações-que-mais-importam) e deixe o resto como está.

## Como funcionam as configurações

As configurações ficam em pequenos arquivos de texto chamados `.env`. Cada linha tem um nome, um sinal de igual e um valor, sem espaços em volta do `=`:

```
PORT=8080
```

São três arquivos:

| Arquivo | Para que serve | Crie copiando |
|---|---|---|
| `server/.env` | O backend, que faz as verificações | `server/.env.example` |
| `docker/prod/.env` | A senha do cache | `docker/prod/.env.sample` |
| `web/website/.env` | O site | `web/website/.env.sample` |

A versão de desenvolvimento usa `docker/dev/.env` em vez de `docker/prod/.env`.

**Depois de mudar uma configuração, execute `make start`.** As configurações são copiadas quando o url.vet é construído, então reiniciar não basta. Na versão de desenvolvimento, execute `make dev-restart`.

Estes arquivos contêm segredos. Não os compartilhe nem os envie para lugar nenhum.

## As configurações que mais importam

| Configuração | Arquivo | Quando você precisa dela |
|---|---|---|
| `ADMIN_JWT_SECRET` | `server/.env` | Sempre. O backend não inicia sem ela |
| `CACHE_PASSWORD` | `docker/prod/.env` | Sempre |
| `ADMIN_PASSWORD_HASH` | `server/.env` | Para usar a página de administração |
| `CORS_ALLOWED_ORIGINS` | `server/.env` | Quando outras pessoas usam sua cópia pela internet |
| `PUBLIC_BASE_URL` | `web/website/.env` | Quando outras pessoas usam sua cópia pela internet |

Para gerar um segredo aleatório, execute `openssl rand -hex 32`.

## Backend (`server/.env`)

### Geral

| Configuração | Se você deixar vazia | O que faz |
|---|---|---|
| `ENV` | Roda no modo normal | `DEV` mostra logs mais detalhados e coloridos e adiciona uma página de testes para desenvolvedores. Use `PROD` em um servidor de verdade |
| `PORT` | `8080` | A porta em que o backend escuta. O Docker define isto para você |
| `CORS_ALLOWED_ORIGINS` | Qualquer site é permitido | Quais sites podem usar seu backend. Escreva o endereço completo do seu site, como `https://yourdomain.com`, sem `/` no final. Separe vários com vírgulas. Se o seu próprio site não estiver na lista, as verificações dele falham |
| `CHROME_URL` | Usa o Chrome do mesmo computador | Onde encontrar o Chrome que tira as prévias das páginas. O Docker define isto para você |
| `REPORTS_FILE` | `data/reports.jsonl` | Onde salvar os relatos de "este resultado está errado" que as pessoas enviam |

### Página de administração

| Configuração | Se você deixar vazia | O que faz |
|---|---|---|
| `ADMIN_JWT_SECRET` | **O backend não inicia** | Um segredo aleatório que mantém seguro o login dos administradores |
| `ADMIN_PASSWORD_HASH` | Ninguém consegue entrar | Uma versão embaralhada da senha de administração. Veja [como gerar uma](security.md#como-definir-a-senha). Mantenha as aspas simples em volta dela |

### Logs

| Configuração | Se você deixar vazia | O que faz |
|---|---|---|
| `LOG_DIR` | Nenhum arquivo de log é salvo | A pasta dos arquivos de log, um por dia. Em um servidor, use `data/logs`: arquivos em qualquer outro lugar se perdem na próxima atualização |
| `LOG_TIMEZONE` | `UTC` | O fuso horário dos logs, como `Asia/Kolkata` ou `America/New_York` |

### Cache

O cache guarda os resultados recentes, para que verificar o mesmo link de novo seja instantâneo. Ele roda em um programa chamado Valkey, que funciona do mesmo jeito que o Redis.

Com o Docker, você pode ignorar estas configurações. O próprio Docker define as duas primeiras, usando a senha de `docker/prod/.env`.

| Configuração | Se você deixar vazia | O que faz |
|---|---|---|
| `CACHE_ADDR` | `urlvet-valkey-dev:6379` | Onde está o cache. Sem o Docker, use `localhost:6379` |
| `CACHE_PASSWORD` | Sem senha | A senha do cache |
| `CACHE_DB` | `0` | Qual número de banco de dados usar |
| `CACHE_POOL_SIZE` | `50` | Quantas conexões com o cache podem ficar abertas ao mesmo tempo |
| `CACHE_MIN_IDLE_CONNS` | `10` | Quantas conexões manter prontas |

### IP do cliente e limite de requisições

Para evitar abusos, cada visitante pode fazer 20 requisições por minuto. O url.vet diferencia os visitantes pelo endereço IP, o número que identifica uma conexão na internet.

**A maioria das pessoas não precisa mudar nada aqui.** Encontre a sua situação:

| Sua situação | O que fazer |
|---|---|
| Você usa o url.vet só no seu próprio computador | Nada |
| Caddy, nginx ou Traefik no mesmo servidor | Nada. Para o nginx, copie as configurações de [Implantação](deployment.md#4-alternativa-com-nginx) |
| Cloudflare na frente do Caddy ou do nginx | Nada aqui, mas [mude as configurações do seu proxy](deployment.md#atrás-da-cloudflare) |
| Um proxy em outra máquina | Nada, se ele tiver um endereço privado. Caso contrário, `TRUSTED_PROXIES=<endereço dele>` |
| A Cloudflare se conecta direto ao backend | `TRUSTED_PLATFORM=cloudflare`, e [configure um firewall](deployment.md#5-firewall) |
| Fly.io ou Google App Engine | `TRUSTED_PLATFORM=flyio` ou `TRUSTED_PLATFORM=google-app-engine` |
| Nenhum proxy | Nada, ou `TRUSTED_PROXIES=none` para ser mais rigoroso |

**O que é um proxy?** Um programa, como o Caddy ou o nginx, que fica na frente do url.vet e encaminha os visitantes para ele.

**Por que esta configuração existe.** Atrás de um proxy, todos os visitantes parecem vir do endereço do proxy. Por isso, o proxy acrescenta a cada requisição um bilhete (um cabeçalho chamado `X-Forwarded-For` ou `X-Real-IP`) com o endereço real do visitante. Só que qualquer pessoa pode escrever um bilhete falso e fingir ser um visitante novo a cada vez. Por isso, o url.vet só acredita em bilhetes de proxies em que confia.

| Configuração | Se você deixar vazia | O que faz |
|---|---|---|
| `TRUSTED_PROXIES` | Confia neste computador e em redes privadas | Em quais proxies acreditar: endereços IP ou faixas, separados por vírgulas. `none` não acredita em ninguém. `all` acredita em todos, o que permite que qualquer pessoa escape do limite |
| `TRUSTED_PLATFORM` | Não é usada | Para um serviço como a Cloudflare que se conecta *direto* ao backend: `cloudflare`, `flyio`, `google-app-engine` ou o nome de um cabeçalho |

Bom saber:

- **Se todos atingem o limite ao mesmo tempo**, o backend está vendo o endereço do seu proxy em vez dos endereços dos seus visitantes. Ele também escreve um aviso nos logs. Adicione seu proxy a `TRUSTED_PROXIES`.
- **`TRUSTED_PROXIES` substitui a lista normal** em vez de somar a ela, então inclua todos os proxies que você usa.
- **Se você usa `TRUSTED_PLATFORM`, garanta que só essa plataforma consiga acessar o backend**, por exemplo com um firewall que só libere as faixas de IP dela. Caso contrário, qualquer pessoa que se conectar diretamente pode falsificar o próprio endereço. Em um servidor alugado, use o [firewall do seu provedor](deployment.md#5-firewall), porque o Docker passa por fora do que já vem no Linux (UFW).
- **Se um proxy no seu servidor fica entre a plataforma e o url.vet**, não use `TRUSTED_PLATFORM`. Mude as configurações do proxy.
- **As redes privadas incluem a rede da sua casa ou do seu escritório.** Alguém nela poderia falsificar o próprio endereço. Se isso preocupa você, defina `TRUSTED_PROXIES` só com o endereço do seu proxy.

<details>
<summary>Detalhes técnicos</summary>

Os endereços confiáveis por padrão são `127.0.0.0/8`, `::1`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` e `fc00::/7`. Um proxy que roda na máquina do Docker se conecta pelo gateway do Docker (`172.17.0.1` ou parecido), então já está incluído.

O `X-Forwarded-For` é lido da direita para a esquerda. O backend pula os endereços confiáveis e usa o primeiro em que não confia, então nada do que um visitante acrescentar no começo chega a ser lido. Ao iniciar, o backend registra nos logs em quais endereços confia.

</details>

### Listas de ameaças (também em `server/.env`)

As listas de ameaças são listas de links já denunciados como phishing ou malware. O url.vet as baixa e compara cada link com elas. Ele também pode consultar o Google.

O PhishTank funciona sem nenhuma configuração. As outras são opcionais, e **cada uma tem suas próprias regras sobre quem pode usá-la**, então confira essa coluna primeiro.

| Fonte | Configuração | Custo | Quem pode usar |
|---|---|---|---|
| [PhishTank](https://phishtank.org) | `FEED_PHISHTANK`. Já vem ativada; `0` desativa | Gratuita, sem conta | Qualquer pessoa, inclusive empresas |
| [URLhaus](https://auth.abuse.ch) | `URLHAUS_AUTH_KEY`. Adicione sua chave para ativar | Chave gratuita, sem cartão | Uso sem fins lucrativos. Empresas precisam de uma assinatura da Spamhaus |
| Google Safe Browsing | `SAFE_BROWSING_API_KEY`. Adicione sua chave para ativar | Gratuita, sem cartão | Só uso não comercial |
| Google Web Risk | `WEBRISK_API_KEY`. Adicione sua chave para ativar | Exige uma conta de faturamento. 100.000 verificações por mês são gratuitas; depois, US$ 0,50 a cada 1.000 | Qualquer pessoa, inclusive empresas |
| OpenPhish | `FEED_OPENPHISH`. `1` ativa | Gratuita | Só pesquisa pessoal ou acadêmica. Usá-la para proteger clientes exige permissão por escrito deles |

**E a privacidade?** As listas do PhishTank, do URLhaus e do OpenPhish são baixadas, então ninguém fica sabendo quais links você verifica. O Safe Browsing recebe só um pedacinho embaralhado de cada link, curto demais para saber qual era o link. **O Web Risk recebe o link inteiro.** O PhishTank só é consultado diretamente sobre um link enquanto a lista dele ainda não foi carregada.

Mais configurações:

| Configuração | Se você deixar vazia | O que faz |
|---|---|---|
| `PHISHTANK_API_KEY` | A lista é atualizada a cada 6 horas | Atualiza a lista a cada hora. No momento, o PhishTank não está aceitando contas novas |
| `PHISHTANK_USER_AGENT` | É usado um nome genérico | Como o url.vet se apresenta. O PhishTank pede `phishtank/<seu nome de usuário>` |
| `FEEDS_DIR` | `data/feeds` | Onde as listas baixadas são salvas |
| `THREAT_LOOKUPS` | Tudo o que está acima funciona normalmente | `0` desativa todas as listas e todas as consultas ao Google, para testar a detecção do próprio url.vet |

Se você usa o url.vet com uma licença comercial, ainda precisa seguir as regras de cada fonte.

## Docker Compose (`docker/prod/.env`)

| Configuração | O que faz |
|---|---|
| `CACHE_PASSWORD` | A senha do cache. O Docker a passa tanto para o cache quanto para o backend, então este é o único lugar onde definir a senha |

A versão de desenvolvimento lê a mesma configuração em `docker/dev/.env`.

## Site (`web/website/.env`)

| Configuração | Se você deixar vazia | O que faz |
|---|---|---|
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | O endereço do seu backend, terminando em `/api/v1`, como `https://api.yourdomain.com/api/v1`. Os navegadores dos seus visitantes o usam, então ele precisa funcionar pela internet |

Todos os visitantes podem ver as configurações que começam com `PUBLIC_`, então nunca coloque um segredo em uma delas.

<!-- translated from docs/configuration.md eb1be69c6ed3 -->
