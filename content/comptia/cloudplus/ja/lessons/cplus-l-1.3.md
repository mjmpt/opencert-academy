---
id: cplus-l-1.3
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.3]
lang: ja
title: "VPC、サブネット、そしてクラウド ネットワークをパケットが通る道"
summary: "パケットをサブネットからルート テーブル、ゲートウェイへと追い、ピアリングとトランジット ハブを比較し、トンネルと専用線を分け、ロード バランサーを読む層で選びます。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
    title: "What is Amazon VPC (AWS)"
    checked: 2027-01-02
    expect:
      - "logically isolated virtual network"
      - "a subnet is a range of ip addresses"
      - "subnet must reside in a single availability zone"
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-overview
    title: "What is Azure Virtual Network (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "virtual network peering"
      - "span all availability zones in a region"
      - "network security groups"
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/VPC_Route_Tables.html
    title: "Route tables for your VPC (AWS)"
    checked: 2027-01-02
    expect:
      - "a route table serves as the traffic controller"
      - "each route specifies a destination"
      - "the main route table"
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/what-is-transit-gateway.html
    title: "What is AWS Transit Gateway (AWS)"
    checked: 2027-01-02
    expect:
      - "network transit hub"
      - "supports an mtu of 8500 bytes"
      - "associated with exactly one route table"
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is AWS Direct Connect (AWS)"
    checked: 2027-01-02
    expect:
      - "standard ethernet fiber-optic cable"
      - "802.1q vlan encapsulation"
      - "border gateway protocol (bgp)"
  - url: https://www.rfc-editor.org/rfc/rfc4271
    title: "RFC 4271, Border Gateway Protocol 4 (IETF)"
    checked: 2027-01-02
    expect:
      - "inter-autonomous system routing protocol"
      - "exchange network reachability information"
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing (AWS)"
    checked: 2027-01-02
    expect:
      - "routes traffic only to the healthy targets"
      - "distributes your incoming traffic across multiple targets"
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront (AWS)"
    checked: 2027-01-02
    expect:
      - "edge locations"
      - "aws backbone network"
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Kestrel Ticketing のコレクターに到達できない

Kestrel Ticketing は、チェックアウト API を 1 つの Amazon VPC 内のプライベート サブネット (IP アドレス範囲) に移しました。ルート テーブルの編集後は決済プロバイダーに到達できましたが、2 つ目の VPC にあるオンコールのレポート コレクターには到達できませんでした。エンジニアが 2 つのネットワーク間にピアリング接続を追加しても、トラフィックは止まったままでした。新しい接続を指すルートがなかったからです。変更ウィンドウはコレクターに到達できないまま閉じ、チームは翌朝、コンソールで経路を組み直しました。

:::

## 仮想ネットワークは隔離の境界です

仮想ネットワークは、顧客が定義しプロバイダーがホストするクラウドのネットワーク単位です。Amazon VPC は顧客が作成する論理的に隔離された仮想ネットワークで、AWS は自社データセンターのネットワークに似ていると説明しています。違いは 1 つで、下のスケーラブルなインフラはプロバイダーが運用します。Azure Virtual Network は同等の部品で、リソース同士、インターネット、オンプレミス ネットワークの通信を可能にします。

その境界の内側で、IP アドレス範囲、サブネット、ゲートウェイ、ルートを選びます。AWS は各リージョンにデフォルトの VPC を作成し、アカウントがすぐにインスタンスを起動できるようにします。ほとんどのチームはその上に独自のネットワークを追加します。隔離の境界には設計上の実際的な意味があります。後で接続する 2 つのネットワークは同じアドレス範囲を使ってはいけません。ルーターは同じプレフィックスを 2 か所へ送れないからです。範囲の重複は、ピアリングやトンネルが接続済みに見えてもトラフィックが流れない原因になります。

## サブネット、ルート テーブル、ローカル ルート

サブネットは仮想ネットワーク内のアドレス範囲です。AWS では 1 つのサブネットが 1 つの可用性ゾーンに属するので、ゾーンにまたがるには複数のサブネットが必要です。Azure のサブネットと仮想ネットワークはリージョン内の全可用性ゾーンにまたがるため、ゾーンごとに繰り返す必要はありません。

ルートは、サブネットやゲートウェイからのトラフィックの行き先を決めます。AWS はルート テーブルを VPC のトラフィック コントローラーと呼び、作成時にメイン ルート テーブルを作ります。各ルートは宛先の IP 範囲 (CIDR ブロックやプレフィックス リスト) とターゲットを指定します。ターゲットはインターネット ゲートウェイ、NAT ゲートウェイ、ピアリング接続、VPN です。照合は宛先アドレスで行い、最長一致が勝つため、具体的なルートが広いルートに優先します。

