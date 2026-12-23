---
id: dva3-l-1.2d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.2
lang: ja
title: Lambdaのイベントソースで準リアルタイムにデータを処理する
summary: SQS、Kinesis、DynamoDB Streamsのイベントソースマッピング、バッチサイズとバッチウィンドウ、イベントフィルタリング、エラー制御、S3とAPIイベントでのLambdaについて説明します。
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-eventsourcemapping.html
  title: How Lambda processes records from stream and queue-based event sources
  checked: 2026-12-13
  expect:
  - event source mapping
  - batch
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-sqs.html
  title: Using Lambda with Amazon SQS
  checked: 2026-12-13
  expect:
  - visibility timeout
  - batch size
  - maximum concurrency
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-kinesis.html
  title: Using Lambda with Amazon Kinesis Data Streams
  checked: 2026-12-13
  expect:
  - shard
  - parallelization factor
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-ddb.html
  title: Using Lambda with Amazon DynamoDB
  checked: 2026-12-13
  expect:
  - trim_horizon
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-eventfiltering.html
  title: Control which events Lambda sends to your function
  checked: 2026-12-13
  expect:
  - filter
---

:::brief 1 件の不正な SQS レコードがバッチ全体の再試行を引き起こした
決済チームは、すべてのカード取引をDynamoDBテーブルに保存しています。決済サービスにコードを追加せずに、書き込みのたびに数秒以内の不正検知を行いたいと考えています。Kinesisストリームからの2つ目のフィードは、Webのクリックストリームイベントを運び、1分ごとに集計しなければなりません。3つ目のキューには画像処理ジョブが入っており、下流のAPIに過負荷をかけてはいけません。これら3つはすべてLambdaの**イベントソースマッピング**で解決できますが、ソースごとにバッチ処理、順序、エラーのルールが異なります。
:::

## SQS、Kinesis、DynamoDB Streams のイベントソースマッピングを設定する

### イベントソースマッピングとは

**イベントソースマッピング(ESM)**は、**ソースからの読み取りを代わりに行い**、バッチを使って関数を呼び出すLambdaのリソースです。ポーリングのループを自分で書く必要はありません。Lambdaがソース(SQS、Kinesis、DynamoDB Streams、Amazon MQ、Kafkaなど)をポーリングし、バッチを組み立て、そのバッチを使って関数を同期的に呼び出します。成功すると、メッセージを削除するか、位置を進めます。実行ロールには、ソースからの読み取りを許可しておく必要があります(たとえば`sqs:ReceiveMessage`、`sqs:DeleteMessage`、`sqs:GetQueueAttributes`、またはKinesisの読み取りアクション)。

ESMは関数を同期的に呼び出すため、エラーはポーラーに返されます。再試行を決めるのもポーラーです。そのため、以下ではソースごとに動作が異なります。

### 共通の設定

- **バッチサイズ**: 1回の呼び出しで送られるレコードの最大数です。バッチを大きくすると呼び出し回数とコストは減りますが、1件の失敗が影響するレコードも増えます。また、ペイロードは呼び出しサイズの上限内に収まる必要があります(同期呼び出しのペイロードは6MB)。
- **バッチウィンドウ**(`MaximumBatchingWindowInSeconds`): 遅いソースから大きなバッチを作るため、呼び出し前にLambdaがレコードを集める時間です。ウィンドウを長くすると呼び出しは減りますが、レイテンシは増えます。
- **フィルター条件**: どのレコードで関数を呼び出すかを選ぶJSONパターンです(EventBridgeのパターンと同様)。一致しないレコードは、呼び出しなしで破棄されます(キューの場合は削除されます)。これによりコストを抑えられます。
- **失敗時の送信先**、**最大再試行回数**、**最大レコード経過時間**(ストリーム向け)。

### イベントソースとしてのSQS

Lambdaは、キューの深さに応じてポーラーの数を増減させます。関数は、キューの可視性タイムアウトの中でバッチを処理できる必要があります。そのため、可視性タイムアウトを関数のタイムアウトより長く設定してください。関数が失敗すると、バッチ全体が再び見えるようになります(部分的なバッチレスポンスを使うと、その範囲を限定できます)。`maxReceiveCount`を超えたメッセージは、キューのDLQに送られます。

