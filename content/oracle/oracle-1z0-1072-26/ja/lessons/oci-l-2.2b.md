---
id: oci-l-2.2b
exam: oracle-1z0-1072-26
lang: ja
title: "Site-to-Site VPN と FastConnect によるハイブリッド接続"
summary: "冗長構成の Site-to-Site VPN IPSec トンネル、または専用の FastConnect プライベートピアリングおよびパブリックピアリング仮想回線を使用して、オンプレミスのデータセンターを OCI に接続します。"
---
:::brief パブリックインターネットに晒さないハイブリッドデータセンターのカットオーバー
ある製造企業が、工場の MES データベースをオンプレミス (`172.24.0.0/16`) に残したまま、ERP アプリケーションサーバーを OCI へ移行する必要があります。セキュリティコンプライアンス上、本番トラフィックについてはパブリックインターネットを一切経由せずに予測可能な低遅延帯域幅を確保することと、プライマリの光ファイバー回線に障害が発生した場合に備えてインターネット経由の暗号化バックアップ経路を用意することが求められています。共有の Dynamic Routing Gateway 上で OCI FastConnect と Site-to-Site VPN を組み合わせることで、可用性とセキュリティの両方の目標を満たすことができます。
:::

## Site-to-Site VPN アーキテクチャと冗長トンネル

**OCI Site-to-Site VPN** は、オンプレミスのルーターまたはファイアウォールと OCI の **Dynamic Routing Gateway (DRG)** との間に、パブリックインターネット経由の暗号化された IPSec トンネルを確立します。すべての IPSec 接続は、OCI 内の 3 つの主要オブジェクトで構成されます。

1. **DRG**: VCN (または複数の VCN) にアタッチされるクラウド側の仮想ルーターです。
2. **Customer-Premises Equipment (CPE)**: オンプレミス VPN デバイスのパブリック IP アドレスや、オプションのデバイスベンダー/シェイプメタデータを保持する OCI 論理オブジェクトです。
3. **IPSec Connection**: CPE と DRG を結び付け、別々のフォルトドメインまたはアベイラビリティドメインに配置された異なる Oracle VPN ヘッドエンドで終端する **2 本の冗長 IPSec トンネル** を自動的にプロビジョニングします。

各トンネルに対して、共有シークレット (事前共有鍵)、IKE バージョン (`IKEv1` または `IKEv2`)、およびルーティングモードを構成します。

- **BGP 動的ルーティング**: プライベート ASN (構成に応じて `16500` または Oracle のデフォルト `31898` をオンプレミス ASN と組み合わせる) とトンネル内部の `/30` または `/31` BGP ピアリング IP を使用して、VCN とオンプレミスの CIDR プレフィックスを BGP 経由で自動的に交換します。BGP はトンネル障害を迅速に検知し、自動的にフェイルオーバーします。
- **静的ルーティング**: CPE 上で BGP を実行せず、IPSec 接続にオンプレミスの CIDR プレフィックスを手動で指定します。
- **ポリシーベースとルートベース**: OCI では、従来のポリシーベース (複数のフェーズ 2 セキュリティアソシエーションを使用) ではなく、ルートベース VPN (`0.0.0.0/0` の暗号化ドメインを BGP または静的ルートと組み合わせる構成) を推奨しています。

CPE がオンプレミスの NAT デバイスの背後に配置されている場合は、IKE (UDP ポート 500) および ESP (IP プロトコル 50) と併せて NAT Traversal (**NAT-T**、UDP ポート 4500) を有効にしてください。

## FastConnect による専用プライベート接続

**OCI FastConnect** は、パブリックインターネットを経由せず、オンプレミスネットワークと OCI の間に専用のプライベートかつ高帯域幅、低遅延のネットワーク接続を提供します。FastConnect は、VCN 接続の場合は **DRG** で終端し、Oracle パブリックサービスネットワークエッジに直接終端することもできます。

| 項目 | Site-to-Site VPN | FastConnect |
|---|---|---|
| 転送経路 | パブリックインターネット (IPSec により暗号化) | 専用プライベート物理回線 (デフォルトでは非暗号化。オプションで MACsec または FastConnect 上の VPN を利用可能) |
| 一般的な帯域幅 | トンネルあたり最大数百 Mbps | 大容量の専用ポート速度 (例: 1 Gbps、10 Gbps、100 Gbps、400 Gbps) |
| 遅延の安定性 | インターネットのルーティングジッターの影響を受ける | SLA オプション付きの予測可能な低遅延 |
| プロビジョニング速度 | コンソール/CLI から数分 | パートナーや通信事業者のクロスコネクトに応じて数日から数週間 |
| ルーティングプロトコル | BGP または静的ルーティング | BGP が必須 |
| ピアリングタイプ | DRG 経由のプライベート VCN トラフィック | **プライベートピアリング** (DRG 経由で VCN へ) および **パブリックピアリング** (OCI パブリックサービスへ) |

