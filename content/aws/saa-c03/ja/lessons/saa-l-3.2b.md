---
id: saa-l-3.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: ja
title: "Batch、big data、event-driven compute: Lambda、AWS Batch、EMR、Fargate"
summary: "event処理、batch schedule、分散分析に合うAWS compute方式を選び、期限とthroughputを測ります。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-managed-instances-best-practices.html
    title: "Best practices for Lambda Managed Instances"
    checked: 2026-12-23
    expect: ["90 minutes", "synchronous invocations"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
    title: "Configuring Lambda function memory"
    checked: 2026-12-23
    expect: ["10,240", "128 mb"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html
    title: "Lambda examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-function-configuration", "get-function-concurrency"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/what-is-batch.html
    title: "What is AWS Batch?"
    checked: 2026-12-23
    expect: ["batch", "fully managed"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/compute_environments.html
    title: "Compute environments for AWS Batch"
    checked: 2026-12-23
    expect: ["job queues", "compute environments"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html
    title: "AWS Batch job timeouts"
    checked: 2026-12-23
    expect: ["timeout", "fargate"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task definition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 3つのmedia workloadが同じ公開期限を共有する
media会社は一日中clipを受信し、毎朝quality reportを公開します。各clipには軽いmetadata確認が必要です。完全なtranscodingは入力ごとに1時間を超えることがあり、公開前に完了しなければなりません。report teamは数日分のevent recordをSparkで集計します。チームはinfrastructure作業を減らしつつ、失敗fileを報告し、納期を守れるcapacity前提を再現可能にしたいと考えています。
:::

## computeを選ぶ前にjobの形を測る

| 要件 | compute方式 | 主なcapacity検討事項 |
|---|---|---|
| event到着時にupload metadataを個別検査 | AWS Lambda Event Functions | invocation時間、memory、concurrency、event source動作 |
| retryとqueue policy付きで関連container jobを多数schedule | AWS Batch | queue順序、compute environment capacity、jobごとのvCPUとmemory、期限 |
| 単独の長時間container taskを実行 | AWS Fargate上のAmazon ECS | task CPU、memory、起動時間、application状態、外部schedulerの要否 |
| 既存の分散Spark集計を実行 | Amazon EMR Serverless | worker、並列task、data配置、起動とspill費用 |

metadata確認にはworkloadに合うevent sourceを使う小さなLambda functionを選びます。consumerが前回結果を識別できるようinput object keyとversionを識別子として記録します。fileが壊れていればjob statusで特定できるようにします。uploadが一度に増えるとevent backlogが生じることがあります。非同期処理では、処理metricとして成功ackされたupload数を見るのではなく、queueまたはevent pathの経過時間とerrorを監視します。

on-demand Lambda Event Functionはinvocationあたり最大30分です。Lambda Managed Instancesはsynchronous callで最大30分、対象となるasynchronousおよびevent source mapping callで最大90分です。Managed Instances guideはAmazon MQとAmazon DocumentDB event source mappingの例外を記載しています。synchronous caller側の待機上限が短い場合があり、function timeoutだけでrequest全体のtimeoutは決まりません。中断なしで100分かかるtranscodingにはcontainer方式を選びます。90分未満の対象jobでは、Managed Instancesの費用と運用方式をtask時間、runtime、event処理要件に照らして比較します。

## memoryを調整する前にdeploy済みversionを確認する

[AWS CLI get-function-configuration例](https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html)ではfunction名の後にversion番号を付けてpublished versionを調べます。以下の読み取り専用例はmedia metadata functionに合わせ、runtime、memory、timeoutだけを表示します。設定済みsandbox profileを使い、published training function versionとRegionを置き換えます。このprojectionはfunctionのenvironment settingを出力しません。

```bash
aws lambda get-function-configuration --region eu-west-1 \
  --function-name 'clip-metadata-training:2' \
  --query '{Version:Version,Runtime:Runtime,MemoryMB:MemorySize,TimeoutSeconds:Timeout}' \
  --output json
```

candidate設定を新しいpublished versionに入れても、production event sourceが古いversionを呼ぶ、またはaliasを指す場合があります。演習ではevent source targetと実行されたversionを記録します。設定timeoutは上限値です。memory調整の影響を評価するときは実行時間を使います。

on-demand Lambdaではmemoryに比例してCPUが割り当てられます。同じ入力setのtraining runが512 MBで1.2秒、1,024 MBで0.5秒なら、単純なmemory-duration単位では前者が約0.6 GB-second、後者が約0.5 GB-secondです。実料金には別の要因が含まれることがあります。代表fileでconfigured memoryとbilled durationを比較します。最大入力と遅いdependencyのerror caseも試します。downstream API待ちのworkloadは、CPU-bound変換ほどmemory調整による短縮が得られない場合があります。

concurrencyから初期値を計算します。functionに毎秒200 requestが届き、平均実行時間が0.5秒なら、前提上は継続負荷に約100 concurrent executionが必要です。変動分のheadroomを加え、downstream metadata storeも負荷に耐えられるか確認します。reserved concurrencyが80なら、invocationやqueue設定によって一部処理がthrottleまたはbufferされます。concurrencyに加えてqueue ageと完了rateも測定します。

## batch queueと完了証跡を定義する

AWS Batchはjobをscheduleします。job definitionにはcontainer imageとresourceなどの要件を記述します。job queueは送信されたjobを関連compute environmentへ渡します。job type、運用予算、instance option制御の要件に合わせEC2またはFargateなど対応capacityを選びます。公開jobと優先度の低い再処理でschedule優先度が違えばqueueを分けます。最大capacityを確認し、細かくresource指定されたjobも実行できるようにします。

capacity待ちと処理時間を分けて測ります。compute functionが正常でも、起動やqueue待ちがwindowの大半を使えばjobは期限を逃します。最後のuploadが03:00、公開時刻が06:00だとします。15分待ち、100分処理、20分検証で合計135分となり、復旧の余裕は45分です。全体を再実行すると期限を逃すかもしれません。encoderが対応するなら復元checkpointを保存するか処理をpartition分割します。retry後に部分的または重複したassetを公開しないようにします。

encoder 1つに4 vCPUが必要で、queue上で12台を同時実行するなら、それらのjobに48 vCPU以上を利用可能にします。この見積もりは選択workerがjobごとのmemory要件を満たし、output storageが並行writeを受けられることも前提です。queue中と実行中のencoder数、最古jobの待ち時間を監視します。capacity不足と単一の遅い大型inputを見分けられます。

documented behaviorに沿ってjob timeoutとretryを設定します。[AWS Batch timeout guide](https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html)は、policyに従ってretryできる失敗attemptと、timeout超過でAWS Batchが終了させretryされないjobを区別しています。Fargate上のjobが14日を超えて動くことを前提にしないでください。media jobはそれより短くても、cancel、retry、中間outputのcleanupを明確に測ります。

## computeの準備状態と分けてSpark結果を検証する

EMR Serverlessは、運用対象clusterなしでSparkやHiveなど対応frameworkのruntimeを提供します。quality reportではSpark applicationをS3 input、execution permission、output formatに対応付けます。数日分だけ読むjobなら入力を日付partitionにすると処理量を抑えられます。performanceはdata layoutやskewにも左右されます。job statusが成功ならqueryが正常終了したことは分かりますが、row countと小さな制御済みdata setの参照集計で結果も確認します。

metadata checkのduration分布、Batch jobの最長時間と最古job、Spark outputと完了時刻を記録します。入力遅延とcapacity圧迫を含む演習を1回行います。公開期限を満たせるか、合意したcutoffを適用するか確認します。各workloadで実測された制約要因にcompute optionを照らして話し合います。

:::exam-lens 実行時間、package、scheduleを要件に合わせる
Lambdaはinvocationとcaller上限に収まるevent-driven処理に適します。Fargateはcontainer computeを提供し、Batchはjob schedulingとqueueを加えます。EMR Serverlessは対応する分散分析frameworkに向きます。queue待ち、起動、処理、検証時間から期限を確認します。
:::
