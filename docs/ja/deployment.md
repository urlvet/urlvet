# デプロイ

<!-- languages -->

[English](../deployment.md) · [中文](../zh/deployment.md) · [Español](../es/deployment.md) · [Português (Brasil)](../pt-BR/deployment.md) · **日本語** · [Français](../fr/deployment.md) · [Русский](../ru/deployment.md) · [Deutsch](../de/deployment.md) · [한국어](../ko/deployment.md) · [Bahasa Indonesia](../id/deployment.md) · [Türkçe](../tr/deployment.md) · [Tiếng Việt](../vi/deployment.md)

<!-- /languages -->

このページでは、url.vet をサーバーに置き、自分のウェブアドレスと安全な `https://` 接続でほかの人にも使ってもらう方法を説明します。

かかる時間は 1 時間ほどです。サーバーでコマンドを入力しますが、すべてこのページからコピーできます。自分のパソコンで使うだけなら、代わりに[セットアップ](setup.md)の手順に従ってください。

## 必要なもの

- **サーバー。** 常に電源が入っているコンピューターで、DigitalOcean や Hetzner などの会社から借ります。Ubuntu 22.04（または Debian 12）以降で、メモリが 2 GB 以上のものを選んでください。
- **ドメイン名。** `yourdomain.com` のような名前です。
- **Docker** のバージョン 24 以降（サーバーに入れます）。[Docker の手順](https://docs.docker.com/engine/install/)に従ってください。
- **git**、**make**、**openssl**： `sudo apt install -y git make openssl`

### ドメインをサーバーに向ける

アドレスは 2 つ必要です。1 つはウェブサイト用、もう 1 つはチェックを行うバックエンド用です。

| アドレス | 用途 |
|---|---|
| `yourdomain.com` | ウェブサイト |
| `api.yourdomain.com` | バックエンド（API） |

ドメインの管理画面で DNS 設定を開き、それぞれのアドレスに **A レコード**を追加して、値にサーバーの IP アドレスを入れます。反映されるまで、数分から 1 時間ほどかかることがあります。

このページに出てくる `yourdomain.com` は、すべて自分のドメインに置き換えてください。

---

## 1. クローンと設定

`ssh` でサーバーに接続し、url.vet をダウンロードします。

```bash
git clone https://github.com/urlvet/urlvet.git
cd urlvet
```

**バックエンドの設定ファイルを作ります。**

```bash
cp server/.env.example server/.env
```

`nano server/.env` で開き、次の 5 行を変更します。ほかの行はそのままにしてください。保存するには `Ctrl+O`、続けて `Enter` を押します。閉じるには `Ctrl+X` を押します。

```env
ENV=PROD
CORS_ALLOWED_ORIGINS=https://yourdomain.com
ADMIN_PASSWORD_HASH='<パスワードのハッシュ>'
ADMIN_JWT_SECRET=<ランダムなシークレット>
LOG_DIR=data/logs
```

| 設定 | 入れる値 |
|---|---|
| `ENV` | `PROD`。本番のサーバー用です |
| `CORS_ALLOWED_ORIGINS` | ウェブサイトのアドレス。`https://` を付け、最後の `/` は付けません |
| `ADMIN_PASSWORD_HASH` | 管理者パスワードを、元に戻せない形に変換したもの。[作り方](security.md#パスワードの設定)をご覧ください |
| `ADMIN_JWT_SECRET` | `openssl rand -hex 32` の出力 |
| `LOG_DIR` | `data/logs`。アップデートしてもログが残ります |

**キャッシュのパスワードを作ります。** 次のコマンドは、ランダムなパスワードを作って保存します。

```bash
echo "CACHE_PASSWORD=$(openssl rand -hex 32)" > docker/prod/.env
```

**ウェブサイトにバックエンドの場所を教えます。**

```bash
echo "PUBLIC_BASE_URL=https://api.yourdomain.com/api/v1" > web/website/.env
```

この手順は飛ばさないでください。設定しないと、ウェブサイトは開いても、すべてのチェックが失敗します。

**脅威リストを増やします（任意）。** url.vet は、既知のフィッシングリンクを集めた PhishTank のリストを最初から使っています。無料のキーを使えば、ほかのリストも追加できます。[脅威フィード](configuration.md#脅威フィードこれも-serverenv)をご覧のうえ、誰が使ってよいか、それぞれの規約を確認してください。

> **シークレットは外に出さないでください。** 設定は、url.vet をビルドするときに Docker イメージへコピーされます。バックエンドのイメージを、Docker Hub のような公開の場所にアップロードしないでください。

---

## 2. スタックの起動

```bash
make start
```

初回は数分かかります。コンテナと呼ばれる 4 つの部分が起動します。ウェブサイト、バックエンド、キャッシュ、そしてページのプレビューを撮る Chrome ブラウザです。

4 つすべてが動いているか確認します。

```bash
docker compose -f docker/prod/docker-compose.prod.yml ps
```

`urlvet-web`、`urlvet-backend`、`urlvet-valkey`、`urlvet-chrome` が表示されるはずです。次に、バックエンドが応答するか確認します。

```bash
curl http://localhost:8080/health
```

`{"status":"ok"}` と表示されれば成功です。表示されないときは、[トラブルシューティング](troubleshooting.md)をご覧ください。

---

## 3. リバースプロキシ（Caddy）

url.vet は動き始めましたが、まだサーバーの中だけです。「リバースプロキシ」は玄関のようなものです。ウェブアドレスに来た訪問者を迎え、安全な `https://` 接続を用意して、url.vet に取り次ぎます。

おすすめは [Caddy](https://caddyserver.com) です。セキュリティ証明書の取得と更新を自動で行ってくれます。

**Caddy をインストールします。** Docker の中ではなく、サーバー本体に入れてください。

```bash
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt install caddy
```

**2 つのアドレスを Caddy に教えます。** `sudo nano /etc/caddy/Caddyfile` で設定を開き、もとの内容を消してから、次の内容を貼り付けます。ドメインは自分のものに置き換えてください。

```
yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080
}
```

**新しい設定を読み込みます。**

```bash
sudo systemctl reload caddy
```

`https://yourdomain.com` を開き、リンクをチェックしてみましょう。最初のアクセスでは、Caddy が証明書を取得するため、数秒かかることがあります。

続いて、[ファイアウォールを設定](#5-ファイアウォール)します。Cloudflare を使っていなければ、次の部分は飛ばしてください。

### Cloudflare を使う場合

この設定が必要なのは、Cloudflare をオレンジ色の雲がオンの状態で使っている場合だけです。

**理由：** オンにすると、訪問者は Cloudflare を経由してサーバーに届くため、Caddy から見えるのは訪問者ではなく Cloudflare のアドレスになります。url.vet はアドレスごとにリクエスト数を制限しているので、見知らぬ人どうしが 1 つの制限を共有し、お互いを締め出してしまいます。次の設定は、訪問者それぞれの本当のアドレスを url.vet に伝えます。

Caddyfile 全体を次の内容にしてください。Caddy 2.7 以降が必要です。

```
{
    servers {
        # Cloudflare の範囲（https://www.cloudflare.com/ips/ より）。めったに
        # 変わらないが、アップグレード時にはこのページを確認すること。
        trusted_proxies static 173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22 2400:cb00::/32 2606:4700::/32 2803:f800::/32 2405:b500::/32 2405:8100::/32 2a06:98c0::/29 2c0f:f248::/32
        client_ip_headers CF-Connecting-IP
    }
}

yourdomain.com {
    reverse_proxy localhost:3000
}

api.yourdomain.com {
    reverse_proxy localhost:8080 {
        # {client_ip} は、Cloudflare からのリクエストでは CF-Connecting-IP、
        # それ以外では接続元のアドレスになる。そのため、サーバーに直接
        # 送られたリクエストが別の IP を名乗ることはできない。
        header_up X-Forwarded-For {client_ip}
    }
}
```

その後、`sudo systemctl reload caddy` を実行します。url.vet 側で変更するものはありません。

- **この構成では `TRUSTED_PLATFORM=cloudflare` を設定しないでください。** サーバーに直接接続する人が、アドレスを偽れるようになってしまいます。
- Cloudflare のアドレス一覧はめったに変わりませんが、アップデートするときに [Cloudflare のページ](https://www.cloudflare.com/ips/)と見比べてください。[caddy-cloudflare-ip](https://github.com/WeidiDeng/caddy-cloudflare-ip) モジュールを入れて Caddy をビルドすれば、`trusted_proxies cloudflare` と書くだけで一覧が自動で最新に保たれます。

---

## 4. Nginx を使う場合

Caddy を使うなら、ここは飛ばしてください。すでに nginx を使っている場合は、代わりに次の設定を使います。

```nginx
server {
    listen 80;
    server_name yourdomain.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

server {
    listen 443 ssl;
    server_name api.yourdomain.com;

    ssl_certificate     /etc/letsencrypt/live/api.yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.yourdomain.com/privkey.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        # 必須。これがないと、nginx はクライアントが送ってきた X-Forwarded-For を
        # そのまま渡し、バックエンドはそれを最初に読んでしまう。
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

証明書は、無料の [Certbot](https://certbot.eff.org) で取得します。

```bash
sudo certbot --nginx -d yourdomain.com -d api.yourdomain.com
```

**Cloudflare を使っている場合は、** nginx にも訪問者の本当のアドレスを教える必要があります。nginx の [realip モジュール](https://nginx.org/en/docs/http/ngx_http_realip_module.html)を使い、[Cloudflare の範囲](https://www.cloudflare.com/ips/)ごとに `set_real_ip_from` の行を 1 つずつ追加してから、`real_ip_header CF-Connecting-IP;` を加えます。

---

## 5. ファイアウォール

ファイアウォールは、サーバーのどの「ポート」（扉のようなもの）をインターネットに開くかを決めます。訪問者に必要なのは **80** と **443** の 2 つだけです。自分がサーバーに接続するために **22** も必要です。それ以外はすべて閉じてください。

**ホスティング会社の管理画面にあるファイアウォールを使ってください。** ポート 22、80、443 への受信（外から入ってくる通信）を許可し、残りはブロックします。送信（外へ出ていく通信）は開けたままにします。url.vet は、チェックするサイトにアクセスする必要があるからです。

> **Linux 自体のファイアウォール（UFW）では不十分です。** Docker は UFW を迂回するため、UFW が「閉じている」と表示していても、ポート 8080 と 3000 は開いたままです。

ホスティング会社にファイアウォールがない場合は、`docker/prod/docker-compose.prod.yml` でこの 2 つのポートを閉じます。`"8080:8080"` を `"127.0.0.1:8080:8080"` に、`"3000:80"` を `"127.0.0.1:3000:80"` に変更し、`make start` を実行してください。Caddy や nginx は同じサーバーにあるので、これまでどおり接続できます。後で `git pull` がこのファイルについてエラーを出したら、`git stash`、`git pull`、`git stash pop` の順に実行すれば、変更を残したまま更新できます。

Docker 以外のものを守るために、UFW を併用することもできます。先にポート 22 を許可してください。そうしないと、自分がサーバーに入れなくなります。

```bash
sudo ufw allow 22/tcp    # 自分がサーバーに接続するため
sudo ufw allow 80/tcp    # http
sudo ufw allow 443/tcp   # https
sudo ufw enable
```

**`TRUSTED_PLATFORM` を使う場合は、そのプラットフォームだけがバックエンドに接続できるようにしてください。たとえば、その IP 範囲だけを許可するファイアウォールを使います。** ほとんどの方はこの設定を使いません。これは、サーバーに Caddy や nginx を置かず、Cloudflare などのサービスがバックエンドに直接接続する場合のためのものです。Cloudflare の場合は、[Cloudflare のアドレス](https://www.cloudflare.com/ips/)からのみ、ポート 80 と 443 への接続を許可します。そうしないと、サーバーの IP アドレスを見つけた人が自分のアドレスを偽り、リクエスト制限をすり抜けられてしまいます。

---

## 6. アップデート

1. [変更履歴](../../CHANGELOG.md)（英語）で新しい点を確認します。
2. `0.4` から `0.5` のように、バージョンの真ん中の数字が変わるときは、先に[バックアップを取って](maintenance.md#バックアップと復元)ください。このようなバージョンでは、設定の変更が必要になることがあります。
3. アップデートします。

```bash
git pull
make start
```

再起動の間、サイトは少しだけ使えなくなります。

バックエンドだけを更新するには、次を実行します。

```bash
docker compose -f docker/prod/docker-compose.prod.yml up -d --build backend
```

---

## 7. モニタリング

url.vet が今何をしているかを見るには、次を実行します。終了するには `Ctrl+C` を押します。

```bash
make logs
```

サーバーのグラフを描くために [Prometheus](https://prometheus.io) を使っているなら、`http://localhost:8080/metrics` から url.vet の数値を読み取れます。このアドレスが使えるのは、サーバー自身かプライベートネットワークからだけです。それ以外の人には「見つかりません」のページが表示されます。数値の一覧は[パフォーマンスのページ](performance.md#prometheus-メトリクス)にあります。

## 次のステップ

- [メンテナンス](maintenance.md)：バックアップ、ログ、保存された結果の削除
- [トラブルシューティング](troubleshooting.md)：うまく動かないとき

<!-- translated from docs/deployment.md 9452ddd9fb4c -->
