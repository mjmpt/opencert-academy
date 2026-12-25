---
id: snowcsa-l-3.4b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.4]
lang: ja
title: "ダッシュボードと Platform Analytics インジケーター"
summary: "可視化とインジケーターからダッシュボードを組み立て、閲覧権限を管理し、長期にわたってインジケーター定義の整合性を保つ方法を説明します。"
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

:::brief エグゼクティブ運用依頼: 過去の SLA 違反トレンドを備えた 1 つのライブ当番ダッシュボード
経営層は、(1) 現在の未解決 P1 件数、(2) 過去 6 か月間の週次 SLA 違反トレンド、(3) 割り当てグループ別バックログを 1 枚で示す単一の Platform Analytics ダッシュボードを求めています。標準の時点レポートでは 6 週間前のバックログが何件*だったか*を再現できませんが、**Platform Analytics インジケーター（Indicators）**はターゲット（目標）とブレークダウンを備えた定期的な時系列スナップショットを蓄積します。
:::

## ダッシュボード vs レポート vs Platform Analytics インジケーター

| 機能 | 標準レポート / ライブ Data Visualization | Platform Analytics インジケーター（Performance Analytics） |
|---|---|---|
| **答える主な問い** | *「これらのレコードの**今この瞬間**の状態はどうなっているか」* | *「この KPI は目標に対して**時間経過でどう推移**してきたか」* |
| **データ収集方法** | ページ読み込み時に稼働中の運用テーブルを直接クエリ | **スケジュールされたデータ収集ジョブ**が **Indicator Source** から定期スコア スナップショットを保存 |
| **過去バックログの精度** | 過去の未解決バックログのスナップショットを正確に復元できない | **正確な過去スナップショット**を日次または週次で保持 |
| **ターゲット、しきい値、ブレークダウン** | 基本的なグループ化のみ | **KPI Details** でネイティブに **Targets**、**Thresholds**、**Forecasts**、**Breakdowns**（例: Priority、Group 別）を提供 |
| **リアルタイム スコア オプション** | 常にライブ | 障害ブリッジ向けの任意 **Real-time scores** 切り替え（最新性と引き換えにインスタンス負荷が増加） |

## ダッシュボード、インジケーター、閲覧者可視性のガバナンス

1. **ダッシュボードは所有者が明確なキャンバス**: ダッシュボードは特定の対象者（`Duty Managers` など）に向けて Data Visualizations、Indicator ウィジェット、Interactive Filters、タブを整理するキャンバスです。存続する責任者を割り当て、使われなくなったウィジェットを速やかに廃止することで、古いチャートによって経営陣の信頼が損なわれるのを防ぎます。
2. **インジケーター定義は歴史的な契約**: インジケーターはフィルター済みの **Indicator Source**（テーブル + 条件）を読み取り、集計式を適用します。四半期の途中で Indicator Source のフィルターを黙って変更すると、過去のスナップショットに対して今後のスコアの基準意味がずれてしまいます。インジケーターの編集はバージョン管理された周知付きの変更判断として扱ってください。
3. **2 つの独立したセキュリティ ゲート**:
   - **Dashboard Sharing** は*誰がそのキャンバスを開けるか*（および閲覧・編集権限）を制御します。
   - **テーブル / `report_view` ACL** は、その閲覧者にとって*どの基盤レコードがライブ ウィジェットの集計対象になるか*を制御します。
   必ず `admin` だけではなく、TEST 環境で**各ターゲット対象者ロール**（例: Duty Manager vs Tier-1 Agent）になりすましてダッシュボードを検証してください。
4. **鮮度を運用ニーズに合わせる**: ライブ障害ブリッジ用のウィジェット（`現在の未解決 P1`）には選択的に **Real-time scores** を有効化し、週次・月次の経営トレンドにはスケジュール収集を維持することで、データベースへ無用な高負荷を掛けずに済みます。

### 標準レポーティングと Platform Analytics（PA）アーキテクチャの比較

試験問題では、**Platform Analytics（旧 Performance Analytics）**がネイティブに解決できる問いに対して標準レポートでは答えられない理由が定期的に問われます。

- **標準レポートは現時点のトランザクション テーブルをクエリする**: 「先四半期の各日午前 0 時時点で `In Progress` だったインシデント数は何件か」を問うレポートを実行しようとしても、チケットの状態は毎時間変化するためライブ テーブルのクエリでは正確に答えられません。標準レポートは**現時点のスナップショット**（今 `Active = true`）や単純な作成・解決日時（`Opened on`）の集計に優れています。
- **Platform Analytics はスケジュールされた過去スナップショット（`pa_scores`）を保存する**: **Indicator Source** がクリーンな基本クエリ（`Incident.Open` など）を定義し、**Automated Indicators** がスケジュール済み Data Collector ジョブ経由で日次または時間ごとの件数を保存し、**Breakdowns** が切り口（`Priority`、`Assignment group`）を事前集計するため、ページ読み込み時に何百万行も走査することなく数か月分の信頼できるトレンドを提示できます。
- **Platform Analytics Workspace Dashboards vs 従来の Homepages**: モダンな Next Experience ダッシュボードは、ログインのたびに重い全テーブル クエリを発生させていた従来のホームページに代わり、洗練された共有制御、インライン タブ、Unified Filters、レスポンシブ グリッドを提供します。

### 典型的な失敗モードと試験選択肢の見分け方

ダッシュボード運用では次の 3 つの罠が管理者の判断力を試します。

