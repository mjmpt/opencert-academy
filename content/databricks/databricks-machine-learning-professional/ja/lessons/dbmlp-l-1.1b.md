---
id: dbmlp-l-1.1b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.1
lang: ja
title: Spark MLパイプラインを検証し比較する
summary: Holdoutデータで候補を評価し、業務上の誤りコストを反映する指標を選び、パイプライン選定の証拠を保持します。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/train-model/distributed-training/distributed-ml-for-spark-connect
  title: Train Spark ML models on Databricks Connect with pyspark.ml.connect
  checked: '2026-12-19'
  expect:
  - Evaluator
  - CrossValidator
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
  title: MLOps workflows on Databricks
  checked: '2026-12-19'
  expect:
  - held-out data
  - evaluation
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
地域保険会社には保険金請求分類器の候補が2つあります。1つ目はAccuracyが高いものの、高額請求を見逃します。2つ目はより多くの請求を検出しますが、手動レビューへ回す件数が多すぎます。どちらのモデルのfitにも使っていないデータで比較し、候補をステージングへ進める理由を記録する必要があります。
:::

## 知っておくべきこと

### 学習と評価を分離する

EstimatorはDataFrameからパラメーターを学習します。Evaluatorはラベルまたは目標列に対する予測を測定します。これらを別の操作として扱います。最終指標を報告するデータで前処理やモデルをfitすると、未観測例への汎化性能を測れません。結果が将来性能より良く見える可能性があります。

学習部分だけから学習するEstimatorでPipelineを構築します。fit前にデータを分割します。学習部分でPipelineをfitし、Holdout部分をfit済み`PipelineModel`で変換します。その変換結果を評価します。これにより、学習済みカテゴリ対応、補完値、モデル係数がHoldoutのfitに混入しません。

分割方法は予測時の運用に合わせます。行が独立し同じ母集団から抽出される場合はランダム分割が妥当なことがあります。同じ人、端末、口座が両側に登場すると情報漏えいする可能性があります。その場合、関連レコードを同一側に保持します。予測や未来の結果を扱うなら、過去期間を学習に、後続期間を評価に使います。評価セットは本番母集団と判断期間を近似する必要があります。

### 判断に合った指標を選ぶ

指標はNotebook上の装飾値ではなく業務判断の一部です。Accuracyは正解数を数えますが、陽性例がまれならRecallの低さが隠れます。Precisionは陽性予測のうち真の陽性の割合です。Recallは実際の陽性のうち検出できた割合です。見逃しが誤警告レビューより非常に高コストなら、False Negative率やコスト加重指標が役立ちます。

Ranking指標はしきい値を横断して順序を比較しますが、業務用の運用しきい値は選びません。Endpointが確率を返す場合、下流の判断ではエラーコスト、担当者の処理能力、ポリシー、顧客影響に基づくしきい値が必要です。レビュー担当者が判断を再現できるよう、指標とともにしきい値と検証方法を記録します。

予測、ラベル型に合ったSpark ML Evaluatorを使います。Spark Connect ML Moduleは回帰、二値分類、多クラス分類向けEvaluatorを含みます。サンプルコードにあるというだけで選ばないでください。`labelCol`、`predictionCol`、Ranking指標で必要な確率またはRaw Prediction列を確認します。

### 制御された比較にCross-validationを使う

Cross-validationは複数Foldでパラメーター設定を評価します。`CrossValidator`は各Param MapとFoldでEstimator Pipelineをfitし、結果を評価して指定Evaluatorに基づく最良モデルを選びます。反復fitのコストを支えるデータ量があり、単一Splitでは比較が不安定な場合に有用です。

Cross-validationでは情報漏えいを修復できません。レコードが依存しているならFold分割でも時間またはグループを守ります。各学習Foldだけで変換を学習するため、前処理EstimatorはPipeline内に置きます。Cross-validation前に全データからカテゴリIndexやスケーリング値を計算すると、検証Foldの情報が学習Foldに影響します。

