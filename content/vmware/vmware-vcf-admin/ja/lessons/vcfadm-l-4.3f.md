---
id: vcfadm-l-4.3f
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.3
title: VCF Operations で vSAN Storage を運用する
summary: vSAN の健全性、Performance、Capacity を関連付けて Storage Operation を計画します。
scenario: An application reports increased latency while a vSAN cluster is approaching a capacity threshold.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/08/07/holistic-views-for-vsan-clusters-using-vcf-operations/
  title: Holistic Views for vSAN Clusters using VCF Operations
  checked: 2026-12-18
  expect:
  - monitor vSAN storage
  - new views and dashboards
  - performance viewing capabilities
- url: https://blogs.vmware.com/cloud-foundation/2026/02/06/why-vcf-9-0-improves-it-operations-and-management/
  title: Why VCF 9.0 Improves IT Operations and Management
  checked: 2026-12-18
  expect:
  - vSAN cluster health
  - IOPS and latency
  - capacity
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
origin: ai-draft
---

:::brief シナリオ
Application Owner から Database Request が遅くなったと報告されました。同時に Capacity Review では vSAN Cluster が計画上の運用閾値に近づいています。Storage Administrator は、Latency が Storage Health、Performance、Workload Demand、Capacity 圧迫のどれに関係するか判断する必要があります。Change Team は Workload の再配置、Storage 増設、または追加根拠の待機のいずれが妥当か知りたがっています。
:::

## 知っておくべきこと

### 統合された Storage 可視性

VCF Operations では vSAN Cluster の Health、Cluster Type、Performance、Capacity を確認できます。VCF 9 では、個別の vCenter Screen を開かなくても、関連情報を VCF Operations Dashboard で確認できます。これにより広い運用状況を把握できますが、Workload と時間帯に照らした Metric の解釈は引き続き必要です。

Health、Performance、Capacity は異なる状態を表します。Health Finding は可用性や意図した Storage 構成に影響する Component または Object の状態を示します。IOPS や Latency などの Performance Metric は Workload の動きを示します。Capacity View は Cluster の消費量と残容量を示します。単独の赤または黄の表示だけでは Root Cause は確定しません。関連する Finding を照合し、影響 Object を調べます。

| View | 確認できること | 根拠の例 |
|---|---|---|
| Health | Component または Storage Object に問題が出ているか | Cluster Health Finding と対象 Object |
| Performance | Workload に Latency や異常な需要があるか | IOPS、Latency Trend、時刻の相関 |
| Capacity | どれだけ消費され傾向がどうか | 使用量、増加、計画予備 |
| Inventory | どの Cluster と Storage Object が関係するか | Cluster Type、Host、Object、配置 |

### Context を踏まえた Performance 解釈

IOPS は入力と出力の活動量を示します。Latency は Operation にかかる時間を示します。どちらの Metric だけでも Application 問題は説明できません。Incident 時刻を通常 Baseline、Workload 変更、Storage Health Finding と比較します。遅延が1つの Virtual Disk、複数 VM、Cluster 全体のどれに及ぶか確認します。Cluster 全体の傾向なら共有状態が疑われます。1つの Workload だけなら、固有の需要や構成が原因かもしれません。

Backup、大規模 Deployment、Policy 変更、Resynchronization、Maintenance など同時期の Activity を確認します。これらが Performance 症状と重なることはありますが、常に原因と決めつけず相関を検証します。報告された Metric や Health Finding の正確な意味は製品の最新文書で確認します。Vendor が公開していない汎用閾値を作らないでください。

Storage Policy も重要です。VM に割り当てられた Policy は意図する Storage 特性を定めます。VM が Noncompliant であるか Policy が変更された場合、Policy 状態と Object 配置を確認します。Alert を消すためだけに Storage Policy を編集しないでください。先に要件と可用性、Capacity 使用、Recovery 動作への影響を理解します。

### Capacity 運用

Capacity 管理では現在の消費、予想成長、運用予備、予定 Maintenance を検討します。Utilization Percentage は追加判断の一要素であり、それだけで十分ではありません。成長率と Workload Forecast を確認します。大きな消費 Object、予定 Maintenance、Resynchronization を調べ、利用可能な余裕への影響を把握します。Capacity が可用性問題になる前に計画します。

