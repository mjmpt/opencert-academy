---
id: soa-l-4.1
exam: soa-c03
exam_version: exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)
objective_ids:
- soa-4.1
lang: ja
title: IAM ID、パスワードポリシー、MFA の設定
summary: アカウントのパスワードポリシー、MFA の選択肢、信頼ポリシーと許可ポリシーを持つロール、リソースベースのポリシーを、ドキュメントに記載された既定値とともに解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_passwords_account-policy.html
  title: Setting an account password policy for IAM users
  checked: 2026-12-08
  expect:
  - password policy
  - Minimum password length
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_mfa.html
  title: Multi-factor authentication for AWS and IAM
  checked: 2026-12-08
  expect:
  - multi-factor authentication
  - Passkeys and security keys
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles.html
  title: IAM roles
  checked: 2026-12-08
  expect:
  - trust policy
  - temporary security credentials
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_condition-keys.html
  title: AWS global condition context keys
  checked: 2026-12-08
  expect:
  - aws:MultiFactorAuthPresent
  - aws:SourceIp
review:
  expert:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
セキュリティレビューで、finance アカウントの IAM ユーザーのうち 3 人に MFA デバイスが登録されていないことが分かりました。そのうちの 1 人のアクセスキーは 2 年間ローテーションされていません。さらに、契約社員が CI ジョブ用の長期的なアクセスキーを持っており、チームはこのジョブがロールを使うように変えたいと考えています。変更作業時間は今夜です。アカウントのパスワードルールを強化し、人間のユーザーに MFA を強制し、夜間の照合処理を止めずに契約社員のジョブをロールへ移す必要があります。

このレッスンでは、その作業で使う 4 つの制御を扱います。アカウントのパスワードポリシー、MFA、信頼ポリシーと許可ポリシーを持つロール、リソースベースのポリシーです。試験では、症状に合った制御を選び、ロールで済む場合は長期的な認証情報を避けることが求められます。
:::

## 押さえておくべきこと

### アカウントのパスワードポリシー

アカウントのパスワードポリシーは、そのアカウント内の IAM ユーザーに適用されます。最小の長さ、必要な文字の種類、パスワードの有効期限、パスワードの再利用の禁止といったルールを設定します。カスタムポリシーを設定しない場合、IAM ユーザーは AWS の既定のパスワードポリシーを満たす必要があります。ドキュメントに記載された既定値は、最小の長さが 8 文字、最大の長さが 128 文字で、4 種類の文字のうち 3 種類以上を含むことです。

変更が常に同じタイミングで反映されるとは限りません。最小の長さや文字の種類などの設定は、ユーザーが次にパスワードを変更するときに適用されます。ほかの設定はすぐに適用されます。また、過去に使った一定数のパスワードの再利用を禁止することもできます。パスワードポリシーは、ユーザーがパスワードを変更するまで古いパスワードを使い続けることを止めません。リセットが必要なアカウントには、強制リセットを計画してください。

このポリシーはアカウントの設定であり、MFA の代わりにはなりません。強いパスワードでも、フィッシングによって奪われる可能性があります。そのため、2 つ目の制御として MFA を使います。

### MFA の選択肢

AWS は複数の種類の MFA をサポートしています。現在の IAM ドキュメントでは、パスキーとセキュリティキー、仮想認証アプリケーション、ハードウェア TOTP トークンが挙げられています。ドキュメントでは、FIDO ベースの認証器は公開鍵暗号を使うため、可能な限りパスキーやセキュリティキーなどのフィッシング耐性のある MFA を推奨しています。

MFA はポリシーで必須にできます。よくあるパターンは、セッションに MFA がない場合にほとんどのアクションをブロックする拒否ステートメントです。条件キー `aws:MultiFactorAuthPresent` は、呼び出し元が MFA を使ってサインインしたかどうかを示します。拒否によってユーザーが締め出されないように、ユーザー自身が MFA デバイスを登録できるようにしておく必要があります。

### ロール、信頼ポリシー、許可ポリシー

IAM ロールには、分けて管理する必要がある 2 つのポリシーがあります。信頼ポリシーは、誰がロールを引き受けられるかを定めます。許可ポリシーは、ロールを引き受けた後に何ができるかを定めます。ロールはロールセッション用の一時的なセキュリティ認証情報を発行するため、長期的なアクセスキーは不要です。そのため、CI ジョブ、EC2 インスタンス、Lambda 関数はロールを使うべきです。

信頼ポリシーは、ロールに付与されたリソースベースのポリシーです。AWS アカウント、IAM ロール、サービスプリンシパルなどのプリンシパルを指定します。信頼ポリシーに呼び出し元が含まれていない場合、呼び出し元自身のポリシーで AssumeRole が許可されていても、`sts:AssumeRole` の呼び出しはアクセス拒否で失敗します。

### リソースポリシーとポリシーの条件

リソースポリシーは、S3 バケット、SQS キュー、KMS キーなど、リソース自体に付与されます。そのリソースに対して操作できるプリンシパルを指定します。1 つのアカウント内での呼び出しでは、ID ポリシーかリソースポリシーのどちらかがアクセスを許可すれば十分です。アカウントをまたぐ呼び出しでは、両方が許可する必要があります。

