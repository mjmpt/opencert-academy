---
id: pcse-l-1.4
exam: gcp-pcse
exam_version: English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)
objective_ids:
- pcse-1.4
lang: ja
title: 認可制御の管理と実装
summary: 最小権限のIAMロール、職務分離、IAM Conditions、IAM拒否ポリシー、Access Context Manager、Policy Intelligence、グループベースのバインディング、Privileged Access Managerを実装します。
origin: ai-draft
sources:
- url: https://cloud.google.com/iam/docs/overview
  title: IAM overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - iam
  - roles
- url: https://cloud.google.com/iam/docs/conditions-overview
  title: Overview of IAM Conditions (Google Cloud)
  checked: 2026-12-08
  expect:
  - iam conditions
- url: https://cloud.google.com/iam/docs/deny-overview
  title: Deny policies (Google Cloud)
  checked: 2026-12-08
  expect:
  - deny policies
- url: https://cloud.google.com/access-context-manager/docs/overview
  title: Access Context Manager Overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - access context manager
- url: https://cloud.google.com/iam/docs/pam-overview
  title: Privileged Access Manager overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - privileged access manager
- url: https://cloud.google.com/policy-intelligence/docs/overview
  title: Policy Intelligence overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - policy intelligence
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
あるEC企業で、同じ週に2つの認可インシデントが発生しました。1つ目は、共有の本番プロジェクトで`roles/editor`ロールを持っていたジュニアエンジニアが、請求書アーカイブを保存していたCloud Storageバケットを誤って削除し、ファイアウォールルールも変更してしまったことです。2つ目は、オンコールエンジニアがインシデントチケット対応時しか本番VMに触れないにもかかわらず、24時間365日常時`roles/compute.admin`アクセスを保持したままになっていることです。リードエンジニアから、常時の広範なロールを最小権限に置き換え、職務分離を強制し、厳格な拒否ガードレールを追加し、デバイスとIPコンテキストによってアクセスを制限し、Just-in-Time昇格を導入するよう指示されました。
:::

:::predict 請求書エクスポートのジョブは `billing-export@fin-prod.iam.gserviceaccount.com` として実行されます。ログには `gs://fin-prod-invoices/2026/12/` に対する `storage.objects.get` が記録されています。このサービスアカウントには `gs://fin-prod-reports/` に限定した条件付きオブジェクト閲覧者バインディングがあり、拒否ポリシーは報告されていません。最小権限に沿った直接の修正は何ですか？
承認済みの請求書エクスポート要件を確認します。このIDが請求書オブジェクトを読む必要があるなら、請求書バケットに限定したオブジェクト閲覧者権限をエクスポート用サービスアカウントに付与します。既存のレポート用条件は維持し、ジョブの実効IDを検証します。要求されたリソースが条件の範囲外であることが不一致の理由です。プロジェクトの Editor に広げると無関係な権限まで付与されます。
:::

## 押さえておくべきこと

### IAMロール、権限、レガシーACL

Google Cloud **IAM**は、**誰が**（プリンシパル）、**どのリソース**に対して、**どのようなアクセス権**（ロール）を持つかを制御します。すべてのロールは、きめ細かい`service.resource.verb`権限の集合です。

- **基本ロール（`roles/owner`、`roles/editor`、`roles/viewer`）**: 数千の権限を含むレガシーの粗いロールです。`Editor`にはほぼすべてのサービスにわたる書き込み/削除アクセスが含まれ、`Owner`にはIAMポリシー管理が追加されるため、本番環境では基本ロールを避けてください。
- **事前定義ロール**: 特定の職務機能にスコープされたGoogle管理のロールです（`roles/storage.objectViewer`、`roles/compute.instanceAdmin.v1`）。常に事前定義ロールを最初に優先してください。
- **カスタムロール**: 事前定義ロールが付与する権限が多すぎる場合に、組織レベルまたはプロジェクトレベルで作成するユーザー定義の権限セットです（フォルダレベルでは作成できません）。Googleがサービスを更新してもカスタムロールは新しい権限を自動的に受け取らないため、慎重にメンテナンスしてください。
- **IAMとACL（Cloud Storage）**: Cloud Storageでは従来、IAMと並んでレガシーのオブジェクト単位のアクセス制御リスト（ACL）がサポートされていました。レガシーACLは監査を複雑にし、クリーンなIAM継承をバイパスします。**均一なバケットレベルのアクセス**を有効にして、バケットとオブジェクトのアクセスをIAMポリシーのみで管理してください。

