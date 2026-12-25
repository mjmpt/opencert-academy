---
id: snowcsa-l-4.3
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-4.3]
lang: ja
title: "Workflow Studio フローによる自動化"
summary: "適切なトリガー、アクション、ロジックでフローを設計し、実行を安全にテストして、プロセスに適した場面でスクリプトではなくフローを選択する方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/build-workflows/workflow-studio/flows.html
    title: "Building flows in Workflow Studio (ServiceNow Docs)"
    checked: 2026-12-17
    expect: ["process automation builder used to create flows"]
  - url: https://www.servicenow.com/docs/r/application-development/flow-designer.html
    title: "Flow Designer (ServiceNow Docs)"
    checked: 2026-12-17
    expect: ["record operations without having to code", "using Flow Designer over the legacy workflow"]
  - url: https://www.servicenow.com/docs/r/build-workflows/workflow-studio/flow-triggers.html
    title: "Flow trigger types (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Inbound Email Triggers", "greater control over email attachments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 自動化モダナイゼーション チケット: 壊れやすい旧式ワークフローを Workflow Studio Flow に置き換える
従来の Workflow Editor 図がトラブルシューティングしづらく修正リスクも高いため、アクセス申請の承認が上長の受信箱で滞留しています。明確な **Trigger**、条件付きの **Flow Logic**、**Ask for Approval**、再利用可能な **Subflows/Actions**、**Data Pills**、そして完全な **Execution Details** を備えた **Workflow Studio（Flow Designer）** でプロセスを再構築することで、あらゆる承認判断を透明かつアップグレード安全にできます。
:::

## Workflow Studio の構造: Triggers、Actions、Flow Logic、Data Pills

**Workflow Studio** は、**Flow Designer**、Subflows、Actions、Decision Tables、Playbooks を統合する ServiceNow のプロセス自動化ビルダーであり、すべての新規自動化において従来の **Workflow Editor** に代わる存在です。ServiceNow がレガシー ワークフローよりも Flow を推奨しているのは、Flow がカスタム スクリプトなしで読みやすい自然言語ステップとしてレコード操作を表現でき、リリースをまたいでアップグレード安全であり、モジュール式の Actions や Spokes を再利用し、トラブルシューティング用の詳細なステップ別 **Execution Details** を残せるためです。

```oca-walkthrough
{
  "id": "snowcsa-l-4-3-flow-studio",
  "mode": "flow",
  "title": "Workflow Studio Flow の実行: Trigger -> Flow Logic -> Approval -> 実行証跡",
  "caption": "Record Created トリガーで起動した Workflow Studio Flow が、Data Pills 経由でライブ レコード値を条件分岐と承認へ引き渡し、Execution Details に全ステップを記録する様子を確認します。",
  "trademark": "Original OpenCert Academy architectural diagram based on ServiceNow Workflow Studio / Flow Designer documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "trig", "label": "1. Trigger", "sub": "Record | Schedule | App | Inbound Email" },
    { "id": "logic", "label": "2. Flow Logic", "sub": "If / Else If / Wait / For Each" },
    { "id": "act", "label": "3. アクションとデータ ピル", "sub": "Ask for Approval -> Create Task / Email" },
    { "id": "exec", "label": "4. Execution Details", "sub": "ステップ入出力と分岐監査" }
  ],
  "edges": [
    { "from": "trig", "to": "logic" },
    { "from": "logic", "to": "act" },
    { "from": "act", "to": "exec" }
  ],
  "steps": [
    {
      "active": ["trig"],
      "label": "ステップ 1: Trigger が Flow の開始タイミングを正確に定義する",
      "note": "Record トリガー（Created、Updated、Created or Updated）、Date/Schedule トリガー（Daily、Monthly）、Application トリガー（Service Catalog、SLA、Inbound Email）、または REST トリガーから選択します。"
    },
    {
      "active": ["trig", "logic"],
      "label": "ステップ 2: Flow Logic が Trigger の Data Pills を使って動的に分岐する",
      "note": "各トリガーとアクションは出力を右側の Data Panel にドラッグ アンド ドロップ可能な Data Pills として公開します。If 分岐が Access Level == High を判定し、2 段階承認と 1 段階承認を切り替えます。"
    },
    {
      "active": ["act"],
      "label": "ステップ 3: Ask for Approval は承認者が応答するまで待機状態で安全に停止する",
      "note": "Ask for Approval アクションはサーバー スレッドを占有せずに Waiting 状態で実行を一時停止し、Approved になると後続アクションが Data Pills を使ってフルフィルメント タスク作成と結果通知メールを送信します。"
    },
    {
      "active": ["exec"],
      "label": "ステップ 4: Activate の前に Test ボタンと Execution Details で全分岐を証明する",
      "note": "TEST 環境の実際のテスト レコードに対して Flow Designer の Test ボタンを実行し、Activate を押す前に Execution Details で正確な Data Pill 入出力、選択された分岐、実行時エラーがゼロであることを確認します。"
    }
  ]
}
```

