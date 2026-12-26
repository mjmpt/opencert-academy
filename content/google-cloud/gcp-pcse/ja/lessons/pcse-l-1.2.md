---
id: pcse-l-1.2
exam: gcp-pcse
exam_version: English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)
objective_ids:
- pcse-1.2
lang: ja
title: サービスアカウントの管理
summary: デフォルトおよびユーザー管理のサービスアカウントを保護し、静的なサービスアカウントキーを排除し、有効期間の短い認証情報を発行し、Workload Identity Federationを構成してサービスアカウントの権限借用を強制します。
origin: ai-draft
sources:
- url: https://cloud.google.com/iam/docs/service-account-overview
  title: Service accounts overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - service account
  - default service accounts
- url: https://cloud.google.com/iam/docs/best-practices-for-managing-service-account-keys
  title: Best practices for managing service account keys (Google Cloud)
  checked: 2026-12-08
  expect:
  - service account keys
- url: https://cloud.google.com/iam/docs/create-short-lived-credentials-direct
  title: Create short-lived credentials for a service account (Google Cloud)
  checked: 2026-12-08
  expect:
  - short-lived credentials
- url: https://cloud.google.com/iam/docs/workload-identity-federation
  title: Workload Identity Federation (Google Cloud)
  checked: 2026-12-08
  expect:
  - workload identity federation
- url: https://cloud.google.com/iam/docs/service-account-impersonation
  title: Service account impersonation (Google Cloud)
  checked: 2026-12-08
  expect:
  - impersonation
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
本番の決済プロジェクトに対するセキュリティ監査で、4つの深刻なリスクが発見されました。1つ目は、すべてのCompute Engine VMがCompute Engineのデフォルトサービスアカウントを使用して実行されており、そのアカウントがプロジェクト全体で従来のEditorロール（`roles/editor`）を保持したままになっていることです。2つ目は、GitHub ActionsのCI/CDパイプラインが、3年前に作成されリポジトリシークレットとして保存されたダウンロード済みのJSONサービスアカウントキーを使用して認証していることです。3つ目は、5名の開発者がローカルでBigQueryクエリをテストできるように、各自のノートPCに別々のJSONキーをダウンロードしていることです。4つ目は、AWS上のワークロードがCloud Storageバケットにレポートを書き込む必要があり、チームが別の静的キーをエクスポートしようと計画していたことです。デプロイを壊すことなく、すべての指摘事項を是正する必要があります。
:::

## 押さえておくべきこと

### サービスアカウントの種類とデフォルトサービスアカウントの保護

**サービスアカウント**は、アプリケーション、VM、コンテナ、自動パイプラインがGoogle Cloud APIに対して認証するために使用する人間以外のGoogle Cloud IDです。すべてのサービスアカウントは、**ID**（リソースに対してIAMロールを付与する対象）と**リソース**（サービスアカウント自体に対してプリンシパルに`roles/iam.serviceAccountUser`や`roles/iam.serviceAccountTokenCreator`などのIAMロールを付与する対象）の両方として機能します。

Google Cloudでは、大きく分けて3種類のサービスアカウントが作成されます。

- **ユーザー管理のサービスアカウント**: 特定のワークロード用に作成するアカウントです（`payments-api@proj.iam.gserviceaccount.com`）。1つのアプリケーションが侵害されても別のアプリケーションが露出しないよう、1ワークロードにつき1サービスアカウントの原則に従ってください。
- **デフォルトサービスアカウント**: Compute Engine（`PROJECT_NUMBER-compute@developer.gserviceaccount.com`）やApp Engine（`PROJECT_ID@appspot.gserviceaccount.com`）などのサービスを有効にすると自動的に作成されます。従来、Compute EngineおよびApp Engineのデフォルトサービスアカウントには広範すぎる**Editor**ロール（`roles/editor`）が付与されていました。最新の組織では、組織ポリシー`iam.automaticIamGrantsForDefaultServiceAccounts`を強制してEditorの自動付与を停止し、既存のデフォルトアカウントからEditorを削除して、専用の最小権限ユーザー管理サービスアカウントに置き換えてください。
- **Google管理のサービスエージェント**: サービスがユーザーのリソースを操作できるようにGoogle Cloudサービスによって自動的に作成および管理されます（`service-PROJECT_NUMBER@compute-system.iam.gserviceaccount.com`）。ドキュメントで明示的に指示されない限り、サービスエージェントを削除したりバインディングを変更したりしないでください。

### サービスアカウントが必要なシナリオの特定

