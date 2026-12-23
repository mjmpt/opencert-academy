---
id: dva3-l-1.1c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: ja
title: Amazon SQS と Amazon SNS によるメッセージング
summary: 'キュー、トピック、ファンアウト: 標準キューと FIFO キューの違い、可視性タイムアウト、ロングポーリング、デッドレターキュー、SNS のメッセージフィルタリングを説明します。'
sources:
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
  title: Amazon SQS visibility timeout
  checked: 2026-12-13
  expect:
  - visibility timeout
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
  title: Amazon SQS dead-letter queues
  checked: 2026-12-13
  expect:
  - dead-letter queue
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-short-and-long-polling.html
  title: Amazon SQS short and long polling
  checked: 2026-12-13
  expect:
  - long polling
- url: https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering.html
  title: Amazon SNS message filtering
  checked: 2026-12-13
  expect:
  - filter policy
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/quotas-messages.html
  title: Amazon SQS message quotas
  checked: 2026-12-13
  expect:
  - message retention
  - visibility timeout
---

:::brief 1 つの注文イベントを出荷、請求、分析へ配信する必要がある
チケット販売サイトは、チケットが購入されるたびに、確認メールを送り、ロイヤルティのポイント残高を更新し、監査レコードを書き込みます。この 3 つをすべて購入リクエストの中で実行すると、遅くなり、壊れやすくなります。先月は、メールプロバイダーが 10 分間停止し、すべての購入が失敗しました。Amazon SNS と Amazon SQS を使って 3 つの処理を切り離し、それぞれが失敗したり、遅くなったり、再試行したりしても、他の処理に影響しないようにします。
:::

## Amazon SQS キューと Amazon SNS トピックを意図的に組み合わせる

### Amazon SQS: キュー

Amazon Simple Queue Service (SQS) は、コンシューマーが処理するまでメッセージを保存します。プロデューサーは `SendMessage` を呼び出します。コンシューマーは `ReceiveMessage` を呼び出し、メッセージを処理してから `DeleteMessage` を呼び出します。読み取っただけではメッセージは削除されません。作業が終わったら、コンシューマーがメッセージを削除しなければなりません。

SQS のクォータのページから、試験で問われる事実は次のとおりです。

- メッセージのサイズは 1 バイトから 1,048,576 バイト（1 MiB）までです。より大きなペイロードは通常 S3 に保存し、メッセージにはそのポインターを含めます。
- メッセージは既定で 4 日間保持されます。保持期間は 60 秒から 14 日まで設定できます。
- メッセージは **遅延秒数**を使って、配信を最大 15 分まで遅らせることができます。
- バッチ呼び出しには、最大 10 件のメッセージを含められます。

### 標準キューと FIFO キュー

| | 標準キュー | FIFO キュー |
|---|---|---|
| 順序 | ベストエフォート。順不同で届くことがある | メッセージグループ内で厳密な順序 |
| 配信 | 少なくとも 1 回。重複の可能性がある | 重複排除期間内での 1 回の処理 |
| スループット | 非常に高く、ほぼ無制限 | パーティションごとに制限あり。高スループットモードでは高くなる |
| 名前 | 任意 | `.fifo` で終わる必要がある |
| 追加のフィールド | なし | `MessageGroupId`（必須）、`MessageDeduplicationId` |

順序や重複の防止が重要な場合は FIFO を使います（1 つの口座に対する銀行の取引、1 つの商品の在庫変更など）。`MessageGroupId` は順序を保つ単位を定義します。同じグループ ID を持つメッセージは順番どおりに配信され、異なるグループは並列に処理できます。それ以外には標準キューを使います。標準キューの方がスケールの上限が高く、その設計ではコンシューマーが重複を扱うことを前提としているからです。

### 可視性タイムアウト

コンシューマーがメッセージを受信しても、SQS はそのメッセージを削除しません。**可視性タイムアウト**の間、そのメッセージを隠し、他のコンシューマーが同時に処理しないようにします。既定値は 30 秒、最小値は 0、最大値は 12 時間です。タイムアウトが切れる前にコンシューマーがメッセージを削除すれば、処理は完了です。削除されなければ、メッセージは再び見えるようになり、別のコンシューマーが受信します。再試行はこの仕組みで行われます。

タイムアウトは、コンシューマーが 1 つのメッセージを処理するのに必要な時間より長く設定してください。タイムアウトが短すぎると、正常に動いているが遅いコンシューマーがまだ作業中にメッセージが再び現れ、2 つ目のコンシューマーが同じ作業を重複して行ってしまいます。AWS Lambda のコンシューマーでは、キューの可視性タイムアウトを関数のタイムアウトより十分に長く設定してください。そうすれば、最初の呼び出しがまだ実行中に、そのメッセージが別の呼び出しに渡されることはありません。コンシューマーは `ChangeMessageVisibility` を使って、1 つのメッセージのタイムアウトを延長することもできます。

### ショートポーリングとロングポーリング

