---
id: pcse-l-2.2
exam: gcp-pcse
exam_version: English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)
objective_ids:
- pcse-2.2
lang: ja
title: 境界セグメンテーションの構成
summary: Shared VPC、VPC Network Peering、ファイアウォールルール、N層ネットワーク分離、VPC Service Controls境界を使用してVPCアーキテクチャをセグメント化します。
origin: ai-draft
sources:
- url: https://cloud.google.com/vpc/docs/shared-vpc
  title: Shared VPC (Google Cloud)
  checked: 2026-12-08
  expect:
  - shared vpc
  - host project
- url: https://cloud.google.com/vpc/docs/vpc-peering
  title: VPC Network Peering (Google Cloud)
  checked: 2026-12-08
  expect:
  - vpc network peering
- url: https://cloud.google.com/firewall/docs/firewalls
  title: VPC firewall rules (Google Cloud)
  checked: 2026-12-08
  expect:
  - firewall rules
- url: https://cloud.google.com/vpc-service-controls/docs/overview
  title: Overview of VPC Service Controls (Google Cloud)
  checked: 2026-12-08
  expect:
  - vpc service controls
  - service perimeter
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
あるヘルスケア分析プロバイダーは、3つの別々のプロジェクトにまたがって、3層の患者ポータル（Webフロントエンド、アプリケーションAPI、バックエンドデータベース）および機密性の高いBigQueryとCloud Storageのデータレイクをホストしています。現在、すべての層が緩やかな内部許可ルールを持つデフォルトVPC内に置かれており、侵害されたフロントエンドVMがデータベースに直接到達したり、盗まれた認証情報を使って攻撃者の個人用Cloud StorageバケットにBigQueryテーブルをコピーしたりできてしまう状態です。N層分離のためにネットワーク境界をセグメント化し、プロジェクト全体のネットワークガバナンスを一元化し、マネージドGoogle Cloudサービスの周囲にデータ持ち出し防止境界をデプロイする必要があります。
:::

:::predict フロントエンドからデータベースへの要求は意図した層別ファイアウォールルールで拒否されています。しかし監査ログには、有効な BigQuery 権限を持つサービスアカウントが、データ境界外のプロジェクトにあるバケットへテーブルをエクスポートした記録があります。コピーアウト経路への対処に使う制御と証拠は何ですか？
保護対象の BigQuery と Cloud Storage API の境界に VPC Service Controls を使用し、対応する境界監査の検出結果を確認します。承認済みの境界越えワークフローだけを、ドライランの確認後に限定的なイングレスまたはエグレス例外としてモデル化します。ファイアウォールによる拒否はVMのパケット到達性に関するもので、このAPIエクスポートは制御しません。
:::

## 押さえておくべきこと

### VPCのセキュリティプロパティとファイアウォールルール

Google Cloudの**Virtual Private Cloud（VPC）**はリージョンをまたぐグローバルなソフトウェア定義ネットワークであり、**サブネット**はリージョナルなIP範囲です。すべてのVPCには、削除できない2つの**暗黙的なファイアウォールルール**（最低優先度`65535`）があります。

- **暗黙のアウトバウンド許可**: すべてのアウトバウンドトラフィック（`0.0.0.0/0`）を許可します。厳格なエグレス制御が必要な場合は、明示的な小さい数値の優先度（より高い優先順位）を持つ拒否エグレスルールでこれを上書きします。
- **暗黙のインバウンド拒否**: すべてのインバウンドトラフィック（`0.0.0.0/0`）をブロックします。

なお、**デフォルトVPC**には、`0.0.0.0/0`からの内部RFC 1918トラフィック（`default-allow-internal`）、SSH、RDP、ICMPを許可する便宜的なインバウンドルールが自動的に含まれています。本番ワークロードでは、`constraints/compute.skipDefaultNetworkCreation`を強制し、カスタムモードVPCを構築して、広範なCIDR範囲ではなく**サービスアカウント**または**セキュアタグ**をターゲットとした明示的な最小権限ファイアウォールルールを作成してください。

