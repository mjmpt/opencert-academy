---
id: dbmlp-l-1.3b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.3
lang: ja
title: 分散OptunaとRay探索を実行し追跡する
summary: OptunaまたはRay Tuneの実行方式を選び、共有探索状態を用意し、各Trialの測定値を追跡できるようにします。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/automl-hyperparam-tuning/optuna
  title: Hyperparameter tuning with Optuna
  checked: '2026-12-19'
  expect:
  - MlflowStorage
  - MlflowSparkStudy
  - parallel Optuna studies
- url: https://docs.databricks.com/aws/en/machine-learning/ray/ray-mlflow
  title: Integrate MLflow and Ray
  checked: '2026-12-19'
  expect:
  - parent run
  - child runs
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
サブスクリプション会社は季節キャンペーン前に解約モデルを調整する必要があります。各Trialでは単一ノードのscikit-learn Estimatorを学習しますが、探索空間が大きく、逐次実行ではリリース期限に間に合いません。プラットフォームエンジニアは対応する並列探索方式を選び、Worker間で結果を比較可能にする必要があります。
:::

## 知っておくべきこと

### 最適化問題と実行エンジンを分ける

ハイパーパラメーター調整では、異なるパラメーター設定でモデルを繰り返し評価します。目的関数はTrialを受け取り、定義済み探索空間から値を提案し、モデルをfit、評価してスコアを返します。探索アルゴリズムは次の値を選びます。実行エンジンはTrialを逐次または並列で実行するか、どこで処理するか決めます。

この区別でツールを選びやすくなります。DatabricksはOptunaをコンピュート資源間で水平拡張できる選択肢として文書化しています。MLflow統合には、Storage Backendの`MlflowStorage`と、Spark Executorで並列Optuna Studyを実行する`MlflowSparkStudy`があります。Ray TuneはRayを分散コンピュートBackendに使い、全体調整処理がRay Task、Ray Trainなどですでに構成されている場合に有用です。

フレームワークを使っても、非対応Estimator内部のfitが自動的に分散されるわけではありません。Trialが単一マシンのscikit-learnモデルをfitする場合、並列調整で複数Trialを同時実行し、各々が独自モデルを学習できます。Estimator自体が分散する場合は、同時モデルfit数によるクラスター過剰割当てを避ける設計が必要です。Trial並列と学習並列は別のリソース判断です。

### 探索空間と目的関数を慎重に定義する

探索空間には目的改善につながる妥当なパラメーターを設定します。有効な型、範囲、カテゴリ選択を定めます。正則化の強さなど桁違いの範囲を取るパラメーターには対数範囲が適する場合があります。限られたモデル種別やSolverにはカテゴリ選択が適します。選択モデルで無効な組み合わせを避けます。動的探索空間は、先行モデル選択に応じて別パラメーターを提案できます。

目的関数は候補を一貫して評価します。同じ学習、検証ロジック、指標、特徴量セット、前処理を使います。指標比較後に業務しきい値を選ぶ場合、その値も記録します。探索Studyが期待する方向で値を返します。通常、損失は最小化し、品質スコアは最大化します。目的方向が反転すると、処理自体は成功しても最悪候補を選ぶ場合があります。

並列探索では経過時間、コンピュートコスト、適応性にトレードオフがあります。過去Trial結果を次の値選定に使うSamplerがあります。多数Trialを同時起動すると、各判断で得られる完了済みフィードバックが減ります。リリース期限に合わせて並列度を上げつつ、Worker利用率、データ入力コスト、Storage書込みを監視します。最大同時実行数が最良モデルを生むとは限りません。

### Trial状態とExperiment記録を永続化する

分散Workerは共有Study状態にアクセスできる必要があります。`MlflowStorage`はOptuna Storage BackendにMLflow Tracking Serverを使います。`MlflowSparkStudy`はPySpark Executorで並列Studyを開始します。各Workerに別々のローカルDBを使わず、Study記録を1つのサービスで調整できます。意図した実行に対してExperimentとStudy名を安定させ、再試行や新探索は明確に区別します。

