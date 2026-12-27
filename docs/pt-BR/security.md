# Segurança

<!-- languages -->

[English](../security.md) · [中文](../zh/security.md) · [Español](../es/security.md) · **Português (Brasil)** · [日本語](../ja/security.md) · [Français](../fr/security.md) · [Русский](../ru/security.md) · [Deutsch](../de/security.md) · [한국어](../ko/security.md) · [Bahasa Indonesia](../id/security.md) · [Türkçe](../tr/security.md) · [Tiếng Việt](../vi/security.md)

<!-- /languages -->

Esta página trata de duas coisas: como definir a senha de administração e como o url.vet impede que links perigosos prejudiquem seu servidor.

Encontrou um problema de segurança? Por favor, [relate-o em particular](security-policy.md).

## Autenticação da administração

A página de administração (`/admin` no seu site) mostra as verificações recentes, os erros e os relatos dos usuários. Ela é protegida por uma única senha, que você escolhe.

O url.vet nunca guarda a senha em si. Ele guarda um *hash*: uma versão embaralhada que serve para conferir uma senha, mas não pode ser transformada de volta nela. Se alguém vir o hash, ainda não terá a sua senha.

### Como definir a senha

**Passo 1: Transforme sua senha em um hash**

Escolha uma senha longa; quatro ou mais palavras aleatórias funcionam bem. Depois, escolha uma destas duas formas. As duas geram o mesmo tipo de hash.

| | Boa para |
|---|---|
| [Opção A: um site](#opção-a-use-um-site) | A forma mais fácil. Sem comandos |
| [Opção B: o terminal](#opção-b-use-o-terminal) | A forma mais privada. Sua senha nunca sai do seu computador. Para Mac, Linux e WSL |

#### Opção A: use um site

> **Use uma senha nova, que você não use em nenhum outro lugar.** Você vai digitá-la em um site que não é administrado pelo url.vet. Para um servidor público, recomendamos a Opção B.

1. Abra [argon2.online](https://argon2.online).
2. Preencha o formulário:

   | Campo | O que preencher |
   |---|---|
   | Plain Text Input (texto puro) | Sua senha |
   | Salt (sal) | Cerca de 16 letras e números aleatórios. Você não precisa se lembrar deles |
   | Parallelism Factor (paralelismo) | `4` |
   | Memory Cost (custo de memória) | `65536` |
   | Iterations (iterações) | `3` |
   | Hash Length (tamanho do hash) | `32` |

3. Se puder escolher um tipo, escolha **Argon2id**.
4. Gere o hash e copie a **Encoded Form** (forma codificada). Ela precisa começar com `$argon2id$`. Se começar com `$argon2i$` ou `$argon2d$`, mude o tipo para Argon2id e tente de novo.

Agora vá para o Passo 2.

#### Opção B: use o terminal

Execute estes comandos, um de cada vez:

```bash
read -rs PW
```

Digite sua senha e pressione Enter. Nada aparece na tela enquanto você digita. Isso é normal.

```bash
printf %s "$PW" | docker run --rm -i alpine sh -c \
  'apk add -q argon2 && argon2 "$(head -c 16 /dev/urandom | base64)" -id -t 3 -m 16 -p 4 -l 32 -e'
```

Isto mostra o hash, uma linha longa que começa com `$argon2id$`. Copie a linha inteira. Depois, faça o terminal esquecer sua senha:

```bash
unset PW
```

**Passo 2: Salve o hash**

Abra `server/.env`, encontre `ADMIN_PASSWORD_HASH` e cole o hash entre as aspas simples:

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

Mantenha as aspas simples. Sem elas, parte do hash se perde e sua senha não vai funcionar.

**Passo 3: Confira se você tem um segredo de assinatura**

No mesmo arquivo, `ADMIN_JWT_SECRET` precisa ter um valor. Se você seguiu o [guia de instalação](setup.md#passo-3-adicione-dois-segredos), já tem. Se não, execute `openssl rand -hex 32` e cole o resultado depois do `=`.

O url.vet usa esse segredo para reconhecer você depois do login. Se você o mudar mais tarde, todos precisarão entrar de novo.

**Passo 4: Reinicie com as novas configurações**

```bash
make start
```

No Windows, use o [comando para Windows](setup.md#como-executar-no-windows). Na versão de desenvolvimento, use `make dev-restart`.

### Como entrar

Abra `/admin` no seu site e digite sua senha. Você continua conectado por 24 horas ou até fechar a aba.

Depois de 5 tentativas em um minuto, é preciso esperar até o minuto acabar. Isso atrasa quem tenta adivinhar sua senha, mas não impede, então uma senha longa continua sendo importante.

## Proteção contra SSRF

**O perigo.** O url.vet abre links enviados por desconhecidos. Alguém poderia enviar um link que aponta para *dentro* da sua rede, como a página de configurações do seu roteador, e tentar fazer o url.vet mostrar algo privado. Esse truque se chama *server-side request forgery* (falsificação de requisição do lado do servidor), ou SSRF.

**A proteção.** O url.vet só se conecta a endereços da internet pública. Há três camadas:

1. **Cada conexão é conferida.** Antes de se conectar a qualquer lugar, o backend consulta o endereço e recusa se ele for privado. Depois, ele se conecta exatamente ao endereço que conferiu, então o endereço não pode ser trocado no meio do caminho.
2. **O Chrome também é conferido.** As prévias das páginas são tiradas por um navegador Chrome de verdade, e uma página pode tentar carregar outros endereços depois de abrir. Todo o tráfego do Chrome passa por um filtro no backend que aplica a mesma regra.
3. **O Chrome fica isolado.** Ele roda em sua própria rede privada do Docker, sem nenhum jeito de alcançar a internet, o cache ou seus outros serviços, a não ser por esse filtro.

## Proteção do site

O site dá aos navegadores duas regras extras:

- **Outros sites não podem mostrar o url.vet dentro das próprias páginas.** Sem isso, alguém poderia esconder a página de administração embaixo de uma página própria e enganar você para que clicasse nela.
- **Só os scripts do próprio site podem ser executados.** Se alguém conseguisse infiltrar código em uma página, o navegador se recusaria a executá-lo.

## Para desenvolvedores

- A conferência é feita por `SafeDialContext`, em `server/internal/service/checks/safedial.go`. Todo código novo que se conecte a um endereço tirado de um link, ou da resposta de outro servidor, precisa usar `SafeDialContext` ou `NewSafeHTTPClient`.
- O filtro do Chrome está em `server/internal/service/screenshot/proxy.go`. Ele escolhe uma porta livre e só aceita conexões do Chrome.
- Se você mesmo roda o Chrome, inicie-o com `--force-webrtc-ip-handling-policy=disable_non_proxied_udp`, que impede um tipo de tráfego (WebRTC) de passar por fora do filtro.
- `CHROME_URL` precisa apontar diretamente para o Chrome, sem passar por NAT nem balanceador de carga, porque o Chrome precisa conseguir se conectar de volta ao backend. Se não conseguir, as prévias falham. Elas nunca recorrem a uma conexão sem filtro.
- Os cabeçalhos de segurança do site estão em `web/website/src/hooks.server.ts` e, para o Docker, em `docker/prod/Caddyfile`. Mantenha os dois iguais. A regra dos scripts (CSP) está em `web/website/vite.config.ts`. Se um dia o site precisar de um script de outro lugar, adicione o endereço dele ali.

<!-- translated from docs/security.md da409a38b55e -->
