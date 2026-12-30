---
id: oci-l-3.2c
exam: oracle-1z0-1072-26
lang: ja
title: "OCI File Storage アーキテクチャ: マウントターゲット、エクスポート、NFS プロトコル、スナップショット、およびクローン"
summary: "OCI File Storage のマウントターゲットとエクスポートオプションで共有 POSIX ファイルシステムを構築し、NFSv3/v4 または転送中 TLS でマウントして、スナップショットとクローンでデータを復旧します。"
---

:::brief アーキテクチャチケット: 共有アプリケーション設定と即時ステージングコピー
US East (Ashburn) の 3 つのアベイラビリティドメインに分散して稼働する 18 台の Oracle Linux アプリケーションサーバー群で、アップロードされた顧客 PDF と共有構成テンプレートを格納する共有 POSIX ファイルシステムが必要になりました。以前のマルチアタッチブロックボリュームを使った試みは、18 台のホストからの同時書き込みを `ext4` が安全に処理できなかったため失敗しています。またセキュリティポリシーにより、NFS マウントに対する転送中の TLS 暗号化、迅速な 1 時間ごとのファイル復旧、および書き込み可能なステージングクローンが新たに求められています。
:::

## File Storage サービスのコンポーネント: ファイルシステム、マウントターゲット、およびエクスポート

**OCI File Storage (FSS)** は、容量を事前にプロビジョニングすることなくエクサバイト規模まで自動的に拡張できる、フルマネージドで弾力性と耐久性に優れた **NFS** ファイルシステムを提供します。ブロックデバイス経由で単一のアベイラビリティドメイン内のコンピュートインスタンスにアタッチする Block Volume とは異なり、File Storage は Virtual Cloud Network (VCN) 経由で標準的な POSIX ファイル共有を公開するため、**リージョン内のすべてのアベイラビリティドメイン** のコンピュートインスタンス (および VPN や FastConnect 経由のオンプレミスサーバー) から同じ共有ディレクトリを同時にマウントできます。

すべての File Storage デプロイメントは、次の 4 つのビルディングブロックで構成されます。

1. **ファイルシステム (File System)**: 単一の **アベイラビリティドメイン** 内でディレクトリとファイルを保持する実際のストレージコンテナです (ただし、VCN 全体およびピアリングされたネットワークからアクセス可能です)。作成時に固定の容量サイズを指定する必要はなく、ファイルの書き込みや削除に応じて容量が自動的に増減します。
2. **マウントターゲット (Mount Target)**: VCN の **サブネット** 内にデプロイされる高可用性の NFS エンドポイントです。マウントターゲットはそのサブネット内でプライベート IP アドレス (および任意のホスト名) を取得し、1 つ以上のファイルシステムに対する NFS クライアント接続を処理します。異なるエクスポートパスを使用することで、複数のファイルシステムが 1 つのマウントターゲットを共有できます。
3. **エクスポートセット (Export Set)**: マウントターゲットごとに自動的に作成され、マウントターゲットとそのエクスポート一覧を関連付けます。
4. **エクスポートおよびエクスポートパス (Export / Export Path)**: マウントターゲット上の特定の **エクスポートパス** (`/exports/shared` など) にファイルシステムをマッピングし、クライアントアクセスを制御する **NFS エクスポートオプション** を定義します。

| ストレージサービス | プロトコルとインターフェース | 複数インスタンスの同時書き込みサポート | 容量モデル | クライアントアクセスの範囲 |
|---|---|---|---|---|
| Block Volume | 準仮想化または iSCSI ブロックデバイス | クラスタファイルシステム (OCFS2/GFS2) 使用時のみ | 固定 50 GB から 32 TB (サイズ変更可能) | 単一アベイラビリティドメイン |
| Object Storage | REST API / HTTPS | あり (オブジェクト単位のアトミック PUT、非 POSIX) | 無制限の弾力的拡張 | リージョナル / グローバル HTTPS |
| File Storage | NFSv3 / NFSv4 (POSIX) | あり (ネイティブ POSIX ファイルロック) | 無制限の弾力的拡張 (使用バイト数に応じた課金) | AD をまたぐ VCN 全体およびオンプレミス |

:::predict 確認前に予測してみましょう: アプリケーションが AD-1、AD-2、AD-3 で稼働しており、File Storage のファイルシステムとそのマウントターゲットは AD-1 に配置されています。AD-2 および AD-3 のインスタンスはそのエクスポートをマウントできますか。
はい、マウントできます。ファイルシステムとマウントターゲットは 1 つのアベイラビリティドメインに配置されますが、VCN 内 (またはピアリング、VPN、FastConnect で接続された先) にある AD-1、AD-2、AD-3 のどのインスタンスからでも、標準的なルーティングとセキュリティルールを通じてマウントターゲットのプライベート IP をマウントできます。
:::

