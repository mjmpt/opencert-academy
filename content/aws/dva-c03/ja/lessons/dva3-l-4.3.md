---
id: dva3-l-4.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.3
lang: ja
title: 'アプリケーションの最適化: キャッシュ、Lambda のメモリと同時実行、メッセージングのパターン'
summary: アプリケーションを速く、安くします。API Gateway と CloudFront のキャッシュ、Lambda のメモリ調整とプロビジョニング済み同時実行、DynamoDB と ElastiCache の読み取り経路、SQS によるバッチ処理と非同期処理を扱います。
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-caching.html
  title: Cache settings for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cache
  - ttl
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-the-cache-key.html
  title: Understand the cache key (CloudFront)
  checked: 2026-12-13
  expect:
  - cache key
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
  title: Configure Lambda function memory
  checked: 2026-12-13
  expect:
  - memory
  - cpu
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-concurrency.html
  title: Configuring reserved concurrency for a function
  checked: 2026-12-13
  expect:
  - provisioned concurrency
- url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-lambda-recommendations.html
  title: Viewing Lambda function recommendations (Compute Optimizer)
  checked: 2026-12-13
  expect:
  - lambda
  - memory
- url: https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html
  title: Handling errors for an SQS event source in Lambda
  checked: 2026-12-13
  expect:
  - partial batch
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
  title: 'Content Domain 4: Troubleshooting and Optimization (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to identify optimization opportunities
  - Detect performance bottlenecks by using AWS services
- url: https://docs.aws.amazon.com/quick/latest/userguide/coding-agents.html
  title: Coding agents (AWS Quick)
  checked: 2026-12-13
  expect:
  - use Kiro to refactor a module
  - delegate tasks
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding
---

:::brief トラフィック増加が計算コストとテールレイテンシを押し上げた
製品カタログ API は、ピーク時に毎秒2,000件のリクエストを処理しています。その大半は、同じ500件の人気商品を読み取っています。月額の請求では、Lambda と DynamoDB の読み取りコストがトラフィックより速く増えています。p99 のレイテンシは、デプロイのたびに900 ms になります。夜間の取り込み関数は、大きなファイルでタイムアウトします。エンジニアリングマネージャーのチケットはこうです。「書き直しなしで、カタログのコストを3分の1削減し、p99 を300 ms 未満に保つこと。」このレッスンでは、開発者が知っておくべき最適化ツールと、その効果を測定する方法を扱います。
:::

## キャッシュ、Lambda チューニング、同時実行、メッセージングで最適化する

### まず測定する

最適化はデータから始まります。CloudWatch メトリクス（Lambda の `Duration`、`ConcurrentExecutions`、`Throttles`、API Gateway の `Latency`、`CacheHitCount`、`CacheMissCount`、DynamoDB の消費キャパシティ）、時間がどこで使われているかを確認する X-Ray トレース、そしてメモリ使用量と初期化時間を示す Lambda の `REPORT` 行を使います。AWS Compute Optimizer は Lambda 関数を分析し、履歴に基づいてメモリサイズを推奨します。

### キャッシュの階層

| 階層 | キャッシュ対象 | 主な設定 | 向いている用途 |
|---|---|---|---|
| CloudFront | エッジロケーションの HTTP 応答 | キャッシュポリシー（TTL、キャッシュキー: ヘッダー、Cookie、クエリ文字列） | 公開され、キャッシュ可能な GET 応答、静的アセット |
| API Gateway キャッシュ（REST API のステージ） | ステージごとのエンドポイント応答 | TTL のデフォルトは300秒、最大3600秒。キャッシュキーのパラメーター。キャパシティ | 同一の API 呼び出しの繰り返し |
| ElastiCache（Redis OSS、Valkey、Memcached） | コードが格納した任意のデータ | TTL、エビクション、クラスターサイズ | セッション、計算結果、データベースのクエリ結果 |
| DynamoDB Accelerator（DAX） | DynamoDB の項目とクエリの結果 | 項目とクエリのキャッシュ TTL | 読み取りが多い DynamoDB テーブル、マイクロ秒単位の読み取り |
| 関数内キャッシュ | Lambda 実行環境のグローバル変数内のデータ | 独自の有効期限 | 設定、トークン、呼び出し間で再利用される小さな検索結果 |

API Gateway のキャッシュは、ステージで有効にすると、デフォルトで `GET` メソッドに適用されます。キャッシュサイズに応じて時間単位で課金され、ベストエフォートです。クライアントは `Cache-Control: max-age=0` を送ってキャッシュをバイパスできますが、それを許可し、認可している場合に限ります。**キャッシュキー** は、2つのリクエストが「同じ」かどうかを決めます。応答を変えるパラメーターだけを含めてください。そうしないと、ヒット率が急落します。

