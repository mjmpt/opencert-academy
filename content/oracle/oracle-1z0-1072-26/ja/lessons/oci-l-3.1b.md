---
id: oci-l-3.1b
exam: oracle-1z0-1072-26
lang: ja
title: "Block Volume のパフォーマンス階層、オートチューニング、およびオンラインサイズ変更"
summary: "Block Volume の VPU パフォーマンス階層を Lower Cost から Ultra High Performance までスケーリングし、パフォーマンスベースおよびデタッチ時のオートチューニングを有効化して、ボリュームをオンラインで拡張します。"
---

:::brief 変更リクエスト: 四半期末アナリティクスの遅延とディスク容量アラート
PostgreSQL レポーティングデータベースが、デフォルトの Balanced 階層で構成された 1 TB のブロックボリューム上で稼働しています。月末のバッチ実行中にディスクキュー長が急増してクエリレイテンシが 3 倍に悪化し、同時にストレージ使用率が 91% に達しました。バッチウィンドウ以外の時間帯はレポーティングボリュームの大部分がアイドル状態であり、さらに複数のステージングボリュームは毎月 3 週間ほどデタッチされたままになります。今回の変更ウィンドウで許可されているのはオンライン更新のみであり、インスタンスの再起動やダウンタイムは認められません。
:::

## エラスティックパフォーマンス階層と Volume Performance Units

OCI Block Volume は、GB あたりの **Volume Performance Units (VPU)** を用いてストレージ容量とストレージパフォーマンスを分離しています。個別のディスククラスをプロビジョニングしたりストレージプール間でデータを移行したりする代わりに、既存のブロックボリュームまたはブートボリュームをデタッチしたりインスタンスを再起動したりすることなく、`--vpus-per-gb` を動的に調整できます。

| パフォーマンス階層 | GB あたりの VPU | GB あたりの IOPS | ボリュームあたりの最大 IOPS | GB あたりのスループット | ボリュームあたりの最大スループット | 主なワークロード |
|---|---|---|---|---|---|---|
| Lower Cost | 0 | 2 | 3,000 | 240 KB/s | 480 MB/s | シーケンシャルストリーミング、ログ、デタッチ済みアーカイブ |
| Balanced (デフォルト) | 10 | 60 | 25,000 | 480 KB/s | 480 MB/s | 標準の OS ブートディスクおよび一般アプリケーション |
| Higher Performance | 20 | 75 | 50,000 | 600 KB/s | 680 MB/s | 高 I/O トランザクションワークロード、高負荷の Web データベース |
| Ultra High Performance | 30 から 120 (10 刻み) | 最大 225 (120 VPU 時) | 最大 300,000 (PV は 150,000) | 最大 1,800 KB/s (120 VPU 時) | 2,680 MB/s | 最大 IOPS を必要とするミッションクリティカルなデータベース |

キャパシティプランニング時に確認すべき主なスケーリングルールは次のとおりです。

- **Balanced (10 VPUs/GB)** は、新規作成されるブロックボリュームおよびブートボリュームのデフォルトです。
- **Lower Cost (0 VPUs/GB)** は VPU 追加料金が発生せず、ボリュームあたり最大 3,000 IOPS を提供するため、大規模なシーケンシャル読み取りまたは書き込みに適していますが、Block Volume IOPS パフォーマンス SLA の対象外となります。
- **Ultra High Performance (30 から 120 VPUs/GB)** は 10 VPUs/GB 刻みで調整できます。Higher Performance を超える最大 IOPS とスループットに到達するには、サポート対象のコンピュートシェイプ上で **マルチパス対応の iSCSI アタッチメント** が必要です。準仮想化アタッチメントはより低い上限 (最大 150,000 IOPS) に制限されます。
- **コンピュートシェイプのネットワーク上限**: ネットワーク帯域幅が限られた小型のコンピュートシェイプでは、ボリュームが理論上の上限に達する前にシェイプ側がボトルネックになります。ボリュームの VPU とあわせて、インスタンスシェイプの最大ブロックストレージ帯域幅も必ず確認してください。

:::predict 確認前に予測してみましょう: 200 GB のブロックボリュームが Balanced (10 VPUs/GB) に設定されています。コンピュートシェイプの上限を考慮しない場合、期待される最大 IOPS とスループットはいくらになりますか。
60 IOPS/GB および 480 KB/s/GB で計算すると、200 GB の Balanced ボリュームは 12,000 IOPS と 96,000 KB/s (約 93.75 MB/s) を提供します。どちらの値も、Balanced のボリューム単位の上限である 25,000 IOPS および 480 MB/s を大きく下回っています。
:::