## NFSv3/v4 プロトコルとエクスポートオプション

OCI File Storage は **NFSv3** および **NFSv4** (NFSv3 用の標準 NLM/mountd ポートに加え、マウント構成に応じた NFSv4.1 機能を含む) をサポートしています。クライアントサブネットとマウントターゲットサブネットの間では、必要な VCN **セキュリティリスト** または **ネットワークセキュリティグループ (NSG)** のポートを必ず開放してください。

- **NFSv3**: TCP/UDP **2048** (mountd)、**2049** (NFS)、**2050** (NLM)、および TCP **111** (rpcbind) が必要です。転送中 TLS を使用する場合はさらに **2051** が必要になります。
- **転送中 TLS (`oci-fss-utils`)**: クライアントインスタンスとマウントターゲット IP 間で TCP **2051** が必要です。

**エクスポートオプション** はエクスポートごとのきめ細かいアクセスポリシーとして機能し、上から順に評価されます (最初に一致した CIDR が適用され、エクスポートあたり最大 100 エントリまで設定可能)。

- **Source (`source`)**: クライアントの IP アドレスまたは CIDR ブロック (`10.0.10.0/24` など)。
- **Access (`access`)**: `READ_WRITE` または `READ_ONLY`。
- **特権ソースポートの要求 (`requirePrivilegedSourcePort`)**: `true` の場合、クライアントは特権ポート `1 から 1023` から接続を開始する必要があります (root 所有の標準 Linux マウント)。
- **ID スクウォッシュ (`identitySquash`)**: クライアントの `UID`/`GID` をサーバー上でどのようにマッピングするかを制御します。
  - `NONE`: クライアントの UID/GID を保持します (デフォルト。クライアント上の root は共有上でも root として動作します)。
  - `ROOT`: 非 root の UID は保持しつつ、クライアントの root (`UID 0`) を匿名 UID/GID (デフォルトでは `65534`) にマッピングします。
  - `ALL`: すべてのクライアントユーザーを匿名 UID/GID にマッピングします。

```bash
oci fs export create \
  --export-set-id ocid1.exportset.oc1.iad.exampleexp \
  --file-system-id ocid1.filesystem.oc1.iad.examplefs01 \
  --path /exports/shared \
  --export-options '[{"source":"10.0.10.0/24","requirePrivilegedSourcePort":true,"access":"READ_WRITE","identitySquash":"ROOT","anonymousUid":65534,"anonymousGid":65534}]'
```

## ハンズオンラボ: NFS マウントと oci-fss-utils の TLS 検証

標準の `mount -t nfs` は、TLS でラップしない限り VCN 上でファイルデータを暗号化せずに送信します。Oracle Linux に Oracle の `oci-fss-utils` パッケージをインストールし、`-t oci-fss` でマウントすると、ローカルの `oci-fss-forwarder` デーモンを介してマウントターゲットのポート 2051 へ NFS トラフィックが自動的に TLS トンネリングされます。`mount -t oci-fss` には DNS ホスト名ではなくマウントターゲットの **IP アドレス** を指定する必要がある点に注意してください。

