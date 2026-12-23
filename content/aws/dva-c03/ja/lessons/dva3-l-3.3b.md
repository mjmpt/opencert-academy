---
id: dva3-l-3.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.3
lang: ja
title: 'デプロイ戦略: カナリア、線形、ブルー/グリーン、ローリング、イミュータブル'
summary: Lambda、ECS、EC2、Elastic Beanstalkのデプロイ戦略を選び、設定します。CodeDeployの事前定義済み設定、SAMのDeploymentPreference、Elastic Beanstalkのデプロイポリシー、ロールバックの動作を扱います。
sources:
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployment-configurations.html
  title: Working with deployment configurations in CodeDeploy
  checked: 2026-12-13
  expect:
  - canary
  - linear
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/automating-updates-to-serverless-apps.html
  title: Deploying serverless applications gradually with AWS SAM
  checked: 2026-12-13
  expect:
  - deploymentpreference
  - canary
- url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features.rolling-version-deploy.html
  title: Deploying applications to Elastic Beanstalk environments
  checked: 2026-12-13
  expect:
  - rolling
- url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features.deploy-existing-version.html
  title: Deploy an existing application version (Elastic Beanstalk)
  checked: 2026-12-13
  expect:
  - immutable
  - rolling
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployments.html
  title: Working with deployments in CodeDeploy
  checked: 2026-12-13
  expect:
  - in-place
  - blue/green
---

:::brief 不具合リリースがロールバック余地なしに全ユーザーへ届いた
3つのチームが1つのリリースカレンダーを共有しています。サーバーレスの注文チームは、新しいLambdaのコードをまず一部のユーザーに届けたいと考えています。カタログチームは、Application Load Balancerの背後でAmazon ECS上のコンテナ化されたサービスを運用しており、リリースが失敗したときは数秒で切り戻せる必要があります。レガシーのレポーティングアプリは、4台のインスタンスを持つElastic Beanstalk上で動いています。前回の一括デプロイでは、5分間の停止が発生しました。プラットフォームのリーダーは、各チームにロールバックが明確なデプロイ戦略を選ぶよう求めています。このレッスンでは、各戦略を比較し、AWSでそれぞれを設定する方法を説明します。
:::

## canary、linear、blue/green、rolling、immutable を比較する

### 戦略の概要

- **All at once（一括置換）**: すべてを1つの手順で置き換えます。最も速い方法ですが、すべてのユーザーが障害の影響を受け、インスタンスベースのプラットフォームではダウンタイムが発生します。
- **Rolling（ローリング）**: インスタンスをバッチ単位で置き換えます。追加のインスタンスを用意しない限り、デプロイ中にキャパシティが下がります。
- **Rolling with additional batch（追加バッチ付きローリング）**: 先に追加のバッチを起動するため、フルキャパシティを維持できます。
- **Immutable（イミュータブル）**: 新しいバージョンを載せた完全な新しいインスタンス群を起動し、確認してから入れ替え、古いインスタンスを終了します。時間はかかりますが、障害の影響は新しいインスタンスだけに限られます。
- **Blue/green（ブルー/グリーン）**: 新しいバージョン（green）を古いバージョン（blue）と並べて稼働させ、通常はロードバランサーまたはDNSレベルでトラフィックを切り替えます。ロールバックとは、切り替えを元に戻すことです。
- **Canary（カナリア）**: 設定した時間だけ、少数の割合のトラフィックを新しいバージョンに送り、その後残りを切り替えます。
- **Linear（線形）**: 一定の間隔で、同じ幅のステップごとにトラフィックを移します。

### AWS Lambda向けのCodeDeploy

Lambdaのデプロイでは、エイリアスの背後にある2つのバージョン間でトラフィックを移します。事前定義済みの設定には次のものがあります。

- `CodeDeployDefault.LambdaCanary10Percent5Minutes`（10、15、30分の変種もあります）: 間隔中は10%、その後100%
- `CodeDeployDefault.LambdaLinear10PercentEvery1Minute`（2分、3分、10分ごとの変種もあります）: 間隔ごとに10%ずつ増加
- `CodeDeployDefault.LambdaAllAtOnce`

AWS SAMでは、`DeploymentPreference`で、`Canary10Percent5Minutes`、`Linear10PercentEvery1Minute`、`AllAtOnce`などの短い名前を使ってタイプを指定します。さらに`Alarms`と`Hooks`も指定できます。SAMがCodeDeployのアプリケーション、デプロイグループ、ロールを作成します。アラームが発報したり、フックが失敗したりすると、CodeDeployはエイリアスを古いバージョンに戻します。

