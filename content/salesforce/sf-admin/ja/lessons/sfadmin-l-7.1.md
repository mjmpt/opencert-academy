---
id: sfadmin-l-7.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-7.1]
lang: ja
title: "Flow Builder による宣言的自動化"
summary: "Flow Type の選び方、Before-Save と After-Save の最適化、バルク安全設計、Subflow、Flow Trigger Explorer を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/flow-basics/meet-flow-builder
    title: "Meet Flow Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Meet Flow Builder", "elements, connectors, and resources"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management
    title: "Cert Prep Data and Automation (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Platform Administrator: Data and Automation", "Practice Data and Analytics Management"]
  - url: https://help.salesforce.com/s/articleView?id=flow_trigger_explorer.htm&language=en_US&type=5
    title: "Manage Record-Triggered Flows (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Flow Trigger Explorer", "object", "trigger order"]
  - url: https://help.salesforce.com/s/articleView?id=platform.automation_about_settings.htm&language=en_US&type=5
    title: "Process Automation Settings (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Process Automation Settings", "Deploy processes and flows as active"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 自動化チケット: Workflow Rule と Process Builder を Flow Builder に集約する
サポートチームでは、3 件の旧 Workflow Rule と 1 件の Process Builder が Case の既定値を設定し、Escalated Case のフォローアップ Task を作成し、マネージャーへメールを送っています。新しい Workflow Rule と Process Builder は作成できないため、管理者は **Flow Builder** に移行します。要件ごとに **Flow Type** と **Optimization mode**（**Fast Field Updates** または **Actions and Related Records**）を選び、200 件単位の投入でもガバナ制限を超えない設計にしてください。
:::

## Flow Builder は宣言的自動化の実行基盤

**Flow Builder** のキャンバスは、処理を表す **Elements**、実行順を結ぶ **Connectors**、値を保持・加工する **Resources** で構成されます。Elements には、ユーザーとの対話を担う Screens や Actions、分岐を作る Decisions、値を割り当てる Assignments、反復処理の Loops、レコードを読む Get Records、作成・更新・削除を行うデータ要素があります。失敗時の **Fault path** も Connector で明示します。変数、数式、定数、Text Template、レコードコレクションは Resources として使います。

| Flow Type | 起動条件 | 主な用途と判断例 |
|---|---|---|
| **Record-Triggered Flow** | レコードの作成、更新、削除 | Case の同一レコード項目更新、子 Task 作成、通知。保存イベントに結び付く処理に使う |
| **Screen Flow** | ボタン、Quick Action、Lightning ページからのユーザー操作 | オンボーディング確認や返金申請など、利用者に順番に入力させるウィザード |
| **Schedule-Triggered Flow** | 設定した日時や繰り返しスケジュール | 夜間整理、保証期限前の通知など、特定レコード群を定期処理する |
| **Autolaunched Flow (No Trigger)** | 別 Flow、Apex、REST API などから呼び出し | 複数の自動化で再利用する共通ロジック。画面入力は不要 |
| **Platform Event-Triggered Flow** | Platform Event の受信 | 外部連携などから届いたイベントを起点とする非同期処理 |

## Record-Triggered Flow の Before-Save と After-Save を選ぶ

Record-Triggered Flow の **Optimize the Flow for** は、処理対象が起動レコード自身か、関連レコードや外部アクションかで決めます。Before-Save の **Fast Field Updates** は `$Record` の項目値だけを整える用途です。After-Save の **Actions and Related Records** は、保存後に関連レコードやアクションを扱います。

```oca-walkthrough
{
  "id": "sfadmin-l-7-1-flow-lifecycle",
  "mode": "flow",
  "platform": "Salesforce Flow Builder",
  "title": "Record-Triggered Flow の実行モード",
  "caption": "Fast Field Updates(Before-Save)、Actions and Related Records(After-Save)、Asynchronous Path の使い分け。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce and Flow Builder are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "entry", "label": "Entry Conditions", "sub": "Filter tightly"},
    {"id": "before", "label": "Fast Field Updates", "sub": "Before-Save (same record)"},
    {"id": "after", "label": "Actions & Related", "sub": "After-Save (other records)"},
    {"id": "async", "label": "Async / Scheduled", "sub": "Callouts & delayed paths"}
  ],
  "steps": [
    {"label": "1. Entry 条件", "note": "厳しい入口条件(例: IsChanged = True かつ Status = Escalated)で不要な起動を防ぎます。", "activeNodes": ["entry"]},
    {"label": "2. Fast Field Updates", "note": "DB 保存前に実行され、追加 DML なしで $Record の項目を高速更新します。", "activeNodes": ["before"]},
    {"label": "3. Actions & Related Records", "note": "DB 保存後に実行されます。関連レコード作成、Email Alert、Subflow 呼出に必須です。", "activeNodes": ["after"]},
    {"label": "4. Asynchronous Path", "note": "コミット後の別トランザクションで実行され、外部 HTTP コールアウトや重い処理に必要です。", "activeNodes": ["async"]}
  ]
}
```

同一 Case の `Urgent_Review__c` や既定 Owner など、起動レコードの値だけを設定するなら **Fast Field Updates (Before-Save)** を選びます。専用の Update Records による追加 DML を避けられるため、After-Save より効率的です。一方、保存後に子 Task を作成する、関連レコードを更新する、Email Alert を送る、Chatter に投稿する、承認を申請する、Subflow を呼び出す場合は **Actions and Related Records (After-Save)** が必要です。新しい `$Record.Id` が必要な処理も保存後に行います。外部 HTTP callout のように応答を待たせたくない処理は Asynchronous Path を検討します。

