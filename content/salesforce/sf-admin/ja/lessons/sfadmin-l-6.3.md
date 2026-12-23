---
id: sfadmin-l-6.3
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.3]
lang: ja
title: "Sharing Settings と組織全体の既定値 (OWD) モデル"
summary: "OWD から Role Hierarchy、Sharing Rules、Teams、Manual Sharing へとアクセスを開く多層共有モデルを解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
  - url: https://trailhead.salesforce.com/content/learn/modules/reports-dashboards-quick-look/learn-about-reports-and-dashboards
    title: "Learn About Reports and Dashboards (Trailhead)"
    checked: 2026-12-11
    expect: ["Learn About Reports and Dashboards", "running user"]
  - url: https://help.salesforce.com/s/articleView?id=sf.admin_sharing.htm&language=en_US&type=5
    title: "Set Your Internal Organization-Wide Sharing Defaults (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Sharing Settings", "Organization-Wide Defaults", "Grant Access Using Hierarchies"]
  - url: https://help.salesforce.com/s/articleView?id=sf.security_controlling_access_using_hierarchies.htm&language=en_US&type=5
    title: "Controlling Access Using the Role Hierarchy (Salesforce Help)"
    checked: 2026-12-23
    expect: ["role hierarchy", "Sharing Settings", "custom objects"]
  - url: https://help.salesforce.com/s/articleView?id=platform.creating_and_editing_groups.htm&language=en_US&type=5
    title: "Create and Edit Public Groups (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Public Groups", "Quick Find", "Grant Access Using Hierarchies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 顧客Accountを適切に制限し、共同作業を妨げない
現在、AccountとOpportunityのOWDは`Public Read/Write`です。営業、サポート、契約担当者がすべての顧客案件を閲覧、編集できます。SOC 2監査に向けて、セキュリティ責任者は**最小権限**を要求しました。営業担当者は自分のOpportunityだけを編集し、Sales Managerはチーム全体のPipelineを自動的に見ます。Solutions Engineerには担当RegionのDealをReadで共有し、個別のDeal SpecialistにはProfileを変更せず一時アクセスを付与します。OWD、Role Hierarchy、Sharing Rule、Manual/Team Sharingを設計します。
:::

## Salesforceの共有モデルはアクセスを上方向に開くだけ

Salesforceのレコードアクセスは、最も制限の強い基準である**Organization-Wide Defaults（OWD）**から始まり、複数の加算レイヤーでアクセスを**広げます**。OWDが許可しているアクセスを、RoleやSharing Ruleで取り消すことはできません。

```oca-walkthrough
{
  "id": "sfadmin-l-6-3-sharing-hierarchy",
  "mode": "flow",
  "platform": "Salesforce Sharing Model",
  "title": "段階的レコードアクセス開放シーケンス",
  "caption": "厳格な OWD を基準に、Role Hierarchy、Sharing Rules、Manual/Team Sharing でレコードアクセスを広げる流れ。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "owd", "label": "OWD Baseline", "sub": "Private / Public Read Only"},
    {"id": "role", "label": "Role Hierarchy", "sub": "Vertical (managers above)"},
    {"id": "rules", "label": "Sharing Rules", "sub": "Lateral (groups & roles)"},
    {"id": "manual", "label": "Manual & Teams", "sub": "Ad-hoc record exceptions"}
  ],
  "steps": [
    {"label": "1. OWD 基準設定", "note": "最も厳格な開始点(例: Opportunity は Private)を設定し、所有案件だけが見える状態にします。", "activeNodes": ["owd"]},
    {"label": "2. Role Hierarchy で縦方向開放", "note": "上位ロールのマネージャーが部下所有レコードの参照・編集権限を自動継承します。", "activeNodes": ["role"]},
    {"label": "3. Sharing Rules で横方向開放", "note": "Owner-based / Criteria-based ルールで同階層の別ロールや Public Group へ共有します。", "activeNodes": ["rules"]},
    {"label": "4. 例外を個別対応", "note": "Account/Opportunity Team、Case Team、Manual Sharing で OWD を緩めず個別付与します。", "activeNodes": ["manual"]}
  ]
}
```

