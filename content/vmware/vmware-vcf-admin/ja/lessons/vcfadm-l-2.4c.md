---
id: vcfadm-l-2.4c
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-2.4
title: VPC接続とルーティングを選択、構成する
summary: 集中型または分散型の外部接続を選び、経路の依存関係を検証します。
scenario: An application VPC must reach a shared services network and a partner API. The change ticket asks for high availability but does not
  state whether NSX Edge services are required. The administrator must select the external connectivity model and prepare routing inputs with
  the physical network team.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/06/25/vpc-centralized-network-connectivity-with-guided-edge-deployment/
  title: 'VCF 9.0 Networking: VPC Centralized Network Connectivity with Guided Edge Deployment'
  checked: 2026-12-18
  expect:
  - the transit gateway forwards traffic to a tier-0 gateway
  - no edge vms or tier-0 gateways
  - coordination with the physical networking team is essential
- url: https://blogs.vmware.com/cloud-foundation/2025/07/02/vmware-virtual-private-cloud/
  title: 'VMware Virtual Private Cloud in VMware Cloud Foundation 9.0: A New Era of Private Cloud Networking'
  checked: 2026-12-18
  expect:
  - centralized (ctgw)
  - distributed (dtgw)
  - route tables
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
アプリケーションVPCが共有サービスネットワークとパートナーAPIへ接続する必要があります。変更申請には高可用性の要求がありますが、NSX Edgeサービスが必要か明記されていません。管理者は外部接続方式を選び、物理ネットワークチームとルーティング入力を準備します。

VCF 9は集中型と分散型のTransit Gateway接続を提供します。どちらもVPCゲートウェイを上位ネットワークへ接続しますが、パケット経路と利用可能な機能は異なります。必要なサービス、可用性、アドレス広告、スループット、物理設計を基にトポロジーを選びます。「外部接続を提供する」という要求だけでは決定できません。
:::

## 知っておくこと

### トポロジーを選ぶ前にVPCの経路をたどる

VPC内では、VPCゲートウェイがサブネット間の通信をルーティングします。Transit Gatewayはプロジェクト内のVPCゲートウェイを接続し、南北トラフィックを集約します。上位接続は、NSX Edge VM上のTier-0ゲートウェイ経由、またはESXホスト間で共有するVLANへの直接接続を選べます。この違いによって、ルーティングとサービスが動作する場所が決まります。

集中型接続では、Transit GatewayがNSX Edge VM上のTier-0ゲートウェイへトラフィックを転送します。Tier-0がVPCネットワークを物理ルーターへ接続します。この構成は集中型サービスを支援し、明確なルーティング接続点を提供します。Edgeクラスタとアップリンクがアプリケーション経路に含まれるため、配置、容量、チーミング、障害ドメインを確認します。

分散型接続では、Transit GatewayをESXホスト間で共有するVLANへ直接マッピングします。この上位経路にはNSX Edge VMもTier-0ゲートウェイも使いません。外部接続を簡素化してホップ数を減らせます。一方、物理VLANと物理ルーティング設計が担う範囲が広がり、その経路では集中型Edgeサービスを利用できません。

| 設計項目 | 集中型外部接続 | 分散型外部接続 |
|---|---|---|
| 上位経路 | Transit GatewayからNSX Edge上のTier-0、物理ルーターへ | Transit Gatewayから共有VLAN、物理ファブリックへ |
| EdgeとTier-0 | この接続に必要 | 上位経路では使用しない |
| サービス配置 | Edgeで集中型サービスを利用可能 | 対応する分散型機能を使う |
| 物理側との調整 | BGPまたは静的経路、アップリンクVLAN、ピアアドレス | 共有VLAN、ホストアップリンク、物理経路 |
| 選択の目安 | Tier-0サービスや集中接続が必要 | Edgeアプライアンスなしの直接接続を希望 |

「分散型」は「ルーティングがない」という意味ではありません。VPCゲートウェイとTransit Gatewayは引き続きトラフィックをルーティングします。違いは、外部への上位接続がEdge Tier-0経由ではなくVLANへ分散される点です。

### 集中型ルーティングの入力を準備する

