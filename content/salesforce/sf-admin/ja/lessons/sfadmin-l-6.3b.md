---
id: sfadmin-l-6.3b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.3]
lang: ja
title: "レコードアクセスと共有障害のトラブルシューティング"
summary: "4 段階のアクセス診断手順、CRUD と共有の積集合ルール、Sharing Hierarchy、FLS、外部アクセス診断を解説します。"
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
    expect: ["Sharing Settings", "Organization-Wide Defaults", "Private"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 「Accountを編集できずMargin項目も見えない」というアクセス障害
四半期決算中に、2件のアクセスTicketがAdminキューへ入りました。Ticket A: 地域営業担当者はAcme CorpのAccountを開けますが、編集するとエラーになり、カスタム項目`Discount_Approval__c`も見えません。Ticket B: Partner Managerは同じ`Sales Team` Public Groupに所属する同僚のOpportunityを見られるはずだと主張しますが、検索やReportにDealが出てきません。**Sharing Hierarchy**、**Profile/Permission Set**、**FLS**を使ってレイヤーごとに診断します。
:::

## すべてのアクセスTicketに使う4段階の診断手順

Ticketを閉じるために無作為に`Modify All`を付けてはいけません。広いゲートから狭いゲートへ、次の順で確認します。

1. **Object CRUD（Profile + Permission Set）**: そのオブジェクトに`Read` / `Create` / `Edit` / `Delete`があるか。Profileと割り当てられたPermission Setすべてで`Edit`が無効なら、どのSharing Ruleを追加してもレコードは編集できません。
2. **レコード共有（Sharing Hierarchy）**: Adminとして対象レコードを開き、Lightningで**Sharing Hierarchy**をクリックします。そのレコードにアクセスできるUserとGroup、その理由（`Owner`、`Role Hierarchy`、`Sharing Rule`、`Account Team`、`Manual Share`）を確認します。
3. **Field-Level Security（FLS）とPage Layout / Dynamic Forms**: レコードを開けて編集できるのに特定項目だけが非表示またはRead Onlyなら、ProfileとPermission SetのFLS（`Read` / `Edit`）を調べます。次にPage LayoutのRead Only設定やDynamic Formsの表示条件を確認します。
4. **Session / License / Record Type / Restriction Rule**: User Licenseが対象オブジェクトを許可するか、ProfileまたはPermission Setに対象**Record Type**が割り当てられているか、**Restriction Rule**がレコードを除外していないかを確認します。

| 利用者の症状 | 最初に確認する項目 | 不足している可能性が高いGrant |
|---|---|---|
| 「オブジェクトのTabがない」「Insufficient Privileges」 | Object CRUD + Tab Settings | Profile/Permission Setの`Read`不足、またはTab Hidden |
| 「他のDealは見えるが、このレコードだけ見えない」 | そのレコードの**Sharing Hierarchy** | Owner、Role、Sharing Rule、Team Membershipのいずれか不足 |
| 「Accountは読めるのにEditが失敗する」 | 実効権限の積集合 | Object `Edit`不足、または共有が`Read Only` |
| 「レコードは編集できるが項目がない、またはロックされている」 | **FLS** + Page Layout + Dynamic Forms | その項目の`Read` / `Edit` FLS不足 |
| 「画面では項目が見えるのにReportでは空欄」 | FLSとReport Type | Custom Report Typeに項目がない、またはRead FLS不足 |

## 実効Edit権限における積集合ルール

Salesforceの重要な原則は、**レコードに対する実効アクセスは、Object Permission（CRUD）とRecord-Level Sharingのうち、より制限の強い結果になる**ことです。

- **Profile / Permission Set**が`Read`だけ（`Edit`なし）で、**Sharing Rule**が`Read/Write`を付与しても、実効権限は**`Read Only`**です。
- **Profile / Permission Set**に`Read/Edit`があり、OWDが`Public Read Only`で、さらに強い共有がない場合、Owner以外のレコードは**`Read Only`**です。
- 保存できるのは、Object CRUDの`Edit`とRecord Sharingの`Read/Write`の**両方**が許可されている場合だけです。

## シミュレーションLabでレコードアクセスとFLSを監査する

本番でアクセスを変更する前に、CRUD、Record Sharing、FLSがどのように連動するか確認します。

```oca-lab
{
  "id": "sfadmin-l-6-3b-access-audit",
  "type": "policy",
  "title": "Account 編集と Field-Level Security アクセスの診断",
  "prompt": "地域営業担当が Account を閲覧し担当 Account を編集でき、Margin_Percent__c を閲覧のみ(編集不可)でき、Delete は拒否される最小ルールを有効にしてください。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "rules": [
    {
      "id": "crud-account-read",
      "effect": "ALLOW",
      "subject": "regional_rep",
      "action": "account:Read",
      "resource": "Account",
      "enabled": true
    },
    {
      "id": "share-account-rw",
      "effect": "ALLOW",
      "subject": "regional_rep",
      "action": "account:Edit",
      "resource": "Account/Owned",
      "enabled": false
    },
    {
      "id": "fls-margin-read",
      "effect": "ALLOW",
      "subject": "regional_rep",
      "action": "field:Read",
      "resource": "Account.Margin_Percent__c",
      "enabled": false
    },
    {
      "id": "legacy-delete-account",
      "effect": "ALLOW",
      "subject": "regional_rep",
      "action": "account:Delete",
      "resource": "Account",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "担当者が割当済み Account レコードを開く",
      "subject": "regional_rep",
      "action": "account:Read",
      "resource": "Account",
      "expect": "ALLOW",
      "explain": "Object Read とレコードアクセスにより Account を開けます。"
    },
    {
      "label": "担当者が割当済み Account の BillingPhone を編集する",
      "subject": "regional_rep",
      "action": "account:Edit",
      "resource": "Account/Owned",
      "expect": "ALLOW",
      "explain": "Object Edit CRUD と Owner Read/Write 共有の両方が必要です。"
    },
    {
      "label": "担当者が Account.Margin_Percent__c を閲覧する",
      "subject": "regional_rep",
      "action": "field:Read",
      "resource": "Account.Margin_Percent__c",
      "expect": "ALLOW",
      "explain": "Edit FLS を付けずに Margin_Percent__c の Read FLS を有効化します。"
    },
    {
      "label": "担当者が Account レコードを削除しようとする",
      "subject": "regional_rep",
      "action": "account:Delete",
      "resource": "Account",
      "expect": "DENY",
      "explain": "担当者が Account を削除できないよう旧 Delete ルールを無効化します。"
    }
  ]
}
```

## 暗黙共有、View All / Modify Allに注意する

監査時に起きる「不思議なアクセス」には、次の挙動が関係します。

- **Implicit Sharing**: 子の`Opportunity`または`Case`を所有する、あるいは共有されているUserは、その親`Account`に自動的に**Read**アクセスを得ることがあります。反対に、Role設定によってはAccount Ownerが子のContact、Opportunity、Caseにも自動アクセスできます。
- オブジェクトレベルの**`View All` / `Modify All`**とシステムレベルの**`View All Data` / `Modify All Data`**は、OWD、Role Hierarchy、Sharing Rule、Teamの制御をすべて**迂回**します。System Administratorと審査済みIntegration Userだけに限定してください。

:::warning Login Asを使わないAdmin検証は実際の制限を確認できない
自分のSystem Administrator Sessionでアクセス修正を検証しないでください。コンプライアンス上許可される場合は**Administrators Can Log in as Any User**を有効にし、対象Userの横にある**Login**をクリックします。失敗していた操作が成功することと、制限されるべき隣接操作が引き続き拒否されることの両方を確認します。
:::

:::predict RepのProfileにはOpportunityの`Read`と`Edit`があり、Opportunity OWDは`Private`です。Repは、同僚OwnerのEMEA Opportunityに`Read Only`を付ける**Sharing Rule**の対象です。このOpportunityを編集できますか。
いいえ。実効権限はObject CRUDとRecord Sharingの積集合です。ProfileではOpportunityオブジェクトの`Edit`が許可されていますが、Sharing Ruleが対象レコードを`Read Only`として共有するため編集できません。
:::

## Sharing Hierarchyの根拠を添えてTicketを閉じる

Ticketには**Sharing Hierarchy**の理由、更新したPermission SetまたはGroup、Login Asで検証した時刻を記録します。証拠が残れば、次のSOC 2監査でも同じ調査をやり直さずに済みます。

## Sharing Tableの構造を確認し、過剰な修正を避ける

決算中に急いでいるAdminは、Profileで`Modify All`を有効にしたり、必要なAccountだけでなくRoleを`VP of Sales`へ上げたりしたくなることがあります。どちらも避けます。

- Accountに`Modify All`を与えると全Regionの顧客契約を削除、または一括編集でき、SOC 2監査に直ちに抵触します。
- Repを**Role Hierarchy**で上げると、必要な1つのAccountだけでなく、階層下にある全員のPrivate Dealが見えるようになります。

失敗したGateに合わせて修正します。

- Object Tab / CRUD不足 → 対象を絞った**Permission Set**を追加します。
- 単一項目の不足 → Permission Setで必要な`Read`（または`Edit`）**FLS**を付与します。
- 特定Account/Opportunityだけアクセスできない → **Account/Opportunity Team**に加えるか、**Manual Share**します。
- RegionやSegmentに該当する全レコードへアクセスできない → **Public Group**のMembershipまたは**Criteria-based Sharing Rule**を調整します。

もう1つ、**Record Type**の症状があります。既存Opportunityは編集できるのに特定タイプのOpportunityを**New**で作成できない場合、ProfileとPermission Setの**Record Type Assignment**を調べます。

## 外部アクセスとExperience Cloud共有を分けて確認する

顧客やPartner Portal（**Experience Cloud**）を運用しているOrgでは、外部Userが自分のCaseやContractを見られないというTicketが発生します。**External Organization-Wide Defaults**は**Internal Organization-Wide Defaults**と別に管理されます。SetupのQuick Findで `Sharing Settings` を検索して **Sharing Settings** を開き、**Organization-Wide Defaults** で外部アクセスを確認します。オブジェクトを公開共有する明示的な要件がない限り、External OWDは`Private`を維持します。

外部Userのレコードアクセスには**Sharing Set**（外部Userの`Contact.AccountId`とCaseまたはAssetの`AccountId`を対応付ける）、**Share Group**、**External Sharing Rule**を使うことがあります。Portal UserのTicketでは、**Community / Experience ProfileまたはPermission Set**、**External OWD**、**Sharing Set**の対応関係を確認します。Contact詳細から**Log in to Experience as User**を使って実際のUserとしてテストします。

部署やTerritoryを最近移ったUserについては、古い**Public Group Membership**、**Queue Membership**、以前のRoleの**Permission Set Assignment**という3つの残存設定を確認します。古い権限を外し、新しいRoleに必要な範囲だけを残します。

:::exam-lens Sharing HierarchyとCRUD + Sharingの積集合を使う
アクセス障害では、Object CRUD（**Profile / Permission Set**）とRecord Sharing（**Sharing Hierarchy**）の**両方**を確認します。`View All` / `Modify All`は共有を迂回し、**Implicit Sharing**により子レコードOwnerが親AccountをReadできる場合があり、1項目だけ見えない問題は**FLS**が原因のことがあります。
:::
