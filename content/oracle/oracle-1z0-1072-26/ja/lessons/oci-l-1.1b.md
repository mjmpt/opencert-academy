---
id: oci-l-1.1b
exam: oracle-1z0-1072-26
lang: ja
title: "OCI Compute インスタンスの起動、構成、および接続"
summary: "ブートボリューム、cloud-init ユーザーデータ、IMDSv2 メタデータエンドポイント、SSH キーペアを用いて OCI Compute インスタンスをプロビジョニングし、安全にアクセス障害をトラブルシューティングします。"
---

:::brief プライベートアプリケーションノードでの起動スクリプト失敗
定期デプロイのあと、プライベートサブネット内の新しい Linux インスタンスが内部構成サービスへの登録に失敗し、さらにエンジニアが誤ったユーザー名で試行してファイアウォールルールも見落としていたため SSH 接続がタイムアウトしました。スタック全体を再構築せずにブートストラップの失敗原因を特定するには、OCI CLI からインスタンス構成を確認し、Instance Metadata Service (IMDSv2) にクエリを実行し、ブートボリュームと SSH キーのプロビジョニング状況を検証する必要があります。
:::

## 基本的な起動設定と配置

OCI Compute インスタンスを起動するには、コンピュート、ネットワーキング、ストレージ、アイデンティティにわたる設計判断が必要です。Console、CLI、または Terraform からインスタンスを作成する際には、以下を指定します。

- **コンパートメントと配置**: インスタンスリソースを格納するコンパートメント、**アベイラビリティドメイン** (AD)、および必要に応じて AD 内の **フォルトドメイン** (FD)。各アベイラビリティドメインには 3 つのフォルトドメインがあり、物理ハードウェア、電源、ネットワークを分離して相関障害の影響を抑えます。
- **イメージとシェイプ**: OS 用のプラットフォームイメージ、カスタムイメージ、または Marketplace イメージと、互換性のある VM シェイプまたはベアメタルシェイプの組み合わせ。
- **ネットワーキング (VCN、サブネット、VNIC)**: 対象の Virtual Cloud Network とサブネット。パブリックサブネットではプライマリ VNIC にエフェメラルまたは予約済みのパブリック IPv4 アドレスを割り当てられますが、プライベートサブネットではインスタンスはプライベート IP アドレスのみに制限されます。
- **SSH キーと初期化スクリプト**: Linux アクセス用の 1 つ以上の SSH 公開鍵、および初回起動時に実行される任意の `user_data` (cloud-init スクリプト)。

デフォルトの SSH ログインユーザー名は、選択したプラットフォームイメージによって異なります。Oracle Linux および CentOS ベースの OCI プラットフォームイメージでは、デフォルトの特権ユーザーは **`opc`** です。Canonical Ubuntu プラットフォームイメージでは、デフォルトユーザーは **`ubuntu`** です。標準の OCI Linux イメージでは root による SSH ログインがデフォルトで無効化されているため、`root` として直接接続すると失敗します。`opc` または `ubuntu` として接続し、`sudo` で権限を昇格させてください。

## ブートボリュームと終了時の動作

すべての OCI Compute インスタンスは、リモートの Block Volume サービス上の **ブートボリューム** から起動します (特定のブートモードを使用するベアメタルまたは DenseIO 構成を除き、標準の VM やベアメタルインスタンスはマネージドブートボリュームを使用します)。インスタンス起動時に、OCI が自動的にブートボリュームを作成します。

ブートボリュームには以下の運用ルールが適用されます。

