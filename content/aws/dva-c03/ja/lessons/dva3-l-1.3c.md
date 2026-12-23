---
id: dva3-l-1.3c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: ja
title: DynamoDBのキャパシティ、TTL、ストリーム、トランザクション
summary: プロビジョニングとオンデマンドのキャパシティ、読み取りと書き込みのキャパシティユニットの計算、スロットリング、Time to Live、DynamoDB Streams、トランザクションについて説明します。
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
  title: DynamoDB capacity modes
  checked: 2026-12-13
  expect:
  - on-demand
  - provisioned
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
  title: DynamoDB read and write operations
  checked: 2026-12-13
  expect:
  - strongly consistent read request of an item up to 4 kb
  - transactional
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
  title: Using time to live (TTL) in DynamoDB
  checked: 2026-12-13
  expect:
  - time to live
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Streams.html
  title: Change data capture with DynamoDB Streams
  checked: 2026-12-13
  expect:
  - stream
  - 24 hours
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/transaction-apis.html
  title: Working with transactions in DynamoDB
  checked: 2026-12-13
  expect:
  - transactwriteitems
---

:::brief タイムセールで DynamoDB の ProvisionedThroughputExceededException が発生
財務チームはフラッシュセールのサイトを立ち上げようとしています。DynamoDBテーブルには、数日間ほとんどトラフィックがなく、その後10分間で毎秒20,000件の書き込みが発生すると予想されています。セッションは30分後に自動的に期限切れになる必要があります。監査サービスは、テーブルへのすべての変更をほぼリアルタイムで受け取る必要があります。送金処理では、一方の口座から引き落とし、もう一方の口座に入金するか、あるいは何もしないかのどちらかでなければなりません。キャパシティモードを選び、TTL、ストリーム、トランザクションを正しく使う必要があります。
:::

## DynamoDB のキャパシティモード、TTL、Streams、トランザクションを管理する

### キャパシティモード

| | オンデマンド | プロビジョニング |
|---|---|---|
| 指定するもの | なし | 1秒あたりの読み取りキャパシティユニット(RCU)と書き込みキャパシティユニット(WCU) |
| スケーリング | テーブルの上限まで、トラフィックに即座に対応 | 手動、またはApplication Auto Scaling |
| 課金 | リクエストごと(読み取りと書き込みのリクエストユニット) | 設定したキャパシティに対して時間単位 |
| 最適な用途 | 予測できない、またはスパイク状のトラフィック、新しいテーブル | 安定して予測できるトラフィック、予約済みキャパシティで最も安く |

テーブルのモードは切り替えられます(切り替える頻度には制限があります)。テーブルの既定のクォータは、テーブルごとに毎秒40,000の読み取りユニットと40,000の書き込みユニットで、引き上げ可能です。

### キャパシティユニットの計算(試験で重要)

読み取りと書き込みのドキュメントによると、次のとおりです。

- **1 RCU** は、**最大4KB**のアイテムに対する、毎秒1回の強い整合性の読み取りです。または、最大4KBのアイテムに対する毎秒2回の結果整合性の読み取りです。あるいは、トランザクション読み取りの**半分**です(トランザクション読み取りは、4KBあたり2 RCUかかります)。
- **1 WCU** は、**最大1KB**のアイテムに対する、毎秒1回の書き込みです。トランザクション書き込みは、1KBあたり2 WCUかかります。
- アイテムのサイズは**切り上げ**られます。読み取りは次の4KB単位へ、書き込みは次の1KB単位へ切り上げます。

計算例は次のとおりです。

1. 毎秒10件の読み取りで、各アイテムは6KB、**強い整合性**の場合です。各読み取りは8KBに切り上げられ、2 RCUになります。合計は10 x 2 = **20 RCU**です。
2. 同じ読み取りを**結果整合性**で行う場合は、その半分の**10 RCU**です。
3. 毎秒5件の書き込みで、各アイテムは2.5KBの場合です。3KBに切り上げられるので、1件あたり3 WCUです。合計は5 x 3 = **15 WCU**です。
4. 同じ書き込みを**トランザクション**で行う場合は2倍の、**30 WCU**です。
5. 合計40.8KBの10件を返す`Query`は、1回の操作として数えられます。合計サイズは44KBに切り上げられ、強い整合性の場合は11ユニット、結果整合性の場合は5.5ユニットです。

`UpdateItem`は、1つの属性しか変更しない場合でも、変更前と変更後のアイテムサイズのうち大きい方に対してキャパシティを消費します。失敗した条件付き書き込みも、書き込みキャパシティを消費します。

### スロットリングとホットパーティション

リクエストがキャパシティ(プロビジョニングの場合)またはパーティションごとの毎秒の上限を超えると、DynamoDBは`ProvisionedThroughputExceededException`(HTTP 400)を返します。オンデマンドのテーブルでは、テーブルの上限を超えたときにスロットリングエラーを返します。SDKは、指数バックオフで自動的に再試行します。スロットリングが続く場合は、キャパシティを追加する、Auto Scalingを有効にする、オンデマンドに切り替える、またはホットキーを修正する、のいずれかを行います。バースト容量は、短いスパイクを吸収するだけです。

