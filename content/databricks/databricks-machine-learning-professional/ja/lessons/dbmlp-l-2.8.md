---
id: dbmlp-l-2.8
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.8
lang: ja
title: 推論品質とサービング健全性を監視する
summary: Inferenceテーブルでモデル挙動を追跡し、Endpoint Telemetryで可用性、遅延、処理量、エラーを診断します。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/lakehouse-architecture/deployment-guide/observability
  title: Design observability strategy
  checked: '2026-12-19'
  expect:
  - Endpoint health
  - Inference tables
  - latency, and throughput
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-requests-responses
  title: Log requests and responses on custom model serving endpoints
  checked: '2026-12-19'
  expect:
  - request and response
  - inference tables
- url: https://docs.databricks.com/aws/en/machine-learning/concepts/ml-lifecycle
  title: Machine learning lifecycle
  checked: '2026-12-19'
  expect:
  - ground truth
  - prediction quality metrics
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
小売会社の推薦Endpointは稼働していますが、新製品の順位が低いという顧客苦情が増えています。同じ時期、別のDashboardは販促中にリクエストレイテンシーが高いと報告しています。モデル責任者は予測品質傾向とServingインフラ問題を区別し、各事象に適切な証拠を使う必要があります。
:::

## 知っておくべきこと

### Inferenceレコードでモデルの入力と出力を確認する

Inferenceテーブルにモデルリクエストとレスポンスを記録し、分析できます。記録はデバッグ、挙動監視、Ground Truthラベル入手後の評価を支援します。Inferenceレコードには、モデルバージョン、リクエスト時刻、関連入力、予測を識別する情報を保持します。監視や運用目的のない列は保存しません。

予測と結果は別データです。モデルが今日確率や順位スコアを返し、購入確認や苦情が後日届く場合があります。安定した観測IDと明示的な時刻ポリシーを使い、ラベルを元の予測に結合します。ラベルが遅れている場合、測定期間とラベルカバレッジの両方を示します。ラベル対象母集団の変化で品質傾向の比較が難しくなることがあります。

時間と選択したFeature Sliceごとに傾向を分析します。全体品質は新商品カテゴリや顧客セグメントの低下を隠す場合があります。予測タスクと判断に合う指標を使います。Rankingでは推薦目的を反映するRankingまたはRetrieval指標を使います。Classificationではスコアの利用方法に応じてThreshold型、確率ベースの指標を検討します。候補と基準を同じ対象レコードで比較します。

### Endpoint健全性はServingシステムの状態を示す

Serving可観測性ではEndpointの可用性と健全性、呼び出し回数、レイテンシー、処理量、モデルバージョン利用、エラーを確認します。CPUやメモリなどのインフラ指標は容量問題の説明に役立ちます。これらの指標はEndpointがリクエストを安定してサービス要件内で処理できるかを示します。モデル予測の有用性が保たれている証拠ではありません。

利用者にとってTail挙動が重要なら、平均値とは別にレイテンシーパーセンタイルを追跡します。過負荷、依存障害、不正ペイロードを区別するため、リクエスト数、エラーとレイテンシーを併せて見ます。リクエスト数が安定し、遅延とリソース負荷が上昇するなら容量やモデル実行の問題が考えられます。リソース使用が通常のままエラーが増える場合は、スキーマまたはモデル読み込み障害かもしれません。モデルの重みを変更する前にEndpointログとデプロイ履歴を確認します。

世界や入力データが変化すると、Endpointが正常でもモデル品質は低下します。逆に、モデルが統計的に良くてもEndpointが停止することがあります。モデル品質監視とプラットフォーム健全性に別々のDashboardとAlert経路を使い、インシデント中に関連付けます。実際はServing容量制限なのに、不要な再学習を行う事態を避けます。

### モデルバージョンごとにライフサイクルを監視する

Inferenceレコードには予測を作ったモデルバージョンを含めます。複数バージョンへトラフィックを分ける場合、別々に分析します。候補モデルのトラフィックが少ない場合、現行モデルへ送った比較可能なトラフィックと対象レコードを比べます。バージョンを集約すると候補の退行を隠したり、Rolloutでトラフィック構成が変わったために改善して見えたりする可能性があります。

バッチモデルでは、パイプラインが入力行を読み、予測出力をガバナンステーブルに書き込みます。後続結合用にRun ID、モデルバージョン、スコアリング時刻、観測キーを保持します。オンラインServingではリクエスト、レスポンス記録からInferenceテーブルを作れます。入力に機微情報があり得るため、テーブルのアクセス制御と保持を適用します。性能とガバナンス要件に応じて、列を最小化またはサンプリングします。

Ground Truthが利用できない場合の扱いを決めます。入力や予測分布の変化は早期警戒になりますが、測定済み品質と同等ではありません。プロダクト責任者やモデル所有者はラベルを待つか、別の結果Feedを使う必要があるかもしれません。実際の結果の代わりに予測ラベルを使わず、品質指標を利用不可として示します。

