---
id: dva3-l-1.1d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: ja
title: Amazon EventBridge と AWS Step Functions によるイベント駆動パターン
summary: イベントバス、ルールとイベントパターン、スケジュールとデッドレターキュー、そして Step Functions のステートマシンがより適したコーディネーターになる場合を説明します。
sources:
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rules.html
  title: Amazon EventBridge rules
  checked: 2026-12-13
  expect:
  - rule
  - event bus
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-patterns.html
  title: Amazon EventBridge event patterns
  checked: 2026-12-13
  expect:
  - event pattern
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rule-dlq.html
  title: Using dead-letter queues in EventBridge
  checked: 2026-12-13
  expect:
  - dead-letter
- url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
  title: Handling errors in Step Functions workflows
  checked: 2026-12-13
  expect:
  - retry
  - catch
- url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-standard-vs-express.html
  title: Choosing workflow type in Step Functions
  checked: 2026-12-13
  expect:
  - express
  - standard
---

:::brief 複数段階の出荷処理に分岐、待機、補償処理が必要
物流会社は、3 つのことに反応させたいと考えています。自社のアプリケーションからの荷物スキャンのイベント、S3 バケットに届くファイル、毎晩 02:00 に実行されるジョブです。それぞれが別のコードを起動する必要があります。さらに、新しいチームが、プロデューサーに手を加えずに 4 つ目のコンシューマーを追加したいと考えています。その後、同じ会社は、複数ステップからなる「返送荷物」のプロセスも必要としています。ラベルを作成し、顧客がスキャンするのを待ち、支払いを返金し、返金が失敗した場合は補償処理を行います。最初の要件には Amazon EventBridge を、2 つ目の要件には AWS Step Functions を使います。
:::

## Amazon EventBridge ルーティングと AWS Step Functions を比較する

### Amazon EventBridge: バス、イベント、ルール、ターゲット

Amazon EventBridge は、サーバーレスのイベントルーターです。構成要素は次のとおりです。

- **イベント**: 何かが起きたことを示す JSON ドキュメントです。常に `source`、`detail-type`、`detail` などのフィールドを持ち、`time` や `account` などのメタデータも含みます。
- **イベントバス**: イベントが送られる経路です。すべてのアカウントには、AWS サービスからのイベントを受け取る**デフォルト**のバスがあります。アプリケーション用に**カスタム**バスを作成でき、SaaS パートナーからのイベントはパートナーバスで受け取れます。
- **ルール**: バスに関連付けられ、**イベントパターン**でイベントに一致するか、**スケジュール**に従って起動します。一致したイベントは、そのルールに関連付けたターゲットに送られます。
- **ターゲット**: イベントの送り先です。たとえば、Lambda 関数、SQS キュー、SNS トピック、Step Functions のステートマシン、Kinesis ストリーム、API の送信先（HTTPS エンドポイント）、別のバスなどです。

ルールはポーリングしません。プロデューサーが `PutEvents` を呼び出す（または AWS サービスが自動でイベントを発行する）と、バスがルールを評価し、ターゲットにプッシュします。

### イベントパターン

イベントパターンは、イベントの構造を写し取った JSON です。フィールドの値が指定したリストに含まれると一致します。リストは「いずれか」を意味します。プレフィックス、数値の範囲、フィールドの存在などでも一致させられます。

```json
{
  "source": ["logistics.parcels"],
  "detail-type": ["ParcelScanned"],
  "detail": {
    "status": ["DELIVERED", "RETURNED"],
    "weightKg": [{"numeric": [">", 20]}]
  }
}
```

このパターンは、配達済みまたは返送された、20 kg を超える荷物にだけ一致します。それ以外のイベントは、このルールでは無視され、コンシューマーにとって費用はかかりません。バスで絞り込む方が、すべてを受け取ってからコードで捨てるより安くて単純です。

### スケジュール

ルールは、代わりにスケジュールで実行することもできます。**rate** 式（`rate(5 minutes)`）または **cron** 式（`cron(0 2 * * ? *)`、6 つのフィールド、ルールでは UTC）を使います。EventBridge Scheduler は、1 回限りや繰り返しのスケジュール用の新しいサービスで、独自のタイムゾーン対応があります。ただし、試験ガイドの概念は同じです。時計がイベントを発行し、それがターゲットを起動します。

### 信頼性: 再試行とデッドレターキュー

