---
id: dbmlp-l-1.3c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.3
lang: ja
title: 信頼できるExperiment証拠で分散Trialを比較する
summary: 比較可能なTuning Runを記録し、失敗Trialを適切に処理してValidation証拠から候補を選びます。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/automl-hyperparam-tuning/optuna
  title: Distributed hyperparameter tuning with Optuna
  checked: '2026-12-19'
  expect:
  - MLflow
  - Optuna
- url: https://docs.databricks.com/aws/en/machine-learning/ray/ray-mlflow
  title: Ray and MLflow
  checked: '2026-12-19'
  expect:
  - Ray Tune
  - MLflow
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
メディア会社はRanking Modelの分散Hyperparameter探索を行っています。1つのStudyが異常に高いValidation Scoreを報告しましたが、そのTrialは他と異なるData SnapshotとMetric定義を使いました。並列Trialの一部はWorker再起動後に失敗し、別のエンジニアはTrialがResumeしたか再起動したかを判別できません。チームは探索を再現可能にし、有用なTrial証拠を保持し、有効な評価基準を共有する候補だけ比較する必要があります。
:::

## 知っておくべきこと

### 文脈を記録して初めてTrialは有用になる

Hyperparameter Tuningは学習、検証手順に基づいて構成を評価します。文脈なしのMetricではモデルを比較できません。Data Versionまたは期間、Feature Logic、Split定義、Metric、Code Version、Parameter、関連環境を記録します。いずれかが変わればScoreを直接比較できない可能性があります。

MLflow TrackingでRun Parameter、Metric、Artifactを保存します。統合方式によってStudyまたは親Runと個々のChild RunでTrialを表せます。この構成で探索構成をレビューし各候補証拠を確認できます。Study、Data Snapshot、Code Revisionで絞れるようRun名とTagを統一します。

秘密情報や生の機微レコードをArtifactに記録しません。混同行列、Feature重要度要約、評価レポートは有用ですが、個人情報が含まれないか確認します。大きな制限データはガバナンス対象Storageに置き、無制限Artifact Locationへコピーせず適切な権限の参照を記録します。

### 並列探索で変わるのは実行方式であり評価規則ではない

OptunaとRayは複数Trialを並列実行できる分散探索方式を提供します。利用コンピュートがあれば経過時間を短縮できますが、探索や最終モデルの改善を保証しません。探索戦略、Resource上限、Trial時間、再現性は重要です。大規模Study前に目的関数と探索空間を定義します。

Trialは実行ごとに異なる順序で完了する場合があります。過去結果を使って次候補を選ぶ最適化Algorithmでは、同時実行数で探索順が変わることがあります。固定Random Seedで一部挙動を再現しやすくできますが、すべての環境で分散実行が完全決定的になるわけではありません。Study構成を記録しAlgorithmの再現性保証を理解します。

障害にも備えます。無効Parameter、Data Quality、Resource不足、Worker喪失、Code DefectなどでTrialは失敗します。StudyにはErrorとParameterを保持します。明示的に探索統合が定義している場合を除き、失敗を低い数値Metricに黙って置き換えません。失敗Trialはモデル結果でなく診断証拠です。

### 公平な比較から候補を選ぶ

広い探索で最大Metricを選ぶと、候補を多数比較した分Validation Setへ過適合する場合があります。Final Evaluation用の別Test Setを使い、調整に使用しません。合意したPrimary Metricで比較し、Latency、Model Size、安定性、サブグループ挙動など二次要件を調べます。Production制約に違反する最高Validation値が最良モデルとは限りません。

候補が同じData SplitとMetric実装を使ったか確認します。異なるFold方式や行Filterを使ったTrialは直接順位付けから除外するか共通手順で再実行します。分散が重要ならFoldまたはSeedを複数回使い、宣言したProtocolで最終比較します。

Studyから選択Model Versionまで追跡経路を保ちます。選択Runと記録Model Artifact、評価レポート、Registration Recordを関連付けます。最高Validation Scoreと異なる候補を選んだ場合、Latency低下、Calibration改善、サブグループ安定性など証拠で理由を説明します。これでDashboard上のクリックでなくレビュー可能な選定になります。

