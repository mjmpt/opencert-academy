---
id: snowcsa-l-5.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.1]
lang: ja
title: "データ スキーマの説明: テーブル、フィールド、ディクショナリ"
summary: "テーブルとデータ ディクショナリを通じてスキーマを読み解き、責任を持ってフィールドを作成し、システム フィールドを正しく使う方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/table-relationships.html
    title: "Table relationships (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create relationships between tables by extending tables"]
  - url: https://www.servicenow.com/docs/r/platform-administration/table-administration-and-data-management/table-extension-and-classes.html
    title: "Table extension and classes (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Links the new table to the extending table"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 変更レビュー: 親テーブル `task` にすでに state フィールドが存在したにもかかわらず、ある開発者が `incident` テーブルへ `u_status2` というカスタム列を作成してしまいました。その結果、月次の SLA とバックログのレポートが 4 週間にわたり 2 つのフィールドへ分裂しました。あなたの任務は Data Dictionary（`sys_dictionary`）を点検し、テーブル階層全体にすでにどの列が存在するかを証明し、誰も新しい列を追加する前に健全な命名・型定義の規律を確立することです。
:::

## 列を作成する前に Data Dictionary を読み解く

ServiceNow 内のすべてのレコードは **`sys_db_object`** で定義されたリレーショナル データベース テーブルに格納され、すべての列定義は **Data Dictionary（`sys_dictionary`）** に保存されます。`incident`、`problem`、`change_request` などの子テーブルは `task` などの親テーブルから列を継承するため、単一のフォーム レイアウトやリスト ビューだけを見ていても継承済みフィールドを見落とし、`u_status2` のような重複スキーマ負債を生んでしまいます。

スキーマ変更を承認する前には、必ず **System Definition > Tables**（**Columns** 埋め込みリストおよび **Schema Map**）で完全な列インベントリを確認するか、子テーブルと親チェーンの両方にわたって `sys_dictionary` をクエリしてください。**Schema Map** は、親拡張、子拡張、および対象テーブルを参照または被参照しているすべてのテーブルの視覚的な依存関係グラフを描画します。トラブルシューティング中も、1 件のレコードから推測するより先に `sys_dictionary` を確認すれば、フォームのロック、静かな API 拒否、インポート時の切り捨て原因がはるかに速く判明します。なお、`Type = Collection` のディクショナリ エントリはテーブル レコード自体（テーブル単位の監査設定 `audit=true` などが置かれる場所）を表し、それ以外のエントリが個別の列を表す点も覚えておいてください。

以下の例示的なサーバー スクリプトは、管理者が `incident` と親テーブル `task` の双方にわたって `state` のディクショナリ メタデータをどのように点検するかを示しています。

```javascript
// Inspect column metadata on incident (or its parent task table)
var dict = new GlideRecord('sys_dictionary');
dict.addQuery('name', 'IN', 'incident,task');
dict.addQuery('element', 'state');
dict.query();
while (dict.next()) {
  gs.info(dict.getValue('name') + '.' + dict.getValue('element') +
    ' type=' + dict.getValue('internal_type') +
    ' mandatory=' + dict.getValue('mandatory'));
}
```

列の確認と同じくらい権限の確認も重要です。`personalize_dictionary` や `admin` などのロールは **Form Designer** や **Form Layout** から物理列を直接作成できます。スキーマ設計の変更レビューがなければ、善意のフォーム作成者が既存の `task` 列を再利用・設定する代わりに安易に `incident` へ追加フィールドを落としてしまい、レポートと SLA 指標を恒久的に分断してしまいます。

## 列ラベル（Column label）と列名（Column name）の違い

すべてのフィールドには編集時の影響範囲が大きく異なる 2 つの識別子があり、ストレージ メタデータは `sys_dictionary` と `sys_documentation` の間で分担されています。

