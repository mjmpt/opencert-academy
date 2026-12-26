---
id: lpiweb-l-019
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-035.2
lang: ja
title: リクエストをルーティングし、アセットを配信し、EJSフォームをレンダリングする
summary: 静的ファイルを配信し、EJSフォームをレンダリングし、送信された値を検証して、有用なレスポンスを返す小規模なExpressリクエストフローを構築します。
origin: ai-draft
sources:
- url: https://expressjs.com/en/guide/routing/
  title: Routing (Express)
  checked: '2026-12-13'
  expect:
  - app.get()
  - app.post
- url: https://expressjs.com/en/starter/static-files/
  title: Serving static files in Express
  checked: '2026-12-13'
  expect:
  - express.static
  - root directory
- url: https://expressjs.com/en/guide/using-template-engines/
  title: Using template engines with Express
  checked: '2026-12-13'
  expect:
  - view engine
  - res.render()
- url: https://expressjs.com/en/guide/using-middleware/
  title: Using middleware (Express)
  checked: '2026-12-13'
  expect:
  - request-response cycle
  - call next()
status: draft
---

:::brief シナリオ
小規模な修理会社では、技術者が機器の問題を報告できる社内ページが必要です。現在のページは静的なHTMLファイルなので、閉じると報告内容が失われます。ここでは、ページのアセットを配信し、EJSからフォームを表示し、検証済みのPOSTリクエストを受け付けるシンプルなExpressフローを構築します。
:::

## 知っておくべきこと

### ルートはメソッドとパスに一致する

Expressのルートは、HTTPメソッドとパスを1つ以上のハンドラー関数に結び付けます。GETリクエストは通常、ページやデータの取得に使います。POSTリクエストは通常、処理するデータの送信に使います。これらは慣例であり、自動的に保証される動作ではありません。ハンドラーが処理内容を選び、レスポンスを送る必要があります。

たとえば、`app.get('/reports/new', handler)`はそのパスへのGETリクエストを処理します。`app.post('/reports', handler)`はコレクションパスへのPOSTリクエストを処理します。同じパスへのリクエストでも、メソッドが異なれば最初のハンドラーが自動的に使われることはありません。この分離により、ブラウザーはGETでフォームを取得し、POSTで送信できます。

ルートパラメーターは、`/reports/:id`のようにパス内の名前付き部分を表します。クエリパラメーターは、`/reports?status=open`のようにURL内の疑問符の後に続きます。URLエンコード形式で送信されたフォームフィールドは、通常、アプリケーションが対応するボディーパーサーを設定した後に`req.body`に現れます。ブラウザーがフォームを送信したからといって、パーサーが実行済みだとルートが想定してはいけません。

### ミドルウェアの順序はリクエストに影響する

Expressは、登録された順にミドルウェアとルートを処理します。ミドルウェア関数はリクエストを調べたり変更したり、レスポンスを送ったり、`next()`で後続処理に進めたりできます。レスポンスを送らず、`next()`も呼び出さない場合、リクエストは未完了のままです。`req.body`を読み取るルートより前に、ボディーパーサーを設定します。

`express.urlencoded({ extended: false })`は、URLエンコードされたフォームのボディーを通常のフィールドに適したオブジェクトに解析します。解析は検証ではありません。フィールドが存在しない、空である、予想外に長い、またはブラウザー以外のクライアントから送られる場合があります。すべてのリクエストデータを信頼できないものとして扱い、使用前に型と許可された値を確認してください。

### 静的ファイルとレンダリングされたビューは異なる役割を担う

`express.static`は、CSS、クライアント側JavaScript、画像などのファイルを設定済みディレクトリから公開します。ディレクトリ名自体が公開URLに含まれるとは限りません。たとえば、`public`を`/assets`にマウントすると、`public/site.css`にあるファイルを`/assets/site.css`から利用できます。

テンプレートエンジンは実行時にテンプレートへ値を挿入し、HTMLを生成します。Expressにはビューのディレクトリとビューエンジンを設定できます。EJSをインストールしている場合、ルートは`res.render('report-form', locals)`を呼び出し、ページに必要な値だけを渡せます。EJSにはエスケープ付き出力構文と生出力構文があります。ユーザーが制御するテキストにはエスケープ付き出力を使います。生出力は、信頼できる意図的に生成されたマークアップに限って使用してください。

