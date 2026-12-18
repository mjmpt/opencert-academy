---
id: vvfadm-l-2.5
exam: vmware-vvf-admin
lang: ja
title: "Supervisor と vSphere Kubernetes Service (VKS) を理解する"
summary: "Supervisor、vSphere Namespace、ストレージポリシー、VKS を使って VVF クラスター上で Kubernetes クラスターとモダン VM を実行する仕組みを学びます。"
scenario: "ソフトウェア開発チームが、別のベアメタルコンテナクラスターを保守せずに既存 vSphere 基盤上でセルフサービス型 Kubernetes クラスターを利用したいと依頼しています。プラットフォーム管理者は Supervisor、vSphere Namespace、VKS Quickstart の前提条件、VM Service 連携を説明する必要があります。"
---

## シナリオ

社内のソフトウェアチームが、顧客向け Web アプリケーションをモノリシックな仮想マシンから Kubernetes 上のマイクロサービスへモダナイズしています。設計チケットを通じて、開発、ステージング、本番の 3 つの Kubernetes クラスターが依頼されました。また、従来のデータベースを仮想マシンとしてコンテナと同じライフサイクル手順の中に共存させたいという要望もあります。

管理されていない別の Linux サーバーを用意して手動で Kubernetes インストーラーを実行する代わりに、プラットフォームチームは既存の VVF クラスター上で直接 Supervisor と vSphere Kubernetes Service (VKS) を有効化できます。これにより、運用チームは vCenter 上でコンピュートクォータ、ストレージポリシー、ネットワーク境界を強制しつつ、開発者は Kubernetes ネイティブな API を利用できます。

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

## よくある落とし穴

- vSphere DRS または vSphere HA が無効なクラスターで Supervisor を有効化しようとすること。対象クラスターでは両方を有効にする必要があります。
- 永続ボリュームのプロビジョニング時にストレージポリシーの割り当てを忘れたり、Namespace ストレージクォータを超過したりすること。
- ワークロードネットワークの IP アドレスプールを小さく見積もり、展開やアップグレードの途中で VKS クラスター作成が失敗すること。
- 開発者を専用 vSphere Namespace に限定せず、vCenter のフル管理者権限を付与してしまうこと。
- コンテンツライブラリの同期を放置し、古い Kubernetes ノードイメージや未パッチの VM テンプレートが使われ続けること。
- 予測可能な耐障害性を確保するために vCenter の SPBM ポリシーを Kubernetes StorageClass へマッピングせず、ステートフルコンテナを動かすこと。

## 試験の焦点

- Supervisor / VKS 有効化の前提条件 (対象クラスターでの DRS と HA 両方の有効化、ストレージポリシー、管理・ワークロードネットワーク) を把握する。
- vSphere Namespace がリソース境界、権限、ストレージポリシー、クォータをどのように強制するか説明する。
- vSphere Supervisor、vSphere Kubernetes Service (VKS)、VM Service の役割を区別する。
- VM Service がコンテンツライブラリと VM クラスを基盤とした Kubernetes ネイティブな VM プロビジョニングを実現することを理解する。
- vCenter ストレージポリシーが永続コンテナストレージ向けの Kubernetes StorageClass に対応付く仕組みを把握する。

## まとめ

Supervisor と vSphere Kubernetes Service (VKS) は、同一の VVF クラスター上で仮想マシンとコンテナの運用を統合します。Supervisor の有効化には、対象クラスターでの DRS と HA、適切なストレージポリシー、計画済みの管理・ワークロードネットワークが必要です。有効化後は、vSphere Namespace が明確なリソース境界、クォータ、RBAC 分離を提供するため、プラットフォーム管理者が一元的なガバナンスを保ちながら、開発チームは準拠した VKS クラスターと VM Service ワークロードを宣言的に展開できます。
