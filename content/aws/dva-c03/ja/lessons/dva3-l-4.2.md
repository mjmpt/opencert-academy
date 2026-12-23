---
id: dva3-l-4.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.2
lang: ja
title: 'アプリケーションコードの計装: 構造化ログ、カスタムメトリクス、トレース、アラーム'
summary: アプリケーションコードにオブザーバビリティを追加します。JSON ログ、PutMetricData と Embedded Metric Format を使う CloudWatch カスタムメトリクス、メトリクスフィルター、X-Ray のアノテーションとサブセグメント、ユーザーにとって重要な事柄へのアラームを扱います。
sources:
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Embedded_Metric_Format.html
  title: Embedding metrics within logs (CloudWatch Embedded Metric Format)
  checked: 2026-12-13
  expect:
  - embedded metric format
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/publishingMetrics.html
  title: Publish custom metrics (CloudWatch)
  checked: 2026-12-13
  expect:
  - putmetricdata
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/cloudwatch_concepts.html
  title: Amazon CloudWatch concepts
  checked: 2026-12-13
  expect:
  - namespace
  - dimension
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/MonitoringLogData.html
  title: Creating metrics from log events using filters
  checked: 2026-12-13
  expect:
  - metric filter
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-api-segmentdocuments.html
  title: AWS X-Ray segment documents
  checked: 2026-12-13
  expect:
  - annotations
  - metadata
- url: https://docs.aws.amazon.com/lambda/latest/dg/python-logging.html
  title: Log and monitor Python Lambda functions
  checked: 2026-12-13
  expect:
  - json
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/AlarmThatSendsEmail.html
  title: Using Amazon CloudWatch alarms
  checked: 2026-12-13
  expect:
  - alarm
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
  title: 'Content Domain 4: Troubleshooting and Optimization (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Monitor workload health
  - liveness and readiness probes
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-migration.html
  title: Migrating from X-Ray instrumentation to OpenTelemetry instrumentation
  checked: 2026-12-13
  expect:
  - maintenance mode
  - OpenTelemetry
- url: https://docs.aws.amazon.com/wellarchitected/latest/container-build-lens/operate.html
  title: Operate container workloads (AWS Well-Architected)
  checked: 2026-12-13
  expect:
  - liveness probes
  - readiness probes
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
  title: X-Ray SDK and Daemon Support timeline
  checked: 2026-12-13
  expect:
  - Maintenance mode
  - February 25th, 2026
---

:::brief 非構造化テキストログが障害時の調査クエリを遅らせた
先月のチェックアウトのインシデントの後、レビューで、チームは Lambda のエラーは見えても、ビジネスへの影響が見えていないことがわかりました。注文が何件失敗したのか、どの決済プロバイダーが遅いのか、ゴールド会員が影響を受けたかどうかを、誰も把握できていませんでした。対応項目は次のとおりです。「チェックアウトサービスを計装すること。プロバイダーごとに orders-placed と orders-failed のメトリクスを出力し、リクエスト ID を含む JSON ログを書き、プロバイダーと顧客ティアのトレースアノテーションを追加し、失敗率にアラームを設定すること。」このレッスンでは、そのコードの書き方と、使うべき AWS の機能を説明します。
:::

## 構造化ログ、カスタムメトリクス、トレース、アラームを計装する

### ログ、メトリクス、トレース

- **ログ** は、詳細なイベントを記録します。1つのリクエストに何が起きたかを示します。
- **メトリクス** は、時間の経過に伴う数値です。件数、速度、使用率を示します。保存コストが低く、アラームの設定も素早くできます。
- **トレース** は、複数のサービスをまたぐ1つのリクエストの経路と時間を示します。

優れた計装では、3つすべてを共通の識別子（リクエスト ID、トレース ID、注文 ID）と一緒に出力します。そうすることで、アラームから、その背後にあるログとトレースへ移動できます。

### 構造化ログ

各ログエントリを、一貫したキーを持つ1つの JSON オブジェクトとして書きます: `level`、`message`、`request_id`、`order_id`、`provider`、`duration_ms`。Lambda には **JSON ログ形式** の設定があり、ランタイム自身のログ行を JSON にします。また、コードを変えずにアプリケーションとシステムの **ログレベル** を設定できます。Powertools for AWS Lambda（Python、TypeScript、Java、.NET）などのライブラリは、各行にリクエスト ID とコールドスタートのフラグを追加します。シークレットや個人データの全体は、決してログに出力しないでください。

### CloudWatch メトリクスの概念

メトリクスは **名前空間**（例: `Checkout`）に属し、名前（`OrdersFailed`）を持ち、最大30個の **ディメンション**（`Provider=partner-a` のような名前と値のペア）を持てます。ディメンションの一意な組み合わせごとに、別々のメトリクスになります。そのため、注文 ID やユーザー ID のような高カーディナリティの値を、ディメンションに入れてはいけません。メトリクスには **解像度** があります。標準（1分）か、高解像度（最小1秒）です。**統計値**（Sum、Average、Minimum、Maximum、SampleCount、p99 のようなパーセンタイル）は、期間内のデータポイントを要約します。