役割を明確に保ちます。静的ファイルはリクエストごとに変化しません。レンダリングされたビューはルートのデータに応じて変化します。GETでフォームページをレンダリングし、入力が無効な場合は安全なエラーメッセージを付けて再表示できます。POSTが成功したら、確認ページや詳細ルートにリダイレクトできます。これにより、ブラウザーの再読み込みによる誤った重複送信を減らせます。

### サーバー側で入力を検証する

`required`や`maxlength`などのHTML属性はブラウザーでの操作性を高めますが、クライアント側では回避できます。サーバーは、想定されるフィールドが文字列であることを確認し、適切な場合は前後の空白を取り除き、空の値を拒否して、実用的な長さの上限を適用する必要があります。任意のフォームキーをアプリケーションの状態にコピーしたり、生のオブジェクトをテンプレートに渡したりしないでください。

シンプルな社内報告フォームでは、機器タグ、概要、優先度など、上限を定めたフィールドを定義します。優先度には既知の値だけを許可します。無効な値が届いた場合は、ユーザーに分かりやすいレスポンスを返し、報告が受理されたかのように扱わないでください。本番環境では、認証、認可、リクエストサイズ制限、CSRF対策、永続ストレージも検討してください。これらはルート宣言が自動的に提供する機能ではなく、個別の対策です。

### ルートのエラーとレスポンス

各ルートは明確な結果に到達する必要があります。`res.send()`は簡単なテキストやHTMLを返し、`res.json()`はJSONを返し、`res.render()`はビューをレンダリングし、`res.redirect()`はクライアントに別のリクエストを行うよう指示します。1つのリクエストに対してハンドラーがレスポンスを2回送ってはいけません。レスポンスを送った後はreturnするか、後続コードが再度レスポンスを送らないようにしてください。

一元的なエラーミドルウェアは、慣例的に`(err, req, res, next)`の4つのパラメーターを使用し、ルートの後に登録します。Express 5では、asyncハンドラーからの拒否されたPromiseがエラー処理に渡されます。古いExpressバージョンを対象とするコードでは、そのバージョンで文書化されたasyncエラー処理のパターンに従う必要があります。ユーザーに役立つエラーページを表示しつつ、スタックトレースや秘密情報を公開しないでください。

## 実際の動作

修理会社は`public`からCSSを配信し、`views`からテンプレートをレンダリングします。優先度には小規模な許可リストを使い、成功ページを表示する前に入力の長さを確認します。プロジェクトには`express`と`ejs`がインストール済みとします。

```js
const express = require('express');
const path = require('node:path');

const app = express();
app.set('views', path.join(__dirname, 'views'));
app.set('view engine', 'ejs');
app.use('/assets', express.static(path.join(__dirname, 'public')));
app.use(express.urlencoded({ extended: false }));

app.get('/reports/new', (req, res) => {
  res.render('report-form', { error: null, values: {} });
});

app.post('/reports', (req, res) => {
  const assetTag = typeof req.body.assetTag === 'string'
    ? req.body.assetTag.trim()
    : '';
  const summary = typeof req.body.summary === 'string'
    ? req.body.summary.trim()
    : '';
  const priority = typeof req.body.priority === 'string'
    ? req.body.priority
    : '';
  const allowedPriorities = new Set(['normal', 'urgent']);

  if (!assetTag || assetTag.length > 40 ||
      !summary || summary.length > 300 ||
      !allowedPriorities.has(priority)) {
    return res.status(400).render('report-form', {
      error: 'Check the asset tag, summary, and priority.',
      values: { assetTag, summary, priority }
    });
  }

  // Persistence is intentionally outside this routing example.
  return res.status(201).render('report-received', {
    assetTag,
    summary,
    priority
  });
});

app.listen(3000);
```

フォームテンプレートでは、サーバー側のフィールドに一致する名前付きコントロールを使います。出力タグは挿入値をエスケープします。これは拒否された送信内容を再表示するときに重要です。

```html
<form method="post" action="/reports">
  <label>Asset tag <input name="assetTag" required maxlength="40"></label>
  <label>Summary <textarea name="summary" required maxlength="300"></textarea></label>
  <label>Priority
    <select name="priority">
      <option value="normal">Normal</option>
      <option value="urgent">Urgent</option>
    </select>
  </label>
  <button type="submit">Send report</button>
</form>
<% if (error) { %><p role="alert"><%= error %></p><% } %>
```

