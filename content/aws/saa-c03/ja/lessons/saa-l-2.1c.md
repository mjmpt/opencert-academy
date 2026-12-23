---
id: saa-l-2.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: ja
title: "AWS のコンテナ: ECS、EKS、Fargate、ECR、コンテナ移行"
summary: "AWS コンテナプラットフォームを選び、リリースで新しいサービスタスクを配置、起動、検証する仕組みを診断します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/Welcome.html
    title: "What is Amazon Elastic Container Service?"
    checked: 2026-12-23
    expect: ["task definition", "cluster"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/what-is-eks.html
    title: "What is Amazon EKS?"
    checked: 2026-12-23
    expect: ["kubernetes", "auto mode"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/fargate.html
    title: "Simplify EKS compute management with AWS Fargate"
    checked: 2026-12-23
    expect: ["fargate profile", "daemonsets"]
  - url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
    title: "What is Amazon Elastic Container Registry?"
    checked: 2026-12-23
    expect: ["container images", "repository"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_execution_IAM_role.html
    title: "Amazon ECS task execution IAM role"
    checked: 2026-12-23
    expect: ["task execution role", "logs"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/fargate-task-networking.html
    title: "Amazon ECS task networking options for Fargate"
    checked: 2026-12-23
    expect: ["elastic network interface", "vpc endpoint"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/deployment-circuit-breaker.html
    title: "How the Amazon ECS deployment circuit breaker detects failures"
    checked: 2026-12-23
    expect: ["deployment circuit breaker", "rollback"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html
    title: "Amazon ECS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["describe-services", "deployment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 決済サービスのリリースでノードを安全に置き換える必要がある
ある銀行は 2 台の EC2 インスタンスで Java 決済サービスを実行しています。手動パッチ適用の結果、テスト環境と本番環境でライブラリバージョンが異なります。次のリリースでは依存関係をコンテナイメージにパッケージ化します。運用担当者は、Amazon ECR に新しいイメージがあるにもかかわらず古いバージョンが引き続きトラフィックを受けている理由を説明する必要があります。
:::

## スケジューリングとコンピュートの責任主体を選ぶ

コンテナイメージはアプリケーションとランタイム依存関係をまとめます。コンテナは互換性のあるカーネルと CPU アーキテクチャ上で実行されます。再現可能なビルドから新イメージを公開してください。ロールアウトとロールバックで識別可能な成果物を参照できるよう、digest または不変リリースタグを使います。タスクは外部設定、アクセス権限、到達可能なデータサービスにも依存し得ます。同じイメージを実行する 2 つのタスクでも入力が違えば動作が変わるため、リリース記録にそれら依存関係を含めてください。

Amazon ECS はタスク定義を使ってコンテナ、リソース、ネットワーク、権限、ログを記述します。タスクは定義から作成される実行単位です。ECS サービスは望ましいタスク数と置換を管理します。ECS サービスはロードバランサーのターゲットグループへタスクを登録し、置換中もアプリに到達可能に保てます。ECS クラスターはタスクとサービスをコンピュート設定とともにグループ化します。

Amazon EKS はマネージドな Kubernetes コントロールプレーンを提供します。既存ワークロードが Kubernetes API、マニフェスト、ツールに依存している場合や、チームがすでに Kubernetes を運用している場合に選びます。コンピュートには EKS マネージドノードグループ、EKS Auto Mode、または Fargate 上の対象ワークロードを使えます。EKS Fargate の Pod は Fargate プロファイルに一致する必要があります。アプリに DaemonSet、特権コンテナ、または EBS バックの Pod が必要な場合は EKS Fargate 以外の対応オプションを選んでください。

| 要件 | 選択 | チームが引き続き所有する範囲 |
|---|---|---|
| ホスト管理なしで AWS 統合サービスを実行 | Fargate 上の ECS | タスク定義、リソース、ネットワーク経路、サービス動作 |
| 既存 Kubernetes マニフェストとノードレベルワークロードを使用 | 対応ノードコンピュート付き EKS | Kubernetes ワークロードマニフェストとサービス構成 |
| ECS フリート内の EC2 インスタンス選択を制御 | EC2 キャパシティ上の ECS | タスク定義に加えて EC2 キャパシティとそのライフサイクル |
| バージョン付きコンテナイメージを保存・配布 | Amazon ECR | イメージビルド、リポジトリ動作、リリース参照 |

## プル用とアプリ用のアクセスを計画する

Amazon ECR はイメージを保存します。ECS タスク実行ロールは、プライベート ECR リポジトリからのイメージプルやコンテナログ書き込みなどの操作をエージェントに許可します。タスクロールはコンテナ内で動くアプリケーションへ権限を付与します。たとえば決済タスクはイメージ取得用の実行ロールと、アプリ設定を読むための別個のタスクロールを持てます。ポリシー変更前に、失敗した操作をどのアイデンティティが実行しているか確認してください。

Fargate タスクは Elastic Network Interface によるタスクレベルネットワーキングを使用します。プライベートサブネット内のタスクには呼び出し先サービスへの経路が必要です。適切な VPC エンドポイントまたは NAT 出力の組み合わせで、イメージプル、ログ、その他依存先を支えられます。イメージプルが失敗した場合は、タスクがレジストリと必要なレイヤーストレージエンドポイントを解決・到達できるか確認し、次に実行ロールのプル権限を確認します。タスクは起動するが DynamoDB 項目を読めない場合は、タスクロールと実行中アプリが使うネットワーク経路を調査します。

最初の本番タスクを置き換える前に状態を外部化してください。銀行のケースでは、あるタスクが決済を開始し別のタスクが次の HTTP リクエストを処理できます。トランザクション ID と現在ステータスは永続サービスに置くべきです。継続性が必要ならユーザーセッションは中央保存し、アップロードファイルは共有ストレージへ置きます。コンテナ移行の当初は Java アプリを単一サービスのままにしても構いません。リリース所有権、スケーリング、データ境界が正当化する段階で分割してください。

## 置換前に ECS サービスを調べる

[AWS CLI の ECS ガイド](https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html) は 1 サービスの `describe-services` を示しています。この読み取り専用版はトレーニング用クラスターと決済サービスを選びます。既存のサンドボックス名に置き換えてください。クエリはアクティブなタスク定義、デプロイ、最新サービスイベントを表示します。

```bash
aws ecs describe-services --region eu-west-1 \
  --cluster payments-training --services payment-api \
  --query 'services[0].{Desired:desiredCount,Running:runningCount,TaskDefinition:taskDefinition,Deployments:deployments[].{Status:status,Rollout:rolloutState,Definition:taskDefinition,Running:runningCount},Event:events[0].message}' \
  --output json
```

このシミュレーションでは旧リビジョンがまだ 2 タスクを実行しています。新しいプライマリデプロイはターゲットタスクを起動できていません。応答に新リビジョンが現れたことは ECS が更新を受け付けた証跡であり、新コンテナが決済を処理できる証跡ではありません。

```json
{
  "Desired": 2,
  "Running": 2,
  "TaskDefinition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42",
  "Deployments": [
    {"Status": "PRIMARY", "Rollout": "IN_PROGRESS", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42", "Running": 0},
    {"Status": "ACTIVE", "Rollout": "COMPLETED", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:41", "Running": 2}
  ],
  "Event": null
}
```

この例では射影状態だけでは原因を特定できないことを強調するためイベントを省略しています。サービスイベント、停止タスクの理由、アプリログを順に確認してください。イメージプル失敗と、コンテナ起動後のターゲットグループヘルスチェック失敗では必要な修正が異なります。追加タスクの配置失敗は、利用可能なアドレスまたはコンピュート容量不足を示している場合があります。新タスクに対するターゲットグループ結果と同一期間のコンテナログ行を比較し、リビジョンとタスク ID をインシデント記録に残します。

使い捨てのタスク定義を 2 つ用意して演習を拡張しましょう。1 つ目はトレーニングリポジトリから意図的に省いたリリースタグを参照させます。2 つ目は正しく公開済みだがヘルスチェック設定と異なるポートで待ち受けるイメージを使います。観察された失敗段階を比較します。最初は期待するアプリコンテナを起動できません。2 つ目は起動できるもののターゲットが正常になりません。動作するタスク定義に戻し、想定の正常タスク数に戻ることを確認してください。これにより次の失敗がイメージ配信経路かリクエスト経路か見分けやすくなります。

## 決済クライアントからロールアウトを確認する

ECS ローリングアップデートでは、デプロイサーキットブレーカーが安定化できないデプロイを検出できます。自動ロールバックが有効で直前に完了したデプロイが存在すれば、ECS はそのデプロイを復元できます。それでもチームはクライアント側の結果を確認する必要があります。新タスクが軽量ヘルスチェックに合格しても非互換な DB スキーマを使うことがあります。変更を進める前にトレーニング環境で合成決済を実行し、トランザクション ID を保持して新リビジョン切り替え後に保存済みトランザクションを読めることを確認してください。ロールバック版でも繰り返します。

旧イメージが 2 タスク稼働中で、更新中に 1 タスク追加できるとします。3 つ目のタスクがチェック通過後にリクエストを受けられます。その後サービスは計画容量を保ちながら旧タスクを 1 つ取り除けます。新リビジョンがヘルスチェックに失敗したら、正常な旧ターゲットが引き続き使えることを確認し、サービスイベントで失敗段階を特定してください。スケーリングポリシーは意味のあるリクエストメトリクスなど需要を測り、ロールアウトとロールバック双方の余力を残します。

イメージ digest とタスク定義リビジョンを一緒に記録し、ロールバック後に登録ターゲットバージョンを確認してクライアントが実際に到達する成果物を検証します。

:::exam-lens レジストリ、オーケストレーター、キャパシティを区別する
ECR はイメージを保管し、ECS または EKS はワークロードをスケジュールし、Fargate またはノードキャパシティが実行します。アプリのインターフェースと運用要件を支える組み合わせを選んでください。リリース診断は観察された境界（プル、配置、コンテナ起動、ロードバランサーヘルス、失敗したビジネスリクエスト）で行います。
:::
