---
id: saa-l-3.5
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: ja
title: "データ取り込みとストリーミング: Kinesis、Firehose、MSK"
summary: "取り込み方式を選び、レコード数とbyte数の両方でstream容量を見積もり、一部だけ成功したproducer batchを処理します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams?"
    checked: 2026-12-23
    expect: ["data streams", "shard"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/service-sizes-and-limits.html
    title: "Amazon Kinesis Data Streams quotas and limits"
    checked: 2026-12-23
    expect: ["1,000 records/sec", "10 mib"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html
    title: "Develop Kinesis Data Streams producers"
    checked: 2026-12-23
    expect: ["failedrecordcount", "partition key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html
    title: "AWS CLI reference: kinesis put-records"
    checked: 2026-12-23
    expect: ["raw-in-base64-out", "partitionkey"]
  - url: https://docs.aws.amazon.com/firehose/latest/dev/what-is-this-service.html
    title: "What is Amazon Data Firehose?"
    checked: 2026-12-23
    expect: ["apache iceberg", "deliver"]
  - url: https://docs.aws.amazon.com/msk/latest/developerguide/what-is-msk.html
    title: "What is Amazon MSK?"
    checked: 2026-12-23
    expect: ["apache kafka", "msk serverless"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 毎分の開始時にメーター値がデータベースへ集中する
200万台のメーターが毎分測定値を送信します。企業は数秒以内にアラートを出し、後日の分析用にデータを永続保存する必要があります。現在は要求ごとにリレーショナルデータベースへ接続しています。多数の機器が同時に報告すると処理workerが遅くなります。チケットでは、アラートと保存のconsumerを独立させること、欠損した処理を再実行できること、レコード数とデータ量の両方を処理できる容量が求められています。
:::

## イベントを誰がいつ読むかを選ぶ

日次exportを受け取れるbatch処理なら、ファイル全体を処理できます。streaming処理では、イベント到着中に対応します。チームにはアラート期限と保存先の別々の目標を設定します。アラートconsumerは数秒以内に各測定値を見る必要があります。アナリストがbufferingを待てるなら、S3配信jobは複数イベントをまとめて大きなobjectにできます。機器ID、イベントID、機器が記録した時刻を保存し、consumerが重複や遅延イベントを判別できるようにします。

| 要件 | サービスまたは方式 | 確認事項 |
|---|---|---|
| 複数consumerが独立して再生しcheckpointを持つ | Kinesis Data StreamsまたはAmazon MSK | 設定したretention期間内に各consumerが再開できる |
| 既存producerとconsumerがKafka APIを使う | Amazon MSK | message key、topicとpartition計画、consumer group動作、client互換性 |
| stream dataをbufferしてS3へ配信する | Amazon Data Firehose | 配信時刻、format変換結果、失敗した配信記録 |
| 測定値を閾値と結合し、rolling windowを計算する | Managed Service for Apache Flinkなどのstream処理consumer | 遅延・重複測定値に対する出力とwindowのlateness規則 |
| 多数のworkerへ1件ずつ作業を割り当てる | Amazon SQS | acknowledgementと重複に耐える処理 |

Kinesis Data Streamsはデータをretention期間内に保持し、独立したconsumerが読み取れるようにします。consumer間でread throughputを共有するか、専用throughputと料金を伴うenhanced fan-outを使うか確認します。Amazon MSKは既存アプリケーション向けにKafka protocolとecosystemを維持します。consumer groupのoffsetは再生方式の一部です。Amazon Data Firehoseは対応destinationへの配信を管理し、対応するデータの変換やformat変換も行えます。独立した再生が必要なアプリケーションconsumer向けにはstreamまたは別の信頼できるsourceを保持します。Firehoseのdelivery bufferingはstreamを直接読む低遅延consumerとは異なる時間特性です。

## throughputの両方の上限を見積もり、分布を確認する

200万レコード/分は、均等に到着すると約33,333レコード/秒です。1レコードが500 byteなら、約16.7 million byte/秒です。provisioned modeでは、1 shardあたり最大1,000 records/secondまたは1 MB/secondの書き込みに対応します。record上限からは最低34 shardが必要です。decimal単位でbyte rateだけを計算した約17 shardでは足りません。これはpeak、retry、partition keyの偏りに備える前の下限です。毎分の開始時に平均の2倍のrateが届き、データ量も比例すると、record上限だけで見積もる数は67 shardに増えます。

機器IDを基にしたpartition keyなら、多くの異なるkey値を利用できます。実際の通信分布を確認します。特定の機器が異常に頻繁に送信すれば、1つのshardへ過剰な負荷が集中する場合があります。関連イベントを同じ処理へ割り当てる必要がある場合は同じ識別子を使い、consumerが順序の入れ替わりを見つけられるようevent timestampまたは機器ごとのsequence値を保持します。AWSは個々のKinesis data payloadについて最大10 MiBを記載し、大きなrecordの対応をburst capacityとして説明しています。大きなサンプルを扱う方式は、実際の継続書き込み上限とrecordサイズ分布に基づいて決めます。on-demand capacityでは容量管理方式が変わりますが、quota、hot key、想定成長は引き続き考慮します。

容量を測るときは平均rateと最大の短時間peakを記録します。平均33,333件/秒を収集していても、機器の時計が同じ時刻を指せば大きなbatchが一度に届きます。機器側で許容されるなら送信時刻をずらし、peakがどう変わるか比べます。backlogを処理するconsumer用に余裕を残します。write pathの容量増加で遅いアラート処理を見落とさないよう、throttlingと未処理データの最古時刻を別々に記録します。

## 学習用データでvendorのbatch例を実行する

[AWS CLI Kinesis PutRecords例](https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html#examples)では、異なるpartition keyのrecordを1回の呼び出しで送ります。この例は、学習者がサンドボックスに作成済みのstreamと、破棄可能な2件のメーターイベントを使います。例示のstream名とリージョンを置き換えます。raw input設定により、JSON container内の各recordを文字列としてCLIへ渡し、binary dataとして送信します。

```bash
aws kinesis put-records --region eu-west-1 --stream-name meter-training \
  --cli-binary-format raw-in-base64-out \
  --records '[{"Data":"{\"eventId\":\"E-001\",\"kwh\":1.82}","PartitionKey":"meter-4417"},{"Data":"{\"eventId\":\"E-002\",\"kwh\":2.04}","PartitionKey":"meter-7025"}]'
```

[AWS producerガイド](https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html)には、一部が成功し一部が失敗するbatchの例があります。以下のシミュレーション出力も同じ応答形式です。最初の要素は成功し、2番目はshard throughput errorを返しました。応答の順序から各結果を元の入力に対応付けられます。

```json
{
  "FailedRecordCount": 1,
  "Records": [
    {"SequenceNumber": "21269319989900637946712965403778482371", "ShardId": "shardId-000000000001"},
    {"ErrorCode": "ProvisionedThroughputExceededException", "ErrorMessage": "Write capacity exceeded"}
  ]
}
```

適切なbackoffの後、失敗した要素をevent IDを維持して再試行します。batch全体を再送すると、すでに受理されたrecordが重複する場合があります。応答全体を受け取れなかった場合は結果が不明なことがあるため、consumer側でevent IDを使って重複に耐える処理をします。後から成功したrecordが、先に送ったrecordのretryより早くstreamへ届く可能性があります。順序を許容できない要件には適切な順序管理を設計します。

```oca-lab
{
  "id": "saa-l-3-5-batch-retry",
  "type": "branch",
  "title": "一部成功したKinesis batchを処理する",
  "prompt": "AWS CLIの例ではsequence numberが1つ返り、もう1件はthroughput errorでした。次に何を送り、consumerは重複をどう扱いますか。",
  "trademark": "Amazon Kinesis and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "start": "response",
  "nodes": {
    "response": {
      "prompt": "E-001は成功し、E-002はthroughput errorでした。次に何を送りますか。",
      "choices": [
        {"label":"backoff後、同じevent IDのE-002をretryする","verdict":"best","explain":"応答から失敗した要素を特定できます。再試行でもevent IDを維持します。","next":"duplicate"},
        {"label":"両方のeventをすぐ再送する","verdict":"avoid","explain":"受理済みeventが再配信されるうえ、すぐのretryで負荷が増えることがあります。","next":"response"}
      ]
    },
    "duplicate": {
      "prompt": "通信中断後、consumerがE-002を2回受信しました。処理結果をどう適用しますか。",
      "choices": [
        {"label":"永続処理記録とE-002を照合する","verdict":"best","explain":"安定したevent IDがあれば、再度の結果を書き込む前に重複配信を検出できます。"},
        {"label":"2回目も別のメーター測定として扱う","verdict":"avoid","explain":"元eventのretryによる重複配信かもしれません。適用前にevent IDを確認します。","next":"duplicate"}
      ]
    }
  }
}
```

## peak時に両方のconsumer経路を観測する

producerでthrottleされたrecord、各アラートconsumerでのデータ経過時間、保存待ちデータの最古時刻を記録します。producer処理の成功は、両方のdestinationでrecordが処理されたことを保証しません。既知のIDを含む試験時間帯のデータをpipelineに流します。期待する範囲外測定値のアラート結果と、保存先にあるID数を照合します。保存済みconsumer positionから一部を再生するときは、アラートが重複しないようにします。予定したevent-time windowより遅れた測定値も送り、合意したpolicyどおりに扱われるか確認します。

権限は必要なproducer操作とconsumer操作に絞ります。上流処理が成功した後でdestinationがrecordを拒否する可能性がある場合は、永続的なevent状態または下流照合を設けます。retentionと復旧目標を定め、利用可能な再生期間内に追いつけるようにします。アラートまでの時間、保存object到着までの時間、再生結果を分けて記録します。

範囲内の測定値、アラート閾値を超えた値、重複eventを含む学習用データを使います。閾値試験で1件のアラートが出て、保存先に異なるevent IDが2つあれば、期待した測定値に対応することを確かめます。意図的に遅らせた入力でも繰り返します。過去に計算したwindowを更新するのか、遅延record用の別処理へ送るのかを記録します。

:::exam-lens replay、配信、容量を別々に確認する
consumerがcheckpointと再生を必要とするなら、データを保持するstreamを使います。対応destinationへの配信を自動化する仕事にはFirehoseを選びます。provisioned streamはrecords per secondとbytes per secondの両方から容量を見積もり、偏りとpeak rateも確認します。batch書き込みでは各recordの結果を調べます。
:::
