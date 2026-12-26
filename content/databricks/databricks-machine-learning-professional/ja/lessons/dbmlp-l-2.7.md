---
id: dbmlp-l-2.7
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.7
lang: ja
title: 独自指標と特徴量Sliceで監視を拡張する
summary: 業務固有指標と有用なSliceを監視出力に加え、明確な対応しきい値でAlertを責任者へ通知します。
origin: ai-draft
sources:
- url: https://docs.databricks.com/sap/en/create-lakehouse-monitor
  title: Create a monitor using the Databricks UI
  checked: '2026-12-19'
  expect:
  - Custom metrics
  - slicing expressions
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-output
  title: Data profiling metric tables
  checked: '2026-12-19'
  expect:
  - metric tables
  - column_name
- url: https://docs.databricks.com/aws/en/lakehouse-architecture/operational-excellence/best-practices
  title: Best practices for operational excellence
  checked: '2026-12-19'
  expect:
  - Databricks SQL alert
  - monitor metrics table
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
宅配会社は配送時間モデルを監視しています。標準データProfileは大まかな列統計を出しますが、運用チームは業務固有の遅延配送率を必要とし、地域と配送会社ごとの性能比較も求めています。チームが多数のSliceを作ると、責任者が不明瞭な何百ものノイズ指標が生じました。監視担当者は、運用上の問いに答える指標、管理可能なSlice、明確な対応につながるAlertを設計する必要があります。
:::

## 知っておくべきこと

### 独自指標で業務測定値を表す

組み込みProfile指標は、行数、Null割合、平均、分布変化など一般的な性質を示します。Custom Metricは、業務で使っているものの標準Profileにない測定値を表します。契約上の配送時間を超えた荷物の割合や、レビューしきい値を超えた予測の割合が例です。式は監視対象テーブルの列を基に定義し、出力型を明確にします。

Lakehouse MonitoringはAggregate、Derived、DriftなどのCustom Metric型をサポートします。Aggregateは現行データから値を計算します。Derivedは指標出力や変換を組み合わせられます。Driftは設定済み比較対象に対して独自測定値を比較します。Dashboardの見た目ではなく計算内容で型を選びます。欠損値と分母の挙動を明示し、データが欠けても値を解釈できるようにします。

定義が安定し所有者がいる場合、Custom Metricは有用です。分子、分母、時間ウィンドウ、ラベル利用可否、除外条件を文書化します。遅延配送率ではキャンセル済み配送を含むか、どのタイムスタンプで配送約束を定義するか記します。式を変えた場合はMonitor構成バージョンを記録し、実際の分布変化と指標定義変更を区別できるようにします。

### 判断に役立つSliceで指標を分ける

Sliceは選択した特徴量または式でMonitor計算をグループ化します。全体平均に隠れた問題を見つけられます。ネットワーク全体の平均が安定していても、配送遅延が特定地域または配送会社に影響することがあります。モデル監視では、組織のガバナンスとプライバシー規則に従い、選択コホート、入力カテゴリ、運用セグメントを比較できます。

Sliceごとに結果数が増え、小グループで不安定な指標が出る可能性があります。利用可能な全列でSliceを作らないでください。別の責任者が対応できる配送地域など、具体的な対処に結び付くSliceを選びます。変化を解釈する前にグループ件数を確認します。小さなSliceの率や統計検定はノイズを含みます。ポリシーが許す場合、実用的な最小数を下回るグループを抑制、統合、個別処理します。

一部の式は固有値ごとにSliceとその補集合を作ります。異なる挙動をする特徴量値を特定するのに役立ちますが、出力テーブルが大きくなる場合もあります。出力カーディナリティを検証し、対処に必要な列だけを選びます。機微なSliceへのアクセスは、確認の正当な理由がある役割に制限します。

### 指標を運用Alertにつなげる

Monitor指標テーブルはDashboard、スケジュールQuery、SQL Alertに利用できます。Alertは対処が必要な条件を特定します。都合のよい数値ではなく、業務要件または履歴範囲に基づいてしきい値を設定します。適切な集約と時間ウィンドウを使います。短時間のSpikeより連続した複数ウィンドウの増加が重要な場合があります。一方、重大なデータ完全性障害は即時対応が必要かもしれません。

Alert Queryにガード条件を含めます。最新Monitor更新が新しいこと、ウィンドウの行数が十分なこと、指標がNullでないことを確認します。そうしないと更新欠落を健全なゼロと誤解したり、誤Alertを繰り返したりします。責任者と重大度ごとに通知を分けます。モデル責任者は品質傾向に対応し、データプラットフォーム責任者は入力列欠落を修復します。

Alertには調査に必要な情報を含めます。監視テーブル、指標名、時間ウィンドウ、Slice値、観測値、しきい値、Dashboardへのリンクまたは参照です。初動、エスカレーション経路、再学習が適切となる条件を定義します。Drift Alertは通常、本番変更を起こす前に診断を始める合図です。監査と傾向分析のため、観測指標と対応記録を保持します。

| 監視方法 | 有用な問い | 必要な制御 |
|---|---|---|
| Aggregate Custom Metric | 約束時間に遅れた荷物の割合は | 除外、分母、ラベル完全性を定義 |
| Derived Metric | 業務測定値が基準から変化したか | 式と比較ロジックをバージョン管理 |
| 地域Slice | 特定運用地域が影響を受けているか | 件数確認と地域責任者の割当て |
| 配送会社Slice | 特定連携の遅延が大きいか | カテゴリ対応確認と小グループ抑制 |
| SQL Alert | 定義済み条件に対応が必要か | 更新時刻、Null、しきい値、通知経路を確認 |

### 指標計算を管理可能にする