マッピングの**最大同時実行数**は、1つのSQSソースが引き起こせる同時呼び出しの数を制限します。関数全体の予約済み同時実行数を下げずに、下流のシステムを守るために使います。標準キューは少なくとも1回の配信を行うため、ハンドラーは冪等でなければなりません。FIFOキューでは、Lambdaは同じメッセージグループのメッセージを順番に処理します。

### イベントソースとしてのKinesisとDynamoDB Streams

ストリームはシャードごとに順序が保たれます。Lambdaは各シャードを、順番に1バッチずつ読み取ります。そのため、次のような性質があります。

- 失敗したバッチは**そのシャードをブロックします**。Lambdaは、成功するか、ストリームから期限切れになるまで同じレコードを再試行します。1件の有害なレコードが、その後ろのすべてを遅らせることがあります。
- 被害を抑える制御: **最大再試行回数**、**最大レコード経過時間**、**関数エラー時のバッチの二分割**(失敗したバッチを2つに分け、問題のレコードを切り分けます)、**部分的なバッチレスポンス**(最初に失敗したシーケンス番号を報告します)、そして**失敗時の送信先**(SQSキューまたはSNSトピック。失敗したバッチのメタデータを受け取るので、ストリームからレコードを取り直せます)。
- **並列化係数**(1から10)は、シャードごとに複数のバッチを同時に処理します。パーティションキーごとの順序は保たれます。
- **開始位置**: `TRIM_HORIZON`(最も古いレコードから)、`LATEST`(新しいレコードのみ)、または`AT_TIMESTAMP`(Kinesisのみ)です。
- **タンブリングウィンドウ**を使うと、バッチ間で状態を受け渡し、固定の期間(たとえば1分あたりの件数)にわたって呼び出しを集計できます。

DynamoDB Streamsは、テーブルへの変更を記録します(ストリームのビュータイプは`KEYS_ONLY`、`NEW_IMAGE`、`OLD_IMAGE`、`NEW_AND_OLD_IMAGES`から選びます)。テーブルでストリームを有効にし、そのストリームのARNに対してESMを作成します。

### 準リアルタイム処理のその他のトリガー

- **Amazon S3のイベント通知**は、オブジェクトが作成または削除されたときに関数を非同期で呼び出します。プレフィックスとサフィックスのフィルターで、どのキーが発火するかを限定できます。
- **API Gateway**と**ALB**は、関数を同期的に呼び出します。
- **EventBridge**と**SNS**は、非同期で呼び出します。

### 選び方

| ソース | 順序 | 有害なレコードの影響 | 典型的な用途 |
|---|---|---|---|
| SQS標準 | なし | バッチは戻され、`maxReceiveCount`の後にDLQへ | 作業キュー、バッファリング |
| SQS FIFO | メッセージグループごと | そのメッセージグループをブロック | 順序が重要な業務イベント |
| Kinesis | シャードごと | 修正または期限切れまでシャードをブロック | クリックストリーム、テレメトリ |
| DynamoDB Streams | アイテムのキーごと | シャードをブロック | 変更データキャプチャ、監査、トリガー |
| S3、SNS、EventBridge | なし | Lambdaが再試行し、その後DLQまたは送信先へ | イベントへの反応 |

**標準キューに順序を期待すること。**

## 部分バッチ応答を有効にして異常レコードだけ分離する

不正検知のマッピングを作成します。挿入と高額な取引だけを対象にします。

```bash
aws lambda create-event-source-mapping \
  --function-name fraud-check \
  --event-source-arn arn:aws:dynamodb:eu-west-1:111122223333:table/Payments/stream/2026-11-01T00:00:00.000 \
  --starting-position LATEST \
  --batch-size 100 \
  --maximum-batching-window-in-seconds 2 \
  --maximum-retry-attempts 3 \
  --maximum-record-age-in-seconds 3600 \
  --bisect-batch-on-function-error \
  --destination-config '{"OnFailure":{"Destination":"arn:aws:sqs:eu-west-1:111122223333:fraud-failed"}}' \
  --filter-criteria '{"Filters":[{"Pattern":"{\"eventName\":[\"INSERT\"],\"dynamodb\":{\"NewImage\":{\"amount\":{\"N\":[{\"numeric\":[\">\",1000]}]}}}}"}]}'
```