| シグナル | 証拠ソース | 運用上の意味 |
|---|---|---|
| 予測分布 | Inferenceテーブル | 出力変化を示す。入力とバージョン比率を調査 |
| ラベル付き品質傾向 | 結果を結合したInferenceテーブル | 評価母集団におけるモデル有用性 |
| リクエスト遅延、処理量 | Serving呼び出し指標 | 利用者向け速度と容量 |
| Endpointエラー、健全性 | Serving Endpoint Telemetry | 可用性、要求失敗、デプロイ問題 |
| CPU、メモリ使用量 | Servingインフラ指標 | リソース圧迫や非効率な実行 |
| モデルバージョントラフィック | Endpoint構成とInference記録 | Rolloutと候補露出の影響 |

### 明確な責任者がいる症状をAlertにする

高レイテンシーAlertは、サービス目標と時間枠に基づかせ、短いノイズで不要な呼び出しをしないようにします。モデル品質Alertには十分なラベル付きレコードを要求し、モデルバージョンと母集団を示します。ラベル到着前にDrift Alertを使えますが、データとモデル挙動を調査できる責任者へ通知します。しきい値と対応手順を文書化します。

Alert発生時に最新デプロイ、Endpoint構成、リクエスト数、エラー率、モデルバージョンを調べます。品質変化ではラベルカバレッジ、入力完全性、主要Sliceを確認します。対処主体がプラットフォーム運用、データエンジニアリング、モデル開発のどれか決めます。承認済みデータ保持ポリシーに従い、問題再現に必要な要求またはRun参照を保存します。

## 実務での動作

販促期間中に小売Endpointのp95レイテンシーが上がり、トラフィックが3倍になりました。運用チームはEndpoint健全性、要求数、エラー、リソース指標を確認します。Endpointは稼働していますが、リソース負荷と遅延がともに上がっています。インシデントをServing責任者に割り当て、スケーリング構成とワークロード容量を確認します。再学習では直近のサービス問題を解決できません。

別に、モデルDashboardで新登場の商品カテゴリの推薦エンゲージメント低下を検出します。責任者はInferenceテーブルのモデルバージョン、結果ラベルの成熟度、比較期間のラベルカバレッジを確認します。そのカテゴリを調べ、一貫した評価セットで候補を現行バージョンと比較します。原因を診断した後で、データ変更や再学習を検討します。

```sql
SELECT
  model_version,
  date_trunc('DAY', request_time) AS scoring_day,
  COUNT(*) AS predictions,
  AVG(CASE WHEN purchased_within_7d THEN 1.0 ELSE 0.0 END) AS purchase_rate
FROM main.monitoring.recommendation_inference
WHERE label_available = true
GROUP BY model_version, date_trunc('DAY', request_time)
ORDER BY scoring_day DESC;
```

テーブル名と列名は例です。本番QueryではInferenceテーブルの実スキーマとラベル成熟ポリシーを使います。観測結果が存在する行だけから指標を計算し、モデルバージョン間で分母が比較可能であることを検証します。

インシデントレビューではEndpointのデプロイバージョン、遅延傾向、要求負荷、モデル品質変化を別々に記録します。対応はコンピュート構成変更、Endpoint Rollback、特徴量データ修復、新規学習候補などです。観測症状に基づいて判断すると、サービス信頼性とモデル性能を混同せずに済みます。

:::predict デプロイ後に要求レイテンシが 2 倍になりました。完了した予測のうち正解と判定された割合は変わりませんが、クライアントタイムアウトは 3 倍です。スコア不変だけでトラフィック拡大を続けてよいですか？
拡大を止め、バージョンごとのレイテンシとタイムアウトを調べます。品質計算ではタイムアウトした要求が除外されているため、利用者に適時予測が届いている証拠にはなりません。
:::

:::warning よくある落とし穴
- **Endpointが正常ならモデルも正常と思う。** 予測品質とラベル付き結果を別途確認します。
- **指標不良をEndpoint障害と思う。** Endpoint Telemetryとモデル品質証拠を独立して確認します。
- **予測をGround Truthとして使う。** 実結果を結合しラベル成熟度とカバレッジを示します。
- **複数Servingバージョンをまとめて集計する。** モデルバージョンを記録に保持し個別比較します。
- **小規模または古いラベル付き標本でAlertする。** 品質Alertにデータ十分性と更新確認を含めます。
- **不要な機微リクエスト列を記録する。** 入力を最小化し、Inferenceテーブルのアクセスと保持を管理します。
:::

:::exam-lens 試験での着眼点
- モデル品質傾向をServing健全性やインフラ指標から区別します。
- Inferenceテーブルで予測分析と結果入手後の評価を行います。
- レイテンシー、要求数、エラー率、CPU、メモリをEndpointシグナルとして解釈します。
- 時間、モデルバージョン、関連特徴量Sliceで監視を分けます。
- ラベルカバレッジ、データ量、しきい値、責任者を含むAlertを設計します。
:::

## まとめ

- Inferenceテーブルは監視と調査用にリクエスト、レスポンス証拠を保持します。
- Ground Truth結果は後で届く場合があり、明示的なカバレッジ規則で結合します。
- Serving Telemetryは可用性、要求量、遅延、エラー、リソース動作を測定します。
- Endpointが正常でも予測が有用とは限らず、優れたモデルでもEndpoint健全性は保証されません。
- モデルバージョンと特徴量Sliceで品質変化を説明できます。
- 症状の証拠に対応できる責任者へAlertを送ります。
