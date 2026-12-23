---
id: sfadmin-l-2.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-2.2]
lang: ja
title: "FlexiPage、割当管理、およびページガバナンス"
summary: "FlexiPage メタデータの依存関係、安全な整理・復旧手順、および Sandbox から本番への展開ガバナンスを解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/lightning_app_builder/lightning_app_builder_intro
    title: "Get Started with the Lightning App Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Lightning App Builder", "Lightning page"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ガバナンスチケット: Sandbox から本番への展開後に壊れた FlexiPage
3 名の管理者が繁忙期に Account と Case の Lightning Page を本番で直接編集した結果、ある営業チームでは Activity Timeline が消え、地域チームでは新しい Q4 ダッシュボードではなく古い Home Page が表示される事態になりました。Setup を確認すると、`Account_Record_Page_v2`、`Account_Record_Page_NEW`、`Account_Final` のように似たような Account FlexiPage が 11 個も並んでいます。Lightning Page が `FlexiPage` メタデータとして保存される仕組みを理解し、有効な割り当てを監査し、不要バージョンを安全に整理したうえで、再現性のある Sandbox から本番へのガバナンス手順を確立する必要があります。
:::

## FlexiPage は Lightning Page の裏側にあるメタデータ

内部的に、Lightning App Builder で作成されたすべての Lightning Page は **`FlexiPage`** メタデータとして保存されます。カスタムオブジェクトや Flow と同じように、Change Set、Salesforce CLI(SFDX)、Git リポジトリ内で検査、検索、展開、バージョン管理ができます。

Outbound Change Set に FlexiPage(**Lightning Page** コンポーネント種別)を追加するときは、そのページが参照している依存関係を確認してください。FlexiPage はカスタム項目、**Custom Action**、**Quick Action**、**Lightning Web Component**、**Report Chart**、さらに表示フィルター内で参照する **Permission Set** に依存することがよくあります。参照されているカスタム項目や Custom Permission を Change Set に入れ忘れると、本番検証時にコンポーネント欠損エラーで展開が失敗します。

| FlexiPage 内のコンポーネント | ターゲット組織または Change Set に必須か | 見落とした場合の典型的な障害 |
|---|---|---|
| カスタム項目(Dynamic Forms) | はい | 展開失敗: 無効な項目参照 |
| Custom Permission(表示フィルター) | はい | 表示ルールが機能しない、または展開失敗 |
| Lightning Web Component / Aura | はい | 検証時にコンポーネント欠損エラー |
| Report(Report Chart で使用) | はい(共有フォルダ含む) | チャートが空表示または読み込み失敗 |
| アプリ割り当て / 有効化 | 展開後に再確認 | 非アクティブで展開、または期待した App/Profile に未反映 |

予定された展開ウィンドウの前には、必ず本番環境で **Validate Only**(または Full Copy Sandbox でのドライラン)を実行してください。

## 古い FlexiPage を廃止する前に割り当てを監査する

ラベルに `OLD` や `Copy` と書かれているからといって、FlexiPage を盲目的に削除してはいけません。見落とされていた地域 Profile や特殊な Record Type が、いまもそのページを直接指している可能性があります。

Setup > User Interface > Lightning App Builder では、次の安全な廃止チェックリストに従ってください。

1. 候補の FlexiPage を開き、変更を保存せずに **Activation** をクリックして、正確な **Org Default**、**App Default**、**App、Record Type、および Profile** の割り当てを確認します。
2. App Manager で **Lightning Apps** を点検し、有効なアプリのナビゲーション項目から App Page が参照されていないことを確認します。
3. 可能であれば **Where is this used?** をクリックするか、VS Code / Salesforce CLI でメタデータ参照を検索し、Flow、タブ、Utility Bar から参照されていないことを確かめます。
4. 削除や上書きの前に現行の本番バックアップとしてリネームまたは複製し、万一のロールバックを 2 分以内に行えるよう以前のアクティブ FlexiPage API 名を変更チケットへ記録します。

## 命名規則と App Default でページの乱立を防ぐ

冒頭のチケットで 11 個もの重複 Account ページが生まれた原因は、管理者が **Dynamic Forms** の表示ルールや Sandbox + Git でのバージョン管理を使わず、小さな修正のたびにページを複製したことです。

すべての組織で、次の 4 つの軽量ガバナンスルールを採用しましょう。

