---
id: snowcsa-l-3.4
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.4]
lang: ja
title: "業務上の問いに答えるレポートと可視化"
summary: "明示された問いに答えるレポートを構築し、伝えたいメッセージに応じてチャート種別を選び、数字を歪める落とし穴を回避する方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/now-intelligence/analytics-center-dashboards.html
    title: "Dashboards (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Dashboards are canvasses for organizing and sharing data visually"]
  - url: https://www.servicenow.com/docs/r/now-intelligence/performance-analytics/c_Indicators.html
    title: "Indicators (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Indicator scores can be viewed or analyzed in Platform Analytics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief サービス レビューでの食い違い: なぜ月次 P1 レポートから先月の障害の半分が抜けていたのか
経営層から、先月**発生（Opened）**した Priority 1 インシデントの割り当てグループ別件数を問われました。ところが会議で提示されたグラフは `Active is true` で絞り込んでいたため、*今日時点でも未解決の* P1 のみを数えており、先月中にすでに解決されたすべての P1 を完全に欠落させていました。最初に正確な業務上の問いを言語化し、適切なチャート種別を選び、一致するリストと総件数を突合し、`report_view` ACL を尊重することで、誤解を招く経営報告を防げます。
:::

## 1 つの明確な業務上の問いを中心にレポートを設計する

ServiceNow のレポート（または Platform Analytics における **Data Visualization**）は、いずれも 4 つの明示的な選択の上に成り立ちます。
1. **データ ソース / テーブル**: 正確なテーブル（`incident`、複数の作業種別をまたぐなら親 `task`、または再利用可能な **Report Source**）を選びます。
2. **フィルター条件**: **正確な業務上の問い**に一致させます。
   - *「先月発生した P1」* -> `Opened on Last month AND Priority is 1`（解決済み・クローズ済みチケットも含みます）。
   - *「現在未解決の P1 バックログ」* -> `Active is true AND Priority is 1`。
3. **集計とグループ化（ドットウォーキングを含む）**: ローカル フィールド（`Assignment group`）または**ドットウォーキングした参照フィールド**（`Caller.Company`、`Assignment group.Manager`）ごとに件数・合計・平均を集計します。
4. **可視化タイプ**: 分析上の主張に厳密に合ったチャート形式を選びます。

### メッセージに適した可視化タイプの選択

| 分析上の問い | 最適な可視化タイプ | 避けるべきアンチパターン |
|---|---|---|
| **離散カテゴリの比較**（割り当てグループ別の P1 件数） | **Bar / Horizontal Bar（棒グラフ）** | 15 個もの細かなスライスが並んだ読めない円グラフ |
| **時系列トレンドの追跡**（四半期を通じた週次インシデント数） | **Line / Area / Trend（折れ線/面）** | 円グラフ（時系列の順序を表現できない） |
| **全体に対する構成比**（合計 100% になる 3〜5 カテゴリ） | **Pie / Donut**（少数のスライス限定） | カテゴリが重複したり約 6 項目を超えたりする円グラフ |
| **現時点の主要 KPI 1 項目**（現在未解決の P1 件数） | **Single Score** | 複数列の生のリスト ウィジェット |
| **2 次元のクロス集計**（Priority x Assignment Group） | **Pivot / Multilevel Pivot** | 並べ替えられていないフラットなリスト |

## アクセス ルール（`report_view`）、共有、Interactive Filters

- **行レベル セキュリティは共有後も適用される**: レポートを共有（`Me`、`Groups and Users`、または `Everyone`）すると*可視化を開く権限*は付与されますが、ServiceNow は閲覧者ごとにテーブルおよび **`report_view` ACL** を引き続き強制します。まったく同じレポートを開いても、IT ディレクターと地域担当者とで各自が読み取り許可を持つ行だけが集計されるため、正当に異なる合計値が表示されることがあります。
- **リストと突合する**: 新しいレポートを経営陣へ提示する前に、必ず**同一の Condition Builder フィルター**で `incident.list` を実行し、総行数が 100% 一致することを検証してください。
- **ダッシュボード上の Interactive Filters**: 保存済みレポート定義自体を書き換えることなく、閲覧者が複数のダッシュボード ウィジェットを動的に絞り込めます（たとえば `Assignment group = Network` でフィルター）。会議レビュー中は、参加者が一致しない数字で議論しないよう適用中のダッシュボード フィルター選択を必ず声に出して共有してください。

### Report Sources、スケジュール配信、チャート種別の選定

保守しやすいレポート作りは、問いに対して適切な **Data source** と **Chart type** を選ぶことから始まります。

- **Table vs Report Source（`sys_report_source`）**: **Report Source**（`Incident.Open` やチームで審査済みの定義など）を選択すると、管理者が統制するベースライン フィルターを何十枚ものグラフで再利用でき、すべてのマネージャーがキャンセル済みや重複チケットを一貫して除外できます。毎回生の `Table = Incident` を選ぶと、作成者ごとに手作業で除外条件を作り直す羽目になります。
- **チャート種別の選定**: 1 つのヘッドライン KPI には **Single Score**（`Open P1 Incidents = 3`）、カテゴリ別キューの比較には **Bar / Horizontal Bar**（`Assignment group` や `Category`）、時間経過に伴う推移には **Line / Area**（週別 `Opened`）、単一の全体像を少数の割合（6 項目以下）で見せたいときに限り **Pie / Donut**、運用リーダーが 2 軸のクロス集計（`Assignment group` の行 x `Priority` の列など）を必要とするときは **Pivot / Multilevel Pivot** を使用します。
- **スケジュール メール レポート vs ライブ ドリルダウン**: PDF や PNG でレポートをスケジュール配信すると送信者または指定ユーザーの可視範囲に基づく静的なスナップショットが送られますが、ライブ レポートを共有すれば認証済み閲覧者が自分の ACL の許す範囲で下層のリスト行へ直接ドリルダウンできます。

