---
id: ace-l-2.1c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.1]
lang: ja
title: "Cloud Run とサーバーレス ワークロード向けの Cloud Run functions"
summary: "コンテナと関数を Cloud Run にデプロイし、スケーリング、Ingress、認証を設定し、サーバーレスと VM または GKE ホスティングのどちらを選択するかを判断します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/run/docs/deploying
    title: "Deploying to Cloud Run (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud run deploy"]
  - url: https://cloud.google.com/run/docs/configuring/min-instances
    title: "Set minimum instances for services (Google Cloud)"
    checked: 2026-11-23
    expect: ["minimum"]
  - url: https://cloud.google.com/functions/docs/concepts/overview
    title: "Cloud Run functions overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud run functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
マーケティング チームは、フォームの送信を受信して保存し、確認メールを送信する小さな API を必要としています。トラフィックは夜間にほぼゼロになりますが、キャンペーン後に急増します。サーバーへのパッチ適用などは行いたくないという方針です。また別の要件として、ファイルがバケットに配置された際に、短いコードでファイルのサイズを変更する必要があります。それぞれのホスト方法とデプロイ方法を決定します。
:::

## Cloud Run サービスと関数の構成

### Cloud Run

**Cloud Run** はステートレス コンテナを実行し、受信リクエストに応じてインスタンスをゼロから多数にスケールし、アイドル状態になるとゼロに戻します。コンテナ イメージ (または Google がコンテナ イメージにビルドするソース コード) を指定すると、Cloud Run が HTTPS エンドポイント、証明書、自動スケーリング、リビジョン管理を提供します。リクエストの処理中に使用されたリソースに対して、またはインスタンスベースの課金を選択した場合はインスタンスの実行中に課金されます。

重要なプロパティ:

- **サービス**は HTTP リクエストに応答し、安定した URL を持ちます。**ジョブ**はリクエストを処理せずに完了まで実行され、バッチ タスクに適しています。**ワーカー プール**はプル型のバックグラウンド処理に使用します。
- **リビジョン**はコードと構成の不変スナップショットです。デプロイごとに新しいリビジョンが作成されます。カナリア リリースのためにリビジョン間でトラフィックを分割したり、即座にロールバックしたりできます。
- **同時実行数 (Concurrency)** は、1 つのインスタンスが一度に処理するリクエスト数を設定します。デフォルトはインスタンスあたり 80 リクエストで、CPU 負荷の高いコードでは低く設定できます。
- **最小インスタンス**は、コストはかかりますがコールド スタートを回避するため一定数のインスタンスをウォーム状態に保ちます。**最大インスタンス**はダウンストリーム システムと支出を保護するためにスケーリングの上限を設定します。
- **Ingress** はサービスに到達できる送信元 (すべて、内部、または内部とロード バランサー) を制御します。**認証**はデフォルトで必須であり、呼び出し元に `roles/run.invoker` を付与します。パブリック API では未認証アクセスを許可するため、そのロールを `allUsers` に付与します。

### Cloud Run functions

**Cloud Run functions** (旧称 Cloud Functions 第 2 世代) を使用すると、サポートされている言語で単一の関数をデプロイし、HTTP リクエストやイベント (Cloud Storage オブジェクトのファイナライズや Pub/Sub メッセージなど) に応答して実行できます。内部では Cloud Run と Eventarc を使用しているため、同じリビジョン、スケーリング、IAM の考え方が適用されます。小規模な単一目的のグルー コードには関数を選択し、完全なアプリケーションやカスタム コンテナには Cloud Run サービスを選択します。

### プラットフォームの選択

| 要件 | 選択するサービス |
|---|---|
| 数行のイベント グルー コード | Cloud Run functions |
| HTTP を処理するステートレス コンテナ | Cloud Run サービス |
| 終了するバッチ タスク | Cloud Run ジョブ |
| 完全な Kubernetes 制御、多数のサービス、サイドカー | GKE |
| 長期間の状態保持、カスタム OS、ライセンス ソフトウェア | Compute Engine |

