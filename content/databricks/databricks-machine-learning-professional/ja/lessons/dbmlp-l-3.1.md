---
id: dbmlp-l-3.1
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-3.1
lang: ja
title: 制御したトラフィックでモデルバージョンを展開する
summary: Blue-green切替とCanaryトラフィックを比較し、Model ServingのServed Entityを使ってRolloutリスクを下げます。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/serve-multiple-models-to-serving-endpoint
  title: Serve multiple models to a model serving endpoint
  checked: '2026-12-19'
  expect:
  - gradually roll out a new model version
  - traffic split
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/glossary
  title: Model Serving overview
  checked: '2026-12-19'
  expect:
  - Served entity
  - percentage of traffic
- url: https://www.databricks.com/blog/2021/09/01/infrastructure-design-for-real-time-machine-learning-inference.html
  title: Infrastructure design for real-time machine learning inference
  checked: '2026-12-19'
  expect:
  - Blue-green architecture
  - switch the Lambda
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
決済会社には大量トラフィックの不正検出Endpointがあります。新しいモデルを学習しましたが、全面切替後に不具合があれば正当な取引まで拒否する可能性があります。Servingチームは現行モデルを利用可能に保ち、検査合格後にだけ新バージョンへの露出を増やし、設定変更で制御してRollbackできる展開方法を必要としています。
:::

## 知っておくべきこと

### Blue-greenは完全な経路をもう一つ用意して切り替える

Blue-greenデプロイでは、本番相当の経路を2つ維持します。現行バージョンがライブトラフィックを受けている間に、別の経路を準備し検証します。後者の準備完了後、ルーティング層でトラフィックを切り替えます。新経路の受入まで旧経路をRollback先として保持します。MLシステムでは両経路で、モデルバージョンに加えて特徴量ソースと前処理にも互換性が必要です。互換性のない特徴量表現を残したままモデルだけ切り替えると、不正な予測になる可能性があります。

トラフィックを一度に片方へ流すため、Blue-greenは切替とRollbackが明確です。一方、Serving容量を二重に用意し、データや特徴量ストアを慎重に同期させる必要があります。一括切替では段階的露出がほとんどありません。本番要求を流す前に新環境をテストし、迅速に戻せる方法を定義します。

### Canaryでは最初に候補へ少量の要求を流す

Canary Rolloutでは、大半の要求を現行バージョンへ送りながら、新バージョンへ少量をルーティングします。候補のエラー、遅延、モデル結果を監視し、証拠が許容範囲なら段階的に割合を増やします。候補挙動が悪ければ現行バージョンへ戻します。

Databricks Model Servingでは、1つのEndpointに複数のServed Entityを設定し、各Entityへの入力トラフィック割合を構成できます。Served Entityはモデルまたはバージョンとそのコンピュート構成を示します。Custom ModelでTraffic Splitをサポートします。割合は全Served Entityを含み、妥当なルーティング構成にする必要があります。新モデルの割合を増やす前にEndpoint準備完了を確認します。

Canaryは段階的露出を行い、実トラフィックで比較できます。ただし、十分なトラフィックと各バージョンを評価する信頼できる方法が必要です。ラベル入手に数週間かかる場合、すぐには性能比較できません。結果を待つ間はEndpoint健全性と予測挙動を監視しますが、ラベルなしトラフィックでモデル品質を証明したとは言えません。各段階で最低サンプル数を定義します。

### リスクとシステム構成から方式を選ぶ

別の完全環境を準備でき、制御された一括切替が可能ならBlue-greenが適します。既知の構成へ素早く戻す必要がある場合にも有用です。コストは二重の容量とデータ経路を用意することです。トラフィックを分割でき、段階的露出の証拠を必要とするServiceにはCanaryが適します。指標の帰属と十分なトラフィックが必要です。

両方式を組み合わせることもできます。Blue環境を準備し、Canary割合で検証してから、受入後に全トラフィックを切り替える設計です。Blue-greenは並列環境と切替、Canaryは候補への段階的露出を表します。Endpoint、データ契約、業務影響、Rollback所要時間に合う方式を選びます。

Rollout前にモデル署名と入力データ互換性、正しい特徴量Lookup構成、Serving依存関係、アクセス制御、代表的テスト要求を確認します。Rollout中はエラー率、遅延、要求率、リソース使用、ラベルがある場合の品質を監視します。トラフィックを増やす前に停止条件を定義します。誰がRolloutを停止または戻せるかをリリース計画に記します。

| 方式 | トラフィック動作 | 主な利点 | 主な運用コスト |
|---|---|---|---|
| Blue-green | 完全な一方の経路から他方へ切替 | 迅速な切替とRollback先 | 二重容量と依存関係同期 |
| Canary | 段階的に候補割合を増やす | 実証拠を集めながら露出を制限 | トラフィック、バージョン別指標、段階判断が必要 |
| 即時置換 | 新バージョンへ一度に全量ルーティング | 最終構成が単純 | 不具合時の露出が最大 |

