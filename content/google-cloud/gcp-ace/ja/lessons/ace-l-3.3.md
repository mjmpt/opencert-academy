---
id: ace-l-3.3
exam: gcp-ace
lang: ja
title: "ネットワークの管理: 共有 VPC、ピアリング、Private Service Connect"
summary: "共有 VPC を使用してプロジェクト間でネットワークを共有し、VPC ピアリングで接続し、サービスをプライベートに公開し、接続のトラブルシューティングを行います。"
---

## シナリオ

この小売企業には現在 3 つの部門にわたる 12 のプロジェクトがあり、それぞれが独自の VPC を作成しました。IP 範囲の重複により計画していたピアリングが妨げられ、ファイアウォール ルールはチームごとに異なり、ネットワーク エンジニアはプロジェクト間のトラフィックを把握できません。経営陣は、アプリケーション チームが所有せずに利用できる 1 つの集中管理されたネットワークと、パートナーのサービスへのプライベート接続を求めています。

## 押さえておくべきこと

### 共有 VPC

**共有 VPC**を使用すると、組織は複数のプロジェクトのリソースを、**ホスト プロジェクト**に存在する 1 つの VPC ネットワークに接続できます。これを利用するプロジェクトは**サービス プロジェクト**と呼ばれます。サブネットはホスト プロジェクトのネットワークに属し、VM や GKE クラスタなどサービス プロジェクト内のリソースはそれらのサブネットから内部 IP を取得します。中央のネットワークおよびセキュリティ エンジニアがホスト プロジェクトでサブネット、ファイアウォール ルール、ルート、VPN を管理し、アプリケーション チームは独自の請求、IAM、クォータを持つ各自のサービス プロジェクト内にリソースを作成します。

要件とロール:

| 項目 | 詳細 |
|---|---|
| 組織が必要 | 共有 VPC は組織内でのみ利用できます |
| 共有 VPC 管理者 | `roles/compute.xpnAdmin`。ホスト プロジェクトを有効化し、サービス プロジェクトをアタッチします |
| サブネット レベルのアクセス | サブネットまたはホスト プロジェクト上の `roles/compute.networkUser` により、サービス プロジェクトのユーザーがそのサブネットを利用できます |
| サービス プロジェクトごとに 1 つのホスト | 1 つのサービス プロジェクトは 1 つのホスト プロジェクトにのみアタッチできます |
| ホスト プロジェクトはサービス プロジェクトになれない | 両者の役割は排他的です |

サブネット レベルでの `networkUser` 付与は最小権限の設計です。ネットワークが共有されていても、財務チームは財務サブネットのみを使用できます。

### VPC ネットワーク ピアリング

**VPC ネットワーク ピアリング**は、ゲートウェイを使わずに Google のネットワークを使用して、同じまたは異なるプロジェクトや組織にある 2 つの VPC ネットワークを内部 IP で接続します。有効にするには両側でピアリングを作成する必要があります。主なルールは次のとおりです。

- ピアリング対象のサブネットは重複してはいけません。
- ピアリングは**推移的ではありません**。A が B とピアリングし、B が C とピアリングしても、A は B を経由して C に到達できません。
- 各ネットワークは独自のファイアウォール ルールとルートを保持し、カスタム ルートはインポートとエクスポートを有効にした場合にのみ交換されます。
- ピアリングにはピアリング数や転送ルール数の上限があり、大規模な設計ではこれが重要になります。

### 共有とピアリングの選択

| 要件 | 選択 |
|---|---|
| 多くのチームが使う 1 つのネットワークを集中管理する | 共有 VPC |
| 独立して所有されるネットワーク (パートナー、他事業部) を接続する | VPC ピアリング |
| ネットワークを公開せずに 1 つのサービスを多数のコンシューマーへ公開する | Private Service Connect |
| Google API にプライベートでアクセスする | 限定公開の Google アクセス、または Private Service Connect エンドポイント |

### Private Service Connect

**Private Service Connect (PSC)** は、コンシューマーの VPC 内の内部 IP を持つ**エンドポイント**を通じてサービスを公開します。プロデューサーは**サービス アタッチメント**を公開します。トラフィックはネットワーク アドレス変換 (NAT) されるため、コンシューマーはピアリングやアドレス重複を気にせず接続できます。PSC は、プライベート アドレスを使って Google API や Cloud SQL などのマネージド サービスにアクセスするためにも使用できます。

### 接続テストとフロー データ

**Network Intelligence Center** には、Connectivity Tests、Network Topology、Performance Dashboard が含まれます。VPC フロー ログ、ファイアウォール ルール ロギング、パケット ミラーリングは、トラブルシューティングとセキュリティの証跡を提供します。

## 実際の仕組み

ホスト プロジェクトを作成し、2 つのサービス プロジェクトをアタッチします。組織またはフォルダーでの共有 VPC 管理者ロールが必要です。

```bash
gcloud compute shared-vpc enable net-hub-prod
gcloud compute shared-vpc associated-projects add ecom-web-prod-4821 --host-project=net-hub-prod
gcloud compute shared-vpc associated-projects add fin-app-prod-5530 --host-project=net-hub-prod
```

チームが自身のサブネットのみを使用できるようにします。

```bash
gcloud compute networks subnets add-iam-policy-binding fin-eu4 \
  --project=net-hub-prod --region=europe-west4 \
  --member="group:finance-devs@retail.example" --role="roles/compute.networkUser"
```

完全なサブネット パスを指定して、共有サブネット上のサービス プロジェクトに VM を作成します。

```bash
gcloud compute instances create fin-report-1 --project=fin-app-prod-5530 --zone=europe-west4-a \
  --subnet=projects/net-hub-prod/regions/europe-west4/subnetworks/fin-eu4 --no-address
```