- **ダッシュボードの `Can View` を付与すれば制限されたテーブル データも見えると思い込む**: ダッシュボードを共有すると分析者はキャンバスを開けますが、制限された HR やセキュリティ テーブルをソースとするウィジェットは、閲覧者が必須の `read` および `report_view` ACL ロールを持たない限り空のままになるかセキュリティ通知を表示します。
- **Interactive / Unified Filters の配線を忘れる**: ダッシュボード上に Interactive Filter ウィジェットを置いても、レポート側のウィジェット設定で **「Follow interactive filter」** を有効にし、かつ対象テーブル（または構成された `task` 階層）が一致しているウィジェットしか絞り込まれません。1 つのグラフだけフィルターに反応しない場合は、クエリを作り直す前にそのウィジェット設定を確認してください。
- **Data Collector ジョブの検証を忘れる**: 新しく展開した PA インジケーターに TEST 環境で「No data available」と表示された場合、ダッシュボード共有権限を疑う前に、**Data Collection Job** が正常実行されたことと Indicator Source の条件に 0 件以上の行が一致していることを確認してください。

### 実践的な移行と検証チェックリスト（`DEV -> TEST -> PROD`）

新しいエグゼクティブ サービス ダッシュボードを環境間で昇格させるときは、本番環境でウィジェットを手作業で作り直してはなりません。次の再現可能な 4 ステップのワークフローに従います。

1. **すべての成果物を更新セットに捕捉する**: Dashboard（`pa_dashboards`）、タブ、レイアウト、レポート定義、Interactive Filters、PA インジケーター定義をまとめて DEV から TEST へ移動します（従来のダッシュボード メタデータには必要に応じて **Unload Dashboard** を使用）。
2. **TEST で初期の PA 履歴収集を実行する**: Indicator Source が `Targets` と `Breakdowns`（`Priority`、`Assignment group`）全体で 0 件でないスコアを収集し、**KPI Details** がトレンド線を描画することを確認します。
3. **すべてのレポート ウィジェットで `Follow interactive filter` を確認する**: TEST ダッシュボードを `Assignment group = Network Operations` で絞り込み、意図したすべてのグラフが連動して更新されるか確認します。
4. **TEST で Duty Manager と Tier-1 Agent の双方になりすます**: 管理者権限なしで、キャンバス共有（`Can View`）、Interactive Filter の操作、および `report_view` ACL の強制が正しく機能することを確認します。

### 試験対策の追加チェック: ダッシュボード タブ、しきい値、KPI Signals

エグゼクティブ ダッシュボード上の Platform Analytics インジケーターを点検するときは、**Targets**、**Thresholds**、**KPI Signals** の役割を明確に押さえてください。**Target** は達成したい目標ライン（例: `95% SLA met`）を定義し、**Threshold** はスコアが個人またはグローバルな境界（`< 90%` など）を超えた際にアラートを発動させ、**KPI Signals** は収集済みスナップショット全体から統計的に異常な急増や急落を検出して、運用リーダーが日々の細かなノイズではなく本物の異常を調査できるようにします。

```text
Dashboard Governance Blueprint: Duty Management Overview
  Widget 1: Open P1 Count            -> Live Single Score visualization (real-time bridge metric)
  Widget 2: Weekly SLA Breaches      -> Automated Platform Analytics Indicator + Target line
  Widget 3: Open Backlog by Group    -> Bar visualization + Interactive Assignment Group filter
  Sharing:  Group "Duty Managers" (View); Platform Analytics Lead (Edit)
  Validation: Verified via impersonation as Duty Manager AND standard ITIL Analyst in TEST, confirming Interactive Filter widgets slice matching reports and table ACLs hide restricted rows cleanly.
```

:::predict 構築する前に判断してください: IT VP から「過去 12 か月間の毎月 1 日時点で未解決バックログに残っていたインシデント件数」を示すグラフを求められました。標準レポートと Platform Analytics インジケーターのどちらを作るべきでしょうか。
**Platform Analytics インジケーター**です。標準レポートは現時点のライブ行（その後クローズや状態変更されたもの）をクエリしますが、Platform Analytics **Indicator** はスケジュールに従って過去の時点スコア スナップショットを収集・保存するため、ターゲットとブレークダウン付きで正確なバックログ推移分析を行えます。
:::

:::warning ダッシュボードと Platform Analytics のよくある落とし穴
- **年の途中で Indicator Source のフィルターを静かに変更する**: 過去の収集済みスナップショットとの比較に誤解を招く急上昇や急落を生みます。定義変更は明確に周知してください。
- **`admin` 専用でダッシュボードをテストする**: マネージャーや担当者が直面するウィジェット権限エラーや ACL により空になるグラフを見落とします。
- **20 個のウィジェットがある経営ダッシュボードのすべてで Real-Time Scores をオンにする**: 週次や月次でしか見ない指標に対して不必要なライブ クエリ負荷を増大させます。
- **Dashboard Sharing と下層のテーブル ACL を混同する**: ダッシュボードの閲覧権限を付与しても、ウィジェット内の制限テーブルに対する読み取り権限は付与されません。
- **廃止されたウィジェットや壊れたウィジェットをリーダー向けキャンバスに放置する**: 1 つの壊れたグラフがあるだけで、経営陣は隣に並んだ正確な指標まで信用しなくなります。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-3.4 ダッシュボード・インジケーター チェックリスト
- **Dashboards** を、ライブの Data Visualizations、**Platform Analytics Indicators**、Interactive Filters を組み合わせた所有権付きの視覚キャンバスとして説明できること。
- 時点を捉える **Reports** とスケジュール収集型の **Platform Analytics Indicators**（**Indicator Sources**、**Breakdowns**、**Targets**、**KPI Details**、**Real-time scores** のトレードオフ）を対比できること。
- **Dashboard Sharing** と下層の **Table / `report_view` ACL** を切り分け、すべての対象閲覧者ロールでダッシュボードを検証できること。
:::