- **カスタムサイズの最小値**: 起動時にカスタムのブートボリュームサイズを指定する場合、イメージのデフォルトサイズまたは Linux イメージでは **50 GB** (Microsoft Windows イメージでは **256 GB**) のうち、大きい方以上である必要があります。
- **終了時の保持**: デフォルトでは、コンピュートインスタンスを終了 (Terminate) しても、**ブートボリュームは OS 構成やローカルデータとともに保持**されます。インスタンス終了時にブートボリュームも自動削除したい場合は、終了処理中に接続されているブートボリュームを完全に削除するオプションを明示的に選択する必要があります。
- **デタッチと復旧**: ブートボリュームはコンピュートインスタンスのライフサイクルから独立して存在するため、停止済み (または終了済み) のインスタンスからブートボリュームをデタッチし、正常な復旧用インスタンスにセカンダリデータボリュームとしてアタッチできます。これにより、管理者はデータを失うことなく破損した `/etc/fstab` エントリ、壊れた SSH 設定、または誤ったネットワークスクリプトを修復できます。
- **サイズ変更とクローン**: ブートボリュームはオンラインまたはオフラインで拡張でき (その後にゲスト OS のパーティションとファイルシステムを拡張します)、クローンを作成して同一の OS ディスクを持つ新しいインスタンスを起動することもできます。

:::warning 自動テスト後に残るブートボリューム
OCI ではインスタンス終了時にデフォルトでブートボリュームが保持されるため、`--preserve-boot-volume false` を指定せずに一時的なテストインスタンスの作成と終了を繰り返す自動化スクリプトは、孤立したブートボリュームを蓄積させ、ストレージクォータを消費し続け、ストレージ料金を発生させます。
:::

## Cloud-init と Instance Metadata Service v2 (IMDSv2)

起動時には `user_data` メタデータフィールドを使ってスタートアップスクリプトや構成ディレクティブを渡すことができ、Linux インスタンスでは **cloud-init** (Windows では Cloudbase-Init) が初回起動時にこれを実行します。一般的な用途には、パッケージのインストール、構成ファイルの書き込み、ファイルシステムのマウント、管理サービスへのホスト登録などがあります。ゲスト OS 内のどのローカルプロセスからもインスタンスメタデータを読み取れるため、長期的なシークレットや固定パスワードを `user_data` 内に記述しないでください。

稼働中のインスタンス内部では、ソフトウェアやトラブルシューティングスクリプトがリンクローカル IPv4 アドレス `169.254.169.254` (IPv6 専用 VNIC では `fd00:c1::a9fe:a9fe`) の **Instance Metadata Service (IMDS)** を通じてインスタンス属性を取得します。OCI では `/opc/v2/` エンドポイントに対して **IMDSv2** セキュリティルールを強制しています。

- **必須の認可ヘッダー**: `/opc/v2/` へのすべてのリクエストには `-H "Authorization: Bearer Oracle"` を含める必要があります。このヘッダーがないリクエストは拒否されます。
- **プロキシ転送ヘッダーの禁止**: リバースプロキシを介したサーバーサイドリクエストフォージェリ (SSRF) を防ぐため、`X-Forwarded-For`、`Forwarded`、`X-Forwarded-Host` などのヘッダーを含むリクエストは拒否されます。
- **レガシー v1 の非推奨化**: 最新のインスタンスではレガシーな `/opc/v1/` エンドポイントは無効化されており、IMDSv1 がオフの場合は `404 Not Found` を返します。

| IMDSv2 エンドポイント | 返却される情報 |
|---|---|
| `http://169.254.169.254/opc/v2/instance/` | インスタンス OCID、コンパートメント OCID、AD、フォルトドメイン、リージョン、シェイプ、状態 |
| `http://169.254.169.254/opc/v2/instance/metadata/` | カスタムメタデータのキーと値のペア、および `ssh_authorized_keys` |
| `http://169.254.169.254/opc/v2/vnics/` | アタッチされた VNIC ID、プライベート IP、MAC アドレス、サブネット OCID |
| `http://169.254.169.254/opc/v2/identity/` | インスタンス ID の X.509 証明書および中間 CA バンドル |

## SSH キーの管理と安全な接続方法

