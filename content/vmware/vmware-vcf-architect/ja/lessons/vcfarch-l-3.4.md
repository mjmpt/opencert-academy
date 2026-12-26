---
id: vcfarch-l-3.4
exam: vmware-vcf-architect
exam_version: 2V0-13.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-arch-3.4
title: VMware Cloud Foundation (VCF) の物理設計を作成する
summary: 承認済みの VCF 論理設計を、調達と展開にすぐ使える具体的なハードウェア、ストレージ、ネットワーク、ケーブリング、IP アドレッシング仕様へ変換する方法を学びます。
scenario: ハードウェア見積もりの提出期限が 2 週間後に迫り、データセンターエンジニアリングチームがコンピュートホスト、NVMe ストレージデバイス、vSAN ネットワークトラフィック分離、VLAN、ラックレイアウトの正確な仕様を求めています。
sources:
- url: https://blogs.vmware.com/cloud-foundation/2026/10/16/why-vsan-esa-only-supports-nvme-solid-state-storage-devices/
  title: Why vSAN ESA Only Supports NVMe Solid State Storage Devices
  checked: 2026-12-18
  expect:
  - support of vsan osa on all-flash configurations continues
- url: https://blogs.vmware.com/cloud-foundation/2025/06/19/network-traffic-separation-in-vsan-storage-clusters-for-vcf-9-0/
  title: Network Traffic Separation in vSAN Storage Clusters for VCF 9.0
  checked: 2026-12-18
  expect:
  - the network traffic separation feature is only available
  - it is not available when a vsan hci deployment option has been selected
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modernize-networking-in-vcf-9-0/
  title: VMware Cloud Foundation 9.0 Networking Re-imagines the Cloud Operating Model for Private Clouds
  checked: 2026-12-18
  expect:
  - full compatibility with existing vsphere vds vlan-based networking architectures
  - isolated, policy-driven virtual networks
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
先月、アーキテクチャ審査委員会が VCF 論理設計を承認しました。プロジェクトは調達と構築準備のフェーズに入ります。データセンターエンジニアリングチームから、ベンダー見積もりの有効期限である 10 営業日以内に VCF 物理設計仕様書を完成させてほしいという変更要求が届きました。

ネットワークチームは、top-of-rack スイッチ向けの正確な VLAN ID、BGP ASN、MTU 設定、アップリンクポート割り当てを求めています。サーバーチームは、CPU ソケット数、ホストあたり RAM 容量、NIC 速度、ブートデバイス仕様を必要としています。ストレージチームからは、新規クラスターを vSAN Express Storage Architecture (ESA) 向けに NVMe ドライブで標準化すべきか、既存の all-flash SATA/SAS サーバーを再利用して vSAN Original Storage Architecture (OSA) で稼働させるべきか質問が来ています。同時にファシリティ担当者は、各 fault domain が真に独立した電源とスイッチ基盤上に配置されるよう、消費電力、冷却負荷、ラック配置図を求めています。
:::

## 知っておくべきこと

### VCF 物理設計の目的

物理設計は、論理設計にある抽象コンポーネントのすべてを、構築可能な具体仕様へ変換します。論理設計が機能境界と設計判断を定義するのに対し、物理設計は正確な部品表 (BOM)、ハードウェア互換性チェック結果、IP アドレッシング表、VLAN 台帳、DNS レコード、ラック実装図、ポート間ケーブリング表を提供します。

すべての物理設計判断は、論理設計判断とビジネス要件に遡って説明できなければなりません。たとえば論理設計で本番データベースにラックレベルの fault domain を要求している場合、物理設計では異なる fault domain のホストが別の top-of-rack スイッチと独立した PDU に接続されていることを証明する必要があります。そのマッピングが欠けると、論理図は見せかけの冗長性に終わります。

### コンピュートとハードウェア互換性の仕様

物理コンピュートのサイジングは、ベースライン需要に成長予測、HA オーバーヘッド、保守用余力を加えて算出します。次の項目を明確に指定します。

