# url.vet para o Chrome

<!-- languages -->

[English](../../web/chrome-extension/README.md) · [中文](../zh/chrome-extension.md) · [Español](../es/chrome-extension.md) · **Português (Brasil)** · [日本語](../ja/chrome-extension.md) · [Français](../fr/chrome-extension.md) · [Русский](../ru/chrome-extension.md) · [Deutsch](../de/chrome-extension.md) · [한국어](../ko/chrome-extension.md) · [Bahasa Indonesia](../id/chrome-extension.md) · [Türkçe](../tr/chrome-extension.md) · [Tiếng Việt](../vi/chrome-extension.md)

<!-- /languages -->

Esta extensão adiciona o url.vet ao seu navegador. Ela avisa sobre páginas perigosas enquanto você navega e permite verificar qualquer link sem sair da página.

## O que ela faz

- **Avisa sobre páginas arriscadas.** Quando você abre uma página, a extensão a verifica e mostra um aviso se ela for Arriscada (*Risky*). Você pode escolher ser avisado também sobre páginas Suspeitas (*Suspicious*).
- **Impede você de voltar.** Se uma página foi considerada Arriscada e você a abrir de novo em até uma hora, verá um aviso no lugar da página.
- **Protege suas senhas.** Se você começar a digitar uma senha em uma página que não é Segura (*Safe*), ela avisa antes.
- **Verifica links para você.** Clique no ícone da extensão para verificar a página em que está, ou cole um link ou uma mensagem inteira. Você também pode clicar com o botão direito em um link ou texto selecionado e escolher *Check this link with url.vet* (Verificar este link com o url.vet).
- **Mostra uma bolinha colorida** no ícone: verde, amarela ou vermelha. A amarela e a vermelha também têm um **!** ou **?**, então você não precisa enxergar as cores. Cinza significa que não foi possível verificar a página.
- **Lembra dos sites em que você confia.** Clique em *Trust this site* (Confiar neste site) em um aviso, ou adicione um site em *Settings* (Configurações), e ele não será mais verificado.

Se um resultado estiver errado, você pode relatá-lo na mesma janela.

### Sua privacidade

Para verificar uma página, a extensão envia o endereço dela ao url.vet, e nada mais da página. Os 10.000 sites mais conhecidos não são enviados enquanto você navega, exceto os lugares neles onde qualquer pessoa pode publicar, como o Google Sites.

Quando você a instala, o Chrome diz que ela pode "ler e alterar dados em todos os sites". Ela precisa disso para verificar as páginas que você abre e mostrar avisos nelas. Você pode desativar os avisos nas páginas e a proteção de senhas em *Settings*.

## Instale

Você constrói a extensão no seu computador e depois a adiciona ao Chrome. Você precisa do [Node.js](https://nodejs.org) 24.

**1. Construa a extensão.** Na pasta principal `urlvet`:

```bash
cd web/chrome-extension
npm install
npm run build
```

Isto cria uma pasta chamada `dist`.

**2. Adicione-a ao Chrome:**

1. Digite `chrome://extensions` na barra de endereços e pressione Enter.
2. Ative o **Modo do desenvolvedor** (*Developer mode*), no canto superior direito.
3. Clique em **Carregar sem compactação** (*Load unpacked*) e escolha a pasta `web/chrome-extension/dist`.

A extensão agora aparece no Chrome. Se você não vir o ícone dela, clique na peça de quebra-cabeça ao lado da barra de endereços e fixe-a.

### Use seu próprio servidor

A extensão usa o servidor público do url.vet. Para usar o seu, clique no ícone dela, abra *Settings* (Configurações) e digite o endereço. Se o url.vet estiver rodando no seu computador, basta clicar em **Use localhost** (Usar localhost).

---

## Para desenvolvedores

Execute `npm run watch` para reconstruir quando você editar o código. Depois de cada build, clique na seta de recarregar no cartão da extensão em `chrome://extensions` e atualize as abas abertas.

Para ver as mensagens de erro:

- **Da janelinha:** clique com o botão direito no ícone e escolha **Inspecionar pop-up** (*Inspect popup*).
- **Do segundo plano:** clique em **service worker** no cartão da extensão.

### Testes

```bash
npm test             # testes rápidos
npm run test:e2e     # testa todos os recursos em um navegador de verdade
```

O segundo precisa do url.vet rodando no seu computador (`make dev-up`) e de um Chrome ou Chromium completo. Ele usa o do Playwright, se estiver instalado; caso contrário, defina `CHROME_PATH` com o caminho do seu. Ele salva imagens em `e2e/shots/`.

Na pasta principal, você também pode usar `make test-extension` e `make test-extension-e2e`.

### Onde ficam as coisas

| Arquivo ou pasta | O que faz |
|---|---|
| `src/background.js` | Verifica páginas, guarda os resultados por uma hora (ou até o Chrome fechar), bloqueia páginas arriscadas e controla a bolinha e o menu do botão direito |
| `src/lists.js` | Sabe quais sites são conhecidos e quais deles deixam qualquer pessoa publicar páginas |
| `src/popup.js` | A janelinha que abre quando você clica no ícone |
| `src/blocked.js` | A página mostrada no lugar de uma arriscada |
| `src/content/` | O aviso mostrado em uma página e a proteção de senhas. Fica separado do código da própria página, para que ela não possa alterá-lo nem bloqueá-lo |
| `src/render.js` | Mostra o veredito, a pontuação e os motivos. Adiciona tudo como texto puro, para que uma página nociva não consiga infiltrar código |
| `src/shared.js` | Configurações, além de textos compartilhados com o site |
| `public/` | A descrição da extensão para o Chrome, suas páginas, ícones e fontes (Geist, Geist Mono e Instrument Serif, sob a licença OFL) |

A lista de sites conhecidos vem do servidor, em `/api/v1/lists/known-sites`.

<!-- translated from web/chrome-extension/README.md a3df165a4b10 -->
