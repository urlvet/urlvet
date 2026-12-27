<div align="center">

# url.vet

**link estranho? passa no url.vet**

**Site: [url.vet](https://url.vet)**


Não sabe se um link é seguro? Cole-o no url.vet. Ele visita a página por você, procura sinais de golpe e mostra uma pontuação, um veredito claro e uma imagem da página, com todos os motivos explicados em linguagem simples.

**Gratuito e de código aberto · Sem cadastro · Site, extensão do Chrome e API · Rode sua própria cópia com o Docker**

> Uma alternativa de código aberto ao VirusTotal, ao CheckPhish e ao URLScan.io que você mesmo pode rodar


[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Svelte](https://img.shields.io/badge/Svelte-5-orange?logo=svelte)](https://svelte.dev)
[![License](https://img.shields.io/badge/License-AGPL--3-blue.svg)](../../LICENSE)
[![GitHub stars](https://img.shields.io/github/stars/urlvet/urlvet?style=social)](https://github.com/urlvet/urlvet)
[![Last Commit](https://img.shields.io/github/last-commit/urlvet/urlvet)](https://github.com/urlvet/urlvet/commits/main)

<!-- languages -->

[English](../../README.md) · [中文](README.zh.md) · [Español](README.es.md) · **Português (Brasil)** · [日本語](README.ja.md) · [Français](README.fr.md) · [Русский](README.ru.md) · [Deutsch](README.de.md) · [한국어](README.ko.md) · [Bahasa Indonesia](README.id.md) · [Türkçe](README.tr.md) · [Tiếng Việt](README.vi.md)

<!-- /languages -->

[⚡ Comece agora](#comece-agora) · [⚙️ Como funciona](#como-funciona) · [🏛 As partes](#as-partes) · [📚 Documentação](#documentação) · [🤝 Como contribuir](#como-contribuir)

<sub>Também conhecido como URLvet · Antes chamado de SafeSurf</sub>

</div>

---

## Veja como funciona na prática

![Demonstração da detecção de phishing](../../assets/demo.gif)

Experimente em **[url.vet](https://url.vet)**. É gratuito e você não precisa de conta.


## Comece agora

**Só quer verificar um link?** Acesse [url.vet](https://url.vet). Não é preciso instalar nada.

**Quer rodar sua própria cópia?** Você precisa do [Docker](https://docs.docker.com/get-started/get-docker/), um programa gratuito que roda o url.vet e tudo de que ele precisa. Depois, abra um terminal e siga estes passos.

**1. Baixe o url.vet e crie seus arquivos de configuração:**

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

**2. Adicione dois segredos.** Execute `openssl rand -hex 32` duas vezes para gerar duas senhas aleatórias. Coloque uma depois de `ADMIN_JWT_SECRET=` no arquivo `server/.env` e a outra depois de `CACHE_PASSWORD=` no arquivo `docker/prod/.env`.

**3. Inicie.** Na primeira vez, leva alguns minutos:

```bash
make start
```

**4. Abra [localhost:3000](http://localhost:3000)** no navegador e verifique um link.

É sua primeira vez? O [guia de instalação](../pt-BR/setup.md) explica cada passo, inclusive no Windows. Se algo der errado, veja [Solução de problemas](../pt-BR/troubleshooting.md). Para que outras pessoas usem sua cópia pela internet, veja [Implantação](../pt-BR/deployment.md).


## O que você recebe

- **Uma resposta clara:** Seguro (*Safe*), Suspeito (*Suspicious*) ou Arriscado (*Risky*), com uma pontuação de 0 a 100
- **Os motivos:** tudo o que o url.vet encontrou, em linguagem simples
- **Uma imagem da página,** para você não precisar abri-la
- **Verificações na hora:** o url.vet olha a página como ela está agora, não só denúncias antigas
- **Privacidade:** sem conta, sem cookies, sem rastreadores


## Comparação com outras ferramentas

Cada uma destas ferramentas é boa em algo diferente:

| | url.vet | VirusTotal | Google Safe Browsing | urlscan.io |
|---|---|---|---|---|
| **Ideal para** | Descobrir se um link é seguro, e por quê | Ouvir a opinião de várias empresas de segurança | Receber avisos automáticos enquanto você navega | Estudar exatamente o que uma página faz |
| **Como decide** | Regras que qualquer pessoa pode ler, mais listas de ameaças | Mais de 70 scanners e listas de bloqueio | As listas do próprio Google | Suas próprias análises e pesquisas, incluindo IA |
| **O que você recebe** | Um veredito, com motivos em linguagem simples | O veredito de cada scanner e detalhes técnicos | O tipo de ameaça, se o link estiver na lista | Um relatório técnico detalhado |
| **Imagem da página** | ✅ | ❌ | ❌ | ✅ |
| **Privacidade das suas verificações** | Nunca são publicadas. Os resultados salvos são apagados após 24 horas | Os relatórios são compartilhados com a comunidade e os parceiros | Aplicativos podem verificar sem enviar ao Google o link completo | Depende da visibilidade que você escolher |
| **Proteção no navegador** | A extensão do Chrome avisa sobre páginas perigosas¹ | A extensão verifica links quando você pede | Integrada ao Chrome e a outros navegadores | Extensão para Chrome e Firefox |
| **Também verifica arquivos** | ❌ | ✅ | ❌ | ❌ |
| **Código aberto, e você pode rodar sua própria cópia** | ✅ | ❌ | ❌ | ❌ |

¹ Por enquanto, instalada [a partir deste repositório](../pt-BR/chrome-extension.md).

**Quando usar outra ferramenta:** escolha o VirusTotal para verificar um arquivo ou ver o que vários scanners acham, e o urlscan.io para investigar uma página a fundo. Seja qual for a escolha, mantenha ativada a proteção do seu navegador. Se um link for realmente importante, verifique em mais de uma.

<sub>Conferido em dezembro de 2026 na documentação de [VirusTotal](https://docs.virustotal.com/docs/how-it-works), [Safe Browsing](https://developers.google.com/safe-browsing/reference) e [urlscan.io](https://urlscan.io/about/). Algo errado ou desatualizado? [Conte para nós](https://github.com/urlvet/urlvet/issues).</sub>

## Para quem é

- **Qualquer pessoa** que recebeu um link estranho em uma mensagem ou e-mail
- **Quem se preocupa com a privacidade.** Nossos logs não guardam seu endereço IP nem os links completos que você verifica. O site verificado vê nosso servidor, nunca você
- **Desenvolvedores** que querem verificar links em seus próprios programas
- **Equipes de segurança e pesquisadores**


## Vetty

Vetty é o clipe de papel no canto do site. Ele mostra como tudo funciona e ajuda você a entender os resultados. Foi inspirado no Clippy, o clipe ajudante dos antigos programas de escritório.


## Use no seu próprio programa

O url.vet tem uma API, um jeito de outros programas verificarem links. Envie um link para ela:

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

Você recebe o veredito e os motivos, dentro de `result`. Este é um exemplo resumido:

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "good_reasons": ["Long-standing domain history (31 years 2 months)."],
      "neutral_reasons": ["No email server configured for this domain."],
      "bad_reasons": null
    }
  },
  "incomplete": false
}
```

Veja tudo o que ela devolve na [referência da API](../pt-BR/api.md).


## Como funciona

O url.vet faz 21 verificações ao mesmo tempo e procura 39 sinais, bons e ruins. Cada um soma confiança ou risco e, juntos, eles formam a pontuação:

| Pontuação | Veredito | O que significa |
|---|---|---|
| 65 a 100 | **Seguro** (*Safe*) | Nada preocupante foi encontrado, e há bons sinais |
| 30 a 64 | **Suspeito** (*Suspicious*) | Tenha cuidado. Algo está estranho, ou se sabe muito pouco |
| 0 a 29 | **Arriscado** (*Risky*) | Sinais de alerta fortes. Não digite nenhuma informação |

Um link sobre o qual o url.vet não sabe nada começa no meio, com 50. Links curtos, como `bit.ly/abc`, são seguidos primeiro, e a página de destino é que é verificada.

Veja o que ele analisa:

| Grupo | Exemplos |
|---|---|
| **O próprio link** | Números no lugar de um nome, letras que só parecem normais, palavras como `login` ou `verify` |
| **A conexão** | Se leva você para outros sites, conexões seguras |
| **Registros de endereço (DNS)** | Se o domínio está configurado corretamente |
| **Certificado de segurança** | Se é válido e pertence a este site |
| **O domínio** | A idade e a popularidade dele, e se o nome imita uma de mais de 500 marcas (`paypal-login.com`) |
| **A página** | Formulários que pedem senhas ou dados de cartão, um nome de marca que não combina com o endereço, partes ocultas, downloads de programas |
| **Listas de links perigosos conhecidos** | PhishTank e, se ativados, URLhaus, OpenPhish e Google |

Nenhuma IA decide o veredito. Cada ponto vem de uma regra que as pessoas podem ler, por isso o url.vet sempre consegue explicar o motivo. A [lista completa de verificações](../pt-BR/architecture.md#o-que-o-urlvet-verifica) explica os 39 sinais.

![Etapas de uma verificação do url.vet](../../assets/pt-BR/pipeline.png)


## O que ele não consegue fazer

- **Ele pode errar.** Um site novo e honesto pode parecer suspeito, e uma falsificação muito bem-feita pode parecer normal.
- **"Seguro" não é garantia.** Significa que o url.vet não encontrou nada preocupante. Se uma mensagem apressa você ou pede dinheiro ou senhas, tenha cuidado mesmo assim.


## As partes

O url.vet é formado por quatro programas que rodam juntos no Docker:

![Arquitetura do url.vet](../../assets/pt-BR/architecture.png)

| Parte | O que faz |
|---|---|
| **Site** (`urlvet-web`) | As páginas que você vê. Feito com SvelteKit |
| **Backend** (`urlvet-backend`) | Faz as verificações e calcula a pontuação. Escrito em Go |
| **Chrome** (`urlvet-chrome`) | Tira a imagem da página. Não tem acesso próprio à internet: tudo o que ele carrega passa por um filtro de segurança no backend |
| **Cache** (`urlvet-valkey`) | Guarda os resultados por 24 horas, para que verificar o mesmo link de novo seja instantâneo |

[Como o url.vet funciona](../pt-BR/architecture.md) traz mais detalhes.


## Documentação

| Eu quero… | Leia isto |
|---|---|
| Rodar no meu próprio computador | [Instalação](../pt-BR/setup.md) |
| Colocar em um servidor para outras pessoas | [Implantação](../pt-BR/deployment.md) |
| Resolver um problema | [Solução de problemas](../pt-BR/troubleshooting.md) |
| Mudar uma configuração | [Configuração](../pt-BR/configuration.md) |
| Definir a senha de administração | [Segurança](../pt-BR/security.md) |
| Fazer backups, ler logs | [Manutenção](../pt-BR/maintenance.md) |
| Entender como ele decide | [Como funciona](../pt-BR/architecture.md) |
| Procurar o significado de uma palavra | [Glossário](../pt-BR/glossary.md) |
| Usar no meu programa | [Referência da API](../pt-BR/api.md) |
| Adicionar ao Chrome | [Extensão do Chrome](../pt-BR/chrome-extension.md) |
| Saber a velocidade dele, ou os motivos por trás das escolhas | [Desempenho](../pt-BR/performance.md) · [Decisões de projeto](../pt-BR/design-decisions.md) |
| Executar os testes | [Testes](../pt-BR/testing.md) |

Experimente a API no navegador: [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html)


## Citação

Se você usar este projeto em trabalhos acadêmicos ou de pesquisa, por favor, cite-o. Veja [CITATION.cff](../../CITATION.cff).

## Licença

Copyright (C) 2021–2026 Abhishek K P

Você pode escolher entre duas licenças:

- **Gratuita:** a [GNU Affero General Public License v3.0](../../LICENSE) (AGPL-3.0). Você pode usar, modificar e hospedar o url.vet de graça. Se oferecer uma versão modificada a outras pessoas pela internet, precisa compartilhar o código-fonte dela com elas.
- **Comercial:** uma [licença](../../COMMERCIAL.md) paga para empresas que não podem compartilhar suas modificações.

Veja a [explicação das licenças](../pt-BR/licensing.md) em português.


## Como contribuir

- Encontrou um erro? → [Abra uma issue](https://github.com/urlvet/urlvet/issues)
- Tem uma pergunta ou ideia? → [Comece uma discussão](https://github.com/urlvet/urlvet/discussions)
- Quer ajudar? → [Guia de contribuição](../pt-BR/contributing.md). Você não precisa saber programar

Se este projeto foi útil para você, considere dar uma estrela a ele.

<!-- translated from README.md 1b8341de958e -->
