---
id: oci-l-2.1c
exam: oracle-1z0-1072-26
lang: ja
title: "VCN ルートテーブルとコアゲートウェイ"
summary: "最長プレフィックス一致を用いた VCN ルートテーブルの構成と、Internet Gateway、NAT Gateway、Service Gateway、および Dynamic Routing Gateway の使い分けを行います。"
---
:::brief プライベートアプリケーション層のアウトバウンドパッチ適用と Object Storage バックアップ
保険分析プラットフォームでは、パブリックサブネットに Web ロードバランサ、プライベートサブネットに Python バッチワーカーを配置し、OCI Object Storage をターゲットとした夜間データベースバックアップを実行しています。セキュリティポリシーにより、バッチサブネットおよびデータベースサブネットへのパブリック IP アドレスの付与は禁止され、Object Storage バックアップをパブリックインターネット経由でルーティングすることも禁止されており、さらに本社データセンターへのプライベート IP 到達性が求められています。各サブネットのルートテーブルに適切な OCI ゲートウェイを選択することで、トラフィックがポリシーで定められた正確な経路を通るようにできます。
:::

## VCN ルートテーブルによるトラフィックの評価方法

VCN 内のすべてのサブネットは、**正確に 1 つの VCN ルートテーブル** と関連付けられます (カスタムテーブルを選択しない場合は、VCN の Default Route Table を継承します)。ルートテーブルは、パケットが VCN を出て別のネットワークへ渡る際の転送先を決定します。VCN 内のローカルなサブネット間トラフィックは OCI が自動的にルーティングするため、VCN 内トラフィック用のルートルールを追加する **必要はありません**。

各ルートルールには、**宛先 CIDR ブロック** (または Service Gateway 用の Oracle Services Network サービス CIDR ラベル) と **ターゲット** (ゲートウェイ、LPG、またはプライベート IP) が含まれます。パケットが VNIC を離れて VCN 外のアドレスへ向かう際、OCI は **最長プレフィックス一致 (longest prefix match)** を使用してサブネットのルートテーブルを評価します。

- ルートテーブルに、NAT Gateway をターゲットとする `0.0.0.0/0` と、Dynamic Routing Gateway をターゲットとする `10.50.0.0/16` の両方が含まれているとします。
- `10.50.12.40` 宛てのパケットは、`/16` の方が `/0` よりも具体的であるため、`10.50.0.0/16` に一致します。
- `198.51.100.10` 宛てのパケットは `0.0.0.0/0` に一致し、NAT Gateway を経由して送信されます。

ルートルールは、サブネットから外部ターゲットへ向かうアウトバウンドトラフィック (およびトランジットルーティング用にゲートウェイへアタッチされた特別なイングレスルートテーブル) にのみ適用されます。1 つの VCN ルートテーブル内で、まったく同じ宛先 CIDR に対して競合する 2 つのルールを指定することはできません。

## 4 つのコア VCN ゲートウェイの選択

OCI は VCN エッジに 4 つの主要ゲートウェイを提供しており、それぞれが明確なトラフィック方向と信頼境界に合わせて設計されています。

| ゲートウェイ | トラフィック方向 | ターゲットサブネットタイプ | インスタンス上のパブリック IP 要否 | 主なユースケース |
|---|---|---|---|---|
| **Internet Gateway (IGW)** | 双方向 (インバウンドおよびアウトバウンド) | パブリックサブネット | 必要 (VNIC パブリック IP) | パブリック Web サーバー、踏み台ホスト、パブリックロードバランサ |
| **NAT Gateway** | アウトバウンドのみ (非要請インバウンドをブロック) | プライベートサブネット | 不要 (NAT Gateway のパブリック IP を使用) | プライベートノードからの OS パッケージ更新、外部 SaaS API の呼び出し |
| **Service Gateway (SGW)** | Oracle Services Network へのプライベート経路 | プライベートまたはパブリックサブネット | 不要 | OCI Object Storage、Autonomous AI Database、Streaming へのプライベートアクセス |
| **Dynamic Routing Gateway (DRG)** | 双方向プライベート/ハイブリッドルーティング | プライベートまたはパブリックサブネット | 不要 | Site-to-Site VPN、FastConnect、リモート VCN ピアリング、マルチ VCN トランジット |

