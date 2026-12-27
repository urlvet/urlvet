# Como contribuir com o url.vet

<!-- languages -->

[English](../../.github/CONTRIBUTING.md) · [中文](../zh/contributing.md) · [Español](../es/contributing.md) · **Português (Brasil)** · [日本語](../ja/contributing.md) · [Français](../fr/contributing.md) · [Русский](../ru/contributing.md) · [Deutsch](../de/contributing.md) · [한국어](../ko/contributing.md) · [Bahasa Indonesia](../id/contributing.md) · [Türkçe](../tr/contributing.md) · [Tiếng Việt](../vi/contributing.md)

<!-- /languages -->

Obrigado por querer ajudar! Você não precisa saber programar.

## Formas de ajudar

| Você quer… | Faça isto |
|---|---|
| Avisar que um resultado está errado | Use o botão de relatar na página do resultado ou [abra uma issue](https://github.com/urlvet/urlvet/issues) com o link |
| Relatar um erro no programa | [Abra uma issue](#relate-um-erro) |
| Sugerir uma ideia ou fazer uma pergunta | [Comece uma discussão](https://github.com/urlvet/urlvet/discussions) |
| Traduzir a documentação | Siga o [guia de tradução](../translations.md) (em inglês) |
| Corrigir um erro na documentação ou na tradução | Abra a página no GitHub, clique no ícone de lápis e faça sua alteração. O GitHub guia você no resto |
| Alterar o código | [Siga os passos abaixo](#altere-o-código) |
| Relatar um problema de segurança | [Conte para nós em particular](security-policy.md). Por favor, não abra uma issue pública |

Todos os participantes seguem nosso [Código de Conduta](#código-de-conduta).

## Código de Conduta

Queremos que todos se sintam seguros e bem-vindos aqui, sem assédio, independentemente de idade, corpo, deficiência, etnia, raça, gênero, orientação sexual, nacionalidade, religião, escolaridade, situação econômica, aparência ou nível de experiência.

- **O que esperamos:** linguagem acolhedora e inclusiva, respeito a opiniões e experiências diferentes, abertura a críticas construtivas e foco no que é melhor para o projeto.
- **O que não aceitamos:** assédio, insultos ou piadas discriminatórias, divulgação de informações privadas de outras pessoas sem permissão, provocações ou perturbação deliberada, e atenção ou investidas sexuais indesejadas.

Se você presenciar ou sofrer um comportamento inaceitável, escreva para [hi@url.vet](mailto:hi@url.vet). Os relatos são confidenciais e tratados com discrição. Os mantenedores podem remover comentários, código ou contribuições que violem estas regras e banir quem cometer violações graves ou repetidas.

Este é um resumo do [Código de Conduta](../../.github/CODE_OF_CONDUCT.md) em inglês, adaptado do [Contributor Covenant](https://www.contributor-covenant.org/), versão 2.1.

## Relate um erro

1. [Pesquise nas issues](https://github.com/urlvet/urlvet/issues) para ver se alguém já o relatou.
2. Se não, abra uma nova e conte para nós:
   - o que você fez, passo a passo
   - o que você esperava e o que aconteceu no lugar
   - qual navegador e sistema operacional você usa
   - uma captura de tela ou a mensagem de erro, se tiver. Antes, remova senhas e outros dados privados

## Altere o código

### 1. Obtenha sua própria cópia

Clique em **Fork** no topo da [página do url.vet no GitHub](https://github.com/urlvet/urlvet). Depois, baixe seu fork e crie um branch, uma linha de trabalho separada para sua alteração:

```bash
git clone https://github.com/<seu-usuário>/urlvet.git
cd urlvet
git checkout -b my-change
```

### 2. Inicie a versão de desenvolvimento

Siga [Instalação: Desenvolvimento](setup.md#desenvolvimento). Ela se atualiza sozinha enquanto você edita.

Onde ficam as coisas:

| Pasta | O que há nela |
|---|---|
| `server/` | O backend, escrito em Go. É ele que faz as verificações |
| `web/website/` | O site, escrito em Svelte |
| `web/chrome-extension/` | A extensão do Chrome |
| `docker/` | Como tudo é empacotado e iniciado |
| `docs/` | A documentação, com uma pasta para cada outro idioma |

[Como o url.vet funciona](architecture.md) explica como as partes se encaixam.

### 3. Faça sua alteração

- Trate de um assunto só. Duas alterações pequenas são mais fáceis de revisar do que uma grande.
- Se você mudar o comportamento de algo, adicione um teste. Veja [Testes](testing.md).
- Se você mudar algo que os usuários percebem, atualize a documentação e acrescente uma linha curta ao [registro de alterações](../../CHANGELOG.md) (em inglês).
- Você não precisa atualizar as traduções. `make check-docs` lista as que precisam disso.
- Escreva a documentação e as mensagens em inglês simples, que qualquer pessoa consiga acompanhar.

### 4. Confira seu trabalho

```bash
make ci
```

Este comando arruma a formatação e executa todos os testes. Ele precisa antes de uma [instalação que você faz uma única vez](testing.md#execute-todos-os-testes).

### 5. Salve

```bash
git add <os arquivos que você alterou>
git commit -m "fix(api): correct the error for an empty link"
git push origin my-change
```

Comece a mensagem com o tipo de alteração e, entre parênteses, a parte que ela afeta:

| Comece com | Para |
|---|---|
| `feat` | Algo novo |
| `fix` | Correção de um erro |
| `docs` | Documentação |
| `chore` | Manutenção, como atualizar uma biblioteca |

`make ci` é executado de novo quando você faz o commit, então leva cerca de um minuto.

### 6. Abra um pull request

Um *pull request* nos pede para adicionar sua alteração ao url.vet. O GitHub mostra um botão para isso depois que você faz o push. Antes de abri-lo, confira se:

- [ ] `make ci` passa
- [ ] você explicou **o que** mudou e **por quê**
- [ ] ele contém só alterações que fazem sentido juntas
- [ ] você leu e concorda com o [Acordo de Licença de Contribuidor](licensing.md#acordo-de-licença-de-contribuidor)

O acordo nos dá permissão para usar seu trabalho no url.vet. Ao abrir um pull request, você confirma que o aceita.

## Versões

O url.vet está em *beta*: funciona, mas as coisas ainda podem mudar. Os números de versão têm três partes, como `0.4.1`:

| Número que muda | O que significa | Quem hospeda o url.vet precisa fazer algo? |
|---|---|---|
| O último (`0.4.1` → `0.4.2`) | Correções e pequenas melhorias | Não |
| O do meio (`0.4` → `0.5`) | Um lançamento maior, a cada 3 a 6 meses, mais ou menos. Pode sair antes se uma configuração precisar mudar | Talvez. As notas de lançamento dizem o quê |
| O primeiro (`1.0`) | A API e as configurações estão estáveis, e prometemos não quebrá-las | |

Depois da `0.9` vem a `0.10`, não a `1.0`. Uma versão que termina em `-beta.1` ou `-rc.1` serve para testar um lançamento antes que ele esteja pronto.

### Como fazer um lançamento

Para mantenedores. O site em url.vet sempre roda o `main` mais recente e não espera por um lançamento.

1. Atualize o [registro de alterações](../../CHANGELOG.md).
2. Faça o merge de `dev` em `main`.
3. Crie uma tag no merge: `git tag -a v0.4.0 -m "v0.4.0 (beta)"` e depois `git push origin v0.4.0`.
4. Crie um GitHub Release para a tag e marque-o como pré-lançamento.

## Obrigado

Cada relato, correção e ideia ajuda o url.vet a proteger melhor as pessoas.

<!-- translated from .github/CONTRIBUTING.md 4437f1416030 -->
