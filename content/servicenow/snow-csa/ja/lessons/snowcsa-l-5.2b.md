---
id: snowcsa-l-5.2b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.2]
lang: ja
title: "ACL: テーブル、フィールド、操作の評価"
summary: "ACLを対象と操作ごとに設計し、既定拒否を適用して、許可または拒否される利用者を判断します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-security/access-control/access-control-rules.html
    title: "Access Control Lists (ACLs) (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["restrict access to data by requiring users to pass a set of requirements"]
  - url: https://www.servicenow.com/docs/r/platform-security/access-control/exploring-access-control-list.html
    title: "Explore Access Control Lists (ServiceNow Docs)"
    checked: 2026-12-17
    expect: ["the conditions required to access the object"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief セキュリティ エスカレーション: Service Desk担当者（`itil`）はIncidentを開いて`short_description`を編集できますが、`work_notes`は読み取り専用です。同時に、社内HRケースを本来見られないユーザーへカスタム レポートが公開されています。どちらも**Access Control List（ACL）**（`sys_security_acl`）を調べ、テーブル単位の行アクセスとフィールド単位の列アクセスを分けて直します。
:::

## ACLの評価方法

ACLはフォーム、リスト、Workspace、レポート、REST APIなどで行または列へのアクセスを制御します。ルールは**Type**（例:`record`、`rest_endpoint`）、**Object**（テーブルまたは`table.field`）、**Operation**（`create`、`read`、`write`、`delete`、`list_edit`、`report_on`、`execute`）に対して設定します。該当ACLが許可しなければ既定で拒否されます。アプリケーション メニューのロールがあっても、データアクセスが自動的に許可されるわけではありません。

1つの**Allow-If**ルール内では、設定された条件はすべてANDです。ユーザーが必要なロールまたはSecurity Attributeを持つこと、Conditionを満たすこと、Advancedスクリプトが`answer = true`を返すことを確認します。いずれかが偽なら、そのルールは失敗です。同じObjectとOperationに複数のAllow-Ifがある場合、いずれか1つの成功でその段階を通過できます。**Deny-Unless**ルールが失敗すると、別のAllow-Ifが許可しても拒否されます。**Admin overrides**が有効なら`admin`は条件等を迂回できます。テスト時にこの設定を確認します。

## テーブルACLとフィールドACL

特定列（例:`incident.work_notes`）を読んだり書いたりするには、**テーブルACLとフィールドACLの両方**を通過します。各段階でServiceNowは具体的なルールから一般的なルールへ調べます。

| 段階 | 対象名の例 | 制御対象 | 拒否時の症状 |
|---|---|---|---|
| **テーブル（行）** | `incident`（None）→`task`（None）→`*`（None） | 行をリスト、フォーム、レポート、APIで見られるか、変更できるか | Security constraintsで行が除外、または保存不可 |
| **フィールド（列）** | `incident.work_notes`→`incident.*`→`task.work_notes`→`task.*`→`*.*` | 許可された行の特定列を読めるか、編集できるか | レコードは開くが特定フィールドだけ非表示または読み取り専用 |

`incident`（None）は行のテーブルACLで、`incident.*`はより具体的なフィールドACLがない列を対象にするワイルドカードです。特定の`incident.work_notes` ACLがあれば、そのルールがフィールド段階で評価されます。まずテーブルアクセス、次にフィールドアクセスの順に調べます。テーブル`write`に失敗した人に、フィールド`write`だけ追加しても書き込みは許可されません。HRケースのレポート漏えいなら、列のレイアウト変更より先にテーブルの`read`と`report_on`を確認します。

## Incident ACLの演習

次のACLを切り替えてテストを実行します。テーブルとフィールドの両方が必要な理由、広すぎるルールが情報を漏らす仕組みを確認してください。

```oca-lab
{
  "id": "snowcsa-l-5-2b-acl-policy",
  "type": "policy",
  "title": "ServiceNow ACL評価: Incidentテーブルとwork_notes",
  "prompt": "以下のACLを切り替え、itil_agentがIncidentを読み書きしwork_notesを更新できるようにします。callerは自分のIncidentを読めますが、work_notesの書き込みとIncident削除は拒否されます。",
  "trademark": "Simulated ServiceNow ACL policy exercise. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "rules": [
    {
      "id": "acl-inc-read-itil",
      "effect": "ALLOW",
      "subject": "itil_agent",
      "action": "read",
      "resource": "incident",
      "enabled": true
    },
    {
      "id": "acl-inc-read-caller",
      "effect": "ALLOW",
      "subject": "caller",
      "action": "read",
      "resource": "incident",
      "enabled": true
    },
    {
      "id": "acl-inc-write-itil",
      "effect": "ALLOW",
      "subject": "itil_agent",
      "action": "write",
      "resource": "incident",
      "enabled": true
    },
    {
      "id": "acl-worknotes-write-itil",
      "effect": "ALLOW",
      "subject": "itil_agent",
      "action": "write",
      "resource": "incident.work_notes",
      "enabled": false
    },
    {
      "id": "acl-worknotes-write-caller-leak",
      "effect": "ALLOW",
      "subject": "caller",
      "action": "write",
      "resource": "incident.work_notes",
      "enabled": true
    },
    {
      "id": "acl-inc-delete-admin",
      "effect": "ALLOW",
      "subject": "admin",
      "action": "delete",
      "resource": "incident",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "ITIL担当者がIncidentを読む",
      "subject": "itil_agent",
      "action": "read",
      "resource": "incident",
      "expect": "ALLOW",
      "explain": "テーブルのread ACLによりitil_agentはIncident行を閲覧できます。"
    },
    {
      "label": "ITIL担当者がincident.work_notesを更新する",
      "subject": "itil_agent",
      "action": "write",
      "resource": "incident.work_notes",
      "expect": "ALLOW",
      "explain": "acl-worknotes-write-itilを有効にすると担当者のフィールド書き込みが戻ります。"
    },
    {
      "label": "callerが自分のIncidentを読む",
      "subject": "caller",
      "action": "read",
      "resource": "incident",
      "expect": "ALLOW",
      "explain": "セルフサービスのcallerは自分のIncidentをテーブルレベルで読めます。"
    },
    {
      "label": "callerが内部work_notesを書こうとする",
      "subject": "caller",
      "action": "write",
      "resource": "incident.work_notes",
      "expect": "DENY",
      "explain": "acl-worknotes-write-caller-leakを無効にすると内部work notesは既定拒否になります。"
    },
    {
      "label": "ITIL担当者がIncidentを削除しようとする",
      "subject": "itil_agent",
      "action": "delete",
      "resource": "incident",
      "expect": "DENY",
      "explain": "deleteは独立した操作です。既定拒否によりadminだけに制限されます。"
    }
  ]
}
```

合格と失敗の両方を読みます。`acl-worknotes-write-itil`を有効にすると担当者のフィールド書き込みが戻ります。`acl-worknotes-write-caller-leak`を無効にするとcallerによる内部メモ編集を防げます。各CRUD操作は独立しているため、`delete`はadminに限定されたままです。条件が明示的にアクセスを遮断すべき場合、Allow-IfとDeny-Unlessを組み合わせる設計もあります。

## 運用、`security_admin`、拒否を既定とする監査

- **`security_admin`を有効化してから変更**: `admin`でも、ユーザー プロファイル メニューから高セキュリティ ロールを有効化しないと`sys_security_acl`を作成、編集、削除できません。有効セッションは短時間でタイムアウトします。
- **操作は独立**: `read`は`write`を意味せず、`write`は`delete`や`create`を許可しません。リスト内編集には`write`に加えて`list_edit`が必要です。レポート列やリスト ビルダーは`report_on`、`add_to_list`も評価します。監査履歴を保つため`delete`は狭く制限します。
- **空のACLをなくす**: ロール、条件、スクリプトが空のAllow-Ifは、認証済みユーザー全員に通る場合があります。`sys_security_acl`を監査します。
- **ACLとQuery Business Ruleを区別**: ACLで読めない行はリストから除外され、除外件数が表示されます。Before Query Business RuleはSQL前に条件を加えて表示や速度を補助できますが、REST、レポート、直接アクセスを守る正式な制御はACLです。
- **Debug Security RulesとAccess Analyzerを使う**: `TEST`で**System Security > Debugging > Debug Security Rules**を有効にし、通るべき利用者と拒否されるべき利用者をImpersonateします。評価された`record/incident/read`や`record/incident.work_notes/write`のどの条件で失敗したかを確認します。

次の例は、変更前に`incident.work_notes`の有効ACLと操作を調べます。

```javascript
// Audit active ACL rules targeting incident.work_notes by operation
var acl = new GlideRecord('sys_security_acl');
acl.addQuery('name', 'incident.work_notes');
acl.query();
while (acl.next()) {
  gs.info('operation=' + acl.getValue('operation') +
    ' active=' + acl.getValue('active') +
    ' admin_overrides=' + acl.getValue('admin_overrides'));
}
```

:::warning 拒否ケースも必ずテストする
`admin`や`itil`だけでACLを試すと、許可される側しか検証できません。`Admin overrides`が条件の誤りを隠すこともあります。サブプロダクションで`itil`を持たないcallerをImpersonateし、リスト、フォーム、レポート、Table APIで拒否が保たれることも確認します。
:::

:::predict `incident.work_notes`のフィールド`write` ACLは`itil`を要求し、ConditionとScriptは空です。ユーザーはこのフィールドACLを通過しますが、テーブル`incident`（None）の`write` ACLに失敗しています。`work_notes`を編集できますか。
**できません。** フィールド書き込みにはテーブル（`incident` None）とフィールド（`incident.work_notes`）の両方の`write` ACLを通過する必要があります。
:::

:::exam-lens CSA Access Control Listの確認点
- 1つのAllow-IfではRole、Security Attribute、Condition、ScriptはANDです。同一Object/Operationの複数Allow-If間はORですが、Deny-Unlessが拒否する場合があります。
- フィールドアクセスにはテーブルACLとフィールドACLの両方が必要です。各段階で具体的な対象から一般的な対象へ評価します。
- ACL変更時は`security_admin`を有効化し、テスト時に`Admin overrides`を確認します。
- `TEST`でDebug Security RulesとImpersonationを使い、許可される利用者と拒否される利用者の両方を確認します。
:::