サーバーレス プラットフォームには制約があります。リクエストのタイムアウト、永続的なローカル ディスクがないこと、コンテナが `PORT` で指定されたポートでリッスンする必要がある点などです。これらに反する要件には VM または GKE が必要です。

## サーバーレスコンテナを展開する

フォーム API をソースからデプロイします。Cloud Run はコンテナを構築します。

```bash
gcloud run deploy form-api \
  --source=. \
  --region=europe-west4 \
  --no-allow-unauthenticated \
  --min-instances=0 --max-instances=20 \
  --concurrency=80 \
  --set-env-vars=BUCKET=ecom-forms-dev \
  --service-account=form-api-sa@ecom-web-dev-4822.iam.gserviceaccount.com
```

このサービスは認証されていない呼び出しを拒否するため、Web サイトのサービス アカウントにこのサービスを呼び出す許可を与えます。

```bash
gcloud run services add-iam-policy-binding form-api --region=europe-west4 \
  --member="serviceAccount:web-frontend-sa@ecom-web-dev-4822.iam.gserviceaccount.com" \
  --role="roles/run.invoker"
```

新しいバージョンを段階的にリリースするには、トラフィックを発生させずにデプロイしてから分割します。

```bash
gcloud run deploy form-api --source=. --region=europe-west4 --no-traffic --tag=canary
gcloud run services update-traffic form-api --region=europe-west4 --to-revisions=LATEST=10
```

カナリアが不正な動作をした場合は、すべてのトラフィックを前のリビジョンに送り返します。

```bash
gcloud run services update-traffic form-api --region=europe-west4 --to-revisions=form-api-00007-abc=100
```

ファイルがバケット内で完成したときにトリガーされるサイズ変更関数をデプロイします。

```bash
gcloud functions deploy resize-image \
  --gen2 --runtime=python312 --region=europe-west4 \
  --source=. --entry-point=resize \
  --trigger-event-filters="type=google.cloud.storage.object.v1.finalized" \
  --trigger-event-filters="bucket=ecom-uploads-dev" \
  --service-account=resize-sa@ecom-web-dev-4822.iam.gserviceaccount.com
```

サービス アカウントには、バケットからの読み取りと結果の書き込みの権限が必要です。毎晩 1 回実行するバッチ タスクの場合は、Cloud Run ジョブを使用し、Cloud Scheduler でトリガーします。

```bash
gcloud run jobs create nightly-report --image=europe-west4-docker.pkg.dev/ecom-web-dev-4822/apps/report:1.0 --region=europe-west4
gcloud scheduler jobs create http nightly-report-trigger --schedule="0 2 * * *" --location=europe-west4 \
  --uri="https://run.googleapis.com/v2/projects/ecom-web-dev-4822/locations/europe-west4/jobs/nightly-report:run" \
  --http-method=POST --oauth-service-account-email=scheduler-sa@ecom-web-dev-4822.iam.gserviceaccount.com
```

Terraform では、サービスは、イメージ、スケーリング、およびサービス アカウントを保持する `template` ブロックを持つ `google_cloud_run_v2_service` リソースです。

### コールド スタート

スケールツーゼロのサービスでは、アイドル時間後の最初のリクエストでインスタンスを起動する必要があるため遅延が発生します。レイテンシに敏感なユーザー向けサービスには `--min-instances=1` を設定して追加コストを受け入れ、コンテナ起動時の処理を小さく保ちます。

### シークレット、ネットワーキング、トリガー

ソース管理の環境変数にパスワードを書かないでください。Cloud Run は **Secret Manager** の値を環境変数またはファイルとしてマウントでき、サービス アカウントにはそれらのシークレットに対してのみ `roles/secretmanager.secretAccessor` を付与します。

```bash
gcloud run services update form-api --region=europe-west4 \
  --set-secrets=SMTP_PASSWORD=smtp-password:latest
```