### Shared VPCとVPC Network Peering

複数のプロジェクトを運用する組織には、明確な管理境界を維持しながらワークロードをプライベートに接続する方法が必要です。

- **Shared VPC**: 単一の集中的な**ホストプロジェクト**がVPCネットワーク、サブネット、Cloud Router、VPN、ファイアウォールルールを所有し、中央のネットワーク/セキュリティチームによって管理されます。複数の**サービスプロジェクト**はホストプロジェクトにアタッチし、ファイアウォールルールやルートを変更する権限なしに、委任されたサブネットにVM、GKEクラスタ、またはCloud Runコネクタをデプロイします。Shared VPCは、同じCloud組織内でネットワーク管理をアプリケーションチームから明確に分離します。
- **VPC Network Peering**: 2つの独立したVPCネットワーク（**異なるGoogle Cloud組織**間でも可能）を内部IPを使用してGoogleのプライベートバックボーン経由で接続します。各VPC管理者は独自のファイアウォールとルートの独立した制御を保持します。重要な点として、**VPC Network Peeringは非推移的（non-transitive）**です。VPC AがVPC Bとピアリングし、VPC BがVPC Cとピアリングしていても、VPC AはVPC Bを経由してVPC Cに到達できません。多数のVPCにわたる推移的なハブアンドスポークルーティングには、**Network Connectivity Center（NCC）**のVPCスポークまたはデュアルNICのネットワーク仮想アプライアンスを使用してください。

### ネットワーク分離とN層データのカプセル化

**N層アプリケーション**（例: プレゼンテーションWeb層 -> ミドルウェアアプリ層 -> データベース層）を分離するには次のようにします。

- **層ごとの専用サブネット**: Shared VPC内で、異なるリージョナルCIDRブロック（Web用に`10.10.1.0/24`、アプリ用に`10.10.2.0/24`、DB用に`10.10.3.0/24`など）を割り当てます。
- **IDスコープのファイアウォールルール**: サブネットCIDRだけでフィルタリングするのではなく、各層のファイアウォールルールを**ワークロードサービスアカウント**（またはIAM**セキュアタグ**）にバインドします。`web-sa`がTCP 8443でのみ`app-sa`と通信し、`app-sa`がTCP 5432でのみ`db-sa`と通信できるように許可します。`web-sa`が`db-sa`に直接到達することはブロックします。
- **層間の内部ロードバランサー**: ヘルスチェック、TLS終端、ゼロトラストのカプセル化のために、層間に内部Application Load Balancerまたは内部パススルーNetwork Load Balancerを配置します。
- **別々のVPCまたはVRF**: 規制要件で厳格なL3ルーティング分離が求められる場合（PCI-DSSのカード会員データ環境と社内ITなど）は、すべてを1つのShared VPCに入れるのではなく、検査済みNVAファイアウォールまたはPrivate Service Connect経由でのみ接続される別個のVPCにワークロードを配置します。

### VPC Service Controls

標準のVPCファイアウォールはVMに出入りする**ネットワークパケット**のみを制御するため、有効なIAM認証情報を持つ呼び出し元がインターネット経由で`storage.googleapis.com`や`bigquery.googleapis.com`を呼び出したり、VMから外部プロジェクトのバケットにデータを持ち出したりすることは阻止**できません**。

**VPC Service Controls**は、マルチテナントのGoogle Cloud API（Cloud Storage、BigQuery、Cloud KMS、Secret Manager、Vertex AI、Artifact Registryなど）からの**データ持ち出し（data exfiltration）**を防ぐために、Google CloudプロジェクトとVPCネットワークの周囲に組織レベルの**サービス境界（service perimeter）**を作成します。