人間以外のワークロードがGoogle Cloudに認証する必要がある場合は、常にサービスアカウントを使用します。

- **Google Cloudコンピューティング上のアタッチされたID**: Compute Engine VM、Cloud Runサービス、Cloud Run関数、またはGKE Pod（Workload Identity Federation for GKE経由）に専用のユーザー管理サービスアカウントを直接アタッチします。ワークロードはインスタンスメタデータサーバーから有効期間の短いトークンを自動的に取得し、静的キーは一切不要です。
- **クロスクラウドまたは外部ワークロード**: キーをエクスポートする代わりに**Workload Identity Federation**を使用します。
- **特権昇格または職務分離**: 人間やパイプラインがサービスアカウントとして動作する一時的な権限を必要とする場合は、**サービスアカウントの権限借用**を使用します。
- **サービスアカウントを使用すべきでない場合**: 人間のエンジニアが認証情報を共有するための共有サービスアカウントを作成したり、`gcloud`ユーザー認証情報や権限借用が機能する場合に開発者のワークステーションへサービスアカウントキーを保存したりしないでください。

### サービスアカウントの作成、無効化、認可

サービスアカウントのライフサイクルは慎重に管理してください。

- **削除前に無効化する**: 古いサービスアカウントを削除する前に、**無効化**（`gcloud iam service-accounts disable`）してログで失敗がないか監視します。無効化は即座に元に戻せますが、削除するとワークロードが即座に停止し、30日以内に同じメールアドレスで別のアカウントが再作成された場合に曖昧さが生じます。
- **アタッチを認可する**: VMにサービスアカウントをアタッチしたり、そのサービスアカウントとして実行されるCloud Runサービスをデプロイしたりするには、デプロイするプリンシパルにそのサービスアカウントに対する`roles/iam.serviceAccountUser`（`iam.serviceAccounts.actAs`）が必要です。開発者がより高い特権を持つサービスアカウントをVMにアタッチしてメタデータトークンを読み取れないよう、`serviceAccountUser`はプロジェクト全体ではなくサービスアカウントリソースレベルで付与してください。

### サービスアカウントキーの保護、監査、緩和

ユーザー管理の**サービスアカウントキー**（JSON秘密鍵）は、有効期間の長いベアラ認証情報です。ソースコード、コンテナイメージ、またはノートPCから漏えいした場合、そのJSONファイルを保持する誰もが、キーが削除または無効化されるまでサービスアカウントとして認証できてしまいます。

Google Cloudのドキュメントでは、厳格な緩和策が示されています。

- **キーの作成とアップロードをブロックする**: フォルダおよび組織全体で組織ポリシーの制約`iam.disableServiceAccountKeyCreation`と`iam.disableServiceAccountKeyUpload`を強制します。
- **既存のキーを監査する**: `gcloud iam service-accounts keys list`でキーを一覧表示し、Cloud Monitoringの`Service Account Key Usage`指標やPolicy Intelligence（`Service Account Insights`）を検査して、未使用のキーやアクティブなキーの使用状況を特定します。
- **ローテーションして排除する**: ワークロードをアタッチされたサービスアカウント、Workload Identity Federation、または権限借用に移行したうえで、すべてのユーザー管理キーを無効化および削除します。なお、サービスアカウントのGoogle管理キーは内部に存在し自動的にローテーションされるため、ユーザーがダウンロードしたり管理したりすることはありません。

### 有効期間の短い認証情報とサービスアカウントの権限借用

**有効期間の短い認証情報**は、有効期間の長いJSONキーを、すぐに期限切れになるトークン（デフォルトは1時間、組織ポリシーで許可されている場合は最大12時間まで構成可能）に置き換えます。IAM Service Account Credentials API（`iamcredentials.googleapis.com`）は、4種類の有効期間の短い認証情報を発行します。

- **OAuth 2.0アクセストークン**（`generateAccessToken`）: Google Cloud API用の標準ベアラートークン（デフォルト有効期間3,600秒）。
- **OpenID Connect（OIDC）IDトークン**（`generateIdToken`）: Cloud Run、Cloud Functions、またはIAPで保護されたエンドポイントを呼び出すための署名付きJWT。
- **署名付きBLOBおよびJWT**（`signBlob`、`signJwt`）: 秘密鍵をダウンロードせずにCloud Storageの署名付きURLやドメイン全体の委任アサーションに署名するための機能。

