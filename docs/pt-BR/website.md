# Site do url.vet

<!-- languages -->

[English](../../web/website/README.md) · [中文](../zh/website.md) · [Español](../es/website.md) · **Português (Brasil)** · [日本語](../ja/website.md) · [Français](../fr/website.md) · [Русский](../ru/website.md) · [Deutsch](../de/website.md) · [한국어](../ko/website.md) · [Bahasa Indonesia](../id/website.md) · [Türkçe](../tr/website.md) · [Tiếng Việt](../vi/website.md)

<!-- /languages -->

A pasta [`web/website/`](../../web/website/) guarda o código do site que você vê em [url.vet](https://url.vet). Você cola um link, e o site mostra o veredito, os motivos e uma imagem da página.

**Você só precisa desta página se quiser alterar o site.** Para rodar o url.vet, veja [Instalação](setup.md).

O site em si não verifica links. Ele os envia ao backend e mostra a resposta. É feito com SvelteKit 3, Svelte 5, Tailwind CSS 4 e TypeScript.

## Inicie

O jeito fácil é rodar tudo junto. Na pasta principal `urlvet`:

```bash
make dev-start
```

[Instalação: Desenvolvimento](setup.md#desenvolvimento) explica as configurações de que você precisa antes. Depois, abra [localhost:5173](http://localhost:5173). A página se atualiza sozinha quando você edita o código.

Se o backend já estiver rodando, você pode iniciar só o site. Você precisa do [Node.js](https://nodejs.org) 24:

```bash
cd web/website
npm install
npm run dev
```

## Configurações

Há uma única configuração, em um arquivo chamado `.env` nessa pasta. Copie `.env.sample` para criá-lo.

| Configuração      | Se você não a definir          | O que faz                                      |
| ----------------- | ------------------------------ | ---------------------------------------------- |
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | O endereço do backend, terminando em `/api/v1` |

O próprio navegador do visitante usa esse endereço, então, em um site público, ele precisa funcionar pela internet. Com o Docker, execute `make start` depois de mudá-lo.

Todos os visitantes podem ver as configurações que começam com `PUBLIC_`, então nunca coloque um segredo em uma delas.

## Comandos

| Comando           | O que faz                                   |
| ----------------- | ------------------------------------------- |
| `npm run dev`     | Inicia o site para desenvolvimento          |
| `npm run check`   | Procura erros no código                     |
| `npm test`        | Executa os testes                           |
| `npm run test:ui` | Executa os testes e os mostra no navegador  |
| `npm run format`  | Arruma a formatação                         |
| `npm run build`   | Constrói o site final                       |
| `npm run preview` | Mostra o site final no seu computador       |

## Onde ficam as coisas

```
src/
├── env.ts                 a configuração acima
├── hooks.server.ts        os cabeçalhos de segurança enviados com cada página
├── routes/                uma pasta para cada página
│   ├── +page.svelte       a página inicial e os resultados
│   ├── about/, how-it-works/, privacy/
│   ├── admin/             a página de administração
│   └── og/                as imagens mostradas quando alguém compartilha um link
└── lib/
    ├── api.ts             conversa com o backend
    ├── types.ts           descreve o que o backend devolve
    ├── components/        os blocos que formam as páginas
    │   ├── home/          a barra de busca e o resto da página inicial
    │   ├── results/       o veredito e o formulário de relato
    │   ├── sections/      os detalhes abaixo do veredito
    │   ├── guide/         Vetty, o clipe de papel, e o tour
    │   └── admin/         as abas da página de administração
    ├── results/           prepara as observações mostradas com um resultado
    ├── data/              perguntas frequentes, descrições das verificações, exemplos, slogans
    ├── admin/             conversa com o backend para a página de administração
    ├── server/og/         desenha as imagens de compartilhamento
    └── ui/                cores, ícones e estilos de texto compartilhados
```

Ele usa estes endereços da [API](api.md):

- `/analyze` para o resultado
- `/screenshot` para a imagem da página
- `/report` quando alguém relata um resultado errado
- `/admin/…` para a página de administração

## Mostre algo novo nos resultados

1. Adicione-o a `src/lib/types.ts`, para que o código saiba que o backend o envia.
2. Mostre-o no arquivo certo em `src/lib/components/sections/`.
3. Se algo precisar ser calculado antes, faça isso em `src/lib/results/` e adicione um teste ao lado, em um arquivo terminado em `.test.ts`.

## Estilo

- **Escreva de forma simples.** Todos devem entender o texto, não só pessoas da área técnica.
- **Pense no modo escuro.** Escreva primeiro as cores claras e depois adicione uma versão `dark:` a cada elemento.
- **Carregue scripts só do próprio site.** Os navegadores bloqueiam todos os outros. Veja [Segurança](security.md#para-desenvolvedores).

## Duas formas de construir

- **Com o Docker**, o site vira uma pasta de arquivos prontos, que um pequeno programa chamado Caddy serve. As imagens de compartilhamento não funcionam nesta versão, porque precisam de um servidor rodando.
- **No url.vet**, ele roda em um serviço de hospedagem chamado Vercel, onde as imagens de compartilhamento funcionam.

Quer nos enviar sua alteração? Veja [Como contribuir](contributing.md).

<!-- translated from web/website/README.md 3d3fc0b6097a -->