- **サービス境界**: 境界内のプロジェクトは同じ境界内の保護されたGoogle APIを自由に呼び出せますが、境界の**外部**（パブリックインターネットや境界外の攻撃者プロジェクトを含む）からそれらの保護されたAPIへの呼び出しは、呼び出し元が有効なIAM権限（`roles/owner`）を保持していてもブロックされます。
- **コピーアウト持ち出しの防止**: 明示的な**エグレスルール**で許可されない限り、境界内のVMは境界外の外部バケットに対して`gsutil cp`や`bq extract`を実行できません。
- **イングレスおよびエグレスルール**: 特定の外部ID、送信元プロジェクト、またはVPCが境界を越えて特定のAPIメソッドを呼び出すことを許可するきめ細かい例外設定です。
- **アクセスレベル**: **Access Context Manager**の条件（企業IP、管理対象デバイス、特定のID）を使用して、外部の企業管理者やCI/CDランナーに境界を通過するエントリを付与します。
- **境界ブリッジ**: 2つの別個の通常境界にある特定のプロジェクト間で双方向のAPI通信を有効にします（なお、**VPCアクセス可能サービス**は、境界内のVMがPrivate Google AccessまたはPrivate Service Connect経由で呼び出せるAPIを制限します）。
- **ドライランモード**: 新しい境界や変更は必ず最初に**ドライランモード**でデプロイしてください。ドライランは本番トラフィックを中断することなく、ブロック*されるはず*のすべてのリクエストをCloud Audit Logs（`vpcServiceControlsUniqueIdentifier`）に記録します。

### 境界セグメンテーションメカニズムの比較

| メカニズム | 保護対象 | 制御のスコープ | 主な制限事項 |
|---|---|---|---|
| VPCファイアウォールルール / Cloud NGFW | 不正なVM間またはL3/L4トラフィック | VPC内および出入りするパケット | BigQueryなどのマルチテナントGoogle Cloud APIは制御しない |
| Shared VPC | 無秩序なプロジェクトネットワークの乱立 | 組織プロジェクト全体でサブネット、ルート、ファイアウォールを一元化 | すべてのサービスプロジェクトが同じ組織に属している必要がある |
| VPC Network Peering | 組織間または独立したVPCのトラフィック | 2つのVPC間のプライベートIPルーティング | 非推移的。重複するサブネットCIDRは不可 |
| VPC Service Controls | Google API経由のデータ持ち出し | プロジェクトとVPC周囲のAPIレベル境界 | パブリックAPIエンドポイントをブロックするにはRestricted VIP（`restricted.googleapis.com`）と組み合わせる必要がある |

## 実際の仕組み

3つの層に対してサービスアカウントスコープのファイアウォールルールを備えたShared VPCを使用してヘルスケアプラットフォームをセグメント化し、その後ドライランモードでテストされたVPC Service Controls境界でデータレイクを囲みます。

まず、中央ネットワーキングプロジェクト（`net-host-01`）で**Shared VPC**をセットアップし、サービスプロジェクト（`hc-app-01`）をアタッチして、サービスアカウントを使用したN層ファイアウォールルールを強制します。

```bash
# Enable Shared VPC on the host project and attach the service project
gcloud compute shared-vpc enable net-host-01
gcloud compute shared-vpc associated-projects add hc-app-01 \
  --host-project=net-host-01

# Allow web-sa VMs to reach app-sa VMs only on TCP 8443
gcloud compute firewall-rules create allow-web-to-app \
  --network=hc-shared-vpc \
  --project=net-host-01 \
  --direction=INGRESS \
  --priority=1000 \
  --action=allow \
  --rules=tcp:8443 \
  --source-service-accounts=web-sa@hc-app-01.iam.gserviceaccount.com \
  --target-service-accounts=app-sa@hc-app-01.iam.gserviceaccount.com

# Allow app-sa VMs to reach db-sa VMs only on TCP 5432
gcloud compute firewall-rules create allow-app-to-db \
  --network=hc-shared-vpc \
  --project=net-host-01 \
  --direction=INGRESS \
  --priority=1000 \
  --action=allow \
  --rules=tcp:5432 \
  --source-service-accounts=app-sa@hc-app-01.iam.gserviceaccount.com \
  --target-service-accounts=db-sa@hc-app-01.iam.gserviceaccount.com
```

