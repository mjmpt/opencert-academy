---
id: pcse-l-1.5
exam: gcp-pcse
exam_version: English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)
objective_ids:
- pcse-1.5
lang: ja
title: リソース階層の定義
summary: スケーラブルな組織、フォルダ、プロジェクト階層を設計し、IAMおよび組織ポリシーの継承を適用して、事前構築済みおよびカスタムの組織ポリシー制約を強制します。
origin: ai-draft
sources:
- url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
  title: About resource hierarchy (Google Cloud)
  checked: 2026-12-08
  expect:
  - resource hierarchy
  - folders
  - inheritance
- url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
  title: Organization Policy overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - organization policy
  - constraints
- url: https://cloud.google.com/resource-manager/docs/organization-policy/creating-managing-custom-constraints
  title: Create custom constraints (Google Cloud)
  checked: 2026-12-08
  expect:
  - custom constraints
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
急成長中のメディア企業では、フォルダを一切使わずに140個のGoogle Cloudプロジェクトが組織ノードの直下に並んでいます。本番ワークロードとサンドボックスワークロードが隣り合わせに配置されており、複数のプロジェクトの開発者がパブリックなCloud Storageバケットや外部IPアドレスを持つCompute Engine VMを作成し、あるエンジニアが誤ってEU以外のリージョンでCloud KMS鍵を有効にしてしまいました。環境ごとに厳格なガードレールと監査分離が自動的に適用されつつ、チームが自動ファクトリを通じてプロジェクトを作成できるよう、Google Cloudリソース階層を再設計する任務が与えられました。
:::

:::predict プロジェクトファクトリーは Sandbox フォルダ配下に `media-sandbox-42` を作成しましたが、外部IPアクセスが禁止されているためVMのデプロイが拒否されました。同じテンプレートは組織ルート直下の旧プロジェクトでは成功し、ファクトリーIDには必要な Compute 権限があります。制御境界に対処する、証拠に基づく修正は何ですか？
組織ポリシーは意図した Sandbox または環境の親に維持し、承認済みのプライベートアクセス方式を使うようデプロイを設計し直します。ワークロードに正当な承認済み要件がある場合は、記録された例外を申請します。階層上の配置が実効制約の違いを説明します。ファクトリーIDへのIAM権限追加では、組織ポリシーの制約を上書きできません。
:::

## 押さえておくべきこと

### 4階層のGoogle Cloudリソース階層

すべてのGoogle Cloudリソースは、課金、割り当て、IAM権限、組織ポリシーのガードレールを管理する厳格なツリー階層の中に配置されます。

1. **組織（Organization）**: Cloud IdentityまたはGoogle Workspaceドメインと1対1でマッピングされるルートノードです。ここに設定されたポリシーは会社全体にカスケードされます。
2. **フォルダ（Folders）**: ネスト可能なオプションのグループ化コンテナです（最大10階層までネストできますが、可読性のために3〜4階層が推奨されます）。フォルダは事業部門、環境（`prod`、`nonprod`、`sandbox`）、または共有インフラをモデル化します。
3. **プロジェクト（Projects）**: 分離、課金、API有効化、IAMリソース所有権、ネットワーク境界（VPCはプロジェクトに属します）の基本単位です。すべてのクラウドリソース（VM、バケット、BigQueryデータセット）は正確に1つのプロジェクトに属します。
4. **リソース（Resources）**: プロジェクト内の個々のサービスとオブジェクトです。

### IAMと組織ポリシーの継承

組織からフォルダ、プロジェクト、リソースへと下向きに流れる継承モデルには2つの異なる仕組みがあり、その違いが試験で頻繁に問われます。

- **IAM許可ポリシーの継承は加法的（和集合）**: 組織またはフォルダレベルで付与されたIAM許可バインディングは、子のプロジェクトで取り消すことができません。あるグループが`Production`フォルダに対して`roles/viewer`を受け取ると、`Production`内のすべてのプロジェクトがそのグループに閲覧者アクセスを付与することになります。そのため、最上位レベルの許可バインディングは最小限（セキュリティ監査人や組織管理者など）に保ち、ワークロードのロールは可能な限り下位のフォルダまたはプロジェクトに付与してください。
- **IAM拒否ポリシーも下向きに継承される**: 組織またはフォルダにアタッチされた拒否ポリシーは、明示的な`exceptionPrincipals`の一致が適用されない限り、すべての下位プロジェクトでそれらの権限をブロックします。
- **組織ポリシーの継承はオーバーライド可能な階層型**: 親ノードに設定された組織ポリシーの制約は、子ノードが明示的にオーバーライドポリシーを設定しない限り（ただし親が禁止していない、またはマージ方法が異ならない場合、かつプロジェクトオーナーが組織ポリシーを変更できないようIAMで`roles/orgpolicy.policyAdmin`が制限されている場合のみ）、デフォルトですべての子に適用されます。プロジェクトオーナー（`roles/owner`）には組織ポリシーを変更する権限は**ありません**。組織またはフォルダレベルで`roles/orgpolicy.policyAdmin`を持つプリンシパルのみが編集できます。

