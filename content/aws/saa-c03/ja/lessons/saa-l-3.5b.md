---
id: saa-l-3.5b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: ja
title: "Data lake、変換、分析: S3、Glue、Lake Formation、Athena、EMR、AWS Quick Sight"
summary: "Athenaでテストデータを変換し、query結果を比較して、分析利用者ごとに読める内容を確認します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
    title: "What is AWS Lake Formation?"
    checked: 2026-12-23
    expect: ["fine-grained access", "data catalog"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena?"
    checked: 2026-12-23
    expect: ["standard sql", "amazon s3"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html
    title: "Examples of Athena CTAS queries"
    checked: 2026-12-23
    expect: ["parquet", "write_compression"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-considerations-limitations.html
    title: "Considerations and limitations for Athena CTAS queries"
    checked: 2026-12-23
    expect: ["external_location", "workgroup"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/catalog-and-crawler.html
    title: "Data discovery and cataloging in AWS Glue"
    checked: 2026-12-23
    expect: ["data catalog", "metadata"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick?"
    checked: 2026-12-23
    expect: ["aws quick sight", "business intelligence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief マーケティングには顧客メールアドレスを見せずに売上合計を共有する
小売企業は店舗とwebの取引データをS3へ保存しています。アナリストは1年分のCSVを読み込み、日次dashboardを作ります。マーケティングには店舗別の合計が必要で、経理には照合用の取引明細が必要です。変更チケットでは、読み込むデータ量の削減、元データの保持、共有データ経路でマーケティングが不要な顧客情報を読めない証拠が求められています。
:::

## 保持する入力と分析用出力を決める

受信したままのファイルはraw S3 locationへ保存します。標準化したrecord用にcurated location、集計または制限したview用に別のconsumption layerを用意します。schema不備や変換失敗の後で再処理するにはraw copyが役立ちます。利用者とjobを適切に制限します。source schema、location、partitionをAWS Glue Data Catalogへ登録します。crawlerで定義を推測できますが、schema変更が想定したtypeになるか試験します。たとえば先頭のゼロが重要な識別子を数値と誤認する場合があります。代表値が変換後にも保たれることを確かめます。

Parquetなどのcolumnar formatは値を列ごとにまとめます。保存形式とlayoutによりますが、必要な列だけを使うqueryでは行形式のCSVより読み込むデータ量が少なくなることがあります。日付でpartitionすれば、partition keyを条件にするqueryで他の日付のデータを読み飛ばせます。1年分を求める利用者には広い範囲の読み込みが必要です。取引ごとに個別fileを作らないようにします。小さなobjectが大量にあると、query計画とfile accessの負荷が増えます。実際のfile sizeとよく使うquery条件で測定します。

| 分析job | AWSの選択肢 | 確認事項 |
|---|---|---|
| S3 fileをcatalog化し、再現可能な変換を行う | AWS Glue Data CatalogとAWS Glue job | schema、partition登録、job結果、出力の検証 |
| S3 dataに対して時々SQLを実行する | Amazon Athena | 読み込みbyte数、partition filter、workgroup、query結果 |
| 同時実行される分析reportを繰り返し実行する | Amazon RedshiftまたはRedshift Serverless | 選択した構成でのquery性能、同時実行数、料金 |
| 独自のSparkまたはHive変換を行う | Amazon EMRまたはEMR Serverless | 対応runtime、resource使用量、出力の正しさ |
| catalog化されたlake dataへのアクセスを制御する | 対応する場合はAWS Lake Formation | 各identity、列、行、基盤となるS3 locationへのアクセス |
| 分析dashboardを提供する | AWS Quick Sight | dataset権限、viewer access、refresh時刻 |

## vendorのAthena CTAS形式例を調整する

Athenaガイドの[CTAS formatとcompression例](https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html)では、派生tableをSnappy compression付きParquetとして書き込みます。この例では仮のraw sales tableから1日分を選び、学習用exportに一部のデータを出します。source schemaでは`sale_day`がstring型partition column、`gross_amount`がdecimal型です。実行前に学習用database `curated`とraw table `raw.sales_csv`が必要です。実際のsandboxでは、適切な権限を持つtest identityとAthena workgroupを使います。このqueryは新しいcatalog tableを作り、派生dataをS3へ書き込みます。

```sql
CREATE TABLE curated.sales_day_training
WITH (
  format = 'PARQUET',
  write_compression = 'SNAPPY'
) AS
SELECT order_id, store_id, gross_amount, sale_day
FROM raw.sales_csv
WHERE sale_day = '2026-12-22';
```

この例では、query結果locationが強制されるworkgroupに合わせて`external_location`を省いています。Athenaは設定されたquery結果locationから新しいtableのlocationを決めます。workgroupで呼び出し元指定のCTAS先が許される場合は、空のprefixを使います。既存の`external_location`にデータが入っているとAthenaは上書きしません。操作が失敗してfileが残ることがあるため、destinationを調べるか、専用tableと空のpathで再試行します。出力をraw fileから分離し、結果location自体にもチームのaccessとretentionルールを適用します。

同じfilterで件数とgross totalを比較します。既知の入力fixtureには金額ゼロの注文と修正済み取引を含めます。比較ではdecimal値が正確であることを確認します。次のSELECTは読み取り専用で、CTAS成功後に調整できます。

```sql
SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM raw.sales_csv WHERE sale_day = '2026-12-22';

SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM curated.sales_day_training;
```

同等のqueryを変換前後に実行し、Athenaのscanned bytesと経過時間を記録します。全期間のraw scanと1日分だけのcurated queryを比べることだけをformat改善の証拠にしないでください。まず同じdata filterと投影列で比較し、その後partition除外の効果を測ります。dashboardが事前集計した売上を読む場合、query負荷だけでなくデータ鮮度も変わります。集計のrefresh時刻と、処理cutoff後に入力が届いたときの扱いを記録します。

学習fixtureには、store S-05の取引2件で合計125.00、0.00へ修正された3件目、store S-09の取引1件があるとします。両storeの合計が正しくても、取引のstoreが誤っている可能性があります。store別に件数とdecimal合計を比較し、既知のorder IDを確認してschema変更記録も調べます。sourceからfileが1つ欠けているなら、変換エラーとは別にその差異を記録します。これにより、reportを公開するか不足データを待つかを再現可能な形で判断できます。

## データを読める場所でアクセス制御を適用する

Lake Formationは、Glue Data Catalog metadataを使い、対応するserviceとaccess pathに対して細かな権限を適用できます。必要に応じてsource locationを登録し、必要なtable、column、data filterだけを許可します。既存のIAM設定から移行中ならhybrid access modeも確認します。raw S3 locationとAthena query result bucketの権限も確認してください。そうしないと利用者が、意図した管理query path以外からfileを読める場合があります。

経理とマーケティングの確認には、実際に各チームが使うroleを持つ別々のtest identityを用意します。経理identityは必要な取引dataをqueryできます。マーケティングidentityはcurated totalをqueryでき、許可範囲外の操作にはdenied結果が返る必要があります。raw queryが拒否されたとき、test identityからアクセス可能な新しい出力が書かれていないことも確認します。synthetic customer recordを使い、学習用exportから保護対象columnを除外します。semantic layerで何がqueryできるか、直接アクセス可能なS3 prefixはどこかを記録します。

AWS Quick SightはAWS Quickのbusiness intelligence機能です。以前の資料ではAmazon QuickSightという名称が使われています。dashboardではdatasetとviewerの権限を設定し、選択した共有方式とdata構成が対応するaccess controlを確認します。許可済みの経理viewerとマーケティングviewerで表示行を確認し、dashboardのsourceも同じdata境界に従うことを確かめます。import済みdatasetを使う場合は、source query性能と分けてrefreshの遅延を測ります。

受け入れ記録には、分析利用者が行うread操作を記載します。たとえば経理は1つのorder IDと日次gross totalを照合し、マーケティングはstore別の売上件数を確認します。dashboardのrefresh時刻をAthenaの実行時間と併記します。利用者が数値を承認済みの特定data snapshotと結び付けられます。

:::exam-lens lake内の役割に合うサービスを選ぶ
Glueはdataをcatalog化して変換し、Athenaは対応するdata sourceへSQLを実行します。分析workloadに合う場合はRedshiftを使います。Lake Formationは対応するcatalog data pathの権限を適用できます。data lakeの変更を完了とする前に、query料金とaccess結果の両方を比較します。
:::
