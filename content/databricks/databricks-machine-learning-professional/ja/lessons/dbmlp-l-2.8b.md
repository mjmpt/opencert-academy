---
id: dbmlp-l-2.8b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.8
lang: ja
title: inference record と遅延する model quality を結び付ける
summary: logged request、prediction、後から判明する label を使い、遅延 outcome と model error を混同せず本番 quality を測定します。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-requests-responses
  title: Inference tables for model serving
  checked: '2026-12-19'
  expect:
  - request and response
  - inference tables
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling
  title: Data profiling
  checked: '2026-12-19'
  expect:
  - inference tables
  - model quality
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
subscription company は churn model を使って顧客に継続割引を提示しています。model はすぐ score を返しますが、顧客の結果は数週間後まで判明しません。運用 dashboard では最近の prediction が記録されているのに、quality chart は空です。ML lead は inference record を確定済み outcome と結び付け、未成熟 label を model failure と誤解しないようにします。
:::

## What you need to know

### Inference table は request と response の証拠を保持する

Model serving inference table は、対応 endpoint の request と response data を記録します。model に送った内容と返却値を調査できます。この record は debugging、usage analysis、後続の quality monitoring に役立ちます。ただし、正しい業務 label が自動で提供されるわけでも、すべての request に label があると保証するものでもありません。

Outcome と join できるよう record を設計します。安定した application ID や event key が必要になることがあります。一意 key が使える場合、概算 timestamp だけで join しないでください。ID に個人情報や機密情報が含まれる場合、組織の access control、retention limit、data minimization に従います。request payload に機密 field がありうるため、monitoring data にも governance が必要です。

何が記録され、どこに保存され、誰が query でき、table がどう保守されるか確認します。Endpoint の対応 inference logging 動作と permission は configuration の要件です。administrator には成功する query でも、monitoring job identity が table や label source にアクセスできなければ失敗します。pipeline に必要な最小限の permission を付与します。

### Label には成熟までの期間がある

多くの outcome は prediction より遅れて届きます。default、fraud outcome、churn event、delivery 完了の確認には数日から数週間かかることがあります。label が成熟する前に最近の prediction を評価すると、欠損 outcome を誤って数えたり、quality trend を誤解させたりします。業務 process と source system の確定動作に合わせて観測遅延を定義します。

Prediction timestamp と label event timestamp を分けます。Prediction は model が判断した時刻、label timestamp は outcome が利用可能または確定した時刻です。backfill label が過去 cohort を更新することもあります。scoring 時刻と label 時刻のどちらで分析をgroup化するかを決め、その選択を記録します。serving 日ごとの model quality では、成熟した label を元の prediction cohort に結び付けます。

再現可能な label 定義を使います。例えば account が一定期間内に閉鎖した状態を churn とする場合、再開、未完了 record、期間がまだ終わっていない account の扱いを定めます。成熟していない観測値は分母に negative case として含めず、quality denominator から除外します。source system に status があれば pending、finalized、excluded などを明示します。

### Quality trend に context と slice を含める

集約 metric は特定 segment の regression を隠すことがあります。十分な観測数がある範囲で、model version、意味のある feature slice、geography、product、channel 別に比較します。slice を増やし過ぎると、random variation が実際の alert に見えます。最低 cohort size を定め、segment の運用上の意味を説明します。

Data profiling は時系列 window の metric を計算し、分布や model outcome を比較できます。適切な timestamp と label column を使うよう profile を設定します。metric 定義に必要な column が inference data にあることを確認します。custom quality measure が必要なら、計算式と null handling を文書化します。同じ input snapshot から繰り返し実行できる監視 query にします。

Input drift を測定済み model quality とみなさないでください。label より早く drift を検出できることはありますが、prediction が正しいかは分かりません。逆に、input distribution が安定していても、label process の変更や decision policy の更新で quality が変わる場合があります。両方を監視し、各 metric が測る内容を明記します。

| データ項目または指標 | 意味 | 運用上の確認事項 |
|---|---|---|
| Request timestamp | model が入力を受け取った時刻 | どの serving cohort でこの prediction が生成されたか |
| Model version | response を生成した model | release により quality や latency が変わったか |
| Prediction | outcome 判明前の model 出力 | その時点で system は何を判断したか |
| Label と label timestamp | 観測 outcome と利用可能になった時刻 | cohort の評価に十分な成熟期間が経過したか |
| Feature slice | record を group化する segment | 特定の集団に影響が出ているか |

## How it works in practice

data owner は各 serving request を安定した case ID に対応付け、inference table の retention と access policy を文書化します。scheduled pipeline は期間を限定して inference record を読み、確定済み outcome と join します。outcome horizon に達していない record は除外し、scoring date と label 確定日の両方を監査用に記録します。