対策には、通常の所有者承認を得た Workload Sizing や移動、未使用 Resource の整理、対応 Policy の変更、承認 Lifecycle に基づく増設などがあります。Option ごとにリスクが異なります。Disk の削除や保護特性の変更は Recovery に影響する可能性があります。増設には Platform Lifecycle の調整が必要な場合があります。操作前に Policy とサポート文書を確認します。

### Evidence に基づく Storage 変更

Incident では影響 Workload、Object、Cluster、時間帯を特定します。構成を変える前に Health、Performance、Capacity の根拠を保存します。正常な Peer と比較します。対策が必要なら、期待する Metric 変化、Rollback または Escalation 条件を決めます。実施後は同じ Workload を監視し、Application Owner が改善を確認します。

## 実務での進め方

Database VM が書き込み Latency の上昇を報告し、Cluster の Capacity Trend も増加しています。Storage Administrator は次のように調査します。

1. VM、Virtual Disk、Cluster、Incident 時間、Application 影響、最近の変更を記録します。
2. VCF Operations の関連 Storage View を開き、対象時間帯の vSAN Cluster Health、Performance、Capacity、Cluster Inventory を確認します。
3. 現在の IOPS と Latency を同じ Workload の通常期間と比較します。Health Finding や Demand 変更との相関を調べます。
4. Cluster 内の別 VM も同じ遅延か確認します。Database VM だけに影響するなら、Storage Policy Compliance と Workload 固有の動作を確認します。
5. Capacity 消費と傾向を確認します。大きな Consumer、予想成長、Maintenance、Resynchronization による余裕の変化を把握します。
6. VM の Storage Policy が Compliant か確認します。Application と Availability の要件を理解する前に Policy を変更しません。
7. まず通常の所有者承認で未使用 Resource を調べるなど、リスクの低い対策を検討します。増設や Lifecycle 変更には対応する VCF 手順を使います。
8. Application Owner と測定可能な検証を決めます。対策後の Latency と Application Response を比較し、同じ Health、Capacity View を監視します。
9. 判断、根拠、次回 Capacity Review 日を Operations Ticket に記録します。

たとえば Dashboard に Capacity Trend が見えるものの相関する Health Issue はなく、複数 VM が既知の Workload Peak 中に同様の Latency を示す場合、Disk Failure と断定せず Demand と予備計画を調べます。1つの Object に Health Finding があり、影響 VM もその Object を共有しているなら、その Storage Condition を対象に文書化された修正手順に従います。

申告された時間帯に同じストレージを使った別の VM と書き込み遅延を比較します。書き込み頻度、未完了の処理、直近の負荷変化も確認します。容量の予測は別に記録し、今回の遅延と無関係でも計画上の課題として追跡します。

:::predict 1台の VM で Write が遅い一方、Cluster Latency と Health は安定し、Capacity は計画上の閾値に近づいています。直ちに Cluster を修復する根拠がありますか？
ありません。現在の Incident については VM Workload と Guest Path を調査し、観測された傾向に基づく Capacity Plan は別途開始します。
:::

:::warning よくある落とし穴
- Capacity、Performance、Health を同じものと扱う。それぞれの View を確認し Finding を照合します。
- 単一 Snapshot で傾向を判断する。Incident 時間帯と代表 Baseline を比較します。
- IOPS が高ければ必ず障害と考える。Workload Demand と Latency を照合します。
- Compliance 表示を消すために Storage Policy を変更する。意図した保護要件を維持します。
- Capacity が枯渇するまで増設計画を先送りする。Trend と運用予備を早めに確認します。
- Owner 承認なしで破壊的な整理を行う。Object 所有者と Recovery 影響を確認します。
:::

:::exam-lens 試験のポイント
- VCF Operations で vSAN Health、IOPS、Latency、Capacity を見つけます。
- Storage Metric を Workload 症状や最近の Activity と関連付けます。
- Capacity Planning と Performance Troubleshooting を区別します。
- 根拠に基づく対策を選び、影響 Workload で検証します。
:::

## まとめ

- VCF Operations は vSAN Health、Performance、Capacity の統合表示を提供します。
- Metric は Workload、Baseline、時間の Context を踏まえて解釈します。
- Storage Policy Compliance と Capacity Finding を分けて確認します。
- Trend、Growth、予備、Maintenance 根拠を使って Capacity を計画します。
- Storage 変更後は Workload Owner と検証し、結果を記録します。