Linux インスタンスを起動する際は、1 つ以上の SSH 公開鍵 (`.pub`) を指定します。OCI は初回起動時にそれらの鍵を `/home/opc/.ssh/authorized_keys` (Ubuntu の場合は `/home/ubuntu/.ssh/authorized_keys`) に登録します。起動後にチームメンバーが鍵をローテーションしたりプロジェクトを離れたりした場合、稼働中インスタンスの `ssh_authorized_keys` メタデータフィールドを更新しても、エージェントや構成スクリプトがメタデータ変更を取得しない限り、プロビジョニング済みディスク上の `~/.ssh/authorized_keys` は**自動的には上書きされません**。代わりに、管理者が既存の有効な鍵 (または **Oracle Cloud Agent** / **OCI Bastion** / シリアルコンソール) 経由で接続し、`~/.ssh/authorized_keys` を直接更新します。

パブリック IP アドレスを持たない **プライベートサブネット** 内のインスタンスには、次の方法で接続します。

1. **OCI Bastion サービス**: Oracle Cloud Agent 上の Bastion プラグインを使用し、IAM で認証された時間制限付きの SSH セッションをプライベートインスタンスに対して確立します (パッチ適用が必要なパブリック踏み台 VM は不要です)。プライベートサブネットの VCN 内に Bastion リソースを作成し、対象のインスタンス OCID に対してマネージド SSH またはポートフォワーディングセッションを開始し、短命なセッションキーを用いた生成済み SSH コマンドで接続します。
2. **Site-to-Site VPN または FastConnect**: Dynamic Routing Gateway (DRG) を介したプライベート経路制御により、企業ネットワークからインスタンスのプライベート IP へ直接接続します。
3. **インスタンスコンソール接続 (シリアルコンソール)**: ゲストのネットワーキング設定やファイアウォールルールによって通常の SSH が締め出された場合に、SSH 鍵認証による帯域外シリアルコンソールアクセスを提供します。インスタンス詳細ページでコンソール接続を作成したあと、リージョンのコンソールエンドポイントへ SSH トンネルを張ることで、ブートメッセージの確認、シングルユーザーリカバリモードへの移行、壊れた `iptables` や `firewalld` ルールの修正が可能になります。

## cloud-init ログの確認とブート障害の修復

`user_data` 内のスタートアップスクリプトがパッケージのインストールやノード登録に失敗した場合は、インスタンスを削除する前にゲストログを確認してください。Oracle Linux および Ubuntu イメージでは、cloud-init の実行ログは `/var/log/cloud-init-output.log` に、各ステージの詳細ステータスは `/var/log/cloud-init.log` に記録されます。これらのログと、IMDSv2 または `oci compute instance get` が返す Base64 デコード済み `user_data` を比較することで、構文エラー、DNS 名前解決の欠如、yum や apt リポジトリへのアウトバウンド通信ブロックなどを素早く特定できます。

誤ったカーネルパラメータ、破損した `/etc/fstab`、またはブロックされたファイアウォールによって SSH 自体が起動しない場合は、OCI ブートボリューム復旧ワークフローに従います。

1. Console または `oci compute instance action --action SOFTSTOP` で障害のあるインスタンスを停止します。
2. 停止したインスタンスからブートボリュームをデタッチします。
3. 同じアベイラビリティドメイン内にある正常な Linux 復旧用インスタンスに、そのブートボリュームを **準仮想化 (Paravirtualized)** または **iSCSI** データボリュームとしてアタッチします。
4. 復旧用インスタンス上でルートパーティションをマウントし、`/etc/fstab` や `/home/opc/.ssh/authorized_keys` を修復して安全にアンマウントしたあと、ボリュームをデタッチして元のインスタンスにブートボリュームとして再アタッチし、インスタンスを再起動します。

```bash
# cloud-init の user-data と 100 GB のブートボリュームを指定してインスタンスを作成する
oci compute instance launch \
  --compartment-id ocid1.compartment.oc1..appprod \
  --availability-domain "Uocm:PHX-AD-1" \
  --shape "VM.Standard.E5.Flex" \
  --shape-config '{"ocpus":2,"memoryInGBs":16}' \
  --image-id ocid1.image.oc1.phx.exampleol9 \
  --subnet-id ocid1.subnet.oc1.phx.examplepriv \
  --assign-public-ip false \
  --boot-volume-size-in-gbs 100 \
  --ssh-authorized-keys-file ~/.ssh/id_ed25519.pub \
  --user-data-file ./bootstrap.yaml
```