### 職務分離とグループベースの認可

**職務分離**により、単一のプリンシパルが機密性の高いエンドツーエンドのプロセスを単独で完了できないようにします（たとえば、本番コードの作成とデプロイ、またはKMS暗号鍵の管理と暗号化されたデータの読み取りなど）。

- **ロールバインディングの分離**: セキュリティ管理者には`roles/cloudkms.admin`（鍵管理）、サービスアカウントには`roles/cloudkms.cryptoKeyEncrypterDecrypter`、データワークロードには`roles/storage.objectAdmin`を割り当て、KMS管理とストレージデータアクセスを同じグループに決してまとめないでください。
- **グループへのロール付与**: 個別のユーザー（`user:alice@...`）ではなく、Cloud Identityのセキュリティグループ（`prod-oncall@corp.example`）にIAMロールをバインドします。グループベースのバインディングにより、監査、オフボーディング、Policy Intelligenceのレビューが簡素化されます。
- **バインディングを最下位レベルにスコープする**: IAM許可ポリシーはすべての下位リソースに下向きに継承されるため、可能な限りフォルダや組織レベルではなく、リソース（バケット、データセット、トピック）またはプロジェクトレベルでロールをバインドしてください。

### IAM ConditionsとIAM拒否ポリシー

2種類の異なるポリシーがIAM評価を精緻化します。

- **IAM Conditions**: **許可**ロールバインディングにCEL（Common Expression Language）ブール式をアタッチし、条件が満たされた場合にのみロールが付与されるようにします。一般的な属性には次のものがあります。
  - **時間/有効期限**: 一時的な業務委託者アクセスに対する`request.time < timestamp("2026-12-31T23:59:59Z")`。
  - **リソース名/タイプ/サービス**: プレフィックスに一致するバケットに対してのみ`roles/storage.objectAdmin`を付与する（`resource.name.startsWith("projects/_/buckets/app-logs-")`）。
  - **リソースタグ**: リソースに`env=staging`タグが付いている場合にのみアクセスを付与する。
  - 注意: 基本ロール（`owner`、`editor`、`viewer`）および`allUsers`/`allAuthenticatedUsers`はIAM Conditionsをサポートしていません。
- **IAM拒否ポリシー**: 許可ポリシーに関係なく、プリンシパルに対して特定の権限を明示的にブロックします。Google Cloudは**許可ポリシーよりも前に拒否ポリシーを評価**します。たとえユーザーが組織レベルで`roles/owner`を保持していても、プリンシパルが`exceptionPrincipals`に記載されていない限り、一致する拒否ルールがその操作をブロックします。拒否ポリシーは、組織全体またはフォルダ全体のガードレールとして使用します（たとえば、本番監査ログバケットの削除を拒否する、またはプラットフォームの緊急用グループ以外の誰によるプロジェクトリソースの削除も防止するなど）。

### Access Context Manager

**Access Context Manager**は、IDだけでなくリクエスト属性に基づいて、きめ細かいコンテキストアウェアな**アクセスレベル**を定義します。

- **IPサブネットワーク**: 企業のVPNまたはオフィスのCIDR範囲からのリクエストのみを許可します。
- **デバイスポリシー（エンドポイント確認）**: OSバージョンが最新で画面ロックが設定された、企業管理の暗号化済みデバイスを必須にします。
- **地域**: 承認された国/地域からのアクセスに制限します。
- **統合**: アクセスレベルは**Chrome Enterprise Premium / Context-Aware Access**（CloudコンソールおよびIAP保護されたWebアプリ用）および**VPC Service Controls**（信頼された企業管理者がサービス境界を通過できるようにするため）と連携します。

### Policy Intelligence

**Policy Intelligence**は、組織全体のIAMポリシーを理解、強化、検証するのに役立つツールスイートです。

