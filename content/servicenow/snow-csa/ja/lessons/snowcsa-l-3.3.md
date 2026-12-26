---
id: snowcsa-l-3.3
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.3]
lang: ja
title: "タスクの管理: 割り当て、状態、task テーブル"
summary: "タスクベースのレコードがフィールドと状態をどのように共有するか、正しく作業を割り当てる方法、種類を混同せずにタスクリストを読み取る方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/visual-task-boards/r_TaskCards.html
    title: "Working with VTB cards (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Visual Task Board task cards can represent a personal task"]
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/table-relationships.html
    title: "Table relationships (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create relationships between tables by extending tables"]
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/r_ImportantTaskTableFields.html
    title: "Important fields (ServiceNow Docs)"
    checked: 2026-12-25
    expect: ["Watch list", "watch_list"]
  - url: https://www.servicenow.com/docs/r/platform-administration/t_CreateANotification.html
    title: "Create an email notification (ServiceNow Docs)"
    checked: 2026-12-25
    expect: ["notification recipients must have the appropriate notification"]
  - url: https://www.servicenow.com/docs/r/platform-security/access-control/access-control-rules.html
    title: "Access Control Lists (ACLs) (ServiceNow Docs)"
    checked: 2026-12-25
    expect: ["restrict access to data by requiring users to pass a set of requirements"]
  - url: https://www.servicenow.com/docs/r/api-reference/server-api-reference/c_GlideRecordAPI.html
    title: "GlideRecord (Global, ServiceNow Docs)"
    checked: 2026-12-26
    expect: ["setLimit", "addEncodedQuery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief キュー可視性チケット: エンジニアにインシデントと変更タスクの両方が割り当てられているのに、チーム キューには片方しか出ない
あるシニア エンジニアが未処理の Incident と Change Task の両方を担当していますが、フィルターが `incident` テーブルだけを参照しているためシフト リーダーのキューには Incident しか表示されません。さらに、`Assignment group` が空のまま個人に直接割り当てられた 3 件目のチケットは、どのチーム キューからも姿を消してしまいました。**`task` テーブルの継承階層**、**グループ優先の割り当て**、**状態（State）遷移**、および **Work notes と Additional comments の区別**を習得することで、これら 3 つの運用ギャップをすべて解消できます。
:::

## `task` テーブル階層が IT 業務を統合する仕組み

ServiceNow は割り当て可能なすべての IT 作業を、親テーブルである **`task` テーブルを拡張（Extend）した子テーブル**（`incident`、`problem`、`change_request`、`change_task`、`sc_request`、`sc_req_item`、`sc_task`）に格納します。

```oca-walkthrough
{
  "id": "snowcsa-l-3-3-task-hierarchy-flow",
  "mode": "flow",
  "title": "Task テーブルの継承、グループ優先ルーティング、およびコラボレーション対象者",
  "caption": "Incident、Problem、Change、Catalog Task の各テーブルが task から共通フィールドを継承する仕組み、Assignment Group と Assigned To で作業をルーティングする方法、Work Notes と Comments で閲覧者を分離する流れを確認します。",
  "trademark": "Original OpenCert Academy architectural diagram based on ServiceNow Task table documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "task", "label": "親: task テーブル", "sub": "Number, State, Priority, Group, Assigned to" },
    { "id": "child", "label": "拡張された子テーブル", "sub": "incident | problem | change_request | sc_task" },
    { "id": "assign", "label": "割り当てルーティング", "sub": "まず Assignment Group -> 次に Assigned To" },
    { "id": "collab", "label": "アクティビティ ストリーム", "sub": "Work Notes (社内) vs Comments (申請者)" }
  ],
  "edges": [
    { "from": "task", "to": "child" },
    { "from": "child", "to": "assign" },
    { "from": "assign", "to": "collab" }
  ],
  "steps": [
    {
      "active": ["task"],
      "label": "ステップ 1: 親の task テーブルが共通の作業管理フィールドを所有する",
      "note": "共通フィールド（Number、Active、State、Priority、Short description、Assignment group、Assigned to、Work notes、Additional comments、Watch list）は親 task テーブルに存在します。"
    },
    {
      "active": ["task", "child"],
      "label": "ステップ 2: 子テーブルが親フィールドを継承し、固有フィールドを追加する",
      "note": "Incident は Caller や Resolution code を追加し、Change は Risk や Planned start/end を追加します。task.list をクエリすると、拡張されたすべての作業タイプが 1 つの統合キューに一覧表示されます。"
    },
    {
      "active": ["assign"],
      "label": "ステップ 3: 必ず先に Assignment Group を設定し、その後で Assigned To を設定する",
      "note": "Assignment group を設定することでチーム キューでの可視性と SLA・レポート集計が保たれ、Assigned to はそのグループのメンバーに絞り込まれます。グループが空のまま個人へ割り当てないでください。"
    },
    {
      "active": ["collab"],
      "label": "ステップ 4: 社内向けの Work Notes と申請者向けの Additional Comments を分離する",
      "note": "内部の調査記録には Work notes を、顧客への報告には Additional comments を使います。配布リストを追加する前に、通知のプレビューで宛先を確認してください。"
    }
  ]
}
```

## 割り当てルール、状態遷移、コラボレーションの規律

| Task フィールド | 運用上の役割 | 運用と試験のルール |
|---|---|---|
| **`Assignment group`** | 所有する担当チーム | **最初に設定**します（手動、または **Assignment Rules** / Data Lookup 経由）。担当者が不在でもキューの可視性を保てます |
| **`Assigned to`** | 責任を持つ個々の担当者 | 選択した `Assignment group` のメンバーに絞り込まれます。`Assignment group` が空のまま個人だけを入れてはいけません |
| **`State`** | プロセスのライフサイクル段階（`New`、`In Progress`、`On Hold`、`Resolved`、`Closed`） | **SLA タイマー**（開始・一時停止・停止）、通知、KPI 指標を制御します。状態遷移にはプロセス上の根拠（Resolution code + notes など）が必要です |
| **`Work notes`** | 社内の技術的な調査・対応メモ | レコードとフィールドの ACL で、閲覧できる担当者を制限します |
| **`Additional comments`** | 顧客向けの進捗報告 | 申請者に表示されます。メール送信の有無は通知ルールで決まります |
| **`Watch list` / `Work notes list`** | 通知先の追加 | 顧客向けコメントと社内メモの各通知がどのリストを使用するか確認します |

### テーブル継承、Dictionary Overrides、親と子の挙動

`task` 継承ツリーの仕組みを理解すると、CSA 試験で問われやすいテーブル横断の細かなミスを防げます。

- **`task` 上の変更は下方へ波及する**: `task` に直接フィールドを追加したり、`task` レベルのビジネス ルール、ACL、Dictionary ラベルを変更したりすると、`incident`、`problem`、`change_request`、`sc_req_item` を含むすべての子テーブルへ自動的に影響します。
- **Dictionary Overrides（`sys_dictionary_override`）で子テーブルごとに調整する**: `change_request` や `problem` を壊さずに、`incident` だけに異なる既定の `State`、参照修飾子（Reference Qualifier）、または `Assigned to` の読み取り専用属性を適用したい場合は、フィールドを複製するのではなく子テーブル上に **Dictionary Override** を作成します。
- **親クエリと子固有フィールド**: `task.list` 上のレポートやリストでは共有の `task` 列（`Number`、`Short description`、`Assignment group`、`State`、`Priority`）をすべて表示できますが、子固有のフィールド（`Incident state` や `Change risk` など）は、拡張テーブル設定で明示的に有効化しない限りその子テーブル上でしかクリーンに扱えません。

### フィールド レベル セキュリティと Work notes 分離が監査整合性を守る理由

権限の確認は二段階です。申請者はこの Incident レコードを読めますか。さらに `incident.work_notes` フィールドを読めますか。`incident` のレコード ACL と `incident.work_notes` のフィールド ACL では保護対象が異なります。`incident.*` はフィールドに対するワイルドカードです。テスト環境で、申請者が公開コメントを読めても内部の調査記録は見えないことを確認します。通知の宛先は別途プレビューで確認してください。宛先リストはアクセス権を付与する仕組みではありません。

## 担当者がいて担当グループがないタスクを抽出する

許可された管理者が研修用インスタンスで確認するサーバー側の例です。担当者がいて担当グループが未設定のアクティブなタスクを最大 10 件読み取ります。架空のデータとして、条件を満たす Incident、非アクティブな Change、グループが設定済みの Catalog Task が各 1 件なら、該当するのは Incident だけです。出力は `Sampled tasks without a group: 1` です。上限の 10 件に達した場合は総数を確定できません。

```javascript
var gr = new GlideRecord('task');
gr.addQuery('active', true);
gr.addNullQuery('assignment_group');
gr.addNotNullQuery('assigned_to');
gr.setLimit(10);
gr.query();
gs.info('Sampled tasks without a group: ' + gr.getRowCount());
```

`task.list` を開き（`Assigned to is (dynamic) Me` または `Assignment group is (dynamic) One of My Groups` でフィルター）、エンジニアやチーム リーダーへ Incident、Change、Problem、Catalog Task を横断する 1 つの統合キューを提供できます。

### 典型的な失敗モードと試験選択肢の見分け方

`task` テーブル間で作業をルーティングする際は、次の 3 つの運用上の罠を明確に区別してください。

- **`Assignment group` より先に `Assigned to` を選択する**: `Assigned to` は `Assignment group` に連動した依存参照修飾子を使用しています。先に個人を選んでから後でグループを変更すると選択肢がクリアされたり不整合になったりするため、有効なメンバーだけが出るよう必ず先に `Assignment group` を設定してください。
- **内部の調査結果を `Additional comments` に投稿する**と、ポータルだけでなくメールでも顧客に届くことがあります。技術的な引き継ぎは **`Work notes`** に記録し、次の対応と報告予定時刻は別途顧客向けに書きます。
- **フルフィルメントにおける `sc_request`、`sc_req_item`、`sc_task` の混同**: `sc_request`（`REQ`）は親となるショッピング カートのラッパー、`sc_req_item`（`RITM`）は注文されたカタログ アイテムの追跡レコード、`sc_task`（`SCTASK`）は技術者が実際に処理する実行タスクです。1 つの `SCTASK` をクローズするとアイテムのフローが進みますが、カート全体の `REQ` を即座にクローズするわけではありません。

### SLA、Assignment Rule、子タスク連携の実践ガバナンス シナリオ

同じフロア スイッチ配下の 40 台のワークステーションに影響したノート PC 障害インシデント（`INC0021044`）を例に、データを重複させずに `task` フィールドと拡張テーブルが各チーム間で連携する流れを確認します。

1. **Assignment Rules が初期キューを正確に振り分ける**: `Category = Network` の場合、Assignment Rule がレコード挿入時に **`Assignment group = Network Operations`** を自動設定し、当番エンジニアが引き受けるまで `Assigned to` は空のままにします。
2. **State 変更が SLA タイマーを制御する**: `State` が `New` から `In Progress` に変わるとアクティブな **Resolution SLA** クロックが進行し、`On Hold`（`Awaiting Caller`）へ移ると SLA 条件ルールに従って一時停止し、`Resolved` へ移ると `Resolution code` と `Resolution notes` を要求したうえで Resolution SLA クロックを停止します。
3. **`problem` と `change_request` へのエスカレーションで監査リンクを保つ**: 繰り返すスイッチ障害を何週間もインシデントのまま開いておくのではなく、エンジニアは根本原因調査のために `INC0021044` を親の **`Problem`（`PRB`）** に紐づけ、週末のスイッチ交換作業ウィンドウ向けに子 **`Change Tasks`（`CTASK`）** を持つ **`Change Request`（`CHG`）** を起票します。
4. **`task.list` による統合監督**: 月曜朝のスタンドアップでインフラ リードが `Assignment group = Network Operations` かつ `Active = true` で絞り込んだ `task.list` を開きます。すべての子テーブルが `task.number`、`task.short_description`、`task.state`、`task.priority`、`task.assignment_group` を共有しているため、Incident、Problem Task、Change Task、Catalog Task が優先度順に並んだ 1 つのビューで把握できます。

:::predict Post を押す前に予測してください: あるエンジニアが、データベースの根本原因仮説と社内 IP 一覧表をインシデントの **Work notes** ではなく **Additional comments** に貼り付けました。誰がそれを見るでしょうか。
保存すると **Caller** が読める内容として扱われます。通知条件、受信者の設定、メールのテンプレートによっては **Watch list** の宛先にも届きます。対象のインシデントを選び、**Preview Notification** で確認してください。投稿前に内部の調査結果は **Work notes** に移し、申請者には内部アドレスを含まない進捗報告を書きます。
:::

:::warning ServiceNow タスク管理におけるよくある落とし穴
- **`Assignment group` を空のまま個人にチケットを割り当てる**: チーム キューから作業が消え、グループ単位の SLA/バックログ レポートが壊れます。
- **マネージャーが「自グループに割り当てられたすべての未処理作業」を求めているのに `incident.list` をクエリする**: Change Task、Problem Task、Catalog Task が漏れます。代わりに親の **`task`** テーブルをクエリしてください。
- **キューを整理する目的で安易に `State` を変更する**: State の値は SLA クロック、自動クローズ ジョブ、経営 KPI を駆動します。
- **全社配布リストを `Watch list` に追加する**と、条件に合う通知がサポートチーム以外にも広くインシデントの詳細を送信するおそれがあります。
- **`Work notes` と `Additional comments` を混同する**: `Work notes` = 社内担当者向け、`Additional comments` = 申請者（Caller）向けです。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-3.3 タスク管理チェックリスト
- `task` テーブルの継承（`incident`、`problem`、`change_request`、`sc_task`）と、`task.list` で複数の作業種別をまとめて表示できる理由を説明できること。
- グループ優先の割り当て（`Assignment group` -> `Assigned to`）を徹底し、Assignment Rules の役割を説明し、`State` 遷移を SLA 駆動のプロセス マイルストーンとして扱えること。
- **Work notes**（社内）、**Additional comments**（申請者向け）、**Watch list**、**Work notes list** を正確に区別できること。
:::
