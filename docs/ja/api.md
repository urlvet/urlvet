# API リファレンス

<!-- languages -->

[English](../api.md) · [中文](../zh/api.md) · [Español](../es/api.md) · [Português (Brasil)](../pt-BR/api.md) · **日本語** · [Français](../fr/api.md) · [Русский](../ru/api.md) · [Deutsch](../de/api.md) · [한국어](../ko/api.md) · [Bahasa Indonesia](../id/api.md) · [Türkçe](../tr/api.md) · [Tiếng Việt](../vi/api.md)

<!-- /languages -->

「API」は、あるプログラムが別のプログラムを利用するための仕組みです。url.vet の API を使えば、自分のプログラムからリンクをチェックし、ウェブサイトと同じ結果を受け取れます。

ウェブアドレスにリクエストを送ると、JSON（プログラムが読みやすいテキスト形式）で答えが返ってきます。アカウントもキーも必要ありません。

このページは、コードを書く方に向けたものです。API が何を返すか見てみたいだけなら、[ブラウザで試せます](#対話型ドキュメントswagger-ui)。

**どのアドレスを使うか：**

- **自分で運用しているもの：** `http://localhost:8080`、またはサーバーのアドレス。試すだけでなく本格的に使うなら、[自分用にセットアップ](setup.md)してください。
- **公開されているもの：** `https://api.url.vet`。試してみるためのもので、これを前提にサービスを作るためのものではありません。訪問者 1 人につき、1 分間に 20 回までリクエストできます。

以下の例では `localhost:8080` を使います。

## 対話型ドキュメント（Swagger UI）

Swagger は、API のすべてのアドレスを一覧できるウェブページです。それぞれに **Try it out**（試してみる）ボタンがあります。

| | 自分のサーバー | 公開版 |
|---|---|---|
| Swagger UI | `http://localhost:8080/swagger/index.html` | [api.url.vet/swagger/index.html](https://api.url.vet/swagger/index.html) |
| 機械可読の定義 | `http://localhost:8080/swagger/doc.json` | |

**url.vet の開発者向け：** 定義は `server/internal/docs/swagger.yaml` にもあります。ハンドラーの上にあるコメントを変更したら、生成し直してください。

```bash
cd server
swag init -g cmd/urlvet/urlvet.go -o internal/docs
```

このツールは、`go install github.com/swaggo/swag/cmd/swag@v1.16.4` で一度だけインストールします。

---

## URL を分析する

```
GET /api/v1/analyze?url=<URL>
```

リンクに対してすべてのチェックを実行し、1 つのレポートを返します。ウェブサイトもこれを使っており、ほとんどのプログラムに必要なアドレスはこれだけです。

```bash
curl "http://localhost:8080/api/v1/analyze?url=https://example.com"
```

**送るもの**

| 名前 | 必須 | 説明 |
|---|---|---|
| `url` | はい | リンク。`https://example.com/page` でも、`example.com` だけでもかまいません。最大 2,048 文字です。リンクに `?`、`&`、`#` が含まれる場合は、先に[エンコード](https://developer.mozilla.org/docs/Glossary/Percent-encoding)してください |

**返ってくるもの**

| ステータス | 何が起きたか | 応答 |
|---|---|---|
| `200` | リンクをチェックした | 下のレポート |
| `400` | リンクがないか、正しくない | `{"error": "url query param is required"}` または `{"status": "ERROR", "error": "invalid url"}` |
| `422` | リンクの書き方は正しいが、チェックするウェブサイトがない | `{"status": "ERROR", "error": "could not analyze this URL"}` |
| `429` | リクエストが多すぎる。1 分待ってください | `{"error": "too many requests", ...}` |

**かかる時間：** 最長 15 秒です。それまでに終わらなかったチェックは省かれ、レポートに[どれが抜けているか](#完了しなかったスキャン)が示されます。リンクが別のウェブサイトに移動する場合は、1 か所につき最長 12 秒、最大 2 か所分が加わります。プログラムのタイムアウトは 45 秒以上にしてください。

**ページの画像**はレポートに含まれません。[`/api/v1/screenshot`](#ユーティリティ) に別途リクエストしてください。

### 結果の読み方

ほとんどのプログラムに必要なのは、`result` の部分だけです。

| フィールド | 意味 |
|---|---|
| `result.verdict` | `Safe`（安全）、`Suspicious`（要注意）、`Risky`（危険）のどれか |
| `result.final_score` | 0～100。高いほど安全です。30 未満は `Risky`、65 未満は `Suspicious`、65 以上は `Safe` |
| `result.risk_score` / `result.trust_score` | スコアの 2 つの側面。それぞれ 0～100。[スコアの仕組み](architecture.md#スコアの仕組み)をご覧ください |
| `result.reasons.bad_reasons` | 警告サイン。わかりやすい英語で書かれています。なければ `null` |
| `result.reasons.good_reasons` | 良いサイン。なければ `null` |
| `result.reasons.neutral_reasons` | 知っておくとよいその他の事実。なければ `null` |

レポートの残りの部分には、これらの理由の裏付けとなる詳細が入っています。詳細を表示したり、独自に判断したりするのでなければ、無視してかまいません。

| フィールド | 内容 |
|---|---|
| `url`、`domain` | スキャンした、正規化済みの URL と、その登録可能ドメイン。短縮リンクの場合は、そのリンク先です（`short_link` を参照） |
| `redirected_from`、`origin` | 送信したリンクが、訪問者を別のサイトに転送した場合だけ含まれます。`redirected_from` には、`url`（送信されたまま）、`chain`、`target` があり、レポートの残りの部分は `target` について説明します。`origin` は、送信したリンクと途中の経由地が結果に加えるもの（`bad_reasons`、`risk`、`confirmed`）を示します。これらは `result` にすでに反映されています |
| `short_link` | 送信したリンクが URL 短縮サービスのものだった場合だけ含まれます。`url`（送信されたまま）、`chain`（たどったすべてのリンク）、`target`、`resolved` があります。`resolved` が `true` なら、レポートの残りの部分は `target` について説明します。`false` なら、リンク先が見つからず、判定の上限は `Suspicious` になります |
| `features` | 人気ランキング、TLD の情報、URL の構造（短縮サービス、IP アドレスの直接使用、Punycode、長さ、階層の深さ、サブドメイン、キーワード、似た文字） |
| `infrastructure` | 解決された IP アドレス、ネームサーバー、メールサーバー |
| `domain_info` | RDAP または WHOIS から得た登録情報：登録会社、作成日と有効期限、古さ、DNSSEC。取得に失敗した場合や、サイトがホスティングプラットフォーム上にある場合（`someone.github.io`）は `null` です。作成日を公開していない登録機関もあります（.de、.eu）。その場合、`age_known` は `false`、`age_days` は `null` になり、`created` はゼロ値の日付 `0001-01-01T00:00:00Z` になります |
| `analysis` | リダイレクトチェーン（`chain`、`final_url`、`has_domain_jump`）、HTTP ステータス、HSTS |
| `ssl_info`、`tls_info` | 証明書の発行元、有効性、古さ、Certificate Transparency、ホスト名の一致 |
| `content_data` | ページの内容：フォーム（ログイン、支払い、個人情報）、その送信先、隠された iframe、トラッカー、そして、このドメインの持ち主ではないブランドをページが名乗っていないか（`brand_check`）。該当する場合は次も含まれます：`script_redirect`（ページがスクリプトや meta refresh で訪問者を転送する）、`provider_block`（Cloudflare のフィッシング警告など、ホスティング会社や CDN による警告または削除済みのページ）、ダウンロードのような、ウェブページではない応答の `content_type`/`file_name`。ページを取得できなかった場合は `null` です |
| `domain_randomness` | ドメイン名が、どのくらい機械で作られたように見えるか |
| `typosquat_result` | ドメインが有名なドメインに似せているか（`matched_domain`、`distance`） |
| `threat_feeds` | サーバーが持っているフィッシングとマルウェアのリスト（標準では PhishTank、有効にすれば URLhaus と OpenPhish）との照合結果：`listed`、`match`（`url` はこのリンクそのもの、`host` は所有者が 1 人の同じホストにある別のページ）、`sources`、`checked`（読み込まれていたリスト） |
| `safe_browsing`、`web_risk` | そのサービスを設定している場合の、Google の判定：`listed` と `threat_types`（`SOCIAL_ENGINEERING`、`MALWARE`、`UNWANTED_SOFTWARE`、`POTENTIALLY_HARMFUL_APPLICATION`）。設定していなければ省かれます。Google の判定を表示する場合は、規約により「Advisory provided by Google」という出典表示が必要です |
| `phishing` | PhishTank のライブ API の結果。PhishTank のリストが読み込まれていない間だけ呼び出すので、普段は `null` です。PhishTank の結果は、代わりに `threat_feeds` に入ります |
| `performance` | 合計時間と、チェックごとの時間 |

### 完了しなかったスキャン

一部のチェックは、チェック対象のウェブサイトなど、ほかのサーバーに依存しています。そのサーバーが遅かったり、応答しなかったりすることもあります。その場合でも結果は返り、何が抜けているかを次のフィールドで確認できます。

| フィールド | 意味 |
|---|---|
| `incomplete` | 抜けているチェックによって判定が変わる可能性がある場合は `true`。判定は慎重に扱い、後でもう一度スキャンしてください |
| `incomplete_checks` | 終わらなかったチェックの名前。例：`["whois_lookup"]`。すべて実行できた場合は省かれます。`incomplete` が `false` でも、空でないことがあります。PhishTank や Google のレート制限は、ここに載りますが、結果を未完了にはしません |
| `errors` | デバッグ用の、元のエラーメッセージ。なければ `null` |

### キャッシュ

url.vet は完了した結果を 24 時間覚えているので、同じリンクをもう一度チェックすると、同じ答えがすぐに返ります。`incomplete` が `true` の結果は保存しないので、すぐにもう一度試せます。

### レスポンスの例

ローカルのサーバーで `https://example.com` をスキャンした結果です。ここでは `domain_info.raw` と `performance.timings` を省略しています。

<details>
<summary>レスポンス全体を表示する</summary>

```json
{
  "url": "https://example.com",
  "domain": "example.com",
  "features": {
    "rank": 167,
    "tld": {
      "tld": "com",
      "is_trusted_tld": false,
      "is_risky_tld": false,
      "is_icann": true,
      "is_hosting_platform": false
    },
    "url": {
      "url_shortener": false,
      "uses_ip": false,
      "contains_punycode": false,
      "too_long": false,
      "too_deep": false,
      "has_homoglyph": false,
      "subdomain_count": 0,
      "keywords": {
        "has_keywords": false,
        "found": null,
        "categories": null
      }
    }
  },
  "infrastructure": {
    "ip_addresses": [
      "104.20.23.154",
      "172.66.147.243",
      "2606:4700:10::ac42:93f3",
      "2606:4700:10::6814:179a"
    ],
    "nameservers_valid": true,
    "ns_hosts": [
      "hera.ns.cloudflare.com."
    ],
    "mx_records_valid": false,
    "mx_hosts": [
      "."
    ]
  },
  "domain_info": {
    "domain": "EXAMPLE.COM",
    "registrar": "RESERVED-Internet Assigned Numbers Authority",
    "created": "1995-08-14T04:00:00Z",
    "updated": "2026-08-14T08:01:43Z",
    "expiry": "2027-08-13T04:00:00Z",
    "nameservers": [
      "ELLIOTT.NS.CLOUDFLARE.COM",
      "HERA.NS.CLOUDFLARE.COM"
    ],
    "status": [
      "client delete prohibited",
      "client transfer prohibited",
      "client update prohibited"
    ],
    "dnssec": true,
    "age_known": true,
    "age_human": "31 years 2 months",
    "age_days": 11377,
    "raw": "…",
    "source": "RDAP"
  },
  "analysis": {
    "redirection_result": {
      "is_redirected": false,
      "chain_length": 1,
      "chain": [
        "https://example.com"
      ],
      "final_url": "https://example.com",
      "final_url_domain": "example.com",
      "has_domain_jump": false
    },
    "http_status": {
      "code": 200,
      "text": "OK",
      "success": true,
      "is_redirect": false
    },
    "is_hsts_supported": false
  },
  "ssl_info": {
    "Domain": "example.com",
    "HasTLS": true,
    "ChainValid": true,
    "Issuer": "Cloudflare TLS Issuing ECC CA 3",
    "NotBefore": "2026-09-26T22:49:11Z",
    "NotAfter": "2026-12-25T22:56:35Z",
    "AgeDays": 10,
    "Fingerprint": "85CA6AB068E9BCCE88B6C4AA3C47F7D17228134A457F870D3800E6223A0DF07A",
    "IsSuspicious": false,
    "Reasons": null,
    "CTLogged": true,
    "KnownBadChain": false
  },
  "tls_info": {
    "Present": true,
    "Issuer": "SSL Corporation",
    "AgeDays": 10,
    "HostnameMismatch": false
  },
  "content_data": {
    "url": "https://example.com",
    "title": "Example Domain",
    "has_forms": false,
    "has_login_form": false,
    "has_payment_form": false,
    "has_personal_form": false,
    "form_count": 0,
    "forms": null,
    "iframes": null,
    "has_hidden_iframe": false,
    "has_tracking": false,
    "fetch_duration": 204565569,
    "brand_check": {
      "brand_found": "",
      "is_mismatch": false,
      "detected_names": []
    }
  },
  "domain_randomness": {
    "Domain": "example.com",
    "Label": "example",
    "Length": 7,
    "Entropy": 2.521640636343318,
    "EntropyPerChar": 0.3602343766204741,
    "NormalizedEntropy": 0.06050092369175979,
    "VowelRatio": 0.42857142857142855,
    "DigitRatio": 0,
    "UniqueCharRatio": 0.8571428571428571,
    "LongestConsonantRun": 3,
    "BigramEnglishiness": 0.16666666666666666,
    "RandomnessScore": 0.3567918975896066,
    "IsSuspicious": false,
    "Reasons": []
  },
  "typosquat_result": {
    "is_suspicious": false
  },
  "phishing": null,
  "threat_feeds": {
    "listed": false,
    "checked": [
      "PhishTank",
      "URLhaus"
    ]
  },
  "safe_browsing": {
    "listed": false
  },
  "performance": {
    "total_time": "592.511205ms",
    "timings": [
      {
        "task": "safe_browsing_check",
        "time": "590.676581ms"
      },
      {
        "task": "dns_validity_check",
        "time": "234.826085ms"
      },
      {
        "task": "whois_lookup",
        "time": "228.641904ms"
      },
      {
        "task": "…",
        "time": "…"
      }
    ]
  },
  "result": {
    "risk_score": 5,
    "trust_score": 100,
    "final_score": 98,
    "verdict": "Safe",
    "reasons": {
      "neutral_reasons": [
        "Standard, officially recognized domain extension.",
        "No email server configured for this domain."
      ],
      "good_reasons": [
        "Global Giant: Ranked #167 worldwide.",
        "Long-standing domain history (31 years 2 months).",
        "Advanced DNS security enabled (DNSSEC)."
      ],
      "bad_reasons": null
    }
  },
  "incomplete": false,
  "errors": null
}
```

</details>

---

## その他のエンドポイント

これらのほとんどは、1 つのチェックだけを実行するもので、主にテストに役立ちます。それぞれが実際に何を返すかは、[Swagger](#対話型ドキュメントswagger-ui) で確認できます。

説明に別の指定がない限り、上と同じように、リンクを `?url=` で付けてください。

### 分析

| メソッド | パス | 説明 |
|---|---|---|
| `GET` | `/api/v1/analyze` | すべてのチェックを実行し、完全なレポートを返します |
| `POST` | `/api/v1/report` | 間違った結果を報告します。JSON の本文：`url`（必須）、`verdict`、`score`、`expected_verdict`（`Safe`/`Suspicious`/`Risky`）、`comment`（最大 1000 文字）。`REPORTS_FILE`（標準では `data/reports.jsonl`）に、JSON の 1 行として追記されます |

### リンクそのもの

| メソッド | パス | 説明 |
|---|---|---|
| `GET` | `/api/v1/length` | リンクが異常に長いか |
| `GET` | `/api/v1/depth` | 階層が異常に多いか |
| `GET` | `/api/v1/punycode` | 偽の名前を隠せる Punycode を使っているか |
| `GET` | `/api/v1/ip/check` | 名前の代わりに番号（IP アドレス）を使っているか |
| `GET` | `/api/v1/url-shortener` | 短縮リンクか |
| `GET` | `/api/v1/trusted-tld` | `.gov` のような、信頼されている末尾か |
| `GET` | `/api/v1/risky-tld` | 詐欺師がよく使う末尾か |

### ドメイン

| メソッド | パス | 説明 |
|---|---|---|
| `GET` | `/api/v1/ip/resolve` | ドメインがどの IP アドレスにつながるか |
| `GET` | `/api/v1/rank` | ウェブサイトがどのくらい人気か |
| `GET` | `/api/v1/domain-info` | ドメインがいつ、どの会社で登録されたか |

### 接続

| メソッド | パス | 説明 |
|---|---|---|
| `GET` | `/api/v1/hsts` | サイトが安全な接続を必須にしているか（HSTS） |
| `GET` | `/api/v1/redirects` | リンクがどこにつながるか（1 段階ずつ） |
| `GET` | `/api/v1/status-code` | ページが読み込まれるか、エラーになるか |

### ユーティリティ

| メソッド | パス | 説明 |
|---|---|---|
| `GET` | `/health` | url.vet が動いているか |
| `GET` | `/api/v1/health` | 同じ内容の、バージョン付きのアドレス |
| `GET` | `/api/v1/screenshot` | ページの画像（PNG ファイル）。プライベートなアドレスにつながる場合は `400`、処理中のものが多すぎる場合は `503` |
| `GET` | `/metrics` | [モニタリング](performance.md#prometheus-メトリクス)用の数値。クライアントがこのホストかプライベートネットワークにいない場合は `404` |
| `GET` | `/swagger/*` | Swagger のページ |

### 管理者

これらには管理者パスワードが必要です。先に[設定](security.md#パスワードの設定)してください。

ログインすると、24 時間有効な一時的な通行証である「トークン」を受け取れます。

```bash
curl -X POST http://localhost:8080/api/v1/admin/login \
  -H "Content-Type: application/json" -d '{"password":"your-password"}'
# {"token":"..."}
```

その後は、すべてのリクエストのヘッダーでトークンを送ります：`Authorization: Bearer <token>`。トークンがないと `401` が返ります。

| メソッド | パス | 説明 |
|---|---|---|
| `POST` | `/api/v1/admin/login` | JSON の本文：`password`。`token` を返します。パスワードが間違っている場合は `401`、パスワードが設定されていない場合は `503`。IP ごとに 1 分間 5 回までです |
| `GET` | `/api/v1/admin/stats` | 直近 100 回のスキャンの件数、キャッシュヒット率、平均時間、多かったドメインと判定 |
| `GET` | `/api/v1/admin/recent` | 直近 100 回のスキャン（`scans`）。新しい順 |
| `GET` | `/api/v1/admin/errors` | 直近 50 件のチェックのエラー（`errors`）。新しい順 |
| `GET` | `/api/v1/admin/reports` | 「結果が間違っている」という利用者からの報告（`reports`）。新しい順 |
| `DELETE` | `/api/v1/admin/reports/{id}` | 報告を 1 件削除します |
| `GET` | `/api/v1/admin/cache` | キャッシュのすべての項目（`keys`）。それぞれに `prefix`、`ttl_seconds`、`value` があります |
| `DELETE` | `/api/v1/admin/cache/{key}` | キャッシュの項目を 1 つ削除します |
| `DELETE` | `/api/v1/admin/cache` | キャッシュの項目をすべて削除します |

統計、最近のスキャン、エラーはメモリに保存されるので、再起動すると空になります。

### リスト（ブラウザ拡張機能用）

プログラムがこれらをダウンロードすれば、リンクをどこにも送らずに、自分で照合できます。[Chrome 拡張機能](chrome-extension.md)は、有名なサイトのリストを使って、チェックする必要のないサイトを飛ばしています。

どちらも `ETag` に対応しています。その値を `If-None-Match` として送り返すと、リストが変わっていない限り、短い `304 Not Modified` が返ります。

| メソッド | パス | 説明 |
|---|---|---|
| `GET` | `/api/v1/lists/threats` | 既知のフィッシングリンクとマルウェアのリンク（PhishTank、URLhaus。OpenPhish は規約で再配布が禁じられているので、決して含まれません）。並べ替えた 8 バイトの SHA-256 プレフィックスを、base64 で `prefixes` に入れています。各リンクは、正規化した形でハッシュ化します。スキームなし、ホストは小文字で `www.` なし、末尾のスラッシュ 1 つとフラグメントを除き、クエリは残します。クライアントは同じ方法でリンクをハッシュ化し、手元で照合するので、何も送信しません |
| `GET` | `/api/v1/lists/known-sites` | 人気の高い上位 10,000 サイト（`sites`）と、その中で誰でもページを公開できるホスト（`user_content`：Google ドキュメントと Google サイト、GitHub Pages、クラウドストレージなど）。後者は、クライアント側で引き続きチェックする必要があります |

---

## リクエスト制限

訪問者（IP アドレス）ごとに、API 全体で 1 分間に 20 回までリクエストできます。どの応答にも、残りの回数が示されます。

```
X-RateLimit-Limit: 20
X-RateLimit-Remaining: 19
X-RateLimit-Reset: <Unix タイムスタンプ>
```

`Reset` は Unix タイムスタンプ、つまり 1970 年からの秒数です。

制限を超えるとステータス `429` が返り、`retry_after` に、あと何秒待てばよいかが示されます。これらのヘッダーがない場合は、キャッシュが動いておらず、制限もかかっていません。

自分のサーバーでは上限を変更できます。[パフォーマンス](performance.md#チューニング項目)をご覧ください。

---

## エラー

問題が起きた場合、ステータスは 400 以上になり、応答に問題の説明が入ります。応答によっては `"status": "ERROR"` も含まれます。

```json
{ "error": "問題の説明" }
```

<!-- translated from docs/api.md 394bbe1c3050 -->
