---
id: pca-l-1.3d
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.3]
lang: ja
title: "AI、ML、データ処理のソリューションを設計する"
summary: "Google CloudのAIとデータ処理の選択肢を選ぶ方法を説明します。Geminiモデル、Gemini Enterprise Agent Platform、Model Garden、GPUとTPUを備えたAI Hypercomputer、そしてPub/Sub、Dataflow、BigQuery、Dataproc型のSparkによるデータ処理を扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/generative-ai/docs/model-garden/explore-models
    title: "Model Garden overview (Google Cloud)"
    checked: 2026-11-24
    expect: ["model garden"]
  - url: https://cloud.google.com/ai-hypercomputer/docs
    title: "AI Hypercomputer documentation"
    checked: 2026-11-24
    expect: ["ai hypercomputer"]
  - url: https://cloud.google.com/tpu/docs/intro-to-tpu
    title: "Introduction to Cloud TPU"
    checked: 2026-11-24
    expect: ["tpu"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview"
    checked: 2026-11-24
    expect: ["dataflow"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview"
    checked: 2026-11-24
    expect: ["bigquery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 小売クリックストリームを分析とML予測へ流し込む
出版社が、3つのAI機能を求めています。1つ目は、バックカタログから顧客の質問に答えるチャットアシスタントです。2つ目は、2,000万件のアーカイブ記事への自動タグ付けです。3つ目は、読者向けのおすすめエンジンです。さらに、読書行動のリアルタイム分析も求めています。データチームは小規模で、CFOはGPUの請求額を心配しています。アーキテクトは、基盤モデルを使うか、独自のモデルを学習させるか、そしてそれらにデータを供給するデータ処理サービスを選ばなければなりません。
:::

## 疎結合なAI、ML、データ処理パイプラインを設計する

### AIの判断のはしご

要件を満たす中で、最もカスタムの度合いが低い選択肢から始めます。

1. **事前構築済みのAPI**（ビジョン、音声、翻訳、ドキュメント処理）: ML の専門知識は不要です。
2. **基盤モデル**（Geminiなど）: プロンプトを通じて使い、会社のデータによる**グラウンディング**（検索拡張生成）と、場合によっては軽量なチューニングを組み合わせます。
3. **Model Gardenのオープンモデルやサードパーティのモデル**: マネージドのインフラにデプロイし、場合によってはチューニングします。
4. **独自のモデルのカスタム学習**: 問題が特殊で、データとスキルがある場合です。

はしごを下に降りるほど、コスト、時間、専門知識が増えます。試験のシナリオは、通常、要件を満たす最も単純な選択肢に報いる作りになっています。

### Gemini Enterprise Agent PlatformとModel Garden

GoogleのマネージドなAIプラットフォーム（Gemini Enterprise Agent Platformは、以前Vertex AIとして文書化されていたものを基にしています）は、Geminiモデルへのアクセス、エージェントを構築するツール、評価、チューニング、パイプライン、モデルの提供を提供します。**Model Garden**は、Google、パートナー、オープンモデルのカタログで、デプロイしたり試したりできます。エージェントを構築するツールは、モデルを会社のデータやツール（API、検索）と組み合わせ、利用者の代わりに動くアシスタントを作ります。責任あるAIの管理策と**Model Armor**（プロンプトと応答の審査）が、デプロイしたモデルを保護します。

### AI Hypercomputer、GPU、TPU

**AI Hypercomputer**は、大規模なモデルの学習と提供のための、アクセラレータ（GPUとTPU）、ネットワーキング、ストレージ、ソフトウェアを統合したGoogleのシステムです。**Cloud TPU**は、機械学習のためのGoogleの独自アクセラレータで、大規模な学習と推論のワークロードに適しています。GPUは、幅広いフレームワークに適しています。利用モデル（オンデマンド、Spot、確約、予約済みキャパシティ）によって、価格は大きく変わります。大規模な学習の実行には、事前のキャパシティ計画が必要です。

### データ処理

| 必要なもの | サービス |
|---|---|
| 大量のイベントの取り込み、生産側と消費側の切り離し | Pub/Sub |
| 自動スケールするストリーミングとバッチの変換（Apache Beam） | Dataflow |
| SQLによる分析、BI、データベース内のML | BigQuery（BigQuery MLを含む） |
| 既存のSparkまたはHadoopのジョブ | Managed Service for Apache Spark（旧Dataproc） |
| データベースからの変更データキャプチャ | Datastream |
| データパイプラインのオーケストレーション | Cloud Composer（Apache Airflow）またはWorkflows |

### 公開前のAIソリューションの評価

AI機能にも、ほかの機能と同じく受け入れテストが必要ですが、テストの見た目は異なります。

- **品質**: 期待される回答付きの、実際の質問やドキュメントの評価セットを作ります。プロンプトやモデルを変更するたびに、変更の前後で正確さ、関連性、グラウンディングの度合いを測定します。
- **安全性**: 有害な入力、話題から外れた入力、プロンプトインジェクションの入力をテストし、Model Armorとコンテンツフィルタがそれらをブロックすることを確認します。
- **プライバシー**: Sensitive Data Protectionを使って個人情報や機密情報を見つけてマスクし、本来送ってはいけない場所に送られていないことを確認します。
- **コスト**: リクエストごとのトークンまたはコンピュートを測定し、想定される量を掛けます。予算とアラートを設定します。
- **レイテンシ**: 現実的な負荷の下で、検索を含むエンドツーエンドの応答時間を測定します。

影響の大きい出力には、人間によるレビューの工程を残してください。たとえば、公開されるタグや、規制のある分野で顧客に見える回答などです。各出力で使われたモデルとプロンプトのバージョンを記録し、後で問題が起きたときに追跡して修正できるようにします。

```oca-walkthrough
{
  "id": "pca-l-1-3d-data-pipeline",
  "mode": "flow",
  "platform": "Google Cloud データ & AI",
  "title": "イベント駆動型ストリーミング分析パイプライン",
  "caption": "疎結合な取り込み、変換、保管、配信で連鎖障害を防ぎます。",
  "trademark": "Google Cloud Professional Cloud Architect 試験ガイドに基づく構成図解です。Google Cloud、BigQuery、GKE、Cloud Run、Pub/Sub、Dataflow、Cloud Interconnect は Google LLC の商標です。OpenCert Academy は Google LLC と提携していません。",
  "nodes": [
    {
      "id": "pub",
      "label": "Pub/Sub",
      "sub": "永続取り込み"
    },
    {
      "id": "df",
      "label": "Dataflow",
      "sub": "Beam変換"
    },
    {
      "id": "bq",
      "label": "BigQuery",
      "sub": "SQL DWH"
    },
    {
      "id": "serve",
      "label": "BI / ML 配信",
      "sub": "可視化・API"
    }
  ],
  "steps": [
    {
      "label": "1. Pub/Subでイベント緩衝",
      "note": "トラフィック急増を少なくとも1回配信で永続吸収します。",
      "activeNodes": [
        "pub"
      ]
    },
    {
      "label": "2. Dataflowで変換",
      "note": "Apache Beamジョブが検証・付与・ウィンドウ集計を行います。",
      "activeNodes": [
        "df"
      ]
    },
    {
      "label": "3. BigQueryへ格納",
      "note": "パーティションと列単位セキュリティで高速SQL分析を支えます。",
      "activeNodes": [
        "bq"
      ]
    },
    {
      "label": "4. 分析・モデル配信",
      "note": "統制されたデータセットをダッシュボードやMLへ提供します。",
      "activeNodes": [
        "serve"
      ]
    }
  ]
}
```

## Connect ingestion, transformation, warehousing, and serving

The architect's recommendations:

1. **Customer chat assistant**: a Gemini model with **grounding** on the back catalog stored in Cloud Storage and indexed for search, built as an agent on Gemini Enterprise Agent Platform. No custom training. Model Armor screens prompts and responses, and answers cite the source article.
2. **Article tagging**: a batch job that sends article text to a Gemini model with a structured prompt and a fixed tag taxonomy, run as Cloud Run jobs in parallel. A sample of 1,000 articles is reviewed by editors before the full run. Cost is estimated per million tokens before approval.
3. **Recommendations**: start with **BigQuery ML** matrix factorization on reading history, because the data is already in BigQuery and the team knows SQL. Move to a custom model on GPUs only if results are not good enough.
4. **Reading analytics**: the app publishes reading events to Pub/Sub; Dataflow streams them into BigQuery partitioned tables; dashboards query BigQuery.

A BigQuery ML model, trained where the data lives:

```sql
CREATE OR REPLACE MODEL `pub.reco_mf`
OPTIONS (model_type = 'matrix_factorization',
         user_col = 'reader_id', item_col = 'article_id',
         rating_col = 'engagement_score', feedback_type = 'implicit') AS
SELECT reader_id, article_id, engagement_score
FROM `pub.reading_events_agg`
WHERE event_date >= DATE_SUB(CURRENT_DATE(), INTERVAL 180 DAY);
```

最初の段階では、GPUの支出はほぼゼロのままです。これはCFOの懸念に応えるものです。

Cloud Storageの生データ領域とBigQueryの整形済みデータセットを分離し、取り込み時にスキーマ検証を実施してください。

:::predict ストリーミングイベントを取り込みウィンドウ変換してSQL分析へ格納する組み合わせはどれですか。
Pub/Subが永続取り込み、Dataflow（Apache Beam）がストリーム変換、BigQueryがSQL分析を担います。
:::

:::warning 高スループットなストリーム処理にVM上のcronスクリプトを使わない
- **グラウンディングを使った基盤モデルで足りるのに、独自のモデルを学習させること。** 数か月かかり、専門家のスキルも必要になります。
- **グラウンディングなしの生成AI。** 回答は誤っていたり、でっち上げだったりすることがあります。回答を自分のデータに基づかせ、出典を示してください。
- **AIアプリに安全管理策がないこと。** リリースの前に、Model Armor、データ保護、評価を使ってください。
- **単純なモデルを学習させるためにデータをBigQueryの外へ出すこと。** BigQuery MLは、データのある場所で学習します。
- **アクセラレータのキャパシティを計画しないこと。** 大規模なGPUやTPUの需要には、予約や計画が必要です。
- **単純なSQLの変換にSparkクラスタを使うこと。** BigQueryやDataflowの方が、運用の手間が少ないです。
- **リリース後にモデルの振る舞いの責任者がいないこと。** プロンプト、モデル、データは時間とともに変わり、回答は徐々にずれていきます。責任者を決め、変更のたびに評価セットを再実行し、利用者のフィードバックを監視してください。
- **利用規約と設定を確認せずに、機密データをモデルへ送ること。** 使用しているAIサービスのデータの扱い、リージョン、ログの設定を確認し、まず機密フィールドをマスクしてください。
:::

:::exam-lens Google Cloudマネージドサービスでデータパイプライン全体を追う
- 事前構築済みのAPI、グラウンディングを伴う基盤モデル、Model Gardenのモデル、カスタム学習の中から選ぶ。
- Gemini Enterprise Agent Platform、Model Garden、Model Armor、AI Hypercomputerの役割を知る。
- MLのワークロードに対して、GPUまたはTPUと利用モデルを選ぶ。
- データ処理サービスを選ぶ。Pub/Sub、Dataflow、BigQuery、マネージドSpark、Datastream、Composer。

主なポイント:

- 要件を満たす、最もカスタムの度合いが低いAIの選択肢を優先する。
- グラウンディングを伴うGeminiモデルは、アシスタントとエージェントを動かす。Model Gardenはより多くのモデルを提供する。
- AI Hypercomputer、GPU、TPUは、大規模な学習と推論を担い、キャパシティは計画して確保する。
- Pub/Sub、Dataflow、BigQueryは、一般的なストリーミング分析の経路を形づくる。
- すべてのAI設計に、安全管理策とコストの見積もりを加える。
- AIのリリースの前には、固定のテストセットで、品質、安全性、プライバシー、コスト、レイテンシを評価する。
:::