RayとMLflowは別の親子Runパターンを使います。Driverで親MLflow Runを開始します。各Ray TaskまたはTune Trialはその親の下にNested Child Runを作成し、パラメーターと指標を記録します。Taskには親Run IDとTracking Serverアクセス用資格情報を渡す必要があります。この引継ぎがなければ、Workerは認証に失敗したり別Experimentに記録したりします。

Trialパラメーター、指標、モデル種別、特徴量バージョン、コードリビジョン、関連データ期間など、結果再現に十分な情報を記録します。有用なグラフ、レポートをArtifactとして保存します。Runに秘密情報や生の大規模データセットを記録しないでください。Experimentは検索可能な記録であり、ソースデータのアクセス制御の代替ではありません。

### 現行Databricksガイダンスに合わせる

Databricksは分散ハイパーパラメーター調整にOptunaとRay Tuneを現行候補として挙げています。HyperoptはUpstreamで保守終了となり、Databricks Runtime ML 16.4 LTS ML以降には含まれません。過去の例はTrial探索概念の説明には使えますが、現行のプラットフォーム推奨としてコピーする前にRuntime、Library対応を確認します。MLlibの自動MLflow追跡も非推奨で、新しいRuntimeでは既定で無効です。使用ライブラリ、Runtimeの明示MLflow Trackingまたは現行Autologgingガイダンスを使います。

| 探索構成 | Trial実行 | 状態と追跡方式 | 主な懸念 |
|---|---|---|---|
| Optuna逐次Study | 一度に目的関数1つ | Optuna Storage、必要ならMLflow | 単純だが広い探索では遅い |
| `MlflowSparkStudy`利用Optuna | Spark Executorで並列Study | `MlflowStorage`とMLflow Experiment | コンピュートとフィードバックに合わせ同時実行を調整 |
| Ray Tune | Ray Tune Task、Trial | 親MLflow Run配下にNested Child Run | 資格情報とRun ContextをTaskに渡す |
| 旧Hyperopt | Runtime次第 | 過去の統合が残る場合あり | ライフサイクルと現行Runtime対応を確認 |

## 実務での動作

Databricks上でscikit-learn候補を使うとき、エンジニアはTrial目的関数を定義し、MLflow BackendのOptuna Storageを使います。並列StudyがSpark Executor上で複数Trialを実行します。例はStudyとMLflowの連携部分を示すため簡略化しています。学習、検証データ準備はモデルと用途に適切に設計する必要があります。

```python
import mlflow
import optuna
from mlflow.optuna.storage import MlflowStorage
from mlflow.pyspark.optuna.study import MlflowSparkStudy

experiment_id = mlflow.get_experiment_by_name("/Shared/churn-tuning").experiment_id
storage = MlflowStorage(experiment_id=experiment_id)

def objective(trial):
    depth = trial.suggest_int("max_depth", 3, 12)
    leaf = trial.suggest_int("min_samples_leaf", 2, 20)
    model = make_model(max_depth=depth, min_samples_leaf=leaf)
    model.fit(train_x, train_y)
    return score_validation(model, validation_x, validation_y)

study = MlflowSparkStudy(study_name="campaign-churn-v2", storage=storage)
study.optimize(objective, n_trials=40, n_jobs=4)
```

チームは意図したMLflow Experimentに値と指標が記録されたか確認し、失敗Trialとリソース使用量を調べます。Ray Tuneを選んだ場合、Driverで親Runを開始し、Run IDを各Taskに渡します。各Taskは子Runを記録し、レビュー担当者が探索全体の下でTrial結果を比較できるようにします。大規模探索前にWorker認証とTrackingアクセスをテストします。

Study完了後、最良Trialを自動デプロイしません。選択候補を本番学習経路で再学習またはパッケージ化し、予約済みHoldoutで評価してモデルバージョンを記録します。探索順位は追加検証候補を選びますが、リリース検証の代わりではありません。

:::predict 単一ノードの scikit-learn 試行 40 件を季節リリース前に完了させる必要があります。選定した Optuna 連携機能は MLflow に記録しますが、ワーカー認証と子実行の追跡は未検証です。安全な次の手順は何ですか？
まず少数の並列バッチを実行し、ワーカー認証と各試行のパラメーター、指標、状態が意図した MLflow experiment に記録されるか確認します。追跡とリソースの動作が正しいと分かってから、並列度を段階的に上げます。未検証の構成で全探索を開始しないでください。
:::

