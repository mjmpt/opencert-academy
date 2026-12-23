---
id: pca-l-2.1b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.1]
lang: ja
title: "ネットワークのセキュリティとVPCの設計: ファイアウォール、Cloud Armor、Cloud NAT、プライベートアクセス"
summary: "Google Cloudのネットワークを保護する方法を説明します。インターネットとプライベートアクセスのためのVPC設計、Cloud NAT、Private Google Access、階層型とネットワークのファイアウォールポリシー、Cloud NGFWの侵入防止、Cloud Armor、安全な管理アクセスを扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/firewall/docs/firewall-policies-overview
    title: "Firewall policies overview"
    checked: 2026-11-24
    expect: ["firewall polic"]
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks"
    checked: 2026-11-24
    expect: ["vpc"]
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview"
    checked: 2026-11-24
    expect: ["load balancer"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview"
    checked: 2026-11-24
    expect: ["identity-aware proxy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief セキュリティ監査で外向き通信を制限しCloud Armorで公開アプリを守る
医療テクノロジーのスタートアップは、初めてのペネトレーションテストに、いくつかの指摘を受けて合格しました。いくつかのVMには外部IPアドレスがあり、SSHがインターネットに開いています。公開されたWebアプリには、アプリケーション層の攻撃に対する保護がありません。バックエンドのVMは、外部IPを使ってインターネットから直接アップデートをダウンロードしています。また、各チームが独自にルールを書くため、プロジェクトごとにファイアウォールルールが違います。このスタートアップは患者のデータを扱うので、アーキテクトは次の監査の前に、ネットワークのセキュリティを再設計しなければなりません。
:::

## FW、Cloud Armor、Cloud NAT、Private Google AccessでVPCを堅牢化する

### インターネットへの露出

- **外部IPアドレス**は、ロードバランサと、インターネットから到達可能でなければならない少数のリソースにだけ存在すべきです。バックエンドのVM、GKEのノード、データベースは内部IPを使います。
- 組織のポリシー（`compute.vmExternalIpAccess`）で、外部IPを持てるVMを制限できます。
- Webアプリケーションの入口は、Google Cloud Armorを備えた**Cloud Load Balancing**です。

### 外部IPなしでの送信アクセス

- **Cloud NAT**は、外部IPを持たないVMとGKEノードに、マネージドのNATを通じて、インターネットへの送信アクセス（アップデートや外部API向け）を与えます。パートナーが許可リストを必要とする場合は、固定の送信IPを使えます。依頼されていない受信接続は許可しません。
- **Private Google Access**を使うと、内部のみのVMは、パブリックIPなしでGoogle APIとサービス（Cloud Storage、BigQuery）に到達できます。
- **Private Service Connectエンドポイント**は、内部IPを通じて、Google APIと公開されたサービスへのプライベートアクセスを提供します。

### ファイアウォール

- 組織とフォルダにある**階層型ファイアウォールポリシー**は、どこにでも基本のルールを強制します（たとえば、インターネットからのSSHを拒否し、ヘルスチェックの範囲を許可する）。
- **グローバルとリージョナルのネットワークファイアウォールポリシー**は、VPCネットワークにルールを適用します。IPのリストではなく、**セキュアタグ**またはサービスアカウントでターゲットを指定します。
- **Cloud Next Generation Firewall（Cloud NGFW）**の階層は、FQDNと地理位置のオブジェクト、脅威インテリジェンスのリストといった機能を追加します。Enterprise階層では、レイヤー7の検査を伴う**侵入防止**も加わります。
- **ファイアウォールルールのロギング**とFirewall Insightsは、使われていないルールや、広すぎるルールを見つけるのに役立ちます。

### エッジでの保護

**Google Cloud Armor**は、外部のロードバランサにセキュリティポリシーを付けます。事前構成されたWAFのルール（たとえばSQLインジェクションとクロスサイトスクリプティング向け）、レート制限、IPと地理のルール、ボット管理、そしてレイヤー7のDDoSのパターンを検出する適応型保護を提供します。ネットワークレベルのDDoS保護は、ロードバランサを通過するトラフィックについて、Googleのエッジに組み込まれています。

### 安全な管理アクセス

**Identity-Aware Proxy（IAP）**のTCP転送を使うと、管理者はIAMの認証の後に、内部のVMのSSHとRDPに到達できます。パブリックIPや踏み台のVMは必要ありません。ファイアウォールルールは、IAPのIPの範囲を許可するだけで済みます。OS Loginと組み合わせると、アクセスは個人のIDに紐づき、記録されます。

### データの持ち出しの管理

機密データについては、**VPC Service Controls**が、Googleが管理するサービス（BigQuery、Cloud Storage）の周りにサービスの境界を作ります。そうすると、有効な認証情報があっても、境界の外のプロジェクトへデータをコピーできなくなります。これはセキュリティのレッスンでも扱いますが、規制されたワークロードのネットワーク設計の一部でもあります。

### ファイアウォールポリシーのレビューと維持

ファイアウォールのルールは時間とともに増えていき、古くて広いルールは、よくある監査の指摘事項です。運用にレビューを組み込んでください。

- 機密性の高いトラフィックを許可するルールと拒否ルールに、**ファイアウォールルールのロギング**を有効にします。そうすると、何が使われ、何がブロックされているかが分かります。
- **Firewall Insights**を使い、ヒットのないルール、先行するルールに隠されているルール（シャドウルール）、過度に許容的なルールを見つけます。
- すべてのルールに、目的、担当者、チケットの参照を記載した説明を付けます。レビューのサイクルの後に担当者が見つからないルールは削除します。
- ファイアウォールポリシーをコード（Terraform）として管理し、変更をプルリクエストでレビューし、履歴を残します。
- Network Intelligence Centerの**Connectivity Tests**で、変更の影響をテストします。これは、本番を変更する前に、パケットが2つのエンドポイントの間で許可されるかをシミュレーションします。

使われていないルールを削除する四半期ごとのレビューは、ポリシーを読みやすく保ち、古い例外が攻撃者の使う経路を開くリスクを減らします。

```oca-lab
{
  "id": "pca-l-2-1b-vpc-firewall",
  "type": "policy",
  "evaluation": "first-match",
  "title": "VPCファイアウォールルール確認 (first-match)",
  "prompt": "インターネットからのHTTPS(443)と130.211.0.0/22からのヘルスチェックを許可し、公開SSH(22)を拒否してください。",
  "trademark": "Google Cloud Professional Cloud Architect 試験ガイドに基づくブラウザシミュレーションラボです。Google Cloud および gcloud は Google LLC の商標です。OpenCert Academy は Google LLC と提携していません。",
  "rules": [
    {
      "id": "deny-ssh-public",
      "effect": "DENY",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "vpc/app-vms",
      "enabled": false
    },
    {
      "id": "allow-https",
      "effect": "ALLOW",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "vpc/web-lb",
      "enabled": true
    },
    {
      "id": "allow-hc",
      "effect": "ALLOW",
      "subject": "gcp_hc",
      "action": "tcp:8080",
      "resource": "vpc/app-vms",
      "enabled": true
    },
    {
      "id": "allow-ssh-broad",
      "effect": "ALLOW",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "vpc/app-vms",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "インターネットからweb-lbのHTTPS接続",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "vpc/web-lb",
      "expect": "ALLOW",
      "explain": "HTTPS通信は allow-https に一致します。"
    },
    {
      "label": "LBヘルスチェックからapp-vms:8080への疎通",
      "subject": "gcp_hc",
      "action": "tcp:8080",
      "resource": "vpc/app-vms",
      "expect": "ALLOW",
      "explain": "ヘルスチェックは allow-hc に一致します。"
    },
    {
      "label": "インターネットからapp-vms:22へのSSH試行",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "vpc/app-vms",
      "expect": "DENY",
      "explain": "allow-ssh-broad より上の deny-ssh-public を有効化してください。"
    }
  ]
}
```

## Separate public ingress from private outbound access

The architect's redesign:

1. **Remove external IPs**: an organization policy denies external IPs on VMs except for an approved list (none needed after the redesign).
2. **Outbound**: Cloud NAT on each region's router for update downloads; Private Google Access on all subnets.
3. **Admin access**: IAP TCP forwarding with OS Login; a hierarchical rule allows TCP 22 and 3389 only from the IAP range `35.235.240.0/20` and denies them from everywhere else.
4. **Firewall policy model**: a hierarchical policy at the organization for baseline denies, a global network firewall policy per Shared VPC with rules targeting secure tags (`app=web`, `app=api`, `app=db`).
5. **Web front end**: global external Application Load Balancer with a Cloud Armor policy using preconfigured WAF rules, rate limiting per client IP and adaptive protection.
6. **IPS**: Cloud NGFW Enterprise inspection for traffic between the web and API tiers.
7. **Perimeter**: VPC Service Controls around projects that store patient data.

Hierarchical firewall rule for admin access through IAP:

```bash
gcloud compute firewall-policies rules create 1000 \
  --firewall-policy=org-baseline --organization=123456789012 \
  --direction=INGRESS --action=allow --layer4-configs=tcp:22,tcp:3389 \
  --src-ip-ranges=35.235.240.0/20 --description="Allow IAP TCP forwarding"
gcloud compute firewall-policies rules create 1100 \
  --firewall-policy=org-baseline --organization=123456789012 \
  --direction=INGRESS --action=deny --layer4-configs=tcp:22,tcp:3389 \
  --src-ip-ranges=0.0.0.0/0 --description="Deny SSH and RDP from anywhere else"
```

管理者は、`gcloud compute ssh vm-api-1 --tunnel-through-iap`で接続します。接続はIAMで認証され、記録されます。

重要サブネットでVPC Flow LogsとFWルールログを有効化し、拒否通信の確認と最小権限調整を迅速に行ってください。

:::predict 外部IPを持たないCompute Engine VMがOSパッチを取得する方法は何ですか。
Cloud NATが送信専用のインターネット変換を提供し、Private Google AccessがGoogle API通信を内部経路で通します。
:::

:::warning バックエンドDBやアプリVMへパブリックIPを付与しない
- **外部への更新のためにパブリックIPを使うこと。** Cloud NATとPrivate Google Accessを使ってください。
- **パブリックのSSHを備えた踏み台のVM。** それは攻撃の対象になります。IAPのTCP転送を使ってください。
- **ワークロードのIPリストに基づくルール。** インスタンスが変わると壊れます。セキュアタグまたはサービスアカウントを使ってください。
- **基本ルールをプロジェクトごとのファイアウォールルールで作ること。** チームの設定がばらばらになります。階層型ポリシーを使ってください。
- **パブリックなアプリにWAFがないこと。** ネットワークのファイアウォールは、アプリケーションへの攻撃を止めません。Cloud Armorを使ってください。
- **データの保護をネットワークの制御だけに頼ること。** 有効な認証情報があれば、それでもデータは持ち出せます。VPC Service ControlsとIAMを追加してください。
- **既定ですべての送信を許可すること。** マルウェアやデータ漏えいは、送信の経路を使います。可能な場合はFQDNルールで、送信先を必要なものに制限してください。
:::

:::exam-lens 階層FW、Cloud Armor WAF、プライベート出口を組み合わせる
- ロードバランサを通じたインターネットへの露出を設計し、不要な外部IPを削除する。
- プライベートな送信とAPIへのアクセスには、Cloud NAT、Private Google Access、Private Service Connectを使う。
- 階層型とネットワークのファイアウォールポリシー、セキュアタグ、Cloud NGFWの機能を適用する。
- WebアプリをCloud Armorで保護し、管理アクセスにはIAPを使う。

主なポイント:

- インターネットに面するのはロードバランサだけであり、それ以外は内部IPを使う。
- Cloud NATとPrivate Google Accessは、パブリックIPなしで送信とAPIへのアクセスを提供する。
- 階層型ポリシーは基本ルールを強制する。ネットワークポリシーとセキュアタグは、ワークロードのトラフィックを制御する。
- Cloud Armorはエッジでアプリケーションを保護する。Cloud NGFWは内部で検査を加える。
- IAPは、踏み台なしで、IDに基づく管理アクセスを提供する。
- ログとFirewall Insightsを使い、ファイアウォールポリシーを定期的にレビューする。
:::
