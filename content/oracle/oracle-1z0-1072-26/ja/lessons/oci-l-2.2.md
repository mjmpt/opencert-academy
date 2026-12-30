---
id: oci-l-2.2
exam: oracle-1z0-1072-26
lang: ja
title: "ローカル VCN ピアリングおよびリモート VCN ピアリング"
summary: "Local Peering Gateway または DRG を使用して同一リージョン内の VCN を接続し、Oracle のプライベートバックボーン経由で Remote Peering Connection を使用して OCI リージョン間で VCN をピアリングします。"
---
:::brief マルチリージョン共有サービスピアリング
ある小売組織は、`us-ashburn-1` で注文処理 VCN (`10.10.0.0/16`) と在庫管理 VCN (`10.20.0.0/16`) を運用し、さらに `us-phoenix-1` でディザスタリカバリ VCN (`10.30.0.0/16`) を運用しています。エンジニアは当初、Ashburn の VCN 同士を Local Peering Gateway で接続し、単一のピアリングリンク経由で Phoenix VCN から Ashburn の両方の VCN へ到達できると想定していました。しかし、LPG ピアリングは厳密に非推移的 (non-transitive) であるため、トラフィックは最初の VCN で停止してしまいます。LPG と DRG ピアリングを適切に使い分けることで、同一リージョン内およびリージョン間のルーティングを両方解決できます。
:::

## ローカル VCN ピアリング: 同一リージョンにおける LPG と DRG の比較

**ローカル VCN ピアリング (Local VCN peering)** は、パブリックインターネットを経由したりパブリック IP アドレスを必要としたりすることなく、Oracle のプライベートネットワーク経由で同じ OCI リージョン内の 2 つの VCN を接続します。OCI では、同一リージョン内の VCN 接続に対して 2 つの異なるアーキテクチャがサポートされています。

1. **Local Peering Gateway (LPG)**: 各 VCN に配置される専用の 1 対 1 ピアリングゲートウェイです。
2. **Dynamic Routing Gateway (DRG v2)**: 同一リージョン内の複数の VCN をアタッチする一元化された仮想ルーターです。

| 項目 | Local Peering Gateway (LPG) | Dynamic Routing Gateway (DRG v2) |
|---|---|---|
| スコープ | 同一リージョンのみ | 同一リージョン (複数 VCN) およびリージョン間 (RPC 経由) |
| トポロジモデル | ポイントツーポイント (ピア関係ごとに 1 つの LPG) | ハブアンドスポーク (1 つの DRG に多数の VCN をアタッチ) |
| 推移性 (Transitivity) | ピアリングされた VCN 間は **非推移的 (Non-transitive)** | DRG ルートテーブルを介してアタッチされた VCN 間で **推移的 (Transitive)** |
| CIDR 要件 | 重複しない CIDR が必須 | 一般的なルーティングには重複しない CIDR が必須 |
| 主な適用例 | 単一リージョン内のシンプルな 2 VCN 直接接続 | 3 つ以上の VCN、共有サービスハブ、またはハイブリッドアクセス |

LPG を使用する場合、各ピアリング接続は **VCN A の 1 つの LPG** と **VCN B の 1 つの LPG** をリンクします。VCN A が LPG 経由で VCN B とピアリングし、VCN B が別の LPG 経由で VCN C とピアリングしている場合でも、**VCN A は VCN B を経由して VCN C に到達できません**。LPG のみを使用して `N` 個の VCN 間でフルメッシュを構築するには、`N*(N-1)/2` 組の個別の LPG ペアが必要になります。同一リージョン内で 3 つ以上の VCN を接続する場合、Oracle は多数の LPG を管理する代わりに、すべての VCN を単一の **DRG** にアタッチすることを推奨しています。

## OCI リージョン間でのリモート VCN ピアリング

**リモート VCN ピアリング (Remote VCN peering)** は、**異なる OCI リージョン** (たとえば `us-ashburn-1` と `us-phoenix-1`、または `eu-frankfurt-1` と `uk-london-1`) に配置された 2 つの VCN を接続し、インスタンスが Oracle のグローバルプライベートバックボーン経由でプライベート IP アドレスを使用して通信できるようにします。リージョンをまたいで LPG を使用することはできません。

