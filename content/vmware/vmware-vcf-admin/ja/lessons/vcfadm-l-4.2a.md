---
id: vcfadm-l-4.2a
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.2
title: VCF Fleetの範囲と管理コンポーネントを説明する
summary: 管理計画でクラスタ、ドメイン、インスタンス、Fleet、Private Cloudを区別します。
scenario: An infrastructure team operates two VCF instances in separate regions. Leadership wants shared identity, lifecycle, license, and configuration
  oversight while preserving workload-domain ownership. The administrator must identify the fleet boundary and the components that operate across
  it.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
  title: Planning a Successful VMware Cloud Foundation 9.0 Deployment
  checked: 2026-12-18
  expect:
  - a vcf fleet can be comprised of one or more vcf instances
  - a single instance of vcf operations and a single instance of vcf automation
  - each workload domain is built with its own vcenter server
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
  title: 'Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud'
  checked: 2026-12-18
  expect:
  - a vcf fleet is a new vcf 9.0 term
  - multiple instances of vcf can be deployed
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
インフラチームは別々のリージョンで2つのVCFインスタンスを運用しています。経営陣はWorkload Domainの所有権を維持しつつ、ID、ライフサイクル、ライセンス、構成を共通管理したいと考えています。管理者はFleet境界と複数環境に適用されるコンポーネントを特定します。

VCF管理には入れ子になった複数の範囲があります。ESXホストがクラスタを構成し、vCenterが管理します。Workload Domainは独自vCenterの下に仮想インフラをまとめます。VCFインスタンスはManagement Domainを持ち、複数Workload Domainを含められます。VCF Fleetは1つ以上のVCFインスタンスをFleet管理下にまとめます。VCF Private Cloudは複数Fleetを含む、さらに広い利用/管理グループです。変更や所有者割当の前に対象範囲を確認します。
:::

## 知っておくこと

### インベントリ階層を対応付ける

各Workload Domainには独自vCenter Serverがあります。VCFインスタンスはコア管理コンポーネント用の単一Management Domainを持ち、異なるワークロードタイプ用のVI Workload Domainを追加できます。Fleetは1つ以上のVCFインスタンスを含み、1リージョンまたは2リージョンにまたがれます。VCF計画記事はFleetに1つのVCF Operationsと1つのVCF Automationインスタンスがあり、管理対象インスタンスとドメインにサービスを提供すると説明しています。

この階層は、運用者がオブジェクトを確認する際に重要です。クラスタ設定は1つのvCenterに限定される場合があります。ドメイン操作はそのvCenterに関連付く複数クラスタへ影響することがあります。Fleet IDまたはライセンス変更は複数VCFインスタンスへ届く可能性があります。Private Cloudのグループには複数Fleetが含まれることもあります。UIの場所と対象選択は単なる画面移動ではなく、変更検証の一部です。

| 範囲 | 含まれるもの | 管理時の確認 |
|---|---|---|
| クラスタ | ESXホストと共有コンピュート容量 | どのホストとワークロード配置に影響するか |
| Workload Domain | 専用vCenter配下のクラスタ | どのドメインライフサイクルと所有者に影響するか |
| VCFインスタンス | Management Domainと1つ以上のWorkload Domain | どのVCF環境を対象にするか |
| VCF Fleet | 共通Fleet管理下の1つ以上のインスタンス | どのFleetポリシーとサービスを適用するか |
| VCF Private Cloud | 1つ以上のVCF Fleet | どの広範な利用者/組織グループが対象か |

### Fleetサービスとインスタンスリソースを分ける

Fleetレベル管理では集中ID、パスワード、証明書、構成管理、タグ、ライフサイクル、ライセンスなど、Fleet横断の作業をまとめます。一方Workload Domainには独自コンピュート、ネットワーク、ストレージ、vCenterリソースがあります。Fleetコンソールはインスタンスやドメイン境界を消しません。Fleet横断機能に使いながら、設定がFleet全体、単一インスタンス、個別コンポーネントのどこまで適用されるか確認します。

引用した計画ガイドのFleetモデルでは、Fleet内の共有VCF OperationsとVCF Automationが管理対象インスタンスにサービスを提供します。これらの共有コンポーネントについて可用性と全管理拠点からのアクセスを計画します。ネットワーク到達性、IDソース統合、証明書、バックアップはFleet全体で機能しなければなりません。あるリージョンが分離される場合、接続中断中に中央機能がどこまで利用可能か、ローカル運用が必要かを確認します。

### 対象選択と範囲を変更制御にする

Fleet操作の前に選択したFleetと影響対象VCFインスタンスを確認します。インスタンス操作ではManagementまたはWorkload Domainを確認します。vCenterまたはクラスタ操作では実際のインベントリオブジェクトと親を確認します。想定影響と所有者を記録します。正しい操作を誤ったインスタンスへ適用すると、リージョン間障害や構成ドリフトが起こる場合があります。

