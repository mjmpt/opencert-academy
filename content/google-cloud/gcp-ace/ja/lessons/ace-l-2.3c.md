---
id: ace-l-2.3c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.3]
lang: ja
title: "負荷分散、DNS、ハイブリッド接続"
summary: "ロードバランサのタイプを選択し、ヘルスチェックされたバックエンドを作成し、Cloud DNS で名前を公開し、VPN または Interconnect でオンプレミスに接続します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["load balancer"]
  - url: https://cloud.google.com/load-balancing/docs/health-checks
    title: "Health checks overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["health check"]
  - url: https://cloud.google.com/dns/docs/overview
    title: "Cloud DNS overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud dns"]
  - url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
    title: "Cloud VPN overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["ha vpn"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["interconnect"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
ショップの Web 層は、2 つのリージョンのマネージド インスタンス グループで実行されています。世界中の顧客が `shop.retail.example` を利用しており、会社は最も近い健全なリージョンが応答し、TLS がエッジで終端され、内部サービスは VPC 内からのみ到達できるようにしたいと考えています。一方で、データセンターはまず暗号化されたリンクで VPC に接続し、後から専用回線で接続する必要があります。
:::

## ロードバランサ、Cloud DNS、ハイブリッド接続

### Cloud Load Balancing

Google のロードバランサーはマネージド サービスであり、自分で運用する VM ではありません。**トラフィックの種類** (HTTP(S)、TCP/SSL、UDP)、**スコープ** (外部または内部)、**デプロイ範囲** (グローバルまたはリージョン) によって選択します。製品名は役割に応じて、**グローバル外部 Application Load Balancer**、**リージョン内部 Application Load Balancer**、**外部パススルー Network Load Balancer**、**内部パススルー Network Load Balancer** のように命名されています。

| 要件 | 一般的な選択 |
|---|---|
| 公開 Web サイト、HTTP(S)、複数リージョン、単一のエニーキャスト IP | グローバル外部 Application Load Balancer |
| 単一リージョン内の内部サービス間の HTTP(S) | リージョン内部 Application Load Balancer |
| TCP または UDP、クライアント IP の保持、高パフォーマンス | パススルー Network Load Balancer (外部または内部) |
| 非 HTTP 向けの TLS オフロード付き TCP プロキシ | プロキシ Network Load Balancer |

Application Load Balancer の構成要素は、IP アドレスを持つ **転送ルール**、SSL 証明書を持つ **ターゲット HTTPS プロキシ**、ホストやパスでルーティングする **URL マップ**、ヘルスチェック付きの **バックエンド サービス**、およびマネージド インスタンス グループやサーバーレス NEG (Cloud Run)、Cloud Storage バケットなどの **バックエンド** です。グローバル ロードバランサーでは、キャッシュや WAF 保護のために **Cloud CDN** と **Cloud Armor** セキュリティ ポリシーを有効にできます。

### ヘルスチェック

**ヘルスチェック**は、一定間隔でバックエンドのポートとパスを検査します。規定回数の失敗が続くとバックエンドは異常と判定されて新しいトラフィックを受け取らなくなり、回復すると再びプールに戻ります。ヘルスチェック プローブは Google の範囲 `130.211.0.0/22` および `35.191.0.0/16` から送信されるため、ファイアウォール ルールで許可する必要があります。

### Cloud DNS

**Cloud DNS** は Google のネットワーク上で権威 DNS ゾーンをホストします。**パブリック ゾーン**はインターネットからの問い合わせに応答し、**プライベート ゾーン**は選択した VPC ネットワーク内からのみ応答するため、内部サービスの名前に適しています。レコード セットは名前をアドレスに対応付け、SLA とエニーキャスト配信はマネージドで提供されます。**DNS 転送とピアリング**により、VPC からオンプレミス名を解決したりゾーンを共有したりできます。

### ハイブリッド接続

| オプション | 概要 | 用途 |
|---|---|---|
| HA VPN | インターネット経由の IPsec トンネル (2 本のトンネル構成で 99.99% の SLA) | 迅速、暗号化済み、中程度の帯域幅 |
| Dedicated Interconnect | コロケーション施設での直接の物理接続 | 高帯域幅、低遅延 (相互接続を自社で管理) |
| Partner Interconnect | サービス プロバイダー経由の接続 | Google の施設へ直接接続できない場合 |
| Cross-Cloud Interconnect | 他のクラウド プロバイダーへのリンク | マルチクラウド |

