---
id: pcse-l-2.3
exam: gcp-pcse
exam_version: English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)
objective_ids:
- pcse-2.3
lang: ja
title: プライベート接続の確立
summary: Private Google Access、Private Service Connect、HA VPN、Cloud Interconnect、Cloud NATを使用して、VPC、Google API、オンプレミスデータセンター間のプライベート接続を設計します。
origin: ai-draft
sources:
- url: https://cloud.google.com/vpc/docs/private-google-access
  title: Private Google Access (Google Cloud)
  checked: 2026-12-08
  expect:
  - private google access
- url: https://cloud.google.com/vpc/docs/private-service-connect
  title: Private Service Connect (Google Cloud)
  checked: 2026-12-08
  expect:
  - private service connect
- url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
  title: Cloud VPN overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - ha vpn
- url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
  title: Cloud Interconnect overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - cloud interconnect
- url: https://cloud.google.com/nat/docs/overview
  title: Cloud NAT overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - cloud nat
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
ある保険会社が、厳格なコンプライアンス要件の下で基幹の保険金請求ワークロードをGoogle Cloudに移行しています。要件は次のとおりです。パブリックIPアドレスを持つワークロードをゼロにすること、企業データセンターとGoogle Cloud間のすべてのトラフィックを暗号化かつ冗長化すること、オンプレミスのバッチジョブがパブリックインターネットを経由せずにBigQueryへクエリを実行できるようにすること、別のGoogle Cloud組織でホストされている外部パートナーのSaaS課金エンジンをVPCピアリングなしでプライベートに利用すること、そして内部VMがOSセキュリティパッチをダウンロードするための制御されたアウトバウンドアクセスを依然として確保することです。各フローに最適なプライベート接続パターンを選択して構成する必要があります。
:::

## 押さえておくべきこと

### VPCとGoogle API間のプライベート接続

デフォルトでは、外部IPアドレスを持たないVMは、プライベートアクセスが有効になっていない限りGoogle API（`storage.googleapis.com`、`bigquery.googleapis.com`）に到達できません。

- **Private Google Access（PGA）**: **サブネットごと**に有効にします（`--enable-private-ip-google-access`）。内部IPアドレスのみを持つVMが、Googleのネットワークから外に出ることなく、Googleの内部ルーティングを使用してGoogle APIおよびサービスに到達できるようにします。トラフィックは`private.googleapis.com`（`199.36.153.8/30`、ほとんどのGoogle APIをカバー）または`restricted.googleapis.com`（`199.36.153.4/30`、VPC Service ControlsでサポートされているAPIのみをカバー）に向かいます。
- **オンプレミスホスト向けPrivate Google Access**: Cloud Router経由のBGPで`199.36.153.8/30`（`private.googleapis.com`）または`199.36.153.4/30`（`restricted.googleapis.com`）を広報し、オンプレミスのDNSフォワーダーが`*.googleapis.com`をそれらの仮想IP範囲に解決するよう構成することで、Cloud VPNまたはCloud Interconnect経由で接続されたオンプレミスサーバーがGoogle APIにプライベートに到達できるようにします。
- **Restricted Google Access**: VPC Service Controls境界と組み合わせて`restricted.googleapis.com`（`199.36.153.4/30`）を特別に使用し、VMもオンプレミスホストもサポート外のGoogle APIやコンシューマー向けGoogleサービスに到達できないようにします。

### Private Service Connect（PSC）

**Private Service Connect（PSC）**は、**独自のVPC内の内部IPアドレス**を使用してプライベートなサービス指向接続を作成し、VPC Network Peeringの制限（IP範囲の重複、ルーティングテーブルの共有、非推移性など）を回避します。

