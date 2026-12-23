---
id: sfadmin-l-6.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.2]
lang: ja
title: "明確に回答する Report、Report Type、およびフィルター"
summary: "4 つの Report 形式、Custom Report Type(左外部結合)、Cross Filter、Bucket Column、Formula、Folder 権限を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/reports-dashboards-quick-look/learn-about-reports-and-dashboards
    title: "Learn About Reports and Dashboards (Trailhead)"
    checked: 2026-12-11
    expect: ["Learn About Reports and Dashboards", "running user"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
  - url: https://help.salesforce.com/s/articleView?id=reports_defining_report_types.htm&language=en_US&type=0
    title: "Create a Custom Report Type in the Legacy Custom Report Type Builder (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Create a Custom Report Type", "Quick Find", "related object"]
  - url: https://help.salesforce.com/s/articleView?id=reports_enhanced_defining_report_types.htm&language=en_US&type=5
    title: "Create a Custom Report Type in the Enhanced Custom Report Type Builder (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Enhanced Custom Report Type Builder", "Quick Find", "Click to relate another object"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief レポートの不一致をなくし、役員向けパイプラインを一つにまとめる
営業担当副社長から、地域とStage別のOpen Pipeline、過去30日間にActivityがないDeal、Account Executive別のWin Rateを月次で示すレポートを求められました。現在は、SalesforceのReport Typeや日付フィルターが揃っていないため、3人のマネージャーがCSVを出力して表計算でまとめています。Business questionごとに適切なReport Formatを選び、関連レコードを含めるかどうかを指定したCustom Report Type、Cross Filter、Summary Formula、共有されたReport Folderを整えます。
:::

## 問いに合うReport Formatを選ぶ

SalesforceのReportは、次の4種類の構造で作成します。

| Report format | 構造 | ChartとDashboardに対応するか | 主な用途 |
|---|---|---|---|
| **Tabular** | 表計算のようなフラットな行一覧 | Row Limitを設定した場合のみ | CSV出力、メールリスト、簡単な監査チェックリスト |
| **Summary** | 1～3項目でグループ化した行と小計 | **対応**（Bar、Line、Donut、Funnel） | Stage別Pipeline、Priority別Open Case、Owner別合計 |
| **Matrix** | 行と列の両方でグループ化した2次元の集計表 | **対応** | Regionを行、Fiscal Quarterを列にしたRevenue比較 |
| **Joined** | 共通オブジェクトに基づく最大5つのReport Block | **対応** | AccountごとのOpen OpportunityとOpen Caseを横に並べて比較 |

運用レポートの多くはSummaryから始めます。QuarterとProduct Familyなど2つの軸で値を比較するならMatrix、1画面で複数オブジェクトを横並びにするならJoinedを選びます。

## StandardとCustom Report Typeを使い分ける（内部結合と外部結合）

**Report Type**は、Report Builderで使用できるオブジェクトと項目を定義します。標準のReport Typeでは、`Opportunities`、`Accounts with Contacts`、`Cases`などの一般的な組み合わせを利用できます。

次のような要件では**Custom Report Type**を作成します。

- **with or without**の関係を指定する（例: `Accounts with or without Opportunities`）。このleft outer join型の構成なら、Pipelineがない休眠Accountも対象にできます。
- 表示する項目を制御する。lookup経由の項目は **Add fields related via lookup** から追加できます。
- 3つまたは4つのオブジェクトをつなぐ（1つのCustom Report Typeで最大**4オブジェクト**）。

SetupのQuick Findに `Report Types` と入力して **Report Types** を選びます。**New Custom Report Type** から主オブジェクト、Label、Name、Description、Category、Deployment Statusを設定し、次の画面で子オブジェクトと「少なくとも1件の関連レコードが必要」か「関連レコードがなくても親を含める」かを選びます。保存後、詳細画面の **Edit Layout** からReport Builderで使う項目を管理します。Enhanced Custom Report Type Setup Pageが有効なLightning画面では、保存したReport Typeの概要画面から **Edit Layout** を開きます。新しいカスタム項目を作成しても、既存のCustom Report Typeには自動で追加されません。

このシナリオで「過去30日間にActivityがないAccount」を調べる場合、標準の`Accounts with Activities`（inner join）ではActivityのないAccount自体が結果から消えるため要件を満たしません。`Accounts WITHOUT Activities`という**Cross Filter**を使うか、`Accounts with or without Activities`というCustom Report Typeを作成します。

## Cross Filter、Bucket Column、Summary Formulaで回答を明確にする

Report Builderの3つの機能で、壊れやすい表計算への出力を減らせます。

- **Cross Filter**: 子レコードの有無で親オブジェクトを絞り込みます。例は`Opportunities WITHOUT Opportunity Contact Roles`や`Accounts WITH Open Cases`です。独自のrollup項目を作らずに絞り込めます。
- **Bucket Column**: `Amount`の値を`Small < 10k`、`Mid 10k-50k`、`Enterprise > 50k`のような一時的な分類にまとめます。オブジェクトにFormula Fieldを追加する必要はありません。
- **Row-Level FormulaとSummary Formula**: Row-Level Formulaはレコードごとに1つの値を計算します（例: `CloseDate-CreatedDate`、Reportあたり1つまで）。Summary Formulaはグループ小計を使って計算します（例: `Win Rate % = WON:SUM / RowCount`）。期間比較には`PARENTGROUPVAL`や`PREVGROUPVAL`を使えます。