## パフォーマンスベースおよびデタッチ済みボリュームのオートチューニング

手動での VPU 変更は予測可能なメンテナンスウィンドウには有効ですが、多くのワークロードでは突発的なバーストが発生したり、テストサイクルの合間にデタッチ状態が続いたりします。OCI Block Volume には、VPU を自動調整する 2 つの **オートチューニングポリシー** が用意されています。

1. **デタッチ済みボリュームのオートチューニング (`DETACHED_VOLUME`)**: ボリュームがすべてのインスタンスからデタッチされると、OCI は自動的にパフォーマンスレベルを **0 VPUs/GB (Lower Cost)** に引き下げ、アイドル状態のパフォーマンス階層への課金を停止します。ボリュームを再びアタッチすると、OCI は設定されているデフォルトの VPU 値へ自動的に復元します。
2. **パフォーマンスベースのオートチューニング (`PERFORMANCE_BASED`)**: OCI がボリューム上の実際の IOPS とスループット需要を監視します。ワークロードの需要が現在のボリューム上限に近づくと、OCI は指定した **最大 VPU/GB 上限** (`maxVpusPerGB`、20 から 120 まで) まで 10 刻みで VPUs/GB を自動的に引き上げます。継続的な需要が落ち着くと、OCI はベースライン階層に向けて VPU 設定を段階的に引き下げます。

ベースラインを 10 VPUs/GB に維持したまま、1 回の CLI 更新で両方のポリシーを有効にするには次のように実行します。

```bash
oci bv volume update \
  --volume-id ocid1.volume.oc1.iad.examplepg01 \
  --vpus-per-gb 10 \
  --autotune-policies '[{"autotune-type":"PERFORMANCE_BASED","maxVpusPerGB":50},{"autotune-type":"DETACHED_VOLUME"}]'
```

OS ブートボリュームをチューニングする場合は、`oci bv boot-volume update --boot-volume-id <ocid>` で同じ `--vpus-per-gb` および `--autotune-policies` フラグを使用します。20 VPUs/GB を超える Ultra High Performance レベルでのオートチューニングでは、OCI がスケールアップした際にゲスト OS が高い IOPS を実際に消費できるよう、マルチパス対応の iSCSI アタッチメントが必要です。

オートチューニングポリシーを設計する際は、ボリューム上限と並行してインスタンスシェイプのネットワーク帯域幅および vCPU 数も確認してください。1 Gbps または 2 Gbps のストレージネットワーク上限しかない小型コンピュートシェイプでは、Ultra High Performance ボリュームが 300,000 IOPS を提供する前にホスト NIC が飽和します。さらに、デタッチ時のオートチューニングを利用すれば、管理者が手動の階層変更をスプレッドシートで管理しなくても、次回アタッチ時に OCI が自動的にベースライン VPU 設定を復元するため、数週間にわたるテスト休止期間中のコストを削減できます。

## ハンズオンラボ: ボリュームの確認と VPU パフォーマンス階層の調整

以下の OCI CLI シミュレーションを使って、現在のブロックボリュームの状態を確認し、パフォーマンス階層を Balanced (10 VPUs/GB) から Higher Performance (20 VPUs/GB) へ引き上げる手順を練習してください。