### カスタムメトリクスを発行する3つの方法

| 方法 | 仕組み | 向いている用途 | 注意点 |
|---|---|---|---|
| `PutMetricData` API | コードからの SDK 呼び出し | 長時間動くアプリの単純なカウンター | 発行ごとにレイテンシと API 呼び出しが増える。値をまとめて送る |
| Embedded Metric Format（EMF） | `_aws` メタデータブロックを持つ JSON のログ行 | Lambda とコンテナ。ログから非同期にメトリクスを抽出 | EMF のスキーマに正確に従う必要がある |
| メトリクスフィルター | ロググループに対するパターン。一致する行を数える | 既存のログ。コードの変更なし | ログから件数や値だけを数えられる。新しいイベントにのみ適用される |

Lambda では、通常 EMF を選びます。関数が1つのログ行を書き、CloudWatch がメトリクスを作成します。リクエストの処理経路に、同期的な API 呼び出しはありません。

### X-Ray の計装

アクティブトレースを有効にすると、Lambda が関数セグメントを作成します。コードでは次のものを追加します。

- **サブセグメント**: 重要な呼び出しの周りに設けます（X-Ray SDK が AWS SDK と HTTP クライアントに自動的にパッチを当てるか、自分でサブセグメントを開きます）。
- **アノテーション**: トレースをフィルタリングするためのインデックス付きのキーと値のペア（文字列、数値、ブール値）です。例: `provider`、`customer_tier`。X-Ray は、1トレースあたり最大50個のアノテーションにインデックスを付けます。
- **メタデータ**: デバッグ用の詳細情報として使う任意の追加オブジェクトです。インデックスは付けられません。

AWS Distro for OpenTelemetry（ADOT）は、別の計装方法です。トレースを X-Ray に、メトリクスを CloudWatch に送ることができます。

### アラーム

CloudWatch の **アラーム** は、1つのメトリクス、または **メトリクス数式**（例: 失敗数を総数で割った値）を監視します。状態は `OK`、`ALARM`、`INSUFFICIENT_DATA` の間で切り替わります。設定項目は、期間、評価期間、アラームになるデータポイントの数（N 個中 M 個）、しきい値、そしてデータ欠落時の扱いです。アクションでは、SNS 通知を送るか、Auto Scaling や EC2 のアクションを起動するか、OpsItem やインシデントを作成します。**複合アラーム** は、アラームを AND と OR で組み合わせ、ノイズを減らします。CPU だけでなく、ユーザーが感じる事象（失敗率、レイテンシのパーセンタイル）にアラームを設定してください。

### ヘルスチェックと現在のトレース方針

プロセスが動作中であることと、アプリケーションがリクエストを受け付けられることは別のシグナルです。Amazon EKS の liveness probe は、再起動が必要な停止プロセスを検出できます。readiness probe は、起動中または依存先を待っている Pod にトラフィックを送るかどうかを制御します。startup probe は、起動に時間がかかるコンテナに猶予を与えてから liveness チェックを適用します。ECS では、コンテナのヘルスチェックとロードバランサーのヘルスチェックによって、タスクがリクエストを処理できるかを判断できます。重要なアプリケーション動作を確認するチェックを設定し、短時間の依存先障害で全インスタンスが異常と判断されるような依存性チェックを避けます。

AWS は、X-Ray SDK とデーモンが 2026 年 2 月 25 日にメンテナンスモードに入り、セキュリティ修正のみを受けると発表しました。AWS は新旧のアプリケーションに OpenTelemetry による計装を推奨しています。AWS Distro for OpenTelemetry はトレースを X-Ray にエクスポートできます。既存コードを保守するときは、SDK とデーモンがトレースコンテキストをどう収集するかを理解します。新しい計装や計画的な更新では、現在の OpenTelemetry ガイダンスを使い、ワークロードが使用するコレクターとエンドポイントを確認します。

## request ID 付き JSON ログと CloudWatch EMF メトリクスを出力する

チームは、Python でチェックアウトのハンドラーを計装します:

