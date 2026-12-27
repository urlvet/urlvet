# Referência da API

<!-- languages -->

[English](../api.md) · [中文](../zh/api.md) · [Español](../es/api.md) · **Português (Brasil)** · [日本語](../ja/api.md) · [Français](../fr/api.md) · [Русский](../ru/api.md) · [Deutsch](../de/api.md) · [한국어](../ko/api.md) · [Bahasa Indonesia](../id/api.md) · [Türkçe](../tr/api.md) · [Tiếng Việt](../vi/api.md)

<!-- /languages -->

Uma *API* permite que um programa use outro. Com a API do url.vet, seu próprio programa pode verificar um link e receber o mesmo resultado que o site mostra.

Você envia uma requisição a um endereço web e recebe uma resposta em JSON, um formato de texto que os programas leem com facilidade. Você não precisa de conta nem de chave.

Esta página é para quem escreve código. Se você só quer ver o que a API devolve, [experimente no navegador](#documentação-interativa-swagger-ui).

**Qual endereço usar:**

- **Sua própria cópia:** `http://localhost:8080` ou o endereço do seu servidor. [Instale a sua](setup.md) para qualquer coisa além de uma experiência rápida.
- **A pública:** `https://api.url.vet`. Ela serve para experimentar, não como base para outros projetos. Cada visitante pode fazer 20 requisições por minuto.

Os exemplos abaixo usam `localhost:8080`.

## Documentação interativa (Swagger UI)

O Swagger é uma página web que lista todos os endereços da API e tem um botão **Try it out** (experimentar) para cada um.

| | Seu servidor | Instância pública |
|---|---|---|
| Swagger UI | `http://localhost:8080/swagger/index.html` | [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html) |
| Descrição legível por máquina | `http://localhost:8080/swagger/doc.json` | |

**Para desenvolvedores do url.vet:** a descrição também está em `server/internal/docs/swagger.yaml`. Depois de mudar os comentários acima de um handler, gere-a de novo:

```bash
cd server
swag init -g cmd/urlvet/urlvet.go -o internal/docs
```

Instale a ferramenta uma única vez com `go install github.com/swaggo/swag/cmd/swag@v1.16.4`.

---

## Analise uma URL

```
GET /api/v1/analyze?url=<url>
```

Faz todas as verificações em um link e devolve um único relatório. O site também usa este endereço, e é o único de que a maioria dos programas precisa.

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

**O que você envia**

| Nome | Obrigatório | Observações |
|---|---|---|
| `url` | Sim | O link, como `https://example.com/page` ou só `example.com`. No máximo 2.048 caracteres. Se o link contiver `?`, `&` ou `#`, [codifique-o](https://developer.mozilla.org/docs/Glossary/Percent-encoding) antes |

**O que você recebe**

| Status | O que aconteceu | Resposta |
|---|---|---|
| `200` | O link foi verificado | O relatório abaixo |
| `400` | O link está faltando ou não é válido | `{"error": "url query param is required"}` ou `{"status": "ERROR", "error": "invalid url"}` |
| `422` | O link está escrito corretamente, mas não tem nenhum site para verificar | `{"status": "ERROR", "error": "could not analyze this URL"}` |
| `429` | Requisições demais. Espere um minuto | `{"error": "too many requests", ...}` |

**Quanto tempo leva:** até 15 segundos. As verificações que não terminarem até lá ficam de fora, e o relatório [diz quais são](#verificações-incompletas). Se o link levar a outro site, some até 12 segundos para cada um, no máximo dois. Defina o limite de tempo do seu programa em pelo menos 45 segundos.

**A imagem da página** não está no relatório. Peça-a separadamente em [`/api/v1/screenshot`](#utilidades).

### Como ler o resultado

A maioria dos programas só precisa da parte chamada `result`:

| Campo | Significado |
|---|---|
| `result.verdict` | `Safe` (Seguro), `Suspicious` (Suspeito) ou `Risky` (Arriscado) |
| `result.final_score` | 0 a 100; quanto maior, mais seguro. Abaixo de 30 é `Risky`, abaixo de 65 é `Suspicious`, 65 ou mais é `Safe` |
| `result.risk_score` / `result.trust_score` | Os dois lados da pontuação, cada um de 0 a 100. Veja [como a pontuação funciona](architecture.md#como-a-pontuação-funciona) |
| `result.reasons.bad_reasons` | Sinais de alerta, em inglês simples. `null` se não houver nenhum |
| `result.reasons.good_reasons` | Bons sinais. `null` se não houver nenhum |
| `result.reasons.neutral_reasons` | Outros fatos que vale a pena saber. `null` se não houver nenhum |

O resto do relatório traz os detalhes por trás desses motivos. Você pode ignorá-lo, a menos que queira mostrá-los ou tomar sua própria decisão:

| Campo | O que contém |
|---|---|
| `url`, `domain` | A URL normalizada que foi verificada e o domínio registrável dela. No caso de um link curto, é para onde ele leva (veja `short_link`) |
| `redirected_from`, `origin` | Presentes só quando o link enviado levou os visitantes a outro site. `redirected_from` tem `url` (como foi enviada), `chain` e `target`; o resto do relatório descreve `target`. `origin` lista o que o link enviado e as paradas no caminho acrescentam ao resultado (`bad_reasons`, `risk`, `confirmed`); isso já está contado em `result` |
| `short_link` | Presente só quando o link enviado era de um encurtador de URL: `url` (como foi enviada), `chain` (todos os links seguidos), `target` e `resolved`. Quando `resolved` é `true`, o resto do relatório descreve `target`; quando é `false`, não foi possível encontrar o destino, e o veredito é limitado a `Suspicious` |
| `features` | Posição no ranking de popularidade, dados sobre o TLD e estrutura da URL (encurtador, IP puro, punycode, tamanho, profundidade, subdomínios, palavras-chave, caracteres parecidos) |
| `infrastructure` | IPs resolvidos, servidores de nomes, servidores de e-mail |
| `domain_info` | Dados de registro do RDAP ou WHOIS: empresa registradora, datas de criação/vencimento, idade, DNSSEC. `null` se a consulta falhou ou se o site fica em uma plataforma de hospedagem (`someone.github.io`). Alguns registros (.de, .eu) não publicam a data de criação: nesse caso, `age_known` é `false`, `age_days` é `null` e `created` é a data zero `0001-01-01T00:00:00Z` |
| `analysis` | Cadeia de redirecionamentos (`chain`, `final_url`, `has_domain_jump`), status HTTP, HSTS |
| `ssl_info`, `tls_info` | Emissor, validade e idade do certificado, Certificate Transparency, correspondência com o nome do site |
| `content_data` | O que a página contém: formulários (login, pagamento, dados pessoais), para onde eles enviam os dados, iframes ocultos, rastreadores e se a página diz ser de uma marca que não é dona deste domínio (`brand_check`). Também, quando presentes: `script_redirect` (a página leva os visitantes a outro lugar por script ou meta refresh), `provider_block` (uma página de aviso ou de remoção da hospedagem ou CDN, como a página de aviso de phishing da Cloudflare) e `content_type`/`file_name` para respostas que não são páginas web, como downloads. `null` se não foi possível buscar a página |
| `domain_randomness` | O quanto o nome do domínio parece gerado por uma máquina |
| `typosquat_result` | Se o domínio imita um domínio conhecido (`matched_domain`, `distance`) |
| `threat_feeds` | Comparação com as listas de phishing e malware que o servidor mantém (PhishTank por padrão; URLhaus e OpenPhish quando ativados): `listed`, `match` (`url` para este link exato, `host` para outra página no mesmo host de um único dono), `sources` e `checked` (as listas que estavam carregadas) |
| `safe_browsing`, `web_risk` | O veredito do Google, quando esse serviço está configurado: `listed` e `threat_types` (`SOCIAL_ENGINEERING`, `MALWARE`, `UNWANTED_SOFTWARE`, `POTENTIALLY_HARMFUL_APPLICATION`). Omitidos quando não configurados. Se você mostrar o veredito do Google, os termos dele exigem a atribuição "Advisory provided by Google" |
| `phishing` | A API ao vivo do PhishTank. Só é chamada enquanto a lista do PhishTank não está carregada, então costuma ser `null`; nesse caso, o resultado do PhishTank vem em `threat_feeds` |
| `performance` | Tempo total e tempo de cada verificação |

### Verificações incompletas

Algumas verificações dependem de outros servidores, como o próprio site, e eles podem ser lentos ou não responder. Você recebe um resultado mesmo assim, e estes campos dizem o que está faltando.

| Campo | Significado |
|---|---|
| `incomplete` | `true` quando uma verificação que falta poderia mudar o veredito. Trate o veredito com cautela e verifique de novo mais tarde |
| `incomplete_checks` | Nomes das verificações que não terminaram, por exemplo `["whois_lookup"]`. Omitido quando todas foram feitas. Pode não estar vazio mesmo com `incomplete` igual a `false`: um limite de requisições do PhishTank ou do Google é listado, mas não torna o resultado incompleto |
| `errors` | As mensagens de erro originais, para depuração. `null` quando não houve nenhuma |

### Uso do cache

O url.vet guarda um resultado pronto por 24 horas, para que verificar o mesmo link de novo seja instantâneo e dê a mesma resposta. Os resultados com `incomplete` igual a `true` não são guardados, então você pode tentar esses de novo na hora.

### Exemplo de resposta

`https://example.com`, verificado em um servidor local. `domain_info.raw` e `performance.timings` foram encurtados aqui.

<details>
<summary>Mostrar a resposta completa</summary>

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "features": {
    "rank": 167,
    "tld": {
      "tld": "com",
      "is_trusted_tld": false,
      "is_risky_tld": false,
      "is_icann": true,
      "is_hosting_platform": false
    },
    "url": {
      "url_shortener": false,
      "uses_ip": false,
      "contains_punycode": false,
      "too_long": false,
      "too_deep": false,
      "has_homoglyph": false,
      "subdomain_count": 0,
      "keywords": {
        "has_keywords": false,
        "found": null,
        "categories": null
      }
    }
  },
  "infrastructure": {
    "ip_addresses": [
      "104.20.23.154",
      "172.66.147.243",
      "2606:4700:10::ac42:93f3",
      "2606:4700:10::6814:179a"
    ],
    "nameservers_valid": true,
    "ns_hosts": [
      "hera.ns.cloudflare.com."
    ],
    "mx_records_valid": false,
    "mx_hosts": [
      "."
    ]
  },
  "domain_info": {
    "domain": "EXAMPLE.COM",
    "registrar": "RESERVED-Internet Assigned Numbers Authority",
    "created": "1995-08-14T04:00:00Z",
    "updated": "2026-08-14T08:01:43Z",
    "expiry": "2027-08-13T04:00:00Z",
    "nameservers": [
      "ELLIOTT.NS.CLOUDFLARE.COM",
      "HERA.NS.CLOUDFLARE.COM"
    ],
    "status": [
      "client delete prohibited",
      "client transfer prohibited",
      "client update prohibited"
    ],
    "dnssec": true,
    "age_known": true,
    "age_human": "31 years 2 months",
    "age_days": 11377,
    "raw": "…",
    "source": "RDAP"
  },
  "analysis": {
    "redirection_result": {
      "is_redirected": false,
      "chain_length": 1,
      "chain": [
        "https://example.com"
      ],
      "final_url": "https://example.com",
      "final_url_domain": "example.com",
      "has_domain_jump": false
    },
    "http_status": {
      "code": 200,
      "text": "OK",
      "success": true,
      "is_redirect": false
    },
    "is_hsts_supported": false
  },
  "ssl_info": {
    "Domain": "example.com",
    "HasTLS": true,
    "ChainValid": true,
    "Issuer": "Cloudflare TLS Issuing ECC CA 3",
    "NotBefore": "2026-09-26T22:49:11Z",
    "NotAfter": "2026-12-25T22:56:35Z",
    "AgeDays": 10,
    "Fingerprint": "85CA6AB068E9BCCE88B6C4AA3C47F7D17228134A457F870D3800E6223A0DF07A",
    "IsSuspicious": false,
    "Reasons": null,
    "CTLogged": true,
    "KnownBadChain": false
  },
  "tls_info": {
    "Present": true,
    "Issuer": "SSL Corporation",
    "AgeDays": 10,
    "HostnameMismatch": false
  },
  "content_data": {
    "url": "https://example.com",
    "title": "Example Domain",
    "has_forms": false,
    "has_login_form": false,
    "has_payment_form": false,
    "has_personal_form": false,
    "form_count": 0,
    "forms": null,
    "iframes": null,
    "has_hidden_iframe": false,
    "has_tracking": false,
    "fetch_duration": 204565569,
    "brand_check": {
      "brand_found": "",
      "is_mismatch": false,
      "detected_names": []
    }
  },
  "domain_randomness": {
    "Domain": "example.com",
    "Label": "example",
    "Length": 7,
    "Entropy": 2.521640636343318,
    "EntropyPerChar": 0.3602343766204741,
    "NormalizedEntropy": 0.06050092369175979,
    "VowelRatio": 0.42857142857142855,
    "DigitRatio": 0,
    "UniqueCharRatio": 0.8571428571428571,
    "LongestConsonantRun": 3,
    "BigramEnglishiness": 0.16666666666666666,
    "RandomnessScore": 0.3567918975896066,
    "IsSuspicious": false,
    "Reasons": []
  },
  "typosquat_result": {
    "is_suspicious": false
  },
  "phishing": null,
  "threat_feeds": {
    "listed": false,
    "checked": [
      "PhishTank",
      "URLhaus"
    ]
  },
  "safe_browsing": {
    "listed": false
  },
  "performance": {
    "total_time": "592.511205ms",
    "timings": [
      {
        "task": "safe_browsing_check",
        "time": "590.676581ms"
      },
      {
        "task": "dns_validity_check",
        "time": "234.826085ms"
      },
      {
        "task": "whois_lookup",
        "time": "228.641904ms"
      },
      {
        "task": "…",
        "time": "…"
      }
    ]
  },
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "neutral_reasons": [
        "Standard, officially recognized domain extension.",
        "No email server configured for this domain."
      ],
      "good_reasons": [
        "Global Giant: Ranked #167 worldwide.",
        "Long-standing domain history (31 years 2 months).",
        "Advanced DNS security enabled (DNSSEC)."
      ],
      "bad_reasons": null
    }
  },
  "incomplete": false,
  "errors": null
}
```

</details>

---

## Outros endpoints

A maioria destes faz uma única verificação e é útil principalmente para testes. O [Swagger](#documentação-interativa-swagger-ui) mostra exatamente o que cada um devolve.

A menos que a descrição diga outra coisa, adicione o link como `?url=`, como acima.

### Análise

| Método | Caminho | Descrição |
|---|---|---|
| `GET` | `/api/v1/analyze` | Faz todas as verificações e devolve o relatório completo |
| `POST` | `/api/v1/report` | Relata um resultado errado. Corpo em JSON: `url` (obrigatório), `verdict`, `score`, `expected_verdict` (`Safe`/`Suspicious`/`Risky`), `comment` (máx. 1000 caracteres). Acrescentado como uma linha JSON a `REPORTS_FILE` (padrão `data/reports.jsonl`) |

### O próprio link

| Método | Caminho | Descrição |
|---|---|---|
| `GET` | `/api/v1/length` | O link é longo demais para o normal? |
| `GET` | `/api/v1/depth` | Ele tem mais partes que o normal? |
| `GET` | `/api/v1/punycode` | Ele usa punycode, que pode esconder um nome falso? |
| `GET` | `/api/v1/ip/check` | Ele usa um número (endereço IP) no lugar de um nome? |
| `GET` | `/api/v1/url-shortener` | É um link curto? |
| `GET` | `/api/v1/trusted-tld` | Ele tem uma terminação confiável, como `.gov`? |
| `GET` | `/api/v1/risky-tld` | Ele tem uma terminação que golpistas usam muito? |

### Domínio

| Método | Caminho | Descrição |
|---|---|---|
| `GET` | `/api/v1/ip/resolve` | A quais endereços IP o domínio leva? |
| `GET` | `/api/v1/rank` | Qual é a popularidade do site? |
| `GET` | `/api/v1/domain-info` | Quando o domínio foi registrado, e em qual empresa? |

### Conexão

| Método | Caminho | Descrição |
|---|---|---|
| `GET` | `/api/v1/hsts` | O site exige conexões seguras (HSTS)? |
| `GET` | `/api/v1/redirects` | Para onde o link leva, passo a passo? |
| `GET` | `/api/v1/status-code` | A página carrega ou mostra um erro? |

### Utilidades

| Método | Caminho | Descrição |
|---|---|---|
| `GET` | `/health` | O url.vet está rodando? |
| `GET` | `/api/v1/health` | O mesmo, com versão no caminho |
| `GET` | `/api/v1/screenshot` | Uma imagem da página, em um arquivo PNG. `400` se ela levar a um endereço privado, `503` quando há muitas em andamento |
| `GET` | `/metrics` | Números para [monitoramento](performance.md#métricas-do-prometheus). `404`, a menos que o cliente esteja nesta máquina ou em uma rede privada |
| `GET` | `/swagger/*` | A página do Swagger |

### Administração

Estes precisam da senha de administração. [Defina uma](security.md#como-definir-a-senha) primeiro.

Entre para obter um *token*, um passe temporário que dura 24 horas:

```bash
curl -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" -d '{"password":"sua-senha"}'
# {"token":"..."}
```

Depois, envie o token em cada requisição, em um cabeçalho: `Authorization: Bearer <token>`. Sem ele, você recebe um `401`.

| Método | Caminho | Descrição |
|---|---|---|
| `POST` | `/api/v1/admin/login` | Corpo em JSON: `password`. Devolve `token`. `401` para uma senha errada, `503` quando nenhuma senha está configurada. Limitado a 5 tentativas por minuto por IP |
| `GET` | `/api/v1/admin/stats` | Contagens, taxa de acerto do cache, duração média, principais domínios e vereditos, nas últimas 100 verificações |
| `GET` | `/api/v1/admin/recent` | Os últimos 100 links verificados (`scans`), dos mais novos para os mais antigos |
| `GET` | `/api/v1/admin/errors` | Os últimos 50 erros de verificação (`errors`), dos mais novos para os mais antigos |
| `GET` | `/api/v1/admin/reports` | Relatos de "resultado errado" enviados pelos usuários (`reports`), dos mais novos para os mais antigos |
| `DELETE` | `/api/v1/admin/reports/{id}` | Apaga um relato |
| `GET` | `/api/v1/admin/cache` | Todas as entradas do cache (`keys`), com `prefix`, `ttl_seconds` e `value` |
| `DELETE` | `/api/v1/admin/cache/{key}` | Apaga uma entrada do cache |
| `DELETE` | `/api/v1/admin/cache` | Apaga todas as entradas do cache |

As estatísticas, as verificações recentes e os erros ficam na memória, então começam vazios depois de uma reinicialização.

### Listas (para a extensão do navegador)

Um programa pode baixar estas listas e procurar os links nelas por conta própria, sem enviá-los a lugar nenhum. A [extensão do Chrome](chrome-extension.md) usa a lista de sites conhecidos para pular os que não precisa verificar.

As duas aceitam `ETag`: envie o valor de volta como `If-None-Match` e você recebe um curto `304 Not Modified`, a menos que a lista tenha mudado.

| Método | Caminho | Descrição |
|---|---|---|
| `GET` | `/api/v1/lists/threats` | Links conhecidos de phishing e malware (PhishTank, URLhaus; nunca o OpenPhish, cujos termos proíbem repassá-los), como prefixos SHA-256 de 8 bytes ordenados, em base64, em `prefixes`. O hash de cada link é calculado na forma normalizada: sem o esquema, host em minúsculas sem `www.`, sem uma barra final e sem o fragmento, com a query mantida. Os clientes calculam o hash de um link do mesmo jeito e o procuram localmente, então nada é enviado |
| `GET` | `/api/v1/lists/known-sites` | Os 10.000 sites mais populares (`sites`) e os hosts neles onde qualquer pessoa pode publicar (`user_content`: Google Docs e Sites, GitHub Pages, armazenamento em nuvem…), que os clientes ainda devem verificar |

---

## Limite de requisições

Cada visitante (endereço IP) pode fazer 20 requisições por minuto, somando toda a API. Cada resposta diz quantas restam:

```
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 19
X-RateLimit-Reset: <timestamp unix>
```

`Reset` é um timestamp Unix, o número de segundos desde 1970.

Depois do limite, você recebe o status `429`, e `retry_after` diz quantos segundos esperar. Se esses cabeçalhos não aparecerem, o cache não está rodando, e também não há limite.

No seu próprio servidor, você pode mudar o limite: veja [performance.md](performance.md#ajustes).

---

## Erros

Se algo der errado, o status é 400 ou maior, e a resposta explica o problema. Algumas respostas também têm `"status": "ERROR"`.

```json
{ "error": "descrição do problema" }
```

<!-- translated from docs/api.md 394bbe1c3050 -->