リモート VCN ピアリングを確立するには、次の手順を実行します。

1. 各リージョンで、ピアリング対象の VCN に **DRG** がアタッチされていることを確認します (最新の DRG v2 では、レガシー DRG を別途作成することなくリモートピアリングを直接サポートしています)。
2. リージョン 1 の DRG に **Remote Peering Connection (RPC)** を作成し、リージョン 2 の DRG に 2 つ目の RPC を作成します。
3. ピア RPC の OCID とリージョン名を指定して、片側から 2 つの RPC を接続します (テナンシ間ピアリングでは、両方のテナンシで対応する IAM ポリシーも必要です)。
4. 両方の VCN の **VCN サブネットルートテーブル** を更新して、ピア VCN の CIDR ブロック宛てのトラフィックをローカル **DRG** へ向けるとともに、DRG ルートテーブルが RPC および VCN アタッチメントからルートをインポートすることを確認します。
5. 両方の VCN の **Security List または NSG ルール** に、ピア VCN の CIDR からの必要なポートを許可するルールを追加します (NSG 間参照はピアリング境界を越えられないため、代わりにリモート VCN またはサブネットの CIDR ブロックを使用します)。

:::warning VCN CIDR ブロックが重複するとピアリングは失敗または破損する
LPG または RPC を接続する前に、両方の VCN の CIDR ブロックが重複していないことを確認してください。`/16` の VCN 内にある `/24` サブネットが 1 つでも別の VCN と重複している場合、OCI はピアリング接続を拒否または破損させます。
:::

## テナンシ間ピアリングと IAM 要件

ローカルピアリング (LPG) とリモートピアリング (RPC) はどちらも、同一テナンシ内だけでなく **異なる OCI テナンシ間** でも機能します。2 つの別々のテナンシが所有する VCN をピアリングする場合、一方のテナンシが **リクエスタ (requestor)** となり、もう一方のテナンシが **アクセプタ (acceptor)** となります。

- **アクセプタテナンシ**: `Define tenancy`、`Endorse group`、および `Admit` ステートメントを使用した IAM ポリシーを作成します。具体的には、アクセプタはリクエスタグループがアクセプタの LPG または RPC にアソシエイトおよび接続することを許可します (`Admit group <requestor_group> of tenancy <requestor> to associate local-peering-gateways in compartment <comp>` または `remote-peering-connections`)。
- **リクエスタテナンシ**: `connect` 操作を実行する前に、`Define tenancy <acceptor>` および `Endorse group <requestor_group> to associate local-peering-gateways in tenancy <acceptor>` (または `remote-peering-connections`) を記述します。

両方のテナンシで対応する `Endorse` および `Admit` IAM ポリシーが設定されていない場合、CIDR ブロックとルートテーブルが正しく構成されていても、ピアリングハンドシェイクは認可エラーを返します。

## ピアリング後のルーティングおよびセキュリティチェックリスト

LPG または RPC を作成して接続しても、確立されるのはレイヤー 2/3 のリンクのみです。ルーティングとセキュリティ制御が双方向で許可されるまで、トラフィックは一切流れません。

1. **VCN サブネットルートテーブル (両方の VCN)**: VCN A のサブネットルートテーブルに、ピア CIDR (`10.20.0.0/16` または `10.30.0.0/16`) をターゲットとし、ゲートウェイとして **LPG** (ローカルピアリングの場合) または **DRG** (リモートピアリングまたは DRG ベースのローカルピアリングの場合) を指定したルートルールを追加し、VCN B にも対称となる戻りルートを追加します。
2. **DRG ルートテーブル (DRG または RPC ピアリングの場合)**: 各 VCN および RPC にアタッチされた DRG ルートテーブルに、ピアアタッチメントをカバーするインポートルート配布 (import route distribution) が含まれていることを確認します。
3. **Security List および NSG (両方の VCN)**: ピア VCN またはサブネットの CIDR ブロックに一致するイングレスルールとエグレスルールを追加します。NSG 間参照は同一 VCN 内部でのみ機能するため、ピアリングされた VCN 間ではリモート CIDR ブロックを指定する必要があります。
4. **CIDR 重複の監査**: いずれの VCN にも、ピア VCN や接続されたオンプレミスネットワークと重複するセカンダリ CIDR ブロックが存在しないことを確認します。