### Internet Gateway (IGW)

**Internet Gateway** は、パブリックサブネット内でパブリック IP アドレスを保持するリソース向けに、VCN エッジをパブリックインターネットへ接続します。1 つの VCN に持てる Internet Gateway は **1 つのみ** です。パブリックサブネットのルートテーブルで `0.0.0.0/0` を IGW にルーティングします。IGW ルートが存在しても、VNIC にエフェメラルまたは予約済みパブリック IP が割り当てられ、セキュリティルールでポートが許可されていない限り、そのパブリックサブネット内のインスタンスはインターネットトラフィックを送受信できません。

### NAT Gateway

**NAT Gateway** を使用すると、**プライベートサブネット** 内のインスタンス (パブリック IP を持たない) が、インターネットからの非要請インバウンド接続を一切ブロックしつつ、ソフトウェアパッチ、コンテナイメージのプル、またはサードパーティ Webhook のためにインターネットへのアウトバウンド接続を開始できます。デフォルトでは OCI が NAT Gateway にエフェメラルパブリック IP を割り当てますが、外部パートナーが IP ホワイトリスト登録のために予測可能なエグレスアドレスを必要とする場合は、**予約済みパブリック IP** をアタッチすることもできます。また、NAT Gateway には **Block Traffic** スイッチが備わっており、管理者はインシデント発生時にルートルールを削除することなくすべてのアウトバウンドインターネットアクセスを即座に一時停止できます。

### Service Gateway (SGW)

**Service Gateway** は、トラフィックを Internet Gateway に通したりパブリックインターネットを経由させたりすることなく、VCN リソースからパブリックな Oracle Cloud Infrastructure サービスへのプライベートアクセスを提供します。ルートテーブルでは、数値の CIDR ブロックの代わりに **Service CIDR Label** を宛先として選択します。

- **`OCI <region> Object Storage`**: Object Storage トラフィックのみを Oracle のプライベートネットワークファブリック経由でルーティングします。
- **`All <region> Services In Oracle Services Network`**: Object Storage、Autonomous AI Database、Container Registry、およびその他のリージョナル Oracle Services Network エンドポイント向けのトラフィックをプライベートファブリック経由でルーティングします。

`All <region> Services In Oracle Services Network` を使用することで、インターネット経由のデータ流出を防ぎながら、プライベートインスタンスから OCI API の呼び出し、OCIR からのイメージのプル、Object Storage へのバックアップのストリーミングが可能になります。Service Gateway はゲートウェイ自体へのオプションの **ルートテーブル関連付け** もサポートしているため、オンプレミスバックアップ向けのトランジットルーティングと組み合わせることができます。

### Dynamic Routing Gateway (DRG)

**Dynamic Routing Gateway (DRG)** は、VCN を外部のプライベートネットワークに接続する仮想ルーターとして機能します。単一の VCN 内に存在する IGW、NAT Gateway、および Service Gateway とは異なり、DRG は 1 つ以上の VCN にアタッチされる独立したリージョナルリソースです。以下の接続を行う際に DRG をアタッチします。

- **Site-to-Site VPN** または **FastConnect** を介したオンプレミスネットワーク。
- **Remote Peering Connections (RPCs)** を介した他の OCI リージョン内の VCN。
- ハブアンドスポーク型トランジットルーティングのための同一リージョン内の複数 VCN。

:::warning 同じプライベートルートテーブルでの NAT Gateway と Service Gateway の併用
プライベートサブネットに `0.0.0.0/0 -> NAT Gateway` があり、Service Gateway のルートルールがない場合、Object Storage への接続は引き続き NAT Gateway を通じてパブリックインターネットへ出てしまいます。Oracle サービストラフィックがプライベート OCI バックボーン上にとどまるよう、必ず `All <region> Services In Oracle Services Network -> Service Gateway` の明示的なルートルールを追加してください。
:::