集中型接続では、vSphereクラスタにNSX Edge VMを配置し、Edgeクラスタにまとめます。デプロイワークフローではクラスタ名、Edge VMサイズ、オーバーレイMTU、コンピュート配置、管理ネットワーク、チーミングポリシーを指定します。チーミングポリシーはEdgeデータインターフェイスをホストアップリンクへ対応付けます。デプロイ前に、アップリンクポートグループと物理スイッチ構成を確認します。

Tier-0ゲートウェイはTransit Gatewayを外部ルーターへ接続します。動的ルーティングにはBGPがよく使われます。管理者はTier-0とピアの自律システム番号、アップリンクVLAN ID、ローカルインターフェイスアドレス、BGPピアアドレス、MTU、パスワード、BFD設定を用意します。静的経路も使用できますが、到達対象プレフィックスとフェイルオーバー動作を明示した計画が必要です。

アドレスブロックはBGPピアリングとは別の依存項目です。VPC外部IPブロックはVCFが所有し、物理ネットワークで使う範囲と重複させてはいけません。Tier-0はBGPを通じてこの外部範囲をルーターへ広告します。プライベートTransit Gateway IPブロックはプロジェクトのTransit Gatewayに属し、外部へ広告されません。2つのプールを混同せず、IPAM記録を確認してから割り当てます。

### 可用性と通信経路を評価する

集中型接続では、サービスルーターをアクティブ/アクティブまたはアクティブ/スタンバイで構成できます。モードによって利用できるサービスと経路動作が変わります。Edge VM障害、上流ルーター障害、リンク障害、保守作業を設計に含めます。Edge VMが2台あるだけではサービス可用性の証明になりません。必要な機能ごとの対応モードを確認し、フェイルオーバー後に物理ルーターが期待する経路を認識することを検証します。

分散型外部接続はその接続のためのEdge VM配備を避けますが、ホストや物理ネットワークへの依存は残ります。参加ホストまでVLANを伝送し、アップリンクチーミングをスイッチ設計に合わせ、物理ネットワークで対象範囲をルーティングします。単一ホストの試験では、別ホストで隠れているVLANやアップリンクの不整合を検出できないことがあるため、複数ホストを使います。

## 実務での手順

申請ではVPCアプリケーションからBGP経由で外部パートナーへ接続します。アプリケーションにはゲートウェイファイアウォールとSNATも必要です。ワークロードドメインに2ノードのEdgeクラスタがあります。

1. 集中型Tier-0サービスが必要なため、単なるVLAN接続ではなく集中型接続を選びます。
2. Edgeクラスタの容量と、管理インターフェイスおよびデータインターフェイスのポートグループを確認します。
3. ネットワークチームからTier-0 ASN、パートナールーターASN、アップリンクVLAN ID、ローカル/ピアIP、MTU、BFD要件を取得します。
4. プロジェクトに重複しないVPC外部IPブロックと、別のプライベートTransit Gatewayブロックを予約します。
5. Tier-0とBGP隣接関係を構成し、セッション、受信プレフィックス、広告プレフィックスを検証します。
6. 必要なゲートウェイファイアウォールとSNATを構成し、既知の送信元と宛先を使ってVMから試験します。
7. 計画したEdgeまたはアップリンク停止後に経路が復旧し、アプリケーションへ到達できることを確認します。

要件が集中型ゲートウェイサービスのない直接接続へ変わった場合は、分散型接続を再評価します。Transit Gateway接続を変更する前に、共有VLAN、ホスト到達性、物理経路の担当者を確認します。設計変更はパケット転送場所と検査可能なサービスを変えます。

:::predict チケットにはパートナーAPIへの接続と高可用性が記載されていますが、Edgeサービスの要件はありません。Transit Gatewayの集中型または分散型接続を選ぶ前に、何を明確にする必要がありますか？
アプリケーション担当者とネットワーク担当者に、必要なネットワークサービスと物理ルーティング設計を確認します。集中型接続はEdgeとTier-0経路を使い、分散型接続はEdge VMとTier-0ゲートウェイを使いません。方式はサービス要件と経路広告要件で決めます。「高可用性」という表現だけでは決められません。
:::