- **CPU**: ソケット数、コア数、クロック周波数、および EVC の複雑さを避けて vMotion を円滑に行うためのクラスター内命令セット統一。
- **Memory**: ホストあたり総 DIMM 容量、メモリ帯域幅低下を防ぐための均等なチャネル搭載、ECC サポート。
- **Boot devices**: ハイパーバイザ導入とコアダンプ用にサイジングされた、冗長構成かつサポート対象のエンタープライズブートメディア (ミラーリングされた NVMe やエンタープライズ SSD など)。
- **Network adapters**: 単一のアダプタカードやライザー障害から保護するため、別々の PCIe スロットに分散したデュアルポートまたはクアッドポート NIC。
- **Hardware compatibility**: すべてのサーバーモデル、BIOS バージョン、ファームウェア、NIC ドライバ、ストレージコントローラが、対象 VCF バージョンの Broadcom Compatibility Guide に掲載されていることを確認します。

### 物理ストレージ設計: vSAN ESA と vSAN OSA

ストレージアーキテクチャは、VCF における最も重要な物理設計判断の 1 つです。vSAN ESA は NVMe ソリッドステートストレージデバイス専用として設計されています。単一階層のログ構造アーキテクチャにより専用キャッシュ層のボトルネックを取り除くため、すべてのドライブに高い並列性と低遅延が直接求められるからです。もしハードウェア部品表に SATA や SAS SSD が含まれている場合、そのドライブ上で vSAN ESA を展開することはできません。

一方で、all-flash 構成における vSAN OSA のサポートは継続されます。ブラウンフィールド環境で認定済みの既存 SATA/SAS all-flash サーバーの寿命を延ばしたい場合、ディスクグループごとに専用キャッシュデバイスと容量デバイスを分ける vSAN OSA は引き続き有効な物理設計選択肢です。グリーンフィールド展開では、NVMe ベースホストで標準化することで、vSAN ESA の効率性、シンプルな単一階層ドライブ管理、最新ストレージ機能を活用できます。

| 物理ストレージ属性 | vSAN ESA | vSAN OSA (All-Flash) |
| :--- | :--- | :--- |
| サポート対象メディア | NVMe ソリッドステートストレージデバイスのみ | All-flash SATA、SAS、または NVMe SSD |
| 階層構造 | 単一階層ストレージプール (専用キャッシュデバイスなし) | 2 階層ディスクグループ (キャッシュデバイスと容量デバイス) |
| 代表的なネットワーク基準 | 高スループット冗長 NIC (25 GbE、100 GbE 以上) | 冗長 10 GbE 以上 (25 GbE 以上を推奨) |
| 適した物理構成 | NVMe 密度とリビルド負荷低減を狙うグリーンフィールド | 既存認定済み SATA/SAS all-flash ハードウェアの活用 |
| ドライブ障害の影響範囲 | ディスクグループ停止を伴わない個別ドライブ障害 | キャッシュドライブ障害がディスクグループ全体に影響 |

### 物理ネットワーク、アップリンク、およびトラフィック分離

物理ネットワーク仕様では、論理トラフィックゾーンを具体的なスイッチポート、VLAN ID、MTU 値、チーミングポリシーに落とし込みます。既存データセンターネットワークとの統合において、VCF 9.0 は既存の vSphere VDS VLAN ベースネットワークアーキテクチャとの完全な互換性を維持しています。物理アップリンク (vmnic) を分散スイッチへ直接割り当て、標準的な VLAN トランキング、LACP または Route Based on Physical NIC Load、および文書化された MTU 設定 (通常、オーバーレイとストレージ経路はエンドツーエンドで 9000 バイト、レガシースイッチ要件がある箇所は 1500 バイト) を構成できます。

同時に、論理設計で分離されたポリシー駆動の仮想ネットワークが求められる場合、物理設計では edge cluster ホストのサイジング、Geneve オーバーレイカプセル化用の物理 NIC 帯域、TEP (Tunnel Endpoint) IP プール割り当て、上流 top-of-rack またはスパインルーターとの BGP ピアリングパラメータを確定する必要があります。

