---
id: cdl-l-4.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.2]
lang: ja
title: "最新のアプリケーション開発と、ハイブリッドおよびマルチクラウドのプロダクト"
summary: "マイクロサービスとマネージドサービスが、デリバリーを速め、コストを削減する理由と、ハイブリッド環境とマルチクラウド環境をまたいで動作する Google Cloud のプロダクト（GKE Enterprise、AlloyDB Omni、BigQuery Omni、Cloud SQL、Looker）を説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-hybrid-cloud
    title: "What is hybrid cloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["hybrid cloud"]
  - url: https://cloud.google.com/learn/what-is-multicloud
    title: "What is multicloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["multicloud"]
  - url: https://cloud.google.com/alloydb/omni/docs/overview
    title: "AlloyDB Omni overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["AlloyDB Omni"]
  - url: https://cloud.google.com/bigquery/docs/omni-introduction
    title: "Introduction to BigQuery Omni (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["BigQuery Omni", "AWS", "Azure"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/looker/docs/intro
    title: "Looker documentation introduction (Google Cloud)"
    checked: 2026-11-24
    expect: ["Looker"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 四半期ごとのmobile releaseと3環境に散らばるデータ
欧州の銀行はmobile banking appを年4回だけ更新しています。巨大なmonolithの一部でbugが見つかるたび、全teamのreleaseが止まります。国内規制により顧客の中核recordは国内data centerに置き、買収したcard事業のtransaction logは競合public cloudにあります。CTOは「featureを毎週releaseし、規制対象recordは国内に保ち、巨大fileを複製せず全cloudのdataを分析する」という3つの目標を示しました。
:::

## 現代的なapplication開発がbusiness速度を高める仕組み

cloud-native開発は壊れやすいrelease trainを、小さく独立した変更に置き換えます。例えば銀行appを `accounts`、`payments`、`notifications` に分ければ、通知文の小変更はpayment経路全体のregression testを待たずに短時間でdeployできます。小さな変更は障害範囲も抑えます。

| 従来のmonolith | 現代的なcloud-native方式 | business上の効果 |
|---|---|---|
| 四半期ごとの巨大release | **microservice**を個別にrelease | 市場投入を速め障害範囲を縮小 |
| serverとDBを自社管理 | **managed / serverless service**とCI/CD | patch作業よりfeature開発に注力 |
| 1画面の負荷に合わせてapp全体を拡張 | 忙しいserviceだけを個別拡張 | costを最適化し請求を予測しやすくする |
| 1つのbugでportal全体が停止 | service境界で障害を分離 | scalabilityとresilienceを高める |
| 手動deploy checklist | 標準containerと自動pipeline | 運用効率を向上 |

## hybridとmulticloudに対応するGoogle Cloud product

規制、買収、既存投資により、多くの企業は複数環境を使い続けます。Google Cloudの各productは、異なる場所でのKubernetes運用、database、analyticsを支援します。

| Product | 対応環境 | 主なbusiness価値 |
|---|---|---|
| **GKE Enterprise** | Google Cloud、オンプレミス、AWS、Azure | Kubernetes fleetのpolicy、security、運用を統一 |
| **AlloyDB Omni** | オンプレミス、edge、他cloud、laptopなど対応環境 | PostgreSQL互換のAlloyDBをdata所在地の要件に合わせて実行 |
| **BigQuery Omni** | **Amazon S3**、**Azure Blob Storage**の対応region | bulk copyを避け、標準BigQuery SQLでdataをその場でquery |
| **Cloud SQL** | managed Google Cloud service、hybrid接続 | MySQL、PostgreSQL、SQL Serverの標準engineを提供 |
| **Looker** | BigQuery、AlloyDB、Snowflake、AWS、Azureなど | data sourceをまたぐgoverned semantic layerでKPIを統一 |

AlloyDB Omniはdownload可能なdatabase softwareですが、全てのOS、hardware、cloudへ無条件にdeployできるという意味ではありません。supported environmentと要件を製品docsで確認します。例えば本番採用前に、配置先のOSやmachine構成、backup、更新、support条件を調べます。BigQuery Omniも一般的なremote databaseへのquery機能ではなく、文書化されたstorage sourceとregionに対応する機能です。**containerとopen standard**なら同じimageをGoogle Cloud上のGKE、国内bank内のGKE Enterprise、外部Kubernetesで実行しやすくなり、lock-inを抑えながらplatform teamがpolicyを一貫管理できます。

## 欧州銀行のtarget architecture

```text
Mobile banking services (independent weekly releases):
  accounts-svc       -> GKE (Google Cloud)       weekly CI/CD deployments
  payments-svc       -> GKE (Google Cloud)       auto-scales on payday peaks
  notifications-svc  -> Cloud Run                scales to zero overnight

Regulated core customer database (must remain on premises in country):
  AlloyDB Omni inside domestic datacenter
  On-prem Kubernetes nodes managed under the same GKE Enterprise fleet

Acquired card business (resides in another public cloud):
  Raw logs stay inside existing cloud object storage
  BigQuery Omni queries source objects in their supported AWS region

Unified executive reporting:
  Looker semantic model spanning BigQuery, BigQuery Omni, and AlloyDB Omni
  Single canonical definition of "active customer" across every business unit
```

共通CI/CD guardrailとGKE Enterprise fleetをcentral platform teamが運営します。product squadは異なるcloud toolchainを個別に作り込まず、週次featureをreleaseできます。regulated recordは国内に残し、取得可能な集計結果を分析に使います。

## hybridとmulticloud導入の現実的なtrade-offを見極める

multicloudはvendor lock-in回避に見えますが、同じ本番serviceを複数cloudで動かすとsecurity auditの重複、egress費用、attack surface、必要skillが増えます。要件に応じて対象を絞ります。

- **価値のある範囲でportableな層を使う**: GKE EnterpriseのOCI image、PostgreSQL / Cloud SQL / AlloyDB Omni、BigQuery OmniのSQL、IaC templateなどopen standardを利用します。
- **computeを大きなdataの近くに保つ**: 50 TBを夜ごとに別cloudへ移す代わりに、BigQuery Omniで対応するAWS S3やAzure Blob Storage上のsource dataをその場でqueryできます。ただし、対応region、edition、query pricingを確認します。queryはsource dataを読むので計算費用があり、結果を返すegressや別途のdata転送はサイズ、経路、料金が異なります。BigQuery Omniは全転送費をなくす保証ではありません。source側でqueryした後に結果をGoogle Cloudへ返す場合、その結果サイズとlocationによってegressが発生することがあります。大きな中間結果を返さず、source側でfilterやaggregateを行うSQLを計画し、請求見積もりを確認します。
- **governanceとmetricを統一する**: Lookerで「active customer」「churn」「gross margin」の定義を共有し、地域や買収子会社で数値の意味がずれないようにします。source objectへのaccess権限は適切に付与し、query実行者とservice accountを監査します。例えばactive customerを直近30日以内に認証済み取引を行った顧客と定義し、同じdimension、filter、measureを各部門で共有します。databaseが異なっていても、metric定義、data owner、freshnessの期待値を併記すれば経営reportを比較できます。
- **platform engineeringに投資する**: central teamがgolden container template、CI/CD security check、fleet-wide policyを管理します。

## 規制業界で段階的なmodernizationを計画する

銀行、保険、医療機関はすぐに週次deployへ切り替えられません。通知や文書uploadのようなnon-core channelをCloud RunまたはGKEへcontainerizeし、APIで国内legacy DBやAlloyDB Omniへ安全に接続します。automated test、observability、rollbackを検証し、regulatorとrisk committeeが安定性を確認した後にcore domainを段階的に移します。

## cloud間で一貫したsecurity、network、cost制御を設計する

hybrid / multicloudで小さなteamが効率よく運用するには共通基準が必要です。corporate directoryをGoogle Cloud IAM、国内Kubernetes、買収先cloudへfederateし、退職者のaccessを全環境から失効させます。GKE Enterprise、AlloyDB Omni、Cloud Runのmetric、log、SLO alertをcentral dashboardに集約します。provider横断で `owner`、`environment`、`cost-center` labelを揃え、financeが一つのinvoiceだけを最適化して他cloudの費用を見落とさないようにします。

## microserviceとhybrid運用に向けてteamを準備する

GKE Enterprise、AlloyDB Omni、BigQuery Omniを広く使う前に、golden CI/CD template、policy baseline、fleet upgrade、connectivity runbookを管理するplatform teamを置きます。product squadはnetwork、identity federation、compliance loggingをreleaseごとに作り直さずself-service環境を利用できます。四半期のarchitecture reviewでdata residency label、cross-cloud egress、Looker metric定義を確認し、cost changeと利用条件を記録し、regionやstorage sourceの対応状況も事業変更のたびに再確認して、securityと費用の統制を保ちます。

:::predict 分析担当者が、月次BigQuery reportのためだけにAmazon S3の40 TBのcard transaction logを毎晩Google Cloudへcopyする案を出しました。転送を避けるproductは何ですか？
**BigQuery Omni**です。AWS S3またはAzure Blob Storage内のdataへBigQuery SQLを直接実行し、提案された定期source copyを避けられます。query compute費と、構成するcross-cloud転送や結果egressの費用は別々に見積もります。
:::

:::warning CI/CDとobservabilityなしにmicroserviceへ分割しない
自動pipeline、central logging、明確なteam ownershipなしでmonolithを20個のserviceに分けると、release速度より運用負担が増えます。service分割と同時にautomationとplatform ownershipを準備します。
:::

:::exam-lens cdl-4.2bで問われること
**microservice**、**managed service**、**automation**を速度、cost、resilience、効率へ結び付けます。**GKE Enterprise**（unified multicloud Kubernetes）、**AlloyDB Omni**（supported environmentでのdownload可能なPostgreSQL互換database）、**BigQuery Omni**（AWS / Azure storageを対応regionでその場でquery）、**Cloud SQL**（標準engine）、**Looker**（cross-cloud semantic layer）を正確に使い分けます。
:::
