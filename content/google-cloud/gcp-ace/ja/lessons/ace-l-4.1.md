---
id: ace-l-4.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-4.1]
lang: ja
title: "IAM の基本: プリンシパル、ロール、ポリシー、最小権限"
summary: "許可ポリシーを使用してアクセスを付与する方法として、プリンシパル、基本ロール、事前定義ロール、カスタム ロール、継承、ポリシーの読み取りと変更のコマンドを学びます。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["policy", "principal"]
  - url: https://cloud.google.com/iam/docs/roles-overview
    title: "Roles and permissions (Google Cloud)"
    checked: 2026-11-23
    expect: ["basic", "predefined", "custom"]
  - url: https://cloud.google.com/iam/docs/granting-changing-revoking-access
    title: "Grant, change and revoke access (Google Cloud)"
    checked: 2026-11-23
    expect: ["policy"]
  - url: https://cloud.google.com/iam/docs/recommender-overview
    title: "IAM Recommender overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["recommender"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
新しいデータ アナリストが、1 つのプロジェクトでクエリを実行し、1 つのバケットからファイルを読み取る必要があります。マネージャーからの最初の依頼は「とりあえず編集者 (Editor) にしてほしい」というものでした。先四半期の監査では、本番環境にオーナー (Owner) 権限を持つ人が 6 人おり、退職後 8 か月経ってもアクセス権を保持したままの業務委託者が 1 人いたことが判明しました。アナリストに必要な権限だけを正確に付与し、監査で指摘されない運用パターンを確立します。
:::

## プリンシパル、IAM ロール、ポリシー継承

### IAM モデル

Identity and Access Management は、**誰が**、**どのリソース**に対して、**何を**できるのかという 1 つの問いに答えます。**許可ポリシー**はリソース (組織、フォルダー、プロジェクト、またはバケットなどのサービス固有のリソース) にアタッチされ、**バインディング**を保持します。バインディングは**ロール**と**プリンシパル**のリストを結び付けます。**ロール**は**権限**の集合であり、`storage.objects.get` のような権限を API がチェックします。

プリンシパルには次のものが含まれます。

| プリンシパル | メモ |
|---|---|
| Google アカウント (ユーザー) | 個人の Google ID |
| Google グループ | 人間のアクセスに推奨 |
| サービス アカウント | ワークロード用の ID (レッスン 4.2) |
| Cloud Identity または Workspace ドメイン | ドメイン内の全員 |
| Workforce および Workload Identity プールの ID | フェデレーション経由の外部 ID |
| `allUsers`、`allAuthenticatedUsers` | すべての人、または Google アカウントを持つすべての人。適切な場面はごくわずか |

### ロールの種類

| 種類 | 説明 | 推奨事項 |
|---|---|---|
| **基本ロール** (Owner、Editor、Viewer) | ほとんどのサービスにまたがる非常に広範なロール | 本番環境では避けます |
| **事前定義ロール** | サービスごとに Google が管理するきめ細かいロール (例: `roles/storage.objectViewer`) | デフォルトの選択肢 |
| **カスタム ロール** | 選択した権限セットからプロジェクトまたは組織レベルで定義するロール | 適合する事前定義ロールがなく、保守コストを受け入れられる場合 |

事前定義ロールはサービスの進化に合わせて Google によって更新されます。カスタム ロールは自動更新されないため、新機能に必要な権限は自身で追加する必要があります。カスタム ロールにはリリース ステージと権限数の上限があります。

### 継承

ポリシーは**下位に継承**されます。組織で付与されたロールは、配下のすべてのフォルダー、プロジェクト、リソースに適用されます。有効なアクセス権は、リソースから組織までのポリシーの和集合です。権限を少なくする方法は、より下位のレベルで付与することであり、下位レベルで差し引こうとすることではありません。権限を明示的にブロックするには **IAM 拒否ポリシー** (レッスン 4.1b) を使用します。

### 最小権限のためのツール

**IAM Recommender** は、プリンシパルが過去 90 日間に使用していないロールの削除を提案し、観測された利用状況をカバーする代替ロールを提示します。**Policy Troubleshooter** は、プリンシパルがある操作を実行できる、またはできない理由を説明します。**Policy Analyzer** は「誰がこのリソースにアクセスできるか」「このユーザーは何にアクセスできるか」という問いに答えます。管理アクティビティ監査ログには各ポリシー変更が記録されます。

### ロールを付与できる場所

IAM 許可ポリシーは、組織、フォルダー、プロジェクト、および Cloud Storage バケットや Pub/Sub トピックなど多くの個別リソース レベルでアタッチできます。ポリシーは下位に継承されるため、フォルダーに付与されたロールはその中のすべてのプロジェクトに適用されます。要件を満たす最も低いレベルで付与し、入社や退職を 1 か所で管理できるよう、個人ユーザーよりもグループを優先します。