**サービスアカウントの権限借用**により、認証された呼び出し元（人間の開発者または別のサービスアカウント）は、ターゲットサービスアカウントの有効期間の短い認証情報を取得できます。呼び出し元にはターゲットサービスアカウントに対する`roles/iam.serviceAccountTokenCreator`が必要です（プロジェクト全体には決して付与しないでください）。すべてのトークンリクエストは呼び出し元のIDとターゲットサービスアカウントの両方とともにCloud Audit Logsに記録されるため、キーを配布することなく個人の説明責任を完全に維持できます。

### Workload Identity Federation

**Workload Identity Federation**を使用すると、Google Cloud外部（AWS、Microsoft Azure、GitHub Actions、GitLab、Kubernetesクラスタ、またはオンプレミスのOIDC/SAML/SPIFFEシステム）で実行されているワークロードは、自身のネイティブIDトークンをGoogleの**Security Token Service（STS）**と交換して、有効期間の短いGoogle OAuth 2.0アクセストークンを取得できます。

構成パターンは2つあります。

- **直接リソースアクセス（サポートされている場合に推奨）**: Google Cloudリソース上のフェデレーションされた`principalSet://`または`principal://`識別子にIAMロールを直接付与します。サービスアカウントは一切不要です。
- **サービスアカウントの権限借用**: workload identity poolプリンシパルにGoogle Cloudサービスアカウントに対する`roles/iam.workloadIdentityUser`を付与し、外部ワークロードがSTSトークンを権限借用されたサービスアカウントのアクセストークンと交換できるようにします。ダウンストリームサービスがまだ直接フェデレーションプリンシパルをサポートしていない場合（`signBlob`による署名付きURLなど）にこれを使用します。

Google Cloud内のGKEワークロードには、**Workload Identity Federation for GKE**がKubernetes ServiceAccountをIAMサービスアカウント（またはフェデレーションプリンシパル）に直接バインドするため、Podが基盤となるCompute Engineノードのサービスアカウントを共有することはありません。

### サービスアカウント認証オプションの比較

| メカニズム | ワークロードの実行場所 | 静的キーの要否 | 一般的なトークン有効期間 | 主なIAM権限 |
|---|---|---|---|---|
| アタッチされたサービスアカウント | Compute Engine、Cloud Run、App Engine | 不要（メタデータサーバー） | 短期間で自動ローテーション | デプロイ時に`roles/iam.serviceAccountUser` |
| Workload Identity Federation for GKE | GKE Pod | 不要（GKEメタデータサーバー） | 短期間で自動ローテーション | `roles/iam.workloadIdentityUser` |
| Workload Identity Federation（外部） | AWS、Azure、GitHub Actions、OIDC/SAML | 不要（STSトークン交換） | 短期間（デフォルト1時間） | 直接ロールまたは`workloadIdentityUser` |
| サービスアカウントの権限借用 | 開発者ワークステーションまたはサービス | 不要（`iamcredentials`呼び出し） | デフォルト1時間（最大12時間） | `roles/iam.serviceAccountTokenCreator` |
| ユーザー管理JSONキー | レガシー外部システムのみ | 必要（漏えいリスク高） | 削除されるまで長期間有効 | `roles/iam.serviceAccountKeyAdmin` |

## 実際の仕組み

監査からの4つの指摘事項を順番に是正します。

まず、決済VM用の専用ユーザー管理サービスアカウントを作成し、Editorの代わりに最小権限を付与して、VM移行後にレガシーのデフォルトサービスアカウントを無効化します。

```bash
# Create a dedicated service account for the payments API VMs
gcloud iam service-accounts create payments-vm-sa \
  --display-name="Payments API VM Service Account" \
  --project=prod-payments-01

# Grant only the required Cloud SQL Client and Storage Object Viewer roles
gcloud projects add-iam-policy-binding prod-payments-01 \
  --member="serviceAccount:payments-vm-sa@prod-payments-01.iam.gserviceaccount.com" \
  --role="roles/cloudsql.client"

# Disable the legacy Compute Engine default service account after migration
gcloud iam service-accounts disable \
  123456789012-compute@developer.gserviceaccount.com \
  --project=prod-payments-01
```

2番目に、GitHub ActionsおよびAWSの静的キーを**Workload Identity Federation**に置き換えます。workload identity poolを作成し、GitHub組織リポジトリに制限されたOIDCプロバイダーを登録します。