```oca-lab
{
  "id": "oci-l-3-1b-vpu-terminal",
  "type": "terminal",
  "title": "Block Volume の VPU パフォーマンス確認とチューニング",
  "prompt": "ブロックボリューム ocid1.volume.oc1.iad.exampleapp01 の状態を確認し、パフォーマンス階層を Higher Performance (20 VPUs/GB) に引き上げたうえで、更新後の構成を検証してください。",
  "trademark": "Oracle Cloud Infrastructure のドキュメントに基づくローカル演習例です。Oracle および Oracle Cloud Infrastructure は、Oracle および/またはその関連会社の商標または登録商標です。OpenCert Academy は Oracle との提携関係になく、推奨も受けていません。",
  "hostTitle": "operator@oci-lab: ~ (ローカルシミュレーション)",
  "envBadge": "OCI CLI / Block Volume シミュレーション",
  "promptText": "[operator@oci-lab ~]$",
  "cwd": "/home/operator",
  "welcome": "Block Volume の確認と VPU チューニングを行うローカル OCI CLI シミュレーションです。コマンドはブラウザの外部へ送信されません。",
  "helpText": "現在のタスクで期待されるコマンドを表示するには「ヒント」を使用し、画面を消去するには clear を実行してください。",
  "commands": {
    "oci bv volume get --volume-id ocid1.volume.oc1.iad.exampleapp01": "{\n  \"data\": {\n    \"availability-domain\": \"Uocm:US-ASHBURN-AD-1\",\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 10\n  }\n}"
  },
  "tasks": [
    {
      "id": "inspect-volume",
      "prompt": "ボリューム ocid1.volume.oc1.iad.exampleapp01 に対して読み取り専用チェックを実行し、現在のサイズと vpus-per-gb 設定を確認してください。",
      "hint": "oci bv volume get --volume-id ocid1.volume.oc1.iad.exampleapp01",
      "accept": [
        "^oci\\s+bv\\s+volume\\s+get\\s+--volume-id\\s+ocid1\\.volume\\.oc1\\.iad\\.exampleapp01(\\s+.*)?$"
      ],
      "output": "{\n  \"data\": {\n    \"availability-domain\": \"Uocm:US-ASHBURN-AD-1\",\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 10\n  }\n}",
      "success": "ボリューム pg-reporting-data が 1024 GB、10 VPUs/GB (Balanced) であることを確認しました。",
      "diagnostics": [
        {
          "match": "^oci\\s+bv\\s+volume\\s+list\\b",
          "why": "--volume-id ocid1.volume.oc1.iad.exampleapp01 を指定して oci bv volume get を使用してください。"
        },
        {
          "match": "^oci\\s+bv\\s+volume\\s+update\\b",
          "why": "VPU を変更する前に、まず oci bv volume get を実行してください。"
        }
      ]
    },
    {
      "id": "update-vpu",
      "prompt": "ocid1.volume.oc1.iad.exampleapp01 を Higher Performance (20 VPUs/GB) に更新してください。",
      "hint": "oci bv volume update --volume-id ocid1.volume.oc1.iad.exampleapp01 --vpus-per-gb 20",
      "accept": [
        "^oci\\s+bv\\s+volume\\s+update\\s+--volume-id\\s+ocid1\\.volume\\.oc1\\.iad\\.exampleapp01\\s+--vpus-per-gb\\s+20(\\s+.*)?$",
        "^oci\\s+bv\\s+volume\\s+update\\s+--vpus-per-gb\\s+20\\s+--volume-id\\s+ocid1\\.volume\\.oc1\\.iad\\.exampleapp01(\\s+.*)?$"
      ],
      "afterCommands": {
        "oci bv volume get --volume-id ocid1.volume.oc1.iad.exampleapp01": "{\n  \"data\": {\n    \"availability-domain\": \"Uocm:US-ASHBURN-AD-1\",\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 20\n  }\n}"
      },
      "output": "{\n  \"data\": {\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 20\n  }\n}",
      "success": "ダウンタイムなしでオンラインのまま、ボリューム階層を 20 VPUs/GB (Higher Performance) に更新しました。",
      "diagnostics": [
        {
          "match": "^oci\\s+bv\\s+volume\\s+update\\b.*--vpus-per-gb\\s+(0|10)\\b",
          "why": "Higher Performance には 0 や 10 ではなく --vpus-per-gb 20 が必要です。"
        },
        {
          "match": "^oci\\s+bv\\s+volume\\s+update\\b.*--vpus-per-gb\\s+(30|40|50|120)\\b",
          "why": "30 から 120 の値は Ultra High Performance を選択します。Higher Performance には 20 を使用してください。"
        }
      ]
    },
    {
      "id": "verify-update",
      "prompt": "oci bv volume get を再実行し、コントロールプレーンに永続化された vpus-per-gb の値を確認してください。",
      "hint": "oci bv volume get --volume-id ocid1.volume.oc1.iad.exampleapp01",
      "accept": [
        "^oci\\s+bv\\s+volume\\s+get\\s+--volume-id\\s+ocid1\\.volume\\.oc1\\.iad\\.exampleapp01(\\s+.*)?$"
      ],
      "output": "{\n  \"data\": {\n    \"availability-domain\": \"Uocm:US-ASHBURN-AD-1\",\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 20\n  }\n}",
      "success": "ボリュームが AVAILABLE のまま、vpus-per-gb が 20 に更新されたことを確認しました。"
    }
  ]
}
```

## オンラインでのボリュームサイズ変更とゲスト OS 側の拡張

アプリケーションボリュームのディスク容量が不足した場合、OCI ではボリュームをアタッチおよびマウントしたままの状態で、ブロックボリュームとブートボリュームの両方を **1 GB** 単位で最大 **32 TB** まで **オンラインサイズ変更** できます。ボリュームサイズは **拡張のみ** 可能であり、既存ボリュームの縮小はサポートされていません。容量を減らすには、より小さい新しいボリュームを作成し、ファイルシステムレベルでデータをコピーする必要があります。