条件はステートメントの適用範囲を絞り込みます。よく使われるキーには、`aws:SourceIp`、`aws:SourceVpce`、`aws:PrincipalOrgID`、`aws:MultiFactorAuthPresent`、`aws:SecureTransport` があります。条件だけではアクセスは許可されません。許可や拒否が適用される条件を限定するだけです。

### 適切な制御の選び方

| 症状または目的 | 使う制御 | 理由 |
|---|---|---|
| ユーザーが弱い、または古いパスワードを再利用している | アカウントのパスワードポリシー | アカウント内のすべての IAM ユーザーにルールを適用する |
| コンソールへのサインインに 2 つ目の要素が必要 | MFA と、MFA がない場合の拒否 | 要素を追加し、ポリシーで強制する |
| ワークロードが鍵なしで AWS にアクセスする必要がある | 信頼ポリシーを持つ IAM ロール | 一時的な認証情報を発行する |
| 別のアカウントがバケットを読み取る必要がある | バケットのリソースポリシーと呼び出し元のポリシー | アカウントをまたぐアクセスには両方が必要 |
| オフィスのネットワークからのみアクセスを許可する | `aws:SourceIp` の条件 | 許可が適用されるタイミングを制限する |

## 実際の仕組み

まず、現在のパスワードポリシーを確認します。次のコマンドは、変更前に有効なルールを表示します。

```bash
aws iam get-account-password-policy
```

次に、セキュリティの基準に合うパスワードポリシーを設定します。再利用の禁止と有効期限は任意です。一部の値は次回サインイン時にパスワードの変更を強制するため、先にステージングアカウントで影響を確認してください。

```bash
aws iam update-account-password-policy \
  --minimum-password-length 14 \
  --require-uppercase-characters \
  --require-lowercase-characters \
  --require-numbers \
  --require-symbols \
  --allow-users-to-change-password \
  --max-password-age 90 \
  --password-reuse-prevention 12
```

続いて、ポリシーで人間のユーザーに MFA を強制します。以下のステートメントは、ユーザーが自分の MFA デバイスとパスワードを管理するのに必要なアクション以外をすべて拒否します。セッションに MFA がない場合に適用されます。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "AllowSelfMfaAndPassword",
      "Effect": "Allow",
      "Action": [
        "iam:CreateVirtualMFADevice",
        "iam:EnableMFADevice",
        "iam:ResyncMFADevice",
        "iam:ListMFADevices",
        "iam:ChangePassword",
        "iam:GetUser"
      ],
      "Resource": "*"
    },
    {
      "Sid": "DenyAllWithoutMfa",
      "Effect": "Deny",
      "NotAction": [
        "iam:CreateVirtualMFADevice",
        "iam:EnableMFADevice",
        "iam:ResyncMFADevice",
        "iam:ListMFADevices",
        "iam:ChangePassword",
        "iam:GetUser"
      ],
      "Resource": "*",
      "Condition": {
        "BoolIfExists": { "aws:MultiFactorAuthPresent": "false" }
      }
    }
  ]
}
```

契約社員のジョブをロールに移します。信頼ポリシーは、ビルドアカウントの CI ランナーロールがこのロールを引き受けることを許可します。許可ポリシーは、照合のための読み取りだけを許可します。以下のアカウント ID はドキュメント用のプレースホルダーです。

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": { "AWS": "arn:aws:iam::111122223333:role/ci-runner" },
    "Action": "sts:AssumeRole"
  }]
}
```

ロールを作成し、許可ポリシーを付与します。ジョブがロールで実行された後、古いアクセスキーを無効化して削除します。

```bash
aws iam create-role --role-name nightly-reconciliation \
  --assume-role-policy-document file://trust.json
aws iam put-role-policy --role-name nightly-reconciliation \
  --policy-name read-ledger --policy-document file://ledger-read.json
aws iam update-access-key --user-name contractor-ci \
  --access-key-id AKIAEXAMPLE0000000 --status Inactive
```

上記のアクセスキー ID はプレースホルダーです。実際のキー ID を、ランブックやチケットに記録しないでください。ジョブのホストから、同じロールベースの呼び出しで結果を確認します。ジョブが 1 サイクル分正常に実行されたら、キーを削除します。

:::warning よくある落とし穴
- **MFA の拒否を、MFA のセルフサービスの許可なしに追加すること。** ユーザーが自分自身を締め出し、デバイスを登録できなくなります。先に MFA の設定アクションを許可してください。
- **パスワードポリシーは既存のパスワードを変更しないことを忘れること。** ルールを強化した後は、リセットが必要なアカウントに対して強制リセットを行ってください。
- **間違ったプリンシパルを指定した信頼ポリシーを書くこと。** エラーは呼び出し元の権限の問題のように見えますが、修正点はロールの信頼ポリシーにあります。
- **`Allow` と `NotAction` を組み合わせたものを拒否として読むこと。** 効果と条件を合わせて確認してください。
- **ロールが動作した後も古いアクセスキーを有効なままにすること。** 無効化して削除するまで、そのキーは使えてしまいます。
- **条件がアクセスを許可すると期待すること。** 条件は既存の許可を絞り込むだけです。
:::

