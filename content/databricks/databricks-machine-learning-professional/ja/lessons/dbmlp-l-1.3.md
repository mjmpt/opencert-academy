---
id: dbmlp-l-1.3
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.3
lang: ja
title: ハイパーパラメーター探索を分散し試行を追跡する
summary: OptunaまたはRay Tuneを使った並列探索を選び、試行単位の処理と実験追跡を分離して比較可能な記録を残します。
origin: ai-draft
sources:
- url: https://www.databricks.com/learn/certification/machine-learning-professional
  title: Databricks Certified Machine Learning Professional
  checked: '2026-12-19'
  expect:
  - Databricks Certified Machine Learning Professional
- url: https://docs.databricks.com/aws/en/machine-learning/automl-hyperparam-tuning/optuna
  title: Hyperparameter tuning with Optuna
  checked: '2026-12-19'
  expect:
  - Hyperparameter tuning with Optuna
  - Optuna
- url: https://docs.databricks.com/aws/en/machine-learning/automl-hyperparam-tuning
  title: Hyperparameter tuning
  checked: '2026-12-19'
  expect:
  - Hyperparameter tuning
  - Ray Tune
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
融資チームには安定した学習データがありますが、パラメーターの組み合わせを1つずつ試すのに数日かかっています。固定した評価手順でモデルを比較し、利用可能なクラスターリソースを使い、選択した候補をパラメーターと指標まで追跡する必要があります。
:::

## 知っておくべきこと

### ワーカーを増やす前に探索を定義する

ハイパーパラメーター調整では、モデル係数として直接学習されない設定値を探索します。決定木の深さ、正則化の強さ、学習率などが例です。探索目的関数は候補モデルを学習し、定義済みの検証スコアを返します。分散チューナーで複数候補を並行評価できますが、誤解を招くデータ分割、特徴量の漏えい、不適切な指標を修正することはできません。

探索を始める前に評価方法を固定します。すべての候補で同じデータ分割、前処理、指標定義、リソース制限を使います。時間依存データでは時系列順序を保ちます。実際の利用方法に合う場合、グループ観測を分割間で分けます。候補ごとに異なるデータや検証ルールを使うと、公平な比較になりません。

探索空間には有効な構成を定義します。ドメイン知識とEstimatorが受け付ける型に基づいて範囲を設定し、試行予算の多くを無効な組み合わせに費やさないようにします。条件付きの選択肢には、パラメーター間の依存を表現できる探索ライブラリを使います。再実行時に選択過程を再現できるよう、探索空間とデータセットのバージョンを記録します。

### 実行フレームワークを選ぶ

Databricksは現在のハイパーパラメーター調整方法としてOptunaとRay Tuneを文書化しています。OptunaはStudyとTrialのモデルを提供します。統合機能を使えば、MLflow追跡やSpark Executor上の並列Trialを利用できます。Ray TuneはRayの分散実行を基盤とした調整レイヤーです。選択はEstimator、利用可能な計算資源、探索方法、チームの経験によって決めます。試験目標に名前が登場するという理由だけで選ばないでください。

目的関数と探索定義がTrialインターフェースに合う場合、Optunaが適しています。DatabricksのMLflow統合には、MLflow Tracking ServerをOptunaのストレージに使う`MlflowStorage`と、Spark Executorで並列Studyを実行する`MlflowSparkStudy`があります。これらの機能でTrialの調整処理を実験記録につなげられます。統合機能はバージョンに依存するため、対象ランタイムにインストール済みのMLflowとOptunaのバージョンを確認します。

学習関数をRayタスクとして実行でき、Rayの分散スケジューリングが有効なワークロードにはRay Tuneが適します。Rayクラスターと各ワーカー環境で、ライブラリ、データアクセス、リソース宣言に互換性が必要です。Spark DataFrameが自動的にすべてのRayワーカーから利用できるわけではありません。データを利用可能にする方法、コピーか参照か、Trialプロセスが結果を報告する方法を設計します。

| 判断項目 | Spark上のOptuna | Ray Tune |
|---|---|---|
| Trial調整 | Optuna StudyとTrialオブジェクト | Ray Tuneの探索とTrial調整 |
| 分散実行 | MLflow Spark Study統合によるSpark Executor | 構成済みRayクラスターのRay Worker |
| 適した状況 | Optuna方式とSparkベースのTrial実行を使うPython目的関数 | Ray向けに構成済み、またはRayスケジューリング機能を必要とする処理 |
| 主な運用確認 | ランタイム互換性と追跡設定 | Workerリソース、パッケージ、データアクセス |

### 比較に役立つMLflow Runを作る

MLflow ExperimentはRunをまとめます。Runにはパラメーター、指標、タグ、Artifactsを記録できます。調整では、探索全体と個別Trialに記録する内容を決めます。親Runにはデータセット、コードのリビジョン、探索範囲、評価手順を記録します。各Trialにはパラメーター値、検証指標、状態、有用なArtifactsを記録します。この構成にすると、Notebook出力に頼らず候補を並べ替えられます。

