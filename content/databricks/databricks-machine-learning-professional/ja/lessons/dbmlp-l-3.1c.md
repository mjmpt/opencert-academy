---
id: dbmlp-l-3.1c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-3.1]
lang: ja
title: blue-green と canary の release 方針を比較する
summary: rollout 方針を運用上の制約に合わせ、それぞれが示す証拠を理解して安全な切替を準備します。
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/serve-multiple-models-to-serving-endpoint
    title: Serve multiple models to a model serving endpoint
    checked: '2026-12-19'
    expect: [traffic split, endpoint]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-pre-deployment-validation
    title: Model Serving pre-deployment validation
    checked: '2026-12-19'
    expect: [validate a model before deploying, supported JSON format]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

## Scenario

travel company は季節需要 model を予約 recommendation に使っています。candidate は offline evaluation に合格しましたが、次の deployment は holiday traffic の peak と重なります。チームは全 traffic を一度に切り替えるか、計測した割合を段階的に移すか決める必要があります。また release 前に実施できる test と、実負荷で初めて分かるリスクも確認します。

## What you need to know

### Blue-green は切替前に代替経路を準備する

Blue-green design では、現在の serving path を利用可能なまま、別の candidate path を準備します。candidate が check に合格した後、traffic を切り替えます。以前の path は、重大な問題が見つかった場合の復旧経路になります。2経路を用意または維持でき、明確な cutover 判断が必要な場合に向いています。

Blue-green deployment は、必ずしも両 version に live traffic を段階的な割合で送ることを意味しません。実装によっては本番 request 全体を一度に片方の path に送ります。以前の version に戻す時間を短縮できますが、切替が全面的なら初期 exposure は制限されません。旧 path が稼働し続けていることと、切替機構が確実に動くことを検証します。

Serving endpoint configuration は複数の served entity と traffic routing control を含められます。正確な設計は endpoint の対応 configuration によります。複数 model version を使う endpoint では、両 entity が正常で、traffic allocation の合計が意図通りか確認します。Deployment automation bundle または API に desired state を記録し、手動変更で本番 configuration が未記録にならないようにします。

### Canary は測定した割合を candidate に送る

Canary では request の一部を candidate に送り、残りは現行 version が処理します。release owner は同じ期間に両 version を観察します。同時期の traffic を比較でき、candidate の初期到達範囲も抑えられます。release criteria を満たす証拠が得られたら割合を増やします。

candidate の request が少なすぎる場合、label 到着が遅い場合、routing によって request mix が異なる場合、canary 評価は難しくなります。意図した対象指定でない限り、candidate に特定 geography や顧客層だけが届かないようにします。traffic allocation がランダムか代表性を持つかを記録します。metric は対応する時間窓で比較し、各 entity に届く母集団も考慮します。

### Pre-deployment validation は別種の問題を検出する

Pre-deployment validation は、本番 serving 前に endpoint と model configuration の一部を確認します。candidate が本番 traffic を受ける前に、configuration、dependency、model loading の問題を見つけられます。しかし代表 data に対する評価や live rollout の観察を置き換えません。正しく load できる candidate でも、prediction の質が低い場合があります。

段階を組み合わせた release process を使います。まず preprocessing と prediction function の unit test を実施します。次に保存 artifact、feature input、request interface の integration test を行います。Serving configuration と permission を検証します。held-out dataset で model を評価し、最後に risk、capacity、残り時間に合わせて blue-green または canary を選びます。各段階は異なる問いに答えます。

| Decision factor | Blue-green | Canary |
|---|---|---|
| Candidate exposure | 通常 cutover 時に全面切替 | 限定割合から開始 |
| Comparison | 両 path を測定しない場合は前後比較 | 同じ期間に version を比較できる |
| Rollback | 保持した旧 path に戻す | candidate 割合を下げるか、全 traffic を戻す |
| Resource need | 第2の稼働可能 path が必要 | 両 entity が同時に処理できる必要がある |
| 主な証拠不足 | 影響が判明する前に全面 exposure する場合がある | candidate volume が少なく結論が出ない場合がある |

## How it works in practice

Release review は candidate version、training data 範囲、evaluation metric、既知の制約、endpoint contract を記した model card または change record から始めます。チームは held-out set で candidate を現行 version と比較し、test endpoint に代表 request を送ります。permission と endpoint の pre-deployment validation 結果も確認します。

Blue-green では replacement path を用意し、health を確認し、旧 version を再度選択できることを確かめます。staff がいる時間帯に routing を変更する予定を立てます。operator は切替後に request を試し、serving metric を監視します。release risk が受け入れられるまで旧 path を保ちます。

Canary では両 entity を稼働させ、慎重な配分から始めます。entity ごとの request 数、latency、failure、prediction distribution、label 成熟後の business quality measure を監視します。割合を増やす前に必要な request 数と期間を定義します。緊急の安全条件が発生した場合、完全な quality 分析を待たずに traffic を戻します。

```text
Release gates
1. Saved model loads in a clean environment.
2. Unit and integration checks pass for preprocessing and request schema.
3. Offline evaluation meets the agreed business threshold.
4. Endpoint validation and permission checks pass.
5. Canary or cutover begins with an owner, dashboard, and rollback action.
6. Final release decision records the metrics and model version.
```

Release owner は、運用 risk と対応能力に方針が合う理由を記録します。影響の小さい社内 recommender なら迅速な切替を許容できます。影響の大きい意思決定 system では、長い canary、遅延 label の分析、model risk owner の承認が必要なことがあります。Rollout は exposure を制御する手段であり、domain governance の代わりではありません。

## Common pitfalls

- **2 version を配備しただけで canary と呼ぶ。** Canary には live traffic の制御された candidate exposure が必要です。
- **blue-green が exposure を制限すると考える。** 全面切替ならすべての request が一度に対象になります。
- **validation 成功を model quality の証拠とする。** business performance は証明されません。
- **対応しない期間を比較する。** traffic volume、seasonality、request mix を考慮します。
- **rollback を試す前に旧 path を削除する。** release risk を受け入れるまで利用可能にします。
- **sample が不十分な状態で traffic を増やす。** 合意済み evidence threshold を待つか、不確実性を記録します。

## Exam focus

- Routing と exposure の観点から blue-green と canary を比較する。
- risk、traffic、運用能力に基づき rollout を選ぶ。
- Pre-deployment validation が確認できる内容とできない内容を説明する。
- Offline evaluation、interface test、endpoint check、live evidence を組み合わせる。
- rollback action と旧 model path を記録し、利用可能に保つ。

## Summary

- Blue-green は replacement path を準備し、cutover で traffic を切り替えます。
- Canary は両 entity を比較可能な状態で exposure を段階的に増やします。
- Pre-deployment check は evaluation を補完しますが、置き換えません。
- 有効な rollout には signal、sample threshold、owner、rollback step が必要です。
- Release を受け入れるまで旧 serving path を保持します。
