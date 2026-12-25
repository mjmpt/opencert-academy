---
id: snowcsa-l-5.4b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.4]
lang: ja
title: "CSDMデータモデルをCMDB設計に適用する"
summary: "CMDBデータを適切なCSDMドメインとクラスに置き、モデル準拠が製品連携に必要な理由を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/servicenow-platform/common-service-data-model-csdm/csdm-landing-page.html
    title: "Common Service Data Model (CSDM) (ServiceNow Docs)"
    checked: 2026-12-17
    expect: ["the CSDM is the data model that admins should follow"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/common-service-data-model-csdm/csdm-conceptual-model.html
    title: "CSDM data domains (ServiceNow Docs)"
    checked: 2026-12-17
    expect: ["configuration items (CIs) and relationships between CIs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief アーキテクチャ監査: 経営ダッシュボードではBusiness Serviceにインフラ構成要素が1件も関連付かず、技術チームはService Offeringへ集約されないサーバーCIを何千件も管理しています。CMDBにはデータがありますが、途中の**Common Service Data Model（CSDM）**層を飛ばしたため、ITSM、ITOM、Service Portfolioが関係をたどれません。
:::

## CSDMはインストールするプラグインではなく共通フレームワーク

**Common Service Data Model（CSDM）**は、サービス要素をどのCMDBテーブルに保存し、テーブル同士をどう結ぶかを定める標準データ フレームワークです。有償SKUや独立モジュール、壊れたデータを自動修復するプラグインではありません。ITSM、ITOM Visibility and Health、Strategic Portfolio Management、Customer Service Management、Security OperationsなどServiceNow製品が前提にするアーキテクチャ契約です。

独自のCMDBクラスを作る、Business ApplicationをBusiness Serviceのテーブルへ直接置く、中間サービス層を省くと、製品横断レポートが静かに壊れます。Incidentからサーバー障害をBusiness Offeringまで集約できず、Event Managementは劣化した顧客サービスを特定できず、Changeリスク評価は本番依存を見落とします。

## CSDMドメインとFoundation層

CSDMはサービス ライフサイクルでレコードを整理します。全ドメインの下には共有**Foundation**データがあります。

| CSDM層/ドメイン | 代表テーブル、概念 | 目的 | 省略時の症状 |
|---|---|---|---|
| **Foundation** | Company、Location、User、Group、Contract、Department | 全ドメインが共有する基本参照情報 | CIに所有者、サポート グループ、拠点がなく、ルーティングとレポートが失敗 |
| **Design / Planning** | Business Capability、Business Application（`cmdb_ci_business_app`） | アーキテクチャ意図とポートフォリオ計画。運用Incident用ではない | 戦略アプリから稼働配備へ追跡できない |
| **Manage Technical Services** | Technical Service、Technical Service Offering、Dynamic CI Group | ITチームが基盤を運用、サポートする方法 | サーバーとDBが担当Technical Serviceなしで孤立 |
| **Service Delivery（Build / Run）** | Application Service（`cmdb_ci_service_auto` / service instance）、Infrastructure CI | PROD/TESTなど実稼働環境を基盤へ結ぶ | Incidentが故障サーバーを該当稼働サービスへ結び付けられない |
| **Sell / Consume** | Business Service（`cmdb_ci_service`）、Business Service Offering、Service Portfolio | 利用者が申請、購読しSLAを測る対象 | 実際の運用要素と結び付かない利用ダッシュボード |

### 各ドメインの所有者とガバナンス

CSDMは誰がどのデータを所有するか明確にし、Operationsが戦略ポートフォリオを勝手に作ったり、Enterprise Architectが稼働サーバー属性を変えたりするのを防ぎます。

- **Foundation**（`sys_user`、`sys_user_group`、`cmn_location`、`core_company`、`cmn_cost_center`）はPlatform AdministrationとHR/Finance同期が維持します。Support GroupやLocationが正しくなければ、構成済みサーバーでも自動生成Incidentを担当チームへ送れません。
- **Design**（`cmdb_ci_business_app`）はEnterprise ArchitectとApplication Portfolio所有者が管理し、業務重要度、ソフトウェア ライフサイクル、アーキテクチャ準拠を追います。
- **Manage Technical Services**（`cmdb_ci_service_technical`、Technical Service Offering、**Dynamic CI Group**）はInfrastructure/Platform Operationsの担当です。**Dynamic CI Group**（`cmdb_ci_query_based_service`）は1,500台のLinux serverを手でリンクせず、保存済みCMDB Group query（例: *EU-West Productionのactive Linux server全件*）でCIを動的にまとめます。Technical Service Offeringへ結び、Support GroupとChange Approval所有権を適用できます。
- **Service Delivery**（Application Service、Discovery済みCI）はITOM Discovery、Service Mapping、Service Graph Connectorで見つける稼働環境を表します。
- **Sell / Consume**（Business Service、Business Service Offering）はService Ownerが担当し、Catalog公開、Gold/Silver SLA、Employee Centerでの利用者表示を定義します。

## Service InstanceでDesignからConsumptionへつなぐ

よくある誤りはBusiness Application（論理設計レコード、例: *SAP ERP*）をLinux serverへ直接つなぐこと、またはIncident/Changeの`Service`欄でBusiness Applicationを選ばせることです。CSDMの**Business Application**は全環境を表す概念であり、チケットやアラートに使う**運用CIではありません**。

代わりに各配備環境（*SAP ERP Production EU*、*SAP ERP UAT*など）を**Application Service**（service instance）としてモデル化します。Application Serviceは下方向に稼働環境のserver、database、load balancerへ結び、上方向は`Consumes::Consumed by`でBusiness Applicationへつないでポートフォリオに示します。さらに`Depends on::Used by`でBusiness Service Offeringへ結び、Service PortalやIncidentフォーム上の利用サービスへつなげます。

```text
期待されるエンドツーエンドの追跡経路:
Business Service -> Business Service Offering -> Application Service (Instance) -> Server / DB CI
                                                         ^
                                         Consumes / Operationalized from
                                                         |
                                               Business Application (Design)
```

この経路を両方向に追うとテーブル分離の意味が分かります。03:00に`pay-db-01`が重大アラートを出すと、Event ManagementとDependency Viewは上へたどって該当**Production Application Service**を示し、UATではなく本番が劣化したと担当者に知らせます。次に**Business Service Offering**（*Online Customer Checkout (Gold Tier)*）へたどり、停止の重大度とSLA違反リスクを評価し、Business Application所有者へ信頼性傾向を返します。一方、OSホストのパッチ作業はDynamic CI Group経由で**Technical Service Offering**（*Linux Platform Support*）へまとめられ、業務影響経路を壊しません。

## CSDM Data Foundationsで準拠を検証する

アーキテクチャ図だけでCSDM準拠を承認しないでください。**CMDB and CSDM Data Foundations Dashboards**を確認し、稼働中テーブルの準拠指標を継続的に調べます。ServiceNowの成熟度順で修復します。

1. **Foundationを先に**: User、Group（active managerとgroup type）、Location、Company、Product Modelを整え、各CIが有効な所有参照を持つようにします。
2. **Crawl（Core CMDB + Application Services）**: hardware、database、applicationを標準CMDBクラスへ分類し、重要な本番負荷のApplication Serviceを作成します。基盤CIとBusiness Applicationの双方へ結びます。
3. **Walk（Technical Services）**: Technical Service、Technical Service Offering、Dynamic CI Groupを用意し、インフラ担当者に所有の可視性、自動Incident振り分け、サーバー/DB群のメンテナンス統制を与えます。
4. **Run / Fly（Business Consumption & Portfolio）**: Business ServiceとOfferingを定義し、Catalog ItemとSLAをOfferingへ結びます。Business Capabilityを上位に接続し、経営ポートフォリオとvalue stream分析を実現します。

CMDBとService Ownerが定期的に指標を確認します。Business ApplicationにApplication Serviceがない、CIにsupport groupがないなどの関係指標の問題を、静かに蓄積させず追跡可能なbacklog sprintへ入れます。

:::warning CSDM準拠を装うためにテーブル名を変更しない
独自テーブルのラベルを「Application Service」に変えたり、概念設計レコードを`cmdb_ci_service`へ流用したりしても、ServiceNow製品は階層を認識しません。標準ワークフロー、Event Management、Change Impact Calculation、Portfolio dashboardは正規テーブル（`cmdb_ci_business_app`、`cmdb_ci_service_auto`、`cmdb_ci_service`、`service_offering`）と関係タイプ（`Depends on::Used by`、`Consumes::Consumed by`）を参照します。誤分類済みレコードはクラスごとに所定テーブルへ移行します。
:::

:::predict 監査上の欠落を予測してください。Linux server CIを5,000件登録し、Business Serviceを20件作成しましたが、Foundation support groupとApplication Serviceは省略しました。すぐに失われるCSDM機能を2つ挙げてください。
**1. 自動Incident/Changeルーティングと所有権が失敗します。** Foundationのsupport group、location、ownerがありません。**2. サービス影響を端から端まで追跡できません。** Application Service / service instance層がないため、Linux serverからBusiness Service/Offeringへつながりません。
:::

:::exam-lens CSA CSDMの確認点
- **CSDMは規範的データモデルの枠組み**であり、有料プラグインや独立アプリではありません。ServiceNow製品はCMDBが正規テーブルと関係タイプに沿う前提です。
- **Foundation**（User、Group、Location、Company）は全ドメインの基盤です。Crawl/Walk/Run導入前に整えます。
- **Business Application**（`cmdb_ci_business_app`、設計/ポートフォリオ、非運用）と**Application Service**（PROD/DEV等の稼働環境、Incident/Change対象）と**Business Service Offering**（利用者とSLA層）を区別します。
- **Technical Service Offering**配下で**Dynamic CI Group**を使って大規模インフラを動的に管理し、**CSDM Data Foundations Dashboard**で進捗を検証します。
:::