すべての Flow は単一の **Trigger** から始まり、いつ自動化が起動するか、そして右側の Data Panel に最初のどの **Data Pills** が現れるかを決定します。起動後の Flow は **Actions** と **Flow Logic** を順に処理します。前のステップが出力を構造化されたピルとして Data Panel へ公開するため、管理者は `GlideRecord` コードを 1 行も書かずに、トリガー元の Requested Item から `Requested Item -> Requested for -> Manager` へ直接ドットウォーキングして **Ask for Approval** に渡せます。文字列の軽微な整形や日付フォーマットが必要な場合は、組み込みの **Data Pill Transforms** を使って Flow の可読性を保ったままインラインで変換できます。

### 保守しやすい Trigger 設計と更新ストームの回避

適切なトリガー種別と実行オプションを選ぶことでインスタンスのスループットを守れます。

- **Record トリガー**: 特定テーブルと条件フィルターに対して `Created`、`Updated`、または `Created or Updated` で発火します。`Updated` や `Created or Updated` では **Run Trigger** 設定に細心の注意を払ってください。**Once** は条件を満たした初回のみ実行し、**For every update**（または **Always**）は条件一致の保存たびに実行し、**Only if not currently running** は素早く連続編集されるチケットで重複する Flow コンテキストが同時起動するのを防ぎます。
- **Date / Scheduled トリガー**: カレンダー周期（`Daily`、`Weekly`、`Monthly`、`Repeat`、`Run Once`）で実行され、夜間の期限超過タスク通知や週次の古い CI 棚卸しに適しています。
- **Application トリガー**: **Service Catalog**（Catalog Item へ Flow を紐づける際に必須）、**SLA Task**（SLA 経過割合マイルストーンのエスカレーション用）、**Knowledge Management**、**Inbound Email** などプラットフォーム サブシステムと連携します。Inbound Email トリガーは従来の Inbound Email Actions と比べて送信者検証、添付ファイル制御、処理停止条件をより細かく制御できるため、メール起点のチケット作成を監査しやすくなります。
- **REST API トリガー**: 認可された外部システムが構造化リクエスト ペイロード付きのエンドポイント経由で非同期に Flow を起動できるようにします。

### Actions、Spokes、Subflows、Decision Tables の活用

モジュール化された構成によって大規模な自動化も読みやすく保てます。

