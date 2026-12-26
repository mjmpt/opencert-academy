---
id: dbmlp-l-1.2b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.2
lang: ja
title: 分散Python処理にpandas Function APIを選ぶ
summary: mapとgrouped pandas関数を比較し、Arrowバッチとスキーマを管理してSpark Taskごとのローカル処理量を制御します。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/pandas/pandas-function-apis
  title: pandas function APIs
  checked: '2026-12-19'
  expect:
  - Grouped map
  - Map
  - Cogrouped map
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
  title: MLOps workflows on Databricks
  checked: '2026-12-19'
  expect:
  - feature engineering pipelines
  - integration tests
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
物流会社には需要のローリング特徴量を作る独自Python変換があります。パーティションごとに独立して実行できますが、現行Notebookはソーステーブル全体を1つのDriverに集めてpandasへ変換します。新しい地域を追加するとDriverメモリが不足します。MLエンジニアはPythonコードを維持しながら、Sparkで有界作業を分散する必要があります。
:::

## 知っておくべきこと

### pandas Function APIでもデータ計画はSparkが制御する

pandas Function APIは、PySpark DataFrameにpandasオブジェクトを受け取って返すPython関数を適用します。Apache ArrowがSparkとPython間でデータを転送します。Sparkは入力計画を立て、分散します。pandas関数はTaskに割り当てられたローカルバッチまたはグループを実行します。これはSpark DataFrame全体をローカルpandasへ変換し、入力全体を1プロセスに置く方法とは異なります。

計算形状に合うAPIを選びます。Map関数はキーでまとめずにバッチ処理します。Grouped Mapは`groupBy(...).applyInPandas()`でキーごとの全行を受け取ります。Cogrouped Mapは2 DataFrameから一致するグループを整列します。これらの形はデータ依存関係が異なります。各行を独立して正規化するだけなら、Group化による不要なShuffleを避けます。1つのEntity履歴全体から単一ローカルモデルをfitする場合はGrouped関数が適することがありますが、グループ全体がWorkerメモリに収まる必要があります。

### 行、バッチ、グループ処理かを決める

Row-wise Python UDFは、行ごとに値を1つ作るスカラー計算に適します。pandas UDFはArrowでベクトルを処理し、行ごとのPython呼び出し負荷を下げられます。pandas Function APIはpandas DataFrameを受け取り返す関数を扱います。Spark SQL式や組み込みEstimatorで表現できない既存Pythonライブラリやアルゴリズムを使うときに選びます。

実装に慣れているという理由だけでPython関数を使わないでください。Spark SQL組み込み式とSpark ML Stageは実行エンジンによる最適化が可能で、分散も簡潔なことが多いです。Python境界はシリアル化とメモリのコストを増やします。UDF導入前にネイティブ変換で表せるか確認します。Pythonが必要なら関数を決定的にし、実際に読む列だけを入力にします。

API選択で関数が一度に受け取る行数も決まります。Map関数はバッチを受け取り、Grouped Mapはグループ全体を受け取ります。Arrowバッチサイズ設定でグループを安全なチャンクに分割できると思わないでください。Databricks文書によるとGrouped関数の実行前にグループ全行がメモリへロードされます。平均グループが小さくても偏りでOOMが起きます。

### Schemaとシリアル化契約を明示する

Grouped Map関数には出力Schemaが必要です。pandas結果は宣言Field名と型に一致させます。出力Fieldに名前がある場合、その名前の列を返します。名前がない場合でも列順と型はSchemaに合わせます。大半のグループはInteger、1グループだけStringという違いは無害な変化ではありません。Sparkは全Task出力を1 DataFrameにまとめる必要があります。

Executorへ送るClosureにはシリアル化可能オブジェクトだけを含めます。大きなローカルDataFrame、DB接続、開いたファイル、Notebook状態をClosureに取り込みません。必要な小さな不変設定を読み込み、データはDataFrame列として渡します。失敗TaskをSparkが再試行すると関数を複数回実行する場合があります。同一ファイルへの複数Task書込みや行ごとのAPI呼び出しなど、管理しない副作用を避けます。

