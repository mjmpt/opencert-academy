---
id: sfadmin-l-7.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-7.2]
lang: ja
title: "ガバナンス業務向け Approval Process と日付数式"
summary: "多段階 Approval Process、レコードロック、Recall、クローン更新、Delegated Approver、DATEVALUE() 数式を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/flow-basics/meet-flow-builder
    title: "Meet Flow Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Meet Flow Builder", "elements, connectors, and resources"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
  - url: https://help.salesforce.com/s/articleView?id=005298966&language=en_US&type=1
    title: "Salesforce Certified Platform Administrator Exam Guide (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Version: Exam questions align to Summer ’25", "Agentforce: 8%"]
  - url: https://help.salesforce.com/s/articleView?id=000386954&language=en_US&type=1
    title: "Unable to Add, Edit, Reorder or Delete Steps in an Active Salesforce Approval Process (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Clone the existing Approval Process", "deactivated"]
  - url: https://help.salesforce.com/s/articleView?id=platform.core_actions_recall_approval_submission.htm&language=en_US&type=5
    title: "Recall Approval Submission Action (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Recall Approval Submission", "In Progress"]
  - url: https://help.salesforce.com/s/articleView?id=approvals_create_recordeditability.htm&language=en_US&type=0
    title: "Specify Who Can Edit Locked Records in a Classic Approval Process (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Modify All Records", "assigned approver and admins"]
  - url: https://help.salesforce.com/s/articleView?id=approvals_create_submitters.htm&language=en_US&type=0
    title: "Specify Who Can Submit Records to a Classic Approval Process (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Allow submitters to recall approval requests", "submitters can recall their approval requests"]
  - url: https://help.salesforce.com/s/articleView?id=platform.automate_automated_approvals_considerations_migrating_from_legacy_approval_processes.htm&language=en_US&type=5
    title: "Considerations for Migrating from Approval Processes (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Approval Admin system permission", "in-progress approval"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ガバナンスチケット: ロック機能付き多段階値引き承認
15% 超の値引きをマネージャー、25% 超はさらに VP 承認とする 2 段階 **Approval Process** を構築し、申請中のレコードロック、**Email Templates**、および承認日数計算数式を整備してください。
:::

## Approval Process の 4 フェーズ

このレッスンは Summer ’25 試験ガイドで扱う **Classic Approval Process** のモデルです。Salesforce には別の新しい仕組みとして **Flow Approval Processes** もあります。Classic のロック、Recall、アクション設定を Flow Approval Process へそのまま当てはめず、プロセスタイプごとの公式手順を確認してください。

```oca-walkthrough
{
  "id": "sfadmin-l-7-2b-approval-process",
  "mode": "flow",
  "platform": "Salesforce Approvals",
  "title": "多段階 Approval Process ライフサイクル",
  "caption": "Opportunity が Entry 条件、初期ロック、順次承認ステップ、最終アクションへ進む流れ。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "entry", "label": "Entry Criteria", "sub": "Discount > 15%"},
    {"id": "init", "label": "Initial Submission", "sub": "Lock record + Pending"},
    {"id": "steps", "label": "Approval Steps", "sub": "Manager -> VP Sales"},
    {"id": "final", "label": "Final Actions", "sub": "Approved / Rejected"}
  ],
  "steps": [
    {"label": "1. Entry 条件確認", "note": "申請クリック(または Flow 起動)時に Entry 条件(例: Discount__c > 0.15)を確認します。", "activeNodes": ["entry"]},
    {"label": "2. Initial Submission Actions", "note": "既定でレコードを編集ロックし、Approval_Status__c = Pending を設定して最初の承認者へ通知します。", "activeNodes": ["init"]},
    {"label": "3. 多段階評価", "note": "Step 1 でマネージャー承認。25% 超なら Step 2 の VP へ進み、それ以下は自動スキップします。", "activeNodes": ["steps"]},
    {"label": "4. 最終/Recall アクション", "note": "最終承認で Approved を設定。却下時は担当者へ通知しロック解除して修正・再申請を可能にします。", "activeNodes": ["final"]}
  ]
}
```

## ロック、Recall、および停滞防止

| アクショングループ | 実行タイミング | 値引きチケットでの設定例 |
|---|---|---|
| **Initial Submission Actions** | 申請直後 | レコードロック、`Approval_Status__c = Pending` |
| **Step Approval/Rejection Actions** | 各ステップ判定後 | `Manager_Approved_Date__c` 刻印 |
| **Final Approval Actions** | 全必須ステップ承認後 | `Approved` 更新、通知、ロック維持(または解除) |
| **Final Rejection Actions** | 却下時 | `Rejected` 更新、通知、**ロック解除** |
| **Recall Actions** | 申請取り消し時 | `Draft` へ戻し**ロック解除** |

既定では、対象 Object の **Modify All Records** または **Modify All Data** 権限を持つ管理者がロック中のレコードを編集できます。Classic Approval Process の設定で、現在の承認者にも編集を許可できます。管理者に見える Profile だけで判断せず、Record Editability の設定と実際の権限を確認してください。

## 承認待ち日数を Date / Date/Time Formula で追跡する