```text
10.0.0.0/16 divided into /20 subnets
subnets        = 2^(20-16) = 16 blocks
addresses each = 2^(32-20) = 4,096
```

```text
Destination        Target
10.0.0.0/16        local
0.0.0.0/0          igw-0a1b2c3d4e5f6a7b
10.20.0.0/16       pcx-0b2c3d4e5f6a7b8c
192.168.0.0/16     vgw-0c3d4e5f6a7b8c9d
```

1 行目はプラットフォームがネットワーク自身に追加するルートで、サブネット同士が到達できるようにします。2 行目はそれ以外のすべてをインターネット ゲートウェイへ送ります。3 行目はパートナー ネットワークをピアリング接続で、4 行目はオフィスの IP 範囲を VPN ゲートウェイで送ります。3 行目を削除すると、ピアリング接続が残っていてもパートナー ネットワークには到達できなくなります。

Azure は同じ論理を異なる既定値で適用します。サブネット間、ピアリングしたネットワーク間、オンプレミスの IP 範囲、インターネットへのトラフィックを既定で送り、ルート テーブルや、VPN ゲートウェイや ExpressRoute 接続から学習した BGP ルートで上書きします。

## ペアのピアリングとトランジット ハブの比較

ピアリングは 2 つの仮想ネットワークを接続し、リソース同士が到達できるようにします。Azure のピアリングは同じリージョンでも異なるリージョンでも機能します。AWS のピアリングは 2 つの VPC のリソース間で IP トラフィックをルーティングします。ペアごとに接続が必要なので、相互に通信する 10 のネットワークをすべてメッシュにすると 45 の接続が要ります。

トランジット ゲートウェイはメッシュをハブに置き換えます。AWS は、仮想プライベート クラウドとオンプレミス ネットワークを結ぶトランジット ハブと呼びます。仮想ネットワーク、VPN 接続、Direct Connect ゲートウェイ、他のトランジット ゲートウェイへのピアリング接続、ネットワーク アプライアンス (ファイアウォールを動かす VM など) に接続します。2 つの細部が重要です。すべてのアタッチメントは 1 つのルート テーブルに属し、1 つのテーブルは多数のアタッチメントを持てます。トランジット ゲートウェイは VPC、Direct Connect、connect、ピアリングの各アタッチメント間で 8500 バイトのフレームを運びますが、VPN 接続経由のトラフィックは 1500 バイトに制限されます。大きなフレームを VPN 経由で送るワークロードでは、同じフレームがハブを問題なく通過しても、ドロップまたは断片化されます。

| 選択肢 | 接続するもの | アドレス計画 | 向く場面 |
|---|---|---|---|
| VPC ピアリング | 1 接続あたり 2 つのネットワーク | IP 範囲を重複させない | 少数のネットワーク、低遅延、ハブなし |
| トランジット ゲートウェイ | 多数の VPC、VPN、専用線 | IP 範囲を重複させない、ハブがルーティング | 複数のネットワークやリージョン、中央での検査 |
| サイト間 VPN | インターネット経由で 1 つのネットワークと 1 つのリモート サイト | トンネルが広告する計画 | すばやく構築でき、暗号化され、インターネットに依存 |
| 専用接続 | プライベート ファイバーで 1 つのサイトと 1 つのプロバイダー リージョン | 任意の計画を BGP で交換 | 安定した大容量、予測可能な遅延 |

ルートの伝播はアタッチメントの種類で変わります。VPN 接続は、学習した IP のプレフィックスを BGP でトランジット ゲートウェイへ、さらにオンプレミスのルーターへ伝播します。VPC アタッチメントではハブを指す静的ルートを追加し、ピアリング アタッチメントはハブのテーブルに独自の静的エントリが要ります。

## トンネル、専用線、その間のルーティング プロトコル

サイト間 VPN は、オンプレミスの VPN デバイスと仮想ネットワーク内のゲートウェイの間に、インターネット経由の暗号化トンネルを構築します。Azure はポイント対サイト VPN も提供し、1 台のコンピューターに IP アドレスを割り当てて接続するので、開発者に便利です。VPN はすばやく展開でき、パブリック インターネットを使うため、品質はインターネットの経路に従います。

専用接続はその経路を避けます。AWS Direct Connect は顧客ネットワークからプロバイダーのロケーションまで光ファイバーを引き、トラフィックは途中でインターネット サービス プロバイダーを通りません。Azure ExpressRoute はパートナーを通じて同じ役割を果たし、Microsoft は IP トラフィックがインターネットを通らないと明言しています。

