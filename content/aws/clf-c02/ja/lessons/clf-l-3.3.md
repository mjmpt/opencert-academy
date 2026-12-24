---
id: clf-l-3.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.3]
lang: ja
title: "AWS compute: EC2、container、Lambda、Auto Scaling、load balancer"
summary: "EC2 family、container と serverless の選び方、web capacity と target health の検証、Lambda timeout と batch workload の違いを解説します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ec2/latest/instancetypes/instance-types.html
    title: "Amazon EC2 instance types (AWS documentation)"
    checked: 2026-11-24
    expect: ["General purpose", "Compute optimized", "Memory optimized", "Storage optimized", "Accelerated computing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda? (AWS documentation)"
    checked: 2026-11-24
    expect: ["without provisioning or managing servers"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html
    title: "Configure Lambda Event Function timeout (AWS documentation)"
    checked: 2026-12-23
    expect: ["1,800 seconds (30 minutes)", "5,400 seconds (90 minutes)"]
  - url: https://aws.amazon.com/lambda/pricing/
    title: "AWS Lambda pricing (AWS documentation)"
    checked: 2026-12-23
    expect: ["Provisioned Concurrency Pricing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html
    title: "Process Amazon S3 event notifications with Lambda (AWS documentation)"
    checked: 2026-12-23
    expect: ["Amazon S3 invokes your function asynchronously"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS (AWS documentation)"
    checked: 2026-11-24
    expect: ["Fargate"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Auto Scaling group"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Application Load Balancer", "Network Load Balancer"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups (AWS documentation)"
    checked: 2026-12-23
    expect: ["fails open"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/autoscaling/describe-auto-scaling-groups.html
    title: "Inspect an Auto Scaling group (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--auto-scaling-group-names", "LifecycleState", "DesiredCapacity"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "Inspect Application Load Balancer target health (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--target-group-arn", "Target.ResponseCodeMismatch"]
  - url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/Welcome.html
    title: "What is AWS Elastic Beanstalk? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Elastic Beanstalk"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/autoscaling-load-balancer.html
    title: "Use Elastic Load Balancing with an Auto Scaling group (AWS documentation)"
    checked: 2026-12-24
    expect: ["automatically deregistered", "health checks"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/getting-started-elastic-load-balancing.html
    title: "Prepare to attach Elastic Load Balancing (AWS documentation)"
    checked: 2026-12-24
    expect: ["same AWS account, VPC, and Region", "takes care of registering"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief メディア基盤の compute modernize
メディア企業は、昼に traffic が 3 倍、夜にはほぼゼロになる web front end、毎晩 2 時間 CPU を使う動画 transcode、1 日数百回だけ起動する画像 resize script を移行します。各 workload に合う **EC2 family**、**Auto Scaling と Elastic Load Balancing**、**container/Fargate**、**AWS Lambda** を選び、夜間の server call と不要な idle compute を減らします。
:::

あるメディア企業が、古いサーバー上で 3 つのワークロードを運用しています。Web フロントエンドは毎日ランチタイムにトラフィックが 3 倍に増え、夜間にはほとんどゼロになります。夜間の動画トランスコードジョブは、約 2 時間にわたり高い CPU 性能を必要とします。編集者が画像をアップロードするたびにリサイズする小さなコードは、1 日に数百回実行されます。サーバーの更新時期が近づき、アーキテクトに次のチケットが割り当てられました。「各ワークロードに最適な AWS コンピューティングオプションを選び、Web フロントエンドはサーバー障害が起きても誰も呼び出されずに稼働し続けられるようにしてください。」

## Elastic Load Balancing、EC2 Auto Scaling、Lambda の連携

```oca-walkthrough
{
  "id": "clf-l-3-3-compute-flow",
  "mode": "flow",
  "platform": "AWS Elastic & Serverless Compute",
  "title": "Application Load Balancer、EC2 Auto Scaling、event-driven AWS Lambda を組み合わせる",
  "caption": "メディアサイトの構成例です。Application Load Balancer が web target を確認し、Auto Scaling group が capacity を保ち、S3 upload が Lambda Event Function を起動します。",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "alb",
      "role": "Layer 7 HTTP/HTTPS",
      "label": "Application Load Balancer"
    },
    {
      "id": "asg",
      "role": "最小 2 / 最大 10",
      "label": "EC2 Auto Scaling (Multi-AZ)"
    },
    {
      "id": "s3",
      "role": "event trigger",
      "label": "S3 Upload Bucket"
    },
    {
      "id": "lam",
      "role": "on-demand Event Function",
      "label": "AWS Lambda Resize"
    }
  ],
  "edges": [
    {
      "from": "alb",
      "to": "asg",
      "label": "登録済み target"
    },
    {
      "from": "asg",
      "to": "s3",
      "label": "編集者が画像を upload"
    },
    {
      "from": "s3",
      "to": "lam",
      "label": "event invocation"
    }
  ],
  "steps": [
    {
      "label": "1. healthy target 間で HTTP traffic を分散する (Elastic Load Balancing)",
      "note": "Application Load Balancer は host または path で HTTP request を route できます。通常は healthy target に送ります。有効な zone 全体で target group の全 target が health check に失敗すると、load balancer が fail open してその target に route する場合があります。",
      "activeNodes": [
        "alb"
      ],
      "states": {
        "alb": "health check 実行中"
      },
      "badge": "ELB は traffic を分散し、Auto Scaling は instance 数を変更"
    },
    {
      "label": "2. ランチ時に scale out し、障害 instance を置き換える (EC2 Auto Scaling)",
      "note": "group は template から 2 Availability Zone に instance を起動します。この例では最小 2、最大 10 で、CPU target 50% は別途設定します。group health check は unhealthy instance の置換を開始できます。",
      "activeNodes": [
        "alb",
        "asg"
      ],
      "activeEdge": "alb->asg",
      "states": {
        "asg": "instance 2 -> 8 -> 2"
      },
      "badge": "置換後の instance が healthy になることを確認"
    },
    {
      "label": "3. S3 upload 後に画像を resize する (AWS Lambda)",
      "note": "upload notification が設定済み on-demand Lambda Event Function を呼び出します。最大 timeout は 30 分です。この構成は request と compute の on-demand 課金で、画像処理は最大時間よりかなり短い想定です。",
      "activeNodes": [
        "s3",
        "lam"
      ],
      "activeEdge": "s3->lam",
      "states": {
        "lam": "request と実行時間に応じて課金"
      },
      "badge": "2 時間の transcode は別の batch job で処理"
    }
  ]
}
```

## 適切な EC2 instance family を選ぶ

### 基本概念

### Amazon EC2

**Amazon Elastic Compute Cloud (Amazon EC2)** は、**インスタンス**と呼ばれる仮想サーバーを提供します。オペレーティングシステムを含む **Amazon Machine Image (AMI)**、CPU とメモリを決める **インスタンスタイプ**、ストレージ、ネットワーク、およびセキュリティグループを選択します。OS とその上のすべての要素は顧客が管理します。EC2 は、完全な制御、特定の OS、またはサーバー環境を前提とするソフトウェアが必要なワークロードに適しています。

### インスタンスファミリー

インスタンスタイプは、得意とする処理に応じてファミリーに分類されています。

| ファミリー | 強み | 主なワークロード |
|---|---|---|
| **汎用（General purpose）** | CPU、メモリ、ネットワークのバランス | Web サーバー、小規模データベース、開発環境 |
| **コンピューティング最適化（Compute optimized）** | 高い CPU 性能 | バッチ処理、動画エンコード、ゲームサーバー、科学モデリング |
| **メモリ最適化（Memory optimized）** | メモリ上に保持するデータセット向けの大容量メモリ | インメモリデータベース、リアルタイムビッグデータ分析 |
| **ストレージ最適化（Storage optimized）** | 高速で高いローカルディスク I/O | データウェアハウス、ログ処理、大規模トランザクションデータベース |
| **高速コンピューティング（Accelerated computing）** | GPU やその他のハードウェアアクセラレーター | 機械学習、グラフィックスレンダリング、動画処理 |

トランスコードジョブにはコンピューティング最適化インスタンスが適しています。Web フロントエンドには汎用インスタンスが適しています。

### コンテナ

コンテナはアプリケーションと必要なライブラリをまとめてパッケージ化し、どの環境でも同じように動作させます。AWS は次のサービスを提供しています。

- **Amazon Elastic Container Service (Amazon ECS)**: AWS 独自のコンテナオーケストレーションサービスです。
- **Amazon Elastic Kubernetes Service (Amazon EKS)**: マネージド Kubernetes です。すでに Kubernetes を使用しているチームや、そのエコシステムを活用したいチームに向いています。
- **AWS Fargate**: ECS および EKS 上のコンテナ向けサーバーレスコンピューティングエンジンです。各タスクの CPU とメモリを定義するだけで、基盤となる EC2 インスタンスを管理する必要はありません。
- **Amazon Elastic Container Registry (Amazon ECR)**: コンテナイメージを保存します。

ECS や EKS では、自分で管理する EC2 インスタンス上でコンテナを実行することも、AWS がサーバーを管理する Fargate 上で実行することもできます。

## Containers、serverless、managed platform の選択肢

**AWS Lambda** は、サーバーのプロビジョニングや管理を行わずにコードを実行します。S3 へのファイルアップロード、API 呼び出し、スケジュールなどのイベントが発生すると関数が起動します。Lambda は複数のコピーを並列実行してスケールし、リクエスト数と使用したコンピューティング時間に対して課金されます。通常の on-demand Lambda invocation は最大 30 分です。Lambda Managed Instances では非同期 invocation と対象 event source mapping が最大 90 分となる documented exception がありますが、Amazon MQ と Amazon DocumentDB mapping は対象外で、synchronous caller は先に待機を終了することがあります。2 時間の job はこの上限を超えるため、AWS Batch などの batch workload に分けます。画像リサイズのコードは典型的な Lambda のユースケースです。1 日に数百回実行されます。この on-demand 構成では request と compute duration に応じて課金され、S3 など他 resource にも料金が発生する場合があります。

### コンピューティングオプションの比較

| オプション | 顧客の管理範囲 | スケーリング | 適した用途 |
|---|---|---|---|
| **EC2** | OS、パッチ、ランタイム、アプリ | Auto Scaling グループ | 完全な制御、常時稼働サーバー |
| **EC2 上の ECS または EKS** | インスタンスとコンテナ | クラスターおよびサービスのスケーリング | ホストの制御を伴うコンテナ運用 |
| **Fargate** | コンテナのみ | タスク単位 | サーバー管理不要のコンテナ運用 |
| **Lambda** | コードのみ | リクエスト単位で自動 | 短時間のイベント駆動タスク |

### Amazon EC2 Auto Scaling

**Auto Scaling グループ**は、指定した台数の正常なインスタンスを稼働させ続けます。最小キャパシティ、最大キャパシティ、希望するキャパシティを設定します。インスタンスがヘルスチェックに失敗すると、グループが自動的に交換します。**スケーリングポリシー**は、たとえば平均 CPU 使用率を 50 パーセント付近に保つようにインスタンスを追加または削除します。**起動テンプレート（launch template）**は、どの AMI、インスタンスタイプ、セキュリティグループを使うかをグループに指示します。

### Elastic Load Balancing

**Elastic Load Balancing (ELB)** は、複数のアベイラビリティゾーン（AZ）にある正常なターゲットに受信トラフィックを分散します。

| ロードバランサー | レイヤー | 用途 |
|---|---|---|
| **Application Load Balancer** | HTTP および HTTPS（レイヤー 7） | Web アプリ。パスやホスト名によるルーティング |
| **Network Load Balancer** | TCP および UDP（レイヤー 4） | 超高性能、静的 IP、非 HTTP プロトコル |
| **Gateway Load Balancer** | アプライアンス向けネットワークトラフィック | サードパーティ製ファイアウォールや検査ツール |

Auto Scaling と ELB はペアで機能します。グループがインスタンスを追加・交換し、ロードバランサーは正常なインスタンスのみにトラフィックを送ります。

### よりシンプルなプラットフォーム選択肢

- **AWS Elastic Beanstalk**: アプリケーションコードをアップロードすると、インスタンス、ロードバランサー、Auto Scaling を自動的にプロビジョニングおよび管理します。基盤となるリソースを確認・変更することもできます。
- **Amazon Lightsail**: 固定月額バンドルのシンプルな仮想サーバーで、小規模な Web サイトや単純なアプリに適しています。
- **AWS Batch**: あらゆる規模のバッチコンピューティングジョブを実行し、コンピューティングリソースを自動で管理します。

## web capacity と target health を別々に確認する

既存 sandbox の Auto Scaling group `web-asg` を、確認済み training account と `eu-west-1` で読み取ります。最初の command は capacity、instance lifecycle、target group を示し、2 つ目は target health と reason code を返します。承認された sandbox を調べる場合だけ group name と target group ARN を置き換えます。

```bash
aws autoscaling describe-auto-scaling-groups \
  --region eu-west-1 --auto-scaling-group-names web-asg \
  --query 'AutoScalingGroups[0].{Desired:DesiredCapacity,Min:MinSize,Max:MaxSize,Instances:Instances[].{Id:InstanceId,Lifecycle:LifecycleState},TargetGroups:TargetGroupARNs}' \
  --output json

aws elbv2 describe-target-health \
  --region eu-west-1 \
  --target-group-arn arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef \
  --query 'TargetHealthDescriptions[].{Id:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

ticket の想定は desired 2、minimum 2、maximum 10 です。読み取りで 2 台が `InService`、target health で 1 台が `healthy`、もう 1 台が `unhealthy` と `Target.ResponseCodeMismatch` なら release は不合格です。health check path と application HTTP response を調べてから承認します。最初の query が空なら unrelated group を探す前に account、Region、name を確認します。全 target が health check に失敗した場合、load balancer は fail open する可能性があります。別途 application request で利用者視点を検証します。

Elastic Load Balancing health check を有効にすると、Auto Scaling は既定 EC2 health check に加えて load balancer health も利用できます。この sandbox の 600 秒 grace period は application 初期化の猶予で、観測した起動時間に基づいて決める値です。初回 health check に通る前から traffic を送る設定ではありません。walkthrough の CPU target は独立した target-tracking policy が必要です。

## 画像 workload の function timeout を設定する

[AWS Lambda timeout guide](https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html) によると、通常の on-demand Event Function invocation の上限は 1,800 秒です。設定値と最大値を混同せず、典型 file と受け入れる最大 input を試して timeout を決めます。遅い S3 read や大きな画像の余裕を取り、deployment 後に duration と error metric を確認します。同期 caller により短い response timeout が設定される場合があります。function の timeout 延長は upstream connection の待機時間を延ばしません。S3 notification は非同期なので uploader は resize の完了を待つ必要がありません。

AWS Lambda Managed Instances は asynchronous invocation と対象 event source mapping で最大 90 分を許容する documented exception があります。Amazon MQ と Amazon DocumentDB mapping は対象外で、synchronous invocation は 30 分上限です。2 時間の transcode はいずれの上限も超えるため、durable input と別 scheduling を使える managed batch job に分けます。image consumer と夜間 transcode を分離し、長い batch が画像処理や web scaling signal を妨げないようにします。

この例の function は通常の on-demand compute で、request 数と compute duration が課金されます。Provisioned Concurrency は有効中に別料金が発生し、S3 など関連 resource も使用頻度に関わらず費用がかかる場合があります。旧 media server と比較する際は pipeline 全体の費用を含めます。resize output を別 bucket に書きます。同一 bucket へ書き戻し、notification filter に一致すると再度 function が呼ばれることがあります。[S3 notification guide](https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html) の通り、output と input prefix を分けるか、input prefix filter を設定します。

## compute の選択を小さな受け入れ確認で検証する

Application Load Balancer は request の入口、Auto Scaling group は EC2 capacity の管理役です。group は 2 AZ に instance を起動し、health failure 後に交換し、minimum/maximum 内で capacity を変えます。ALB 自身は EC2 を作らず、Auto Scaling group は host/path routing を行いません。launch template は instance 設定、target group は listener の送信先を定義します。

変更前に target group と Auto Scaling group の account、VPC、Region が一致するか確認します。listener が target group を指し、instance security group が load balancer から listener と health check port を許可することも確かめます。EC2 status が healthy でも application target が healthy とは限りません。instance が `InService` になった後に登録状態と health を保存し、unhealthy の場合は network access を広げる前に起動処理と health check path を調べます。600 秒はこの例の grace value であり、万能値ではありません。

desired 2 は初期 capacity で、CPU scaling policy が自動で作成される意味ではありません。minimum は baseline 未満への scale-in を防ぎ、maximum は上限を定めます。昼の需要に対応するには適切な signal と cooldown を持つ policy を別途設定・試験します。policy がなければ max 10 でも 8 台へ増えません。request 増加時は instance 数と healthy target 数を確認し、夜はすべての serving capacity が消えないことを確認します。healthy-host alarm は serving target 喪失を示し、application request test は利用者が処理を完了できるかを示します。

2 時間の動画処理は開始・完了 record を持つ batch workload です。普通の on-demand Lambda invocation は最大 1,800 秒、つまり 30 分です。Managed Instances の非同期 invocation 等は最大 5,400 秒、90 分までの例外がありますが、それでも 2 時間より短く、対象外 mapping もあります。scheduled CPU-heavy job は AWS Batch が適切です。container task は package 化された application に便利ですが、長時間処理を自動的に serverless function にするものではありません。

一日に散発する数百件の画像 upload は、常時 polling EC2 server ではなく S3 event から Lambda を起動できます。input と resize output を分け、再試行で重複が混乱しないよう idempotent output key と retry/failure handling を設計します。既存構成を承認する前に read-only `describe` command で desired/min/max、target group、instance state、target reason、function timeout/memory を確認し、duration/error metric と比較します。green config check だけで upload 成功とは言えません。無害な test image 1 件で output が一度だけ作られることを確認します。2 時間 transcode evidence は画像 event test と分けて記録します。


:::predict 確認前に予測する: Amazon ECS の containerized microservice を実行したい一方で、基盤 EC2 host の provision、patch、right-size を避けたいチームにはどの compute engine を組み合わせますか。
**AWS Fargate** です。Fargate は Amazon ECS/EKS の container 向け serverless compute engine で、task の CPU と memory を指定すれば AWS が host infrastructure を管理します。
:::

:::warning compute 試験で混同しやすい点
- 2 時間 transcode を 1 回の Event Function invocation に詰め込まず、batch job または再開可能な短い処理へ分けます。
- Auto Scaling は instance 数を増減・置換し、Elastic Load Balancing は healthy instance 間で traffic を分散します。
- ECS/EKS が container orchestration を行い、Fargate は EC2 host なしで container を実行する compute engine です。
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.3) の確認点
- EC2 の 5 family は General purpose、Compute optimized、Memory optimized、Storage optimized、Accelerated computing (GPU) です。
- ECS は container orchestration、EKS は managed Kubernetes、Fargate は serverless container compute、ECR は image registry、Lambda は event-driven function です。
- Application Load Balancer は L7 HTTP/HTTPS、Network Load Balancer は L4 TCP/UDP と static IP、Gateway Load Balancer は third-party inspection appliance 向けです。Elastic Beanstalk、Lightsail、AWS Batch の役割も区別します。
:::
