---
id: dva-l-4.1
exam: dva-c02
lang: ja
title: "根本原因の分析: CloudWatch Logs Insights、メトリクス、AWS X-Ray トレース"
summary: "アプリケーションが失敗する理由を見つけます。Lambda と API Gateway のエラーを読み、CloudWatch Logs Insights でログを検索し、AWS X-Ray のサービスマップとトレースでリクエストを追跡し、一般的な HTTP とサービスのエラーコードを解釈します。"
---

## シナリオ

09:40、サポートのキューに「checkout failed」のチケットが次々と入ります。API Gateway のダッシュボードでは、5xx エラーがほぼゼロから8%に上昇し、p99 のレイテンシが300 ms から6秒に跳ね上がっています。今日はデプロイを行っていません。オンコール担当の開発者は、10:30 のインシデント会議の前に原因を特定しなければなりません。コードの問題か、依存先の問題か、クォータか、不正なデータか。このレッスンでは、AWS が提供する根拠と、それを素早く読み取る方法を説明します。

## 押さえておくべきこと

### 症状から始めて、範囲を絞り込む

根本原因の分析は、ユーザーに見える症状から、障害を起こしたコンポーネント、そして理由へと進みます。AWS における主な根拠のソースは次のとおりです。

- **CloudWatch メトリクス**: サービスごとの件数と所要時間です（API Gateway の `5XXError`、`4XXError`、`Latency`、`IntegrationLatency`、Lambda の `Errors`、`Throttles`、`Duration`、`ConcurrentExecutions`、DynamoDB の `ThrottledRequests`、`ConsumedReadCapacityUnits`、SQS の `ApproximateAgeOfOldestMessage`）。
- **CloudWatch Logs**: コードやサービスが書き出した内容です。各 Lambda 関数は、ロググループ `/aws/lambda/<function-name>` に書き込みます。実行環境ごとに1つのログストリームがあります。Lambda は `START`、`END`、`REPORT` の行を追加します。`REPORT` 行には、所要時間、課金対象の時間、使用メモリ、コールドスタート時の初期化時間が表示されます。
- **AWS X-Ray トレース**: 1つのリクエストがサービスをまたいで通る経路と、セグメントごとの時間です。
- **AWS CloudTrail**: アカウント内で誰が何を変更したかを示します（削除された権限、変更された設定など）。

### API Gateway のレイテンシを読む

`Latency` は、API Gateway が応答するまでの全体の時間です。`IntegrationLatency` は、バックエンド（例: Lambda）で費やされた時間です。両方が一緒に上がっている場合は、バックエンドが遅い状態です。`Latency` だけが上がっている場合は、API Gateway 自体を確認してください。オーソライザー、マッピングテンプレート、スロットリングです。API Gateway の REST 統合は、最大統合タイムアウト（デフォルトは29秒）を超えるとタイムアウトします。その場合、クライアントには 504 として見えます。

### よく使われるエラーコードと、その一般的な意味

| コードまたはエラー | 発生場所 | 一般的な原因 |
|---|---|---|
| 400 Bad Request | API Gateway、SDK | 入力が不正、リクエストの検証に失敗 |
| 403 Forbidden / AccessDenied | API Gateway、任意のサービス | IAM 権限の不足、オーソライザーによる拒否、リソースポリシーの誤り、WAF によるブロック |
| 404 Not Found | API Gateway | パスまたはステージの誤り、API が再デプロイされていない |
| 429 Too Many Requests | API Gateway | アカウント、ステージ、メソッド、または利用プランの上限によるスロットリング |
| 500 Internal Server Error | Lambda を使う API Gateway | Lambda が未処理のエラーか、不正な形式のプロキシ応答を返した |
| 502 Bad Gateway | Lambda プロキシを使う API Gateway | 関数の応答が想定の形式になっていない |
| 503 / 504 | API Gateway | バックエンドが利用できない、または統合のタイムアウト |
| `ThrottlingException`、`ProvisionedThroughputExceededException` | SDK の呼び出し | サービスクォータまたは DynamoDB のキャパシティを超えた。バックオフを使って再試行する |
| `TooManyRequestsException` | Lambda の Invoke 呼び出し | 同時実行数の上限に達した |
| `Task timed out after N seconds` | Lambda のログ | 関数がタイムアウトした。多くの場合、遅い依存先を待っている |

### CloudWatch Logs Insights

Logs Insights は、時間範囲を指定して1つ以上のロググループに対してクエリを実行します。コマンドはパイプでつなぎます: `fields`、`filter`、`stats`、`sort`、`limit`、`parse`。JSON ログのフィールドを自動的に検出します。Lambda では、`REPORT` 行から `@duration`、`@billedDuration`、`@maxMemoryUsed`、`@initDuration`、`@requestId` を利用できます。構造化された JSON ログは、自由形式のテキストよりもクエリをずっと簡単にします。

### AWS X-Ray

X-Ray は **トレース** を収集します。トレースは1つのリクエストを追跡します。リクエストは `X-Amzn-Trace-Id` ヘッダーで渡されるトレース ID で識別されます。トレースは **セグメント**（リクエストを処理したサービスごとに1つ）と、**サブセグメント**（DynamoDB の `PutItem` や、パートナー API への HTTP 呼び出しなど、下流の呼び出し）から構成されます。**アノテーション** は、フィルタリングに使えるインデックス付きのキーと値のペアです（例: `customer_tier = "gold"`）。**メタデータ** は、インデックスされない追加のデータです。**サービスマップ**（トレースマップ）は、すべてのサービスと、サービス間のエラー率およびレイテンシを描きます。そのため、赤いノードは障害のある依存先を示します。**サンプリングルール** は、トレースするリクエストの数を決めます（デフォルトでは、毎秒最初のリクエストと、追加のリクエストの一定割合）。