### Time to Live(TTL)

**TTL**は、書き込みキャパシティを消費せずにアイテムを自動的に削除します。有効期限を保持する属性として、**秒単位のUnixエポックタイムスタンプ**(数値型)を選びます。時刻を過ぎると、DynamoDBはバックグラウンドでアイテムを削除します。通常は期限切れから数日以内です。正確な秒に削除されるわけでは**ありません**。そのため、削除されるまでは期限切れのアイテムが読み取りに現れることがあります。正確さが重要な場合は、問い合わせでフィルターをかけてください(`expiresAt > :now`)。TTLによる削除は、DynamoDB Streamsに現れます(サービスによって実行されたとしてフラグが付きます)。これにより、削除されたアイテムをアーカイブできます。

### DynamoDB Streams

**ストリーム**は、アイテム単位の変更(挿入、変更、削除)の順序付きログで、**24時間**保持されます。各レコードに何を含めるかは、`KEYS_ONLY`、`NEW_IMAGE`、`OLD_IMAGE`、`NEW_AND_OLD_IMAGES`から選びます。レコードは**アイテムごと**に順序付けられます。コンシューマーには、Lambda(イベントソースマッピング)やKinesis Client Libraryがあります。典型的な用途は、監査証跡、検索(OpenSearch)へのレプリケーション、キャッシュの無効化、挿入時のウェルカムメールの送信、集計カウンターです。**グローバルテーブル**は、同じ考え方を使ってリージョン間でレプリケーションします。より長い保持期間や、より多くのコンシューマーが必要な場合は、DynamoDBから変更をKinesis Data Streamsにストリーミングすることもできます。

### トランザクション

`TransactWriteItems`は、同じリージョンとアカウント内のアイテムとテーブルにまたがる最大**100**件のアクション(`Put`、`Update`、`Delete`、`ConditionCheck`)をまとめ、**すべて成功するか、すべて失敗するか**のどちらかで適用します。`TransactGetItems`は、一貫性のあるスナップショットを読みます。DynamoDBは準備フェーズとコミットフェーズを実行するため、コストは2倍になります(単位ごとに読み取りまたは書き込みの2ユニット)。条件が失敗すると、トランザクション全体が`TransactionCanceledException`でキャンセルされます。この例外は、アクションごとの理由を一覧表示します。`ClientRequestToken`を指定すると、短い期間の間、呼び出しが**冪等**になります。そのため、ネットワークエラーの後の再試行が二重に適用されることはありません。単一の条件付き書き込みで足りる場合は、トランザクションを使わないでください。

**期限切れのアイテムを読んで、それを信用すること。** コードで有効期限を確認してください。

```oca-lab
{
  "id": "dva3-l-1-3c-dynamodb-throttle",
  "type": "branch",
  "title": "タイムセール中の DynamoDB スロットリングを診断する",
  "prompt": "テーブル全体のメトリクスに余裕があるのに ProvisionedThroughputExceededException が発生しています。正しい手順を選んでください。",
  "trademark": "AWS 公式ドキュメントに基づくブラウザーシミュレーションです。Amazon Web Services および AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "start": "check",
  "nodes": {
    "check": {
      "prompt": "全書き込みが単一パーティションキー (productId=PROMO) に集中しています。原因は何ですか。",
      "choices": [
        {
          "label": "ホットパーティションキーが単一パーティション上限を超えてトラフィックを集中させている",
          "next": "fix",
          "verdict": "best",
          "outcome": "余裕のあるテーブル容量下で起きたキー偏りを特定できました",
          "explain": "不均等なキー分布は合計容量が大きくてもホットパーティションを生みます。"
        },
        {
          "label": "書き込み容量を即座に空けるため TTL を無効化する",
          "verdict": "avoid",
          "outcome": "TTL 削除はバックグラウンド処理でありキー偏りは直りません",
          "explain": "TTL はプロビジョンド書き込みキャパシティを消費しません。"
        }
      ]
    },
    "fix": {
      "prompt": "書き込みを複数パーティションへ均等に分散する方法はどれですか。",
      "choices": [
        {
          "label": "高カーディナリティキーまたは書き込みシャーディング接尾辞を追加し各シャードを照会する",
          "verdict": "best",
          "outcome": "書き込み負荷が分散しスロットリングが低下しました",
          "explain": "キー分散によって単一パーティションのボトルネックを解消できます。"
        },
        {
          "label": "セール中に Query を並列 Scan に置き換える",
          "verdict": "avoid",
          "outcome": "Scan は大量の読み込み容量を消費し競合を悪化させます",
          "explain": "Scan は特定項目ではなくテーブル全体を読み取ります。"
        }
      ]
    }
  }
}
```

## ホットパーティション、バースト消費、原子更新を診断する

フラッシュセールのテーブルには**オンデマンド**を選び、`expiresAt`でTTLを有効にします。

