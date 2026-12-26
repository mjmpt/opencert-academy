---
id: snowcsa-l-3.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.1]
lang: ja
title: "フィルター、列、条件を使ったリストの設定"
summary: "Condition Builder でリスト フィルターを作成し、表示列を選択し、リストが想定より少ないまたは多いレコードを表示する理由を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/t_CreatingFilters.html
    title: "Create a filter in List (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create a filter to restrict what records appear in a list"]
  - url: https://www.servicenow.com/docs/r/platform-user-interface/t_SavingFilters.html
    title: "Save and use filters in a list view (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["apply saved filters and edit or delete them"]
  - url: https://www.servicenow.com/docs/r/api-reference/server-api-reference/c_GlideRecordAPI.html
    title: "GlideRecord (Global, ServiceNow Docs)"
    checked: 2026-12-26
    expect: ["setLimit", "addEncodedQuery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief デューティ マネージャーからのエスカレーション: 「ダッシュボードでは未解決の P1 が 4 件あるのに、私のインシデント リストでは P1 が 0 件になっている」
インシデント マネージャーがインシデント リストを開くと優先度 1（P1）のチケットが 0 件しか表示されませんが、エグゼクティブ ダッシュボードではアクティブな P1 障害が 4 件と報告されています。**パンくずリスト（Breadcrumb）バー**を確認すると、以前の個人フィルター、隠れた**ドットウォーキング条件**、およびグループ化されていない `OR` 句が混在していました。**フィルター条件**、**演算子**、**列表示と並べ替え**、および**エンコードされたクエリ文字列（Encoded Query）**を切り分けることで、行欠落の食い違いを数秒で解消できます。
:::

## リスト フィルター、演算子、パンくずリストが行を絞り込む仕組み

**リスト フィルター**（漏斗アイコンの **Condition Builder** で作成）は、**`AND`** または **`OR`** 句で連結された **`[Field] [Operator] [Value]`** の 3 要素を使ってテーブル リストに表示するレコードを制限します。有効なフィルターは常に列ヘッダーのすぐ上にクリック可能な**パンくずリスト（Breadcrumb trail）**として表示されます（例: `All > Priority = 1 (Critical) > State != Resolved > State != Closed`）。
- いずれかのパンくずセグメントをクリックすると、その右側にある条件がすべて削除されます。
- ある条件のすぐ手前にある **`>`** 区切り記号をクリックすると、他の条件を残したままその単一条件だけを削除できます。
- リスト内の任意のセル値を右クリックすれば、Condition Builder を開かずにその場で **Show Matching** または **Filter Out** を実行できます。

### 正確な演算子の選択と参照フィールドの罠の回避

| 演算子 | 一致の挙動 | 注意点 |
|---|---|---|
| **`is` / `is not`** | フィールド値の完全一致 | 状態（State）、優先度（Priority）、カテゴリ（Category）、選択肢の標準的な選択 |
| **`contains` / `starts with`** | 部分文字列一致 | `contains "Net"` は `Network`、`Ethernet`、`Cabinet` にも一致します |
| **`is empty` / `is not empty`** | `NULL` または空欄を検査 | 特定の選択肢値を確認する条件とは異なります |
| **ドットウォーキング（`Caller.Department is Finance`）** | 参照フィールドを辿って関連テーブルを評価 | すべてのパンくずセグメントを注意深く読まないと見落としやすい |

`Assignment group` や `Caller` のような**参照フィールド（Reference field）**は、UI 上では人間が読める名前を表示しつつデータベース内部には **32 文字の `sys_id`** を格納している点に注意してください。参照レコードを直接選択してフィルターを組めばグループ名称変更の後も壊れませんが、表示名文字列をハードコーディングすると名称変更後に条件が機能しなくなります。

### リスト フィルターとリスト列におけるドットウォーキング

Condition Builder は参照関係を介した**ドットウォーキング（Dot-walking）**もサポートしています（Classic/Core UI ではフィールド ドロップダウン最下部の `Show Related Fields`、Next Experience では展開矢印で表示）。たとえば担当者は、Incident テーブルにカスタム フィールドを追加することなく、`Caller.Department` が `Finance` である `incident` レコードや、`Assignment group.Manager` が `Alex Rivera` であるレコードを絞り込めます。

パフォーマンスとデータ衛生のバランスを保つため、次の点に留意してください。
- 表示名は変更されうるため、可能な限り `assignment_group.name=Network Operations` よりも**参照フィルターを直接指定（`assignment_group=<sys_id>`）**することを優先してください。
- マネージャーがテーブル間で列を複製せずに一目で状況を把握できるよう、`Caller.Location` や `Configuration item.Support group` のような読み取り専用の関連情報をリスト列へドットウォーキングで表示してください。

## 行のフィルタリングと列表示・並べ替えの切り分け

| リスト設定 | 一致する行数は変わるか | 役割 |
|---|---|---|
| **フィルター条件（`AND` / `OR`）** | **はい（変わる）** | データベースからどのレコードをクエリするかを決定します |
| **列表示（Personalize List vs Configure List Layout）** | **いいえ（変わらない）** | 左から右へどのフィールドを表示するかを選びます（歯車アイコンは個人用、Configure は全員向け） |
| **並べ替え順（列ヘッダー クリック / `ORDERBY`）** | **いいえ（変わらない）** | 行の表示順序のみを変えます（最古の P1 が 2 ページ目に隠れているだけのことがあります） |

列が非表示になっていることや逆順に並んでいることだけを理由に「レコードが消えた」と判断する前に、必ず**総行数（`1 to 20 of 4`）**を確認してください。もし管理者アカウントでは 42 件見えるのに一般ユーザーでは不自然に少なく表示される場合は、**テーブル ACL と Query ビジネス ルール**が権限のない行を自動除外しており、リスト最下部に `Number of rows removed from this list by Security constraints` のようなメッセージが出ているはずです。

### 自然言語検索と Condition Builder の精度

簡易的なリスト検索バー（単一列上の `Search` や `for text`）は探索的な検索には便利ですが、内部では検索演算子（部分一致 `*term`、完全一致 `=term`、前方一致 `term*`）に依存しています。SLA キューを監査したり引き継ぎビューを用意したりする際には、すべての演算子（`is`、`is not`、`on`、`before`、`is (dynamic) One of My Groups`）がパンくずリスト上に明示されチーム全体で再現できる **Condition Builder** を使用してください。

## Encoded Query（`^`、`^OR`、`^NQ`）の読み方と書き方

Condition Builder で作成したすべてのフィルターは、コンパクトな**エンコードされたクエリ文字列（Encoded Query）**へとコンパイルされます（一番右のパンくずを右クリックして **Copy query** で取得可能）。
- **`^`** は条件を **`AND`** で連結します（`priority=1^state!=6^state!=7` = Priority が 1 かつ State が Resolved 以外かつ Closed 以外）。
- **`^OR`** は同一グループ内で条件を **`OR`** で連結します（`priority=1^ORpriority=2`）。
- **`^NQ`** はまったく新しい独立した `OR` クエリ グループを開始し、グループ化されない `OR` 句によってクローズ済みレコードが誤って混入するのを防ぎます。

### 典型的な失敗モードと試験選択肢の見分け方

CSA 試験では次の 3 つのリスト フィルターの罠が頻繁に登場します。
- **フラットな `OR` 優先順位の誤り**: `active=true^priority=1^ORpriority=2` を、適切な `^NQ` 境界なしに混ぜて書くと、意図していた条件と食い違う場合があります。クエリを保存またはコピーする前に、パンくずの括弧構造（`Active = true` かつ `(Priority = 1 OR Priority = 2)`）を必ず確認してください。
- **パンくずの誤クリック**: **All** をクリックするとフィルター全体が消去され、途中のセグメントをクリックするとその条件まで戻って右側の条件がすべて削除されます。
- **リスト レイアウトと個人用歯車アイコンの混同**: **歯車アイコン（`Personalize List Columns`）**をクリックして変更される列は自分のアカウント（`sys_user_preference`）のみです。チーム全体の列を変更するには DEV の更新セット内で **Configure > List Layout** を操作する必要があります。

### クエリ共有前の簡易検証チェックリスト

チームのフィルター、スケジュール レポート、またはビジネス ルールへ Encoded Query を貼り付ける前に、パンくずを左から右へ読み直し、`Reference` 条件が手入力の表示文字列ではなく正確な対象 `sys_id` を指していることを確認し、TEST 環境で `itil` 担当者と制限付きユーザーの双方で行数が想定どおりになるか検証してください。

### インタラクティブ JavaScript 演習: `p1_filter.js` の `GlideRecord` Encoded Query を修正する

同僚が `p1_filter.js` で未解決の P1 インシデント（`priority=1` かつ `state!=6` かつ `state!=7`）を取得しようとしましたが、状態チェックの間に誤って `^` ではなく `^OR` を書いてしまい、Resolved/Closed チケットまで拾ってしまいました。3 つの条件すべてが `^`（`AND`）で結合されるように Encoded Query 文字列を修正してください。

次の架空のインシデント 3 件だけを使います。ブラウザ内でサーバー側スクリプトを検査する演習であり、ServiceNow にはログインしません。ここでは優先度と除外する二つの状態で対象を決めます。カスタマイズ済みの環境で `active=true` と同じ結果になるとは限りません。

| Incident | Priority | State | 該当 |
| --- | --- | --- | --- |
| INC001 | 1 | 2 | はい |
| INC002 | 1 | 6 | いいえ |
| INC003 | 4 | 2 | いいえ |

`query()` の前の `setLimit(3)` は残します。修正後のログは `Open P1 count: 1` です。元の OR 条件では 3 件すべてが該当します。上限を設けた標本の件数は本番キューの総数ではありません。

```oca-lab
{
  "id": "snowcsa-l-3-1-encoded-query",
  "type": "code",
  "lang": "javascript",
  "file": "p1_filter.js",
  "title": "GlideRecord における未解決 P1 インシデント用 Encoded Query の修正",
  "prompt": "p1_filter.js の gr.addEncodedQuery(...) に渡す Encoded Query 文字列を修正し、AND (^) 区切りを使って、Resolved (6) でも Closed (7) でもない Priority 1 インシデントを選択するようにしてください。",
  "trademark": "Simulated ServiceNow GlideRecord encoded query exercise. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with ServiceNow, Inc.",
  "starter": "var gr = new GlideRecord('incident');\ngr.addEncodedQuery('priority=1^ORstate!=6^ORstate!=7');\ngr.setLimit(3);\ngr.query();\ngs.info('Open P1 count: ' + gr.getRowCount());",
  "hint": "^OR を ^ に置き換えて、3 つの条件すべてを AND で結合します: 'priority=1^state!=6^state!=7'",
  "diagnostics": [
    {
      "match": "\\^OR",
      "why": "^OR は OR 条件を作成するため、P1 以外やクローズ済みのインシデントまで含まれてしまいます。3 つの条件すべてに厳密な AND ロジックを適用するには ^ を使用してください。"
    }
  ],
  "tests": [
    {
      "name": "AND (^)区切りのEncoded Query priority=1^state!=6^state!=7を使用",
      "mustMatch": "^\\s*gr\\.addEncodedQuery\\(\\s*['\"]priority=1\\^state!=6\\^state!=7['\"]\\s*\\)",
      "okMsg": "正確な AND Encoded Query を確認しました: priority=1 AND state!=6 AND state!=7。",
      "failMsg": "^ (AND) 区切りを使って addEncodedQuery を 'priority=1^state!=6^state!=7' に更新してください。"
    },
    {
      "name": "検索前にインシデントの取得件数を制限",
      "mustMatch": "^\\s*gr\\.setLimit\\(\\s*3\\s*\\)\\s*;\\s*gr\\.query\\(\\s*\\)\\s*;",
      "okMsg": "修正した条件に該当するのは INC001 です。想定ログ：Open P1 count: 1",
      "failMsg": "サンプルの gr.query(); の直前に gr.setLimit(3); を残してください。"
    }
  ]
}
```

:::predict `priority=1^ORstate=7`はどのレコードを返しますか。Priority 4でClosedのIncidentも含まれますか。
**含まれます。** 条件は「Priority 1、またはstate 7」です。したがってPriority 4でもstate 7のIncidentが一致します。
:::

:::warning リスト フィルタリングと Condition Builder におけるよくある落とし穴
- **パンくずバーを読まずに行が削除されたと思い込む**: 残っていた個人フィルターやドットウォーキング条件が、未解決の P1 チケットを静かに隠している場合があります。
- **`is` の代わりに `contains` を使う**: 部分一致により意図しないレコードがキューやレポートに混入します。
- **「見つからない」レコードの原因を列の非表示や逆順ソートのせいにする**: 最初に一致した総行数を確認してください。列設定とソートは一致セット自体を一切変えません。
- **Encoded Query で `^` の代わりに `^OR` を誤用する**: 1 つの `OR` ミスで前の `AND` 除外が無効化されます。手書きで推測せず、検証済みのパンくずを右クリックして **Copy query** を使ってください。
- **Personalize List（歯車アイコン）と Configure > List Layout を混同する**: 歯車アイコンは自分のアカウントのみの列を変更し、Configure は全ユーザーの列を変更します。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-3.1 リスト設定チェックリスト
- Condition Builder のフィルター（`AND`、`OR`、ドットウォーキング、パンくず、Show Matching、Filter Out）を構築・点検し、**Encoded Query 文字列**（`^`、`^OR`、`^NQ`）を読み取り・コピーできること。
- 適切な演算子（`is`、`is not`、`contains`、`starts with`、`is empty`）を選択し、参照フィールドに格納される `sys_id` の仕組みを理解していること。
- 行を絞り込むフィルター条件と、表示のみを扱う**列レイアウト**（個人用歯車アイコン vs 共有 Configure）および**ソート**を明確に切り分けられること。
:::
