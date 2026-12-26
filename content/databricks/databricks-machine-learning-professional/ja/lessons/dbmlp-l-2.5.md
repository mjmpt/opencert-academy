---
id: dbmlp-l-2.5
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.5
lang: ja
title: テーブルに適したLakehouse Monitoringプロファイルを選ぶ
summary: Snapshot、時系列、Inferenceプロファイルを、データとチームが答えるべき監視上の問いに合わせます。
origin: ai-draft
sources:
- url: https://docs.databricks.com/sap/en/create-lakehouse-monitor
  title: Create a monitor using the Databricks UI
  checked: '2026-12-19'
  expect:
  - Time series profile
  - Inference profile
  - Snapshot profile
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-output
  title: Data profiling metric tables
  checked: '2026-12-19'
  expect:
  - profile metrics table
  - drift metrics table
- url: https://docs.databricks.com/aws/en/lakehouse-architecture/deployment-guide/observability
  title: Design observability strategy
  checked: '2026-12-19'
  expect:
  - Inference tables
  - Endpoint health
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
電力会社は需要予測モデルとリアルタイム停電分類器を運用しています。分析チームはデータ品質、日ごとの需要比較、ラベル到着後の分類器挙動、Servingリクエストの遅延を監視したいと考えています。最初は汎用テーブルに1つのMonitorを作ろうとしましたが、分析ごとに必要なタイムスタンプ、予測値、モデルIDがありません。ML運用担当者は各テーブルに適切なプロファイルを選び、Endpoint健全性と統計的なモデル監視を分離する必要があります。
:::

## 知っておくべきこと

### Snapshotプロファイルはある時点のテーブルを記述する

テーブル全体の状態を調べる場合、DeltaテーブルまたはViewにSnapshotプロファイルを使います。行数、Null割合、数値要約、カテゴリ分布などを、現行Snapshotと比較基準の間で確認できます。監視上の問いに時系列ウィンドウを連続して分ける必要がない、ある時点のテーブルに使います。

Snapshot監視は現行テーブルのデータ品質と分布チェックに有用です。ただし、指標が日々どう変化するかや、特定モデルバージョンの予測が時間とともに劣化しているかは単独では分かりません。その問いには関連する時刻とモデル情報を保つプロファイル、列が必要です。

### 時系列プロファイルには利用可能なタイムスタンプが必要

時系列プロファイルは時間経過に沿って値を監視します。テーブルにタイムスタンプ列が必要で、Monitorは時間粒度を用いてデータをウィンドウに分けます。タイムスタンプには分析対象の観測時刻を表す列を選びます。バッチが遅れて到着する場合、ウィンドウをイベント時刻、処理時刻、または文書化した別の定義に従わせるか決めます。

時間ウィンドウで直近期間を基準または連続期間と比較できます。ウィンドウサイズはデータ周期に合わせます。日ごとに1行ある日次需要テーブルなら、日次または週次分析が可能です。タイムスタンプが欠落または不正なら有用な時間分析ができません。Monitor作成前に型とカバレッジを検証します。

### Inferenceプロファイルで予測とラベルを関連付ける

Inferenceプロファイルは分類または回帰モデルの予測出力を含むテーブル用です。テーブルにはタイムスタンプ、モデルID、モデル入力または特徴量、予測列が必要です。ラベルが後で得られる場合にGround Truthラベルも含められます。モデルIDを使うと、異なるモデルバージョンの予測を区別できます。

結果が後から届く場合、最初は予測値や特徴量分布を監視できます。ラベルを結合または記録した後は、時間経過に伴うモデル性能分析が可能です。予測を実ラベルとして扱わないでください。遅延ラベルを元の予測レコードに結合する方法と、初回評価後に観測を修正できるかを定めます。

プロファイル種別によって必須構成が決まります。時系列ではタイムスタンプと時間粒度を選びます。Inferenceでは問題種別、予測列、モデルID、任意のラベル列も設定します。監視テーブルの実際の列を使います。誤った構成ではMonitor Jobが正常終了しても、結果が空または意味的に不正になる場合があります。

### Monitor出力と所有者を理解する

Lakehouse MonitoringはDatabricks SQLまたはNotebookからQuery可能な指標テーブルを作ります。Profile指標は監視対象データを要約します。Drift指標は設定に応じて現行ウィンドウを比較ウィンドウまたは基準と比較します。Custom Metricsで業務固有指標を追加できます。Slice式で選択特徴量値やセグメントごとに分析できますが、Sliceを増やすと結果量が増える可能性があります。

出力テーブルはUnity Catalog Schemaに作られ、所有者が設定されます。データサイエンティストや関係者に必要な読取権限を明示的に付与します。DashboardやAlertは出力テーブルを利用できますが、Monitorとは別の資産です。Monitor更新、Dashboard解釈、Alert対応、指標テーブルアクセスの担当者を割り当てます。

Monitor更新周期は分析目的に合わせます。夜間バッチモデルは入力到着後の日次更新が必要かもしれません。リアルタイムモデルは推論データを連続書き込みしますが、監視指標はバッチ計算の場合もあります。Endpointのリアルタイム遅延とエラー率はServing可観測性で監視し、後から更新されるテーブルProfileから推測しません。

| プロファイル | 適したテーブル | 主な構成 | 典型的な問い |
|---|---|---|---|
| Snapshot | 現行DeltaテーブルまたはView | 基準または比較構成 | 現行テーブルの分布や完全性が変化したか |
| Time series | タイムスタンプ付き観測 | タイムスタンプ列、時間粒度 | 時間ウィンドウ間で指標はどう変化したか |
| Inference | モデルスコアリングの予測レコード | 時刻、モデルID、予測、問題種別、任意ラベル | デプロイモデルの入力と品質はどう変化するか |
| Endpoint健全性監視 | Serving Endpoint Telemetry | Endpoint、インフラ指標 | リクエストが遅い、失敗する、異常な頻度で届くか |