分散探索には多くのコンピュートを使う場合があります。現実的なモデリング上の問いに関係するGridに限定します。基準を作り、影響の大きい少数パラメーターを変え、候補ごとに構成と指標を記録します。大きな直積Gridは作業量を急増させます。根拠のない大量探索より、文書化した少数候補の方が説明、再現しやすくなります。

### 証拠を保存して候補を選ぶ

学習Runにはパラメーター、指標、関連ArtifactsをMLflowに記録します。Splitまたは期間、特徴量バージョン、Evaluator、しきい値、モデルArtifactを含めます。データ期間やパラメーターのない指標は解釈が困難です。グラフ、混同行列、検証レポートを後続レビュー用Artifactにできます。

可能なら同一Holdout観測値で新候補と現行本番モデルを比較します。指標差に意味があるには、母集団、ラベル、評価方法が揃っている必要があります。請求種別、チャネル、地域などユースケースに関係するSliceを調べます。全体スコアが良くても重要グループの失敗を隠す場合があります。候補結果を見た後で基準を動かさないよう、受入条件を事前に定めます。

| 評価方法 | 適した状況 | 主な注意点 |
|---|---|---|
| 単一Holdout | 代表データで素早く比較 | 結果が単一Splitに依存する場合がある |
| 時系列Holdout | 将来観測が予測対象 | 正しいCutoffを使い未来特徴量を除外 |
| Group-aware Split | 同一Entityの行が関連 | Entityごと同じ側に置く |
| Cross-validation | 複数Foldで比較の安定性を向上 | Fold、パラメーターに応じfitコスト増加 |

## 実務での動作

保険金チームは直近1か月を時系列Holdoutとして先に確保します。それ以前の請求で候補Pipelineをfitし、各候補で同じHoldout行を変換します。RecallとPrecisionを評価し、False Positive数をレビュー担当者の週間処理能力と照合します。以下はfit、変換、評価を分ける要点を示します。具体的なラベル、予測列名はPipelineにより異なります。

```python
from pyspark.ml.evaluation import BinaryClassificationEvaluator
from pyspark.ml.tuning import CrossValidator, ParamGridBuilder

train = claims.where("claim_month < '2026-10'")
holdout = claims.where("claim_month >= '2026-10'")

pipeline = build_claim_pipeline()
fitted = pipeline.fit(train)
predictions = fitted.transform(holdout)

evaluator = BinaryClassificationEvaluator(
    labelCol="label",
    rawPredictionCol="rawPrediction",
    metricName="areaUnderPR",
)
score = evaluator.evaluate(predictions)
```

パラメーター比較にはPipelineとEvaluatorを指定して`CrossValidator`を使えます。Gridは小さくし、Foldで時系列境界を維持します。後の請求を学習に使うと過去を予測できるように見えてしまうため、通常のランダムFold割り当ては不適切です。また、カテゴリ対応をPipeline外でfitすると検証レコードを見てしまうので避けます。

評価後、RunにモデルArtifact、パラメーター、指標、Cutoff日付、Slice結果を保存します。集約スコアが高いだけで候補を昇格しません。レビュー担当者は必須Recall、False Positive件数、重要な請求Sliceを確認します。合意条件に不合格なら、別指標が改善していてもステージングへ進めません。

:::predict 同じ時系列ホールドアウトで、候補 A は精度が高い一方、高コストの請求を多く見逃します。候補 B は再現率が高いものの、手動レビューの処理能力を超えます。どの証拠でステージング候補を決めるべきですか？
同じホールドアウトで、重要な請求スライスも含めて、合意済みの再現率要件と偽陽性上限を比較します。運用上の制約を満たす候補だけを選びます。精度だけでは、見逃しのコストとレビュー処理能力の問題は解決できません。しきい値と検証根拠を記録します。
:::

