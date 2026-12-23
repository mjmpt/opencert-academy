---
id: pca-l-2.1c
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.1]
lang: ja
title: "ロードバランシングと、クラウドに隣接するサービスへのアクセス"
summary: "インターネット、内部、ハイブリッドのバックエンドに対してCloud Load Balancingを構成する方法を説明します。サーバーレスとGKEのバックエンド、Cloud CDN、Google APIとパートナーのサービスへのプライベートアクセスを扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview"
    checked: 2026-11-24
    expect: ["load balancer"]
  - url: https://cloud.google.com/vpc/docs/private-service-connect
    title: "Private Service Connect"
    checked: 2026-11-24
    expect: ["private service connect"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run"
    checked: 2026-11-24
    expect: ["cloud run"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview"
    checked: 2026-11-24
    expect: ["gke"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief マルチリージョンAPIでグローバル外部LBと内部LBを使い分ける
スポーツ配信の会社は、30か国の視聴者にWebサイトとAPIを提供しています。動画プレーヤーのAPIは2つのリージョンのGKE上で動いています。アカウントのサービスはCloud Run上で動いています。古い購読システムはまだオンプレミスで動いています。試合の統計は、パートナーのサービスから来ます。南アメリカの視聴者は、ページの読み込みが遅いと苦情を言っています。オンプレミスのシステムは、パブリックに公開せずには、クラウドのフロントエンドから到達できません。セキュリティチームは、WAFのルールを1か所で強制したいと考えています。アーキテクトは、これらすべてのバックエンドについて、ロードバランシングとプライベートアクセスを構成しなければなりません。
:::

## 外部・内部・パススルー・プロキシ各ロードバランサーを構成する

### グローバル外部Application Load Balancer

**グローバル外部Application Load Balancer**は、世界中で1つのanycast IPアドレスを提供します。リクエストは、最も近いエッジの拠点でGoogleのネットワークに入ります。TLSはそこで終端でき、ロードバランサは最も近い正常なバックエンドへ振り分けます。次の機能をサポートします。

- **URLマップ**: ホストとパスによる振り分け（`/api/*`をGKEへ、`/account/*`をCloud Runへ、静的なコンテンツをバケットへ）。
- インスタンスグループとネットワークエンドポイントグループ（NEG）向けの**バックエンドサービス**、Cloud Storage向けの**バックエンドバケット**。
- エッジでの**Cloud CDN**のキャッシュ。バックエンドごとに、キャッシュキーとTTLを設定できます。
- WAF、レート制限、ボットのルールのための**Google Cloud Armor**のセキュリティポリシー。
- マネージドTLS証明書と、多数のドメインに対するCertificate Manager。

### ネットワークエンドポイントグループ

NEGは、ロードバランサをさまざまな種類のバックエンドに接続します。

| NEGの種類 | バックエンド |
|---|---|
| ゾーナルNEG | GKEのポッド（コンテナネイティブのロードバランシング）またはVMのエンドポイント |
| サーバーレスNEG | Cloud Runのサービス、Cloud Run functions、App Engine |
| ハイブリッド接続NEG | オンプレミスまたは他のクラウドにあるIPとポートのエンドポイント。InterconnectまたはVPN経由で到達 |
| インターネットNEG | インターネット上の外部バックエンド |
| Private Service Connect NEG | PSC経由で到達する公開されたサービスまたはGoogle API |

ゾーナルNEGを使うコンテナネイティブのロードバランシングは、トラフィックをノードではなく直接ポッドに送ります。これにより、レイテンシとヘルスチェックが改善されます。

### 内部とリージョナルの選択肢

- **内部Application Load Balancer**は、内部のサービスの間のHTTPに使います。リージョナルでも、リージョンをまたぐ構成でも可能です。
- **内部パススルー型Network Load Balancer**は、VPC内のTCPとUDPに使います。クライアントのIPを保持します。
- **リージョナル外部Application Load Balancer**は、トラフィックと終端をひとつのリージョンに留めなければならない場合に使います。たとえばデータの所在地の要件です。

### Googleとパートナーのサービスへのプライベートアクセス

- **Private Google Access**は、内部のVMがGoogle APIに到達できるようにします。
- **Private Service Connectエンドポイント**は、Google APIに対して（サポートされるすべてのAPIに1つの内部IP）、また、統計の提供者など、パートナーの**公開されたサービス**に対して、ネットワークをピアリングせずに使えます。
- **プライベートサービスアクセス**（ピアリングに基づく接続）は、PSCを使わない場合に、Cloud SQLのプライベートIPのような一部のGoogleが管理するサービスに使えます。

### パフォーマンスの機能

Cloud CDNでエッジから配信すること、HTTP/2とHTTP/3（QUIC）を有効にすること、バックエンドを利用者の近くのリージョンに置くことは、レイテンシを下げます。ロードバランサの**レイテンシベースのルーティング**は、利用者を、余力のある最も近いバックエンドへ送ります。**外れ値の検出**は、故障しているエンドポイントへのトラフィック送信を止めます。

### URLマップの設計

URLマップには、多くの設計上の判断が現れるので、APIのように計画してください。パスをバックエンドとキャッシュの動作でグループ化し、製品または対象の利用者ごとに1つのホストを保ち、既定と異なるCloud Armorのルールが必要なパスを決めます。高度な場合には、**パスマッチャー**と**ルートルール**を使います。たとえば、カナリアのバックエンドへのヘッダーに基づく振り分け、リクエストとレスポンスのヘッダーの変更、HTTPからHTTPSへのリダイレクト、移行中に2つのバックエンドサービスの間で重みによってトラフィックを分割する、といった場合です。すべてのルーティングの変更がレビューされるように、URLマップはTerraformで管理してください。

## Private Service Connectでクラウド隣接サービスへ接続する

アーキテクトの構成は次のとおりです。

1. **1つのグローバル外部Application Load Balancer**。ドメインは`watch.example.com`で、Googleがマネージドする証明書を使います。
2. **URLマップ**:
   - `/api/player/*`は、`us-east1`と`southamerica-east1`のGKEクラスタからの、ゾーナルNEGを持つバックエンドサービスへ。
   - `/account/*`は、Cloud Runのアカウントサービス向けのサーバーレスNEGへ。両方のリージョンにデプロイします。
   - `/static/*`は、Cloud CDNを備えたバックエンドバケットへ。
   - `/subscriptions/*`は、Interconnect経由でオンプレミスの購読システムを指すハイブリッド接続NEGへ。
3. **Cloud Armor**のポリシーを、すべてのバックエンドサービスに適用します。事前構成のWAFルールを使い、`/account/login`に対してIPごとのレート制限をかけます。
4. **パートナーの統計**: GKEのVPC内のPSCエンドポイントが、パートナーの公開されたサービスにプライベートに到達します。

サーバーレスNEGを作成し、バックエンドサービスに追加する:

```bash
gcloud compute network-endpoint-groups create neg-account-sae1 \
  --region=southamerica-east1 --network-endpoint-type=serverless \
  --cloud-run-service=account-svc
gcloud compute backend-services create be-account --global \
  --load-balancing-scheme=EXTERNAL_MANAGED
gcloud compute backend-services add-backend be-account --global \
  --network-endpoint-group=neg-account-sae1 \
  --network-endpoint-group-region=southamerica-east1
```

`southamerica-east1`のバックエンドを追加したところ、ブラジルの視聴者のページ読み込み時間は、2.4秒から0.9秒に短縮されました。リクエストが北米へ行かなくなったからです。

### ヘルスチェックとフェイルオーバー

すべてのバックエンドサービスには、アプリケーションを反映したヘルスチェックが必要です。たとえば、サービスとその重要な依存先を検証するHTTPのパスです。ロードバランサは、正常でないエンドポイントへのトラフィック送信を止め、利用者を次に近い正常なリージョンへ移します。ハイブリッドのNEGでは、ヘルスチェックはInterconnectを経由して届くため、オンプレミスのファイアウォールで許可しておく必要があります。

TCPポート疎通だけでなく実アプリの準備状態を返すHTTP(S)ヘルスチェックを設定してください。

:::predict グローバル外部Application LBより内部Application LBを選ぶべき場面はいつですか。
クライアントがVPCまたは接続済みハイブリッド網内に限定され、通信をプライベートに保つ必要がある場合です。
:::

:::warning 古いTLSポリシーや自己管理証明書で外部TLS終端しない
- **グローバルな利用者に対して1つのリージョンだけを使うこと。** レイテンシが悪化します。グローバルのロードバランサの背後に、利用者の近くのバックエンドを追加してください。
- **オンプレミスのシステムをパブリックIPで公開すること。** プライベートな接続を介したハイブリッドNEGを使ってください。
- **コンテナネイティブのロードバランシングが使えるのに、GKEにインスタンスグループのバックエンドを使うこと。** ホップが増え、ヘルスチェックが弱くなります。NEGを使ってください。
- **キャッシュキーの計画がないCloud CDN。** パーソナライズされた応答が、全員に対してキャッシュされる可能性があります。キャッシュのモードとキーを慎重に構成してください。
- **1つのサービスを使うためにパートナーとピアリングすること。** Private Service Connectを使ってください。
- **ファイアウォールでブロックされたヘルスチェック。** ハイブリッドのバックエンドを含め、Googleのヘルスチェックの範囲を許可してください。
- **多数のドメインの証明書についての計画がないこと。** 期限切れや欠けている証明書は、サイトを壊します。すべてのホスト名に、Googleがマネージドする証明書またはCertificate Managerのマップを使ってください。
:::

:::exam-lens LBのスコープ、レイヤー、SSL終端をワークロードに合わせる
- URLマップ、バックエンドサービス、バックエンドバケット、Cloud CDNを使い、グローバル外部Application Load Balancerを構成する。
- GKE、サーバーレス、ハイブリッド、インターネット、PSCのバックエンドに対して、NEGの種類を選ぶ。
- トラフィックをプライベートまたはリージョン内に留めなければならない場合に、内部またはリージョナルのロードバランサを選ぶ。
- クラウドに隣接するサービスには、Private Google Access、PSC、プライベートサービスアクセスを使う。

主なポイント:

- 1つのanycast IP、エッジでのTLS、URLマップが、Webアプリの入口としてグローバルのApplication Load Balancerを位置づける。
- NEGは、GKEのポッド、サーバーレスのサービス、オンプレミスのエンドポイント、公開されたサービスを接続する。
- Cloud CDNと近くのバックエンドはレイテンシを下げる。Cloud Armorはすべてのバックエンドを保護する。
- 内部とリージョナルのロードバランサは、プライベートな、またはデータの所在地に縛られたトラフィックに使われる。
- PSCとプライベートアクセスは、Googleとパートナーのサービスへのトラフィックをインターネットから切り離す。
:::
