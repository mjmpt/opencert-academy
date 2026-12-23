---
id: pca-l-2.3
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.3]
lang: ja
title: "コンピュートシステムの構成: プロビジョニング、Spotキャパシティ、オーケストレーション"
summary: "Compute EngineとGKEのキャパシティをプロビジョニングする方法を説明します。インスタンステンプレートとマネージドインスタンスグループ、Spot VMと標準VMの違い、予約、OSイメージとVM ManagerによるパッチとTerraformによるインフラのオーケストレーションを扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instance-groups
    title: "Instance groups (Google Cloud)"
    checked: 2026-11-24
    expect: ["managed instance group"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs"
    checked: 2026-11-24
    expect: ["spot vm"]
  - url: https://cloud.google.com/docs/terraform/terraform-overview
    title: "Terraform on Google Cloud"
    checked: 2026-11-24
    expect: ["terraform"]
  - url: https://cloud.google.com/compute/docs/instances/committed-use-discounts-overview
    title: "Committed use discounts"
    checked: 2026-11-24
    expect: ["committed use"]
  - url: https://cloud.google.com/sdk/gcloud/reference/compute/regions/describe
    title: "gcloud compute regions describe reference"
    checked: 2026-11-24
    expect: ["describe a Compute Engine region"]
  - url: https://cloud.google.com/sdk/gcloud/reference/container/node-pools/describe
    title: "gcloud container node-pools describe reference"
    checked: 2026-11-24
    expect: ["describe an existing node pool"]
  - url: https://cloud.google.com/compute/quotas-limits
    title: "Compute Engine quotas and limits"
    checked: 2026-11-24
    expect: ["regional quota"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/cluster-autoscaler
    title: "About GKE cluster autoscaling"
    checked: 2026-11-24
    expect: ["minimum and maximum number of nodes per zone"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief バッチレンダリング基盤がSpot VMとMIGで費用を65%削減
ゲームスタジオは、Compute Engine上でゲームサーバーを動かしています。プレイヤー数は、夜間の10,000人から、夕方のピークや新作リリースの時には400,000人まで大きく変動します。サーバーは、1年間誰も更新していない「ゴールデン」のVMから手作業で作られており、パッチ適用も手作業です。先月のリリース日には、ゾーンに必要な種類のVMが残っていなかったため失敗しました。アーキテクトは、確実にスケールし、コストを下げ、マシンにパッチを適用し続けるコンピュートのプロビジョニングを設計しなければなりません。
:::

## Compute Engine、Spot VM、テンプレート、自動スケールMIGを構成する

### インスタンステンプレートとマネージドインスタンスグループ

**インスタンステンプレート**は、マシンタイプ、イメージ、ディスク、ネットワーク、サービスアカウント、メタデータ、ラベルを定義します。**マネージドインスタンスグループ（MIG）**は、テンプレートから同一のVMを作成し、次の機能を提供します。

- CPU、ロードバランサの容量、Cloud Monitoringのメトリクス、またはスケジュールによる**オートスケーリング**。
- ヘルスチェックによる**自動修復**。正常でないVMは再作成されます。
- 新しいテンプレートへの**ローリングアップデート**とカナリアアップデート。サージと利用不可の上限を設定できます。
- VMをゾーンに分散させる**リージョナルMIG**と、ターゲットの分布の形（均等、バランス型、任意）。
- インスタンスが再作成されてもディスクやIPを保持する必要がある場合の**ステートフルMIG**。

### イメージ

アプリケーションを事前にインストールした**カスタムイメージ**を（Packerまたは CIパイプラインで）構築し、**イメージファミリー**にまとめます。そうすると、テンプレートはファミリー内の最新イメージを使えます。起動が速いほど、スケーリングも速くなります。イメージは、使用するリージョンまたはマルチリージョンに保存してください。

### Spot と標準のキャパシティ

| キャパシティ | 価格 | 中断 | 用途 |
|---|---|---|---|
| 標準（オンデマンド） | 通常の価格 | プリエンプトされない | 重要な、ステートフルな、レイテンシに敏感な処理 |
| Spot VM | 大きな割引 | Googleが短い通知でいつでも停止できる | 障害に強いバッチ、CI、レンダリング、ステートレスなスケールアウト |
| 確約利用割引 | 1年または3年の割引 | プリエンプトされない | 安定したベースライン |
| 予約 | オンデマンドと同じ価格、または確約付きの価格 | ゾーン内で容量を保証 | 既知のピークと、重要な容量 |

これらを組み合わせます。ベースラインには確約、ピークの信頼できる部分には標準、柔軟な部分にはSpot、容量の保証が必要なイベントには予約を使います。

### パッチと構成の管理

**VM Manager**は、OSのパッチ管理（ロールアウトの制御を伴うパッチジョブとスケジュール）、OSのインベントリ、構成のためのOSポリシーを提供します。イメージを定期的に再構築し、MIGをローリングアップデートすることと組み合わせると、フリートにパッチを適用し続けられます。GKEでは、ノードの自動アップグレードとメンテナンスの時間帯が、ノードのパッチを扱います。

### インフラのオーケストレーション

**Terraform**（Googleのプロバイダーを使用）は、プロジェクト、ネットワーク、テンプレート、MIG、クラスタをコードとして宣言します。バージョン管理でレビューされ、パイプラインで適用されます。**Infrastructure Manager**は、Terraformをマネージドサービスとして、Google Cloud上で実行します。宣言的な定義は、環境の間の食い違いを防ぎ、再構築を可能にします。

### GKEのコンピュートの構成

GKE Standardでは、ノードプールがマシンタイプ（Spotのノードプールを含む）、オートスケーリングの上限、アップグレードの設定を定義します。Autopilotは、ポッドごとにコンピュートを設定します。**コンピュートクラス**またはノードセレクタを使い、作業負荷を適切なマシンに配置します。また、**PodDisruptionBudget**を使い、アップグレードやSpotの中断が一度に多くのレプリカを奪わないようにします。

### 稼働後のサイズの適正化

プロビジョニングは一度きりの選択ではありません。数週間の実際の負荷の後、**マシンタイプの推奨**（Recommenderから、実際のCPUとメモリの使用に基づく）と**アイドルVMの推奨**を確認し、テンプレートを調整して、MIGを通じて展開します。これを確約利用割引のレビューと組み合わせ、確約が、当初の推測ではなく、サイズを適正化したベースラインに従うようにします。

リリース前の容量確認では、リージョンの vCPU クォータと GKE ノードプールの設定をそれぞれ調べます。枯渇しそうなクォータは使用量と上限の差で判断します。クォータに余裕があっても、特定のゾーンに VM を配置できるとは限りません。GKE の `minNodeCount` と `maxNodeCount` はゾーンごとの下限と上限です。プール内の全ゾーンを合算した制限は `totalMinNodeCount` と `totalMaxNodeCount` で確認します。

```oca-lab
{
  "id": "pca-l-2-3-compute-terminal",
  "type": "terminal",
  "title": "リージョンの VM クォータと GKE ノードプールの上限を確認する",
  "prompt": "対象のプロジェクトとロケーションの容量を読み取り専用コマンドで確認します。クォータの空きとゾーンの配置容量を区別してください。",
  "trademark": "Simulated browser lab aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud, gcloud, Compute Engine and Google Kubernetes Engine are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "cwd": "/home/architect",
  "tasks": [
    {
      "id": "vms",
      "prompt": "リリースに必要な 24 vCPU を europe-west1 で追加できるか確認します。プロジェクトのリージョン CPU クォータと残量を確認してください。",
      "hint": "gcloud compute regions describe europe-west1 --project=studio-prod-01 --flatten=\"quotas[]\" --format=\"table(quotas.metric,quotas.usage,quotas.limit)\"",
      "accept": [
        "^gcloud compute regions describe europe-west1 --project=studio-prod-01 --flatten=\"quotas\\[\\]\" --format=\"table\\(quotas\\.metric,quotas\\.usage,quotas\\.limit\\)\"$"
      ],
      "success": "CPUS の使用量は 72、上限は 96 なのでクォータの残りは 24 vCPU です。ゾーンへの配置可否は別途確認してください。必要に応じて VM 予約を検討します。",
      "output": "METRIC            USAGE   LIMIT\nCPUS              72.0    96.0\nDISKS_TOTAL_GB    4096.0  8192.0\nIN_USE_ADDRESSES  18.0    100.0",
      "diagnostics": [
        {
          "match": "^gcloud compute regions describe europe-west1 --project=studio-prod-01 --format=.*$",
          "why": "メトリクスを 1 行ずつ展開して使用量と上限を並べてください。"
        },
        {
          "match": "^gcloud compute regions describe us-central1 .*$",
          "why": "チケットの対象は europe-west1 です。別リージョンのクォータでは判断できません。"
        }
      ]
    },
    {
      "id": "gke",
      "prompt": "同じリリースで GKE の Spot プールを拡張します。対象のリージョン クラスタで、そのプールのマシンタイプ、自動スケーリングの範囲、ゾーンを調べてください。",
      "hint": "gcloud container node-pools describe spot-workers --cluster=games-prod --location=us-central1 --project=studio-prod-01 --format=\"yaml(name,status,config.machineType,autoscaling,locations)\"",
      "accept": [
        "^gcloud container node-pools describe spot-workers --cluster=games-prod --location=us-central1 --project=studio-prod-01 --format=\"yaml\\(name,status,config\\.machineType,autoscaling,locations\\)\"$"
      ],
      "success": "マシンタイプは e2-standard-8 です。minNodeCount: 3 と maxNodeCount: 30 は記載された各ゾーンに適用されます。全ゾーンの合計は totalMinNodeCount と totalMaxNodeCount で指定します。これらの設定で VM の容量が予約されることはありません。",
      "output": "autoscaling:\n  enabled: true\n  maxNodeCount: 30\n  minNodeCount: 3\nconfig:\n  machineType: e2-standard-8\nlocations:\n- us-central1-a\n- us-central1-b\n- us-central1-f\nname: spot-workers\nstatus: RUNNING",
      "diagnostics": [
        {
          "match": "^gcloud container node-pools describe spot-workers --cluster=games-prod --location=us-east1 .*$",
          "why": "クラスタのコントロール プレーンのリージョンは us-central1 です。"
        },
        {
          "match": "^gcloud container node-pools list .*$",
          "why": "一覧では名前を探せます。マシンタイプと自動スケーリングの範囲は、対象のノードプールを指定して取得します。"
        }
      ]
    }
  ],
  "promptText": "capacity-ops$",
  "hostTitle": "gcloud Compute Engine と GKE の容量調査",
  "envBadge": "Google Cloud CLI simulation",
  "welcome": "Cloud Shell のシミュレーションです。増設を約束する前に、リージョンのクォータと GKE の設定を調べます。",
  "helpText": "ヒントからこの演習で使えるコマンドを確認できます。プロジェクト名と出力はシミュレーションです。"
}
```

## Handle preemption gracefully with checkpointing and multi-zone groups

The studio's design:

1. **Image pipeline**: Packer builds a game server image weekly with the latest OS patches and server build, published to the family `game-server`.
2. **Templates and MIGs**: two regional MIGs per region:
   - `gs-standard`: standard VMs, autoscaled on a custom metric (players per server), minimum 20.
   - `gs-spot`: Spot VMs for casual matches, which can tolerate interruption because players are moved to another server.
3. **Capacity**: committed use discounts for the nightly baseline; **future reservations** in two zones for release days so capacity exists when needed.
4. **Patching**: VM Manager patch job weekly for any long-lived VMs; MIGs roll to each new image with a 10 percent canary.
5. **Everything in Terraform**, applied by Cloud Build after review.

A Terraform fragment for the Spot template and group:

```hcl
resource "google_compute_instance_template" "gs_spot" {
  name_prefix  = "gs-spot-"
  machine_type = "c3-standard-8"
  disk { source_image = "projects/studio-images/global/images/family/game-server" }
  scheduling {
    provisioning_model          = "SPOT"
    preemptible                 = true
    automatic_restart           = false
    instance_termination_action = "DELETE"
  }
  network_interface { subnetwork = var.subnet }
  service_account { email = var.gs_sa, scopes = ["cloud-platform"] }
  lifecycle { create_before_destroy = true }
}

resource "google_compute_region_instance_group_manager" "gs_spot" {
  name               = "gs-spot-ew1"
  region             = "europe-west1"
  base_instance_name = "gs-spot"
  version { instance_template = google_compute_instance_template.gs_spot.id }
  update_policy {
    type            = "PROACTIVE"
    minimal_action  = "REPLACE"
    max_surge_fixed = 10
  }
}
```

次のリリース日には、予約された容量が利用でき、Spotのインスタンスがカジュアルなトラフィックを、わずかな価格で吸収し、フリートは1週間以内に作られたイメージで動きます。

### Spotのプリエンプションを適切に扱う

Spot VMは、短いプリエンプションの通知を受け取ります。シャットダウンのスクリプトや、メタデータの終了通知を使って、接続をドレインし、状態を保存し、マッチメイキングから登録を解除します。また、どの1つのインスタンスを失うことも日常的なこととして、サービスを設計してください。ゾーンとマシンタイプごとのプリエンプションの割合を監視し、Spotの容量を複数のマシンタイプとゾーンに分散させて、一度に大きな容量を失う可能性を減らします。

起動スクリプトをバージョン管理し、固有データを一時ブートディスクに置かず、リージョンMIGでゾーン自動復旧を活用してください。

:::predict フォールトトレラント設計なしではSpot VMが不向きなワークロード特性は何ですか。
30秒前の停止通知に耐えられないステートフルな単一DBや低遅延必須サービスです。
:::

:::warning インスタンステンプレートを使わず手動SSH編集のペットサーバーを運用しない
- **手作業で作ったゴールデンVM。** それらは乖離し、パッチが当たらなくなります。イメージはパイプラインで構築してください。
- **ステートフルな、または重要な作業負荷にSpotの容量を使うこと。** 中断がサービスの停止を引き起こします。中断が扱われている場合にだけSpotを使ってください。
- **既知のピークイベントに予約をしないこと。** ゾーン内で容量が尽きることがあります。事前に予約してください。
- **ピークに合わせた確約の規模。** 使われていない容量の料金を払うことになります。ベースラインにだけ確約してください。
- **手作業のパッチ適用。** 遅れていきます。VM Managerとイメージの再構築、ローリングアップデートを使ってください。
- **コンソールで変更されたインフラ。** コードから乖離します。Terraformを唯一の正とみなしてください。
- **すべてのSpotのグループで1種類のマシンタイプ。** そのタイプが不足すると、すべての容量がなくなります。複数のタイプを使ってください。
:::

:::exam-lens テンプレート、自動スケール、低コストVMクラスを適切に構成する
- インスタンステンプレート、マネージドインスタンスグループ、オートスケーリング、自動修復、ローリングアップデートでプロビジョニングする。
- 作業負荷の異なる部分に対して、標準、Spot、確約利用、予約を選ぶ。
- VM Managerとイメージパイプラインでパッチを管理する。
- TerraformまたはInfrastructure Managerでインフラをオーケストレーションする。
- GKEのノードプール、Spotノード、中断の予算を構成する。

主なポイント:

- テンプレートとMIGは、フリートを一貫し、スケーラブルで、自己修復するものにする。
- キャパシティの種類を組み合わせる。ベースラインには確約、信頼できるピークには標準、中断可能な作業にはSpot、保証された行事には予約。
- パッチは、イメージパイプラインとVM Managerを通じて適用する。
- Terraformは、インフラを宣言的でレビュー可能に保つ。
- Spotの作業負荷は、プリエンプションを通常のこととして扱えるように設計する。
:::