:::predict プライベートサブネットに `0.0.0.0/0 -> IGW` というルートルールがあります。そのプライベートサブネット内のインスタンスはインターネットに到達できますか。
いいえ。プライベートサブネット内のインスタンスはパブリック IP アドレスを受け取ることができず、Internet Gateway は通信する各 VNIC がパブリック IP を持つことを要求します。プライベートサブネットからのアウトバウンドインターネットアクセスには NAT Gateway が必要です。
:::

## インタラクティブラボ: ゲートウェイ選択デシジョンツリー

保険分析プラットフォームのゲートウェイ選択の判断を順に進め、各トラフィックフローにどの OCI ゲートウェイが適合するかを確認してください。

```oca-lab
{
  "id": "oci-l-2-1c-gateway-decision",
  "type": "branch",
  "title": "各ワークロードに適した OCI VCN ゲートウェイの選択",
  "prompt": "セキュリティ境界を損なうことなく、分析 VCN 内の各トラフィック要件を適切な OCI ゲートウェイへルーティングしてください。",
  "trademark": "Oracle Cloud Infrastructure のドキュメントに基づくローカル演習例です。Oracle および Oracle Cloud Infrastructure は、Oracle およびその関連会社の商標または登録商標です。OpenCert Academy は Oracle と提携しておらず、Oracle による承認も受けていません。",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "チケット 1: プライベートサブネット内の夜間データベースバックアップで、パブリックインターネットを経由せずに 500 GB のスナップショットを OCI Object Storage へアップロードする必要があります。プライベートルートテーブルはどのゲートウェイをターゲットにすべきですか。",
      "choices": [
        {
          "label": "All <region> Services In Oracle Services Network (または OCI <region> Object Storage) をターゲットとする Service Gateway",
          "next": "step2",
          "verdict": "best",
          "outcome": "プライベート Oracle バックボーン経路を選択しました",
          "explain": "Service Gateway を使用すると、パブリック IP やインターネットルーティングを必要とせず、Object Storage トラフィックを Oracle のプライベートネットワークファブリック内に留めることができます。"
        },
        {
          "label": "0.0.0.0/0 をターゲットとする NAT Gateway",
          "verdict": "avoid",
          "outcome": "パブリックインターネット経由で出力されます",
          "explain": "NAT Gateway はトラフィックをプライベートに保つのではなく、パブリックインターネット経由で Object Storage のパブリックエンドポイントへ送信します。"
        },
        {
          "label": "0.0.0.0/0 をターゲットとする Internet Gateway",
          "verdict": "avoid",
          "outcome": "プライベートサブネットでブロックされます",
          "explain": "プライベートサブネットの VNIC はパブリック IP を持てないため、Internet Gateway でそのトラフィックを運ぶことはできません。"
        }
      ]
    },
    "step2": {
      "prompt": "チケット 2: プライベートの Python バッチワーカーが外部ベンダーリポジトリからパッケージをダウンロードするためにアウトバウンド HTTPS アクセスを必要としていますが、非要請のインバウンド接続は一切許可されません。どのゲートウェイが該当しますか。",
      "choices": [
        {
          "label": "プライベートサブネットのルートテーブルで 0.0.0.0/0 を指定した NAT Gateway",
          "next": "step3",
          "verdict": "best",
          "outcome": "アウトバウンド専用インターネットアクセスが構成されました",
          "explain": "NAT Gateway により、プライベートサブネットのリソースは非要請のインバウンドインターネットトラフィックをブロックしつつ、アウトバウンド接続を開始できます。"
        },
        {
          "label": "Object Storage をターゲットとする Service Gateway",
          "verdict": "avoid",
          "outcome": "Oracle サービスにのみ到達します",
          "explain": "Service Gateway が到達できるのは Oracle Services Network エンドポイントのみであり、外部のサードパーティインターネットリポジトリには到達できません。"
        }
      ]
    },
    "step3": {
      "prompt": "チケット 3: プライベートサブネット内の内部リスクダッシュボードは、暗号化されたトンネル経由で本社オンプレミスデータセンター (192.168.0.0/16) のサーバーとトラフィックを交換する必要があります。ルートテーブルにはどのゲートウェイを配置すべきですか。",
      "choices": [
        {
          "label": "192.168.0.0/16 をターゲットとする Dynamic Routing Gateway (DRG)",
          "verdict": "best",
          "outcome": "ハイブリッドプライベートル―ティングが有効になりました",
          "explain": "DRG は Site-to-Site VPN および FastConnect 接続を終端し、OCI VCN とオンプレミスネットワーク間のプライベートハイブリッドトラフィックを処理します。"
        },
        {
          "label": "Local Peering Gateway (LPG)",
          "verdict": "avoid",
          "outcome": "同一リージョン内の VCN 間接続のみに対応します",
          "explain": "LPG は同じ OCI リージョン内の 2 つの VCN を接続するのみであり、オンプレミスの VPN や FastConnect リンクを終端しません。"
        }
      ]
    }
  }
}
```