### Lambda のメモリと CPU

Lambda は、関数に設定されたメモリに比例して CPU を割り当てます（128 MB から 10,240 MB）。512 MB で1,000 ms かかる CPU 集約型の関数は、1,536 MB では300 ms で終わるかもしれません。メモリ量と実行時間を掛けた分を支払うため、これは同じか、より安いコストになることがあります。実際のテストか Compute Optimizer で調整してください。`arm64` アーキテクチャ（AWS Graviton）は、同じコードに対して、多くの場合より良い価格性能比を提供します。

### コールドスタートと同時実行

**コールドスタート** は、Lambda が新しい実行環境を作成するときに起きます。コードのダウンロード、ランタイムの起動、初期化コードの実行が行われます。その影響を減らす方法は次のとおりです。

- パッケージを小さく保ち、コストの高いセットアップ（SDK クライアント、接続）はハンドラーの外で一度だけ行う。
- **プロビジョニング済み同時実行** は、バージョンまたはエイリアス上で、一定数の環境を初期化済みに保ちます。その分のキャパシティではコールドスタートがなくなり、設定されている間は課金されます。Application Auto Scaling を使えば、ピーク時間に合わせてスケジュールできます。
- **SnapStart**（Java、Python、.NET などの対応ランタイム向け）は、バージョンを公開したときに初期化済みの環境のスナップショットを取り、そこから復元します。

**予約済み同時実行** は別物です。1つの関数のためにキャパシティを確保し、上限も設けます。これにより、下流のデータベースに並列呼び出しが殺到するのを防げます。予約済み同時実行を0に設定すると、その関数へのすべての呼び出しが停止します。

### 非同期処理とバッチ処理

すべてのリクエストを、ユーザーのリクエストの処理経路で完了させる必要はありません。遅い処理（画像処理、メール送信、取り込み）は、**SQS キュー** か EventBridge に置き、すぐに応答を返しましょう。SQS を Lambda のイベントソースとして使う場合:

- **バッチサイズ** と **バッチウィンドウ** により、1回の呼び出しで多数のメッセージを処理できます。呼び出し回数とコストを減らせます。
- **部分バッチレスポンス**（`ReportBatchItemFailures`）は、失敗したメッセージ ID だけを返すため、成功したメッセージは再試行されません。
- キューの **可視性タイムアウト** は、SQS ソースに対する Lambda のガイダンスに従い、関数のタイムアウトの6倍に最大バッチウィンドウを加えた時間以上にしてください。
- イベントソースマッピングの最大同時実行数は、キューの消化速度を制限します。

大きなジョブは、長い Lambda 呼び出し1回ではなく、Step Functions（多数の項目には Distributed Map）で分割できます。

### データアクセスの最適化

- DynamoDB: `Scan` は使わず、キーを使う `Query` を使います。必要な属性だけを取得し（`ProjectionExpression`）、`BatchGetItem` を使い、負荷が分散するようにキーを設計します。許容できる場合は結果整合性のある読み取りを使います（強い整合性のある読み取りの半分のコストです）。
- S3: 大きなオブジェクトにはバイト範囲の読み取りとマルチパートアップロードを使います。静的コンテンツの前には CloudFront を置きます。
- SDK クライアントで HTTP 接続を再利用します（keep-alive）。

### 最適化判断における AI 支援

DVA-C03 には、最適化の機会を見つける AWS AI ツールが含まれます。コーディングアシスタントは遅いコード経路を確認してリファクタリングを提案できます。AWS サービスの推奨機能は測定すべきリソース設定を示す場合があります。各出力は仮説として扱います。影響するリクエスト経路を確認し、レイテンシ、エラー、スループット、コストのベースラインを取り、一度に 1 つの要因を変更します。代表的な入力で負荷を再現し、結果を比較します。再試行、メモリ、依存先呼び出しが増えるなら、関数が短くなっても自動的に安くなるとは限りません。

Lambda では、メモリとアーキテクチャ設定に対して実行時間と課金対象時間を比較します。コンテナサービスでは、CPU とメモリの使用量、タスクの再起動数、ロードバランサーの応答時間を調べます。キューでは、バッチサイズや同時実行数を変える前に、最古メッセージの経過時間と受信回数を確認します。測定可能な改善につながり、正確性と必要なサービスレベルを維持できるとき、推奨は役立ちます。

AWS Quick は Kiro にモジュールのリファクタリングを依頼できます。提案された変更をレビューし、同じ負荷を実行して、受け入れる前にベースラインと測定値を比較します。

## 変更前後で p95/p99 レイテンシとコストを計測する

チームは測定してから、一度に1つずつ変更します。

