---
id: pca-l-2.1
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.1]
lang: ja
title: "ハイブリッドおよびマルチクラウドのネットワークトポロジーの構成"
summary: "Google Cloudをオンプレミスや他のクラウドに接続する方法を説明します。Dedicated InterconnectとPartner Interconnect、Cross-Cloud Interconnect、HA VPN、Cloud RouterとBGP、Network Connectivity Centerのハブアンドスポーク設計、SLAのための冗長性を扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview"
    checked: 2026-11-24
    expect: ["interconnect"]
  - url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
    title: "Cloud VPN overview"
    checked: 2026-11-24
    expect: ["ha vpn"]
  - url: https://cloud.google.com/network-connectivity/docs/network-connectivity-center/concepts/overview
    title: "Network Connectivity Center overview"
    checked: 2026-11-24
    expect: ["network connectivity center"]
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks"
    checked: 2026-11-24
    expect: ["vpc"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief グローバル拠点展開で冗長なハイブリッド経路制御が必要になる
製造会社は、ドイツに2つのデータセンターを、ヨーロッパ全体に40の工場を持っています。Google Cloud上には分析プラットフォームがあります。最近買収した会社のERPシステムは、別のパブリッククラウドで動いています。工場はセンサーのデータをGoogle Cloudへ送ります。分析チームは、もう一方のクラウドにあるERPのデータが必要です。データセンターでは、今後何年も残るシステムが動いています。ネットワークチームは、データセンターのリンクについて99.99パーセントの可用性の目標を満たし、多数の小規模な拠点にも対応し、すべてのトラフィックをデータセンター経由にしない接続を設計しなければなりません。
:::

## Cloud Interconnect、HA VPN、Cloud Router、BGPを構成する

### 接続の選択肢

| 選択肢 | 経路 | 帯域幅 | 注意点 |
|---|---|---|---|
| Dedicated Interconnect | 自社のルーターが、コロケーション施設でGoogleのネットワークに物理的に接続する | 10 Gbpsまたは100 Gbpsの回線（束ねて使用） | 最も高い帯域幅。対応する施設への設置が必要 |
| Partner Interconnect | 対応するサービスプロバイダーを経由する | 50 Mbpsから数Gbps以上 | コロケーション施設にいない場合や、小さな容量が必要な場合 |
| Cross-Cloud Interconnect | Google Cloudから別のクラウドプロバイダーへの専用の物理リンク | 10または100 Gbps | プライベートで高帯域幅のマルチクラウド |
| HA VPN | インターネット越しのIPsecトンネル | トンネルごとの制限。多くの場合は複数のトンネルを使う | 2つのインターフェースと冗長なピアで構成すると、99.99 %のSLA |
| Classic VPN | 旧来のIPsec | 低い | 新しい設計ではHA VPNを優先する |

これらはすべて、**Cloud Router**を使い、BGPでルートを動的に交換します。VLANアタッチメントは、Interconnectの回線をCloud Router経由でVPCに接続します。

### 可用性のSLAのための冗長性

InterconnectのSLAは、トポロジーによって決まります。Googleのドキュメントは、99.9パーセントと99.99パーセントの可用性のための冗長な設計を説明しています（異なるエッジの可用性ドメインとメトロに接続を置き、複数のリージョンにCloud Routerを置く）。HA VPNが99.99パーセントのSLAに達するのは、両方のゲートウェイインターフェースを使い、トンネルを冗長にした場合だけです。単一の接続には、そのようなSLAはありません。要件が「99.99 %」と言っている場合は、文書化された冗長なトポロジーを選んでください。

### Network Connectivity Center

**Network Connectivity Center（NCC）**は、接続のためのハブアンドスポークのモデルです。**スポーク**は、VPNトンネル、Interconnectのアタッチメント、ルーターのアプライアンス（たとえばSD-WANの機器）、VPCネットワークになれます。**ハブ**がそれらを接続するので、拠点同士、そしてGoogle Cloudと、Googleのネットワークを通じて通信できます。NCCは、多数の拠点やVPCが、個別の接続のメッシュを組まずに通信する必要がある場合に、また、Googleのバックボーンを通じた拠点間のデータ転送に役立ちます。

### マルチクラウド

他のクラウドに接続する選択肢は次のとおりです。高帯域幅のプライベートリンクにはCross-Cloud Interconnect。小規模な需要には、相手のクラウドのVPNゲートウェイへのHA VPN。特定のサービスには、プライベートサービスの公開（Private Service Connect）。データ転送のコストは両方のクラウドで発生するので、処理はデータのある場所で行ってください。

### ルーティングと設計の選択

- VPCの**動的ルーティングモード**（リージョナルまたはグローバル）は、Cloud Routerがすべてのリージョンのルートを広告し学習するか、自分のリージョンのルートだけを扱うかを決めます。
- **カスタムのルートアドバタイズ**を使い、オンプレミスに送るプレフィックスを制御します。
- 環境の間でIPの範囲が重複しないようにしてください。
- **MTU**を一貫して計画します（Interconnectは大きなMTUに対応し、VPNは実効のMTUを下げます）。

### 選択肢の間の判断

4つの問いに答えてください。今と2年後に、どれだけの帯域幅が必要か。毎秒数Gbpsを超えると、通常はInterconnectが答えになります。トラフィックはレイテンシとジッターに敏感か（データベース、レプリケーション、音声）。Interconnectは、インターネットよりも予測可能な性能を提供します。Googleが存在するコロケーション施設に到達できるか。できるならDedicated Interconnect、できないならPartner Interconnect。リンクで暗号化が必要か。HA VPNは設計上暗号化します。Interconnectでは、サポートされている場合はMACsecを使うか、Interconnectの上でHA VPNを動かします。多くの企業は選択肢を組み合わせます。データセンターにはInterconnect、小規模な拠点やバックアップの経路にはHA VPN。

```oca-walkthrough
{
  "id": "pca-l-2-1-hybrid-flow",
  "mode": "flow",
  "platform": "ハイブリッドクラウド接続",
  "title": "InterconnectとCloud Routerによる冗長ハイブリッド経路",
  "caption": "キャリア経路劣化時に動的BGPセッションが自動で通信を切り替えます。",
  "trademark": "Google Cloud Professional Cloud Architect 試験ガイドに基づく構成図解です。Google Cloud、BigQuery、GKE、Cloud Run、Pub/Sub、Dataflow、Cloud Interconnect は Google LLC の商標です。OpenCert Academy は Google LLC と提携していません。",
  "nodes": [
    {
      "id": "onprem",
      "label": "オンプレミスDC",
      "sub": "境界ルーター"
    },
    {
      "id": "ic",
      "label": "Cloud Interconnect",
      "sub": "二重接続"
    },
    {
      "id": "cr",
      "label": "Cloud Router",
      "sub": "動的BGP"
    },
    {
      "id": "vpc",
      "label": "Google Cloud VPC",
      "sub": "リージョンサブネット"
    }
  ],
  "steps": [
    {
      "label": "1. オンプレミス境界ルーター",
      "note": "2台の冗長ルーターが別キャリア回線へピアリングします。",
      "activeNodes": [
        "onprem"
      ]
    },
    {
      "label": "2. Dedicated/Partner Interconnect",
      "note": "公衆網を避け安定した遅延と帯域を確保します。",
      "activeNodes": [
        "ic"
      ]
    },
    {
      "label": "3. Cloud Router BGP交換",
      "note": "オンプレミス経路を学習しVPC経路を動的に広報します。",
      "activeNodes": [
        "cr"
      ]
    },
    {
      "label": "4. プライベートVPC配送",
      "note": "グローバル/リージョン経路で内部ワークロードへ届けます。",
      "activeNodes": [
        "vpc"
      ]
    }
  ]
}
```

## Design dynamic failover across redundant carrier paths

The architect's design:

1. **Data centers**: Dedicated Interconnect at two colocation facilities in Frankfurt and Berlin metros, two connections per metro in different edge availability domains, VLAN attachments to Cloud Routers in `europe-west3` and `europe-west10`, global dynamic routing on the Shared VPC. This follows the documented topology for 99.99 percent.
2. **Factories**: HA VPN from each factory's firewall (two tunnels to the two HA VPN interfaces) registered as spokes in a **Network Connectivity Center** hub, so factories reach Google Cloud directly instead of hairpinning through the data centers.
3. **Other cloud**: Cross-Cloud Interconnect (10 Gbps, redundant) between the acquisition's cloud region and `europe-west3`, with BGP to the other cloud's router.
4. **Routing**: custom advertisements send only Google Cloud prefixes to the factories; on-premises summarizes its ranges.

Creating an HA VPN gateway and Cloud Router for a factory:

```bash
gcloud compute vpn-gateways create havpn-ew3 --network=vpc-prod --region=europe-west3
gcloud compute routers create cr-ew3-vpn --network=vpc-prod --region=europe-west3 --asn=64514
gcloud compute vpn-tunnels create factory17-t0 --region=europe-west3 \
  --vpn-gateway=havpn-ew3 --interface=0 --peer-external-gateway=factory17-gw \
  --peer-external-gateway-interface=0 --router=cr-ew3-vpn --ike-version=2 \
  --shared-secret="<secret-from-secret-manager>"
```

2つ目のトンネルはインターフェース1を使い、両方にBGPセッションを追加します。その後、工場はNCCのハブにスポークとして現れます。

99.99% SLAには別IFの2本HA VPNトンネル、または別エッジ可用性ドメインの冗長Interconnect接続とBGP MEDを利用してください。

:::predict オンプレミスルーターとVPC間で動的BGP経路を交換するGoogle Cloudサービスはどれですか。
Cloud RouterがCloud InterconnectやHA VPN越しにBGPでVPCサブネット経路を動的に交換します。
:::

:::warning 重要SLAで単一のDedicated Interconnect回線だけに頼らない
- **99.99 %の要件に対して1つのInterconnect接続を使うこと。** そのようなSLAはありません。文書化された冗長なトポロジーを使ってください。
- **トンネルが1つだけのHA VPN。** HAのSLAを失います。両方のインターフェースを構成してください。
- **すべての拠点のトラフィックをデータセンター経由で折り返すこと。** レイテンシと負荷が増えます。NCCまたは直接のVPNスポークを使ってください。
- **他のクラウドや買収先との間でIPの範囲が重複すること。** ルーティングが失敗します。早い段階でIPの範囲を計画するか、変換してください。
- **ワークロードがリージョンをまたぐのにリージョナルの動的ルーティングを使うこと。** 一部のリージョンはオンプレミスのルートを学習しません。必要ならグローバルモードを選んでください。
- **クラウド間のエグレスのコストを無視すること。** 大きな転送は請求額を支配することがあります。データの近くで処理してください。
- **ハイブリッドのリンクを監視しないこと。** 劣化した回線は、利用者が苦情を言うまで気づかれません。すべての接続について、BGPセッションの状態、リンクの使用率、パケットロスにアラートを設定してください。
:::

:::exam-lens HA VPN、Interconnect、動的ルーティングでハイブリッドSLAを満たす
- 帯域幅、場所、プライバシー、SLAの要件から、Dedicated Interconnect、Partner Interconnect、Cross-Cloud Interconnect、HA VPNを選ぶ。
- 99.9パーセントと99.99パーセントの可用性のための冗長なトポロジーを設計する。
- Cloud RouterとBGP、動的ルーティングモード、カスタムのアドバタイズを使う。
- 多数の拠点間のハブアンドスポーク接続には、Network Connectivity Centerを使う。

主なポイント:

- Interconnectはプライベートで高帯域幅のリンクを提供する。HA VPNは、冗長化すると99.99 %のSLAを持つ、インターネット越しの暗号化されたリンクを提供する。
- Cross-Cloud Interconnectは、他のクラウドにプライベートに接続する。
- Cloud RouterはBGPでルートを交換する。ルーティングモードとアドバタイズが到達性を制御する。
- Network Connectivity Centerは、多数の拠点とVPCをハブアンドスポークのモデルで接続する。
- 可用性のSLAは、冗長なトポロジーに依存する。
- すべてのハイブリッド接続について、BGPセッション、使用率、ロスを監視し、経路間のフェイルオーバーをテストする。
:::
