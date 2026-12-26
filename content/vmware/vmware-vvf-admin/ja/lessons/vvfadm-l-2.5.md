---
id: vvfadm-l-2.5
exam: vmware-vvf-admin
exam_version: 2V0-16.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vvf-admin-2.5
title: Supervisor と vSphere Kubernetes Service (VKS) を理解する
summary: Supervisor、vSphere Namespace、ストレージポリシー、VKS を使って VVF クラスター上で Kubernetes クラスターとモダン VM を実行する仕組みを学びます。
scenario: ソフトウェア開発チームが、別のベアメタルコンテナクラスターを保守せずに既存 vSphere 基盤上でセルフサービス型 Kubernetes クラスターを利用したいと依頼しています。プラットフォーム管理者は Supervisor、vSphere Namespace、VKS
  Quickstart の前提条件、VM Service 連携を説明する必要があります。
sources:
- url: https://blogs.vmware.com/cloud-foundation/2026/08/13/operationalizing-vmware-cloud-foundation-control-plane-for-kubernetes-workloads/
  title: Operationalizing VMware Cloud Foundation Control Plane for Kubernetes Workloads
  checked: 2026-12-18
  expect:
  - control plan, referred to as the vsphere supervisor
  - vsphere namespaces
  - resource boundaries
- url: https://blogs.vmware.com/cloud-foundation/2026/12/11/simplifying-kubernetes-deployment-with-vmware-vsphere-kubernetes-service-quickstart/
  title: Simplifying Kubernetes Deployment with VMware vSphere Kubernetes Service Quickstart
  checked: 2026-12-18
  expect:
  - both must be enabled on the target cluster
  - a storage policy
  - management and workload networks
- url: https://blogs.vmware.com/cloud-foundation/2025/07/16/vmware-cloud-foundation-9-0-purpose-built-for-app-modernization/
  title: 'VMware Cloud Foundation 9.0: Purpose-Built for App Modernization'
  checked: 2026-12-18
  expect:
  - vm service in vcf 9.0 provides a kubernetes-native method
  - content libraries
  - full lifecycle operations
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
社内のソフトウェアチームが、顧客向け Web アプリケーションをモノリシックな仮想マシンから Kubernetes 上のマイクロサービスへモダナイズしています。設計チケットを通じて、開発、ステージング、本番の 3 つの Kubernetes クラスターが依頼されました。また、従来のデータベースを仮想マシンとしてコンテナと同じライフサイクル手順の中に共存させたいという要望もあります。

管理されていない別の Linux サーバーを用意して手動で Kubernetes インストーラーを実行する代わりに、プラットフォームチームは既存の VVF クラスター上で直接 Supervisor と vSphere Kubernetes Service (VKS) を有効化できます。これにより、運用チームは vCenter 上でコンピュートクォータ、ストレージポリシー、ネットワーク境界を強制しつつ、開発者は Kubernetes ネイティブな API を利用できます。
:::

## 知っておくべきこと

### vSphere Supervisor 制御プレーン

vSphere クラスター上で有効化すると、vSphere Supervisor と呼ばれる制御プレーンがクラスターのコンピュート、ストレージ、ネットワークを Kubernetes 互換プラットフォームへ変換します。Supervisor は制御プレーン VM をクラスター上で直接稼働させ、vCenter のインベントリおよび RBAC と統合し、モダンワークロードの希望状態を維持します。

クラスター基盤の制御権限は引き続き管理者が保持します。対象クラスターで Supervisor を有効化する前に、vSphere DRS と vSphere HA の両方を対象クラスターで有効にしておく必要があります。また、Supervisor とコンテナイメージ向けのストレージポリシー、および適切に計画された管理ネットワークとワークロードネットワークを用意します。VKS Quickstart ワークフローを使えば、これらの事前確認を簡素化し、手作業の推測に頼らずに初期有効化を進められます。

### vSphere Namespace とリソース境界

vSphere Namespace は、Supervisor 内部におけるガバナンスと分離の基本単位です。これは vCenter のリソースプールに直接対応付くリソース境界として機能し、以下を適用します。

- **権限:** 誰が認証を受け、その Namespace 内にリソースを展開できるか。
- **コンピュート制限:** チームやアプリケーション環境に割り当てられる CPU およびメモリの最大消費量。
- **ストレージポリシーとクォータ:** 開発者が永続ボリュームとして要求できる SPBM ポリシーと、消費可能なストレージ容量の上限。
- **ネットワーク設定:** Pod やサービスが利用できるワークロードネットワークセグメントやロードバランサーアドレス。
- **コンテンツライブラリ:** Namespace 内で公開する承認済み VM テンプレートや Kubernetes ノードイメージ。