最高スコアだけでは十分な根拠になりません。適切な場合は選択候補と近隣の構成、反復結果や交差検証の結果を比較します。検証方法で複数Foldを使う場合、平均性能だけでなくばらつきも追跡します。ごく小さな改善のためにモデルが大幅に大きくなったり、運用費の高い特徴量が必要になったりするなら、採用に値しない可能性があります。

資格情報、生の機微データ、大量の重複データセットをArtifactsとして記録しないでください。ガバナンス対象の入力には参照とバージョンを保存します。数値だけでは意味が分からないため、「Recall最大化」「Loss最小化」のように指標の方向を記録します。入力契約と評価が整った候補だけをモデルとして記録します。

### 並列化は探索のコストと挙動を変える

並列Trialを増やすと経過時間を短縮できる可能性がありますが、計算需要が高まり競合が起きます。メモリやアクセラレーターを奪い合うと、遅くなったり失敗したりします。探索を並列化しても、探索アルゴリズムが各Trialの結果を受け取ってから次を提案するとは限りません。並列実行中のSamplerの挙動が想定する最適化方法と合うか確認します。

Trial予算や時間予算など、明確な停止条件を設定します。失敗したTrialはスコアの低い完了済みTrialと分けて記録します。一時的なインフラ障害による失敗だけを再試行します。決定的に無効な構成を繰り返すとリソースを浪費します。同時実行数を増やす前に、クラスター利用率とTrial時間を確認します。

## 実務での動作

融資チームは、レビュー担当者が処理できるFalse Positive件数の上限を守りながら、二値分類器のRecall目標を最適化します。親Experiment記録には、データスナップショットIDと分割方式を記録します。各Trialには同じ学習行と検証行を渡し、選択した指標を返させます。次の例はMLflow Runの一般的な境界を示します。具体的なOptuna統合クラスはDatabricks Runtimeとインストール済みMLflowのバージョンに依存します。

```python
import mlflow

mlflow.set_experiment("/Shared/lending-model-search")

with mlflow.start_run(run_name="search-2026-12-19"):
    mlflow.log_param("data_snapshot", "claims-2026-12-18")
    mlflow.log_param("split", "time-based holdout")
    mlflow.log_param("objective", "maximize validation recall")
    # Run the configured Optuna study or Ray Tune job here.
    # Log each candidate's parameters and metrics to its own trial record.
```

スケールアウト前に、チームはローカルで数Trialを実行し、パラメーター型、目的関数の動作、指標の方向を検証します。その後、小規模な並列バッチを実行し、想定したパラメーターで各TrialがExperimentに記録されることを確認します。タスクが失敗した場合、DriverとWorkerのログを比較します。ワークフローが安定したら同時実行数を段階的に増やし、クラスター利用率と総コストを監視します。

探索後は、別の選択ステップで合意済みの規則を適用します。最低RecallとFalse Positive上限を要求し、適格候補を副次指標で順位付けする方法があります。選択した候補は承認済みの開発手順で再学習し、ハイパーパラメーター選択に使っていないデータで評価します。証拠がリリースポリシーを満たした場合だけ昇格します。これにより、調整スコアが自動デプロイ判断になるのを防ぎます。

:::predict 融資検索では、大半の試行が同じ時系列分割とデータスナップショットを使っていますが、スコアが最も高い試行だけは後のスナップショットを使いました。リリース目標は最低再現率と偽陽性上限です。この試行を順位の先頭にできますか？
いいえ。比較対象外として明示するか、共通のスナップショットと分割で再実行してから順位を付けます。合意済みの再現率と偽陽性制約を適用し、適格候補の中で二次指標を使います。選定モデルはパラメーター調整に使っていないデータで検証します。
:::

:::warning よくある落とし穴
- **検証手順を定義せずに探索する。** 候補のスコアを比較できるよう、最初に分割と指標を固定します。
- **指標の最大化、最小化を間違える。** 目的の向きを明記し、既知の出力でテストします。
- **並列数を増やせば常に速くなると思う。** リソース競合とスケジューラーの負荷を確認します。
- **Trialのパラメーターを区別せず1つのRunに混在させる。** Trial単位の記録を保ち、候補を比較できるようにします。
- **ランタイム互換性を無視する。** 選択した統合がDatabricks Runtimeとライブラリの各バージョンで動くか確認します。
- **調整で最高スコアの候補を自動昇格する。** 適格条件と別途の最終評価を適用します。
:::

:::exam-lens 試験での着眼点
- Spark上のOptuna Study実行とRay WorkerでのRay Tune実行を区別します。
- DatabricksのOptuna統合における`MlflowStorage`と`MlflowSparkStudy`の役割を特定します。
- 目的関数、分割、指標をTrial間で固定する理由を説明します。
- 探索全体と各Trialに記録する情報を判断します。
- 探索拡張時のリソース競合、失敗Trial、再現性を考慮します。
:::

## まとめ

- 分散調整は候補を並行評価しますが、適切な実験設計が前提です。
- OptunaとRay Tuneでは調整と実行の方式が異なります。
- パラメーター、指標、Artifacts、データ参照を適切に記録すると、MLflowで探索を検査できます。
- 並列Trialは追加リソースを消費し、探索速度や候補提案の挙動を変える可能性があります。
- 候補選定では明示的な制約と最終評価を適用します。
