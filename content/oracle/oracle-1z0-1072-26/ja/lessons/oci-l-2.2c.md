---
id: oci-l-2.2c
exam: oracle-1z0-1072-26
lang: ja
title: "DRG v2 とハブアンドスポークトポロジによるトランジットルーティング"
summary: "DRG v2 アタッチメント、DRG ルートテーブル、インポート/エクスポートルート配布、およびハブ VCN 仮想アプライアンス検査を使用して、マルチ VCN およびハイブリッドのトランジットルーティングを設計します。"
---
:::brief ハブ DRG におけるファイアウォール検査とスポーク分離の強制
ある金融機関は `eu-frankfurt-1` で、サードパーティのネットワーク仮想アプライアンス (NVA) をホストするセキュリティハブ VCN、共有サービス VCN、本番スポーク VCN、開発スポーク VCN の 4 つの VCN と、オンプレミスの FastConnect 回線を運用しています。コンプライアンス上、本番スポークと開発スポークは直接通信してはならないこと、およびオンプレミスネットワークと本番環境の間のすべてのトラフィックはセキュリティハブ VCN 内の NVA を通過しなければならないことの 2 つのルールが求められています。この両方を実現するには、DRG v2 ルートテーブル、ルート配布、および VCN イングレスルートテーブルが必要です。
:::

## DRG v2 アタッチメント、ルートテーブル、およびルート配布

最新の **Dynamic Routing Gateway (DRG v2)** は、1 つのリージョナルハブ内で 4 種類のアタッチメントをサポートする完全なレイヤー 3 仮想ルーターとして機能します。

- **VCN アタッチメント**: 同一リージョン内の VCN をリンクします (異なるテナンシ間でも可能)。
- **IPSec VPN トンネルアタッチメント**: IPSec トンネルごとに 1 つのアタッチメントとなります。
- **FastConnect 仮想回線アタッチメント**: プライベートピアリング仮想回線です。
- **Remote Peering Connection (RPC) アタッチメント**: 別の OCI リージョンの DRG にリンクします。

DRG 上のすべてのアタッチメントは、**1 つの DRG ルートテーブル** に関連付けられます。その DRG ルートテーブルが、当該アタッチメントから到着したパケットを次にどこへ転送するかを制御します。重要な点として、DRG ルートテーブルは VCN サブネットルートテーブルとは完全に別物であり、エンドツーエンドの通信には VCN サブネットルートテーブルと DRG ルートテーブルの **両方** に有効なルートが必要です。

静的な CIDR エントリを手入力する代わりに DRG ルートテーブルを動的に設定するには、**インポートルート配布 (Import Route Distribution)** をアタッチします。ルート配布には、どのアタッチメントがその CIDR を DRG ルートテーブルへ広報するかを選択する一致ステートメントが含まれます。

- **VCN アタッチメント用の自動生成 DRG ルートテーブル**: IPSec、FastConnect、RPC、および他の VCN アタッチメントに一致するインポート配布を使用するため、デフォルトでは VCN がすべての宛先に到達できます。
- **RPC、VC、および IPSec アタッチメント用の自動生成 DRG ルートテーブル**: VCN アタッチメントのみに一致するインポート配布を使用します (明示的にカスタマイズしない限り、オンプレミス拠点が 2 つのリモートオフィス間のトランジットブリッジとして OCI を使用することを防ぎます)。
- **カスタムインポートルート配布**: スポークを明確に分離できます。たとえば、開発スポークを `rt-dev` に割り当て、共有サービス VCN と FastConnect アタッチメントのみに一致するインポート配布を設定することで、本番スポークを完全に除外できます。

また、IPSec、FastConnect、および RPC アタッチメント上では **エクスポートルート配布 (Export Route Distribution)** を使用して、DRG が BGP 経由でオンプレミスルーターまたはリモートリージョンに広報する学習済みルートをフィルタリングします。

