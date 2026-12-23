---
id: dva3-l-1.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.2
lang: ja
title: Lambda の呼び出しタイプ、再試行、送信先、デッドレターキュー
summary: 同期、非同期、ポーリングによる呼び出しと、それぞれのエラー処理、そして送信先とデッドレターキューが失敗したイベントを保持する仕組みを説明します。
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-invocation.html
  title: Invoking Lambda functions
  checked: 2026-12-13
  expect:
  - synchronous
  - asynchronous
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-error-handling.html
  title: Handling errors for an asynchronous Lambda invocation
  checked: 2026-12-13
  expect:
  - 6 hours
  - retries
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-retain-records.html
  title: Capturing records of Lambda asynchronous invocations
  checked: 2026-12-13
  expect:
  - dead-letter queue
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-configuring.html
  title: Configuring asynchronous invocation
  checked: 2026-12-13
  expect:
  - destination
- url: https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html
  title: Handling errors for an SQS event source in Lambda
  checked: 2026-12-13
  expect:
  - reportbatchitemfailures
---

:::brief 非同期 Lambda ジョブが再試行上限後にイベントを落とした
サポートポータルは、添付ファイルを S3 にアップロードします。S3 のイベントが Lambda 関数を呼び出し、関数は各ファイルをスキャンして、判定結果を DynamoDB に書き込みます。先週の火曜日、スキャンサービスが 2 時間停止しました。一部のファイルはスキャンされないままになり、顧客から苦情が来るまで誰も気づきませんでした。何も黙って消えないように、関数をどのように呼び出すか、Lambda がどのように再試行するか、失敗したイベントがどこに行き着くかを決める必要があります。
:::

## 同期、非同期、イベントソースマッピングの呼び出しを比較する

### Lambda がコードを実行する 3 つの方法

| モデル | 呼び出す主体 | 待つか | 例 | エラー時に再試行する主体 |
|---|---|---|---|---|
| **同期** | 呼び出し側が起動し、応答を待つ | はい | API Gateway、Application Load Balancer、`RequestResponse` を指定した SDK の `Invoke`、Cognito のトリガー | 呼び出し側 |
| **非同期** | 呼び出し側がイベントを Lambda の内部キューに渡し、`202` を受け取る | いいえ | S3、SNS、EventBridge、`Event` を指定した SDK の `Invoke` | Lambda |
| **ポーリング型**（イベントソースマッピング） | Lambda がソースをポーリングし、バッチで関数を呼び出す | 該当なし | SQS、Kinesis、DynamoDB Streams、Amazon MQ、Kafka | ソースによる |

シナリオの S3 トリガーは非同期なので、再試行は Lambda が担当します。

### 同期のエラー

同期呼び出しでは、エラーは応答の中で返されます。何をするかは呼び出し側（API Gateway や、あなたのコード）が決めます。Lambda が代わりに再試行することはありません。そのため、クライアントや SDK は、独自にバックオフ付きの再試行ロジックを持っています。

### 非同期のエラー

非同期呼び出しが失敗すると、Lambda は**再試行**します。既定では 2 回（合計 3 回の試行）再試行し、試行の間には遅延があります。また、再試行中はイベントを最大 6 時間保持します（スロットリングやシステムエラーは、この期間全体で再試行されることがあります）。関数の非同期構成で、**最大再試行回数**（0 から 2）と**最大イベント期間**を下げられます。それでもイベントが処理されない場合は、失敗の保存先を設定していない限り、**破棄されます**。

失敗したイベントを保持する方法は 2 つあります。

- **デッドレターキュー（DLQ）**: 試行が失敗した後にイベントのペイロードを受け取る、SQS キューまたは SNS トピックです。古くからある機能です。少数の属性とともにイベントを運びます。
- **送信先**: より新しく、情報量の多い選択肢です。**失敗時**と**成功時**の送信先を設定します。送信先は、別の Lambda 関数、SQS キュー、SNS トピック、EventBridge バスのいずれかです。送信先は**呼び出しレコード**を受け取ります。元のイベント、応答またはエラー、そしてリクエスト ID や概算の呼び出し回数などのコンテキストです。失敗の理由がレコードに示されるため、AWS は新しい作業には DLQ より送信先を推奨しています。DLQ と失敗時の送信先は併用できます。

関数の実行ロールには、送信先へ送る権限が必要です（`sqs:SendMessage`、`sns:Publish`、`events:PutEvents`、`lambda:InvokeFunction`）。

