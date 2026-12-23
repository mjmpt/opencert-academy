---
id: dva3-l-1.1e
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: ja
title: Amazon API Gateway で API を構築する
summary: REST API と HTTP API、Lambda プロキシ統合、リクエストの検証、マッピングとステータスコードの上書き、スロットリング、使用量プラン、CORS を説明します。
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/rest-api-jwt-authorizer.html
  title: "Control access to REST APIs using JWT authorizers"
  checked: 2026-12-23
  expect: ["JWT authorizer", "403 Forbidden"]
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
  title: Choose between REST APIs and HTTP APIs (Amazon API Gateway)
  checked: 2026-12-13
  expect:
  - http api
  - rest api
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/set-up-lambda-proxy-integrations.html
  title: Lambda proxy integrations in API Gateway
  checked: 2026-12-13
  expect:
  - statuscode
  - body
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-method-request-validation.html
  title: Request validation for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - validat
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-api-usage-plans.html
  title: Usage plans and API keys for REST APIs
  checked: 2026-12-13
  expect:
  - usage plan
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/how-to-cors.html
  title: CORS for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cors
---

:::brief 公開 REST API で過剰呼び出しの制限とトークン認可が必要
モバイルアプリのチームは、商品と注文のための公開 API を必要としています。バージョン 1 では、バックエンドが返すものをそのまま返していました。最初の 1 週間で 3 つの問題が起きました。形式の不正な JSON の本文で Lambda 関数がクラッシュしたこと、1 つのパートナーが API に大量のリクエストを送り、全員の速度が落ちたこと、そして Web のフロントエンドがブラウザから API を呼び出せず CORS エラーになったことです。あなたは API の層を担当しており、バックエンドを書き直さずに 3 つすべてを修正しなければなりません。
:::

## API Gateway の統合、ステージ、throttling、認証を設定する

### API Gateway の役割

Amazon API Gateway は、API のための管理された入口です。HTTPS のリクエストを受け取り、認証とスロットリングを行い、検証と変換を行ってから、バックエンドに転送します。転送先は、Lambda 関数、HTTP エンドポイント、別の AWS サービス、またはプライベート統合による VPC 内のリソースです。スケーリングは自動で行われ、サーバーを管理する必要はありません。

API Gateway には、いくつかの API の種類があります。

| 種類 | 注意点 |
|---|---|
| **REST API** | 全機能: リクエストの検証、リクエストとレスポンスのマッピングテンプレート、API キーと使用量プラン、リソースポリシー、キャッシュ、カナリアリリース、AWS WAF、プライベート API |
| **HTTP API** | よりシンプルで安く、遅延が小さい。JWT オーソライザーと CORS が組み込まれている。機能は少ない |
| **WebSocket API** | チャットやライブダッシュボードのための双方向通信 |

試験は REST API の詳細を重視しますが、Lambda または HTTP へ高速にプロキシするだけで、JWT による認可があれば十分で、使用量プラン、キャッシュ、リクエストの検証が不要な場合は、HTTP API が正しい選択であることも知っておいてください。

### リソース、メソッド、統合

REST API は、**リソース**（`/orders`、`/orders/{id}`）の木構造と、**メソッド**（`GET`、`POST`）で構成されます。各メソッドには、**メソッドリクエスト**（クライアントが送るもの）、**統合リクエスト**（バックエンドに送られるもの）、**統合レスポンス**、**メソッドレスポンス**（クライアントが受け取るもの）があります。

統合の種類は次のとおりです。

- **Lambda プロキシ（`AWS_PROXY`）**: リクエスト全体が、イベントとして関数に渡されます（ヘッダー、パス、クエリ文字列、本文）。関数は、`statusCode`、`headers`、`body`（文字列）を持つ JSON オブジェクトを返す必要があります。これが最もシンプルで、最も一般的です。関数が完全なレスポンスを組み立てるため、API Gateway が行う変換はわずかです。
- **Lambda カスタム（非プロキシ）**: Velocity Template Language (VTL) を使って、リクエストとレスポンスの形を整えるマッピングテンプレートを定義します。
- **HTTP プロキシと HTTP カスタム**: 既存の Web バックエンド向けです。
- **AWS サービス統合**: 間に Lambda 関数を置かずに、AWS API を直接呼び出します。たとえば、DynamoDB にアイテムを書き込む、または SQS にメッセージを送る場合です。
- **モック**: API Gateway 自身が応答します。フロントエンドの初期開発やテストに役立ちます。

### リクエストの検証

REST API は、バックエンドを呼び出す**前に**リクエストを検査できます。本文のために**モデル**（JSON スキーマ）を定義し、必須のクエリ文字列やヘッダーを指定します。リクエストバリデーターは、不正なリクエストを `400 Bad Request` で拒否し、Lambda は一切呼び出されません。そのため、コストを節約し、形式の不正な入力を避けられます。メソッドごとに「本文を検証」と「クエリ文字列パラメーターとヘッダーを検証」を有効にします。

