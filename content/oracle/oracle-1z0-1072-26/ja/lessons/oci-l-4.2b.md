---
id: oci-l-4.2b
exam: oracle-1z0-1072-26
lang: ja
title: "OCI ネットワークソース: パブリック IP CIDR、VCN ソースリスト、および IP ベースポリシー"
summary: "OCI ネットワークソースがパブリック IPv4 CIDR と VCN プライベート IP 範囲を組み合わせて、request.networkSource.name により IAM ポリシー権限やサインオンアクセスを制限する仕組みを解説します。"
---

:::brief API キー漏洩防止チケット
ある開発者が、API 署名キーを含む OCI CLI 設定ファイルを誤って外部ベンダーのチケットへ添付してしまいました。セキュリティチームは直ちにキーをローテーションしましたが、CISO は今後万が一本番管理者の認証情報が盗まれた場合でも、本番コンパートメントに対する OCI API 呼び出しが企業の VPN 出口 IP または共有運用 VCN 内のプライベート管理サブネットから発信された場合のみ成功するよう、予防的統制を導入したいと考えています。
:::

## OCI ネットワークソースの役割

OCI の **ネットワークソース (network source)** とは、リクエストの発信元として許可する IP アドレスのリストを定義するグローバルな IAM リソース (ホームリージョンで作成) です。1 つのネットワークソースには 2 種類のエントリを含めることができます。

1. **パブリック IP アドレスまたは CIDR ブロック**: 企業拠点、VPN ゲートウェイ、NAT ゲートウェイ、またはパブリックインターネット上の踏み台ホストの IPv4 アドレスまたは範囲 (例: `198.51.100.16/28`)。
2. **Virtual Cloud Network (VCN) ソース**: 特定の OCI VCN OCID と、その VCN 内の 1 つ以上のプライベート IPv4 アドレスまたはプライベート CIDR ブロックの組み合わせ (例: VCN `ocid1.vcn.oc1.iad.aaaa...` と CIDR `10.20.4.0/24`)。

動的グループの作成と同様に、**ネットワークソースを作成するだけでは何もブロックや制限されません**。ネットワークソースは、IAM ポリシーの `where` 条件 (`request.networkSource.name` を使用) の中で参照されるか、アイデンティティドメインのサインオンポリシーにアタッチされたときに初めて有効になります。

## パブリック IP CIDR と VCN プライベート IP エントリの違い

OCI が API リクエストの発信元 IP をどのように認識するかを理解すると、ネットワークソース設定で最も多い通信障害を防げます。プライベートサブネット内のコンピュートインスタンスがオブジェクトストレージ、IAM、Vault などの OCI サービスを呼び出す際、見かけ上の発信元 IP は VCN のルーティング経路によって決まります。

| OCI API へのトラフィック経路 | OCI IAM が発信元として評価する値 | 必要なネットワークソースエントリ |
|---|---|---|
| 企業 VPN 経由の社内ワークステーション | VPN のパブリック出口 IPv4 アドレスまたは CIDR | パブリック IP CIDR (`198.51.100.16/28`) |
| **NAT ゲートウェイ** 経由のプライベートサブネット VM | NAT ゲートウェイの予約済みパブリック IP | パブリック IP `/32` (`203.0.113.45/32`) |
| **サービスゲートウェイ** 経由のプライベートサブネット VM | 送信元 VCN OCID と VM のプライベート IP | VCN OCID + プライベートサブネット CIDR (`10.20.4.0/24`) |
| エフェメラルまたは予約済みパブリック IP を持つパブリックサブネット VM | インスタンスのパブリック IPv4 アドレス | パブリック IP `/32` (代わりにサービスゲートウェイ + VCN ソースの利用を推奨) |

**サービスゲートウェイ (Service Gateway)** の行に特に注意してください。サービスゲートウェイ経由でルーティングされたトラフィックは Oracle の内部ネットワークファブリック上にとどまり、パブリック IP アドレスを一切経由しません。ネットワークソースに NAT ゲートウェイのパブリック IP だけを追加した状態でオブジェクトストレージの呼び出しをサービスゲートウェイ経由でルーティングすると、その VM からのすべてのリクエストは、VCN OCID とプライベートサブネット CIDR をネットワークソースに追加するまで認可に失敗します。

:::predict 確認する前に予測してみましょう: プライベートサブネット `10.20.4.0/24` 内のアプリケーション VM がサービスゲートウェイ経由で OCI Vault からシークレットを読み取っています。企業オフィスのパブリック CIDR `198.51.100.0/24` のみを含むネットワークソース `OpsPerimeter` を作成し、`Allow dynamic-group app-dg to read secret-family in compartment Prod where request.networkSource.name='OpsPerimeter'` をアタッチした場合、VM がシークレットを取得しようとするとどうなりますか。
リクエストは拒否されます。サービスゲートウェイを通過するトラフィックは、企業のパブリック CIDR ではなく VM の VCN OCID とプライベート IP `10.20.4.x` を提示するためです。`OpsPerimeter` に VCN OCID と `10.20.4.0/24` を追加するか、ワークロード用に別の VCN ネットワークソースを作成する必要があります。
:::

## IAM ポリシー条件での IP 制限の適用

IAM ポリシーをネットワークソースに紐づけるには、`Allow` ステートメントの `where` 句に `request.networkSource.name` を追加します。単一のネットワークソースを要求することも、`in (...)` で複数のいずれかを許可することも、`all { ... }` を使ってネットワークソースチェックと他の条件を組み合わせることもできます。