入力境界付近で検証します。必須列とpandas関数で扱える型を確認します。Null、空グループ、未知カテゴリの挙動を定めます。`groupBy`は入力がないキーの出力行を作りません。下流が全キーの結果を必要とする場合、関数に架空の欠落グループを作らせず、別処理で要件を実現します。

### 分散とローカルメモリを測る

Map関数は各バッチがTask用Workerメモリに収まれば、パーティション間で拡張できます。Grouped関数にはグループ全体が一緒に実体化される厳しい制限があります。グループ別モデルfit前にキー件数、最大グループ、偏りを調べます。同じグループキーで再パーティションして移動させても、1グループを複数モデルfitに分割できません。

グループが大きすぎる場合は意図的に問題設定を変えます。意味のある時間窓で分割する、増分更新対応モデルを使う、分散Estimatorを使う、共有構成要素を持つ階層モデルを定義する方法があります。推定に適したケースではSamplingも可能ですが、学習データを変えるため評価が必要です。Taskに収めるために黙ってレコードを捨てないでください。

| API形式 | Pythonに渡る入力 | 適したロジック | 主なリソース懸念 |
|---|---|---|---|
| Scalar Python UDF | 個別スカラー値 | 行ごとに値1つを出力 | Python呼び出し負荷 |
| pandas UDF | Arrow-backed pandasバッチ | ベクトル化列計算 | バッチメモリ、変換 |
| Map pandas Function API | DataFrameバッチ | 独立パーティション変換 | バッチメモリ、Closure容量 |
| Grouped `applyInPandas` | 1キーグループの全行 | EntityごとのFit、グループ全体変換 | 最大グループがメモリ必須 |
| Cogrouped Map | 2 DataFrameの一致グループ | ペアグループ処理 | Shuffleと両グループサイズ |

## 実務での動作

需要特徴量は入力パーティションごとに独立計算できるため、物流チームはMap関数を選びます。実行前に出力Schemaを設定します。例ではpandas DataFrameバッチを受け取り、範囲の限られた計算を追加して既存列を保持します。実際の特徴量実装ではNullと需要ゼロの扱いを明示します。

```python
from pyspark.sql.types import StructType, StructField, StringType, DoubleType

schema = StructType([
    StructField("region", StringType(), False),
    StructField("sku", StringType(), False),
    StructField("units", DoubleType(), True),
    StructField("units_centered", DoubleType(), True),
])

def center_batch(pdf):
    pdf = pdf.copy()
    mean_units = pdf["units"].mean()
    pdf["units_centered"] = pdf["units"] - mean_units
    return pdf[["region", "sku", "units", "units_centered"]]

features = demand.mapInPandas(center_batch, schema=schema)
```

チームはNull、空入力を含む小さなpandas DataFrameで関数をテストし、その後代表的Sparkデータで統合テストします。変換前後の行数とSchemaを比較します。関数や依存関係を変えたらステージングML Pipelineで統合テストを再実行します。ローカル単体テストは算術を確認できますが、シリアル化失敗やExecutor出力Schema不一致は検出できません。

グループ別モデルfitでは、各グループが有界のときだけGrouped Mapを使います。起動前にグループサイズ分布を確認し、キーと状態の結果レコードを書きます。巨大グループ数個で失敗した場合、Batch上限を上げれば解決すると決めつけず、キーを記録して偏りを調査します。

:::predict ローリング特徴量関数は Spark パーティションごとに独立していますが、ノートブックが需要テーブル全体を driver に収集するため、driver がメモリ不足になります。説明された処理には、どの API 経路が適していますか？
代表的な Spark データで空や null の入力、executor のシリアライズをテストしたうえで、`mapInPandas` のようなパーティション単位の pandas 関数と明示的な出力スキーマを使います。テーブル全体を driver に収集しないでください。グループ化学習はサイズ上限を設けたグループ向けであり、パーティション単位の変換には使いません。
:::

