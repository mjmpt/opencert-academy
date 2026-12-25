---
id: snowcsa-l-3.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.2]
lang: ja
title: "フォームの構造: レイアウト、セクション、関連リスト"
summary: "ビュー、セクション、フィールド、関連リストからフォームがどのように構成されるかを説明し、基盤のデータを壊さずにレイアウトを変更する方法を学びます。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/configure-form-layout.html
    title: "Configuring the form layout (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Create sections on forms to help group related fields together"]
  - url: https://www.servicenow.com/docs/r/platform-administration/basic-form-administration.html
    title: "Form configuration (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Form configuration involves changing the form layout"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief インシデント フォームのチケット: 昨日のレイアウト編集後に Resolution code が消えた
サービス デスク担当者から、フォーム整理の直後にインシデント フォームから **Resolution code** フィールドが消え、過去の解決データが消去されたのではないかと心配する連絡が入りました。`Default view` で **Configure > Form Layout** を確認したところ、そのフィールドは単に `Resolution Information` セクションから外れただけであり、データベース上に保存されている値はすべて完全に無傷のまま残っていることがわかりました。
:::

## ServiceNow フォームを構成する 4 つの明確なレイヤー

| フォーム レイヤー | 制御対象 | 保存場所 | 編集時の影響 |
|---|---|---|---|
| **テーブル フィールド（Dictionary）** | 基盤の列、データ型、最大長、格納値（`sys_dictionary`） | テーブルのデータベース スキーマ | Dictionary から列を削除するとデータも削除されます。フォーム上で非表示にしてもデータが消えることは**決してありません** |
| **フォーム ビュー（`sys_ui_view`）** | 対象者別レイアウト（`Default view`、`Self Service`、`Major Incident`、`Workspace`） | UI ビュー メタデータ | `Default view` を編集しても `Self Service` ビューは自動変更されません |
| **フォーム セクション** | 論理的なフィールド グループ（`Notes`、`Related Records`、`Resolution Information`）。Tabbed Forms 有効時は**タブ**として表示 | フォーム セクション メタデータ | 読む順序や担当者の入力フローを制御します |
| **関連リスト（Related Lists）** | 現在のレコードを参照する**参照フィールド**によって駆動されるフォーム下部の子リスト（例: Child Incidents、Affected CIs、Task SLAs） | ビューごとの関連リスト レイアウト | 関連リスト内で **New** をクリックすると子レコード側のリンク参照フィールドが自動入力されます |
| **フォーム アノテーション** | フォーム上の読み取り専用ヘルプ バナーや区切り線 | ビュー定義のみ | **データを一切保存しません**。担当者が警告を実際に読めるよう簡潔かつ最小限に留めてください |

## Form Design、Form Layout、Form Builder の違い

ServiceNow にはフォームと関連リストを構成するための 4 つの主要なエディターがあります（いずれも DEV で編集すると更新セットに捕捉されます）。
- **Configure > Form Design**: ドラッグ アンド ドロップのキャンバス上でフィールド配置、新規セクション作成、テーブルへの新規フィールド型追加、ビュー間の切り替えを手早く行えます。
- **Configure > Form Layout**: クラシックなスラッシバケット（`Available` <-> `Selected`）画面です。参照先親テーブルのフィールドを**ドットウォーキング**でフォームへ引き込む操作（たとえば Incident フォーム上に `Caller.Location` を配置する）や素早い新規列作成に特に便利です。
- **Form Builder**（Next Experience）: Core UI ビューと Workspace ビューを並べて編集し、デザイン キャンバスを離れずに各ビューポートでのレイアウトをプレビューできるモダンなビジュアル ワークスペースです。
- **Configure > Related Lists**: フォーム下部にどの関連子テーブルを表示するかを制御する専用スラッシバケットです（関連リスト自体の列は、関連リスト内部の **Configure > List Layout** で設定します）。

### Dictionary エントリ、ラベル、UI フォーマッター

フォーム上へフィールドをドラッグする前に、その要望が**新しい Dictionary フィールド**、**ビュー固有のレイアウト変更**、または**読み取り専用フォーマッター**のいずれを求めているのかを見極めてください。

- **Dictionary（`sys_dictionary`）**: 基盤の列名（`u_impacted_site`）、データ型（`String`、`Reference`、`Choice`、`True/False`）、最大長、テーブル所有権を定義します。Form Design や Form Layout で新規フィールドを作成すると、たとえ 1 つのビューにしか配置しなくてもテーブル上の*全ビュー*に共通する Dictionary 列が作成されます。
- **フィールド ラベル（`sys_documentation`）**: テーブルおよび言語ごとの人間向け表示ラベルとヒントを格納します。`task` 上のラベルを変更するか `incident` 上で変更するかによって、子テーブル全体へ波及するか `incident` 固有の上書きになるかが決まります。
- **Personalize Form（フォーム上の歯車/ドット メニュー）**: 個々のユーザーが自分のセッションのみを対象に非必須フィールドを非表示にできます（`sys_user_preference`）。共有フォーム レイアウトを変えたり、UI ポリシーやデータ ポリシーで必須指定されたフィールドを外したりすることはありません。
- **フォーム アノテーションとフォーマッター**: アノテーションはフォーム上にインラインの案内文や警告バナーを挿入し、フォーマッター（`Activity` ストリームや `Process Flow` など）は生のデータベース列を増やすことなく動的なワークフロー情報を描画します。

