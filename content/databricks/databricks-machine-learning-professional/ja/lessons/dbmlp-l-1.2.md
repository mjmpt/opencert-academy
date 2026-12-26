---
id: dbmlp-l-1.2
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.2
lang: ja
title: 行とグループに分散して学習を拡張する
summary: Spark MLまたはpandas Function APIを使った分散学習を選び、グループ別モデルでメモリと偏りを管理します。
origin: ai-draft
sources:
- url: https://www.databricks.com/learn/certification/machine-learning-professional
  title: Databricks Certified Machine Learning Professional
  checked: '2026-12-19'
  expect:
  - Databricks Certified Machine Learning Professional
- url: https://docs.databricks.com/aws/en/pandas/pandas-function-apis
  title: pandas function APIs
  checked: '2026-12-19'
  expect:
  - pandas function APIs
  - Grouped map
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
小売業者は店舗と商品ファミリーごとに需要モデルを学習します。単一のpandasプロセスではメモリが不足し、全体モデルでは地域固有の傾向を捉えられません。データチームは、大きなグループを処理できないワーカーに送らずにグループ処理を並列化する必要があります。
:::

## 知っておくべきこと

### 作業の形に合ったAPIを選ぶ

Spark MLは、Spark DataFrameを処理する変換やEstimator向けに設計されています。全データを1つのPythonプロセスに集めることなく、クラスター全体で大規模データセットを処理できます。アルゴリズムと特徴量契約が問題に合う場合はSpark ML Estimatorを使います。ただし、分散アルゴリズムにもDriver処理、Shuffle、モデル固有の制限があります。すべての段階が線形に拡張すると仮定せず、ジョブ全体を測定します。

pandas Function APIでは、Sparkが周辺処理を分散する間、Python関数でpandasオブジェクトを受け取り返します。モデリングライブラリがpandasまたはNumPy入力を必要とする場合や、エンティティごとに別のEstimatorが必要な場合に有効です。Sparkの実行計画が行をパーティション化、振り分け、ArrowでJVMとPython間のバッチを転送し、関数がローカル計算を行います。これにより多数のローカル学習を分散できます。1つのpandas fitが分散アルゴリズムに変わるわけではありません。

各グループを独立して学習できる場合、grouped mapパターンを使います。`groupBy(...).applyInPandas(...)`関数はグループ単位でpandas DataFrameを受け取り、宣言済みのSparkスキーマに合うpandas DataFrameを返します。店舗別予測、顧客別キャリブレーションモデル、地域別異常しきい値などに使えます。全行から1つの全体モデルを学習する場合には適しません。グループ化すると統計上の問題自体が変わります。

### グループキーをモデリング上の選択として扱う

グループキーは、どの観測値がモデルパラメーターを共有するかを定めます。店舗別モデルは地域固有の傾向を捉えますが、履歴の少ない店舗では不安定になり得ます。商品ファミリー別モデルは例数を増やせますが、店舗ごとの差異をぼかす可能性があります。グループ化を決める前にキーごとの件数分布を確認します。最低サンプル基準、共通のフォールバックモデル、または証拠が十分な場合にだけローカルモデルを使う階層構成を検討します。

後続利用者が予測をエンティティに関連付ける場合、返す行にキーを含めます。宣言する出力スキーマは関数契約の一部です。pandasから返す列名と型はスキーマに一致させます。識別子は識別子として保持し、関数内の分岐によって数値を文字列に変えないようにします。

### Shuffleとメモリのコストを把握する

Grouped mapの実行では、各グループをまとめて処理するために行がShuffleされます。ShuffleにはネットワークとディスクのI/Oが伴います。さらに重要なのは、関数実行時に1グループの全行がメモリに収まる必要があることです。通常のArrowバッチ上限は、`applyInPandas`のグループを安全な独立チャンクに分割しません。平均グループが小さくても、少数の巨大グループでExecutorのメモリエラーが起きる可能性があります。

学習ジョブを開始する前にグループサイズと偏りを調べます。あるエンティティに数百万行ある場合、同じキーで再パーティションしてもそのグループは小さくなりません。引き続き1つのグループ関数呼び出しに渡されます。モデル設計の変更、意味のある独立サブグループへの分割、明示的なモデリング根拠に基づくサンプリングやウィンドウ化、またはグループ内で増分または分散学習できるアルゴリズムの利用などを検討します。巨大グループを黙って切り捨てないでください。

### Python処理を限定し、再現可能に保つ

タスク失敗時に関数が再試行されることがあります。そのため、固定ファイル名で共有パスに書き込む、通知を送るなど、追跡されない副作用は避けます。fit済みパラメーターや予測を行として返すか、別途設計したジョブ段階で永続化します。Estimatorが対応している場合は乱数シードを明示し、ライブラリと設定を記録して再現性を保ちます。

クラスター全体のモデルレジストリークライアントを作ったり、行ごとにリモート実験実行を作成したりしないでください。作業単位はグループまたはモデル学習ジョブであり、個々のレコードではありません。エラーにはエンティティキーと明確な理由を記録します。無効なグループ1つでジョブ全体を失敗させるか、レビュー用に隔離するか、定義済みのフォールバックを使うか決めます。例外を可視化し、対象範囲を保つポリシーが必要です。

