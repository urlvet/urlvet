# セキュリティポリシー

<!-- languages -->

[English](../../.github/SECURITY.md) · [中文](../zh/security-policy.md) · [Español](../es/security-policy.md) · [Português (Brasil)](../pt-BR/security-policy.md) · **日本語** · [Français](../fr/security-policy.md) · [Русский](../ru/security-policy.md) · [Deutsch](../de/security-policy.md) · [한국어](../ko/security-policy.md) · [Bahasa Indonesia](../id/security-policy.md) · [Türkçe](../tr/security-policy.md) · [Tiếng Việt](../vi/security-policy.md)

<!-- /languages -->

セキュリティの問題とは、url.vet の不備のうち、誰かが悪用して害を与えられるもののことです。たとえば、非公開の情報を読み取ったり、サーバーを乗っ取ったりできる場合です。見つけたら、ぜひお知らせください。

## 脆弱性の報告

**非公開でお知らせください。公開の Issue やプルリクエストは作らないでください。** 修正する前に、ほかの人に悪用されるおそれがあります。

- **おすすめの方法：** [GitHub で報告する](https://github.com/urlvet/urlvet/security/advisories/new)。内容を見られるのは、url.vet のメンテナーだけです。
- **またはメール：** [hi@url.vet](mailto:hi@url.vet) に、件名に「Security」と入れて送ってください。3 日たっても返事がない場合は、迷惑メールフォルダを確認してから、もう一度送るか、GitHub を使ってください。

次のことを書いてください。

- どんな問題か、それを使って何ができるか
- 再現する手順（順を追って）。例があれば添えてください
- どのバージョンを試したか、どのように動かしていたか（Docker を使った、Cloudflare の後ろで動かした、など）

## 報告の後の流れ

1. **3 日以内に、** 受け取ったことを返信します。
2. 私たちが自分で再現を試し、わかったことをお伝えします。
3. 問題を修正し、状況をお知らせします。問題を確認してから 30 日以内に、修正版を公開することを目指します。
4. 問題を説明する公開のお知らせである[セキュリティアドバイザリ](https://github.com/urlvet/urlvet/security/advisories)を公開し、深刻な場合は公式の番号（CVE）を申請します。希望されない場合を除き、お名前を挙げて感謝を述べます。

アドバイザリが公開されるまで、詳しい内容は公開しないでください。公開後は、自由に書いていただいてかまいません。

## 対象となるもの

**対象：** このリポジトリのバックエンド、ウェブサイト、Chrome 拡張機能、Docker 関連のファイル。

**対象外：**

- `/_app/env.js` の `PUBLIC_*` の値など、ウェブサイトが意図して公開している設定
- url.vet の設定が間違っている場合にだけ起こる問題。ただし、私たちのドキュメントがそのように設定するよう案内していた場合は除きます
- 大量のアクセスを送りつけること
- 実際に再現できる例がない、自動スキャンツールの報告

## 自分で運用している場合

- [最新の状態](deployment.md#6-アップデート)を保ってください。`main` ブランチの最新版を使ってください。
- Caddy などのプロキシを前に置き、ポート `8080`、`3000`、`6379`、`9222` をインターネットに公開しないでください。方法は[デプロイ](deployment.md)で説明しています。
- Cloudflare などのサービスがバックエンドに直接接続する場合は、[追加の設定が 1 つ](configuration.md#クライアント-ip-とレート制限)必要です。
- `TRUSTED_PLATFORM` を使う場合は、そのサービスだけがバックエンドに接続できるようにしてください。たとえば、そのサービスの IP アドレス範囲だけを許可するファイアウォールを使います。

<!-- translated from .github/SECURITY.md 9b18a62bbfa2 -->