サービス プロジェクトで GKE を使用する場合は、ホスト プロジェクトで GKE サービス エージェントと Google APIs サービス アカウントにも `roles/compute.networkUser` と `roles/container.hostServiceAgentUser` が必要です。

2 つの独立した VPC をピアリングします。コマンドは両側で実行する必要があります。

```bash
gcloud compute networks peerings create to-partner --network=retail-vpc \
  --peer-project=partner-prod-1 --peer-network=partner-vpc \
  --import-custom-routes --export-custom-routes
# the partner runs the mirror command from their project
gcloud compute networks peerings list --network=retail-vpc
```

Private Service Connect で内部サービスを公開します。プロデューサーがサービス アタッチメントを作成し、コンシューマーがエンドポイントを作成します。

```bash
gcloud compute service-attachments create orders-api \
  --region=europe-west4 --producer-forwarding-rule=orders-ilb-fr \
  --connection-preference=ACCEPT_MANUAL --consumer-accept-list=partner-prod-1=5 \
  --nat-subnets=psc-nat-subnet

gcloud compute addresses create orders-endpoint-ip --region=europe-west4 --subnet=partner-subnet
gcloud compute forwarding-rules create orders-endpoint --region=europe-west4 \
  --network=partner-vpc --address=orders-endpoint-ip \
  --target-service-attachment=projects/ecom-web-prod-4821/regions/europe-west4/serviceAttachments/orders-api
```

VM に適用されている有効なルートとファイアウォールを確認します。接続が失敗したときにすぐ確認できるビューです。

```bash
gcloud compute networks get-effective-firewalls retail-vpc
gcloud compute routes list --filter="network:retail-vpc" --format="table(name,destRange,nextHopGateway,nextHopPeering,priority)"
```

### トラブルシューティングの順序

1. 送信元と宛先は同じ VPC、ピアリング、または共有 VPC アタッチメントを共有していますか?
2. アドレス範囲は重複していませんか? 重複しているとピアリングや VPN は機能しません。
3. ルートは存在しますか? 有効なルートを確認します。
4. ファイアウォール ルールは正しい方向のトラフィックを許可していますか?
5. サービスは待ち受けており、ヘルス チェックも正常ですか?

### 12 個のプロジェクト ネットワークを 1 つに移行する

小売企業は一気に切り替えることはできません。現実的な計画は 4 ステップになります。第 1 に、全プロジェクトの IP 範囲を棚卸しし、オンプレミス データ センターとも重複しない新しいホスト プロジェクト用の設計を決めます。第 2 に、カスタム サブネット、ファイアウォール ベースライン (デフォルト拒否、IAP とヘルス チェックを許可)、Cloud NAT を備えたホスト プロジェクトのネットワークを構築します。第 3 に、ワークロードを段階的に移行します。VM はインプレースでネットワークを変更できないため、共有サブネット上に新しいインスタンスまたはマネージド インスタンス グループ テンプレートを作成し、ロード バランサー経由でトラフィックを切り替えて古いものを削除します。GKE クラスタは、セカンダリ範囲を持つ共有サブネットに再作成します。第 4 に、古いプロジェクト VPC を削除し、しばらく残す必要がある古いネットワークについては、範囲が重複しない限り一時的な橋渡しとして共有 VPC とピアリングします。

集中管理によって責任分担も変わります。ネットワーク チームがサブネット、ルート、ファイアウォール ルールを所有するため、アプリケーション チームはポートを開放するためのルールを依頼する必要があります。これにはセルフサービス プロセスを導入します。ファイアウォール ルール用の Terraform リポジトリを用意してネットワーク チームがレビューし、サービス アカウントをターゲットにすることで各チームが自身のワークロードに対してのみポートを開放できるようにします。`compute.restrictSharedVpcSubnetworks` や `compute.restrictVpcPeering` などの組織ポリシー制約を使用して、プロジェクトが計画外の接続を作成しないようにします。

## よくある落とし穴

- **ピアリングが推移的であると思い込む。** すべてのペアを直接接続するか、プロキシまたは VPN を備えたハブを使用します。
- **ホスト プロジェクト全体に `networkUser` を付与する。** サブネット レベルの付与を優先します。
- **IP 範囲の重複。** ピアリングやハイブリッド接続がブロックされ、サブネットを再作成しない限り修正できません。
- **ピアリングの相手側の設定を忘れる。** 両側が設定されるまで状態は `INACTIVE` のままになります。
- **組織なしで共有 VPC を使おうとする。** 利用できません。
- **GKE サービス エージェントのロールが不足している。** ホスト プロジェクトでの権限エラーによりクラスタ作成が失敗します。

## 試験のポイント

- 要件に応じて共有 VPC、ピアリング、または Private Service Connect を選択します。
- 共有 VPC の管理およびサブネット利用に必要なロールを挙げます。
- ピアリングの制限 (重複不可、非推移性、両側での作成) を説明します。
- ルート、ファイアウォール、Connectivity Tests を使って到達可能性をトラブルシューティングします。
- 限定公開の Google アクセスまたは PSC がパブリック経路を置き換えるケースを見分けます。

## まとめ

- 共有 VPC はネットワーク制御を一元化しつつ、各プロジェクトが独自のリソースと請求を保持できます。
- ピアリングは 2 つのネットワークをプライベートに接続しますが、推移的ではなく重複しない範囲が必要です。
- Private Service Connect はネットワーク全体を公開せずにサービスを公開します。
- サブネット レベルの IAM により共有ネットワークを最小権限に保ちます。
- Network Intelligence Center とフロー ログがトラブルシューティングの証跡を提供します。
- あらゆる接続を行う前にアドレス空間を計画します。