Lambda をトレースするには、関数で **アクティブトレース** を有効にします。API Gateway では、ステージで X-Ray トレースを有効にします。AWS SDK の呼び出しが計装されている場合（X-Ray SDK または AWS Distro for OpenTelemetry）、下流の呼び出しはサブセグメントとして表示されます。

### その他の簡単なチェック

- **最近の変更**: `UpdateFunctionConfiguration`、`PutRolePolicy`、`UpdateTable` などの CloudTrail のイベント履歴。
- **クォータ**: Service Quotas コンソールと、Lambda の `Throttles` メトリクス。
- **デッドレターキューと失敗時の送信先**: そこにあるメッセージから、どの入力が失敗したかがわかります。

## 実際の仕組み

オンコール担当の開発者は、根拠を順に確認します。

**1. メトリクス。** API Gateway の `IntegrationLatency` が `Latency` と一緒に上がっているので、バックエンドが遅いことがわかります。Lambda の `Errors` が増えており、`Throttles` はゼロです。チェックアウト関数の `Duration` は、6秒のタイムアウトに近い状態です。

**2. Logs Insights。** 過去1時間の `/aws/lambda/checkout` に対して:

```
fields @timestamp, @requestId, @message
| filter @message like /Task timed out/ or level = "ERROR"
| sort @timestamp desc
| limit 50
```

大半のエラーは `Task timed out after 6.00 seconds` です。2つ目のクエリでは、5分ごとの所要時間を比較します:

```
filter @type = "REPORT"
| stats avg(@duration), max(@duration), count(*) by bin(5m)
```

所要時間は09:38に急激に増えました。

**3. X-Ray。** サービスマップでは、チェックアウト関数が黄色で表示され、外部の `payments.partner.example` HTTP エンドポイントへの赤いエッジが表示されています。失敗したリクエストのトレースでは、パートナーへの呼び出しで5.8秒のサブセグメントが見えます。アノテーション `payment_provider = "partner-a"` でトレースを絞り込むと、遅いリクエストがすべてそのプロバイダーを使っていることが確認できます。

**4. 結論と対応。** パートナー API が遅く、関数は自身のタイムアウトまで待ち続け、API Gateway が 5xx を返していました。チームは HTTP クライアントのタイムアウトを2秒に下げ、1回の再試行を加えました。また、応答を待たせ続けるのではなく「もう一度お試しください」という応答を返すようにし、機能フラグを使ってバックアッププロバイダーを有効にしました。数分でレイテンシは下がりました。フォローアップとして、パートナーへの呼び出しのレイテンシにアラームを設定し、サーキットブレーカーを導入します。

別のインシデントである 429 の急増の場合、分析は API Gateway のスロットリング設定と利用プランから始まります。ログに `ProvisionedThroughputExceededException` が出ている場合は、DynamoDB のキャパシティまたはホットなパーティションキーを疑います。

## よくある落とし穴

- **コードのエラーメッセージだけを読むこと。** 「タイムアウト」は症状にすぎません。どの呼び出しが待たされていたかは、トレースが示します。
- **修正として Lambda のタイムアウトを上げること。** 遅い依存先を隠し、ユーザーの待ち時間を長くします。クライアントのタイムアウトは、関数のタイムアウトより短く設定してください。
- **自由形式のテキストのログ。** クエリしにくくなります。リクエスト ID と主要なフィールドを含む JSON でログを書いてください。
- **本番でトレースを無効にすること。** サンプリングを使って X-Ray を有効にし、インシデントが始まったときにトレースが存在するようにしてください。
- **403 と 429 の混同。** 403 は権限またはオーソライザーの問題、429 はスロットリングです。
- **最近の設定変更を無視すること。** 「何もデプロイしていない」場合でも、CloudTrail を確認してください。

## 試験のポイント

- CloudWatch のメトリクスとログを読み、Lambda の `REPORT` 行を含めて、障害のあるコンポーネントを特定します。
- `filter`、`stats`、`bin` を使って、簡単な Logs Insights のクエリを書きます。
- X-Ray のサービスマップ、トレース、セグメント、サブセグメント、アノテーションを使い、遅い呼び出しや失敗している呼び出しを見つけます。
- API Gateway の HTTP ステータスコードと、一般的な SDK の例外を解釈します。
- スロットリング、権限、タイムアウト、不正な形式の応答による問題を区別します。

## まとめ

- 症状から、コンポーネント、原因へと進みます。メトリクス、ログ、トレース、CloudTrail を使います。
- API Gateway の `Latency` と `IntegrationLatency` を比べると、バックエンドが遅いかどうかがわかります。
- Logs Insights は、構造化されたログを素早くクエリします。Lambda の `REPORT` のフィールドは、所要時間とメモリを示します。
- X-Ray のトレースとサービスマップは、どの下流の呼び出しが失敗しているか、または待たされているかを示します。
- 症状だけでなく原因（タイムアウト、再試行、キャパシティ、権限）を修正してください。
