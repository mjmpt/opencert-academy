---
id: snowcsa-l-3.1b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.1]
lang: ja
title: "保存済みフィルター、共有ビュー、リスト上のタグ"
summary: "自分用またはグループ用のフィルターを保存し、適切な所有ビューを共有し、後続作業のために個人タグでレコードに目印を付ける方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/t_SavingFilters.html
    title: "Save and use filters in a list view (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["apply saved filters and edit or delete them"]
  - url: https://www.servicenow.com/docs/r/platform-user-interface/t_CreatingFilters.html
    title: "Create a filter in List (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create a filter to restrict what records appear in a list"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief シフト引き継ぎの依頼: チーム共有の当番キュー フィルター vs 担当者個人のウォッチリスト
ネットワーク チームのリーダーは `Network Operations` のエンジニア 6 名全員が見られる再利用可能な当番キュー フィルターを求めている一方、1 人の担当者はシフト間で追跡している扱いにくい 3 件のインシデントに素早く個人用の目印を付けたいと考えています。**個人用の保存済みフィルター**、**グループ公開の保存済みフィルター**、**共有リスト ビュー**、**タグ（Tags）**を正しく使い分けることで、個人の作業キューがチームへ漏れたりチームのチケットを誤って隠したりする事態を防げます。
:::

## 保存済みフィルター、共有ビュー、個人列、タグの比較

| プラットフォーム オブジェクト | 格納される内容 | 可視性 / 対象者 | ガバナンスと運用上の制限 |
|---|---|---|---|
| **保存済みフィルター（Me）** | 再利用可能なクエリ条件（`sys_filter`） | **作成者のみ** | 個人用の利便機能。個人のトリアージに安全 |
| **保存済みフィルター（Group / Everyone）** | 再利用可能なクエリ条件（`sys_filter`） | 指定した **Group** または **Everyone**（フィルター管理権限/ロールが必要） | 分かりやすい名称と有効な所有者が必要。古いグループ ID は静かにキューを空にする |
| **リスト ビュー（`sys_ui_view`）** | 共有の列レイアウトとフォーム セクション配置 | その名前付きビューを開くユーザー | 管理者が制御。**フィルター条件ではなく**レイアウトに影響 |
| **個人リスト列（歯車アイコン）** | 列の順序と選択（`sys_user_preference`） | **ログイン中のユーザーのみ** | 1 人の列設定のために共有 List Layout を編集してはならない |
| **タグ（`label` / `label_entry`）** | テーブルをまたいで個々のレコードへ付ける軽量なテキスト ラベル | **Me** が既定（任意で特定ユーザー/グループへ共有可能） | **レコードのフィールド値を変更せず、通知を飛ばさず、ACL セキュリティも強制しない** |

## チーム要件ごとの適切なオブジェクト選定

### 1. 保存済みフィルター: 可視性は公開判断そのもの

Condition Builder で条件を組み、表示件数を確認したあとに **Save...** をクリックすると、2 つの重要な項目を求められます。
- **Save as（Name）**: `My Test Filter` のような曖昧な名前ではなく、抽出内容そのものが伝わる名称（`Duty Queue: Network Open Unassigned` など）を付けます。
- **Visible to**: **`Me`**、**`Group`**（`Network Operations` を選択）、または **`Everyone`** を指定します。

Group または Everyone 向けの保存済みフィルターはすべて**所有者が明確な運用資産**として扱い、チーム責任者を割り当てて組織変更のたびに見直すことで、廃止されたグループ参照によって新着チケットが隠れるのを防ぎます。

### `sys_filter`、`sys_ui_view`、個人リスト列の適用範囲

CSA 試験では、どの成果物が行を制御し、どの成果物が列を制御し、誰に変更が見えるかが頻繁に問われます。

- **保存済みフィルター（`sys_filter`）**: Condition Builder のクエリ文字列を保存することで**どの行が表示されるか**を制御します。`Visible to` が `Group` の場合、その割り当てグループのメンバー（またはフィルター管理ロールを持つユーザー）のみにフィルター一覧で表示されます。`Everyone` の場合は、そのテーブル全体でグローバルに表示されます。
- **リスト ビュー（`sys_ui_view`）**: 特定の対象者（`Default view`、`Self Service`、`Workspace`）に対して既定で**どの列が表示されるか**を制御します。ビューは DEV の更新セット内で **Configure > List Layout** から設定し、個人設定で上書きされない限りそのレイアウトを使う全員に反映されます。
- **個人リスト列（`sys_user_preference`）**: ユーザーがリスト ヘッダーの歯車アイコンをクリックして列を並べ替えたときに自動作成されます。パーソナライズは**その単一ユーザーにのみ**適用され、同僚の更新セット レイアウトを上書きすることはなく、**Reset to column defaults** でいつでも初期化できます。

### 2. タグ: 柔軟なブックマークであり、チーム キューの代替にはならない

**タグ（Tags）**を使うと、複数のテーブルを横断して個別のレコードにラベルを付け（たとえばインシデント、問題、変更の 3 つに `shift-handover-follow` を付与）、**My Tagged Documents** からまとめて参照できます。試験で重要なタグの仕様は次のとおりです。
- タグは基盤のタスク テーブル上のフィールドではなく、**メタデータ ラベル**（`label` と `label_entry` テーブル）です。
- タグを付与しても**読み取りアクセス権は一切付与されません**（制限された HR やセキュリティ レコードに共有タグを付けても、ACL 権限のないユーザーにはそのレコードは見えません）。
- タグはメール通知を送信せず、SLA や割り当てワークフローも制御しません。シフト用の運用キューには **Group 保存済みフィルター**（または割り当てグループ キュー）を使ってください。
- `label_entry` レコードはアプリケーション設定ではなくユーザー生成の運用タグであるため、チームのワークフロー定義として更新セットに捕捉されることは**ありません**。

