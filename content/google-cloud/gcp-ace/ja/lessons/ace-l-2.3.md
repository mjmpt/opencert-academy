---
id: ace-l-2.3
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.3]
lang: ja
title: "VPC ネットワーク、サブネット、および IP アドレス指定"
summary: "カスタムモードの VPC ネットワークとサブネットを設計および作成し、IP アドレスを予約し、限定公開の Google アクセスを使用します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks (Google Cloud)"
    checked: 2026-11-23
    expect: ["auto mode", "custom mode"]
  - url: https://cloud.google.com/vpc/docs/private-google-access
    title: "Private Google Access (Google Cloud)"
    checked: 2026-11-23
    expect: ["private google access"]
  - url: https://cloud.google.com/compute/docs/regions-zones
    title: "Regions and zones (Google Cloud)"
    checked: 2026-11-23
    expect: ["region", "zone"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
新しい実稼働環境にはネットワークが必要です。同社は 10.0.0.0/8 のオンプレミス範囲を部分的に使用しており、2 つのリージョンでワークロードを実行することを想定しており、Google API にアクセスできるパブリック IP なしの VM を望んでいます。新しいプロジェクトのデフォルト ネットワークは、オンプレミス範囲の一部と重複する自動作成されたサブネットを使用します。それを計画されたデザインに置き換えます。
:::

## VPC 設計、サブネット、IP アドレス計画

### VPC の基本

**Virtual Private Cloud (VPC) ネットワーク**は、プロジェクト内のグローバルなソフトウェア定義ネットワークです。一部のクラウドとは異なり、Google Cloud VPC は**グローバル**です。1 つのネットワークが多くのリージョンにサブネットを持つことができ、同じ VPC 上の異なるリージョンにある VM は追加のルーティングなしで内部 IP 経由で通信できます。**サブネット**は**リージョン**であり、各サブネットにはプライマリ IPv4 範囲と、オプションでセカンダリ範囲（GKE ポッドとサービスに使用）があります。サブネットの範囲は拡張できますが、縮小することはできません。

### オートモードとカスタムモード

|モード |何をするのか |使用 |
|---|---|---|
| オートモード | 固定ブロック (10.128.0.0/9) からリージョンごとに 1 つのサブネットを自動的に作成します | クイックテストのみ |
| カスタムモード | 各サブネットを作成し、その範囲を選択します | 本番環境およびあらゆるハイブリッド設定 |

オート モードの範囲はオンプレミスや他の VPC と重複する可能性があり、ピアリングと VPN がブロックされます。本番環境の設計ではカスタム モードを使用します。オート モードのネットワークはカスタム モードに変換できますが、その変更は元に戻せません。また、Google は、組織のポリシーで無効にされていない限り新しいプロジェクトに `default` ネットワークを自動作成します。これには緩やかなファイアウォール ルールが含まれるため、ほとんどの組織は削除します。

### IP アドレス

- **内部 IP** はサブネット範囲から割り当てられます。一時的 (エフェメラル) または予約済みの静的 IP にできます。
- **外部 IP** はパブリックです。一時的または予約済みの静的 IP にでき、課金対象です。外部 IP を持たない VM は、送信インターネット アクセスに Cloud NAT を使用できます。
- 各サブネットの一部のアドレス (ネットワーク アドレス、デフォルト ゲートウェイ、最後から 2 番目のアドレス、ブロードキャスト アドレス) は予約されているため、最初と最後の 2 つのアドレスは VM では使用できません。
- **エイリアス IP 範囲** により、1 つの VM インターフェイスに複数の IP を保持でき、GKE が Pod 用に使用します。

### 限定公開の Google アクセス

外部 IP のない VM は、インターネット経由で Google API にアクセスできません。サブネットで **限定公開の Google アクセス (Private Google Access)** を有効にすると、それらの VM は内部ルーティングを使用して Google API およびサービスにアクセスできるようになります。これは VM ではなくサブネット単位の設定であり、外部 IP のない閉域 VM が Cloud Storage や Artifact Registry に到達できる理由です。特定の Google サービスやパートナー サービスへのプライベート アクセスには、**Private Service Connect** が VPC 内にエンドポイントを提供します。

### IP 範囲の計画

何かを作成する前に、IP 範囲を表として計画します。範囲は、オンプレミス、ピアリングする可能性のある他の VPC、および相互の間で重複しないようにしてください。拡張の余地を残しておきます。/24 は約 250 台の VM を収容でき、GKE クラスターでは Pod 数に応じて /14 以上のセカンダリ範囲が必要になる場合があります。

## カスタムモードサブネットを構築する

カスタム VPC と、プライベート Google アクセス、フロー ログ、GKE のセカンダリ範囲を備えた 2 つのリージョン サブネットを作成します。

```bash
gcloud compute networks create retail-vpc --subnet-mode=custom --bgp-routing-mode=global

gcloud compute networks subnets create app-eu4 --network=retail-vpc \
  --region=europe-west4 --range=10.20.0.0/20 \
  --enable-private-ip-google-access --enable-flow-logs \
  --secondary-range=pods=10.64.0.0/14,services=10.68.0.0/20

gcloud compute networks subnets create app-eu1 --network=retail-vpc \
  --region=europe-west1 --range=10.21.0.0/20 \
  --enable-private-ip-google-access
```

アドレスを確認して予約し、いっぱいになっているサブネットを拡張します。

```bash
gcloud compute networks subnets list --network=retail-vpc
gcloud compute addresses create ingress-ip --region=europe-west4
gcloud compute networks subnets expand-ip-range app-eu4 --region=europe-west4 --prefix-length=19
```

何も使用していないことを確認した後、安全でない `default` ネットワークを削除します。

```bash
gcloud compute firewall-rules list --filter="network:default" --format="value(name)" | xargs -r gcloud compute firewall-rules delete -q
gcloud compute networks delete default
```

Terraform で同じネットワークを定義した例です。

```hcl
resource "google_compute_network" "retail" {
  name                    = "retail-vpc"
  auto_create_subnetworks = false
  routing_mode            = "GLOBAL"
}

resource "google_compute_subnetwork" "app_eu4" {
  name                     = "app-eu4"
  region                   = "europe-west4"
  network                  = google_compute_network.retail.id
  ip_cidr_range            = "10.20.0.0/20"
  private_ip_google_access = true
}
```

### IP 範囲プラン

| 用途 | 範囲 | リージョン |
|---|---|---|
| アプリ サブネット | 10.20.0.0/20 | europe-west4 |
| アプリ サブネット | 10.21.0.0/20 | europe-west1 |
| GKE Pod | 10.64.0.0/14 | europe-west4 |
| GKE Service | 10.68.0.0/20 | europe-west4 |
| オンプレミス | 10.0.0.0/16 | Google Cloud 外 |

これらはいずれも重複しないため、後からでも VPN や VPC ピアリングを接続できます。

### 管理者のようにネットワーク設計を読む

設計をレビューするときは 4 つの点を確認してください。1 つ目は **重複 (overlap)** です。オンプレミス、パートナー、その他の VPC を含むすべての範囲を一覧化し、衝突がないことを確認します。2 つ目は **余裕 (headroom)** です。サブネットごとに VM、内部ロードバランサーのアドレス、GKE ノード数を見積もり、今後 2 年間の成長見込みを掛けます。3 つ目は **配置** です。ワークロードが実行されるリージョンにサブネットを置き、復旧用の第 2 リージョンも用意します。4 つ目は **送信 (egress)** です。プライベート VM がインターネット (Cloud NAT) および Google API (限定公開の Google アクセスまたは Private Service Connect) に到達する経路を決めます。

試験でミスを招きやすい詳細が 2 つあります。内部 DNS は特別な設定なしで VPC 内で動作し、各 VM には `web-tool.europe-west4-a.c.ecom-web-dev-4822.internal` のような名前が割り当てられ、独自ドメイン用に Cloud DNS のプライベート ゾーンを追加することもできます。また、VPC はサブネット間を自動的にルーティングするため、ファイアウォール ルールが許可していれば `europe-west4` と `europe-west1` の VM は相互に通信でき、リージョン間のトラフィックは Google のバックボーンを通ります。

GKE では、サブネット内に名前付きのセカンダリ範囲を持つ VPC ネイティブ クラスターを使用します。これにより Pod がルーティング可能なエイリアス IP を取得し、ファイアウォール ルールやフロー ログから Pod のアドレスを識別できるようになります。`purpose=PRIVATE` のサブネットは通常のサブネットであり、Envoy ベースのロード バランサーが使用するプロキシ専用サブネットや Private Service Connect 用には特別な目的タイプが存在します。

フロー ログも押さえておきましょう。サブネットで VPC フロー ログを有効にすると、トラブルシューティングやセキュリティ分析のためにトラフィック レコードがサンプリングされ、データ量に比例した料金が発生します。機密性の高いサブネットではコストと詳細度のバランスが取れたサンプリング レートとメタデータ設定で有効化し、セキュリティ チームが所有するシンクへ送信します。

## 運用上の注意点

- **default ネットワークを残したままにすること。** 緩やかなルールと重複しやすい範囲を持っています。置き換えてください。
- **本番環境にオート モードを使用すること。** オンプレミスとの範囲重複によりハイブリッド接続ができなくなります。
- **すべてを /24 で計画すること。** GKE や大規模クラスターでは小さな範囲が枯渇する可能性があり、後から縮小はできません。
- **限定公開の Google アクセスを忘れること。** プライベート VM が Cloud Storage や Artifact Registry に到達できなくなります。
- **サブネットがグローバルだと思い込むこと。** VPC はグローバルですが、サブネットはリージョン単位です。
- **DNS レコードで使用中の予約済み静的 IP を解放すること。** 予約状況を適切に管理してください。

:::warning VPC networkはglobal、subnetはregional
Google CloudのVPCは追加routing applianceなしで全世界に広がります。一方、subnetは**1つのregion**に属し、そのregion内のどのzoneにもVMを配置できます。on-premises networkや他VPCと将来peeringする可能性のあるすべてのsubnetで、CIDR rangeが重ならないよう計画します。
:::

:::predict 2つのteamがlab noteの既定値をそのまま使い、`us-central1`に`10.128.0.0/20`のsubnetを持つcustom-mode VPCをそれぞれ作りました。後から**VPC Network Peering**を設定しようとするとどうなりますか。
peered VPC network間ではsubnet IP rangeを**重複させられない**ため、peeringは失敗します。peering前に一方のVPCを再採番するか、subnet作成前に中央IPAM表で重複しないCIDR blockを確保します。
:::

**auto-mode VPC**はprototypeでは手軽ですが、各regionで同じ既定rangeを割り当てるため、企業環境ではCIDR衝突の危険があります。実環境には**custom-mode VPC**を選び、GKE PodとService用に予約するsecondary IP rangeも記録します。

:::exam-lens 試験で問われるポイント
- オート モードではなくカスタム モードを選択し、その理由を説明できるようにします。
- VPC はグローバルであり、サブネットはリージョンであることを押さえます。
- 外部 IP を持たない VM が Google API にアクセスできるように限定公開の Google アクセスを使用します。
- gcloud を使用してネットワーク、サブネット、予約アドレスを作成します。
- ハイブリッド接続やピアリングに向けて重複しない IP 範囲を計画します。
:::