## Organization-Wide Defaults（OWD）を慎重に選ぶ

SetupのQuick Findで `Sharing Settings` を検索して **Sharing Settings** を開き、**Organization-Wide Defaults** の **Edit** からExperience Cloudの**Internal Access**と**External Access**を個別に設定します。

| OWD設定 | Owner以外ができること | 選択する例 |
|---|---|---|
| **Private** | Hierarchy、Rules、Teams、Manual Sharingで開かれない限りアクセスなし | 機密Opportunity、HRレコード、競合上重要なAccount |
| **Public Read Only** | 全レコードを閲覧できるが、編集できるのはOwnerまたは共有されたレコードのみ | 担当者同士が共同作業しつつ上書きを避けたい共通Account一覧 |
| **Public Read/Write** | すべてのレコードを閲覧、編集（機密オブジェクトでは通常推奨しない） | 社内で広く参照する公開カタログ |
| **Controlled by Parent** | Master-Detailの親レコードからアクセスを引き継ぐ | `Invoice_Line__c`などの明細やAccount配下のContact |

OWDの基本は、Org内のどのユーザーにも許可してよい範囲のうち、最も制限の強い水準に設定することです。1人でも他人のOpportunityを閲覧させたくない委託先や若手担当者がいるなら、Opportunity OWDは`Private`にします。

## Role Hierarchyで縦方向にアクセスを広げる

**Role Hierarchy**は人事組織図ではなく、**データアクセスの必要性**を表します。階層上のユーザーは、下位ユーザーが所有する、または共有された標準オブジェクトのレコードにRead/Editでアクセスできます。カスタムオブジェクトでは、**Grant Access Using Hierarchies**を有効にするかどうかを制御できます。

**RoleはオブジェクトCRUD権限を付与しません**。Role Hierarchy最上位のVPも、Opportunityを閲覧するにはProfileまたはPermission SetでOpportunityの`Read`が必要です。Role Hierarchyは「どの行へ届くか」を制御し、ProfileとPermission Setは「どのオブジェクト・項目に何ができるか」を制御します。

## Sharing Rules、Teams、Manual Sharingで横方向に共有する

同じ階層にある同僚チーム（例: `EMEA Account Executives`と`EMEA Solutions Engineers`）が協業するには**Sharing Rule**を使います。

- **Owner-based Sharing Rule**: Role AまたはGroup Aが所有するレコードをRole BまたはGroup Bへ共有します。例: `EMEA Sales`所有のOpportunityをPublic Group `EMEA SEs`へRead Onlyで共有します。
- **Criteria-based Sharing Rule**: 項目値に一致するレコードを共有します。例: `Region__c = EMEA`かつ`Priority = Critical`のCaseをPublic Group `EMEA Incident Response`へ共有します。

単一Dealの一度限りの協業なら、**Opportunity Team**、**Account Team**、**Case Team**、またはレコードの**Share**ボタンによる**Manual Sharing**を使います。広い共有の後も一部レコードだけ除外する要件には、対応オブジェクト（Contract、Task、Event、カスタムオブジェクトなど）の**Restriction Rule**を検討します。

:::warning 大規模Orgでは共有再計算を計画する
数百万レコードを持つオブジェクトのOWDを`Public Read/Write`から`Private`へ厳しくすると、Org全体の**sharing recalculation**が発生します。非同期で数分から数時間かかることがあります。大規模なOWD変更は、計画したメンテナンス時間内に実施してください。
:::

:::predict CFOがSales VPより上位のRoleにいるため、全OpportunityをReadできます。HRが所有する機密カスタムオブジェクト`Executive_Bonus__c`を追加し、Role Hierarchyを通じてHRより上位のマネージャーには一切見せたくありません。このオブジェクトで何を設定しますか。
SetupのQuick Findで `Sharing Settings` を検索して **Sharing Settings** を開き、**Organization-Wide Defaults** の **Edit** から`Executive_Bonus__c`の**Grant Access Using Hierarchies**をオフにします。これでカスタムオブジェクトのRole Hierarchyによる縦方向の継承を止められます。標準オブジェクトでは常に有効です。
:::

