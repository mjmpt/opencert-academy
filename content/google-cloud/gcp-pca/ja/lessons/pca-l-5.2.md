---
id: pca-l-5.2
exam: gcp-pca
lang: ja
title: "プログラムからGoogle Cloudを操作する"
summary: "コードとコマンドラインからGoogle Cloudを扱う方法です。Cloud ShellとCloud Code、gcloud、gsutilとbq、エミュレータ、Terraform、クライアントライブラリ、Application Default Credentialsによる認証、リトライやクォータなどのAPIのベストプラクティスを扱います。"
---

## シナリオ

あるスタートアップのエンジニアは、それぞれ異なる方法で Google Cloud を使っています。コンソールでクリックする人もいれば、プロジェクトIDを直接書き込んだシェルスクリプトを保持する人もいます。ダウンロードしたサービスアカウントのキーを使ってREST APIを呼び出すサービスを書いた人もいます。テストは共有の開発用のPub/Subトピックに対して実行されるため、他のエンジニアの作業を壊しています。CTOは、エンジニアとコードが Google Cloud とどうやり取りするかを標準化するよう、アーキテクトに求めています。どのツールを使うか、どう認証するか、ローカルでどうテストするか、そしてAPIをどう確実に呼び出すかです。

## 押さえておくべきこと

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

## 実際の仕組み

アーキテクトの標準は次のとおりです。

1. **エンジニア**は、Cloud ShellまたはCloud Codeを使います。それぞれが `dev`、`staging`、`prod` のgcloudの構成を持ち(prodは既定で読み取り専用)、より高い権限のタスクにはなりすましを使います。

```bash
gcloud config configurations create dev
gcloud config set project acme-dev
gcloud config set compute/region europe-west1
gcloud auth application-default login
# Temporary elevated action in staging, logged as impersonation:
gcloud run services list --project=acme-staging \
  --impersonate-service-account=ops-staging@acme-staging.iam.gserviceaccount.com
```

2. **スクリプト**は、長期にわたるリソースについてはTerraformモジュールに置き換えます。運用のスクリプトはプロジェクトを構成から読み取り、直接書き込むことはしません。
3. **サービス**は、ADCを使うクライアントライブラリを使います。キーを使うREST クライアントは書き直し、そのキーを削除します。

```python
from google.cloud import pubsub_v1
publisher = pubsub_v1.PublisherClient()   # uses ADC: attached SA in Cloud Run, user creds locally
topic = publisher.topic_path("acme-dev", "orders")
future = publisher.publish(topic, b'{"order_id": "A123"}', origin="checkout")
print(future.result(timeout=30))
```

4. **テスト**は、CIとノートPCの上で、Pub/SubとFirestoreのエミュレータを使います。

```bash
gcloud beta emulators pubsub start --project=test-project &
$(gcloud beta emulators pubsub env-init)
pytest tests/integration
```

5. **リリースに向けたクォータ**: チームは、マーケティングキャンペーンの2週間前に、Cloud Run、Pub/Sub、APIのクォータを確認し、増加を依頼します。

### 適切なインターフェースの選び方

探索や一度きりの確認には**コンソール**を使います。対話的な管理と短いスクリプトには**gcloudとbq**を使います。時間とともに一貫して存在しなければならないリソースには**Terraform**を使います。アプリケーションの内部では**クライアントライブラリ**を使います。その言語にライブラリがない場合にだけ、**RESTまたはgRPCを直接**使います。このルールを守ると、各リソースの正とする情報源が明確になり、Terraformが宣言する内容と、誰かが手作業で変えた内容とのずれを避けられます。

## よくある落とし穴

- **スクリプトにプロジェクトIDやリージョンを直接書く。** 環境をまたぐと壊れます。構成と変数を使ってください。
- **ローカル開発にサービスアカウントのキーを使う。** ADCを伴うユーザーの認証情報か、なりすましを使ってください。
- **共有のクラウドリソースに対する統合テスト。** テスト同士が干渉します。エミュレータかテストごとのプロジェクトを使ってください。
- **リトライのない生のREST呼び出し。** 一時的なエラーが失敗になります。バックオフを備えたクライアントライブラリを使ってください。
- **リリースの日まで、クォータを無視する。** リクエストが抑制されます。早めに確認し、上限を引き上げてください。
- **Terraformで管理されているリソースへのコンソールでの変更。** 状態がずれます。コードを通じて変更してください。

- **利用者の認証情報とアプリケーションの認証情報を混同する。** スクリプトが、人の広い権限で動いてしまいます。自動化には専用のサービスアカウントとなりすましを使ってください。

## 試験のポイント

- タスクに応じて、gcloud、gcloud storageまたはgsutil、bq、kubectlを選べること。
- 開発には、Cloud Shell、Cloud Shell Editor、Cloud Codeを使えること。
- テストでは、Pub/Sub、Firestore、Bigtable、Spannerのエミュレータを使えること。
- Application Default Credentialsを使うクライアントライブラリを使い、キーを避けられること。
- APIのベストプラクティス(バックオフ付きのリトライ、クォータ、ページング、冪等性)を適用できること。

## まとめ

- gcloud、bq、kubectlはコマンドラインの作業を扱います。gcloudの構成は環境を分けます。
- Cloud ShellとCloud Codeは、すぐに使える開発環境を提供します。
- エミュレータは、ローカルのテストを速く、安全にします。
- ADCを伴うクライアントライブラリは、コードがGoogle APIを呼び出す標準の方法です。
- リトライ、クォータ、冪等性が、API の利用を信頼できるものにします。
