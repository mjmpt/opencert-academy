---
id: ace-l-3.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.1]
lang: ja
title: "VM の管理: スナップショット、イメージ、サイズ変更、パッチ適用"
summary: "スナップショットとイメージでディスクをバックアップおよび復元し、VM とディスクのサイズを変更し、VM Manager で OS にパッチを適用して最新の状態に保ちます。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/disks/snapshots
    title: "Disk snapshots (Google Cloud)"
    checked: 2026-11-23
    expect: ["snapshot", "schedule"]
  - url: https://cloud.google.com/compute/docs/images
    title: "Images (Google Cloud)"
    checked: 2026-11-23
    expect: ["image"]
  - url: https://cloud.google.com/compute/docs/os-patch-management
    title: "OS patch management (Google Cloud)"
    checked: 2026-11-23
    expect: ["patch", "vm manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
従来のレポート ツールをホストする VM が月曜日にディスク容量不足になり、水曜日には不正な更新によって構成が破損しました。バックアップは誰も取っていませんでした。セキュリティ チームは、すべての Linux VM に毎月パッチを適用してレポートを取得することも求めています。サイズ変更、スケジュールされたスナップショット、ゴールデン イメージ、自動パッチ適用を設定します。
:::

## スナップショット、カスタムイメージ、VM パッチ

### スナップショット

**スナップショット**は、ディスクの特定時点のコピーです。最初のスナップショットではディスク全体がコピーされ、それ以降は前回のスナップショット以降の変更のみが保存されるため、一連のスナップショットのコストは完全コピーよりも低く抑えられます。スナップショットはグローバル リソースであり、選択した Cloud Storage のロケーション (マルチリージョンまたはリージョン) に保存され、任意のゾーンのディスクに復元できます。種類には、標準スナップショット、**アーカイブ** スナップショット (安価で最低 90 日間保持)、および **インスタント スナップショット** (非常に高速でゾーン内に留まり、迅速なロールバックには適していますが災害復旧には不向き) があります。

**スナップショット スケジュール**は、ディスクにアタッチされるリソース ポリシーです。頻度、開始時刻、**保持期間** (たとえば 14 日間保持) を定義することで、古いスナップショットが自動的に削除されます。スナップショットは、取得前にファイル システムやアプリケーションを静止 (quiesce) しない限り、クラッシュ コンシステントです。データベースの場合は、エンジン独自のバックアップ方法またはアプリケーション整合性のあるスナップショット方式を使用します。

### イメージとマシン イメージ

**イメージ**はブート ディスク テンプレートです。ディスク、スナップショット、または別のイメージからカスタム イメージを作成し、**イメージ ファミリー**に登録して、新しい VM やテンプレートに使用します。**ゴールデン イメージ**は OS の強化とエージェントのインストールを済ませたイメージであり、新しい VM をすべて同じ状態で起動できます。**マシン イメージ**は VM 構成全体とすべてのディスクをキャプチャするため、完全な VM のクローン作成やバックアップに役立ちます。古いイメージを安全に廃止しつつ既存ユーザーの利用を許可するには、非推奨 (deprecation) 状態を使用します。

### サイズ変更

| アクション | ダウンタイム | メモ |
|---|---|---|
| ディスク サイズの拡大 | なし | その後、ゲスト OS 内のパーティションとファイル システムを拡張します |
| ディスク サイズの縮小 | サポート対象外 | より小さいディスクを作成してデータをコピーします |
| マシン タイプの変更 | VM の停止が必要 | 停止、変更、起動を行います |
| カスタム タイプでの vCPU またはメモリの追加 | VM の停止が必要 | 同じ手順で行います |
| VM を別のゾーンへ移動 | スナップショットまたは移動コマンドによる停止が必要 | 変更作業として計画します |

### VM Manager によるパッチ管理

**VM Manager** には **OS パッチ管理**が含まれています。各 VM 上で **OS Config エージェント**が実行され、**パッチ デプロイ**によってゾーン、ラベル、または名前で選択された VM 全体の更新がスケジュールされます。1 回限りのパッチ ジョブや定期的なデプロイを実行し、再起動の動作を設定し、パッチ前後のスクリプトを追加し、コンプライアンス レポートを取得できます。Windows と Linux がサポートされています。VM Manager を使用するには、OS Config API を有効にし、プロジェクトまたは VM にメタデータ `enable-osconfig=TRUE` を設定する必要があります。

## VM を安全にバックアップ・拡張・更新する

VM を停止せずに、容量がいっぱいになったディスクのサイズを変更します。

```bash
gcloud compute disks resize reporting-disk --zone=europe-west4-a --size=200GB
gcloud compute ssh reporting-1 --zone=europe-west4-a --tunnel-through-iap --command="sudo growpart /dev/sda 1 && sudo resize2fs /dev/sda1"
```

水曜日と同じ損失を繰り返さないようスナップショット スケジュールを作成し、アタッチします。

```bash
gcloud compute resource-policies create snapshot-schedule daily-14d \
  --region=europe-west4 --max-retention-days=14 \
  --start-time=01:00 --daily-schedule --on-source-disk-delete=keep-auto-snapshots \
  --storage-location=eu

gcloud compute disks add-resource-policies reporting-disk --zone=europe-west4-a \
  --resource-policies=daily-14d
```

リスクの高い変更を行う前に手動スナップショットを取得し、変更が失敗した場合は新しいディスクに復元します。

```bash
gcloud compute disks snapshot reporting-disk --zone=europe-west4-a --snapshot-names=before-upgrade
gcloud compute disks create reporting-disk-restored --zone=europe-west4-a --source-snapshot=before-upgrade
```

VM のブート ディスクを置き換えるには、VM を停止し、古いブート ディスクをデタッチし、復元したディスクをブート ディスクとしてアタッチして起動します。準備した VM からゴールデン イメージを作成します。

```bash
gcloud compute instances stop golden-vm --zone=europe-west4-a
gcloud compute images create web-golden-2026-11 --source-disk=golden-vm --source-disk-zone=europe-west4-a \
  --family=web-golden --storage-location=eu
```

`env=prod` というラベルが付いたすべての VM に毎月第 1 日曜日の 03:00 にパッチを適用し、必要に応じて再起動します。

```bash
gcloud compute os-config patch-deployments create monthly-linux \
  --file=patch-deployment.yaml
```

```yaml
instanceFilter:
  groupLabels:
    - labels: { env: prod }
patchConfig:
  rebootConfig: DEFAULT
  apt: { type: DIST }
recurringSchedule:
  timeZone: { id: Europe/Amsterdam }
  timeOfDay: { hours: 3 }
  monthly:
    weekDayOfMonth: { weekOrdinal: 1, dayOfWeek: SUNDAY }
duration: 7200s
rollout:
  mode: ZONE_BY_ZONE
  disruptionBudget: { percentage: 20 }
```

ディスラプション バジェットを指定した `ZONE_BY_ZONE` ロールアウトでは、一度に 1 つのゾーンにパッチを適用し、同時に停止する VM の数を制限するため、一斉再起動による障害の再発を防げます。

### 保護ツールの比較

| ツール | 保護対象 | 復元内容 |
|---|---|---|
| スナップショット スケジュール | データの破損、削除 | 特定時点のディスク |
| マシン イメージ | VM 定義全体の損失 | VM とそのディスク |
| カスタム イメージ | 遅い、または一貫性のないビルド | 新しい同一の VM |
| リージョン永続ディスク | ゾーン障害 | 自動フェイルオーバー (特定時点への復元ではない) |

### 機能するメンテナンス カレンダー

ツールを組み合わせて運用ルーチンを作ります。スナップショット スケジュールは毎日実行し、14 日間保持します。ゴールデン イメージはパッチ適用後に毎月再構築し、新しいインスタンス テンプレートで新しいイメージ ファミリーを参照することで、MIG のローリング アップデートによりインプレース パッチ適用なしでパッチ済み VM を展開できます。レポート サーバーのような長期間稼働するペット VM には、VM Manager を使用してインプレースでパッチを適用します。四半期ごとに復元訓練を実施し、前夜のスナップショットからディスクを作成してテスト VM にアタッチし、アプリケーションが起動することを確認します。一度も復元テストをしたことがないバックアップは制御ではなく願望にすぎません。

コストは静かに積み上がります。保持期間が長い多数の大容量ディスクのスナップショットはよくあるコスト要因であり、ソース ディスク削除時の動作として `delete-auto-snapshots` を指定してスケジュールを作成していない限り、削除済みディスクから孤立したスナップショットが残ります。スナップショットの一覧を経過日数順に毎月確認し、所有者別のラベルを付け、なんとなく安全そうだからではなくポリシーで求められる期間に合わせて保持期間を設定します。

## 運用上の注意点

- **リージョン ディスクをバックアップとして頼る。** 破損を含む書き込みもそのまま複製されます。ポイントインタイム リカバリにはスナップショットを使用します。
- **ファイル システムの拡張を忘れる。** ディスクが大きくなっても、OS からは古いサイズのまま見えます。
- **保持期間のないスナップショット。** ストレージが際限なく増大し、コストも膨らみます。
- **スナップショットをアプリケーション整合性があるものとして扱う。** 事前にデータベースをフラッシュまたは静止します。
- **すべての VM に一度にパッチを適用する。** ディスラプション バジェットを設定したゾーン単位のロールアウトを使用します。
- **テンプレートがまだ参照しているイメージを削除する。** 新しい VM の作成に失敗します。

:::warning Persistent Diskはその場で縮小できない
Compute Engine Persistent Diskは停止時間なしで**拡張**でき、その後guest OSのfilesystemも広げられますが、既存diskを直接縮小することはできません。容量を小さくする場合は、小さいdiskを作成して必要なdataをcopyし、整合性を確認してからmountを安全に切り替えます。
:::

:::predict 2つのprojectにあるLinux VM 40台へ毎週日曜夜にpatchを適用します。patch前の追跡を自動化し、段階的に展開したい場合、Compute Engineの組み込み機能で何を使えますか。
**VM Manager** (OS Patch Management)を使います。label付きVMのgroupを対象にdisruption budgetを設定してpatch deploymentをscheduleでき、consoleでpatch complianceも追跡できます。
:::

VMのmachine typeを変更したりboot diskを交換したりする前に、**on-demand disk snapshot**を作成します。OS driverやapplication設定がrestart後に問題を起こしても、数分でrollbackできます。stateful diskには**snapshot schedule**を設定し、古いbackupで月額storage費用が増えないようsnapshotにretention ruleを付けます。

廃止済みVMを削除した後も残るorphaned Persistent Diskや不要snapshotを四半期ごとに監査し、各部署のproject billingから不要なstorage料金を除きます。

cross-region snapshot replication ruleが災害復旧目標(RPO、RTO)に合っているか確認します。Region障害で稼働diskとbackupの両方が同時に使えなくならないようにします。

boot diskのresizeとcustom imageの昇格をすべてchange ticketへ記録し、production VM fleetがどのOS image versionを使うか運用担当が特定できるようにします。

:::exam-lens 試験で問われるポイント
- 復旧またはクローン作成のニーズに応じて、スナップショット、イメージ、またはマシン イメージを選択します。
- 保持期間を指定してスナップショット スケジュールを構成します。
- ディスクとマシン タイプのサイズを変更し、どれにダウンタイムが必要かを把握します。
- ラベルとロールアウト制限を設定した VM Manager のパッチ デプロイを使用します。
- ディスクは拡大できますが、縮小はできないことを理解します。
:::