デフォルトでは、Cloud Run サービスはインターネットには到達できますが、VPC には到達できません。プライベート データベースや内部サービスを呼び出すには、**Direct VPC egress** または **サーバーレス VPC アクセス コネクタ** をアタッチし、VPC を経由するトラフィック (プライベート範囲のみ、またはすべて) を選択します。Ingress は別の設定であり、`internal` はプロジェクトの VPC および一部の Google サービス内の呼び出し元のみを許可し、`internal-and-cloud-load-balancing` は外部ロード バランサーの背後に配置する場合に設定します。

イベント駆動型設計には 3 つの一般的なトリガーがあります。**Eventarc** は Google サービス (Cloud Storage オブジェクトのファイナライズや監査ログ エントリ) からのイベントを関数またはサービスにルーティングします。**Pub/Sub プッシュ サブスクリプション**は HTTPS エンドポイントにメッセージを配信し、Cloud Run は送信者を証明する OIDC トークン付きで受信できます。**Cloud Scheduler** は cron スケジュールで URL を呼び出したりジョブを開始したりします。いずれを使用する場合も、呼び出し側の ID に対象への invoker ロールが必要であり、これが新しい設定で 403 エラーになる最も一般的な原因です。

最後に、サーバーレスであっても障害に備えた設計は必要であることを覚えておいてください。イベントは複数回配信される可能性があるため、ハンドラーは **冪等** に設計する必要があります。同じファイルを 2 回処理しても、2 回の課金や 2 通のメール送信ではなく同じ結果になるようにします。再試行させたい失敗では非成功ステータスを返し、破棄したいメッセージでは成功ステータスを返します。

## 運用上の注意点

- **デフォルトで未認証アクセスを許可すること。** 最初はプライベートで開始し、意図的に公開するサービスにのみ `allUsers` を追加してください。
- **ローカル ディスクに書き込んで永続化を期待すること。** インスタンスは一時的です。データは Cloud Storage またはデータベースに保存してください。
- **最大インスタンス数を設定しないこと。** トラフィックのバーストにより、接続数上限のあるデータベースが圧迫される可能性があります。インスタンス数に上限を設定してください。
- **大規模なアプリケーションに関数を使用すること。** 規模が大きくなったら Cloud Run サービスへ移行してください。
- **デフォルトのサービス アカウントを使用すること。** 各サービスには必要最小限のロールを持つ専用アカウントを割り当ててください。
- **コンテナが `PORT` でリッスンする必要があることを忘れること。** Cloud Run がポート番号 (通常は 8080) を環境変数として注入します。

:::warning Cloud Run instanceはstatelessで一時的
Cloud Run containerのlocal filesystemへ書いたfileは、instanceがscale to zeroになったりrestartしたりすると失われます。upload fileは**Cloud Storage**、構造化stateは**Cloud SQL**または**Firestore**、session tokenはmanaged cache serviceへ保存します。
:::

:::predict 社内webhook receiverは夜間のrequestゼロから、営業時間中に同時400 requestまで急増します。idle VMを24時間動かさずにCloud Run cold-start latencyを下げるにはどうしますか。
peak経路では`min-instances`を`1`に設定します。急がない非同期handlerでは`0`のままにできます。**concurrency**も設定し、warm container 1つで複数の同時HTTP requestを効率よく処理できるようにします。
:::

試験ガイドに記載された現行名称を使います。event-driven serverless functionは**Cloud Run functions** (旧Cloud Functions)です。Cloud Run serviceとCloud Run functionsはいずれも自動scaleし、EventarcおよびPub/Subと連携できます。private endpointを保護するにはIAM invoker bindingを設定します。

:::exam-lens 試験で問われるポイント
- ワークロード特性から Cloud Run、Cloud Run functions、GKE、Compute Engine のいずれかを選択します。
- イメージまたはソースからサービスをデプロイし、スケーリングを設定してパブリックまたはプライベートにします。
- リビジョンとトラフィック分割によるロールアウトとロールバックを行います。
- 完了して終了する作業には Cloud Run ジョブを、起動トリガーには Cloud Scheduler または Eventarc を選択します。
- 正しい呼び出し元に `roles/run.invoker` を付与します。
:::