Initial Submission Actions で `Submitted_Date__c = TODAY()`、Final Approval / Rejection Actions で `Decided_Date__c = TODAY()` を Field Update すると、`Decided_Date__c-Submitted_Date__c` で経過暦日を数値で算出できます。Pending 中の日数は `IF(ISPICKVAL(Approval_Status__c, "Pending"), TODAY()-Submitted_Date__c, NULL)` として、決定後は空欄にできます。`Date` と `Date/Time` を直接引かず、CreatedDate は `DATEVALUE(CreatedDate)` で `Date` に変換してから計算してください。

`Manager` 項目が空欄の新任者が申請すると失敗するため、**Delegated Approver** や共有 **Queues** を活用してください。承認日数計算では `Decided_Date__c-Submitted_Date__c` や `TODAY()-Submitted_Date__c` を使い、`Date/Time` 項目を `Date` と引く場合は必ず **`DATEVALUE(CreatedDate)`** で変換します。

:::warning Active な Approval Process のステップは追加・並替できない
Active な classic Approval Process のステップ構成は直接変更できません。先に現在のプロセスを **Deactivate** し、その後 **Clone** して非アクティブなコピーを編集します。進行中の申請は旧定義で続くため、影響を確認してから新バージョンを保存・有効化してください。
:::

:::predict 申請直後に顧客メールの誤記へ気付いた営業担当が取り下げたい場合、Approval Process 側でどの設定を有効化しておく必要がありますか。
**Classic Approval Process** で営業担当者が申請を取り消す必要がある場合は、**Allow submitters to recall approval requests** を有効にします。**Recall Actions** でロックを解除して状態を `Draft` に戻し、元の申請者でテストします。

**Flow Approval Process** では制御方法が異なります。Approval Admin システム権限があれば、進行中の承認を取り消せます。フローの **Recall Approval Submission** アクションは申請者を確認し、状態が `In Progress` または `Suspended` の申請を処理します。
:::

## すべての分岐を Sandbox の営業担当者と承認者でテストする

Guided **Screen Flow** や **After-Save Flow** の `Submit for Approval` アクションで申請漏れを防ぎ、Approval History 関連リストと `Process Instance` レポートで監査証跡を維持します。季節リリース後は必ず Sandbox で承認・却下・Recall・代理承認の各経路を再テストしてください。

テスト担当は本番と同等の一般営業ユーザーにします。`Discount__c = 0.12` は Entry Criteria に該当せず申請できないこと、`0.20` は Manager の Step 1 で承認後に Step 2 を通らないこと、`0.30` は Manager と VP の順に承認することを確認します。各ケースで申請メール、Pending 中のロック、却下時のロック解除、`Submitted_Date__c` と `Decided_Date__c` の更新、数式の日数を記録してください。画面の成功表示だけで終えず Approval History で実際の経路を照合します。

## 多段階ルーティング、承認者不在、監査履歴に対応する

四半期の締め前に承認者が休暇や退職で不在になると、申請は止まります。Manager と VP の User に **Delegated Approver** を設定し、共有レビューには `Legal Deal Desk Queue` や `Finance Discount Queue` のような Queue を使います。階層の Manager Lookup が空の新人ユーザーや、無効化済み承認者を含む経路も試し、`Missing Manager` や該当承認者なしのエラーを予防します。

Opportunity Lightning Record Page に **Approval History** 関連リストを見える位置へ置き、Home Page の **Items to Approve** も必要に応じて使います。Process Instance レポートでは、15% 超の承認済み値引きについて申請者、各段階の承認者、決定日数を追います。役員がチャットだけで例外承認する運用は監査記録を残しにくいため、標準 Approval Process に集約します。


承認者の不在も実データに近い条件で確認します。Manager が空欄のユーザー、Inactive になった旧承認者、代理承認者が割り当てられているユーザーをそれぞれ作り、申請時に正しいエラーまたは次の承認先になることを検証します。Queue を使う場合はメンバーが申請を開けることと、誰が承認したかが Approval History に残ることまで確認します。

## Approval Process を Flow Builder と安全に連携する

22% 値引きの Opportunity で担当者が申請ボタンを忘れないよう、Guided Screen Flow または条件付き After-Save Record-Triggered Flow から `Submit for Approval` を呼び出します。実行前に理由項目の入力と申請者 User の Manager 設定を確認し、条件に合わない場合は不足内容を画面へ返します。Email Alert にはレコードへの直接リンクを含め、VP が Salesforce Mobile App からも内容を確認できるようにします。

Sandbox QA では承認だけでなく却下、Recall、代理承認をテストします。Executive のメール返信承認を使う場合は Email Approval Response も確認します。Approval History を Lightning Record Page で見つけられるか、Recall 通知が承認者へ届くか、Process Instance のキューに何日も停滞した案件がないかを運用手順へ含めます。SLA の目標を定めて週次で確認し、四半期末でも案件が止まらないようにします。

:::exam-lens レコードロック、Recall、クローン、日付数式を押さえる
初期申請時の自動ロック、**Submitter Recall** の明示設定、Active プロセスの **Clone** 必須、`Manager` 階層連携、および **`DATEVALUE()`** による型変換を覚えてください。
:::