## Data Loader の一括投入に耐える Flow を設計する

画面から 1 件ずつ試して動いた Flow でも、Data Loader が 200 件を更新すると失敗することがあります。次の設計でトランザクションの回数を抑えます。

1. `Get Records`、`Create Records`、`Update Records`、`Delete Records` を **Loop の中に置かない**でください。Loop では Assignment で変更対象を Collection Variable に追加し、Loop が終わってからまとめて DML を 1 回実行します。1 トランザクションの例として SOQL 100 回、DML 150 回というガバナ制限があり、ループ内 DML は簡単に上限へ達します。
2. Start の **Entry Conditions** を絞ります。`Only when a record is updated to meet the condition requirements` を使えば、関係のない編集のたびに同じ処理を再実行する事態を抑えられます。
3. 同じオブジェクトとトリガー種別のRecord-Triggered Flowが複数ある場合、Setupの **Flow Trigger Explorer** でオブジェクトとCreated、Updated、Deletedのトリガーを選びます。Before-Save、After-Save、非同期パスを確認し、**Edit Order** で並べ替えます。標準Flowは他のFlowとの順序を確認できますが並べ替えできません。Flow Templateから作成したRecord-Triggered Flowは一覧に出ない場合があるため、Flows一覧やリリース記録も確認します。

:::warning Loop 内で DML を繰り返すと、保存全体がロールバックされる
160 件の Opportunity Line Item を Loop で処理し、そのたびに `Update Records` を実行すると、DML 151 回目で `Too many DML statements: 151` となる可能性があります。利用者の保存も失敗するため、レコードを Collection Variable に積み、Loop の後にまとめて更新してください。
:::

:::predict Case の `Priority` が `High` に変わったとき、同じ Case の `Urgent_Review__c = true` を設定したい。どちらの Optimization mode を使いますか。
**Fast Field Updates (Before-Save)** を選びます。変更対象は起動した Case 自身の `$Record` だけで、関連レコード作成やアクションはありません。保存前に値を整えることで追加の Update DML と再実行を避けられます。Follow-up Task やメールも必要なら、After-Save の別処理として設計します。
:::

## Flow Version とデプロイを安全に管理する

有効化済み Flow をそのまま編集するのではなく、新しい **Version** を作成します。変更版は Draft で保存されるため、入力条件、Fault path、境界値をテストしてから有効化します。Change Set や SFDX で Flow を本番へ配備すると、通常は非アクティブ状態で入る設定もあります。デプロイ時の有効化動作は Process Automation Settings と Apex test coverage の要件に左右されるため、変更計画で確認してください。既存の Version を本番で直接上書きする前提にしないことが重要です。

## Subflow と Flow Tests を使って保守しやすくする

5 つの Flow に同じ通知やエラーログ処理をコピーすると、修正のたびに変更漏れが起きます。共通処理を **Autolaunched Flow (No Trigger)** にまとめ、親 Flow から **Subflow** 要素で呼び出します。修正箇所を一つにでき、呼び出し元のロジックも読みやすくなります。

金額や所有者を変更する重要な Record-Triggered Flow には、Flow Builder 内の **Flow Tests** を用意します。代表的な入力レコードで期待する項目値をアサートし、Version 2 を有効化する前に回帰を検知します。サンプル入力での Flow Test は、実際の 200 件 Data Loader 投入を再現するものではありません。バルク性能も Sandbox で別途検証してください。

命名は `RT_` (Record-Triggered)、`SCR_` (Screen)、`SCH_` (Schedule-Triggered)、`SUB_` (Subflow) のようにそろえます。Start と Decision outcome の **Description** には、ルールの業務上の理由とチケット番号を記します。Sandbox と本番で異なる `005` や `012` などの Salesforce ID を Flow に埋め込まないでください。Queue、Record Type、Custom Metadata Type は `Get Records` などで実行時に特定します。Get Records が空のときは Decision で null を判定してから項目を参照します。Version notes には変更点と理由を短く記し、レビュー担当者が v4 と v5 の差を判断できるようにします。

## Flow 移行とデプロイのチェックリスト

Workflow Rule や Process Builder の移行では、既存動作を一つずつ棚卸しします。

1. 起動条件、即時項目更新、時間依存アクション、Email Alert、Task 作成を一覧にします。予定時刻で実行されていた処理を見落とさないでください。
2. 同じレコードの既定値は Before-Save Flow、子レコードやメール、Subflow は After-Save Flow に分け、入口条件を明確にします。
3. Sandbox で Fault path、Flow Tests、null 値、境界値、200 件の Data Loader 更新を確認します。
4. 本番の同じ変更ウィンドウ内で、検証済み Flow を有効化し、旧 Workflow Rule と Process Builder を無効化します。切替後の 48 時間は **Paused and Failed Flow Interviews** を確認し、Task の二重作成や通知の重複がないことを見ます。

各リリース後に **Flow Trigger Explorer** でAccount、Opportunity、Caseを選び、Created、Updated、DeletedごとのFlowとTrigger Orderを確認します。Flow Template由来のものは表示対象外となることがあるため、Flows一覧とリリース記録も照合します。順序とEntry Conditionsが明確なら、保存の重複処理を見つけやすくなります。

:::exam-lens Fast Field Updates、Actions and Related Records、バルク化を区別する
同一レコード項目の更新は **Before-Save (Fast Field Updates)**、子レコード・メール・承認は **After-Save (Actions and Related Records)**、外部 callout は **Asynchronous Path** を候補にします。Loop 内で SOQL/DML を繰り返さず、Flow Trigger Explorer で同一オブジェクトの実行順を調べます。
:::
