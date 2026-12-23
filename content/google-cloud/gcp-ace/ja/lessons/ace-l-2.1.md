---
id: ace-l-2.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.1]
lang: ja
title: "Compute Engine: マシンタイプ、ディスク、イメージ、スポット VM"
summary: "Compute Engine VM の計画と作成: マシン ファミリー、ブート ディスク、ネットワーク設定、サービス アカウント、プロビジョニング モデルを選択します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instances/create-start-instance
    title: "Create and start a Compute Engine instance (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud compute instances create"]
  - url: https://cloud.google.com/compute/docs/machine-resource
    title: "Compute Engine machine families and types (Google Cloud)"
    checked: 2026-11-23
    expect: ["machine"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Google Cloud)"
    checked: 2026-11-23
    expect: ["spot"]
  - url: https://cloud.google.com/compute/docs/disks
    title: "Compute Engine disks (Google Cloud)"
    checked: 2026-11-23
    expect: ["persistent disk", "hyperdisk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
財務チームは、夜間の調整バッチに Windows フリーの Linux VM を必要としています。このバッチには約 3 時間かかり、中断された場合でも再起動でき、300 GB のデータ セットを読み取ります。2 番目のチームには、プライベート IP を保持する必要がある内部 Web ツール用の小規模な常時稼働 VM が必要です。マシンタイプ、ディスク、それぞれのプロビジョニングオプションを選択し、コマンドラインから作成するように求められます。
:::

## Compute Engine の基本と VM オプション

### Compute Engine の概要

**Compute Engine**は、Google のインフラストラクチャ上に仮想マシンを提供します。VM は**リージョン**内の**ゾーン** (例: `europe-west4-a`) に作成されます。これには、vCPU とメモリ、1 つのブート ディスク、オプションの追加ディスク、VPC サブネット内の 1 つ以上のネットワーク インターフェイス、およびアタッチされたサービス アカウントを設定するマシン タイプがあります。VM の実行中に料金が発生します (停止した VM にはコンピューティング料金はかかりませんが、ディスクと予約されたアドレスには料金がかかります)。

### マシン ファミリとタイプ

マシン タイプは目的別にグループ化されています。

| ファミリー | 一般的な用途 | メモ |
|---|---|---|
| 汎用 (E2、N2、N4、C3 など) | Web サーバー、小規模データベース、開発とテスト | E2 はコスト最適化、N シリーズは価格とパフォーマンスのバランス型 |
| コンピューティング最適化 (C2、H3) | ハイパフォーマンス コンピューティング、ゲーム サーバー | コアあたりの高いパフォーマンス |
| メモリ最適化 (M シリーズ) | 大規模なインメモリ データベース | 非常に高いメモリ対 vCPU 比率 |
| ストレージ最適化 (Z3) | 大規模なローカル SSD ワークロード | 高速なローカル ストレージ |
| アクセラレータ最適化 (A シリーズおよび G シリーズ) | GPU ワークロードとトレーニング | GPU が接続されている |

ファミリ内では、`e2-standard-4` などの **事前定義**タイプ、または事前定義されたサイズが適合しない場合に vCPU とメモリを個別に設定する **カスタム マシン タイプ** を選択します。マシン タイプは変更可能です。VM を停止し、タイプを変更し、再度起動します。すべての VM でファミリーを任意に変更できるわけではないため、計画時に互換性の注記を確認してください。

### ブートディスクとその他のディスク

VM は、**イメージ**から作成された **ブート ディスク** から起動します。Debian、Ubuntu、Rocky、Windows Server などのパブリック イメージが用意されており、**イメージ ファミリ** (例: `debian-12`) ごとにグループ化されています。イメージ ファミリは常にそのファミリ内の最新イメージを指します。カスタム イメージは独自の構成をキャプチャします。

ディスク タイプはパフォーマンスとコストによって選択します。**永続ディスク** (バランス、SSD、標準) と **Hyperdisk** (より高く調整可能なパフォーマンス向け) があります。**ローカル SSD** は物理的に接続されており非常に高速ですが、VM が停止または削除されるとデータが失われるため、唯一のコピーの保存先としては絶対に使用しないでください。リージョン永続ディスクは、リージョン内の 2 つのゾーン間で同期的にレプリケートされ、フェイルオーバーをサポートします。

### プロビジョニング モデル: 標準とスポット

**標準** VM は、停止するまで実行されます。**スポット VM** は予備容量を大幅な割引で利用できますが、Compute Engine は短い事前通知の後にいつでも **プリエンプト** (停止または削除) できます。最大実行時間はありません。スポット VM は、チェックポイントや再起動が可能な夜間調整バッチなど、フォールト トレラントなバッチ作業に使用します。稼働し続ける必要があるサービスの単一インスタンスには絶対に使用しないでください。

スポット VM では **終了アクション** (停止または削除) を選択してプリエンプトされた VM を後で再起動できるようにしたり、標準 VM では **メンテナンス ポリシー** (ライブ マイグレーションまたは終了) を設定したりできます。

### 作成時のネットワーキングと ID

作成時には、ネットワークとサブネット、VM に **外部 IP** を付与するかどうか、Google API の呼び出しに使用する **サービス アカウント** を選択します。従来、広範な編集者ロールを持っていたデフォルトの Compute Engine サービス アカウントではなく、ワークロードに必要なロールのみを持つユーザー管理サービス アカウントを優先します。外部 IP を持たない VM の場合、送信アクセスは Cloud NAT (レッスン 2.3b) を経由し、管理アクセスは IAP TCP 転送を経由します。

## Compute Engine VM を構築する

予約された内部 IP を使用し、外部アドレスを持たない常時稼働の Web ツール VM を作成します。

```bash
gcloud compute addresses create web-tool-ip --region=europe-west4 \
  --subnet=app-subnet --addresses=10.20.0.10

gcloud compute instances create web-tool \
  --zone=europe-west4-a \
  --machine-type=e2-medium \
  --subnet=app-subnet \
  --private-network-ip=10.20.0.10 \
  --no-address \
  --image-family=debian-12 --image-project=debian-cloud \
  --boot-disk-size=20GB --boot-disk-type=pd-balanced \
  --service-account=web-tool-sa@ecom-web-dev-4822.iam.gserviceaccount.com \
  --scopes=cloud-platform \
  --labels=team=finance,env=dev
```

VM の削除後も存続する大容量の SSD データ ディスクを備えたスポット VM としてバッチ VM を作成します。

```bash
gcloud compute disks create recon-data --size=300GB --type=pd-ssd --zone=europe-west4-a

gcloud compute instances create recon-batch \
  --zone=europe-west4-a \
  --machine-type=n2-standard-8 \
  --provisioning-model=SPOT \
  --instance-termination-action=STOP \
  --disk=name=recon-data,mode=rw,auto-delete=no \
  --image-family=debian-12 --image-project=debian-cloud
```

`auto-delete=no` を指定すると、VM が削除された場合でもディスクが保持されます。これは、プリエンプションによって VM が削除される場合に重要になります。起動のたびにデータをマウントして処理するスタートアップ スクリプトを使う場合は、`--metadata-from-file=startup-script=run-batch.sh` を渡します。

Terraform での同じ 2 つの VM の定義例です。

```hcl
resource "google_compute_instance" "recon" {
  name         = "recon-batch"
  machine_type = "n2-standard-8"
  zone         = "europe-west4-a"
  scheduling {
    provisioning_model          = "SPOT"
    preemptible                 = true
    automatic_restart           = false
    instance_termination_action = "STOP"
  }
  boot_disk {
    initialize_params { image = "debian-cloud/debian-12" }
  }
  network_interface { subnetwork = "app-subnet" }
}
```

### 素早く選択する

| 状況 | 選択 |
|---|---|
| 安定した小規模な Web ツール | E2 または N2 標準 VM、バランス ディスク |
| 中断可能なバッチ処理 | スポット VM、再起動しやすい設計 |
| 特殊な CPU とメモリの比率が必要 | カスタム マシン タイプ |
| ゾーン障害が発生しても維持する必要がある | リージョン永続ディスク、または複数ゾーンにまたがるマネージド インスタンス グループ |
| 非常に高速なスクラッチ領域が必要 | ローカル SSD (別の場所にもコピーを保持) |

## 運用上の注意点

- **単一の重要なサービスをスポット VM に配置すること。** 最大実行時間なしでプリエンプトされる可能性があります。サービスには標準 VM またはインスタンス グループを使用してください。
- **広範なスコープを持つデフォルトのサービス アカウントのままにすること。** 専用のアカウントを作成し、`cloud-platform` スコープを使用したうえで、実際の制限制御は IAM ロールで行ってください。
- **データの唯一のコピーをローカル SSD に保存すること。** VM 停止時にデータは保持されません。スクラッチ領域として扱ってください。
- **ゾーンを選択して容量の不足を見落とすこと。** ゾーンによっては特定のマシン タイプが不足している場合があります。別のゾーンで試すか、容量を予約してください。
- **停止した VM でもディスクと静的アドレスに課金されることを忘れること。** 不要なものは削除してください。
- **イメージを `latest` の感覚で扱うこと。** イメージ ファミリは常に更新されます。再現可能なビルドが必要な場合は、特定のイメージ名を固定してください。

:::warning Spot VMは短い予告でpreemptされることがある
Spot VMはstandard on-demand VMより大幅に安く、stateless batch job、CI runner、障害に耐えるworker poolに向きます。Google Cloudは他の場所でcapacityが必要になると任意の時点で終了できるため、single-node databaseやstateful singleton serviceをSpot VMで稼働させないでください。
:::

:::predict in-memory analytics cache用に、1台のCompute Engine VMで8 vCPUと64 GB memoryが必要です。しかし標準の `e2-standard` sizeに同じ比率がありません。使わないcoreへの支払いを避ける選択肢は何ですか。
**custom machine type** (E2またはN2 customなど) を使い、workloadに合うvCPU数とmemory比率を指定します。applicationを変更せず、不要なcapacityを減らせます。
:::

本番VMを起動する前に、運用上の既定値を3つ確認します。default Compute Engine service accountではなく、専用のcustomer-managed least-privilege service accountをattachします。Cloud NATとIAPでoutboundおよびSSH accessを処理する場合はexternal IPを無効にします。FinOps追跡用にresource labelを付けます。diskが遅い場合は、Persistent Disk (`pd-standard`、`pd-balanced`、`pd-ssd`) とHyperdiskを容量上限とIOPS上限の両方で比較します。

すべてのCompute Engine VMがproduction instance groupへ参加する前に、承認済みOS hardening patch、Ops Agent、統一logging設定を含むgolden image pipelineを文書化します。

workloadのCPUとmemory baselineが連続する四半期で安定してから、committed-use discount (CUD) とon-demand billingを比較します。

:::exam-lens 試験で問われるポイント
- ワークロードをマシン ファミリに対応付け、事前定義マシン タイプとカスタム マシン タイプのどちらを選ぶか判断します。
- ワークロードの中断許容度に応じて、標準プロビジョニングとスポット プロビジョニングのどちらかを選択します。
- パフォーマンスと耐久性のニーズに応じてディスクの種類を選択し、ローカル SSD が一時的なものであることを認識します。
- CLI から適切なネットワーク、ラベル、専用のサービス アカウントを持つ VM を作成します。
- VM が限定公開の Google アクセスと Cloud NAT を使用する場合、外部 IP は不要であることを理解します。
:::