**1. よく読まれるデータをキャッシュする。** 製品詳細のエンドポイント `GET /products/{id}` は、めったに変わりません。API Gateway のステージキャッシュを、TTL 300秒と、`id` パスパラメーターだけをキャッシュキーにして有効にします:

```bash
aws apigateway update-stage --rest-api-id a1b2c3d4e5 --stage-name prod \
  --patch-operations \
    op=replace,path=/cacheClusterEnabled,value=true \
    op=replace,path=/cacheClusterSize,value=0.5 \
    op=replace,path=/*/*/caching/ttlInSeconds,value=300
```

1時間後、`CacheHitCount` は85%のヒットを示し、そのパスへの Lambda の呼び出しも同じ割合だけ減ります。

**2. メモリを調整する。** 同じイベントを、異なるサイズで実行したテスト:

| メモリ | 平均所要時間 | 呼び出しあたりの相対コスト |
|---|---|---|
| 512 MB | 820 ms | 1.00 |
| 1,024 MB | 390 ms | 0.95 |
| 1,769 MB | 240 ms | 1.01 |

チームは `arm64` の 1,024 MB を選びました。速く、わずかに安くなります。

**3. ピーク時のデプロイ後のコールドスタートを取り除く。** `live` エイリアスでプロビジョニング済み同時実行を50に設定し、08:00 から 20:00 まで Application Auto Scaling でスケジュールします:

```bash
aws lambda put-provisioned-concurrency-config --function-name catalog \
  --qualifier live --provisioned-concurrent-executions 50
```

**4. 夜間の取り込みを修正する。** 取り込みは、ファイルごとの行を SQS にバッチで書き込むようになりました。コンシューマー関数は、100件のバッチを10秒のバッチウィンドウで読み取り、部分的な失敗を報告します:

```python
def handler(event, context):
    failures = []
    for record in event["Records"]:
        try:
            upsert_product(json.loads(record["body"]))
        except Exception:
            failures.append({"itemIdentifier": record["messageId"]})
    return {"batchItemFailures": failures}
```

2週間後の結果: p99 は210 ms になり、Lambda と DynamoDB の読み取りコストは38%下がりました。

:::predict Lambda のメモリを増やすと 1 回あたりの請求コストがかえって下がることがあるのはなぜですか。
メモリ増量で CPU も比例して増え、実行時間が十分短くなることで請求 GB 秒が減る場合があるためです。
:::

:::warning ベースラインなしに複数変数を同時に調整しない
- **計測せずに最適化すること。** 変更の前後で、メトリクス、トレース、Compute Optimizer を使ってください。
- **メモリを減らせば安くなると考えること。** メモリを増やすと、速く終わり、安くなることがあります。テストしてください。
- **すべてのヘッダーとクエリ文字列をキャッシュキーにすること。** ヒット率がほぼゼロに下がります。応答を変えるものだけを含めてください。
- **予約済み同時実行とプロビジョニング済み同時実行の混同。** 予約済みは上限を設けてキャパシティを保証し、プロビジョニング済みは環境を事前に初期化してコールドスタートをなくします。
- **バッチ全体の再試行。** 部分バッチレスポンスがないと、1つの不正なメッセージのせいでバッチ全体が再処理されます。
- **最新であるべきデータや、ユーザーごとのデータを、キーにユーザーを含めずにキャッシュすること。** あるユーザーが別のユーザーのデータを見てしまう可能性があります。正しいキーを設定しないかぎり、個人化された応答はキャッシュしないでください。
:::

:::exam-lens ボトルネックをキャッシュ、バッチ化、適正サイズ化に結び付ける
- シナリオに応じてキャッシュの階層（CloudFront、API Gateway キャッシュ、ElastiCache、DAX、関数内）を選び、TTL とキャッシュキーを設定します。
- Lambda のメモリ、アーキテクチャ、初期化コードを調整して、実行時間とコストを減らします。
- 予約済み同時実行、プロビジョニング済み同時実行、SnapStart を区別します。
- 遅い処理を SQS による非同期処理に移し、バッチ処理と部分バッチレスポンスを使います。
- DynamoDB と S3 のデータアクセスを最適化します。

重要なポイント:

- 何かを変える前に、メトリクス、トレース、Compute Optimizer で測定します。
- エッジ、API、インメモリストア、関数の中でキャッシュし、キャッシュキーは慎重に設計します。
- Lambda のメモリは CPU の量を決めます。最も安い設定は、多くの場合、最も小さい設定ではありません。
- プロビジョニング済み同時実行と SnapStart はコールドスタートを減らします。予約済み同時実行は上限を設け、保護します。
- 非同期キュー、バッチ処理、部分バッチレスポンスは、バックグラウンドの処理を速く、安くします。
:::
