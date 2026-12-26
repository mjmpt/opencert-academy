---
id: dbmlp-l-1.5b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.5
lang: ja
title: モデルレビューに役立つExperiment記録を作る
summary: Nested Run、独自指標、Parameter、Artifact、モデルLineageを整理し、候補を比較、再現できるようにします。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow/runs
  title: View training results with MLflow runs
  checked: '2026-12-19'
  expect:
  - MLflow run
  - parameters and metrics
- url: https://docs.databricks.com/aws/en/mlflow/tracking
  title: MLflow tracking
  checked: '2026-12-19'
  expect:
  - parameters, metrics, tags, and artifacts
  - tracking server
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
消費者融資チームはNotebookで候補モデルを学習し、現行モデルより検証スコアが高いと報告しました。レビュー時に、どの特徴量Snapshot、しきい値、Library構成でそのスコアが出たか誰も特定できません。ArtifactはWorkspace Folderにありますが、学習データやコードに確実に関連付けられていません。MLエンジニアは次の実験を独立レビュー担当者が評価できる記録にする必要があります。
:::

## 知っておくべきこと

### Experimentを関連Runの集合として扱う

MLflow Experimentはプロジェクトや調査に属するRunをまとめます。Runはモデルコードの1回の実行を表し、Parameter、Metric、Tag、Artifact、モデル情報を記録できます。有用なExperiment名はプロジェクトや業務課題を表します。Run名は特徴量除外、調整Trial、最終候補などの実行を区別します。

Experimentに自然な階層がある場合、親RunとNested Child Runを使います。親Runはモデルファミリーを表し、子Runは異なる特徴量期間やTrial構成を表せます。この階層で全体探索と各試行を確認できます。Notebookを共有しているだけの関係ないプロジェクトを同じExperimentに入れないでください。

Parameterは正則化値、最大深度、特徴量セットバージョンなど実行入力を表します。MetricはValidation Recall、Average Precision、定義済み評価のレイテンシーなど測定結果です。候補Run間で指標名と単位を統一します。数値が割合の百分点、ドル、ミリ秒、無次元スコアのどれか、正しく解釈できる文脈を記録します。

TagはモデルParameterや測定Metricではない検索可能な文脈を加えます。コードコミット、データ期間、評価Split、所有グループ、Release候補状態などを記録します。数値比較に必要な値をTagだけに保存しないでください。グラフやQueryに使う数値Metricとして記録します。

### レビュー上の問いに答えるCustom Metricを記録する

組み込みModel Autologgingは一般的なMetricやParameterを記録しますが、判断を左右する業務指標まで取れない場合があります。Custom MetricでFalse Negativeコスト、ポリシー固有Recall、運用制約を定量化できます。定義を明確にし、毎候補で一貫して計算、記録します。独自名称だけでは十分でなく、対象列、母集団、しきい値、改善方向をレビュー担当者が理解できる必要があります。

比較可能な候補Runでは固定DataSetと評価方法を使います。特定SliceのCustom MetricならSliceと件数を記録します。少数例に基づくMetricは1行で大きく変わる場合があります。件数と、必要なら信頼度や不確実性の指標を記録します。Training MetricとValidation Metricに同じ名前を使わないでください。

反復学習ではMetric履歴も重要です。最終値はRun終了時点を示しますが、値の列で発散や過適合を見つけられます。EpochやIterationを表す一貫したStepでMetricを記録します。学習長が異なるRunを比較するとき、最終Step同士が同じ作業量とは限りません。

### レビューArtifactを保存しLineageを残す

Artifactは混同行列、特徴量レポート、評価図、構成書類などRunに関連するファイルです。数値Metricを補完しますが置き換えません。自動レビューで見つかる安定した名前、レイアウトにします。秘密情報、個人情報、本番データセット全体をArtifactとして記録しないでください。データアクセス制御に従い、レビューに必要な情報だけを保持します。

モデルArtifactは標準MLflow形式で記録し、作成Runへ関連付けます。Parameter、Metric、コードからモデルを追跡できます。モデルがFeature Metadataに依存する場合、特徴量LineageとLookup動作を保持する対応Feature Engineeringモデル記録経路を使います。Unity Catalogに登録するとガバナンスされたバージョンとデプロイ状態を提供しますが、Experiment記録の代わりではありません。

Run構成を調査内容に合わせます。1つのRunで複数Feature Windowを比較するなら各出力を区別できる必要があります。通常は各候補設定に専用Runを割り当て、ParameterとMetricを関連付けます。Metricを上書きしたり無関係な実行でRun IDを再利用したりしません。再現可能な記録はNotebookの現行状態ではなく、実行時の不変事実で構成します。

| 記録種別 | 例 | レビュー上の役割 |
|---|---|---|
| Parameter | `max_depth=8` | モデル構成を再現 |
| Metric | `validation_recall=0.84` | 測定結果を比較 |
| Tag | `git_commit=...` | コード、運用文脈を追跡 |
| Artifact | `confusion_matrix.png` | 誤り分布を確認 |
| Model | MLflowモデルArtifact URI | 候補を作成Runに関連付け |

## 実務での動作

融資チームはモデルファミリーごとに親Runを作ります。各Feature Window Trialは独自Parameter、Validation Metric、件数、Artifactを記録します。最終候補は署名と入力例を伴って記録し、合意済み検査に合格した後で登録します。以下は1 RunにMetricとレポートを記録する例です。

```python
import mlflow

with mlflow.start_run(run_name="rolling-window-90d"):
    mlflow.log_params({
        "feature_window_days": 90,
        "threshold": 0.42,
        "model_family": "gradient_boosted_tree",
    })
    mlflow.log_metrics({
        "validation_recall": 0.84,
        "validation_false_positive_rate": 0.07,
        "validation_rows": 25000,
    })
    mlflow.log_artifact("reports/error_by_channel.png")
```