指標計算にはリソースが必要で、利用者が理解すべきテーブルも増えます。指標セットを絞ります。全体サービス健全性にはAggregate、重要な診断にはSliceを使い、詳細調査には別Queryを用います。複雑なCustom式は本番Monitorに加える前に、値が分かる小規模データでテストします。

ラベルが遅れて届く場合、決めたポリシー上ラベルが利用可能なレコードだけで品質指標を計算します。ラベルカバレッジの急落で評価対象が変わり、モデル品質指標まで変化したように見えることがあります。モデル指標とともにラベル完全性を追跡し、Dashboardに評価期間を明記します。

## 実務での動作

配送チームは遅延配送のAggregate Custom Metricを加え、少数の地域と配送会社カテゴリにSliceを設定します。遅延と定刻の既知レコード、および配送時刻欠落を含むサンプルテーブルで式をテストします。指標テーブルの出力型を確認し、直接計算した結果と照合します。

Alert Queryは最新の完了済みMonitorウィンドウに絞り、行数が最低サンプル数以上であることを確認し、承認済みサービスしきい値と率を比較します。運用Sliceの少数グループで集計し、地域、配送会社、ウィンドウを通知します。別のデータ品質Alertで更新欠落や古さを検知します。Alert自体はモデルを再学習しません。責任者がまず上流Feedの状態とラベル付きモデル性能を確認します。

```sql
SELECT
  window.start AS window_start,
  region,
  late_delivery_rate,
  package_count
FROM main.monitoring.delivery_metrics
WHERE window.start >= current_timestamp() - INTERVAL 2 DAYS
  AND package_count >= 100
  AND late_delivery_rate > 0.08;
```

テーブル名とCustom Metric名は例です。運用者はAlert Queryに使う前に、生成スキーマと業務しきい値を確認します。配送会社から新カテゴリが届いたら、既存会社と率を比べる前に正当な連携追加か対応表不具合か確認します。

Alert種別ごとのRunbookに、指標責任者、データソース責任者、応答目標、次の診断手順を記載します。監視レビューで対処につながらないSliceを削除します。モデルと業務プロセスが変化してもDashboardを読みやすく保ち、Alert経路を有用にできます。

:::predict 全体誤差は 8% から 7% に下がりました。夜間配送では 9% から 16% に上がりましたが、注文全体に占める割合は半減しています。運用レビューにはどの結果を含めるべきですか？
両期間の両方の誤差率と注文数を報告します。難しい注文の割合が減れば、夜間サービスが悪化していても集計値が改善することがあります。原因を決める前に同じスライスをベースラインと比較します。
:::

```oca-lab
{
  "id": "dbmlp-2.7-review",
  "type": "branch",
  "title": "夜間配送見積もりを調査する",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "夜間注文 80 件のうち、実配送時刻が確定したものは 20 件だけです。アナリストは誤差をどう報告すべきですか？",
      "choices": [
        {
          "label": "未確定の 60 件をすべて正確として数える。",
          "verdict": "avoid",
          "outcome": "測定誤差率が実際より低くなります。",
          "explain": "配送時刻が未確定なら見積もりの正誤を判定できません。"
        },
        {
          "label": "対応済みの 20 件で誤差を報告し、網羅率も示す。",
          "verdict": "best",
          "outcome": "レポートに網羅率 25% が示されます。",
          "explain": "残る 60 件の結果は不明です。読者はスライスのうちどれだけが測定に寄与したか分かります。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "対応済み注文はすべて 1 つの拠点のものでした。アナリストは次に何を確認すべきですか？",
      "choices": [
        {
          "label": "拠点ごとのラベル到着状況を比較し、成熟した期間で再計算する。",
          "verdict": "best",
          "outcome": "報告が遅い拠点を比較に含められます。",
          "explain": "早く報告する拠点は、ルートや誤差率も異なる可能性があります。"
        },
        {
          "label": "測定した率をただちに全拠点へ適用する。",
          "verdict": "avoid",
          "outcome": "1 拠点がネットワーク全体を代表すると仮定します。",
          "explain": "この推定では、未報告の拠点が誤差に寄与する機会がありませんでした。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **精密な定義なしに指標を作る。** 式、分母、期間、Nullポリシー、責任者を記録します。
- **すべての列でSliceする。** 業務対応に結び付き、十分な件数を持つ少数セグメントを使います。
- **Nullまたは古い指標を通常値としてAlertする。** 更新状態、件数、指標の利用可能性を確認します。
- **任意のしきい値を選ぶ。** サービス要件または文書化済み基準から導きます。
- **すべての関係者にあらゆる変化を送る。** 重大度と対処できる役割ごとに通知します。
- **Drift Alertを自動再デプロイ指示として扱う。** まず原因を診断しモデル性能をレビューします。
:::

:::exam-lens 試験での着眼点
- 測定値に応じてAggregate、Derived、Drift Custom Metricを選択します。
- Feature Sliceが診断に役立つ理由と過剰Sliceがノイズを生む理由を説明します。
- 指標、しきい値、時間枠、データ十分性、責任者を含むAlert条件を設計します。
- Monitor出力をDashboardとSQL Alertに関連付けます。
- 入力Driftの調査とモデル再学習、デプロイ判断を分けます。
:::

## まとめ

- Custom Metricで標準Profile統計にない業務測定値を追加します。
- Sliceで局所挙動が分かりますが、行動可能性と十分な件数を基準に選びます。
- 指標定義には明示的式とバージョン認識が必要です。
- Alertは更新鮮度、データ十分性、Null、意味のあるしきい値を確認します。
- 通知には文脈を含め、対応手順を持つ責任者へ送ります。
- 監視シグナルは診断と、制御されたモデルライフサイクル判断を支援します。