## `Resolution code` を安全に復元しデータの無傷を証明する手順

```text
1. Open an Incident record and confirm the active View name in the form header (Default view).
2. Open Form Context Menu > Configure > Form Layout (or Form Design).
3. Select Section: "Resolution Information" (verify View name is "Default view").
4. Move "Resolution code" from Available back into Selected right beside "Resolution notes" -> Save.
5. Open an older resolved Incident in a fresh session (and check incident.list) to confirm
   stored values render immediately and Related Lists (e.g., Problem / Task SLAs) remain intact.
```

### フィールドの配置順序とビュー選択が運用上重要である理由

担当者が業務を進める時系列（Caller -> Category/Service -> Assignment -> Work Notes -> Resolution）に合わせて必須フィールドをセクション上部に配置すると、入力漏れによる差し戻しが減ります。セクションの並べ替えは必ず**プロセス オーナー**と調整し、`Default view` や `Workspace` を使っている担当者向けなのに誤って `Self Service` を編集してしまうことがないよう、変更チケットには正確な **View 名 + Section 名** を記録してください。

### 典型的な失敗モードと試験選択肢の見分け方

フォーム設計では次の 3 つのミスが繰り返し手戻りと試験のひっかけを生みます。

- **Form Design からの削除 vs Dictionary からの削除**: Form Design のキャンバス上からフィールドを取り除いても、その**フォーム ビュー（`sys_ui_section`）から非表示になるだけ**です。列と過去データは `sys_dictionary` 内にそのまま残ります。一方、**System Definition > Dictionary** で列自体を削除すると、あらゆるビューにわたって列が完全に消去され格納データも失われます。
- **ドットウォーキングした参照先フィールドの編集可否の認識**: **Form Layout** を使って `Caller.Email` や `Caller.Location` を Incident フォームへ引き込むと担当者はユーザー情報を素早く確認できますが、そのドットウォーキングされた親フィールドを Incident フォーム上から直接編集すると、`incident` 上のコピーではなく `sys_user` テーブル本体が（ACL で許可されていれば）書き換わります。親レコードの直接更新を意図していない限り、UI ポリシーまたは ACL で読み取り専用にロックしてください。
- **更新セット内で誤ったビューを編集する**: 保存前に Form Design、Form Layout、Form Builder の上部にある **View** セレクターを必ず確認し、変更後は TEST 環境で ITIL エージェントになりすまして Core UI（`Default view`）と Service Operations Workspace（`Workspace`）の双方が期待どおりに動くか検証してください。

### フォーム作業時に適切なエディターを選ぶ基準

どのエディターを最初に開くか迷ったら、次のシンプルな基準で判断してください。セクションを再編したり、新規列を追加したり、2 列レイアウトを視覚的に整えたりする場合は **Form Design** または **Form Builder** を使います。`Show Related Fields` を使って親テーブルのフィールドを**ドットウォーキング**で画面へ確実に配置したい場合は **Form Layout** に切り替えます。そして、メイン フォームの下部に `Affected CIs`、`Outages`、`Task SLAs` のような子レコード一覧を表示したい場合は **Configure > Related Lists** を開きます。

:::predict 確認する前に診断してください: 管理者が Form Design を使って `Incident` の `Default view` から `Business service` フィールドを取り除いた場合、50,000 件のクローズ済みインシデントに保存されている `Business service` の値はどうなるでしょうか。
**何も失われません。** フォーム ビューからフィールドを削除してもその視覚レイアウトから外れるだけで、列は `sys_dictionary` に残り、50,000 件すべてのデータベース値は無傷のまま保持され、リストやレポートにも表示され続け、`Major Incident` や `Workspace` などの他ビューでも引き続き正常に表示されます。
:::

:::warning ServiceNow CSA におけるフォーム設定のよくある落とし穴
- **フォームからフィールドが消えただけでデータが削除されたとパニックになる**: まず **View 名** と **Form Layout** を確認してください。ビュー上で非表示にしてもテーブル データは決して消えません。
- **誤った View を編集する**: `Default view` への変更は、`Self Service` ビューや `Workspace` ビューの欠落フィールドを修復しません。
- **Reference フィールド（または M2M 関係）なしに関連リストが出ると期待する**: 関連リストは、子レコード側に親レコードを指す Reference フィールドが存在することで初めて成立します。
- **フォーム アノテーションを乱用する**: アノテーションはデータを保存しません。長い警告バナーを各セクションに貼り付けると警告疲れを招きます。
- **Personalize Form（ユーザー アイコン）がユーザー単位で任意フィールドを隠せることを忘れる**: 1 人の担当者だけに非必須フィールドが見えない場合は、共有 Form Layout を変更する前にその本人の **Personalize Form** チェックボックスを確認してください。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-3.2 フォーム構造チェックリスト
- テーブル Dictionary フィールド（データ格納）、**ビュー**（対象者別レイアウト）、**セクション**（フィールド グループ/タブ）、**関連リスト**（参照フィールドで連結された子レコード）、**アノテーション**（表示専用テキスト）を区別できること。
- 正しいビューの中で **Form Design**、**Form Layout**（ドットウォーキング含む）、**Form Builder**、**Configure > Related Lists** を使い分けられること。
- 格納データを疑う前に、Personalize Form（単一ユーザー）vs ビュー レイアウト（そのビューの全ユーザー）vs UI ポリシー/ACL ルールの順でフィールド欠落の原因を診断できること。
:::