```oca-lab
{
  "id": "dbmlp-1-1b-holdout-branch",
  "type": "branch",
  "title": "ステージング用の請求モデルを選ぶ",
  "start": "candidate",
  "nodes": {
    "candidate": {
      "prompt": "同じ時系列ホールドアウトで、候補 A は精度が高い一方、高コストの請求を多く見逃します。候補 B はより多くの請求を検出しますが、手動レビュー件数も増えます。レビュー担当者は何を比較すべきですか？",
      "choices": [
        {
          "label": "共通ホールドアウトで、再現率、偽陽性件数、重要な請求スライスを合意済み制約に照らして比較する。",
          "verdict": "best",
          "outcome": "実際の運用判断に基づいて候補を評価できます。",
          "explain": "両方の候補で同じ時系列観測を使っています。二次指標で順位を付ける前に、合意済みの再現率とレビュー処理能力の上限で適格性を判断します。",
          "next": "threshold"
        },
        {
          "label": "精度が最も高い集計スコアを理由に候補 A を選ぶ。",
          "verdict": "avoid",
          "outcome": "高コストの見逃しと運用レビュー処理能力が判断から抜けています。",
          "explain": "精度だけでは、まれで高コストの請求に対する再現率の低さが隠れる場合があります。チームの判断にはレビュー件数も含まれるため、単一の集計指標だけではステージングを決められません。"
        }
      ]
    },
    "threshold": {
      "prompt": "候補 B は最低再現率を満たしますが、現在のカットオフではレビュー上限をわずかに超えます。根拠に沿う次の手順は何ですか？",
      "choices": [
        {
          "label": "再現率が高いので候補を昇格し、超過分のレビューは運用チームに任せる。",
          "verdict": "avoid",
          "outcome": "合意済みのレビュー処理能力条件を迂回しています。",
          "explain": "リリースルールにはレビュー件数の上限があります。再現率が高くても、その要件はなくならず、文書化されていない運用変更も正当化されません。"
        },
        {
          "label": "検証データで運用しきい値を評価し、レビュー上限と照合したうえで、しきい値と証拠を候補とともに保持する。",
          "verdict": "best",
          "outcome": "ステージング判断に、文書化されたしきい値と制約の確認が含まれます。",
          "explain": "ランキングスコアだけでは運用カットオフは決まりません。選定後にホールドアウトを変更せず、誤りのコストとレビュー処理能力に対してカットオフをテストします。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **分割前に前処理をfitする。** 学習済み変換は学習行だけでfitします。
- **希少イベントでクラス指標を確認せずAccuracyを使う。** Precision、Recall、各誤りコストを比較します。
- **関連レコードまたは時間順レコードを無作為分割する。** 本番予測に合うGroup-awareまたは時系列検証を使います。
- **Ranking指標をデプロイしきい値とみなす。** 運用しきい値を別途選び記録します。
- **異なる母集団で候補を比較する。** 可能な限り同じHoldout行、ラベル、Evaluatorを使います。
- **仮説なしに巨大Gridを探索する。** Gridを絞り各設定の根拠を記録します。
:::

:::exam-lens 試験での着眼点
- モデルfitを変換、評価から分離します。
- Entity依存性と本番時間範囲に合うSplitを選びます。
- タスクと出力列に適したSpark Evaluatorを使います。
- Cross-validationのコストと情報漏えいリスクを認識します。
- 揃ったHoldout証拠と関連Sliceで候補を本番モデルと比較します。
:::

## まとめ

- 学習データでEstimatorをfitし、fit済みPipelineでHoldoutを変換します。
- False PositiveとFalse Negativeの影響に基づく指標を選びます。
- ランダム行では情報漏えいする場合、Group-awareまたは時系列Splitを使います。
- Cross-validationはfitを繰り返すため、コストとFold設計が重要です。
- 候補比較を説明、再現できるだけの文脈をMLflowに記録します。
- 事前定義された品質条件を満たす候補だけ昇格します。
