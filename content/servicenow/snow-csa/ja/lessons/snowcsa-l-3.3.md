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
      "note": "Work notes は担当者間の社内メモに留まり、Additional comments は Caller に表示されて顧客通知をトリガーします。Watch list に配布リストを入れて通知スパムを起こさないよう注意して管理してください。"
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
| **`Work notes`** | 社内の技術的な調査・対応メモ | **社内の担当者専用**（エンド ユーザーの Caller には一切表示されません） |
| **`Additional comments`** | 顧客向けの状況報告アップデート | **Caller と Watch list に表示**され、通常は外部向けのメール通知を送信します |
| **`Watch list` / `Work notes list`** | 追加で購読するユーザー | `Watch list` は顧客向けコメント通知を受け取り、`Work notes list` は社内用作業メモの通知を受け取ります |

### テーブル継承、Dictionary Overrides、親と子の挙動

`task` 継承ツリーの仕組みを理解すると、CSA 試験で問われやすいテーブル横断の細かなミスを防げます。

- **`task` 上の変更は下方へ波及する**: `task` に直接フィールドを追加したり、`task` レベルのビジネス ルール、ACL、Dictionary ラベルを変更したりすると、`incident`、`problem`、`change_request`、`sc_req_item` を含むすべての子テーブルへ自動的に影響します。
- **Dictionary Overrides（`sys_dictionary_override`）で子テーブルごとに調整する**: `change_request` や `problem` を壊さずに、`incident` だけに異なる既定の `State`、参照修飾子（Reference Qualifier）、または `Assigned to` の読み取り専用属性を適用したい場合は、フィールドを複製するのではなく子テーブル上に **Dictionary Override** を作成します。
- **親クエリと子固有フィールド**: `task.list` 上のレポートやリストでは共有の `task` 列（`Number`、`Short description`、`Assignment group`、`State`、`Priority`）をすべて表示できますが、子固有のフィールド（`Incident state` や `Change risk` など）は、拡張テーブル設定で明示的に有効化しない限りその子テーブル上でしかクリーンに扱えません。

### フィールド レベル セキュリティと Work notes 分離が監査整合性を守る理由

`task` ワークフローは HR、セキュリティ、IT 運用にまたがるため、ACL は**テーブル レベル**（`task.*` または `incident.*`）と**フィールド レベル**（`incident.work_notes`）の双方を評価します。たとえ申請者（Caller）が Employee Center で自分のインシデント レコード（`Additional comments` を含む）を閲覧できたとしても、テーブルおよびフィールド ACL が `Work notes` を担当者（`itil`）のみに厳しく制限しています。内部の切り分けメモを `Additional comments` に貼り付けたり、無造作に `Watch list` の受信者へメール送信したりしてその境界を回避してはなりません。

## 1 つのクエリで全子テーブルの孤立タスクを監査する

すべての子テーブルが `task` を継承しているため、`'task'` に対する 1 回の読み取り専用クエリだけで、Incident、Change、Problem、Catalog Task の中から `Assignment group` が欠落しているものをまとめて検出できます。

```javascript
var gr = new GlideRecord('task');
gr.addQuery('active', true);
gr.addNullQuery('assignment_group');
gr.addNotNullQuery('assigned_to');
gr.query();
gs.info('Active tasks with an assignee but NO assignment group: ' + gr.getRowCount());
```

`task.list` を開き（`Assigned to is (dynamic) Me` または `Assignment group is (dynamic) One of My Groups` でフィルター）、エンジニアやチーム リーダーへ Incident、Change、Problem、Catalog Task を横断する 1 つの統合キューを提供できます。

### 典型的な失敗モードと試験選択肢の見分け方

`task` テーブル間で作業をルーティングする際は、次の 3 つの運用上の罠を明確に区別してください。

- **`Assignment group` より先に `Assigned to` を選択する**: `Assigned to` は `Assignment group` に連動した依存参照修飾子を使用しています。先に個人を選んでから後でグループを変更すると選択肢がクリアされたり不整合になったりするため、有効なメンバーだけが出るよう必ず先に `Assignment group` を設定してください。
- **内部の技術調査手順を `Additional comments` に書き込む**: `Additional comments` は入力した内容をすべてエンド ユーザー（`Caller`）と `Watch list` の全員に公開し、顧客向け通知を送信します。社内の引き継ぎ、サーバー再起動、ベンダーへのエスカレーション内容は必ず **`Work notes`** に書いてください。
- **フルフィルメントにおける `sc_request`、`sc_req_item`、`sc_task` の混同**: `sc_request`（`REQ`）は親となるショッピング カートのラッパー、`sc_req_item`（`RITM`）は注文されたカタログ アイテムの追跡レコード、`sc_task`（`SCTASK`）は技術者が実際に処理する実行タスクです。1 つの `SCTASK` をクローズするとアイテムのフローが進みますが、カート全体の `REQ` を即座にクローズするわけではありません。