## Report Folderでアクセスを管理する

レポートを共有する単位はReport Folderです。個々のReportに別々の共有権限を設定する仕組みではありません。

- **Viewer**: Folder内のレポートを実行し、読むことができます。
- **Editor**: 閲覧に加え、Folder内のレポートを編集、追加できます。
- **Manager**: Folder名の変更、削除、Folder共有の管理を含む完全な管理権限を持ちます。

個別のユーザーを何十人も指定する代わりに、Role、Roles and Subordinates、Public GroupとFolderを共有します。Folderの共有はレポート定義を開ける人を制御しますが、そのユーザーがReport内で実際に見る行は、レコード共有（OWD、Role Hierarchy、Sharing Rules）が決めます。Reportを実行する権限など、Folder権限以外のユーザー権限も必要です。

:::warning Reportを壊れたと判断する前に「Show Me」の範囲を確認する
「Opportunity Reportに400件ではなく4件しか出ない」という問い合わせでは、組み込みの**Show Me**フィルターが`All opportunities`ではなく`My opportunities`になっていることがよくあります。Close Dateが`Current FQ`に固定されていないかも確認します。Sharing Ruleを調べる前に、まず標準Report Filterを確認してください。
:::

:::predict SDRが新規営業先を探すため、現在Open Opportunityが一つもないAccountをすべて表示するレポートを求めています。Schemaを変更せず、正確な一覧を作るにはどの機能を使いますか。
`Accounts` Reportを作り、`Accounts without Opportunities`という**Cross Filter**を追加します。さらにOpportunityのsub-filterを`Status equals Open`（または`Closed equals False`）にします。Cross Filterは標準機能で`with`と`without`を指定でき、Custom Report Typeや独自項目は不要です。
:::

## 既知の基準値と照合する

役員に公開する前に、3点を照合します。**Show Me**の範囲と**Date**フィルターが`All Time`か`Current FY`かを確認し、multi-currency orgでは通貨換算設定を確認します。最後に、個別のOpportunityを2件選び、Reportの集計小計と照合します。公式レポートは名前が分かりやすい共有Team Folderに保存します。ガバナンスが必要なら`Create and Customize Reports`権限も慎重に付与します。

## Reportの処理を速くし、Lightning Report Builderを活用する

Orgに数百万行のデータが蓄積すると、フィルターの弱いReportはブラウザーを遅くし、SalesforceのQuery Timeoutに達することがあります。作成者には次の4点を徹底してもらいます。

1. **日付範囲を必ず絞る**: 運用レポートでは`All Time`のままにせず、`Current FQ`、`Last 90 Days`、`Last 365 Days`を使います。
2. **先にIndex付き項目で絞る**: `Id`、`Name`、`OwnerId`、`CreatedDate`、`LastModifiedDate`、Lookup/Master-Detail ID、**External ID**などは、Indexのない長文項目に対する`Contains`より処理しやすい項目です。
3. **Filterに複雑なFormula Fieldを使いすぎない**: クロスオブジェクトFormulaで絞り込むと、Salesforceがより多くの行を調べることがあります。
4. **Report Subscriptionを計画的に使う**: 5人の役員が毎週月曜09:00に重いMatrix Reportを手動更新する代わりに、オフピークの06:30に1件のSubscriptionをスケジュールします。

Custom Report Typeでは、オブジェクトに新しいカスタム項目を追加しても、既存のReport Typeに自動では現れません。SetupでCustom Report Typeを開き、Layout Editorから新しい項目を対象のSectionへ追加してください。「昨日作った`Renewal_Tier__c`がReport Builderに表示されない」という質問のよくある原因です。

## 部門をまたいでReport Folderを整理する

Folderの運用ルールがなければ、1年で`Copy of Pipeline v3`のような使われないReportが何百件も増えます。分かりやすい最上位Folderを決めます。

- **`Executive Official`**（Manager: Admins/Ops、Viewer: Leadership）: 監査済みで取締役会に使うReportと公式Dashboard。
- **`Sales Operations` / `Service Operations`**（Editor: Team Leads、Viewer: Team）: 四半期ごとに更新する共有業務トラッカー。
- **`Admin Audit & Data Quality`**（Adminsのみ）: `Contacts Missing Email`、`Frozen Users`、`Open Duplicate Record Sets`などの整備チェック。
- **`Archive`**（アクセス制限）: 完全削除する前に一時保管する退役Report。

6か月ごとに使用中Reportを見直し、重複を削除します。Report Subscriptionの送信先が在籍中の適切な受信者だけであることを確認し、計算を推測せず再現できるようSummary FormulaとRow-Level Formulaの説明をReport Descriptionに記録します。

:::exam-lens Cross Filter、Bucket Column、Folder権限を区別する
試験では、Tabular（Dashboardに使うにはRow Limitが必要）、Summary（グループ化した行）、Matrix（行と列のグループ）、Joined（最大5 Block）を区別します。`with or without`のleft outer joinと最大4オブジェクトはCustom Report Type、子レコードの`WITHOUT`条件はCross Filter、Schema変更なしの分類はBucket Column、Folder共有はViewer / Editor / Managerです。
:::