```sql
SELECT
  i.model_version,
  DATE(i.request_time) AS scoring_day,
  i.region,
  COUNT(*) AS mature_cases,
  AVG(CASE WHEN i.prediction = o.actual_outcome THEN 1.0 ELSE 0.0 END) AS accuracy
FROM inference_records AS i
JOIN finalized_outcomes AS o
  ON i.case_id = o.case_id
WHERE o.finalized_at <= current_timestamp()
  AND i.request_time < current_timestamp() - INTERVAL 30 DAYS
GROUP BY i.model_version, DATE(i.request_time), i.region;
```

この query は例です。label horizon、join key、metric、timestamp の意味、期間は業務定義に合わせます。class imbalance が大きい task では binary accuracy が不適切な場合があります。model owner は review 可能件数に対する recall、calibration、cost-weighted measure などを評価します。定義と threshold は business owner の承認を得ます。

Monitoring job は成熟 cohort を model version と segment 別に比較します。利用者が sample size を判断できるよう件数も含めます。duplicate case ID、欠損 label、想定外の version 値も確認します。outcome source の status code が変わった場合、新 code を黙って negative outcome と扱わず、data-quality check で pipeline を失敗させます。

Quality regression の alert は、影響 cohort、model version、件数、label maturity、owner への link を示します。最初の担当者は label feed の遅延、segment の件数不足、deployment や policy の変更を確認します。空の chart だけを見て retraining を決めず、診断後に検討します。

:::predict 荷物には配送前に 2 つの予測がありました。荷物 ID で結合すると、同じ最終配送イベントが 2 回返ります。1 行を削除してよいですか？
まず評価単位を定義します。予測ごとのスコアなら両行が有効かもしれません。発送時点の見積もりを評価するなら、その時点で実際に表示した予測を選び、バージョンと時刻を保持します。
:::

```oca-lab
{
  "id": "dbmlp-2.8b-review",
  "type": "branch",
  "title": "遅延結果を追跡する",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "発送画面には最初の予測が表示されました。1 時間後に改訂予測が届きました。発送時の約束を測るにはどちらを使うべきですか？",
      "choices": [
        {
          "label": "配送により近い方の予測を選ぶ。",
          "verdict": "avoid",
          "outcome": "後から分かった情報でスコアが有利になります。",
          "explain": "観測済み誤差で選ぶと、結果を使って評価対象予測を決めることになります。"
        },
        {
          "label": "記録された画面イベントを使って最初の予測を選ぶ。",
          "verdict": "best",
          "outcome": "元の約束を評価できます。",
          "explain": "後の予測は顧客が見積もりを見た時点では得られない情報を使っています。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "配送済み荷物の一部では、再試行後に最終イベントの完全一致コピーが 2 件あります。スコア計算前に何をすべきですか？",
      "choices": [
        {
          "label": "イベント ID を確認し、重複と確認できたコピーを 1 件にする。",
          "verdict": "best",
          "outcome": "各発送が 1 回ずつ寄与します。",
          "explain": "重複結果を残すと再試行された配送が過大に重み付けされます。"
        },
        {
          "label": "イベントが 2 回届いたので両方保持する。",
          "verdict": "avoid",
          "outcome": "再試行された荷物が 2 回数えられます。",
          "explain": "再試行記録は 1 回の配送の再送を表します。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **最近の label 欠損を悪い prediction と数える。** 未成熟 outcome を除外するか、その状態を明示します。
- **緩い timestamp 条件で join する。** 安定 key を使い、重複を検証します。
- **現在の model version だけで quality を集計する。** 各 prediction を生成した version を保持します。
- **input drift を outcome quality の代用にする。** それぞれ異なる問いに答えます。
- **機密 request data を無視する。** access、retention、data minimization を適用します。
- **cohort 件数なしで metric を報告する。** 分母と label maturity を示します。
:::

:::exam-lens 試験のポイント
- Inference table が request と response の分析にどう役立つか説明する。
- scoring 時刻と label 利用可能時刻を区別する。
- quality 計算から未成熟 label を除外する。
- 十分な sample のある model version と意味のある slice で quality を分析する。
- feature drift と測定された prediction quality を分ける。
:::

## Summary

- Inference record に join 可能な context があれば debugging と後続評価に使えます。
- 遅延 outcome には明確な maturity window と label 定義が必要です。
- Quality cohort は prediction 時間と model version に基づいて分類します。
- 件数、slice、data-quality check が trend を解釈可能にします。
- Drift は早期 signal であり、model outcome が誤っている証拠ではありません。
