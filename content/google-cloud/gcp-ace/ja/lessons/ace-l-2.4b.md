---
id: ace-l-2.4b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.4]
lang: ja
title: "Terraform と Infrastructure Manager を使用した Infrastructure as Code"
summary: "Terraform でインフラストラクチャを記述し、リモート state を用いて安全に plan と apply を実行し、Infrastructure Manager と Config Connector の位置づけを理解します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/terraform/get-started-with-terraform
    title: "Get started with Terraform on Google Cloud (Google Cloud)"
    checked: 2026-11-23
    expect: ["terraform"]
  - url: https://cloud.google.com/infrastructure-manager/docs/overview
    title: "Infrastructure Manager overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["infrastructure manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
3 つの環境が手動で構築され、構成のズレが生じています。ステージング環境には本番環境にないファイアウォール ルールがあり、リリースまでバグが隠れていました。ネットワーク、VM、バケットをコードとして定義し、プル リクエストで変更をレビューし、サイズを変えつつ同じ定義を 3 つの環境すべてに適用するように求められます。
:::

## Terraform ワークフローと Infrastructure Manager

### Infrastructure as Code を使用する理由

**Infrastructure as Code (IaC)** は、バージョン管理下のファイルでリソースの望ましい状態を管理します。これにより、レビュー、履歴管理、再現性、環境の再構築が可能になります。Google Cloud はいくつかのアプローチをサポートしています。

| ツール | メモ |
|---|---|
| Terraform | 広く使われている宣言型ツール (プロバイダー `hashicorp/google`)、マルチクラウド対応 |
| Infrastructure Manager | Terraform 構成をマネージドで実行し、state とリビジョンを保持する Google サービス |
| Config Connector | Google Cloud リソースを Kubernetes オブジェクトとして管理 |
| Deployment Manager | 古い Google サービス (現在は非推奨の選択肢) |
| gcloud スクリプト | 命令型で迅速だが、state やドリフト検出機能がない |

### Terraform ワークフロー

Terraform は **リソース** を宣言する `.tf` ファイルを読み取り、既存の構成を記録する **state** ファイルと比較してプランを計算します。

1. `terraform init` はプロバイダーをダウンロードし、バックエンドを構成します。
2. `terraform plan` は何が変更されるかを表示します。差分として読み取ります (`+` は作成、`~` はインプレース更新、`-/+` は置換)。
3. `terraform apply` は、通常は承認後に変更を適用します。
4. `terraform destroy` は構成が管理するすべてのリソースを削除します。

**state** はノート PC 上ではなく、リモートに保存してロックする必要があります。Cloud Storage バケットが一般的なバックエンドであり、オブジェクトのバージョニングを有効にします。state には機密値が含まれる可能性があるため、バケットへのアクセスを制限してください。**変数** は環境をパラメーター化し、**出力 (output)** は IP アドレスなどの値を公開し、**モジュール** は再利用可能なパターンをパッケージ化します。

Terraform は ADC で認証します。パイプラインではキー ファイルを不要にするため Workload Identity Federation または権限借用を使用します。

### Infrastructure Manager

**Infrastructure Manager** は Cloud Storage バケットまたは Git リポジトリから Terraform 構成を取得し、指定したサービス アカウントで実行し、リビジョンと state を伴う **デプロイメント** として記録します。独自のランナーを運用することなく Google Cloud ネイティブに Terraform を適用でき、プレビュー機能も備えています。

## 宣言的に計画・適用・ドリフト確認する

1 つの環境の小規模な構成:

```hcl
terraform {
  required_providers {
    google = { source = "hashicorp/google", version = "~> 6.0" }
  }
  backend "gcs" {
    bucket = "retail-tfstate-prod"
    prefix = "network"
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}

variable "project_id" {
  type = string
}

variable "region" {
  type    = string
  default = "europe-west4"
}

variable "machine_type" {
  type    = string
  default = "e2-small"
}

resource "google_compute_network" "vpc" {
  name                    = "retail-vpc"
  auto_create_subnetworks = false
}

resource "google_compute_subnetwork" "app" {
  name                     = "app"
  ip_cidr_range            = "10.20.0.0/20"
  network                  = google_compute_network.vpc.id
  private_ip_google_access = true
}

resource "google_compute_instance" "web" {
  name         = "web-1"
  machine_type = var.machine_type
  zone         = "${var.region}-a"
  boot_disk { initialize_params { image = "debian-cloud/debian-12" } }
  network_interface { subnetwork = google_compute_subnetwork.app.id }
}

resource "google_storage_bucket" "assets" {
  name                        = "${var.project_id}-assets"
  location                    = "EU"
  uniform_bucket_level_access = true
}

output "web_internal_ip" { value = google_compute_instance.web.network_interface[0].network_ip }
```

変数ファイルを使用して環境ごとに実行します。

```bash
terraform init
terraform plan  -var-file=envs/prod.tfvars -out=prod.plan
terraform apply prod.plan
```

まず、この構成の外で、バージョン管理を使用して状態バケットを作成します。

```bash
gcloud storage buckets create gs://retail-tfstate-prod --location=europe-west4 --uniform-bucket-level-access
gcloud storage buckets update gs://retail-tfstate-prod --versioning
```

既存のリソースを管理対象にするには、まずインポートしてから `terraform plan` で変更がないことを確認します。

```bash
terraform import google_compute_instance.web projects/ecom-web-prod-4821/zones/europe-west4-a/instances/web-1
```

Git リポジトリから Infrastructure Manager 経由で同じコードを実行します。

