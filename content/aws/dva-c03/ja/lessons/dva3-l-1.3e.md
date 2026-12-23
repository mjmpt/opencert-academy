---
id: dva3-l-1.3e
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
- dva3-2.1
lang: ja
title: 'その他のデータストア: S3オブジェクト、リレーショナルデータベース、検索'
summary: コードからのAmazon S3の利用(事前署名URL、マルチパートアップロード、バージョニング、ライフサイクル)、RDSとAuroraへの接続、検索のためのOpenSearch、アクセスパターンによるストアの選び方について説明します。
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/using-presigned-url.html
  title: Sharing objects with presigned URLs (Amazon S3)
  checked: 2026-12-13
  expect:
  - presigned
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html
  title: Amazon S3 multipart upload limits (Amazon S3)
  checked: 2026-12-23
  expect:
  - 48.8 TiB
  - maximum object size
- url: https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html
  title: GetObject byte ranges (Amazon S3 API Reference)
  checked: 2026-12-23
  expect:
  - specified byte range
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/selecting-content-from-objects.html
  title: Querying data in place with Amazon S3 Select (Amazon S3)
  checked: 2026-12-23
  expect:
  - no longer available to new customers
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-13
  expect:
  - lifecycle
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/versioning-workflows.html
  title: Versioning workflows (Amazon S3)
  checked: 2026-12-13
  expect:
  - versioning
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
  title: Amazon RDS Proxy
  checked: 2026-12-13
  expect:
  - connection pool
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/what-is.html
  title: What is Amazon OpenSearch Service?
  checked: 2026-12-13
  expect:
  - opensearch
---

:::brief バイナリファイルの保存がリレーショナル DB のバックアップ時間を膨らませた
ドキュメントポータルでは、利用者が最大2GBの契約書をアップロードでき、1時間だけ有効なダウンロードリンクを共有でき、古いバージョンを保持でき、1年より古いファイルを安いストレージに移し、文書の本文を検索できる必要があります。メタデータはリレーショナル形式で、顧客、契約、請求書の間で結合が必要です。それぞれの要件は、異なるデータストアを指し示します。開発者向け試験では、**アクセスパターン**からストアを選び、それを使うコードを書けることが求められます。
:::

## S3、リレーショナル DB、検索ストアをデータ形状で選ぶ

### アクセスパターンからストアを選ぶ

| アクセスパターン | 適したストア | 理由 |
|---|---|---|
| どの規模でも、キーバリューまたはドキュメントの検索を一桁ミリ秒で行う | DynamoDB | マネージドで、水平にスケールする |
| 大きなファイル、画像、バックアップ、ログ、静的サイト | S3 | オブジェクトストレージで、耐久性が非常に高い |
| 結合、多数のテーブルにまたがるトランザクション、SQLによるレポート | RDSまたはAurora | リレーショナルエンジン |
| 全文検索、あいまい一致、ログ分析 | OpenSearch Service | 転置インデックス、検索クエリ |
| ホットなデータへのサブミリ秒の読み取り | ElastiCacheまたはDAX | インメモリ |
| 多数のインスタンスで共有するネットワークファイル | Amazon EFS | POSIXのファイルシステム |

### コードからのAmazon S3

S3は、**バケット**の中に**オブジェクト**(データとメタデータ)を、**キー**で指定して格納します。実際のフォルダはなく、`/`を含むキーがあるだけです。すべての操作で、書き込み後の読み取りの強い整合性が保証されます。