| ピアリング後の障害症状 | 最も可能性の高い原因 | 対処方法 |
|---|---|---|
| ピアリングの `connect` が権限エラーで失敗する | テナンシ間の `Endorse` / `Admit` IAM ポリシーが不足している | リクエスタとアクセプタの両方のルートコンパートメントに、対となるテナンシポリシーを追加する |
| ピアリングの `connect` が CIDR 競合で拒否される | プライマリまたはセカンダリの VCN CIDR ブロックが重複している | ピアリング前に一方の VCN に重複しない CIDR を再割り当てする |
| 状態は `PEERED` だがトラフィックがタイムアウトする | 対向側の VCN ルートルールまたはピア CIDR のセキュリティルールが不足している | 宛先サブネットルートテーブルに戻りルートを追加し、NSG/Security List に CIDR 許可ルールを追加する |
| ハブ VCN には到達するが 3 つ目の VCN に到達できない | 2 つの LPG をまたぐ推移的ルーティングを想定している | すべての VCN を 1 つの DRG v2 にアタッチするか、明示的なハブ VCN トランジットルーティングを構成する |

:::predict `us-ashburn-1` で VCN A (`10.10.0.0/16`) が LPG 経由で VCN B (`10.20.0.0/16`) とピアリングされており、VCN B は `us-phoenix-1` の VCN C (`10.30.0.0/16`) への Remote Peering Connection を持つ DRG にアタッチされています。トランジットルーティング構成なしで、VCN A は VCN B を経由して VCN C に到達できますか。
いいえ、到達できません。LPG 接続はデフォルトで非推移的であり、VCN A の LPG は VCN B の DRG を通じてトラフィックを自動的に転送しません。VCN A を Ashburn の DRG に直接アタッチするか、VCN B 上で明示的なハブ VCN トランジットルーティングを構成する必要があります。
:::

## OCI CLI を使用したローカルおよびリモートピアリングの構成

以下のコマンドは、同一リージョン内に 2 つの Local Peering Gateway を作成して接続し、その後リージョン間に Remote Peering Connection を作成して接続する手順を示しています。

```bash
# ローカルピアリング: VCN A と VCN B に LPG を作成 (同一リージョン)
oci network local-peering-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.examplevcna \
  --display-name lpg-to-vcn-b

oci network local-peering-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.examplevcnb \
  --display-name lpg-to-vcn-a

# LPG A と LPG B を接続
oci network local-peering-gateway connect \
  --local-peering-gateway-id ocid1.localpeeringgateway.oc1.iad.examplelpga \
  --peer-id ocid1.localpeeringgateway.oc1.iad.examplelpgb

# リモートピアリング: Ashburn DRG に RPC を作成して Phoenix RPC に接続
oci network remote-peering-connection create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --drg-id ocid1.drg.oc1.iad.exampledrgiad \
  --display-name rpc-to-phoenix

oci network remote-peering-connection connect \
  --remote-peering-connection-id ocid1.remotepeeringconnection.oc1.iad.examplerpciad \
  --peer-id ocid1.remotepeeringconnection.oc1.phx.examplerpcphx \
  --peer-region-name us-phoenix-1
```

LPG または RPC のステータスが `PEERED` になったら、各サブネットの VCN ルートテーブルに対称となる CIDR ルートを追加し、セキュリティルールを更新します。往路と復路のルートおよび Security List を検証するため、必ず双方向から接続テスト (`ping` または TCP ポートプローブ) を実行してください。

:::exam-lens 1Z0-1072-26 における VCN ピアリングの出題ポイント
**LPG** は同一リージョン内の **1 対 1 の非推移的** ローカルピアリングを扱い、**DRG** は **複数 VCN 間の推移的** ローカルピアリングおよび **リージョン間の RPC** を扱うこと、さらにピアリングするすべての VCN で **重複しない CIDR** が必須であることを押さえてください。また、ピアリング越しのセキュリティルールではピア VCN の NSG ではなく CIDR ブロックを参照する必要があること、およびテナンシ間ピアリングでは対となる `Endorse` と `Admit` の IAM ポリシーが必要になることも覚えておいてください。
:::