テストでは、`/reports/new`をリクエストし、フォームがレンダリングされることを確認します。有効なURLエンコード形式のボディーを送信し、ハンドラーが受理時のレスポンスに到達することを確認します。次に`assetTag`を省略するか、未知の優先度を送信します。サーバーはクライアントエラーを返し、フォームを再表示する必要があります。テンプレートが正しく動作しても静的ファイルのマウントが正しいとは限らないため、CSSのURLも別途確認してください。

大規模なアプリケーションでは、関連するエンドポイントをExpress Routerに移し、安定したプレフィックスにマウントします。解析、認証、エラー処理の順序を意図的に保ちます。メソッドとパスの組み合わせ、フィールドの欠落、無効な選択肢、送信の成功をテストします。入力処理が正しいことの証拠として、ブラウザー上の表示成功だけに頼らないでください。

## 比較

| 必要なこと | Expressでの方法 | 一般的な結果 |
|---|---|---|
| スタイルシートや画像を配信する | `express.static(root)` | 設定済みディレクトリからファイルのバイト列を配信 |
| リクエストデータを含むページを表示する | `res.render(view, locals)` | テンプレートエンジンが生成したHTMLを返す |
| フォームページを取得する | GETルート | サーバーデータを変更せずにブラウザーへフォームを返す |
| 送信されたフィールドを処理する | POSTルートとボディーパーサー | ハンドラーが解析済みの値を検証してレスポンスを選択する |
| リクエストを別のハンドラーに渡す | `next()` | 後続のミドルウェアまたはルートコールバックに処理を続けさせる |

### 診断例: POSTルートがbody parserより先に実行される

技術者が有効なURL-encodedレポートを送信しますが、POSTハンドラーは`assetTag`、`summary`、`priority`がないものとして扱い、ステータス400を返します。解析済みのbodyを受け取れば、ルートのロジックは型と値を正しく検証します。Expressの登録順を確認してください。POSTルートが`express.urlencoded({ extended: false })`より前に登録されていると、そのリクエストでは先にparserが実行されません。`req.body`を読むルートより前にbody parserを移動し、有効な送信と無効な送信を再試験します。無効なケースで安全なエラー付きフォームが返り、有効なケースが受理レスポンスに到達することを確認します。ブラウザーのフォームに`required`フィールドがあるからといって、サーバー側の検証を削除しないでください。

:::predict 有効なURL-encoded POSTが`/reports`に到達しますが、ハンドラーはフィールドがないと見なし400を返します。解析済みオブジェクトなら型チェックは通ります。どのmiddlewareの証拠を確認しますか?
`express.urlencoded({ extended: false })`がPOSTルートより前に登録されているか確認します。Expressは登録順にmiddlewareを処理するため、ハンドラーが`req.body`を読む前に解析が必要です。サーバー側の許可リストと文字数チェックを残したまま、有効と無効の送信を再試験してください。
:::

:::warning よくある落とし穴
- **パーサーを設定する前に`req.body`を読み取る。** POSTルートより前に`express.urlencoded`を登録します。
- **ブラウザーの検証を信頼する。** 必須項目、型、長さ、許可値をサーバー側でも確認します。
- **予想外のパスに静的ファイルをマウントする。** 公開URLをテストし、実際のディレクトリ名がURLに含まれない場合があることを覚えておきます。
- **送信テキストにテンプレートの生出力を使う。** リクエスト由来の値には、エスケープ付きのEJS出力を使います。
- **レスポンスも`next()`もないままハンドラーを終える。** ハンドラー内のすべての処理経路で、処理を完了するか制御を引き渡す必要があります。
- **フィールドを確認する前に成功を表示する。** まず検証し、その後で受理したリクエストを保存または確認します。
:::

:::exam-lens 試験のポイント
- GETルートとPOSTルートを、それぞれ意図されたリクエスト操作に対応付ける。
- URLエンコードされたボディーの解析が必要な場面と、その設定場所を特定する。
- 静的アセットの配信と動的なEJSビューを区別する。
- 順序付けられたミドルウェアとルートハンドラーを通るリクエストを追跡する。
- 信頼できないフォーム値にはサーバー側の検証を選ぶ。
:::

## まとめ

- ExpressのルートはHTTPメソッドとパスに一致します。
- ミドルウェアの順序によって、後続のルートが利用できる情報が決まります。
- `express.static`はファイルを配信し、テンプレートエンジンはリクエストごとのHTMLを生成します。
- ブラウザー側のコントロールがあっても、フォームフィールドにはサーバー側の検証が必要です。
- ハンドラーは明確なレスポンスを1つ送るか、制御を後続処理に渡す必要があります。