### 大規模環境でのフォルダとプロジェクトの管理

エンタープライズ規模では、コンソールで場当たり的にプロジェクトを作成すると、管理者のいない課金、不統一な命名、セキュリティ制御の欠落につながります。Google Cloud Security Foundationsパターンに従ってください。

- **環境指向と事業部門指向のフォルダ**: `fldr-bootstrap`、`fldr-common`（共有ネットワーキング、セキュリティロギング、KMS）、`fldr-prod`、`fldr-nonprod`、`fldr-sandbox`などの最上位フォルダを組織の直下に配置するか、各部門が異なる規制ルールの下で運用されている場合は事業部門の下に環境フォルダをネストします。
- **セキュリティおよびロギングプロジェクトの分離**: Cloud Audit Logsシンク、Security Command Centerエクスポート、Shared VPCホストプロジェクトは、アプリケーション開発者が書き込みアクセス権を持たない専用の`common`または`security`フォルダ内に配置します。
- **プロジェクトファクトリと自動化**: Infrastructure as Code（Terraform / Cloud Foundation Toolkit）を使用してフォルダとプロジェクトをプロビジョニングし、すべての新しいプロジェクトが開発者のログイン前に自動的に適切なフォルダに参加し、請求先アカウントにアタッチされ、承認済みAPIを有効化し、標準化されたラベル/タグをバインドし、フォルダポリシーを継承するようにします。

### 事前構築済みおよびカスタムの組織ポリシー

**Organization Policy Service**は、ユーザーがどのIAM権限を保持しているかに関係なく、リソースを*どのように*構成できるかに対して集中的でプログラム的な制限（**制約**）を設定します。組織ポリシーが禁止していれば、プロジェクトの`Owner`であっても外部IPを持つVMを作成できません。

事前構築済みの制約には2種類あります。

- **リスト制約**: 特定の値を許可または拒否します（`constraints/compute.vmExternalIpAccess`、`constraints/gcp.resourceLocations`、`constraints/iam.allowedPolicyMemberDomains`）。`gcp.resourceLocations`はリージョナルおよびマルチリージョナルリソースを作成できる場所を制限します（例: `in:eu-locations`）。
- **ブール値制約**: true/falseルールを強制します（`constraints/iam.disableServiceAccountKeyCreation`、`constraints/storage.uniformBucketLevelAccess`、`constraints/storage.publicAccessPrevention`、`constraints/compute.requireOsLogin`、`constraints/compute.skipDefaultNetworkCreation`）。

組み込みの制約で特定のリソースプロパティをカバーできない場合は、**カスタム組織ポリシー**（`CustomConstraint`）を使用して、サポートされているリソースタイプ（GKEクラスタ、Cloud Storageバケット、Compute Engineファイアウォール、Cloud SQLインスタンスなど）の作成時または更新時に特定のAPIフィールドを評価するCEL式を作成できます（例: GKEクラスタにBinary Authorizationの有効化を義務付ける、またはCloud SQLインスタンスにパブリックIPv4の禁止を義務付ける）。

### ドライランモードによる安全なロールアウト

140個の既存プロジェクト全体に厳格な組織ポリシーをいきなり`enforced`モードで適用すると、CI/CDパイプラインが停止するおそれがあります。**ドライランモード**を使用すると、API呼び出しをブロックせずにライブポリシーと並行してポリシー（またはカスタム制約）をデプロイできます。ドライラン違反はCloud Audit Logsに記録されるため、セキュリティエンジニアはポリシーをライブ強制に切り替える前に、非準拠のTerraformテンプレートを特定して修正できます。なお、組織ポリシーは主に**新規作成または更新された**リソースに適用されます（既存の非準拠VMやバケットを遡って削除はしませんが、修正されるまで更新をブロックします）。

### 階層ポリシー管理ツールの比較

| 制御メカニズム | 制御のスコープ | 子プロジェクトでオーバーライド可能か | 既存リソースへ遡及適用されるか |
|---|---|---|---|
| IAM許可ポリシー | 誰がどのAPI/リソースにアクセスできるか | 不可（厳密に加法的な和集合） | はい（API呼び出し時に即時有効） |
| IAM拒否ポリシー | 特定のIAM権限をブロック | 不可（加法的、例外はルール内のみ） | はい（API呼び出し時に即時有効） |
| 事前構築済み組織ポリシー | 許可されるリソース構成 | プリンシパルが`orgpolicy.policyAdmin`を持つ場合のみ | 通常は作成/更新時のみ強制 |
| カスタム組織ポリシー | 特定リソースフィールドに対するCELルール | プリンシパルが`orgpolicy.policyAdmin`を持つ場合のみ | 作成/更新時に強制。ドライランでテスト可能 |

