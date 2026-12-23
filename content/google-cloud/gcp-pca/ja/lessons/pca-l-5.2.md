---
id: pca-l-5.2
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-5.2]
lang: ja
title: "プログラムからGoogle Cloudを操作する"
summary: "コードとコマンドラインからGoogle Cloudを扱う方法です。Cloud ShellとCloud Code、gcloud、gsutilとbq、エミュレータ、Terraform、クライアントライブラリ、Application Default Credentialsによる認証、リトライやクォータなどのAPIのベストプラクティスを扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/sdk/gcloud
    title: "gcloud CLI overview"
    checked: 2026-11-24
    expect: ["gcloud"]
  - url: https://cloud.google.com/shell/docs/overview
    title: "Cloud Shell overview"
    checked: 2026-11-24
    expect: ["cloud shell"]
  - url: https://cloud.google.com/sdk/gcloud/reference/beta/emulators
    title: "gcloud beta emulators"
    checked: 2026-11-24
    expect: ["emulators"]
  - url: https://cloud.google.com/apis/docs/client-libraries-explained
    title: "Client libraries explained"
    checked: 2026-11-24
    expect: ["client libraries"]
  - url: https://cloud.google.com/docs/terraform/terraform-overview
    title: "Terraform on Google Cloud"
    checked: 2026-11-24
    expect: ["terraform"]
  - url: https://cloud.google.com/sdk/gcloud/reference/config/list
    title: "gcloud config list reference"
    checked: 2026-11-24
    expect: ["current Google Cloud project"]
  - url: https://cloud.google.com/docs/authentication/application-default-credentials
    title: "How Application Default Credentials works"
    checked: 2026-11-24
    expect: ["distinct from your gcloud credentials"]
  - url: https://cloud.google.com/docs/authentication/client-libraries
    title: "Authenticate with client libraries"
    checked: 2026-11-24
    expect: ["uses the credentials you have provided to ADC"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 自動化スクリプトを手動操作からgcloudおよびAPIへ移行する
あるスタートアップのエンジニアは、それぞれ異なる方法で Google Cloud を使っています。コンソールでクリックする人もいれば、プロジェクトIDを直接書き込んだシェルスクリプトを保持する人もいます。ダウンロードしたサービスアカウントのキーを使ってREST APIを呼び出すサービスを書いた人もいます。テストは共有の開発用のPub/Subトピックに対して実行されるため、他のエンジニアの作業を壊しています。CTOは、エンジニアとコードが Google Cloud とどうやり取りするかを標準化するよう、アーキテクトに求めています。どのツールを使うか、どう認証するか、ローカルでどうテストするか、そしてAPIをどう確実に呼び出すかです。
:::

## gcloud CLI、REST/gRPC API、クライアントライブラリ、Terraformを使う

### コマンドラインツール

- **gcloud**は、ほとんどのサービスのための主要なCLIです。`gcloud compute`、`gcloud run`、`gcloud container`、`gcloud iam`、`gcloud storage` など多数があります。構成(`gcloud config configurations`)は、コンテキストごとにプロジェクト、アカウント、リージョンを保存します。
- **gcloud storage**は、Cloud Storageの現在のコマンドグループです。古い**gsutil**ツールも存在し、多くのスクリプトがそれを使っています。
- **bq**は、BigQueryを扱います。クエリ、ロード、テーブル、データセットです。
- **kubectl**は、GKEのためのもので、gcloudの認証情報のプラグインを通じて認証します。

### Cloud ShellとCloud Code

**Cloud Shell**は、ブラウザで使えるシェルです。gcloud、kubectl、Terraformなどのツールがあらかじめ入っており、サインインしている利用者として認証され、永続的なホームディレクトリを備えています。**Cloud Shell Editor**は、コードエディタを追加します。VS CodeとJetBrainsのIDE向けの**Cloud Code**の拡張機能は、Cloud RunとGKEのアプリケーションの開発、実行、デバッグを助けます。YAMLのサポートとローカルの開発ツールを備えています。これらによって、「自分の環境では動く」という設定の問題を取り除けます。

### エミュレータ

エミュレータを使うと、共有のクラウドリソースに触れずにローカルでテストできます。`gcloud beta emulators` は、**Pub/Sub**、**Firestore**、**Bigtable**、**Spanner**(およびDatastore)のローカルのエミュレータを起動します。クライアントライブラリは、`PUBSUB_EMULATOR_HOST` などの環境変数が設定されていると、それらに接続します。エミュレータはテストを速くし、副作用を避けます。ただし、一部の動作(IAM、クォータ、正確な性能)は実際のサービスとは異なるため、いくつかのテストはテスト用のプロジェクトに対して残してください。

### Infrastructure as Code

Googleプロバイダを使う**Terraform**は、リソースを宣言的に管理します。状態はリモートに保存します(例えば、バージョン管理されたCloud Storageのバケット)。変更は、`apply` の前に `plan` とレビューを経ます。**Infrastructure Manager**は、Terraformをマネージドサービスとして実行します。長期にわたって存在すべきものについては、スクリプトよりTerraformを優先してください。

### クライアントライブラリと認証

- **Cloud Client Libraries**(Python、Java、Go、Node.js、C#、Ruby、PHPなど)は、コードからGoogle APIを呼び出すための推奨の方法です。認証、多くのエラーに対するリトライ、ページング、慣用的な型を扱います。
- **Application Default Credentials(ADC)**は、認証情報を自動的に見つけます。Google Cloud上では、アタッチされたサービスアカウントです。開発者のマシンでは、`gcloud auth application-default login` で得たユーザーの認証情報です。Google Cloudの外では、Workload Identity Federationの構成です。環境が変わってもコードを変更する必要はありません。
- **サービスアカウントのキー**は使わないでください。アタッチされたサービスアカウント、なりすまし、またはFederationを使います。

### APIのベストプラクティス

- リトライ可能なエラー(429、503、一部の500)には、**ジッター付きの指数バックオフ**を使います。クライアントライブラリは、多くの呼び出しでこれを実装しています。
- **クォータ**を尊重します。コンソールで確認し、リリースの前に増加を依頼し、バッチジョブが制限内に収まるように設計します。
- 一覧の呼び出しには**ページング**を使い、提供されている場合は**バッチ**APIを使い、必要なものだけを取得するために**フィールドマスク**や部分的なレスポンスを使います。
- 可能な限り、書き込み操作を**冪等**にします(リクエストID)。そうすれば、リトライで作業が重複しません。
- データの所在要件がある場合は、**リージョナルエンドポイント**を使います。

### 認証オプションの比較

Google Cloud上では、リソースにサービスアカウントをアタッチし、ADCにそれを見つけさせます。開発者のノートPCでは、`gcloud auth application-default login` を使い、より高い権限のタスクにはサービスアカウントのなりすましを使います。CIシステムや他のクラウドでは、Workload Identity Federationを使います。サービスアカウントのキーは、他に何もサポートしないシステムのための最後の手段です。短いローテーションと厳しい範囲で使ってください。

デプロイ前に CLI のアカウントと既定のプロジェクトを確認します。クライアント ライブラリは ADC を別に解決するため、同じ環境でも参照先が異なる場合があります。トークンを表示せずに認証情報の型とプロジェクトを調べ、デプロイ計画と照合します。認証主体は型だけでは判別できないため、実行環境の設定でも確認します。

```oca-lab
{
  "id": "pca-l-5-2-gcloud-terminal",
  "type": "terminal",
  "title": "gcloud の設定とアプリケーションの認証情報を確認する",
  "prompt": "自動化を本番で使う前に、CLI が使用する設定と同じ環境のクライアント ライブラリが解決する ADC を確認します。トークンを表示したりコピーしたりしないでください。",
  "trademark": "Simulated browser lab aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud and gcloud are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "cwd": "/home/architect",
  "tasks": [
    {
      "id": "cfg",
      "prompt": "gcloud のアクティブなアカウント、既定のプロジェクト、Compute Engine のリージョンを確認してください。承認済みの読み取り専用の本番用構成か確認します。",
      "hint": "gcloud config list --format=\"yaml(core.account,core.project,compute.region)\"",
      "accept": [
        "^gcloud config list --format=\"yaml\\(core\\.account,core\\.project,compute\\.region\\)\"$"
      ],
      "success": "CLI の設定は architect@example.com、prod-landing-01、us-central1 です。この出力で確認できるのは CLI の構成です。",
      "output": "compute:\n  region: us-central1\ncore:\n  account: architect@example.com\n  project: prod-landing-01",
      "diagnostics": [
        {
          "match": "^gcloud auth list(?: .*)?$",
          "why": "このコマンドでは gcloud のアカウントを確認できます。選択中のプロジェクトとリージョンも含めて、アクティブな構成を表示してください。"
        }
      ]
    },
    {
      "id": "proj",
      "prompt": "同じ端末で動く Python のクライアントは ADC を使用します。アクセストークンを要求したり出力したりせず、認証情報の型と解決されたプロジェクトを確認してください。",
      "hint": "python -c 'import google.auth; c,p=google.auth.default(); print(\"credential_class=\"+type(c).__module__+\".\"+type(c).__name__); print(\"project=\"+str(p))'",
      "accept": [
        "^python -c 'import google\\.auth; c,p=google\\.auth\\.default\\(\\); print\\(\"credential_class=\"\\+type\\(c\\)\\.__module__\\+\"\\.\"\\+type\\(c\\)\\.__name__\\); print\\(\"project=\"\\+str\\(p\\)\\)'$"
      ],
      "success": "Python はユーザー ADC と環境変数で指定された acme-dev を解決します。gcloud の既定は prod-landing-01 です。型とプロジェクト名だけでは認証主体は特定できません。書き込みの自動化を始める前に、実行する認証主体と対象プロジェクトを明示してください。",
      "output": "credential_class=google.oauth2.credentials.Credentials\nproject=acme-dev",
      "diagnostics": [
        {
          "match": "^gcloud config list(?: .*)?$",
          "why": "gcloud の設定で確認できるのは CLI の構成です。クライアント ライブラリの ADC はトークンを出力せずに確認できます。"
        },
        {
          "match": "^gcloud auth application-default print-access-token.*$",
          "why": "このコマンドはベアラー トークンを出力します。端末の履歴に認証情報を残さないよう、クライアント ライブラリで認証情報の型とプロジェクトだけを確認してください。"
        }
      ]
    }
  ],
  "promptText": "release-ops$",
  "hostTitle": "gcloud と Python の認証事前確認",
  "envBadge": "Google Cloud CLI simulation",
  "welcome": "Cloud Shell のシミュレーションです。CLI は本番用の構成を選択しています。Python 環境には GOOGLE_CLOUD_PROJECT=acme-dev とローカルのユーザー ADC が設定されています。",
  "helpText": "ヒントからこの演習で使えるコマンドを確認できます。プロジェクト名と出力はシミュレーションです。"
}
```

## Automate authenticated, repeatable operations safely

The architect's standards:

1. **Engineers** use Cloud Shell or Cloud Code; each has gcloud configurations for `dev`, `staging` and `prod` (prod read-only by default), and uses impersonation for higher-privilege tasks:

```bash
gcloud config configurations create dev
gcloud config set project acme-dev
gcloud config set compute/region europe-west1
gcloud auth application-default login
# Temporary elevated action in staging, logged as impersonation:
gcloud run services list --project=acme-staging \
  --impersonate-service-account=ops-staging@acme-staging.iam.gserviceaccount.com
```

2. **Scripts** are replaced by Terraform modules for long-lived resources; operational scripts read the project from configuration, never hard-code it.
3. **Services** use client libraries with ADC; the REST client with a key is rewritten and the key deleted:

```python
from google.cloud import pubsub_v1
publisher = pubsub_v1.PublisherClient()   # uses ADC: attached SA in Cloud Run, user creds locally
topic = publisher.topic_path("acme-dev", "orders")
future = publisher.publish(topic, b'{"order_id": "A123"}', origin="checkout")
print(future.result(timeout=30))
```

4. **Tests** use the Pub/Sub and Firestore emulators in CI and on laptops:

```bash
gcloud beta emulators pubsub start --project=test-project &
$(gcloud beta emulators pubsub env-init)
pytest tests/integration
```

5. **リリースに向けたクォータ**: チームは、マーケティングキャンペーンの2週間前に、Cloud Run、Pub/Sub、APIのクォータを確認し、増加を依頼します。

### 適切なインターフェースの選び方

探索や一度きりの確認には**コンソール**を使います。対話的な管理と短いスクリプトには**gcloudとbq**を使います。時間とともに一貫して存在しなければならないリソースには**Terraform**を使います。アプリケーションの内部では**クライアントライブラリ**を使います。その言語にライブラリがない場合にだけ、**RESTまたはgRPCを直接**使います。このルールを守ると、各リソースの正とする情報源が明確になり、Terraformが宣言する内容と、誰かが手作業で変えた内容とのずれを避けられます。

`gcloud` 自動化では `--project`、`--format`、`--filter` を明示指定して誤環境操作を防いでください。

:::predict GKE上のワークロードからGoogle Cloud APIを呼ぶ際に最も安全な認証方式は何ですか。
静的鍵ファイルを使わず短期トークンを発行するWorkload Identityが最も安全です。
:::

:::warning スクリプトに認証情報や広範なサービスアカウント鍵を埋め込まない
- **スクリプトにプロジェクトIDやリージョンを直接書く。** 環境をまたぐと壊れます。構成と変数を使ってください。
- **ローカル開発にサービスアカウントのキーを使う。** ADCを伴うユーザーの認証情報か、なりすましを使ってください。
- **共有のクラウドリソースに対する統合テスト。** テスト同士が干渉します。エミュレータかテストごとのプロジェクトを使ってください。
- **リトライのない生のREST呼び出し。** 一時的なエラーが失敗になります。バックオフを備えたクライアントライブラリを使ってください。
- **リリースの日まで、クォータを無視する。** リクエストが抑制されます。早めに確認し、上限を引き上げてください。
- **Terraformで管理されているリソースへのコンソールでの変更。** 状態がずれます。コードを通じて変更してください。

- **利用者の認証情報とアプリケーションの認証情報を混同する。** スクリプトが、人の広い権限で動いてしまいます。自動化には専用のサービスアカウントとなりすましを使ってください。
:::

:::exam-lens スクリプト、CI、アプリごとに最適なプログラム連携を選ぶ
- タスクに応じて、gcloud、gcloud storageまたはgsutil、bq、kubectlを選べること。
- 開発には、Cloud Shell、Cloud Shell Editor、Cloud Codeを使えること。
- テストでは、Pub/Sub、Firestore、Bigtable、Spannerのエミュレータを使えること。
- Application Default Credentialsを使うクライアントライブラリを使い、キーを避けられること。
- APIのベストプラクティス(バックオフ付きのリトライ、クォータ、ページング、冪等性)を適用できること。

主なポイント:

- gcloud、bq、kubectlはコマンドラインの作業を扱います。gcloudの構成は環境を分けます。
- Cloud ShellとCloud Codeは、すぐに使える開発環境を提供します。
- エミュレータは、ローカルのテストを速く、安全にします。
- ADCを伴うクライアントライブラリは、コードがGoogle APIを呼び出す標準の方法です。
- リトライ、クォータ、冪等性が、API の利用を信頼できるものにします。
:::
