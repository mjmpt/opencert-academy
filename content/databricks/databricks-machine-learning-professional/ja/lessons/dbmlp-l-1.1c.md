---
id: dbmlp-l-1.1c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.1
lang: ja
title: Spark MLモデルをストリーミングとオンライン経路でスコアリングする
summary: Micro-batch Sparkスコアリングと同期Servingを区別し、ストリーミング予測の安全な再試行境界を定義します。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/structured-streaming/foreach
  title: Use foreachBatch to write to arbitrary data sinks
  checked: '2026-12-19'
  expect:
  - foreachBatch
  - micro-batch
  - at-least-once
- url: https://docs.databricks.com/aws/en/machine-learning/concepts/ml-lifecycle
  title: Machine learning lifecycle
  checked: '2026-12-19'
  expect:
  - Real-time serving
  - Batch inference
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
電力会社はスマートメーターの読取値が到着するたびにスコアリングします。分析チームは運用Dashboard向けに継続予測を必要としています。別の顧客アプリケーションは個別要求に対する即時応答を必要とします。どちらも同じ学習モデルを使いますが、顧客がクリックするたびにSpark Jobを実行しない設計が必要です。
:::

## 知っておくべきこと

### StreamingスコアリングもSparkデータパイプラインである

Streamingスコアリングは、非有界入力をMicro-batch列または対応するリアルタイム実行方式で処理します。Notebookを繰り返す処理ではありません。JobがStreaming DataFrameを読み、対応変換を適用し、予測行を耐久性のあるSinkへ書きます。Checkpointに復旧用の進捗を保存します。QueryのTriggerと処理セマンティクスでデータ処理時期が決まり、モデルが入力行ごとの予測を提供します。

fit済みSparkの`PipelineModel`で、学習済み各Stageを通じてデータを変換できます。入力Schemaはモデルの期待に合い続ける必要があります。型が変わったセンサー列、未知カテゴリ、必須列の欠落でスコアリングが停止する可能性があります。モデル適用前に入力Schemaと無効値ポリシーを検証します。空の入力期間、遅延、重複イベントは、モデル精度の問題ではなくStreamの特性として監視します。

Streaming DataFrameで必要操作が直接サポートされない場合、`foreachBatch`で各Micro-batchのBatch DataFrameとBatch IDを受け取れます。これによりStreamの各バッチで通常のBatch操作を再利用できますが、再試行への対応が必要です。障害後に同じBatchを再処理する場合があるため、出力操作を冪等にするか安定Batch IDで重複排除します。エラーを慎重に処理します。例外を握りつぶすと、予測が欠落または重複してもQueryが成功したように見える場合があります。

### Batch予測とオンライン予測は異なるインターフェース

Batch Inferenceは有界行セットをスコアリングし、分析またはアプリケーション向けに結果を書き込みます。スケジュール予測、Backfill、大量スコアリングに適します。Streaming InferenceはQueryを動かし続けて新着レコードを処理します。予測をテーブルなどのSinkへ書く継続イベント処理に適します。どちらもアプリケーション要求への同期応答を保証しません。

リアルタイムServingは、要求と応答を行うEndpointの背後にモデルをデプロイします。呼び出し側は1入力ペイロードを送り、予測を受け取ります。この経路には要求検証、レイテンシー、Endpoint健全性、認証、トラフィック処理、モデル環境起動など別の運用要件があります。オンライン呼び出しのたびにSpark Streaming Queryを開始、終了しないでください。スケジューリングとコンピュートの負荷が生じ、明確な要求、応答契約も提供できません。

学習とServingで同じ登録モデルArtifactを使えますが、実行経路は別です。特徴量Lookupを処理する場所、入力署名の強制方法、各経路の出力先、モデルバージョン更新方法を決めます。Streaming JobとEndpointで異なるバージョンを使う場合、その事実を記録し別々に監視します。バージョン一致は共有モデル名から自動的に保証されず、明示的なリリース判断です。

### 安全に復旧できるStreamを設計する

Checkpoint LocationはStreaming Queryに属し、通常再起動時に同じ場所を使います。削除、変更するとQueryがどこまで処理済みかの認識が変わる場合があります。新CheckpointでBatch IDが再開されることがあります。IDで書込みを冪等化している場合、Application IDも管理し、新Queryを確定済みBatchと誤認しないようにします。

Micro-batch関数の範囲を限定します。非有界DataFrameをDriverにCollectしないでください。Batch DataFrame上でモデル変換を行い、分散結果を適切なSinkへ書きます。`foreachBatch` Callbackには空DataFrameが渡る場合があるので、失敗せず処理します。Callbackが複数Destinationに順次書くと遅くなり、部分書込みでSink間が不一致になることがあります。対応Sink設計が許す場合、別々のStreaming Writerを使います。