```oca-lab
{
  "id": "dbmlp-1-3b-distributed-search-branch",
  "type": "branch",
  "title": "並列試行探索を検証する",
  "start": "trial",
  "nodes": {
    "trial": {
      "prompt": "キャンペーン探索では単一ノードの scikit-learn 試行を使います。Optuna は 4 試行を並列実行できますが、ワーカー認証と MLflow 追跡は未確認です。エンジニアが最初にすべきことは何ですか？",
      "choices": [
        {
          "label": "実負荷で追跡の問題が見えるよう、40 試行すべてを開始する。",
          "verdict": "avoid",
          "outcome": "追跡または認証の失敗で探索予算全体が無駄になる可能性があります。",
          "explain": "ワーカー構成は未検証です。少数の並列バッチで連携機能とリソース動作を確かめてから、大規模で期限の厳しい探索に進めます。"
        },
        {
          "label": "少数の並列バッチを実行し、ワーカーのアクセスと試行のパラメーター、指標、状態が意図した experiment に記録されることを確認する。",
          "verdict": "best",
          "outcome": "並列度を上げる前に探索経路をテストできます。",
          "explain": "選んだ連携機能では、ワーカーが認証し、比較可能な試行証拠を MLflow に書き込める必要があります。試行数を増やす前に確認します。",
          "next": "failure"
        }
      ]
    },
    "failure": {
      "prompt": "テストバッチで、1 試行はワーカー再起動で失敗し、別の試行は同じ無効なパラメーター組み合わせで再試行しても失敗しました。どちらの失敗を再試行すべきですか？",
      "choices": [
        {
          "label": "連携機能の文書で安全な再試行が定められている場合はワーカー中断を再試行し、決定論的なパラメーター失敗は失敗記録として保持する。",
          "verdict": "best",
          "outcome": "一時的なインフラ障害と無効な構成を区別できます。",
          "explain": "ワーカー中断は一時的な可能性があります。決定論的な無効構成を繰り返しても原因は変わらず、リソースを浪費します。"
        },
        {
          "label": "すべての試行にスコアが付くまで両方を繰り返し再試行する。",
          "verdict": "avoid",
          "outcome": "無効な試行で予算が消費され、探索記録が不明瞭になります。",
          "explain": "スコアの完了を目標にしても、無効なパラメーター組み合わせは有効になりません。失敗試行を分けて記録し、根拠のある一時障害だけを再試行します。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **並列Trial実行と分散モデルfitを混同する。** SparkまたはRayがTrial、モデルfit、または両方を分散するか決めます。
- **同時Trialを増やし過ぎる。** データ準備用容量を確保し、クラスター利用率を上限内に保ちます。
- **Trial間でデータ分割を不一致にする。** 指標比較がノイズを含み解釈しづらくなります。
- **共有Study StorageやWorker資格情報を忘れる。** Workerの調整またはRun記録に失敗します。
- **目的方向を反転させる。** Studyが損失を最小化するかスコアを最大化するか確認します。
- **最上位Trialを最終検証なしで昇格する。** 本番検証Pipelineで候補を評価します。
:::

:::exam-lens 試験での着眼点
- ワークロード、実行モデルに基づいてOptunaまたはRay Tuneを選択します。
- MLflow StorageとSpark Executorによる共有Optuna状態を説明します。
- Ray Task結果を親配下Nested MLflow Child Runで構成します。
- Trial並列とモデル内部の学習並列を区別します。
- 同時実行、指標方向、最終検証が候補品質に影響する理由を特定します。
:::

## まとめ

- Tuning Studyはパラメーター値を探索し、実行BackendがTrialをスケジュールします。
- Optunaは水平スケール、MLflow-backed Storage、Spark Study実行に対応します。
- Ray TuneはDriver作成の親Run配下に各TrialをMLflow Child Runとして記録できます。
- Trial同時実行は実行時間、クラスターコスト、探索へのフィードバック量に影響します。
- 比較可能なTrial設定と指標を記録し、選択候補は別途検証します。
- 旧Hyperoptや自動追跡例を使う前に現行Runtimeガイダンスを確認します。