### 変換とステータスコード

非プロキシ統合では、**マッピングテンプレート**によって、リクエストやレスポンスの形を変えられます。フィールド名の変更、コンテキストからの値の追加、JSON の平坦化などです。**ゲートウェイレスポンス**は、API Gateway 自身が返すエラー応答をカスタマイズします（たとえば、キーがないときの `403`、スロットリングの `429`、統合のタイムアウトの `504`）。統合レスポンスでは、バックエンドの結果やエラーを特定の HTTP ステータスコードに対応付けられます。これがステータスコードの上書きです（たとえば、エラーを含むバックエンドの `200` を `404` に変える）。Lambda プロキシでは、関数が返すオブジェクトの中で、直接ステータスコードを設定します。

### スロットリング、API キー、使用量プラン

API Gateway は、いくつかのレベルでスロットリングします。リージョンごとのアカウントレベル（クォータのページでは、トークンバケットアルゴリズムによるバースト容量に加えて、毎秒 10,000 リクエスト）、ステージやメソッドごとの設定、そして使用量プランによるクライアントごとの設定です。**使用量プラン**は、スロットル（レートとバースト）とクォータ（1 日、週、月ごとのリクエスト数）を定義し、それらを **API キー**に結び付けます。API キーはクライアントを識別し、利用量を計測します。API キーは認証のためのセキュリティ機構では**ありません**。認証には IAM、Cognito、Lambda オーソライザーを使います（セキュリティのレッスンを参照）。上限を超えたクライアントは `429 Too Many Requests` を受け取ります。

### CORS

ブラウザは、API が許可しない限り、別のオリジンの API を Web ページから呼び出すことを遮断します。これが **CORS（クロスオリジンリソース共有）**です。カスタムヘッダーや JSON のコンテンツタイプを使う呼び出しでは、ブラウザはまず `OPTIONS` の**プリフライト**リクエストを送ります。API は、`Access-Control-Allow-Origin`、`Access-Control-Allow-Methods`、`Access-Control-Allow-Headers` で応答する必要があります。API Gateway では、リソースで CORS を有効にします。REST API では、これによって `OPTIONS` メソッド（モック統合）が追加されます。Lambda プロキシ統合では、プロキシが自動では追加しないため、**実際の**レスポンス（`GET`、`POST`）にも `Access-Control-Allow-Origin` ヘッダーを含める必要があります。HTTP API には、これを処理する CORS の設定があります。

**再デプロイを忘れること。** REST API の変更は、ステージへの**デプロイメント**を作成して初めて有効になります。

```oca-walkthrough
{
  "id": "dva3-l-1-1e-apigw-lifecycle",
  "mode": "flow",
  "platform": "Amazon API Gateway",
  "title": "API Gateway の REST API で POST /orders リクエストを追う",
  "caption": "この REST API は JWT オーソライザー、リクエスト検証、Lambda 統合を使用します。",
  "trademark": "AWS 公式ドキュメントに基づく説明図です。Amazon Web Services および AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "nodes": [
    {
      "id": "client",
      "label": "Client",
      "sub": "HTTPS リクエスト"
    },
    {
      "id": "auth",
      "label": "Authorizer",
      "sub": "JWT / orders.write"
    },
    {
      "id": "throttle",
      "label": "Stage & Throttle",
      "sub": "レートとバースト上限"
    },
    {
      "id": "backend",
      "label": "Integration",
      "sub": "Lambda または HTTP"
    }
  ],
  "steps": [
    {
      "label": "1. HTTPS リクエスト受信",
      "note": "API Gateway が TLS を終端しルートとメソッドを照合します。",
      "activeNodes": [
        "client"
      ]
    },
    {
      "label": "2. 認可を評価",
      "note": "JWT オーソライザーは POST /orders のトークンを検証します。有効期限切れなら 401、有効なトークンに必須の orders.write スコープがなければ 403 が返ります。",
      "activeNodes": [
        "auth"
      ]
    },
    {
      "label": "3. throttling と検証を適用",
      "note": "検証を有効にすると、不正なリクエスト本文に 400 が返ることがあります。上限を超えたリクエストには 429 が返ることがあります。どちらも Lambda 統合の呼び出し前に発生します。",
      "activeNodes": [
        "throttle"
      ]
    },
    {
      "label": "4. バックエンド統合を呼び出し",
      "note": "認可済みリクエストが Lambda または HTTP エンドポイントを呼び出します。",
      "activeNodes": [
        "backend"
      ]
    }
  ]
}
```

## バックエンドエラー、CORS、リクエスト検証を適切に処理する

正しいステータスコードと CORS ヘッダーを返す Lambda プロキシのハンドラーは次のとおりです。

