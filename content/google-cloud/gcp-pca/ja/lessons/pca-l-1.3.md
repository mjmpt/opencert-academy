---
id: pca-l-1.3
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.3]
lang: ja
title: "ネットワークの設計: VPC、Shared VPC、ピアリング、Private Service Connect、ロードバランシング"
summary: "Google Cloudのネットワークを設計する方法を説明します。グローバルVPCとサブネット、ファイアウォールポリシー、ルート、中央管理のためのShared VPC、VPCネットワークピアリング、Private Service Connect、ロードバランサの選択を扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks (Google Cloud)"
    checked: 2026-11-24
    expect: ["vpc"]
  - url: https://cloud.google.com/vpc/docs/shared-vpc
    title: "Shared VPC (Google Cloud)"
    checked: 2026-11-24
    expect: ["shared vpc"]
  - url: https://cloud.google.com/vpc/docs/vpc-peering
    title: "VPC Network Peering (Google Cloud)"
    checked: 2026-11-24
    expect: ["peering"]
  - url: https://cloud.google.com/vpc/docs/private-service-connect
    title: "Private Service Connect (Google Cloud)"
    checked: 2026-11-24
    expect: ["private service connect"]
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview"
    checked: 2026-11-24
    expect: ["load balancer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 複数チームのランディングゾーンでネットワーク管理とアプリを分離する
ある銀行が、30のアプリケーションチームのためにGoogle Cloudを整備しています。セキュリティチームは、ネットワーキング、ファイアウォールルール、データセンターへの接続を、1つの中央チームが所有することを望んでいます。アプリケーションチームは、自分たちのプロジェクトと、デプロイの自由を求めています。ある決済パートナーは、インターネットを経由せずにプライベートに利用しなければならないサービスを公開しています。また、銀行自身のAPIも、同じ方法でパートナーに公開しなければなりません。アーキテクトは、中央での管理、チームの自律性、プライベート接続を同時に実現するネットワークを設計しなければなりません。
:::

## VPC、Shared VPC、ピアリング、Private Service Connect、LBを設計する

### Google CloudのVPCの基本

Google Cloudの**VPCネットワーク**は**グローバル**なリソースです。1つのVPCは、複数のリージョンにサブネットを持つことができ、異なるリージョンのインスタンスは、追加のゲートウェイなしでGoogleのバックボーンを通じて通信します。**サブネット**はリージョナルで、IPの範囲を定義します。プライマリ範囲とセカンダリ範囲があり、セカンダリ範囲はGKEのポッドとサービスが使います。ルーティングは、システムが生成するルート、カスタムの静的ルート、そして**Cloud Router**がBGPで学習する動的ルートによって処理されます。**Private Google Access**を使うと、外部IPアドレスを持たないVMがGoogle APIに到達できます。

### ファイアウォールルールとポリシー

VPCのファイアウォールルールは、ネットワークごとにトラフィックを許可または拒否します。ターゲット（ネットワークタグまたはサービスアカウント）、送信元、プロトコル、ポートを使います。**ファイアウォールポリシー**はルールをまとめ、**組織またはフォルダのレベル**（階層型ファイアウォールポリシー）に適用するか、ネットワークに適用できます（グローバルおよびリージョナルのネットワークファイアウォールポリシー）。階層型ポリシーを使うと、中央のセキュリティチームは、組織全体で特定のポートを遮断するなど、プロジェクトが上書きできないルールを強制できます。同時に、「次へ進む」というアクションを使い、ほかの判断はプロジェクトに委ねられます。

### Shared VPC

**Shared VPC**を使うと、**ホストプロジェクト**が、**サービスプロジェクト**が接続するVPCネットワークを所有できます。ネットワーク管理者は、ホストプロジェクトでサブネット、ルート、ファイアウォールポリシー、ハイブリッド接続を管理します。アプリケーションチームは、付与された共有サブネット（特定のサブネットに対する`compute.networkUser`）を使い、自分のサービスプロジェクトでVM、GKEクラスタ、サーバーレスのコネクタを作成します。これにより、チームの自律性を保ったまま中央での管理が可能になります。大企業でよく使われるパターンです。

### VPCネットワークピアリング

**VPCネットワークピアリング**は、2つのVPCネットワーク（同じ組織でも別の組織でも可）を接続し、サブネットのルートをプライベートに交換させます。推移的ではありません（AがBとピアリングし、BがCとピアリングしていても、AとCは接続されません）。IPの範囲が重複してはならず、それぞれの側が独自のファイアウォールルールを保持します。ピアリングは、少数のネットワークを、相互にすべて到達できるように接続するのに適しています。

### Private Service Connect

**Private Service Connect（PSC）**を使うと、利用者は、利用者自身のVPC内の内部IPアドレスを持つ**エンドポイント**を通じてサービスに到達できます。Google API、Googleが管理するサービス、他の組織の**公開されたサービス**に対して機能します（提供者は、内部ロードバランサの背後にあるサービスアタッチメントを公開します）。ピアリングと異なり、PSCが公開するのはサービスだけで、ネットワーク全体は公開しません。また、IPの範囲が重複していても問題になりません。組織間でサービスを非公開に利用・公開するための、推奨パターンです。

### ロードバランサの選択

| 必要なもの | ロードバランサ |
|---|---|
| 1つのanycast IPを持つグローバルなHTTP(S)、CDN、Cloud Armor | グローバル外部Application Load Balancer |
| データの所在地やリージョンのルールのためのリージョナルなHTTP(S) | リージョナル外部Application Load Balancer |
| サービス間の内部HTTP(S) | 内部Application Load Balancer |
| TCPまたはUDP、クライアントIPの保持、非HTTPプロトコル | 外部または内部のパススルー型Network Load Balancer |
| プロキシでのTLSオフロードを伴うTCP | プロキシNetwork Load Balancer |

Application Load Balancerはレイヤー7で動作し、Network Load Balancerはレイヤー4で動作します。多くの問題は、グローバルとリージョナル、外部と内部の違いにかかっています。

### コンテナのネットワーキング

GKEクラスタは、**VPCネイティブ**（セカンダリ範囲からのエイリアスIP）であるべきです。多くの場合プライベートにし（ノードに外部IPを持たせない）、ロードバランサを作成するためにGatewayまたはIngressを使います。ノード、ポッド、サービスのIP範囲は、早い段階で計画してください。後から変更するのが難しいからです。

### IPアドレスの計画

アドレスの計画は、後から変更するのが最も難しいネットワークの決定です。最初のサブネットを作成する前に、リージョン、環境、オンプレミスの拠点ごとに、重複しない範囲を確保してください。成長の余地も残します。多くのアドレスを使うGKEのポッドとサービスの範囲も計画します。計画は1か所（IPAMツールや共有のドキュメント）で管理し、範囲はネットワークチームを通じて割り当てます。重複した範囲は、ピアリングを妨げ、ハイブリッドのルーティングを複雑にし、トラブルシューティングを遅くするNATの回避策を強いるからです。

```oca-walkthrough
{
  "id": "pca-l-1-3-shared-vpc-flow",
  "mode": "flow",
  "platform": "Google Cloud ネットワーキング",
  "title": "グローバルLBからShared VPCおよびPrivate Service Connectへ",
  "caption": "エッジで受けた通信をホスト/サービスプロジェクト間でプライベートに転送します。",
  "trademark": "Google Cloud Professional Cloud Architect 試験ガイドに基づく構成図解です。Google Cloud、BigQuery、GKE、Cloud Run、Pub/Sub、Dataflow、Cloud Interconnect は Google LLC の商標です。OpenCert Academy は Google LLC と提携していません。",
  "nodes": [
    {
      "id": "glb",
      "label": "グローバル外部LB",
      "sub": "エニーキャストIP + Armor"
    },
    {
      "id": "host",
      "label": "Shared VPCホスト",
      "sub": "中央サブネット/FW"
    },
    {
      "id": "svc",
      "label": "サービスプロジェクト",
      "sub": "GKE / Cloud Run"
    },
    {
      "id": "psc",
      "label": "Private Service Connect",
      "sub": "マネージドAPI接続"
    }
  ],
  "steps": [
    {
      "label": "1. エッジ入口",
      "note": "グローバルApplication LBがTLS終端しCloud Armorで防御します。",
      "activeNodes": [
        "glb"
      ]
    },
    {
      "label": "2. ホストVPC経路制御",
      "note": "中央ネットワークチームがサブネット、FW、Cloud Routerを管理します。",
      "activeNodes": [
        "host"
      ]
    },
    {
      "label": "3. アプリ実行",
      "note": "アプリチームは共有サブネット上でサービスプロジェクトへ展開します。",
      "activeNodes": [
        "svc"
      ]
    },
    {
      "label": "4. プライベートAPI接続",
      "note": "Private Service Connectが公開IPなしでGoogle APIやパートナーへ接続します。",
      "activeNodes": [
        "psc"
      ]
    }
  ]
}
```

## Route service-to-service traffic privately without overlapping CIDRs

The bank's design:

1. **Organization structure**: a networking folder with a host project `net-prod-host` and `net-nonprod-host`; application projects in team folders.
2. **Shared VPC**: `vpc-prod` with subnets per region and per team (`snet-payments-ew1`, `snet-lending-ew1`), each team granted `networkUser` only on its subnets.
3. **Firewall**: a hierarchical firewall policy at the organization blocks inbound SSH and RDP from the internet and allows IAP ranges for admin access; network firewall policies in the host project define allowed east-west flows using service accounts.
4. **Hybrid**: Cloud Interconnect to the data centers terminates in the host project with Cloud Router (covered in the hybrid lesson).
5. **Partner service**: a **PSC endpoint** in `vpc-prod` targets the payment partner's service attachment, so applications reach it at `10.20.0.5` with no internet path.
6. **Bank API for partners**: published with a PSC service attachment behind an internal Application Load Balancer, so partners consume it privately from their own VPCs.

Creating a PSC endpoint to a published service:

```bash
gcloud compute addresses create psc-partner-pay \
  --region=europe-west1 --subnet=snet-psc-ew1 --addresses=10.20.0.5
gcloud compute forwarding-rules create psc-partner-pay \
  --region=europe-west1 --network=vpc-prod --address=psc-partner-pay \
  --target-service-attachment=projects/partner-prod/regions/europe-west1/serviceAttachments/pay-api
```

アプリケーションチームは自分のプロジェクトで自由にデプロイし、ネットワークチームは、アドレス割り当て、ルーティング、ファイアウォール、外部接続の管理を引き続き保持します。

ホスト/サービスプロジェクト作成前に中央IPAMで重複しないRFC 1918 CIDRを割り当ててください。

:::predict 大企業がフルメッシュVPCピアリングよりShared VPCを好むことが多いのはなぜですか。
ホストプロジェクトでサブネット、FW、ハイブリッド経路を一元管理しつつ、ピアリング上限や非推移的ルーティングの複雑さを避けられるためです。
:::

:::warning VPCピアリングで推移的なマルチホップ経路を期待しない
- **30のチームに対してプロジェクトごとに1つのVPCを作ること。** 接続とルールが増殖します。中央での管理にはShared VPCを使ってください。
- **組織間で1つのサービスを共有するためにピアリングすること。** ネットワーク全体を公開し、IPの範囲が重複すると失敗します。Private Service Connectを使ってください。
- **推移的なピアリングを期待すること。** そのような機能はありません。ハブのパターンは、PSC、VPN、またはNetwork Connectivity Centerで設計してください。
- **GKEに小さなIP範囲を割り当てること。** ポッドとサービスがアドレス不足になります。セカンダリ範囲は余裕を持って計画してください。
- **組織全体のポリシーをプロジェクトレベルのファイアウォールルールで実装すること。** チームがそれを変更できてしまいます。階層型ファイアウォールポリシーを使ってください。
- **ロードバランサの種類を誤ること。** グローバルかリージョナルか、レイヤー7かレイヤー4かが重要です。要件に合わせてください。
:::

:::exam-lens チーム境界に合ったGoogle Cloudネットワーク構成を選ぶ
- グローバルVPC、リージョナルのサブネット、ルート、ファイアウォールポリシー（階層型ポリシーを含む）を設計する。
- サービスプロジェクトを伴う中央のネットワーク管理には、Shared VPCを選ぶ。
- プライベート接続には、VPCネットワークピアリングまたはPrivate Service Connectを選ぶ。
- 適切なCloud Load Balancingの製品を選ぶ。
- GKEのネットワーキングを計画する（VPCネイティブ、プライベートクラスタ、IP範囲）。

主なポイント:

- Google CloudのVPCはグローバルで、サブネットはリージョナルである。
- Shared VPCは、チームが自分のプロジェクトを保ったまま、ネットワーキングを一元化する。
- ピアリングはネットワークを接続する。Private Service Connectは、ネットワークを統合せずにサービスをプライベートに公開する。
- 階層型ファイアウォールポリシーは、組織全体のルールを強制する。
- ロードバランサの選択は、スコープ（グローバルかリージョナルか）、公開範囲（外部か内部か）、レイヤーに従う。
:::