## 階層全体へ最小権限を付与する

アナリストには、1 つのプロジェクトでの BigQuery クエリ権限と 1 つのバケットへの読み取りアクセス権のみを付与します。次のアナリストが入社した際にポリシーを変更せずグループに追加するだけで済むよう、グループを使用します。

```bash
gcloud projects add-iam-policy-binding ecom-data-dev-4823 \
  --member="group:data-analysts@retail.example" --role="roles/bigquery.jobUser"

gcloud projects add-iam-policy-binding ecom-data-dev-4823 \
  --member="group:data-analysts@retail.example" --role="roles/bigquery.dataViewer"

gcloud storage buckets add-iam-policy-binding gs://retail-exports-dev \
  --member="group:data-analysts@retail.example" --role="roles/storage.objectViewer"
```

`roles/bigquery.jobUser` によりグループはクエリ ジョブを実行でき、`roles/bigquery.dataViewer` によりテーブル データを読み取れます。どちらもデータセットを変更することはできません。設定内容を確認します。

```bash
gcloud projects get-iam-policy ecom-data-dev-4823 \
  --flatten="bindings[].members" \
  --filter="bindings.members:group:data-analysts@retail.example" \
  --format="table(bindings.role)"
```

ユーザーが拒否される理由を確認します。Policy Troubleshooter はコンソールに用意されており、CLI でも同じチェックを実行できます。

```bash
gcloud policy-troubleshoot iam //cloudresourcemanager.googleapis.com/projects/ecom-data-dev-4823 \
  --principal-email=ana@retail.example --permission=bigquery.jobs.create
```

選択する前にロールの中身を確認します。

```bash
gcloud iam roles describe roles/bigquery.dataViewer --format="value(includedPermissions)"
gcloud iam list-testable-permissions //cloudresourcemanager.googleapis.com/projects/ecom-data-dev-4823 --filter="name:bigquery.jobs"
```

必要な場合にのみカスタム ロールを作成します。YAML で権限を定義し、プロジェクトに作成します。

```bash
cat > analyst-role.yaml <<'EOF'
title: "Report Runner"
description: "Run queries and view results, no writes"
stage: GA
includedPermissions:
- bigquery.jobs.create
- bigquery.tables.getData
- bigquery.tables.get
- bigquery.datasets.get
EOF
gcloud iam roles create reportRunner --project=ecom-data-dev-4823 --file=analyst-role.yaml
```

退職時にはグループから削除してアクセスを取り消し、Recommender でロールを見直します。

```bash
gcloud recommender recommendations list --project=ecom-data-dev-4823 --location=global \
  --recommender=google.iam.policy.Recommender --format="table(name,primaryImpact.category,stateInfo.state)"
```

Terraform では、`google_project_iam_binding` (ロールの全メンバーを置換する) よりも `google_project_iam_member` (メンバーを 1 人追加する) を優先し、ポリシー全体を管理するのでない限り `google_project_iam_policy` はロックアウトの原因になり得るため使用しません。

### 監査での指摘事項を回避する

| 指摘事項 | 対策 |
|---|---|
| 本番環境に 6 人の Owner | グループ経由で事前定義ロールを使用し、監視下の緊急用 (break-glass) Owner アカウントは 1 ～ 2 個に留めます |
| 退職済みの業務委託者がまだアクセス可能 | ID ライフサイクルを通じてグループから削除し、一時アクセスには期限付き条件を使用します |
| 至るところに個人単位の付与がある | グループに付与し、ID プロバイダー側でメンバーシップを管理します |
| ロールが一度もレビューされていない | Recommender と Policy Analyzer による定期レビューをスケジュールします |

後のレビューでなぜグループがそのロールを保持し誰が承認したかを確認できるよう、各付与をチケット参照とともに記録します。

