---
id: vcfadm-l-4.4f
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.4
title: Workflow と Supervisor Service で自動化を拡張する
summary: Event-driven Extensibility、Orchestrator Workflow、Supervisor Service の使い分けを学びます。
scenario: An application team wants a catalog request to provision a VM, register it, and offer Kubernetes services under platform governance.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2024/10/28/vmware-cloud-foundation-automation-to-provide-iaas-via-a-self-service-catalog/
  title: 'VMware Cloud Foundation: Automation to Provide IaaS via a Self-Service Catalog'
  checked: 2026-12-18
  expect:
  - extensibility via workflows and scripts
  - posts deployment
  - supervisor services
- url: https://blogs.vmware.com/cloud-foundation/2025/08/01/modern-applications-on-vmware-cloud-foundation-9-0/
  title: Modern Applications on VMware Cloud Foundation 9.0
  checked: 2026-12-18
  expect:
  - vSphere Supervisor
  - self-service for catalog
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
プラットフォームチームは、VM を作成し、アプリケーション Inventory に登録し、開発者へ Kubernetes Service を提供する Catalog Offering を求められました。運用者は手動の引き継ぎを減らしたい一方、インフラ自動化と vSphere Supervisor 上で動く Service の責任範囲を明確にする必要があります。管理者は Catalog Workflow、Event-driven 拡張、Supervisor Service のそれぞれに適した処理を判断します。
:::

## 知っておくべきこと

### Workflow と Event で Lifecycle を拡張する

VCF Automation は Workflow と Script でサービスの Lifecycle を拡張できます。Event Subscription はデプロイ完了などの Lifecycle Event に応答し、Action や Workflow を呼び出します。Orchestrator Workflow は定義済みの複数ステップを連携できます。Script や外部連携で Configuration Database の更新、Application Platform への登録、Operations System への通知を行えます。

拡張には明確な Trigger、Input Contract、Permission、Timeout、Failure Behavior、Owner が必要です。処理範囲を狭く保ちます。デプロイ後の登録 Hook はリソースを登録し、結果を明確に返します。無関係な Network や ID 構成を暗黙に変更してはいけません。部分的な失敗後に Retry が発生するため、可能な範囲で Workflow を安全に再実行できるようにします。各 Field の正本がどのシステムか記録します。

Event-driven Automation は依存関係を作ります。外部 Inventory Service が利用できない場合、デプロイを失敗させるか、デプロイ済みのまま警告を付けるか、Retry Queue に入れるかを決めます。選択はアプリケーション要件に基づきます。結果を Consumer と運用者に分かるようにします。必須の登録が失敗したのに Workflow が成功を返す設計を避けます。

### Supervisor ベースの Service

vSphere Supervisor は Kubernetes と VM 関連 Service を利用するための Platform です。VCF Automation から Supervisor 上の Service を提供すると、アプリケーションチームはセルフサービスで機能を申請できます。Catalog には VM や Kubernetes の Offering を含められます。実際に利用できる Service は導入 Version によって確認します。

Supervisor Service は任意の外部 Script とは異なります。独自の Lifecycle と Platform Integration を持ちます。管理者は前提条件、Service 可用性、Access、Resource Scope、管理方法を確認します。Consumer は Resource を所有する Control Plane と Day-2 操作の場所を把握する必要があります。たとえば Kubernetes Cluster Request の Lifecycle は VM Image のデプロイとは異なります。どちらも Catalog から開始しても運用上の扱いは同じではありません。

Platform Administrator は、機能を Infrastructure Catalog、Supervisor Service、両者を調整する Workflow のどこに置くか判断します。VM Deployment は Catalog Service にできます。対応する Kubernetes 機能は Supervisor から提供できます。Event Subscription は作成後にどちらの Resource も外部 Inventory に登録できます。文書化された連携要件がない限り、Script で Native Service を再実装しないでください。

| 仕組み | 主な用途 | 運用上の確認点 |
|---|---|---|
| Catalog Item | 承認済み Service の Consumer Request | 何を申請でき、どの Lifecycle を約束するか |
| Orchestrator Workflow | 定義済みの複数ステップ | 各処理の所有システムと失敗時の対応は何か |
| Event Subscription | Lifecycle Event への応答 | Trigger と Retry 動作は明確か |
| Supervisor Service | Platform 統合型 VM または Kubernetes 機能 | Resource を所有する Supervisor と Service Lifecycle はどれか |
| External Integration | 他システムとの連携 | 正本となるシステムと Permission 境界は何か |

### Extensibility の Governance

