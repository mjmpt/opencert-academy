---
id: ace-l-2.2c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.2]
lang: ja
title: "Pub/Sub と Dataflow: データの移動と処理"
summary: "Pub/Sub トピックとサブスクリプションを使用したメッセージングと、Dataflow と BigQuery を使用したバッチまたはストリーミング処理を計画します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/pubsub/docs/overview
    title: "Pub/Sub overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["pub/sub", "subscription"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["dataflow", "apache beam"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigquery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
小売業者は、注文イベントが 3 つのコンシューマー (倉庫システム、メール サービス、分析パイプライン) に同時に届くようにしたいと考えています。セール時の注文急増によってイベントが失われてはならず、分析チームは 1 分以内にイベントを BigQuery に格納したいと考えています。また、別の夜間ジョブで Cloud Storage 内の大きなファイルをクリーンアップし、BigQuery に読み込む必要があります。マネージド サービスを使用してフローを設計します。
:::

## Pub/Sub メッセージングと Dataflow パイプライン

### Pub/Sub

**Pub/Sub** はグローバルなマネージド メッセージング サービスです。パブリッシャーは **メッセージ** を **トピック** に送信します。トピックに接続された各 **サブスクリプション** はすべてのメッセージの独立したコピーを受信するため、コンシューマーを追加しても他のコンシューマーには影響しません。Pub/Sub は送信側を受信側から疎結合にし、バーストを吸収します。

サブスクリプションの種類:

| 種類 | 配信方式 | 用途 |
|---|---|---|
| Pull | サブスクライバーがメッセージを要求 | 自身のペースを制御したいワーカー |
| Push | Pub/Sub が HTTPS エンドポイントへ送信 | Cloud Run サービスおよび関数 |
| BigQuery サブスクリプション | テーブルに直接書き込み | コードなしで分析環境にストリーミング |
| Cloud Storage サブスクリプション | メッセージのバッチをファイルに書き込み | アーカイブ |

主な動作:

- デフォルトの配信は **少なくとも 1 回 (at least once)** です。メッセージは複数回到着する可能性があるため、コンシューマーは冪等である必要があります。Pull サブスクリプションではオプションで 1 回限り (exactly-once) の配信も利用できます。
- サブスクライバーは **確認応答期限 (ack deadline)** 以内にメッセージを **確認応答 (ack)** する必要があり、そうしないと Pub/Sub が再配信します。
- **デッドレター トピック** は、設定された試行回数後に失敗したメッセージを収集するため、不正なメッセージによってフロー全体が止まるのを防げます。
- 順序付けはオプションです。特定のキーに対するメッセージが順番に到着する必要がある場合は **順序付けキー** を設定します。
- 未配信サブスクリプションのメッセージは設定可能な期間 (サブスクリプション保持期間のデフォルトは 7 日間) 保持されます。

### Dataflow

**Dataflow** はバッチ データおよびストリーミング データの **Apache Beam** パイプラインを実行するマネージド サービスです。パイプラインを一度記述すれば、Dataflow がワーカーをプロビジョニングし、自動スケーリングし、再試行を処理します。Pub/Sub、Cloud Storage、BigQuery などのソースから読み取り、データを変換 (パース、フィルタリング、ウィンドウ化、集計) してシンクに書き込みます。**Google 提供のテンプレート** は Pub/Sub から BigQuery への転送や Cloud Storage テキストから BigQuery への読み込みなど一般的なジョブをカバーしているため、コードを書かずに実行できます。

### 関連する処理サービス

| サービス | 選択する場面 |
|---|---|
| Dataflow | カスタムまたはテンプレート化されたストリーミングおよびバッチ パイプライン、サーバーレス |
| Dataproc | 既存の Spark および Hadoop ジョブ、マネージド クラスター |
| BigQuery SQL とスケジュールされたクエリ | SQL で表現できる変換処理 |
| Cloud Composer | Apache Airflow を使用した多数のタスクのオーケストレーション |
| Cloud Run functions | メッセージ単位の軽量な処理 |