- **Google API用PSCエンドポイント**: 独自のRFC 1918サブネットから内部IP（例: `10.50.0.10`）をデプロイし、`all-apis`または`vpc-sc`サービスバンドルにバインドします。Private Google Accessが使用する共有の`199.36.153.x` VIPとは異なり、PSCエンドポイントは独自のプライベートIPを使用し、カスタムプライベートDNSゾーン（`p.googleapis.com`）をサポートし、`199.36.153.0/24`を広報することなくCloud VPN、Interconnect、およびピアリングされたネットワーク全体からクリーンに到達できます。
- **公開サービス用PSC（プロデューサー -> コンシューマー）**: SaaSパートナーまたは社内プラットフォームチームが**Service Attachment**を介して内部ロードバランサーの背後にサービスを公開し、コンシューマーはPSCエンドポイントまたはPSCバックエンド経由で自分のVPCからそれに接続します。プロデューサーVPCとコンシューマーVPCの**IPサブネットが重複している**場合や**異なる組織**に属している場合でも、PSCは透過的にNAT変換を処理し、VPC全体を公開することなく単方向（コンシューマー開始）のアクセスを提供します。

### データセンターとVPC間のハイブリッド接続と暗号化

企業データセンターをGoogle Cloudにプライベート接続するには、主に2つのサービスを使用します。

- **HA VPN**: **Cloud Router**上でBGPを使用して冗長なピアVPNゲートウェイに接続されたCloud VPNゲートウェイ上の**2つの冗長インターフェース**で適切に構成された場合、**99.99%のSLA**で裏付けられたIPsec VPNソリューションです。HA VPNは転送中のすべてのトラフィックをIPsec（複数トンネルにわたり1トンネルあたり最大3 Gbps）で暗号化し、暗号化オーバーレイとしてパブリックインターネットを通過します。
- **Cloud Interconnect**: パブリックインターネットをバイパスして、より高い帯域幅（10 Gbps / 100 GbpsのDedicated Interconnect、または50 Mbps〜50 GbpsのPartner Interconnect）と低レイテンシを実現する専用の物理プライベート接続を提供します。
- **Cloud Interconnectの暗号化**: 標準のCloud Interconnectトラフィックは、デフォルトではIPsec暗号化なしでプライベートファイバーを通過します。規制により物理回線上の転送中の暗号化が求められる場合は、**MACsec for Cloud Interconnect**（Dedicated Interconnect上のリンク層暗号化）または**HA VPN over Cloud Interconnect**（エンドツーエンドの暗号化ハイブリッドルーティングのためにプライベートInterconnect VLANアタッチメント内で伝送されるIPsecトンネル）のいずれかを選択してください。

### Cloud NATによるアウトバウンド接続

Compute Engine VMまたはGKEプライベートノードに**外部IPアドレスがない**場合、外部のインターネットエンドポイント（OSアップデートミラーやサードパーティの決済Webhookなど）へのアウトバウンド接続を開始できません。

**Cloud NAT**は、Googleの仮想ネットワーキングスタック上で実行されるマネージド型、ソフトウェア定義の分散NATサービスです（単一のプロキシVMのボトルネックはありません）。

- **要請されていないトラフィックに対してアウトバウンドのみ**: Cloud NATはアウトバウンド接続のためにプライベート送信元IPを外部NAT IPアドレスに変換し、**確立された戻りパケットのみ**を内部に許可します。インターネット上の外部ホストがCloud NATの背後にあるVMへインバウンド接続を**開始することはできません**。
- **リージョナルおよびVPC/サブネット単位**: リージョナルCloud Router上でCloud NATを構成し、そのリージョン内のすべてのサブネットまたは選択したサブネットをカバーします。
- **セキュリティの整合**: レイヤー7のFQDNフィルタリングも必要な場合は、Cloud NATをVPCファイアウォールのエグレスルールまたは**Secure Web Proxy**と組み合わせます（Cloud NATはL3/L4アドレス変換であり、L7 URLフィルターではない点に注意してください）。

### プライベート接続オプションの比較