拡張機能は Security と可用性のリスクを作ります。Service Account は最小権限にし、外部 System に送る前に Input を検証します。認証情報は対応する Secret 機能で保護します。Workflow Log に Secret を出力しないでください。Administrator Credential を Script や Catalog Content に埋め込まないでください。Event Action の変更は、その Event を Trigger とする全デプロイに影響することがあります。Workflow と Subscription の編集者を制限します。

拡張機能を計測し監視します。Correlation ID を記録し、Catalog Request と Workflow 実行、外部 System の Record を結び付けます。Consumer には実行可能なエラーを示し、管理者には運用に必要な詳細を示します。再試行で Inventory Record や Resource を重複作成しないよう Timeout と Retry 手順を定めます。依存 Endpoint の応答遅延、停止、Error Response もテストします。

## 実務での進め方

チームは VM Service、Kubernetes Service、Inventory 登録ステップを公開します。Catalog を有効にする前に Flow を設計します。

1. 各 Service を申請できる VCF Automation Region と Organization を決めます。Provider が容量を割り当て、適切な Project Network を設定済みか確認します。
2. 対応 VM Request には Catalog Item を使います。Kubernetes Cluster は通常の VM として扱わず、適用可能な Supervisor-backed Service を使います。
3. 登録 Contract を定義します。Resource ID、Owner、Project、Environment、Request Correlation ID を含め、各値の正本を確認します。
4. 適切な Deployment Lifecycle Event に対する Event Subscription を作ります。権限を限定した Service Account で Inventory Integration を呼ぶ Orchestrator Workflow を実行します。
5. Event Input を検証、標準化します。ID が欠けていれば拒否します。Consumer から任意の Endpoint URL や Credential を受け付けません。
6. Retry 回数を制限し重複を検出します。VM 作成後に登録に失敗した場合、部分成功の状態を明示し、運用者向けの復旧操作を用意します。
7. VM Deployment、Supervisor Service Request、各登録 Record の成功ケースを試します。Resource が意図した Owner と Project の下に現れることを確認します。
8. Inventory 障害と不正 Input を模擬します。Workflow が失敗を明確に報告し、復旧後に重複 Record を作らないことを確認します。
9. Workflow Permission、Log、Credential の扱い、編集権限をレビューします。拡張機能 Owner と Subscription の停止または Rollback 方法を文書化します。

この設計では Native Platform Service と狭い範囲の Integration を組み合わせます。Catalog は Consumer Request を定義し、Supervisor は対応 Service の Lifecycle を所有し、Event と Workflow は外部登録を行います。それぞれに担当者と検証方法があります。

台帳への書き込み後、応答を返す前にワークフローがタイムアウトする場合があります。先に台帳で展開 ID を検索します。記録があれば照合し、なければ承認済みの手順で対応できる場合に限り登録だけを再試行します。

:::predict VM は正常で、Inventory 登録中に Workflow が Timeout しました。Kubernetes Service は利用可能です。VM を削除して Request 全体を再実行すべきですか？
いいえ。成功した VM は維持し、Correlation ID に対応する Workflow Run を調べます。文書化された復旧手順に従い、登録ステップだけを再試行または照合します。
:::

:::warning よくある落とし穴
- 対応済み Supervisor Service を Custom Script で置き換える。要件を満たすなら Platform 統合 Service を使います。
- すべての連携で広範な Administrator Credential を使う。Scope を絞った Service Identity で Secret を保護します。
- Event が必ず一度だけ実行されると思う。Retry と重複検出に対応します。
- デプロイ後の処理に失敗しても成功と報告する。部分完了と復旧方法を明示します。
- Credential や機密 Input を Log に出力する。Log と Secret の扱いをレビューします。
- Workflow Subscription の編集を無制限に許す。1つの Event が複数 Consumer に影響するため、編集者を限定し変更をレビューします。
:::

:::exam-lens 試験のポイント
- Catalog Request、Orchestrator Workflow、Event Subscription、External Integration、Supervisor Service を区別します。
- 適切な VM または Kubernetes 利用に対応済み Supervisor Service を選びます。
- Extensibility Workflow の Trigger、Action、Permission、Failure Handling の流れを説明します。
- 拡張機能に最小権限、Secret 保護、Retry 安全性、監視を適用します。
:::

## まとめ

- Workflow と Event Subscription は Catalog Lifecycle Event を統制された自動化につなぎます。
- Supervisor Service は独自 Lifecycle を持つ Platform 統合機能を提供します。
- Integration は範囲を限定し、可視化し、権限を絞り、安全に再試行できるようにします。
- Resource の所有者と登録データの正本を定めます。
- 公開前に成功、部分失敗、依存先停止、復旧を試します。
