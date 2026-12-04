---
id: ace-l-4.2b
exam: gcp-ace
lang: ja
title: "偽装、Workload Identity Federation、およびキーレス認証"
summary: "CI/CD、他のクラウド、GKE ポッドのサービス アカウント キーを偽装と Workload Identity Federation に置き換えます。"
---

## シナリオ

GitHub Actions パイプラインは、リポジトリ シークレットとして保存されているサービス アカウント キーを使用して Google Cloud にデプロイされます。キーは 2 年前に作成されたもので、本番環境に対する Editor ロールを持っています。別のチームは、Cloud Storage バケットを読み取る必要があるサービスを AWS で実行しています。また、プラットフォーム エンジニアは、キーを保持せずに Terraform をデプロイメント サービス アカウントとして実行したいと考えています。3 つすべてをキーレス認証に移行します。

## 押さえておくべきこと

### なぜキーレスなのか

キーはマシンの長期間有効なパスワードです。ファイルを保持している人は誰でも、どこからでもサービス アカウントになります。第 2 要素はなく、多くの場合、有効期限もありません。代替手段では、ID の証明後に発行され、数分から 1 時間で期限切れになる **有効期間の短い認証情報** が提供されます。有効期限が切れた認証情報は、密かに盗まれて数か月後に再利用することができません。

### サービスアカウントのなりすまし

**偽装**により、プリンシパルは有効期間の短いアクセス トークンを要求することにより、サービス アカウントとして機能できます。呼び出し元には、ターゲット サービス アカウントの `roles/iam.serviceAccountTokenCreator` (または `iam.serviceAccounts.getAccessToken` などの特定のアクセス許可) が必要です。監査ログには呼び出し元とサービス アカウントの両方が表示されるため、説明責任に役立ちます。これは、特権タスクを実行する場合に推奨される方法です。ユーザーには永続的なアクセス許可がほとんどなく、必要な場合にのみデプロイヤー アカウントになりすます。

利点: キーが漏洩することがなく、個人自身の ID が記録され、IAM 条件によってアクセスを制限でき、トークン作成者のロールを取り消すとアクセスが即座に削除されます。関連する概念として **委任チェーン** があります。これは、あるサービス アカウントが別のサービス アカウントを偽装するもので、使用は控えめにします。

### Workload Identity フェデレーション

**Workload Identity Federation**を使用すると、Google Cloud 外部のワークロードが独自の ID プロバイダからの認証情報で認証され、有効期間の短い Google トークンと交換できるようになります。**ワークロード ID プール**は外部 ID を保持し、その中の**プロバイダー**は 1 つの ID ソース (AWS、Azure、OIDC プロバイダー (GitHub、GitLab、Kubernetes) または SAML プロバイダー) を信頼します。**属性マッピング**は外部トークンから Google 属性にクレームをコピーし、**属性条件**は受け入れられる外部 ID を制限します (特定の GitHub リポジトリとブランチのみなど)。その後、フェデレーション ID はリソース上でロールを直接受け取るか、サービス アカウントになりすまします。

### GKE 向け Workload Identity Federation

GKE 内では、同じ考え方により、Kubernetes サービス アカウントが IAM プリンシパルを表します。ポッドは、キー ファイルなしで Google API にアクセスできます。IAM ロールは、プロジェクト、名前空間、および Kubernetes サービス アカウントに名前を付けるプリンシパル識別子に付与されます。Autopilot クラスターではこれが有効になっています。標準クラスターの場合は、クラスターとノード プールでこれを有効にします。

### Workforce Identity フェデレーション

上記とは異なり、**Workforce Identity Federation** を使用すると、人間のユーザーは Microsoft Entra ID や Okta などの外部 IdP から Google アカウントなしで Google Cloud にログインできます。ここで言及すると、2 つの名前が区別されます。Workload Federation はマシン用であり、Workforce Federation は人用です。

### ワークロードが使用する ID の確認

ワークロードが「アクセス許可が拒否されました」になった場合は、まずワークロードがどの ID として実行されているかを確認します。Compute Engine では、インスタンスの詳細に、接続されたサービス アカウントが表示されます。Cloud Run では、サービスのリビジョン設定でそれが表示されます。Workload Identity Federation を使用する GKE で、Kubernetes サービス アカウントのマッピングを確認します。次に、そのプリンシパルと権限に対してポリシー トラブルシューティング ツールを使用します。多くのアクセス チケットは、意図した ID ではなくデフォルトの ID をワークロードが使用していることが原因で発生しています。

## 実際の仕組み

キーを使用せずに、偽装を通じて Terraform をデプロイヤ アカウントとして実行します。

