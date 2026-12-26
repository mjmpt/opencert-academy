---
id: dbmlp-l-3.1b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-3.1
lang: ja
title: Serving EndpointのCanary露出とRollbackを計画する
summary: トラフィック、健全性証拠、検証済みRollback経路に合わせてCanary Rolloutを設計します。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/serve-multiple-models-to-serving-endpoint
  title: Serve multiple models to a model serving endpoint
  checked: '2026-12-19'
  expect:
  - traffic split
  - served entity
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/metrics-export-serving-endpoint
  title: Export metrics from a serving endpoint
  checked: '2026-12-19'
  expect:
  - latency
  - request rate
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
オンライン融資会社は承認率モデルを更新しました。新モデルで全量切替を行うと、誤承認が増える可能性があります。Riskチームは本番トラフィックの一部で実データ挙動を確認したい一方、運用チームは不具合時に速く戻す方法を求めています。エンジニアはトラフィック段階、観測証拠、停止条件を定義する必要があります。
:::

## 知っておくべきこと

### Canaryは露出を制限しながら実証拠を集める

Canaryでは、新候補へ少数要求を送り、残りを現行Versionで処理します。Error Rate、Latency、Resource負荷、予測分布、成熟済みOutcomeをVersion別に確認します。証拠が合意条件に合えば候補割合を上げます。問題が起きたら旧Versionへ戻します。Model Serving Endpoint上の複数Served EntityとTraffic割合でこのRolloutを構成できます。

初期割合を小さくするだけでは十分でありません。候補要求数が少ないと、希少障害を見落とす場合があります。最低サンプル数、観察期間、停止条件を事前に定めます。ラベルが遅れて届く場合、最初のCanary判断ではEndpoint健全性と入力、出力分布だけを確認し、品質判断を確定しません。

### トラフィック移行前に証拠を決める

段階ごとに観察する指標を定義します。Endpoint Availability、Error Rate、Latency Percentile、Request Rate、Model Version使用率、必要時にはPrediction Qualityを含めます。Candidate Versionを記録し、CandidateとChampionが同等Traffic、Feature Source、Request Schemaを使うことを確認します。Traffic Mixが異なる場合Metric差をモデル差と決めつけないでください。

候補評価には同じLabel定義、Metric、最低データ量を使います。誤承認コストが重要ならAccuracyだけで判断しません。承認率、False Positive、Recall、Calibrationなど業務上必要な値を含めます。Labelが成熟する前にQuality Metricを出す場合、その不確実性を記録します。

| 選択 | トラフィック挙動 | 適した用途 | 主なリスク |
|---|---|---|---|
| Canary | 候補割合を段階的に増やす | 広い露出前にLive挙動を比較 | 小標本で希少障害を見逃す |
| Blue-green | 旧経路から新経路へ切替 | 旧経路を準備した迅速切替 | 多くの利用者に即時新モデルを適用 |
| Shadow評価 | 応答に影響せず候補を評価 | 要求互換性、予測挙動を確認 | 利用者遅延やOutcome品質を証明しない |

### Rollbackは計画済みTraffic変更にする

Rollback Version、Served Entity名、Traffic構成、Feature定義を事前に記録します。旧VersionをEndpointから削除してからRollback計画を作らないでください。Traffic割合を戻す手順、誰が承認できるか、どのSignalで発動するか決めます。Rollback後にEndpoint応答とModel Versionを検証します。

Canary中のCandidateへ全Trafficを移す前に評価と運用承認を要求します。手動緊急変更が必要な場合も、後続のBundleまたはEndpoint構成に反映し、ソースと稼働状態を一致させます。

## 実務での動作

融資チームは現行`approval-v23`を95%、候補`approval-v24`を5%に設定します。各要求にServed Entity Versionを記録します。最低候補件数と所定の観察期間の後、Latency、Error、入力分布、成熟済みOutcomeを比較します。品質判定前にLabelカバレッジを確認します。停止しきい値に違反したらEndpoint構成で旧Versionを100%へ戻します。全ゲート合格後に25%、50%、100%へ進みます。

変更記録には次を記載します。

```text
変更記録:
  endpoint: credit-risk-prod
  現行Entity: risk-model-v12
  候補Entity: risk-model-v13
  初期候補割合: 5 percent
  拡大前の候補最低要求数: 1000
  停止条件: 継続的なEndpoint Error増加、または確認済みPolicy退行
  次の手順: 候補と現行Metricを比較し、承認後にのみ割合を増やす
```

Rollout Runbookには現在の構成、Version別Metric、判断責任者、復元先、テスト要求を含めます。Rollback後に合成要求を送って旧VersionがServingされることを確認し、Incident Recordへ結果を記録します。

:::predict カナリア計画では各クライアント種別から成功要求 200 件を求めます。1 時間後、Web 成功は 900 件、モバイル成功は 12 件です。運用担当者は露出を増やせますか？
承認済み時間制限内で現配分を維持するか、期限到達時は文書化済みフォールバックに従います。Web トラフィックではモバイル証拠要件を満たせません。時間を延長する前にルーティングとモバイル需要を確認します。
:::

:::warning よくある落とし穴
- **割合だけ決めサンプル数を定義しない。** 最低件数と観察期間を指定します。
- **異なるTraffic構成のMetricを比較する。** Version別の同等母集団を確認します。
- **Endpoint健全性だけでモデル品質を証明する。** Label付き品質証拠を別に評価します。
- **Rollback先をEndpointから削除する。** 受入期間が終わるまで旧Entityを保持します。
- **更新時に他のEndpoint設定を失う。** 現行完全構成を読み、変更箇所以外も保ちます。
- **緊急UI変更を記録しない。** 構成をソースへ戻し、次のDeployと一致させます。
:::

:::exam-lens 試験での着眼点
- Canaryが露出制限と段階的証拠収集をどう行うか説明します。
- Traffic Splitに複数Served Entityを使います。
- Metric、Label成熟度、サンプル件数から段階移行可否を判断します。
- 旧Version、Feature構成を含むRollback経路を維持します。
- Endpoint健全性とモデル品質を分けます。
:::

## まとめ

- Canaryは段階的Trafficで候補を比較し、不具合の露出を抑えます。
- 各段階で使うVersion別指標、最低件数、停止条件を前もって定義します。
- 希少障害は小割合で見逃すため、サンプル量と観察期間が重要です。
- Rollbackには旧Model Versionと互換Feature構成が必要です。
- すべての手動変更を記録し、承認済み構成へ反映します。
