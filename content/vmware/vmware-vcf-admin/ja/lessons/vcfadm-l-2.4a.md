---
id: vcfadm-l-2.4a
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-2.4
title: VCF ネットワークコンポーネントを区別する
summary: VPC、サブネット、ゲートウェイ、NSX、vDS、物理接続の役割を対応付けます。
scenario: An application team asks for an isolated network with access to a shared database and an external API. The ticket mentions a VPC but
  does not identify which gateway provides external connectivity or where physical VLANs are needed. The administrator must map the network components
  before choosing a connectivity design.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/07/02/vmware-virtual-private-cloud/
  title: 'VMware Virtual Private Cloud in VMware Cloud Foundation 9.0: A New Era of Private Cloud Networking'
  checked: 2026-12-18
  expect:
  - a vpc delivers a simplified, self-service networking model
  - a dedicated logical router for the vpc
  - a shared gateway that facilitates interoperability between multiple vpcs
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modernize-networking-in-vcf-9-0/
  title: VMware Cloud Foundation 9.0 Networking Re-imagines the Cloud Operating Model for Private Clouds
  checked: 2026-12-18
  expect:
  - virtual private cloud (vpc)-ready out of the box
  - isolated, policy-driven virtual networks
  - transit gateways simplify the integration with the physical fabric
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
origin: ai-draft
---

:::brief シナリオ
アプリケーションチームは、共有データベースと外部 API にアクセスできる分離ネットワークを求めています。チケットには VPC とありますが、どのゲートウェイが外部接続を提供するか、どこで物理 VLAN が必要か記載されていません。管理者は接続モデルを選ぶ前に VCF ネットワークコンポーネントを対応付ける必要があります。

VCF 9 のネットワークでは論理ネットワークと物理ネットワークファブリックが連携します。各コンポーネントには役割があります。VPC Gateway と Transit Gateway を混同すると、誤ったルーティング境界が作られたり、プライベートにすべきネットワークが公開されたりする可能性があります。
:::

## 知っておくべきこと

### VPC とサブネット

VMware VPC は、より大きな VCF プライベートクラウド内にある分離論理ネットワーク環境です。ネットワーク作成とセキュリティポリシーを委任するセルフサービス境界になります。VPC にはサブネットが含まれます。サブネットは VM ネットワークアダプターを接続する IP 範囲を定義し、論理ネットワークごとに物理環境を構成する必要を減らします。

VPC の分離は、通信が一切外に出ないという意味ではありません。接続性はサブネットのアクセスモード、ゲートウェイ構成、ルーティング、ポリシーによって決まります。プライベートサブネットは VPC 内にとどまり、Public または Transit に接続されたサブネットは広域ルーティングに参加する場合があります。管理者は送信先と許可する経路を対応付けます。

### VPC Gateway と Transit Gateway

VPC Gateway は各 VPC に専用の論理ルーターです。Transit Gateway との north-south 通信と、VPC 内サブネット間の east-west 通信を処理します。Transit Gateway はプロジェクト内で共有され、VPC Gateway を接続します。また、外部ネットワークに向けた north-south 接続を集約できます。

この 2 つの用語は異なる境界を指します。VPC Gateway は VPC に属します。Transit Gateway はプロジェクト内の複数 VPC を接続します。外部 API が必要な VPC は、Transit Gateway を経由し、選択した外部接続方式を使います。

### NSX ファブリックと vSphere Distributed Switch

NSX は VCF VPC の高度なネットワーク機能とセキュリティ機能を提供します。VCF のネットワーク基盤は ESX ホスト上の仮想ネットワーク構成を使います。vSphere Distributed Switch (vDS) はホストの仮想ネットワークを物理アップリンクと VLAN に接続します。論理ネットワークを物理ネットワークに接続する設計では、該当する物理 VLAN が必要です。

オーバーレイ VPC を使っても、テナントサブネットごとに物理 VLAN を作る必要があるわけではありません。選択した設計に必要なトランスポートと外部接続は物理ネットワークが引き続き運びます。論理サブネット設計を物理アップリンクと VLAN の計画から分けて考えます。

### Tier-0 Gateway と NSX Edge

中央集約型の外部接続では、Transit Gateway がトラフィックを Tier-0 Gateway に転送します。Tier-0 は NSX Edge VM 上で動作し、仮想ネットワークを物理ルーターに接続します。これにより north-south トラフィックの経路が中央に集まります。この設計では Edge 配置、アップリンク、アドレス割り当て、ルーティングパラメーターを物理ネットワークチームの構成と合わせます。

分散型外部接続では、Transit Gateway を ESX ホスト全体で共有する VLAN に直接接続できます。この経路は NSX Edge VM や Tier-0 Gateway を使いません。選択によってルーティング位置と利用できるサービスが変わります。分散型を選ぶ前に Edge ベースのサービスが必要か確認します。

