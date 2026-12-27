# セットアップ

<!-- languages -->

[English](../setup.md) · [中文](../zh/setup.md) · [Español](../es/setup.md) · [Português (Brasil)](../pt-BR/setup.md) · **日本語** · [Français](../fr/setup.md) · [Русский](../ru/setup.md) · [Deutsch](../de/setup.md) · [한국어](../ko/setup.md) · [Bahasa Indonesia](../id/setup.md) · [Türkçe](../tr/setup.md) · [Tiếng Việt](../vi/setup.md)

<!-- /languages -->

このページでは、自分のパソコンで url.vet を動かす方法を説明します。プログラマーでなくても大丈夫です。コマンドを 1 つずつコピーし、ターミナルに貼り付けて Enter キーを押すだけです。

かかる時間は 10 分ほどで、そのほとんどはダウンロードの待ち時間です。

> **リンクをチェックしたいだけですか？** それなら、この作業は必要ありません。[url.vet](https://url.vet) を開いてください。
>
> **インターネット経由でほかの人にも使ってもらいたいですか？** その場合は、代わりに[デプロイ](deployment.md)の手順に従ってください。

## 始める前に

次のものが必要です。

- **ターミナル：** コマンドを入力するウィンドウです。Mac では「ターミナル」というアプリを開きます。Linux では「Terminal」「端末」「Console」といった名前のアプリを探してください。
- **Docker：** url.vet と必要なものをまとめて動かしてくれる、無料のプログラムです。部品を 1 つずつインストールする手間が省けます。[Docker Desktop](https://docs.docker.com/get-started/get-docker/) を入手し、一度起動してください。
- **git**、**make**、**openssl** という 3 つの小さなツール。Mac では、初めて使うときにインストールするか尋ねられます。Linux や WSL では、`sudo apt install git make openssl` を実行します。
- **約 1 GB の空きメモリ。**

**Windows の場合、** 必要なのは Docker Desktop と [git](https://git-scm.com/downloads/win) だけです。下の手順の代わりに、[Windows で実行する](#windows-で実行する)に従ってください。

Docker の準備ができているか確認するには、次を実行します。

```bash
docker compose version
```

`v2` 以上で始まるバージョン番号が表示されるはずです。エラーが出たら、Docker Desktop を起動してからもう一度試してください。

## 実行する

### 手順 1：url.vet をダウンロードする

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

1 行目で、url.vet を `urlvet` というフォルダにダウンロードします。2 行目で、そのフォルダに移動します。以降のコマンドは、すべてこのフォルダで実行してください。

### 手順 2：設定ファイルを作る

```bash
cp server/.env.example server/.env
cp docker/prod/.env.sample docker/prod/.env
```

`.env` という名前のファイルには、設定とパスワードが入ります。このコマンドは、見本をコピーして自分用のファイルを作ります。この手順を飛ばすと、次からの手順が失敗します。

### 手順 3：シークレットを 2 つ追加する

url.vet には、長くてランダムなパスワードが 2 つ必要です。覚えたり、手で入力したりすることはありません。次のコマンドで 1 つ作れます。

```bash
openssl rand -hex 32
```

`9f2c1e…` のような文字列が表示されます。2 回実行して別々のものを 2 つ用意し、次の場所に入れます。

| 開くファイル | 探す行 | 何を守るか |
|---|---|---|
| `server/.env` | `ADMIN_JWT_SECRET=` | 管理ページへのログイン |
| `docker/prod/.env` | `CACHE_PASSWORD=` | キャッシュ（url.vet が最近の結果を保存する場所） |

それぞれ、`=` のすぐ後ろに、空白を入れずに貼り付けます。

```
ADMIN_JWT_SECRET=9f2c1e…
```

テキストエディターは何でもかまいません。ターミナルで編集する場合は、`nano server/.env` を実行して書き換え、`Ctrl+O` と `Enter` で保存し、`Ctrl+X` で閉じます。

`server/.env` にも `CACHE_PASSWORD=` という行がありますが、こちらは空のままにしてください。ほかに変更するところはありません。

### 手順 4：起動する

```bash
make start
```

初回は数分かかります。`Production started` と表示されたら、起動は完了です。

### 手順 5：動作を確認する

ブラウザで **[localhost:3000](http://localhost:3000)** を開き、リンクをチェックしてみましょう。`localhost` は「このコンピューター」という意味なので、このアドレスを開けるのは自分だけです。

ページが開かないときや、チェックに失敗するときは、[トラブルシューティング](troubleshooting.md)をご覧ください。

## Windows で実行する

Docker Desktop を開き、起動するまで待ちます。次に、スタートメニューから **PowerShell** を開き、以下のコマンドを実行します。

**1. url.vet をダウンロードし、設定ファイルを作ります。**

```powershell
git clone https://github.com/urlvet/urlvet.git
cd urlvet
copy server/.env.example server/.env
copy docker/prod/.env.sample docker/prod/.env
```

**2. シークレットを 2 つ作ります。** 次のコマンドを 2 回実行します。毎回、長くてランダムなパスワードが表示されます。

```powershell
docker run --rm alpine/openssl rand -hex 32
```

**3. シークレットを保存します。** それぞれのファイルをメモ帳で開き、`=` のすぐ後ろにシークレットを 1 つ貼り付けて保存します。

```powershell
notepad server/.env
notepad docker/prod/.env
```

1 つ目のファイルでは `ADMIN_JWT_SECRET=` の行、2 つ目のファイルでは `CACHE_PASSWORD=` の行です。

**4. url.vet を起動します。** 初回は数分かかります。

```powershell
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
```

**5. ブラウザで [localhost:3000](http://localhost:3000) を開き、** リンクをチェックしてみましょう。

このドキュメントで使っている `make` コマンドは、Windows にはありません。代わりに、`urlvet` フォルダで次のコマンドを使ってください。

| このコマンドの代わりに | これを実行 |
|---|---|
| `make start` | `docker compose -f docker/prod/docker-compose.prod.yml up -d --build` |
| `make up` | `docker compose -f docker/prod/docker-compose.prod.yml up -d` |
| `make down` | `docker compose -f docker/prod/docker-compose.prod.yml down` |
| `make logs` | `docker compose -f docker/prod/docker-compose.prod.yml logs -f` |

コードを変更する予定なら、[WSL](https://learn.microsoft.com/windows/wsl/install) をインストールしてください。Linux のターミナルが使えるようになり、このドキュメントのコマンドがすべて動きます。

## 普段の使い方

| やりたいこと | 実行するコマンド |
|---|---|
| url.vet を停止する（データは残ります） | `make down` |
| もう一度起動する | `make up` |
| 動作の様子を見る | `make logs`（終了するには `Ctrl+C`） |
| 設定ファイルの変更を反映する | `make start` |
| 最新バージョンにする | `git pull` の後に `make start` |

> **`make clean` に注意してください。** 利用者から届いた報告を含め、url.vet のデータを削除します。さらに、*ほかの* Docker プロジェクトの使われていないデータも消します。url.vet を止めるには `make down` を使ってください。

### 管理ページを有効にする（任意）

管理ページでは、最近のチェックと利用者からの報告を確認できます。使うには、[管理者パスワードを設定](security.md#パスワードの設定)してから、[localhost:3000/admin](http://localhost:3000/admin) を開きます。

---

## 開発者向け

ここから先は、url.vet のコードを変更したい方のための説明です。

### 開発

開発版は、コードを編集すると自動で更新されます。キャッシュのパスワードには、専用の設定ファイルを使います。

```bash
cp docker/dev/.env.sample docker/dev/.env      # その後、このファイルに CACHE_PASSWORD を設定する
make dev-start
```

[手順 2](#手順-2設定ファイルを作る) の `server/.env` も使います。`ADMIN_JWT_SECRET` も必要です。

| | アドレス |
|---|---|
| ウェブサイト | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| API のテストページ（Swagger） | http://localhost:8080/swagger/index.html |

開発版と通常版はどちらもポート 8080 を使うので、片方を止めてからもう片方を起動してください。`server/.env` を変更したら、`make dev-restart` を実行します。

### Docker を使わない場合

[Go](https://go.dev/dl/)（`server/go.mod` に書かれているバージョン）、[Air](https://github.com/air-verse/air)、[Node.js](https://nodejs.org) 24 と、パソコンで動いている Redis または Valkey が必要です。

バックエンドが設定ファイルを読み込むのは、Docker の中だけです。Docker を使わない場合は、先に設定をターミナルに読み込んでください。

1 つ目のターミナルで、バックエンドを起動します。

```bash
set -a; . server/.env; set +a
export CACHE_ADDR=localhost:6379
make local-run-backend
```

2 つ目のターミナルで、ウェブサイトを起動します。

```bash
cd web/website && npm install && cd ../..
make local-run-frontend
```

ページのプレビューには、パソコンに入っている Chrome または Chromium を使います。Redis や Valkey が動いていなくてもチェックはできますが、結果は保存されず、リクエスト数の制限もなくなります。

### コマンド一覧

すべてのコマンドは `make help` で確認できます。主なものは次のとおりです。

| コマンド | 動作 |
|---|---|
| `make start` / `make dev-start` | ビルドして起動する |
| `make up` / `make dev-up` | ビルドせずに起動する |
| `make down` / `make dev-down` | 停止する |
| `make logs` / `make dev-logs` | ログを表示する |
| `make start-b` | ウェブサイト以外をビルドして起動する |
| `make dev-restart` | 開発版を再起動する |
| `make ps` | 開発版のコンテナを一覧表示する |
| `make sh-backend` | 開発版のバックエンドの中でターミナルを開く |
| `make doctor` | Docker と Go がインストールされているか確認する |
| `make ci` | すべてのチェックとテストを実行する。[テスト](testing.md)を参照 |

### make を使わない場合

`make` をインストールできない場合は、代わりに次のコマンドを使います。

```bash
# 通常版：起動、ログの表示、停止
docker compose -f docker/prod/docker-compose.prod.yml up -d --build
docker compose -f docker/prod/docker-compose.prod.yml logs -f
docker compose -f docker/prod/docker-compose.prod.yml down

# 開発版：起動、ログの表示、停止
docker compose -f docker/dev/docker-compose.dev.yml up -d --build
docker compose -f docker/dev/docker-compose.dev.yml logs -f
docker compose -f docker/dev/docker-compose.dev.yml down
```

### Chrome 拡張機能

[拡張機能のガイド](chrome-extension.md)をご覧ください。

<!-- translated from docs/setup.md ca901f71b7a0 -->