| 接続要件 | 推奨サービス | 転送中の暗号化 | 重複CIDRへの対応 |
|---|---|---|---|
| パブリックIPなしのVM -> Google API（シンプル） | Private Google Access（サブネット設定） | Googleバックボーン上のTLS | 該当なし（`199.36.153.x` VIPを使用） |
| VMまたはオンプレミス -> カスタムプライベートIPでのGoogle API | Private Service Connect（`vpc-sc` / `all-apis`） | Googleバックボーン上のTLS | 対応 |
| 外部SaaSパートナーまたは組織間マイクロサービス | Private Service Connect（Service Attachment） | プライベートルート上のアプリTLS | 対応（PSC境界でのNAT） |
| インターネット経由の暗号化ハイブリッド接続 | HA VPN（2インターフェース + Cloud Router BGP） | IPsec（99.99% SLA） | 非対応（ルーティング接続のため重複回避） |
| 高帯域幅プライベートハイブリッドリンク + 暗号化 | HA VPN over Cloud Interconnect または MACsec | IPsec または MACsec | 非対応（ルーティング接続のため重複回避） |
| アウトバウンドインターネットアクセスが必要なプライベートVM | Cloud NAT | アプリケーションレベル（TLS） | 該当なし（アウトバウンドSNAT） |

## 実際の仕組み

保険会社のアーキテクチャにおけるすべてのフローに対してプライベート接続を構成します。

まず、プライベートVM用のリージョナルサブネットで**Private Google Access**を有効にするか、さらに良い方法として、`claims-vpc`内に`vpc-sc`バンドルにバインドされた**Private Service Connect**エンドポイントを作成し、VMとオンプレミスバッチジョブの両方がVPC Service Controls境界内の内部`10.20.0.5` IPを使用できるようにします。

```bash
# Reserve an internal IP address for the Private Service Connect endpoint
gcloud compute addresses create psc-google-apis-ip \
  --region=us-central1 \
  --subnet=claims-subnet \
  --addresses=10.20.0.5 \
  --purpose=PRIVATE_SERVICE_CONNECT \
  --project=prod-claims-01

# Create the PSC forwarding rule targeting the vpc-sc API bundle
gcloud compute forwarding-rules create psc-vpcsc-endpoint \
  --global \
  --network=claims-vpc \
  --address=psc-google-apis-ip \
  --target-google-apis-bundle=vpc-sc \
  --project=prod-claims-01
```

`*.googleapis.com`をCNAMEで`psc-vpcsc-endpoint.p.googleapis.com`（`10.20.0.5`）に向けるプライベートCloud DNSゾーン（`googleapis.com`）を構成し、オンプレミスのDNSフォワーダーが`*.googleapis.com`のクエリをCloud DNSインバウンドフォワーディングIPに転送するよう設定します。

2番目に、公開されたService Attachment URIをターゲットとする**PSCエンドポイント**を使用して、外部パートナーの課金サービスをプライベートに利用します（VPCピアリングとIP重複を完全に回避します）。

```bash
# Reserve an internal IP for the partner billing PSC endpoint
gcloud compute addresses create psc-partner-billing-ip \
  --region=us-central1 \
  --subnet=claims-subnet \
  --addresses=10.20.0.25 \
  --project=prod-claims-01

# Connect to the partner's published Service Attachment
gcloud compute forwarding-rules create psc-partner-billing \
  --region=us-central1 \
  --network=claims-vpc \
  --address=psc-partner-billing-ip \
  --target-service-attachment=projects/partner-billing-prod/regions/us-central1/serviceAttachments/billing-sa \
  --project=prod-claims-01
```

3番目に、Cloud Router BGPで**HA VPN over Cloud Interconnect**（またはファイバーなしで開始する場合はデュアルインターフェースの**HA VPN**）を構成し、すべてのハイブリッドトラフィックがエンドツーエンドで暗号化され、高可用性を達成できるようにします。

4番目に、プライベートVMが外部IPなしでOSパッチを取得できるよう、リージョナルの**Cloud Router**と**Cloud NAT**ゲートウェイを作成します。

