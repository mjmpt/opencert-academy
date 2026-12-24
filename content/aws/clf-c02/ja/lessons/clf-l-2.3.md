---
id: clf-l-2.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.3]
lang: ja
title: "アクセス管理: IAM user、role、policy、root user、IAM Identity Center"
summary: "AWS アカウントの権限管理、root user の保護、IAM policy と一時認証情報による最小権限、workforce SSO、credential report の確認方法を解説します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS documentation)"
    checked: 2026-11-24
    expect: ["temporary credentials", "least-privilege", "MFA"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_root-user.html
    title: "AWS account root user (AWS documentation)"
    checked: 2026-11-24
    expect: ["root user"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center? (AWS documentation)"
    checked: 2026-11-24
    expect: ["IAM Identity Center"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["rotate"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "identity-based policies"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:putobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html
    title: "Generate credential reports for your AWS account"
    checked: 2026-12-23
    expect: ["credential report", "generated within the past four hours"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/iam/get-credential-report.html
    title: "AWS CLI command reference: get-credential-report"
    checked: 2026-12-23
    expect: ["base64-encoded", "generatedtime"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html
    title: "Revoke user access in IAM Identity Center"
    checked: 2026-12-23
    expect: ["permission set assignments", "revoke user access"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
    title: "Rotate AWS Secrets Manager secrets"
    checked: 2026-12-23
    expect: ["automatic rotation", "rotation by lambda function"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_identity-vs-resource.html
    title: "Identity-based policies and resource-based policies"
    checked: 2026-12-24
    expect: ["Identity-based policies are attached", "Resource-based policies are attached", "both accounts"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic_policy-eval-basics.html
    title: "Policy evaluation for requests within a single account"
    checked: 2026-12-24
    expect: ["explicit deny in any", "same account"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 監査前のアクセス是正
あるマーケティング会社では、創業者のメールアドレスで AWS アカウントを作成して以来、全員が同じ **root user** のパスワードを共有しています。夜間レポート用スクリプトは共有文書に貼り付けた長期 access key を使い、契約が終了した委託先もログイン情報を知っています。来月の顧客レビューまでに root を保護し、従業員のサインインを **AWS IAM Identity Center** に集約し、スクリプトを **IAM Role の一時認証情報**へ移し、残る秘密情報を **AWS Secrets Manager** で管理する必要があります。
:::

## IAM の基本要素と root user の保護

- **AWS account root user** はアカウント作成時に作られる ID です。通常のユーザーやロールのポリシーから権限を得るのではありません。root の認証情報を保護し、サインインに MFA を設定して、root が必要な作業だけに使います。AWS Organizations ではメンバーアカウントの root アクセスを一元管理できます。
- **IAM Identity Center** は人の業務アクセス向けです。Microsoft Entra ID や Okta などの ID プロバイダーと連携し、複数 AWS アカウントへの SSO と、アカウントロール経由で付与する **permission set** を提供します。退職・契約終了時は割り当てを外し、セッション期限前に止める必要があれば公式の失効手順も実施します。
- **IAM Role** は EC2、Lambda、フェデレーションユーザーやアカウント間アクセスに一時認証情報を提供します。アプリケーション内やサーバー上に長期 access key を置かずに済みます。
- **IAM User と Group** はアカウント内の長期 ID です。個人ごとに重複したポリシーを付けるより IAM Group に付け、フェデレーションやロールで足りる場合は IAM User を避けます。
- **IAM policy** は許可・拒否する要求を表す JSON 文書です。`Effect`、`Action`、`Resource`、`Condition` などを指定します。評価は暗黙的 Deny から始まり、適用範囲内の Allow が許可を与えます。一致する明示的 Deny は Allow より優先されます。
- **Secrets Manager と Systems Manager Parameter Store** は用途が異なります。Secrets Manager はデータベース認証情報などの秘密を保存し、ローテーションを構成できます。Parameter Store はアプリ設定値や単純な秘密情報を保存できます。

## IAM 最小権限評価の演習

`reporting_lambda_role` のルールを切り替えてください。開始時にはキャンペーンオブジェクトを削除できる古い Allow が有効です。完了時には、既知の入力オブジェクトを読み、既知の出力オブジェクトを書き込める一方、入力を削除したりソースバケットを一覧したりできない状態にします。この演習は同一ロールに適用される一致ルールを評価します。Condition、permissions boundary、組織ポリシー、bucket policy は評価対象ではありません。

```oca-lab
{
  "id": "clf-l-2-3-iam-policy",
  "type": "policy",
  "title": "AWS IAM の最小権限と明示的 Deny の評価",
  "prompt": "Lambda ロールが campaigns/q4.csv を読み、reports/q4.csv に書き込み、入力オブジェクトを削除せず、ソースバケット一覧も取得できないように、必要最小限のルールを有効にしてください。",
  "trademark": "Simulated AWS IAM policy exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "rules": [
    {
      "id": "iam-lambda-read-campaign",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-lambda-write-reports",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "enabled": false
    },
    {
      "id": "iam-lambda-broad-delete-legacy",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-explicit-deny-delete-campaign",
      "effect": "DENY",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Lambda ロールが agency-campaign-data を読み取る",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "ALLOW",
      "explain": "明示的な Allow がソースキャンペーンのオブジェクト読み取りを許可します。"
    },
    {
      "label": "Lambda ロールが agency-reports に書き込む",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "expect": "ALLOW",
      "explain": "ロールが完成レポートを書き込めるよう iam-lambda-write-reports を有効にします。"
    },
    {
      "label": "Lambda ロールが agency-campaign-data に s3:DeleteObject を試みる",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "DENY",
      "explain": "iam-explicit-deny-delete-campaign を有効にするか、以前の Allow を無効にします。明示的 Deny は常に Allow より優先されます。"
    },
    {
      "label": "Lambda ロールがソースバケットの一覧取得を試みる",
      "subject": "reporting_lambda_role",
      "action": "s3:ListBucket",
      "resource": "arn:aws:s3:::agency-campaign-data",
      "expect": "DENY",
      "explain": "処理側は既知のオブジェクトキーを読みます。バケット単位の ListBucket を許可するルールはありません。"
    }
  ]
}
```

## S3 の対象を絞った identity policy を作る

AWS の [Amazon S3 identity policy の例](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html)で、各アクションに対応するリソース種別を確認します。ベンダー例にはバケット単位とオブジェクト単位の権限が含まれます。このレポート処理では、ジョブ設定から両方のオブジェクトキーを受け取るため、バケット内を検索しません。指定したオブジェクトだけにアクセスを付け、バケット操作は省きます。以下は同一 AWS アカウント内の例で、追加の KMS 権限を要しない通常のオブジェクトを想定しています。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    },
    {
      "Effect": "Allow",
      "Action": "s3:PutObject",
      "Resource": "arn:aws:s3:::agency-reports/reports/q4.csv"
    }
  ]
}
```

この権限を Lambda の実行ロールに付けます。別途、trust policy で Lambda サービスがロールを引き受けられるようにします。信頼関係は「誰が認証情報を得られるか」、permissions policy は「引き受けた後に何ができるか」を定めます。不要になった古い delete 許可は削除します。移行中に対象入力への `s3:DeleteObject` を明示的に Deny すれば、対応する Allow より優先されます。バケット一覧や無関係なオブジェクト読み取りも検証し、求めた権限に限定されていることを確認します。

## 人のアクセスと有効なセッションを別々に扱う

分析担当と運用担当には、それぞれの作業チケットに沿った permission set を付与します。レポートを見る分析担当に Lambda のデプロイ権限は不要かもしれません。委託先の契約終了時にはロールを引き受けられる割り当てを外します。緊急時にセッションを早期終了する場合は、IAM Identity Center の[アクティブセッション失効手順](https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html)に従います。上流 ID プロバイダーで ID を無効化しても、発行済み AWS role session の権限が直ちに消えるとは限りません。新しいセッションを取得できないことと、既存セッションへの対応を別々に確認します。

架空のサインインアクションを許可する identity policy を作っても、開発者を root user に昇格させることはできません。日常的な root 利用をなくすには、作業を割り当て済みのロールへ移し、root のサインインと復旧を保護します。root の復旧手順はアカウントチームが管理します。通常の管理者は個別の ID で作業し、CloudTrail で実行主体を追跡できる状態にします。

## IAM Credential Report でアカウント認証情報を監査する

レポート用スクリプトを移行した後、AWS の[credential report 手順](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html)で古い IAM user とキーの状態を確認します。新しいレポートが必要なら、権限を持つ運用担当に生成を依頼します。次の例は既存レポートを取得するものです。承認済みの監査ディレクトリで実行します。

```bash
aws iam get-credential-report --query Content --output text | base64 --decode > credential-report.csv
```

`get-credential-report` は Base64 エンコードされた CSV を返します。レポートにはパスワード状態、MFA 状態、IAM user ごとの先頭 2 個の access key に関する情報などが含まれます。直近 4 時間以内に生成されたレポートは AWS が再利用する場合があります。認証情報を変更した証拠として使う前に生成時刻と変更時刻を照合します。レポート外のサービス固有認証情報やキーは、別途確認してください。IAM Identity Center の割り当てとセッションも、このアカウント credential report とは別に監査します。

パスワードが必要な場合は、利用するサービスと読み取り・ローテーション担当を特定します。例えばデータベース認証情報を必要とするアプリは、ロールを使って Secrets Manager から値を取得できます。対応するローテーション方式を設定し、変更後もアプリが再接続できることを確認します。秘密を保存するだけでは、データベース側の認証情報は自動で変更されません。

:::predict 確認前に予測する: IAM user が 2 つの IAM Group に属しています。Group A は全バケットへの `Allow s3:*` を付け、Group B は `arn:aws:s3:::agency-campaign-data/*` に対する `Deny s3:DeleteObject` を付けています。この user は agency-campaign-data 内のオブジェクトを削除できますか。
**できません。** IAM の評価では、どのポリシーや group が Allow を付けたかにかかわらず、**明示的 Deny は常に明示的 Allow より優先**されます。
:::

:::warning IAM 試験で混同しやすい点
- EC2 やアプリのコードに access key を埋め込むのではなく、IAM Role を付けて短期間の一時認証情報を取得します。
- 従業員ごとに全 AWS アカウントで IAM user を重複作成するのではなく、IAM Identity Center で workforce SSO を一元化します。
- Secrets Manager と KMS を混同しないでください。AWS KMS は暗号化キーを管理し、AWS Secrets Manager は秘密を保管して認証情報のローテーションを構成できます。
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.3) の確認点
- root user を保護し、MFA を有効にし、access key を作らず、root が必要な作業だけに使います。
- 一時認証情報を優先します。EC2、Lambda、アカウント間には IAM Role、人の workforce SSO には IAM Identity Center を使います。
- 評価の順序は、暗黙的 Deny が既定、適用される Allow が許可、明示的 Deny が常に優先です。
- データベース認証情報や API secret の保存と自動ローテーションには AWS Secrets Manager を選びます。
:::

## identity policy、resource policy、role trust を比較する

identity-based policy は IAM user、group、role に付け、その ID が行える要求を定めます。resource-based policy は S3 bucket などのリソースに付け、どの principal がどのアクションを行えるかを定めます。IAM Role には trust policy もあります。これは `sts:AssumeRole` を呼び出せる principal を示すリソースポリシーであり、role の permissions policy とは別です。一時認証情報を得るには許可された信頼経路が必要で、その後にサービス操作の権限も必要です。

次の架空の同一アカウント bucket policy は、指定入力オブジェクトの読み取りを role に許可し、TLS を使わない S3 要求をバケットとオブジェクトに対して拒否します。読み取り Allow を加えても、他の適用ポリシーによる権限が取り消されるわけではありません。一致する明示的 Deny が Allow に優先します。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyRequestsWithoutTLS",
      "Effect": "Deny",
      "Principal": "*",
      "Action": "s3:*",
      "Resource": [
        "arn:aws:s3:::agency-campaign-data",
        "arn:aws:s3:::agency-campaign-data/*"
      ],
      "Condition": { "Bool": { "aws:SecureTransport": "false" } }
    },
    {
      "Sid": "AllowReportRoleReadInput",
      "Effect": "Allow",
      "Principal": { "AWS": "arn:aws:iam::111122223333:role/reporting_lambda_role" },
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    }
  ]
}
```

この例の Lambda と 2 つのバケットは同一アカウントです。role の identity policy は 1 つの入力 key に `s3:GetObject`、1 つのレポート key に `s3:PutObject` を許可し、`s3:ListBucket`、delete、wildcard は含みません。bucket policy はリソース側の制限や明示的 Deny を加えられますが、Allow を 1 つ加えただけでは他の適用ポリシーに広い権限があった場合に最小権限にはなりません。アカウント間アクセスでは、principal 側アカウントとリソース側アカウントの両方で認可が必要です。どの場合も一致する明示的 Deny が Allow より優先します。

Lambda function 用の代表的な trust policy は Lambda service principal だけを指定し、access key や password を含みません。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": { "Service": "lambda.amazonaws.com" },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

role permissions policy は前の 2 オブジェクト用 identity policy とは別に保持します。trust statement は「誰がこの role を取得できるか」、`s3:GetObject` と `s3:PutObject` は「引き受けた後で何ができるか」を示します。デプロイ担当は、function に設定された execution role と trust principal を確認してから S3 権限を調べます。role を引き受けられなければ、S3 権限の評価より前に処理が失敗します。

読み取り専用の確認では、role、付与された managed policy、resource policy を個別に点検します。role の詳細には trust relationship があり、付与済み managed policy と inline policy には role の権限が示されます。S3 bucket policy はリソース側の情報です。アクションと ARN を正確に比較します。`s3:ListBucket` は bucket ARN、`s3:GetObject`、`s3:PutObject`、`s3:DeleteObject` は object ARN に適用されます。JSON として妥当でも、権限範囲が広すぎたり ARN が間違っていたりすることがあります。

従業員には IAM Identity Center の permission set で AWS account access をロール経由で割り当て、workforce federation を一元化します。permission set は workload execution role と同じものではありません。担当者の職務には permission set、EC2 や Lambda などの workload には一時認証情報を使う role を選びます。契約終了時は割り当てを外し、すでに発行された session には公式の失効手順で対応します。上流ユーザーを無効にしたことだけで、発行済み session が終了した証拠にはなりません。

credential report は IAM user の password と access key の棚卸しに役立ちますが、IAM Identity Center の割り当て、role trust、S3 bucket policy の確認には代わりません。権限があれば IAM のレポート API から生成・取得できますが、AWS が新しいレポートを再利用することもあるため、最近の変更を証明する前に timestamp を確認します。アカウントの認証状態を含むため、承認済み監査場所に保管します。秘密値や実キーを教材、端末fixture、チケットへ記載しないでください。
