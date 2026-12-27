# Decisões de projeto

<!-- languages -->

[English](../design-decisions.md) · [中文](../zh/design-decisions.md) · [Español](../es/design-decisions.md) · **Português (Brasil)** · [日本語](../ja/design-decisions.md) · [Français](../fr/design-decisions.md) · [Русский](../ru/design-decisions.md) · [Deutsch](../de/design-decisions.md) · [한국어](../ko/design-decisions.md) · [Bahasa Indonesia](../id/design-decisions.md) · [Türkçe](../tr/design-decisions.md) · [Tiếng Việt](../vi/design-decisions.md)

<!-- /languages -->

Esta página explica por que o url.vet funciona do jeito que funciona. Cada parte diz o que escolhemos, por quê e o que isso nos custa.

## Como ele julga os links

### Sem inteligência artificial

**O quê:** o url.vet usa regras escritas por pessoas. Nenhuma IA nem modelo de aprendizado de máquina decide o veredito.

**Por quê:** queremos que cada veredito venha com motivos que você possa entender e conferir. Um modelo de IA talvez pegasse mais golpes, mas muitas vezes não consegue dizer *por que* marcou um link, e aí você teria que simplesmente acreditar nele.

**O custo:** páginas de phishing muito bem-feitas, que parecem certas em tudo, podem passar. Se um dia adicionarmos aprendizado de máquina, ele será mais um sinal entre os outros, não um substituto para eles.

### Links curtos: verificar aonde eles levam

**O quê:** no caso de um link curto, como `bit.ly/abc`, o url.vet encontra a página real e verifica essa página. Se não conseguir encontrá-la, o veredito não pode ser melhor que Suspeito (*Suspicious*).

**Por quê:** um link curto não diz nada sobre o destino. E, como o próprio bit.ly é um site popular e confiável, todo link curto pareceria seguro se julgássemos só o bit.ly.

### Redirecionamentos: julgar a página em que você vai parar

**O quê:** alguns links abrem um site e depois mandam você para outro. O url.vet só aproveita os bons sinais da *última* página, mas considera os sinais de alerta de todas as etapas.

**Por quê:** é na última página que você digita sua senha, então é ela que precisa merecer sua confiança. Um link que começa em google.com pode terminar em qualquer lugar. Mas, se o próprio link era enganoso, uma página limpa no final não o desculpa.

**Detalhes:**

- Passar de um lugar para outro dentro do mesmo site ou empresa, como de zoom.us para zoom.com, não conta como sair.
- Se o link está em uma lista de links perigosos conhecidos, ele é Arriscado (*Risky*), termine onde terminar.
- Quando um site *desconhecido* manda o url.vet para um site *famoso*, o url.vet não confia nisso. Golpistas fazem isso de propósito: mandam os verificadores para google.com e as pessoas de verdade para a página falsa. O salto pesa contra o link.
- Quando um site desconhecido leva a outro, o url.vet o segue, e a parada extra conta como sinal de alerta.

### Algumas coisas não podem ser chamadas de Seguras

**O quê:** duas descobertas travam a pontuação em 64 (Suspeito) em vez de tirar pontos: o download de um programa em um site onde qualquer pessoa pode enviar arquivos e um link curto que não pode ser seguido.

**Por quê:** o GitHub é um site confiável, mas um programa no GitHub só é tão confiável quanto o desconhecido que o enviou. O bom nome do GitHub traz tantos pontos que tirar alguns não mudaria nada. Um limite diz o que realmente queremos dizer: não podemos prometer que isto é Seguro (*Safe*).

### Hospedagem gratuita: julgar cada site por si mesmo

**O quê:** um site como `something.weebly.com` não ganha crédito pela idade nem pela popularidade do Weebly.

**Por quê:** qualquer pessoa pode criar um em minutos. Antes desta regra, `xfinitylogin.weebly.com`, uma página de login falsa, era classificada como Segura porque o Weebly é antigo e popular.

### Nomes de marcas: rigorosos e flexíveis

**O quê:** algumas expressões, como "PayPal", contam onde quer que apareçam no título de uma página. Outras, como "Santander" ou "Amazon", só contam se a página pedir login ou pagamento, ou se estiver em hospedagem gratuita.

**Por quê:** "Facebook" acima de um formulário de login em um site desconhecido é um forte sinal de phishing. Mas Santander também é uma cidade, e Amazon também é o nome em inglês da Amazônia. Separar os nomes permite pegar falsificações sem acusar blogs de viagem. Sites conhecidos podem citar qualquer marca, a menos que sejam lugares onde qualquer pessoa pode publicar.

