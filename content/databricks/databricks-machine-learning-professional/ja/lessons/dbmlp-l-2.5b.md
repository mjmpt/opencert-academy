---
id: dbmlp-l-2.5b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.5
lang: ja
title: Profile用の基準、Slice、指標ウィンドウを選ぶ
summary: Profile Metricを時間、モデルVersion、重要データ部分間で比較できるよう監視入力と粒度を選びます。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling
  title: Data profiling
  checked: '2026-12-19'
  expect:
  - baseline table
  - time windows
  - slices
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-output
  title: Data profiling metric tables
  checked: '2026-12-19'
  expect:
  - profile metrics table
  - drift metrics table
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
地方銀行は予測、Timestamp、口座セグメント、後日届くLabelを含むモデルInference Tableを監視しています。全体Precisionは安定していますが、リスクチームは特定Channelの変化を疑っています。また、現行入力が承認済みValidation母集団と異なるかも知りたいと考えています。データサイエンティストは、異なる問いに答えるProfile型、基準、時間枠、Sliceを選ぶ必要があります。
:::

## 知っておくべきこと

### テーブルの意味に合わせてProfileを選ぶ

Data Profilingではテーブル要約、時間変化追跡、Inference Record分析ができます。Snapshot Profileは時系列構造のないテーブルに適します。Profile更新時点でテーブル全体の指標を計算します。Time-series ProfileはTimestamp列を使い設定時間枠ごとにMetricを計算します。Inference ProfileはTimestamp、入力Feature、予測、任意Ground Truth Labelを持つ要求行を分析します。予測列とLabel列があればモデル品質も計算できます。

テーブル名からProfileを選ばないでください。行粒度と列を調べます。`model_features`というテーブルは静的Snapshot、時系列Feature Table、Request Dataのいずれかかもしれません。各行が予測付きEndpoint呼び出しなら、汎用SnapshotよりInference Profileが適します。日次Feature AggregateだけならTime-series Profileが適切かもしれません。

用語は進化しています。現行Databricks文書はData profilingと呼び、旧名Lakehouse Monitoringだったと説明します。試験目標には旧名が残ることがあります。別製品機能だと思わず、試験用語を現行Profile型、Metric出力に対応付けます。

### 比較する問いに合う基準を選ぶ

Baseline TableはValidation Setや慎重に選んだ学習期間など既知の参照母集団を表します。Drift Metricで現行データと比較できます。Inference ProfileのBaselineには監視対象モデルの学習または検証データが適する場合があります。ただし比較したい母集団を代表し、互換列を持つ必要があります。

Baselineは「現行データがこの基準とどう違うか」を答えます。連続時間枠比較は「現行期間が前期間からどう変わったか」を答えます。用途が異なります。季節性Workloadは先週と異なっても同季節のBaselineとは近い場合があります。最近Featureを移行したなら、毎週の差が小さくても移行前の固定参照が必要かもしれません。

意図的にBaselineを選びます。破損または非代表データを含むBaselineは誤った挙動を正常化します。学習Baselineも現在の業務を反映しない期間のデータを含む場合があります。作成時期、内容、更新有無を記録します。Baseline変更で今後のDrift Metricの意味が変わるため、監視構成変更として扱います。

### 時間粒度とSliceを選ぶ

時間粒度で行をウィンドウにグループ化します。日次Windowは突然の運用問題を見つけられますが、件数が少ないとノイズが増えます。月次Windowは安定しやすい一方、検出が遅れます。Modelの判断頻度、Label遅延、想定季節性、対応時間に間隔を合わせます。Inference Profileでは関係するEventまたはRequest Timeを表すTimestampを使い、遅延Labelを一貫して処理します。

Sliceは特定Channelや地域など部分集合ごとにMetricを計算します。既知の運用上の問いに結び付くSliceを使います。あるChannelに独自の顧客獲得プロセスがある場合、入力分布やモデル品質が他Trafficと違うかもしれません。カーディナリティの高い全FieldをSliceにするとMetric行が増え、Dashboardを解釈しづらくなります。業務上重要な少数属性から開始し、各Sliceの観測件数を確認します。

Inference分析ではModel IDでVersion比較を支援できます。該当列があればModel IDごとにMetricが計算されます。ただし各Versionが比較可能な母集団を受け取ったかを別途確認します。Traffic割当てが変わると、モデル品質だけでなく顧客構成差もMetricへ影響します。

### Profile出力を理解する

ProfileからProfile Metric TableとDrift Metric Tableが作られます。Profile Metricには列要約とWindow、Slice、Grouping Column組み合わせの結果が入ります。Inference分析ではLabelと予測列があるとAccuracy Metricを加えることがあります。Drift Metricには分布変化の測定値が含まれ、可視化やAlertに使えます。

Metric TableとDashboardは同じではありません。TableはQuery可能な結果を保存し、Dashboardは表示レイヤーで別Scheduleに更新される場合があります。Dashboardが古く見えたら監視停止と決めつける前に最新Profile RunとMetric Table Timestampを確認します。Metric行がない場合、Profile型、列選択、Slice式、Data Windowを検査します。