```oca-lab
{
  "id": "oci-l-3-2c-fss-tls-terminal",
  "type": "terminal",
  "title": "oci-fss-utils TLS 暗号化を使用した File Storage のマウント",
  "prompt": "oci-fss-utils の転送中 TLS を使用してエクスポート 10.0.2.15:/exports/shared を /mnt/shared にマウントし、アクティブなマウントを確認して、oci-fss-forwarder サービスをチェックしてください。",
  "trademark": "Oracle Cloud Infrastructure のドキュメントに基づくローカル演習例です。Oracle および Oracle Cloud Infrastructure は、Oracle および/またはその関連会社の商標または登録商標です。OpenCert Academy は Oracle との提携関係になく、推奨も受けていません。",
  "hostTitle": "admin@app-node-01: ~ (ローカルシミュレーション)",
  "envBadge": "Oracle Linux / oci-fss-utils シミュレーション",
  "promptText": "[admin@app-node-01 ~]$",
  "cwd": "/home/admin",
  "welcome": "OCI File Storage の TLS マウントを行うローカル Linux ターミナルシミュレーションです。コマンドはブラウザの外部へ送信されません。",
  "helpText": "現在のタスクの正確なコマンドを表示するには「ヒント」を使用し、出力を消去するには clear を実行してください。",
  "commands": {
    "findmnt /mnt/shared": "TARGET SOURCE FSTYPE OPTIONS",
    "systemctl status oci-fss-forwarder": "● oci-fss-forwarder.service - OCI FSS TLS Forwarder\n   Loaded: loaded (/usr/lib/systemd/system/oci-fss-forwarder.service; enabled)\n   Active: inactive (dead)"
  },
  "tasks": [
    {
      "id": "mount-oci-fss",
      "prompt": "oci-fss ファイルシステムタイプを使用して、転送中 TLS 付きで 10.0.2.15:/exports/shared を /mnt/shared にマウントしてください。",
      "hint": "sudo mount -t oci-fss 10.0.2.15:/exports/shared /mnt/shared",
      "accept": [
        "^sudo\\s+mount\\s+-t\\s+oci-fss\\s+10\\.0\\.2\\.15:/exports/shared\\s+/mnt/shared(\\s+.*)?$",
        "^mount\\s+-t\\s+oci-fss\\s+10\\.0\\.2\\.15:/exports/shared\\s+/mnt/shared(\\s+.*)?$"
      ],
      "afterCommands": {
        "findmnt /mnt/shared": "TARGET      SOURCE                    FSTYPE OPTIONS\n/mnt/shared 127.0.0.1:/exports/shared nfs4   rw,relatime,vers=4.1,port=2051,addr=127.0.0.1",
        "systemctl status oci-fss-forwarder": "● oci-fss-forwarder.service - OCI FSS TLS Forwarder\n   Loaded: loaded (/usr/lib/systemd/system/oci-fss-forwarder.service; enabled)\n   Active: active (running) since Wed 2026-12-30 17:10:02 UTC\n   Tunnel: 127.0.0.1 -> 10.0.2.15:2051 (TLS 1.3)"
      },
      "output": "oci-fss-utils: starting local TLS tunnel to 10.0.2.15:2051\nMounted 10.0.2.15:/exports/shared on /mnt/shared via oci-fss TLS forwarder.",
      "success": "ローカル TLS フォワーダー経由で File Storage エクスポートをマウントしました。",
      "diagnostics": [
        {
          "match": "^(sudo\\s+)?mount\\s+-t\\s+nfs\\b",
          "why": "-t nfs を使用すると oci-fss-utils の TLS 暗号化なしでマウントされます。転送中 TLS を有効にするには -t oci-fss を使用してください。"
        },
        {
          "match": "10\\.0\\.2\\.15:/exports/shared.*\\.oraclevcn\\.com",
          "why": "mount -t oci-fss には DNS ホスト名ではなくマウントターゲットの IP アドレス (10.0.2.15) が必要です。"
        }
      ]
    },
    {
      "id": "verify-findmnt",
      "prompt": "findmnt を使用して /mnt/shared のマウント済みファイルシステムターゲットとオプションを確認してください。",
      "hint": "findmnt /mnt/shared",
      "accept": [
        "^findmnt\\s+/mnt/shared(\\s+.*)?$"
      ],
      "output": "TARGET      SOURCE                    FSTYPE OPTIONS\n/mnt/shared 127.0.0.1:/exports/shared nfs4   rw,relatime,vers=4.1,port=2051,addr=127.0.0.1",
      "success": "/mnt/shared が TLS フォワーディングのためにローカルの 127.0.0.1 経由でルーティングされていることを確認しました。"
    },
    {
      "id": "verify-forwarder",
      "prompt": "systemctl status oci-fss-forwarder を実行し、TLS トンネルデーモンがアクティブであることを確認してください。",
      "hint": "systemctl status oci-fss-forwarder",
      "accept": [
        "^(sudo\\s+)?systemctl\\s+status\\s+oci-fss-forwarder(\\s+.*)?$"
      ],
      "output": "● oci-fss-forwarder.service - OCI FSS TLS Forwarder\n   Loaded: loaded (/usr/lib/systemd/system/oci-fss-forwarder.service; enabled)\n   Active: active (running) since Wed 2026-12-30 17:10:02 UTC\n   Tunnel: 127.0.0.1 -> 10.0.2.15:2051 (TLS 1.3)",
      "success": "ポート 2051 上のマウントターゲット 10.0.2.15 へのアクティブな TLS 1.3 トンネルを確認しました。"
    }
  ]
}
```

## 読み取り専用スナップショットと書き込み可能クローン

OCI File Storage は、ファイルが変更または削除されるまで追加容量を消費せずに、すべてのファイルシステム内部で **ポイントインタイムの読み取り専用スナップショット** を提供します。ユーザーが重要なファイルを誤って削除または上書きした場合でも、インフラ復旧チケットを起票せずにマウントポイントから直接以前のバージョンを復元できます。

