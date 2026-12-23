---
id: cdl-l-6.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-6.1]
lang: ja
title: "クラウドのコストを管理する: CapEx から OpEx へ、財務ガバナンス、リソース階層、消費の制御"
summary: "クラウドへの移行が CapEx を OpEx へどう移し、TCO をどう変えるか、誰がクラウドのコストを管理すべきか、人、プロセス、テクノロジーによって支出をどう抑えるか、リソース階層がどう役立つか、そして消費を制御するツールを説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy (Resource Manager documentation)"
    checked: 2026-11-24
    expect: ["organization", "folders", "projects"]
  - url: https://cloud.google.com/billing/docs/how-to/budgets
    title: "Create, edit, or delete budgets and budget alerts (Cloud Billing documentation)"
    checked: 2026-12-12
    expect: ["threshold", "forecasted"]
  - url: https://cloud.google.com/docs/quotas/overview
    title: "Cloud Quotas overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["quota"]
  - url: https://cloud.google.com/billing/docs/reports
    title: "View your Cloud Billing reports and cost trends (Cloud Billing documentation)"
    checked: 2026-11-24
    expect: ["reports"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["Spot VMs"]
  - url: https://cloud.google.com/blog/products/compute/introducing-dynamic-workload-scheduler
    title: "Introducing Dynamic Workload Scheduler (Google Cloud blog)"
    checked: 2026-11-24
    expect: ["Dynamic Workload Scheduler", "Flex Start"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運営会議へのメール「クラウドの請求額を管理するのは誰か」
Google Cloudへの移行から6か月後、online教育会社の請求額は予測を40%超えました。finance teamは超過の原因部門を特定できません。test projectの大きなVMが週末も稼働し、data science teamはGPU training clusterを終了日もbudget alertもないまま起動しました。CFOはCTOへ「来月の締めまでに、責任者、guardrail、費用の可視性を定めたcloud financial governance planを作れ」と指示します。
:::

## CapExからOpExへの移行とTCO

**Capital expenditure（CapEx）**は将来のpeak需要を見越してphysical serverやdata center rackを先に購入し、数年かけて償却する支出です。**Operational expenditure（OpEx）**は実際に消費したcloud resourceを月次請求で支払います。idle hardwareを買う必要は減りますが、発注の摩擦もなくなります。engineerは高価なGPU nodeを数秒で起動し、夜通し稼働させたままにすることもできます。

**Total cost of ownership（TCO）**ではlifecycle全体を公平に比較します。オンプレミスTCOはhardware、OS license、space、power、cooling、staff、refreshを含みます。cloud TCOには利用量、managed license、networking、FinOps governanceの運用費が入ります。cloudがTCOを下げるのは**利用状況を継続管理した場合**です。

**Cloud financial governance（FinOps）**は3要素を結び付けます。**People**は費用を理解するengineer、finance partner、executive sponsor。**Process**はlabel規則、budget、月次review、cleanup schedule。**Technology**はlabel、billing export、quota、recommendationです。

## Google Cloud resource hierarchy

Google Cloudはresourceを親子関係のあるhierarchyに整理し、**access control**、**policy継承**、**compliance boundary**、**cost可視化**を実現します。上位folderのroleやpolicyはscopeに応じて下位へ影響するため、inheritanceを理解して設計します。例外を広いscopeで追加せず、必要なresource範囲に限定します。projectは請求とAPI有効化の単位で、folderと同じ役割ではありません。部署や環境の整理にはfolderを使い、個々のserviceをprojectで分離します。

```oca-walkthrough
{
  "id": "cdl-6-1-resource-hierarchy-flow",
  "mode": "flow",
  "title": "Google Cloud resource hierarchyと継承の流れ",
  "caption": "IAM permission、policy、organization constraintはOrganization rootから請求対象resourceへ下位継承されます。",
  "trademark": "Google Cloud Digital Leader向けhierarchy概念図。Google CloudとResource ManagerはGoogle LLCの商標です。OpenCert AcademyはGoogleと提携していません。",
  "nodes": [
    { "id": "org", "label": "Organization node" },
    { "id": "folder", "label": "Folder（部門 / 環境）" },
    { "id": "proj", "label": "Project（請求単位）" },
    { "id": "res", "label": "Resource（VM / DB）" }
  ],
  "steps": [
    { "label": "1. Organization root", "note": "企業domain（例: example-edu.com）にひも付きます。許可regionや公開storage禁止などのglobal ruleを一度設定します。", "activeNodes": ["org"], "badge": "global root" },
    { "label": "2. Folderで構造化", "note": "部門やproduction / non-prod / data-science環境をまとめます。folderは入れ子にでき、IAM policyを下位へ自動継承します。", "activeNodes": ["org", "folder"], "activeEdge": "org->folder", "badge": "継承" },
    { "label": "3. Projectで請求とAPIを分離", "note": "service有効化、quota、請求帰属はproject単位です。labelでownerとcost-centerを整理します。", "activeNodes": ["folder", "proj"], "activeEdge": "folder->proj", "badge": "ownerとbudget" },
    { "label": "4. 個々の請求対象resource", "note": "VM、Cloud Storage bucket、BigQuery dataset、GPUは一つのproject内にあり、その上のruleを継承します。", "activeNodes": ["proj", "res"], "activeEdge": "proj->res", "badge": "監査履歴" }
  ]
}
```

## 消費制御toolを比較する

| 制御tool | 主な機能 | 運用例 |
|---|---|---|
| **Resource quota** | project内でresourceの最大利用量を制限。下方変更可 | sandboxのGPU数を制限し想定外請求を防ぐ |
| **通知のみのbudget** | 実績または**予測費用**がthresholdに達するとemail / Pub/Sub通知 | 既定で**50%、90%、100%**に通知 |
| **Spend cap budget** | 設定上限で**対応serviceのみ**の利用を制限 | 対応APIの消費を自動抑制 |
| **Cloud Billing report** | project、service、SKU、**label**別の費用傾向を表示 | 週末のtest VM費用急増を特定 |
| **Dynamic Workload Scheduler** | 希少GPU / TPUを効率よく予約（**Flex Start**、**Calendar** mode） | 予定済みmodel trainingをschedule |
| **Spot VM** | 大幅割引の中断可能な余剰compute capacity | 耐障害batchやCI test runner |

重要な違いがあります。通常の**通知のみbudgetは通知するだけで、費用を自動停止しません**。自動制限には、対応serviceに限るspend cap budget、resource quota、またはbudget Pub/Sub eventで動かすcustom automationを使います。custom automationにも遅延があり、請求のhard stopではありません。

## People、process、technologyでFinOpsを定着させる

toolだけではengineer文化が請求を見ない問題を解決できません。成功する**FinOps program**は3つの柱を合わせます。

- **People**: forecast、accrual、TCOを知るfinance analystと、machine size、storage class、scheduleを管理するcloud engineerをexecutive sponsorの下で連携させます。product ownerには週次cost dashboardを共有し、設計判断の費用を後からでなく早く見せます。
- **Process**: 月次cost reviewを行い、provision前にproject ownerと `cost-center` labelを必須にします。高額GPU requestは起動前に承認し、dev / testの営業時間外shutdownを自動化します。orphan disk、未接続static IP、古いsnapshotを継続cleanupします。
- **Technology**: 詳細なCloud Billing dataをBigQueryへexportし、Lookerで分析します。実績と予測の`50%`、`90%`、`100%` budget alert、sandboxの保守的quota、自動rightsizing recommendationを活用します。

## resource hierarchyがsecurityと費用の透明性を高める理由

**Organization -> Folder -> Project -> Resource**の構造で乱雑なsprawlを防ぎます。`production`、`non-prod`、`data-science`や事業部ごとのfolderにworkloadをまとめます。上位でOrganization Policy（許可region、public bucket禁止、external IP制限）を設定すると下位へ継承できます。appやexperimentを別projectにすると、請求帰属、API有効化、障害範囲、IAM accessを分けられ、月次費用の増加を起こしたteamをfinanceが把握できます。

## 予測可能なcomputeとburst需要に合う料金を選ぶ

費用最適化ではworkloadの予測しやすさに料金modelを合わせます。

- **On-demand pricing**: commitment不要で自由度が高く、短期実験、予測不能pilot、traffic baselineが未確定の新service向けです。
- **Committed use discount（CUD）**: 1年または3年の安定利用commitmentと引き換えに継続割引を得ます。24時間稼働するDB、GKE node、基礎web fleetに向きます。
- **Spot VM**: Googleがいつでもpreemptする可能性のある割引capacityです。stateless batch、CI/CD build、checkpoint済みML trainingに使います。
- **Dynamic Workload Scheduler**: 希少GPU / TPUのscheduleを最適化します。**Flex Start**はcapacityが空くまでqueueし、**Calendar** modeはtraining開始予定のblockを予約します。

**Label、hierarchy、budget、quota、right-sized pricing**を組み合わせると、予測不能なOpExを規律ある事業投資にできます。

## 月次請求総額ではなくunit economicsを確認する

顧客と取引が増える企業ではcloud費用総額も増え得ます。成熟した**FinOps** teamは総額に加えて**unit economics**を測ります。active student 1人あたり、API request 1件あたり、処理order 1件あたりの費用などです。cloud請求が20%上がってもstudent数が2倍なら効率は改善しています。四半期の経営reviewで簡潔なunit cost scorecardを共有し、Finance、Engineering、Productを持続的な成長へ揃えます。

scorecardに簡単な自動cleanupも組み合わせます。未接続persistent diskの削除、使わないstatic IPの解放、古いtest snapshotの期限処理、Cloud Storage lifecycle ruleの適用は、customer reliability、compliance archive、developer速度に影響を与えず継続費用を下げます。責任を共有すると、費用管理は年1回のfinance対応でなく日常のengineering習慣になります。

## 教育会社のFinOps planを実行する

```text
Hierarchy:   example-edu.com -> folders: production, non-prod, data-science
Labels:      mandatory owner + cost-center label on every project
Budgets:     50%, 90%, 100% actual + 110% forecasted -> notify owner + FinOps lead
Quotas:      lowered GPU quota on data-science; tight CPU cap on non-prod
Scheduling:  stop non-prod VMs automatically at 20:00 and weekends
Compute:     Dynamic Workload Scheduler + Spot VMs for retryable ML jobs
Visibility:  Cloud Billing reports by label + BigQuery export for dashboards
```

翌月、月半ばの50% budget alertを受けdata science leadが価値の低い実験を早期に停止しました。月末の支出は予算の**5%以内**となり、大きなSKUごとに事業ownerを明確にしました。

:::predict teamがsandbox projectに10,000 USDの通知のみbudgetを設定し、GPU 4台を連休中ずっと稼働させました。Google Cloudは費用が10,000 USDに達するとVMを自動停止しますか？
**いいえ。** 通常の**通知のみbudgetは通知だけ**です。resource quota、営業時間外の自動停止schedule、または対応範囲内のspend cap budgetを組み合わせます。
:::

:::warning project ownerと必須cost labelを省略しない
ownerと `cost-center` labelがない費用は、Financeの請求書で説明不能なline itemになります。project作成時にlabelを必須にし、月次で部門横断のcost reviewを行います。
:::

:::exam-lens cdl-6.1で問われること
**CapExとOpEx**、**TCO**を比較し、FinOpsの**people、process、technology**を説明します。**Organization -> Folder -> Project -> Resource**のhierarchyと継承をたどり、**quota**、**通知のみbudget（実績と予測）**、**spend cap budget**、**Billing report**、**Dynamic Workload Scheduler**、**Spot VM**を区別します。
:::