どちらの専用サービスも同じルーティング プロトコルを使います。RFC 4271 で自律システム間ルーティング プロトコルと定義される BGP は、システム同士が到達性の情報と、プレフィックスが通過する自律システムの一覧を交換する仕組みです。実際には、クラウド側が BGP で VPC の範囲 (IP プレフィックス) をオンプレミスのルーターに広告し、ルーターがサイトの範囲を広告し返します。Direct Connect は接続全体にわたる 802.1q VLAN カプセル化と、MD5 認証付きの BGP をサポートするデバイスが要り、ポート速度に合ったトランシーバーのシングルモード ファイバーも必要です。Azure は VPN ゲートウェイまたは ExpressRoute 回線から BGP ルートを仮想ネットワークに伝播し、動的プロトコルがない箇所では静的ルートに戻ります。

設計上の問いは、トラフィックをパブリック インターネットから外す必要があるか、その量がリード タイムのある回線に見合うかです。支店にはトンネル、安定した分析負荷のあるデータセンターには専用線が向きます。

## ロード バランサーの層を選び、CDN を前に置く

ロード バランサーは、1 つ以上の可用性ゾーン内のインスタンス、コンテナー、IP アドレスなどのターゲットに受信トラフィックを分散します。AWS は、Elastic Load Balancing がターゲットの正常性を監視して正常なターゲットにだけ要求を送り、受信トラフィックの変化に応じて容量も拡張すると述べています。

層が選択を決めます。レイヤー 7 のアプリケーション ロード バランサーは HTTP と HTTPS を読み、ホストやパスでルーティングし、TLS を終端し、要求を書き換えられます。レイヤー 4 のネットワーク ロード バランサーは IP パケットの中身を読まずに TCP と UDP の接続を転送するので、遅延が低く保たれ、バックエンドはクライアントの IP アドレスを見られます。Azure のレイヤー 7 の入口は Application Gateway です。ルーティングの判断が要求に依存するときはレイヤー 7、接続に依存するときはレイヤー 4 を選びます。送信元アドレスの保持、任意の IP プロトコル、非常に高い接続率がその例です。AWS はアプリケーション、ネットワーク、ゲートウェイの種別を提供し、クラシック ロード バランサーは前世代だと述べています。

コンテンツ配信ネットワークはオリジンの前に置きます。Amazon CloudFront は、AWS がエッジ ロケーションと呼ぶ世界各地のプレゼンス ポイントからコンテンツを配信し、各要求を最も低い遅延のエッジへ送り、コピーがなければオリジンから取得します。オリジン サーバーが正となる版を保持し、キャッシュの有効期間はオブジェクトのヘッダーで決まるので、長い TTL は性能だけでなく変更の判断でもあります。

## ファイアウォール、VLAN タグ、ソフトウェア定義の制御

フィルタリングは 2 つの層で行われます。Azure のネットワーク セキュリティ グループは、送信元と宛先の IP アドレス、ポート、プロトコルでトラフィックを許可または拒否するルールを持ち、サブネットやネットワーク インターフェイスに付けられます。AWS は、リソースに付けるセキュリティ グループと、サブネットに付けるネットワーク ACL に作業を分けます。もう 1 つの選択肢はネットワーク仮想アプライアンスです。Azure はネットワーク機能を担う VM と説明しており、ファイアウォールが典型例です。どのツールでも、ルール セットはルートの後に評価されるので、許可されたルートでも拒否されたポートなら失敗します。

VLAN は別の問題を解決します。共有リンク上でブロードキャスト ドメインを分けます。802.1Q タグがその仕組みで、専用線でも要件になります。途中のすべてのデバイスがタグを運ぶ必要があります。クラウドでは主にハイブリッド経路と、自分で運用する仮想スイッチで出会います。

ソフトウェア定義ネットワーキングは、VPC が存在する理由そのものです。コントロール プレーンがポリシーを持ち、プロバイダーのファブリックがそれを強制するので、ルート テーブルやセキュリティ ルールは、触れたことのないホストに反映されます。だからこそ、ホストではなくコントロール プレーンを調べます。ルートの欠落、間違ったポート、誤ったテーブルへのアタッチメントが、「以前は動いていた」ネットワークのよくある原因です。

:::exam-lens ルート、フィルター、ピアの順にたどる

目標 1.3 は、各ホップを決めるコンポーネントを名指しする問題です。適用するルールは、まずルート テーブルのエントリ、次にそのポートを支配するフィルター、次にそのプレフィックスを運ぶピアリングまたはハブのアタッチメントを確認することです。よくある誤りは、ピアリング接続やアタッチメントを作ればルートが入ると想定することです。どちらも通常は両側にエントリが要ります。もう 1 つの誤りは、ブランドでロード バランサーを選ぶことです。クライアントの送信元アドレスを保つ必要があるときはレイヤー 4 のパススルー バランサーが答えで、ルーティングが要求に依存するときはレイヤー 7 のプロキシが答えです。

:::