```bash
gcloud infra-manager deployments apply projects/ecom-web-prod-4821/locations/europe-west4/deployments/network \
  --service-account=projects/ecom-web-prod-4821/serviceAccounts/tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com \
  --git-source-repo=https://github.com/retail/infra.git --git-source-directory=network --git-source-ref=main \
  --input-values=project_id=ecom-web-prod-4821
```

コード上で誰も行っていない変更を `plan` が検出した場合、それがドリフトです。apply を実行して手動変更を元に戻すか、コードを編集して変更を受け入れるかを判断します。

### レビューの習慣

CI で `terraform fmt` と `terraform validate` を実行し、すべてのプル リクエストにプランを投稿し、apply 前の承認を必須にして、環境ごとに個別の state を使用します。データベースなどのステートフル リソースに対する `-/+` (置換) は、人間による確認が必要な停止サインとして扱います。

### 複数の環境向けにコードを構造化する

主に 2 つのパターンが使われます。1 つ目は、単一の構成ディレクトリに対して異なる変数ファイルと別個のバックエンド (`envs/dev.tfvars`、`envs/prod.tfvars`) を適用する方法です。シンプルでコードを 1 箇所に保てます。2 つ目は、共有の **モジュール** に構成パターンをまとめ、各環境には独自の入力値と独自の state を持ってモジュールを呼び出す小さなルート構成を置く方法です。ファイル構成のコストは少し増えますが、環境ごとに独立したプランと影響範囲 (blast radius) を持てるため、開発環境とは異なるスケジュールで本番環境を変更する必要がある場合に適しています。

モジュールとプロバイダーはバージョン管理します。プロバイダーをメジャー バージョン範囲で固定し、`.terraform.lock.hcl` ファイルをコミットし、モジュールの変更を開発、ステージング、本番の順に昇格させます。本番環境のプランがステージングでレビューしたプランと異なる場合は、承認する前に理由を調査してください。

### ポリシーと安全性のチェック

パイプラインに自動チェックを追加します。`terraform validate` は構文の問題を検出し、リンターは命名規則やラベルを強制でき、Policy as Code ツールはファイアウォールを `0.0.0.0/0` に開放するプランや均一なアクセスなしでバケットを作成するプランを拒否できます。チェックをすり抜けた場合でも、組織のポリシー (レッスン 1.1) がクラウド側のガードレールとして機能します。破壊的な変更のリスクに対しては、データベースや state バケットに `lifecycle { prevent_destroy = true }` を設定し、Cloud SQL や VM インスタンスの `deletion_protection` など、リソース自体が備える削除保護設定を使用します。

### Google 提供モジュールの使用

Google はプロジェクト、VPC、GKE など向けに **Cloud Foundation Toolkit** モジュールを公開しています。推奨設定が組み込まれており、すべてを一から書く手間を省けます。ただしデフォルト値が自社のポリシーと一致しない場合があるため、使用前に入力とデフォルト値を確認してください。必要なリソースが 1 つだけの場合は、モジュールより通常のリソース ブロックを直接記述する方が明確です。

## 運用上の注意点

- **ノート PC 上に state を保持すること。** アクセス制限されたロック対応のリモート バックエンドを使用してください。
- **Terraform で作成した後にコンソールでリソースを編集すること。** これによりドリフトが発生します。
- **すべてを 1 つの巨大な state にまとめること。** 1 つのミスが全環境に影響します。環境とレイヤーごとに分割してください。
- **シークレットを変数やファイルに保存すること。** Secret Manager を参照し、state へのアクセスを厳しく制限してください。
- **プランを確認せずに apply を実行すること。** データベースやディスクの置換によってデータが失われる可能性があります。
- **パイプラインに広範なオーナー資格情報を使用すること。** デプロイ担当アカウントには必要なロールのみを付与してください。

:::warning Terraform stateをproduction credentialと同じように保護する
Terraform state fileには機微なmetadata、resource ID、生成されたsecretが含まれる場合があります。stateはversioningと暗号化を有効にした**Cloud Storage remote bucket**に保管し、IAM accessを制限してstate lockingを有効にします。個人laptop内やpublic Git repositoryへ置かないでください。
:::

:::predict 2人のengineerがlocal state fileに対して同時に`terraform apply`を実行し、重複subnetを作ってstateがずれています。team workflowでこれを防ぐGoogle Cloudの機能は何ですか。
lockingを有効にした**remote GCS backend**または**Infrastructure Manager**のmanaged executionを使います。これにより同時applyを順番に実行し、全員が1つの信頼できるstateを基準にplanできます。
:::

productionでapplyする前に、pull request check内で`terraform plan` (またはInfrastructure Manager preview)を実行します。stateful resource (Cloud SQL instance、VPC subnet、KMS key ring) が予期せずdestroy-and-recreateされるplanは、reviewを止めて確認します。

Terraform configuration全体でmoduleのowner、backend bucket名、version pinningを明確にします。Google providerのupgradeをproduction障害ではなく、予測可能なpull requestで行えます。`terraform plan`をconsole stateと定期的に比べ、手作業によるout-of-band変更が修復困難なdriftになる前に見つけます。

各root moduleでTerraform required_versionとprovider constraintをpinし、CI runnerとdeveloper workstationがreview時に同じresource schemaを評価するようにします。read-only plan artifactをpull request logへ保存し、承認者がmerge前に追加、更新、削除の内容を確認できるようにします。

:::exam-lens 試験で問われるポイント
- init、plan、apply のワークフローと state の役割を説明します。
- 反復可能なプロビジョニングには、アドホック スクリプトではなく Terraform または Infrastructure Manager を選択します。
- 置換やドリフトがないかプランを読み取ります。
- state をリモートに保ち、認証情報をキーレスに保ちます。
- Config Connector を Kubernetes スタイルの選択肢として認識します。
:::