```bash
# Create a workload identity pool for external CI/CD and cloud workloads
gcloud iam workload-identity-pools create ci-external-pool \
  --location="global" \
  --display-name="External CI and Cloud Pool" \
  --project=prod-payments-01

# Register GitHub Actions OIDC as a provider restricted to one org
gcloud iam workload-identity-pools providers create-oidc github-provider \
  --workload-identity-pool="ci-external-pool" \
  --location="global" \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository" \
  --attribute-condition="assertion.repository_owner == 'my-bank-org'" \
  --project=prod-payments-01

# Register AWS as a provider using the AWS account ID
gcloud iam workload-identity-pools providers create-aws aws-reports-provider \
  --workload-identity-pool="ci-external-pool" \
  --location="global" \
  --account-id="111122223333" \
  --project=prod-payments-01
```

`principalSet://`を使用してAWSのレポート用ロールにCloud Storageバケットへの直接アクセスを付与するか、`roles/iam.workloadIdentityUser`経由でバインドします。

3番目に、5つの開発者用JSONキーを排除します。非本番のBigQueryテストサービスアカウントに対してのみ開発者グループに`roles/iam.serviceAccountTokenCreator`を付与し、エンジニアに`gcloud`の権限借用を使用するよう指示します。

```bash
# Grant impersonation only on the specific service account resource
gcloud iam service-accounts add-iam-policy-binding \
  bq-tester@nonprod-payments-01.iam.gserviceaccount.com \
  --member="group:payments-devs@bank.example" \
  --role="roles/iam.serviceAccountTokenCreator" \
  --project=nonprod-payments-01

# Developer uses short-lived impersonated credentials locally
gcloud bq query --use_legacy_sql=false \
  --impersonate-service-account=bq-tester@nonprod-payments-01.iam.gserviceaccount.com \
  'SELECT count(*) FROM dataset.orders'
```

4番目に、既存のJSONキーを削除（`gcloud iam service-accounts keys delete`）し、新しい静的キーを作成できないよう組織ポリシー`constraints/iam.disableServiceAccountKeyCreation`を強制します。

:::predict Paymentsの変更チケットではVM移行が完了したとありますが、Cloud Audit Logsには古いデフォルトサービスアカウントが20分ごとにStorage APIを呼び出す記録が残っています。チームは今日そのアカウントを削除したいと言っています。安全な次の対応は何ですか？
残っている呼び出し元を特定し、そのワークロードを専用IDに移行するまでは、アカウントを利用可能な状態に保ちます。定期的なAPIアクティビティは、主要なVM移行が成功していても依存関係が残る直接的な証拠です。ログでprincipal、resource、caller contextを確認し、置き換え後の権限を検証してから、無効化後の状態を観察し、その後に削除します。
:::

### 分岐ラボ: 認証情報を段階的に置き換える

記録されたサービスアカウントの証拠を使い、レポートサービスを停止させずに長期有効な認証情報を削除する方法を判断してください。最初の判断は、利用実績が確認されたデフォルトIDについてです。次は、現在の業務上の根拠がない外部CIワークロードのリポジトリキーについてです。各分岐で証拠に基づいて判断し、ロールバック可能な確認点を残します。