```oca-lab
{
  "id": "ace-l-4-1-iam-least-priv",
  "type": "policy",
  "title": "Cloud IAM 最小権限ロール監査",
  "prompt": "CI グループに staging バケット読取とログ閲覧だけを許可し、削除と setIamPolicy を拒否する最小設定にしてください。",
  "trademark": "Google Cloud ドキュメントに基づくシミュレーションです。Google Cloud、gcloud、Compute Engine、GKE、Cloud Storage、Cloud IAM は Google LLC の商標です。OpenCert Academy は Google と提携または推奨されていません。",
  "rules": [
    {
      "id": "iam-obj-viewer",
      "effect": "ALLOW",
      "subject": "group:ci-readers",
      "action": "storage.objects.get",
      "resource": "bucket/staging-artifacts",
      "enabled": true
    },
    {
      "id": "iam-log-viewer",
      "effect": "ALLOW",
      "subject": "group:ci-readers",
      "action": "logging.logEntries.list",
      "resource": "project/ecom-dev",
      "enabled": false
    },
    {
      "id": "iam-legacy-admin",
      "effect": "ALLOW",
      "subject": "group:ci-readers",
      "action": "storage.objects.delete",
      "resource": "bucket/staging-artifacts",
      "enabled": true
    },
    {
      "id": "iam-deny-owner",
      "effect": "DENY",
      "subject": "group:ci-readers",
      "action": "resourcemanager.projects.setIamPolicy",
      "resource": "project/ecom-dev",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "staging バケットの成果物読取",
      "subject": "group:ci-readers",
      "action": "storage.objects.get",
      "resource": "bucket/staging-artifacts",
      "expect": "ALLOW",
      "explain": "Storage Object Viewer で読取を許可します。"
    },
    {
      "label": "Cloud Logging エントリー閲覧",
      "subject": "group:ci-readers",
      "action": "logging.logEntries.list",
      "resource": "project/ecom-dev",
      "expect": "ALLOW",
      "explain": "診断用に Logs Viewer (logging.logEntries.list) を有効化します。"
    },
    {
      "label": "staging バケットの成果物削除",
      "subject": "group:ci-readers",
      "action": "storage.objects.delete",
      "resource": "bucket/staging-artifacts",
      "expect": "DENY",
      "explain": "過度に広い旧削除権限を外します。"
    },
    {
      "label": "プロジェクト IAM ポリシー変更",
      "subject": "group:ci-readers",
      "action": "resourcemanager.projects.setIamPolicy",
      "resource": "project/ecom-dev",
      "expect": "DENY",
      "explain": "読取専用グループへ setIamPolicy は付与しません。"
    }
  ]
}
```

## 運用上の注意点

- **ブロック解除のために安易に Editor を付与する。** ほぼすべてのサービスに及ぶため、特定の事前定義ロールを探します。
- **必要なのが 1 プロジェクトだけなのに組織レベルで付与する。** 継承によりすべてに権限が広がります。
- **下位レベルでの付与でアクセス権を減らせると思い込む。** 許可ポリシーは加算のみです。
- **`allAuthenticatedUsers` を使用する。** 自社メンバーだけでなく、Google アカウントを持つ世界中の誰もが対象になります。
- **ロール バインディング全体を置き換えてしまう。** `set-iam-policy` や Terraform の `binding` リソースは、記述し忘れたメンバーを削除してしまいます。
- **古い権限のままのカスタム ロール。** サービスが変化したときに見直します。

:::warning 基本role (Owner、Editor、Viewer)はproduction向けには広すぎる
必要なresourceまたはprojectにscopeした**predefined role** (例: `roles/storage.objectViewer`、`roles/logging.logWriter`)を優先します。predefined roleで要件を満たせない狭い例外に限って**custom role**を使い、個々のuser emailではなく**Google Groups**へIAM roleを付与します。
:::

:::predict あるdeveloperがfolder levelで`roles/viewer`を持ち、そのfolder配下のprojectにある開発用bucket 1つで`roles/storage.objectAdmin`を付与されました。このbucketで有効になるpermissionは何ですか。
IAM allow policyは**加算され、下位へ継承**されます。このdeveloperはfolderから継承した`roles/viewer`と、そのbucketで付与された`roles/storage.objectAdmin`を合わせて持ちます。
:::

監査を終える前に**Policy Troubleshooter**または`gcloud asset analyze-iam-policy`でIAM変更を検証します。team再編時には古い直接user bindingも削除します。

folderとproject ownerと四半期ごとにIAM access reviewを行います。inactive group memberを外し、広すぎるpredefined roleを絞り、旧基本role (`Owner`、`Editor`、`Viewer`)を対象を限定したleast-privilege grantへ置き換えます。高権限の変更は**Cloud Audit Logs**で確認し、承認ticket IDをIAM binding descriptionまたはchange recordに記録して監査に備えます。

userから予想外のaccessやdeny requestの報告があれば、Policy Troubleshooterでorganization、folder、project、resourceの全階層におけるeffective IAM permissionを確認します。Google Groupsにpredefined roleを付与し、Cloud Identityでonboarding/offboardingを一元管理します。

Google Cloud IAM groupとidentity provider teamの対応関係を正確に保ちます。退職者をgroupから外した時点でcloud accessも自動的に失効します。

IAM policy変更はnon-production projectで先に確認し、rollbackしやすいよう検証済みpolicy snapshotをchange ticketに保存します。

:::exam-lens 試験で問われるポイント
- 要件を満たす最も狭い事前定義ロールを選択します。
- 階層内で権限を付与すべき適切なレベルを判断します。
- 継承とポリシーの和集合の仕組みを説明します。
- Policy Troubleshooter と Recommender を使ってアクセスを理解し削減します。
- 適合する事前定義ロールがない場合にのみカスタム ロールを選択します。
:::