ストリームのバッチを処理するハンドラーは次のとおりです。

```python
def handler(event, context):
    for rec in event["Records"]:
        if rec["eventName"] != "INSERT":
            continue
        image = rec["dynamodb"]["NewImage"]          # DynamoDB JSON, values typed
        amount = int(image["amount"]["N"])
        check(image["paymentId"]["S"], amount)
    return {"batchItemFailures": []}
```

1件のレコードで`check`が例外を投げると、関数は失敗します。Lambdaは最大3回再試行し、バッチを二分割して問題のレコードを切り分けます。それでも失敗すると、メタデータを失敗キューに送ります。その後シャードは先へ進むので、1件の不正な決済によって不正検知が永久に止まることはありません。

SQSの画像処理ジョブでは、下流のAPIへの負荷を抑えます。

```bash
aws lambda create-event-source-mapping --function-name image-job \
  --event-source-arn arn:aws:sqs:eu-west-1:111122223333:image-jobs \
  --batch-size 10 \
  --scaling-config MaximumConcurrency=5 \
  --function-response-types ReportBatchItemFailures
```

1分ごとのクリックストリームの集計には、60秒のタンブリングウィンドウを使うKinesisのマッピングを使います。呼び出しは前のバッチからの実行中の`state`を受け取って加算し、ウィンドウの最後の呼び出しで合計を返します。状態にはサイズの上限があるため、小さく保ってください。

:::predict 1 件の不正な SQS メッセージで同バッチの正常な 9 件まで再処理されるのをどう防ぎますか。
ReportBatchItemFailures を有効にし、batchItemFailures に失敗したメッセージ ID だけ返します。
:::

:::warning 1 件の不正メッセージのために未処理例外でバッチ全体を落とさない
- **SQSで可視性タイムアウトが関数のタイムアウトより短いこと。** メッセージが2回処理されます。
- **部分的なバッチレスポンスを使わないこと。** 1件の不正なレコードでバッチ全体が繰り返されます。
- **有害なレコードが、無限の再試行でストリームのシャードをブロックさせること。** 最大再試行回数、レコードの経過時間、失敗時の送信先を設定してください。
- **遅い関数で大きすぎるバッチサイズを使うこと。** タイムアウトするとバッチ全体が失われ、再試行されます。バッチサイズは処理時間に合わせてください。
- **ストリームの保持期間を忘れること。** 関数の停止が保持期間(Kinesisでは既定で24時間)より長いと、読み取られる前にレコードが失われます。
- **DynamoDB JSONを通常のJSONとして読むこと。** ストリームのレコードは`{"N": "5"}`のように型付きの値を使います。SDKのデシリアライザを使ってください。
:::

:::exam-lens ソースごとのバッチサイズ、ウィンドウ、エラー処理を選ぶ
- イベントソースマッピングを説明できるようにします。Lambdaがポーリングし、バッチにまとめ、同期的に呼び出し、削除またはチェックポイントを処理します。
- バッチサイズとバッチウィンドウを調整し、フィルター条件を使って不要な呼び出しを避けます。
- キュー(可視性タイムアウト、DLQ、部分的なバッチ)とストリーム(再試行の上限、レコードの経過時間、二分割、失敗時の送信先)に適したエラー制御を選べるようにします。
- 最大同時実行数または予約済み同時実行数で、下流への負荷を制限します。
- S3、API、ストリーム、キューのシナリオに合ったトリガーの種類を選べるようにします。

重要なポイント:

- イベントソースマッピングを使うと、LambdaはSQS、Kinesis、DynamoDB Streamsなどからレコードを読み取り、バッチを使って関数を呼び出せます。
- バッチサイズ、バッチウィンドウ、フィルターは、レイテンシとコストおよび呼び出し回数のトレードオフを決めます。
- キューは可視性タイムアウトとDLQで再試行します。ストリームは順序を守って再試行し、シャードをブロックすることがあるため、再試行の上限、二分割、失敗時の送信先を設定してください。
- 部分的なバッチレスポンスを使うと、成功したレコードを繰り返さずに済みます。
- 最大同時実行数と予約済み同時実行数は、下流のシステムを守ります。
:::
