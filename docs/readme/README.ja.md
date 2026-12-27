<div align="center">

# url.vet

**怪しいリンク？ url.vet で確かめよう**

**ウェブサイト： [url.vet](https://url.vet)**


リンクが安全かどうか不安なときは、url.vet に貼り付けてください。代わりにページを開いて詐欺のサインがないか調べ、スコアとはっきりした判定、ページの画像をお見せします。判定の理由も、すべてわかりやすい英語で表示します。

**無料のオープンソース · 登録不要 · ウェブサイト、Chrome 拡張機能、API · Docker で自分専用に運用可能**

> VirusTotal、CheckPhish、URLScan.io の代わりに使える、自分で運用できるオープンソースのツールです


[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Svelte](https://img.shields.io/badge/Svelte-5-orange?logo=svelte)](https://svelte.dev)
[![License](https://img.shields.io/badge/License-AGPL--3-blue.svg)](../../LICENSE)
[![GitHub stars](https://img.shields.io/github/stars/urlvet/urlvet?style=social)](https://github.com/urlvet/urlvet)
[![Last Commit](https://img.shields.io/github/last-commit/urlvet/urlvet)](https://github.com/urlvet/urlvet/commits/main)

<!-- languages -->

[English](../../README.md) · [中文](README.zh.md) · [Español](README.es.md) · [Português (Brasil)](README.pt-BR.md) · **日本語** · [Français](README.fr.md) · [Русский](README.ru.md) · [Deutsch](README.de.md) · [한국어](README.ko.md) · [Bahasa Indonesia](README.id.md) · [Türkçe](README.tr.md) · [Tiếng Việt](README.vi.md)

<!-- /languages -->

[⚡ クイックスタート](#クイックスタート) · [⚙️ 仕組み](#仕組み) · [🏛 構成](#構成) · [📚 ドキュメント](#ドキュメント) · [🤝 コントリビュート](#コントリビュート)

<sub>URLvet とも表記します · 旧称 SafeSurf</sub>

</div>

---

## 動作の様子

![フィッシング検出のデモ](../../assets/demo.gif)

**[url.vet](https://url.vet)** で試せます。無料で、アカウントも必要ありません。


## クイックスタート

**リンクをチェックしたいだけなら、** [url.vet](https://url.vet) を開いてください。インストールは不要です。

**自分専用の url.vet を動かしたい場合は、** [Docker](https://docs.docker.com/get-started/get-docker/) が必要です。url.vet と必要なものをまとめて動かしてくれる無料のプログラムです。用意できたら、ターミナルを開いて次の手順に進んでください。

**1. url.vet をダウンロードし、設定ファイルを作ります。**

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

**2. シークレットを 2 つ追加します。** `openssl rand -hex 32` を 2 回実行して、ランダムなパスワードを 2 つ作ります。1 つは `server/.env` ファイルの `ADMIN_JWT_SECRET=` の後ろに、もう 1 つは `docker/prod/.env` ファイルの `CACHE_PASSWORD=` の後ろに貼り付けます。

**3. 起動します。** 初回は数分かかります。

```bash
make start
```

**4. ブラウザで [localhost:3000](http://localhost:3000) を開き、** リンクをチェックしてみましょう。

初めての方は、[セットアップガイド](../ja/setup.md)をご覧ください。Windows での方法も含め、すべての手順を説明しています。うまくいかないときは[トラブルシューティング](../ja/troubleshooting.md)を、インターネット経由でほかの人にも使ってもらうには[デプロイ](../ja/deployment.md)をご覧ください。


## できること

- **はっきりした答え：** 安全（Safe）、要注意（Suspicious）、危険（Risky）の判定と、0～100 のスコア
- **判定の理由：** url.vet が見つけたことのすべてを、わかりやすい英語で表示
- **ページの画像：** 自分でページを開かなくても見た目がわかります
- **リアルタイムのチェック：** 過去の報告だけでなく、今のページそのものを調べます
- **プライバシー：** アカウント、Cookie、トラッカーは一切なし


## 他のツールとの比較

それぞれのツールには、異なる得意分野があります。

| | url.vet | VirusTotal | Google Safe Browsing | urlscan.io |
|---|---|---|---|---|
| **向いている用途** | リンクが安全かどうかと、その理由を知る | 多くのセキュリティ企業の意見を参考にする | 閲覧中に自動で警告を受ける | ページの動作を詳しく調べる |
| **判定の方法** | 誰でも読めるルールと脅威リスト | 70 以上のスキャナーとブロックリスト | Google 独自のリスト | AI を含む独自のスキャンと調査 |
| **得られるもの** | 判定と、わかりやすい言葉での理由 | 各スキャナーの判定と技術的な詳細 | 脅威の種類（リンクがリストにある場合） | 詳しい技術レポート |
| **ページの画像** | ✅ | ❌ | ❌ | ✅ |
| **チェックのプライバシー** | 公開されません。保存された結果は 24 時間後に削除されます | レポートはコミュニティやパートナーと共有されます | アプリはリンク全体を Google に送らずにチェックできます | 選んだ公開範囲によります |
| **ブラウザの保護** | Chrome 拡張機能が危険なページを警告します¹ | 求めたときに拡張機能がリンクをチェックします | Chrome などのブラウザに組み込まれています | Chrome と Firefox 用の拡張機能 |
| **ファイルもチェックできる** | ❌ | ✅ | ❌ | ❌ |
| **オープンソースで、自分で運用できる** | ✅ | ❌ | ❌ | ❌ |

¹ 現在は[このリポジトリからインストール](../ja/chrome-extension.md)します。

**ほかのツールが向いている場合：** ファイルをチェックしたいときや、多くのスキャナーの意見を見たいときは VirusTotal を、ページを詳しく調査したいときは urlscan.io を選んでください。どれを使う場合も、ブラウザに組み込まれた保護機能は有効のままにしてください。特に重要なリンクは、複数のツールでチェックしてください。

<sub>2026 年 12 月に [VirusTotal](https://docs.virustotal.com/docs/how-it-works)、[Safe Browsing](https://developers.google.com/safe-browsing/reference)、[urlscan.io](https://urlscan.io/about/) のドキュメントで確認しました。間違いや古い情報があれば、[お知らせください](https://github.com/urlvet/urlvet/issues)。</sub>

## こんな方に

- **メッセージやメールで怪しいリンクを受け取った方なら誰でも**
- **プライバシーを大切にする方。** ログには、IP アドレスもチェックしたリンクの全体も残しません。チェック先のウェブサイトから見えるのは url.vet のサーバーだけで、利用者のことはわかりません
- **自分のプログラムでリンクをチェックしたい開発者**
- **セキュリティチームや研究者**


## Vetty

Vetty は、ウェブサイトの隅にいるペーパークリップのキャラクターです。サイトを案内し、結果の見方を教えてくれます。昔のオフィスソフトにいたペーパークリップの助手、Clippy にヒントを得ました。


## 自分のプログラムから使う

url.vet には API（ほかのプログラムからリンクをチェックするための仕組み）があります。次のようにリンクを送ります。

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

`result` の中に判定と理由が入って返ってきます。次は、一部を省略した例です。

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

返ってくる内容の全体は、[API リファレンス](../ja/api.md)をご覧ください。


## 仕組み

url.vet は 21 種類のチェックを同時に実行し、良いもの悪いものを合わせて 39 のサインを探します。それぞれのサインが信頼またはリスクのポイントになり、その合計からスコアが決まります。

| スコア | 判定 | 意味 |
|---|---|---|
| 65～100 | **安全（Safe）** | 心配な点は見つからず、良いサインがあります |
| 30～64 | **要注意（Suspicious）** | 気をつけてください。何かがおかしいか、情報が少なすぎます |
| 0～29 | **危険（Risky）** | 強い警告サインがあります。情報を一切入力しないでください |

url.vet が何も情報を持たないリンクは、真ん中の 50 から始まります。`bit.ly/abc` のような短縮リンクは、まずリンク先までたどり、そのページをチェックします。

調べるのは次のような点です。

| 分類 | 例 |
|---|---|
| **リンクそのもの** | 名前の代わりに数字が使われている、普通の文字に見せかけた文字、`login` や `verify` のような単語 |
| **接続** | ほかのウェブサイトへの転送、安全な接続 |
| **アドレスの記録（DNS）** | ドメインが正しく設定されているか |
| **セキュリティ証明書** | 有効か、このウェブサイトのものか |
| **ドメイン** | どのくらい古いか、どのくらい人気か、500 以上のブランドのどれかに似せた名前ではないか（`paypal-login.com`） |
| **ページ** | パスワードやカード情報を求めるフォーム、アドレスと合わないブランド名、隠された部分、プログラムのダウンロード |
| **既知の危険なリンクのリスト** | PhishTank。有効にすれば URLhaus、OpenPhish、Google も使えます |

判定を AI に任せることはありません。ポイントはすべて、人が読めるルールに基づいています。だから url.vet は、いつでも理由を説明できるのです。39 のサインは、[チェック内容の一覧](../ja/architecture.md#urlvet-がチェックする内容)ですべて説明しています。

![url.vet のスキャンの流れ](../../assets/ja/pipeline.png)


## できないこと

- **間違えることもあります。** まっとうな新しいウェブサイトが怪しく見えたり、とても巧妙な偽物が問題なく見えたりすることがあります。
- **「安全」は保証ではありません。** url.vet が心配な点を見つけなかった、という意味です。急がせたり、お金やパスワードを求めたりするメッセージには、それでも気をつけてください。


## 構成

url.vet は、Docker で一緒に動く 4 つのプログラムでできています。

![url.vet の構成図](../../assets/ja/architecture.png)

| 部分 | 役割 |
|---|---|
| **ウェブサイト**（`urlvet-web`） | 画面に表示されるページ。SvelteKit で作られています |
| **バックエンド**（`urlvet-backend`） | チェックを実行し、スコアを計算します。Go で書かれています |
| **Chrome**（`urlvet-chrome`） | ページの画像を撮ります。直接インターネットにはつながらず、読み込むものはすべてバックエンドの安全フィルターを通ります |
| **キャッシュ**（`urlvet-valkey`） | 結果を 24 時間覚えておくので、同じリンクをもう一度チェックするとすぐに結果が出ます |

詳しくは [url.vet の仕組み](../ja/architecture.md)をご覧ください。


## ドキュメント

| やりたいこと | 読むページ |
|---|---|
| 自分のパソコンで動かす | [セットアップ](../ja/setup.md) |
| サーバーに置いてほかの人に使ってもらう | [デプロイ](../ja/deployment.md) |
| 問題を解決する | [トラブルシューティング](../ja/troubleshooting.md) |
| 設定を変える | [設定](../ja/configuration.md) |
| 管理者パスワードを設定する | [セキュリティ](../ja/security.md) |
| バックアップを取る、ログを読む | [メンテナンス](../ja/maintenance.md) |
| 判定の仕組みを知る | [仕組み](../ja/architecture.md) |
| 言葉の意味を調べる | [用語集](../ja/glossary.md) |
| 自分のプログラムから使う | [API リファレンス](../ja/api.md) |
| Chrome に追加する | [Chrome 拡張機能](../ja/chrome-extension.md) |
| 速さや、設計の理由を知る | [パフォーマンス](../ja/performance.md) · [設計上の判断](../ja/design-decisions.md) |
| テストを実行する | [テスト](../ja/testing.md) |

API はブラウザで試せます： [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html)


## 引用

学術研究などでこのプロジェクトを使った場合は、引用をお願いします。[CITATION.cff](../../CITATION.cff) をご覧ください。

## ライセンス

Copyright (C) 2021–2026 Abhishek K P

次の 2 つのライセンスから選べます。

- **無料：** [GNU Affero General Public License v3.0](../../LICENSE)（AGPL-3.0）。url.vet を無料で使い、変更し、運用できます。変更したものをインターネット経由でほかの人に提供する場合は、そのソースコードを利用者に公開しなければなりません。
- **商用：** 変更内容を公開できない会社向けの、有料の[ライセンス](../../COMMERCIAL.md)（英語）です。

どちらのライセンスも、[ライセンスについて](../ja/licensing.md)のページでわかりやすく説明しています。


## コントリビュート

- バグを見つけた → [Issue を作成](https://github.com/urlvet/urlvet/issues)
- 質問やアイデアがある → [Discussions で話す](https://github.com/urlvet/urlvet/discussions)
- 手伝いたい → [コントリビューションガイド](../ja/contributing.md)。プログラマーでなくてもかまいません

このプロジェクトが役に立ったら、ぜひスターをお願いします。

<!-- translated from README.md 1b8341de958e -->
