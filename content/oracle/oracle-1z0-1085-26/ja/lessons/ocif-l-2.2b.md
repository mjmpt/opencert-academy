---
id: ocif-l-2.2b
exam: oracle-1z0-1085-26
lang: ja
title: "接続性、ロードバランシング、Security List、NSG、および DNS"
summary: "Site-to-Site VPN と FastConnect、OCI Load Balancer と Network Load Balancer、Security List と Network Security Group、および OCI DNS を比較します。"
---

:::brief ハイブリッドネットワーク切り替え計画
ある物流会社が、メインデータセンターを OCI VCN へ接続し、高トラフィックの REST API を OCI ロードバランシングの背後に配置しようとしています。ネットワークエンジニアは、迅速に導入できる暗号化インターネットトンネルと専用のプライベートファイバーのどちらを選ぶか、SSL 終端に適しているのは Layer 4 と Layer 7 のどちらのロードバランシングか、そして同じリージョナルサブネット内に同居する Web サーバーからデータベースポートをどう分離するかを決定する必要があります。
:::

## ハイブリッド接続: Site-to-Site VPN と FastConnect

**Dynamic Routing Gateway (DRG)** を介してオンプレミスデータセンターを VCN へ接続する際、OCI は次の 2 つの接続オプションを提供しています。

1. **OCI Site-to-Site VPN**: **パブリックインターネット**経由でオンプレミスの Customer-Premises Equipment (CPE) と OCI DRG の間に暗号化された **IPsec VPN トンネル**を確立します。Site-to-Site VPN は Oracle の時間単位ポート課金が無料で、数分でデプロイでき、中程度のトラフィック、開発/テスト環境、またはバックアップリンクに適しています。トラフィックがパブリックインターネットを通過するため、帯域幅と遅延はインターネットの通信状況に左右されます。
2. **OCI FastConnect**: オンプレミスネットワーク (直接接続、コロケーション交換所経由、または通信キャリアパートナー経由) と OCI の間に、**専用のプライベート物理ネットワーク接続**を提供します。FastConnect はパブリックインターネットをバイパスし、予測可能な低遅延と高い専用帯域幅オプション (1 Gbps、10 Gbps、100 Gbps ポートなど) を提供します。

| ハイブリッド接続の特徴 | OCI Site-to-Site VPN | OCI FastConnect |
|---|---|---|
| **基盤となる伝送路** | パブリックインターネット (暗号化 IPsec) | 専用のプライベートファイバーまたはパートナー回線 |
| **帯域幅と遅延** | 可変 (インターネット経路に依存) | 安定した高帯域幅、予測可能な低遅延 |
| **デフォルトでの暗号化** | あり (IPsec) | プライベート Layer 2/3 リンク (FastConnect 上で任意の MACsec または IPsec) |
| **構築速度とコスト** | 迅速に構築可能、Oracle ポート料金なし | キャリアやクロスコネクトの開通作業が必要、固定のポート時間課金 |
| **主な役割** | 迅速な移行、小規模トラフィック、バックアップフェイルオーバー | 本番 ERP、大容量データ転送、厳格な SLA リンク |

## Load Balancer と Network Load Balancer

OCI は、VCN 内の正常なバックエンドインスタンスへトラフィックを分散し、自動ヘルスチェックを実行するための 2 つのマネージド・ロードバランシングサービスを提供しています。

- **OCI Load Balancer (Layer 7 / HTTP、HTTPS、および TCP)**: アプリケーション層 (Layer 7) および TCP 層で動作するリバースプロキシです。**SSL/TLS 終端**、パスベースおよびホストベースの HTTP ルーティング、Cookie ベースのセッション維持、柔軟な帯域幅シェイプ (最小 10 Mbps から最大 8,000 Mbps までなど) をサポートします。HTTPS オフロードや URI ルーティングを必要とする Web アプリケーションおよび REST API に最適です。
- **OCI Network Load Balancer (Layer 4 / TCP、UDP、および ICMP)**: 超低遅延と高スループットを備えた、Layer 4 で動作するパススルー型ロードバランサです。パケットをバックエンドへ転送する際に**元のクライアント送信元 IP アドレスを保持**し、UDP/TCP/ICMP トラフィックを処理し、固定の帯域幅上限なしで透過的にスケールし、OCI からの**時間単位課金およびデータ処理課金が発生しません**。低遅延を求めるゲーム、VoIP、DNS、MQTT、あるいは自身で TLS を終端し実際のクライアント IP を必要とするバックエンドアプライアンスに最適です。

:::exam-lens 適切な OCI ロードバランサの選択
`ocif-2.2` では次の 3 つの判断トリガーに注目してください。
- **HTTPS/TLS 終端**または **URL パスルーティング** (`/api` と `/static` など) が必要 -> **OCI Load Balancer**。
- **UDP トラフィック**、**パススルーでの送信元 IP 保持**、または超低遅延の Layer 4 処理が必要 -> **OCI Network Load Balancer**。
- **配置場所**にも注意してください。どちらのサービスも**パブリック** (パブリックサブネット内でパブリック IP を割り当て) と**プライベート** (東西方向の層間通信用にプライベートサブネット内で内部 IP を割り当て) の両方で構成できます。
:::

## VCN ファイアウォール: Security List と Network Security Group (NSG)

トラフィックが VCN に入ると、OCI は **Security List** と **Network Security Group (NSG)** を用いて VNIC レベルで仮想ファイアウォールルールを評価します。どちらも受信および送信トラフィックをフィルタリングし、**ステートフル** (デフォルトで戻りトラフィックを自動許可) および**ステートレス**のルールをサポートしますが、**アタッチの方法**が大きく異なります。