```bash
# Create a Cloud Router for NAT in us-central1
gcloud compute routers create nat-router-central \
  --network=claims-vpc \
  --region=us-central1 \
  --project=prod-claims-01

# Create a Cloud NAT configuration for all subnets in us-central1
gcloud compute routers nats create claims-cloud-nat \
  --router=nat-router-central \
  --region=us-central1 \
  --nat-all-subnet-ip-ranges \
  --auto-allocate-nat-external-ips \
  --enable-logging \
  --project=prod-claims-01
```

監査のためにアウトバウンド接続変換とドロップされたパケットがCloud Loggingに表示されるよう、Cloud NATロギング（`--enable-logging`）を有効にします。

:::predict claimsのバッチホストは、Cloud Routerが`199.36.153.4/30`を広報しVPNも正常であるにもかかわらず、`bigquery.googleapis.com`をパブリックアドレスに解決します。管理者が最初に確認すべき証拠は何ですか。また、観測された障害に合う修正は何ですか。
オンプレミスのDNS転送経路と返されたアドレスを確認します。経路広報から制限付きVIP範囲への経路が存在することは分かりますが、DNS応答は変わりません。承認済みの転送ルールを構成してAPI名が制限付きVIPに解決されるようにし、ホストがその応答を受け取り、既存のハイブリッド経路を通じてAPIに到達できることを確認します。
:::