```bash
aws dynamodb create-table --table-name Sessions \
  --attribute-definitions AttributeName=sessionId,AttributeType=S \
  --key-schema AttributeName=sessionId,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST \
  --stream-specification StreamEnabled=true,StreamViewType=NEW_AND_OLD_IMAGES

aws dynamodb update-time-to-live --table-name Sessions \
  --time-to-live-specification Enabled=true,AttributeName=expiresAt
```

30分後に期限切れになるセッションを書き込みます。

```python
import time, boto3
t = boto3.resource("dynamodb").Table("Sessions")
t.put_item(Item={"sessionId": "s-81f2", "userId": "42",
                 "expiresAt": int(time.time()) + 30 * 60})
```

監査サービスは、ストリームにLambda関数を接続し(Lambdaのイベントソースの章を参照)、変更前と変更後のイメージを含めて各変更を受け取ります。

送金処理は、すべて成功するか、すべて失敗するかのどちらかです。

```python
import boto3
client = boto3.client("dynamodb")

client.transact_write_items(
    ClientRequestToken="transfer-7781",            # idempotency for retries
    TransactItems=[
        {"Update": {
            "TableName": "Accounts",
            "Key": {"accountId": {"S": "A-1"}},
            "UpdateExpression": "SET balance = balance - :amt",
            "ConditionExpression": "balance >= :amt",
            "ExpressionAttributeValues": {":amt": {"N": "250"}}}},
        {"Update": {
            "TableName": "Accounts",
            "Key": {"accountId": {"S": "A-2"}},
            "UpdateExpression": "SET balance = balance + :amt",
            "ExpressionAttributeValues": {":amt": {"N": "250"}}}},
    ],
)
```

口座A-1の残高が250未満の場合、条件が失敗し、どちらの口座も変更されず、呼び出しは`TransactionCanceledException`を発生させます。

代わりにプロビジョニングのテーブルを設定する場合は次のとおりです。6KBのアイテムに対する毎秒400件の強い整合性の読み取りには、400 x 2 = 800 RCUが必要です。1.5KBのアイテムに対する毎秒100件の書き込みには、100 x 2 = 200 WCUが必要です。Application Auto Scalingを追加し、目標の使用率を約70パーセントに設定して、キャパシティが負荷に追随するようにします。

:::predict 個別の PutItem/UpdateItem ではなく DynamoDB Transactions を選ぶべきなのはいつですか。
複数項目を ACID 保証のもとで原子的にまとめて成功または失敗させたい場合です。
:::

:::warning TTL を秒単位の厳密な削除機構として当てにしない
- **アイテムサイズを切り上げるのを忘れること。** 1.1KBの書き込みは2 WCU、4.1KBの読み取りは2 RCUです。
- **TTLを正確なタイマーとして使うこと。** 期限切れの削除は遅れることがあります。正確さが重要な場合は、タイムスタンプでフィルターしてください。
- **TTLにミリ秒を使うこと。** 属性は秒単位のエポックである必要があります。さもないと、アイテムがまったく期限切れにならないか、誤って期限切れになります。
- **ストリームがデータを永遠に保持すると想定すること。** レコードは24時間しか利用できません。長く停止したコンシューマーは、レコードを失います。
- **どこでもトランザクションを使うこと。** コストは2倍で、制限もあります。単一アイテムの原子性には条件付き書き込みを使ってください。
- **スパイク状の負荷にプロビジョニングのキャパシティを使うこと。** スパイクの間はスロットリングされ、その後は無駄が生じます。オンデマンドか、スケジュールによるスケーリングを使ってください。
:::

:::exam-lens on-demand、provisioned、トランザクション、Streams を使い分ける
- アイテムのサイズ、整合性、トランザクションから、RCUとWCUを計算できるようにします。
- トラフィックのパターンとコストの目標から、オンデマンドかプロビジョニングを選べるようにします。
- TTL(エポック秒、削除は即時ではない)と、変更処理のためのDynamoDB Streams(24時間、ビューの種類)を正しく使えるようにします。
- アイテムをまたぐすべてか無かの処理には`TransactWriteItems`を、冪等性には`ClientRequestToken`を選べるようにします。
- `ProvisionedThroughputExceededException`を診断し、バックオフ、キャパシティ、またはキーの再設計で対応できるようにします。

重要なポイント:

- 1 RCUは、毎秒1回の強い整合性の4KB読み取りです。1 WCUは、毎秒1回の1KB書き込みです。結果整合性の読み取りのコストは半分で、トランザクションのコストは2倍です。
- オンデマンドは予測できない、またはスパイク状のトラフィックに向いています。プロビジョニングは安定した負荷に向いており、Auto Scalingを使います。
- TTLは期限切れのアイテムを無料で削除しますが、即時ではありません。
- ストリームは、アイテムの変更を24時間記録し、Lambdaやほかのコンシューマーにデータを渡します。
- トランザクションは、最大100件のアクションをまたいで、すべてか無かで処理されます。
:::
