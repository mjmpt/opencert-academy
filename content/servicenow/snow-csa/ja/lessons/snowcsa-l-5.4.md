---
id: snowcsa-l-5.4
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.4]
lang: ja
title: "CMDBを使う: CIクラスと関係"
summary: "CIを適切なクラスで管理し、関係を保守し、IncidentとChangeの影響分析にCMDBを使います。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/servicenow-platform/configuration-management-database-cmdb/cnfig-mgmt-and-cmdb.html
    title: "Overview of CMDB (ServiceNow Docs)"
    checked: 2026-12-17
    expect: ["creates and maintains the logical configurations", "entities, called configuration items"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/configuration-management-database-cmdb/manage-cmdb.html
    title: "Manage the CMDB (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["configuration items"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 03:00のMajor Incidentブリッジ。Payments checkoutページが停止し、どのPostgreSQLインスタンスが支えているかで担当チームが議論しています。DiscoveryはLinux server CIを作成しましたが、手動スプレッドシート取込も重複CIを作り、Paymentsアプリとの関係がありません。Incidentの影響範囲とChangeのリスク評価がCMDBから読めるよう、CI関係グラフを修復してください。
:::

## Configuration Item、クラス、関係グラフ

**Configuration Management Database（CMDB）**は、ITサービスに必要な物理、論理、概念上の構成要素を**Configuration Item（CI）**として管理します。`cmdb`、`cmdb_ci`を起点とする継承階層と、型付き依存関係を格納する**`cmdb_rel_ci`**があります。調達、契約、保証期間、減価償却を追う**Asset Management（`alm_asset`）**とは異なり、CMDBは運用設定、所有（`support_group`、`managed_by`）、ライフサイクル（`operational_status`、`install_status`）、サービス依存を扱います。物理ハードウェアではAssetとCIを同期することがありますが、Application Service、Cluster、Database Instanceなど論理要素はCIだけの場合があります。

サーバー一覧だけでは「今夜このDBにパッチを当てると何が止まるか」に答えられません。CMDBの価値は、基盤からアプリを経て顧客向けサービスへつながる**関係グラフ**にあります。

```oca-walkthrough
{
  "id": "snowcsa-l-5-4-cmdb-flow",
  "mode": "flow",
  "title": "CMDB依存関係ビュー: 障害の影響をたどる",
  "caption": "PostgreSQL CIの障害からcmdb_rel_ciをたどり、Payments API、ホスト、Customer Checkoutサービスへの影響を確認します。",
  "trademark": "Original OpenCert Academy architectural diagram based on ServiceNow CMDB documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "db", "label": "pay-db-01", "sub": "cmdb_ci_db_postgresql_instance" },
    { "id": "srv", "label": "lnx-pay-04", "sub": "cmdb_ci_linux_server" },
    { "id": "app", "label": "Payments API", "sub": "cmdb_ci_appl" },
    { "id": "svc", "label": "Customer Checkout", "sub": "cmdb_ci_service" }
  ],
  "edges": [
    { "from": "app", "to": "db" },
    { "from": "app", "to": "srv" },
    { "from": "svc", "to": "app" }
  ],
  "steps": [
    {
      "active": ["db"],
      "label": "障害CIから確認",
      "note": "監視がDB専用クラスのpay-db-01にIncidentを関連付けます。担当者はDB版、ポート、所有者を確認できます。"
    },
    {
      "active": ["db", "app"],
      "label": "上流のDepends on関係をたどる",
      "note": "cmdb_rel_ciからPayments APIがpay-db-01に依存していると分かり、影響するアプリ層を特定できます。"
    },
    {
      "active": ["app", "srv"],
      "label": "ホスト インフラを確認",
      "note": "Runs on関係はPayments APIを重複排除済みのlnx-pay-04へ結び、DB障害とOS障害を分けます。"
    },
    {
      "active": ["app", "svc"],
      "label": "影響Business Serviceを表示",
      "note": "さらに1段たどるとCustomer Checkoutが影響対象と分かり、Major IncidentとChange影響ビューに正確な範囲を示します。"
    }
  ]
}
```

IncidentやChange RequestのCIフォームから**Dependency View**を開き、上流（このCIを使うもの）と下流（このCIが依存するもの）の関係、隣接CIに付いたIncident、Problem、Changeをたどります。Change Managementのリスクやメンテナンス中の**Change Collision**評価も`cmdb_rel_ci`をたどり、共通インフラに触れる変更を検出します。

### 手作業の古い入力に頼らずCMDBを更新する

1. **ITOM Discovery**は**MID Server**経由でIP範囲を調査し、物理/仮想ホスト、ソフトウェア、DBプロセス、ホストとアプリの依存を検出します。
2. **Service Mapping**はcheckout URLなどの入口からロードバランサー、ミドルウェア、DBへ接続をたどり、稼働中の**Application Service**マップを作ります。
3. **Service Graph ConnectorsとIntegrationHub ETL**はAWS、Azure、GCP、端末管理、監視製品の情報を、単一テーブルのTransform Mapではなく**Identification and Reconciliation Engine（IRE）**を通して取り込みます。

CIの状態属性を混同しないでください。**`install_status`**はInstalled、In Maintenance、Retiredなど配置ライフサイクル、**`operational_status`**はOperational、Non-Operational、Repair in Progressなど現在の稼働状態です。IncidentとChangeの`Configuration Item`選択欄にReference Qualifierを設定してRetired CIを除外すれば、古い機器を現行キューから外しつつ監査履歴を残せます。

## 最も具体的なCIクラス

CMDBは`cmdb_ci`から複数階層で継承します。例: `cmdb_ci` -> `cmdb_ci_hardware` -> `cmdb_ci_computer` -> `cmdb_ci_server` -> `cmdb_ci_linux_server`。CIは実体を表す**最も具体的な子クラス**に分類します。

| CMDB要素 | テーブル | 役割 | 誤設定時の影響 |
|---|---|---|---|
| **Base CI** | `cmdb_ci` | name、状態、support group、環境など共有属性 | 親検索は全クラスを対象にするが、固有列は持たない |
| **Specific CI class** | `cmdb_ci_linux_server`、`cmdb_ci_db_instance`など | CPU、OS版、DBポートと検出ルール | DBを汎用サーバーに置くとDB列が失われService Mappingが壊れる |
| **CI Relationship** | `cmdb_rel_ci` | 親、子、Relationship Type（`Runs on::Runs`、`Depends on::Used by`） | リンク欠落で影響分析に下流サービスが出ない |
| **CMDB Class Manager** | Platform UI | クラス階層、識別ルール、照合設定 | クラスと識別キーを一貫させる管理画面 |

## CI Class ManagerとIREによる管理

**CI Class Manager**は`sn_cmdb_admin`、`cmdb_admin`、`admin`などのCMDB管理者向けです。`itil`、`sn_cmdb_user`など日常のITSM閲覧者とスキーマ編集を分離します。重要な設定は3つです。

1. **Principal Class**はIncident/Changeの`Configuration Item`候補に出すServer、Database、Application、Business Serviceなどを指定します。Network AdapterやMemory Moduleのような細かいCIは候補から隠せます。
2. **Suggested Relationships**はDependency Viewで手動リンクを作る際、有効な関係（`Depends on::Used by`、`Runs on::Runs`）と親子方向を案内します。
3. **Identification and Reconciliation Rules（IRE）**は**Identifier Entries**（Linux Serverの`serial_number`、次に`name`と`host_name`など）とソース間の**Reconciliation Precedence**を決めます。Discovery、Cloud Service Graph Connector、HR/Asset取込が`lnx-pay-04`を報告しても、IREが単一の正規CIへ更新を集約し、古い表データでDiscoveryのCPU値を上書きさせません。

## CMDBの関係と健全性

**Incident Management**は`cmdb_ci`と`task_ci` Affected CIsを使い、繰り返す障害をProblem Managementへつなげます。**Change Management**はCAB審査前に**Impacted Services/CIs**を設定します。複数の取り込み元がIREを迂回すると重複CIで関係が分断され、DiscoveryのCIにはアラート、シートの重複には手作業のChange Requestが付き、CABが本当の影響を見落とします。

次は親Application CIから出る`cmdb_rel_ci`関係を調べる例です。

```javascript
// Inspect direct relationships where Payments API is the parent CI
var rel = new GlideRecord('cmdb_rel_ci');
rel.addQuery('parent', 'PAYMENTS_APP_SYS_ID');
rel.query();
while (rel.next()) {
  gs.info('child=' + rel.child.getDisplayValue() +
    ' type=' + rel.type.getDisplayValue());
}
```

**CMDB Health Dashboard**で定期確認します。**Completeness**は必須/推奨フィールド、**Compliance**は監査や目標状態テンプレート、**Correctness**は**Duplicate**、**Orphan**、**Stale** CIを追います。**Model Categories**（`cmdb_model_category`）はProduct Model（`cmdb_model`）をAssetクラス（`alm_hardware`）とCIクラス（`cmdb_ci_linux_server`）へ結びます。物理機器の財務状態をAsset Managementと同期し、ソフトウェア サービスはCMDB内の運用要素として保ちます。IREやヘルス ジョブが重複を検出したら、**Duplicate CI Remediator**を使う**De-duplication Tasks**で関係と履歴チケットを存続CIへ統合します。無差別に削除しません。

:::warning 並行するスプレッドシートCMDBを持たない
「本当のサーバー一覧」を別シートで管理すると、IncidentとChangeの影響計算は正しい関係をたどれません。CI Class ManagerでIREルールを直し、外部フィードをIRE対応Transform/ETL経路から取り込み、Duplicate CI Remediatorで統合します。ITSM全体が信頼できる単一グラフを参照する状態にします。
:::

:::predict 運用への影響を予測してください。PostgreSQLデータベース20件を専用クラスでなく汎用`cmdb_ci`へ取り込み、利用アプリとの`cmdb_rel_ci`リンクも作らない場合、すぐ使えなくなる2つの機能は何ですか。
**1. クラス固有のDBフィールドとDiscovery照合が失われます。** レコードが具体的なDBサブクラスでなく汎用クラスに置かれるためです。**2. Dependency ViewとChange/Incident影響分析が、DB停止時に影響するアプリやBusiness Serviceをたどれません。**
:::

:::exam-lens CSA CMDBの確認点
- CMDBは物理、論理、概念上の**CI**を`cmdb_ci`階層と**`cmdb_rel_ci`**の型付き関係で表します。財務用**Asset（`alm_asset`）**とは区別します。
- CIを正しい最具体クラスに分類し、CI Class Managerで**Principal Classes**、**Suggested Relationships**、**IRE**を管理します。
- **Dependency View**はIncident、Problem、Change Managementの影響/衝突評価に使う上流下流関係を示します。
- **Completeness**、**Compliance**、**Correctness**を監視し、重複は削除せず**De-duplication Tasks**で統合します。
:::