- **命名規則を 1 つに統一**: `<Object>_<Audience>_<Purpose>`(例: `Account_Sales_RecordPage`、`Case_SupportConsole_RecordPage`)を使い、`v2`、`new`、`final`、イニシャルなどの接尾辞を禁止します。
- **複製より条件付き表示を優先**: 2 つのチームでレイアウトの 80% が共通なら、Dynamic Forms フィルターを使った 1 つの統合 Record Page にします。全体の列構成、タブ、コンポーネントが根本的に異なる場合だけ別の FlexiPage を作成します。
- **清潔な Org Default を常に維持**: 主要オブジェクトと Home Page には必ず動作するフォールバックページを設定し、新規 Profile や新規アプリが空画面や壊れた画面に落ちないようにします。
- **Sandbox で編集し前方展開**: 承認済みの緊急ホットフィックスを除き、稼働中の本番 FlexiPage を直接編集することを禁止します。

## ページ割り当てが壊れたときに素早く復旧する

チームから「Activity Timeline が消えた」「違う Home Page が出ている」とチケットが上がっても、すぐに一からコンポーネントを作り直してはいけません。次の 3 ステップで迅速に切り分けます。

1. 影響を受けたユーザーの**正確な App、Record Type、Profile**を確認します(App Default は Org Default に勝ち、App + Record Type + Profile はその両方に勝つことを思い出してください)。
2. 割り当てられている FlexiPage を Lightning App Builder で開き、消えたコンポーネントが実はキャンバス上に残っているものの、**Component Visibility** フィルター(Profile 名や Custom Permission の変更など)で隠れていないか、**Phone** フォームファクターから外れていないかを確認します。
3. 誰かが誤って有効化割り当てを上書きしていた場合は、**Activation** から以前の FlexiPage へ戻し、ブラウザ再読み込み後に対象ユーザーへ反映されたことを確認します。

:::warning コンポーネントを非アクティブタブへ移すと読み込み挙動と見え方が変わる
サポートチームから右サイドバーの `SLA Clock` が消えたと連絡を受けたら、整理作業中に非アクティブなタブやアコーディオンセクションの中へドラッグされていないか確認してください。また **Dynamic Related List** のフィルターが、その地域の全レコードを除外していないかも点検しましょう。
:::

:::predict 管理者が Sandbox から本番へ更新済みの `Case_Support_RecordPage` FlexiPage を Change Set で展開し、展開は成功しました。しかしサポートエージェントが Case を開くと依然として以前のレイアウトが表示されます。最初に確認すべき点は何ですか。
本番環境での **Lightning Page Activation** 割り当てを確認してください。展開された FlexiPage が非アクティブのままであるか、より高い優先度を持つ既存の **App、Record Type、および Profile** 割り当てが古い FlexiPage を指したままになっている可能性があります。
:::

## リリース対応の FlexiPage マトリクスを文書化する

管理 Wiki に 1 つだけ最新の管理表を用意し、主要オブジェクト(`Account`、`Contact`、`Opportunity`、`Case`、`Home`)ごとに **Org Default** の FlexiPage API 名、**App Default**、**App/Record Type/Profile** の上書き割り当て、業務オーナー、最終変更チケットを記録します。Salesforce のリリースや組織改編が来たとき、この管理表があれば午後の当て推量作業が 5 分の影響評価に変わります。

## リリースアップデートと Sandbox から本番への昇格を調整する

Salesforce のメジャーリリース(Spring、Summer、Winter)では、Dynamic Related List フィルター、レスポンシブ列、条件付き書式ルールなど Lightning App Builder の新機能が定期的に追加されます。本番適用前のサンドボックスプレビュー期間中に、必ず **Preview Sandbox** で新機能をテストしてください。

変更した `FlexiPage` を **Outbound Change Set** で昇格させるときは、次の手順を踏みます。

1. **Lightning Page** の下で **Add** をクリックし、更新された FlexiPage を選択します。
2. **View/Add Dependencies** をクリックし、ページ内で参照される新規カスタム項目、Custom Permission、Quick Action、Lightning Web Component を取り込みます。
3. リリース準備ができていない無関係なオブジェクトや下書き Flow は除外します。
4. 承認された変更ウィンドウ内で展開する前に、本番(またはステージング用の Full Copy Sandbox)で **Validate Only** を実行し、参照欠損がゼロであることを確認します。

本番の FlexiPage バックアップと命名規則を清潔に保てば、将来のロールバックも数時間ではなく数分で完了します。

本番 FlexiPage を更新するたびに、API 名、展開日、Change Set またはプルリクエスト参照、担当業務リードを記したシンプルなリリースログを残してください。この軽量なログがあれば、数ヶ月後にレイアウトの経緯を確認する際、新しい管理者も即座に履歴を把握できます。

:::exam-lens FlexiPage の依存関係と有効化チェックを押さえる
Lightning Page は Change Set 内で **FlexiPage** メタデータコンポーネントとして扱われるため、依存する項目、Custom Permission、コンポーネントを必ず一緒に展開してください。展開後や割り当て変更後には、**Activation** の優先階層(**Org Default < App Default < App/Record Type/Profile**)を確認し、対象ユーザーの正確な App、Profile、Record Type を突き合わせることが重要です。
:::