### FastConnect の接続モデル

Oracle は、OCI FastConnect ロケーションに到達するための 3 つの物理モデルをサポートしています。

1. **Oracle FastConnect パートナー**: OCI への回線をすでに持つ Oracle パートナーのネットワークプロバイダーまたはクラウドエクスチェンジ (Megaport や Equinix など) を経由して接続します。
2. **サードパーティネットワークキャリア**: OCI FastConnect 施設まで延伸する専用回線を通信事業者から調達します。
3. **Oracle とのコロケーション**: 自社機器が OCI FastConnect ロケーションと同じコロケーション施設内にある場合、Oracle のケージへの直接的な物理クロスコネクト (Letter of Authorization) を発注します。

### プライベートピアリング仮想回線とパブリックピアリング仮想回線

物理接続またはパートナー回線の準備が整ったら、その上に 1 つ以上の **仮想回線 (Virtual Circuit)** をプロビジョニングします。

- **プライベートピアリング仮想回線 (Private Peering Virtual Circuit)**: **DRG** に接続し、オンプレミスのサーバーが BGP を使用して VCN 内のプライベート IPv4/IPv6 アドレスへ到達できるようにします。プライベートの `/30` または `/31` BGP ピアリングアドレスとオンプレミス BGP ASN を設定します。
- **パブリックピアリング仮想回線 (Public Peering Virtual Circuit)**: パブリックインターネットではなく専用の FastConnect ファイバー経由で、オンプレミスネットワークを **パブリック OCI サービス** (Object Storage、Autonomous AI Database パブリックエンドポイント、OCI API など) に接続します。パブリックピアリングは DRG や VCN にアタッチ **されません**。代わりに、自社所有のパブリック IPv4 プレフィックスを BGP で広報し、Oracle が所有権を検証したうえで OCI パブリックサービスのプレフィックスを折り返し広報します。

:::warning FastConnect はプライベートだが、デフォルトでは暗号化されない
FastConnect はパブリックインターネットではなく専用プライベート回線を通過するため、トラフィックはパブリックルーティングから隔離されますが、自動的に IPSec 暗号化されるわけではありません。コンプライアンス上ワイヤ暗号化が必須の場合は、対応する物理ポートで MACsec を有効にするか、FastConnect パブリックピアリング仮想回線上 (またはプライベートピアリング内部) で IPSec Site-to-Site VPN を実行してください。
:::

## FastConnect の MTU、BGP チューニング、および運用検証

本番トラフィックを FastConnect または Site-to-Site VPN に切り替える前に、レイヤー 3 のパス特性と BGP 広報動作を検証します。

- **MTU と MSS クランピング**: FastConnect は標準の 1500 バイト MTU をサポートします (エンドツーエンドのインフラが対応している場合、サポートされるプライベートピアリング構成では 9000 バイトのジャンボフレームも利用できます)。Site-to-Site VPN の IPSec カプセル化はヘッダーオーバーヘッドを追加するため、ICMP Type 3 Code 4 (Fragmentation Needed) を許可したままにし、大きなパケットのブラックホール化を防ぐために CPE 上で TCP MSS クランピング (暗号化暗号スイートのオーバーヘッドに応じて通常約 1387 バイト以下) を設定してください。
- **BGP ASN とプレフィックス制限**: 商用リージョンにおける OCI のデフォルト DRG BGP ASN は `31898` です。クラウドのすべてのインターネットエグレスをオンプレミスファイアウォール経由に強制する意図がない限り、オンプレミスルーターが誤って `0.0.0.0/0` を広報しないように確認し、VCN サブネットルートテーブルがオンプレミス CIDR を DRG にルーティングしていることを確認します。
- **トンネルの検証**: トンネル 1 のみがアクティブトラフィックを運んでいる場合でも、メンテナンスウィンドウを閉じる前に、OCI コンソールまたは CLI で両方の IPSec トンネルが `UP`、BGP が `ESTABLISHED` と報告されていることを確認してください。オンプレミスファイアウォールが非対称パスチェックを行う場合は、戻りトラフィックが期待どおりのトンネルを通るように同一のルート優先度またはアクティブ/パッシブ BGP メトリック (AS パスプリペンド) を設定します。

