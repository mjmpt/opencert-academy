---
id: ace-l-1.1b
exam: gcp-ace
lang: ja
title: "API、クォータ、gcloud CLI、最初のアクセスの有効化"
summary: "新しいプロジェクトを作業用に準備します。API を有効にし、クォータを確認し、gcloud 構成を使用し、グループに最初のロールを付与します。"
---

## シナリオ

新しい `ecom-web-dev-4822` プロジェクトが存在します。開発者が GKE クラスタを作成しようとすると、プロジェクトで Kubernetes Engine API が使用されていないことを示すエラーが発生しました。その後、同じ開発者が `europe-west4` に 2 つ目の大きな VM を作成するときにクォータ エラーに達しました。最後に、3 人の請負業者が 2 週間の読み取りアクセスを必要としています。それぞれの問題を説明して修正し、チームの作業パターンを設定する必要があります。

## 押さえておくべきこと

### API はプロジェクトごとに有効になります

ほぼすべての Google Cloud プロダクトは、`compute.googleapis.com` や `container.googleapis.com` などの API として公開されています。API を使用するには、プロジェクトで API を **有効** にする必要があります。API を有効にすること自体には費用はかかりませんが、リソースを作成して課金が発生する前に有効化が必要です。IAM 権限だけでは不十分であり、API が有効になるまで、オーナー ロールを持つユーザーでも `SERVICE_DISABLED` エラーが発生します。

```bash
gcloud services list --available --filter="name:compute"
gcloud services enable compute.googleapis.com container.googleapis.com
gcloud services list --enabled
```

有効にするには、Service Usage 管理者ロールに含まれる `serviceusage.services.enable` 権限が必要です。ロックダウンされた環境では、プラットフォーム チームが Terraform を介して `google_project_service` を使用して API を有効にします。他のサービスが依存する API を無効にすると、`--force` を渡さない限り失敗し、リソースが削除される可能性があるため、警告をよく確認してください。

### クォータと制限

クォータは、プロジェクトが使用できるリソースの量を制限し、予期しない過剰使用からユーザーを保護するとともに、Google 側の容量の急変を防ぎます。レート クォータ (1 分あたりのリクエスト数) と割り当てクォータ (リージョン内の CPU 数など) があります。クォータはプロジェクトごとに、多くの場合はリージョンごとに設定されます。クォータの引き上げは、コンソールの **クォータとシステム制限** ページまたは Cloud Quotas API を通じてリクエストできます。また、クォータ **アジャスター** は、使用量の増加に応じて一部の制限を自動的に引き上げることができます。クォータは、引き上げることができない厳密な技術的境界である **システム制限** とは異なります。

`QUOTA_EXCEEDED` または「Quota 'CPUS' exceeded」というエラーで操作が失敗した場合、正しい対処方法は、どのリージョンのどのクォータかを特定し、引き上げをリクエストするか、ワークロードを別のリージョンに配置することです。未使用のリソースを削除することでもクォータを解放できます。

### gcloud CLI と Cloud Shell

`gcloud` は、ほとんどのサービス向けのコマンドライン ツールです。設定は、アカウント、プロジェクト、デフォルトのリージョン、ゾーンなどのプロパティの名前付きセットである **構成** に保存されます。複数のプロジェクトを扱う場合は、誤ったプロジェクトに対してコマンドを実行しないように、プロジェクトごとに 1 つの構成を作成します。

```bash
gcloud config configurations create dev-4822
gcloud config set account dev.lead@retail.example
gcloud config set project ecom-web-dev-4822
gcloud config set compute/region europe-west4
gcloud config set compute/zone europe-west4-a
gcloud config configurations list
gcloud config configurations activate dev-4822
```

**Cloud Shell** は、gcloud、Terraform、その他のツールがすでにインストールされ、ユーザーとして認証済みのブラウザベース シェルです。永続的なホーム ディレクトリが付属しているため、そこに保存したスクリプトはセッション間で維持されます。あらゆるマシンからの素早い作業に適しています。自動化には、サービス アカウントと CI システムにインストールされた CLI を使用します。

### 初回アクセス

作業が行われる **フォルダー** または **プロジェクト** の **グループ** に対して事前定義ロールを付与します。たとえば、請負業者グループに開発プロジェクトの `roles/viewer` を付与します。時間制限付きアクセスでは、有効期限付きの IAM **条件** (レッスン 4.1b) を使用するため、誰かが削除するのを忘れてもアクセス権が自動的に終了します。

## 実際の仕組み

これは、プラットフォーム エンジニアによって一度実行される、新しいプロジェクトのセットアップ ルーチンです。