- **Security List**: **サブネット**にアタッチされます。そのサブネット内のすべての VNIC は、アタッチされた Security List のすべてのルールを継承します。そのため、サブネット全体のベースライン (層全体で共通の監視ポートを許可するなど) にはシンプルですが、同じサブネット内で異なるファイアウォールポートを必要とする 2 台のサーバーを分離することはできません。
- **Network Security Group (NSG)**: (Compute インスタンス、Load Balancer、DB システム、マウントターゲットなどの) **個々の VNIC** に直接アタッチされます。また、NSG では CIDR ブロックをハードコードする代わりに、ルール内の送信元または送信先として**別の NSG を指定**できます。

**同じリージョナルサブネット**内で Load Balancer の VNIC を `web-lb-nsg` に、アプリケーション VM を `app-tier-nsg` にグループ化できるため、Oracle は最新のアーキテクチャで **Network Security Group** の使用を推奨しています。

| ファイアウォール機能 | Security List | Network Security Group (NSG) |
|---|---|---|
| **アタッチ対象** | サブネット (サブネット内の全 VNIC に適用) | 個々の VNIC |
| **送信元/送信先の参照** | CIDR ブロックまたは Service CIDR | CIDR ブロック、Service CIDR、または別の **NSG** |
| **1 サブネット内でのホスト単位のきめ細かい分離** | 不可 (サブネット内の全 VNIC がルールを共有) | 可能 (VNIC ごとに異なる NSG へ所属) |
| **併用時の評価** | 和集合 (Security List と NSG の両方が VNIC に適用される場合、どちらか一方で許可された通信が通過) | Security List との和集合 |

:::warning Security List と NSG を併用する際の和集合ルールに注意
サブネットが Security List を使用しており、かつそのサブネット内の VM が NSG にも所属している場合、OCI は両方のルールセットの**和集合 (Union)** を適用します (Security List または NSG の*どちらか一方*で明示的に許可されていればパケットは通過します)。NSG で厳格なゼロトラスト分離を強制するには、`0.0.0.0/0` の SSH や広範な内部ルールを残したままにせず、サブネットの Default Security List から幅広い許可ルールを削除してください。
:::

## OCI DNS と Traffic Management

**OCI Domain Name System (DNS)** は、相互補完的な 2 つの機能を提供します。

1. **Public DNS**: 迅速な伝播、DNSSEC サポート、および **Traffic Management Steering Policies** (リージョン間やクラウド間でのフェイルオーバー、ジオロケーション、ロードバランシング、ASN ステアリング) との統合を備えた、パブリックゾーン (`example.com`) をホストするグローバル Anycast 権威 DNS です。プライマリリージョンの Load Balancer ヘルスチェックが失敗すると、Failover Steering Policy が DNS 応答を自動的に更新し、クライアントを正常なスタンバイリージョンへ誘導します。
2. **Private DNS (VCN DNS)**: 内部ホストレコードをパブリックインターネットへ公開することなく、プライベート DNS ゾーン、リスナー、およびフォワーダーを使用して、VCN 内部およびピアリングされた VCN 間やハイブリッド FastConnect/VPN リンク間で内部ホスト名を解決します。

## 物流会社の切り替え設計のまとめ

これらのコンポーネントを物流会社の移行計画へ当てはめると、整理された多層 VCN アーキテクチャが完成します。

- **ハイブリッドリンク**: 予測可能な性能が必要な ERP トラフィック向けにコロケーションパートナー経由で **OCI FastConnect** をプロビジョニングし、同じ **DRG** を通る低コストのバックアップ経路としてインターネット経由の **OCI Site-to-Site VPN** を組み合わせます。
- **パブリック受信**: パブリックサブネットにパブリック **OCI Load Balancer** を配置して REST API の TLS を終端し、`/v1/orders` および `/v1/tracking` のパスをバックエンドアプリノードへルーティングします。
- **きめ細かいホスト分離**: バックエンドアプリケーション VM とデータベースエンドポイントをプライベートリージョナルサブネットに配置し、サブネット全体の Security List ポートを開放する代わりに専用の **Network Security Group** (`api-nsg`、`db-nsg`) を各 VNIC へアタッチし、**OCI Private DNS** 経由で内部データベース名を解決します。

:::predict 2 台の Compute VM が同じプライベートリージョナルサブネット (`10.10.2.0/24`) に配置されています。`VM-App` は Load Balancer からのみ TCP 8080 を受け付け、`VM-Admin` は OCI Bastion サービスからのみ SSH を受け付けるようにしたいと考えています。同じサブネット内の 2 台の VM に異なるファイアウォールルールを強制するにはどうすればよいですか。
サブネットの Security List に頼るのではなく、各 VNIC に直接 **Network Security Group (NSG)** をアタッチします。サブネットの Security List は最小限に抑えたまま、`VM-App` を (`lb-nsg` からの TCP 8080 を許可する) `app-nsg` に配置し、`VM-Admin` を (Bastion からの TCP 22 を許可する) `admin-nsg` に配置します。
:::

プライベートなハイブリッド中継のための FastConnect または Site-to-Site VPN、適切な Layer 4 または Layer 7 ロードバランサ、VNIC スコープの NSG、およびパブリック/プライベート DNS を組み合わせることで、セキュアな OCI ネットワーク設計が完成します。
