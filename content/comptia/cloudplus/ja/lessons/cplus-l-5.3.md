---
id: cplus-l-5.3
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-5.3]
lang: ja
title: "REST、SOAP、RPC、GraphQL、WebSocket: 統合スタイルの選び方"
summary: "REST、SOAP、RPC、GraphQL、WebSocket、イベント駆動の形を比較し、遅延やファンアウトの要件を 1 つのスタイル選択に変えます。"
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Glossary/REST
    title: "REST (MDN)"
    checked: 2027-01-02
    expect:
      - "beginners can assume a rest api means an http service that can be called using standard web libraries and tools."
      - "services are deemed restful when they adhere to these constraints."
  - url: https://www.rfc-editor.org/rfc/rfc6455
    title: "RFC 6455, The WebSocket Protocol (IETF)"
    checked: 2027-01-02
    expect:
      - "a pong frame may be sent unsolicited."
      - "example: a data center might have a server that responds to websocket requests with an appropriate handshake and then passes the connection to another server to actually process the data frames."
  - url: https://graphql.org/learn/
    title: "GraphQL (GraphQL Foundation)"
    checked: 2027-01-02
    expect:
      - "lesson 13 federation learn how graphql federation enables modular, scalable apis by composing services into a unified schema."
  - url: https://www.w3.org/TR/soap12-part1/
    title: "SOAP Version 1.2 Part 1: Messaging Framework (W3C)"
    checked: 2027-01-02
    expect:
      - "using xml technologies, an extensible messaging framework"
      - "soap envelope"
  - url: https://www.w3.org/TR/wsdl20/
    title: "Web Services Description Language Version 2.0 (W3C)"
    checked: 2027-01-02
    expect:
      - "an xml language for describing web services"
  - url: https://www.rfc-editor.org/rfc/rfc5531
    title: "RPC: Remote Procedure Call Protocol Specification Version 2 (IETF)"
    checked: 2027-01-02
    expect:
      - "remote procedure call (rpc) version 2 protocol"
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/cloud-design-patterns/publish-subscribe.html
    title: "Publish-subscribe pattern (AWS)"
    checked: 2027-01-02
    expect:
      - "decouples a message sender"
      - "asynchronous communications"
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Valemont 大学のラボ ダッシュボード

Valemont 大学の研究ラボは、計測器の読みを学生ポータルへ送っています。現在の統合は 1 つの画面に 4 つの別々のエンドポイントを呼び、学内の無線 LAN ではページの表示に数秒かかります。別のチームは、計測から 1 秒以内に壁のディスプレイへ読みを出したいと考え、ブラウザが数秒ごとに更新を問い合わせる方法は避けたいとしています。アーキテクトは短い文書での判断を求めます。各機能がどの統合スタイルを使い、その選択が遅延、結合、運用の作業で何を犠牲にするかです。

:::

## REST はリソースを HTTP 上のアドレスとして扱う

REST API は HTTP と標準的な Web ツールを使うことが多いものの、HTTP API がすべて REST の制約に従うわけではありません。RESTful な設計では、リソースに識別子があり、やり取りはそのスタイルの制約に従います。リクエストはステートレスになるよう設計し、HTTP メソッドで読み取りや変更などの操作を表すのが一般的です。応答は、応答側のキャッシュ指示とリクエストの条件が許す場合にキャッシュできます。

```http
GET /v1/instruments/17/readings?limit=2 HTTP/1.1
Host: portal.example.edu

200 OK
[{"id": 8841, "celsius": 21.4}, {"id": 8842, "celsius": 21.5}]
```

REST は HTTP API で広く使われ、標準的なツールから呼び出せます。関連するオブジェクトを複数要する画面では、API の設計によって複数回呼び出す場合があります。エンドポイントが画面で使う以上のフィールドを返すこともありますが、それは REST の必須条件ではありません。HTTP キャッシュは、応答のキャッシュ指示とリクエストの条件が許す場合に役立ちます。

## SOAP と RPC は操作を名前で呼ぶ

SOAP と RPC は操作を中心に考えます。クライアントはリソースを指定する代わりに操作を呼び出します。SOAP は XML ベースのメッセージング枠組みで、エンベロープと拡張可能なヘッダーを定義します。サービスのインターフェースとメッセージは WSDL で記述できます。セキュリティやトランザクションの動作は追加仕様とサービス設計に依存します。SOAP だけで共通のメッセージ セキュリティやトランザクション方針が提供されるわけではありません。XML エンベロープとコード生成ツールは、ペイロードや保守の負担を増やす場合があります。

RPC はこの考えをより直接的に取ります。クライアントはリモートの手続きをローカル関数のように呼び、引数を渡して結果を受け取ります。手続きのインターフェースと値の表現方法は、実装が定めます。そのインターフェースは呼び出し側とサービスを結び付けます。引数や結果の変更は、互換性を保つか新しいインターフェース版を導入しない限り、呼び出し側を壊すことがあります。

## GraphQL は必要なフィールドを求める

GraphQL はクライアントとサーバーの間にスキーマを置き、クライアントが欲しいフィールドを選べるようにします。複数のリソース呼び出しの代わりに、画面は始点のオブジェクトの ID から関連レコードへたどり、選んだ形だけを返す 1 つのクエリを送ります。ドキュメントは、実行前にスキーマに対してクエリを検査する検証規則を説明しています。壊れたクエリはデータ層ではなく早い段階で明確なエラーになります。