## 実際の仕組み

フラットな140個のプロジェクトからなる組織をクリーンな階層に再構築し、最初にドライランテストを使用して事前構築済みとカスタムの両方の組織ポリシーをデプロイします。

まず、最上位フォルダ（`Production`、`Non-Production`、`Sandbox`、`Shared-Security`）を作成し、プロジェクトを適切なフォルダに移動します。

```bash
# Create top-level environment folders under the organization
gcloud resource-manager folders create \
  --display-name="Production" \
  --organization=123456789012

gcloud resource-manager folders create \
  --display-name="Shared-Security" \
  --organization=123456789012

# Move an existing production project into the Production folder (folder ID 555000111222)
gcloud projects move prod-media-app-01 \
  --folder=555000111222
```

2番目に、最初にドライラン仕様を使用して、EUのみのリソースロケーション（`constraints/gcp.resourceLocations`）を強制し、VM上の外部IPアドレスを無効化する（`constraints/compute.vmExternalIpAccess`）組織ポリシーYAMLファイルを`Production`フォルダ用に定義します。

```yaml
# org-policy-eu-locations.yaml
name: folders/555000111222/policies/gcp.resourceLocations
dryRunSpec:
  rules:
    - values:
        allowedValues:
          - in:eu-locations
```

ドライランポリシーを適用し、`dryRunSpec`を`spec`に切り替える前に監査ログを検査します。

```bash
# Apply the resource location policy in dry-run mode
gcloud org-policies set-policy org-policy-eu-locations.yaml

# Enforce disabling default network creation and enforcing uniform bucket access at org level
cat << 'EOF' > org-ubla.yaml
name: organizations/123456789012/policies/storage.uniformBucketLevelAccess
spec:
  rules:
    - enforce: true
EOF
gcloud org-policies set-policy org-ubla.yaml
```

3番目に、`Production`内のすべてのGKEクラスタでBinary Authorizationが有効になるように、**カスタム組織ポリシー**制約を作成します。

```yaml
# custom-gke-binauthz.yaml
name: organizations/123456789012/customConstraints/custom.requireGkeBinAuthz
resourceTypes:
  - container.googleapis.com/Cluster
methodTypes:
  - CREATE
  - UPDATE
condition: "resource.binaryAuthorization.evaluationMode == 'PROJECT_SINGLETON_POLICY_ENFORCE'"
actionType: ALLOW
displayName: "Require Binary Authorization on GKE clusters"
description: "Ensures every GKE cluster enforces Binary Authorization."
```

カスタム制約を登録して強制します。

```bash
gcloud org-policies set-custom-constraint custom-gke-binauthz.yaml
```

最後に、アプリケーションチームがそれぞれのプロジェクトまたは環境フォルダでのみ`roles/viewer`またはワークロードロールを保持し、`roles/orgpolicy.policyAdmin`は少数のプラットフォームセキュリティグループに制限されたままになっていることを確認します。

:::warning よくある落とし穴
- **便宜的なグループに組織レベルでIAM許可ロールを付与すること。** IAM許可ポリシーは加法的であり下向きに継承されるため、組織レベルの付与を子のサンドボックスプロジェクトや本番プロジェクトで削除することはできません。
- **プロジェクトオーナーが組織ポリシーを無効化できると考えること。** プロジェクト`Owner`（`roles/owner`）には`orgpolicy.policy.set`が含まれません。組織またはフォルダの`roles/orgpolicy.policyAdmin`のみが制約を変更できます。
- **組織ポリシーが既存の非準拠リソースを修正すると期待すること。** `storage.publicAccessPrevention`や`gcp.resourceLocations`を強制すると新しい非準拠の作成と更新はブロックされますが、既存のバケットやVMは是正されるまで残ります（Security Health Analyticsで検出してください）。
- **厳格なリスト制約をロールアウトする際にドライランモードをスキップすること。** `gcp.resourceLocations`や`iam.allowedPolicyMemberDomains`をいきなり`spec`にデプロイすると、`global`スコープを必要とする既存のサードパーティSaaS統合やグローバルサービスが停止するおそれがあります。必ず最初に`dryRunSpec`でテストしてください。
- **明確な理由なくフォルダを4階層より深くネストすること。** 深いフォルダツリーはポリシーレビューを遅らせ、予期しない複雑な継承を引き起こします。階層は浅く保ち、プロジェクトファクトリによって標準化してください。
:::