VCF 9.0 の分離構成 (disaggregated) vSAN ストレージクラスターでは、ネットワークトラフィック分離の適用範囲に注意が必要です。VCF 9.0 において、network traffic separation 機能はリモートコンピュートクラスターにストレージを提供する専用 vSAN ストレージクラスターでのみ利用できます。vSAN HCI 展開オプションを選択した場合は利用できません。専用 vSAN ストレージクラスターの物理 NIC を設計する際は、コンピュートクラスター向けクライアントトラフィックと内部 vSAN バックエンドレプリケーション/リシンクトラフィックを分離する別経路とサブネットを計画できます。標準的な HCI クラスターでは、両トラフィックが構成済みの vSAN VMkernel ネットワークを共有するため、ピーク時のリビルドスループットを含めてサイジングする必要があります。

### 物理ラック、電源、冷却、アドレッシング

完全な物理設計には、エンジニアが迷わず作業できるファシリティおよびアドレッシング表が含まれます。

- **ラック実装図**: 各ホスト、top-of-rack スイッチ、帯域外管理スイッチ、および A/B 系統冗長 PDU の正確な U 位置。
- **電力と冷却の予算**: シャーシあたりの最大消費電力 (W)、発熱量 (BTU/hr)、データセンター施設部門と確認済みのラック重量上限。
- **IP アドレッシングと VLAN 表**: management、vMotion、vSAN、host overlay TEP、edge overlay TEP、ワークロードサブネットごとの正確な CIDR、ゲートウェイ、サブネットマスク、VLAN ID、DHCP/固定割り当て区分。
- **DNS および NTP レコード**: すべてのホスト、管理アプライアンス、仮想 IP の正引き/逆引き DNS エントリと、冗長な stratum-1 または stratum-2 の NTP ソース。
- **ケーブリングマトリクス**: 接続元機器とポート、接続先スイッチとポート、光トランシーバー種別、ファイバー種別 (SMF/MMF)、ケーブルラベル形式。

## 実務での進め方

エンジニアリングチームと VCF 物理設計パッケージを作成する際は、次の順序で作業します。

1. **ハードウェア互換性を確認する**: 部品表を確定する前に、提案するすべてのサーバー、NIC、トランシーバー、ブートデバイス、NVMe または SSD ドライブモデルを対象 VCF リリースの互換性マトリクスで検証します。
2. **ストレージメディアの整合性を検証する**: 論理ストレージポリシーを物理メディアに合わせます。vSAN ESA クラスターでは NVMe のみの構成を確認し、vSAN OSA all-flash クラスターではキャッシュ対容量の比率を確認します。
3. **トラフィック分離向けの vSAN 展開トポロジを確認する**: クラスターが専用ストレージ (分離構成) か HCI かを確認します。vSAN network traffic separation は専用ストレージクラスターにのみ適用し、HCI クラスターでは共有 vSAN アップリンクを十分にサイジングします。
4. **物理 NIC とスイッチポート割り当てを確定する**: 各 VMkernel とアップリンクを別の PCIe カードおよび別の top-of-rack スイッチに分散します。VDS VLAN ベースネットワークとオーバーレイ仮想ネットワークの両方について、正確な VLAN トランク、MTU 値、チーミングポリシーを文書化します。
5. **アドレッシングおよびケーブリング作業簿を作成する**: IP サブネット、VLAN ID、BGP ASN、DNS A/PTR レコード、NTP サーバー、パッチパネルケーブリングラベルの各タブを埋めます。
6. **物理的な fault domain の独立性を検証する**: ラック実装図と A/B 電源系統、上流スイッチのアップリンクを突き合わせ、1 つの電源タップやラックスイッチ障害が複数の fault domain に影響しないことを確認します。
7. **構築前準備レビューを実施する**: ネットワーク、ストレージ、サーバー、ファシリティの各担当者と一緒にパッケージを確認します。最初のラックに通電する前に、ケーブル長不足、光モジュールの不一致、ファイアウォールルールの漏れを解消します。

