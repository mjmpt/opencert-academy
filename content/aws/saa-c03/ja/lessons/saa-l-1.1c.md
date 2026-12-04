---
id: saa-l-1.1c
exam: saa-c03
lang: ja
title: "マルチアカウントセキュリティ：Organizations、SCP、Control Tower、Identity Center、フェデレーション"
summary: "Organizations、サービスコントロールポリシー、Control Tower、IAM Identity Center、およびディレクトリフェデレーションを使用して、多数の AWS アカウントに対するセキュリティ戦略を設計します。"
---

## シナリオ

あるフィンテック企業は、2 年間で AWS アカウント数が 3 個から 40 個に急増しました。各アカウントには独自の IAM ユーザーが存在します。コスト削減のために CloudTrail を無効にしたチームもあれば、未承認のリージョンで稼働しているアカウントもあり、監査チームは誰が何にアクセスできるかの一覧を取得できない状態です。CISO は、新しいアカウント作成時にガードレールが最初から適用され、社員がシングルサインオンでサインインでき、アカウント管理者を含めた全員に対して特定のアクションをブロックできる構造を求めています。

## 押さえておくべきこと

### なぜマルチアカウントにするのか

AWS アカウントは、権限、クォータ、請求、影響範囲（Blast Radius）を分離する最も強力な境界です。企業は環境別（本番、テスト）、ワークロード別、チーム別、機能別（セキュリティ、ロギング、共有サービス）にアカウントを分割します。1 つのアカウントで侵害やミスが起きても、別のアカウントには波及しません。代償は管理のオーバーヘッドであり、AWS Organizations、Control Tower、IAM Identity Center はそれを解消するために作られています。

### AWS Organizations

AWS Organizations を使うと、最上位に **管理アカウント** を置く 1 つの **組織** にアカウントを作成または招待して統合できます。アカウントは **組織単位（OU）** に配置でき、OU はネスト（階層化）できます。ルート、OU、またはアカウントにポリシーをアタッチすると、ポリシーは下位に継承されます。Organizations は一括請求も提供するため、1 つの支払アカウントが合算された請求を受け取り、アカウント全体でボリュームディスカウントが適用されます。Organizations はサービスコントロールポリシー、タグポリシー、バックアップポリシー、AI サービスオプトアウトポリシーなど複数のポリシータイプをサポートしています。

一般的な構成では、Security、Infrastructure、Workloads（配下に Prod と NonProd）、Sandbox、Suspended などの OU を設けます。管理アカウントにはワークロードを配置しないでください。請求と組織管理専用として維持します。

### サービスコントロールポリシー（SCP）

SCP は、メンバーアカウント内の IAM ユーザーとロールが利用できる最大権限に対するガードレールです。重要な特性は次のとおりです。

- SCP は権限を付与しません。アイデンティティには自身のポリシーでの許可と、SCP からのブロックがないことの両方が必要です。
- SCP はアカウントのルートユーザーを含む、メンバーアカウント内のすべてのプリンシパルに適用されます。管理アカウントには適用されません。
- サービスリンクロールには影響しません。
- 有効な権限は、ルートからアカウントまでの各階層にある SCP の共通部分（積集合）になります。
- 一般的な戦略は 2 つあります。**拒否リスト** 方式はデフォルトの `FullAWSAccess` ポリシーを維持し、明示的な拒否を追加します。**許可リスト** 方式は `FullAWSAccess` を削除し、許可するサービスのみを列挙します。拒否リスト方式の方が維持管理が容易です。

SCP の典型的な用途は、組織からの離脱のブロック、CloudTrail・GuardDuty・Config の無効化防止、`aws:RequestedRegion` を使ったリージョン制限、暗号化の必須化、アクセスキーを持つ IAM ユーザー作成の禁止などです。

### AWS Control Tower

Control Tower は、ベストプラクティスのブループリントを使用して **ランディングゾーン** と呼ばれるマルチアカウント環境をセットアップし、統制します。OU 構造、ログアーカイブアカウント、監査アカウントを作成し、アカウント全体で CloudTrail と Config を有効化し、IAM Identity Center をセットアップします。**コントロール**（旧称ガードレール）には、予防的（SCP またはリソースコントロールポリシーとして実装）、検出的（AWS Config ルールで実装）、プロアクティブ（CloudFormation フック）の 3 種類があります。**Account Factory** はベースラインに準拠した新しいアカウントをプロビジョニングします。自分で構築せずに統制されたベースラインが必要な場合は Control Tower を選択し、カスタム構造が必要でベースラインをコードで管理する場合は Organizations 単体を選択します。

### IAM Identity Center

IAM Identity Center は、従業員に AWS アカウントとアプリケーションへのシングルサインオンアクセスを提供するための推奨サービスです。Organizations の上位で動作します。ID ソースとして、組み込みの Identity Center ディレクトリ、Active Directory（AWS Managed Microsoft AD または AD Connector 経由）、または SCIM プロビジョニングを備えた SAML 2.0 対応の外部 ID プロバイダーを接続できます。次に、ポリシーのテンプレートである **許可セット** を作成し、許可セットを使ってユーザーまたはグループをアカウントに割り当てます。Identity Center は各ターゲットアカウントにロールを作成し、ユーザーはアクセスポータルまたは CLI（`aws sso login`）を通じて短期間の認証情報を取得します。

