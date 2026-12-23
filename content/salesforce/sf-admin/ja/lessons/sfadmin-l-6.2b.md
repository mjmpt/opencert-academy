---
id: sfadmin-l-6.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.2]
lang: ja
title: "Dashboard、Running User、および更新運用"
summary: "固定 Running User と Dynamic Dashboard、Dashboard Filter(最大 3 個)、Subscription、およびフォルダ分離を解説します。"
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
  - url: https://help.salesforce.com/s/articleView?id=sf.rd_folders_share_enhanced.htm&language=en_US&type=5
    title: "Share a Lightning Report or Dashboard Folder (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Share a Lightning Report or Dashboard Folder", "Open the folders list", "folder access level"]
  - url: https://help.salesforce.com/s/articleView?id=sf.analytics_folder_access_chart.htm&language=en_US&type=5
    title: "Compare Access Levels for Report and Dashboard Folders"
    checked: 2026-12-23
    expect: ["Compare Access Levels", "View reports or dashboards in the folder", "Share a folder"]
  - url: https://help.salesforce.com/s/articleView?id=000331273&language=en_US&type=1
    title: "Resolve common errors for Dashboard Components"
    checked: 2026-12-23
    expect: ["Data Not Available", "Common with Dynamic Dashboards"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 地域別の責任者にDashboardの数字が違って見える
月曜09:00に、2人の地域営業VPが同じ**Sales Executive Dashboard**を開きます。USのVPにはOpen Pipelineが`$4.2M`、EMEAのVPには`$1.8M`と表示されるか、`You don't have access to the source report`というエラーが出ます。経営陣は毎週月曜の朝に自動更新し、メールにも届くよう求めています。**Dynamic DashboardとRunning User**の違い、**Dashboard Filter**、**Dashboard Subscription**、元の**Report Folder**へのアクセスを整理します。
:::

## Dashboardの表示データを決めるRunning User

Salesforce Dashboardは元となる**Source Report**からデータを取得し、**View Dashboard As**という単一のセキュリティコンテキスト（**Running User**）で実行します。これはDashboardの動作とアクセス制御を左右する重要な設定です。

| View Dashboard As | 使われるセキュリティコンテキスト | 誰に同じ数値が表示されるか | Platform上の上限 |
|---|---|---|---|
| **Me**（固定ユーザー） | Dashboard作成者のアクセス | Folderにアクセスできる全員に作成者の表示が出る | 標準Dashboardは上限なし |
| **Another person**（固定ユーザー） | 指定した役員やサービスユーザー | Folderにアクセスできる全員に指定ユーザーの表示が出る | 指定ユーザーを無効化すると更新できなくなる |
| **The dashboard viewer**（**Dynamic Dashboard**） | ログイン中の各ユーザー自身のアクセス | 各自がアクセスできる行だけ表示される | Editionごとの上限（例: Enterprise 5、Unlimited 10。Developerは3） |

System Administratorを広く共有するDashboardの固定Running Userにする前に、セキュリティへの影響を確認します。OpportunityのOWDが`Private`でも、AdminをRunning UserにするとDashboard Folderを閲覧できる全員にOrg全体のDealを集計表示できます（ただしSource Reportを開いたときは、レコード共有がその閲覧者に適用されます）。

役員が「Drill-downで個別データを見せず、全社合計だけを表示したい」と求めるなら、適切な権限の固定Running Userを使います。地域マネージャーに「共有Dashboardの中で自分のRegionだけ表示したい」と求められたら、**Dynamic Dashboard**（`The dashboard viewer`）を使います。1つのDashboardで各地域を安全に表示でき、5つの複製を保守する必要がありません。

## Dashboardを複製せずFilterを追加する

`US Pipeline`、`EMEA Pipeline`、`APAC Pipeline`のDashboardを別々に維持する代わりに、1つのMaster Dashboardに最大**3つのDashboard Filter**（`Billing Country`、`Segment`、`Fiscal Quarter`など）を追加します。利用者は実行時にFilter値を選択し、対応するChartがすぐ再計算されます。

**Dashboard Filter**には運用上の注意があります。Dynamic Dashboardには共有のキャッシュSnapshotを計算する単一のRunning Userがありません。そのため、Dynamic Dashboardを他の利用者向けの**Scheduled RefreshやEmail Subscription**と簡単に組み合わせることはできません。各閲覧者がDashboardを開くと、その人自身のセキュリティコンテキストで最新データが計算されます。

## Subscription、更新、Folder分離を管理する

利用者は自分で、または適切な権限を持つAdminが宛先を登録して、**Report Subscription**や**Dashboard Subscription**による定期メールSnapshotを受け取れます（例: 毎週月曜07:00）。Lightning ExperienceではReportsまたはDashboardsタブを開き、左パネルでFolder viewを選びます。対象Folderのアクションメニューから **Share** を選択し、User、Group、Role、Territoryを指定して共有します。Salesforceでは**Dashboard Folder**と**Report Folder**は別々に管理されます。

- 固定の Running User の権限でダッシュボードのデータが決まります。Dashboard Folder にアクセスできても、参照元の Report Folder にアクセスできない閲覧者がグラフを開くと **Data Not Available** が表示される場合があります。
- ただし**View Report**をクリックして元の行にDrill-downすると、Salesforceは**Report Folder**へのアクセスを確認します。Source ReportがPrivate Folderや共有されていないFolderにあると、閲覧者はブロックされます。
- **Dynamic Dashboard**では、閲覧者にDashboard FolderとすべてのSource Report Folderへのアクセスが必要です。どちらかが欠けるとWidgetにアクセスエラーが表示されます。フォルダの共有ダイアログでは **Can view**、**Can edit**、**Can manage** から選びます。それぞれ Viewer、Editor、Manager のアクセス レベルに対応します。フォルダのアクセス レベルに加えて、レポートを実行または編集するためのユーザー権限も確認してください。

:::warning 固定Running Userを無効化するとScheduled Dashboardもすぐに止まる
User Lifecycleの手順として、退職したAdminや役員を無効化する前に、その人が**Running User**のDashboardがないか確認してください。Running UserがInactiveになると、Active Userへ割り当て直すまでDashboardを更新できません。
:::

:::predict Adminが**View Dashboard As**を`The dashboard viewer`（Dynamic Dashboard）に設定し、共有`Sales Leadership` Dashboard Folderに保存しました。地域営業担当者が開くと、2つのChartにInsufficient Accessエラーが表示されます。なぜですか。
**Dynamic Dashboard**では、各閲覧者が自分の権限でSource Reportを実行します。担当者に、その2つのSource Reportがある**Report Folder**のViewerアクセスがないか、Reportで使うカスタムオブジェクトや項目のRead権限がない可能性があります。
:::

## Dashboardの鮮度と上限を四半期ごとに監査する

四半期ごとに、使用中の**Dynamic Dashboard**数をEditionの上限と比較します。不要なDraftを整理して上限内に保ち、固定Running UserがActive Accountか専用のReporting Personaであることを確認します。6か月以上表示されていないDashboardは`Z_Archive` Folderへ移します。

## 役員が実際に読めるDashboardを設計する

技術的に正しくても、画面が読みにくければForecast会議で使われません。Lightning Dashboardは次の3点を意識して配置します。

- **各Rowで1つの問いに答える**: Row 1にKPIの**Metric**と**Gauge**（`Open Pipeline`、`Win Rate %`、`Closed Won YTD`）、Row 2に推移を見る**Line/Column Chart**、Row 3に実務向けの**Lightning Table**を置きます。
- **Component数を適切に制限する**: **6～9 Component**なら読み込みが速く、1つのストーリーを示せます。営業とサポートを含めて20 Chartを求められたら、2つの目的別Dashboardに分けます。
- **単位と基準日を統一する**: `Converted USD | Current Fiscal Quarter`のような短い**Component Subtitle**を付け、地域責任者がEURとUSD、QTDとYTDを誤って比較しないようにします。

**Joined Report**もDashboardで使えますが、1つのChart Componentに対して複合した1つのMetricまたはGrouping表示を提供します。複数の無関係な列を混在させる複雑なLightning Tableなど、すべてのWidget TypeのSourceにはできません。柔軟性を優先するなら、主に**Summary**と**Matrix**のSource Reportを使います。

## 数字が古い、またはWidgetがない場合のトラブルシューティング

役員から「数字が違う」と連絡が来たら、Chartを編集する前に4点を確認します。

1. **更新時刻（As of）**: 固定ユーザーDashboardは、Refreshを押すか次の予定時刻になるまで前回更新時のキャッシュSnapshotを表示します。
2. **View Dashboard AsのRunning User**: 固定ユーザーか**Dynamic Dashboard**（`The dashboard viewer`）かを確認し、選択中のDashboard Filterも見ます。
3. **問題のChartからView Reportを開く**: Chartの集計値を、元のReportの**Show Me**範囲、**Date**範囲、**Filter**と直接比較します。
4. **Folder共有とObject FLS**: Dynamic Dashboardの1つのTileだけがアクセスエラーになる場合、そのSource **Report Folder**とReportに表示される項目への閲覧者の権限を確認します。

修正内容を記録し、影響を受けた役員として確認すれば、推測に頼らずReporting Ticketを終えられます。

:::exam-lens Running UserとDynamic Dashboardの違いを押さえる
試験では、固定Running Userなら全員にその人のデータが表示される（Adminによる過剰共有に注意）、**Dynamic Dashboard**（`The dashboard viewer`）は各閲覧者の共有権限を使いEdition上限がある、他の利用者向けの共有メールSnapshotをDynamic Dashboardでスケジュールできない、の3点が問われます。
:::