**ショートポーリング**では、`ReceiveMessage` は、リストが空であっても即座に戻り、一部のサーバーだけを調べることがあります。**ロングポーリング**では `WaitTimeSeconds`（最大 20）を設定します。そうすると、呼び出しはメッセージが届くまで待ち、すべてのサーバーを調べます。ロングポーリングは空の応答を減らし、コストを下げ、遅延を短くします。推奨される設定です。

### デッドレターキュー

何度も失敗するメッセージを、無限に繰り返すべきではありません。**デッドレターキュー（DLQ）**は、削除されないまま `maxReceiveCount` 回受信されたメッセージを受け取る 2 つ目のキューです。これはソースキューの**再配信ポリシー**で設定します。FIFO キューの DLQ も FIFO である必要があり、標準キューの DLQ は標準である必要があります。DLQ の深さにアラームを設定し、メッセージを調べ、バグを修正してから、コンソールの再配信機能でメッセージをソースキューに戻します。

### Amazon SNS: トピック

Amazon Simple Notification Service (SNS) はパブリッシュ/サブスクライブ型です。パブリッシャーは 1 つのメッセージを**トピック**に送ります。SNS は、すべての**サブスクリプション**にコピーをプッシュします。対象は SQS キュー、Lambda 関数、HTTP エンドポイント、メール、SMS、モバイルプッシュなどです。SQS と比べると、SNS はメッセージをプッシュし、後からのポーリングのために保存はしません。そのため、停止しているコンシューマーは、SQS キューである場合か、配信が再試行されない限り、そのメッセージを受け取れません。

### ファンアウトのパターン

1 つの SNS トピックに、複数の SQS キューを購読させます。パブリッシャーは 1 回送信します。各キューはそれぞれのコピーを受け取り、各コンシューマーは独自の再試行と DLQ を使い、自分のペースで処理します。これが**ファンアウト**であり、1 つのイベントを複数の独立した作業に送るための標準的な方法です。

### SNS のメッセージフィルタリング

既定では、すべての購読者がすべてのメッセージを受け取ります。購読には**フィルターポリシー**を設定できます。これは、メッセージ属性（またはペイロードベースのフィルタリングを選んだ場合は本文）に一致させる JSON ドキュメントです。SNS は、一致したメッセージだけをその購読者に配信します。フィルタリングは「これは誰に必要か」という判断をコンシューマーのコードから外に出すため、呼び出し回数とコストを減らせます。

```json
{
  "eventType": ["purchase"],
  "amount": [{"numeric": [">=", 100]}]
}
```

**ショートポーリングをループで使うこと。** 空の応答が絶えず返り、費用がかかります。ロングポーリングを使ってください。

```oca-walkthrough
{
  "id": "dva3-l-1-1c-sns-sqs-fanout",
  "mode": "flow",
  "platform": "Amazon SNS and Amazon SQS",
  "title": "SNS トピックから独立 SQS キューへの fan-out",
  "caption": "1 件の発行イベントを分離されたキューへ複製し、遅い消費者が正常な消費者を妨げないようにします。",
  "trademark": "AWS 公式ドキュメントに基づく説明図です。Amazon Web Services および AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "nodes": [
    {
      "id": "pub",
      "label": "Order API",
      "sub": "1回だけ発行"
    },
    {
      "id": "sns",
      "label": "SNS Topic",
      "sub": "fan-out ルーター"
    },
    {
      "id": "q1",
      "label": "SQS Billing",
      "sub": "独立した再試行"
    },
    {
      "id": "q2",
      "label": "SQS Shipping",
      "sub": "別ペースで処理"
    },
    {
      "id": "dlq",
      "label": "SQS DLQ",
      "sub": "異常メッセージ調査"
    }
  ],
  "steps": [
    {
      "label": "1. 注文イベントを発行",
      "note": "プロデューサーは全消費者を知らずに 1 イベントを送信します。",
      "activeNodes": [
        "pub"
      ]
    },
    {
      "label": "2. SNS で fan-out",
      "note": "SNS トピックが購読済みの各 SQS キューへメッセージをコピーします。",
      "activeNodes": [
        "sns"
      ]
    },
    {
      "label": "3. 消費者処理を分離",
      "note": "Billing と Shipping がそれぞれ独立した速度で処理します。",
      "activeNodes": [
        "q1",
        "q2"
      ]
    },
    {
      "label": "4. 失敗を DLQ へ隔離",
      "note": "maxReceiveCount を超えたメッセージは調査のため DLQ へ移動します。",
      "activeNodes": [
        "dlq"
      ]
    }
  ]
}
```

## visibility timeout、long polling、DLQ を調整する

トピックと 3 つのキューを作成し、購読させます。AWS CLI v2 のコマンドは次のようになります。