- **Actions**: *Look Up Record*、*Create Task*、*Update Record*、*Wait for Condition*、*Ask for Approval*、*Send Email* といった個別処理を実行します。管理者は `sys_id` 値をハードコーディングするのではなく Data Pills をドラッグして Action 入力を設定します。
- **Spokes**: 多くの場合 **Integration Hub** を通じて提供されるスコープ付きアプリケーション パッケージで、Microsoft Teams チャネル作成、Jira 課題更新、ID グループ プロビジョニングといった外部ベンダー向けの事前構築済み Actions をまとめます。
- **Subflows**: 明示的な **Inputs** と **Outputs** を持つ複数ステップの処理をパッケージ化しますが、**自身の Trigger は一切持ちません**。複数の Catalog Flow、UI Action、サーバー スクリプト（`sn_fd.FlowAPI` 経由）から 1 つの共有 Subflow を呼び出すことで、セキュリティ グループ付与や監査ログ処理を 1 か所で管理できます。
- **Decision Tables**: 地域と金額しきい値ごとの承認グループといった頻繁に変わるルーティング表を Flow 図から切り離します。**Make a Decision** を呼び出せば、プロセス オーナーは周囲の Flow 構造を編集・再テストせずにスプレッドシート風の表で行を更新できます。

## Triggers、Subflows、Spokes、および Flow と Business Rule の使い分け

| Workflow Studio 要素 | 役割 | CSA 試験の重要ポイント |
|---|---|---|
| **Trigger** | Flow を開始する（`Record`、`Date/Scheduled`、`Service Catalog`、`Inbound Email`、`SLA`） | 正確に絞ること。高負荷テーブルで緩い条件の `Created or Updated` にすると実行が溢れます |
| **Action & Spoke** | 再利用可能な最小ステップ（*Create Record*、*Look Up Records*、*Ask for Approval*、*Send Email* 等）。**Spokes** は外部システム用のスコープ付き Actions を束ねます（Integration Hub） | 右側 Data Panel の **Data Pills** を使って出力を次ステップへ引き渡します |
| **Subflow** | **Inputs と Outputs** を持つが **独自の Trigger を持たない**再利用可能な Actions & Logic 列 | 重複ロジックをなくすため、複数の Flows、Scripts、Actions から呼び出されます |
| **Flow Logic** | `If`、`Else If`、`Else`、`For Each`、`Do the following until`、`Wait for a duration`、`Try` | 深夜 3 時の当番管理者がすぐ読めるよう、ネストは浅く保ちます |
| **Execution Details** | 毎回の実行の完全なランタイム トレース（入力、解決された Data Pills、採用分岐、状態、エラー） | **Activate** を押す前に必ず TEST で True/False の**双方**の分岐を検証します |

### 実行時セキュリティ、`Run As`、権限境界

Flow の実行はセキュリティ境界をまたぐため、管理者が意図を持って統制する必要があります。Flow の作成や管理には、グローバルな `admin` を配るのではなく `flow_designer`（実行監視なら `flow_operator`）といった委任ロールを割り当てます。Flow Properties 内の **Run As** 設定は、Actions がレコードを読み書きする際に誰の権限を適用するかを決定します。

1. **System User**: 権限の少ないエンド ユーザーがトリガー元の Catalog Item を送信した場合でも、完全なシステム権限でデータベース ステップを実行します。申請者自身には手動操作させたくないバックエンド履行更新を処理したい場面で慎重に使い、同時に機微な入力値を保護してください。
2. **User who initiates session**: Flow 実行時にトリガーしたユーザー本人の ACL をそのまま強制します。権限の低い申請者が、この設定になった Flow を起動し、その Flow が制限付きの `cmdb_ci` テーブルを更新しようとすると、Execution Details 上で認可エラーによりステップが失敗します。

この違いを押さえておけば、本番稼働後によく起きるトラブル、すなわち「`admin` がテストしたときは *User who initiates session* のまま成功したのに、本番公開後に一般社員が申請した瞬間に一斉エラーになる」という事態を防げます。

### Workflow Studio Flow と Business Rule の選び分け

- 複数ステップの業務プロセス、人間による承認（`Ask for Approval`）、待機期間や外部マイルストーンの待ち合わせ、Service Catalog フルフィルメント、通知、Integration Hub Spoke 連携には **Workflow Studio Flow** を選びます。Flow はローコードの保守性、非同期バックグラウンド実行、視覚的な実行履歴を提供します。
- コミット直前の同期的な即時データベース検証（`Before` ビジネス ルールで `current.setAbortAction(true)` を使って無効な保存をリアルタイムに阻止）や、ユーザーがフォームを再読み込みする前に同一トランザクション内で必ず完了しなければならない超軽量な単一フィールド計算には **Business Rule** を選びます。