リージョン、Fleet、VCFインスタンス、Workload Domain、vCenter、クラスタ、所有者を記した対応表を使います。Fleet拡大に合わせて更新します。対応表には中央VCF Operations/Automationエンドポイント、ローカル管理ネットワーク、Domain管理者、エスカレーション先を記載します。リージョン名、インスタンス名、Workload Domain名が似ている場合は特に重要です。

### Fleetの拡大と境界を計画する

別のVCFインスタンスを追加する際、既存Fleetか別Fleetかを判断します。ID信頼、ネットワーク接続性、ソフトウェアライフサイクル調整、ライセンス、データ所在地、管理を考慮します。共有Fleetは中央管理の重複を減らしますが、中央コンポーネントと接続性への依存を作ります。別Fleetは管理分離を強めますが、独自の管理サービスと運用手順が必要です。

2リージョンFleetでは中央サービスの場所と各インスタンスからのネットワーク経路を記録します。管理遅延が対応設計の範囲にあるか測定し、DNS、NTP、証明書エンドポイントが両拠点から解決できることを確認します。リージョン間接続の責任者と、リージョン障害中にコンソールへアクセスできる代替運用者を決めます。Fleet接続が利用できない場合にローカルで実行できる変更と、中央管理の復旧を待つ作業を文書化します。アーキテクチャ図を運用判断につなげられます。

インベントリ対応表は変更記録とともに版管理します。インスタンス名変更、移行、削除時は、次のFleet横断作業の前に対応表を更新します。表示名だけに依存せず、インスタンスIDとvCenter FQDNを含めます。四半期のアクセスレビューでは対応表と実効ロールを比較し、所有者や対象ドメインがなくなったグループを削除します。

常に最大のグループが正しいと思わないでください。同一リージョンでチームが共通でも、セキュリティ境界のため別Fleetが必要な場合があります。中央管理と接続性が設計要件を満たせば、複数リージョンで1つのFleetを利用できます。理由と中央サービス障害時の運用を記録します。

## 実務での手順

2つのVCFインスタンスが2リージョンで動作し、経営陣は単一Fleetビューを求めています。Workloadチームは現在のvCenter所有権を保ちます。

1. 各リージョンのVCFインスタンス、Management Domain、Workload Domain、vCenter、クラスタ所有者を棚卸しします。
2. 予定範囲で1つのVCF Operationsと1つのVCF Automationを共有するFleet設計を検証します。
3. 中央サービスと両リージョンの間でネットワーク到達性、ID信頼、DNS、NTP、証明書、バックアップ経路を確認します。
4. Fleet横断作業を実行できるチームと、単一インスタンス/Domainに限定されるチームを定義します。
5. 対応ワークフローで2つ目のVCFインスタンスをFleetに追加し、登録とインベントリを検証します。
6. 権限を持つ運用者が両インスタンスを表示でき、Domain管理者は委任範囲だけを表示できることを試験します。
7. Fleet対応表と中央管理コンポーネントへの接続喪失時の手順を記録します。

2つ目のインスタンスがインベントリに表示されてもFleetサービスが不完全なら、オンボーディング状態、ID統合、証明書、コンポーネント健全性を調査します。不完全なFleet登録を補うためにローカルドメインを変更しないでください。

:::predict 運用者が構成変更を適用しようとしたところ、名前が似たオブジェクトが2つ表示されました。それぞれ別のVCFインスタンス配下にあります。対象を選ぶ前に何を確認しますか？
変更要求に記載されたVCFインスタンス、Workload Domain、オブジェクトの親範囲を照合し、対象の識別情報と変更権限を確認します。表示名だけで選ばず、正しい管理境界にあることを確かめてから変更します。
:::

:::warning よくある誤り
- FleetとVCFインスタンスを同じ範囲の別名として扱う。
- Fleet横断管理でWorkload DomainのvCenter境界がなくなると思う。
- 対象Fleetとインスタンスを確認せずFleetレベル変更を適用する。
- 中央接続とID信頼を検証せずリモートインスタンスを追加する。
- 文書化された構成に反してFleetコンポーネントを重複させる。
- リージョンと所有者を対応付けず似たインスタンス名/ドメイン名を使う。
:::

:::exam-lens 試験で確認する点
- クラスタ、Workload Domain、VCFインスタンス、Fleet、Private Cloudの関係を説明する。
- Fleetレベルで動作するコンポーネントと管理機能を特定する。
- 共有管理サービスとインスタンス/Workload Domainリソースを区別する。
- Fleetまたはインスタンス変更の前に対象範囲を確認する。
:::

## まとめ

- VCF Fleetは共通管理のため1つ以上のVCFインスタンスをまとめます。
- Workload Domainごとに独自vCenterがあり、各インスタンスはManagement Domainを持ちます。
- 引用したFleetモデルはVCF OperationsとVCF Automationを各1つ持ちます。
- 共有Fleetサービスは管理拠点間の接続性とID統合に依存します。
- 似たインスタンス/ドメインを操作する前にリージョンからクラスタまでの範囲表を確認します。