暗黙のインバウンド拒否ルールにより、`web-sa`はTCP 5432で`db-sa`への接続を開始できません。

2番目に、Access Context Managerポリシーを作成し、`hc-datalake-01`と`hc-app-01`のBigQueryとCloud Storageを保護する**VPC Service Controls境界**をドライランモードでデプロイします。

```bash
# Create an access policy at the organization level (if not already present)
gcloud access-context-manager policies create \
  --organization=123456789012 \
  --title="Healthcare Access Policy"

# Create a dry-run VPC Service Controls perimeter around the data lake and app projects
gcloud access-context-manager perimeters dry-run create hc_datalake_perimeter \
  --policy=998877665544 \
  --perimeter-title="Healthcare Data Lake Perimeter" \
  --perimeter-resources="projects/111111111111,projects/222222222222" \
  --perimeter-restricted-services="bigquery.googleapis.com,storage.googleapis.com,secretmanager.googleapis.com" \
  --perimeter-enable-vpc-accessible-services \
  --perimeter-vpc-allowed-services="RESTRICTED-SERVICES"
```

Cloud Loggingでドライラン違反ログを分析し、正当な企業管理者のIPとETLサービスアカウントがすべてアクセスレベルまたはイングレスルールでカバーされていることを確認したら、ドライラン構成をライブ強制へ昇格させます（`gcloud access-context-manager perimeters dry-run enforce hc_datalake_perimeter --policy=998877665544`）。また、VPC内のVMが保護されていない外部APIに到達できないよう、`restricted.googleapis.com`（`199.36.153.4/30`）のDNSとルーティングも構成してください。

:::warning よくある落とし穴
- **VPC Network Peeringが推移的であると想定すること。** AとB、BとCをピアリングしても、AからCへは到達できません。推移的なルーティングが必要な場合は、Network Connectivity Centerまたはトランジット仮想アプライアンスを使用してください。
- **BigQueryやCloud Storageのデータ持ち出しを防ぐためにVPCファイアウォールルールに頼ること。** ファイアウォールはVPCネットワークトラフィックのみを検査し、パブリックインターネット経由での侵害された認証情報からのAPI呼び出しやプロジェクト間のエクスポートは検査しません。API境界保護には**VPC Service Controls**を使用してください。
- **VPC Service Controls境界内で`restricted.googleapis.com`ではなく`private.googleapis.com`を使用すること。** `private.googleapis.com`（`199.36.153.8/30`）はVPC Service Controlsでサポートされていないサービスを含むすべてのGoogle APIへのアクセスを許可するため、持ち出し経路が生まれます。`restricted.googleapis.com`（`199.36.153.4/30`）または`vpc-sc`バンドル付きのPrivate Service Connectを使用してください。
- **ドライランテストなしでライブVPC Service Controls境界をデプロイすること。** 強制境界をいきなり有効にすると、境界外からアクセスするCloud Build、Terraformランナー、管理者が即座にブロックされます。必ず最初に`perimeters dry-run`で検証してください。
- **Shared VPCサービスプロジェクトのサブネット権限を見落とすこと。** ホストプロジェクトレベルで`roles/compute.networkUser`を付与すると、サービスプロジェクトチームがShared VPC内の*任意の*サブネットにVMをアタッチできてしまいます。`compute.networkUser`は特定の委任サブネット（`--subnet`）に対してのみ付与してください。
:::

:::exam-lens 試験のポイント
- **Shared VPC**（ホストプロジェクトとサービスプロジェクト間で1つの組織内にネットワーク制御を一元化）と**VPC Network Peering**（同一組織または異なる組織間の分散型・非推移的接続）を区別する。
- 独立したサブネット、**サービスアカウントスコープまたはセキュアタグスコープのファイアウォールルール**、および内部ロードバランサーを使用して**N層セグメンテーション**を設計する。
- **VPC Service Controls**が正解となる場面を把握する: 外部プロジェクトへの**データ持ち出し**の阻止、マルチテナントAPI（`bigquery`、`storage`）の保護、**Access Context Manager**アクセスレベル、**イングレス/エグレスルール**、**境界ブリッジ**、**ドライランモード**の組み合わせ。
- `restricted.googleapis.com`（`199.36.153.4/30`）は到達可能なAPIをVPC Service Controls対応サービスのみに厳格に制限することを覚えておく。
:::