```bash
# 1. Target the project
gcloud config set project ecom-web-dev-4822

# 2. Enable the APIs the team needs
gcloud services enable \
  compute.googleapis.com \
  container.googleapis.com \
  run.googleapis.com \
  logging.googleapis.com \
  monitoring.googleapis.com

# 3. Give the developer group edit access to compute only, and the contractors read access
gcloud projects add-iam-policy-binding ecom-web-dev-4822 \
  --member="group:developers@retail.example" --role="roles/compute.admin"
gcloud projects add-iam-policy-binding ecom-web-dev-4822 \
  --member="group:contractors@retail.example" --role="roles/viewer" \
  --condition='expression=request.time < timestamp("2026-12-15T00:00:00Z"),title=contractor-2-weeks'

# 4. Inspect what is in place
gcloud projects get-iam-policy ecom-web-dev-4822 --format="table(bindings.role,bindings.members)"
```

クォータの問題は個別に処理します。`gcloud compute regions describe europe-west4` を使用してリージョン クォータを確認し、`quotas` フィールドを読み取って制限に達している `CPUS` を特定したうえで、コンソールで引き上げをリクエストするか、VM を `europe-west1` に移動します。リクエストが緊急でレイテンシが許容される場合は、別のリージョンへの移動の方が迅速です。

Terraform で同じ API セットアップを記述すると、再現性を保てます。

```hcl
resource "google_project_service" "apis" {
  for_each = toset(["compute.googleapis.com", "container.googleapis.com", "run.googleapis.com"])
  project  = "ecom-web-dev-4822"
  service  = each.key
  disable_on_destroy = false
}
```

### 簡単な比較

| 問題メッセージ | 原因 | 修正 |
|---|---|---|
| プロジェクトで API が使用されていません | API が有効になっていません | `gcloud services enable` |
| リソースに対する権限が拒否されました | IAM ロールが不足しています | グループにロールを付与する |
| 制約違反 | 組織のポリシー | ポリシーまたは設計を変更する |
| クォータを超過しました | プロジェクトまたはリージョンの上限 | 引き上げをリクエストするかリージョンを変更する |

### 短いトラブルシューティング ルーチン

新しいプロジェクトでデプロイが失敗した場合は、毎回同じ順序で確認してください。まず正確なエラーを読み、API、権限、制約、クォータのどれに関する問題かを把握します。次に、`gcloud config list` を確認して、意図したアカウントとプロジェクトを対象にしているか確かめます。リソースが「見つからない」最も一般的な原因は、間違ったプロジェクトでコマンドを実行していることです。3 番目に、`gcloud services list --enabled` を実行し、必要な製品と比較します。4 番目に、`gcloud auth list` とコンソールの Policy Troubleshooter を使用して ID を確認します。これにより、プリンシパルがリソースに対する権限を保持しているかどうかがわかります。これらの手順を確認した後にのみ、ロールやクォータの引き上げをリクエストしてください。このルーチンにより、各ステップで原因の候補をまとめて除外でき、管理者が変更を承認する前に必要な根拠も揃うため、時間を節約できます。

## よくある落とし穴

- **「権限が拒否されました」と「API が有効になっていません」を同じものとして扱うこと。** 急いでいると似て見えますが、まずエラーコードを確認してください。
- **間違った構成を使用すること。** デフォルト構成を切り替えていなかったために本番プロジェクトに対して `gcloud` を実行してしまうのは、典型的な障害原因です。構成にはプロジェクト名を付け、`gcloud config list` で確認してください。
- **予算を確認せずにクォータを引き上げること。** クォータを大きくすると、より多くの支出が可能になります。リクエストとあわせて予算アラートも設定してください (レッスン 1.2)。
- **すべての API を有効にすること。** 有効にする API が増えるほど、攻撃対象領域と監査範囲が広がります。使用するものだけを有効にし、Terraform の `disable_on_destroy` は慎重に使用してください。
- **ダウンロードしたユーザー資格情報をビルド サーバーで共有すること。** 代わりに、ワークロードにアタッチされたサービス アカウントを使用してください (レッスン 4.2)。
- **作業を進めるためだけにオーナー ロールを付与すること。** オーナーと編集者は権限の広い基本ロールです。業務範囲に絞った事前定義ロールを使用してください。

## 試験のポイント

- IAM ではなく、無効化された API によって引き起こされたエラーを特定します。
- CLI から API を有効にする方法と、有効な API 一覧を確認する場所を理解します。
- クォータの引き上げをリクエストするか、リージョンを変更するかを判断します。
- gcloud 構成を使用して、複数のプロジェクトを安全に管理します。
- 短期アクセスには、グループベースの期限付き付与を選択します。

## まとめ

- API はプロジェクトごとに有効になり、リソースを作成する前に有効化が必要です。
- クォータはプロジェクトごと、多くの場合リージョンごとに設定されており、システム制限とは異なり、リクエストに応じて引き上げることができます。
- gcloud 構成にはアカウント、プロジェクト、デフォルトの場所が保持されるため、環境ごとに 1 つ作成して使い分けます。
- Cloud Shell は、迅速な管理作業のための事前認証済みシェルです。
- グループにロールを付与し、一時的なアクセスには有効期限付きの条件を設定します。
- Terraform でセットアップをコードとして管理し、すべてのプロジェクトが同じ方法で構築されるようにします。