### ポーリング型ソース: バッチと部分的な失敗

SQS のイベントソースマッピングでは、Lambda がメッセージのバッチを読み取り、そのバッチに対して関数を 1 回呼び出します。関数が**例外を投げる**と、**バッチ全体**が（可視性タイムアウトの後に）キューに戻り、成功していたものも含めてすべてのメッセージが再試行されます。再処理を避けるには、**部分的なバッチ応答**（`ReportBatchItemFailures`）を有効にし、失敗したメッセージの ID を返します。

```python
def handler(event, context):
    failures = []
    for record in event["Records"]:
        try:
            process(record["body"])
        except Exception:
            failures.append({"itemIdentifier": record["messageId"]})
    return {"batchItemFailures": failures}
```

リストに含まれたメッセージだけがキューに戻ります。失敗し続けるメッセージは、`maxReceiveCount` 回の受信の後に、**キューのデッドレターキュー**へ移ります。SQS の場合、DLQ は関数ではなくキューに属します。ストリームソース（Kinesis、DynamoDB Streams）は動作が異なります。レコードはシャードごとに順序どおりに処理する必要があるため、失敗したバッチは成功するか期限切れになるまで、そのシャードをブロックします。制御方法はストリームのレッスンで示します。

### 冪等性

再試行と少なくとも 1 回の配信は、どこにでもあるため、関数は同じイベントを複数回見ることがあります。それを前提に設計してください。一意のリクエスト ID をキーとして使う、**条件式**（`attribute_not_exists`）を付けて書き込み、2 回目の書き込みが無害に失敗するようにする、またはキーを DynamoDB に保存する AWS Lambda 向けの Powertools の idempotency ユーティリティなどのライブラリを使う、といった方法があります。

### コードからの呼び出し

SDK の `Invoke` 呼び出しは `InvocationType` を取ります。`RequestResponse`（既定、同期）、`Event`（非同期）、`DryRun`（権限の検証のみ）です。`LogType=Tail` を指定すると、応答にログの最後の 4 KB が含まれます。テストで便利です。

**送信先への権限が欠けていること。** そうすると、失敗は消え、エラーのメトリクスしか見えなくなります。

```oca-walkthrough
{
  "id": "dva3-l-1-2b-lambda-async-flow",
  "mode": "flow",
  "platform": "AWS Lambda",
  "title": "非同期 Lambda 呼び出し、再試行、Destinations",
  "caption": "AWS Lambda は非同期イベントを内部キューに保持し、失敗転送前に最大 2 回再試行します。",
  "trademark": "AWS 公式ドキュメントに基づく説明図です。Amazon Web Services および AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "nodes": [
    {
      "id": "caller",
      "label": "Invoker",
      "sub": "非同期 Event 呼び出し"
    },
    {
      "id": "queue",
      "label": "Internal Queue",
      "sub": "Lambda 管理"
    },
    {
      "id": "fn",
      "label": "Lambda Function",
      "sub": "最大2回再試行"
    },
    {
      "id": "dest",
      "label": "Destination / DLQ",
      "sub": "OnFailure / OnSuccess"
    }
  ],
  "steps": [
    {
      "label": "1. 呼び出し元がイベント送信",
      "note": "内部キュー格納後に Lambda が 202 Accepted を返します。",
      "activeNodes": [
        "caller",
        "queue"
      ]
    },
    {
      "label": "2. 関数実行と再試行",
      "note": "エラー時は待機を挟んで最大 2 回追加で再試行します。",
      "activeNodes": [
        "fn"
      ]
    },
    {
      "label": "3. 最終結果を転送",
      "note": "上限超過の失敗は調査・再処理のため OnFailure Destination または DLQ へ送られます。",
      "activeNodes": [
        "dest"
      ]
    }
  ]
}
```

## 非同期失敗を Destinations または DLQ へルーティングする

スキャナー関数を、失敗を保持するように構成します。AWS CLI v2 を使います。

```bash
aws lambda put-function-event-invoke-config \
  --function-name file-scanner \
  --maximum-retry-attempts 2 \
  --maximum-event-age-in-seconds 3600 \
  --destination-config '{"OnFailure":{"Destination":"arn:aws:sqs:eu-west-1:111122223333:scan-failures"}}'
```

ロールがキューに書き込めるようにします。

```json
{"Effect":"Allow","Action":"sqs:SendMessage",
 "Resource":"arn:aws:sqs:eu-west-1:111122223333:scan-failures"}
```