```python
import json

def handler(event, context):
    try:
        body = json.loads(event.get("body") or "{}")
        order_id = save_order(body)           # your business code
        status, payload = 201, {"orderId": order_id}
    except KeyError as e:
        status, payload = 400, {"error": f"missing field {e}"}
    return {
        "statusCode": status,
        "headers": {
            "Content-Type": "application/json",
            "Access-Control-Allow-Origin": "https://shop.example.com",
        },
        "body": json.dumps(payload),     # body must be a string
    }
```

`statusCode` がない、または `body` が文字列ではなく辞書である返り値は、API Gateway に `502 Bad Gateway`（「malformed Lambda proxy response」）を返させます。これは試験の典型的な症状です。

本文のモデルを定義し、検証を有効にします（SAM や CloudFormation が受け付ける OpenAPI の拡張の抜粋です）。

```yaml
x-amazon-apigateway-request-validators:
  all:
    validateRequestBody: true
    validateRequestParameters: true
x-amazon-apigateway-request-validator: all
components:
  schemas:
    NewOrder:
      type: object
      required: [sku, quantity]
      properties:
        sku:      {type: string}
        quantity: {type: integer, minimum: 1}
```

AWS CLI v2 を使い、大量のリクエストを送るパートナーを使用量プランで絞ります。

```bash
aws apigateway create-usage-plan --name partner-a \
  --throttle burstLimit=50,rateLimit=20 \
  --quota limit=100000,period=MONTH \
  --api-stages apiId=a1b2c3d4e5,stage=prod

aws apigateway create-api-key --name partner-a-key --enabled
aws apigateway create-usage-plan-key --usage-plan-id "$PLAN_ID" \
  --key-id "$KEY_ID" --key-type API_KEY
```

メソッドで「API キーが必要」を有効にし、クライアントは `x-api-key` ヘッダーでキーを送ります。これらの変更の後、形式の不正な本文はゲートウェイで `400` を受けて止まり、パートナーはプランを超えると `429` を受け取り、ブラウザのプリフライトは成功します。

バックエンドが単にテーブルへ書き込むだけの場合は、**AWS サービス統合**を使って Lambda 関数を取り除けます。統合リクエストは JSON の本文を DynamoDB の `PutItem` 呼び出しに対応付け、API Gateway は `dynamodb:PutItem` を許可するロールを引き受けます。部品が減るため、遅延とコストが下がります。その代わり、VTL のテンプレートはテストしにくくなります。

:::predict Lambda が呼ばれる前に API Gateway が 403 や 401 を返す場合、最初にどこを調べますか。
Lambda ハンドラーの前に、API Gateway のオーソライザー、リソースポリシー、使用量プランキー、IAM 権限を確認します。
:::

:::warning 認可確認なしでバックエンド Lambda を公開しない
- **誤ったプロキシの形で返すこと。** `statusCode` がない、または `body` が文字列ではないと `502` になります。`json.dumps(payload)` を返してください。
- **CORS を `OPTIONS` だけに設定すること。** 関数が `Access-Control-Allow-Origin` を送らないと、ブラウザは実際のレスポンスを依然として遮断します。
- **API キーを認証として使うこと。** 誰でもキーをコピーできます。IAM、Cognito、または Lambda オーソライザーと組み合わせてください。
- **Lambda の中だけで検証すること。** 不正な呼び出しのたびに料金が発生します。ゲートウェイで検証してください。
- **ゲートウェイのタイムアウトを無視すること。** 統合には最大時間があります。長いジョブは `202 Accepted` で応答し、非同期で（キューや Step Functions を使って）完了させてください。
- **HTTP API で足りる場合に REST API を選ぶ、またはその逆をすること。** HTTP API には、使用量プランやリクエストの検証を追加できません。
:::

:::exam-lens REST API と HTTP API、各オーソライザーの挙動を区別する
- 必要な機能から、REST、HTTP、WebSocket API を選べるようにしてください。
- Lambda プロキシのレスポンス形式と、その形式が不正なときの `502` の症状を理解してください。
- モデルを使ったリクエストの検証で、ゲートウェイで不正な入力を拒否し、マッピングテンプレートや統合レスポンスでデータを変換し、ステータスコードを上書きできるようにしてください。
- 使用量プラン、API キー、スロットリングを適用してバックエンドを守り、キーは認証ではないことを理解してください。
- プリフライトと実際のレスポンスの両方に正しいヘッダーを付けて、CORS エラーを修正できるようにしてください。

重要なポイント:

- API Gateway は、認証、スロットリング、検証、変換によってバックエンドの前に立ちます。
- REST API は最も多くの機能を持ち、HTTP API は安くシンプルです。
- Lambda プロキシは生のリクエストを渡し、`statusCode`、`headers`、文字列の `body` を期待します。
- モデルとバリデーターは、バックエンドが実行される前に `400` を返します。
- 使用量プランは API キーを通じてクライアントを計測し、スロットリングします。API キーは認証にはなりません。
- CORS には、プリフライトと実際のレスポンスの両方に正しいヘッダーが必要です。
:::