```text
# CorpAndBastion ネットワークソースからのみ ProdAdmins に Prod の管理を許可
Allow group ProdAdmins to manage all-resources in compartment Prod where request.networkSource.name = 'CorpAndBastion'

# オブジェクトストレージ操作に対して CorpAndBastion または BackupVCN のいずれかを許可
Allow group StorageOps to manage object-family in compartment Backups where request.networkSource.name in ('CorpAndBastion', 'BackupVCN')

# ネットワークソースと対象リージョンの両方の条件を要求
Allow group DbAdmins to manage autonomous-database-family in compartment Finance where all {request.networkSource.name = 'CorpAndBastion', request.region = 'us-ashburn-1'}
```

OCI IAM はポリシーを **加算的 (additive)** に評価し、`Deny` ステートメントを持たないため、ネットワークソース条件が制限するのはそれが記述された `Allow` ステートメントのみです。あるユーザーが `ProdAdmins` (`where request.networkSource.name = 'CorpAndBastion'` で制限) とデフォルトの `Administrators` グループ (`where` 句のない `Allow group Administrators to manage all-resources in tenancy`) の両方に所属している場合、そのユーザーはインターネット上のどのパブリック IP からでも引き続き `Prod` を管理できてしまいます。

管理者に対して厳格な IP 境界を強制するには、制限のない `Allow` グループから人間の管理者を外して `where request.networkSource.name = ...` を持つグループのみに所属させるか、アイデンティティドメインの **サインオンポリシー (sign-on policy)** を構成して許可されたネットワーク境界外からのコンソール/SSO ログインをブロックする必要があります。サインオンポリシーが対話的なコンソール/IdP セッションを制御するのに対し、IAM ポリシーの `where request.networkSource.name` 条件は API 署名キーで認証されたリクエストを含むすべての OCI API、CLI、SDK、およびコンソールのアクションを制御する点に留意してください。

## OCI CLI によるネットワークソースの作成と適用

ネットワークソースは、ホームリージョンから `oci iam network-source` を使用してテナンシのルートコンパートメントで管理します。以下は、企業 VPN のパブリック CIDR と運用 VCN 内のプライベート管理サブネットを組み合わせたハイブリッドネットワークソースを定義し、条件付きポリシーをアタッチする一連の手順です。

```bash
# 1. テナンシルート (ホームリージョン) にネットワークソースを作成
oci iam network-source create \
  --compartment-id "$TENANCY_OCID" \
  --name "CorpAndBastion" \
  --description "企業 VPN 出口 IP および運用 VCN 踏み台サブネット" \
  --public-source-list '["198.51.100.16/28"]' \
  --virtual-source-list "[{\"vcnId\": \"$OPS_VCN_OCID\", \"ipRanges\": [\"10.20.4.0/24\"]}]"

# 2. 作成されたネットワークソースエントリを確認
oci iam network-source list \
  --compartment-id "$TENANCY_OCID" \
  --output table

# 3. ProdAdmins に CorpAndBastion を要求する IAM ポリシーを作成
oci iam policy create \
  --compartment-id "$TENANCY_OCID" \
  --name "ProdAdmins-IP-Restricted" \
  --description "ProdAdmins の管理操作を CorpAndBastion ネットワークソースに限定" \
  --statements '["Allow group ProdAdmins to manage all-resources in compartment Prod where request.networkSource.name='\''CorpAndBastion'\''"]'
```

テナンシ全体の管理グループにネットワークソース制限を適用する前には、VPN 障害や IP 変更によって全管理者が締め出されないよう、重要度の低いグループでポリシーをテストするか、アイデンティティドメインに文書化された緊急時回復手順 (break-glass 手順) を用意しておいてください。

:::warning アクセス障害や統制回避を招くネットワークソースの落とし穴
- **無制限のグループにユーザーを残す**: 1 つのポリシーに `where request.networkSource.name = ...` を追加しても、同じユーザーに付与された別の無制限の `Allow` ステートメント (`Administrators` など) は上書きされません。
- **VCN セキュリティリストと IAM ネットワークソースの混同**: セキュリティリストおよびネットワークセキュリティグループ (NSG) は VCN 内の VNIC を出入りする **ネットワークパケット** をフィルタリングします。IAM ネットワークソースは呼び出し元 IP または VCN ソースに基づいて **OCI コントロールプレーンおよびサービス API 呼び出し** をフィルタリングします。
- **サービスゲートウェイ用 VCN エントリの記載漏れ**: サービスゲートウェイ経由で OCI サービスへ到達するプライベートインスタンスはパブリック IP を使用しないため、`--virtual-source-list` に VCN OCID とプライベート CIDR を含める必要があります。
- **ネットワークソース名のスペルミス**: IAM ポリシー作成時はコンパートメント名が検証されますが、リクエストが意図せず拒否され続けないよう、`request.networkSource.name` 内のネットワークソース名の正確な綴りを慎重に確認してください。
:::

:::exam-lens 試験対策: ネットワークソースと条件付きポリシー (oci-4.2)
`oci-4.2` では次の試験シナリオを押さえておきましょう。(1) サブネット/VNIC のパケットトラフィックを制御する VCN セキュリティリスト/NSG ではなく、企業のパブリック IP CIDR や VCN プライベート CIDR で API/CLI/コンソールのアクセスを制限するには **IAM ネットワークソース** (`request.networkSource.name`) を使用すること。(2) プライベートサブネットから **サービスゲートウェイ** を経由するトラフィックには、ネットワークソース内に **VCN OCID + プライベート IP 範囲** が必要になること。(3) OCI ポリシーは加算評価であるため、無制限の `Allow` グループに属したままのユーザーは別グループの条件付き制限を回避できてしまうこと。
:::