### Endpoint更新時の挙動を理解する

複数EntityのEndpointでは、Traffic Configurationが経路をServed Entity名と割合に対応付けます。CLIまたはREST APIで分割を変える際、更新に必要なEndpoint構成全体を含めます。Trafficだけを更新すると失敗したり、維持すべき設定が失われたりする可能性があります。現行構成を取得し、残すServed Entityと設定を保持してから経路割合を変更します。

Rollback先として必要な間は旧Entityを残します。Rollout完了後、Endpointに旧バージョンを置く必要がなくなれば最終構成から削除できます。TrafficがゼロのEntityを直接呼び出すとScale-down挙動が異なる場合があります。ゼロ割合でも常に温存されるRollback先だと想定せず、その挙動を事前に確認します。

## 実務での動作

決済チームはVersion 18を現行Entity、Version 19を候補としてデプロイします。最初は要求の95%をVersion 18、5%をVersion 19へ送ります。全推論行にServed Model Versionを記録し、候補のレイテンシー、エラー率、予測分布、成熟した不正結果を確認します。Version 19を25%、その後50%に増やす前に、最低要求数と事前定義されたサービス、品質上限を満たすことを要求します。

```json
{
  "served_entities": [
    {
      "name": "fraud-v18",
      "entity_name": "main.payments.fraud_model",
      "entity_version": "18",
      "workload_size": "Small",
      "scale_to_zero_enabled": true
    },
    {
      "name": "fraud-v19",
      "entity_name": "main.payments.fraud_model",
      "entity_version": "19",
      "workload_size": "Small",
      "scale_to_zero_enabled": true
    }
  ],
  "traffic_config": {
    "routes": [
      { "served_entity_name": "fraud-v18", "traffic_percentage": 95 },
      { "served_entity_name": "fraud-v19", "traffic_percentage": 5 }
    ]
  }
}
```

この構成は形状の例であり、完全なCommandではありません。更新前に現行Endpoint構成を読み、必要な他の設定を保持します。Version 19が停止条件に違反したら、旧バージョンを100%、候補を0%にします。証拠がRollout完了を支持する場合、Version 19に全トラフィックを流し、後からリリース手順でEndpointからVersion 18を削除します。

Blue-green設計では、チームは別Endpointと互換性のある特徴量経路を準備し、対象環境で検証してから合意済み切替時刻にアプリケーションまたはGateway経路を変更します。リリース期間中、旧EndpointはRollback用に残します。追加経路とルーティング制御が運用上妥当かどうかで方式を選びます。

:::predict 新バージョンはトラフィックの 5% を受け取り、600 要求中 12 件が失敗しました。旧バージョンは 11,400 要求中 57 件が失敗しました。どちらの失敗率が高いですか？
新バージョンの失敗率は 2%、旧バージョンは 0.5% です。トラフィックを増やす前に合意済みロールアウト制限と比較します。生の件数では露出量の違いが隠れます。
:::

:::warning よくある落とし穴
- **候補準備前にトラフィックを増やす。** モデル、依存関係、Endpoint状態、要求契約を先に確認します。
- **モデルバージョンの帰属なしに指標を比較する。** 推論記録とDashboardへServed Entityまたはバージョンを付けます。
- **評価に必要な要求数がないまま小割合を使う。** 最小件数と観察期間を定義します。
- **ラベルなし予測で品質を証明したとする。** 分布変化は早期シグナルとして扱い、適切な結果を待ちます。
- **Traffic Routeだけ更新しEndpoint設定を落とす。** プログラム更新では現行の全構成を基にします。
- **Rollback不要になる前に旧バージョンを削除する。** 受入期間が終わるまでFallbackを残します。
:::

:::exam-lens 試験での着眼点
- Blue-green切替と段階的Canary Rolloutを比較します。
- 複数Served EntityとTraffic割合を使ってModel Serving Rolloutを制御します。
- Endpoint準備、品質、遅延、エラーのどれがRollout停止条件になるか特定します。
- 候補受入まで現行モデルをRollback経路として保持します。
- 推論、監視結果を正しいServed Model Versionに関連付けます。
:::

## まとめ

- Blue-greenは完全な2経路を準備し、ルーティングを切り替えます。
- Canaryは測定した段階ごとに候補へのトラフィック割合を増やします。
- Model ServingはCustom ModelのServed Entity間のTraffic Routingをサポートします。
- 安全なRolloutには準備確認、バージョン別指標、停止条件、Rollbackが必要です。
- ラベル到着が遅れると統計的品質証拠はEndpoint健全性より遅れることがあります。
- ReleaseでFallbackが不要になるまで旧バージョンを保持します。
