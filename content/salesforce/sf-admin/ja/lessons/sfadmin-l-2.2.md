---
id: sfadmin-l-2.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-2.2]
lang: ja
title: "Lightning App Builder による Lightning Page 構築"
summary: "App/Home/Record ページ、Dynamic Forms、条件付き表示、Activation 優先順位を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/content/learn/modules/lightning_app_builder/lightning_app_builder_intro
    title: "Get Started with the Lightning App Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Lightning App Builder", "Lightning page"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief UX チケット: 営業担当者から Opportunity 画面が煩雑で遅いという不満
営業担当者が Lightning Experience で Opportunity を開くと、単一の巨大な Details ブロックに 60 項目が並び、`Closed Won` 到達時だけ必要な法務確認チェックボックスや、チャネル案件専用のパートナー項目まで毎回スクロールする必要があります。一方、モバイル営業は金額と次アクションを最上部で見たいと考えています。**Lightning App Builder** で Opportunity の **Lightning Record Page** を再設計し、詳細表示を **Dynamic Forms** に移行し、**コンポーネント表示フィルター**を追加したうえで、適切な App と Profile の組み合わせへ有効化する必要があります。
:::

## Lightning App Builder で作成できる 3 種類の Lightning Page

**Lightning App Builder** は、コードを書かずにカスタムの Lightning Experience 画面を構築するドラッグ＆ドロップ型キャンバスです。作成できる Lightning Page は 3 種類あります。

| ページ種別 | 主な用途 | 代表的なコンポーネント |
|---|---|---|
| **App Page** | 独立した 1 ページ型アプリハブ(例: `Sales Ops Hub`) | Report Chart、List View、Recent Items、カスタム LWC |
| **Home Page** | アプリを開いた直後のランディング画面 | パフォーマンスチャート、Assistant、今日のタスク、Dashboard |
| **Record Page** | 特定オブジェクトの詳細画面(例: `Opportunity`) | Highlights Panel、Tab、Related List、**Dynamic Forms** |

頭の中で **Page Layout** と **Lightning Record Page** の役割を常に分けておきましょう。クラシック Page Layout は引き続き `Record Detail` 内の項目順(Dynamic Forms を使わない場合)、関連リストの順序、Quick Action、Mobile & Lightning Actions を定義します。Lightning Record Page は外側のコンテナ構成(ヘッダー、列、タブ、アコーディオン、レポートチャート)を制御し、**Dynamic Forms** によって個々の項目やセクションを直接配置できるようにします。

## Dynamic Forms と Dynamic Actions で画面の clutter を削る

**Dynamic Forms** は、一枚岩の `Record Detail` ブロックを個別の **Field Section** と **Field** コンポーネントへ分解し、Lightning Record Page の好きな位置(別タブやサイドバーを含む)へ配置できるようにする機能です。最大の強みは**条件付き表示**です。

- `Legal_Review_Completed__c` セクションは `Amount >= 100000` のとき**だけ**表示する。
- `Loss_Reason__c` 項目は `StageName = Closed Lost` のとき**だけ**表示する。
- 社内の値引き承認メモは、`$User` や `$Permission`(Custom Permission)に連動したフィルターで標準営業担当から非表示にする。

**Dynamic Actions** は、同じ条件ロジックを **Highlights Panel** のボタンに適用します。全営業に 14 個のボタンをずらりと並べる代わりに、`Discount__c > 15` のときだけ `Request Discount Approval` を出し、ロック済みの過去レコードでは `Clone` を隠せます。

重要なセキュリティ上の注意点として、**コンポーネント表示ルールは UX の便宜機能であり、セキュリティ制御ではない**ことを忘れないでください。Profile や Permission Set で Field-Level Security(FLS)が付与されていれば、画面上で非表示にしてもレポート、List View、API から閲覧・編集できてしまいます。本当に機密なデータには必ず適切な FLS を併用してください。

## ページ有効化と Dynamic Forms の構造を決定する

この決定ツリーを使って、営業チームの Opportunity 再設計に最適な Lightning App Builder 有効化スコープとレイアウト設定を選びましょう。

```oca-lab
{
  "id": "sfadmin-l-2-2-page-assignment",
  "type": "branch",
  "title": "Lightning Record Page の有効化スコープを選択する",
  "prompt": "他のアプリを上書きせずに各チームの要件へ一致する有効化オプションを選んでください。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce and Lightning App Builder are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Sales Console アプリを使う Enterprise Sales チームだけに新しい Dynamic Forms Opportunity ページを表示し、Service や SMB ユーザーには既存レイアウトを維持します。最適な有効化レベルはどれですか。",
      "choices": [
        {
          "label": "App, Record Type, and Profile 割当",
          "next": "visibility",
          "verdict": "best",
          "outcome": "的確なターゲット展開",
          "explain": "App, Record Type, and Profile は最も具体的な割当レベルであり、Org Default を変更せず Enterprise Sales だけへ適用できます。"
        },
        {
          "label": "Desktop と Phone の Org Default に割当",
          "verdict": "avoid",
          "outcome": "他チームへ意図しない影響",
          "explain": "Org Default は個別割当のない全アプリ・全ユーザーの Opportunity ページを変更します。"
        }
      ]
    },
    "visibility": {
      "prompt": "法務から、レポートや API を含めて一般営業担当に Margin_Floor__c を一切閲覧させないよう求められました。何を設定すべきですか。",
      "choices": [
        {
          "label": "Field-Level Security で Read 権限を外す(必要に応じ画面でも非表示)",
          "verdict": "best",
          "outcome": "真のデータセキュリティを適用",
          "explain": "FLS は Lightning ページ、レポート、リストビュー、API のすべてで Margin_Floor__c の閲覧を遮断します。"
        },
        {
          "label": "Admin Profile のみ表示する Dynamic Forms フィルターを設定",
          "verdict": "avoid",
          "outcome": "セキュリティ上の穴が残る",
          "explain": "表示フィルターは画面上を隠すだけであり、レポートや API からのクエリは防げません。"
        }
      ]
    }
  }
}
```

