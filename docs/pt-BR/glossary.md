# Glossário

<!-- languages -->

[English](../glossary.md) · [中文](../zh/glossary.md) · [Español](../es/glossary.md) · **Português (Brasil)** · [日本語](../ja/glossary.md) · [Français](../fr/glossary.md) · [Русский](../ru/glossary.md) · [Deutsch](../de/glossary.md) · [한국어](../ko/glossary.md) · [Bahasa Indonesia](../id/glossary.md) · [Türkçe](../tr/glossary.md) · [Tiếng Việt](../vi/glossary.md)

<!-- /languages -->

Explicações curtas e simples das palavras usadas no url.vet e em sua documentação, de A a Z. O termo em inglês aparece entre parênteses quando é diferente.

## A

**AGPL-3.0**: a licença do url.vet. Você pode usar, modificar e compartilhar o url.vet de graça. Se oferecer uma versão modificada como serviço para outras pessoas, precisa compartilhar suas modificações com elas.

**Analisador (analyzer)**: a parte do url.vet que faz todas as verificações de um link e reúne os resultados.

**API**: um jeito de um programa usar outro. O site do url.vet usa a API do url.vet para verificar links, e seus próprios programas também podem. Veja a [referência da API](api.md).

**Ataque homógrafo (homograph attack)**: usar letras de aparência igual para falsificar um nome. Em `аpple.com`, a primeira letra é um `а` russo, então é um site diferente.

## B

**Backend**: a parte do url.vet que roda no servidor e faz o trabalho. Você não a vê diretamente.

## C

**Cache**: uma memória de curto prazo. O url.vet guarda os resultados prontos por 24 horas, para que verificar o mesmo link de novo seja instantâneo. Um *acerto de cache* (cache hit) significa que o resultado já estava lá. Uma *falta no cache* (cache miss) significa que o url.vet precisa verificar o link.

**Caddy**: um programa que recebe os visitantes de um site e oferece a eles uma conexão segura `https://`.

**Certificado (certificado TLS ou SSL)**: a carteira de identidade digital de um site. É ele que torna possível o cadeado no navegador. Ter um não prova que um site é honesto, porque golpistas também conseguem obter um.

**Certificate Transparency (registro CT)**: um registro público de todos os certificados. Um certificado que não está nele é um pouco incomum.

**Chrome sem janela (headless Chrome)**: um navegador Chrome que não mostra nenhuma janela. O url.vet o usa para tirar uma imagem da página, para você não precisar abri-la.

**Combo-squatting**: acrescentar palavras ao nome de uma marca para fazer um domínio falso parecer verdadeiro, como `paypal-login.com`. O url.vet procura mais de 500 nomes de marcas usados desse jeito.

**Contêiner (container)**: uma caixa fechada que contém um programa e tudo de que ele precisa. O url.vet roda em quatro deles. Veja *Docker*.

