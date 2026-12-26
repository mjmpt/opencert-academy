---
id: dbmlp-l-2.7b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.7
lang: ja
title: 監視結果を対応可能な alert にする
summary: Data profiling metric に threshold、owner、対応手順を設定し、alert を調査につなげて noise を抑えます。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-alerts
  title: Data profiling alerts
  checked: '2026-12-19'
  expect:
  - alerts
  - SQL alert
- url: https://docs.databricks.com/aws/en/lakehouse-architecture/operational-excellence/best-practices
  title: Operational excellence best practices
  checked: '2026-12-19'
  expect:
  - Databricks SQL alert
  - monitor metrics table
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
retail forecasting team が各 metric に data profile と SQL alert を作成しました。低volume category の小さな変化で analyst に頻繁に通知が届く一方、freshness metric に担当者がいないため source feed の停止は見逃されます。チームは重要な運用 signal を絞り、threshold を定め、各条件に対応できる担当者を割り当てます。
:::

## What you need to know

### Alert は判断に結びつける

monitoring alert は、誰かが調査または行動すべき状態を示すときに役立ちます。threshold や対応 owner のない metric は chart であり、運用 alert ではありません。重要な障害から考えます。source table の更新停止、重要 feature の null 増加、input schema の変更、latency の service objective 超過、business quality の低下などです。

Data profiling alert workflow は monitor metric output を alert condition の入力にします。metric table の名前や設定可能な alert は、profile type と product interface によって異なります。古い monitor 実装の table 名を前提にせず、現在の documentation で利用可能な metric と alert の設定を確認します。組み込み alert で業務条件を表せない場合、custom SQL alert で profile output を query できます。

条件は、測定値、比較期間、threshold、action で記述します。例: 「重要 feature の null rate が、完全な2 window で合意済み上限を超えたら feature pipeline owner に通知する」。条件は実際に対応へつながる内容にします。metric が欠落した場合と値がゼロの場合を区別してください。metric output がないことを健康な値と扱うと、monitoring pipeline 自体の障害を隠す場合があります。

### Threshold は volume と時間窓を考慮する

少量データの割合は大きく揺れます。5件中1件の null は20%ですが、5000件中1000件とは運用上同じとは限りません。condition に最低 row count や連続 window 数を加える方法があります。source cadence を考慮してください。5分ごとの feed と日次 batch では、freshness alert の期限が異なります。

baseline との比較には、季節性や業務周期が反映されるようにします。rolling baseline は最新 window を含めるか、直近の異常値に引きずられる可能性があります。metric、分母、window、欠損処理、閾値を文書化し、低volume時の挙動も確認します。複数条件を使う場合、OR/AND の意味を明確にします。

### Alert には owner と対応手順を付ける

通知先は、調査に必要な権限と知識を持つ担当者にします。Alert には table、column、window、metric 値、threshold、profile link、runbook を含めます。受信者が原因確認のために一から query を作る必要がないようにします。担当者と escalation path が変わった際の更新者も決めます。

Drift alert だけで自動 retraining や promotion を始めないでください。drift は入力の変化を示しますが、model quality の悪化を証明しません。owner は source の変化、sample 数、label の成熟、model version を確認します。automated action は別の validation gate を通し、rollback 条件を定義します。

| アラートの要素 | 例 | 必要な理由 |
|---|---|---|
| Metric | 必須 feature の null rate | 状態を測る |
| Window | source cadence に合う完全な1日 | 不完全な期間による誤報を避ける |
| Threshold | 有効 row 500件以上で null が3%超 | sample size と許容値を反映する |
| Owner | feature pipeline on-call | 対応責任を明確にする |
| Action | source schema と直近 run を調査 | alert を具体的な対応へつなぐ |

## How it works in practice

team は profile output の metric を調べ、最も重要な障害に少数の条件を割り当てます。各条件に sample size、window、threshold、owner、runbook link を記録します。SQL alert を使う場合、存在する monitor output table と column を query し、実際の schema を検証します。

```sql
SELECT
  window_start,
  table_name,
  column_name,
  null_rate,
  row_count
FROM data_profile_metrics
WHERE column_name = 'customer_id'
ORDER BY window_start DESC
LIMIT 20;
```

この query は調査に使う field の例であり、生成 table schema の共通仕様ではありません。owner は workspace の設定に応じた実際の profile output table と column 名を使います。alert query は完了した window を評価し、row count を確認して、metric output の欠落と健全なゼロ値を区別します。通知を読みやすく保つため、対応すべき condition を1行ずつ返します。

team は development profile で条件を試し、SQL result、通知先、対応指示を確認します。本番では on-call engineer が table、metric、threshold、期間、runbook link を受け取ります。incident 後に owner は threshold の妥当性、適切な担当者が対応したか、変更点を記録します。

Drift condition の runbook では data type、source 変更、window volume、baseline の妥当性を確認します。Quality condition では model owner が label 完全性を確かめ、model version 別に比較します。Feed freshness alert では platform owner が source job state と ingestion lag を調べます。これにより、alert を context 抜きで解釈せずに済みます。

:::predict 週次品質アラートが毎時サービングチームを呼び出します。スコアに使うラベルは月曜にしか取り込まれません。アラートのどこを変えるべきですか？
想定ラベル到着後に品質を評価し、バッチが新しいことを確認します。ラベル欠落はデータ所有者に通知します。サービング担当者がただちに修正できる障害には、別の迅速なシグナルを維持します。
:::

:::warning よくある落とし穴
- **対応 owner なしで alert を出す。** 調査可能な team に通知します。
- **metric 欠落を健康なゼロとみなす。** 出力なしと測定値ゼロを分けます。
- **volume を考慮せず threshold を決める。** window の完全性と sample size を含めます。
- **すべての column に alert を作る。** 判断につながるものに絞り、残りは診断に使います。
- **drift から直接 retraining を起動する。** 先に data と候補 model の quality を検証します。
- **通知 delivery を試さない。** 信頼する前に経路全体を確認します。
:::

:::exam-lens 試験のポイント
- metric、threshold、window、対応 action から alert を設計する。
- volume と window size が alert の信頼性に与える影響を説明する。
- metric output の欠落と低い測定値を区別する。
- 関連する診断情報とともに担当 owner に通知する。
- 自動 retraining と promotion を別の validation gate の後に行う。
:::

## Summary

- Alert は測定条件を明確な判断と対応者に結びつけます。
- Threshold は volume、window size、source cadence、業務許容度によって決まります。
- 欠損値と metric row の欠落を明示的に扱います。
- 管理可能な alert 数に絞ると対応しやすく、noise も減ります。
- 通知を試し、incident 後に alert の有用性を見直します。