| フィールド属性 | 対象 | 保存場所 | 名称変更時の影響 |
|---|---|---|---|
| **Column label（列ラベル）** | フォーム、リスト、レポート ヘッダーを見る人間 | `sys_documentation` / `sys_dictionary` | 表示テキストが変わるだけ。スクリプト、フィルター、API はそのまま動作を継続 |
| **Column name（列名 / `element`）** | スクリプト、Encoded Query、REST ペイロード、Transform Map、レポート | `sys_dictionary` | 旧名称を参照しているすべてのスクリプト、条件、統合、保存済みフィルターが破損 |
| **Internal type（内部データ型）** | DB 格納、並べ替え、参照結合、ドットウォーキング | `sys_dictionary` | 型変更は既存の格納データを切り捨てたり無効化したりするリスクを伴う |
| **Mandatory / Read-only** | サーバー レベルのディクショナリ制約 | `sys_dictionary` | フォーム、リスト編集、インポート、API 書き込みのすべてで強制 |

**Column label** はユーザー向けの語句（`sys_documentation` で言語ごとにローカライズ）として扱い、**Column name** は不変の API コントラクトとして扱ってください。Global スコープで作成されたカスタム列には自動的に **`u_`** 接頭辞（例: `u_building_code`）が付き、Scoped Application 内で作成された列にはスコープ接頭辞（`x_<vendor>_<app>_<name>`）が付きます。この接頭辞の分離により、顧客のカスタマイズが将来のファミリー アップグレードで追加される ServiceNow 標準フィールドと衝突するのを防げます。

**ディクショナリ レベルの制約**と UI レベルのルールの違いにも十分注意してください。`sys_dictionary` 上で直接列を **Mandatory** や **Read-only** に設定すると、そのルールは標準フォーム、リスト編集、インポート セット、受信 REST 呼び出しを横断して**サーバー データ層**で強制されます。これに対し UI ポリシーはユーザーのブラウザー セッション内でのみ要件を強制します。ディクショナリ レベルの必須フラグはあらゆる入力経路で絶対に成り立たなければならない不変条件のみに限定し、条件付きや特定子テーブルのみのルールには **Dictionary Overrides（`sys_dictionary_override`）** または **Data Policies** を活用してください。

## 下流の消費者に合わせたフィールド型の選定

フィールド型は、どの値が正当か、インデックスがどう並べるか、そしてどのプラットフォーム機能がその列で正しく機能するかを決定します。

- **Reference**: 対象テーブル内のレコードの 32 文字 `sys_id` を格納し、画面上には対象テーブルの **Display value**（`sys_dictionary` で `display=true` が付いた列。たとえば `sys_user` の `name` や `task` の `number`）を表示します。Reference フィールドを使うことで **ドットウォーキング**（例: `caller_id.department.name`）、参照先フォーム上の自動関連リスト、および参照整合性が有効になります。代わりにプレーンな **String** フィールドへユーザー名を保存すると、ドットウォーキングが使えず、同姓同名のユーザーでレポートが壊れ、改姓時に古い名前が残ります。Reference 列で有効または絞り込まれた選択肢のみを出したい場合は、必ず **Reference Qualifier**（Simple、Dynamic、または Advanced）を設定してください。
- **Integer / Decimal**: 数値順でソートでき、Performance Analytics や標準レポートで算術集計（`SUM`、`AVG`）が機能します。優先度スコアやサーバー台数を **String** で格納すると、辞書順ソートによって `"10"` が `"2"` より前に並び、数値集計もできなくなります。
- **Choice（`sys_choice`）**: 人間が読みやすい **Label** と機械処理で安定する **Value** の組を持つ統制されたドロップダウン リストへ入力値を制限します。Choice フィールドは別フィールドへの **Dependent**（`incident` 上で `subcategory` が `category` に依存するのと同様）として設定することもでき、選択肢を短く保ちレポートを統一できます。
- **Date / Date/Time**: 正規化された UTC タイムスタンプを格納し、各ユーザーのタイムゾーン設定に合わせて自動描画されるため、SLA 経過時間計算、スケジュール、推移グラフを支えます。日付を String フィールドに保存してはなりません。
- **True/False（Boolean）**: 条件式、ACL チェック、Flow 分岐に最適な決定論的 `true`/`false` フラグを格納します。
- **String と Max Length**: 複数文のメモを格納する前に `max_length` を確認してください。String 列を 255 文字または 4,000 文字超へ拡張すると、基盤 DB の格納領域サイズやフォーム ウィジェットの描画が変わります。