## Lightning Page の有効化優先順位を理解する

Salesforce はどの Lightning Record Page をユーザーに表示するかを、**最も具体的なものから最も広いものへ**の順で解決します。

1. **App、Record Type、および Profile**(最も具体的)。
2. **App Default**(`Service Console` など特定の Lightning App 内で Org Default を上書き)。
3. **Org Default**(App や Profile の割り当てを持たない全ユーザーのフォールバック)。

有効化時にはフォームファクター(**Desktop**、**Phone**、または両方)も個別に割り当てられます。外勤営業から「PC では新しい画面になったのに Salesforce Mobile App では古いまま」と連絡が来たら、有効化設定に **Phone** フォームファクターが含まれているか確認してください。

:::warning 重い Lightning Record Page では Analyze を実行する
初期表示タブにコンポーネント、関連リスト、レポートチャートを増やすたびにブラウザ読み込み時間が増えます。Lightning App Builder で **Analyze** をクリックして Page Performance スコアを確認し、過去のメモや使用頻度の低いチャートなどの補助コンポーネントは非アクティブなタブの中へ移し、クリックされたときだけ読み込まれるようにしましょう。
:::

:::predict Lightning App Builder で営業 KPI ダッシュボードを載せた App Page を作成し、**Save** をクリックしました。ところが営業マネージャーが Sales App のナビゲーションバーを開いてもページが見当たりません。どの手順が抜けていますか。
**Save** をクリックしただけではユーザーへ公開されません。**Activate** をクリックして対象の Lightning App(および必要に応じてモバイルナビゲーション)を選択し、有効化設定を保存するまでアプリメニューには現れません。
:::

## Desktop、Mobile、Profile を横断してテストする

Sandbox で新しい Opportunity ページを有効化したら、Lightning App Builder 内の **View as**(Desktop および Phone プレビュー)で表示を確認し、Enterprise Sales 担当者と Service ユーザーの両方でログインします。`StageName` と `Amount` の変化に応じて条件付きセクションが正しく表示・非表示になること、必須項目が保存時に正しく強制されること、そして Service ユーザーの画面が影響を受けていないことを確認します。将来の更新で App Default を誤って上書きしないよう、変更チケットに有効化マトリクスを記録してください。

## Lightning App ナビゲーションと Utility Bar を最適化する

個々の Record Page だけでなく、**App Manager** を使えばページを包む **Lightning App** の器全体も最適化できます。ナビゲーション形式(**Standard** と **Console**)、ブランドカラーとロゴ、**Navigation Items**(オブジェクト、App Page、Dashboard、Report)の並び順、利用を許可する **User Profile**、そして **Utility Bar** を管理できます。

ナビゲーションバーは使用頻度の高い 6 から 9 個のタブに絞り込み、`More` メニューを開かなくても主要オブジェクトが 1 行に収まるようにします。**Notes**、**Recent Items**、**To Do List**、**History**、**Omni-Channel** のような常駐補助ツールは画面下部の **Utility Bar** へ置くと、担当者が現在の Opportunity を離れずに記録参照や通話メモを行えます。

「Sales App に新しい App Page のタブが見えない」というチケットを切り分けるときは、次の 3 点を順番に確認してください。App Page が **Activate** されて Sales App の Navigation Items に追加されていること、ユーザーの Profile に App Manager 上で該当 Lightning App へのアクセス権があること、そして元となるカスタムオブジェクトのタブが Profile または Permission Set で `Tab Hidden` ではなく `Default On` または `Default Off` になっていることです。

## ユーザーとともに継続的な Lightning Record Page 定着を進める

Dynamic Forms 化した Record Page を公開したら、各部署のチャンピオン 1 名と 15 分の短い振り返りを行います。最初の 1 週間で具体的なフィードバックを集め、まだスクロールして探している項目、初期商談フェーズで必要なのに条件付き表示で隠れてしまっている項目、**Phone** フォームファクターで判断に必要な上位 3 項目が過度のタップなしで見えるかを確認します。調整内容は本番で場当たり的に直すのではなく Sandbox のチケットにまとめ、スプリント末に一括展開してください。クラシック Page Layout の割り当てを廃止する前には、**Related List (Single)** コンポーネントが利用者の期待する並び順と列セットになっているかも確かめましょう。

最後にモバイルのタブ順とタブレット表示幅をもう一度確認してから、関係者へ有効化完了を連絡してください。

:::exam-lens 有効化階層と Dynamic Forms の制限を押さえる
試験では 3 段階の有効化レベル(**Org Default**、**App Default**、**App/Record Type/Profile**)、**Save** と **Activate** の違い、そして**コンポーネント表示フィルターは UI のみ**(セキュリティは FLS)というルールが繰り返し問われます。また **Related List (Single)** と **Dynamic Related List (Single)** を使えば、フィルター済みの独立した関連リストをページ上の任意の位置へ配置できる点も覚えておいてください。
:::