## まとめ

### パケット到達性とAPI境界を分ける

医療の事例には、データが移動する異なる2つの経路があります。フロントエンドVMからデータベースへの到達は、VPC内のパケット経路です。BigQuery または Cloud Storage API を使って別プロジェクトへデータをコピーするのは、APIアクセス経路です。ファイアウォールルールは前者を制限できますが、マネージドAPIのサービス境界を単独で確立するものではありません。それぞれ固有の証拠で診断します。ネットワークトラフィックにはフローログまたはファイアウォールログ、境界違反には VPC Service Controls の監査検出結果を使います。

ネットワークの確認では、各ワークロードに実際に接続されているネットワークを調べます。デフォルトVPCには、本番層に必要な範囲より広い便宜的ルールが含まれることがあります。送信元と宛先のサービスアカウントまたはセキュアタグ、宛先ポート、方向、ルール優先度を特定します。対象IDが誤った許可ルールでは意図した経路になりません。すべての内部アドレスを許可するルールは、サブネット範囲を分けても層間の横方向アクセスを許すことがあります。サブネット分離は整理とルーティングを明確にしますが、通信可能なワークロードはファイアウォールポリシーで定義する必要があります。

Shared VPC は、サービスプロジェクトがワークロードをデプロイする一方、中央ネットワークチームがサブネットとファイアウォールルールを所有する場合に適します。可能な範囲で委任されたサブネットだけにネットワーク使用権限を付与し、プロジェクト間の関係が同じ組織内であることを確認します。Peering は、独立して管理されるネットワーク間のプライベートIP接続に適しますが、推移的ルーティングは作りません。複数のスポークが共有ハブ経由で通信する要件なら、ピアリングの連鎖が中継すると想定せず、Network Connectivity Center など明示的にサポートされたハブ設計を評価します。

マネージドサービスでは、どのプロジェクトとサービスを VPC Service Controls 境界内に置くかを定めます。IAMが呼び出し元を許可していても、境界はサポート対象APIへの境界越えアクセスをブロックできます。ただしIAMの代わりにはならず、すべてのネットワーク経路を自動的にプライベート化するものでもありません。イングレスとエグレスルールは明示的な例外として見直します。例外には必要なプリンシパルまたは送信元、サービス、メソッドを指定します。広い例外は境界が防ぐはずのコピーアウト経路を再び作ることがあります。

ドライランの検出結果は、単なるデプロイ確認欄ではなく運用上の証拠です。呼び出し元、サービス、プロジェクト、理由ごとに分類します。正当なデータパイプラインには限定的なイングレスまたはエグレスルールが必要かもしれません。一方、予期しない外部プロジェクトはブロックすべきアクセス経路を示す可能性があります。強制前に所有者と承認済みデータワークフローを検証します。境界構成のロールバック計画を保ち、想定するGoogle APIエンドポイント構成を通じてトラフィックがルーティングされることを確認します。DNSやルートの挙動をIAMまたは境界の判断と取り違えないためです。

- VPCネットワークは暗黙のインバウンド拒否と暗黙のアウトバウンド許可から始まります。カスタムVPCを構築し、最小権限のファイアウォールルールをサービスアカウントまたはセキュアタグにバインドします。
- Shared VPCはネットワーク管理（ホストプロジェクト）とワークロードデプロイ（サービスプロジェクト）を分離し、VPC Network Peeringは独立したVPCを非推移的に接続します。
- N層分離は、リージョナルサブネットの分離、サービスアカウントファイアウォールルール、内部ロードバランシングを組み合わせます。
- VPC Service Controlsは、攻撃者が有効なIAM認証情報を保持していてもデータ持ち出しをブロックするAPIレベルのサービス境界を作成し、強制前には必ずドライランモードで検証する必要があります。