```graphql
query ReadingScreen {
  instrument(id: 17) {
    name
    location { room }
    readings(limit: 3) { celsius takenAt }
  }
}
```

同じスキーマは、連合を通じて複数のサービスから組み立てられます。学習資料は、モジュール式の API を 1 つのスキーマにまとめる方法と説明します。大きな組織は、チームが型を持ちながら 1 つの入口を保てます。代償は現実のものです。サーバーは高くつくクエリから自分を守る必要があり、URL によるキャッシュは REST のときのように単純には効かないので、キャッシュはクライアント側や正規化されたストアへ移ります。

## WebSocket は 1 つの接続を双方向に開いたままにする

これは別の問題を解きます。サーバーが新しいリクエストを待たずにデータを送る必要がある場合です。RFC 6455 がこのプロトコルを定義します。クライアントは接続の昇格を求める HTTP リクエストを送り、サーバーがハンドシェイクで応じ、以降は両側が同じ接続でフレームを交換します。通信路上の 1 つのメッセージは 1 つ以上のフレームにまたがることがあり、制御フレームが生存確認の ping と pong を運びます。pong は要求がなくても送れます。

```js
const socket = new WebSocket("wss://portal.example.edu/readings");
socket.addEventListener("message", (event) => {
  render(JSON.parse(event.data));
});
```

壁のディスプレイでは、ゲートウェイか中継が接続を持ち、各読みをフレームとして押し出します。遅延はポーリングの間隔ではなくネットワークの経路になります。代償は状態です。常時の接続はサーバーのメモリを使い、昇格を理解するロード バランサーを要し、切断後は再接続が必要です。ブラウザー クライアントでは、既存のセッション資格情報などを使い、HTTP ハンドシェイクに認証を結び付ける方法があります。ただし、認証と認可の方針はアプリケーションが選び、適用します。長い接続中にトークンが期限切れになる場合の方針も定めます。

## イベント駆動の統合は生産者と消費者を切り離す

イベント駆動の設計はもう一歩進みます。生産者が何かが起きたと告げ、消費者は用意ができたときに反応します。生産者はブローカー、キュー、トピックへ発行し、誰が読むかを知りません。アーカイブ サービスと壁のディスプレイの中継は、計測器のゲートウェイを変えずに同じ読みのストリームを購読できます。

この切り離しは、ブローカーかキューが配信をバッファする場合にファンアウトを支えます。生産者は各消費者を直接呼び出さずに発行できます。ただし、遅い消費者が生産者へ決して影響しない保証にはなりません。キューの上限、バックプレッシャー、再試行、同期処理によって結合が生じることがあります。再試行で重複配信される可能性がある場合、消費者は処理を冪等にするなどして重複に耐える必要があります。繰り返し失敗するメッセージの方針も定めます。デッド レター キューはその一例です。古い消費者と新しい消費者が同時に動く間は、イベント スキーマの版も管理します。

## スタイルをトラフィックに合わせる

| スタイル | やり取りの形 | 向く用途 | 主な代償 |
|---|---|---|---|
| REST | リソースごとに要求と応答 | 公開された CRUD と単純な参照 | 画面ごとに複数の呼び出しと固定のリソース形 |
| SOAP | 形式的な契約を持つメッセージ | 既存の企業や規制のインターフェース | 冗長なペイロードと重いツール |
| RPC | 型付き引数でリモート関数を呼ぶ | 内部のサービス間呼び出し | メソッド署名への強い結合 |
| GraphQL | スキーマからフィールドを選ぶ 1 つのクエリ | 関連レコードを複数要する画面 | サーバー側のクエリ費用とキャッシュの手間 |
| WebSocket | フレームで双方向に開いた接続 | ライブ ダッシュボードとチャット | 状態を持つ接続と再接続の処理 |
| イベント駆動 | 生産者が発行し、消費者が後で反応 | 独立した複数の消費者へのファンアウト | 配信の保証とスキーマの管理 |

ポータル画面がその算術を示します。250 ms の REST 呼び出しを 4 回順に重ねると、画面が完成するまで 1000 ms が加わります。携帯の無線では各リクエストが接続の設定費用も払います。同じフィールドを 300 ms の 1 回の往復で返す GraphQL クエリ 1 つなら、読み込みから約 700 ms を削れます。

```text
four_calls = 4 x 250 ms = 1000 ms
one_query  = 300 ms
saving     = 1000 ms minus 300 ms = 700 ms per screen
```

その比較は GraphQL が常に勝つ論ではありません。画面が 1 つのオブジェクトを要し、応答がキャッシュできるなら、120 ms の REST 呼び出し 1 つが単純で運用も速いです。スタイルはトラフィックの形に従います。

:::exam-lens 統合スタイルをトラフィックに合わせる

目標 5.3 は、通信のニーズをスタイルに合わせられるかを試します。やり取りの形を使います。参照や作成、読み取り、更新、削除の操作は REST に向きます。関連する複数のオブジェクトを 1 回の往復で要する画面は GraphQL に向き、クライアントがフィールドを選べます。サーバーが新しい要求なしに押し出すライブの配信は WebSocket に向き、HTTP のハンドシェイクで始まり、その後はフレームを双方向に運びます。複数の消費者が独立して扱う作業はイベント駆動に向きます。よくある誤りは、時々のポーリングに WebSocket を選ぶこと、双方向のライブ配信に REST を選ぶことです。もう 1 つは、GraphQL を API の契約ではなくデータベースのクエリ言語として扱うことです。

:::