EventBridge は、再試行可能なエラーで失敗したときに、ターゲットへの配信を再試行します。ターゲットごとに**再試行ポリシー**（イベントの最大保持期間と最大再試行回数）を設定でき、配信できなかったイベントを受け取る SQS キューである**デッドレターキュー**を関連付けられます。DLQ がないと、再試行後も配信できないイベントは破棄されます。この違いを覚えてください。EventBridge の DLQ が捕捉するのは、ターゲットへの**配信**の失敗です。ターゲットのコード内で起きた失敗は、ターゲット側の責任です（Lambda 関数には独自の DLQ や送信先があります）。

EventBridge には、イベントを保存する**アーカイブ**と、保存したイベントをバスに送り直す**リプレイ**もあります。新しいコンシューマーが過去のイベントを必要とする場合や、バグを修正した後に役立ちます。

### スキーマとテスト

スキーマレジストリは、イベントの構造を保存し、コードのバインディングを生成できます。そのため、チームはイベントの形について合意できます。開発中は、コンソールで、または `aws events test-event-pattern` を使って、サンプルイベントに対してパターンをテストできます。

### AWS Step Functions: オーケストレーション

Step Functions の**ステートマシン**は、JSON ドキュメントである **Amazon States Language (ASL)** で定義します。ステートには、`Task`（作業を実行する。たとえば Lambda を呼び出す、または AWS API を直接呼び出す）、`Choice`（分岐）、`Parallel`、`Map`（反復）、`Wait`、`Pass`、`Succeed`、`Fail` があります。組み込みの**インテグレーション**により、つなぎの Lambda 関数を書かずに、多くの AWS サービスの API を呼び出せます。

エラー処理はコードで書くのではなく、宣言します。`Retry` ブロックは、エラー名、間隔、バックオフの倍率、最大試行回数を設定します。`Catch` ブロックは、再試行を使い切ったときに回復用のステートへ遷移させます。これが**補償**（先行ステップの取り消し）の実装方法です。

ワークフローの種類は 2 つあります。

| | Standard | Express |
|---|---|---|
| 実行時間 | 長時間実行（最大 1 年） | 短時間（最大 5 分） |
| 実行モデル | 1 回だけの実行、全履歴を保持 | 少なくとも 1 回、結果は CloudWatch Logs に出力 |
| 料金 | 状態遷移ごと | 実行回数と実行時間ごと |
| 用途 | 注文処理、承認、人の待機 | 大量のイベント処理、ストリーミング ETL |

Standard ワークフローは、タスクトークンを待つこともできます。つまり、外部システム（または人）が `SendTaskSuccess` や `SendTaskFailure` で呼び出し直すまで、ステートが一時停止します。

### どちらをいつ使うか

独立したコンシューマーにイベントを**ルーティング**する場合は EventBridge を使います（コレオグラフィ）。分岐、待機、再試行、ロールバックを伴う順序立ったプロセスを、1 つの見える定義で管理する必要がある場合は Step Functions を使います（オーケストレーション）。両者はよく組み合わせられます。EventBridge のルールがステートマシンを起動します。

**ロールバックが必要なプロセスをコレオグラフィで実装すること。** 互いに反応する多数のルールでは、ステップを簡単には取り消せません。`Catch` 経路を持つ Step Functions を使ってください。

## イベントルール、再試行、Catch 経路を明示的にモデル化する

AWS CLI v2 で、カスタムバスと 2 つのルールを作成します。

```bash
aws events create-event-bus --name logistics

aws events put-rule --event-bus-name logistics --name delivered-parcels \
  --event-pattern file://pattern.json

aws events put-targets --event-bus-name logistics --rule delivered-parcels \
  --targets 'Id=notify,Arn=arn:aws:lambda:eu-west-1:111122223333:function:notify-customer,DeadLetterConfig={Arn=arn:aws:sqs:eu-west-1:111122223333:eb-dlq},RetryPolicy={MaximumRetryAttempts=5,MaximumEventAgeInSeconds=3600}'

aws events put-rule --name nightly-cleanup --schedule-expression 'cron(0 2 * * ? *)'
```