すべて **Cloud Router** を使用し、**BGP** 経由でオンプレミス ルーターとルートを交換するため、ルートは自動的に更新されます。Dedicated Interconnect と Partner Interconnect はデフォルトでは暗号化されないため、暗号化が必要な場合は MACsec または Interconnect 上の HA VPN を組み合わせます。

**VPC ネットワーク ピアリング**は 2 つの VPC をプライベートに接続します。ピアリングは推移的ではなく、IP 範囲は重複してはなりません。**共有 VPC** は、ホスト プロジェクトからサービス プロジェクトへ 1 つのネットワークを共有します (レッスン 3.3)。

## 外部・オンプレミス通信をルーティングする

`europe-west4` の既存マネージド インスタンス グループ `web-mig` の前面にグローバル外部 Application Load Balancer を作成します。

```bash
gcloud compute health-checks create http web-hc --port=8080 --request-path=/healthz

gcloud compute backend-services create web-be --global \
  --load-balancing-scheme=EXTERNAL_MANAGED --protocol=HTTP --health-checks=web-hc
gcloud compute backend-services add-backend web-be --global \
  --instance-group=web-mig --instance-group-region=europe-west4

gcloud compute url-maps create web-map --default-service=web-be
gcloud compute ssl-certificates create web-cert --domains=shop.retail.example --global
gcloud compute target-https-proxies create web-proxy --url-map=web-map --ssl-certificates=web-cert
gcloud compute addresses create web-ip --global
gcloud compute forwarding-rules create web-fr --global \
  --load-balancing-scheme=EXTERNAL_MANAGED --network-tier=PREMIUM \
  --address=web-ip --target-https-proxy=web-proxy --ports=443
```

Cloud DNS でアドレスに名前を指定します。

```bash
gcloud dns managed-zones create retail-zone --dns-name=retail.example. --description="public zone"
gcloud dns record-sets create shop.retail.example. --zone=retail-zone --type=A --ttl=300 \
  --rrdatas=$(gcloud compute addresses describe web-ip --global --format="value(address)")
```

2 つのトンネルと BGP 用の Cloud Router を備えたデータセンターへの HA VPN を作成します。

```bash
gcloud compute vpn-gateways create ha-gw --network=retail-vpc --region=europe-west4
gcloud compute routers create vpn-router --network=retail-vpc --region=europe-west4 --asn=64514
gcloud compute external-vpn-gateways create onprem-gw --interfaces=0=203.0.113.10,1=203.0.113.11
gcloud compute vpn-tunnels create tun0 --region=europe-west4 --vpn-gateway=ha-gw --interface=0 \
  --peer-external-gateway=onprem-gw --peer-external-gateway-interface=0 \
  --shared-secret="$SECRET" --router=vpn-router --ike-version=2
```

インターフェイス 1 上の 2 番目のトンネルによってペアが完成し、ルーター上の BGP セッションがルートを交換します。共有シークレットには Secret Manager を使用します。

### ハイブリッド リンクの意思決定ガイド

| 状況 | 選択 |
|---|---|
| 今週中に暗号化された接続が必要 | HA VPN |
| 継続的なマルチギガビット トラフィック、低遅延 | Dedicated Interconnect |
| Google 拠点の近くにコロケーション設備がない | Partner Interconnect |
| Google Cloud 上の 2 つの VPC | VPC ピアリングまたは共有 VPC |

### プレミアムおよびスタンダード ネットワーク ティア

ユーザーと Google 間のトラフィックは、大部分を Google のバックボーン経由で運ぶこと (プレミアム ティア) も、オリジン リージョン近くで Google のネットワークを出てパブリック インターネットを通過させること (スタンダード ティア) もできます。プレミアムはデフォルトであり、単一のエニーキャスト アドレスによるグローバル ロード バランシングに必須です。スタンダード ティアは安価で、遠方のユーザーへの遅延があまり問題にならないリージョン サービスに適しています。ティアは IP アドレスまたは転送ルールで選択し、「リージョン内の内部ツールの最低コスト」に言及する試験問題はスタンダード ティアを、「世界中で最低の遅延」はプレミアム ティアを指している可能性が高いです。