- **IAM Recommender**: 機械学習と過去の監査ログ（例: 過去90日間）を使用して許可バインディング内の未使用権限を検出し、過度に広範なロールの削除や置換（`Editor`を特定の事前定義ロールに置き換えるなど）を推奨します。
- **Policy Analyzer**: ネストされたグループやサービスアカウントの権限借用を介した間接的なアクセスを含め、リソース階層全体で「誰がどのリソースにアクセスできるか」を回答します。
- **Policy Simulator**: 提案されたIAM許可ポリシーまたは拒否ポリシーの変更を適用する前に過去のアクセスログに対してテストし、どの既存プリンシパルがアクセスを失うまたは得るかを示すことで、本番ワークロードの中断を防ぎます。
- **Policy Troubleshooter**: 特定のプリンシパルがリソースに対して特定の権限を許可または拒否された理由を説明します。

### Privileged Access Manager（PAM）

**Privileged Access Manager（PAM）**は、Google Cloudリソース（組織、フォルダ、またはプロジェクト）に対して、**Just-in-Time（JIT）**で期限付きの承認ゲート付き特権昇格を提供します。

- **エンタイトルメント**: 誰（`eligibleUsers`）がどのIAMロールを、最大どれくらいの期間（例: 2時間）リクエストできるか、また**承認者グループ**（`requesters`対`approvers`）と理由テキストが必要かどうかを定義します。
- **付与（Grants）**: エンジニアが本番インシデントチケットを受け取ると、エンタイトルメントに対して一時的な付与をリクエストします。承認されると、PAMは付与終了時に自動的に期限切れになる期限付きの条件付きIAMバインディングを作成します。
- **監査可能性**: すべてのリクエスト、理由、承認、付与されたアクションがCloud Audit Logsに記録され、常時の`roles/compute.admin`や`roles/owner`の割り当てを排除できます。

### IAM強制メカニズムの比較

| 制御 | 効果 | 評価タイミング | 最適なユースケース |
|---|---|---|---|
| 許可ポリシー + 事前定義ロール | 権限を付与 | すべてのAPI呼び出し時 | 標準的な最小権限アクセス |
| IAM Condition | 許可バインディングを制限 | 許可バインディング一致時 | 期限付きアクセス、プレフィックス/タグによるスコープ設定 |
| IAM拒否ポリシー | 権限を無条件にブロック | 許可ポリシーより前 | 厳格なガードレール（ログや鍵の削除防止） |
| Access Context Manager | IP、デバイス、地域コンテキストを評価 | IAP、CAA、VPC-SCと併用時 | ゼロトラストの企業アクセス強制 |
| Privileged Access Manager | 承認された一時的なロールを付与 | オンデマンドのJIT昇格時 | 常時管理者アクセスの排除 |
| Policy Simulator / Recommender | ポリシーを監査・テスト | オフライン / 継続的分析時 | 広範なレガシーロールの安全な縮小 |

## 実際の仕組み

常時のEditorアクセスを排除し本番バケットを保護するための5段階の計画を実行します。

まず、**Policy Analyzer**または**IAM Recommender**（`gcloud recommender recommendations list`）を実行して、ジュニアエンジニアグループが過去90日間に実際に使用した権限を確認し、その後`roles/editor`を`roles/compute.viewer`および条件付きの`roles/storage.objectViewer`に置き換えます。

```bash
# List IAM role recommendations for the production project
gcloud recommender recommendations list \
  --project=prod-ecom-01 \
  --location=global \
  --recommender=google.iam.policy.Recommender

# Remove legacy Editor role from the engineers group
gcloud projects remove-iam-policy-binding prod-ecom-01 \
  --member="group:ecom-engineers@corp.example" \
  --role="roles/editor"

# Grant scoped read access only to non-invoice buckets using an IAM Condition
gcloud projects add-iam-policy-binding prod-ecom-01 \
  --member="group:ecom-engineers@corp.example" \
  --role="roles/storage.objectViewer" \
  --condition='expression=!resource.name.startsWith("projects/_/buckets/invoice-archives"),title=exclude-invoices'
```

2番目に、緊急用復旧グループを除くすべての人に対して、本番フォルダ（`folders/987654321`）上でバケット削除（`storage.googleapis.com/buckets.delete`）および請求書バケット上のオブジェクト削除をブロックする**IAM拒否ポリシー**を強制します。