| コンポーネント | アタッチ先 | 目的 |
|---|---|---|
| **VCN サブネットルートテーブル** | サブネット | VNIC からのアウトバウンドパケットを DRG、IGW、NAT GW、SGW、または LPG へ向ける |
| **DRG ルートテーブル** | DRG アタッチメント | 着信アタッチメントから次のアタッチメントへ DRG 内部のパケットを誘導する |
| **DRG インポートルート配布** | DRG ルートテーブル | どのアタッチメントの CIDR をその DRG ルートテーブルに取り込むかを制御する |
| **DRG エクスポートルート配布** | VC / IPSec / RPC アタッチメント | BGP または RPC 経由で外部へ広報する OCI プレフィックスを制御する |
| **VCN イングレスルートテーブル** | VCN の DRG アタッチメント、SGW、または LPG | 着信トラフィックに対するデフォルトの VCN 宛先ルーティングを上書きし、ファイアウォール/NVA のプライベート IP へパケットを誘導する |

## インライン NVA を使用したハブ VCN トランジットルーティング

セキュリティポリシーにより、オンプレミスネットワークとスポーク VCN の間 (またはオンプレミスネットワークと Service Gateway の間) を通過するトラフィックに対して **ハブ VCN** 内のファイアウォールや IDS/IPS NVA によるディープパケットインスペクションが求められる場合は、ハブ VCN の **DRG アタッチメント** に **VCN ルートテーブル** (VCN イングレスルートテーブル) を直接アタッチします。

オンプレミス (`192.168.0.0/16`) からハブ VCN (`10.10.0.0/16`) 内の NVA (`10.10.1.50`) を経由して本番スポーク (`10.20.0.0/16`) に至るパケットフローを確認します。

1. **FastConnect からの DRG イングレス**: FastConnect アタッチメントは、`10.20.0.0/16` (および `10.10.0.0/16`) を本番スポークアタッチメントに直接送るのではなく、**ハブ VCN アタッチメント** へ転送する DRG ルートテーブルを使用します。
2. **ハブ VCN イングレスルートテーブル**: ハブ VCN の DRG アタッチメントに関連付けられた VCN ルートテーブルには、`10.20.0.0/16` を NVA のイングレス VNIC の **プライベート IP** (`10.10.1.50`) へ送信するルールが含まれます。(NVA の VNIC で `skipSourceDestCheck: true` を設定することを忘れないでください。)
3. **NVA サブネットルートテーブル**: パケットを検査したあと、NVA はアウトバウンドサブネットルートテーブル経由でパケットを送信し、`10.20.0.0/16` を **DRG** (または LPG スポークを使用している場合は LPG) へ戻します。
4. **ハブ VCN からの DRG ルーティング**: ハブ VCN の DRG アタッチメントは別の DRG ルートテーブルを使用し、`10.20.0.0/16` を直接 **本番スポークアタッチメント** へ転送します。

戻りトラフィック (`10.20.0.0/16` から `192.168.0.0/16` への通信) についても対称的な経路を構成します。本番スポークは `192.168.0.0/16` を DRG に送信し、本番スポークの DRG ルートテーブルは `192.168.0.0/16` をハブ VCN アタッチメントに送信し、ハブ VCN イングレスルートテーブルは `192.168.0.0/16` を NVA プライベート IP に誘導し、NVA はそれを DRG 経由で FastConnect へ送り返します。

:::warning トランジットハブでのルーティングループと非対称ドロップの防止
ハブ VCN アタッチメントが FastConnect アタッチメントとまったく同じ DRG ルートテーブルを使用している場合、`10.20.0.0/16` へ向かって NVA を出たパケットがそのままハブ VCN へループバックしてしまいます。必ずハブ VCN アタッチメントと外部/スポークアタッチメントには **別々の DRG ルートテーブル** を割り当て、ステートフルファイアウォール検査が戻りパケットをドロップしないように往路と復路のトラフィックが同じ NVA インスタンス (または同期された HA ペア) を通過するようにしてください。
:::

## オンプレミスバックアップ向けの Service Gateway トランジットルーティング

もう 1 つの代表的な試験シナリオでは、**ハブ VCN 内のトランジットルーティング** を使用して、オンプレミスサーバーが **Service Gateway** 経由でプライベートに OCI Object Storage に到達できるようにします。