## イベント駆動の取り込みを構成する

トピックと 3 つのサブスクリプション (コンシューマーごとに 1 つ) を作成します。分析サブスクリプションは BigQuery に直接書き込みます。

```bash
gcloud pubsub topics create orders

gcloud pubsub subscriptions create orders-warehouse --topic=orders \
  --ack-deadline=60 --dead-letter-topic=orders-dlq --max-delivery-attempts=5

gcloud pubsub subscriptions create orders-email --topic=orders \
  --push-endpoint=https://email-svc-abc123-ez.a.run.app/events \
  --push-auth-service-account=pubsub-push-sa@ecom-web-dev-4822.iam.gserviceaccount.com

gcloud pubsub subscriptions create orders-analytics --topic=orders \
  --bigquery-table=ecom-data-dev-4823:clickstream.orders --use-topic-schema
```

デッドレター トピックが先に存在している必要があり、Pub/Sub サービス エージェントにはそこへパブリッシュする権限とソース サブスクリプションから確認応答する権限が必要です。BigQuery サブスクリプションでは、サービス エージェントにデータセットに対する BigQuery データ編集者ロールが必要です。

テスト メッセージをパブリッシュし、倉庫サブスクリプションから Pull します。

```bash
gcloud pubsub topics publish orders --message='{"order_id":"A1001","total":59.90}' --attribute=region=eu
gcloud pubsub subscriptions pull orders-warehouse --auto-ack --limit=1
```

夜間のファイル クリーンアップには、Google 提供の Dataflow テンプレートを使用します。この例では、クリーンアップ用の JavaScript 関数を使用して、Cloud Storage から BigQuery にテキストを読み込みます。

```bash
gcloud dataflow jobs run nightly-clean \
  --gcs-location=gs://dataflow-templates-europe-west4/latest/GCS_Text_to_BigQuery \
  --region=europe-west4 \
  --parameters=inputFilePattern=gs://retail-landing/nightly/*.csv,\
JSONPath=gs://retail-landing/schema.json,\
outputTable=ecom-data-dev-4823:clickstream.clean,\
bigQueryLoadingTemporaryDirectory=gs://retail-landing/tmp,\
javascriptTextTransformGcsPath=gs://retail-landing/clean.js,\
javascriptTextTransformFunctionName=transform
```

ジョブはワーカー サービス アカウントとして実行されます。そのアカウントにバケットへの読み取りアクセス権とデータセットへの書き込みアクセス権を与え、デフォルトの Compute Engine アカウントの使用は避けます。

ストリーミングの健全性を確認するには、Cloud Monitoring で各サブスクリプションの **最も古い未確認メッセージの経過時間 (oldest unacked message age)** メトリクスを監視します。この値が増加している場合、コンシューマーの処理がパブリッシャーより遅れています。

### 全体の構成

```
Order service --publish--> Pub/Sub topic "orders"
                               |-- pull sub --> warehouse workers
                               |-- push sub --> email Cloud Run service
                               |-- BigQuery sub --> clickstream.orders
```

デッドレター トピックと監視を組み合わせることで設計が完成します。このパターンはイベント駆動型統合であり、4 番目のコンシューマーが追加されても注文サービスを変更することなく拡張できます。

### 注文パイプラインをエンドツーエンドで設計する

セール中に何が起こるかを見てみましょう。1 分間に 1 万件の注文が到着します。パブリッシュは軽量でコンシューマーを待たないため、注文サービスは各イベントをパブリッシュするとすぐに処理を返します。倉庫ワーカーは自身のペースで Pull します。処理が遅れても、メッセージは保持期間内であればサブスクリプションのバックログで待機し、失われることはありません。メール サービスは Cloud Run 上の Push エンドポイントであり、Push レートに合わせてインスタンスをスケーリングし、エンドポイントがエラーを返すと Pub/Sub 側で配信レートを落とします。分析サブスクリプションは保守対象のコードなしで BigQuery に行を書き込みます。

