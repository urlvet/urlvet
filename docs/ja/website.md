# url.vet のウェブサイト

<!-- languages -->

[English](../../web/website/README.md) · [中文](../zh/website.md) · [Español](../es/website.md) · [Português (Brasil)](../pt-BR/website.md) · **日本語** · [Français](../fr/website.md) · [Русский](../ru/website.md) · [Deutsch](../de/website.md) · [한국어](../ko/website.md) · [Bahasa Indonesia](../id/website.md) · [Türkçe](../tr/website.md) · [Tiếng Việt](../vi/website.md)

<!-- /languages -->

このフォルダには、[url.vet](https://url.vet) で表示されるウェブサイトのコードが入っています。リンクを貼り付けると、判定、その理由、ページの画像が表示されます。

**このページが必要なのは、ウェブサイトを変更したい場合だけです。** url.vet を動かすには、[セットアップ](setup.md)をご覧ください。

ウェブサイト自体はリンクをチェックしません。リンクをバックエンドに送り、返ってきた結果を表示します。SvelteKit 3、Svelte 5、Tailwind CSS 4、TypeScript で作られています。

## 起動する

簡単なのは、全体をまとめて起動する方法です。`urlvet` のメインフォルダで実行します。

```bash
make dev-start
```

先に必要な設定は、[セットアップの「開発」](setup.md#開発)で説明しています。起動したら [localhost:5173](http://localhost:5173) を開きます。コードを編集すると、ページは自動で更新されます。

バックエンドがすでに動いている場合は、ウェブサイトだけを起動できます。[Node.js](https://nodejs.org) 24 が必要です。

```bash
cd web/website
npm install
npm run dev
```

## 設定

設定は 1 つだけで、このフォルダの `.env` というファイルに書きます。`.env.sample` をコピーして作ってください。

| 設定 | 指定しない場合 | 役割 |
|---|---|---|
| `PUBLIC_BASE_URL` | `http://localhost:8080/api/v1` | バックエンドのアドレス。末尾は `/api/v1` |

このアドレスは訪問者のブラウザが使うので、公開ウェブサイトではインターネットから接続できるものにする必要があります。Docker を使う場合は、変更した後に `make start` を実行します。

`PUBLIC_` で始まる設定は、すべての訪問者が見られます。シークレットは絶対に入れないでください。

## コマンド

| コマンド | 動作 |
|---|---|
| `npm run dev` | 開発用にウェブサイトを起動する |
| `npm run check` | コードの間違いを探す |
| `npm test` | テストを実行する |
| `npm run test:ui` | テストを実行し、ブラウザで表示する |
| `npm run format` | 書式を整える |
| `npm run build` | 完成版のウェブサイトをビルドする |
| `npm run preview` | 完成版のウェブサイトを自分のパソコンで表示する |

## ファイルの場所

```
src/
├── env.ts                 上で説明した設定
├── hooks.server.ts        すべてのページと一緒に送るセキュリティヘッダー
├── routes/                ページごとに 1 つのフォルダ
│   ├── +page.svelte       トップページと結果
│   ├── about/, how-it-works/, privacy/
│   ├── admin/             管理ページ
│   └── og/                リンクを共有したときに表示される画像
└── lib/
    ├── api.ts             バックエンドとのやり取り
    ├── types.ts           バックエンドから返るデータの定義
    ├── components/        ページの部品
    │   ├── home/          検索バーと、トップページのその他の部分
    │   ├── results/       判定と報告フォーム
    │   ├── sections/      判定の下に表示する詳細
    │   ├── guide/         クリップの Vetty と、使い方ツアー
    │   └── admin/         管理ページのタブ
    ├── results/           結果と一緒に表示する注記を作る
    ├── data/              よくある質問、チェックの説明、例、キャッチコピー
    ├── admin/             管理ページ用のバックエンドとのやり取り
    ├── server/og/         共有用の画像を描く
    └── ui/                共通の色、アイコン、文字のスタイル
```

ウェブサイトは、[API](api.md) の次のアドレスを使います。

- `/analyze`：結果
- `/screenshot`：ページの画像
- `/report`：間違った結果が報告されたとき
- `/admin/…`：管理ページ

## 結果に新しい項目を表示する

1. `src/lib/types.ts` に追加して、バックエンドがそのデータを送ることをコードに伝えます。
2. `src/lib/components/sections/` の該当するファイルに表示します。
3. 先に何かを計算する必要がある場合は、`src/lib/results/` で行い、そのそばに `.test.ts` で終わるファイル名のテストを追加します。

## スタイル

- **わかりやすく書きます。** 技術者だけでなく、誰でも理解できる文章にします。
- **ダークモードを考えます。** まずライトモードの色を書き、次に各要素に `dark:` 版を追加します。
- **スクリプトはウェブサイト自身からだけ読み込みます。** それ以外はブラウザがブロックします。[セキュリティ](security.md#開発者向け)をご覧ください。

## 2 つのビルド方法

- **Docker を使う場合、** ウェブサイトはできあがったファイルをまとめたフォルダになり、Caddy という小さなプログラムがそれを配信します。この版では、動いているサーバーが必要なため、共有用の画像は使えません。
- **url.vet では、** Vercel というホスティングサービスで動いていて、共有用の画像も使えます。

変更を送りたい場合は、[コントリビュート](contributing.md)をご覧ください。

<!-- translated from web/website/README.md 3d3fc0b6097a -->
