---
id: ace-l-1.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-1.1]
lang: ja
title: "リソース階層、プロジェクト、組織ポリシー"
summary: "組織、フォルダー、プロジェクトのレイアウトを設計し、組織ポリシーでガードレールを適用し、アクセスに対する継承の意味を理解します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy (Google Cloud)"
    checked: 2026-11-23
    expect: ["resource hierarchy", "folders", "inherit"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Introduction to the Organization Policy Service (Google Cloud)"
    checked: 2026-11-23
    expect: ["constraints", "organization policy"]
  - url: https://cloud.google.com/resource-manager/docs/creating-managing-projects
    title: "Creating and managing projects (Google Cloud)"
    checked: 2026-11-23
    expect: ["project id", "project number"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
小売業者が Google Cloud に移行しようとしています。3 つの部門 (電子商取引、財務、データ) があり、それぞれに開発環境と運用環境が必要です。セキュリティでは 3 つのルールが設定されています。本番環境の VM は外部 IP を持つことができない、リソースは EU 地域内でのみ作成できる、すべてのエンジニアは会社 ID を使用してサインインします。あなたはプロジェクトの最初のクラウド エンジニアであり、誰かが VM を作成する前に、これらのルールを構造と一連のガードレールに変換する必要があります。
:::

## リソース階層と組織ポリシー

### リソース階層

すべての Google Cloud リソースはツリー内に存在します。一番上には **組織**ノードがあり、Cloud Identity または Google Workspace ドメインに関連付けられています。その下にはオプションの**フォルダー**があり、ネストすることができます。それらの下には**プロジェクト** があり、プロジェクト内にはリソース自体 (VM、バケット、データセット、トピックなど) があります。

ツリーが重要である理由は 2 つあります。まず、**IAM 許可ポリシーは継承されます**。フォルダーに付与されたロールは、その下のすべてのプロジェクトとリソースに適用されます。2 番目に、**組織ポリシーは同様に継承されます**。上位ノードでルールを一度設定すると、下位ノードで明示的に上書きが許可されない限り、そのルールは下位ノードに適用されるすべての場所に適用されます。

プロジェクトは、ほとんどのものが付属する単位です。これは、リソースのコンテナー、API が有効になる場所、クォータの単位、そしてデフォルトでは請求先アカウントにリンクされる単位です。プロジェクトには 3 つの識別子があります。

|識別子 |誰が設定するのか |変わることはありますか？|一般的な使用法 |
|---|---|---|---|
|プロジェクト名 |あなた |はい |コンソール内の人間が判読できるラベル |
|プロジェクトID |あなた (世界的にユニーク) |いいえ、永続的です | gcloud、API、Terraform で使用 |
| プロジェクト番号 | Google | いいえ | サービスエージェント名と一部の IAM メンバー名で使用されます |

Google はまた、プロジェクトを、すべてを 1 つの単位として表示および削除できる場所であると説明しています。プロジェクトを削除するとシャットダウンが開始され、プロジェクトを復元できる回復期間が開始されます。これにより、プロジェクトが環境、チーム、またはアプリケーションの明確な境界になります。

### レイアウトの設計

単一の正しいレイアウトはありませんが、いくつかのパターンが一般的です。部門ごとに 1 つのフォルダーがあり、`prod` サブフォルダーと `dev` サブフォルダーがあるため、アクセスとポリシーを簡単に理解できます。アプリケーションごとに環境ごとに個別のプロジェクトを作成することで、あるチームの割り当てや API の選択が別のチームに影響を与える共有プロジェクトを回避できます。通常、アプリケーション フォルダーの外には、共有ネットワーク プロジェクト (レッスン 3.3 を参照)、中央ログ プロジェクト、および中央監視プロジェクトなど、いくつかのプロジェクトが存在します。

```
Organization: retail.example
  Folder: ecommerce
    Folder: prod        (project: ecom-web-prod-4821)
    Folder: dev         (project: ecom-web-dev-4822)
  Folder: finance
    Folder: prod
    Folder: dev
  Folder: shared-services
    Project: net-hub-prod
    Project: logging-central
```

gcloud を使用してピースを作成します。

```bash
gcloud resource-manager folders create --display-name="ecommerce" --organization=ORG_ID
gcloud resource-manager folders create --display-name="prod" --folder=PARENT_FOLDER_ID
gcloud projects create ecom-web-prod-4821 --folder=PROD_FOLDER_ID --name="E-commerce web prod"
```

組織がない場合 (無料の Gmail アカウントには組織がありません)、プロジェクトは親なしで最上位に位置し、継承するものは何もありません。組織のポリシーとフォルダーには組織が必要です。

### 組織方針

**組織ポリシー サービス**を使用すると、管理者はリソースの構成方法に関する**制約**を設定できます。制約とは、「VM 上に外部 IP を使用しない」などのルールです。ポリシーは、階層内のノードに制約を適用します。組織ポリシーは IAM とは別のものです。IAM は誰が何かをできるかを規定し、組織ポリシーは誰が要求しても何を存在することが許可されるかを規定します。制約によって禁止されている場合、プロジェクト所有者は外部 IP を使用して VM を作成できません。

目的と名前によって認識する必要がある制約:

|制約 |効果 |
|---|---|
| `compute.vmExternalIpAccess` | どの VM が外部 IP を持つかを制御します |
| `gcp.resourceLocations` | リソースを作成できる場所を制限する |
| `iam.disableServiceAccountKeyCreation` | ユーザー管理のサービス アカウント キーの作成をブロックします |
| `compute.requireOsLogin` | VM に OS ログインを強制する |
| `storage.uniformBucketLevelAccess` | 新しいバケットに対して均一なバケットレベルのアクセスが必要 |

制約は **ブール値**(オンまたはオフ) または**リスト** (許可または拒否された値) のいずれかです。マネージド制約とカスタム制約も存在しますが、アソシエイト レベルでは、その概念と一般名を知っておく必要があります。

## ガードレールを段階的に適用する

以下は、段階的に適用される小売業者のルール セットです。

1. 組織 ID を見つけて、作業しているプロジェクトを設定します。

```bash
gcloud organizations list
gcloud config set project ecom-web-prod-4821
```

2. 組織全体のリソースの場所を EU に制限します。`in:eu-locations` 値は、Google が管理する値グループです。

```bash
cat > eu-only.yaml <<'EOF'
constraint: constraints/gcp.resourceLocations
listPolicy:
  allowedValues:
    - in:eu-locations
EOF
gcloud resource-manager org-policies set-policy eu-only.yaml --organization=ORG_ID
```

3. prod フォルダーのみにブール形式のリスト制約を設定して、運用 VM 上の外部 IP を拒否します。

```bash
cat > no-ext-ip.yaml <<'EOF'
constraint: constraints/compute.vmExternalIpAccess
listPolicy:
  allValues: DENY
EOF
gcloud resource-manager org-policies set-policy no-ext-ip.yaml --folder=PROD_FOLDER_ID
```

4. プロジェクトに何が反映されているか (継承内容も含め) を確認します。

```bash
gcloud resource-manager org-policies describe compute.vmExternalIpAccess --effective --project=ecom-web-prod-4821
```

Terraform も同じ意図を表現しています。`google_org_policy_policy` リソースは、親に制約を設定します。

```hcl
resource "google_org_policy_policy" "no_external_ip" {
  name   = "folders/${var.prod_folder_id}/policies/compute.vmExternalIpAccess"
  parent = "folders/${var.prod_folder_id}"
  spec {
    rules {
      deny_all = "TRUE"
    }
  }
}
```

これらの手順の後、本番プロジェクトの開発者が外部アドレスを使用して `gcloud compute instances create` を実行すると、制約に名前を付ける前提条件エラーが発生します。このエラーは、IAM の拒否ではなく、組織のポリシーが関係していることを示す手がかりです。

### 継承に関する質問を読む

継承は下向きに作用し、蓄積されます。フォルダーがグループに `roles/viewer` を付与し、プロジェクトが同じグループに `roles/editor` を付与する場合、グループはそのプロジェクトで両方を保持します。継承された許可を省略して、下位レベルで削除することはできません。これを **拒否ポリシー** (レッスン 4.1b) で制限するか、構成ルールの場合は組織ポリシーで制限します。組織ポリシーの場合、ポリシーの記述方法に応じて、子は親のポリシーを継承したり、親のポリシーと結合したり、置き換えたりすることができます。

```oca-walkthrough
{
  "id": "ace-l-1-1-resource-hierarchy",
  "mode": "flow",
  "platform": "Google Cloud Resource Manager",
  "title": "組織・フォルダ・プロジェクトノード間の継承",
  "caption": "IAM allow ポリシーと組織ポリシー制約がリソース階層を下方へ継承される流れ。",
  "trademark": "Google Cloud ドキュメントに基づくシミュレーションです。Google Cloud、gcloud、Compute Engine、GKE、Cloud Storage、Cloud IAM は Google LLC の商標です。OpenCert Academy は Google と提携または推奨されていません。",
  "nodes": [
    {
      "id": "org",
      "label": "Organization",
      "sub": "retail.example"
    },
    {
      "id": "folder",
      "label": "Folder",
      "sub": "ecommerce / prod"
    },
    {
      "id": "proj",
      "label": "Project",
      "sub": "ecom-web-prod-4821"
    },
    {
      "id": "res",
      "label": "Resources",
      "sub": "VMs, Buckets, Datasets"
    }
  ],
  "steps": [
    {
      "label": "1. Organization ガードレール",
      "note": "Organization に設定した gcp.resourceLocations=in:eu-locations などの制約は配下の全フォルダ・プロジェクトへ適用されます。",
      "activeNodes": [
        "org"
      ]
    },
    {
      "label": "2. Folder グループ化",
      "note": "本番フォルダで compute.vmExternalIpAccess=DENY を強制し、部門単位の IAM ロールを整理します。",
      "activeNodes": [
        "folder"
      ]
    },
    {
      "label": "3. Project 境界",
      "note": "プロジェクトは有効 API、クォータ、請求先紐付けを保持します。Project ID は世界一意かつ変更不可です。",
      "activeNodes": [
        "proj"
      ]
    },
    {
      "label": "4. 有効ポリシー",
      "note": "配下の全 VM やバケットが上位の allow ロールと組織ポリシーを継承します。--effective で確認してください。",
      "activeNodes": [
        "res"
      ]
    }
  ]
}
```

## 運用上の注意点

- **プロジェクト ID の名前を変更しようとしています。** ID は永続的です。間違ったプロジェクトを選択した場合は、新しいプロジェクトを作成して移行します。プロジェクト名はいつでも編集できます。
- **IAM によるポリシーの問題の修正。** VM の作成が制約違反で失敗した場合、ロールを追加しても役に立ちません。ポリシーまたはタグベースの例外を変更するには、組織のポリシー管理者が必要です。
- **プロジェクトにポリシーを 1 つずつ設定します。** ポリシーはフォルダーまたは組織に属するため、新しいプロジェクトがカバーされます。プロジェクトごとのポリシーは忘れられがちです。
- **無料アカウントに組織があると仮定します。** フォルダーと組織ポリシーは、Cloud Identity または Workspace ドメインが検証され、組織リソースが存在する場合にのみ存在します。
- **個人への役割の付与。** グループを使用すると、ポリシーを編集せずに参加および脱退できるようになります。ポリシーにはサイズ制限があり、ユーザーの長いリストは監査が困難です。
- **シャットダウン期間の見落とし。** 削除したプロジェクトはすぐには消えません。リカバリ期間中に復元できますが、これはセーフティネットであると同時にコンプライアンスの問題でもあります。

:::exam-lens 試験で問われるポイント
- 要件が与えられた場合、それが IAM (誰が行動するか) によって解決されるか、組織のポリシー (何が存在する可能性があるか) によって解決されるかを決定します。
- ガードレールまたはロールを適切なノード (全社的なルールの組織、部門または環境のフォルダー、単一のワークロードのプロジェクト) に配置します。
- どのプロジェクト ID が永続的で、どれが変更される可能性があるかを把握します。
- 目的別に一般的な制約を認識します: 外部 IP、リソースの場所、サービス アカウント キー、OS ログイン。
- 継承がプロジェクトの有効なポリシーにどのような影響を与えるかを説明します。
:::