:::exam-lens 試験のポイント
- 症状に合った ID の制御を選ぶ。パスワードのルールにはパスワードポリシー、2 つ目の要素には MFA、ワークロードと CI ジョブにはロールを使う。
- 信頼ポリシー（誰が引き受けられるか）と許可ポリシー（ロールが何をできるか）を区別する。
- アカウントをまたぐリソースアクセスには、リソースポリシーと呼び出し元の ID ポリシーの両方で許可が必要であることを知っておく。
- `aws:MultiFactorAuthPresent` や `aws:SourceIp` などの条件を含むポリシーを読み、リクエストが許可されるかを予測できるようにする。
- ロールが代わりになったら、長期的なアクセスキーを削除する。
:::

```oca-lab
{
  "id": "iam-trust-audit",
  "title": "ロール引き受け失敗を解決する",
  "type": "branch",
  "start": "assume",
  "nodes": {
    "assume": {
      "prompt": "夜間の CI 実行が `sts:AssumeRole` で失敗するようになりました。呼び出し元のポリシーはこのアクションを許可していますが、対象ロールの信頼ポリシーが昨日編集されています。失敗の原因を最も適切に切り分ける確認はどれですか。",
      "choices": [
        {
          "label": "ロールの権限を管理者アクセスに拡大して、ジョブを再実行する。",
          "verdict": "avoid",
          "outcome": "権限を広げても信頼関係の問題は残り得ます。",
          "explain": "引き受け後の権限では信頼関係を成立させられません。権限の拡大はリスクを増やし、拒否されたプリンシパルの問題も解決しません。"
        },
        {
          "label": "CI ランナーの正確なロール ARN と、対象ロールの信頼ポリシーにあるプリンシパルを照合し、拒否イベントを確認する。",
          "verdict": "best",
          "outcome": "ロールを引き受けられる主体を切り分けられます。",
          "explain": "呼び出し元にはすでに ID ベースの許可があります。信頼ポリシーのプリンシパル不一致なら、引き受けが失敗する理由を直接説明できます。拒否イベントで、実際に STS を呼び出したプリンシパルも確認できます。",
          "next": "scope"
        }
      ]
    },
    "scope": {
      "prompt": "信頼ポリシーのプリンシパルが一致し、ジョブはロールを引き受けられるようになりました。照合作業に必要なのは 2 つの台帳テーブルへの読み取りアクセスだけです。変更を完了とするために、どの証拠を確認すべきですか。",
      "choices": [
        {
          "label": "そのロールでスケジュール済みタスクを実行し、想定した 2 件の読み取りと書き込みの拒否を確認してから、正常な実行サイクルの後に古いキーを無効化する。",
          "verdict": "best",
          "outcome": "必要な範囲でタスクが動作し、旧認証情報を廃止できます。",
          "explain": "必要なアクセスと境界の両方を確認できます。完全なジョブ実行で運用の継続性を検証してから認証情報を廃止できます。"
        },
        {
          "label": "予備として委託先のキーを有効なまま残し、`AssumeRole` の成功だけでロール移行を完了とする。",
          "verdict": "avoid",
          "outcome": "古いアクセス経路が残ります。",
          "explain": "セッションの成功だけではタスクが動作する証明にならず、有効なキーが長期認証情報として残ります。実際のジョブを検証し、キーを廃止してください。"
        }
      ]
    }
  }
}
```

:::predict CI ランナーのポリシーは `sts:AssumeRole` を許可し、ロールの権限には必要な読み取りアクションが含まれています。しかし、ジョブは `AssumeRole` で `AccessDenied` を受けます。最初に何を調べるべきでしょうか。
対象ロールの信頼ポリシーにあるプリンシパルと、実際の CI ランナーのロール ARN を照合します。信頼ポリシーは誰がロールを引き受けられるかを決め、ロールの許可ポリシーは引き受けた後に何ができるかを決めます。拒否イベントで実際の呼び出し元を確認し、必要なら信頼ポリシーだけを最小範囲で修正します。
:::

## まとめ

- アカウントのパスワードポリシーは、IAM ユーザーの長さ、文字の種類、有効期限、再利用のルールを設定します。既定の最小の長さは 8 文字です。
- MFA の選択肢には、パスキーとセキュリティキー、仮想認証アプリケーション、ハードウェア TOTP トークンがあります。フィッシング耐性のある方式が推奨されます。
- ロールは一時的な認証情報を発行します。信頼ポリシーは誰が引き受けられるかを、許可ポリシーはロールが何をできるかを制御します。
- リソースポリシーは、リソース自体でアクセスを付与します。アカウントをまたぐアクセスでは、両方の側が呼び出しを許可する必要があります。
- 条件は、許可や拒否が適用されるタイミングを絞り込みます。アクセスを付与するものではありません。