### フェデレーションとディレクトリサービス

企業のディレクトリにアイデンティティがすでに存在する場合はフェデレーションを使用します。主な選択肢は次のとおりです。

| ニーズ | 選択 |
|---|---|
| 多数のアカウントとアプリへの従業員アクセス | 企業の IdP または AD を連携した IAM Identity Center |
| 1 つのアカウント、既存の SAML IdP、Identity Center 未使用 | IAM SAML ID プロバイダーとグループごとのロール |
| AWS 上の Windows ワークロードに Active Directory が必要 | AWS Managed Microsoft AD（必要に応じてオンプレミス AD との信頼関係を構築） |
| データをコピーせずに既存のオンプレミス AD へサインインをプロキシ | AD Connector |
| 自社アプリの顧客のサインイン | Amazon Cognito（従業員アクセスとは別の課題） |

### アカウント間でのリソース共有

AWS Resource Access Manager（RAM）は、VPC サブネット、Transit Gateway アタッチメント、Route 53 Resolver ルール、License Manager 設定などのリソースをコピーすることなく、他のアカウントや OU と共有します。組織内での共有は一度有効化すれば招待は不要になります。共有サービスアカウントが VPC を所有してそのサブネットをワークロードアカウントと共有することで、各チームは自身が所有していないサブネット内にリソースを起動できます。

## 実際の仕組み

承認された 2 つのリージョン以外でのアクションをブロックし（グローバルサービスは例外）、セキュリティサービスが無効化されるのを保護する SCP の例です。これは Workloads OU にアタッチされます。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyOutsideApprovedRegions",
      "Effect": "Deny",
      "NotAction": ["iam:*", "organizations:*", "route53:*", "cloudfront:*", "support:*", "sts:*"],
      "Resource": "*",
      "Condition": {
        "StringNotEquals": { "aws:RequestedRegion": ["eu-west-1", "eu-central-1"] }
      }
    },
    {
      "Sid": "ProtectSecurityServices",
      "Effect": "Deny",
      "Action": ["cloudtrail:StopLogging", "cloudtrail:DeleteTrail", "guardduty:DeleteDetector", "config:StopConfigurationRecorder"],
      "Resource": "*"
    }
  ]
}
```

展開手順：

1. 管理アカウントで Control Tower を有効化し、ホームリージョンとガバナンス対象リージョンを選択します。
2. 既存のアカウントを新しい OU に移動（登録）して、ベースラインが適用されるようにします。
3. 企業の ID プロバイダーを IAM Identity Center に接続し、グループが同期されるように SCIM を有効化します。
4. 許可セット（ReadOnly、Developer、Admin）を作成し、グループをアカウントに割り当てます。
5. Sandbox OU でテストしたうえで、Workloads OU に SCP をアタッチします。誤った SCP はアカウント全体をロックアウトする可能性があります。
6. SSO アクセスを確認した後、古い IAM ユーザーを削除します。

## よくある落とし穴

- **SCP がアクセス権を付与すると期待すること。** SCP は制限するだけです。IAM での許可がなければ何も機能しません。
- **最初からルートに厳格な SCP をアタッチすること。** Sandbox OU でテストしてください。誤った拒否は配下のすべてをブロックします。
- **SCP が管理アカウントに適用されないことを忘れること。** 管理アカウントにはワークロードを置かないでください。
- **Identity Center ではなく各アカウントで IAM ユーザーを使うこと。** 認証情報と監査の手間が倍増します。
- **Cognito と Identity Center を混同すること。** Cognito はアプリケーションの顧客向けであり、Identity Center は従業員向けです。
- **必要なサービスが不足した許可リスト SCP を作ること。** 新しいサービスが静かに動作しなくなります。コンプライアンス体制で許可リストが必須でない限り、拒否リストを優先してください。

## 試験のポイント

- 組織全体のガードレールとして、OU と SCP を備えた Organizations を推奨します。
- 統制されたランディングゾーンには Control Tower を、新しいアカウントのプロビジョニングには Account Factory を選択します。
- 従業員の SSO には IAM Identity Center を選択し、適切なディレクトリオプション（Managed AD、AD Connector、外部 IdP）を選びます。
- 有効な権限を IAM ポリシーと SCP の共通部分として予測します。
- サブネットなどのリソースをコピーせずに共有するために RAM を選択します。

## まとめ

- 多数のアカウントにより分離が実現します。Organizations は構造、一括請求、ポリシーを追加します。
- SCP はルートを含むメンバーアカウント内のすべてのプリンシパルの権限上限を設定しますが、権限を付与することはありません。
- Control Tower は予防的、検出的、プロアクティブなコントロールを備えたランディングゾーンを構築して統制します。
- IAM Identity Center はアカウント横断で許可セットを用いた従業員向け SSO を提供します。
- 既存の ID システムに合致するディレクトリオプションを選択します。
- RAM は複製せずにアカウント間でリソースを共有します。