- オンプレミスは、OCI Object Storage のリージョナルパブリック CIDR を FastConnect または VPN 経由で DRG にルーティングします。
- ハブ VCN の DRG アタッチメントには、Object Storage サービス CIDR ラベルを **Service Gateway** へルーティングするイングレスルートテーブルを設定します。
- ハブ VCN の **Service Gateway** には、オンプレミス CIDR (`192.168.0.0/16`) を **DRG** へ送り返す VCN ルートテーブルを関連付けます。
- 直接 SGW トランジットを行うだけであれば NVA は不要ですが、検査が必要な場合は間に NVA を挿入できます。

:::predict DRG に `Prod-VCN` (`10.20.0.0/16`) と `Dev-VCN` (`10.30.0.0/16`) の 2 つの VCN アタッチメントがあります。どちらも、`FastConnect-VC` アタッチメントのみに一致するインポートルート配布を持つカスタム DRG ルートテーブルを使用しています。`Prod-VCN` は `Dev-VCN` に到達できますか。
いいえ、到達できません。インポートルート配布が VCN アタッチメントを除外しているため、`Prod-VCN` の DRG ルートテーブルも `Dev-VCN` の DRG ルートテーブルも相手の VCN の CIDR を学習しません。どちらも FastConnect 経由でオンプレミスネットワークには到達できますが、相互には完全に分離されたままになります。
:::

## CLI による DRG v2 ルートテーブルおよび配布の構成

`oci network drg-route-table` および `oci network drg-attachment` を使用して、カスタム DRG ルートテーブル、インポート配布、および VCN アタッチメントの関連付けを確認および構築します。

```bash
# 1. スポーク分離用のカスタム DRG ルート配布を作成
oci network drg-route-distribution create \
  --drg-id ocid1.drg.oc1.fra.exampledrg \
  --distribution-type IMPORT \
  --display-name spokes-to-hub-only

# 2. ハブ VCN アタッチメントのみに一致するステートメントを追加
oci network drg-route-distribution-statement add \
  --drg-route-distribution-id ocid1.drgroutedistribution.oc1.fra.exampledist \
  --action ACCEPT \
  --priority 10 \
  --match-criteria '[{"matchType":"DRG_ATTACHMENT_ID","attachmentType":"VCN","drgAttachmentId":"ocid1.drgattachment.oc1.fra.examplehub"}]'

# 3. そのインポート配布にリンクされた DRG ルートテーブルを作成
oci network drg-route-table create \
  --drg-id ocid1.drg.oc1.fra.exampledrg \
  --import-drg-route-distribution-id ocid1.drgroutedistribution.oc1.fra.exampledist \
  --display-name spoke-drg-rt

# 4. スポーク VCN アタッチメントをカスタム DRG ルートテーブルに関連付け
oci network drg-attachment update \
  --drg-attachment-id ocid1.drgattachment.oc1.fra.exampleprodspoke \
  --drg-route-table-id ocid1.drgroutetbl.oc1.fra.exampledrgrt
```

`oci network drg-attachment update` では、着信する DRG トラフィックをファイアウォールのプライベート IP または Service Gateway へ誘導する際に、`--route-table-id` (ハブ VCN 内の **VCN イングレスルートテーブル**) もバインドできる点に注目してください。

:::exam-lens 1Z0-1072-26 における DRG v2 トランジットルーティングの出題ポイント
**DRG ルートテーブル** (DRG アタッチメントにアタッチされ、**インポートルート配布** によって設定される) と、**VCN イングレスルートテーブル** (ハブ VCN の DRG アタッチメントまたは Service Gateway にアタッチされる VCN ルートテーブル) を明確に区別してください。カスタムインポート配布を使用してスポークを分離する方法、ループを回避するために別々の DRG ルートテーブルを使用して `skipSourceDestCheck: true` を設定した NVA プライベート IP 経由でトラフィックをルーティングする方法、およびハブ VCN の Service Gateway トランジットルーティング経由でオンプレミスサーバーに Object Storage へのプライベートアクセスを提供する方法を押さえておきましょう。
:::