:::predict VCF 9.0の構築レビューで、提案されたストレージクラスターはリモートコンピュート専用でNVMeデバイスを使用し、HCI案は却下されました。ネットワークエンジニアがクライアントストレージトラフィックとvSANバックエンドトラフィックの分離を求めています。どの物理設計方針が適切ですか。また、発注前に何を検証すべきですか？
証拠から分離構成のトポロジーであり、HCIが明示的に却下されているため、専用vSANストレージクラスターでネットワークトラフィック分離を計画します。発注前に、提案するサーバー、NVMeデバイス、NIC、ファームウェア、トランシーバーが対象リリースの互換性ガイダンスに適合することを確認し、意図した分離を実現できる物理経路とサブネットも検証します。一般的なHCI設計では、ハードウェアが似ていても、この機能に必要なトポロジー条件を満たしません。トポロジーの判断とデバイス互換性は別々の確認事項であり、一方で他方を代替することはできません。
:::

:::warning よくある誤り
- **vSAN ESA 計画クラスター向けに SATA/SAS ドライブを発注する**: vSAN ESA は NVMe ソリッドステートストレージデバイスを必須とします。搬入後に非互換メディアが発覚すると、展開が数週間単位で遅延します。
- **vSAN network traffic separation が HCI クラスターでも使えると思い込む**: 標準の vSAN HCI クラスターで VCF 9.0 の network traffic separation を構成しようとしても、専用 vSAN ストレージクラスター限定機能のため利用できません。
- **物理経路全体での MTU 不一致**: ホストの vDS と VMkernel を MTU 9000 に設定したまま、上流のトランクポート 1 か所が 1500 のままになっていると、パケット断片化が起きて vSAN やオーバーレイ性能が大きく劣化します。
- **すべてのアップリンクを 1 枚のマルチポート NIC に集約する**: デュアルポート冗長はケーブルやスイッチ障害を防ぎますが、両ポートが同じ PCIe カード上にあると、カード 1 枚の故障でホスト全体が切断されます。
- **物理的な fault domain 分離の欠如**: 論理的に 3 つの fault domain を定義しても、すべてのホストを同じ top-of-rack スイッチや単一の UPS 系統に接続していては、ラックレベル可用性が成立しません。
- **DNS および NTP 計画の不備**: 事前に検証済みの正引き/逆引き DNS レコードと正確な NTP 同期なしに VCF を展開すると、変更ウィンドウ中に証明書検証エラーや bring-up 遅延が発生します。
:::

:::exam-lens 試験で問われる点
試験目標 `vmware-vcf-arch-3.4` では、論理要件を正確な物理インフラ制約にマッピングし、非互換構成を回避できるかが問われます。次のトピックに備えてください。

- ハードウェア互換性確認とメディア要件。特に vSAN ESA が NVMe ソリッドステートストレージデバイスのみをサポートする理由と、vSAN OSA all-flash のサポート継続。
- 物理 NIC 配置、独立した PCIe スロットとスイッチにまたがるアップリンク冗長化、MTU の一貫性、BGP/VLAN 設計。
- VCF 9.0 の vSAN network traffic separation が適用可能な条件 (専用ストレージクラスターであり、HCI 展開オプションではないこと)。
- ラック、電源系統、top-of-rack スイッチにまたがる論理 fault domain の物理実現。
- 物理スイッチとホスト層における、VDS VLAN ベースネットワークアーキテクチャおよび分離されたポリシー駆動仮想ネットワークの両立。
:::

## まとめ

VCF 物理設計は、承認済みの論理アーキテクチャを調達およびデータセンターエンジニアリング向けの正確で実行可能な設計図に変えます。互換性のあるコンピュートハードウェアを確定し、vSAN ESA (NVMe 専用) または vSAN OSA (all-flash) にストレージメディアを適合させ、物理スイッチ間で MTU とアップリンク冗長性を徹底し、分離構成の専用ストレージクラスターに対してのみ vSAN network traffic separation を正しく適用します。厳密なラック、電源、IP、DNS、ケーブリング表と組み合わせることで、高コストなハードウェアの手戻りを防ぎ、予測可能な bring-up を実現します。