- **事前署名URL**: 署名者の認証情報で作られた署名を含むURLです。AWSの認証情報を持たない人も、限られた時間だけ1つのオブジェクトに対して`GET`や`PUT`を実行できます。URLの有効期間は、設定された期限と、署名に使われた認証情報の有効期間のうち短い方になります。ロールの一時的な認証情報で署名した場合、その認証情報の期限が切れるとURLは機能しなくなります。事前署名URLは、ブラウザから**S3に直接アップロード**させる標準的な方法です。そのため、大きなファイルがAPIやLambda関数(ペイロードの上限がある)を通過せずに済みます。
- **マルチパートアップロード**: 大きなオブジェクトを複数のパートに分割し、並列にアップロードして、それぞれを独立に再試行し、最後に結合します。大きなファイルに使います(約100MBからの利用が推奨され、単一の`PUT`では5GBを超えると必須です)。SDKの転送マネージャーが自動で行います(boto3の`upload_file`、CLIの`aws s3 cp`)。未完了のアップロードは、中止されるまでストレージの料金がかかり続けるため、**未完了のマルチパートアップロードを中止する**ライフサイクルルールを追加してください。 マルチパートアップロードでのオブジェクトの最大サイズは 48.8 TiB です。
- **バージョニング**: バケットで有効にすると、上書きや削除のたびに古いバージョンが残ります。削除の場合は**削除マーカー**が追加され、前のバージョンを復元できます。バージョニングは誤った削除や上書きから守り、レプリケーションにも必要です。
- **ライフサイクルルール**: N日後に、オブジェクトを安いストレージクラス(たとえばS3 Standard-IA、Glacierクラス)へ自動的に**移行**し、**期限切れ**にし、古い非現行バージョンを期限切れにし、未完了のアップロードを中止します。
- **イベント通知**: S3は、オブジェクトの作成や削除のイベントをLambda、SQS、SNS、EventBridgeに送れます。ファイルが届いたときに処理を開始できます。
- **暗号化**は既定で有効です(SSE-S3)。SSE-KMSでは、キーの管理と監査証跡が得られます(セキュリティの章を参照)。
- **読み取る範囲を選ぶ**: `Range`ヘッダーを使うと、オブジェクトの一部だけを読めます。GetObject は 1 回の要求で 1 つのバイト範囲を読みます。S3 Select は対応するオブジェクト内のレコードを絞り込む機能で、すでに利用しているお客様が引き続き使えます。

### リレーショナルデータベース: RDSとAurora

Amazon RDSは、マネージドのリレーショナルエンジン(PostgreSQL、MySQL、MariaDB、Oracle、SQL Server、Db2)を動かします。**Amazon Aurora**は、AWSが開発したMySQLおよびPostgreSQL互換のエンジンで、3つのアベイラビリティゾーンにまたがる共有ストレージ、最大15個の読み取りレプリカ、高速なフェイルオーバーを備えます。どちらもバックアップ、パッチ適用、**Multi-AZ**による高可用性を提供します。**読み取りレプリカ**は読み取りをスケールさせます(非同期のレプリケーションのため、読み取りが少し古いことがあります)。開発者は次の点を扱います。

- **接続**: クライアントは、DNSエンドポイント、ユーザー、パスワード(またはIAMのデータベース認証、またはSecrets Managerのシークレット)を使います。パスワードはコードに入れないでください。
- **接続プーリング**: Lambdaの各実行環境は、それぞれ自分の接続を開きます。数百の同時実行環境があると、データベースの接続数の上限を使い果たすことがあります。**Amazon RDS Proxy**は接続のプールを維持し、そのプールを通してクライアントを多重化します。また、IAM認証を強制したり、フェイルオーバーの時間を短縮したりできます。
- **スキーマの変更とマイグレーション**は、アプリケーションの起動コードではなく、デプロイのパイプラインに属します。
- **Aurora Serverless**と**RDS Data API**を使うと、接続を管理せずにHTTPSでSQLを実行できます。Lambdaから使うと便利です。

### Amazon OpenSearch Service

Amazon OpenSearch Serviceは、マネージドの検索および分析エンジン(オープンソースのOpenSearchプロジェクト)です。JSONのドキュメントを**インデックス**に送り、全文検索、あいまい検索、フィルター、集計のクエリで検索します。検索ボックス、ログやメトリクスの分析、オブザーバビリティに使います。主要なデータベースとして使う**ものではありません**。派生データのストアとして使い、正となるシステムから同期させてください。たとえば、DynamoDB Streamsを読むLambda関数が、変更のたびにインデックスを更新する方法があります。アクセスはIAMで署名されたリクエスト、きめ細かなアクセス制御、VPC内への配置によって制限されます。

### データのライフサイクル

すべてのストアで、データのライフサイクルを計画してください。DynamoDBは**TTL**でアイテムを期限切れにし、S3は**ライフサイクル**ルールでオブジェクトを移行し期限切れにし、RDSは保持期間付きの**自動バックアップ**とスナップショットを使い、OpenSearchはインデックスのローテーションや**インデックスステート管理**で古いインデックスを削除します。

**書き込みの直後にレプリカから読むこと。** レプリケーションの遅延により、古いデータが表示されることがあります。自分の書き込みを確認する必要がある場合は、書き込み側から読んでください。

## 大きなオブジェクトは S3 に、メタデータは DB に置く

ポータルの流れは次のとおりです。

1. ブラウザが、APIにアップロード用のURLを要求します。APIは事前署名された`PUT`を返します。
2. ブラウザが、2GBのファイルをS3に直接アップロードします。
3. S3が`ObjectCreated`イベントを発行し、そのイベントがLambda関数を起動します。関数はテキストを抽出してOpenSearchにインデックスし、メタデータをAuroraに書き込みます。
4. 共有リンクは、もう1つの事前署名URLです。今回は`GET`で、有効期間は1時間です。