## ハンズオン: CLI とメタデータの検証

以下の読み取り専用ラボを使って、アクセス障害やブートストラップ障害の際に用いる正確な手順を練習してください。アプリケーションコンパートメント内のインスタンス一覧を取得し、特定インスタンスのシェイプとライフサイクル状態を確認し、ゲストホスト内部から IMDSv2 へクエリを実行します。

```oca-lab
{
  "id": "oci-l-1-1b-instance-metadata-terminal",
  "type": "terminal",
  "title": "OCI Compute インスタンスの調査と IMDSv2 クエリ",
  "prompt": "読み取り専用の OCI CLI チェックを実行してプライベートアプリインスタンスを特定し、詳細情報を確認したうえで、シミュレートされたホスト内部から IMDSv2 にクエリを実行してください。",
  "trademark": "Oracle Cloud Infrastructure のドキュメントに基づくローカル演習例です。Oracle および Oracle Cloud Infrastructure は、Oracle および/またはその関連会社の商標または登録商標です。OpenCert Academy は Oracle との提携関係になく、推奨も受けていません。",
  "promptText": "oci-admin@lab:~$",
  "hostTitle": "OCI CLI とゲストシェル (読み取り専用フィクスチャ)",
  "envBadge": "ローカルシミュレーション環境",
  "welcome": "コンパートメント ocid1.compartment.oc1..appprod 向けの読み取り専用トラブルシューティングセッションです。実際の OCI API 呼び出しは行われません。",
  "helpText": "順番に各ステップを完了してください: コンパートメント内のインスタンスを一覧表示し、app-node-01 のインスタンスレコードを取得したあと、必須の Oracle ヘッダーを付けて IMDSv2 にクエリを実行します。",
  "commands": {
    "curl -sS http://169.254.169.254/opc/v2/instance/": "HTTP 401 Unauthorized: Missing Authorization: Bearer Oracle header for IMDSv2.",
    "curl -sS -H \"Authorization: Bearer Oracle\" http://169.254.169.254/opc/v1/instance/": "HTTP 404 Not Found: Legacy IMDSv1 endpoint is disabled on this instance."
  },
  "tasks": [
    {
      "id": "oci-list-instances",
      "prompt": "タスク 1: コンパートメント ocid1.compartment.oc1..appprod 内のすべてのコンピュートインスタンスを一覧表示してください。",
      "hint": "oci compute instance list --compartment-id ocid1.compartment.oc1..appprod",
      "accept": [
        "^oci\\s+compute\\s+instance\\s+list\\s+(--compartment-id|-c)\\s+ocid1\\.compartment\\.oc1\\.\\.appprod(\\s+--all|\\s+--output\\s+(json|table))?$"
      ],
      "output": "{\n  \"data\": [\n    {\n      \"availability-domain\": \"Uocm:PHX-AD-1\",\n      \"display-name\": \"app-node-01\",\n      \"fault-domain\": \"FAULT-DOMAIN-2\",\n      \"id\": \"ocid1.instance.oc1.phx.appnode01\",\n      \"lifecycle-state\": \"RUNNING\",\n      \"shape\": \"VM.Standard.E5.Flex\"\n    }\n  ]\n}",
      "success": "インスタンス一覧により、app-node-01 が AD-1、FAULT-DOMAIN-2 で VM.Standard.E5.Flex を使用して RUNNING 状態であることが確認できました。",
      "diagnostics": [
        {
          "match": "^oci\\s+compute\\s+instance\\s+list$",
          "why": "oci compute instance list には ocid1.compartment.oc1..appprod を指定する --compartment-id (または -c) が必要です。"
        },
        {
          "match": "^oci\\s+compute\\s+instance\\s+get",
          "why": "get を呼び出す前に、まずコンパートメント内のインスタンスを一覧表示してインスタンス OCID を確認してください。"
        }
      ]
    },
    {
      "id": "oci-get-instance",
      "prompt": "タスク 2: インスタンス ocid1.instance.oc1.phx.appnode01 の完全な構成詳細を取得してください。",
      "hint": "oci compute instance get --instance-id ocid1.instance.oc1.phx.appnode01",
      "accept": [
        "^oci\\s+compute\\s+instance\\s+get\\s+--instance-id\\s+ocid1\\.instance\\.oc1\\.phx\\.appnode01(\\s+--output\\s+(json|table))?$"
      ],
      "output": "{\n  \"data\": {\n    \"id\": \"ocid1.instance.oc1.phx.appnode01\",\n    \"display-name\": \"app-node-01\",\n    \"lifecycle-state\": \"RUNNING\",\n    \"shape\": \"VM.Standard.E5.Flex\",\n    \"shape-config\": {\"ocpus\": 2.0, \"memory-in-gbs\": 16.0},\n    \"metadata\": {\"user_data\": \"I2Nsb3VkLWNvbmZpZw==\"}\n  }\n}",
      "success": "インスタンスレコードにより、2 OCPU、16 GB RAM、および起動時に指定された Base64 エンコード済み user_data が確認できました。",
      "diagnostics": [
        {
          "match": "^oci\\s+compute\\s+instance\\s+get$",
          "why": "特定のインスタンスレコードを取得するには --instance-id ocid1.instance.oc1.phx.appnode01 を指定してください。"
        }
      ]
    },
    {
      "id": "oci-imds-v2-check",
      "prompt": "タスク 3: 必須の Bearer ヘッダーを指定して、ゲストホスト内部から IMDSv2 インスタンスメタデータエンドポイントにクエリを実行してください。",
      "hint": "curl -H \"Authorization: Bearer Oracle\" -L http://169.254.169.254/opc/v2/instance/",
      "accept": [
        "^curl\\s+.*-H\\s+[\"']Authorization:\\s*Bearer\\s+Oracle[\"'].*http://169\\.254\\.169\\.254/opc/v2/instance/?$",
        "^curl\\s+.*http://169\\.254\\.169\\.254/opc/v2/instance/?.*-H\\s+[\"']Authorization:\\s*Bearer\\s+Oracle[\"'].*$"
      ],
      "output": "{\n  \"availabilityDomain\": \"Uocm:PHX-AD-1\",\n  \"faultDomain\": \"FAULT-DOMAIN-2\",\n  \"compartmentId\": \"ocid1.compartment.oc1..appprod\",\n  \"displayName\": \"app-node-01\",\n  \"id\": \"ocid1.instance.oc1.phx.appnode01\",\n  \"region\": \"phx\",\n  \"shape\": \"VM.Standard.E5.Flex\",\n  \"state\": \"Running\"\n}",
      "success": "必須の Bearer Oracle 認可ヘッダーを使用して、IMDSv2 から検証済みのインスタンス ID と配置メタデータが返されました。",
      "diagnostics": [
        {
          "match": "169\\.254\\.169\\.254/opc/v1",
          "why": "IMDSv2 が強制されたインスタンスでは無効化されているレガシーの /opc/v1 パスではなく、/opc/v2/instance/ を使用してください。"
        },
        {
          "match": "^curl\\s+.*169\\.254\\.169\\.254",
          "why": "IMDSv2 は -H \"Authorization: Bearer Oracle\" のないリクエストを拒否します。"
        }
      ]
    }
  ]
}
```

:::exam-lens ブートボリュームとメタデータの試験チェックポイント
`1Z0-1072-26` では、次の 3 つの実践的な動作を組み合わせて問う問題が想定されます。メタデータ取得における `169.254.169.254/opc/v2/` での `Authorization: Bearer Oracle` の指定、SSH または Bastion 経由でのデフォルトログインユーザー `opc` または `ubuntu` の使用、そして保持されたブートボリュームをデタッチして復旧用インスタンス上で誤設定された OS ディスクを修復する手順です。
:::
