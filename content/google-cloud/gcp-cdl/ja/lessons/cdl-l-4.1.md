---
id: cdl-l-4.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.1]
lang: ja
title: "クラウドへの移行: 移行の用語とコンピューティングの基礎"
summary: "ワークロード、ディスカバリーとアセスメント、Retire から Reimagine までの移行アプローチ、そしてコンピューティングの用語（VM、コンテナ、マイクロサービス、サーバーレス、Spot VM、Kubernetes、オートスケーリング、ロードバランシング、マネージドサービス）を説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/migration-to-gcp-getting-started
    title: "\"Migrate to Google Cloud: Get started (Cloud Architecture Center)\""
    checked: 2026-11-24
    expect: ["rehost", "replatform", "refactor"]
  - url: https://cloud.google.com/migration-center/docs/migration-center-overview
    title: "Migration Center overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Migration Center"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["Spot VMs", "preempt"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Kubernetes"]
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["load balancing"]
  - url: https://cloud.google.com/compute/docs/instance-groups
    title: "Instance groups (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["autoscaling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 24か月以内に2つのサーバールームを閉鎖する
製造会社は古い2つのサーバールームに220台のサーバーを運用しています。中核ERP、1年以上使われていない工場レポートツール、10年前の一体型注文ポータル、夜間レンダリング用マシン、給与計算のメインフレームが混在しています。24か月以内に両施設を閉鎖する方針が決まり、移行リードには「全ワークロードを棚卸しし、財務、IT、パートナーが共有できる用語で移行方針を合意する」という最初のチケットが届きました。
:::

## ワークロード、ディスカバリー、6つの移行アプローチ

移行計画の単位はサーバーでなく**ワークロード**です。アプリケーション、DB、storage、network接続、業務責任者をひとまとまりとして扱います。最初に**discoveryとassessment**を行い、稼働アプリ、CPU・memory・storageの実需要、隠れた依存関係、cloud実行費を調べます。Google Cloudの**Migration Center**は資産検出、性能に基づくsize見積もり、総保有コスト（TCO）の推定を支援します。

| 移行アプローチ | アプリ内で変えること | 実施速度 | クラウド上の利点 |
|---|---|---|---|
| **Retire** | 停止しデータを保管 | すぐ | コストとリスクを削減 |
| **Retain** | 当面オンプレミスに残す | 該当なし | 規制やmainframeへの変更を保留 |
| **Rehost**（lift and shift） | コードをほぼ変えずcloud VMへ | 速い | data centerを早期に退出 |
| **Replatform**（move and improve） | Cloud SQLなどmanaged serviceへ部品を置換 | 中程度 | patchやbackup作業を軽減 |
| **Refactor** | microserviceやcontainerに再構成 | 遅め | 弾力的な拡張と迅速なrelease |
| **Reimagine** | cloud、data、AIで業務を再設計 | 最も遅い | 新しい価値を生み出す |

用語は資料によって異なります。Google Cloud Architecture CenterはReplatformを “lift and optimize”、Refactorを “move and improve” と呼ぶ一方、Cloud Digital Leader試験ガイドは “move and improve” をReplatformと対応づけます。提案書の用語を早期に揃えます。

## 現代的な移行に必要なコンピューティング用語

- **仮想マシン（VM）**は物理host上で完全なguest OSを実行するsoftware computerです。Compute Engineが提供します。
- **container**はhost OS kernelを共有する軽量なapp packageです。laptop、オンプレミス、cloudで同じimageを動かせます。
- **microservice**は大きなmonolithをAPIで通信する、小さく独立配備できるserviceに分割した構成です。
- **serverless computing**はserverやclusterを管理せずcodeやcontainerを実行し、自動拡張や利用量課金を使う方式です。Cloud Runが例です。
- **Spot VM**は割引された余剰Compute Engine capacityで、Googleが容量を回収すると予告なくpreemptする場合があります。中断に耐えるbatchやrender向けで、常時稼働DBには不向きです。
- **Kubernetes**はcontainer orchestrationのopen-source platformです。Google Kubernetes Engine（GKE）はmanaged Kubernetesです。
- **autoscaling**はCPUやrequest負荷に合わせてinstance数を増減します。managed instance groupで構成できます。
- **load balancing**はincoming trafficをhealthy backendへ分散します。Cloud Load Balancingが担います。
- **managed service**ではGoogleがpatch、replication、backup、availability等を運用します。Cloud SQLやBigQueryが例です。

```oca-walkthrough
{
  "id": "cdl-4-1-migration-flow",
  "mode": "flow",
  "title": "Google Cloudへの移行ライフサイクル",
  "caption": "老朽化したデータセンターから企業ワークロードを安全に移すための、推奨される4つの段階を確認します。",
  "trademark": "Google Cloud Architecture Centerのガイダンスに基づく移行ライフサイクルの概念図。Google CloudとMigration CenterはGoogle LLCの商標です。OpenCert AcademyはGoogleと提携していません。",
  "nodes": [
    { "id": "assess", "label": "1. 評価" },
    { "id": "plan", "label": "2. 計画" },
    { "id": "deploy", "label": "3. デプロイ" },
    { "id": "optimize", "label": "4. 最適化" }
  ],
  "steps": [
    { "label": "1. Migration Centerで評価", "note": "ワークロードを発見し、実際の使用率を収集して隠れた依存関係を対応付け、本番環境に触れる前にGoogle CloudのTCOを見積もります。", "activeNodes": ["assess"], "badge": "検出" },
    { "label": "2. 基盤とwaveを計画", "note": "IAM、network、billing budget、security guardrailを整えます。低リスクpilotから始まるwaveにワークロードをまとめます。", "activeNodes": ["assess", "plan"], "activeEdge": "assess->plan", "badge": "landing zone" },
    { "label": "3. wave単位でdeploy", "note": "合意した保守時間内にrehost、replatform、refactorの切替を行い、記録したrollback条件を適用します。", "activeNodes": ["plan", "deploy"], "activeEdge": "plan->deploy", "badge": "cutover" },
    { "label": "4. コストと運用を最適化", "note": "VMのsizeを適正化し、Spot VMや確約利用割引を採用し、DBをmodernizeしてSLO監視を自動化します。", "activeNodes": ["deploy", "optimize"], "activeEdge": "deploy->optimize", "badge": "FinOpsとSRE" }
  ]
}
```

## Migration Centerを4週間使った後の移行方針

```text
ワークロード                   利用者  方針          移行先
Shop-floor reports (old)       0       Retire        Decommission; archive to Cloud Storage
Mainframe payroll              HR      Retain        Keep on premises; reassess Year 2
Vendor-certified ERP           600     Rehost        Compute Engine VMs (certified OS image)
ERP relational database        ERP     Replatform    Cloud SQL (managed patching & backups)
Monolithic order portal        2,000   Refactor      Microservices containers on GKE
Manual quote spreadsheets      Sales   Reimagine     Cloud Run web app + Gemini drafting
Nightly batch renders          Eng     Rehost        Spot VMs inside managed instance group
```

低リスクのrehostでIAM、VPC、billing alertを検証し、次にDBを移し、最後にrefactorやreimagineを進めます。移行後に利用者、性能、費用を照合し、想定した効果が出ているか確認します。棚卸しの結果には、業務責任者、依存先、データ分類、復旧要件も記録します。こうした情報があると、移行順序と切替時の責任分担を具体的に決められます。

## 最初のwave前にcloud landing zoneを構築する

本番serverを移す前に、resource hierarchy内の再利用可能な**Google Cloud landing zone**を整備します。identityとIAMではfederated SSO、MFA / 2SV、日常業務での基本 `Owner` 権限排除を設定します。networkでは重複しないVPC CIDR、Private Google Access、Cloud VPNまたはInterconnect、default-deny ingressを計画します。FinOpsではbilling account、folder budgetと50/90/100% alert、必須 `owner` / `cost-center` label、BigQueryへのbilling exportを整えます。loggingとpostureではCloud Audit Logsをarchive projectへ集約し、Organization Policyでregionと公開bucketを制御します。

## 移行waveで速度と技術的負債のバランスを取る

移行中は旧施設の賃料と新cloud費用が重なる**double-bubble cost**が発生します。未使用appを早くretireし、vendor制約のあるserverをrehostして退出リスクを下げます。退去後すぐ最適化sprintを設け、VMをrightsizingし、batchをSpot VMへ移し、適合するappをCloud SQL、GKE、Cloud Runへ移行します。rehostだけでcloudの利点が十分に得られると考えず、移行後の改善作業も計画します。

## waveの準備状況とrollback条件を測る

各waveを正式なchange ticketとして扱い、依存関係test、target regionでのbackup復元、monitoring dashboard、load balancer health check、DNSやroutingをオンプレミスへ戻す明確なrollback条件をgo/no-go基準にします。非重要workloadでcutoverをリハーサルすると、本番移行を予測可能にできます。

## 移行中の人材育成とpartner統制

各waveと並行してrole別trainingを実施し、運用担当がIAM、VPC firewall、Cloud Monitoring、FinOps dashboardを本番稼働前に学べるようにします。statement of workでcutover確認、hypercare、runbook引き継ぎ、退去後security reviewの責任を定め、partner終了後も知識が社内に残るようにします。

## data center退出後も事業価値を追跡する

予定どおり廃止したrackの割合、incident recovery速度、月次deploy頻度、rightsizing後の単位infrastructure costを追います。各wave後の教訓を残し、費用と信頼性の改善が実現したかを確認します。

:::predict 技術者が月額compute費を70%下げるため、本番ERPの主要DBをSpot VMで動かそうとしています。設計審査で却下する理由は何ですか？
**Spot VMはGoogleが余剰capacityを回収するとき予告なくpreemptされる可能性があります。** 継続可用性が必要なDBには通常VMとsteadyな利用向け割引、またはmanaged Cloud SQLを使います。Spot VMは中断可能で耐障害性のあるbatchに限定します。
:::

:::warning discoveryを省くとcutover時に隠れた依存関係を壊す
「静かな」serverでも上流callerが存在する可能性があります。wave日程を確定する前にMigration Centerで資産検出とdependency mappingを実施します。
:::

:::exam-lens cdl-4.1で問われること
**Retire、Retain、Rehost、Replatform、Refactor、Reimagine**を区別し、Migration Centerによるdiscoveryとassessmentの価値を説明します。VM、container、microservice、serverless、Spot VM、Kubernetes、autoscaling、load balancing、managed serviceを平易な事業用語で定義します。
:::
