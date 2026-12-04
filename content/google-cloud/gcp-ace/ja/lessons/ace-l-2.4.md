---
id: ace-l-2.4
exam: gcp-ace
lang: ja
title: "gcloud、Cloud Shell、API、自動化の操作"
summary: "gcloud を効果的に使用します: 構成、出力形式、フィルター、スクリプト、自動化のための認証、Cloud Shell および Cloud Code ツール。"
---

## シナリオ

運用チームはコンソールをクリックしてラベルのない VM を見つけましたが、先週、ブラウザーの 2 つのタブが異なるプロジェクトを指していたため、誰かが間違った VM を停止しました。安全なデフォルトを使用して、リソースを検査および変更する反復可能でスクリプト可能な方法と、サインインせずにパイプラインからジョブを実行する方法をチームに提供することが求められます。

## 押さえておくべきこと

### プログラムによるアクセスのためのツール

| ツール | 用途 |
|---|---|
| Google Cloud コンソール | 視覚的な探索と単発の作業 |
| `gcloud` | ほとんどのサービス (スクリプトおよび対話的操作) |
| `gcloud storage` | Cloud Storage の操作 (ほとんどの作業で `gsutil` を置き換え) |
| `bq` | BigQuery |
| `kubectl` | GKE 内の Kubernetes オブジェクト |
| Cloud Shell | 必要なツールがインストール済みのブラウザ ターミナル |
| Cloud Shell Editor と Cloud Code | ブラウザまたは IDE での編集とデバッグ |
| クライアント ライブラリと REST API | アプリケーション コード |
| Terraform | 宣言型インフラストラクチャ (レッスン 2.4b) |

### 認証

ワークステーションでは、`gcloud auth login` でユーザーがサインインし、`gcloud auth application-default login` でライブラリが使用する **アプリケーション デフォルト認証情報 (ADC)** を作成します。Cloud Shell ではすでにサインイン済みです。VM や Cloud Run サービスなどの Google Cloud リソース上では、コードがメタデータ サーバー経由で **アタッチされたサービス アカウント** を使用するため、キー ファイルは不要です。Google Cloud の外部では、ダウンロードしたキー ファイルよりも、GitHub Actions やオンプレミス システムなどの外部 ID プロバイダーを使った **Workload Identity Federation** を優先します (レッスン 4.2b)。**サービス アカウントの権限借用 (impersonation)** を使うと、キーを保持することなくユーザーやシステムがサービス アカウントとして動作できます。

```bash
gcloud compute instances list --impersonate-service-account=ops-sa@ecom-web-prod-4821.iam.gserviceaccount.com
```

呼び出し元には、そのサービス アカウントに対する `roles/iam.serviceAccountTokenCreator` が必要です。

### 構成、出力、フィルター

gcloud には一貫した文法 `gcloud <service> <resource> <verb>` (例: `gcloud compute instances list`) があります。プロパティはアクティブな構成、または `--project` などのフラグから取得されます。出力形式は `--format` (table、json、yaml、value、csv) で制御し、取得後にクライアント側で実行される `--filter`、および `--limit` や `--sort-by` で絞り込みます。

## 実際の仕組み

対象プロジェクトを取り違えないようにします。環境ごとに構成を作成し、プロンプトに表示します。

```bash
gcloud config configurations create prod
gcloud config set project ecom-web-prod-4821
gcloud config set compute/region europe-west4
gcloud config configurations create dev
gcloud config set project ecom-web-dev-4822
gcloud config configurations list
CLOUDSDK_ACTIVE_CONFIG_NAME=prod gcloud compute instances list
```

環境変数 `CLOUDSDK_ACTIVE_CONFIG_NAME` は 1 つのコマンドに対して構成を選択できるため、スクリプトで便利です。

`team` ラベルのない VM を検索し、その名前とゾーンを出力します。

```bash
gcloud compute instances list \
  --filter="-labels.team:*" \
  --format="table(name,zone.basename(),status,machineType.basename())"
```

一致したすべての VM に不足しているラベルを追加します (最初は echo によるドライ ランで確認します)。

```bash
for vm in $(gcloud compute instances list --filter="-labels.team:*" --format="value(name,zone.basename())" | tr '\t' ','); do
  name=${vm%,*}; zone=${vm#*,}
  gcloud compute instances add-labels "$name" --zone="$zone" --labels=team=unassigned
done
```

フィルターとスケジューラーを使用して、夜間に開発環境全体を停止します。たとえば、インスタンス スケジュールをリソース ポリシーとしてアタッチできます。

```bash
gcloud compute resource-policies create instance-schedule nightly-stop \
  --region=europe-west4 --vm-stop-schedule="0 19 * * 1-5" --timezone=Europe/Amsterdam
gcloud compute instances add-resource-policies web-dev-1 --zone=europe-west4-a --resource-policies=nightly-stop
```

`--log-http` を使用してコマンドの背後にある API を確認します。これによりリクエストとレスポンスが出力され、gcloud が呼び出している REST メソッドがわかります。リファレンスには `gcloud help` と `gcloud <command> --help` を、概要には `gcloud cheat-sheet` を使用します。