## OCI CLI によるゲートウェイとルートテーブルの作成

VCN 内にゲートウェイを作成し、Service Gateway 用のリージョナルサービス OCID を検索したうえで、パブリックおよびプライベートのルートテーブルを分けてルートルールを紐付けます。

```bash
# 1. パブリックサブネット用の Internet Gateway を作成
oci network internet-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name clinic-igw \
  --is-enabled true

# 2. プライベートアウトバウンドパッチ適用用の NAT Gateway を作成
oci network nat-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name clinic-natgw

# 3. リージョン内で利用可能な Oracle Services Network CIDR ラベルを確認
oci network service list --all --output table

# 4. ステップ 3 の All Services OCID を使用して Service Gateway を作成
oci network service-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name clinic-sgw \
  --services '[{"serviceId":"ocid1.service.oc1.iad.exampleallservices"}]'

# 5. NAT GW、Service GW、および DRG を組み合わせたプライベートルートテーブルを作成
oci network route-table create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name app-private-rt \
  --route-rules '[
    {"destination":"0.0.0.0/0","destinationType":"CIDR_BLOCK","networkEntityId":"ocid1.natgateway.oc1.iad.example"},
    {"destination":"all-iad-services-in-oracle-services-network","destinationType":"SERVICE_CIDR_BLOCK","networkEntityId":"ocid1.servicegateway.oc1.iad.example"},
    {"destination":"192.168.0.0/16","destinationType":"CIDR_BLOCK","networkEntityId":"ocid1.drg.oc1.iad.example"}
  ]'
```

ルートテーブル JSON における 2 つの `destinationType` 値に注目してください。IPv4 プレフィックス (IGW、NAT Gateway、DRG、LPG、プライベート IP) には `CIDR_BLOCK` を、Service Gateway ルールには `SERVICE_CIDR_BLOCK` を使用します。ルートテーブルを更新した後は、ターゲットサブネットに関連付けます (`oci network subnet update --rt-id <route-table-ocid>`)。

:::exam-lens 1Z0-1072-26 におけるルートテーブルとゲートウェイの出題ポイント
サブネットタイプ、ゲートウェイ、およびトラフィック方向の正確な対応関係を把握しておいてください。双方向のパブリックサブネットアクセスには **IGW**、プライベートサブネットのアウトバウンド専用インターネットアクセスには **NAT Gateway**、インターネットに公開せずに行う Oracle Services Network (Object Storage など) へのプライベートアクセスには **Service Gateway**、そしてオンプレミス VPN/FastConnect やリモートピアリングには **DRG** を使用します。1 つのルートテーブル内で複数の CIDR ルールが重複する場合は、常に最長プレフィックス一致を確認してください。
:::