## 実務での動作

予測テーブルには`forecast_date`と需要実績値があります。チームはTime-series Profileを作成し、`forecast_date`をタイムスタンプに選び、日次予測と報告周期に合った時間粒度を設定します。停電分類器はリクエスト時刻、モデルID、特徴量、予測確率、運用チームが後から結合する障害ラベルを含むInferenceテーブルに書き込みます。正しい予測列とラベル列を指定したInference Profileを設定します。

最初の更新後、チームはProfileとDrift指標テーブルを検査します。行数、時間カバレッジ、モデルID、期待する履歴期間でラベル列が埋まっているか確認します。業務上重要なサービス地域のSliceは、値が完全でガバナンスされていると確認してから作ります。関係者はDashboard経由で指標テーブルをQueryし、Endpoint健全性は別のServing指標画面で確認します。

```sql
SELECT
  window.start AS window_start,
  column_name,
  avg,
  percent_null
FROM main.monitoring.outage_profile_metrics
WHERE column_name IN ('predicted_probability', 'temperature')
ORDER BY window_start DESC;
```

この例は、生成指標テーブルのスキーマ確認後に実行するQueryの種類を示します。テーブル名と列はMonitor構成およびProfileによって異なります。本番Dashboardを作る前に、Monitor出力で実際の値を確認します。Dashboard Queryでは欠落や遅延ウィンドウを明示的に扱い、古い値を現行値として表示しないようにします。

デプロイ健全性は運用チームがEndpoint可用性、リクエスト数、レイテンシー、エラー率を別途監視します。データ分布が安定していてもEndpointが遅ければサービス障害になることがあります。Endpointが正常でもDriftアラームがモデル上の問題を示す場合があります。Alertごとの障害原因を診断できる責任者へインシデント手順で通知します。

### ケース例: グラフを解釈する前にプロファイルを検証する

リスクチームは推論テーブルの品質グラフが空なので監視が止まったと考えます。最新プロファイル実行は成功していますが、選択時刻列は要求イベント時刻ではなく取り込み時刻で、最新期間のラベル列も未完了です。アナリストはプロファイル種別、ソーステーブル粒度、選択時刻、予測列とラベル列、最新完了実行、指標テーブルの時刻を確認します。これで表示遅延、プロファイル構成の問題、評価可能ラベルの実際の不足を区別できます。

各行がモデル要求を表し、テーブルに予測と遅延到着する結果フィールドがあるため、チームは推論プロファイルを維持します。レビュー済み構成で時刻選択を修正し、想定ラベル遅延を記録し、文書化された参照期間が必要履歴を含むか確認します。精度を解釈する前にチャネル別行数とラベル完全性も比較します。成熟ラベルが少ない小規模チャネルスライスは、急なモデル失敗の証拠ではなく不確実な結果と報告します。ダッシュボードは生成指標から更新しますが、照会可能な証拠は指標テーブルに残します。

レビュー記録にはプロファイル種別、ソース粒度、ベースライン参照、期間、スライス定義、最終成功実行、件数、ラベル利用可否を含めます。成功実行後もグラフが空なら、モデルを変える前に生成済みプロファイルとドリフト指標行、選択列を確認します。表示指標がないことはドリフトゼロや誤差ゼロを意味しません。監視設定と業務性能は別に評価します。

:::predict 推論プロファイル実行は成功しましたが品質グラフは空です。選択時刻は取り込み時刻で、今週のラベルは 31% しか成熟していません。監視停止と判断する前にアナリストは何を検証すべきですか？
プロファイル種別とソース粒度、イベント時刻列、予測とラベルの選択、最新指標テーブル時刻、参照期間、ラベル網羅率を確認します。遅延ラベルまたは誤った時刻選択で品質ビューが未完成でも、監視停止を証明することにはなりません。
:::

:::warning よくある落とし穴
- **時間ウィンドウの問いにSnapshot Profileを使う。** 時刻の意味に合うタイムスタンプを持つTime-series Profileを選びます。
- **モデルIDなしでInference Profileを作る。** 指標をデプロイバージョンに関連付けられるようモデルIDを保持します。
- **ラベル欠落をモデル誤りとみなす。** ラベル遅延を考慮し、未確定結果と誤予測を区別します。
- **Endpoint健全性をモデル品質の代替にする。** インフラ指標と予測品質を別のシグナルとして監視します。
- **考えられるSliceをすべて追加する。** 運用や公平性の問いに必要なSliceから始め、結果を解釈可能にします。
- **Monitor出力スキーマを確認せず仮定する。** AlertやDashboard作成前に指標テーブルを検査します。
:::

:::exam-lens 試験での着眼点
- Snapshot、Time-series、Inference Profileをソーステーブルと分析上の問いに対応付けます。
- Inference Profileに必要なタイムスタンプ、モデルID、予測、ラベル列を特定します。
- ProfileとDrift指標テーブルがDashboardやAlertをどう支援するか説明します。
- モデル挙動指標とEndpointインフラ指標を分けます。
- データ周期とユースケースに合う時間粒度、更新周期、特徴量Sliceを選びます。
:::

## まとめ

- Snapshot Profileは時系列グループ化の要件なしにテーブルを分析します。
- Time-series Profileはタイムスタンプと時間粒度で時間経過に伴う観測を比較します。
- Inference Profileはモデル入力、予測、モデルID、任意結果を結び付けます。
- 指標テーブルをQuery、Dashboard、Alertに利用できます。
- Endpoint健全性とモデル品質は異なる運用上の問いに答えます。
- 有用なMonitorには正しい列、更新タイミング、アクセス、明確な責任者が必要です。