リポジトリ内にキー ファイルを置くことなく、権限借用またはフェデレーションを使って人間を介さずにパイプラインのステップを実行します。

```bash
gcloud auth login --cred-file=./wif-config.json   # config from Workload Identity Federation
gcloud storage cp build/app.tar.gz gs://retail-releases-prod/
```

### Cloud Shell と Cloud Code

Cloud Shell には小容量の永続ホーム ディレクトリ (5 GB) と Code OSS ベースの Cloud Shell Editor に加え、ポートでリッスンするアプリ向けの **ウェブ プレビュー** があります。一定時間操作がないとセッションは終了しますが、ホーム ディレクトリ内のファイルは保持されます。**Cloud Code** は VS Code や JetBrains IDE に Google Cloud サポートを追加し、Kubernetes や Cloud Run 向けのツールとローカル エミュレーションを提供します。Pub/Sub、Firestore、Bigtable、Spanner には **エミュレータ** が用意されているため、クラウド リソースなしでテストできます。

### 反復可能な運用スクリプトの構築

優れた運用スクリプトには、ツールを問わず共通の特徴があります。ターゲットを明示的に指定し (`--project`、`--zone`)、実行前に何を行うかを出力し、ドライ ランをサポートして、最初のエラーで停止します。シェルでは `set -euo pipefail` で始め、変数からプロジェクトを読み取り、最初のパスではコマンドを echo します。変更は冪等にします。`gcloud compute instances add-labels` は 2 回実行しても同じ結果になりますが、作成コマンドはリソースがすでに存在すると失敗するため、先に `describe` または `list --filter` で確認してください。

出力については、`--format=json` と `jq` の組み合わせが柔軟であり、`--format="value(name)"` はループ用に 1 行 1 値を出力します。`--filter` 式では、「team ラベルなし」を表す `-labels.team:*` のように、ドット区切りのフィールドと `:` (含む/持つ)、`=`、`~` (正規表現)、否定の `-` といった演算子を使用します。一覧が大きい場合は `--format` のプロジェクションを使って必要なフィールドのみを指定します (API 自体は完全なオブジェクトを返しますが、クライアント側の出力を小さく保てます)。

API 呼び出しにもクォータとレート制限が適用されます。数百のプロジェクトをループして同じ API を呼び出すスクリプトは、1 分あたりのリクエスト クォータに達する可能性があります。短い待機時間を挟むか呼び出しをバッチ処理し、クォータ メトリクス名を示すエラー メッセージを確認してください。

### 自動化ターゲットの選択

処理をどこに配置するかを早い段階で決めます。1 回限りの修正は、レビューして使い捨てるスクリプトに書きます。夜間の VM 停止のような定期タスクは、誰かのノート PC の crontab ではなく、上記のインスタンス スケジュール、Cloud Scheduler、または Cloud Run ジョブのようなマネージド スケジュールに配置します。長期間維持するインフラストラクチャへの変更は Terraform に記述し、次回の apply で上書きされないようにします。これらを混在させること (たとえば Terraform 管理下の VM をスクリプトで変更すること) がドリフトの原因になります。

## よくある落とし穴

- **たまたまアクティブになっている構成でスクリプトを実行すること。** スクリプト内では明示的に `--project` を指定するか、名前付き構成を使用してください。
- **`--filter` でサーバー側のフィルタリングを期待すること。** データ取得後にクライアント側で実行されるため、非常に大きな一覧は依然として時間がかかります。
- **共有ビルド マシンにユーザー資格情報を保存すること。** アタッチされたサービス アカウントまたはフェデレーションを使用してください。
- **便宜上サービス アカウント キー ファイルを作成すること。** 権限借用とフェデレーションを使えば、長期間有効な秘密鍵を排除できます。
- **Cloud Shell をサーバーのように扱うこと。** ユーザー単位の一時的な環境であり、永続性には制限があります。
- **フラグを確認せずにコマンドを貼り付けること。** `--zone` が抜けていると入力を求められたり、意図しないデフォルトが使われたりします。

## 試験のポイント

- 対話的操作、スクリプト処理、アプリケーション処理のそれぞれに適したツールを選択します。
- 各環境に適した認証方式 (ユーザー、アタッチされたサービス アカウント、フェデレーション、権限借用) を選択します。
- gcloud 構成を安全に作成して切り替えます。
- 運用上の質問に答えるために `--format` と `--filter` を使用します。
- Cloud Shell と Cloud Code が提供する機能を把握します。

## まとめ

- スクリプト作業には gcloud、`gcloud storage`、`bq`、`kubectl` を、探索にはコンソールを使用します。
- Google Cloud 内ではアタッチされたサービス アカウントで、外部ではフェデレーションで認証します。
- 構成によってアカウント、プロジェクト、リージョンをまとめて管理し、プロジェクト取り違えを防ぎます。
- `--format`、`--filter`、`--log-http` により、gcloud をスクリプト化しやすく透明性の高いツールとして活用できます。
- Cloud Shell と Cloud Code により、ブラウザや IDE からこれらのツールを利用できます。
- キー ファイルの使用は避け、権限借用またはフェデレーションを使用します。