開発者は割り当てられた vSphere Namespace の内部だけで標準の `kubectl` コマンドや宣言的な YAML マニフェストを使います。クラスター作成、永続ボリューム要求、承認済み VM イメージ展開のために vCenter 管理者権限を付与する必要はありません。

### vSphere Kubernetes Service (VKS)、Supervisor、VM Service の違い

これら 3 つのレイヤーの関係を理解すると、管理者も受験者も要件を正確にマッピングできます。

| レイヤー / サービス | 主な役割 | 管理者 | 利用方法 | 代表的なワークロード |
|---|---|---|---|---|
| vSphere Supervisor | vSphere とモダンアプリを橋渡しするクラスター単位の Kubernetes 制御プレーン | vCenter 内のプラットフォーム管理者 | Namespace 設定と API エンドポイント | 基本ガバナンス、スケジューリング、クォータ、アドオン |
| vSphere Namespace | Supervisor クラスター内の分離・リソース境界 | プラットフォーム管理者 | `kubectl` コンテキスト / kubeconfig | チーム環境 (開発、ステージング、本番) |
| vSphere Kubernetes Service (VKS) | 準拠したワークロード Kubernetes クラスターをプロビジョニング・管理 | 宣言的 YAML を使う開発者または運用者 | 標準 Kubernetes API (`kubectl`、GitOps) | コンテナ化マイクロサービスとステートフルアプリ |
| VM Service | コンテナと並行して VM をプロビジョニング・管理する Kubernetes ネイティブ手法 | クラス/ライブラリを定義する基盤チーム。VM を要求する開発者 | Namespace 内の宣言的 YAML マニフェスト | レガシー DB、アプライアンス、VM+コンテナ混在アプリ |

### VM Service とコンテンツライブラリ

モダナイゼーションで初日からすべてのコンポーネントをコンテナへ移行することは稀です。VM Service は、vSphere Namespace 内で完全な仮想マシンを直接プロビジョニング・管理するための Kubernetes ネイティブな手法を提供します。プラットフォーム管理者は承認済み OS イメージを格納するコンテンツライブラリを整備し、vCPU とメモリのプロファイルを定義した VM クラスを用意します。開発者はフルライフサイクル操作を備えた単一の宣言的パイプラインで、コンテナ化ワークロードと基盤データベース VM の両方を展開できます。

### 永続ストレージとネットワークの前提条件

コンテナワークロードは一時的な場合も多いですが、ステートフルなデータベースやキューには永続ストレージが必要です。Supervisor では、vCenter で定義したストレージポリシーが Kubernetes の StorageClass に直接マッピングされます。開発者が PersistentVolumeClaim (PVC) を要求すると、プラットフォームはその SPBM ポリシーに準拠した仮想ディスクを動的に作成し、Namespace のストレージクォータを自動適用します。

ネットワーキングでは、制御プレーンの管理トラフィックとワークロードトラフィックを明確に分離します。管理ネットワークは Supervisor 制御プレーンノードを vCenter や DNS/NTP インフラへ接続し、ワークロードネットワークは Pod、サービス、Kubernetes クラスターノードのトラフィックを運びます。IP プール範囲、ルーティング、ロードバランシングを事前に計画しておけば、クラスター作成中の停止を防げます。

## 実務での進め方

プラットフォーム管理者は、次の手順で対象クラスターを準備し、開発チーム向けに VKS を有効化します。

1. 対象クラスターの前提条件を確認します。vSphere DRS と vSphere HA の両方が対象クラスターで有効であり、ホストが互換性のあるイメージベース ESX バージョンで稼働していることを検証します。
2. Supervisor 制御プレーンコンポーネント、一時ディスク、開発者向け PersistentVolumeClaim の基盤となるストレージポリシー (SPBM) を vCenter で作成・検証します。
3. 管理ネットワークとワークロードネットワークに十分な IP アドレスプール、DNS 名前解決、NTP 同期、および開発者端末やイメージレジストリへのルーティングがあることを確認します。
4. VKS Quickstart を使ってクラスター上で vSphere Supervisor を有効化し、事前検証と制御プレーン展開を効率化します。
5. 個別の RBAC 権限、CPU/メモリ制限、ストレージポリシークォータ、接続済みコンテンツライブラリを持つ 3 つの vSphere Namespace (`app-dev`、`app-staging`、`app-prod`) を作成します。
6. コンテナと並行して VM が必要な Namespace で VM Service アクセスを有効化し、承認済み VM クラスを割り当てます。
7. 開発チームへ kubeconfig のアクセス情報を引き渡し、vCenter に直接触れずに VKS ワークロードクラスターを宣言的にプロビジョニングできるようにします。
8. Day 2 保守の一環として、一元的な運用ダッシュボードから Namespace 消費量、ノード健全性、証明書期限を監視します。