boto3で事前署名URLを作成します。

```python
import boto3
from botocore.config import Config

s3 = boto3.client("s3", config=Config(signature_version="s3v4"))

upload_url = s3.generate_presigned_url(
    "put_object",
    Params={"Bucket": "contracts-prod", "Key": "u42/contract-7.pdf",
            "ContentType": "application/pdf"},
    ExpiresIn=900,                      # 15 minutes
)

share_url = s3.generate_presigned_url(
    "get_object",
    Params={"Bucket": "contracts-prod", "Key": "u42/contract-7.pdf"},
    ExpiresIn=3600,                     # one hour
)
```

CLI v2を使えば、事前署名されたダウンロードリンクをすぐに作成できます。

```bash
aws s3 presign s3://contracts-prod/u42/contract-7.pdf --expires-in 3600
```

古いファイルを移動し、不要なものを整理するバージョニングとライフサイクルのポリシーを有効にします。

```bash
aws s3api put-bucket-versioning --bucket contracts-prod \
  --versioning-configuration Status=Enabled

aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod \
  --lifecycle-configuration '{
    "Rules": [{
      "ID": "age-out",
      "Status": "Enabled",
      "Filter": {"Prefix": ""},
      "Transitions": [{"Days": 365, "StorageClass": "GLACIER"}],
      "NoncurrentVersionExpiration": {"NoncurrentDays": 90},
      "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}
    }]
  }'
```

LambdaからRDS Proxy経由でAuroraに接続します。パスワードをコードに直接書かず、シークレットを使います(シークレットの章を参照)。接続はハンドラーの外側で作成して再利用し、接続数の管理はプロキシに任せます。

最後に、検索インデックスを同期させます。テーブルのストリームまたはS3のイベントで動く関数が、SigV4で署名されたリクエストを使って、OpenSearchの`_bulk`またはインデックスAPIを呼び出します。インデックスが失われた場合は、正となるシステムから再構築してください。

:::predict 大きなファイルを API Gateway と Lambda に通す代わりに S3 署名付き URL を使う理由はなぜですか。
限定された一時権限でクライアントから S3 へ直接アップロードでき、ペイロード制限や余計な計算コストを回避できるためです。
:::

:::warning 大容量メディア BLOB をトランザクション表に直接保存しない
- **大きなアップロードをAPI GatewayやLambdaを通して流すこと。** ペイロードの上限とコストのために失敗します。クライアントから事前署名URLやマルチパートアップロードを使ってください。
- **短期間の認証情報で署名された事前署名URL。** ロールのセッションが終わると、`ExpiresIn`より早くリンクが機能しなくなります。
- **共有のためにパブリックなバケットを使うこと。** 事前署名URLかCloudFrontの署名付きURLを使ってください。Block Public Accessは有効のままにします。
- **マルチパートアップロードを中止しないこと。** 残されたパートに料金がかかります。ライフサイクルルールを追加してください。
- **Lambdaの多数のインスタンスが直接RDSに接続すること。** 規模が大きくなると接続が枯渇します。RDS Proxyを使ってください。
- **OpenSearchを主要なストアとして使うこと。** 派生データです。正となるデータは別の場所に保持してください。
:::

:::exam-lens アクセスパターンに合った AWS データストアを選ぶ
- アクセスパターンとストアを対応させられるようにします。検索にはOpenSearch、リレーショナルの要件にはAuroraやRDSを選びます。
- S3のシナリオで、事前署名URL、マルチパートアップロード、バージョニング、ライフサイクルルールを正しく使えるようにします。
- LambdaによるRDSの接続枯渇の解決策として、RDS Proxyを見分けられるようにします。
- 読み取りレプリカは読み取りのスケーリングのため、Multi-AZは可用性のためであることを知っておきます。
- TTL、ライフサイクルルール、バックアップの保持期間を使って、データのライフサイクルを計画します。

重要なポイント:

- アクセスパターンからストアを選びます。DynamoDB、S3、RDSまたはAurora、OpenSearch、インメモリキャッシュがあります。
- 開発者にとってのS3の機能は、事前署名URL、マルチパートアップロード、バージョニング、ライフサイクル、イベントです。
- RDS Proxyは、サーバーレスのクライアントのために接続をプールします。レプリカは読み取りをスケールさせ、Multi-AZはフェイルオーバーを提供します。
- OpenSearchは、正となるデータから供給される検索エンジンです。
- すべてのストアに、保持とライフサイクルの計画が必要です。
:::
