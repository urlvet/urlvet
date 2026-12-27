# Manutenção

<!-- languages -->

[English](../maintenance.md) · [中文](../zh/maintenance.md) · [Español](../es/maintenance.md) · **Português (Brasil)** · [日本語](../ja/maintenance.md) · [Français](../fr/maintenance.md) · [Русский](../ru/maintenance.md) · [Deutsch](../de/maintenance.md) · [한국어](../ko/maintenance.md) · [Bahasa Indonesia](../id/maintenance.md) · [Türkçe](../tr/maintenance.md) · [Tiếng Việt](../vi/maintenance.md)

<!-- /languages -->

Esta página trata das tarefas que mantêm sua cópia do url.vet em bom estado: backups, atualizações, logs e limpeza de resultados antigos.

Na maior parte do tempo, o url.vet cuida de si mesmo. Se for fazer só uma coisa desta página, [faça backups](#backup-e-restauração).

| Tarefa | Com que frequência |
|---|---|
| [Fazer backup](#backup-e-restauração) | Toda semana, e antes de atualizações grandes |
| [Atualizar o url.vet](#atualizações) | Quando sair uma nova versão |
| [Apagar logs antigos](#apague-logs-antigos) | Configure uma vez e esqueça |
| [Renovar a lista de sites populares](#lista-de-popularidade-dos-domínios) | De tempos em tempos, a cada poucos meses |

Execute os comandos a partir da pasta `urlvet` no seu servidor.

---

## Backup e restauração

### Do que fazer backup

| O quê | Onde está | Fazer backup? |
|---|---|---|
| Suas configurações | `server/.env`, `docker/prod/.env`, `web/website/.env` | **Sim.** Mantenha a cópia em sigilo, porque ela contém suas senhas |
| Relatos dos usuários, logs e listas de ameaças | Um volume do Docker chamado `prod_backend_data` | **Sim.** Não é possível recuperar os relatos se eles se perderem |
| Resultados guardados | Um volume do Docker chamado `prod_valkey_data` | Não. Eles voltam conforme as pessoas verificam links |

Um *volume do Docker* é uma área de armazenamento que o Docker administra para você.

### Faça um backup

Primeiro, confira o nome do volume:

```bash
docker volume ls
```

Procure `prod_backend_data`. Se o seu for diferente, use o seu nome nos comandos abaixo. Isto é importante: com um nome errado, o Docker não mostra erro. Ele cria um volume vazio, sem avisar, e faz o backup desse volume.

Depois, salve tudo em um único arquivo:

```bash
docker run --rm \
  -v prod_backend_data:/data:ro \
  -v "$PWD":/backup \
  alpine tar czf /backup/urlvet-data-$(date +%Y%m%d).tar.gz -C /data .
```

Isto cria um arquivo como `urlvet-data-20260131.tar.gz` na pasta em que você está. Confira se ele não está vazio:

```bash
tar tzf urlvet-data-$(date +%Y%m%d).tar.gz | head
```

Devem aparecer nomes como `./feeds/`, e `./reports.jsonl` se alguém já tiver enviado um relato. Copie o arquivo para outro computador: um backup no mesmo servidor não ajuda se o servidor quebrar.

### Restaure um backup

Isto substitui os arquivos atuais pelos do backup. Troque `YYYYMMDD` pela data do seu backup:

```bash
docker stop urlvet-backend
docker run --rm \
  -v prod_backend_data:/data \
  -v "$PWD":/backup:ro \
  alpine tar xzf /backup/urlvet-data-YYYYMMDD.tar.gz -C /data
docker start urlvet-backend
```

---

## Atualizações

```bash
git pull
make start
```

Antes, leia [Implantação: Atualizações](deployment.md#6-atualizações) para saber o que conferir.

O navegador Chrome que tira as prévias das páginas é atualizado separadamente. Atualize-o de vez em quando, porque as novas versões corrigem problemas de segurança:

```bash
docker pull chromedp/headless-shell:latest
docker compose -f docker/prod/docker-compose.prod.yml up -d chrome
```

---

## Gerenciamento do cache

O *cache* é onde o url.vet guarda os resultados recentes, para que verificar o mesmo link duas vezes seja instantâneo. Ele se esvazia sozinho com o tempo. Limpe-o você mesmo quando mudar a forma como o url.vet detecta as coisas e quiser ver a diferença na hora.

### O jeito fácil

Abra `/admin` no seu site, entre e vá para a aba **Cache**. Você pode apagar um resultado ou todos. Não há perigo em apagá-los: o url.vet simplesmente verifica os links de novo.

### Pela linha de comando

Isto precisa de uma pequena ferramenta chamada `jq` (`sudo apt install jq`). Primeiro, entre com sua própria senha de administração:

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" \
  -d '{"password":"sua-senha"}' | jq -r '.token')
```

Depois, apague tudo:

```bash
curl -X DELETE http://localhost:8080/api/v1/admin/cache \
  -H "Authorization: Bearer $TOKEN"
```

Ou só o resultado de um link:

```bash
curl -X DELETE "http://localhost:8080/api/v1/admin/cache/analyze_result:https://example.com" \
  -H "Authorization: Bearer $TOKEN"
```

### Por quanto tempo as coisas ficam guardadas

| O quê | Por quanto tempo | Nome no cache |
|---|---|---|
| Resultado pronto | 24 horas | `analyze_result:` |
| Registro do domínio (idade, empresa registradora) | 24 horas | `whois_lookup:` |
| Certificado de segurança | 24 horas | `tls_combined:` |
| Posição no ranking de popularidade | 24 horas | `domain_rank:` |
| Conteúdo da página | 3 horas | `content_check:` |
| Redirecionamentos e status da página | 3 horas | `http_combined:` |
| Registros DNS | 3 horas | `dns_validity:` |
| Endereços IP | 3 horas | `ip_resolution:` |
| Resposta do PhishTank (consultado só enquanto a lista dele não está carregada) | 3 horas | `phishtank:` |
| Google Safe Browsing | 1 hora | `safe_browsing:` |
| Google Web Risk | 1 hora | `webrisk:` |

Desenvolvedores podem mudar esses tempos em `server/internal/constants/ttls.go`.

### Olhe dentro do cache

Para desenvolvedores. Isto abre a linha de comando do próprio cache:

```bash
docker exec -it urlvet-valkey redis-cli
```

```
SCAN 0 MATCH analyze_result:* COUNT 100      encontra resultados guardados
TTL "analyze_result:https://example.com"     segundos até ser esquecido
DEL "analyze_result:https://example.com"     apaga o resultado
INFO memory                                  quanta memória está em uso
```

---

## Gerenciamento dos logs

Logs são as mensagens que o url.vet escreve enquanto roda. Eles ajudam você a descobrir o que deu errado. Os endereços IP e os links completos ficam de fora, para proteger a privacidade das pessoas.

### Veja os logs

```bash
make logs          # pressione Ctrl+C para sair
```

### Arquivos de log

Se `LOG_DIR=data/logs` estiver definido em `server/.env`, o url.vet também salva um arquivo de log por dia. Para ler o de hoje:

```bash
docker exec urlvet-backend sh -c 'cat data/logs/$(date -u +%Y-%m/%d).log'
```

Para copiar todos para a pasta em que você está:

```bash
docker cp urlvet-backend:/app/data/logs ./urlvet-logs
```

Em um servidor, use exatamente `data/logs`. Arquivos salvos em qualquer outro lugar se perdem na próxima atualização. A versão de desenvolvimento pode usar `LOG_DIR=logs`, que os salva em `server/logs/`.

### Apague logs antigos

O url.vet nunca apaga seus arquivos de log, então eles vão enchendo o disco aos poucos. Isto apaga os arquivos com mais de 30 dias:

```bash
docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Para fazer isso todas as noites às 3h, execute `crontab -e` e adicione esta linha no final:

```cron
0 3 * * * docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

O Docker guarda sua própria cópia das mensagens, que também cresce. Você pode limitá-la nas [configurações de log do Docker](https://docs.docker.com/engine/logging/configure/).

---

## Está tudo funcionando?

```bash
# O backend responde? Deve aparecer {"status":"ok"}
curl http://localhost:8080/health

# As quatro partes estão rodando?
docker compose -f docker/prod/docker-compose.prod.yml ps

# Quanta memória e quanto processador elas estão usando?
docker stats --no-stream
```

---

## Atualização dos arquivos de dados

O url.vet decide, em parte, comparando os links com listas.

### Listas de ameaças

São listas de links de phishing e malware conhecidos. **Elas se atualizam sozinhas**, então você não precisa fazer nada. Para ver quando isso aconteceu pela última vez:

```bash
docker logs urlvet-backend 2>&1 | grep "threat feed"
```

Se um download falhar, o url.vet continua usando a última cópia e tenta de novo depois de 30 minutos. Para forçar um novo download, apague o arquivo da lista e reinicie, por exemplo, para o URLhaus:

```bash
docker exec urlvet-backend rm data/feeds/urlhaus.txt
docker restart urlvet-backend
```

Não faça isso repetidamente com o PhishTank. Sem uma chave, ele só permite alguns downloads por dia.

### Lista de popularidade dos domínios

É uma lista com o milhão de sites mais populares, da [Tranco](https://tranco-list.eu). Sites populares têm menos chance de ser phishing. Para obter a lista mais recente:

```bash
make update-ranks
make start-b
```

O primeiro comando baixa e confere a lista. O segundo reconstrói o backend com ela. As posições antigas podem ficar no cache por até um dia.

### Lista de marcas

Esta seção e a próxima são para desenvolvedores.

A lista de marcas ajuda o url.vet a perceber páginas que fingem ser de uma empresa conhecida. Ela tem mais de 500 marcas e fica em `server/internal/constants/brands.go`. Depois de alterá-la, reconstrua com `make start-b`; a versão de desenvolvimento recarrega sozinha.

Cada marca pode ter:

- `TitleKeywords`: expressões que indicam que uma página diz ser da marca, onde quer que apareçam ("paypal", "banco santander", "vodafone login")
- `Names`: nomes curtos que sites comuns também usam ("vodafone", "amazon"). Só contam em páginas que pedem login ou pagamento, ou em hospedagem gratuita. Se o nome de uma marca também for uma palavra do dia a dia, um lugar ou um tipo de produto, coloque-o aqui e não em `TitleKeywords`
- `OfficialDomains`: os principais domínios da marca, inclusive os de cada país. Se faltar um, o site verdadeiro parece falso. O url.vet também procura esses nomes dentro de outros domínios, então liste só domínios cujo nome *é* a marca
- `AlsoOfficial`: os outros domínios da marca, como o `research.google`, do Google. Eles contam como sendo da marca, mas o url.vet não procura os nomes deles em outros lugares. Coloque um domínio aqui se o nome dele for uma palavra comum, como "research"
- `Platforms`: lugares onde a marca deixa qualquer pessoa publicar, como o `blogspot.com`, do Google. Uma página ali não conta como sendo da marca
- `ExactTitles`: títulos de página inteiros que pertencem à página de login da marca, mas são genéricos demais para procurar como parte de um título maior ("Sign in to your account" é da Microsoft)
- `TitlePatterns`: expressões regulares, para títulos com um formato reconhecível ("<name> :: Steam Profile")
- `OwnNames`: para grupos cujos membros têm domínios próprios, como `sparkasse-hannover.de`

As mudanças nas marcas valem para o conteúdo de página que já está guardado, mas um resultado pronto continua igual por até 24 horas, a menos que você o apague.

A busca por nomes com erros de digitação (typosquatting) usa os 5.000 sites mais populares da lista de popularidade.

### Listas de hospedagem, encurtadores e envio de arquivos

Também em `server/internal/constants/`:

- `trusted_hosting_platforms.go` e `customer_site_hosts.go` — serviços cujos subdomínios pertencem a clientes. O site de um cliente não herda a popularidade nem a idade do provedor. Adicione um provedor aqui quando ele não estiver na Public Suffix List; `ProviderSubdomains` mantém os subdomínios do próprio provedor (`account.squarespace.com`) como sendo dele. `IPHostnameServices` (também em `customer_site_hosts.go`) são nomes que representam um endereço IP (`1-2-3-4.sslip.io`, o `cprapid.com` do cPanel), pontuados como um IP puro
- `provider_service_hosts.go` — os endpoints do próprio provedor nesses sufixos
- `user_upload_hosts.go` — onde qualquer pessoa pode enviar arquivos
- `url_shorteners.go` — serviços de links curtos; `ShortLinkPaths` para sites em que só alguns caminhos redirecionam (rastreamento de cliques em e-mails, QR codes da Flowcode); `UserPageHosts` para serviços que dão a cada usuário uma página em um caminho (`linktr.ee/someone`), que não herda a popularidade do serviço

Para encontrar provedores que faltam nessas listas, compare uma lista de phishing com a lista do milhão de sites mais populares e procure domínios bem posicionados que apareçam na lista de phishing com muitos subdomínios diferentes, ou com muitos caminhos curtos e aleatórios.

<!-- translated from docs/maintenance.md 4b1fcdfd6f2e -->