## 冗長ハイブリッドフェイルオーバーの設計

単一の FastConnect 回線または単一の VPN トンネルは単一障害点になります。本番ワークロードでは、Oracle の冗長性ガイドラインに従ってください。

- **デュアル FastConnect 回線**: 利用可能な場合は、**異なる FastConnect ロケーション**、または別個の物理ルーター/パートナーで 2 本の仮想回線を終端し、BGP ローカルプリファレンスまたは AS パスプリペンドを使用してアクティブ/アクティブまたはアクティブ/パッシブのトラフィック制御を行います。
- **FastConnect と Site-to-Site VPN のバックアップ構成**: FastConnect プライベートピアリングと Site-to-Site VPN IPSec 接続の両方を **同じ DRG** にアタッチします。FastConnect 上の BGP と Site-to-Site VPN 上の BGP の両方が同じオンプレミス CIDR を広報するため、正常時は FastConnect が自然に優先され (またはより短い AS パス/高い優先度により)、FastConnect リンクが切断された場合には暗号化された IPSec トンネルへ自動的にフェイルオーバーします。

:::predict ある企業は、パブリックインターネットを経由せず、専用の 10 Gbps FastConnect リンク経由で毎日 20 TB のオンプレミスデータベースアーカイブを OCI Object Storage へバックアップする必要があります。VCN を経由せずにこの要件に最も適している仮想回線タイプはどれですか。
**パブリックピアリング仮想回線 (Public Peering Virtual Circuit)** です。パブリックピアリングは、VCN や DRG を通過することなく、FastConnect 経由で Object Storage などの Oracle パブリックサービスへ直接プライベート接続を提供します。(別の方法として、DRG とハブ VCN の Service Gateway を経由するプライベートピアリングでも、プライベート IP を使用して Object Storage に到達できます。)
:::

## OCI CLI による CPE と IPSec VPN のプロビジョニング

CPE のパブリック IP を登録し、DRG 上に 2 本のトンネルを持つ IPSec 接続を作成して、トンネルのステータスを一覧表示することで、ハイブリッド環境へのオンボーディングを自動化できます。

```bash
# 1. Customer-Premises Equipment (CPE) オブジェクトを作成
oci network cpe create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --ip-address 203.0.113.50 \
  --display-name hq-firewall-cpe

# 2. CPE と DRG をリンクする IPSec 接続を作成
oci network ip-sec-connection create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --cpe-id ocid1.cpe.oc1.iad.examplecpe \
  --drg-id ocid1.drg.oc1.iad.exampledrg \
  --static-routes '["172.24.0.0/16"]' \
  --display-name hq-to-ashburn-vpn

# 3. 自動作成された両方の IPSec トンネル (VPN ヘッドエンド IP とステータス) を確認
oci network ip-sec-tunnel list \
  --ipsc-id ocid1.ipsecconnection.oc1.iad.exampleipsc \
  --output table

# 4. コンパートメント内の FastConnect 仮想回線を一覧表示
oci network virtual-circuit list \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --output table
```

IPSec 接続を作成したあと、`oci network ip-sec-tunnel list` および `oci network ip-sec-psk get` を使用して、2 つの Oracle VPN ヘッドエンドのパブリック IP アドレスと事前共有鍵を取得します。オンプレミスファイアウォールで両方のトンネルを構成し、一方の Oracle ヘッドエンドがメンテナンスに入った場合でも自動的にフェイルオーバーが行われるようにしてください。

:::exam-lens 1Z0-1072-26 におけるハイブリッド接続の出題ポイント
**Site-to-Site VPN** は **CPE** と **DRG** の間にインターネット経由で **2 本の冗長 IPSec トンネル** を作成し、BGP または静的ルートをサポートすることを押さえてください。**FastConnect プライベートピアリング** (DRG 経由の VCN プライベート IP) と **パブリックピアリング** (検証済みパブリックプレフィックスを使用し FastConnect 経由で Object Storage などの OCI パブリックサービスへ接続) を対比させ、3 つの FastConnect モデル (パートナー、キャリア、コロケーション) と、回復性の高いフェイルオーバーのために同じ DRG 上で **FastConnect と Site-to-Site VPN** を組み合わせる構成を理解しておきましょう。
:::