### 安全なテストと Execution Details の診断

Flow を有効化する前に、制御された非本番テストレコード（`TEST` インスタンス）に対して Workflow Studio 内の **Test** ボタンを使用します。テストを実行すると即座に **Execution Details** トレースが生成され、各ステップの状態（*Complete*、*Waiting*、*Error*、*Cancelled*）、評価された正確な入力値、解決済みの Data Pills、Actions が返した出力を確認できます。必ず承認パスと却下パスの**双方**、さらに期待していた Data Pill（ユーザーの `Manager` など）が空だった場合のエッジ ケースまでテストしてください。実行が *Error* になったときは、無闇にレコードを再トリガーせず、まず **Error Handler / Try** ブロックと失敗した Action のステップ メッセージを確認します。最後に、**Save** をクリックしただけでは下書きリビジョンが保存されるだけであり、**Activate** をクリックする（かつ昇格後の更新セット側でも有効化状態を確認する）までライブ イベントで自動起動しない点を忘れないでください。

:::predict 構築する前に判断してください: 3 つの別々の Catalog Flow がすべて「AD グループ付与 + 監査ログ記録 + 上長通知」というまったく同じ 4 ステップ処理を必要としています。4 つのアクションを 3 つの Flow にコピー＆ペーストすべきでしょうか、それとも **Subflow** を作るべきでしょうか。
**Subflow** を構築してください。**Subflow** は **Inputs と Outputs** を持ち（独自の Trigger は持たず）、3 つの Flow すべてから呼び出せるため、変更箇所を 1 つの中央場所に保ち 3 つの別々の図へロジックを重複させずに済みます。
:::

:::warning Workflow Studio / Flow Designer におけるよくある落とし穴
- **新規の自動化を従来の Workflow Editor で構築する**: ServiceNow は新規プロセスに Workflow Studio Flows を推奨しています。レガシー ワークフローは明確な理由がある既存資産の保守に限定してください。
- **高ボリューム テーブルで条件を絞らず `Updated` トリガーを設定する**: 何千件もの不要な実行を引き起こしインスタンスを遅延させます。狭いフィルター条件と適切な **Run Trigger** モード（*Once* vs *For every update*）を組み合わせてください。
- **`Run As` が *User who initiates session* のまま `admin` アカウントだけでテストする**: 本番で一般申請者に降りかかる ACL 失敗を隠してしまいます。実申請者になりすましてテストするか、妥当な箇所では意図的に *Run As: System User* を設定してください。
- **図を見ただけで Flow を Activate する**: 必ず正常系と例外レコードの両方で **Test** ボタンを実行し、**Execution Details** で空の Data Pills や想定外の分岐がないか確認してください。
- **`Save` だけで満足して `Activate` を忘れる**: 保存されただけの Flow は明示的に有効化（および昇格前の TEST 検証）されるまでドラフト状態のまま停止します。
- **Flow と Subflow を混同する**: **Flow** は **Trigger** から自動起動し、**Subflow** は Trigger を持たず呼び出されたときにのみ実行されます。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-4.3 Workflow Studio チェックリスト
- 新規プロセス自動化において **Workflow Studio / Flow Designer** が従来の Workflow Editor を置き換える理由を説明できること。
- すべてのコア Flow 要素、すなわち **Triggers**（Record、Scheduled、Service Catalog、Inbound Email、REST）、**Actions**、**Spokes**、**Flow Logic**、**Decision Tables**、**Data Pills**、および **Subflows**（Trigger なし、再利用可能な Inputs/Outputs）を識別できること。
- **Activate** する前に **Test** アクションと **Execution Details** で Flow を検証し、`Run As` 権限（`System User` vs 起動ユーザー）を管理し、非同期 Flow と同期 `Before` Business Rule を適切に使い分けられること。
:::