運用監視ではPipeline健全性とモデル品質を分けます。Query Progressと失敗はStreaming Jobの実行状態を示します。予測分布、ラベル、評価指標はモデル挙動を示します。EndpointレイテンシーとエラーはオンラインServing健全性を示します。同じインシデントが複数層に及ぶことがあるため、該当する場合はソースイベント、モデルバージョン、予測出力、EndpointまたはPipelineログを結び付けます。

| 経路 | 入力境界 | 出力動作 | 適した用途 |
|---|---|---|---|
| Batch Inference | 有界DataFrame | 完了済みスコアリング結果を書く | 定期予測とBackfill |
| Structured Streaming | Batchまたは対応リアルタイム方式で処理する継続Stream | 予測イベントを連続書込み | イベント起点スコアリングPipeline |
| Model Serving Endpoint | 個別要求ペイロード | 呼び出し側に予測を返す | 低レイテンシーのアプリケーション判断 |

## 実務での動作

電力会社はバージョン管理したモデル1つをStream用にロードします。Sink操作にBatch Writerが必要なためだけに`foreachBatch`を使います。CallbackはMicro-batchにモデルを適用し、Batch IDで出力書込みを再試行安全にします。出力先とCheckpointは環境別に設定します。以下は境界の例であり完全なデプロイ構成ではありません。

```python
model = mlflow.spark.load_model(model_uri)
stream = spark.readStream.table("ops.raw_meter_events")

def score_batch(batch_df, batch_id):
    if batch_df.isEmpty():
        return
    scored = model.transform(batch_df)
    (scored.write
        .format("delta")
        .mode("append")
        .option("txnAppId", "meter-score-v4")
        .option("txnVersion", batch_id)
        .saveAsTable("ops.meter_predictions"))

query = (stream.writeStream
    .foreachBatch(score_batch)
    .option("checkpointLocation", checkpoint_path)
    .start())
```

Job有効化前に、出力Schema、予測行数、Checkpoint挙動、重複処理を検証します。関数で任意例外を捕捉してBatch完了扱いにしません。障害が起きたらオーケストレーション層が同じBatch IDで失敗作業を再試行できます。Checkpointを意図的に置き換える場合、Transaction Application IDと重複排除セマンティクスも確認します。

顧客アプリケーションは別にModel Serving Endpointを使います。モデル入力署名に合う要求ペイロードを送信し、Streaming Queryの新Batch処理を待たずに予測を受け取ります。オンライン経路には独自のEndpoint健全性監視とリリース確認が必要です。耐久イベント予測と分析はStreaming Jobが担当します。

:::predict ダッシュボード向けのメーターイベントは継続的に到着しますが、顧客アプリケーションには個別応答が必要です。ストリーミングジョブはチェックポイントを使って永続的な Delta 予測を記録しますが、アプリは新しいマイクロバッチを待てません。アプリにはどの経路で応答すべきですか？
要求と応答の経路には Model Serving endpoint を使い、永続的なイベント予測にはストリーミングクエリを維持します。エンドポイントのペイロード署名、ヘルス、レイテンシを個別に検証します。顧客要求ごとに Spark ジョブを開始しないでください。
:::

:::warning よくある落とし穴
- **オンライン要求ごとにSpark Jobを起動する。** 同期判断には要求、応答Serving Endpointを使います。
- **`foreachBatch`は既定でExactly-onceと思う。** アプリケーションがSinkを冪等化しない限り、At-least-once書込みです。
- **進捗を考慮せずCheckpointを移動する。** 変更で再起動やBatch IDの挙動が変わる場合があります。
- **各Micro-batchをDriverにCollectする。** スコアリングと書込みを分散したまま処理します。
- **モデルが遅延イベントや重複を解決すると考える。** Streaming Pipeline側にポリシーを定義します。
- **EndpointエラーとModel Driftを混同する。** Serving健全性と予測品質を各自のシグナルで診断します。
:::

:::exam-lens 試験での着眼点
- Batch、Streaming、リアルタイム要求、応答スコアリングを区別します。
- 入力契約を守ってfit済みモデルPipelineを使います。
- `foreachBatch`の再試行と冪等性要件を認識します。
- Checkpointと出力責任をStreaming Pipeline内に配置します。
- モデル品質とQuery、Endpoint健全性を別々に監視します。
:::

## まとめ

- Streaming Inferenceは永続Queryで新着行を処理し、同期要求には使いません。
- Serving Endpointはアプリケーション呼び出し側へ直接予測を返します。
- `foreachBatch`はMicro-batch DataFrameとBatch IDを提供し、書込みはAt-least-onceです。
- 再試行安全な出力には冪等性、安定したCheckpoint、明示的重複ポリシーが必要です。
- 各スコアリング経路のモデルバージョン、Schema、出力、健全性シグナルを明確にします。
