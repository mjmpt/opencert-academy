---
id: ace-l-2.4
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.4]
lang: ja
title: "gcloud、Cloud Shell、API、自動化の操作"
summary: "gcloud を効果的に使用します: 構成、出力形式、フィルター、スクリプト、自動化のための認証、Cloud Shell および Cloud Code ツール。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/sdk/docs/cheatsheet
    title: "gcloud CLI cheat sheet (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud"]
  - url: https://cloud.google.com/shell/docs
    title: "Cloud Shell documentation (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud shell"]
  - url: https://cloud.google.com/sdk/gcloud/reference/config/configurations/create
    title: "gcloud config configurations create (Google Cloud)"
    checked: 2026-11-23
    expect: ["configurations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
運用チームはコンソールをクリックしてラベルのない VM を見つけましたが、先週、ブラウザーの 2 つのタブが異なるプロジェクトを指していたため、誰かが間違った VM を停止しました。安全なデフォルトを使用して、リソースを検査および変更する反復可能でスクリプト可能な方法と、サインインせずにパイプラインからジョブを実行する方法をチームに提供することが求められます。
:::

## gcloud 構成、Cloud Shell、自動化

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

## 複数プロジェクトのクエリをスクリプト化する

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

```oca-lab
{
  "id": "ace-l-2-4-gcloud-cli",
  "type": "terminal",
  "title": "gcloud の構成、フィルター、フォーマットを操作する",
  "prompt": "gcloud 構成一覧を表示し、prod を有効化し、稼働中 VM を絞り込んで名前とゾーンだけを出力してください。",
  "trademark": "Google Cloud ドキュメントに基づくシミュレーションです。Google Cloud、gcloud、Compute Engine、GKE、Cloud Storage、Cloud IAM は Google LLC の商標です。OpenCert Academy は Google と提携または推奨されていません。",
  "promptText": "ops$",
  "hostTitle": "gcloud CLI 自動化ラボ",
  "envBadge": "gcloud CLI シミュレーション",
  "welcome": "複数環境の gcloud 構成と --filter / --format を練習します。",
  "helpText": "このコンソールで使えるコマンドは Hint を確認してください。",
  "commands": {
    "gcloud config configurations list": "NAME     IS_ACTIVE  ACCOUNT               PROJECT\ndefault  True       ops@retail.example    ecom-web-dev-4822\nprod     False      ops@retail.example    ecom-web-prod-4821",
    "gcloud config configurations activate prod": "Activated [prod].",
    "gcloud compute instances list --filter=\"status=RUNNING\"": "NAME       ZONE            MACHINE_TYPE   STATUS\nweb-eu-1   europe-west1-b  e2-medium      RUNNING\nweb-eu-2   europe-west1-c  e2-medium      RUNNING",
    "gcloud compute instances list --format=\"value(name,zone)\"": "web-eu-1\teurope-west1-b\nweb-eu-2\teurope-west1-c"
  },
  "tasks": [
    {
      "id": "cfgs",
      "prompt": "名前付き gcloud 構成を一覧表示します。",
      "hint": "gcloud config configurations list",
      "accept": [
        "^gcloud config configurations list$"
      ],
      "success": "default (dev) と prod の構成が表示されました。"
    },
    {
      "id": "activate",
      "prompt": "prod 構成を有効化します。",
      "hint": "gcloud config configurations activate prod",
      "accept": [
        "^gcloud config configurations activate prod$"
      ],
      "success": "prod (ecom-web-prod-4821) へ切り替えました。"
    },
    {
      "id": "filter",
      "prompt": "RUNNING 状態の Compute Engine VM を一覧表示します。",
      "hint": "gcloud compute instances list --filter=\"status=RUNNING\"",
      "accept": [
        "^gcloud compute instances list --filter=\"status=RUNNING\"$"
      ],
      "success": "EU の稼働中 VM が 2 台返りました。"
    },
    {
      "id": "fmt",
      "prompt": "--format=\"value(name,zone)\" で名前とゾーンのみ出力します。",
      "hint": "gcloud compute instances list --format=\"value(name,zone)\"",
      "accept": [
        "^gcloud compute instances list --format=\"value\\(name,zone\\)\"$"
      ],
      "success": "スクリプト連携に適した出力を得ました。"
    }
  ]
}
```

## 運用上の注意点

- **たまたまアクティブになっている構成でスクリプトを実行すること。** スクリプト内では明示的に `--project` を指定するか、名前付き構成を使用してください。
- **`--filter` でサーバー側のフィルタリングを期待すること。** データ取得後にクライアント側で実行されるため、非常に大きな一覧は依然として時間がかかります。
- **共有ビルド マシンにユーザー資格情報を保存すること。** アタッチされたサービス アカウントまたはフェデレーションを使用してください。
- **便宜上サービス アカウント キー ファイルを作成すること。** 権限借用とフェデレーションを使えば、長期間有効な秘密鍵を排除できます。
- **Cloud Shell をサーバーのように扱うこと。** ユーザー単位の一時的な環境であり、永続性には制限があります。
- **フラグを確認せずにコマンドを貼り付けること。** `--zone` が抜けていると入力を求められたり、意図しないデフォルトが使われたりします。

:::warning resourceを変更する前にactive gcloud configurationを必ず確認する
忘れたままのproduction configurationで`gcloud compute instances delete`を実行すると、すぐ障害につながることがあります。project名を付けたconfiguration (`gcloud config configurations activate <name>`) を使い、共有scriptとrunbookでは`--project`を明示します。
:::

:::predict activeなローカル`gcloud` configurationを変えずに、自動shell scriptから30 projectへ簡単な`gcloud`確認を実行します。各commandを分離して実行するflagは何ですか。
loop内で何度も`gcloud config set project`を呼ぶ代わりに、各`gcloud` commandへ`--project=PROJECT_ID`を直接渡します。解析しやすい出力には`--format="value(name)"`も指定します。
:::

新しいlaptopで作業するときは**Cloud Shell**を使えます。`gcloud`、`kubectl`、`terraform`が認証済みで、5 GBの永続home directoryを利用できます。ただし、一定時間操作しないとCloud ShellのVM自体はresetされます。

共有`gcloud` helper scriptにはREADME形式の使い方も添えて管理し、新しいengineerが誤ったprojectやdefault zoneへ向けずにread-only診断できるようにします。

resource IDをstate-changing `delete`や`update`へ渡す前に、すべてのautomation flagを`--dry-run`またはread-only `list` filterで試します。

:::exam-lens 試験で問われるポイント
- 対話的操作、スクリプト処理、アプリケーション処理のそれぞれに適したツールを選択します。
- 各環境に適した認証方式 (ユーザー、アタッチされたサービス アカウント、フェデレーション、権限借用) を選択します。
- gcloud 構成を安全に作成して切り替えます。
- 運用上の質問に答えるために `--format` と `--filter` を使用します。
- Cloud Shell と Cloud Code が提供する機能を把握します。
:::
