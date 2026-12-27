# Solução de problemas

<!-- languages -->

[English](../troubleshooting.md) · [中文](../zh/troubleshooting.md) · [Español](../es/troubleshooting.md) · **Português (Brasil)** · [日本語](../ja/troubleshooting.md) · [Français](../fr/troubleshooting.md) · [Русский](../ru/troubleshooting.md) · [Deutsch](../de/troubleshooting.md) · [한국어](../ko/troubleshooting.md) · [Bahasa Indonesia](../id/troubleshooting.md) · [Türkçe](../tr/troubleshooting.md) · [Tiếng Việt](../vi/troubleshooting.md)

<!-- /languages -->

Encontre seu problema abaixo e siga os passos. Cada título é o que você vê na tela.

**Não sabe o que está errado?** Olhe os logs, as mensagens que o url.vet escreve enquanto roda. As últimas linhas costumam dizer qual é o problema.

```bash
make logs        # pressione Ctrl+C para sair
```

Na versão de desenvolvimento, use `make dev-logs`.

## O url.vet não inicia

### `"/app/.env": not found`

**Por quê:** falta o seu arquivo de configuração.

**Solução:** crie o arquivo e depois adicione seus segredos, como explicado em [Instalação, passo 3](setup.md#passo-3-adicione-dois-segredos).

```bash
cp server/.env.example server/.env
```

### `ADMIN_JWT_SECRET is not set`

**Por quê:** um segredo obrigatório está vazio, então o backend para e tenta de novo, sem parar.

**Solução:** execute `openssl rand -hex 32`, cole o resultado depois de `ADMIN_JWT_SECRET=` em `server/.env` e execute `make start`.

### `permission denied` ao se conectar ao Docker

**Por quê:** no Linux, só alguns usuários podem usar o Docker.

**Solução:** adicione seu usuário a esse grupo, saia da sessão e entre de novo. Faça isso só para pessoas em quem você confia, porque dá controle total do computador:

```bash
sudo usermod -aG docker $USER
```

### `Cannot connect to the Docker daemon`

**Por quê:** o Docker não está rodando.

**Solução:** abra o Docker Desktop e espere até ele dizer que está rodando. Em um servidor Linux, execute `sudo systemctl start docker`.

### `port is already allocated`

**Por quê:** outro programa está usando a mesma porta. Uma porta é como o número de uma casa, e só um programa pode usar cada uma. O url.vet precisa da 8080 e da 3000.

**Solução:** muitas vezes é a outra versão do url.vet. Pare as duas com `make down` e `make dev-down` e tente de novo. Se não adiantar, execute `docker ps` e procure `8080` ou `3000` na lista.

### Mudei uma configuração e nada aconteceu

**Por quê:** as configurações são copiadas quando o url.vet é construído, então reiniciar não basta.

**Solução:** execute `make start`, que o constrói de novo.

## O site abre, mas as verificações falham

Primeiro, veja se o backend está rodando:

```bash
curl http://localhost:8080/health
```

Se não aparecer `{"status":"ok"}`, olhe os logs. Se aparecer, o site não está conseguindo acessar o backend. Para descobrir o motivo, abra o site, pressione `F12`, escolha a aba **Rede** (*Network*) e verifique um link. A requisição que falhou aparece em vermelho.

### A requisição em vermelho vai para `localhost`, mas o site está na internet

**Por quê:** ninguém informou ao site o endereço da sua API, então ele a procura no computador de cada visitante.

**Solução:** coloque o endereço em `web/website/.env` e execute `make start`. Veja [Implantação](deployment.md#1-clone-e-configure).

### Aparece `CORS` ou `403`

**Por quê:** o backend só aceita requisições dos sites que estão na lista dele, e o seu não está.

**Solução:** em `server/.env`, defina `CORS_ALLOWED_ORIGINS` com o endereço do seu site, como `https://yourdomain.com`. Inclua `https://` e tire a `/` do final. Depois, execute `make start`.

### Aparece `mixed content`

**Por quê:** seu site usa `https://`, mas recebeu um endereço de API que começa com `http://`. Os navegadores bloqueiam isso.

**Solução:** use o endereço com `https://` em `web/website/.env` e execute `make start`.

## Resultados

### A prévia da página não aparece

O veredito continua correto, porque as prévias são feitas separadamente. Alguns sites bloqueiam visitantes automáticos, então é normal faltarem algumas prévias.

Se faltarem *todas* as prévias, execute `docker ps` e confira se `urlvet-chrome` está na lista. Se não estiver, execute `make up`.

### O resultado diz que algumas verificações não terminaram

Um site ou serviço demorou demais para responder. Verifique o link de novo; resultados incompletos não são guardados, então você receberá um novo.

Se isso acontecer com todos os links, o firewall do seu servidor pode estar bloqueando o tráfego de saída. O url.vet precisa das portas de saída 53, 80, 443 e 43.

### Mudei uma regra de detecção, mas o resultado é o mesmo

Os resultados ficam guardados por 24 horas. [Limpe os resultados guardados](maintenance.md#gerenciamento-do-cache) e verifique de novo.

### O veredito está errado

Pedimos desculpas por isso. Use o botão de relatar na página do resultado ou [avise a gente no GitHub](https://github.com/urlvet/urlvet/issues), incluindo o link.

## Limites

### Todos recebem "requisições demais" (*too many requests*) ao mesmo tempo

**Por quê:** o backend acha que todos os seus visitantes são uma pessoa só, geralmente porque vê o endereço do seu proxy em vez do endereço deles.

**Solução:** veja [IP do cliente e limite de requisições](configuration.md#ip-do-cliente-e-limite-de-requisições).

### Os logs dizem `rate limiting disabled`

**Por quê:** o backend não conseguiu acessar o cache quando iniciou, então não está limitando as requisições.

**Solução:** execute `docker ps` e confira se `urlvet-valkey` aparece como `healthy`. Depois, reinicie o backend:

```bash
docker compose -f docker/prod/docker-compose.prod.yml restart backend
```

## Página de administração

### `admin access not configured`

Você ainda não definiu uma senha. Veja [Segurança](security.md#como-definir-a-senha).

### Minha senha está certa, mas é recusada

Abra `server/.env` e confira se o hash está entre aspas simples:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Corrija se necessário e execute `make start`.

## Ainda com problemas?

Pergunte nas [Discussões](https://github.com/urlvet/urlvet/discussions). Conte o que você fez, o que esperava e o que aconteceu, e inclua as últimas linhas dos logs. **Antes, remova senhas e segredos.**

Se você acha que encontrou um problema de segurança, [relate-o em particular](security-policy.md).

<!-- translated from docs/troubleshooting.md 417c98eb36f5 -->