```oca-lab
{
  "id": "pcse-1-2-credential-transition-branch",
  "type": "branch",
  "title": "2つのサービスIDに関する指摘を解決する",
  "prompt": "記録されたサービスアカウントの証拠を使い、各段階で安全な対応を選択してください。",
  "start": "vm-identity",
  "nodes": {
    "vm-identity": {
      "prompt": "VM移行チケットはクローズしていますが、ログにはデフォルトサービスアカウントが20分ごとにオブジェクトを読み取る記録があります。担当者は何をすべきですか？",
      "choices": [
        {
          "label": "監査記録で呼び出し元を追跡し、置き換えIDに必要なバケットアクセスだけを付与してから、廃止前にテストして状況を観察する。",
          "verdict": "best",
          "next": "ci-key",
          "outcome": "証拠を確認し、元に戻せる確認点を設けて依存関係を移行できます。",
          "explain": "アクティビティの時刻、principal、resourceが具体的な手掛かりです。最小権限の置き換えアクセスと観察期間により、削除前にワークロードが移行したか確認できます。"
        },
        {
          "label": "移行チケットがクローズしているため、デフォルトサービスアカウントを今すぐ削除する。",
          "verdict": "avoid",
          "outcome": "稼働中の依存関係が、明確な復旧経路なしに失敗する可能性があります。",
          "explain": "繰り返されるStorage API呼び出しは、移行完了という説明と矛盾します。古いアカウントを無効化または削除する前に、呼び出し元を特定して専用IDへ移してください。"
        }
      ]
    },
    "ci-key": {
      "prompt": "GitHubリポジトリに3年前のサービスアカウントキーがあります。ワークフローはOIDC ID tokenを要求でき、repository owner claimも利用できます。適切な是正策は何ですか？",
      "choices": [
        {
          "label": "JSONキーをローテーションし、同じワークフロー用に置き換えキーを別のrepository secretとして保存する。",
          "verdict": "avoid",
          "outcome": "長期有効な認証情報への露出パターンが残ります。",
          "explain": "ローテーションで認証情報の値は変わりますが、ワークフローがダウンロード可能なキーを保存する状態は変わりません。OIDCを利用できるため、フェデレーションで静的キーへの依存をなくし、repository conditionで信頼対象を限定できます。"
        },
        {
          "label": "承認済みrepository owner向けのconditionを持つWorkload Identity Federation providerを作成し、範囲を絞ったアクセスを付与してワークフローをテストした後、古いキーを失効させる。",
          "verdict": "best",
          "outcome": "ワークフローの送信元を制限したうえで、短期有効な外部IDと交換できます。",
          "explain": "利用可能なOIDC claimにより、フェデレーション可能なrepositoryを制限できます。制御された実行でマッピングとリソース権限を検証してから、ワークフローが依存しないよう露出した長期有効認証情報を失効させます。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **プロジェクトレベルで`serviceAccountUser`または`serviceAccountTokenCreator`を付与すること。** プロジェクトレベルの`serviceAccountUser`を持つユーザーは、そのプロジェクト内の任意の特権サービスアカウントをCompute Engine VMにアタッチしてトークンを抽出できてしまいます。これらのロールは必ず個別のサービスアカウントリソースにバインドしてください。
- **デフォルトサービスアカウントにEditorロールを残すこと。** `iam.automaticIamGrantsForDefaultServiceAccounts`が強制されていない限り、新しいプロジェクトはデフォルトのEditor付与を継承します。Editorを削除し、専用のサービスアカウントを使用してください。
- **Workload Identity FederationのOIDCプロバイダーで`attribute-condition`を省略すること。** 属性条件（GitHub Actionsに対して`assertion.repository_owner`を確認するなど）がないと、パブリックOIDC発行者上のすべてのユーザーがプールに対して認証を試みることができます。
- **最初に無効化せずサービスアカウントを即座に削除すること。** ドキュメント化されていないスクリプトがまだ使用している場合、削除すると本番環境が即座に停止します。まず無効化し、ログが静かになったことを確認してから削除してください。
- **複数のアプリケーション間で1つのサービスアカウントを共有すること。** 1つのマイクロサービスが侵害されると、攻撃者は共有IDに割り当てられたすべての権限を取得してしまいます。1つのワークロードにつき1つのサービスアカウントを作成してください。
:::

:::exam-lens 試験のポイント
- `iam.automaticIamGrantsForDefaultServiceAccounts`と専用のユーザー管理アカウントを使用して**デフォルトサービスアカウントを保護する**方法を把握する。
- 長期間有効な**サービスアカウントキー**を、**アタッチされたID**、**有効期間の短い認証情報**（`iamcredentials` API）、**サービスアカウントの権限借用**、または**Workload Identity Federation**に置き換える。
- `roles/iam.serviceAccountUser`（Compute Engine/Cloud Runへのアタッチ）、`roles/iam.serviceAccountTokenCreator`（権限借用および署名）、`roles/iam.workloadIdentityUser`（フェデレーション）の使い分けを理解する。
- 許可されていない外部テナントによるフェデレーションを防ぐために、`--attribute-condition`を使用してWorkload Identity Federationプロバイダーを制限する方法を把握する。
:::

## まとめ

- サービスアカウントはワークロード用のIDであると同時に、アクセスを厳密にスコープする必要があるIAMリソースでもあります。
- 組織ポリシーを強制して、デフォルトサービスアカウントへのEditorの自動付与を防止し、サービスアカウントキーの作成とアップロードを無効化します。
- 開発者のワークステーションにJSONキーをダウンロードする代わりに、`iamcredentials.googleapis.com`経由で有効期間の短い認証情報とサービスアカウントの権限借用を使用します。
- 外部ワークロード（AWS、Azure、GitHub Actions、オンプレミス）およびGKE PodにはWorkload Identity Federationを使用し、パブリックOIDC発行者には常に厳格な属性条件を組み合わせます。
- 検証中に変更を元に戻せる状態を保つため、未使用のサービスアカウントは削除する前に無効化します。