Lambda ターゲットの場合、関数には EventBridge による呼び出しを許可するリソースポリシーが必要です（プリンシパルを `events.amazonaws.com`、ソースをルールの ARN とした `aws lambda add-permission`）。ルールは一致するのに何も実行されない原因として、権限の欠如がよくあります。SQS、SNS などのターゲットも権限が必要です。ターゲット側のリソースポリシーか、EventBridge がターゲット向けに引き受ける IAM ロールのどちらかを使います。

プロデューサーのコードは、カスタムバス名を指定して発行します。

```python
import json, boto3
eb = boto3.client("events")
resp = eb.put_events(Entries=[{
    "EventBusName": "logistics",
    "Source": "logistics.parcels",
    "DetailType": "ParcelScanned",
    "Detail": json.dumps({"parcelId": "P-1042", "status": "DELIVERED", "weightKg": 22}),
}])
assert resp["FailedEntryCount"] == 0   # PutEvents can partially fail
```

`FailedEntryCount` を確認してください。一部のエントリが失敗していても、`PutEvents` の呼び出しは成功を返すからです。

「返送荷物」のプロセスについては、次の ASL で、返金を backoff 付きで 2 回再試行し、それでも失敗した場合は補償ステップを実行します。

```json
{
  "StartAt": "CreateLabel",
  "States": {
    "CreateLabel": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "create-label", "Payload.$": "$"}, "Next": "Refund"},
    "Refund": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "refund-payment", "Payload.$": "$"},
      "Retry": [{"ErrorEquals": ["States.TaskFailed"], "IntervalSeconds": 2,
                 "MaxAttempts": 2, "BackoffRate": 2.0}],
      "Catch": [{"ErrorEquals": ["States.ALL"], "Next": "CancelLabel"}],
      "End": true},
    "CancelLabel": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "cancel-label", "Payload.$": "$"}, "End": true}
  }
}
```

:::predict EventBridge ルール単独ではなく AWS Step Functions を選ぶべき場面はいつですか。
明示的な状態遷移、並列分岐、待機、再試行、ロールバックを 1 つの実行として追跡したい場合です。
:::

:::warning 複雑なワークフロー状態を Lambda 連鎖の中に隠さない
- **ルールは一致するがターゲットが実行されない。** ターゲットの権限（Lambda のリソースポリシー、SQS のキューポリシー、IAM ロール）を確認してください。EventBridge は、失敗を `FailedInvocations` メトリクスで報告します。
- **`PutEvents` がすべてか無かかだと思い込むこと。** `FailedEntryCount` を確認し、失敗したエントリを再試行してください。
- **ルールのターゲットに DLQ がないこと。** 配信できないイベントは、再試行期間の後に失われます。
- **パターンが広すぎる、または誤入力されている。** 一度も一致しないパターンは、何も起きないという形で現れます。`test-event-pattern` と実際のサンプルイベントでテストしてください。
- **非常に大量の短いジョブに Standard ワークフローを使うこと。** 状態遷移ごとの料金が積み重なります。その場合は Express ワークフローが適しています。
- **ワークフロー内のすべての Lambda に再試行を書くこと。** `Retry` と `Catch` はステートマシンに宣言し、動作を 1 か所で見えるようにしてください。
:::

:::exam-lens EventBridge コレオグラフィと Step Functions オーケストレーションを選ぶ
- 複数のターゲットへのイベントのルーティングとフィルタリングには EventBridge を、調整された複数ステップのワークフローには Step Functions を選んでください。
- イベントパターンを書く、または読んで、イベントが一致するかどうかを判断できるようにしてください。
- スケジュールルール（rate と cron）、アーカイブとリプレイ、配信に失敗したターゲットのための DLQ を理解してください。
- 所要時間、ボリューム、1 回だけの実行の要件から、Standard と Express のワークフローを選べるようにしてください。
- エラー処理と補償のために、ステートマシンで `Retry` と `Catch` を使えるようにしてください。

重要なポイント:

- EventBridge は、イベントパターンまたはスケジュールを使うルールによって、バスからターゲットへイベントをルーティングします。
- ターゲットには再試行ポリシーと DLQ を追加してください。`PutEvents` の後には `FailedEntryCount` を確認してください。
- アーカイブとリプレイは、新しいコンシューマーや復旧に役立ちます。
- Step Functions のステートマシン（ASL）は、宣言的な Retry、Catch、Choice、Parallel、Map を使ってステップを調整します。
- Standard ワークフローは長時間実行で 1 回だけの実行、Express ワークフローは短時間で大量のボリュームに向いています。
:::