| アプローチ | Sparkで分散する作業 | 関数内のメモリ | 適した状況 |
|---|---|---|---|
| Spark ML Estimator | 対応する範囲で行とアルゴリズムステージ | アルゴリズムとパーティション作業による | 大規模DataFrame上の単一モデル |
| `applyInPandas` grouped map | Shuffle後、タスクに割り当てるグループ | 処理中のグループ全体が必要 | 独立したグループモデルが多数ある |
| 単一ノードpandas | 呼び出し側が並列化しない限りなし | 通常、入力全体が1プロセスに存在 | 小規模データまたはローカル試作 |

## 実務での動作

小売業者のデータには`store_id`、`family`、`week`、`units`があります。チームはまずグループサイズを測り、十分な件数がある店舗と商品ファミリーの組み合わせごとに小さなscikit-learn Estimatorをfitします。例では決定的なローカル関数と明示的な出力スキーマを使います。目的変数と予測期間によって異なるため、本番のモデル選択の詳細は省略しています。

```python
from pyspark.sql.types import StructType, StructField, StringType, DoubleType, LongType

output_schema = StructType([
    StructField("store_id", StringType(), False),
    StructField("family", StringType(), False),
    StructField("rows_used", LongType(), False),
    StructField("mean_units", DoubleType(), False),
])

def fit_group(pdf):
    # pandas receives one complete store and family group.
    if len(pdf) < 20:
        return pdf.iloc[0:0][["store_id", "family"]].assign(
            rows_used=[], mean_units=[]
        )
    return pdf.iloc[0:1][["store_id", "family"]].assign(
        rows_used=[len(pdf)], mean_units=[float(pdf["units"].mean())]
    )

group_results = weekly.groupBy("store_id", "family").applyInPandas(
    fit_group, schema=output_schema
)
```

この例では単純なグループ統計を記録し、入力と出力の契約を示しています。実際の予測関数ではEstimatorを選び、将来週の予測方法を定義し、安定したスキーマでモデル出力を返します。fit前にチームはグループ件数の分布を確認し、外れ値を特定します。実行後は、対象グループ数、学習済みモデル数、スキップ数、失敗数を照合します。Sparkの処理が完了しただけで、期待したすべてのグループでモデルが作成されたと決めつけません。

全体モデルを作る場合は、分散特徴量DataFrameを組み立て、対応するSpark ML Estimatorをfitします。代表的なデータを使い、学習時間、指標の品質、スコアリング制約を比較します。Python専用アルゴリズムが必要な場合は、分散実行に対応するか、各ワーカーで学習データを安全に扱えるかを確認します。APIの選択はNotebookで使う言語だけでなく、アルゴリズムの実行方式に従います。

:::predict 店舗と商品ファミリーのグループの大半は 20 行未満ですが、1 グループだけが他よりはるかに大きく、単一の pandas プロセスではメモリ不足になります。グループ化 Python 学習を使う前に、チームは何を確認すべきですか？
グループサイズの分布を測定し、ワーカーメモリの上限を定めます。承認済みデータルールに従って、大きすぎるグループを処理、分割、または除外し、学習済み、スキップ、失敗したグループを照合します。Spark アクションが完了しても、すべてのグループでモデルが作られたとは限りません。
:::

:::warning よくある落とし穴
- **全体モデルにgrouped mapを使う。** グループ化すると別々のローカル入力になります。全体モデルが目的ならデータを1つのまま扱います。
- **Arrowバッチ設定がグループメモリも制限すると考える。** グループ全体がメモリに展開されるため最大サイズを測定します。
- **グループごとの平均行数しか見ない。** パーセンタイルと最大キーを調べ、偏りを確認します。
- **小さなグループを無視する。** 最小データ基準と、可視化されたフォールバックまたは例外処理を定めます。
- **再試行されるタスクコードから副作用を起こす。** 結果を返し、管理された出力段階で永続化します。
- **スキーマと異なる列を返す。** 列名、必要に応じた順序、Null許容性、型を検証します。
:::

:::exam-lens 試験での着眼点
- 分散EstimatorとDataFrameパイプラインが合う場合にSpark MLを選びます。
- Python関数を有界パーティションまたは独立グループで実行できる場合にpandas Function APIを選びます。
- グループ別学習でデータのShuffleが起こり、1グループがメモリに収まる必要がある理由を説明します。
- グループ別学習で偏りとサンプル不足がリスクとなることを特定します。
- 全体の分散モデルと多数の独立ローカルモデルを、実行時間だけでなく統計的な目的でも比較します。
:::

## まとめ

- Spark MLは、対応する変換やモデルアルゴリズムをDataFrame上で分散実行します。
- pandas Function APIは分散Spark計画内でPythonのpandas関数を実行します。
- Grouped `applyInPandas`は独立モデルに有効ですが、グループ全体がワーカーメモリに収まる必要があります。
- グループキーがモデル境界を定めるため、業務と統計の両面で根拠のある設計にします。
- 偏りを測定し、小グループの扱いを定め、学習済み、スキップ、失敗の件数を照合します。
- タスク関数は決定的にし、管理されない外部副作用を避けます。