複数TrialのExperimentでは親またはオーケストレーションコードが候補ごとにNested Runを作り、安定したRun名を記録します。レビュー担当者はFeature Windowで絞り、RecallとFalse Positive Rateを比較し、図を調べてModel Artifactを開けます。Notebook変更後も結果が理解できるよう、コードリビジョンと評価期間を記録します。

:::predict 特徴量期間の候補 2 つは `validation_recall=0.84` と報告しましたが、一方の実行は異なる母集団を評価し、サンプル数がありません。公平な比較に不十分なのはどちらの証拠ですか？
評価母集団とサンプル数が一致しない実行は比較可能ではありません。候補を順位付けする前に指標定義、スライス、サンプル数、しきい値、データ期間を確認します。候補ごとに実行を記録し、指標の説明に役立つレポートはアーティファクトとして保存します。
:::

### ケースレビュー: カスタム指標をレビュー可能にする

融資チームは、レビュー担当者が全体の再現率だけでなく偽陰性も理解できるよう、特徴量期間を比較します。一方の候補は `validation_recall`、`validation_false_positive_rate`、`validation_rows` を記録し、もう一方は `score` というカスタム値だけを記録します。式、母集団、しきい値、単位、改善方向を文書化しなければ、2 つ目の数値ではレビューの問いに答えられません。両候補で同じ検証データ、陽性クラス、しきい値を使ったか確認します。

特別なスライスから得た指標なら、スライス定義とサンプル数を実行とともに残します。母集団が小さいと数件の変化で指標が大きく動くため、件数は結果を支えるデータ量の証拠になります。判断が学習過程の挙動に依存する場合は指標履歴を保ち、比較可能な step の意味を使います。混同行列や簡潔なレポートは実行アーティファクトとして保存し、数値記録の唯一の代用にしません。ノートブック変更後でも、レビュー担当者が指標を候補、入力設定、コードリビジョン、評価文脈に追跡できるようにします。明確な実行記録は判断を支えますが、その指標が正しい業務目的だと単独で証明するものではありません。

```oca-lab
{
  "id": "dbmlp-15b-metric-review",
  "type": "branch",
  "title": "指標の証拠で候補を比較する",
  "start": "compare",
  "nodes": {
    "compare": {
      "prompt": "2 つの候補実行はどちらも `validation_recall=0.84` と報告します。実行 A はさらに `validation_false_positive_rate=0.07` と `validation_rows=25000` を記録していますが、実行 B は異なる母集団を使い、サンプル数がありません。レビュー担当者はまず何をすべきですか？",
      "choices": [
        {
          "label": "指標名が一致するので、2 つの再現率を比較する。",
          "verdict": "avoid",
          "outcome": "異なる評価母集団を同一のものとして順位付けしてしまいます。",
          "explain": "ラベル名が一致しても、スライス、しきい値、サンプル基準が一致するとは限りません。"
        },
        {
          "label": "順位付けする前に、実行 B の指標定義、母集団、しきい値、行数を確認する。",
          "verdict": "best",
          "outcome": "候補の測定値を比較できるか判断できます。",
          "explain": "指標の文脈とサンプルの裏付けは証拠の一部であり、飾りではありません。",
          "next": "select"
        }
      ]
    },
    "select": {
      "prompt": "両方の候補で同じ検証期間としきい値を使うようになりました。実行 A は再現率が高く、実行 B は偽陽性率が低いです。リリース要件は再現率を優先しますが、偽陽性率の上限は 0.08 です。次のレビュー手順は何ですか？",
      "choices": [
        {
          "label": "各候補が再現率の目標と偽陽性上限の両方を満たすか確認し、選んだ実行に指標レポートを添付して保持する。",
          "verdict": "best",
          "outcome": "選定では指定されたトレードオフを使い、レビュー可能な証拠を候補に付けて残します。",
          "explain": "単一スコアでは制約違反が隠れますが、記録された指標なら両方の条件を確認できます。"
        },
        {
          "label": "再現率だけで実行 A を選び、リリースノートから偽陽性結果を省く。",
          "verdict": "avoid",
          "outcome": "指定された上限に違反する候補を通すおそれがあります。",
          "explain": "リリース要件には 2 つ目の指標も含まれるため、確認して報告する必要があります。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **無関係な候補を1 Runに記録する。** 各候補に固有Runを割り当て、ParameterとMetricを関連付けます。
- **曖昧なCustom Metric名を使う。** 式、母集団、しきい値、単位、改善方向を文書化します。
- **数値結果をTagや文字列だけに保存する。** 比較値はMetricとして記録します。
- **一時Driver Pathだけに図を保存する。** レビュー資料はRun Artifactとして記録します。
- **登録モデルがExperiment全体だと思う。** 作成Runと評価証拠も保持します。
- **Artifactに機微データを記録する。** 承認済みレビュー資料だけをデータ制御に従って保存します。
:::

:::exam-lens 試験での着眼点
- Experiment、親Run、子Runを有意義な調査階層に割り当てます。
- Parameter、Metric、Tag、Artifact、Model Artifactの違いを説明します。
:::

## まとめ

- Experimentは関連Runをまとめ、Nested Runは探索と候補の階層を示します。
- Parameterは実行入力、Metricは測定値、Tagは検索文脈、Artifactは詳細ファイルを記録します。
- Custom Metricは明確な式、母集団、単位、改善方向を持たせます。
- モデルArtifactを作成Runへ関連付け、必要なFeature Lineageを保持します。
- 各候補に固有Runを使い、レビューに必要な証拠を機微情報なしで記録します。
