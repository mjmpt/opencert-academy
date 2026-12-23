---
id: saa-l-3.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: ja
title: "高性能databaseの選択: engine、relationalとnon-relational、用途別option"
summary: "data model、access pattern、鮮度要件をdatabaseへ対応付け、代表lookupの費用を検証します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB?"
    checked: 2026-12-23
    expect: ["key-value", "document"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
    title: "DynamoDB read and write operations"
    checked: 2026-12-23
    expect: ["4 kb", "strongly consistent", "one-half read unit"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html
    title: "Amazon DynamoDB examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-item", "return-consumed-capacity"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_Limits.html
    title: "Quotas and constraints for Amazon Aurora"
    checked: 2026-12-23
    expect: ["256 tib", "128 tib", "storage size limits"]
  - url: https://docs.aws.amazon.com/memorydb/latest/devguide/what-is-memorydb.html
    title: "What is Amazon MemoryDB?"
    checked: 2026-12-23
    expect: ["valkey", "redis oss"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/timestream/latest/developerguide/AmazonTimestreamForLiveAnalytics-availability-change.html
    title: "Amazon Timestream for LiveAnalytics availability change"
    checked: 2026-12-23
    expect: ["close new customer access", "6/20/25"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief game launchで4種類のdatabase workloadが混在する
mobile gameではplayer IDによるprofile検索、購入itemのinventory台帳、leaderboard、夜間のretention reportが必要です。初期prototypeではすべてを1つのMySQL instanceに入れています。reportが大量dataをscanすると、夜のpeakにprofile requestが遅れます。architecture ticketでは各flowに別のdata modelを用意し、performanceを確認する必要があります。
:::

## 最初にread/writeの契約を決める

applicationがdataを求める前に何を知っているかを記述します。profile検索ではplayer IDが分かり、itemを1つ読みます。leaderboardは上位100 scoreをqueryし、短い更新遅延を許容します。purchaseではorderとinventory変更をまとめて記録する必要があります。retention reportではevent historyをscanし、recordをgroup化して複数data setをjoinします。operationごとにrequestの形と整合性要件が異なります。あるoperationのschemaを他systemへそのままコピーすると、新しいread/write pathの費用が増えたり、検証が難しくなったりします。

| operation | 候補 | 確認する理由 |
|---|---|---|
| 安定した識別子でplayer 1人を取得または更新 | DynamoDB | itemを直接取得し、多数のplayer keyへtrafficを分散できる |
| purchaseを記録し、関連inventoryと照合 | Amazon RDSまたはAmazon Aurora | relational schema、join、constraint、transaction semantics |
| scoreを素早く更新・読み取りしてrank付け | 対応engineのElastiCacheまたはMemoryDB | 別storeがsource of truthか、永続的なprimary in-memory databaseかを判断 |
| retention historyをscanして集計 | Redshift、またはAthenaとS3の分析設計 | profile/purchase pathから分析処理を分離できる |

Amazon RDSはmanaged relational engineを提供します。application互換性、SQL機能、移行要件からengineを選びます。AuroraはMySQL互換およびPostgreSQL互換engineとdistributed cluster volumeを提供します。対応するcluster volume最大値はengine versionによって異なります。AWSの現行documentationでは互換versionの一部は最大256 TiB、他には128 TiBを含む低い上限があります。計画対象の正確なengine versionでextension対応とsize制約を確認します。直前のpurchaseを反映したreadにはcluster writerを使います。

leaderboardではsorted setでscoreを保持してrank operationを行えます。同点scoreのplayerや更新重複時の動作を確認します。永続保存されたmatch resultからrankingを再構築できるか判断します。再構築できるrankingはcacheの背後に置けます。一方、in-memory data structureをprimary databaseとして使うstateful serviceにはdurability設計が必要です。Amazon MemoryDBはValkeyとRedis OSS互換性を提供します。選択engineとcommand versionをapplication clientと比べ、代表的なrank queryでbenchmarkします。

専用data storeは他のaccess patternを直接表せます。relationshipのtraversalにはAmazon Neptuneが適します。Amazon DocumentDBはfeature互換性を評価した上で対応MongoDB-compatible document workloadに使えます。Amazon OpenSearch Serviceはsearchとlog分析向けです。timestamp付きmetricにはtime-series optionを評価します。Amazon Timestream for LiveAnalyticsは2025年6月に新規customerのaccessを終了したため、新規deploymentでは利用可能なtime-series optionを確認します。

## 代表的なDynamoDB keyでread容量を測る

profile tableはserviceがすでに把握するkeyを中心にmodel化します。partition keyが`playerId`ならplayerのitemを1回で取得できます。tableにsort keyもある場合は`GetItem`に両方を指定します。support teamが別keyで多数playerを列挙する必要があれば、適切なquery pathを作り、費用とwriteへの影響を設計に含めます。混雑する日の全eventを単一keyへ詰め込まないでください。異なる値が多いkeyも、実trafficが分散する場合にだけ役立ちます。

[AWS CLI DynamoDB GetItem例](https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html)ではitemを1つ取得し、消費したread capacityを返します。次の読み取り専用例は、string partition key `playerId`、sort keyなしの既存training tableを想定します。table名、test player ID、Regionを置き換えます。例の計算には4 KB超8 KB以下の実測item sizeを持つ使い捨てprofileを使います。

```bash
aws dynamodb get-item --region eu-west-1 --table-name PlayersTraining \
  --key '{"playerId":{"S":"player-991"}}' \
  --consistent-read --return-consumed-capacity TOTAL \
  --query 'ConsumedCapacity.{Table:TableName,Units:CapacityUnits}' \
  --output json
```

[DynamoDB read/write guide](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html)は4 KB単位のitem readを説明しています。6 KBのitemは2 unitへ切り上げます。この例のstrongly consistent readは2 unitを消費します。同じitemのeventually consistent readは1 unit、同等サイズのtransactional readは4 unitです。provisioned modeでは、同種のitemを毎秒500回strongly consistent readする場合、そのrequestに1,000 read capacity unitが必要と見積もれます。同tableやindex上の他trafficにもcapacityが必要です。読み取り専用commandはprofileを表示せず実消費量だけを返します。

request到着patternを予測しにくい場合はon-demand capacityが役立ちます。quotaとscaling動作は残るため、想定burstを試し、throttled requestとlatencyを監視します。provisioned modeなら安定需要に合わせcapacityを設定し、Auto Scalingを利用できます。どちらのmodeでもitem size分布、peak throughput、indexのwrite amplificationをmodel化します。小さいprofileだけのload testでは、大きなinventory attributeを持つ本番tableを再現できません。

inventory設計では、過去itemすべてを含むprofileを読む費用と、active loadoutだけを取得するkeyを比較します。limit checkと大部分のgameplay画面がloadoutだけ必要なら、archive cosmeticsとは別itemにすべき場合があります。測定には実際にserializeしたattribute sizeを使います。player dataが最初のread-unit境界以下に収まるか、item追加時にどう変わるか確認します。複数itemにまたがる変更のtransactionまたはvalidation ruleも維持します。

## transactionと分析でservice境界を確認する

rehearsalではsynthetic paymentとinventory変更を作り、合意したtransaction契約どおり両方が記録されるか確認します。適切なconsistency settingでprofile readを検査します。同じmatch resultを2回実行し、rankingが意図した更新policyに従うか確かめます。本番サイズのinputを試す前に、既知の小さなevent setをretention queryへ通します。parse済み・reject済みrecord数とreport cutoff時刻を含めます。この証跡からdatabaseとanalyticsの動作を別々に確認できます。

再設計後のapplicationと旧prototypeを比較するときは、元benchmarkと同じ制御済みplayer trafficの中でretention reportを実行します。report完了時間とprofile request latencyを別々に測定します。profile databaseのsizeを変える前に、共有ingestion dependencyが飽和していないか確認します。一部arrivalが遅れても、分離した夜間reportが想定purchaseとplayer historyを使っていることを確認します。

point lookupにmicrosecond単位のlatency目標があるなら、acceleratorを選ぶ前にreadのうち何割が繰り返され、eventual consistencyを許容するか測ります。cache missやstrongly consistent readはunderlying DynamoDB tableへaccessする必要がある場合があります。cache requestだけでなく混在workload全体を比較します。特定itemが時間とともに大きくなるなら、access modelが対応する場合、profile pathでまれにしか使わないdataを分離してreadを小さく保ちます。

:::exam-lens access patternと正確性要件から決める
applicationに必要なtransactionとjoinにはrelational storage、設計済みkey accessにはDynamoDB、大規模scanにはanalytics engineを使います。同じevent historyでもworkloadに応じて別表現にできます。request rateをcapacity見積もりに変える前にconsistencyとitem sizeを確認します。
:::
