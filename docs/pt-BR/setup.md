# Instalação

<!-- languages -->

[English](../setup.md) · [中文](../zh/setup.md) · [Español](../es/setup.md) · **Português (Brasil)** · [日本語](../ja/setup.md) · [Français](../fr/setup.md) · [Русский](../ru/setup.md) · [Deutsch](../de/setup.md) · [한국어](../ko/setup.md) · [Bahasa Indonesia](../id/setup.md) · [Türkçe](../tr/setup.md) · [Tiếng Việt](../vi/setup.md)

<!-- /languages -->

Esta página mostra como rodar sua própria cópia do url.vet no seu computador. Você não precisa saber programar: copie cada comando, cole no terminal e pressione Enter.

Leva cerca de 10 minutos, a maior parte esperando os downloads.

> **Só quer verificar um link?** Você não precisa de nada disto. Acesse [url.vet](https://url.vet).
>
> **Quer que outras pessoas usem sua cópia pela internet?** Siga a página [Implantação](deployment.md) em vez desta.

## Antes de começar

Você precisa de:

- **Um terminal**, a janela onde se digitam comandos. No Mac, abra o aplicativo chamado *Terminal*. No Linux, procure por *Terminal* ou *Console*.
- **Docker**, um programa gratuito que roda o url.vet e tudo de que ele precisa, para você não ter que instalar cada parte separadamente. Baixe o [Docker Desktop](https://docs.docker.com/get-started/get-docker/) e abra-o uma vez.
- **git**, **make** e **openssl**, três ferramentas pequenas. O Mac oferece a instalação na primeira vez que você usa uma delas. No Linux ou no WSL, execute `sudo apt install git make openssl`.
- **Cerca de 1 GB de memória livre.**

**No Windows**, você só precisa do Docker Desktop e do [git](https://git-scm.com/downloads/win). Siga [Como executar no Windows](#como-executar-no-windows) em vez dos passos abaixo.

Para conferir se o Docker está pronto, execute:

```bash
docker compose version
```

Deve aparecer um número de versão que começa com `v2` ou maior. Se aparecer um erro, abra o Docker Desktop e tente de novo.

## Como executar

### Passo 1: Baixe o url.vet

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

A primeira linha baixa o url.vet para uma pasta chamada `urlvet`. A segunda entra nessa pasta. Execute todos os outros comandos a partir dela.

### Passo 2: Crie seus arquivos de configuração

```bash
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

Os arquivos chamados `.env` guardam suas configurações e senhas. Estes comandos criam suas próprias cópias a partir dos exemplos. Se você pular este passo, os próximos vão falhar.

### Passo 3: Adicione dois segredos

O url.vet precisa de duas senhas longas e aleatórias. Você nunca vai precisar decorá-las nem digitá-las. Este comando gera uma:

```bash
openssl rand -hex 32
```

Ele mostra algo como `9f2c1e…`. Execute-o duas vezes, para ter duas senhas diferentes, e coloque-as aqui:

| Abra este arquivo | Encontre esta linha | O que ela protege |
|---|---|---|
| `server/.env` | `ADMIN_JWT_SECRET=` | O login na página de administração |
| `docker/prod/.env` | `CACHE_PASSWORD=` | O cache, onde o url.vet guarda os resultados recentes |

Cole cada uma logo depois do `=`, sem espaços:

```
ADMIN_JWT_SECRET=9f2c1e…
```

Você pode usar qualquer editor de texto. Para fazer isso no terminal, execute `nano server/.env`, faça a alteração, pressione `Ctrl+O` e `Enter` para salvar e `Ctrl+X` para fechar.

O arquivo `server/.env` também tem uma linha chamada `CACHE_PASSWORD=`. Deixe essa vazia. Você não precisa mudar mais nada.

### Passo 4: Inicie

```bash
make start
```

Na primeira vez, leva alguns minutos. Quando aparecer `Production started`, ele está rodando.

### Passo 5: Confira se funciona

Abra **[localhost:3000](http://localhost:3000)** no navegador e verifique um link. `localhost` significa "este computador", então só você consegue abrir esse endereço.

Se a página não abrir ou as verificações falharem, veja [Solução de problemas](troubleshooting.md).

## Como executar no Windows

Abra o Docker Desktop e espere até que ele esteja rodando. Depois, abra o **PowerShell** pelo menu Iniciar e execute estes comandos.

**1. Baixe o url.vet e crie seus arquivos de configuração:**

```powershell
git clone https://github.com/urlvet/urlvet.git
cd urlvet
copy server/.env.example server/.env
copy docker/prod/.env.sample docker/prod/.env
```

**2. Gere dois segredos.** Execute isto duas vezes. A cada vez, aparece uma senha longa e aleatória:

```powershell
docker run --rm alpine/openssl rand -hex 32
```

**3. Salve os segredos.** Abra cada arquivo no Bloco de Notas, cole um segredo logo depois do `=` e salve:

```powershell
notepad server/.env
notepad docker/prod/.env
```

No primeiro arquivo, a linha é `ADMIN_JWT_SECRET=`. No segundo, é `CACHE_PASSWORD=`.

**4. Inicie o url.vet.** Na primeira vez, leva alguns minutos:

```powershell
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
```

**5. Abra [localhost:3000](http://localhost:3000)** no navegador e verifique um link.

O Windows não tem o comando `make` que estas páginas usam. Use estes no lugar, a partir da pasta `urlvet`:

| Em vez de | Execute isto |
|---|---|
| `make start` | `docker compose -f docker/prod/docker-compose.prod.yml up -d --build` |
| `make up` | `docker compose -f docker/prod/docker-compose.prod.yml up -d` |
| `make down` | `docker compose -f docker/prod/docker-compose.prod.yml down` |
| `make logs` | `docker compose -f docker/prod/docker-compose.prod.yml logs -f` |

Se você pretende alterar o código, instale o [WSL](https://learn.microsoft.com/windows/wsl/install). Ele oferece um terminal Linux, onde todos os comandos destas páginas funcionam.

## Uso no dia a dia

| Para fazer isto | Execute isto |
|---|---|
| Parar o url.vet (seus dados são mantidos) | `make down` |
| Iniciar de novo | `make up` |
| Ver o que ele está fazendo | `make logs` (pressione `Ctrl+C` para sair) |
| Aplicar uma mudança em um arquivo de configuração | `make start` |
| Obter a versão mais recente | `git pull` e depois `make start` |

> **Cuidado com o `make clean`.** Ele apaga os dados do url.vet, inclusive os relatos que as pessoas enviaram a você. Também remove itens sem uso dos seus *outros* projetos no Docker. Para parar o url.vet, use `make down`.

### Ative a página de administração (opcional)

A página de administração mostra as verificações recentes e os relatos dos usuários. Para usá-la, [defina uma senha de administração](security.md#como-definir-a-senha) e depois abra [localhost:3000/admin](http://localhost:3000/admin).

---

## Para desenvolvedores

O restante desta página é para quem quer alterar o código do url.vet.

### Desenvolvimento

A versão de desenvolvimento se atualiza sozinha quando você edita o código. Ela tem seu próprio arquivo de configuração para a senha do cache:

```bash
cp docker/dev/.env.sample docker/dev/.env      # depois defina CACHE_PASSWORD nele
make dev-start
```

Ela também usa o `server/.env` do [Passo 2](#passo-2-crie-seus-arquivos-de-configuração), inclusive o `ADMIN_JWT_SECRET`.

| | Endereço |
|---|---|
| Site | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| Página de testes da API (Swagger) | http://localhost:8080/swagger/index.html |

A versão de desenvolvimento e a normal usam a mesma porta, 8080, então pare uma antes de iniciar a outra. Depois de alterar o `server/.env`, execute `make dev-restart`.

### Sem o Docker

Você precisa do [Go](https://go.dev/dl/) (na versão indicada em `server/go.mod`), do [Air](https://github.com/air-verse/air), do [Node.js](https://nodejs.org) 24 e do Redis ou Valkey rodando no seu computador.

O backend só lê o arquivo de configuração dentro do Docker. Fora do Docker, carregue antes as configurações no seu terminal.

Em um terminal, inicie o backend:

```bash
set -a; . server/.env; set +a
export CACHE_ADDR=localhost:6379
make local-run-backend
```

Em um segundo terminal, inicie o site:

```bash
cd web/website && npm install && cd ../..
make local-run-frontend
```

As prévias das páginas usam o Chrome ou Chromium do seu computador. Se o Redis ou Valkey não estiver rodando, as verificações continuam funcionando, mas os resultados não são guardados e não há limite de requisições.

### Todos os comandos

Execute `make help` para ver todos os comandos. Os principais:

| Comando | O que faz |
|---|---|
| `make start` / `make dev-start` | Constrói e inicia |
| `make up` / `make dev-up` | Inicia sem construir |
| `make down` / `make dev-down` | Para |
| `make logs` / `make dev-logs` | Mostra os logs |
| `make start-b` | Constrói e inicia tudo, menos o site |
| `make dev-restart` | Reinicia a versão de desenvolvimento |
| `make ps` | Lista os contêineres de desenvolvimento |
| `make sh-backend` | Abre um terminal dentro do backend de desenvolvimento |
| `make doctor` | Confere se o Docker e o Go estão instalados |
| `make ci` | Executa todas as checagens e testes. Veja [Testes](testing.md) |

### Sem o make

Se você não puder instalar o `make`, use estes comandos no lugar:

```bash
# Versão normal: iniciar, mostrar os logs, parar
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
docker compose -f docker/prod/docker-compose.prod.yml logs -f
docker compose -f docker/prod/docker-compose.prod.yml down

# Versão de desenvolvimento: iniciar, mostrar os logs, parar
docker compose -f docker/dev/docker-compose.dev.yml up -d --build
docker compose -f docker/dev/docker-compose.dev.yml logs -f
docker compose -f docker/dev/docker-compose.dev.yml down
```

### Extensão do Chrome

Veja o [guia da extensão](chrome-extension.md).

<!-- translated from docs/setup.md ca901f71b7a0 -->