次に障害時の挙動を考えます。不正な形式の注文メッセージにより、倉庫ワーカーが試行のたびにクラッシュするとします。5 回試行した後、そのメッセージはデッドレター トピックに移動し、アラートが発火してエンジニアが後から調査できます。BigQuery テーブルのスキーマが変更された場合は BigQuery サブスクリプションが失敗し始め、修正されるか保持期限が切れるまでメッセージはサブスクリプションに留まります。リプレイも可能です。Pub/Sub では、メッセージが保持期間内である限り、バグ修正後にタイムスタンプやスナップショットへサブスクリプションを **シーク** してメッセージを再配信できます。

これを代替手段と比較します。注文サービスから各コンシューマーへ直接呼び出す方式はサービス間を密結合にし、いずれかのコンシューマーが遅いと全体が失敗します。単一のターゲットに対してレート制御や再試行管理を行う場合は Cloud Tasks キューが適しています。Workflows は状態を持ちながら一連のステップをオーケストレーションします。多くの独立したコンシューマーが同じイベントを必要とする場合は Pub/Sub を選択します。

コストとロケーションも重要です。Pub/Sub はパブリッシュおよび配信されたデータ量に応じて課金され、メッセージは Google のネットワーク内に留まるため、メッセージ ストレージ ポリシーを通じてデフォルトでリージョンが考慮されます。データ常駐ルールを満たすためにメッセージの保存場所を制限することもできます。Dataflow は 1 秒あたりに使用したワーカー リソースに対して課金されるため、常時稼働するストリーミング ジョブには適切なサイズのワーカーと自動スケーリング上限が必要です。

## 運用上の注意点

- **デフォルトで 1 回限りの配信だと想定すること。** 冪等なハンドラーまたはメッセージ ID を用いて重複に備えてください。
- **デッドレター トピックを設定しないこと。** 不正なメッセージ 1 件が無限に再試行され続ける可能性があります。
- **確認応答期限が短すぎること。** 処理中のメッセージが再配信されてしまいます。期限を延長するか、処理完了後にのみ確認応答してください。
- **デプロイ中にエラーを返すエンドポイントへ Push を使うこと。** Pub/Sub はバックオフ付きで再試行するため、エンドポイントに耐障害性を持たせてください。
- **テンプレートがあるのにカスタム パイプラインを作成すること。** まず Google 提供テンプレートを検討してください。
- **サブスクリプションのバックログを無視すること。** 最も古い未確認メッセージの経過時間でアラートを設定してください。

:::warning Pub/Subはat-least-once deliveryを保証する
retryやworker restart中に、downstream subscriberが同じPub/Sub messageを複数回受け取ることがあります。Cloud Run handlerと**Dataflow** pipelineは、unique event IDやupsert keyを使うなど**idempotent**に設計します。重複配信で二重請求やrowの二重insertが起きないようにします。
:::

:::predict あるreporting serviceでは、公開した各eventをBigQuery保存pipelineとリアルタイムSlack alert serviceの両方が独立して処理する必要があります。Pub/Subをどう構成しますか。
同じ**Pub/Sub topic**へ、archive pipeline用とalert handler用の**別々のsubscriptionを2つ**attachします。各subscriptionがtopicへpublishされたmessageの独立copyを受け取ります。
:::

ingestion pipelineが止まっている場合、まずCloud Monitoringでsubscriptionの**backlog size**と**oldest unacked message age**を確認します。**dead-letter topic**も設定し、繰り返し失敗する処理不能messageを無限retryさせず、調査用に保存します。

:::exam-lens 試験で問われるポイント
- 疎結合で非同期なファンアウト メッセージングには Pub/Sub を選択します。
- どちらがペースを制御するかに応じて Pull と Push を選択します。
- Dataflow をバッチおよびストリーミング用のマネージド Apache Beam サービスとして認識します。
- BigQuery にストリームを書き込む手段として BigQuery サブスクリプションまたは Dataflow テンプレートを選択します。
- 遅延しているコンシューマーを診断するためにバックログと経過時間のメトリクスを確認します。
:::