| Trial結果 | 意味 | 適切な対応 |
|---|---|---|
| 有効Metricで完了 | 候補を学習、評価済み | 共通評価Protocolで比較 |
| 無効Parameterで失敗 | 探索空間に利用不能構成が含まれた | 制約を調べ失敗記録を保持 |
| Infrastructureで失敗 | ComputeまたはWorker問題で中断 | 安全ならRetryしモデルScoreとは扱わない |
| 異なるData Snapshotで完了 | 証拠を直接比較できない | 共通Dataで再実行または別扱いと明記 |
| 最高Validation Score | Tuning Metric上の強い結果 | HoldoutとDeployment制約で評価 |

## 実務での動作

MLエンジニアは名前付き目的関数、Parameter探索空間、Validation Split、Data Snapshot IDを設定します。各TrialはParameter、Metric値、Status、有用Artifactを記録します。親Tracking RecordにStudy名、Code Revision、Package Environment、探索構成を保存します。Worker失敗には無効組み合わせとInfrastructure中断を区別できる情報を残します。

```python
with mlflow.start_run(run_name="ranking-optuna-study") as parent:
    mlflow.log_param("data_snapshot", snapshot_id)
    mlflow.log_param("metric", "ndcg_at_10")
    mlflow.log_param("validation_split", "time-based-v3")
    study.optimize(objective, n_trials=80, n_jobs=4)
    mlflow.log_metric("completed_trials", completed_count)
    mlflow.log_metric("failed_trials", failed_count)
```

この短縮例はStudy文脈を示し、完全な分散Optuna構成ではありません。実際のDatabricks統合には現行文書のOptunaまたはRay方式と対応MLflow Trackingを使います。各Trialが親Runにリンクするか、同時Workerが意図したTracking Storeへ書くかを検証します。

Study完了後、所有者は失敗または比較不能Trialを除外しMetric分布と上位候補を確認します。FinalistはTuningに使っていないHoldout Test Setで一度評価します。業務制約とSlice指標を比較し選定理由を記録します。登録前に最終モデルを正確なRun、Artifactへ関連付けます。

Studyが中断したら、選択統合の文書化済みPersistence、Resume挙動を確認します。追加作業開始前に完了Trial記録を確認します。同じNotebook再実行で同一StudyをResumeすると想定しません。Study ID、Tracking Storage、Worker構成で既存証拠を利用できるか決まります。

:::predict 順位付け探索では、データスナップショットと指標定義が異なる試行で異常に高いスコアが出ました。他の試行は共通の基準を使用し、一部はワーカー再起動後に失敗しました。どの記録を比較でき、失敗試行はどう扱うべきですか？
比較不能な試行を除外するか別表示にしてから、同じスナップショット、分割、指標を共有する候補を比較します。作業を追加する前に、永続化された試行記録と文書化された再開動作を確認します。一時的なインフラ障害だけを再試行し、最終候補は未使用のホールドアウトで評価します。
:::

:::warning よくある落とし穴
- **異なるData SnapshotのScoreを順位付けする。** 共通Split、SnapshotでTrialを比較します。
- **TuningにTest Setを使う。** Finalist評価用に保持します。
- **失敗Trialを低Scoreとみなす。** Statusを保存し実行失敗とモデル品質を分けます。
- **並列実行が決定的と考える。** 構成を記録し探索挙動を理解します。
- **最高Validation Metricだけで選ぶ。** 不確実性、運用制約、サブグループを確認します。
- **Artifactに機微情報を記録する。** ガバナンス参照と権限保護出力を使います。
:::

:::exam-lens 試験での着眼点
- 分散Trialを公平に比較するため記録すべき文脈を特定します。
- MLflowでStudy、Trial証拠を整理する方法を説明します。
- Trial失敗と有効な低性能候補を区別します。
- 同時実行が再現性と探索順に影響することを説明します。
- Holdout評価とProduction制約で最終モデルを選びます。
:::

## まとめ

- Trial MetricにはData、Code、Split、Metric文脈が必要です。
- 分散実行は探索を速めますが結果品質を保証しません。
- 失敗は診断記録として保持し、明確な理由がある場合だけRetryします。
- Final Test Setで調整せず候補を一貫して比較します。
- 選定モデルをTrial証拠へリンクし、選択理由を説明します。
