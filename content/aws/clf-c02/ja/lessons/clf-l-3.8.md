---
id: clf-l-3.8
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.8]
lang: ja
title: "AWS integration と developer tools: SQS、SNS、EventBridge"
summary: "queue、pub/sub、event routing、distributed tracing と queue health の安全な読み取りを使い分けます。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon workspaces secure browser", "aws codebuild, aws codepipeline, and aws x-ray", "Amazon Simple Queue Service", "Amazon Simple Notification Service", "Amazon EventBridge"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline (AWS documentation)"
    checked: 2026-12-24
    expect: ["Maintenance mode", "security issues only", "OpenTelemetry"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon Simple Queue Service? (AWS documentation)"
    checked: 2026-12-24
    expect: ["queue"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS? (AWS documentation)"
    checked: 2026-12-24
    expect: ["publish"]
  - url: https://docs.aws.amazon.com/connect/latest/adminguide/what-is-amazon-connect.html
    title: "What is Amazon Connect? (AWS documentation)"
    checked: 2026-12-24
    expect: ["contact center"]
  - url: https://docs.aws.amazon.com/ses/latest/dg/Welcome.html
    title: "What is Amazon SES? (AWS documentation)"
    checked: 2026-12-24
    expect: ["email"]
  - url: https://docs.aws.amazon.com/workspaces/latest/adminguide/amazon-workspaces.html
    title: "What is WorkSpaces? (AWS documentation)"
    checked: 2026-12-24
    expect: ["virtual"]
  - url: https://docs.aws.amazon.com/amplify/latest/userguide/welcome.html
    title: "What is AWS Amplify Hosting? (AWS documentation)"
    checked: 2026-12-24
    expect: ["builds, hosts, and scales your web app"]
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT? (AWS documentation)"
    checked: 2026-12-24
    expect: ["devices"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-resources-required-process-messages.html
    title: "Resources required to process Amazon SQS messages (AWS documentation)"
    checked: 2026-12-24
    expect: ["ApproximateNumberOfMessagesVisible", "approximate"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge? (AWS documentation)"
    checked: 2026-12-24
    expect: ["event bus", "events"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Amazon SQS FIFO send deduplication (AWS documentation)"
    checked: 2026-12-24
    expect: ["5-minute deduplication interval"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout (AWS documentation)"
    checked: 2026-12-24
    expect: ["message becomes visible again"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_GetQueueAttributes.html
    title: "Amazon SQS GetQueueAttributes (AWS documentation)"
    checked: 2026-12-24
    expect: ["at least 1 minute after the producers stop sending messages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief EC サイトの sprint 対応
EC サイト team は checkout 処理を分離し、order event を複数 consumer に届け、外部 SaaS の payment failure を AWS に連携します。communication pattern に応じて SQS、SNS、EventBridge を選びます。
:::

ある E コマース企業の注文サービスは、倉庫システムが遅くなるたびにクラッシュしてしまいます。各注文が顧客への確認を返す前に倉庫からの応答を待っているためです。カスタマーサービス部門は古い電話システムの代わりにクラウドコールセンターを求めています。マーケティング部門は注文確認メールを大規模に送信する必要があります。海外の業務委託メンバーには、ノート PC を郵送することなく社内ツール入りの Windows デスクトップを提供したいと考えています。開発者は自動ビルドと、チェックアウト処理のどこが遅いのかを特定する手段を求めています。プラットフォームチームは 1 回のスプリント計画会議でこれら 5 つの要望を受け取りました。

## SQS、SNS、EventBridge で分散 application を疎結合にする

```oca-walkthrough
{
  "id": "clf-l-3-8-decoupling-flow",
  "mode": "flow",
  "platform": "AWS Application Integration (SQS & SNS)",
  "title": "Amazon SQS で checkout order を疎結合にし、Amazon SNS で出荷通知を複数配信する",
  "caption": "Amazon SQS が order message を一時保持するため warehouse の処理が遅くても checkout は継続できます。Amazon SNS は 1 件の出荷 event を複数 subscriber に同時配信します。",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "ord",
      "role": "Producer",
      "label": "Checkout Order API"
    },
    {
      "id": "sqs",
      "role": "Pull Queue",
      "label": "Amazon SQS"
    },
    {
      "id": "wh",
      "role": "Consumer",
      "label": "Warehouse Worker"
    },
    {
      "id": "sns",
      "role": "Pub/Sub Fan-Out",
      "label": "Amazon SNS Topic"
    },
    {
      "id": "sub",
      "role": "Subscribers",
      "label": "Customer SES + Analytics"
    }
  ],
  "edges": [
    {
      "from": "ord",
      "to": "sqs",
      "label": "send-message"
    },
    {
      "from": "sqs",
      "to": "wh",
      "label": "poll at own pace"
    },
    {
      "from": "wh",
      "to": "sns",
      "label": "publish shipped"
    },
    {
      "from": "sns",
      "to": "sub",
      "label": "push fan-out"
    }
  ],
  "steps": [
    {
      "label": "1. order を非同期に一時保持する (Amazon SQS)",
      "note": "決済処理は各注文を Amazon SQS に入れて受付を通知します。FIFO はグループ内の順序を維持し、送信時の重複を抑えます。注文の処理は再実行しても結果が変わらないように設計します。",
      "activeNodes": [
        "ord",
        "sqs"
      ],
      "activeEdge": "ord->sqs",
      "states": {
        "sqs": "注文はキューで処理待ち"
      },
      "badge": "倉庫側の処理が止まっても、注文は SQS に残り、決済処理を継続できる"
    },
    {
      "label": "2. 無理のない速度で取り出して処理する (warehouse worker)",
      "note": "warehouse worker は SQS を polling し、自分たちの処理能力に合わせて order を処理し、完了した message を削除します。flash-sale peak でも queue が吸収します。",
      "activeNodes": [
        "sqs",
        "wh"
      ],
      "activeEdge": "sqs->wh",
      "states": {
        "wh": "メッセージを取得し処理後に削除"
      },
      "badge": "SQS は受信側が取り出すキュー、SNS は購読先に配信するサービス"
    },
    {
      "label": "3. 出荷 event を複数 consumer に配信する (Amazon SNS)",
      "note": "出荷時に warehouse は Amazon SNS topic へ 1 回 publish します。SNS は warehouse code を変えず Amazon SES email flow と analytics queue に同時配信します。",
      "activeNodes": [
        "wh",
        "sns",
        "sub"
      ],
      "activeEdge": "sns->sub",
      "states": {
        "sns": "1 回の発行で複数の購読先に配信"
      },
      "badge": "AWS や SaaS の構造化イベントをルールで振り分ける場合は Amazon EventBridge を使う"
    }
  ]
}
```

### SQS、SNS、EventBridge で分散 application を疎結合にする

### アプリケーション統合

疎結合（デカップリング）とは、コンポーネント同士が直接呼び出し合うのではなく、バッファーやブローカーを介してやり取りする設計を指します。ある部分が遅延または障害を起こしても、他の部分は稼働を続けられます。

| サービス | パターン | 仕組み | 例 |
|---|---|---|---|
| **Amazon SQS** | **キュー（Queue）** | プロデューサーがキューにメッセージを送信し、コンシューマーが処理できるタイミングで取り出して処理後に削除する | 倉庫側が取り出すまで注文をキューで待機させる |
| **Amazon SNS** | **パブリッシュ / サブスクライブ** | パブリッシャーがトピックに 1 件のメッセージを送信すると、SNS がすべてのサブスクライバー（メール、SMS、HTTP、SQS、Lambda）へコピーをプッシュする | 「発送完了」を顧客と分析基盤へ同時に通知する |
| **Amazon EventBridge** | **イベントバス** | AWS サービス、自社アプリ、SaaS パートナーからのイベントをルールで照合し、ターゲットへルーティングする | 決済が失敗したら Lambda 関数を起動する |

SQS は非常に高いスループットを持つ**標準キュー**と、順序を保持し各メッセージを 1 回だけ処理する **FIFO キュー**を提供します。キューは設定した保持期間の間メッセージを保持するため、コンシューマーが遅くても作業を失わずに後から追いつくことができます。

### ビジネスアプリケーション

- **Amazon Connect** は音声とチャットに対応したクラウドコンタクトセンターです。電話ハードウェアは不要で、使った分だけ支払います。セルフサービス用に Amazon Lex ボットと連携できます。
- **Amazon Simple Email Service (Amazon SES)** は、トランザクションメールやマーケティングメールを大規模に送信でき、メール受信にも対応しています。

### 開発者ツール

| サービス | 役割 |
|---|---|
| **AWS CodeBuild** | ビルドサーバーを管理せずに、ソースコードのコンパイル、テスト実行、ビルド成果物の作成を行う |
| **AWS CodePipeline** | ソースからビルド、テスト、デプロイまでのリリースフローを自動化する |
| **AWS CodeDeploy** | EC2、オンプレミスサーバー、Lambda、ECS へのデプロイを自動化する |
| **AWS X-Ray** | 分散アプリケーション全体でリクエストをトレースし、遅延や障害の原因コンポーネントを特定する |

### エンドユーザーコンピューティング

- **Amazon WorkSpaces** は、ほぼあらゆるデバイスからアクセスできる Windows または Linux の仮想デスクトップを提供します。データはデバイスではなく AWS 側に保持されます。
- WorkSpaces ファミリーには、単一のデスクトップアプリケーションをブラウザーへストリーミングするアプリケーションストリーミング機能や、非管理デバイスから社内 Web サイトや SaaS アプリへ安全にアクセスするためのマネージドブラウザーである **Amazon WorkSpaces Secure Browser** も含まれます。

### フロントエンド、モバイル、IoT

- **AWS Amplify** は、マネージド Postgres データベースとユーザーサインインを AWS サービスと連携させた Web アプリを構築・ホスティング・スケーリングします。
- **AWS AppSync** はアプリ向けのマネージド GraphQL API を提供します。
- **AWS IoT Core** はデバイスをクラウドに接続し、安全にメッセージを送受信させて、そのデータを他の AWS サービスへルーティングします。

### カスタマーイネーブルメント

試験のタスクステートメントにはカスタマーイネーブルメント（AWS Support）も含まれます。これについてはサポートに関するレッスンで解説します。

### 信頼性において疎結合が重要な理由

密結合の設計では、すべての呼び出しが次のコンポーネントの応答を待ちます。倉庫が遅くなれば注文サービスも遅くなり、倉庫が停止すれば注文サービスも停止します。キューはこの連鎖を断ち切ります。注文サービスはキューがメッセージを受け取ってくれれば完了となり、SQS は高可用性のマネージドサービスであるため、倉庫の停止中でも注文サービスは動き続けます。これは Well-Architected フレームワークの「コンポーネントの疎結合化」という設計原則を、独自コードではなくマネージドサービスで実践した例です。

### 開発者ツールの連携

一般的なリリースフローは、開発者がコードをマージした時点で始まります。CodePipeline がソースリポジトリの変更を検知してパイプラインを開始します。CodeBuild がコードをコンパイルして単体テストを実行します。テストが成功すると、CodeDeploy などのデプロイアクションが新バージョンを展開します。多くの場合、まずテスト環境へデプロイし、承認後に本番環境へ展開します。その後、X-Ray が実際のトラフィック下で新バージョンがどう振る舞うかを可視化します。各ツールが 1 つの役割を担い、連携することで手作業のリリースチェックリストを置き換えます。

## message を取得せず queue health を読み取る

次の `get-queue-attributes` は queue depth に関する approximate attribute を読むだけです。message を receive/delete しません。

```bash
# Inspect approximate counts only. This does not receive or delete messages.
aws sqs get-queue-attributes \
  --region us-east-1 \
  --queue-url https://sqs.us-east-1.amazonaws.com/111122223333/orders-training \
  --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible ApproximateNumberOfMessagesDelayed
```

```json
{
  "Attributes": {
    "ApproximateNumberOfMessages": "42",
    "ApproximateNumberOfMessagesNotVisible": "8",
    "ApproximateNumberOfMessagesDelayed": "3"
  }
}
```

FIFO では、5 分間の重複排除期間内の対象となる再送信を重複として扱います。注文を受信したワーカーが Visibility Timeout の終了までにメッセージを削除しなければ、別の受信が起こり得ます。注文 ID を使い、在庫更新などが重複しないように設計します。これらの概算値は、プロデューサーが送信を止めてから整合するまでに少なくとも 1 分かかることがあります。

Approximate number は正確な delivery state の証明ではなく、短時間の揺れがあります。queue を読むだけで message payload を消費しないことを確認し、alert threshold と timestamp を並べて判断します。

## CLF-C02 Task 3.8 service matcher の全体像

プラットフォームチームは 5 つの要望に回答します。

```text
要望                          サービス                    補足
注文サービスのクラッシュ対策  Amazon SQS キュー           注文サービスが送信、倉庫がポーリング
注文通知                      Amazon SNS トピック         顧客メールと分析用キューへ配信
クラウドコールセンター        Amazon Connect              「注文状況の確認」用に Lex ボットを利用
注文確認メール                Amazon SES                  検証済みの送信ドメインを使用
委託メンバー向けデスクトップ  Amazon WorkSpaces           Windows バンドル、社内ツール入りイメージ
ビルドと遅いチェックアウト    CodePipeline、CodeBuild、   マージごとにパイプライン実行、
                              AWS X-Ray                   チェックアウトリクエストをトレース
```

### 注文サービスの疎結合化

以前は注文サービスが倉庫 API を呼び出して応答を待っていました。今後はキューにメッセージを書き込み、すぐに顧客へ注文確定を返します。

```text
aws sqs send-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --message-body '{"order":"A-1042","items":3}'
```

倉庫ワーカーはキューをポーリングし、各注文を処理した後にメッセージを削除します。

```text
aws sqs receive-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --wait-time-seconds 20
```

倉庫が遅延してもメッセージはキューで待機します。注文サービスがクラッシュすることはなくなり、注文が失われることもありません。

### SNS によるファンアウト

注文が発送されると、倉庫は SNS トピックに 1 件のメッセージをパブリッシュします。トピックには顧客向けのメールエンドポイントと分析用の SQS キューという 2 つのサブスクライバーが登録されています。1 回のパブリッシュで 2 か所へ配信され、後から 3 つ目のサブスクライバーを追加しても倉庫側のコード変更は不要です。

### 遅いチェックアウト手順の特定

開発者はチェックアウト API とその Lambda 関数で X-Ray トレースを有効にします。X-Ray のサービスマップを見ると、チェックアウト時間の 80 パーセントが税額計算の呼び出し待ちに費やされていることが分かり、チームはその結果をキャッシュするように改善します。

## message を取得せず queue health を読み取る

- **コンシューマーが自分のペースで全メッセージを処理する必要がある場面で SNS を使うこと。** SNS はプッシュ型です。コンシューマーがプルするまで保持するには SQS を使います。
- **1 件のメッセージを複数の受信者へ送るために SQS を使うこと。** SNS ファンアウトで複数のキューやエンドポイントへ配信してください。
- **EventBridge と SQS を混同すること。** EventBridge はルールに基づいてイベントをターゲットへルーティングします。SQS はコンシューマー向けにメッセージをバッファリングします。
- **ユーザーが 1 つのアプリやブラウザーしか必要としないのに WorkSpaces を選ぶこと。** アプリケーションストリーミングや WorkSpaces Secure Browser の方が適している場合があります。
- **X-Ray がコードをビルドすると思い込むこと。** X-Ray はリクエストをトレースします。ビルドは CodeBuild、リリース自動化は CodePipeline の役割です。

### 試験のポイント

- 疎結合、ファンアウト、イベントルーティングの要件に応じて SQS、SNS、EventBridge を使い分ける。
- コンタクトセンターには Amazon Connect、メール送信には Amazon SES を識別する。
- CodeBuild、CodePipeline、CodeDeploy、X-Ray をそれぞれの役割に対応づける。
- エンドユーザーコンピューティングとして WorkSpaces と WorkSpaces Secure Browser を識別する。
- マネージドデータベースとサインインを備えた Web アプリのホスティングとスケーリングには AWS Amplify、デバイス接続には AWS IoT Core を把握する。

### communication pattern から integration service を選ぶ

- SQS はメッセージをキューにためてコンポーネントが各自のペースで処理できるようにし、SNS は 1 件のメッセージを多数のサブスクライバーへプッシュします。
- EventBridge は AWS、自社アプリ、SaaS パートナーからのイベントをルールでルーティングします。
- Amazon Connect はクラウドコンタクトセンター、Amazon SES は大規模メール送信サービスです。
- CodeBuild はビルド、CodePipeline はリリース自動化、X-Ray はリクエストトレースを担います。
- WorkSpaces は仮想デスクトップを提供し、Amplify は Web アプリを構築・ホスティングし、IoT Core はデバイスを接続します。

:::predict 確認前に予測する: checkout latency の 80% を占める microservice step を trace する service と、external SaaS event を pattern rule で Lambda handler に route する service は何ですか。
**AWS X-Ray** は distributed trace を調べ、**Amazon EventBridge** は event pattern に基づいて routing します。
:::
:::warning integration と developer tool の混同
- SQS は queue、SNS は pub/sub fan-out、EventBridge は event bus と rule-based routing です。
- queue attribute は approximate telemetry で、個別 message の処理完了や正確な順序を証明しません。
- X-Ray trace は application path の観察に使います。SQS message を受信して消す操作とは分けます。
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.8) の確認点
- SQS の asynchronous queue、SNS fan-out、EventBridge event routing を communication pattern で選びます。
- queue depth は read-only `get-queue-attributes` で調べ、message receive/delete は行いません。
- AWS service family と目的を結び付け、X-Ray を distributed trace、Step Functions を workflow orchestration として識別します。
:::

:::predict 注文処理に合うサービスを選ぶ
倉庫担当のワーカーが停止中も注文を待機させ、注文完了を独立した 3 つの購読先に通知し、AWS のサービスイベントを条件別に振り分けるには何を使いますか。
ワーカーの処理待ちは Amazon SQS、複数の購読先への通知は Amazon SNS、イベントパターンに基づく振り分けは Amazon EventBridge です。
:::

:::warning キュー属性は概数
SQS の件数は傾向の把握に使います。注文の完了数は注文システムの記録で確認し、調査のために本番メッセージを取得したり削除したりしないでください。
:::

:::exam-lens clf-3.8 のサービス分類
SQS は処理待ちのメッセージを保持し、SNS は購読先に配信し、EventBridge は条件に沿ってイベントをルーティングします。Amazon Connect はコンタクトセンター、SES はメール、X-Ray はアプリケーションのリクエスト追跡に使います。
:::