```json
{
  "displayName": "Deny invoice bucket deletion",
  "rules": [
    {
      "denyRule": {
        "deniedPrincipals": ["principalSet://goog/public:all"],
        "exceptionPrincipals": [
          "principalSet://goog/group/breakglass-admins@corp.example"
        ],
        "deniedPermissions": [
          "storage.googleapis.com/buckets.delete"
        ]
      }
    }
  ]
}
```

拒否ポリシーを適用します。

```bash
gcloud iam policies create deny-bucket-delete \
  --attachment-point="cloudresourcemanager.googleapis.com/folders/987654321" \
  --kind="denypolicies" \
  --policy-file=deny-bucket-delete.json
```

3番目に、企業のIPアドレスと暗号化済み管理デバイス（`devicePolicy`）を必須とする**Access Context Manager**アクセスレベルを作成し、Context-Aware AccessまたはVPC Service Controlsにバインドします。

4番目に、`oncall-engineers@corp.example`向けに**Privileged Access Manager（PAM）**エンタイトルメントを作成し、インシデント発生時にのみ`oncall-leads@corp.example`の承認を得て最大2時間`roles/compute.instanceAdmin.v1`をリクエストできるようにします。

:::warning よくある落とし穴
- **基本ロールにIAM Conditionsをアタッチしようとすること。** Google Cloudは`roles/owner`、`roles/editor`、`roles/viewer`に対するIAM Conditionsを拒否します。必ず先に事前定義ロールまたはカスタムロールに切り替えてください。
- **IAM拒否ポリシーと組織ポリシーを混同すること。** 組織ポリシーはプロジェクト全体での**リソース構成**（外部IPの無効化など）を制限するのに対し、IAM拒否ポリシーはプリンシパルに対する特定の**IAM権限**をブロックします。
- **広範な拒否ポリシーで`exceptionPrincipals`を忘れること。** 明示的な例外グループなしに`principalSet://goog/public:all`をロックアウトすると、自動化されたTerraformサービスアカウントや緊急用管理者の正当なメンテナンスまでブロックされるおそれがあります。
- **カスタムロールのメンテナンス負荷を軽視すること。** Google CloudがAPIを追加しても、カスタムロールは新しい権限を自動的に受け取りません。最小権限を満たせる場合は常に事前定義ロールを使用し、IAM Recommenderで使用状況を監視してください。
- **広範なロールを削除する前にPolicy Simulatorでテストしないこと。** IAM RecommenderとPolicy Simulatorを実行せずに本番環境で`roles/editor`を直接取り消すと、ドキュメント化されていない自動化が停止するおそれがあります。
:::

:::exam-lens 試験のポイント
- **IAM拒否ポリシーは許可ポリシーより前に評価され**、`roles/owner`よりも優先されること、また`exceptionPrincipals`で対象を絞った除外を設定できることを把握する。
- 属性ベースの許可ルール（期限、リソース名プレフィックス、リソースタグ）には**IAM Conditions**を使用し、IP、地域、デバイスの信頼コンテキストには**Access Context Manager**を使用する。
- **Policy Intelligence**ツールを正確に選択する: **IAM Recommender**（未使用の権限）、**Policy Analyzer**（誰が何にアクセスできるか）、**Policy Simulator**（変更前の影響テスト）、**Policy Troubleshooter**（アクセスが成功または失敗した理由）。
- 期限付きの承認ゲート付きJIT付与によって常時の管理特権を排除するには、**Privileged Access Manager（PAM）**を使用する。
:::

