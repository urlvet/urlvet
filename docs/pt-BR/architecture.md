# Como o url.vet funciona

<!-- languages -->

[English](../architecture.md) · [中文](../zh/architecture.md) · [Español](../es/architecture.md) · **Português (Brasil)** · [日本語](../ja/architecture.md) · [Français](../fr/architecture.md) · [Русский](../ru/architecture.md) · [Deutsch](../de/architecture.md) · [한국어](../ko/architecture.md) · [Bahasa Indonesia](../id/architecture.md) · [Türkçe](../tr/architecture.md) · [Tiếng Việt](../vi/architecture.md)

<!-- /languages -->

Esta página explica o que acontece quando você verifica um link, o que o url.vet procura e como ele chega a um veredito. A primeira metade é para todo mundo. A parte [Para desenvolvedores](#para-desenvolvedores) trata do código.

Se você encontrar uma palavra que não conhece, procure no [glossário](glossary.md).

## A versão curta

Você dá um link ao url.vet. Ele visita a página por você, faz 21 verificações ao mesmo tempo e soma o que encontra. Depois, ele mostra:

- uma **pontuação** de 0 a 100, em que quanto maior, mais seguro
- um **veredito**: Seguro (*Safe*), Suspeito (*Suspicious*) ou Arriscado (*Risky*)
- os **motivos**, em linguagem simples

Não há inteligência artificial tomando a decisão. Cada ponto vem de uma regra que as pessoas podem ler.

## As partes

![Arquitetura do url.vet](../../assets/pt-BR/architecture.png)

O url.vet é formado por quatro partes. Cada uma roda em seu próprio *contêiner*, uma caixa fechada que mantém os programas separados:

| Parte | Nome no Docker | O que faz |
|---|---|---|
| Site | `urlvet-web` | As páginas que você vê no navegador |
| Backend | `urlvet-backend` | O cérebro. Faz as verificações e calcula a pontuação |
| Chrome | `urlvet-chrome` | Um navegador sem janela. Tira a imagem da página que você vê ao lado do resultado |
| Cache | `urlvet-valkey` | Uma memória de curto prazo. Guarda os resultados por 24 horas, para que verificar o mesmo link de novo seja instantâneo |

Seu navegador carrega o site, e o site então conversa com o backend. A [extensão do Chrome](chrome-extension.md) e outros programas também podem conversar com o backend.

**Só o backend consegue acessar a internet.** O Chrome abre páginas que podem ser perigosas, por isso fica isolado: tudo o que ele carrega passa por um filtro no backend. Veja [Segurança](security.md#proteção-contra-ssrf).

Para fazer as verificações, o backend entra em contato com:

- o site que você está verificando
- servidores DNS, que transformam nomes como `example.com` em endereços
- registros de domínios (RDAP e WHOIS), que dizem quando um domínio foi registrado
- listas de links perigosos conhecidos. Elas são baixadas com antecedência, então os donos não ficam sabendo quais links você verifica
- o Google, só se quem administra o servidor tiver ativado isso. [O que o Google vê](configuration.md#listas-de-ameaças-também-em-serverenv) depende do serviço

## O que acontece quando você verifica um link

![Etapas de uma verificação do url.vet](../../assets/pt-BR/pipeline.png)

1. **Arrumar o link.** Se você digitou `example.com`, ele vira `https://example.com`.
2. **Olhar no cache.** Se alguém verificou esse link nas últimas 24 horas, você recebe aquele resultado na hora.
3. **Seguir links curtos.** Um link como `bit.ly/abc` não diz nada sobre para onde vai. O url.vet o segue, por até 10 etapas, e verifica a página no final. Se não conseguir encontrar o final, o veredito não pode ser melhor que Suspeito.
4. **Fazer 21 verificações ao mesmo tempo.** Elas têm 15 segundos. Se uma for lenta demais, o resultado diz qual está faltando.
5. **Remover alarmes falsos.** Algumas coisas parecem estranhas, mas são normais em sites conhecidos.
6. **Calcular a pontuação e o veredito.**
7. **Seguir o link se ele levar a outro lugar.** Alguns links mandam você para um site diferente. O que importa é onde você vai parar, então o url.vet verifica essa página também. Um site famoso no começo não faz uma página ruim no final parecer segura.
8. **Guardar o resultado** por 24 horas, a menos que uma verificação importante tenha falhado.
9. **Mostrar o resultado.** A imagem da página é feita separadamente e pode aparecer um pouco depois.

## Como a pontuação funciona

Cada verificação pode somar **pontos de confiança** (bons sinais) ou **pontos de risco** (sinais de alerta). Cada total vai de 0 a 100.

### Fórmula da pontuação

```
pontuação = 50 + (confiança − risco) ÷ 2
```

Um link sobre o qual o url.vet não sabe nada recebe 50, bem no meio. Bons sinais empurram a pontuação para cima, e sinais de alerta a empurram para baixo.

| Pontuação | Veredito | O que significa |
|---|---|---|
| 65 a 100 | **Seguro** (*Safe*) | Nada preocupante foi encontrado, e há bons sinais |
| 30 a 64 | **Suspeito** (*Suspicious*) | Tenha cuidado. Algo está estranho, ou se sabe muito pouco |
| 0 a 29 | **Arriscado** (*Risky*) | Sinais de alerta fortes. Não digite nenhuma informação |

**Um exemplo.** Um site tem 80 pontos de confiança e 10 pontos de risco. A pontuação dele é 50 + (80 − 10) ÷ 2 = 85, então ele é Seguro.

**Duas coisas nunca podem ser consideradas Seguras**, por mais confiável que o site seja:

- **o download de um programa em um site onde qualquer pessoa pode enviar arquivos**, como o GitHub ou o Google Drive. O site é confiável, mas quem enviou o arquivo pode não ser
- **um link curto que não pode ser seguido**, porque ninguém sabe para onde ele vai

A pontuação delas para em 64.

## O que o url.vet verifica

As 21 verificações procuram 39 sinais, em sete grupos.

**O próprio link** (8 sinais). Estes não precisam de conexão com a internet.

1. Usa só um número (um endereço IP) no lugar de um nome
2. Usa *punycode*, uma forma de escrever letras estrangeiras que pode esconder um nome falso
3. É um link curto. Nesse caso, a página de destino é que é verificada
4. É muito longo, com mais de 150 caracteres
5. Tem muitas partes, com mais de 6 níveis de pastas
6. Contém palavras comuns em links de phishing, como `login`, `verify`, `secure` ou `update`
7. Tem partes demais antes do nome do domínio, como em `login.bank.secure.example.com`
8. Tem letras estrangeiras que parecem letras normais, como um `а` russo em `аpple.com`

Os sinais 4 e 5 não pesam contra sites conhecidos.

**A conexão** (4 sinais)

9. Passa por muitos endereços antes de chegar
10. Termina em um site diferente. Isto não conta quando um site conhecido leva você a outro site conhecido ou a um site dele mesmo
11. O site exige conexões seguras (HSTS)
12. A página carrega corretamente ou mostra um erro

**Os registros de endereço do domínio, DNS** (3 sinais)

13. O domínio tem servidores de nomes que funcionam
14. Ele pode receber e-mail
15. O nome leva a um endereço real

**O certificado de segurança** (2 sinais). É o que está por trás do cadeado no navegador.

16. Existe um, e ele foi feito para este site
17. Ele é válido, não venceu, vem de um emissor conhecido e está registrado publicamente

**O histórico e o nome do domínio** (6 sinais)

18. A popularidade do site, segundo uma lista com o milhão de sites mais visitados. Não estar na lista só pesa contra um site se ele for novo ou tiver idade desconhecida
19. A terminação, como `.gov` (confiável) ou uma que golpistas usam muito. A hospedagem gratuita também conta aqui: uma página como `someone.github.io` é julgada por si mesma, não pela reputação do GitHub
20. A idade do domínio. Menos de 90 dias é um sinal de alerta, porque sites de phishing costumam ser novíssimos. Mais de um ano é um bom sinal, e ainda melhor depois de 3 e 5 anos. Alguns países não publicam essa informação e, nesse caso, ela não conta nem a favor nem contra
21. Se os registros de endereço têm assinatura digital (DNSSEC)
22. Se o nome parece uma sequência de letras aleatórias criada por um computador
23. Se o nome imita um conhecido: um erro de digitação do nome de um dos 5.000 sites mais visitados (`paypa1.com`), ou uma de mais de 500 marcas com palavras extras (`paypal-login.com`)

**A página** (12 sinais)

24. Pede que você faça login, em um site novo ou desconhecido
25. Pede dados de cartão
26. Pede informações pessoais
27. Tem um quadro oculto, que pode ser usado para roubar cliques ou senhas
28. Tem imagens de rastreamento invisíveis
29. O título cita uma marca que não é dona do domínio. O url.vet conhece mais de 500 marcas, de bancos a empresas de entrega
30. Um formulário envia o que você digita para outro site
31. Pede uma senha sem usar uma conexão segura
32. Um script manda você para outro site
33. A empresa de hospedagem trocou a página por um aviso
34. A página fica em uma das pastas internas do WordPress, onde criminosos escondem páginas em sites invadidos
35. Baixa um programa (`.exe`, `.msi`, `.apk`, `.dmg` e assim por diante)

**Listas de links perigosos conhecidos** (4 sinais)

36. Este link exato já foi denunciado. A lista do PhishTank é sempre usada; o URLhaus e o OpenPhish podem ser ativados
37. Outras páginas do mesmo site já foram denunciadas. Isto só conta quando uma única pessoa controla o site inteiro
38. O Google Safe Browsing ou o Web Risk alerta sobre ele, se ativados
39. O PhishTank o reconhece quando consultado diretamente. Isto só acontece enquanto a lista dele não foi carregada

---

## Para desenvolvedores

### Onde está o código

```
server/                     o backend, em Go
├── cmd/urlvet/             onde o programa começa
├── internal/
│   ├── analyzer/           faz as verificações e pontua o resultado
│   │   ├── analyze.go      a ordem das etapas, links curtos, o cache
│   │   ├── runner.go       faz as verificações ao mesmo tempo, com limite de tempo
│   │   ├── tasks.go        as 21 verificações
│   │   ├── exceptions.go   alarmes falsos conhecidos, removidos antes da pontuação
│   │   ├── redirects.go    quais destinos seguir
│   │   └── result.go       pontos, veredito e motivos
│   ├── handler/            os endereços web (endpoints) e o que eles devolvem
│   │   ├── router.go       a lista de todos os endpoints
│   │   └── middleware/     limite de requisições, login de administração, métricas, log de requisições
│   ├── service/
│   │   ├── checks/         o código por trás de cada verificação, e conexões seguras
│   │   ├── screenshot/     prévias das páginas, e o filtro do Chrome
│   │   ├── cache/          conversa com o Valkey
│   │   ├── threatfeeds/    listas de links perigosos, e os serviços do Google
│   │   ├── typosquat/      nomes parecidos com os de outros sites
│   │   ├── domaininfo/     idade e registro do domínio
│   │   └── rank/           popularidade
│   ├── constants/          marcas, serviços de links curtos, empresas de hospedagem, tempos do cache
│   ├── logger/             logs, sem links nem endereços IP
│   └── admintoken/         tokens de login da administração
web/
├── website/                o site, em SvelteKit
└── chrome-extension/       a extensão do Chrome
docker/
├── dev/                    versão de desenvolvimento
└── prod/                   versão normal
docs/                       estas páginas, com uma pasta para cada outro idioma
```

### Como uma verificação é executada

- `GET /api/v1/analyze?url=…` vai para `handler/analyze.go`, que chama `analyzer.Analyze`.
- Cada verificação é uma *tarefa* (task) que roda em sua própria goroutine. As tarefas compartilham um `Input` somente leitura e escrevem em um `Output` protegido por uma trava. Se uma falhar, as outras continuam.
- A verificação inteira tem 15 segundos. Um destino seguido tem seus próprios 12 segundos, e no máximo dois são seguidos.
- Quando um destino é seguido, a confiança vem só de onde o link termina. O risco vem também do próprio link e das paradas no caminho. O relatório mostra isso em `redirected_from` e `origin`.
- `applyExceptions` é executado antes de `GenerateResult`, que dá os pontos e escreve os motivos.
- Um resultado não é guardado no cache se falhou uma verificação que poderia mudar o veredito.

### As duas versões

| | Desenvolvimento | Normal (produção) |
|---|---|---|
| Inicie com | `make dev-start` | `make start` |
| Backend | É reconstruído quando você edita o código | Um programa já compilado, no Alpine Linux |
| Site | Vite, na porta 5173 | Arquivos prontos servidos pelo Caddy, na porta 3000 |
| Porta 6379 do cache | Aberta para o seu próprio computador | Fechada |

O Docker usa duas redes. `urlvet-net` conecta o site, o backend e o cache. `urlvet-chrome-net` conecta só o Chrome e o backend, e não tem acesso à internet.

Para rodar qualquer uma das versões, veja [Instalação](setup.md). Para saber os motivos dessas escolhas, veja [Decisões de projeto](design-decisions.md).

<!-- translated from docs/architecture.md cf31c081ad68 -->