最初のProfile Runでは履歴Backfillが限られる場合があります。現行作成WorkflowでLookbackとProfile設定を確認します。長期傾向に利用する前に履歴量を把握します。今日Monitorを始めた場合、Chartが空なのは前四半期にDriftがなかった証拠ではなく、その期間がProfileされていないだけかもしれません。

| 問い | 参照またはGroup指定 | 解釈上の注意 |
|---|---|---|
| 現在のテーブル状態は | Snapshot Profile | テーブル全体要約では時間変化が分からない |
| 入力は時間とともにどう変化するか | Time-series ProfileとWindow | Window長で速度、ノイズを調整 |
| 現行データは承認済み参照と異なるか | Baseline Table | Baseline品質と年齢が比較の意味を決める |
| Channel別モデル品質は異なるか | Label、予測、Channel Slice付きInference Profile | 件数とLabel遅延を確認 |

## 実務での動作

銀行は要求Table上にInference Profileを作成します。Request Timestamp、予測、遅延Label、Model ID、Channel Sliceを選びます。Validation DataSetをBaselineとして登録します。日次Windowは問題の発生を捉え、月次Viewは安定したリスクレビューに使います。少数Sliceが過信した結論を導かないようMetricと行数を併せて確認します。

Drift Chart解釈前に分析担当者はProfile構成、Baseline Timestamp、最新完了Run、時間カバレッジを調べます。Channel Metricが変われば前期間と行数、Label完全性を比べます。Campaign開始による母集団変化なら、Baselineを黙って変更せずレビュー文脈として記録します。

### ケース例: チャネルレビューの参照を選ぶ

モデル所有者が今週の推論データを直前の週と比較し、ある顧客獲得チャネルで大きな変化を見つけました。この変化は新規顧客構成を変えたキャンペーンと同時期です。まず監視目的が短期変化の検出か、承認済み参照からの逸脱かを確認します。連続期間ドリフトは前者、固定検証ベースラインは後者に答えます。どちらの比較も解釈する前に、所有者はプロファイルのテーブル粒度、時刻の意味、タイムゾーン、期間境界、ベースライン作成時期、スライス式を確認します。

チャネルスライスにはラベル付き行が 84 件しかない一方、全体テーブルには数千件あります。そのため精度変化は、安定推定値としてではなく件数とラベル完全性とともにレビューします。チームは現在チャネルを参照母集団の同じチャネルと比較し、トラフィック割当が変わったか確認します。キャンペーンの背景を記録しながら現在のベースラインを維持します。ベースライン更新は後続ドリフト結果の意味を変えるため、現在アラートを消す目的ではなく、レビュー済み理由と旧参照保存を条件にします。

運用担当者は指標期間、ベースラインバージョン、スライス、サンプル数、遅延ラベルを記録します。分布変化が実在し想定内なら、モデル品質監視を続けながら背景として注記できます。スライスまたは時刻の誤りが原因ならプロファイル構成を修正し、影響指標を再生成します。選んだプロファイルと参照が実際の監視上の問いに答えるようにします。

:::predict 今週の推論プロファイルではキャンペーン後に大きなチャネル変化が見えますが、対象スライスのラベル付き行は 84 件で、比較対象は前週です。ベースラインを更新する前に所有者は何を確定すべきですか？
スライス定義、サンプル数とラベル数、期間と時刻の意味、キャンペーン背景、短期変化か固定承認参照からの逸脱かを確認します。レビュー済み変更が正当化されるまでは現ベースラインを維持します。小さなスライスとキャンペーンによる構成変化だけではモデル劣化は確定しません。
:::

:::warning よくある落とし穴
- **テーブル名からProfileを選ぶ。** 行粒度と利用可能列で選択します。
- **毎週前週だけと比較する。** 固定参照が必要な判断にはBaselineを使います。
- **古い、非代表Baselineを使う。** 参照母集団を文書化、レビューします。
- **件数に対して短すぎるWindowを選ぶ。** Metric安定性と行数を確認します。
- **高カーディナリティSliceを大量作成する。** 業務またはリスク上の問いに絞ります。
- **Dashboardの空欄をデータなしの証拠とする。** Profile RunとMetric Tableを直接調べます。
:::

:::exam-lens 試験での着眼点
- Snapshot、Time-series、Inference Profileをテーブル構造に対応させます。
- 問いに応じてBaselineまたは連続Window比較を選びます。
- データ量と対応要件から時間粒度、Sliceを選択します。
- モデル品質MetricにLabel、予測列が必要となる条件を特定します。
- Metric TableとDashboardを区別しデータカバレッジを確認します。
:::

## まとめ

- Profile型はテーブルの行粒度と時間セマンティクスで決まります。
- Baselineは固定参照、連続Windowは最近の変化を比較します。
- Windowサイズはノイズ、即時性、件数に影響します。
- Sliceで重要グループを分析できますが、意味ある問いに絞ります。
- Profile、Drift Metric TableはDashboard背後のQuery可能出力です。
- 結論前にBaseline年齢、Label完全性、件数、Profile履歴を検証します。