```bash
TOPIC=$(aws sns create-topic --name ticket-purchased --query TopicArn --output text)

aws sqs create-queue --queue-name email-jobs-dlq
aws sqs create-queue --queue-name email-jobs \
  --attributes '{"VisibilityTimeout":"60","ReceiveMessageWaitTimeSeconds":"20"}'

QARN=$(aws sqs get-queue-attributes \
  --queue-url "$(aws sqs get-queue-url --queue-name email-jobs --query QueueUrl --output text)" \
  --attribute-names QueueArn --query Attributes.QueueArn --output text)

aws sns subscribe --topic-arn "$TOPIC" --protocol sqs --notification-endpoint "$QARN" \
  --attributes '{"RawMessageDelivery":"true"}'
```

キューには、トピックからの送信を許可するリソースポリシーも必要です（`aws:SourceArn` をトピックの ARN に設定した `sqs:SendMessage` の許可）。このポリシーがないと、購読は作成されますが、何も届きません。このポリシーの欠落は、ファンアウトが「何もしない」原因として最も多いものです。

5 回試行しても失敗したメッセージを DLQ に送る再配信ポリシーは次のとおりです。

```json
{"deadLetterTargetArn":"arn:aws:sqs:eu-west-1:111122223333:email-jobs-dlq","maxReceiveCount":"5"}
```

ロングポーリングを使い、成功後に削除するコンシューマーのループは次のとおりです。

```python
import boto3

sqs = boto3.client("sqs")
url = sqs.get_queue_url(QueueName="email-jobs")["QueueUrl"]

while True:
    resp = sqs.receive_message(
        QueueUrl=url, MaxNumberOfMessages=10, WaitTimeSeconds=20
    )
    for m in resp.get("Messages", []):
        send_email(m["Body"])                      # must be idempotent
        sqs.delete_message(QueueUrl=url, ReceiptHandle=m["ReceiptHandle"])
```

これで、購入の処理はトピックに 1 回だけ発行して戻ります。メールプロバイダーが停止しても、影響を受けるのは `email-jobs` だけです。ロイヤルティと監査のキューは処理を続けます。メールのメッセージは、可視性タイムアウトによって、プロバイダーが復旧するまで再試行されるか、5 回の試行後に DLQ に入ります。

:::predict 独立した 3 サービスが全注文イベントを各自のペースで処理する必要があります。最適なパターンはどれですか。
Amazon SNS トピックへ発行し、各消費者専用の Amazon SQS キューを購読させます（SNS fan-out）。
:::

:::warning 独立した複数の消費者で単一キューを取り合わない
- **可視性タイムアウトが処理時間より短いこと。** 最初のコンシューマーがまだ作業中にメッセージが再び現れるため、作業が 2 回行われます。処理時間を測り、タイムアウトをそれより長く設定してください。
- **`DeleteMessage` を忘れること。** メッセージは再び現れ、DLQ に入るまで繰り返されます。作業が成功してから、初めて削除してください。
- **標準キューが順序を保つと思い込むこと。** 標準キューは順序を保ちません。`MessageGroupId` を付けた FIFO を使うか、コンシューマーが順序に依存しないようにしてください。
- **キューのポリシーなしのファンアウト。** キューのポリシーがトピックからの送信を許可するまで、SNS はキューに書き込めません。
- **異なる作業に 1 つの共有キューを使うこと。** そうすると、各コンシューマーが別の作業向けのメッセージを奪い合います。トピックの後ろには、コンシューマーごとに 1 つのキューを用意してください。
- **FIFO と標準のキューを DLQ に混在させること。** FIFO キューには FIFO の DLQ が必要です。一致しない組み合わせは拒否されます。
:::

:::exam-lens SQS 標準、FIFO、SNS fan-out、DLQ 設定を選ぶ
- SQS（プル、バッファリング、再試行）と SNS（プッシュ、ファンアウト）を選び、ファンアウトのために組み合わせられるようにしてください。
- 順序と重複排除には FIFO、スループットには標準キューを選び、`MessageGroupId` の役割を理解してください。
- 説明された症状（重複処理、空の受信、メッセージの消失）に合わせて、可視性タイムアウト、ロングポーリング、保持期間、遅延を調整してください。
- `maxReceiveCount` を使って DLQ を設定し、監視と再配信が必要であることを理解してください。
- SNS のフィルターポリシーを使って、不要な配信を減らしてください。

重要なポイント:

- SQS は、コンシューマーが削除するまでメッセージを保持します。可視性タイムアウトは受信したメッセージを隠し、その期限が切れると再試行が発生します。
- 標準キューは少なくとも 1 回の配信で、順序を保証しません。FIFO キューはメッセージグループごとに順序を保ち、重複を排除します。
- ロングポーリング（最大 20 秒）は、効率的にメッセージを受信する方法です。
- DLQ は `maxReceiveCount` を超えたメッセージを受け取ります。監視し、原因を修正した後に再配信してください。
- SNS は多くの購読者に発行します。SNS から SQS へのファンアウトにより、各コンシューマーは自分専用のバッファを持てます。フィルターポリシーは、各購読者が受け取る内容を制限します。
:::