- **即座に利用できる読み取り専用 `.snapshot` 復旧**: すべてのスナップショットは、ファイルシステムのルートにある隠しフォルダ `.snapshot` 内のディレクトリ (`/mnt/shared/.snapshot/<snapshot_name>`) として自動的に表示されます。一部のクライアントでは `ls -la` で `.snapshot` が一覧表示されない場合でも、ユーザーは `cd /mnt/shared/.snapshot/<name>` を実行し、管理者の介入なしに `cp` で削除または上書きされたファイルを直接コピーできます。
- **スナップショットポリシーと制限**: オンデマンドで手動スナップショットを作成できるほか、自動有効期限付きの **スナップショットポリシー** (毎時、毎日、毎週、毎月、または毎年のスケジュール) をアタッチできます。1 つのファイルシステムで最大 **10,000 スナップショット** までサポートされます。コンプライアンス上、非特権マウントポイントから `.snapshot` を非表示にする必要がある場合は、スナップショットの可視性をロックまたは制限することもできます。
- **コピーオンライト (Copy-on-Write) 計測**: スナップショットの作成直後は 0 バイトが追加されるだけです。追加のストレージ (`meteredBytes`) は、ライブファイルが既存のスナップショットによって保持されているブロックから分岐したときにのみ蓄積されます。

本番環境をシードとしたステージングテスト環境や並列ビルドサンドボックスなど、ファイルシステムの **書き込み可能** な独立コピーがチームに必要な場合は、任意のスナップショットから **ファイルシステムクローン** を作成します。

- クローンは、変更されるまで既存の読み取り専用親スナップショットブロックを共有するため、**同じアベイラビリティドメイン** 内に新しい独立したファイルシステムをほぼ瞬時にプロビジョニングします。
- クローン上で新規に書き込まれた、または変更されたブロックのみがクローン固有の `meteredBytes` としてカウントされるため、開発用およびテスト用のコピーを軽量かつ迅速に立ち上げられます。
- クローン自体に対してもスナップショットを取得したり、マウントターゲット経由でエクスポートしたり、本番 I/O に影響を与えることなく下流の QA チーム向けに再度クローンを作成したりできます。
- **File System Replication** 用に取得されたスナップショットは OCI によって内部管理されるため、有効なレプリケーションスナップショットを手動で削除しないでください。

```bash
# オンデマンドのスナップショットを作成する
oci fs snapshot create \
  --file-system-id ocid1.filesystem.oc1.iad.examplefs01 \
  --name pre-release-20261230

# そのスナップショットから書き込み可能なファイルシステムをクローンする
oci fs file-system create \
  --availability-domain Uocm:US-ASHBURN-AD-1 \
  --compartment-id ocid1.compartment.oc1..examplestaging \
  --source-snapshot-id ocid1.snapshot.oc1.iad.examplesnap01 \
  --display-name shared-staging-clone
```

:::warning File Storage のマウントとスナップショットでよくあるミス
- **`oci-fss-utils` への切り替え時に TCP ポート 2051 を忘れること**: 標準の NFS はポート 2049 を使用しますが、`oci-fss-utils` の TLS 接続はマウントターゲット側の **TCP ポート 2051** で終端します。
- **`mount -t oci-fss` に DNS ホスト名を使用すること**: `oci-fss-utils` はマウントコマンドにマウントターゲットのプライベート IP アドレスを要求します。
- **スナップショットがリージョンや AD の障害から隔離されると期待すること**: スナップショットは同じ AD 内の親ファイルシステム内部に存在します。AD またはリージョンのディザスタリカバリには **File System Replication** を使用してください。
:::

:::exam-lens 1Z0-1072-26 で押さえるべき File Storage アーキテクチャのルール
`oci-3.2` では次の 4 つの違いに注目してください。
1. **マウントターゲットとファイルシステム**: サブネット内の 1 つのマウントターゲットから、異なるエクスポートパス (`/app1` や `/app2` など) を使って複数のファイルシステムをエクスポートできます。
2. **エクスポートオプション**: 共有アプリケーションノード全体でクライアントの root UID 0 を匿名 UID 65534 にマッピングするには、`identitySquash: ROOT` を使用します。
3. **スナップショット**: 読み取り専用で即時利用でき、`.snapshot/<name>` 配下からアクセス可能、ファイルシステムあたり最大 10,000 個、コピーオンライト課金です。
4. **クローン**: 同じ AD 内のスナップショットから作成される書き込み可能な新しいファイルシステムであり、分岐したブロックに対してのみ課金されます。
:::