| コンポーネント | 役割 | 設計時の確認点 |
|---|---|---|
| VPC | サブネットとポリシー制御を委任する分離ネットワーク境界 | どのワークロードとテナントを含めるか |
| Subnet | VM アダプターを接続する論理 IP 範囲 | どのアドレス方式とアクセスモードが必要か |
| VPC Gateway | サブネット間、および Transit Gateway へのルーティング | VPC 外に出す通信はどれか |
| Transit Gateway | プロジェクト内 VPC と外部接続経路をつなぐ | どの VPC と送信先の通信を許可するか |
| NSX Edge 上の Tier-0 | 仮想ルーティングと物理ルーティングの中央接続 | Edge サービスと中央集約ルーティングが必要か |
| vDS と物理 VLAN | ホストネットワークを物理アップリンクに接続 | 承認済みトランスポートと外部 VLAN 経路はどれか |

### 構成前に通信経路を追跡する

各アプリケーション通信について、送信元サブネット、送信先、ゲートウェイ、ポリシー適用地点、必要な物理送信経路を特定します。同一 VPC の別サブネットにある VM には VPC ルーティング境界を使います。同一プロジェクトの別 VPC なら Transit Gateway を通る場合があります。外部 API には外部接続経路と必要なアドレス変換やファイアウォールポリシーが必要です。

経路図を作ると、管理者が設定すべきコンポーネントと物理ネットワークチームに依頼する項目が明確になります。また、新しいネットワークにアプリケーションを接続する前に、経路やポリシーの不足を見つけられます。

## 実務での進め方

API 接続について、管理者は vCenter や NSX Manager を操作する前に経路を書き出します。

1. アプリケーション VM を VPC 内のプライベートサブネットに割り当てます。
2. 共有データベースが同じ VPC か、プロジェクト内の別 VPC か確認します。
3. 別 VPC の場合、Transit Gateway 経路と通信を許可するポリシーを特定します。
4. 外部 API 用に Tier-0 と NSX Edge を通る中央集約型か、共有物理 VLAN を通る分散型を選びます。
5. 必要なサブネット範囲、アップリンク、VLAN、物理ルーター構成をネットワークチームに確認します。
6. 必要なファイアウォールとルーティング規則だけ追加し、送信元から送信先まで個別にテストします。

管理者は経路と責任者を変更チケットに記録します。これにより、アプリケーションチームは具体的なネットワーク境界を把握でき、接続障害時もどのゲートウェイが経路を担うか推測せずに調査できます。

:::predict アプリケーションには分離サブネット、別 VPC のデータベース、外部 API が必要です。ルートを構成する前に、管理者はどの境界と接続根拠を対応付けるべきですか？
アプリケーション VPC とサブネット、VPC Gateway、データベース VPC へのプロジェクト Transit Gateway 経路、Tier-0 と NSX Edge または分散 VLAN 設計を通る承認済み外部経路を対応付けます。ルート追加前に、各担当者とポリシーおよび物理接続を確認します。
:::

:::warning よくある誤り
- VPC Gateway と Transit Gateway を同義語として扱う。前者は VPC 内、後者は VPC 間と外部経路を接続します。
- 論理サブネットを作るたびに物理 VLAN が必要と思い込む。選択したファブリックと物理アップリンク設計を確認します。
- サービス要件を見ずに分散型外部接続を選ぶ。中央 Edge ルーティングが必要なサービスを確認します。
- 物理ネットワークチームとの調整を忘れる。VLAN、アップリンク、IP、ルーティングを確認します。
- 外部 API 一つのために広範なルートを追加する。通信経路とポリシー境界を限定します。
- 送信先経路が Transit Gateway や外部 Edge にあるのに、VM サブネットだけを調査する。
:::

:::exam-lens 試験で問われる点
- VPC、サブネット、VPC Gateway、Transit Gateway、Tier-0、NSX Edge、vDS、物理 VLAN の役割を特定する。
- 別サブネット、別 VPC、外部ネットワークへの通信を追跡する。
- 必要なサービスと物理接続に応じて中央集約型または分散型を選ぶ。
- 経路の各部分を担当するチームやコンポーネントを特定する。
:::

## まとめ

- VPC は分離された論理ネットワーク境界を提供し、サブネットは IP 範囲を定義します。
- VPC Gateway は VPC 内と Transit Gateway への通信をルーティングします。
- Transit Gateway は複数 VPC と外部接続をつなぎます。
- NSX Edge と Tier-0 は中央集約型の外部経路を提供し、分散型は共有 VLAN 経路を使います。
- ゲートウェイ、ポリシー、物理接続を構成する前に各通信経路を図示します。