**CORS**: uma regra dos navegadores sobre quais sites podem usar uma API. Se o seu próprio site não estiver autorizado, as verificações dele falham. Veja [a configuração](configuration.md#geral).

## D

**DNS**: a lista telefônica da internet. Transforma um nome como `example.com` no número que os computadores usam.

**DNSSEC**: uma assinatura digital nos registros DNS que prova que ninguém os alterou. Ter uma é um bom sinal. Não ter não significa nada, já que a maioria dos sites honestos não tem.

**Docker**: um programa gratuito que roda outros programas em contêineres, para você não ter que instalar cada parte separadamente.

**Domínio (domain)**: o nome de um site, como `example.com`.

**Domínio registrável (registrable domain)**: a parte de um endereço que alguém registrou e possui. Em `mail.google.co.uk`, é `google.co.uk`. Desenvolvedores também a chamam de *eTLD+1*.

## E

**Encurtador de URL (URL shortener)**: um serviço que cria links curtos. O url.vet conhece mais de 2.000.

**Endereço IP (IP address)**: o número que identifica uma conexão na internet, como `93.184.216.34`. Sites honestos usam um nome, então um link só com um número é um sinal de alerta.

**Endpoint**: um endereço web de uma API que faz uma tarefa. `/api/v1/analyze` verifica um link.

**Entropia (entropy)**: o quanto um texto parece aleatório. `xq2k9f.net` parece mais aleatório que `sunflower.net`. Criminosos muitas vezes deixam um computador inventar os nomes de domínio.

**eTLD+1**: veja *Domínio registrável*.

## F

**Falso positivo (false positive)**: um alarme falso. Um site honesto que o url.vet marca como Suspeito ou Arriscado, muitas vezes por ser novo.

**Firewall**: um guarda que decide quais conexões podem chegar a um computador.

## G

**Goroutine**: uma pequena tarefa dentro de um programa escrito em Go. Muitas podem rodar ao mesmo tempo. O url.vet usa uma para cada uma das 21 verificações.

## H

**Hash**: uma versão embaralhada de um texto. O mesmo texto sempre gera o mesmo hash, mas não dá para transformar o hash de volta no texto. O url.vet guarda um hash da senha de administração em vez da senha.

**Hospedagem própria (self-hosting)**: rodar sua própria cópia de um serviço no seu computador ou servidor.

**HSTS**: um jeito de um site dizer aos navegadores que usem sempre uma conexão segura. Ter isso é um pequeno bom sinal.

## I

**Idade do domínio (domain age)**: há quanto tempo um domínio foi registrado. Sites de phishing costumam ter só alguns dias ou semanas. Menos de 90 dias é um sinal de alerta, e mais de um ano é um bom sinal.

**iframe**: uma página mostrada dentro de outra. Um iframe *oculto* pode ser usado para roubar cliques ou carregar algo nocivo sem você perceber.

## L

**Limite de requisições (rate limit)**: quantas requisições um visitante pode fazer em um certo tempo. No url.vet, são 20 por minuto.

**Link curto (short link)**: um endereço curto que leva você a um mais longo, como `bit.ly/abc`. Não dá para ver para onde ele vai, então o url.vet o segue e verifica a página real.

**Lista de ameaças (threat list, threat feed)**: uma lista de links já denunciados como perigosos.

**Localhost**: "este computador". `http://localhost:3000` abre um site que roda no computador que você está usando, e ninguém mais consegue abri-lo.

**Logs**: mensagens que um programa escreve enquanto roda. Ajudam você a descobrir o que deu errado.

**LRU (least recently used, "usado menos recentemente")**: uma regra para um cache cheio. O que está há mais tempo sem ser usado é removido primeiro.

## M

**Marca incompatível (brand mismatch)**: quando o título de uma página cita uma empresa, mas o domínio não pertence a ela. Por exemplo, uma página com o título "PayPal Login" em `my-shop-site.com`.

**Middleware**: código executado antes ou depois de cada requisição, por exemplo, para contar requisições ou conferir uma senha.

**Motivo (reason)**: uma frase no resultado que explica algo que o url.vet encontrou. Pode ser bom, ruim ou neutro.

## N

**Normalizar (normalize)**: arrumar um link para que o mesmo endereço seja sempre escrito do mesmo jeito. `Example.com` vira `https://example.com`.

## O

**OpenPhish**: uma lista de links de phishing. A versão gratuita serve só para pesquisa pessoal ou acadêmica, por isso fica desativada, a menos que você a ative.

## P

**Página de administração (admin page)**: uma página privada em `/admin` onde quem administra o url.vet pode ver as verificações recentes, os erros e os relatos. Precisa de senha.

**Phishing**: enganar pessoas para que entreguem senhas, números de cartão ou outras informações privadas, geralmente com um site falso.

**PhishTank**: uma lista pública de links de phishing denunciados e conferidos por voluntários. O url.vet a baixa a cada 6 horas.

**Plataforma de hospedagem (hosting platform)**: um serviço onde qualquer pessoa pode colocar um site, como GitHub Pages, Vercel ou Weebly. Cada site ali tem seu próprio nome, como `someone.github.io`. O url.vet o julga por si mesmo, não pelo bom nome da plataforma.

**Pontuação (score)**: um número de 0 a 100. Quanto maior, mais seguro. Veja [como ela é calculada](architecture.md#como-a-pontuação-funciona).

**Pontuação de confiança (trust score)**: o total de todos os bons sinais, de 0 a 100.

**Pontuação de risco (risk score)**: o total de todos os sinais de alerta, de 0 a 100.

**Porta (port)**: uma entrada numerada em um computador. Cada programa usa a sua. O site do url.vet usa a 3000 e o backend, a 8080.

**Posição no ranking (rank)**: a popularidade de um site, segundo a lista da Tranco com o milhão de sites mais visitados.

**Proxy**: um programa que fica entre os visitantes e um servidor e repassa as mensagens. Um *proxy reverso*, como o Caddy, é a porta da frente de um site.

**Punycode**: um jeito de escrever nomes com letras como `ü` usando só letras simples. `münchen.de` vira `xn--mnchen-3ya.de`. É útil, mas também pode esconder um nome falso.

## R

**RDAP**: o jeito moderno de consultar quando um domínio foi registrado e em qual empresa. Se um domínio não tem registro RDAP, o url.vet usa o *WHOIS*.

**Redirecionamento (redirect)**: quando um endereço manda você para outro. Uma *cadeia de redirecionamentos* é a lista de todas as paradas no caminho.

**Registro MX (MX record)**: diz onde um domínio recebe e-mail. Um domínio sem ele não pode receber nenhum, o que é um pouco incomum para uma empresa de verdade.

**Registro NS (NS record)**: diz quais servidores guardam os registros DNS de um domínio. Se faltar, o domínio está com defeito, vencido ou sem uso.

**Repositório (repository, repo)**: a pasta que guarda o código de um projeto e o histórico dele.

## S

**Safe Browsing**: a lista de sites perigosos do Google. O url.vet pode usá-la se você adicionar uma chave gratuita, só para uso não comercial. O Google recebe apenas um pedacinho embaralhado do link, não o link em si. Onde quer que a resposta dele seja mostrada, o Google exige o texto "Advisory provided by Google".

**Sinal (signal)**: uma coisa que o url.vet observa, como "este domínio tem 3 dias". São 39.

**SSRF (server-side request forgery)**: enganar um servidor para que ele abra endereços privados dentro da própria rede. [Como o url.vet evita isso](security.md#proteção-contra-ssrf).

**Subdomínio (subdomain)**: um nome na frente de um domínio. Em `mail.example.com`, é `mail`.

## T

**Tarefa (task)**: uma das 21 verificações, como é chamada no código.

**TLD (domínio de topo, top-level domain)**: a terminação de um domínio, como `.com` ou `.org`. Algumas, como `.gov`, só são dadas a certas organizações, por isso são confiáveis. Outras são baratas e populares entre golpistas.

**TLS**: a tecnologia que torna uma conexão privada. É o "s" de `https`.

**Token**: um passe temporário. Depois de entrar como administrador, você recebe um que dura 24 horas.

**Typosquatting**: registrar uma versão com erro de digitação de um nome famoso, como `paypa1.com`, e torcer para que ninguém perceba.

## U

**URL**: um endereço na web, como `https://example.com/page`. No dia a dia, um link.

**URL final (final URL)**: o endereço em que você vai parar depois de todos os redirecionamentos.

**URLhaus**: uma lista de links que espalham programas nocivos. A chave é gratuita para uso sem fins lucrativos.

## V

**Valkey**: o programa que o url.vet usa como cache. Funciona do mesmo jeito que o Redis.

**Variável de ambiente (environment variable)**: outro nome para uma configuração. O url.vet as lê de arquivos chamados `.env`. Veja [Configuração](configuration.md).

**Veredito (verdict)**: a resposta do url.vet sobre um link:

| Pontuação | Veredito |
|---|---|
| 65 a 100 | **Seguro** (*Safe*) |
| 30 a 64 | **Suspeito** (*Suspicious*) |
| 0 a 29 | **Arriscado** (*Risky*) |

**Volume**: uma área de armazenamento que o Docker administra. O conteúdo permanece quando um contêiner é substituído.

## W

**Web Risk**: a lista de sites perigosos do Google para empresas. Precisa de uma conta de faturamento. Diferente do Safe Browsing, aqui o Google recebe o link inteiro.

**WHOIS**: o jeito mais antigo de consultar quando um domínio foi registrado. Veja *RDAP*.

<!-- translated from docs/glossary.md b9f4b4cd9c8a -->
