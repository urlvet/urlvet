# メンテナンス

<!-- languages -->

[English](../maintenance.md) · [中文](../zh/maintenance.md) · [Español](../es/maintenance.md) · [Português (Brasil)](../pt-BR/maintenance.md) · **日本語** · [Français](../fr/maintenance.md) · [Русский](../ru/maintenance.md) · [Deutsch](../de/maintenance.md) · [한국어](../ko/maintenance.md) · [Bahasa Indonesia](../id/maintenance.md) · [Türkçe](../tr/maintenance.md) · [Tiếng Việt](../vi/maintenance.md)

<!-- /languages -->

このページでは、自分で運用する url.vet を良い状態に保つための作業を説明します。バックアップ、アップデート、ログ、古い結果の削除です。

url.vet は、ほとんど手がかかりません。このページの作業を 1 つだけ行うなら、[バックアップ](#バックアップと復元)を取ってください。

| 作業 | 頻度 |
|---|---|
| [バックアップを取る](#バックアップと復元) | 毎週、および大きなアップデートの前 |
| [url.vet をアップデートする](#アップデート) | 新しいバージョンが出たとき |
| [古いログを削除する](#古いログを削除する) | 一度設定すれば、後は何もしなくて大丈夫です |
| [人気サイトのリストを更新する](#ドメインランキングのリスト) | 数か月ごと |

コマンドは、サーバーの `urlvet` フォルダで実行してください。

---

## バックアップと復元

### バックアップするもの

| 対象 | 場所 | バックアップするか |
|---|---|---|
| 設定 | `server/.env`、`docker/prod/.env`、`web/website/.env` | **する。** パスワードが入っているので、コピーは人に見られない場所に保管してください |
| 利用者からの報告、ログ、脅威リスト | `prod_backend_data` という Docker ボリューム | **する。** 報告は、失うと元に戻せません |
| 保存された結果 | `prod_valkey_data` という Docker ボリューム | しない。リンクがチェックされるたびに、また増えていきます |

「Docker ボリューム」とは、Docker が管理してくれる保存場所です。

### バックアップを作る

まず、ボリュームの名前を確認します。

```bash
docker volume ls
```

`prod_backend_data` を探してください。名前が違う場合は、以下のコマンドでその名前を使います。これは重要です。名前を間違えても Docker はエラーを出さず、黙って空のボリュームを作り、それをバックアップしてしまいます。

次に、すべてを 1 つのファイルに保存します。

```bash
docker run --rm \
  -v prod_backend_data:/data:ro \
  -v "$PWD":/backup \
  alpine tar czf /backup/urlvet-data-$(date +%Y%m%d).tar.gz -C /data .
```

今いるフォルダに、`urlvet-data-20260131.tar.gz` のようなファイルができます。空でないことを確認します。

```bash
tar tzf urlvet-data-$(date +%Y%m%d).tar.gz | head
```

`./feeds/` のような名前が表示されるはずです。報告が届いたことがあれば、`./reports.jsonl` も表示されます。ファイルは別のコンピューターにコピーしてください。同じサーバーに置いたバックアップは、サーバーが壊れたときに役に立ちません。

### バックアップを復元する

今あるファイルを、バックアップのファイルで置き換えます。`YYYYMMDD` はバックアップの日付に変えてください。

```bash
docker stop urlvet-backend
docker run --rm \
  -v prod_backend_data:/data \
  -v "$PWD":/backup:ro \
  alpine tar xzf /backup/urlvet-data-YYYYMMDD.tar.gz -C /data
docker start urlvet-backend
```

---

## アップデート

```bash
git pull
make start
```

先に[デプロイの「アップデート」](deployment.md#6-アップデート)を読み、確認することを把握しておいてください。

ページのプレビューを撮る Chrome ブラウザは、別に更新します。新しいバージョンではセキュリティの問題が修正されるので、ときどき更新してください。

```bash
docker pull chromedp/headless-shell:latest
docker compose -f docker/prod/docker-compose.prod.yml up -d chrome
```

---

## キャッシュの管理

「キャッシュ」は、url.vet が最近の結果を覚えておく場所です。そのため、同じリンクをもう一度チェックするとすぐに結果が出ます。キャッシュの中身は、時間がたつと自動で消えます。検出方法を変更して、違いをすぐに確かめたいときは、自分で消してください。

### 簡単な方法

ウェブサイトの `/admin` を開いてログインし、**Cache**（キャッシュ）タブに移動します。結果は 1 件だけでも、まとめてでも削除できます。削除しても問題はなく、url.vet がリンクをチェックし直すだけです。

### コマンドラインで行う方法

`jq` という小さなツールが必要です（`sudo apt install jq`）。まず、自分の管理者パスワードを使ってログインします。

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" \
  -d '{"password":"your-password"}' | jq -r '.token')
```

次に、すべて削除します。

```bash
curl -X DELETE http://localhost:8080/api/v1/admin/cache \
  -H "Authorization: Bearer $TOKEN"
```

または、1 つのリンクの結果だけを削除します。

```bash
curl -X DELETE "http://localhost:8080/api/v1/admin/cache/analyze_result:https://example.com" \
  -H "Authorization: Bearer $TOKEN"
```

### 覚えておく時間

| 内容 | 時間 | キャッシュ内の名前 |
|---|---|---|
| 完了した結果 | 24 時間 | `analyze_result:` |
| ドメインの登録情報（古さ、登録会社） | 24 時間 | `whois_lookup:` |
| セキュリティ証明書 | 24 時間 | `tls_combined:` |
| 人気ランキング | 24 時間 | `domain_rank:` |
| ページの内容 | 3 時間 | `content_check:` |
| リダイレクトとページの状態 | 3 時間 | `http_combined:` |
| DNS レコード | 3 時間 | `dns_validity:` |
| IP アドレス | 3 時間 | `ip_resolution:` |
| PhishTank の回答（リストが読み込まれていない間だけ問い合わせます） | 3 時間 | `phishtank:` |
| Google Safe Browsing | 1 時間 | `safe_browsing:` |
| Google Web Risk | 1 時間 | `webrisk:` |

開発者の方は、`server/internal/constants/ttls.go` でこれらの時間を変更できます。

### キャッシュの中を見る

開発者向けです。次のコマンドで、キャッシュ専用のコマンドラインを開きます。

```bash
docker exec -it urlvet-valkey redis-cli
```

```
SCAN 0 MATCH analyze_result:* COUNT 100      保存された結果を探す
TTL "analyze_result:https://example.com"     消えるまでの秒数
DEL "analyze_result:https://example.com"     削除する
INFO memory                                  使っているメモリの量
```

---

## ログの管理

ログは、url.vet が動作中に書き出すメッセージです。何か問題が起きたとき、原因を調べるのに役立ちます。プライバシーを守るため、IP アドレスとリンクの全体は記録しません。

### ログを見る

```bash
make logs          # 終了するには Ctrl+C を押す
```

### ログファイル

`server/.env` で `LOG_DIR=data/logs` を設定すると、url.vet は 1 日に 1 つずつログファイルも保存します。今日のログを読むには、次を実行します。

```bash
docker exec urlvet-backend sh -c 'cat data/logs/$(date -u +%Y-%m/%d).log'
```

すべてのログを今いるフォルダにコピーするには、次を実行します。

```bash
docker cp urlvet-backend:/app/data/logs ./urlvet-logs
```

サーバーでは、必ず `data/logs` を使ってください。ほかの場所に保存したファイルは、次のアップデートで失われます。開発版では `LOG_DIR=logs` も使え、その場合は `server/logs/` に保存されます。

### 古いログを削除する

url.vet がログファイルを削除することはないので、ディスクは少しずつ埋まっていきます。次のコマンドは、30 日より古いファイルを削除します。

```bash
docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

毎晩 3 時に自動で実行するには、`crontab -e` を実行し、最後に次の行を追加します。

```cron
0 3 * * * docker exec urlvet-backend find data/logs -name '*.log' -mtime +30 -delete
```

Docker も自分用にメッセージのコピーを保存しており、こちらも増えていきます。[Docker のログ設定](https://docs.docker.com/engine/logging/configure/)で上限を決められます。

---

## すべて正常に動いているか確認する

```bash
# バックエンドは応答するか。{"status":"ok"} と表示されるはず
curl http://localhost:8080/health

# 4 つの部分はすべて動いているか
docker compose -f docker/prod/docker-compose.prod.yml ps

# メモリと CPU をどれだけ使っているか
docker stats --no-stream
```

---

## データファイルの更新

url.vet の判定の一部は、リンクをリストと照合して行われます。

### 脅威リスト

既知のフィッシングリンクとマルウェアのリンクのリストです。**自動で更新される**ので、何もする必要はありません。最後に更新された時刻を見るには、次を実行します。

```bash
docker logs urlvet-backend 2>&1 | grep "threat feed"
```

ダウンロードに失敗した場合、url.vet は前回のリストを使い続け、30 分後にもう一度試します。すぐにダウンロードし直したいときは、リストのファイルを削除して再起動します。URLhaus の例は次のとおりです。

```bash
docker exec urlvet-backend rm data/feeds/urlhaus.txt
docker restart urlvet-backend
```

PhishTank では、これを何度も繰り返さないでください。キーがない場合、1 日に数回しかダウンロードできません。

### ドメインランキングのリスト

人気の高いウェブサイト上位 100 万件のリストで、[Tranco](https://tranco-list.eu) が提供しています。人気のあるサイトは、フィッシングである可能性が低くなります。最新のリストを入手するには、次を実行します。

```bash
make update-ranks
make start-b
```

1 つ目のコマンドは、リストをダウンロードして確認します。2 つ目は、そのリストを入れてバックエンドをビルドし直します。古いランキングは、最長 1 日キャッシュに残ることがあります。

### ブランドのリスト

ここから先は、開発者向けの内容です。

ブランドのリストは、有名な会社のふりをするページを url.vet が見つけるのに役立ちます。500 以上のブランドが入っており、`server/internal/constants/brands.go` にあります。変更したら、`make start-b` でビルドし直してください。開発版は自動で読み込み直します。

それぞれのブランドに、次の項目を設定できます。

- `TitleKeywords`：どこに出てきても、ページがそのブランドを名乗っているとみなす語句（"paypal"、"banco santander"、"vodafone login"）
- `Names`：普通のサイトでも使われる短い名前（"vodafone"、"amazon"）。ログインや支払いを求めるページと、無料ホスティングのページでだけ数えます。ブランド名が日常の言葉、地名、商品の種類の名前でもある場合は、`TitleKeywords` ではなくこちらに入れてください
- `OfficialDomains`：ブランドの主なドメイン。国ごとのドメインも含みます。漏れがあると、本物のサイトが偽物に見えてしまいます。url.vet は、ここにある名前がほかのドメインの中に含まれていないかも調べるので、名前がブランドそのものであるドメインだけを入れてください
- `AlsoOfficial`：Google の `research.google` のような、ブランドのその他のドメイン。ブランド自身のものとして扱いますが、その名前をほかの場所で探すことはしません。"research" のように、名前が普通の単語であるドメインはここに入れてください
- `Platforms`：Google の `blogspot.com` のように、ブランドが誰にでも公開の場を提供している場所。そこにあるページは、ブランド自身のものとは数えません
- `ExactTitles`：ブランドのログインページで使われる、ページタイトルの全体。一般的すぎるため、長いタイトルの一部としては照合できないもの（"Sign in to your account" は Microsoft のタイトルです）
- `TitlePatterns`：決まった形のタイトルを見つけるための正規表現（"<名前> :: Steam Profile"）
- `OwnNames`：`sparkasse-hannover.de` のように、加盟する組織がそれぞれのドメインを持つグループのための項目

ブランドの変更は、すでに保存されているページの内容にも適用されます。ただし、完了した結果は、消さない限り最長 24 時間そのまま残ります。

綴りを変えた名前（タイポスクワッティング）を探すときは、このリストではなく、ランキングのリストの人気上位 5,000 サイトを使います。

### ホスティング、短縮リンク、アップロード先のリスト

これも `server/internal/constants/` にあります。

- `trusted_hosting_platforms.go` と `customer_site_hosts.go` — サブドメインが顧客のものになるサービス。顧客のサイトが、提供元のランキングやドメインの古さを引き継ぐことはありません。Public Suffix List に載っていない提供元は、ここに追加してください。`ProviderSubdomains` は、提供元自身のサブドメイン（`account.squarespace.com`）を提供元のものとして扱います。`IPHostnameServices`（これも `customer_site_hosts.go` にあります）は、IP アドレスを表す名前（`1-2-3-4.sslip.io` や、cPanel の `cprapid.com`）で、IP アドレスそのものと同じように採点します
- `provider_service_hosts.go` — それらのサフィックスにある、提供元自身のエンドポイント
- `user_upload_hosts.go` — 誰でもファイルをアップロードできる場所
- `url_shorteners.go` — 短縮リンクのサービス。`ShortLinkPaths` は、一部のパスだけがリダイレクトするサイト用です（メールのクリック計測、Flowcode の QR コード）。`UserPageHosts` は、利用者ごとのページをパスの下に置くサービス用で（`linktr.ee/someone`）、そのページはサービスのランキングを引き継ぎません

リストから漏れている提供元を見つけるには、フィッシングのフィードを上位 100 万件のランキングのリストと照合します。ランキングに載っているドメインのうち、フィードの中で、さまざまなサブドメインや短くてランダムなパスが多く見られるものを探してください。

<!-- translated from docs/maintenance.md 4b1fcdfd6f2e -->