### 典型的な失敗モードと試験選択肢の見分け方

フィルター、ビュー、タグを選ぶ際は、次の 3 つの運用上の罠に注意してください。
- **チームの列を直すために `Personalize List` に手を伸ばす**: 歯車アイコンをクリックして直るのは自分の画面だけです。すべての Tier-1 担当者向けに `Caller.Location` や `SLA due` を追加するには、DEV で **Configure > List Layout** を使って対象の `sys_ui_view` を編集します。
- **シフト引き継ぎに `Group 保存済みフィルター` ではなく `Tag` を共有する**: タグは毎回のレコードに手動クリックが必要で件数が増えると破綻しますが、Group 保存済みフィルターはリアルタイムのチケット条件（`Assignment group = Network Operations AND Assigned to is empty`）を動的に評価します。
- **共有ビューや共有フィルター内の ACL フィルタリングを忘れる**: `Visible to: Everyone` のフィルターも `Global` なリスト ビューも、テーブルやフィールドの ACL をバイパスしません。権限のない閲覧者には制限レコードは非表示のまま保たれます。

### ガバナンスの実例: シフト引き継ぎキューと個人ブックマークの併用

3 交代制で運用する 24 時間 365 日の Network Operations Center を考えてみます。以前は担当者が `handover` というアドホックなタグで緊急チケットに印を付けていましたが、1 週間以内に 2 つの問題が発生しました。新しく加わった業務委託者が読み取り権限を持たないため以前のタグ付きレコードを見られないこと、そして昨日タグ付けしたチケットが `Resolved` になった後も一覧に残り続けたことです。

このタグ運用をガバナンスの効いた **`Group` 保存済みフィルター（`sys_filter`）**へ置き換えたところ、両方の問題がすっきり解決しました。
1. **フィルター条件**: `Active = true`、`Assignment group = Network Operations`、`State is not Resolved`、`Priority is one of 1 (Critical), 2 (High)`。
2. **リスト ビューの整合**: チーム リーダーは DEV の **Configure > List Layout**（`Default view`）で、`Priority`、`State`、`Assigned to`、`Updated` が表示されるように揃え、担当者が毎回個人列を並べ替える手間をなくしました。
3. **動的更新**: エンジニアがインシデントを解決した瞬間にシフト キューから自動で外れ、一方 **Tags（`My Tagged Documents`）**はトリアージ中の任意な個人ブックマーク用途のみに限定して残しました。

## ステップバイステップのチーム設定と引き継ぎ検証

```text
1. Build & count-check condition: Assignment group is Network Operations AND Active is true.
2. Click Save -> Name: "Duty Queue: Network Open" -> Visible to: Group -> Network Operations.
3. Have the individual analyst add a private Tag ("watch-shift") to her three followed records.
4. Impersonate a second Network Operations member in TEST:
   - Confirm "Duty Queue: Network Open" appears under List Context Menu > Filters and returns exact rows.
   - Confirm the analyst's private "watch-shift" tag is NOT visible to teammates.
5. Document the filter owner in the team handover runbook, and verify via non-admin impersonation in TEST that restricted HR or security records tagged during triage remain hidden by table ACLs.
```

:::predict 回答する前に予測してください: ある担当者が HR ケースに `network-review` という共有タグを付けた場合、`Network Operations` の同僚はそのタグ一覧から該当 HR ケースを開けるでしょうか。
**いいえ、開けません。** タグは**アクセス制御リスト（ACL）を一切上書きしません**。たとえタグ自体をグループと共有していても、ServiceNow は読み取りのたびにテーブルおよびレコードの ACL を評価するため、HR ロールを持たない同僚には制限されたレコードは表示されません。
:::

:::warning 保存済みフィルター、ビュー、タグにおけるよくある落とし穴
- **誤って `Visible to: Everyone` で個人フィルターを保存する**: テスト的な条件で全ユーザーのフィルター ドロップダウンが散らかります。保存前に可視性ラジオ ボタンを必ず確認してください。
- **共有のシフト キューとして個人用タグを使う**: 同僚はプライベート タグを見られず、タグは作業ルーティングや SLA 追跡を行いません。
- **チーム リーダーの異動時に共有フィルターを放置する**: 所有者を明確に定め、グループ名の変更や廃止のたびに共有フィルターを棚卸ししてください。
- **リスト ビューと保存済みフィルターを混同する**: **View** は*どの列やフォーム セクションを表示するか*を制御し、**Filter** は*どの行を抽出するか*を制御します。
- **タグを共有すればタグ付きレコードへのアクセス権も付与されると思い込む**: レコードの可視性は常に下層の ACL が決定します。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-3.1 保存済みフィルター・タグ チェックリスト
- 適切な可視性（`Me`、`Group`、`Everyone`）、明確な命名、所有者管理を備えて保存済みフィルターを設定できること。
- **保存済みフィルター**（再利用可能な行クエリ）、**リスト ビュー / リスト レイアウト**（共有の列配置）、**Personalize List**（ユーザー単位の列）、**タグ**（データを変更せず ACL もバイパスしないテーブル横断ラベル）を区別できること。
- テスト インスタンスで別のグループ メンバーになりすまし、共有フィルターの表示と個人タグの秘匿性を検証できること。
:::
