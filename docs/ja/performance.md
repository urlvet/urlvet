# パフォーマンス

<!-- languages -->

[English](../performance.md) · [中文](../zh/performance.md) · [Español](../es/performance.md) · [Português (Brasil)](../pt-BR/performance.md) · **日本語** · [Français](../fr/performance.md) · [Русский](../ru/performance.md) · [Deutsch](../de/performance.md) · [한국어](../ko/performance.md) · [Bahasa Indonesia](../id/performance.md) · [Türkçe](../tr/performance.md) · [Tiếng Việt](../vi/performance.md)

<!-- /languages -->

このページでは、url.vet の速さ、サーバーに必要な性能、変更できる項目を説明します。

## チェックにかかる時間

| 状況 | 普段の時間 |
|---|---|
| 24 時間以内に誰かがそのリンクをチェックした | 一瞬 |
| 普通のウェブサイト | 1 秒未満から数秒 |
| 遅いウェブサイト、または登録記録の取得が遅い場合 | 最長 15 秒 |
| 短縮リンク | リンク先を見つけるため、さらに数秒 |
| 別のウェブサイトに転送するリンク | 1 サイトにつき、さらに最長 12 秒（最大 2 サイト） |

21 種類のチェックはすべて同時に実行されるので、合計時間は、いちばん遅いチェックとほぼ同じです。たいていは、ドメインの登録情報の取得か、ページの読み込みです。

15 秒たつと、url.vet は待つのをやめます。それでも結果は表示され、どのチェックが抜けているかがわかります。

ページの画像は別に作られるので、判定が遅れることはありません。

## サーバーに必要なもの

| 部分 | 普段使うメモリ |
|---|---|
| Chrome（ページのプレビュー） | 300～600 MB |
| バックエンド | 60～170 MB |
| キャッシュ | 10～512 MB。リンクがチェックされるたびに増え、上限で止まります |
| ウェブサイト | 20～50 MB |

メモリが 2 GB あるサーバーなら余裕があります。誰もリンクをチェックしていないときは、CPU をほとんど使いません。

**メモリが足りないときは？** いちばん多く使うのは Chrome で、その用途はページのプレビューだけです。プレビューがなくてもよければ、止めてください。

```bash
docker stop urlvet-chrome
```

画像がなくなるだけで、チェックはこれまでどおり動きます。次に `make start` を実行すると、また有効になります。

## キャッシュの効果

url.vet は、完了した結果を 24 時間覚えています。フィッシングが一斉に送られている間は、たくさんの人が同じリンクをチェックしますが、待つのは最初の 1 人だけです。

キャッシュが使えるのは最大 512 MB です。いっぱいになると、最近誰も求めていない結果から順に消えていきます。

## リクエスト制限

訪問者 1 人につき、1 分間に 20 回までリクエストできます。それを超えると、「リクエストが多すぎます」（too many requests）というメッセージが表示され、待たなければなりません。ウェブサイトでの 1 回のチェックは、結果と画像で 1 回ずつ、合わせて 2 回のリクエストを使います。

全員が同時に制限に達する場合は、[クライアント IP とレート制限](configuration.md#クライアント-ip-とレート制限)をご覧ください。

---

## 開発者向け

### チューニング項目

| 変えたいもの | 編集する場所 |
|---|---|
| 1 分あたりのリクエスト数 | `server/internal/handler/router.go` の `RateLimiter(20, time.Minute)` |
| 結果を覚えておく時間 | `server/internal/constants/ttls.go` |
| キャッシュのメモリの上限 | `docker/prod/valkey.conf` の `maxmemory` |
| キャッシュへの接続数 | `server/.env` の `CACHE_POOL_SIZE` と `CACHE_MIN_IDLE_CONNS`。とても混み合うサーバーでは増やしてください |

その後、`make start` を実行します。

### Prometheus メトリクス

[Prometheus](https://prometheus.io) は、プログラムから数値を集めて、グラフにできるようにするものです。url.vet の数値は `http://localhost:8080/metrics` にあります。開けるのは、同じサーバーかプライベートネットワークからだけです。

| メトリクス | 分類 | 数えるもの |
|---|---|---|
| `urlvet_task_duration_seconds` | `task` | 各チェックにかかる時間 |
| `urlvet_task_errors_total` | `task` | 各チェックのエラー |
| `urlvet_cache_hits_total`、`urlvet_cache_misses_total` | `task` | キャッシュに答えがあった回数、なかった回数 |
| `urlvet_http_requests_total` | `method`、`path`、`status` | リクエスト |
| `urlvet_http_request_duration_seconds` | `method`、`path` | リクエストにかかる時間 |
| `urlvet_risk_score`、`urlvet_trust_score` | | スコアの分布 |

### 遅いコードを見つける

Go には、プログラムがどこに時間を使っているかを示すツールが組み込まれています。開発環境に限り、`server/cmd/urlvet/urlvet.go` に次を追加します。

```go
import _ "net/http/pprof"

go http.ListenAndServe("localhost:6060", nil)
```

その後、別のターミナルで次を実行します。

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30    # CPU 時間
go tool pprof http://localhost:6060/debug/pprof/heap                  # メモリ
```

Docker 版ではポート 6060 が開いていないので、この作業では [Docker を使わずに](setup.md#docker-を使わない場合)バックエンドを動かしてください。終わったら、追加したコードを消します。

<!-- translated from docs/performance.md 0e05372798a1 -->