オンラインサイズ変更は 2 段階の手順で実施します。

1. **コントロールプレーンの拡張**: OCI Console、API、または CLI (`oci bv volume update --size-in-gbs <new_size>`) でボリュームをリサイズします。ボリュームの状態が `AVAILABLE` に戻り、新しいサイズが表示されるまで待機します。
2. **ゲスト OS の再スキャンとファイルシステム拡張**: クラウド側のディスク割り当てを増やしても、Linux や Windows 内部のパーティションやファイルシステムは自動的には拡張されません。ゲスト OS 内部でブロックデバイスを再スキャンし (または iSCSI や準仮想化ディスク向けに OCI が提供する再スキャンコマンドを実行し)、パーティションがある場合は拡張し (`growpart`)、ファイルシステムを拡張します (ext4 の場合は `resize2fs`、XFS の場合は `xfs_growfs`、Oracle Linux イメージの場合は `oci-growfs`)。Windows Server インスタンスでは、「ディスクの管理」を開くか `diskpart` (`rescan` に続いて `extend`) を実行して、拡張されたボリュームの未割り当て領域を取り込みます。

ルートファイルシステムの空き容量を増やす必要があるブートボリュームについても、`oci bv boot-volume update --boot-volume-id <ocid> --size-in-gbs <new_size>` を実行したあとでゲスト内部から `oci-growfs` を実行するというまったく同じ手順に従います。ブートボリュームにはソースイメージサイズ以上という明示的な最小サイズ要件があること、およびオフラインとオンラインのいずれのサイズ変更でも既存データはそのまま保持されることを覚えておいてください。

```bash
# フェーズ 1: OCI コントロールプレーンでブロックボリュームを拡張する
oci bv volume update \
  --volume-id ocid1.volume.oc1.iad.exampleapp01 \
  --size-in-gbs 2048

# フェーズ 2: Oracle Linux ゲスト内部 (SCSI/PV デバイスの再スキャンとパーティション + XFS/ext4 の拡張)
sudo dd iflag=direct if=/dev/oracleoci/oraclevdb of=/dev/null count=1
echo 1 | sudo tee /sys/class/block/sdb/device/rescan
sudo /usr/libexec/oci-growfs -y
```

:::warning オンラインサイズ変更とパフォーマンス設定でよくあるミス
- **OS の再スキャンとファイルシステム拡張手順の忘れ**: OCI が 2048 GB と報告していても、ゲスト OS がディスクを再スキャンしてパーティションとファイルシステムを拡張するまでは、`df -h` は古い容量を表示し続けます。
- **ブロックボリュームの縮小を試みること**: OCI は現在プロビジョニングされているサイズより小さい `--size-in-gbs` の指定を拒否します。
- **準仮想化アタッチメントで Ultra High Performance の上限を超えた VPU を期待すること**: 準仮想化アタッチメントはマルチパス I/O をサポートしておらず、iSCSI の Ultra High Performance 上限より低い値で頭打ちになります。30 から 120 VPUs/GB を活用する場合は、事前にマルチパス iSCSI に切り替えてください。
- **サイズ変更時のレプリカやバックアップの制約を見落とすこと**: ボリュームがクロスリージョンレプリケーションの対象になっている場合、リサイズされたソースボリュームはサポートされる状態のもとでのみレプリカへ容量変更を伝播するため、サイズ変更前にレプリケーションの動作を確認してください。
:::

:::exam-lens 1Z0-1072-26 における VPU 階層とオートチューニングの選び方
試験のシナリオ問題では、ワークロードの症状を OCI Block Volume の制御機能に対応付けてください。
- **シーケンシャルログまたはデタッチ時のコスト削減**: 0 VPUs/GB (Lower Cost) または `DETACHED_VOLUME` オートチューニング。
- **一般的なワークロード**: 10 VPUs/GB (Balanced、デフォルト)。
- **予測可能な高ランダム I/O**: 20 VPUs/GB (Higher Performance) またはマルチパス iSCSI による 30 から 120 VPUs/GB (Ultra High Performance)。
- **予測不能なスパイク**: バースト時に VPU が上昇し、その後ベースラインに戻るよう `maxVpusPerGB` 上限を設定した `PERFORMANCE_BASED` オートチューニング。
- **ダウンタイムなしでのディスク容量不足解消**: `oci bv volume update --size-in-gbs` によるオンラインサイズ変更と、それに続くゲスト OS の再スキャンおよびファイルシステム拡張。
:::