新しいカスタム テーブルでは、どの列が **`Display = true`** を持っているかも必ず確認してください。ServiceNow は存在すれば `number` や `name` を既定にしますが、Display フィールドが 1 つも設定されていないカスタム テーブルに Reference フィールドが向くと、検索ポップアップに `sys_created_on` のタイムスタンプが表示されてしまい、エンド ユーザーが即座に混乱します。

## プラットフォームが保守するシステム フィールド

すべての ServiceNow テーブルには、プラットフォーム エンジンが自動的に保守するシステム列が備わっています。これらは書き込み可能な業務データではなく、読み取り専用の監査証跡として扱ってください。

| システム フィールド | 役割 | 運用ルール |
|---|---|---|
| `sys_id` | すべてのレコードに付与されるグローバルに一意な 32 文字主キー | インポート時に決して上書きしないこと。インスタンス全体の参照がこれに依存しています |
| `sys_created_on` / `sys_created_by` | 作成タイムスタンプと作成者ユーザー名 | 監査上の作成元証跡を保持します |
| `sys_updated_on` / `sys_updated_by` | 最終更新タイムスタンプと更新者ユーザー名 | 差分同期やインシデント タイムラインに使用されます |
| `sys_mod_count` | レコードに適用された更新回数 | 更新頻度の高いレコードの検知や競合追跡に役立ちます |
| `sys_class_name` | 拡張階層（`task` や `cmdb_ci` など）における実際の子テーブル名 | 親テーブル クエリから返された行をどの具象クラスが所有するかを証明します |

`sys_class_name` と `sys_id` を理解しておくと、管理上の微妙なミスを防げます。リストやスクリプトで `task` をクエリすると ServiceNow は `incident`、`problem`、`change_request` の行をまとめて返しますが、各レコードの本当の子テーブルを区別するのが `sys_class_name` です。一方、`sys_mod_count` はデータベース保存のたびに増加するため、作成直後のチケットが突然 `sys_mod_count = 14` になっていれば暴走したビジネス ルールの更新ループをすぐに見抜けます。

:::warning Dictionary Overrides vs 親テーブルの直接編集
`task` テーブルのディクショナリ エントリ上で直接列を必須・読み取り専用にしたり、既定値や参照修飾子を変えたりすると、すべての子テーブル（`incident`、`problem`、`change_request`、`sc_task`）が即座にその変更を継承します。継承されたフィールドに対して `incident` だけに異なる必須フラグ、既定値、属性、または参照修飾子を持たせたい場合は、親の `task` 定義を編集するのではなく `incident` 用の **Dictionary Override（`sys_dictionary_override`）** を作成してください。
:::

:::predict 影響範囲を予測してください: 管理者が `Column name` には触れず、`incident` 上の `short_description` の `Column label` だけを「Short description」から「Issue summary」へ変更しました。`short_description` を読んでいる既存の GlideRecord スクリプトや REST 統合は壊れるでしょうか。
**いいえ、壊れません。** スクリプト、Encoded Query、REST API は人間向けの **Column label** ではなく **Column name**（`short_description`）に紐づいています。ラベル変更はフォームとリストのヘッダー表示だけを更新するのに対し、Column name を変えると下流のすべての利用箇所が破損します。
:::

:::exam-lens CSA objective snc-5.1 データ スキーマ チェックポイント
- 重複スキーマ負債を防ぐため、列を追加する前に `sys_dictionary`、`sys_db_object`、**Schema Map**（親テーブルを含む）を点検すること。
- **Column label**（`sys_documentation`、安全な UI 表示文言）と **Column name**（`sys_dictionary.element`、スクリプト・クエリ・API が使う不変の機械契約）を区別すること。
- 兄弟テーブルへ影響を与えずに 1 つの子テーブルだけ継承列の既定値、必須フラグ、読み取り専用状態、参照修飾子を調整するには **Dictionary Overrides（`sys_dictionary_override`）** を使うこと。
- プラットフォーム管理のシステム フィールド（`sys_id`、`sys_mod_count`、`sys_class_name`）を読み取り専用証跡として保護し、カスタム列には `u_` またはスコープ接頭辞を強制すること。
:::
