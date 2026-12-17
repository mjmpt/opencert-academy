---
exam: google-cloud-network-engineer
lang: ja
domain_names:
  gcp-nw-1: "Google Cloud VPC の設計と計画"
  gcp-nw-2: "VPC の実装"
  gcp-nw-3: "マネージド ネットワーク サービスの構成"
  gcp-nw-4: "ハイブリッド環境とマルチクラウドの相互接続"
  gcp-nw-5: "ネットワークの運用管理、監視、障害対応"
  gcp-nw-6: "クラウド ネットワークのセキュリティ構成と管理"
level: プロフェッショナル
summary: 高い耐障害性を備えたネットワークのために、Google Cloud の VPC、アドレス計画、相互接続パターンを設計します。
audience: Professional Cloud Network Engineer 試験に備えるネットワークエンジニア。
goal: VPC アーキテクチャ、マネージド サービス、ハイブリッド接続、モニタリング、トラブルシューティング、送信制御など、Google Cloud ネットワークを設計、実装、運用、保護します。
topics:
- VPC アーキテクチャ、サブネットと IP アドレスの計画、Shared VPC、ピアリング、ルート、ポリシーベースのルーティング
- GKE ネットワーキング、マネージド ロードバランシング、Cloud CDN、Cloud DNS、Network Connectivity Center
- Cloud VPN、Cloud Router、Dedicated Interconnect と Partner Interconnect、Cross-Cloud Interconnect、マルチクラウド ルーティング
- ネットワーク ロギング、指標、トポロジ、接続テスト、パフォーマンス分析、トラブルシューティング
- VPC ファイアウォールと Cloud NGFW、Cloud Armor、Cloud NAT、Secure Web Proxy、パケット検査、IDS 設計
sources:
- url: https://cloud.google.com/vpc/docs/overview
  title: VPC overview
  checked: '2026-12-13'
  expect:
  - VPC networks
  - subnets
- url: https://cloud.google.com/vpc/docs/subnets
  title: VPC subnets
  checked: '2026-12-13'
  expect:
  - subnet ranges
  - regional
---

リージョン アプリケーションを Google Cloud に移行する一方、データベースは社内のデータセンターに残します。ネットワーク チームは、重複しないアドレス空間を確保し、どのリソースで VPC を共有するかを決定し、ハイブリッド経路全体のパケット サイズを検証する必要があります。

このコースでは、登録済みの Professional Cloud Network Engineer の出題範囲にある6つのドメインすべてを扱います。VPC のアーキテクチャと実装、アドレス計画、ルート、GKE 接続から、ロードバランサ、Cloud CDN、Cloud DNS などのマネージド サービスへと進みます。VPN、Interconnect、BGP を含むハイブリッドおよびマルチクラウド接続、ネットワークの監視とトラブルシューティング、Cloud NGFW、Cloud Armor、Cloud NAT、Secure Web Proxy、パケット検査、IDS などのネットワーク セキュリティと送信制御も学びます。運用シナリオを通じて、設計、実装、セキュリティ、診断に関する判断を結び付けます。
