# Implantação

<!-- languages -->

[English](../deployment.md) · [中文](../zh/deployment.md) · [Español](../es/deployment.md) · **Português (Brasil)** · [日本語](../ja/deployment.md) · [Français](../fr/deployment.md) · [Русский](../ru/deployment.md) · [Deutsch](../de/deployment.md) · [한국어](../ko/deployment.md) · [Bahasa Indonesia](../id/deployment.md) · [Türkçe](../tr/deployment.md) · [Tiếng Việt](../vi/deployment.md)

<!-- /languages -->

Esta página mostra como colocar o url.vet em um servidor, para que outras pessoas possam usá-lo no seu próprio endereço na web, com uma conexão segura `https://`.

Leva cerca de uma hora. Você vai digitar comandos no servidor, mas pode copiar todos daqui. Se você só quer o url.vet no seu próprio computador, siga a página [Instalação](setup.md).

## Do que você precisa

- **Um servidor.** É um computador que fica sempre ligado, alugado de uma empresa como a DigitalOcean ou a Hetzner. Escolha um com Ubuntu 22.04 (ou Debian 12) ou mais recente e pelo menos 2 GB de memória.
- **Um nome de domínio**, como `yourdomain.com`.
- **Docker** no servidor, versão 24 ou mais recente. Siga as [instruções do Docker](https://docs.docker.com/engine/install/).
- **git**, **make** e **openssl**: `sudo apt install -y git make openssl`

### Aponte seu domínio para o servidor

Você precisa de dois endereços, um para o site e um para o backend, que faz as verificações:

| Endereço | Usado para |
|---|---|
| `yourdomain.com` | O site |
| `api.yourdomain.com` | O backend (a API) |

No lugar onde você gerencia seu domínio, abra as configurações de DNS e adicione um **registro A** para cada um, com o endereço IP do seu servidor como valor. Pode levar de alguns minutos a uma hora para funcionar.

Em toda esta página, troque `yourdomain.com` pelo seu próprio domínio.

---

## 1. Clone e configure

Conecte-se ao servidor com `ssh` e baixe o url.vet:

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

**Crie o arquivo de configuração do backend:**

```bash
cp server/.env.example server/.env
```

Abra-o com `nano server/.env` e altere estas cinco linhas. Deixe as outras como estão. Para salvar, pressione `Ctrl+O` e depois `Enter`. Para fechar, pressione `Ctrl+X`.

```env
ENV=PROD
CORS_ALLOWED_ORIGINS=https://yourdomain.com
ADMIN_PASSWORD_HASH='<hash da sua senha>'
ADMIN_JWT_SECRET=<um segredo aleatório>
LOG_DIR=data/logs
```

| Configuração | O que colocar |
|---|---|
| `ENV` | `PROD`, para um servidor de verdade |
| `CORS_ALLOWED_ORIGINS` | O endereço do seu site, com `https://` e sem `/` no final |
| `ADMIN_PASSWORD_HASH` | Uma versão embaralhada da sua senha de administração. Veja [como gerá-la](security.md#como-definir-a-senha) |
| `ADMIN_JWT_SECRET` | O resultado de `openssl rand -hex 32` |
| `LOG_DIR` | `data/logs`, para que seus logs sejam mantidos quando você atualizar |

**Crie uma senha para o cache.** Este comando gera uma senha aleatória e a salva:

```bash
echo "CACHE_PASSWORD=$(openssl rand -hex 32)" > docker/prod/.env
```

**Informe ao site onde está o backend:**

```bash
echo "PUBLIC_BASE_URL=https://api.yourdomain.com/api/v1" > web/website/.env
```

Não pule este passo. Sem ele, o site abre, mas todas as verificações falham.

**Adicione mais listas de ameaças (opcional).** O url.vet já usa a lista de links de phishing conhecidos do PhishTank. Você pode adicionar outras com chaves gratuitas. Veja [Listas de ameaças](configuration.md#listas-de-ameaças-também-em-serverenv) e confira as regras de cada uma sobre quem pode usá-la.

> **Mantenha seus segredos em sigilo.** Suas configurações são copiadas para dentro das imagens do Docker quando o url.vet é construído. Não envie a imagem do backend para um lugar público como o Docker Hub.

---

## 2. Inicie tudo

```bash
make start
```

Na primeira vez, leva alguns minutos. O comando inicia quatro partes, chamadas de contêineres: o site, o backend, o cache e um navegador Chrome que tira as prévias das páginas.

Confira se os quatro estão rodando:

```bash
docker compose -f docker/prod/docker-compose.prod.yml ps
```

Devem aparecer `urlvet-web`, `urlvet-backend`, `urlvet-valkey` e `urlvet-chrome`. Depois, confira se o backend responde:

```bash
curl http://localhost:8080/health
```

Deve aparecer `{"status":"ok"}`. Se não aparecer, veja [Solução de problemas](troubleshooting.md).

---

## 3. Proxy reverso (Caddy)

O url.vet já está rodando, mas só dentro do seu servidor. Um *proxy reverso* é a porta da frente: ele recebe os visitantes no seu endereço na web, estabelece a conexão segura `https://` e os encaminha para o url.vet.

Recomendamos o [Caddy](https://caddyserver.com), porque ele obtém e renova os certificados de segurança para você.

**Instale o Caddy** no próprio servidor, não no Docker:

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install caddy
```

**Informe seus dois endereços a ele.** Abra as configurações com `sudo nano /etc/caddy/Caddyfile`, apague o que houver lá e cole isto, usando seu próprio domínio:

```
yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080
}
```

**Carregue as novas configurações:**

```bash
sudo systemctl reload caddy
```

Agora abra `https://yourdomain.com` e verifique um link. A primeira visita pode demorar alguns segundos enquanto o Caddy obtém o certificado.

Em seguida, [configure o firewall](#5-firewall). Pule a próxima parte, a menos que você use a Cloudflare.

### Atrás da Cloudflare

Você só precisa disto se usa a Cloudflare com a nuvem laranja ativada.

**Por quê:** nesse caso, os visitantes chegam ao seu servidor pela Cloudflare, e o Caddy vê os endereços da Cloudflare em vez dos deles. O url.vet limita quantas requisições cada endereço pode fazer, então pessoas desconhecidas dividiriam um único limite e bloqueariam umas às outras. Estas configurações repassam o endereço real de cada visitante.

Use isto como seu Caddyfile inteiro. É preciso ter o Caddy 2.7 ou mais recente:

```
{
    servers {
        # Faixas da Cloudflare, de https://www.cloudflare.com/ips/ (raramente
        # mudam; confira essa página ao atualizar).
        trusted_proxies static 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32
        client_ip_headers CF-Connecting-IP
    }
}

yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080 {
        # {client_ip} é o CF-Connecting-IP nas requisições vindas da Cloudflare
        # e o endereço de quem se conecta em todas as outras, então uma
        # requisição enviada direto ao servidor não consegue alegar outro IP.
        header_up X-Forwarded-For {client_ip}
    }
}
```

Depois, execute `sudo systemctl reload caddy`. Você não precisa mudar nada no url.vet.

- **Não defina `TRUSTED_PLATFORM=cloudflare`** com esta configuração. Isso permitiria que qualquer pessoa que se conectasse direto ao seu servidor falsificasse o próprio endereço.
- A lista de endereços da Cloudflare raramente muda, mas compare-a com a [página deles](https://www.cloudflare.com/ips/) quando atualizar. Se você compilar o Caddy com o módulo [caddy-cloudflare-ip](https://github.com/WeidiDeng/caddy-cloudflare-ip), `trusted_proxies cloudflare` mantém a lista atualizada para você.

---

## 4. Alternativa com nginx

Pule esta parte se você usa o Caddy. Se já usa o nginx, use estas configurações:

```nginx
server {
    listen 80;
    server_name yourdomain.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

server {
    listen 443 ssl;
    server_name api.yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/api.yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        # Obrigatório: sem isto, o nginx repassa qualquer X-Forwarded-For que
        # o cliente tenha enviado, e o backend lê esse primeiro.
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

Obtenha os certificados com o [Certbot](https://certbot.eff.org), que é gratuito:

```bash
sudo certbot --nginx -d yourdomain.com -d api.yourdomain.com
```

**Se você usa a Cloudflare**, o nginx também precisa saber o endereço real de cada visitante. Use o [módulo realip](https://nginx.org/en/docs/http/ngx_http_realip_module.html) dele: adicione uma linha `set_real_ip_from` para cada [faixa da Cloudflare](https://www.cloudflare.com/ips/) e depois `real_ip_header CF-Connecting-IP;`.

---

## 5. Firewall

Um firewall decide quais *portas* do seu servidor ficam abertas para a internet. Os visitantes só precisam de duas: **80** e **443**. Você também precisa da **22** para se conectar ao servidor. Todo o resto deve ficar fechado.

**Use o firewall no painel de controle da sua empresa de hospedagem.** Permita o tráfego de entrada nas portas 22, 80 e 443 e bloqueie o resto. Deixe o tráfego de saída liberado, porque o url.vet precisa visitar os sites que verifica.

> **O firewall do próprio Linux (UFW) não basta aqui.** O Docker passa por fora dele, então as portas 8080 e 3000 continuam abertas mesmo que o UFW diga que estão fechadas.

Se sua empresa de hospedagem não oferece firewall, feche essas duas portas em `docker/prod/docker-compose.prod.yml`. Troque `"8080:8080"` por `"127.0.0.1:8080:8080"` e `"3000:80"` por `"127.0.0.1:3000:80"` e execute `make start`. O Caddy e o nginx continuam conseguindo acessá-las, porque estão no mesmo servidor. Se um `git pull` futuro reclamar desse arquivo, execute `git stash`, `git pull` e `git stash pop` para atualizar e manter sua alteração.

Você também pode usar o UFW para tudo o que está fora do Docker. Libere a porta 22 primeiro, ou você vai ficar trancado para fora:

```bash
sudo ufw allow 22/tcp    # sua própria conexão com o servidor
sudo ufw allow 80/tcp    # http
sudo ufw allow 443/tcp   # https
sudo ufw enable
```

**Se você usa `TRUSTED_PLATFORM`, garanta que só essa plataforma consiga acessar o backend, por exemplo com um firewall que só libere as faixas de IP dela.** A maioria das pessoas não usa essa configuração. Ela serve para quando um serviço como a Cloudflare se conecta direto ao backend, sem Caddy nem nginx no seu servidor. No caso da Cloudflare, libere as portas 80 e 443 só para os [endereços da Cloudflare](https://www.cloudflare.com/ips/). Caso contrário, qualquer pessoa que descobrir o endereço IP do seu servidor pode falsificar o dela e escapar do limite de requisições.

---

## 6. Atualizações

1. Leia o [registro de alterações](../../CHANGELOG.md) (em inglês) para ver as novidades.
2. Se o número do meio da versão mudar, como de `0.4` para `0.5`, [faça um backup](maintenance.md#backup-e-restauração) antes. Essas versões podem exigir que você mude alguma configuração.
3. Atualize:

```bash
git pull
make start
```

O site fica fora do ar por um breve momento enquanto reinicia.

Para atualizar só o backend:

```bash
docker compose -f docker/prod/docker-compose.prod.yml up -d --build backend
```

---

## 7. Monitoramento

Para ver o que o url.vet está fazendo agora, execute isto e pressione `Ctrl+C` para sair:

```bash
make logs
```

Se você usa o [Prometheus](https://prometheus.io) para criar gráficos dos seus servidores, ele pode ler os números do url.vet em `http://localhost:8080/metrics`. Esse endereço só funciona a partir do próprio servidor ou de uma rede privada; qualquer outra pessoa recebe uma página de "não encontrado". A [página Desempenho](performance.md#métricas-do-prometheus) lista os números.

## E agora?

- [Manutenção](maintenance.md): backups, logs e limpeza dos resultados guardados
- [Solução de problemas](troubleshooting.md): quando algo não funciona

<!-- translated from docs/deployment.md 9452ddd9fb4c -->
