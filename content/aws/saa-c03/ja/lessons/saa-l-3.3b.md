---
id: saa-l-3.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: ja
title: "Database performance: read replica、cache、connection管理、移行"
summary: "queryとconnectionの証拠からdatabase負荷を診断し、read pathと移行cutoverを検証します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["read replica", "asynchronous"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.consistency.html
    title: "DAX and DynamoDB consistency models"
    checked: 2026-12-23
    expect: ["strongly consistent", "negative caching"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["connection", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html
    title: "Troubleshooting for Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["describe-db-proxy-targets", "targethealth", "available"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Tasks.Creating.html
    title: "Creating an AWS DMS task"
    checked: 2026-12-23
    expect: ["ongoing replication", "schema conversion"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html
    title: "AWS DMS data validation"
    checked: 2026-12-23
    expect: ["validation", "source", "target"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 休暇セール開始時に航空券検索が止まる
travel siteではsale開始時に通常の10倍のtrafficがあります。search requestは同じrouteを繰り返し取得し、applicationはdatabase connectionを大量に新規作成しています。payment teamは購入成功後でもbooking summaryに直前の状態が一時表示されると報告しました。別のreporting databaseをOracleからAurora PostgreSQLへ移行する予定です。変更ticketではperformance対策と移行の証拠が必要です。
:::

## query、read path、connection poolを分けて診断する

対応databaseではCloudWatch Database Insightsで負荷増加時刻と寄与したoperationを調べます。database loadとwaitをapplication latency、error rateと比較します。1つのSQL statementがdatabase workの大部分を占めるならquery planとdata accessを調べます。同じfare searchが繰り返されて負荷になる場合は、許容できる古さに制限したroute cacheを試します。多種類のrowを読みreplication lagを許容できるqueryはreaderへ送ります。databaseが有効な処理をほとんどしていないのにconnection数が増えるなら、computeを増やす前にconnection取得と再利用を測ります。

| 症状 | 試す変更 | 証拠 |
|---|---|---|
| 同じreadの繰り返し | ElastiCacheなどのapplication cache | 許容可能な古い結果を保ったままread負荷が低下 |
| lagを許容する多様なread | read replicaまたはAurora reader endpoint | 要件内のreport throughputとreplica lag |
| requestごとに新database sessionを作る | RDS Proxyまたはapplication connection pool | 同じapplication throughputでdatabase sessionが減る |
| commit後にsummaryを読むと遅い | writerからauthoritative resultを読む | 保存済みbookingと一致する確認表示 |
| engine移行中に変更を複製 | 対応schema conversionとCDCを使うDMS | cutover前のtarget照合と実測lag |

RDS DB instance read replicaは更新を非同期で受け取ります。read処理を分担できますが、忙しい時はlagも発生します。Aurora reader endpointは対応reader間へconnectionを分散します。client poolの動作を確認し、少数の長寿命connectionにqueryが集中しないようにします。reader endpointはbooking confirmationのread-your-writesを保証しません。commit済みbookingをwriterから読むか、元transactionのauthoritative valueを返します。実測lagを許容できるsearchとreportにreaderを使います。

## 古いcache結果の影響範囲を制限する

事業側が120秒前までのfareを許容するなら、結果を決めるrequest inputと一緒にresponseをcacheします。route cache entryではcabin、currency、travel dateを区別する必要があります。古いfareがcacheに残る間に運賃が変われば、searchで以前の金額が返る可能性があります。購入時に最新fareを確認し、支払いを受け付ける前に変更を旅行者へ説明します。hit rateとcold start後のsource read数を測ります。人気entryが同時にexpireするとsourceへのreadが急増します。

DynamoDB Accelerator (DAX)は繰り返されるDynamoDB accessをin-memory cacheします。eventually consistent requestのcache hitはlatencyを下げられます。DAXはstrongly consistent readをDynamoDBへ転送し、そのresponseをcacheしません。空のresponseもcacheできます。write前にreaderがitemなしと問い合わせた場合、その後のrequestで新itemが見える時点を試験します。required consistencyとwarm/cold access patternに合うcacheを選び、end-to-end responseを測ります。

booking siteが毎分1,000件のcache可能なroute searchを処理し、そのうち800件が定常時間帯にfare responseを再利用するとします。reloadやcache外operationを含める前にunderlying data storeへ向かうlookupは約200件です。sale開始時にcacheがcoldなら、entry作成までsearchの多くがdata storeへ向かう場合があります。代表的routeをtestでwarmし、expire中の負荷を比較します。booking confirmation checkはfare search結果と分け、見かけの改善がどちらに由来するか確認します。

## document化されたCLI例でRDS Proxy targetを確認する

[RDS Proxy troubleshooting guide](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html)ではproxyからdatabaseへの接続確認に`describe-db-proxy-targets`を使います。次の読み取り専用例はtarget identity、role、healthを選択表示します。sandboxにあるproxy名とRegionに置き換えます。

```bash
aws rds describe-db-proxy-targets --region eu-west-1 \
  --db-proxy-name fares-training \
  --query 'Targets[].{Resource:RdsResourceId,Role:Role,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

このシミュレーション表示では登録済みwriterがproxyから利用可能です。health statusだけではbooking clientがproxyへ接続できることやwriterがquery latency要件を満たすことは証明できません。

```json
[
  {"Resource":"fares-training-writer","Role":"READ_WRITE","State":"AVAILABLE","Reason":null}
]
```

RDS Proxyはdatabase connectionを再利用します。applicationの一部動作はsessionを特定database connectionへpinします。poolingでspikeを吸収できると判断する前に、実driverとquery patternでdatabase connection数およびapplication connection waitを測ります。sandboxで同じburstを直接connectionと予定proxy endpointの両方へ送り比べます。次に代表的booking checkoutを実行し、承認済みfailover後のdatabase endpoint変更時にも完了できることを確認します。

databaseに300 sessionがあり、同じ件数のbookingをsiteが完了したままproxyによって100まで減った場合、rehearsal全体でconnection waitとerrorを確認します。上流waitが長くなるとclientがtimeoutする一方、databaseは静かに見えることがあります。connection切断後のbooking完了時は、安定したidentifierを使ってreplay前にtransactionがcommit済みかを調べます。このreadでclientへの応答とretry要否が決まります。

```oca-walkthrough
{
  "id": "saa-l-3-3b-proxy-check",
  "mode": "flow",
  "platform": "Amazon RDS Proxy",
  "title": "RDS Proxy経由の予約requestを追う",
  "caption": "AWS RDS Proxy troubleshooting guideに基づく模擬調査。",
  "trademark": "Amazon RDS and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "nodes": [
    {
      "id": "app",
      "label": "application",
      "sub": "proxy endpointへ接続"
    },
    {
      "id": "pool",
      "label": "connection pool",
      "sub": "waitとpinningを確認"
    },
    {
      "id": "writer",
      "label": "database writer",
      "sub": "TargetHealthを調べる"
    },
    {
      "id": "booking",
      "label": "予約結果",
      "sub": "commit済みorderを確認"
    }
  ],
  "steps": [
    {
      "label": "client endpointを確認",
      "note": "接続設定では意図したproxy endpointを使います。有効なtargetでも、このclient pathから到達できるとは限りません。",
      "activeNodes": [
        "app"
      ]
    },
    {
      "label": "負荷時のpoolを測定",
      "note": "database connection数とapplication connection waitを比較します。pinされたsessionが増えると再利用できるconnectionは減ります。",
      "activeNodes": [
        "pool"
      ]
    },
    {
      "label": "target状態を読む",
      "note": "writerのTargetHealthを確認します。AVAILABLEならproxyからtargetへ接続できます。",
      "activeNodes": [
        "writer"
      ]
    },
    {
      "label": "transactionを検証",
      "note": "予約固有IDを使い、想定どおりの購入が1回だけcommitされたことを確認します。",
      "activeNodes": [
        "booking"
      ]
    }
  ]
}
```

## sourceを止める前に移行を検証する

OracleからAurora PostgreSQLへの移行では、data load前にschemaとstored procedureの互換性を評価します。AWS DMS Schema Conversionは対応objectの変換を助け、手作業が必要な項目を報告できます。full loadとchange data capture (CDC)を組み合わせると、対応engineと設定の範囲で初期転送後もsource変更を適用できます。sourceとtargetのlatencyを測ります。destinationのschemaとdataがcutover checkに合格するまでは、既存application trafficをsourceへ残します。

該当する場合は[AWS DMS data validation](https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html)を使い、業務合計値と代表recordも独立して確認します。cutover時は合意済み手順でwriteを止め、変更がtargetへ到達したことを確認し、既知結果でreportを試験します。lag、不一致record、続行判断を記録します。失敗時にsourceへ戻すrecovery planと、cutover中にdestinationへwriteされた場合の扱いをrehearseします。replication taskはdowntime短縮に役立ちますが、cutover時間はvalidationとapplication再接続に必要な作業で決まります。

reporting databaseではdateとcurrency別の販売ticket数、およびconfirmed purchase合計を比較します。source test setには到着が遅れたbookingとcancel済みbookingを含めます。変換後queryの同等predicateを確認し、同じsource cutoff時刻で結果を比べます。replica追いつき後も件数が違うなら、schema conversion時にfilter条件やtimezone動作が変わった可能性があります。

:::exam-lens 観察したbottleneckに対処する変更を選ぶ
database調整にはquery evidence、繰り返しreadにはcache、適切なread負荷にはreader、connection圧迫にはproxyを使います。移行ではschema変換、record移動、変更適用、新read/write pathのvalidationを分けて確認します。
:::