## 共有設計を明確に記録する

主要オブジェクトごとにInternal OWD、External OWD、有効なSharing Rule、使用するPublic Groupを記した1ページの表を管理します。監査人に「Opportunityレコードを誰が閲覧できますか」と聞かれたら、OWDから上位レイヤーへどの経路で共有されるかをすぐに説明できます。

## Public Group、Queue、Territory Managementを理解する

管理しやすい**Sharing Rule**は**Public Group**から設計します。SetupのQuick Findで `Public Groups` を検索して **Public Groups** を開き、チーム単位でメンバーを管理します。四半期ごとにチームが変わる10人を個別に指定したRuleを作る代わりに、Role、Roles and Subordinates、他のPublic Group、個々のUserをまとめます。Sharing Rule、Report Folder、List View、Calendar共有では、そのGroupを再利用します。

**Public Group**と**Queue**は役割が異なります。

- **Public Group**はSharing Rule、Folder、List View、Manual Sharingなど、共有と可視性に使います。**レコードOwnerにはなれません**。
- **Queue**はLead、Case、Task、カスタムオブジェクトの**レコード所有と作業ルーティング**に使います。Queue Memberが**Change Owner**を選ぶか作業を受け取るまで、レコードのOwnerはQueueです。

Enterprise Healthcare NortheastとFederal Mid-Marketのように、複雑でmatrix型のB2B営業組織では、**Enterprise Territory Management**を使うと、Role Hierarchyとは別に地理や業界のTerritoryへAccountとOpportunityを割り当てて共有を拡張できます。

## Sandboxで大きなOWD変更を安全に計画する

`Account`と`Opportunity`を`Public Read/Write`から`Private`へ移すなど、**OWDを厳しくする変更**はSalesforceで影響の大きい管理作業です。本番のSharing Settingsを変える前に次を行います。

1. **連携とレポート依存関係を洗い出す**: ヘッドレスAPIユーザー、Middleware Account、役員Dashboardの**Running User**が、OWD変更後も必要なレコードを閲覧できることを確認します。
2. **Full Copy SandboxでSharing Ruleを構築・検証する**: 必要な**Public Group**、**Owner-based Sharing Rule**、**Criteria-based Sharing Rule**を先に作成します。Sales Rep、Sales Manager、SE、Support Agent、Partner Managerとしてログインし、許可される範囲とブロックされる範囲を確認します。
3. **メンテナンス時間を伝える**: 想定される**sharing recalculation**時間を業務責任者に知らせ、再計算完了後に重要な**ReportとDashboard**を検証します。
4. **正確なRollback手順を記録する**: 変更Ticketを実施する前に、以前のOWD設定とSharing RuleのScreenshotまたはMetadata Exportを保管します。

年次の**Access & Sharing Review**をAdmin Calendarに設定し、部門責任者にすべてのPublic Group、Sharing Rule、`View All`/`Modify All` Permission Setを確認してもらいます。最小権限のOWD基準と定期レビューを組み合わせることで、SOC 2、ISO、顧客のセキュリティ質問票に継続的に備えられます。

新しい地域子会社をオンボードするときは、Roleごとに場当たり的なGrantを作るのではなく、既存の**Public Group**と**Sharing Rule**のTemplateを再利用します。

:::exam-lens CRUD/FLSとレコード共有を分けて診断する
アクセス障害は2層に分けて調べます。**Profile / Permission Set**はオブジェクトCRUDとField-Level Securityを制御し、**OWD / Role Hierarchy / Sharing Rule / Team / Manual Sharing**は特定行の可視性を制御します。`View All`/`Modify All`は共有を迂回し、カスタムオブジェクトでは**Grant Access Using Hierarchies**をオフにできます。
:::
