---
id: ace-l-4.2
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-4.2]
lang: ja
title: "サービス アカウント: 種類、ロール、ワークロードへのアタッチ"
summary: "ユーザー管理アカウントとデフォルト アカウントの違い、VM・Cloud Run・GKE へのアタッチ、最小権限ロールの付与など、サービス アカウントの正しい作成と利用方法を学びます。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/service-account-overview
    title: "Service accounts overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["service account"]
  - url: https://cloud.google.com/iam/docs/best-practices-for-managing-service-account-keys
    title: "Best practices for managing service account keys (Google Cloud)"
    checked: 2026-11-23
    expect: ["key"]
  - url: https://cloud.google.com/iam/docs/roles-overview
    title: "Roles and permissions (Google Cloud)"
    checked: 2026-11-23
    expect: ["basic", "predefined"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
VM 上の夜間ジョブが Cloud Storage にデータをエクスポートしています。この VM がプロジェクトの Editor ロールを持つデフォルトの Compute Engine サービス アカウントを使用しているため動作していますが、スキャンによって過剰な権限を持つアカウントとしてフラグが立てられ、さらに開発者のノート PC にはダウンロード済みの JSON キーが保存されていました。この構成を、専用のサービス アカウント、最小限のロール、キーレス運用に置き換えます。
:::

## サービスアカウント種別とワークロード紐付け

### サービス アカウントとは

**サービス アカウント**は人間ではなくアプリケーションやワークロード用の ID であり、`export-job@PROJECT_ID.iam.gserviceaccount.com` のようなメール アドレスを持ちます。重要な点が 2 つあります。サービス アカウントは**プリンシパル** (リソースに対するロールを付与される側) であると同時に、**リソース** (ワークロードをそのアカウントとして実行する権限や権限借用を行う権限など、他のユーザーにロールを付与される側) でもあります。

種類:

| 種類 | 説明 |
|---|---|
| ユーザー管理 | ユーザー自身が作成します。ワークロードのベスト プラクティスです |
| デフォルト | 一部のサービス (Compute Engine、App Engine) で自動作成されます。組織ポリシーの設定によっては、デフォルトで Editor ロールを持ちます |
| Google 管理 (サービス エージェント) | ユーザーの代理として動作するために Google サービスが使用するアカウントで、`service-PROJECT_NUMBER@...` のような名前を持ちます。Google が管理します |

### サービス アカウントのアタッチ

Google Cloud 上のワークロードは**アタッチ**によって認証情報を取得します。VM、Cloud Run サービス、Cloud Run 関数、GKE ノード プール、または Pod (GKE 用 Workload Identity Federation 使用時) がサービス アカウントとして実行され、クライアント ライブラリがキー ファイルなしで**メタデータ サーバー**から有効期間の短いトークンを取得します。リソースにサービス アカウントをアタッチするには、リソースを作成するユーザーにそのサービス アカウントに対する**サービス アカウント ユーザー** ロール (`roles/iam.serviceAccountUser`) が必要です。この「代理実行 (act as)」権限により、本来使うべきでない強力なサービス アカウントが勝手に利用されるのを防ぎます。

### キー

**サービス アカウント キー**は、どこからでも利用でき、デフォルトでは有効期限のないダウンロード可能な認証情報です。キーはリポジトリやノート PC へ流出しやすく、クラウド侵害の主な原因となっています。アタッチ、**権限借用 (impersonation)**、または **Workload Identity Federation** (レッスン 4.2b) を優先します。組織ポリシー `iam.disableServiceAccountKeyCreation` でキーの作成をブロックでき、`iam.serviceAccountKeyExpiryHours` で有効期間を制限できます。どうしてもキーが避けられない場合は、ローテーションを行い、Secret Manager に保管して使用状況を監視します。

### ロールの付与

サービス アカウントへのロール付与は他のプリンシパルと同様に行い、最も狭いリソースを指定します。エクスポート ジョブの例では、1 つのバケットに対する `roles/storage.objectCreator` です。サービス アカウント**に対する**ロールを他のユーザーに付与することで、誰がそのアカウントを使用できるかを制御します。

| サービス アカウント上のロール | 許可される操作 |
|---|---|
| `roles/iam.serviceAccountUser` | アカウントをリソースにアタッチし、そのアカウントとして実行します |
| `roles/iam.serviceAccountTokenCreator` | トークンを作成し、権限を借用します |
| `roles/iam.serviceAccountAdmin` | サービス アカウント自体を管理します |
| `roles/iam.serviceAccountKeyAdmin` | キーを管理します |

迷った場合は削除ではなく無効化します。無効化したアカウントは動作を停止し、後から再度有効化できますが、削除したアカウントは短期間しか復元できません。

### 命名と所有権

各サービス アカウントには、どのワークロードが使用し誰が所有しているかが分かる明確な名前と説明を付けます (例: "orders-api runtime, owner: payments team")。多くのサービスで 1 つのアカウントを使い回すのではなくワークロードごとに 1 つのサービス アカウントを使用することで、権限を狭く保ち、監査ログでもどのワークロードが操作したかを判別できます。使われなくなったサービス アカウントは削除前に無効化し、影響が出ないかを先に確認します。

## 専用 ID をコンピュートへ割り当てる

エクスポート ジョブ専用のアカウントを作成し、狭いロールを 1 つ付与します。

```bash
gcloud iam service-accounts create export-job \
  --display-name="Nightly export job" --project=ecom-data-dev-4823

gcloud storage buckets add-iam-policy-binding gs://retail-exports-dev \
  --member="serviceAccount:export-job@ecom-data-dev-4823.iam.gserviceaccount.com" \
  --role="roles/storage.objectCreator"
```

VM を作成するエンジニアがこのアカウントをアタッチできるようにだけ設定します。

```bash
gcloud iam service-accounts add-iam-policy-binding \
  export-job@ecom-data-dev-4823.iam.gserviceaccount.com \
  --member="group:data-engineers@retail.example" --role="roles/iam.serviceAccountUser"
```

VM にアタッチし、デフォルト アカウントと広範なスコープを置き換えます。

```bash
gcloud compute instances set-service-account export-vm --zone=europe-west4-a \
  --service-account=export-job@ecom-data-dev-4823.iam.gserviceaccount.com \
  --scopes=cloud-platform
```

サービス アカウントを変更する前に VM を停止しておく必要があります。デフォルト アカウントから過剰な権限付与を見つけて削除し、サービス アカウントのキーを一覧表示して不要なキーを削除します。

```bash
gcloud projects get-iam-policy ecom-data-dev-4823 \
  --flatten="bindings[].members" --filter="bindings.members:*compute@developer.gserviceaccount.com" \
  --format="table(bindings.role)"
gcloud iam service-accounts keys list --iam-account=export-job@ecom-data-dev-4823.iam.gserviceaccount.com
gcloud iam service-accounts keys delete KEY_ID --iam-account=export-job@ecom-data-dev-4823.iam.gserviceaccount.com
```

本当に必要な特定プロジェクトのみを例外として、組織全体でキーの作成をブロックします。

```bash
gcloud resource-manager org-policies enable-enforce iam.disableServiceAccountKeyCreation --organization=ORG_ID
```

Terraform での記述方法は次のとおりです。

```hcl
resource "google_service_account" "export" {
  account_id   = "export-job"
  display_name = "Nightly export job"
}

resource "google_storage_bucket_iam_member" "export_writer" {
  bucket = "retail-exports-dev"
  role   = "roles/storage.objectCreator"
  member = "serviceAccount:${google_service_account.export.email}"
}
```

サービス アカウント用の IAM Recommender を使って未使用のアカウントを検出します。`iam.googleapis.com/serviceAccount/authn_events_count` メトリクスと Activity Analyzer によりアカウントの最終認証日時が確認でき、古いアカウントの無効化判断に役立ちます。

### ワークロードが認証情報を取得する方法の選択

| ワークロードの実行場所 | 推奨される方法 |
|---|---|
| VM、Cloud Run、Cloud Run 関数、GKE ノード | アタッチされたユーザー管理サービス アカウント |
| GKE Pod | GKE 用 Workload Identity Federation |
| Google Cloud 外の CI システム | Workload Identity Federation |
| 開発者によるテスト | 権限借用、またはユーザー認証情報 |
| 他に代替手段がない場合 | Secret Manager に保管した短命のキー (監視付き) |

この所有権情報をサービス アカウントの説明欄とチームのインベントリに記録し、チームやワークロードが変わるたびに見直します。

所有者は年に 1 回これを確認する必要があります。

## 運用上の注意点

- **Editor 権限のついたデフォルト Compute Engine サービス アカウントをそのまま使う。** 専用アカウントに置き換えます。
- **多数のワークロードで 1 つのサービス アカウントを共有する。** 侵害時にすべてへ影響が及びます。ワークロードごとに 1 つ作成します。
- **プロジェクト レベルで `serviceAccountUser` を付与する。** プロジェクト内のどのアカウントとしてでも実行できてしまいます。特定のアカウントに対して付与します。
- **キー ファイルをリポジトリにコミットする。** 直ちにローテーションし、履歴から削除してキーレス認証へ移行します。
- **まだ使用中のサービス アカウントを削除する。** ワークロードが停止します。まず無効化して様子を見ます。
- **サービス エージェントを自分で編集するものと思い込む。** Google が管理しているため、ロールを削除するとサービスが破損します。

:::warning productionではdefault Compute Engine service accountに頼らない
default Compute EngineおよびApp Engine service accountには、過去に広すぎる**Editor (`roles/editor`)** roleが自動付与されていました (organization policyで無効にしていない場合)。workloadごとに**専用のuser-managed service account**を作り、applicationに必要なpredefined roleだけを付与します。
:::

:::predict web VMは単一のCloud Storage bucket (`gs://app-static-eu`)からfileを読み、logを書き込みます。最も整理されたidentity設定は何ですか。
専用service account (例: `web-reader@PROJECT.iam.gserviceaccount.com`)を作ってVMにattachします。そのaccountにはbucketだけを対象に`roles/storage.objectViewer`を、projectでは`roles/logging.logWriter`を付与します。
:::

developerまたはCI pipelineがVMやCloud Run serviceへservice accountをattachできるようにする場合、project全体ではなく**対象service account上で**`roles/iam.serviceAccountUser`を付与します。

Compute Engine、GKE、Cloud Run上で動くservice accountについて、毎月**IAM Recommender** insightを確認します。production trafficを妨げず未使用permissionを削除します。workload service account emailごとにowner team、attach先compute resource、grant済みpredefined roleを短いinventoryにまとめ、rotationと監査を早めます。

retired serviceから共有projectへのservice account impersonation pathが残らないよう、workload identity bindingとIAM conditionを定期確認します。stagingでもworkloadごとに専用accountを使い、production rollout前にpermission bugを見つけます。

incident調査ですぐ対応できるよう、service account display nameとdescriptionにowner teamとworkloadを明記します。

:::exam-lens 試験で問われるポイント
- サービス アカウントを作成し、狭いスコープのロールを付与します。
- VM、Cloud Run、GKE にサービス アカウントをアタッチし、アタッチに必要なロールを把握します。
- キーが危険である理由と、その代替手段を説明します。
- デフォルト、ユーザー管理、サービス エージェントの各アカウントを区別します。
- 組織ポリシーを使ってキーの作成をブロックします。
:::
