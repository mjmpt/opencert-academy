---
id: pca-l-2.3b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.3]
lang: ja
title: "コンテナ、サーバーレス、VMwareのコンピュートの構成"
summary: "GKEクラスタ（Autopilot、プライベート、リージョナル、Workload Identity）、Cloud Runのサービスとジョブ（スケーリング、同時実行、ネットワーキング）、そしてGoogle Cloud VMware Engineを、それぞれのネットワーキングを含めて構成する方法を説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/autopilot-overview
    title: "GKE Autopilot overview"
    checked: 2026-11-24
    expect: ["autopilot"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run"
    checked: 2026-11-24
    expect: ["cloud run"]
  - url: https://cloud.google.com/vmware-engine/docs/overview
    title: "Google Cloud VMware Engine overview"
    checked: 2026-11-24
    expect: ["vmware engine"]
  - url: https://cloud.google.com/iam/docs/workload-identity-federation
    title: "Workload Identity Federation"
    checked: 2026-11-24
    expect: ["workload identity federation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief レガシーvSphere環境とコンテナアプリを段階移行する
ある航空会社のデジタルチームは、60のマイクロサービスを運用しています。Kubernetesの機能を必要とするものもあれば、単純なHTTPのAPIもあります。また、乗務員のスケジュールを管理するシステムの一群は、まだVMware上で動いており、2年間は変更できません。セキュリティ要件では、どの作業負荷もサービスアカウントのキーを使わないこと、クラスタにパブリックのエンドポイントがないこと、内部のサービスは航空会社のネットワークからだけ到達できることが求められています。アーキテクトは、これらのルールを満たすように、GKE、Cloud Run、VMware Engineを構成しなければなりません。
:::

## GKE Autopilot/Standard、Cloud Run、Google Cloud VMware Engineを構成する

### GKEクラスタの構成

- **モード**: ほとんどのクラスタにはAutopilot（Googleがノードを管理し、セキュリティの強化を適用し、ポッドごとに課金する）。ノードレベルの制御が必要な場合はStandard。
- **可用性**: **リージョナルクラスタ**は、コントロールプレーンを複製し、ノードをゾーンに分散させます。
- **プライベートクラスタ**: 外部IPのないノード。コントロールプレーンのエンドポイントは、プライベートにするか、承認済みネットワークで制限します。アクセスは、Cloud VPN、Interconnect、IAP、または踏み台のパターンを通じて行います。
- **ネットワーキング**: ポッドとサービスのためのセカンダリ範囲を備えたVPCネイティブ。Cloud Load Balancerを作成するための**Gateway API**またはIngress。ポッド間の通信を制限するためのネットワークポリシー（Dataplane V2）。
- **ID**: **GKE向けWorkload Identity Federation**は、Kubernetesのサービスアカウントを IAMのプリンシパルに対応づけます。そのため、ポッドはキーなしでGoogle APIを呼び出せます。
- **リリースチャネル**（Rapid、Regular、Stable）とメンテナンスの時間帯が、アップグレードを制御します。
- **セキュリティ機能**: Shielded GKEノード、信頼できるイメージのためのBinary Authorization、GKEのセキュリティ態勢ダッシュボード。

### Cloud Runの構成

- **スケーリング**: 最小と最大のインスタンス数。**同時実行**（インスタンスごとのリクエスト数。既定では最大80で、構成可能）が、負荷に対して何個のインスタンスが動くかを決めます。
- **CPUの割り当て**: リクエスト中だけCPUを割り当てる（より安い）か、常に割り当てる（バックグラウンドの作業向け）か。
- **インバウンドの設定**: すべて、内部、または内部とCloud Load Balancingのいずれか。サービスを非公開に保つためです。
- **送信**: プライベートなリソースへ到達するための**Direct VPC egress**またはServerless VPC Accessコネクタ。Cloud NATを通じて固定の送信IPにするため、すべての送信をVPCを経由させます。
- **ID**: 各サービスは専用のサービスアカウントで動きます。**IAMの呼び出し元**が、誰がそれを呼び出せるかを制御します。
- 段階的なロールアウトのための**リビジョンとトラフィックの分割**。
- 並列のタスクと再試行を伴う、完了まで実行するタスクのための**ジョブ**。

### Google Cloud VMware Engine

VMware Engineは、Google Cloudのリージョン内にある専用のベアメタルのノード上で、vSphere、vSAN、NSXを備えた**プライベートクラウド**を提供します。VMは、オンプレミスのように、vCenterで管理します。ネットワーキングは、プライベートクラウドを、あなたのVPC（VMware Engineのネットワークを経由したVPCピアリング）と、オンプレミス（InterconnectまたはVPN）に接続します。そのため、VMwareのVMは、Cloud StorageやBigQueryのようなGoogleのサービスにプライベートに到達できます。ノード数は、容量と可用性に合わせて設定します（クラスタには最小数のノードが必要です）。

### サービスごとの選択

| サービスの必要性 | 構成 |
|---|---|
| Kubernetesの機能、多数のサービス | GKE Autopilotのリージョナルなプライベートクラスタ |
| 単純なHTTP API、ゼロまでのスケール | インバウンドを内部とロードバランサにしたCloud Runのサービス |
| バックグラウンドのキューの消費者 | CPUを常に割り当てたCloud Run。利用可能な場合はCloud Runのワーカープール。またはGKE |
| スケジュールされたバッチ | Cloud Runのジョブ |
| 変更できないVMwareのシステム | VMware Engineのプライベートクラウド |

### 重要なコストとスケーリングの設定

既定の設定が、最も安い、または最も速い選択であることはほとんどありません。Cloud Runでは、主なレバーは次のとおりです。同時実行（高いほど、同じ負荷に対してインスタンスが少なくて済む。ただしコードがそれを扱えること）、最小インスタンス数（コールドスタートを取り除くが、アイドル時にも課金される）、CPUの割り当て（リクエス駆動のサービスでは、リクエスト時だけの課金が安い）、そしてメモリのサイズです。GKE Autopilotでは、ポッドのリソース要求が請求額を決めるので、計測した使用量から要求を設定し、Vertical Pod Autoscalerの推奨を使ってください。VMware Engineでは、ノード数がコストの要因です。ノードを追加する前に、VMを統合し、vSphere内で適切なサイズにしてください。これらの設定は、サービスごとのコストレポートとともに、毎月レビューしてください。

## コンテナ自律性と既存ハイパーバイザ要件を適合させる

航空会社の構成は次のとおりです。

1. **GKE**: 環境ごとに、`europe-west1`に1つのAutopilotのリージョナルなプライベートクラスタ。コントロールプレーンには、Interconnectを経由して企業ネットワークからだけ到達できます（承認済みネットワーク）。すべてのポッドにGKE向けWorkload Identity Federation。CIパイプラインが署名したイメージを要求するBinary Authorization。

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: booking-api
  namespace: booking
  annotations:
    iam.gke.io/gcp-service-account: booking-api@airline-prod.iam.gserviceaccount.com
```

IAMのバインディングは、そのIAMサービスアカウントに対して、Kubernetesのサービスアカウントに Workload Identity Userロールを与えます。そのためポッドは、キーファイルなしで、短期間有効な認証情報を得ます。

2. **25の単純なAPIのためのCloud Run**: インバウンドを内部とCloud Load Balancingに設定。呼び出し元は、内部ロードバランサのサービスアカウントと特定の呼び出し元に制限。Cloud SQLのプライベートIPに到達するためのDirect VPC egress。CPUを多く使うエンドポイントには同時実行40。

```bash
gcloud run deploy fare-quote --image=europe-docker.pkg.dev/airline/apps/fare-quote:3.1.0 \
  --region=europe-west1 --ingress=internal-and-cloud-load-balancing \
  --service-account=fare-quote@airline-prod.iam.gserviceaccount.com \
  --no-allow-unauthenticated --concurrency=40 --min-instances=2 \
  --network=vpc-prod --subnet=snet-run-ew1 --vpc-egress=private-ranges-only
```

3. **乗務員のスケジュール用のVMware Engineのプライベートクラウド**（4ノード）。Shared VPCと、Interconnect経由のデータセンターに接続します。VMは、VMwareのバックアップツールを通じてCloud Storageへバックアップします。

組織のポリシーは、サービスアカウントキーの作成を禁止します（`iam.disableServiceAccountKeyCreation`）。この設計は、すべての作業負荷が連携されたIDを使うので、それを満たします。

### アップグレードとメンテナンス

それぞれのプラットフォームが、あなたのもとでどう変わるかを計画してください。GKEのリリースチャネルは、コントロールプレーンを、そしてAutopilotではノードも自動でアップグレードします。ピーク期間の前後に、メンテナンスの時間帯と除外期間を設定し、ステージングのクラスタで次のバージョンの作業負荷をテストしてください。Cloud Runはあなたに代わって管理されますが、ベースイメージのパッチのために、コンテナイメージは定期的に再構築する必要があります。VMware Engineのアップグレードは、Googleが調整します。通知に従い、メンテナンスイベントの後には重要なVMをテストしてください。

共有GKEクラスタへ複数チームを載せる前にnamespace、Workload Identity、Network Policy、Quotaを定義してください。

:::predict 最小限の改修で既存vSphere VMをGoogle Cloudへ移行できる選択肢はどれですか。
Google Cloud VMware Engine（GCVE）がGoogle Cloud上でマネージドなvSphere/vSAN/NSX環境を提供します。
:::

:::warning AutopilotやCloud Runで足りるのに過剰なGKEノードプールを作らない
- **パブリックなGKEのコントロールプレーン。** 攻撃対象の面を広げます。プライベートなエンドポイントか承認済みネットワークを使ってください。
- **ポッドの中のサービスアカウントキー。** キーは漏えいします。GKE向けWorkload Identity Federationを使ってください。
- **すべてに公開されたCloud Runのサービス。** 既定のインバウンドと、認証なしのアクセスは、内部のAPIを公開してしまいます。インバウンドを制限し、IAMを要求してください。
- **CPUを多く使う作業に既定の同時実行のまま。** レイテンシが上がります。サービスごとに同時実行を調整してください。
- **ネットワークの計画なしのVMware Engine。** オンプレミスとIPの範囲が重なると、ルーティングが壊れます。最初にアドレスを計画してください。
- **習慣によるStandardクラスタ。** Autopilotは、運用を減らし、セキュリティの既定値を適用します。
- **新しいプラットフォームのクォータを無視すること。** プロジェクトには、Cloud Runのインスタンス、GKEのノード、IPの上限があります。リリースの前に確認し、クォータを引き上げてください。
:::

:::exam-lens 運用モデルに応じてコンテナ、サーバーレス、VMware基盤を選ぶ
- GKEを構成する。AutopilotかStandard、リージョナル、プライベート、VPCネイティブ、Workload Identity Federation、Binary Authorization、リリースチャネル。
- Cloud Runを構成する。スケーリング、同時実行、CPUの割り当て、インバウンド、VPCの送信、IAMの呼び出し元、リビジョンとジョブ。
- VMware Engineのプライベートクラウドと、その接続を構成する。
- 作業負荷ごとに適切なプラットフォームを選び、キーレスのID要件を満たす。

主なポイント:

- フェデレーションされたIDを備えたGKE Autopilotのリージョナルなプライベートクラスタは、強力な既定の選択肢。
- Cloud Runの設定は、スケール、コスト、プライバシー、アクセスを制御する。
- VMware Engineは、変更できないVMwareの作業負荷を、Googleのサービスの近くでホストする。
- キーレスのID（Workload Identity Federation）と、制限されたインバウンドがセキュリティの基準となる。
- すべてのプラットフォームについて、アップグレードとイメージの再構築を計画する。
:::
