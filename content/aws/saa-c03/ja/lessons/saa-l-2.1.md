---
id: saa-l-2.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: ja
title: "疎結合：SQS、SNS、EventBridge とイベント駆動設計"
summary: "キュー、トピック、イベントバスでコンポーネントを分離し、拡張、障害対応、更新を独立して行えるようにします。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon SQS?"
    checked: 2026-12-23
    expect: ["amazon sqs", "queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
    title: "Using dead-letter queues in Amazon SQS"
    checked: 2026-12-23
    expect: ["dead-letter queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-fifo-queues.html
    title: "Amazon SQS FIFO queues"
    checked: 2026-12-23
    expect: ["first-in-first-out", "exactly-once"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS?"
    checked: 2026-12-23
    expect: ["amazon sns", "publish"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge?"
    checked: 2026-12-23
    expect: ["eventbridge", "event bus"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html
    title: "Amazon SQS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["send-message", "receive-message", "delete-message"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sqs/delete-message.html
    title: "AWS CLI command reference: delete-message"
    checked: 2026-12-23
    expect: ["receipthandle", "most recent"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout"
    checked: 2026-12-23
    expect: ["visibility timeout", "delete"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Exactly-once processing in Amazon SQS"
    checked: 2026-12-23
    expect: ["deduplication interval", "message deduplication id"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering-scope.html
    title: "Amazon SNS subscription filter policy scope"
    checked: 2026-12-23
    expect: ["messageattributes", "messagebody"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/subscribe-sqs-queue-to-sns-topic.html
    title: "Subscribing an Amazon SQS queue to an Amazon SNS topic"
    checked: 2026-12-23
    expect: ["sqs:sendmessage", "access policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 注文処理の障害で請求書の作成が滞る
オンラインショップは注文を受けると、請求書を作成して確認メールを送り、その後でブラウザーに応答していました。セール中に請求書のワーカーが不足し、タイムアウトを見た顧客が操作をやり直しました。決済担当は一部の注文に対して複数の決済試行を確認しました。変更チケットの要件は、注文を永続化した時点で応答し、後続の処理はワーカーに任せることです。確認画面には決済待ちか支払い済みかを表示します。
:::

## 注文の確定とバックグラウンド処理を分ける

注文内容の検証と受付判断はリクエストの処理中に行います。受け付けた注文は永続化します。決済承認を非同期で行う場合、承認が確認できるまでは決済待ちと表示します。決済が成功したら、請求書の作成とメール通知を別々に開始できます。

注文の書き込みとイベントの発行は別の操作です。注文を書き込んだ後に発行が失敗すると、プロデューサーが再試行するまで後続のシステムに届きません。対策の一つが、注文とアウトボックスのレコードを同じトランザクションで書き込むことです。発行プロセスがイベントをメッセージングサービスに渡し、送信済みの状態を記録します。送信後、状態を記録する前に障害が起きると、再試行で同じイベントが配信されることがあります。コンシューマーは一貫した注文 ID やイベント ID を使って重複を識別します。サポート担当も、キューに依存せず永続レコードから注文の状態を調べられます。

## コンシューマーに合わせて受け渡し方法を選ぶ

| 要件 | サービス | 確認事項 |
|---|---|---|
| ワーカーが空くまで請求書のジョブを保持する | Amazon SQS | 処理に成功したワーカーがメッセージを削除する |
| 請求と通知に同じイベントを個別に配信する | Amazon SNS と個別の SQS サブスクリプション | 各キューにイベントのコピーが届き、別々に再試行できる |
| 倉庫のイベントをフィールドの値に応じて振り分ける | Amazon EventBridge | ルールのパターンに一致して目的のターゲットに届く |

実行順序が自由で、同じ注文 ID の処理を安全にやり直せる場合、SQS の標準キューが候補です。一つのキューに接続する複数のワーカーはジョブを取り合います。出荷とメールの両方にコピーが必要なら、各システムのキューを同じ SNS トピックにサブスクライブします。メールの処理が遅れても、そのキューだけに滞留します。複数のイベントフィールドで送信先を選ぶときは EventBridge が適します。たとえば注文と倉庫のイベントを別のルールで処理できます。

SNS のサブスクリプションでは、既定でメッセージ属性をフィルター処理します。JSON 本文に `total` がある場合、`FilterPolicyScope` を `MessageBody` に設定するか、`total` をメッセージ属性として発行します。SQS に直接メッセージを送るテストではコンシューマーを確認できます。サブスクリプション全体のテストでは SNS に発行し、特定のトピック ARN にキューポリシーで `sqs:SendMessage` を許可していることを確認します。

## キューに入った請求書ジョブを追う

AWS CLI ユーザーガイドの [Amazon SQS の例](https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html) には、メッセージを送信、受信、削除するサンプルがあります。このウォークスルーはそれを請求書ジョブに適用します。名前と出力は説明用です。閲覧に AWS アカウントや CLI は不要です。

```oca-walkthrough
{
  "id": "saa-l-2-1-sqs-receipt",
  "mode": "flow",
  "platform": "Amazon SQS",
  "title": "請求書ジョブの送信、受信、確認",
  "caption": "AWS CLI v2 の Amazon SQS サンプルに基づく操作例。",
  "trademark": "Amazon SQS と AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "nodes": [
    {
      "id": "send",
      "label": "送信",
      "sub": "send-message"
    },
    {
      "id": "receive",
      "label": "受信",
      "sub": "receive-message"
    },
    {
      "id": "commit",
      "label": "請求書を保存",
      "sub": "注文 ORD-1042"
    },
    {
      "id": "delete",
      "label": "確認",
      "sub": "delete-message"
    }
  ],
  "steps": [
    {
      "label": "ジョブを送る",
      "note": "プロデューサーが注文 ID を送信します。SQS が MessageId を割り当てます。",
      "activeNodes": [
        "send"
      ]
    },
    {
      "label": "ジョブを受け取る",
      "note": "本体、MessageId、今回の受信ハンドルが返ります。可視性タイムアウトの計測が始まります。",
      "activeNodes": [
        "receive"
      ]
    },
    {
      "label": "請求書を保存する",
      "note": "ワーカーは注文 ID で請求書を保存します。再配信されても保存済みの請求書を照合できます。",
      "activeNodes": [
        "commit"
      ]
    },
    {
      "label": "今回のメッセージを削除する",
      "note": "請求書が保存されたら、最新の受信ハンドルを delete-message に渡します。MessageId はメッセージの識別に使います。",
      "activeNodes": [
        "delete"
      ]
    }
  ]
}
```

AWS サンドボックスで試す場合は、既存の標準キューの URL を `queue_url` に入れ、キューのリージョンを使用します。呼び出し元には、そのキューに対する三つの操作の権限が必要です。最後の操作でメッセージを削除するため、使い捨てのデータを使います。この注文番号はジョブの業務上の識別子を表します。

```bash
queue_url='https://sqs.eu-west-1.amazonaws.com/111122223333/invoices-training'
aws sqs send-message --queue-url "$queue_url" --message-body 'ORD-1042'
aws sqs receive-message --queue-url "$queue_url" \
  --max-number-of-messages 1 --wait-time-seconds 10 --visibility-timeout 60
```

最初のコマンドは `MessageId` を返します。次のコマンドは、利用可能なメッセージを最大一件返します。レスポンスには `Body` と `ReceiptHandle` が含まれます。他のワーカーが先に取得したときは、送信が成功していても応答は空です。一件の配信を追うには、別のコンシューマーがいないキューで実行します。十秒は受信要求の待機時間、六十秒は受け取ったメッセージの可視性タイムアウトです。クライアントの HTTP 応答タイムアウトはポーリングの待機時間より長く設定します。

請求書を保存したら、その受信結果の `ReceiptHandle` を使って確認します。再配信時には新しい受信ハンドルを使います。削除コマンドが成功しても出力はありません。古いハンドルを使うと、コマンドが成功したように見えてもメッセージが残ることがあります。

```bash
receipt_handle='<ReceiptHandle from the most recent receive response>'
aws sqs delete-message --queue-url "$queue_url" --receipt-handle "$receipt_handle"
```

## 再配信を前提に調査する

ワーカーが 10:00:00 に受信し、10:00:16 に請求書を保存した後、削除する前に停止したとします。可視性タイムアウトが切れる 10:01:00 頃になると、別のワーカーが同じジョブを受信できます。二番目のワーカーは注文 ID で保存済みの請求書を見つけ、自分の受信分を確認します。同時に保存を試みる場合は、データベースの一意キーで二重の書き込みを防ぎます。メールの送信にも、それ専用の重複対策が必要です。

FIFO キューはメッセージグループ内で配信順を維持します。同じ注文の更新を同じグループ ID に入れ、別の注文には別の ID を使用できます。五分間の重複排除間隔では繰り返し送信した内容を重複排除できます。ハンドルの紛失や処理後の障害では再配信が起こるため、請求書の処理も再試行に耐える必要があります。

何度も受信して処理できないジョブを調べるには、デッドレターキューを先に作成します。例として `maxReceiveCount` を五回にし、無効な顧客 ID を調べてから再処理します。一時的な障害からの回復に必要な受信回数を確保します。標準キューの場合、元の投入時刻を基準にメッセージが期限切れになるため、デッドレターキューの保持期間は送信元より長くします。

障害時は最も古いジョブの待機時間と業務期限を比較し、処理所要時間とエラーを見ます。セール中に滞留が増え続けるならワーカーを増やす余地があります。一件だけが不正ならデータ修正を検討します。ロングポーリングは空の受信要求を減らします。保存前のタイムアウトを繰り返す処理は、ポーリング頻度を下げても解決しません。

:::predict 保存後、`delete-message` の前にワーカーが停止すると、可視性タイムアウト後はどうなりますか？
ジョブは再び受信できる状態になります。次のワーカーは注文 ID で保存済みの請求書を確認し、自分の受信ハンドルでメッセージを削除します。
:::

:::exam-lens 変えるべき受け渡しを選ぶ
キューで処理を待たせ、トピックで各サブスクライバーにコピーを届け、イベントバスで内容に応じて振り分けます。可視性の設定で重複の副作用が消えるという選択肢がある場合、コンシューマーの冪等性を確認します。順序が条件なら、相対的な順序を維持すべきメッセージを特定してからグループを選びます。
:::