```oca-lab
{
  "id": "vcfadm-24c-partner-route-branch",
  "title": "パートナー接続経路を選択する",
  "prompt": "パートナーAPI要求とEdgeサービスの指定漏れを使って、ルーティング経路を決定します。",
  "start": "service-need",
  "nodes": {
    "service-need": {
      "prompt": "アプリケーションVPCにパートナーAPIへの経路が必要です。チケットには高可用性とありますが、Edgeサービスの指定がありません。管理者が最初に行うことは何ですか？",
      "choices": [
        {
          "label": "Transit Gatewayモードを選ぶ前に、必要なネットワーク機能、耐障害性の要件、経路のアドバタイズ方法をアプリケーション担当者と物理ネットワーク担当者に確認する。",
          "verdict": "best",
          "outcome": "経路選択に必要な要件がそろう",
          "explain": "提示された証拠からは、集中型Edgeサービスが必要か判断できません。要件を確認すれば曖昧さを解消でき、ルーティングに必要な情報を物理ネットワーク担当者に渡せます。",
          "next": "route-review"
        },
        {
          "label": "チケットに高可用性とあるため、すぐに分散型接続を選ぶ。",
          "verdict": "avoid",
          "outcome": "不完全な記述だけでトポロジーを選んでいる",
          "explain": "高可用性という言葉だけでは、必要なサービスや経路の動作は分かりません。分散型接続ではEdge VMとTier-0 Gatewayを使わないため、要件を確認せずに選ぶと必要な機能が欠ける可能性があります。"
        }
      ]
    },
    "route-review": {
      "prompt": "担当者は、パートナー経路に集中型Edge接続が必要だと確認し、物理接続とアドバタイズの詳細を提示しました。デプロイ前に何を記録すべきですか？",
      "choices": [
        {
          "label": "VPCプレフィックスだけで経路エントリを作成し、デプロイ後にネットワーク担当者がパートナーのネクストホップを推定するよう依頼する。",
          "verdict": "avoid",
          "outcome": "必要な経路依存関係が未定義のまま残る",
          "explain": "VPCプレフィックスだけでは、パートナーとの接続点やアドバタイズ方法は特定できません。この依存関係を後回しにすると、VPCを構築しても北向き経路を利用できないおそれがあります。"
        },
        {
          "label": "集中型EdgeとTier-0の経路、確認済みのルーティング入力、変更後の到達性を検証する担当者を記録する。",
          "verdict": "best",
          "outcome": "意図した経路と検証責任が明確になる",
          "explain": "これにより、初回チケットで不足していたサービス経路と物理的な依存関係を記録できます。変更後の確認では、想定したパートナー到達性と実際の状態を比較できます。"
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning よくある誤り
- 集中型Tier-0経路が必要なサービスを想定しながら分散型接続を選択する。
- コンピュート配置、MTU、チーミング、物理アップリンクを確認せずEdge VMを配備する。
- BGPセッションの確立だけでアプリケーションサブネットの広告と到達性を確認したと思う。
- データセンターまたはパートナーネットワークと重複する外部IPプールを使う。
- プロジェクト内の範囲であるプライベートTransit Gatewayアドレスを外部へ広告する。
- 1台のESXホストまたは1台のVMからしか検証しない。
- サービスモードと上流経路のフェイルオーバーを確認せず、Edge VM 2台で高可用性が保証されると思う。
:::

:::exam-lens 試験で確認する点
- VPCサブネットの通信をVPCゲートウェイとTransit Gatewayに沿って追跡する。
- 集中型Tier-0/EdgeルーティングとVLANへの直接分散接続を区別する。
- Edge配備、BGP、VLAN、アドレスプールの入力を特定する。
- 必要なサービスに合わせてトポロジーを選び、障害時の経路を試験する。
:::

## まとめ

- 集中型接続はTransit GatewayからNSX Edge上のTier-0へ転送します。
- 分散型接続はEdge VMやTier-0を使わず、共有VLANへ直接接続します。
- BGPと外部IPブロックには物理ネットワークチームとの調整が必要です。
- プライベートTransit Gatewayブロックはプロジェクト内の範囲で、外部へ広告しません。
- 代表的なVMとホストから経路、サービス、フェイルオーバーを検証します。