### Namespace の依頼をプロビジョニング前に整理する

チケットには 3 つのクラスターと 1 台のデータベース VM が記載されていますが、これらを一括して可否判断するべきではありません。まず分離の対象を特定します。開発、ステージング、本番では、運用担当者、変更管理、リソース上限が異なるため、別々の Namespace が必要になる場合があります。Namespace は Supervisor 内のガバナンス境界です。それだけで 3 つのワークロードクラスターが作成されるわけではありません。VKS は Kubernetes API を通じて Namespace を利用し、利用可能なリソースと構成に従ってワークロードクラスターを作成します。

実務的な確認は、所有者の特定から始めます。各環境を管理する ID グループ、ワークロードを展開できる担当者、本番変更を承認する担当者を確認します。kubeconfig を渡す前に、それぞれの Namespace 権限を割り当てます。次に、承認済みの容量に合うコンピュート上限とストレージ上限を設定します。初期チケットでは共有 Namespace と広い権限の方が簡単に見えるかもしれませんが、開発ワークロードによる容量消費と本番サービスの消費を区別しにくくなります。Namespace を分けると、チームがリソースを要求する段階で制御内容を確認できます。

続いて、プラットフォームの前提条件を一式で調べます。対象クラスターでは DRS と HA の両方を有効にする必要があります。Supervisor コンポーネントとワークロード要求に使えるストレージポリシーが必要です。管理ネットワークとワークロードネットワークには、それぞれのトラフィック用途に応じた構成が必要です。項目が 1 つ不足していても、ほかの項目が原因だと決めつけないでください。観測した失敗を記録し、vCenter または Quickstart ワークフローで該当する前提条件を検証します。たとえば、予定したストレージポリシーで初期有効化を完了できない場合は、そのポリシーを確認します。ワークロード用 IP アドレスを増やしても、ストレージ選択の問題は解決しません。

従来のデータベースには別の設計判断が必要です。アプリケーション要件として VM のまま維持する場合、VM Service によって Namespace 内で Kubernetes ネイティブな要求とライフサイクル管理を行えます。データベースがコンテナに変わるわけではなく、承認済みイメージと VM クラスの選定も不要にはなりません。プラットフォームチームがコンテンツライブラリと VM クラスを管理します。アプリケーションチームは Namespace インターフェースから許可された VM を要求します。この方式では、実行形態の違いを保ちながら VM とコンテナを 1 つの宣言的ワークフローで扱えます。

この方法を有効にする前に、データベースイメージが承認済みコンテンツライブラリにあり、割り当てるクラスが必要なリソースに合うことを確認します。テンプレートが利用できない場合は、ライブラリの管理または同期を調べます。クラスの容量が小さすぎる場合は、リソースプロファイルを確認します。どちらも、データベースをコンテナへ移すべき根拠にはなりません。判断はチケットの運用要件に沿わせます。つまり、アプリケーションサービスに Kubernetes を採用しつつ、既存データベースは VM として維持します。

ストレージでも、要求と基盤ポリシーを区別します。PVC は Kubernetes 側の要求です。vCenter のストレージポリシーが、作成される仮想ディスクの基盤を制御し、配置可能なストレージを制限します。要求が保留のままなら、Namespace で目的のポリシーを使えるか、クォータが残っているか、ポリシーに従って配置できるかを確認します。クォータを増やしても、利用できないポリシーは有効になりません。反対に、Namespace が承認済み容量を使い切っている場合、最初にストレージポリシーを変更するのも適切ではありません。構成を変える前に、観測した状態を該当する制御項目と照合します。

