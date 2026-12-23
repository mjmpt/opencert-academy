---
id: saa-l-1.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: ja
title: "転送中データの暗号化: TLS、ACM、キーローテーション、シークレット"
summary: "TLS と AWS Certificate Manager で転送中データを保護し、HTTPS を強制して、証明書の更新とシークレットのローテーションを管理します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
    title: "What is AWS Certificate Manager?"
    checked: 2026-12-23
    expect: ["certificate"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["rotat"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager?"
    checked: 2026-12-23
    expect: ["secrets manager", "rotation"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html
    title: "Blocking public access to your Amazon S3 storage"
    checked: 2026-12-23
    expect: ["block public access"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/acm/describe-certificate.html
    title: "Describe an ACM certificate with AWS CLI"
    checked: 2026-12-23
    expect: ["describe-certificate", "renewaleligibility"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/managed-renewal.html
    title: "Managed certificate renewal in AWS Certificate Manager"
    checked: 2026-12-23
    expect: ["managed renewal", "imported"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/export-public-certificate.html
    title: "Export an AWS Certificate Manager public certificate"
    checked: 2026-12-23
    expect: ["public certificate", "export"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/cnames-and-https-requirements.html
    title: "TLS certificate requirements for CloudFront"
    checked: 2026-12-23
    expect: ["us-east-1", "certificate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## シナリオ

ある SaaS ベンダーは Application Load Balancer と CloudFront を通じて HTTPS で顧客にサービスを提供しています。前四半期、開発者が手動でアップロードしていた証明書の有効期限が切れ、ログインページが 3 時間停止しました。またアプリケーションは非暗号化接続で RDS データベースと通信しており、データベースパスワードはリリース以来変更されていません。チームは自動更新される証明書、すべてのホップでの暗号化、ローテーションされるシークレットを求めています。

## 知っておくべきこと

### 転送中データの暗号化

転送中データは、ユーザーとエッジの間、各層の間、そしてオンプレミス拠点と AWS の間でネットワークを通過します。TLS（Transport Layer Security）は機密性、完全性、サーバー認証を提供します。次の 4 つの経路で暗号化を計画してください。

1. **クライアントからエッジ**: CloudFront、ALB、NLB（TLS リスナー）、API Gateway で HTTPS を使用する。
2. **エッジからオリジン**: CloudFront から ALB や S3 へ HTTPS で接続する。オリジンプロトコルポリシーを HTTPS のみに設定する。
3. **層間通信**: アプリからデータベースへ TLS で接続し、SQS や S3 へは HTTPS エンドポイント経由で通信する。
4. **ハイブリッドリンク**: Site-to-Site VPN（IPsec）はトラフィックを暗号化します。Direct Connect はプライベートですがデフォルトでは暗号化されないため、その上に VPN を重ねるか、対応する専用接続で MACsec を使用します。

### AWS Certificate Manager

ACM は AWS サービスで使用する X.509 証明書をプロビジョニング、保存、更新します。証明書の選択肢には以下があります。

| 種類 | 発行元 | 更新 | 利用可能な場所 |
|---|---|---|---|
| ACM 発行パブリック証明書 | Amazon 信頼の CA | 対象の DNS 検証済み証明書は自動更新 | CloudFront、ALB、NLB、API Gateway、App Runner などの統合サービス |
| インポート証明書 | 独自の CA またはベンダー | 手動で更新して再インポート | 同じサービスだが更新は手動 |
| プライベート証明書（AWS Private CA） | 独自のプライベート CA 階層 | ACM 発行のプライベート証明書はマネージド更新 | 内部ワークロード、デバイス、サービスメッシュ |

ACM のパブリック証明書は統合サービス向けには無料です。顧客管理インフラに証明書をインストールする必要がある場合は、リクエスト時に有料のエクスポート可能パブリック証明書オプションを選択します。ACM は対象の DNS 検証済みエクスポート可能証明書を更新できます。更新された証明書のサーバーへのインストールはデプロイパイプラインで行う必要があります。インポート証明書には別途更新・再インポート手順が必要です。人手なしで更新できるため、Route 53 の CNAME レコードを使った **DNS 検証** が推奨されます。CloudFront 用証明書は US East (N. Virginia) でリクエストする必要があります。リージョナル ALB 用証明書はロードバランサーと同じリージョンに必要です。

### 暗号化の強制

- **S3**: `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` と明示的 Deny を含むバケットポリシーで平文 HTTP をブロックする。
- **CloudFront**: ビューアープロトコルポリシーを「Redirect HTTP to HTTPS」または「HTTPS only」に設定する。
- **ALB**: ポート 80 の HTTP リスナーから 443 へリダイレクトし、古い TLS バージョンを無効化するセキュリティポリシーを設定する。
- **RDS**: SSL を必須とするパラメーター（PostgreSQL は `rds.force_ssl`、MySQL は `require_secure_transport`）を設定し、クライアントがサーバーを検証できるようリージョンの CA バンドルをダウンロードする。
- **API Gateway** と Lambda 関数 URL は HTTPS のみを受け付けます。

### キーと証明書のローテーション

KMS カスタマーマネージドキーでは、自動ローテーションによりスケジュールに従って新しいキーマテリアルが作成されます（デフォルトは毎年、90 日から 2,560 日の範囲で設定可能）。キー ID と ARN は変わらず、古いマテリアルも以前のデータ復号のために保持されます。自動ローテーションは KMS 生成マテリアルを持つ対称キーに適用されます。非対称キーは新しいキーを作成し呼び出し元やエイリアスを更新する手動ローテーションを行います。インポートマテリアルを持つ対象の対称キーは、新しいマテリアルのインポート後にオンデマンドローテーションをサポートします。AWS マネージドキーは毎年自動ローテーションされ、AWS 所有キーは AWS のスケジュールでローテーションされます。

### シークレット: Secrets Manager と Parameter Store

パスワードや API キーはコード、AMI、環境ファイルに置かないでください。**AWS Secrets Manager** は KMS で暗号化してシークレットを保存し、IAM およびリソースポリシーでアクセスを制御し、リージョン間でレプリケートして、対応マネージドローテーションまたは Lambda 関数でスケジュールローテーションを行います。Amazon RDS、Aurora、Redshift、DocumentDB 向けの組み込みローテーションテンプレートがあります。**Systems Manager Parameter Store** は設定とシークレットを String、StringList、SecureString（KMS）として保存でき、標準枠は無料ですがネイティブローテーションはありません。ローテーションとクロスリージョンレプリケーションが重要なら Secrets Manager、低コストでシンプルな設定なら Parameter Store を選んでください。

## 実践での構成方法

SaaS ベンダー向けの修正手順です。

1. DNS 検証を使って `app.example.com` 用のパブリック証明書を ACM にリクエストします。検証レコードを永続的に残すため、Route 53 で「Create records in Route 53」を選びます。
2. 証明書を ALB の HTTPS リスナーにアタッチします（CloudFront 用には `us-east-1` で 2 つ目の証明書を作成してアタッチします）。
3. CloudFront のビューアーポリシーを HTTPS リダイレクトに、オリジンポリシーを HTTPS のみに設定します。
4. RDS パラメーターグループで SSL 強制を有効にし、サーバー証明書を検証するようアプリの接続文字列を更新します。
5. データベースパスワードを Secrets Manager へ移行します。RDS テンプレートで 30 日ごとのローテーションを有効化し、認証情報変更時にアプリがシークレットを再取得するようにします。
6. インポート証明書向けに ACM の `DaysToExpiry` メトリクスを使う CloudWatch アラームを追加します。変更ウィンドウを閉じる前にフォローアップ担当者を割り当てます。

AWS CLI `describe-certificate` 例から適応しています。トレーニングアカウントの証明書 ARN に置き換え、その ARN に対する `acm:DescribeCertificate` 権限を持つ読み取り専用ロールを使用してください。クエリは証明書メタデータのみを返します。

```bash
aws acm describe-certificate \
  --region us-east-1 \
  --certificate-arn arn:aws:acm:us-east-1:111122223333:certificate/11111111-2222-4333-8444-555555555555 \
  --query 'Certificate.{Domain:DomainName,Type:Type,Status:Status,Expires:NotAfter,Renewal:RenewalEligibility}' \
  --output json
```

有効期限を記録し、実際に CloudFront ディストリビューションへアタッチされた証明書 ARN と比較します。オリジンリスナーは対象リージョンで別途確認してください。別発行元のパブリック証明書は ACM 上で `ISSUED` と表示されていても、ACM マネージド更新の対象外である場合があります。どちらの場合も証明書インベントリと有効期限アラートが有用です。

トレーニングのリハーサルで、公開ビューアー確認は通ってもサービスからデータベースへのプローブがサーバー名検証不可と報告することがあります。既存リスナーを維持したまま、データベースクライアントに正しい RDS エンドポイントと信頼バンドルを設定してください。アプリフリート全体で TLS 必須を有効化する前に、アプリサブネットからプローブを再実行します。

## よくある落とし穴

- **証明書を手動でアップロードする。** 有効期限切れを起こします。DNS 検証付きの ACM パブリック証明書を使ってください。
- **CloudFront 証明書を誤ったリージョンでリクエストする。** US East (N. Virginia) である必要があります。
- **発行時のエクスポートオプションを見落とす。** 自己管理サーバーには事前にエクスポート可能証明書を選ぶか、ACM 統合リスナーを使います。
- **Direct Connect が暗号化されていると思い込む。** プライベートではありますが暗号化されていません。
- **データベースパスワードをハードコードする。** 再デプロイなしではローテーションできません。Secrets Manager を使ってください。
- **ローテーション後のクライアント更新を忘れる。** アプリはシークレットを永久にキャッシュせず再取得する必要があります。

## 試験の焦点

- マネージド証明書に ACM を選び、CloudFront のリージョンルールを押さえる。
- エッジ、S3 ポリシー、データベース接続で HTTPS を強制する。
- ハイブリッドリンクに暗号化を追加する（Direct Connect 上の VPN）。
- 自動ローテーションなら Secrets Manager、単純な設定なら Parameter Store を選ぶ。
- KMS の自動ローテーションと手動ローテーションを区別する。

## まとめ

- クライアントからエッジ、エッジからオリジン、層間、ハイブリッドリンクのすべてのホップを暗号化する。
- ACM は統合サービス向けの証明書を発行・更新し、DNS 検証で更新を自動化する。
- リスナールール、ビューアーポリシー、`aws:SecureTransport`、データベースパラメーターで TLS を強制する。
- KMS カスタマーマネージドキーは自動ローテーション可能。非対称キーは手動置換が必要。対象のインポート対称キーはオンデマンドローテーション対応。
- Secrets Manager はシークレットをローテーション・レプリケートし、Parameter Store は軽量でネイティブローテーションなし。
- 暗号化が必要な場合、Direct Connect には追加レイヤーが必要。
