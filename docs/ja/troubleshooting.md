# トラブルシューティング

<!-- languages -->

[English](../troubleshooting.md) · [中文](../zh/troubleshooting.md) · [Español](../es/troubleshooting.md) · [Português (Brasil)](../pt-BR/troubleshooting.md) · **日本語** · [Français](../fr/troubleshooting.md) · [Русский](../ru/troubleshooting.md) · [Deutsch](../de/troubleshooting.md) · [한국어](../ko/troubleshooting.md) · [Bahasa Indonesia](../id/troubleshooting.md) · [Türkçe](../tr/troubleshooting.md) · [Tiếng Việt](../vi/troubleshooting.md)

<!-- /languages -->

下から当てはまる問題を探し、手順に従ってください。見出しは、画面に表示される内容になっています。

**何が問題かわからないときは、** ログを見てください。ログは、url.vet が動作中に書き出すメッセージです。たいていは、最後の数行に原因が書かれています。

```bash
make logs        # 終了するには Ctrl+C を押す
```

開発版では `make dev-logs` を使います。

## url.vet が起動しない

### `"/app/.env": not found`

**原因：** 設定ファイルがありません。

**解決方法：** ファイルを作り、[セットアップの手順 3](setup.md#手順-3シークレットを-2-つ追加する) のとおりにシークレットを追加します。

```bash
cp server/.env.example server/.env
```

### `ADMIN_JWT_SECRET is not set`

**原因：** 必須のシークレットが空なので、バックエンドが停止と再試行を繰り返しています。

**解決方法：** `openssl rand -hex 32` を実行し、結果を `server/.env` の `ADMIN_JWT_SECRET=` の後ろに貼り付けて、`make start` を実行します。

### Docker に接続するときに `permission denied` と表示される

**原因：** Linux では、決められたユーザーだけが Docker を使えます。

**解決方法：** 自分をそのグループに追加し、一度ログアウトしてからログインし直します。コンピューターを完全に操作できる権限を与えることになるので、信頼できる人だけを追加してください。

```bash
sudo usermod -aG docker $USER
```

### `Cannot connect to the Docker daemon`

**原因：** Docker が動いていません。

**解決方法：** Docker Desktop を開き、実行中と表示されるまで待ちます。Linux サーバーでは、`sudo systemctl start docker` を実行します。

### `port is already allocated`

**原因：** 別のプログラムが同じポートを使っています。ポートは部屋番号のようなもので、1 つの番号を使えるプログラムは 1 つだけです。url.vet には 8080 と 3000 が必要です。

**解決方法：** 多くの場合、もう一方の url.vet（開発版または通常版）が使っています。`make down` と `make dev-down` で両方を止めてから、もう一度試してください。それでも解決しないときは、`docker ps` を実行し、一覧から `8080` や `3000` を探します。

### 設定を変えたのに何も変わらない

**原因：** 設定は url.vet をビルドするときにコピーされるため、再起動だけでは反映されません。

**解決方法：** `make start` を実行すると、ビルドし直されます。

## ウェブサイトは開くが、チェックに失敗する

まず、バックエンドが動いているか確認します。

```bash
curl http://localhost:8080/health
```

`{"status":"ok"}` と表示されないときは、ログを見てください。表示されるなら、ウェブサイトがバックエンドに接続できていません。原因を調べるには、ウェブサイトを開いて `F12` を押し、**Network**（ネットワーク）タブを選んで、リンクをチェックします。失敗したリクエストは赤く表示されます。

### サイトはインターネット上にあるのに、赤いリクエストの宛先が `localhost` になっている

**原因：** ウェブサイトに API のアドレスが設定されていないため、訪問者それぞれのコンピューターの中を探しに行っています。

**解決方法：** `web/website/.env` にアドレスを書き、`make start` を実行します。[デプロイ](deployment.md#1-クローンと設定)をご覧ください。

### `CORS` または `403` と表示される

**原因：** バックエンドは、リストにあるウェブサイトからのリクエストだけを受け付けます。自分のウェブサイトがそのリストに入っていません。

**解決方法：** `server/.env` の `CORS_ALLOWED_ORIGINS` に、`https://yourdomain.com` のようなウェブサイトのアドレスを設定します。`https://` を付け、最後の `/` は付けないでください。その後、`make start` を実行します。

### `mixed content` と表示される

**原因：** ウェブサイトは `https://` なのに、`http://` で始まる API のアドレスが設定されています。ブラウザはこれをブロックします。

**解決方法：** `web/website/.env` で `https://` のアドレスを使い、`make start` を実行します。

## 結果

### ページのプレビューが表示されない

プレビューは別に作られるので、判定は正しいままです。自動アクセスをブロックするウェブサイトもあるため、ときどきプレビューが出ないのは普通のことです。

プレビューが *1 つも* 出ないときは、`docker ps` を実行し、`urlvet-chrome` が一覧にあるか確認してください。なければ `make up` を実行します。

### 一部のチェックが終わらなかったと表示される

ウェブサイトやサービスの応答に時間がかかりすぎました。もう一度リンクをチェックしてください。完了しなかった結果は保存されないので、新しい結果が得られます。

どのリンクでも起こるなら、サーバーのファイアウォールが、外へ出ていく通信をブロックしているのかもしれません。url.vet には、送信用のポート 53、80、443、43 が必要です。

### 検出ルールを変えたのに、結果が変わらない

結果は 24 時間保存されます。[保存された結果を消して](maintenance.md#キャッシュの管理)から、もう一度チェックしてください。

### 判定が間違っている

申し訳ありません。結果ページの報告ボタンを使うか、リンクを添えて [GitHub でお知らせください](https://github.com/urlvet/urlvet/issues)。

## 制限

### 全員が同時に「リクエストが多すぎます」（too many requests）と表示される

**原因：** バックエンドが、すべての訪問者を 1 人だと思い込んでいます。たいていは、訪問者ではなくプロキシのアドレスを見ているためです。

**解決方法：** [クライアント IP とレート制限](configuration.md#クライアント-ip-とレート制限)をご覧ください。

### ログに `rate limiting disabled` と表示される

**原因：** バックエンドが起動時にキャッシュに接続できなかったため、リクエスト数を制限していません。

**解決方法：** `docker ps` を実行し、`urlvet-valkey` に `healthy` と表示されているか確認します。その後、バックエンドを再起動します。

```bash
docker compose -f docker/prod/docker-compose.prod.yml restart backend
```

## 管理ページ

### `admin access not configured`

まだパスワードが設定されていません。[セキュリティ](security.md#パスワードの設定)をご覧ください。

### パスワードは正しいのに拒否される

`server/.env` を開き、ハッシュが単一引用符（`'`）で囲まれているか確認してください。

```
ADMIN_PASSWORD_HASH='$argon2id$v=19$...'
```

必要なら修正し、`make start` を実行します。

## それでも解決しないとき

[Discussions](https://github.com/urlvet/urlvet/discussions) で質問してください。何をしたか、どうなると思っていたか、実際に何が起きたかを書き、ログの最後の数行を添えてください。**先にパスワードとシークレットを取り除いてください。**

セキュリティの問題を見つけたと思ったら、質問する代わりに[非公開で報告](security-policy.md)してください。

<!-- translated from docs/troubleshooting.md 417c98eb36f5 -->