```oca-lab
{
  "id": "pcse-14-invoice-auth-branch",
  "type": "branch",
  "title": "請求書エクスポートのアクセス要求を解決する",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "エクスポートチケットには billing サービスアカウントが記載されていますが、監査記録には別の実行時プリンシパルが表示されています。管理者が最初に確認すべきことは何ですか？",
      "choices": [
        {"label": "ワークロードに設定されたサービスアカウントを確認し、監査プリンシパルを追跡する", "verdict": "best", "outcome": "IDの証拠が実行中のエクスポートジョブと一致しました。", "explain": "チケットで想定したIDに付与したロールでは、別のプリンシパルを認可できません。IAMを編集する前にワークロード設定と要求IDを確認します。", "next": "scope"},
        {"label": "どちらのIDでも進めるよう、想定アカウントにプロジェクト Editor を付与する", "verdict": "avoid", "outcome": "要求の原因は不明なままで、プロジェクト全体のアクセスが拡大します。", "explain": "広い付与をしても要求元のIDは特定できず、請求書オブジェクトの読み取りと無関係な権限まで追加されます。"}
      ]
    },
    "scope": {
      "prompt": "監査プリンシパルを確認しました。その条件付きオブジェクト閲覧者バインディングはレポートバケットを指定していますが、承認済みジョブは請求書バケットを読み取ります。証拠に合う変更は何ですか？",
      "choices": [
        {"label": "すべての条件を削除し、プロジェクトに storage admin を付与する", "verdict": "avoid", "outcome": "ポリシーが無関係なストレージ管理まで許可します。", "explain": "証拠が示すのはリソース境界の不一致であり、プロジェクト内のバケットやオブジェクトを管理する必要性ではありません。"},
        {"label": "このサービスアカウントに承認済み請求書バケットのオブジェクト閲覧者を付与して再テストする", "verdict": "best", "outcome": "ジョブは承認済みデータ境界内だけで読み取りアクセスを得ます。", "explain": "バケットに限定した付与により、確認済みプリンシパルと必要な読み取り操作を指定リソースに対応させ、レポート用条件も弱めません。"}
      ]
    }
  }
}
```

## まとめ

### 認可の証拠を診断する

請求書エクスポートのチケットでは、すぐにロールを変更せず、失敗した操作から調査します。プリンシパル、報告された不足権限、リソース名、要求時刻、呼び出し元が人間のIDかサービスアカウントかを記録します。広いロールはエラーを消せても、作業範囲を大幅に超えるアクセスを許すことがあります。考えられる原因は、ユーザーに必要な権限がないこと、既存バインディングの条件が満たされないこと、または許可バインディングがあっても組織やフォルダの拒否ポリシーが権限をブロックしていることです。実効ポリシーと該当条件を調べてから原因を判断します。

Policy Troubleshooter と Policy Analyzer は異なる問いに答えます。Troubleshooter は特定のプリンシパル、権限、リソース、コンテキストを評価します。Analyzer はリソースにアクセスできる主体、または主体が到達できるリソースを探します。時間条件やリソース条件が満たされない場合、無条件のプロジェクトロールを追加しないでください。データ所有者に意図した境界を確認してから条件を直します。拒否ポリシーが原因なら、親リソースでその権限を意図的に禁止しているか確認します。意図した拒否を狭い許可バインディングで迂回しようとしてはいけません。拒否が優先されます。

グループメンバーシップも原因になり得ます。正しいグループバインディングがあっても、ユーザーがまだメンバーでない場合や、古いネストグループが異動後もアクセスを残す場合があります。ID管理手順で所属を検証し、個人への直接バインディングより管理対象グループを優先します。サービスアカウントでは、実際のワークロードIDを確認します。VMにチームの想定と異なるサービスアカウントが設定されていることがあります。ログで観測したIDを記録し、デプロイチケットに書かれた名前をそのまま信頼しないでください。

一時昇格には担当者、範囲、理由、有効期限が必要です。構成済みの場合、Privileged Access Manager は適格な Just-In-Time アクセス手順を支援できますが、通常の最小権限ロールや要求権限の確認に代わるものではありません。Access Context Manager の条件はアクセスコンテキスト要件を加えられますが、属性が実際のポリシーを反映して初めて有効です。実リソースと代表的な拒否ケースで狭い変更をテストし、一時的な付与を削除して監査証拠を保管します。

- 基本ロール（`Owner`、`Editor`、`Viewer`）を、最も狭いリソーススコープでCloud Identityグループにバインドされた事前定義ロールまたはカスタムロールに置き換えます。
- 鍵管理、デプロイパイプライン、データアクセス全体で職務分離を強制し、均一なバケットレベルのアクセスを有効にしてレガシーCloud Storage ACLを排除します。
- IAM Conditions（コンテキストに基づく許可ルール）とIAM拒否ポリシー（無条件の権限ブロック）を組み合わせて、多層的な認可ガードレールを構築します。
- デバイスベースおよびネットワークベースの信頼レベルにはAccess Context Managerを、権限を安全に引き締めるにはPolicy Intelligenceを、Just-in-Time昇格にはPAMを使用します。
