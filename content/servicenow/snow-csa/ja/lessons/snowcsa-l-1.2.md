---
id: snowcsa-l-1.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-1.2]
lang: ja
title: "Next Experience による統合ナビゲーションとパーソナライズ"
summary: "Next Experience の統合ナビゲーションで操作し、検索や履歴を活用して、他のユーザーの設定を変えずに個人設定を変更する方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/using-the-next-experience-global-header.html
    title: "Unified Navigation (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["provides controls for navigating your instance", "appears at the top of every page"]
  - url: https://www.servicenow.com/docs/r/platform-user-interface/next-experience-landing-page.html
    title: "Next Experience UI (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["personalized experience to drive productivity"]
  - url: https://www.servicenow.com/docs/r/platform-user-interface/managing-your-favorites.html
    title: "Managing your favorites (ServiceNow Docs)"
    checked: 2026-12-26
    expect: ["Favorites menu", "star icon"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief サービス デスク エスカレーション: 「アップグレード後に Incident メニューが消えた」
あるサービス デスク担当者が、同じインスタンスを隣で見ている同僚には普通に表示されているにもかかわらず、アップグレード後に自分の Incident アプリケーション メニューが消えたと報告しています。共有のアプリケーション メニューやロールを編集する前に、Next Experience の 4 つのレイヤー、すなわち**グローバル統合ナビゲーション（Unified Navigation）**、**アプリケーション メニューとグローバル検索（Global Search）の違い**、**個人アカウント設定**、および **Workspace ビュー**を正確に切り分ける必要があります。
:::

## Next Experience 統合ナビゲーション ヘッダーの構造

**Next Experience 統合ナビゲーション（Unified Navigation）**ヘッダーは、すべてのページの上部に常時配置され、主要なナビゲーション操作を 1 つのバナーに集約しています。

| ヘッダー コントロール | 役割とアクセス対象 | 適用範囲 |
|---|---|---|
| **All メニュー（Application Navigator）** | ログイン中のユーザーのロールで許可されたアプリケーションとモジュールを開きます。フィルター ボックスは**モジュール/メニュー名**を検索します（`incident.list` や `incident.do` などのショートカットも利用可能） | ロールでフィルターされたナビゲーション |
| **Favorites** | ユーザーがブックマークしたモジュール、リスト、フィルター済みビュー、特定レコード（並べ替え、名称変更、ピン留めが可能） | ログイン中ユーザー個人のみ |
| **History** | 最近アクセスしたリスト、フォーム、ワークスペースの時系列一覧 | ログイン中ユーザー個人のみ |
| **Workspaces** | Service Operations Workspace や Agent Workspace など、業務に特化した画面へ切り替えます | ロールでフィルターされたワークスペース |
| **Global Search** | ユーザーが読み取り権限を持つすべてのテーブルから**実際のレコード**（`INC0012345`、CI、KB 記事など）を検索します | ユーザーがアクセス可能なデータ |
| **Notifications & User Menu** | システム通知、**Preferences**（ランディング ページ、日時形式、アクセシビリティ、テーマ）、および管理者向けの **Impersonate User**（なりすまし） | ログイン中ユーザー個人のみ |

### All メニュー フィルターと Global Search の違い（CSA 定番の区別）

- **All メニュー フィルター**: **アプリケーションとモジュール**（ナビゲーション パス。たとえば `Incidents` と入力すると `Incident > Open` が見つかります）を検索します。All メニュー フィルターに `INC0012345` と入力しても何も見つかりません。
- **Global Search**: **データ レコード**（たとえば `INC0012345` と入力すると該当インシデント レコードを直接開きます）を検索します。モジュール名を Global Search に入力しても、なぜメニューが非表示なのかはわかりません。

### Next Experience 統合ナビゲーションと Core UI 左ナビゲーターの違い

従来の運用手順書や試験のひっかけ選択肢には、常に左側にピン留めされた Application Navigator サイドバーと Favorites/History タブが並んでいた旧 **Core UI（UI16）** レイアウトを参照するものが残っています。**Next Experience 統合ナビゲーション**では、それらの固定サイドバーが上部バーのドロップダウン メニュー（`All`、`Favorites`、`History`、`Workspaces`）へ移行し、フォーム領域を広く使うために折りたたむことも、ユーザーがピン留めして常時表示することもできます。両方のレイアウトを知っていれば、UI アップグレード後に「左のサイドバーが消えた」と連絡を受けた際にも、ロール変更を起票するのではなく `All` メニュー内のピン アイコンをクリックするよう案内できます。

### ロールに応じたランディング ページと Workspace ルーティング

ログイン直後のランディング動作も、ロールとユーザー設定によって変化します。

- 担当者ロールを持たない**セルフサービス リクエスター**は、通常、内部のプラットフォーム UI ではなく **Employee Center** または Service Portal に遷移します。
- **Tier-1 ITIL エージェント**（`itil` ロール保持者）は、インスタンスのプロパティや `sys_user_preference` レコード（`my_home_navigation_page`）に応じて **Service Operations Workspace** または設定済みの ITIL ダッシュボードを開きます。
- **管理者（`admin`）**にはすべての設定アプリケーション（`System Security`、`System Properties`、`Update Sets`）が表示され、管理者向けダッシュボードへ遷移する場合があります。

ランディング ページや `All` メニューのモジュールは付与されたロールに直接依存するため、アカウントがアクティブであっても `sn_incident_read` や `itil` が欠けている担当者には空白の Workspace や空の `All` メニューが表示されることがあります。自分の管理者ビューが相手と同じだと決めつけず、必ずテスト環境で対象ユーザーと同じロール構成になりすましてメニュー表示とランディング リダイレクトを確認してください。

## トリアージにおけるロール、個人設定、Workspace の切り分け

他の同僚には正常に見えているのに、ある 1 人のユーザーだけがメニューやフィールドが「消えた」と訴えている場合は、次の順序で確認します。

1. **まずユーザーのロールとグループを確認する**: アプリケーション モジュールは、そのモジュールが要求するロール（例: `itil`）をユーザーが保持している場合にのみ All メニューへ表示されます。
2. **個人設定を確認する**: Favorites、ピン留めされたメニュー、既定のランディング ページ、通知チャネルは個人のユーザー アカウント（`sys_user_preference`）のみに紐づき、同僚には一切影響しません。
3. **どの Workspace または View を開いているか確認する**: **Agent Workspace / Configurable Workspaces** は、`incident`、`problem`、`change_request` といった**まったく同じ基盤テーブル**を異なるレイアウト、タブ、ビューで表示しています。Workspace ビューで非表示にされているフィールドでも、データベース上の値は保持されており、従来の Core UI フォームでは表示されたままの場合があります。
4. **なりすまし（Impersonation）で検証する（まず TEST で実施）**: 切り抜かれたスクリーンショットをやり取りするのではなく、テスト環境で **User Menu > Impersonate User**（記録されたチケット理由を持つ管理者に許可され、開始と終了はシステム ログに自動記録されます）を使い、そのユーザーに表示される正確なヘッダー、メニュー、Workspace を確認します。シミュレーション例や管理者自身のセッションを、一般ユーザーの実画面の証明として扱わないでください。

### 典型的な失敗モードと試験選択肢の見分け方

シナリオ問題では、次の 3 つのナビゲーションの落とし穴を明確に区別してください。

- **`All` にレコード番号を入力する**: `All` はテーブル レコードではなくナビゲーション モジュール（`sys_app_module`）を絞り込むため、結果は 0 件になります。`INC0012345` や `CHG0004012` には **Global Search** を使ってください。
- **`History` と `Favorites` を混同する**: `History` はユーザーが最近開いたレコードやリストを新しい順で自動的に記録する履歴であるのに対し、`Favorites` はセッションをまたいで明示的に星印で保存したリスト、レコード、モジュールです。
- **特定ユーザー固有のレイアウトを全体設定で修正しようとする**: 1 人の担当者が誤って個人のお気に入りを消したりコンテキスト サイド パネルを閉じたりした場合は、グローバルな `sys_properties` を変更するのではなく、そのユーザーの **User Menu > Preferences** やピン留め切り替えで案内してください。

### メニュー欠落レポートに対する確認フローの実践

サービス デスクのチーム リーダーから「新しい Tier-1 担当者に `Incident > Open` や Service Operations Workspace アイコンが表示されない」というチケットが上がった場合は、ロールを付与する前に 4 つの確認を順に行います。

1. **UI シェルとピン留め状態を確認する**: **Next Experience**（ヘッダーの `All` ドロップダウン）を使っているのか旧 Core UI 設定なのかを確認し、常時表示のサイドバーを期待していた場合はピン アイコンをクリックしてもらいます。
2. **チケット ID ではなくモジュール名で `All` を検索する**: Global Search 用の `INC0012345` ではなく、`Open` や `Incident` を `All` にタイプしているか確認します。
3. **グループ メンバーシップとロール（`sys_user_has_role`）を点検する**: 担当者が未承認のアクセス申請待ちになっておらず、割り当てグループ経由で `itil` または `sn_incident_read` を正しく継承しているか確認します。
4. **TEST でなりすまし検証を行う**: TEST 環境でその担当者のプロファイルになりすまし、`All` と `Workspaces` を開いてランディング ページが適切に遷移することを確認し、検証済みのロール修正結果をチケットへ記録します。

### チケットを正確に再現する手順

```text
1. instanceのURLがtestとprodのどちらか、利用者がCore UIとWorkspaceのどちらを使っているか確認します。
2. TestでUser Menu > Impersonate Userを選び、レポート担当者を指定します。
3. All menuを開き、"Incident"で絞ります。表示されるmoduleとFavorites listを比較します。
4. 既知のIncident番号（INC0012345）でGlobal Searchを試し、table ACLによるread accessとmenu表示を切り分けます。
5. End Impersonationを選び、原因の層（個人のfavorite/preferenceかgroup roleか）だけを直します。
```

### テストアカウントでショートカットを検証する

研修用インスタンスで許可された担当者アカウントを使います。**All** から **Incident > Open** を開き、リストのパンくずに表示される条件とインシデント番号を一つ記録します。ページ上部のコンテキスト表示領域にある星を選び、**Open incidents** と名付けて **Done** を押します。別のモジュールに移動してから **Favorites > Open incidents** を開き、テーブル名と条件を照合します。途中でチケットが解決されれば、同じ条件でも行数は変わります。

**History** からも直前に開いたリストを探します。History は閲覧履歴で、Favorites は自分で保存したショートカットです。条件が違う場合は、ロールの変更を依頼する前に保存したページを確認してください。

:::predict メニューを編集する前に原因を診断してください: Favorites から `Incident > Open` を見つけられない担当者が、Global Search で `INC0012345` を検索するとレコードが表示されるのはなぜでしょうか。
レコードが検索できても、どのロールでアクセスできたかは特定できません。担当者の権限で **All > Incident > Open** を確認します。開ける場合は個人のお気に入りを登録し直します。All にも表示されない場合は、権限を変更する前にインスタンスとモジュールの必要ロールを確認します。
:::

:::warning Next Experience ナビゲーションとサポートにおけるよくある落とし穴
- **1 人のユーザーの不満を解決するために共有アプリケーション メニューを編集する**: 原因が個人のお気に入りやグループ メンバーシップの欠落だった場合、全員のナビゲーションを壊してしまいます。
- **Application Navigator フィルターと Global Search を混同する**: メニュー フィルターは**モジュール**を検索し、Global Search は**レコード**を検索します。
- **Agent Workspace にフィールドがないからといってデータが削除されたと結論づける**: Workspace は表示画面/ビューを変えるだけで、基盤のテーブル スキーマや保存された値を削除するわけではありません。
- **チケット上の正当な理由なく本番環境で直接なりすましを行う**: なりすましの開始・終了イベントはすべてシステム ログに監査記録されます。可能な限りまず TEST 環境で再現してください。
- **個人設定（User Preferences）が DEV、TEST、PROD 間で自動同期されると思い込む**: ユーザー設定は各インスタンス固有のデータベース内に保存されます。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-1.2 ナビゲーション チェックリスト
- Next Experience 統合ナビゲーション ヘッダーの各コントロール（`All`、`Favorites`、`History`、`Workspaces`、`Global Search`、`Notifications`、`User Menu`）を特定できること。
- Application Navigator の検索対象（モジュール）と Global Search の検索対象（レコード）を区別し、`incident.list` のようなテーブル ショートカットの働きを説明できること。
- ロールに基づくメニュー表示、個人アカウント設定、Workspace ビューを明確に分け、**Impersonate User** を安全に使ってユーザー固有の問題を再現できること。
:::