```oca-lab
{
  "id": "dbmlp-1-2b-pandas-api-branch",
  "type": "branch",
  "title": "ローリング特徴量変換を分散する",
  "start": "partition",
  "nodes": {
    "partition": {
      "prompt": "ローリング特徴量関数は Spark パーティションごとに処理できますが、テーブル全体を pandas に収集すると driver メモリを使い果たします。どの実装をテストすべきですか？",
      "choices": [
        {
          "label": "`mapInPandas` と明示的な出力スキーマを使い、null、空データ、代表的な executor バッチをテストする。",
          "verdict": "best",
          "outcome": "契約を確認したパーティションバッチで Python 処理を分散実行します。",
          "explain": "変換はパーティション単位なので、分散 pandas 関数ならテーブル全体を driver に集めずに済みます。スキーマと executor 統合チェックは、ローカルな算術テストでは見えない問題を検出します。",
          "next": "groups"
        },
        {
          "label": "関数が DataFrame 全体を処理できるよう、先に `toPandas()` を呼び出す。",
          "verdict": "avoid",
          "outcome": "元の driver メモリ制限は解消されません。",
          "explain": "ソース全体を 1 プロセスに集めると、失敗条件を再現します。変換自体が正しくても、より大きなテーブルでは driver メモリを超える可能性があります。"
        }
      ]
    },
    "groups": {
      "prompt": "別の学習工程では店舗と商品ファミリーごとに 1 モデルを学習します。グループサイズの幅が大きく、一部はワーカーメモリを超えます。工程を実行する前に何をすべきですか？",
      "choices": [
        {
          "label": "グループサイズを測定し、承認済みの上限または分割戦略を定義してから、学習済み、スキップ、失敗の各グループを照合する。",
          "verdict": "best",
          "outcome": "グループ単位で完了状況を明示的に確認します。",
          "explain": "グループ化学習では、完全なグループがワーカーに渡されます。メモリ要件と出力の網羅性は、パーティション単位の特徴量変換とは別に検証する必要があります。"
        },
        {
          "label": "バッチ上限を上げ、すべてのグループが完了するとみなす。",
          "verdict": "avoid",
          "outcome": "大きすぎるグループやモデル網羅性の不足が隠れる可能性があります。",
          "explain": "上限を上げても、各グループが収まり、想定したすべてのグループでモデルができるとは限りません。分布を調べ、承認済みの扱いを決めてください。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **Sparkテーブル全体をpandasへCollectする。** Sparkに分散させ、Taskバッチにローカル変換を限定します。
- **行独立処理にGrouped Mapを使う。** グループ依存性がなければShuffleと全グループメモリ要件を避けます。
- **`maxRecordsPerBatch`がグループ上限と思う。** Groupedデータを別途測定、管理します。
- **列名や型が不一致の結果を返す。** 宣言Schemaと照合します。
- **大きなオブジェクトを関数Closureへ入れる。** Task入力を明示しシリアル化可能にします。
- **再試行Taskから無防備な外部副作用を実行する。** 書込みを冪等にし、行ごとのリモート呼び出しを避けます。
:::

:::exam-lens 試験での着眼点
- 入力関係に基づきMap、Grouped Map、Cogrouped Mapを選びます。
- Spark Native関数、pandas UDF、pandas Function APIを比較します。
- Arrowで転送効率は改善してもローカルメモリ上限がなくならない理由を説明します。
- グループ偏りと出力Schema宣言要件を特定します。
- 単体とPipeline統合レベルで独自関数を検証します。
:::

## まとめ

- pandas Function APIはSparkの分散を保ち、pandasバッチまたはグループでPythonを実行します。
- 行、バッチ、グループ、ペアグループの処理に合うAPI形式を選びます。
- Grouped関数はグループ全体をメモリに読み、偏りで失敗します。
- 返すDataFrameは宣言Schemaに従います。
- Closureをシリアル化可能にし、関数を決定的にし、Task再試行に安全な副作用にします。
- 関数動作をローカルで、統合動作を代表的Spark Pipelineでテストします。