:::exam-lens 試験のポイント
- **加法的なIAM継承**（下位ノードで継承された許可権限を取り消せない）と**組織ポリシーの継承**（グローバルに強制することも、委任された場合はフォルダごとにカスタマイズすることもできる）の違いを理解する。
- **事前構築済みの組織ポリシー**（`gcp.resourceLocations`、`compute.vmExternalIpAccess`、`iam.allowedPolicyMemberDomains`、`iam.disableServiceAccountKeyCreation`、`storage.uniformBucketLevelAccess`、`storage.publicAccessPrevention`）と**カスタム組織ポリシー**（特定リソースプロパティに対するCELルール）の使い分けを把握する。
- 本番環境で制約を強制する前に、監査ログでポリシーの影響を検証するために**ドライランモード**（`dryRunSpec`）を使用する。
- **Shared-Security / ロギング**、**Shared VPCホストプロジェクト**、**Production**、**Sandbox**環境を分離するフォルダ階層を設計する。
:::

## まとめ

### ガードレールを適用する前に階層の手掛かりを整理する

メディア企業の事象は、それぞれ異なるスコープです。VMの外部IPはプロジェクトまたは組織ポリシーの問題です。KMSのロケーション要件はリソース配置の問題です。公開バケットはIAM付与、バケット設定、組織ポリシー制約の欠如が原因かもしれません。すべてのプロジェクトを大きなフォルダへ移動しても、失敗した制御は特定できません。誤った親にポリシーを適用すると、無関係なチームに影響することがあります。各要件が制御するリソースと、意図する継承点を特定します。

フォルダは管理とポリシーの境界です。環境、事業部門、規制対象ワークロードなど、担当者と異なる制御が明確な安定した区分を反映させます。一時的なプロジェクトチームやアプリごとにフォルダを作り、似たポリシー分岐を増やさないでください。プロジェクトにはワークロード、API、請求関連付け、プロジェクトレベルIAMがあります。許可された組織内でプロジェクトを移動できますが、移動先の継承ポリシーとアクセスが変わります。移動を予定する前に、移動先パスの実効権限と組織ポリシーを確認します。アプリケーション所有者にはサービス依存関係を、プラットフォーム所有者には親のポリシーセットを検証してもらいます。

継承された許可ポリシーは階層を下るにつれて加算されますが、組織ポリシーはリソースの動作を制約します。子フォルダのポリシーが祖先から継承したアクセスを自動的に消すわけではありません。反対に、IAMロールが操作を許可しても組織ポリシー制約が操作をブロックすることがあります。プロジェクトファクトリーがプロジェクトを作成できない場合、エラーをファクトリーIDの作成権限と組織の許可設定の両方と照合します。リージョン内でリソース作成に失敗したら、ワークロードのIAM権限を変える前に実効ロケーションポリシーを調べます。

ポリシー適用はライフサイクルとして扱います。現行プロジェクトを棚卸しし、所有者、環境、データ取扱い、運用依存関係で分類します。目標階層を作成し、新しい制御を継承する既存プロジェクトを特定します。可能な場合はドライランまたはポリシーシミュレーションで影響を評価し、責任を持つサービス所有者と例外を確認します。対象集団を覆う最小の親レベル制御を適用します。組織レベルの制御は、ルールが本当に全体に共通する場合に限ります。承認済み例外には理由、所有者、見直し日を記録し、説明のないプロジェクト単位の逸脱を残さないでください。

事前定義制約で対応できない実際の不足に対してカスタム制約を使います。リソースタイプ、メソッド、条件は、サポートされる組織ポリシーモデルに一致させます。制約定義を検証し、広範な適用前に許可される操作と拒否される操作の代表例でテストします。誤ったフィールドを調べるカスタムルールは、有効に見えても目的の動作を制御できないことがあります。予期しないポリシー結果を混在した変更なしで診断できるよう、適用判断とプロジェクト移行を分けます。

- Google Cloud階層（組織 -> フォルダ -> プロジェクト -> リソース）は、IAM継承、組織ポリシー、課金、分離を管理します。
- IAM許可ポリシーは下向きに加法的に継承されるため、広範なロールのバインドは稀にし、ワークロードロールはフォルダまたはプロジェクトにスコープします。
- 事前構築済みおよびカスタムの組織ポリシーは、プロジェクトオーナーであってもバイパスできない構成ガードレールを強制します。
- すべての新しいプロジェクトが準拠した状態で開始されるよう、制限の厳しい組織ポリシーは常に`dryRunSpec`でテストし、フォルダとプロジェクトのプロビジョニングを自動化してください。