### Amazon ECS向けのCodeDeploy

ECSのブルー/グリーンデプロイでは、**置き換え用のタスクセット**を作成し、ロードバランサーの背後にある2つ目のターゲットグループに登録します。トラフィックは、カナリア、線形、一括のいずれかの設定で、元のターゲットグループから置き換え先へ移ります（例: `CodeDeployDefault.ECSCanary10Percent5Minutes`、`ECSLinear10PercentEvery1Minutes`、`ECSAllAtOnce`）。任意の**テストリスナー**（例: ポート8443）を使うと、本番トラフィックを流す前に、フックで新しいタスクをテストできます。成功後は、設定した待機時間の経過後に元のタスクセットが終了します。これにより、素早く切り戻せる期間が保たれます。

### EC2とオンプレミス向けのCodeDeploy

インプレースデプロイでは、各インスタンスでアプリを停止し、新しいリビジョンをインストールして再起動します。最小正常ホスト数のルールを使い、`CodeDeployDefault.AllAtOnce`、`HalfAtATime`、`OneAtATime`（選択しなかった場合のデフォルト）から選べます。EC2のブルー/グリーンでは、置き換え用のフリートを用意し（例: Auto Scalingグループをコピーする）、リビジョンをインストールしてから、ロードバランサーのトラフィックを切り替えます。

### Elastic Beanstalkのデプロイポリシー

| ポリシー | ダウンタイム | デプロイ中のキャパシティ | ロールバック | コスト |
|---|---|---|---|---|
| All at once | あり | 短時間はなし | 古いバージョンを再デプロイ | 追加費用なし |
| Rolling | なし | 1バッチ分減少 | 古いバージョンを再デプロイ | 追加費用なし |
| Rolling with additional batch | なし | フル | 古いバージョンを再デプロイ | 追加バッチ1つ分 |
| Immutable | なし | フルに加えて新しいセット | 新しいインスタンスを終了 | 短時間は2倍 |
| Traffic splitting | なし | フルに加えて新しいセット | トラフィックを元に戻す | 短時間は2倍 |

Elastic Beanstalkで完全なブルー/グリーンを行うには、2つ目の環境を作成し、**環境のURLを入れ替え**ます（DNSのCNAMEの入れ替え）。

### 戦略の選び方

| 状況 | 適した選択 |
|---|---|
| サーバーレス関数で、実際のトラフィックから早期に警告を得たい | アラーム付きのLambdaカナリア |
| ロードバランサーの背後のコンテナで、即時のロールバックが必要 | ECSブルー/グリーン |
| Elastic Beanstalkで、ダウンタイムなし、キャパシティを減らせない | 追加バッチ付きローリングまたはイミュータブル |
| リリースで既存のインスタンスに触れてはならない | イミュータブル |
| 開発環境で、速度が重要 | All at once |

### ヘルスシグナルとロールバック可能な時間

デプロイポリシーはソフトウェアの移行方法を制御し、ヘルスシグナルは続行してよいかを判断します。リリース前に、ロードバランサーのターゲットグループが正しいヘルスチェックパスを使い、アプリケーションがリクエストを処理できる状態になってから準備完了を報告することを確認します。起動してもデータベースに接続できないコンテナに、本番トラフィックを送ってはいけません。ECS のブルー/グリーンデプロイでは、両方のターゲットグループとテストリスナーを確認します。Elastic Beanstalk では各バッチ後に環境のヘルスを確認します。デプロイが成功と表示されても、顧客が処理を完了できるとは限りません。

代表的なトラフィックを観察できる長さの待機期間を設け、その間は以前のバージョンを利用可能にします。アラームではプロセスの稼働だけでなく、ユーザーに見えるエラーやレイテンシーを測定します。データベースの互換性や外部への副作用も含め、本番以外の環境でロールバックを試します。ロールバックでコードやトラフィック経路は戻せますが、新バージョンが書き込んだデータは自動的に元に戻りません。デプロイ ID、アラーム状態、対象バージョンを記録し、トラフィックを進めた理由や戻した理由を説明できるようにします。

## トラフィック移行と CloudWatch アラーム自動ロールバックを組み合わせる

**注文チーム（Lambda）**、SAMテンプレートでは:

