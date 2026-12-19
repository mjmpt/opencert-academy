---
id: dbmlp-l-2.4b
exam: databricks-machine-learning-professional
lang: ja
title: 検証証拠で候補昇格を制御する
summary: Drift起点の再学習をモデル選択から分離し、合意基準で候補を比較して安全なRollback経路を保ちます。
---

## シナリオ

仕入先が商品Catalogを変更した後、小売需要モデルの誤差が増えています。Monitor Alertが再学習を起動し、候補を4つ作りました。最も高い学習スコアのモデルは、直近検証期間の性能が低いものでした。ML責任者は候補選択方法と、現行本番Versionを安全に置き換える条件を決める必要があります。

## 知っておくべきこと

### AlertをTriggerとして扱い昇格判断と混同しない

Driftまたは性能Alertは調査対象条件を示します。チームへ通知したり自動再学習を開始したりしますが、新モデルが優れる証明ではありません。Drift SignalはデータPipeline変更、季節シフト、上流Schema障害、Targetとの関係変化などを示します。原因を理解せず再学習すると、問題を再現したり破損データにモデルを適合させたりする場合があります。

再学習Workflowには起動理由、ソース期間、Feature Version、コードRevisionを記録します。性能AlertがTriggerなら予測とLabelが揃い、完全であることを確認します。Label到着が遅ければ直近Metricは信頼できない場合があります。Feature DriftがTriggerなら、値が正当で今後のScoreにも利用可能か判断します。

入力問題を理解した後、制御されたTraining Pipelineで候補を学習します。候補はHoldoutまたは時間特性に合ったDataSetで評価します。現行本番モデルと揃ったデータ、Metric定義を使って比較します。Alert、再学習段階は候補評価、昇格と別です。

### 候補評価前に受入基準を定義する

候補探索前にモデル所有者が最低Metricしきい値を決めます。全体Metric、しきい値固有指標、Slice性能、レイテンシー、業務コストを含められます。平均Accuracyを改善しても必須Recall下限に違反する候補は不合格です。Validation Scoreが高くてもFalse Positiveが大幅に増え、運用処理能力を超えるモデルも不適格です。

現行、候補モデルで同じ評価SplitとMetric定義を使います。本番性能をある時間枠、候補性能を別の時間枠で測ると、モデル品質でなくデータ構成差が結果に影響します。予測後にLabelが届く場合、正しい予測時刻とEntity Keyを使ってInference Recordに結合します。

グループ挙動が重要ならSliceを比較します。大きな集約値が地域、製品種別、顧客Channelの性能低下を隠す場合があります。Sliceと最低件数を定義して、小グループを過大解釈しません。Custom Metricは再現可能にし、計算Versionとともに記録します。

### 検証とデプロイを別の段階にする

検証Pipelineは特定Model URIまたは登録Versionを受け取ります。Metadata、Signature、Artifact形式、依存関係、権限、Metric、コンプライアンス要件を確認します。合格後にWorkflowがUnity Catalogの`Challenger` Aliasを割り当てるか比較対象として準備完了にできます。不合格ならWorkflowを停止し理由を報告します。

Deployment段階では候補昇格、現行`Champion`との比較、Rollout構成を判断します。候補がCanaryでは受け入れられても、Live証拠が基準に達するまで本番全量モデルにならない場合があります。昇格判断にはModel Version、評価データ期間、Metric、承認者、Deployment Targetを記録します。

新Versionが安定するまで以前の本番VersionをRollback先として保持します。Rollback TriggerはDeployment成功だけでなく観測性能またはEndpoint健全性のしきい値に基づかせます。通知先と旧Version復元手順を定めます。旧モデルに対応特徴量定義とServing構成が必要な場合があるため、Model、Feature、Endpoint間の関連も記録します。

### 自動化を制限し監査可能にする

Alert起点再学習Loopで、小さなMetric変化のたびに学習Runを作成するとノイズが増えます。しきい値、最低観測件数、Cooldown、重複排除を設定します。自動証拠だけでは不十分な高リスクモデルには手動承認を加えます。失敗学習、検証試行を記録し、無期限に黙って再試行しません。

Deployment Workflowは検証済みModel Versionだけ受け付けます。複数段階で可変Aliasを解決し、参照先を記録しない方法を避けます。正確なVersionを後続段階へ渡します。評価中に別Runが新Versionを作ってもデプロイ対象を変えてはいけません。明確な候補URIでWorkflowを決定的にします。

| 段階 | 入力 | 判断 |
|---|---|---|
| Alert | Driftまたは性能Metric | 調査または再学習するか |
| 学習 | 検証済みData、コード期間 | 候補ArtifactとRun記録 |
| 検証 | 正確な候補Version | 事前定義チェックの合否 |
| 昇格 | 検証済み候補と現行Champion | 昇格、Canary、比較、却下 |
| 監視 | 本番予測、Label、Endpoint Metric | 継続提供、Alert、Rollback |

## 実務での動作

小売Workflowは十分なデータ量でDrift Metricが合意しきい値を超えた時に開始します。ソース鮮度を確認し、再学習後各候補をステージングCatalogへ登録します。検証Taskは各正確なModel Versionを同じ直近Holdoutと主要商品Sliceで評価します。全受入条件に合格する最良候補をChallengerにします。合格候補がなければ現行本番Versionを維持し責任者へ通知します。

Deployment Taskには一般Model NameではなくChallenger Version URIを渡します。ステージングへデプロイしEndpoint Smoke Testを実行した後、制御本番Rolloutを実施します。監視Jobは実結果とEndpoint健全性を定義済みRollbackしきい値に対して比較します。Run記録にTrigger理由、候補Metric、判断、デプロイVersionを保持します。

## よくある落とし穴

- **学習スコアが最高の候補を昇格する。** Holdout証拠と業務しきい値で選びます。
- **Driftがモデル障害を証明すると考える。** 再学習前にData Qualityと利用可能性を確認します。
- **異なる期間で候補を比較する。** 入力、Label、Metric定義を揃えます。
- **可変Aliasを唯一のDeployment入力にする。** 検証、デプロイへ正確な候補Versionを渡します。
- **検証完了前にデプロイする。** 明示合格Statusを昇格条件にします。
- **旧モデルをすぐ削除する。** 新Versionが安定するまでテスト済みRollback経路を維持します。

## 試験での着眼点

- 監視Trigger、再学習、検証、デプロイ判断を分けます。
- 事前定義MetricとSlice条件で候補を選びます。
- 学習スコアだけでは昇格根拠にならない理由を説明します。
- Workflow Task間で正確なModel Versionを渡します。
- 測定可能なしきい値と保持Versionを使うCanary、Rollbackを計画します。

## まとめ

- Alertは調査または再学習をTriggerできますが昇格判断ではありません。
- 候補モデルには揃ったHoldout評価と定義済み受入基準が必要です。
- 検証では明示Model Versionを使い、不合格候補を停止します。
- 昇格、Rollbackに測定証拠と監査記録を残します。
- Rollout安定まで旧Versionと互換Feature構成を保持します。
