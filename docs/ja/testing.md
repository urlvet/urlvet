# テスト

<!-- languages -->

[English](../testing.md) · [中文](../zh/testing.md) · [Español](../es/testing.md) · [Português (Brasil)](../pt-BR/testing.md) · **日本語** · [Français](../fr/testing.md) · [Русский](../ru/testing.md) · [Deutsch](../de/testing.md) · [한국어](../ko/testing.md) · [Bahasa Indonesia](../id/testing.md) · [Türkçe](../tr/testing.md) · [Tiếng Việt](../vi/testing.md)

<!-- /languages -->

テストは、誰かがコードを変更した後も url.vet が正しく動くかを確認する、小さなプログラムです。このページは、コードを変更する方に向けて、テストの実行方法と、自分でテストを追加する方法を説明します。

## すべてのテストを実行する

まず、ウェブサイトと拡張機能のテストに必要なものをインストールします。この作業は一度だけです。

```bash
cd web/website && npm install && cd ../..
cd web/chrome-extension && npm install && cd ../..
```

次に、一番上の `urlvet` フォルダで実行します。

```bash
make ci
```

コードの書式を整え、よくある間違いを探し、テストを実行します。1 分ほどかかります。問題があればそこで止まり、出力の終わりのほうに問題が表示されます。

同じコマンドがコミットのたびに自動で実行されるので、問題に早く気づけます。

## 一部のテストだけを実行する

| コマンド | テストの対象 |
|---|---|
| `make test` | バックエンド |
| `make test-frontend` | ウェブサイト |
| `make test-extension` | Chrome 拡張機能 |
| `make test-extension-e2e` | 本物のブラウザで動かす拡張機能。先に `make dev-up` を実行してください |
| `make check-docs` | ドキュメント内のリンクと、すべての言語がそろっているか |

バックエンドでは、さらに細かく選べます。

```bash
cd server

go test ./internal/analyzer/                               # 1 つのフォルダ
go test ./internal/analyzer/ -run TestGenerateResult -v    # この名前のテスト
go test -race ./...                                        # タイミングによるバグも探す
```

テストがコードのどの行を通っているかを見るには、次を実行します。

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 検出ルールのテストを追加する

新しいルールには、必ずテストが必要です。後の変更で、気づかないうちに壊れるのを防ぐためです。

1. **実際の例を使います。** そのルールが必要になったリンクやパターンを書いてください。
2. **まっとうなサイトも加えます。** 似ているけれど、警告しては*いけない*サイトを選んでください。本物のサイトを危険と呼ぶのは、怪しいサイトを見逃すより悪いことです。
3. **正しいファイルに入れます。**
   - ルールが判定を変える場合：`server/internal/analyzer/feed_fixes_test.go` または `reports_test.go`
   - ページやリンクの中から何かを見つける場合：`server/internal/service/checks/feed_fixes_test.go`

これらのファイルにすでにあるテストは、まねをするのにちょうどよい見本です。

## その他のテストを追加する

| 変更したもの | テストの場所 |
|---|---|
| スコア | `server/internal/analyzer/result_test.go` の `TestGenerateResult_Verdict` に新しいケースを追加。[スコアの計算方法](architecture.md#スコアの計算式)を参照 |
| API のアドレス | `server/internal/handler/handler_test.go` |
| ウェブサイト | コードの隣に置く、`.test.ts` で終わるファイル |
| 拡張機能 | `web/chrome-extension/test/` |

意外に思うかもしれない点が 2 つあります。

- url.vet は、`https://` のない `example.com` も受け付け、自動で補います。拒否するのは、`http://` の後に何もないような、意味をなさないリンクだけです。
- リンクの `#` より後の部分は残します。そこに行き先を隠すリンクがあるからです。

## テストで確認していること

**バックエンド**（`server/internal/` の中）

| フォルダ | テストの内容 |
|---|---|
| `analyzer` | スコア、判定、誤検知、リダイレクト、制限時間、実際のリンクで見つかった問題 |
| `handler` | API の各アドレス、訪問者の IP アドレス、報告、メトリクスを誰が見られるか |
| `handler/middleware`、`logger` | IP アドレスと、リンクの非公開の部分がログに残らないこと |
| `service/checks` | リンクとページの読み取り、短縮リンク、ブランド名、プライベートなアドレスの拒否 |
| `service/screenshot` | Chrome がプライベートなアドレスに接続できないこと、古い画像が削除されること |
| `service/threatfeeds` | 危険なリンクのリストの読み込みと照合 |
| `service/typosquat` | そっくりな名前 |
| `service/domaininfo`、`service/rank` | ドメインの古さと人気 |

**ウェブサイト**（`web/website/src/` の中）：貼り付けたメッセージからのリンクの検出、結果と一緒に表示される補足、FAQ、セキュリティヘッダー。

**拡張機能**（`web/chrome-extension/` の中）：有名なサイトのリスト、結果の表示方法、本物のブラウザでの一連の動作。

## 本物のフィッシングリンクでスキャナーを試す

url.vet 自身のルールがどのくらいうまく働くかを知るには、既知の危険なリンクのリストを無効にします。そうしないと、リストが答えを出してしまいます。`server/.env` に次のように設定し、`make dev-restart` を実行してください。

```
THREAT_LOOKUPS=0
```

終わったらこの設定を消して、もう一度再起動してください。そうしないと、url.vet はリストを無視し続けます。

<!-- translated from docs/testing.md 8daedca90062 -->
