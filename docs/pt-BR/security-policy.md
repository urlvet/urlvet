# Política de segurança

<!-- languages -->

[English](../../.github/SECURITY.md) · [中文](../zh/security-policy.md) · [Español](../es/security-policy.md) · **Português (Brasil)** · [日本語](../ja/security-policy.md) · [Français](../fr/security-policy.md) · [Русский](../ru/security-policy.md) · [Deutsch](../de/security-policy.md) · [한국어](../ko/security-policy.md) · [Bahasa Indonesia](../id/security-policy.md) · [Türkçe](../tr/security-policy.md) · [Tiếng Việt](../vi/security-policy.md)

<!-- /languages -->

Um problema de segurança é uma falha no url.vet que alguém poderia usar para causar danos: para ler informações privadas, por exemplo, ou para assumir o controle de um servidor. Se você encontrar um, obrigado por nos contar.

## Como relatar uma vulnerabilidade

**Por favor, conte para nós em particular. Não abra uma issue pública nem um pull request**, porque outras pessoas poderiam usar o problema antes de ele ser corrigido.

- **Melhor forma:** [relate no GitHub](https://github.com/urlvet/urlvet/security/advisories/new). Só as pessoas que mantêm o url.vet conseguem ver.
- **Ou escreva** para [hi@url.vet](mailto:hi@url.vet) com "Security" no assunto. Se não receber resposta em 3 dias, olhe sua pasta de spam e depois escreva de novo ou use o GitHub.

Por favor, conte para nós:

- qual é o problema e o que alguém poderia fazer com ele
- como fazê-lo acontecer, passo a passo, com um exemplo se você tiver
- qual versão você testou e como ela estava rodando (com o Docker, atrás da Cloudflare e assim por diante)

## O que acontece depois

1. **Em até 3 dias,** respondemos para dizer que recebemos seu relato.
2. Nós mesmos testamos e contamos a você o que encontramos.
3. Corrigimos o problema e mantemos você informado. Nossa meta é lançar a correção em até 30 dias depois de confirmar o problema.
4. Publicamos um [aviso de segurança](https://github.com/urlvet/urlvet/security/advisories), um comunicado público que explica o problema, e pedimos um número oficial (CVE) se ele for grave o suficiente. Agradecemos a você pelo nome, a menos que prefira que não.

Por favor, guarde os detalhes para si até o aviso ser publicado. Depois disso, fique à vontade para escrever sobre o assunto.

## O que conta

**Sim:** o backend, o site, a extensão do Chrome e os arquivos do Docker neste repositório.

**Não:**

- Configurações que o site mostra de propósito, como os valores `PUBLIC_*` em `/_app/env.js`
- Problemas que só acontecem quando o url.vet está configurado incorretamente, a menos que nossa própria documentação tenha dito para fazer assim
- Inundar o site com tráfego
- Relatórios de ferramentas automáticas de varredura, sem um exemplo que funcione de verdade

## Se você roda sua própria cópia

- Mantenha-a [atualizada](deployment.md#6-atualizações). Use a versão mais recente do branch `main`.
- Coloque um proxy como o Caddy na frente dela e não abra as portas `8080`, `3000`, `6379` ou `9222` para a internet. A página [Implantação](deployment.md) mostra como.
- Se a Cloudflare ou outro serviço se conecta direto ao backend, você precisa de [mais uma configuração](configuration.md#ip-do-cliente-e-limite-de-requisições).
- Se você usa `TRUSTED_PLATFORM`, garanta que só essa plataforma consiga acessar o backend, por exemplo com um firewall que só libere as faixas de IP dela.

<!-- translated from .github/SECURITY.md 9b18a62bbfa2 -->