```yaml
CreateOrderFunction:
  Type: AWS::Serverless::Function
  Properties:
    AutoPublishAlias: live
    DeploymentPreference:
      Type: Canary10Percent10Minutes
      Alarms:
        - !Ref OrdersErrorsAlarm
        - !Ref OrdersLatencyAlarm
```

リリースのたびに、`live`エイリアスの呼び出しの10%が10分間、新しいバージョンに送られます。アラームがなければ、その後は残りが切り替わります。エイリアスで重みを確認できます。

```bash
aws lambda get-alias --function-name orders --name live \
  --query "RoutingConfig.AdditionalVersionWeights"
# {"9": 0.1}
```

**カタログチーム（ECS）**、ブルー/グリーンデプロイのAppSpec:

```yaml
version: 0.0
Resources:
  - TargetService:
      Type: AWS::ECS::Service
      Properties:
        TaskDefinition: "arn:aws:ecs:eu-west-1:111122223333:task-definition/catalog:42"
        LoadBalancerInfo:
          ContainerName: "catalog"
          ContainerPort: 8080
Hooks:
  - AfterAllowTestTraffic: "CatalogSmokeTest"
```

デプロイグループは`CodeDeployDefault.ECSLinear10PercentEvery1Minutes`を使い、成功後も元のタスクセットを30分間残すため、ロールバックはトラフィックの切り替えだけで済みます。

**レポーティングチーム（Elastic Beanstalk）**は、`.ebextensions`またはコンソールでポリシーを設定します:

```yaml
option_settings:
  aws:elasticbeanstalk:command:
    DeploymentPolicy: RollingWithAdditionalBatch
    BatchSizeType: Fixed
    BatchSize: 1
```

4台のインスタンスは稼働を続けます。まず追加の1台が起動され、その後1台ずつのバッチが置き換えられます。

:::predict 10% を 5 分間流す canary デプロイで、紐付けられた CloudWatch アラームが ALARM 状態になると何が起きますか。
CodeDeploy はロールアウトを停止し、トラフィックを前の健全なバージョンへ自動的に戻します。
:::

:::warning 影響度の高い顧客向けエンドポイントで all-at-once 移行を避ける
- **アラームのないカナリア。** 待機時間が過ぎると、エラーが増えていてもトラフィックが切り替わります。必ずアラームを付けてください。
- **カナリアと線形の混同。** カナリアは2段階（少数の割合、次に全体）です。線形は同じ幅の多数のステップです。
- **すでにキャパシティいっぱいのフリートでのローリングデプロイ。** ユーザーが遅い応答を体験します。追加バッチかイミュータブルを使ってください。
- **ブルー環境を早く終了しすぎる。** 高速なロールバックを失います。待機期間の間は残してください。
- **新しいバージョンだけが理解するデータベースの変更。** ブルー/グリーンとカナリアは、両方のバージョンを同時に動かします。先にスキーマ変更を後方互換にしてください。
- **開発環境の一括デプロイを、本番に近いテストとして安全だと考えること。** 段階的なロールアウトなら見えるはずの問題が隠れてしまいます。実際に使う戦略を、ステージング環境でテストしてください。
:::

:::exam-lens リスク、速度、コストの均衡でデプロイ戦略を選ぶ
- 要件（ダウンタイムなし、高速なロールバック、フルキャパシティ、最低コスト、影響範囲の小ささ）を戦略に結び付けられるようにします。
- Lambda、ECS、EC2向けのCodeDeployの事前定義済み設定と、EC2のデフォルトである`OneAtATime`を覚えてください。
- SAMの`DeploymentPreference`を、タイプ、アラーム、フックとともに設定できるようにします。
- Elastic Beanstalkのポリシーを比較します。イミュータブル、トラフィック分割、ブルー/グリーンのためのURL入れ替えを含みます。
- 2つのバージョンが同時に動くときのために、後方互換なデータ変更を計画します。

重要なポイント:

- 戦略は速度とリスクのトレードオフです。一括、ローリング、追加バッチ付きローリング、イミュータブル、ブルー/グリーン、カナリア、線形があります。
- Lambdaのトラフィック移行はエイリアス上で動き、CodeDeployのカナリア、線形、一括の設定を使います。
- ECSのブルー/グリーンは、2つのターゲットグループ、任意のテストリスナー、古いタスクを終了する前の待機を使います。
- Elastic Beanstalkには5つのデプロイポリシーがあり、ブルー/グリーンのための環境URLの入れ替えも可能です。
- アラームとフックにより、段階的な戦略は自動ロールバック付きになります。
:::
