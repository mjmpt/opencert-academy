---
id: snowcsa-l-5.1b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.1]
lang: ja
title: "関係: 拡張、参照、多対多"
summary: "拡張、参照フィールド、Glide list、多対多テーブル、Database Viewを要件から選びます。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/table-extension-and-classes.html
    title: "Table extension and classes (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Links the new table to the extending table"]
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/table-relationships.html
    title: "Table relationships (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create relationships between tables by extending tables"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 設計依頼: IT Operationsは2つのデータ構造を求めています。Facilities Work Orderには標準の割り当てグループ、優先度、SLA、アクティビティ ストリームと、建物固有フィールド2つが必要です。もう一方では、1件のMajor Incidentと多数の影響を受けたConfiguration Itemを結び、CMDB担当者が各サーバーから関連インシデントを見たいと言っています。テーブル作成前に適切な関係方式を選びます。
:::

## ServiceNowのテーブル関係パターン

主な方式は**テーブル拡張**、**参照フィールド**、**Glide list**、**多対多（M2M）テーブル**です。レポート向けの読み取り専用結合には**Database View**（`sys_db_view`）もあります。方式を先に選び、重複列、孤立レコード、集計しにくいリンクを防ぎます。

| 方式 | 形と格納 | 適する用途 | 例 |
|---|---|---|---|
| **拡張** | 親子の「is-a」。子は親の列と動作を継承 | 共通キュー、フィールドを使う作業種別や資産クラス | `incident`、`problem`、`change_request` は `task` を拡張。`cmdb_ci_server` は `cmdb_ci` を拡張 |
| **参照** | 多対一。子に1つの `sys_id` | 多数の子が1つの親を指す | `incident.caller_id`から`sys_user` |
| **Glide list** | 1列に複数の`sys_id` | リンク属性が不要な簡易選択 | `incident.watch_list` |
| **M2M** | 親キー2つの組み合わせごとに中間行 | 両側からの関連リスト、件数、リンク属性が必要 | `task_ci` |

**System Definition > Tables**のSchema Mapで候補テーブル間の既存関係を確認します。`task`、`incident`、`cmdb_ci`に標準の参照やM2Mがないか調べ、既存機能を重複して作らないようにします。

## `task` と `cmdb_ci` の拡張

`sys_db_object`で**Extensible**が選択されたテーブルだけが拡張元になります。新しい子テーブルは親にリンクし、親の列やシステム フィールドを継承します。Taskファミリーでは`incident`、`problem`、`change_request`、`sc_req_item`が`task`を拡張し、混在キューで扱えます。`sys_class_name`で個別の子テーブルを識別できます。`cmdb_ci_computer`、`cmdb_ci_linux_server`、`cmdb_ci_appl`、`cmdb_ci_database`などは`cmdb_ci`を拡張します。共通の所有者やサポート グループは親に、CPU数やカーネル版など特定クラスだけの属性は子に置きます。

Facilities Work Orderには`task`拡張が合います。標準の割り当て、優先度、SLA、work notes、共通キューを利用し、`u_building_wing`と`u_badge_escort_required`だけを追加できます。独立テーブルでは状態管理、割り当て、SLA連携を別途実装します。カスタム テーブルのライセンス条件も確認します。継承フィールドの属性は**Dictionary Override**（`sys_dictionary_override`）で子側だけ変更できます。例えば完了時に`assigned_to`を必須にするなら、共有の`task`を変更せず子で上書きします。

```javascript
// taskを検索し、返されたレコードの子クラスを確認する
var t = new GlideRecord('task');
t.addQuery('number', 'INC0010001');
t.query();
if (t.next()) {
  gs.info('Parent query returned concrete class: ' + t.getValue('sys_class_name'));
}
```

## 参照、Glide list、M2M

参照フィールド（N:1）は別テーブルのレコードを指す`sys_id`を保存し、サーバー側のドットウォーク、条件、フォーム、通知に使えます。`incident.caller_id`ならUserフォームにIncidentの関連リストを追加できます。**Reference Qualifier**はSimple、Dynamic（例: *Is one of my groups*）、Advanced encoded queryから選び、対象を絞ります。

Glide listは`watch_list`のように少数の通知先をまとめる用途に便利です。一方、リンク単位の属性（主原因か二次症状か等）を持てず、レコード単位で集計しにくく、参照先側の関連リストも自動では得られません。M2M（`sys_m2m`）は**System Definition > Many to Many Definitions**で作る中間テーブルです。親キーの組ごとに1行を持つため、双方の関連リスト、正確な件数、リンク属性を扱えます。Taskと影響CIの標準例は`task_ci`です。今回のIncidentと多数のCIの要件には既存の`task_ci`が適切です。

## レポート向けDatabase View

結合した列を表示するだけなら、列を複製したりM2Mを増やしたりせず**Database View**を使えます。テーブル別名、`Where clause`の結合条件、必要に応じて**Left join**を設定します。Database Viewはリストとレポート用の読み取り専用仮想結合です。ビュー経由でレコードを編集、保存することはできません。

:::warning 親クエリでは親の列だけを使う
`task`検索は子テーブルのレコードも返します。ただし、`task`上のレポートが参照できるのは通常`task`に定義された列です。必要なら`glide.ui.list.allow_extended_fields`設定や子テーブルへのクエリを検討します。独自M2Mでは親削除時のクリーンアップを考えないと孤立行が残ります。クライアント スクリプトの参照ドットウォークは同期実行できないため、`GlideAjax`または`g_form.getReference()`のコールバックを使います。
:::

:::predict LinuxサーバーごとのP1 Incident件数を月次レポートするため、影響サーバーを`incident`のGlide listに格納したいとプロダクト オーナーが言います。Glide listを承認しますか。それともM2Mを勧めますか。
**M2Mを勧めます（既存の`task_ci` Affected CIsも使えます）。** Glide listは複数の`sys_id`を1フィールドに持つため、CIごとの件数や両方向の関連リストが扱いにくくなります。M2MならIncidentとCIの組ごとに行ができ、集計しやすくなります。
:::

:::exam-lens CSA Relationship Designの確認点
- `sys_db_object`の**Extensible**を確認し、共通フィールド、キュー、SLA、ライフサイクルを持つ「is-a」関係なら`task`または`cmdb_ci`を拡張します。
- N:1リンクには**Reference Qualifier**付き参照フィールドを使い、関連名を自由入力テキストにしません。
- 少数選択でリンク単位のレポートが不要ならGlide listを使います。両側の関連リスト、正確な件数、リンク属性が必要ならM2Mを使います。
- スキーマ変更のないレポート結合には読み取り専用の**Database View**を検討します。
:::
