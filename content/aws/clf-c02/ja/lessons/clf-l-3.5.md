---
id: clf-l-3.5
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.5]
lang: ja
title: "AWS networking: VPC、subnet、Security Group、NACL、Route 53"
summary: "VPC 通信 path、stateful Security Group と stateless NACL、private routing、DNS と edge service を調べます。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
    title: "What is Amazon VPC? (AWS documentation)"
    checked: 2026-11-24
    expect: ["subnet", "internet gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control 通信 to your AWS resources using security groups (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateful"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet 通信 with network access control lists (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateless"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/Welcome.html
    title: "What is Amazon Route 53? (AWS documentation)"
    checked: 2026-11-24
    expect: ["DNS", "health checking"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator? (AWS documentation)"
    checked: 2026-11-24
    expect: ["static IP addresses"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpcs.html
    title: "describe-vpcs (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes your VPCs", "VpcId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief SaaS portal VPC architecture の設計
本番 VPC は `eu-west-1` に配置し、Route 53 の自動 DNS failover、公開 subnet 境界での `203.0.113.0/24` 拒否、private web server の outbound patch、internet 非公開の PostgreSQL が要件です。Route 53、public/非公開 subnet、NAT Gateway、Network ACL、Security Group を組み合わせます。
:::

ある SaaS 企業が顧客ポータルを AWS へ移行しています。Web サーバーはロードバランサー経由でインターネットからアクセスできる必要がありますが、データベースはインターネットから一切到達できないようにしなければなりません。それでもデータベースサーバーやアプリサーバーは OS パッチをダウンロードする必要があります。また、セキュリティチームは先月の攻撃を受けて、ある悪意ある IP 範囲を Web サブネット全体からブロックしたいと考えており、プロダクトチームは顧客が `portal.example.com` でポータルにアクセスし、メインサイトが停止した際には自動でフェイルオーバーできるようにしたいと考えています。ネットワークエンジニアは構築チケットの開始前に設計図を描きます。

## VPC 通信 path を追う

```oca-walkthrough
{
  "id": "clf-l-3-5-vpc-traffic-flow",
  "mode": "flow",
  "platform": "Amazon VPC Multi-Tier Networking",
  "title": "Route 53、IGW、Network ACL、Security Group、NAT Gateway で 3 層 app を保護する",
  "caption": "Route 53 は名前を設定済みの公開 ALB に解決します。公開トラフィックは Internet Gateway を通ります。Network ACL はサブネット境界でフィルターし、ステートフルな Security Group は ALB、アプリ、データベース間の接続を制御します。プライベート サーバーは NAT Gateway 経由で外向きの接続を開始できます。",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "r53",
      "role": "全体 DNS",
      "label": "Route 53 + IGW"
    },
    {
      "id": "pub",
      "role": "公開 subnet",
      "label": "NACL + ALB + NAT GW"
    },
    {
      "id": "app",
      "role": "非公開 subnet",
      "label": "app 層 (Security Group は ALB のみ許可)"
    },
    {
      "id": "db",
      "role": "隔離 subnet",
      "label": "database 層 (port 5432 のみ)"
    }
  ],
  "edges": [
    {
      "from": "r53",
      "to": "pub",
      "label": "HTTPS 443"
    },
    {
      "from": "pub",
      "to": "app",
      "label": "SG-to-SG 8080"
    },
    {
      "from": "app",
      "to": "db",
      "label": "SG-to-SG 5432"
    }
  ],
  "steps": [
    {
      "label": "1. 正常性確認 failover 付きで portal.example.com を解決する (Route 53 + IGW)",
      "note": "Route 53 は設定された ALB の DNS 応答を返します。プライマリが設定済みのヘルスチェックを通過しない場合、フェイルオーバー ルーティングでセカンダリ レコードが返ることがあります。クライアントは Internet Gateway (IGW) を経由して公開 ALB に接続します。",
      "activeNodes": [
        "r53"
      ],
      "states": {
        "r53": "正常性確認 = 正常"
      },
      "badge": "公開 subnet の route table には 0.0.0.0/0 -> IGW の経路があります。"
    },
    {
      "label": "2. subnet 境界で不正 CIDR を明示的に拒否する (Network ACL)",
      "note": "Security Group は Allow rule のみなので、ALB と NAT Gateway がある 公開 subnet の stateless Network ACL に Rule 100 (Allow all) より先の Rule 90 (Deny 203.0.113.0/24) を加えます。",
      "activeNodes": [
        "r53",
        "pub"
      ],
      "activeEdge": "r53->pub",
      "states": {
        "pub": "Rule 90 が不正送信元を拒否"
      },
      "badge": "NACL は stateless の subnet 単位制御です。番号付き rule で明示的 Deny を指定できます。"
    },
    {
      "label": "3. stateful Security Group を連鎖し、NAT Gateway 経由で 更新用通信 を送る",
      "note": "プライベート アプリ サブネットには IGW への直接ルートはありません。0.0.0.0/0 は NAT Gateway を向き、OS のパッチ取得などの外向き接続を開始できます。NAT Gateway は通信の用途でフィルターしません。sg-web は sg-alb からの受信 8080 のみ許可します。",
      "activeNodes": [
        "pub",
        "app"
      ],
      "activeEdge": "pub->app",
      "states": {
        "app": "NAT Gateway 経由の外向き通信のみ"
      },
      "badge": "Security Group は stateful で、応答通信は自動的に許可されます。"
    },
    {
      "label": "4. database を isolated 非公開 subnet 内に隔離する",
      "note": "DB subnet に internet route はありません。sg-db は sg-web からの port 5432 のみ受け付けます。非公開 subnet から internet を通さず S3/DynamoDB にアクセスする場合は VPC Endpoint を使います。",
      "activeNodes": [
        "app",
        "db"
      ],
      "activeEdge": "app->db",
      "states": {
        "db": "internet 経路なし"
      },
      "badge": "多層防御: 非公開経路と連鎖した Security Group"
    }
  ]
}
```

## 押さえておくべきこと

### Amazon VPC

**Virtual Private Cloud (VPC)** は、1 つのリージョン内に作成する論理的に分離された仮想ネットワークであり、`10.0.0.0/16` のような任意の IP アドレス範囲を指定します。その内部に、範囲の一部を割り当てた**サブネット**を作成します。**各サブネットは必ず 1 つのアベイラビリティゾーン（AZ）内に存在します**。そのため、高可用性設計では少なくとも 2 つの AZ にサブネットを配置します。

| コンポーネント | 役割 |
|---|---|
| **サブネット** | リソースを配置する 1 つの AZ 内の IP アドレス範囲 |
| **ルートテーブル** | サブネットからのトラフィックの行き先を決めるルール |
| **インターネットゲートウェイ** | VPC とインターネットを双方向で接続する |
| **NAT ゲートウェイ** | プライベートサブネット内のインスタンスがインターネットへのアウトバウンド接続を開始できるようにしつつ、外部からの接続開始はブロックする |
| **VPC エンドポイント** | インターネットを経由せずに VPC から S3 などの AWS サービスへプライベート接続する |

### パブリックサブネットとプライベートサブネット

- **パブリックサブネット**には、インターネットゲートウェイへのルートがあります。ロードバランサーや踏み台ホスト（bastion host）を配置します。
- **プライベートサブネット**には、インターネットゲートウェイへのルートがありません。アプリケーションサーバーやデータベースを配置します。パッチのダウンロードなどでアウトバウンドアクセスが必要な場合は、ルートテーブルでインターネット向けトラフィックをパブリックサブネット内の NAT ゲートウェイへ送ります。

### セキュリティグループとネットワーク ACL

| | セキュリティグループ | ネットワーク ACL |
|---|---|---|
| 適用対象 | インスタンスまたはネットワークインターフェース | サブネット |
| 状態管理 | **ステートフル**: 戻りトラフィックは自動的に許可される | **ステートレス**: 戻りトラフィックにも個別のルールが必要 |
| ルール | 許可（Allow）ルールのみ | 許可（Allow）ルールと拒否（Deny）ルール |
| 評価方法 | すべてのルールをまとめて評価 | 番号順に評価し、最初に一致したルールが適用される |
| デフォルト | 新規グループはインバウンド全拒否、アウトバウンド全許可 | デフォルト ACL はインバウンド・アウトバウンドとも全許可 |
| 主な用途 | 「データベースは Web セキュリティグループからの 5432 番ポートのみ許可」 | 「サブネット全体で 203.0.113.0/24 を拒否」 |

セキュリティグループが主要な制御手段です。ネットワーク ACL はサブネット単位の追加レイヤーを提供し、拒否ルールを持たないセキュリティグループでは実現できない特定アドレス範囲の拒否などに使用します。

### ネットワーク間の接続

- **VPC ピアリング**は 2 つの VPC をプライベートに接続します。ピアリングは推移的ではありません。A と B、B と C をピアリングしても、A は B を経由して C へ到達できません。
- **AWS Transit Gateway** は、多数の VPC やオンプレミスネットワークを接続するハブとして機能します。
- **AWS Site-to-Site VPN** と **AWS Direct Connect** はデータセンターやオフィスを AWS に接続します（デプロイに関するレッスンで解説）。
- **AWS PrivateLink** はサービスを他の VPC にプライベート公開します。

### DNS とエッジネットワーキング

- **Amazon Route 53** は高可用性の DNS サービスです。ドメイン名の登録、DNS クエリへの応答、および**ヘルスチェック**を実行します。ルーティングポリシーにはシンプル、加重、レイテンシーベース、フェイルオーバー、位置情報などがあります。
- **Amazon CloudFront** は、エッジロケーションにコンテンツをキャッシュするコンテンツ配信ネットワーク（CDN）です。
- **AWS Global Accelerator** はアプリケーションに 2 つの**静的 IP アドレス**を提供し、AWS グローバルネットワーク経由で最寄りの正常なエンドポイントへユーザートラフィックを転送します。非 HTTP アプリケーションや固定 IP アドレスを必要とするユーザーに役立ちます。

| サービス | 動作レイヤー | 適した用途 |
|---|---|---|
| Route 53 | DNS | 名前解決、ヘルスチェックに基づくフェイルオーバー、レイテンシールーティング |
| CloudFront | エッジでの HTTP キャッシュ | ユーザーの近くで静的・動的 Web コンテンツを配信 |
| Global Accelerator | ネットワーク層、静的エニーキャスト IP | リージョン間の高速フェイルオーバー、TCP または UDP アプリ |

### VPC、DNS、edge service の実際の役割

## 診断前に狭い範囲の VPC を読み取る

```bash
aws ec2 describe-vpcs \
  --vpc-ids vpc-0123456789abcdef0 \
  --query 'Vpcs[0].{Id:VpcId,Cidr:CidrBlock,State:State}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Id": "vpc-0123456789abcdef0",
  "Cidr": "10.30.0.0/16",
  "State": "available"
}
```

## rule を変える前に path 全体を診断する

上の読み取りは 1 つの VPC ID、primary CIDR、state だけを確認します。subnet、route table association、Security Group、DNS endpoint は示しません。`available` でも database に到達できる保証はありません。timeout の場合は caller から DB まで順に追い、DNS、public route、subnet ACL、SG chain、DB listener の 確認材料 を分けます。NACL は stateless なので forward と return packet の両 rule を確認します。5432 inbound を許可しても return path が blocked なら timeout は続きます。変更前に route table association と rule order を保存し、1 回に 1 つだけ変更して同じ client/source から再試験します。DB 管理の診断に `0.0.0.0/0` を開けないでください。

### 実際の仕組み

ネットワークエンジニアは構成を文書化します。

```text
VPC portal-prod  10.0.0.0/16  eu-west-1

サブネット        AZ          CIDR          0.0.0.0/0 のルート   配置リソース
public-a          eu-west-1a  10.0.0.0/24   インターネットGW     ALB、NAT ゲートウェイ
public-b          eu-west-1b  10.0.1.0/24   インターネットGW     ALB
app-a             eu-west-1a  10.0.10.0/24  NAT ゲートウェイ     Web サーバー
app-b             eu-west-1b  10.0.11.0/24  NAT ゲートウェイ     Web サーバー
db-a              eu-west-1a  10.0.20.0/24  なし                 データベースプライマリ
db-b              eu-west-1b  10.0.21.0/24  なし                 データベーススタンバイ

セキュリティグループ
  sg-alb   インバウンド 443 を 0.0.0.0/0 から許可
  sg-web   インバウンド 8080 を sg-alb のみから許可
  sg-db    インバウンド 5432 を sg-web のみから許可
パブリックサブネットのネットワーク ACL
  ルール 90  203.0.113.0/24 からのすべてのトラフィックを拒否
  ルール 100 すべて許可（デフォルト動作を維持）
```

### データベースが安全である理由

データベースサブネットにはインターネットへのルートがないため、インターネット上から到達することはできません。VPC 内部であっても、データベースのセキュリティグループは Web セキュリティグループに属するインスタンスからの 5432 番ポートのみを許可します。2 つの独立したレイヤーで保護されています。アプリサブネット内の Web サーバーは NAT ゲートウェイ経由でパッチをダウンロードできますが、外部から Web サーバーへ接続を開始することはできません。

### 悪意ある IP 範囲のブロック

セキュリティグループには拒否ルールを設定できないため、エンジニアはパブリックサブネットのネットワーク ACL にルール 90 を追加します。ACL ルールは番号順に評価されるため、ルール 100 の許可より前にルール 90 の拒否が適用されます。

### フェイルオーバー付き DNS

Route 53 で `portal.example.com` のフェイルオーバーレコードを作成します。プライマリはヘルスチェック付きで eu-west-1 のロードバランサーを指し、セカンダリは別リージョンの静的メンテナンスページを指します。ヘルスチェックが失敗すると、Route 53 はセカンダリを返します。

```text
aws ec2 describe-route-tables --filters Name=vpc-id,Values=vpc-0abc123 --query "RouteTables[].Routes[]"
```

構築後、エンジニアはこのコマンドを実行し、パブリックサブネットのみがインターネットゲートウェイへルーティングされていることを確認します。

### よくある落とし穴

- **「便利だから」とデータベースをパブリックサブネットに配置すること。** プライベートサブネットとセキュリティグループ参照を使用してください。
- **セキュリティグループで特定の IP 範囲を拒否しようとする。** セキュリティグループは許可ルールのみです。拒否にはネットワーク ACL を使用してください。
- **ネットワーク ACL で戻りトラフィックを忘れること。** ACL はステートレスであるため、応答用にエフェメラルポート範囲を許可する必要があります。
- **NAT ゲートウェイがあるとインターネットからプライベートインスタンスへ接続できると思い込むこと。** NAT ゲートウェイはアウトバウンド接続のみを許可します。
- **VPC ピアリングが推移的だと考えること。** 多数の VPC をハブ型で接続するには Transit Gateway を使用します。

### 試験のポイント

- VPC、サブネット、ルートテーブル、インターネットゲートウェイ、NAT ゲートウェイを説明する。
- セキュリティグループ（ステートフル、インスタンス単位、許可のみ）とネットワーク ACL（ステートレス、サブネット単位、許可と拒否）を区別する。
- リソースをパブリックサブネットとプライベートサブネットに正しく配置する。
- DNS、ドメイン登録、ヘルスチェックに基づくルーティングに Route 53 を使用する場面を把握する。
- エッジ配信には CloudFront、高速なグローバルルーティングには Global Accelerator を選択する。

### まとめ

- VPC はリージョン内の分離されたネットワークであり、各サブネットは 1 つのアベイラビリティゾーンに属します。
- パブリックサブネットはインターネットゲートウェイへルーティングし、プライベートサブネットはアウトバウンド専用に NAT ゲートウェイを使用します。
- セキュリティグループはインスタンス単位のステートフルな許可専用ファイアウォール、ネットワーク ACL は拒否ルールを持つステートレスなサブネットルールです。
- VPC ピアリングは 2 つの VPC を接続し、Transit Gateway はハブ経由で多数のネットワークを接続します。
- Route 53 は DNS とフェイルオーバー、CloudFront はエッジキャッシュ、Global Accelerator は AWS ネットワーク上の静的 IP を提供します。

:::predict 確認前に予測する: security engineer が 公開 subnet 全体で単一の不正 CIDR `203.0.113.0/24` からの inbound packet を**明示的に拒否**したい場合、Security Group と Network ACL のどちらに Deny rule を追加しますか。
**Network ACL** です。Security Group は Allow rule のみで、明示的 Deny を持ちません。Network ACL は subnet 境界に適用され、番号順で Allow/Deny rule を評価します。
:::
:::warning VPC と edge network の注意
- NAT Gateway は outbound-initiated connection 用であり、internet から private instance への開始接続を許可しません。
- custom NACL は stateless なので、return 通信 の inbound/outbound rule も必要です。
- CloudFront は HTTP content を edge cache し、Global Accelerator は static IP で TCP/UDP 通信 を AWS global network に route します。
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.5) の確認点
- VPC は 1 Region、subnet は 1 AZ、IGW は public internet path、NAT Gateway は 非公開 subnet の outbound-only path、VPC Endpoint は AWS service への private access です。
- Security Group は instance-level/stateful/allow-only、NACL は subnet-level/stateless/numbered allow-and-deny です。
- VPC Peering は non-transitive、Transit Gateway は central hub、Route 53 は DNS/正常性確認、CloudFront は CDN、Global Accelerator は static IP です。
:::
