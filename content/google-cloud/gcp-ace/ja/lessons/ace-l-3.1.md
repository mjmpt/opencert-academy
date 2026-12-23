---
id: ace-l-3.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.1]
lang: ja
title: "マネージド インスタンス グループ、テンプレート、自動スケーリング"
summary: "インスタンス テンプレートとマネージド インスタンス グループを使用してステートレス VM フリートを実行し、自動スケーリングと自動修復を設定し、更新をロールアウトします。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instance-templates
    title: "Instance templates (Google Cloud)"
    checked: 2026-11-23
    expect: ["instance template"]
  - url: https://cloud.google.com/compute/docs/instance-groups
    title: "Instance groups (Google Cloud)"
    checked: 2026-11-23
    expect: ["managed instance group"]
  - url: https://cloud.google.com/compute/docs/autoscaler
    title: "Autoscaling groups of instances (Google Cloud)"
    checked: 2026-11-23
    expect: ["autoscal"]
  - url: https://cloud.google.com/compute/docs/instance-groups/rolling-out-updates-to-managed-instance-groups
    title: "Rolling out updates to MIGs (Google Cloud)"
    checked: 2026-11-23
    expect: ["rolling"]
  - url: https://docs.cloud.google.com/compute/docs/instance-groups/regional-migs
    title: "About regional managed instance groups"
    checked: 2026-12-23
    expect: ["remaining zones"]
  - url: https://docs.cloud.google.com/compute/docs/instance-groups/about-repair
    title: "About repairing Compute Engine VMs"
    checked: 2026-12-23
    expect: ["original zone"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
ショップの Web VM は手作業で作成されていました。前回のキャンペーン中に、そのうちの 2 台で CPU が不足する一方で他の VM はアイドル状態になり、1 台はクラッシュして 1 時間ダウンしたままになり、さらにパッチ適用時にすべての VM が一斉に再起動したためサイトが停止しました。これらを、負荷に応じてスケールし、異常な VM を置き換え、一度に数台ずつ更新するマネージド インスタンス グループに置き換えます。
:::

## インスタンステンプレート、MIG、オートスケーリング

### インスタンス テンプレート

**インスタンス テンプレート**は、マシン タイプ、ブート イメージ、ディスク、ネットワーク、ラベル、サービス アカウント、メタデータ、起動スクリプトなどの VM の不変な定義です。テンプレートは編集しません。フリートを変更するには、新しいテンプレートを作成し、グループがそれを参照するようにします。テンプレートは、リージョンに制限しない限りグローバル リソースです。

### マネージド インスタンス グループ (MIG)

**マネージド インスタンス グループ (MIG)** は、テンプレートから同一の VM を作成して維持します。MIG には次の機能があります。

- **自動スケーリング**: 負荷に応じて VM の数を変更します。
- **自動修復**: アプリケーションのヘルス チェックに失敗した VM を再作成します。
- **リージョン (マルチゾーン) 分散**: 1 つのゾーンで障害が発生しても、他のゾーンにキャパシティが残ります。
- **ローリング アップデート**: VM を段階的に置き換え、一度に追加する数や利用不可になる数を制御します。
- **ロード バランサー統合**: バックエンドとして連携します。

**非マネージド インスタンス グループ**は、自分で VM を追加するだけの単なる集まりであり、これらの機能はありません。ステートレス フリートには MIG を使用します。**ステートフル MIG** は、再作成の際も VM ごとに指定したディスク、IP、メタデータを保持するため、一部のデータベースやレガシー アプリに適しています。

### 自動スケーリングのシグナル

| シグナル | 用途 |
|---|---|
| CPU 使用率ターゲット | 一般的なコンピューティング、最もシンプル |
| 負荷分散の処理能力 (Serving capacity) | リクエスト量に応じたスケーリング |
| Cloud Monitoring 指標 (インスタンスごと、またはグループごと) | キューの深さ、カスタム負荷 |
| スケジュール | 既知の毎日または毎週のピーク |

オートスケーラーは、**ターゲット** (例: CPU 60%)、**最小**および**最大**インスタンス数、および新しい VM のメトリクスがカウントされるまでに初期化に必要な時間を示す**クールダウン期間**を使用します。スラッシングを回避するために、**スケールイン制御**を使用してスケールインを遅くすることができます。VM を複数のゾーンに分散する配置方式を選びます。1 つのゾーンで障害が起きても、稼働中のゾーンで必要な負荷を処理できるように最小台数を決めます。

### 自動修復

**自動修復ヘルス チェック**はロード バランサーのヘルス チェックとは別のものであり、ポートが開いていることだけでなく、アプリケーション (例: `/healthz`) をチェックする必要があります。**初期遅延**は、チェックがカウントされる前に新しい VM が起動するための時間を与えるもので、実際の起動とスタートアップにかかる時間を超える値にする必要があります。短すぎると、起動が遅い VM がループで強制終了されてしまいます。

### ローリング アップデート

**ローリング アップデート**により、MIG を新しいテンプレートに移行します。次の設定を選択できます。

| 設定 | 意味 |
|---|---|
| `maxSurge` | 更新中にターゲット数を超えて追加できる VM 数 |
| `maxUnavailable` | 同時にダウン状態になってもよい VM 数 |
| 更新タイプ | `proactive` (即座に置き換え) または `opportunistic` (VM が再作成される際に適用) |
| 最小限のアクション | `replace` または `restart` |

**カナリア更新**では、新しいテンプレートにターゲット サイズを指定して 2 つのテンプレートを併用するため、最初は一部の VM だけに新しいバージョンが適用されます。

## VM フリートを拡張・自己修復する

アプリをインストールする起動スクリプトを指定し、外部 IP を持たないテンプレートを作成します。

```bash
gcloud compute instance-templates create web-tpl-v1 \
  --machine-type=e2-standard-2 \
  --image-family=debian-12 --image-project=debian-cloud \
  --subnet=app-eu4 --region=europe-west4 --no-address \
  --service-account=web-sa@ecom-web-prod-4821.iam.gserviceaccount.com --scopes=cloud-platform \
  --tags=web --labels=env=prod,team=ecommerce \
  --metadata-from-file=startup-script=install-web.sh
```

自動修復機能を備えた 3 ゾーン構成のリージョン MIG を作成し、自動スケーリングを追加します。

```bash
gcloud compute health-checks create http web-hc --port=8080 --request-path=/healthz \
  --check-interval=10s --unhealthy-threshold=3

gcloud compute instance-groups managed create web-mig --region=europe-west4 \
  --template=web-tpl-v1 --size=3 \
  --health-check=web-hc --initial-delay=180

gcloud compute instance-groups managed set-autoscaling web-mig --region=europe-west4 \
  --min-num-replicas=3 --max-num-replicas=20 \
  --target-cpu-utilization=0.6 --cool-down-period=120
```

新しいテンプレートをまず 25% にロールアウト (カナリア) し、その後すべての VM にロールアウトします。

```bash
gcloud compute instance-templates create web-tpl-v2 --source-instance-template=web-tpl-v1 \
  --metadata-from-file=startup-script=install-web-v2.sh   # or recreate with new flags

gcloud compute instance-groups managed rolling-action start-update web-mig --region=europe-west4 \
  --version=template=web-tpl-v1 \
  --canary-version=template=web-tpl-v2,target-size=25% \
  --max-surge=3 --max-unavailable=0

# After checking error rates and latency:
gcloud compute instance-groups managed rolling-action start-update web-mig --region=europe-west4 \
  --version=template=web-tpl-v2 --max-surge=3 --max-unavailable=0
```

ロールバックするには、以前のテンプレートを指定して更新を開始します。進行状況を確認します。

```bash
gcloud compute instance-groups managed list-instances web-mig --region=europe-west4
gcloud compute instance-groups managed describe web-mig --region=europe-west4 --format="value(status.versionTarget)"
```

Terraform では、`google_compute_instance_template` を `lifecycle { create_before_destroy = true }` とともに使用し、`google_compute_region_instance_group_manager` を `version` ブロックと `auto_healing_policies` ブロックとともに使用します。

### キャンペーンの失敗を追跡する

1 時間ダウンしていたクラッシュは、数回のプローブ サイクル内に自動修復チェックで検出され、VM がテンプレートから再作成されます。ロード バランサーがリクエストを分散し、オートスケーラーが CPU 使用率 60% で VM を追加するため、負荷の偏りも解消されます。パッチ適用による停止は、`max-unavailable=0` と `max-surge=3` によって回避されます。これにより、古い VM を削除する前に新しい VM が追加されるため、キャパシティが低下することはありません。

### 要件に基づくグループのサイジング

試験でも実際の設計でも、出発点は数値です。1 台の VM が CPU 使用率 60% で毎秒 200 リクエストを処理でき、ピークが毎秒 3,000 リクエストであり、3 つのゾーンのうち 1 つのゾーンが失われても耐えられる必要があるとします。ピーク時には 15 台の VM が必要です。1 つのゾーンに障害が発生した場合でも残りの 2 つのゾーンでピークを処理する必要があるため、各ゾーンに 8 台、合計 24 台の VM が必要になります。そうでない場合は、サービスの低下を受け入れることになります。これが、オートスケーラーの最大値でゾーン損失のケースを考慮すべき理由であり、3 ゾーンのリージョン グループの最小値が通常 3 (各ゾーンに 1 台) である理由です。**分散形状 (distribution shape)** の設定により、グループを均等に分散するか、キャパシティが許す限り少数のゾーンに VM を集約するかを制御します。

また、**更新ポリシー**と**インスタンスの再配布**の動作も決定します。ゾーンが回復すると、リージョン MIG はバランスを取り直すために VM を再分散できますが、これにより一部の VM が一時的に削除されて再作成されます。ステートフル アプリケーションの場合は、再配布をオフにします。最後に、ロード バランサーのバックエンド サービスが使用するポートを認識できるよう MIG に**名前付きポート**を設定し、ヘルス チェックの送信元範囲を許可するファイアウォール ルールの対象となるよう VM にタグを付けます。

## 運用上の注意点

- **MIG 内の VM を手動で編集する。** VM が再作成されると変更は失われます。代わりにテンプレートを変更します。
- **自動修復の初期遅延が短い。** まだ起動中の VM がグループによって強制終了されます。
- **ヘルス チェック用のファイアウォール ルールが不足している。** プローブが失敗し、正常な VM が繰り返し再作成されます。
- **ステートフル サービスを自動スケーリングする。** スケールインによって VM とローカル状態が削除されます。
- **`max-unavailable` を高く設定する。** ローリング アップデート時に過剰なキャパシティが削除されてしまいます。
- **本番環境でゾーン MIG を使用する。** ゾーン障害でサービス全体が停止します。リージョン MIG を使用します。

:::warning 作成済みinstance templateは変更できない
**Managed Instance Group (MIG)**のmachine type、image、startup script、service accountを変えるには、既存templateをその場で編集せず、**新しいinstance template**を作ってMIGの**rolling update**を行います。
:::

:::predict `europe-west1`の3 zoneにまたがる**regional MIG**でstateless web tierを動かしています。1つのzoneで障害が起きたときMIGはどう動きますか。
他zoneのhealthy instanceはserviceを続けます。autoscalingを設定していないregional MIGは、障害中にinstanceを追加したり、別zoneへ再配置したりしません。通常、repairはfailed VMを元のzoneに再作成します。alternate zoneでのrepairを有効にしている場合は、そちらのcapacityとquotaを確認します。replacementに期待する前に、残ったzoneだけでworkloadを処理できるか測定します。
:::

各MIGには**application-level health check**を設定します。VM pingだけでなく、HTTP/HTTPS endpointで実際のservice準備状態を確認すると、固まったapplication processをautohealingで置き換えられます。起動が遅い間にautoscalingがVMを重複起動しないよう、実際のapplication boot時間に合わせて**cooldown period**を設定します。

startup scriptを更新するときはstagingでMIG rolling replacementを1回rehearseします。live customer capacityに触れる前に、health checkでboot errorを検出できます。

autoscaling metric targetをapplication latency metricと一緒に見直します。memoryやrequest queue depthがbottleneckなのにCPUだけでscaleしないようにします。

:::exam-lens 試験で問われるポイント
- テンプレート、MIG、自動スケーリング、自動修復の内容と、それぞれをいつ使用するかを理解します。
- 要件に基づいて自動スケーリングのシグナルと最小値・最大値を選択します。
- キャパシティを維持する、またはカナリアをテストするローリング アップデート戦略を選択します。
- 自動修復によって正常な VM が再作成される原因を特定します。
- 可用性のためにリージョン MIG を選択します。
:::