### フロントエンドの保護

バックエンド サービスに **Cloud Armor** セキュリティ ポリシーをアタッチして、IP 範囲、国、または事前構成された WAF ルール セットでフィルタリングし、悪意あるクライアントをレート制限します。更新作業を不要にするため **Google マネージド証明書** を使用し、2 つ目の転送ルールまたは URL マップのリダイレクトで HTTP から HTTPS へのリダイレクトを設定します。プライベート サービス向けの **内部 Application Load Balancer** は、そのリージョンにプロキシ専用サブネットを必要とし、ロードバランサーが動作する前に作成しておく必要があります。よくあるミスは、内部ロードバランサーを作成した後に正常なバックエンドが 0 件と表示され、ヘルスチェック用ファイアウォール ルールやプロキシ専用サブネットの作成漏れに気づかないことです。

### 内部と外部の名前解決

Cloud DNS のプライベート DNS ゾーンは VPC ネットワークに関連付けられるため、`db.internal.retail.example` は内部でのみ名前解決されます。Google Cloud からオンプレミスの名前を解決するには、`corp.example` へのクエリを VPN または Interconnect 経由でオンプレミスの DNS サーバーへ送信する **転送ゾーン** を作成します。オンプレミスのホストが Google Cloud のプライベート名を解決できるようにするには、クエリ先の内部アドレスを提供する **受信サーバー ポリシー** を作成します。また、移行や切り替え前にはクライアントが変更をすぐ認識できるよう、1 日前などに TTL を 60 秒程度へ低く設定しておきます。

## 運用上の注意点

- **ヘルスチェック用ファイアウォール ルールを忘れること。** ロードバランサーが正常なバックエンドなしと報告します。
- **非 HTTP トラフィックに HTTP(S) ロードバランサーを選ぶこと。** TCP または UDP には Network Load Balancer を使用してください。
- **VPC ピアリングが推移的だと思い込むこと。** 各ペアを個別にピアリングするか、ハブ構成を使用してください。
- **単一の VPN トンネルだけで構成すること。** 99.99% の SLA を満たすには両側に冗長性を持つ HA 構成が必要です。
- **Interconnect トラフィックが自動で暗号化されていると思い込むこと。** MACsec またはオーバーレイ VPN を追加してください。
- **マネージド証明書の発行待ちで止まること。** Google マネージド証明書は DNS がロードバランサーを指した後にプロビジョニングされます。

:::warning load balancerのscopeとprotocolをclientの場所・要件に合わせる
URL mapとCloud Armor WAFを使ったglobal HTTP/HTTPS routingには**external Application Load Balancer**を選びます。private VPC内のHTTP workloadには**regional internal Application Load Balancer**を使います。client側でsource IPを維持する必要がある場合や、HTTP以外のTCP/UDP protocolを使う場合は**passthrough Network Load Balancer**を選びます。
:::

:::predict オンプレミスのdata centerからGoogle Cloud VPCへ、public internet経由で暗号化したprivate接続を2時間以内に用意し、pilot testを行う必要があります。最も早く導入できるhybrid接続はどれですか。
**Cloud VPN** (HA VPN)ならpublic internet上にIPsec tunnelを使い、数分でdeployできます。高帯域、低latency、安定したprivate circuitが必要で、provisionに時間をかけられる場合に**Cloud Interconnect** (DedicatedまたはPartner)を使います。
:::

**Cloud DNS** private zoneは許可されたVPC networkだけにattachされていることを確認します。また、healthy backendが不必要に`UNHEALTHY`にならないよう、**health check** firewall ruleでGoogle Cloud probe range (`35.191.0.0/16`、`130.211.0.0/22`) を許可します。

:::exam-lens 試験で問われるポイント
- プロトコル、スコープ、クライアント IP 保持の要件からロードバランサーを選択します。
- HTTP(S) ロードバランサーの構成要素とヘルスチェックの仕組みを説明します。
- パブリックまたはプライベートの Cloud DNS ゾーンを選択します。
- HA VPN、Dedicated Interconnect、Partner Interconnect から適切な接続方式を選びます。
- ピアリングは推移的ではなく、IP 範囲が重複できないことを理解します。
:::