```python
import json, time
from aws_xray_sdk.core import xray_recorder, patch_all

patch_all()  # traces boto3 and requests calls as subsegments

def emit_order_metric(provider, ok, duration_ms):
    print(json.dumps({
        "_aws": {
            "Timestamp": int(time.time() * 1000),
            "CloudWatchMetrics": [{
                "Namespace": "Checkout",
                "Dimensions": [["Provider"]],
                "Metrics": [
                    {"Name": "OrdersPlaced", "Unit": "Count"},
                    {"Name": "OrdersFailed", "Unit": "Count"},
                    {"Name": "PaymentLatency", "Unit": "Milliseconds"}
                ]
            }]
        },
        "Provider": provider,
        "OrdersPlaced": 1 if ok else 0,
        "OrdersFailed": 0 if ok else 1,
        "PaymentLatency": duration_ms
    }))

def handler(event, context):
    order = json.loads(event["body"])
    provider = choose_provider(order)
    xray_recorder.put_annotation("provider", provider)
    xray_recorder.put_annotation("customer_tier", order.get("tier", "standard"))
    start = time.time()
    ok = charge(order, provider)
    duration = int((time.time() - start) * 1000)
    emit_order_metric(provider, ok, duration)
    print(json.dumps({"level": "INFO", "message": "order processed",
                      "request_id": context.aws_request_id,
                      "order_id": order["id"], "provider": provider, "ok": ok}))
    return {"statusCode": 200 if ok else 502, "body": json.dumps({"ok": ok})}
```

`choose_provider` と `charge` は、アプリ独自の関数です。`Provider` はディメンションであり、値の種類は少ないです。一方、`order_id` はログ行にだけ入ります。

メトリクス数式を使って、失敗率にアラームを設定します:

```bash
aws cloudwatch put-metric-alarm --alarm-name checkout-failure-rate \
  --evaluation-periods 3 --datapoints-to-alarm 2 --threshold 5 \
  --comparison-operator GreaterThanThreshold --treat-missing-data notBreaching \
  --alarm-actions arn:aws:sns:eu-west-1:111122223333:oncall \
  --metrics '[
    {"Id":"f","MetricStat":{"Metric":{"Namespace":"Checkout","MetricName":"OrdersFailed"},"Period":60,"Stat":"Sum"},"ReturnData":false},
    {"Id":"p","MetricStat":{"Metric":{"Namespace":"Checkout","MetricName":"OrdersPlaced"},"Period":60,"Stat":"Sum"},"ReturnData":false},
    {"Id":"rate","Expression":"100*f/(f+p)","Label":"Failure %","ReturnData":true}
  ]'
```

変更できないレガシーアプリには、メトリクスフィルターを使います。そのロググループ内の `"level":"ERROR"` の行を数え、アラームでその件数を監視します。同じアラームを CodeDeploy のデプロイグループにも関連付けるため、失敗率を上げるリリースはロールバックされます。

:::predict 毎リクエスト同期的に PutMetricData を呼ぶ代わりに CloudWatch EMF JSON をログ出力する理由はなぜですか。
リクエスト経路へ余計な遅延やスロットリングを加えず、構造化ログから非同期にカスタムメトリクスを抽出できるためです。
:::

:::warning シークレット、トークン、生 PII をログへ出さない
- **高カーディナリティのディメンション。** ユーザー ID のひとつひとつが別々のメトリクスになり、請求額が増えます。ID はログとトレースのアノテーションに入れ、ディメンションには入れないでください。
- **Lambda でリクエストごとに `PutMetricData` を呼ぶこと。** レイテンシと API 呼び出しが増えます。EMF を使ってください。
- **アノテーションとメタデータの違い。** フィルター式で使えるのはインデックスされたアノテーションだけです。検索したいキーはアノテーションに入れてください。
- **インフラのメトリクスだけにアラームを設定すること。** ユーザーが感じるのはエラーとレイテンシです。レートとパーセンタイルにアラームを設定してください。
- **ノイズの多い、単一データポイントのアラーム。** N 個中 M 個のデータポイントと複合アラームを使ってください。
- **シークレットやカード番号の全体をログに出力すること。** 書き込む前にマスクし、ログのデータ保護を使ってください。
:::

:::exam-lens 同期 PutMetricData ループより構造化ログと EMF を優先する
- `PutMetricData`、Embedded Metric Format、メトリクスフィルターの中から選べるようにします。
- 名前空間、ディメンション、解像度、統計値を理解し、高カーディナリティのディメンションを避けます。
- X-Ray のアノテーション、メタデータ、サブセグメントを追加し、どれが検索可能かを把握します。
- リクエスト ID を含む構造化 JSON ログを書き、ログレベルを設定します。
- メトリクス数式、アラームになるデータポイント、データ欠落時の処理、アクションを使ってアラームを設定します。

重要なポイント:

- 共有 ID で関連付けられたログ、メトリクス、トレースで計装します。
- リクエスト ID を含む JSON ログは、クエリと相関を簡単にします。
- EMF は、API 呼び出しなしでログ行をカスタムメトリクスに変えます。メトリクスフィルターは既存のログに使えます。
- X-Ray のアノテーションは検索用にインデックスされます。メタデータには詳細な追加情報を入れます。
- ユーザーに見えるレートに対するアラームは、適切な評価設定と組み合わせることで、問題を検知し、デプロイをロールバックできます。
:::