ネットワークの証拠も機能ごとに分けます。Supervisor 管理接続は、制御プレーンとインフラサービス間の通信を支えます。ワークロードネットワークは、クラスターのノード、Pod、サービスのトラフィックを運びます。ワークロードクラスターが想定したアドレスを取得できない場合は、まずワークロードネットワークの範囲と空きプールを確認します。Supervisor 制御プレーンが依存先へ接続できない場合は、管理ネットワーク経路を調べます。すべてのアドレス問題を単一のネットワーク障害として扱うと、誤ったセグメントを変更し、元の症状を見失うおそれがあります。

段階を分けた引き渡しで運用境界を明確にします。プラットフォーム管理者はクラスターの前提条件を検証し、Namespace を作成して権限とクォータを割り当て、承認済みポリシー、ネットワーク、ライブラリ、VM クラスを公開します。その後、アプリケーションチームは Namespace の認証情報で VKS クラスターと許可された VM Service リソースを要求します。運用担当者は適切な制御プレーンでリソース状態と消費量を確認します。要求が Namespace の境界を超える場合は、制御を迂回するために vCenter の広範な権限を付与せず、容量またはアクセスの審査へ回します。

このモダナイゼーションチケットでは、Supervisor をクラスター単位のプラットフォームとして維持し、環境別のガバナンスに 3 つの Namespace を使い、その境界内で VKS に Kubernetes ワークロードクラスターを作成させます。イメージとクラスの承認後に限り、VM Service でデータベースを VM として維持します。この分割によって、クラスター基盤、ポリシー、容量をプラットフォーム管理下に置いたまま、チームのセルフサービス要求に応えられます。

:::warning よくある落とし穴
- vSphere DRS または vSphere HA が無効なクラスターで Supervisor を有効化しようとすること。対象クラスターでは両方を有効にする必要があります。
- 永続ボリュームのプロビジョニング時にストレージポリシーの割り当てを忘れたり、Namespace ストレージクォータを超過したりすること。
- ワークロードネットワークの IP アドレスプールを小さく見積もり、展開やアップグレードの途中で VKS クラスター作成が失敗すること。
- 開発者を専用 vSphere Namespace に限定せず、vCenter のフル管理者権限を付与してしまうこと。
- コンテンツライブラリの同期を放置し、古い Kubernetes ノードイメージや未パッチの VM テンプレートが使われ続けること。
- 予測可能な耐障害性を確保するために vCenter の SPBM ポリシーを Kubernetes StorageClass へマッピングせず、ステートフルコンテナを動かすこと。
:::

:::predict app-dev Namespace には CPU とストレージのクォータに余裕がありますが、データベースの PVC をバインドできません。Namespace にはポリシー `gold-app` が割り当てられていますが、要求されたストレージはその Namespace に割り当てられていないポリシーを使います。管理者は最初に何を確認し、変更するべきですか？
要求されたストレージポリシーを app-dev で使うことが意図的に承認されているか確認し、そのポリシーを Namespace に割り当てるか、すでに承認済みのポリシーを使うよう要求を変更します。クォータに余裕があっても、未割り当てポリシーは利用可能になりません。変更を app-dev に限定し、アプリケーションチームに再試行を依頼する前に要求がプロビジョニングされたことを確認します。チケットに示されたポリシー不一致には、クォータの引き上げも vCenter 権限の拡大も対処にならないため、実施しません。
:::

:::exam-lens 試験の焦点
- Supervisor / VKS 有効化の前提条件 (対象クラスターでの DRS と HA 両方の有効化、ストレージポリシー、管理・ワークロードネットワーク) を把握する。
- vSphere Namespace がリソース境界、権限、ストレージポリシー、クォータをどのように強制するか説明する。
- vSphere Supervisor、vSphere Kubernetes Service (VKS)、VM Service の役割を区別する。
- VM Service がコンテンツライブラリと VM クラスを基盤とした Kubernetes ネイティブな VM プロビジョニングを実現することを理解する。
- vCenter ストレージポリシーが永続コンテナストレージ向けの Kubernetes StorageClass に対応付く仕組みを把握する。
:::

## まとめ

Supervisor と vSphere Kubernetes Service (VKS) は、同一の VVF クラスター上で仮想マシンとコンテナの運用を統合します。Supervisor の有効化には、対象クラスターでの DRS と HA、適切なストレージポリシー、計画済みの管理・ワークロードネットワークが必要です。有効化後は、vSphere Namespace が明確なリソース境界、クォータ、RBAC 分離を提供するため、プラットフォーム管理者が一元的なガバナンスを保ちながら、開発チームは準拠した VKS クラスターと VM Service ワークロードを宣言的に展開できます。