キューの `ApproximateNumberOfMessagesVisible` に CloudWatch アラームを設定し、担当者に通知されるようにします。スキャンサービスが復旧したら、小さな関数かスクリプトが失敗キューを読み取り、イベントを送り直します。配信されるレコードは次の形です（省略あり）。

```json
{
  "version": "1.0",
  "timestamp": "2026-11-17T09:12:44.012Z",
  "requestContext": {
    "requestId": "9c3d...", "functionArn": "arn:aws:lambda:eu-west-1:111122223333:function:file-scanner:$LATEST",
    "condition": "RetriesExhausted", "approximateInvokeCount": 3
  },
  "requestPayload": { "Records": [ { "s3": { "object": { "key": "uploads/invoice.pdf" } } } ] },
  "responseContext": { "statusCode": 200, "functionError": "Unhandled" },
  "responsePayload": { "errorMessage": "scanner unreachable" }
}
```

`condition` には `RetriesExhausted` が表示され、ペイロードには元のイベントが含まれます。これで、停止は失われたファイルではなく、目に見えるバックログとして現れます。

同期の呼び出し側では、呼び出し側でエラーを処理します。SDK を使ってあるサービスから関数を呼び出すと、次のようになります。

```python
import json, boto3
lam = boto3.client("lambda")
resp = lam.invoke(FunctionName="price-quote", Payload=json.dumps({"sku": "A1"}).encode())
if resp.get("FunctionError"):             # function ran but raised an error
    raise RuntimeError(resp["Payload"].read().decode())
result = json.loads(resp["Payload"].read())
```

関数内で処理されない例外が起きても、`Invoke` API 自体は HTTP ステータス `200` を返し、`FunctionError` が設定されることに注意してください。ステータスコードだけを確認する呼び出し側は、これを見逃します。

:::predict 非同期呼び出しで単純な DLQ に対する Lambda Destinations の利点は何ですか。
成功・失敗の両方をより詳細なメタデータ付きで SQS、SNS、Lambda、EventBridge などへ転送できます。
:::

:::warning 非同期の fire-and-forget 呼び出しで失敗を放置しない
- **Lambda が同期のエラーを再試行すると思い込むこと。** 再試行しません。API Gateway は単に `502` または `500` を返します。
- **非同期の関数に失敗時の送信先がないこと。** 再試行の後、イベントは失われます。送信先か DLQ を追加し、それにアラームを設定してください。
- **SQS ソースの Lambda 関数に DLQ を設定すること。** その設定は非同期呼び出しに適用されます。SQS では、**キュー**の再配信ポリシーを設定してください。
- **SQS のバッチで 1 つの不正なメッセージのために例外を投げること。** すべてのメッセージが再試行され、副作用が繰り返されます。部分的なバッチ応答を使ってください。
- **冪等でないこと。** 再試行、重複、再生によって、二重に請求されたり、二重にメールが送られたりします。
- **可視性タイムアウトが関数のタイムアウトより短いこと。** 1 回目の呼び出しがまだ実行中に、メッセージが 2 回目の呼び出しに渡されることがあります。
:::

:::exam-lens 再試行回数、backoff、Destination と DLQ の違いを確認する
- イベントソースを同期、非同期、ポーリング型に分類し、誰が何回再試行するかを説明できるようにしてください。
- 失敗した非同期イベントを捕捉するために、（呼び出しレコード付きの）送信先か DLQ を選び、必要な IAM 権限を理解してください。
- 「バッチ全体が再処理される」という症状は部分的なバッチ応答で、「毒メッセージがシャードをブロックする」という症状はストリームの制御で修正できるようにしてください。
- 重複に耐えるために、冪等な設計を選べるようにしてください。
- `Invoke` の種類を理解してください。`RequestResponse`、`Event`、`DryRun` です。

重要なポイント:

- 同期の呼び出し側はエラーと再試行を処理します。Lambda は非同期イベントを再試行し（既定では 2 回、最大 6 時間）、送信先か DLQ を構成した場合にだけ失敗を保持します。
- 送信先は完全な呼び出しレコードを運び、成功と失敗の両方に対応します。
- SQS、Kinesis、DynamoDB Streams は Lambda がポーリングします。1 つの不正なレコードでバッチ全体を繰り返さないように、部分的なバッチ応答を使ってください。
- 各キューは自分の DLQ を持ちます。それにアラームを設定してください。
- 冪等なハンドラーを書いてください。
:::