### SLA、Assignment Rule、子タスク連携の実践ガバナンス シナリオ

同じフロア スイッチ配下の 40 台のワークステーションに影響したノート PC 障害インシデント（`INC0021044`）を例に、データを重複させずに `task` フィールドと拡張テーブルが各チーム間で連携する流れを確認します。

1. **Assignment Rules が初期キューを正確に振り分ける**: `Category = Network` の場合、Assignment Rule がレコード挿入時に **`Assignment group = Network Operations`** を自動設定し、当番エンジニアが引き受けるまで `Assigned to` は空のままにします。
2. **State 変更が SLA タイマーを制御する**: `State` が `New` から `In Progress` に変わるとアクティブな **Resolution SLA** クロックが進行し、`On Hold`（`Awaiting Caller`）へ移ると SLA 条件ルールに従って一時停止し、`Resolved` へ移ると `Resolution code` と `Resolution notes` を要求したうえで Resolution SLA クロックを停止します。
3. **`problem` と `change_request` へのエスカレーションで監査リンクを保つ**: 繰り返すスイッチ障害を何週間もインシデントのまま開いておくのではなく、エンジニアは根本原因調査のために `INC0021044` を親の **`Problem`（`PRB`）** に紐づけ、週末のスイッチ交換作業ウィンドウ向けに子 **`Change Tasks`（`CTASK`）** を持つ **`Change Request`（`CHG`）** を起票します。
4. **`task.list` による統合監督**: 月曜朝のスタンドアップでインフラ リードが `Assignment group = Network Operations` かつ `Active = true` で絞り込んだ `task.list` を開きます。すべての子テーブルが `task.number`、`task.short_description`、`task.state`、`task.priority`、`task.assignment_group` を共有しているため、Incident、Problem Task、Change Task、Catalog Task が優先度順に並んだ 1 つのビューで把握できます。

:::predict Post を押す前に予測してください: あるエンジニアが、データベースの根本原因仮説と社内 IP 一覧表をインシデントの **Work notes** ではなく **Additional comments** に貼り付けました。誰がそれを見るでしょうか。
**Caller（エンド ユーザー）**と **Watch list** 上の全員が即座に閲覧できます（通常は本文を含むメール通知も届きます）。社内の技術調査内容は必ず **Work notes**（黄色の社内ストリーム）に記入し、**Additional comments** には決して書かないでください。
:::

:::warning ServiceNow タスク管理におけるよくある落とし穴
- **`Assignment group` を空のまま個人にチケットを割り当てる**: チーム キューから作業が消え、グループ単位の SLA/バックログ レポートが壊れます。
- **マネージャーが「自グループに割り当てられたすべての未処理作業」を求めているのに `incident.list` をクエリする**: Change Task、Problem Task、Catalog Task が漏れます。代わりに親の **`task`** テーブルをクエリしてください。
- **キューを整理する目的で安易に `State` を変更する**: State の値は SLA クロック、自動クローズ ジョブ、経営 KPI を駆動します。
- **チケットの `Watch list` に全社メーリング リストを追加する**: コメント更新のたびに全購読者へ通知スパムが飛びます。
- **`Work notes` と `Additional comments` を混同する**: `Work notes` = 社内担当者向け、`Additional comments` = 申請者（Caller）向けです。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-3.3 タスク管理チェックリスト
- `task` テーブルの継承（`incident`、`problem`、`change_request`、`sc_task`）と、`task.list` で複数の作業種別をまとめて表示できる理由を説明できること。
- グループ優先の割り当て（`Assignment group` -> `Assigned to`）を徹底し、Assignment Rules の役割を説明し、`State` 遷移を SLA 駆動のプロセス マイルストーンとして扱えること。
- **Work notes**（社内）、**Additional comments**（申請者向け）、**Watch list**、**Work notes list** を正確に区別できること。
:::