### 典型的な失敗モードと試験選択肢の見分け方

CSA の問題やレビュー会議では、次の 3 つのレポーティングの罠を明確に見分けてください。

- **「同僚の画面のチャートに `Security constraints prevent viewing` と出る」**: レポートを共有してもテーブルやフィールドの読み取り権限は付与されません。単に `Visible to: Everyone` を切り替えるのではなく、機密テーブル（`sn_hr_core_case` や `sys_user` など）上の `report_view` ACL や基盤の `read` ACL が閲覧者のロールをブロックしていないか確認してください。
- **同じチャート タイトルで `Opened` と `Active` を混ぜる**: `Opened on Today` で絞り込みながらグラフのタイトルを「本日の未解決インシデント」にすると、昨日起票されて現在も対応中の 14 件の P2 インシデントが漏れます。会議の問いに合わせて正確なフィルター フィールド（`Active = true` vs `Opened on Last 7 days`）を選んでください。
- **巨大テーブルでインデックスなしのフィールドをドットウォーキングする**: 何百万件もの過去レコードを複数ホップのドットウォーキング項目でグループ化または絞り込むと、レポート描画が極端に遅くなります。複数月にわたるトレンドには、インデックス付きフィールド、Report Source、またはスケジュール収集型の Performance Analytics インジケーターを優先してください。

### 週次運用レビュー前の実践突合ワークフロー

あるデューティ マネージャーが「未解決高優先度インシデント」の Single Score ウィジェットは `19` を示しているのに、サービス デスク リードの個人リストでは `23` と出ていることに気づいたとします。グラフを作り直す前に、次の規律ある突合手順を踏みます。

1. **正確なフィルター パンくずを比較する**: レポートの Condition Builder と `incident.list` を並べて開き、`State = On Hold` を含むか否か、あるいは `Priority = 1, 2` か `Priority = 1` のみかの違いを突き止めます。
2. **適用中の Dashboard Interactive Filters を確認する**: 対話型の `Assignment group` や `Location` フィルターがサービス デスク リードの単独リストには入らない形でチャートを静かに絞り込んでいないか確認します。
3. **閲覧者の ACL 可視性を検証する**: TEST 環境で双方のユーザーのロール プロファイルになりすまし、`read` または `report_view` ACL が一方の閲覧者から制限付きセキュリティ/HR 関連インシデントを除外しているかを証明します。
4. **共有 Report Source を固定する**: 検証済みの Report Source（`Incident.Active High Priority`）を DEV で公開し更新セットで昇格させ、全マネージャーが同一定義を参照するようにします。

```text
Documented Report Contract:
  Question:   How many P1 incidents opened last month, broken down by Assignment group?
  Table:      incident
  Conditions: Opened on Last month AND Priority is 1 (Critical)
  Type:       Horizontal Bar grouped by Assignment group
  Audit:      Matched exact row count against incident.list with identical filter.
  Visibility: Impersonated a non-admin Duty Manager and regional analyst in TEST to confirm report_view ACLs enforce row scope cleanly.
```

:::predict 確認する前に診断してください: まったく同じ瞬間に、同じ共有レポートで `admin` には `42` 件、地域マネージャーには `18` 件のインシデントが表示されるのはなぜでしょうか。
ServiceNow は閲覧するユーザーごとに **read ACL と `report_view` ACL** を動的に評価するためです。地域マネージャーは自地域の行（18 件）にのみアクセス権を持ち、一方 `admin` は全地域の 42 行すべてを見られます。共有レポートは必ず各対象閲覧者ロールになりすましてテストしてください。
:::

:::warning ServiceNow レポーティングのよくある落とし穴
- **過去の「先月発生した件数」を問う質問に `Active is true` でフィルターする**: その月内にすでに解決されたチケットがすべて静かに除外されてしまいます。
- **時系列トレンドや 20 個の割り当てグループに円グラフを使う**: 時系列推移には **Line** を、多カテゴリ比較には **Bar** を使ってください。
- **対象ユーザーとして `report_view` ACL を確認せずにレポートを公開する**: `admin` でのテストでは、マネージャーに 0 件や一部しか見えない権限ギャップが隠れてしまいます。
- **Interactive Filter の既定値を伝えずにダッシュボードを共有する**: 同じ会議内で未フィルター値とフィルター済み値を比較してしまいます。
- **`Incidents Report 2` のような汎用名と空の説明のままレポートを保存する**: 同僚が将来のレビューで誤った条件のレポートを再利用してしまいます。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-3.4 レポーティング チェックリスト
- レポートの Data Source/Table、正確な Condition Builder フィルター（過去の `Opened on` vs 現在の `Active`）、グループ化（参照フィールドのドットウォーキング含む）、および対応するチャート種別（Bar、Line、Pie、Single Score、Pivot）を定義できること。
- レポートの合計値を同一条件のリスト ビューと突合し、共有可視性とともに閲覧者ごとの行レベル / `report_view` ACL を検証できること。
- 元のレポート定義を変更せずに **Interactive Filters** が実行時にダッシュボード ウィジェットを絞り込む仕組みを説明できること。
:::