```oca-lab
{
  "id": "pcse-l-2-3-claims-private-path",
  "type": "branch",
  "title": "保険金請求データ経路のトラブルシューティング",
  "prompt": "記録されたフローの証拠を使い、安全なプライベート接続の修正を選択してください。",
  "start": "api-dns",
  "nodes": {
    "api-dns": {
      "prompt": "データセンターのバッチホストではHA VPNが正常で、Cloud Routerは199.36.153.4/30を広報しています。bigquery.googleapis.comの名前解決結果はパブリックアドレスです。管理者は次に何を確認すべきですか。",
      "choices": [
        {
          "label": "オンプレミスのDNS転送経路を調べ、承認済みのGoogle API名前解決を制限付きVIPに向けて構成する。",
          "next": "partner-service",
          "verdict": "best",
          "outcome": "経路と名前解決を別々の制御として確認します。",
          "explain": "観測されたパブリック応答はDNS構成に問題があることを示します。既存のBGP経路はDNS応答を書き換えません。まず転送を修正し、その後プライベートな応答とAPI経路を確認します。"
        },
        {
          "label": "ホストがパブリックアドレスに解決しているため、冗長VPNをCloud NATに置き換える。",
          "verdict": "avoid",
          "outcome": "名前解決を直さずにプライベートハイブリッド経路を破棄することになります。",
          "explain": "Cloud NATは、対応するGoogle Cloudワークロードのアウトバウンド変換を提供します。オンプレミスのDNSを修復する機能も、必要なハイブリッドAPI経路を提供する機能もありません。正常なVPNを維持してDNSを調査してください。"
        }
      ]
    },
    "partner-service": {
      "prompt": "パートナーの課金サービスはサービスアタッチメント経由で公開されています。コンシューマーとプロデューサーはどちらも10.40.0.0/16を使用し、コンシューマーが必要とするのはこのサービスだけです。チームはどの設計を検討すべきですか。",
      "choices": [
        {
          "label": "全面的なVPCピアリング接続を作成し、テスト前にパートナーへアドレスの再割り当てを依頼する。",
          "verdict": "avoid",
          "outcome": "既知のアドレス重複があるのに、単一サービスに広範なルーティング関係を提案しています。",
          "explain": "アドレス範囲が重複しているため通常のピアリングは適さず、コンシューマーが必要とするのは広範なネットワーク到達性ではなく公開された単一サービスです。サービス範囲を限定してください。"
        },
        {
          "label": "コンシューマーに公開済みアタッチメント向けのPrivate Service Connectエンドポイントを使わせ、承認済みのサービス接続を検証する。",
          "verdict": "best",
          "outcome": "コンシューマーはアドレス重複をまたいでサービス限定のプライベートアクセスを得ます。",
          "explain": "Private Service Connectは公開サービスへのコンシューマーアクセス向けに設計されており、サービス境界で重複するアドレス範囲を処理できます。アプリケーションを切り替える前にエンドポイントとプロデューサーの承認を検証してください。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **Private Google AccessやPSCを使用する際に`*.googleapis.com`のDNSオーバーライドを忘れること。** サブネットでPrivate Google Accessを有効にしたり、Cloud Router経由で`199.36.153.4/30`を広報したりしても、VMやオンプレミスホストが依然として`storage.googleapis.com`をパブリックGoogle IPに解決していれば意味がありません。必ずCloud DNSプライベートゾーン（`199.36.153.4/30`またはPSCエンドポイントIP）を構成してください。
- **Cloud Interconnectがデフォルトで暗号化されていると想定すること。** DedicatedおよびPartner Interconnectは暗号化されたIPsecトンネルではなくプライベート回線上でトラフィックを伝送します。回線上の転送中の暗号化が必須な場合は、必ず**HA VPN over Cloud Interconnect**または**MACsec**を追加してください。
- **外部SaaSパートナーサービスを利用するためにVPC Network Peeringを使用すること。** ピアリングはIPサブネットが重複すると失敗し、双方のサブネットルートを全面的に公開し、ピアリング数の上限を消費します。代わりに**Private Service Connect**を使用してください。
- **Cloud NATをインバウンドファイアウォールやL7 URLプロキシとして扱うこと。** Cloud NATはアウトバウンドSNATを実行し、確立されたフローの戻りトラフィックのみを許可します。URLやホスト名による宛先フィルタリングは行いません。L7エグレス制御にはファイアウォールエグレスルールまたはSecure Web Proxyと組み合わせてください。
- **1つのHA VPNトンネルまたは静的ルーティングのみを構成すること。** HA VPNの99.99% SLAには、Cloud Router上の動的**BGP**ルーティングを使用して冗長なピアゲートウェイに接続された**両方**のインターフェース（`0`と`1`）が必要です。
:::

:::exam-lens 試験のポイント
- **Private Google Access**、**Restricted Google Access（`199.36.153.4/30`）**、および**オンプレミスホスト向けPrivate Google Access**の仕組み（BGP広報 + DNS名前解決を含む）を把握する。
- 重複するCIDRや異なる組織間で公開されたサービスを利用する場合や、独自のプライベートVPC IP経由でGoogle API（`vpc-sc` / `all-apis`）にアクセスする場合は、**Private Service Connect（PSC）**を選択する。
- **HA VPN**（99.99% SLA、IPsec）、**Cloud Interconnect**（専用帯域幅）、および高帯域幅のプライベート接続とリンク/ペイロード暗号化の両方が求められる場合の**HA VPN over Cloud Interconnect**または**MACsec**を選択する。
- 要請されていないインバウンド接続を受け入れることなく、外部IPを持たないプライベートVMが（パッチ適用や外部APIのために）アウトバウンド接続を開始できるようにするには、**Cloud NAT**を使用する。
:::

## まとめ

- Private Google Access（サブネット単位）とRestricted Google Access（`199.36.153.4/30`）により、プライベートVMとオンプレミスホストはパブリックインターネットへ出ることなくGoogle APIを呼び出せます。
- Private Service ConnectはGoogle APIバンドル（`vpc-sc`、`all-apis`）や外部公開サービスを独自のVPC内のプライベートIPにマッピングし、CIDR重複やVPCピアリングの乱立を排除します。
- HA VPNはインターネット上またはCloud Interconnect VLANアタッチメント上で99.99% SLAのIPsec暗号化を提供し、MACsecはDedicated Interconnectリンクをレイヤー2で暗号化します。
- Cloud NATは、VMをインバウンドのインターネットトラフィックに晒すことなく、プライベートコンピュートワークロード向けにマネージド型のアウトバウンド専用SNATを提供します。