## Privacidade

### As listas de ameaças são baixadas

**O quê:** o url.vet baixa listas de links perigosos conhecidos e pesquisa em sua própria cópia, em vez de perguntar ao dono da lista sobre cada link.

**Por quê:** é instantâneo, sempre funciona, e ninguém fica sabendo quais links você verifica. Quando perguntávamos ao PhishTank sobre cada link, ele recusava cerca de três em cada quatro requisições por serem frequentes demais.

**O custo:** nossa cópia pode estar até 6 horas desatualizada e não inclui denúncias que o PhishTank ainda não confirmou.

Só as listas cujas regras permitem isso já vêm ativadas. Veja [quem pode usar cada lista](configuration.md#listas-de-ameaças-também-em-serverenv).

### O Google Safe Browsing não recebe seu link

**O quê:** o url.vet envia ao Google só os primeiros caracteres de uma versão embaralhada do link. O Google devolve tudo o que começa do mesmo jeito, e o próprio url.vet encontra a correspondência.

**Por quê:** nossa página de privacidade promete dizer para onde seus links vão. Desse jeito, o Google não consegue saber qual você verificou. Deu mais trabalho para construir do que enviar o link, mas vale a pena.

### Os logs deixam coisas de fora

**O quê:** os logs do url.vet contêm só o nome do site, não o link completo, e nenhum endereço IP.

**Por quê:** links completos podem conter informações privadas, como um código para redefinir uma senha.

---

## Para desenvolvedores

### Go no backend

A maior parte de uma verificação é esperar por outros servidores. O Go facilita esperar por muitos ao mesmo tempo e seguir em frente se uma verificação falhar. O resultado é um único programa pequeno, sem mais nada para instalar.

### As 21 verificações começam juntas

A verificação mais lenta decide o tempo total, seja qual for a ordem. Fazer primeiro as rápidas e pular outras tornaria o código mais difícil de acompanhar e economizaria pouco.

O custo é que cada análise faz todo o trabalho, mesmo quando uma verificação inicial já resolveu a questão. As prévias das páginas são a exceção: são uma requisição separada, feita só quando alguém quer uma.

### Uma requisição para três verificações

Os redirecionamentos, o HSTS e o status da página vêm todos da mesma resposta, então `httpCombinedTask` a busca uma única vez. O HSTS é lido na resposta do próprio site verificado, não na da última parada, porque um download do github.com termina em um servidor de armazenamento que não o envia.

### Valkey em vez de um banco de dados

O url.vet só precisa consultar "este link → este resultado" rapidamente e esquecer isso depois de um dia. Um cache faz exatamente isso. O custo é que não há um histórico de longo prazo das verificações. Isso exigiria um banco de dados, que está na nossa lista de ideias.

### SvelteKit no site

O mesmo código pode ser construído de duas formas. Quando você o hospeda por conta própria, ele é uma pasta de arquivos prontos que o Caddy serve, sem nada a mais para rodar ou atualizar. No url.vet, ele roda em um servidor, o que permite que links compartilhados mostrem uma imagem de prévia.

De um jeito ou de outro, o navegador do visitante conversa diretamente com o backend. É por isso que o backend precisa autorizar o endereço do site (`CORS_ALLOWED_ORIGINS`).

### Nosso próprio Chrome para as prévias das páginas

Nós mesmos rodamos o Chrome e o controlamos com uma biblioteca chamada chromedp, em vez de pagar por um serviço de capturas de tela. Não custa nada por imagem, e nenhuma outra empresa fica sabendo quais páginas são verificadas. O custo é de cerca de 300 MB de memória ou mais.

### Gin na API

O Gin é uma biblioteca Go muito usada que cuida dos endereços web e das etapas em comum, como os limites de requisições. Sem ele, teríamos que escrever tudo isso.

### slog nos logs

O `slog` faz parte do Go, então não acrescenta nada para instalar. Todos os logs passam por `internal/logger`, que remove os detalhes privados em um só lugar. Os logs são texto colorido em desenvolvimento e JSON nos outros casos.

### A licença AGPL-3.0

Qualquer pessoa pode usar e modificar o url.vet de graça. Se uma empresa oferece uma versão modificada como serviço, precisa compartilhar suas modificações, para que as melhorias continuem disponíveis para todos. Empresas que não podem fazer isso podem comprar uma [licença comercial](licensing.md#licença-comercial).

<!-- translated from docs/design-decisions.md ebf5f0608ac1 -->