```bash
gcloud iam service-accounts add-iam-policy-binding \
  tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com \
  --member="group:platform-engineers@retail.example" \
  --role="roles/iam.serviceAccountTokenCreator"

gcloud auth application-default login
export GOOGLE_IMPERSONATE_SERVICE_ACCOUNT=tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com
terraform plan
```

またはコマンドごと: `gcloud storage ls --impersonate-service-account=tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com`。

GitHub Actions のフェデレーションをセットアップします。プールとプロバイダーを作成し、それを 1 つのリポジトリに制限し、その ID がデプロイヤを偽装できるようにします。

```bash
gcloud iam workload-identity-pools create github-pool --location=global --display-name="GitHub"

gcloud iam workload-identity-pools providers create-oidc github-provider \
  --location=global --workload-identity-pool=github-pool \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository" \
  --attribute-condition="assertion.repository=='retail/infra'"

gcloud iam service-accounts add-iam-policy-binding \
  tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com \
  --role="roles/iam.workloadIdentityUser" \
  --member="principalSet://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/github-pool/attribute.repository/retail/infra"
```

次に、ワークフローは、シークレットを保存せずに、プロバイダー名とサービス アカウントを使用して認証します。

```yaml
permissions:
  id-token: write
  contents: read
steps:
  - uses: google-github-actions/auth@v2
    with:
      workload_identity_provider: projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/github-pool/providers/github-provider
      service_account: tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com
```

プール内に AWS プロバイダーを作成し、一致する AWS ロールがリーダー サービス アカウントを偽装できるバインディングを作成することで、AWS ワークロードに 1 つのバケットへの読み取りアクセスを付与します。クライアントの認証情報構成ファイルを生成します。

```bash
gcloud iam workload-identity-pools create-cred-config \
  projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/aws-pool/providers/aws-provider \
  --service-account=reader@ecom-data-dev-4823.iam.gserviceaccount.com \
  --aws --output-file=aws-wif-config.json
```

このファイルには秘密は含まれておらず、AWS 認証情報を交換する方法に関する指示のみが含まれています。GKE ポッドの場合、Kubernetes ID にロールを直接付与します。

```bash
gcloud projects add-iam-policy-binding ecom-web-prod-4821 \
  --role="roles/storage.objectViewer" \
  --member="principal://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/ecom-web-prod-4821.svc.id.goog/subject/ns/shop/sa/catalog"
```

最後に、古いキーを削除し、レッスン 4.2 の組織ポリシーを使用して新しいキーをブロックします。

### 方法の選択

|状況 |方法 |
|---|---|
|一時的により高い権利が必要な人 |なりすまし |
| GitHub、GitLab、Azure、AWS 上の CI/CD | Workload Identity フェデレーション |
| GKE のポッド | GKE 向け Workload Identity Federation |
|別の IdP の人々 | Workforce Identity フェデレーション |
|キーのみを受け入れる従来のツール |最後の手段、短期間で監視される |

見つかった ID と不足している権限をチケットに記録して、ステージング環境や運用環境などの他の環境で修正を繰り返すことができるようにします。

次に、修正を加えてチケットを閉じます。

## よくある落とし穴

- **属性条件のないフェデレーション** 同じ発行者の任意のリポジトリがトークンをリクエストできます。リポジトリ、ブランチ、またはサブジェクトごとに制限します。
- **Token Creator を全員に付与します。** これはサービス アカウントの権限と同等です。狭い範囲で許可します。
- **ロールの混同。** `serviceAccountUser` はアタッチまたは実行するためのロールであり、`serviceAccountTokenCreator` は偽装するためのロールです。
- **移行後も古いキーをアクティブのままにしておきます。** それを削除し、使用しないことを確認します。
- **プロジェクト番号の代わりにプール名を使用します。** プリンシパル識別子はプロジェクト番号を使用します。
- **フェデレーション トークンの有効期間が長くなります。** デフォルトと短いセッションを維持します。

## 試験のポイント

- サービス アカウント キーを偽装またはフェデレーションに置き換えます。
- 偽装に必要なロールとアタッチするロールを理解します。
- 属性条件を使用して Workload Identity Federation を構成します。
- 誰が、または何を認証するかによって、ワークフォース フェデレーションとワークロード フェデレーションを選択します。
- ポッドには GKE Workload Identity Federation を使用します。

## まとめ

- キーは長期間有効な秘密です。有効期間の短いトークンの方が安全です。
- なりすましは Token Creator を使用し、実際の呼び出し者の監査証跡を残します。
- Workload Identity Federation は、外部認証情報を Google トークンと交換します。
- 属性条件により、フェデレーション プロバイダーを使用できるユーザーが制限されます。
- GKE ポッドは、キー ファイルを使用せずに、Kubernetes ID を使用して認証できます。
- 古いキーを削除し、組織のポリシーで新しいキーを禁止します。
