---
id: vcfadm-l-2.5c
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-2.5
title: VKSワークロードクラスタをプロビジョニング、管理する
summary: Supervisorサービス、Kubernetesイメージ、名前空間制限、宣言的クラスタリソースを使ってVKSを管理します。
scenario: A development team requests a three-node Kubernetes cluster for a release pipeline. The platform operator must choose an approved Kubernetes
  image, ensure the namespace can support the nodes, and provide a repeatable cluster definition for future updates.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/07/16/vmware-cloud-foundation-9-0-purpose-built-for-app-modernization/
  title: 'VMware Cloud Foundation 9.0: Purpose-Built for App Modernization'
  checked: 2026-12-18
  expect:
  - vks also supports csi
  - standard kubernetes yaml manifests
  - content libraries
- url: https://blogs.vmware.com/cloud-foundation/2026/12/11/simplifying-kubernetes-deployment-with-vmware-vsphere-kubernetes-service-quickstart/
  title: Simplifying Kubernetes Deployment with VMware vSphere Kubernetes Service Quickstart
  checked: 2026-12-18
  expect:
  - kubernetes release images
  - vks clusters use these images for their nodes
  - deploy a vks cluster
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
開発チームがリリースパイプライン用に3ノードのKubernetesクラスタを要求しました。プラットフォーム担当者は承認済みKubernetesイメージを選び、名前空間がノードを収容できることを確認し、将来の更新に使える再現可能なクラスタ定義を準備します。

VKSはvSphere Supervisor上に構築されたKubernetesワークロードサービスです。担当者は利用可能なKubernetesリリースイメージからワークロードクラスタをプロビジョニングし、構成済みコンピュート、ストレージ、ネットワーク境界を持つvSphere Namespaceへ割り当てます。開発者は、クラスタ作成後に標準Kubernetes APIとツールを使ってワークロードを管理します。プラットフォームでのプロビジョニングライフサイクルと、作成後のクラスタ内アプリケーション展開を区別します。
:::

## 知っておくこと

### ワークロードクラスタは独立したKubernetes環境

Supervisorは、権限のある利用者がVKSクラスタを要求できるKubernetes制御プレーンを公開します。Supervisorはクラスタの基礎となるvSphereリソースを管理します。VKSクラスタには独自のKubernetes制御プレーンとワーカーノードがあります。アプリケーションオブジェクト、デプロイメント、サービス、Kubernetes namespaceはSupervisorのインフラ制御プレーンではなく、そのワークロードクラスタに属します。

この分離によって責任範囲が明確になります。プラットフォームチームは利用可能なクラスタ構成、名前空間クォータ、ネットワーク、ストレージポリシー、Kubernetesリリースを選びます。クラスタ管理者はクラスタ内のKubernetesリソースを管理します。クラスタ内でコンテナを展開できる開発者に、Supervisor構成やvSphere基盤の変更権限があるとは限りません。

### 対応Kubernetesリリースイメージを選ぶ

VKSノードイメージはKubernetes Content Libraryから提供されます。サブスクライブライブラリがKubernetesリリースのイメージを同期し、クラスタ作成ワークフローで制御プレーンとワーカーノードに利用できます。要求を出す前にイメージの有無と環境内での承認状況を確認します。ライブラリの購読と同期状態によって選択できるバージョンが決まります。

イメージタグだけで完全な互換性検証をしたと思わないでください。製品リリースガイダンスに従い、VKSリリース、Supervisorリリース、必要なコンポーネントを確認します。変更記録には選択したKubernetesリリースとイメージを残します。予定バージョンが利用できない場合、未審査イメージへ置き換えるのではなく、ライブラリ同期または承認の問題を解決します。

### クラスタと容量境界を定義する

クラスタ要求は目標Kubernetesバージョンとクラスタ形状を定義します。対応ワークフローによって、制御プレーンとワーカーノードのサイズ、レプリカ数、ネットワーク選択、ストレージ統合が含まれます。要求をvSphere Namespaceのクォータ内に収めます。ローリング更新やノード交換の余裕を含めます。作成時にクォータを使い切るクラスタは、安全なノード交換に必要な容量が不足する場合があります。

宣言的クラスタAPIを使うと、要求をコードとして保存、レビューし、再適用できます。望ましい仕様で目標状態を表し、SupervisorとVKSコントローラーがその状態に合わせてvSphereリソースを調整します。適用前に名前空間、Kubernetesリリース、ノード数、リソースサイズを含めてマニフェストをレビューします。クラスタ変更はVMとネットワークリソースを作成または変更するため、インフラ変更と同じレビュー手順を適用します。

| ライフサイクル入力 | 担当者の確認 | 重要な理由 |
|---|---|---|
| 名前空間 | 利用者権限、クォータ、ストレージポリシー | クラスタ所有者とリソース境界を決める |
| Kubernetesリリース | イメージの有無とリリース対応状況 | ノードソフトウェアと更新経路を決める |
| クラスタ形状 | 制御プレーン/ワーカーのサイズ、レプリカ数 | 容量と可用性を決める |
| ネットワーク | Supervisor設計とワークロード接続 | API、ノード、アプリケーション通信経路を提供 |
| ストレージ | 名前空間ポリシーと永続ボリューム対応 | ステートフルアプリケーションの要求を可能にする |
| マニフェストレビュー | 対象名前空間と要求値 | 変更を監査可能、再現可能にする |

### インフラとKubernetesのライフサイクルを合わせる

VKSクラスタが正常になり、認可された担当者がKubernetes APIへ接続できた時点で作成完了とします。プラットフォーム側とKubernetes側の両方を検証します。vSphere管理者はSupervisorとVMリソースを確認し、Kubernetes担当者はノード準備状態、システムPod、API応答を確認します。制御プレーンVMが起動しているだけではクラスタ準備完了の証明になりません。

アップグレードでは、利用可能な対象リリースと、サポートされる更新規則上そのバージョンへ直接移行できるか確認します。クォータとクラスタ容量が一時リソースや交換リソースを許容することを確認します。開始前にワークロード停止の見込み、アプリケーション準備状態、永続ストレージをレビューします。変更中は制御プレーンとワーカーノードを監視します。更新後にクラスタバージョン、ノード準備状態、システムコンポーネント、代表的なアプリケーションを確認します。

引用した運用記事では、VCF 9.1のKubernetesライフサイクル管理を基盤アップデートから分離できると説明しています。この動作とワークフローはリリース固有です。すべてのVCF/VKSリリースで同一の更新画面やバージョン飛ばし規則が使えると推測しないでください。インストール済みバージョンの互換性と更新ガイダンスに従います。

### 必要なワークロードにKubernetes統合を利用する

VKSはKubernetesエコシステムとContainer Network Interface（CNI）、Container Storage Interface（CSI）などの統合をサポートします。CNIは対応クラスタ設計のPodネットワークを処理します。CSIはKubernetes永続ボリューム要求をストレージへ接続します。Supervisorのプラットフォームネットワークとストレージポリシーも重要ですが、アプリケーション側プラグインには独自のコンポーネントとライフサイクル依存関係が加わる場合があります。

アドオンやプラグインを有効にする前に、KubernetesリリースとVKS環境との互換性を確認します。運用者とアプリケーションチームのどちらが所有するか決めます。インストール、更新、削除方法を記録します。承認設計なしに同じネットワーク機能やストレージ機能を提供する複数のコンポーネントを導入しないでください。

## 実務での手順

リリースパイプラインは、ワーカーノード3台、承認済みKubernetesリリース、テストデータベース用の永続ストレージを持つVKSクラスタを必要としています。

1. 開発用vSphere Namespaceを選択し、担当者にクラスタ作成権限があることを確認します。
2. 制御プレーン、ワーカー3台、更新や交換用の余力を含め、CPU、メモリ、ストレージのクォータを確認します。
3. サブスクライブContent Libraryに承認済みKubernetesリリースイメージが同期されていることを確認します。
4. クラスタ要求またはマニフェストの対象名前空間、リリース、ノード形状、ネットワーク、ストレージ前提をレビューします。
5. 対応Supervisorワークフローから要求を送信し、VKS APIが利用可能になるまでプロビジョニングを監視します。
6. Kubernetesツールでノード準備状態とシステムワークロードを確認します。vSphere ClientでVKSノードと実体となるVMリソースを照合します。
7. 承認済みStorageClassでテストPersistentVolumeClaimを作成します。ClaimがBindされ、テストワークロードがボリュームをマウントできることを確認します。
8. マニフェストを保存し、リリース、名前空間、クラスタ状態、ノード状態、ストレージ検証を変更記録に残します。

更新時はまず対象リリースイメージとサポートされる移行経路を確認します。目標バージョンを編集する前にクォータと空き容量を確認します。レビュー済み変更を適用し、ノード交換またはローリング動作を監視してからアプリケーション健全性を検証します。ノードがReadyにならない場合は更新を止め、続行前にノード状態、VM健全性、ネットワーク経路、ストレージ接続を調査します。

:::predict SupervisorはRunningと報告していますが、VKSワークロードの永続ボリュームがPendingです。次に調べるべき診断境界はどこですか？
Kubernetes側でClaimとStorageClassまたはポリシーを確認し、SupervisorとvSphereのストレージ証拠に照合します。SupervisorがRunningであることは制御プレーンの状態を示すだけです。VKSクラスタ、名前空間のストレージ対応付け、基盤容量、アプリケーションが正常である証拠にはなりません。
:::

:::warning よくある誤り
- Supervisor制御プレーンリソースとVKSクラスタ自身の制御プレーン/ワーカーノードを混同する。
- ノードイメージが未同期または未承認のKubernetesリリースを要求する。
- 作成時に名前空間クォータを使い切り、ノード交換や更新の余裕を残さない。
- ノードVMが起動しただけでKubernetesがReadyと報告したと思う。
- リリース互換性、アプリケーション影響、永続ボリューム動作を確認せず更新する。
- バージョン互換性と所有者を確認せずCNI/CSIコンポーネントを導入する。
- 宣言的な望ましい状態を保存せず、クラスタを手作業で変更する。
:::

:::exam-lens 試験で確認する点
- Supervisorが対応リリースイメージからVKSワークロードクラスタを作成する仕組みを説明する。
- 名前空間、クォータ、クラスタ形状、ネットワーク、ストレージの入力を特定する。
- vSphereとKubernetes両方のビューでVKSクラスタ正常性を検証する。
- リリース互換性、クォータ余力、ワークロード確認に基づいて更新を計画する。
:::

## まとめ

- VKSワークロードクラスタはSupervisor制御プレーンとは別のKubernetes制御プレーンを持ちます。
- Content Libraryの状態が利用可能なノードイメージを決めます。
- 名前空間クォータとクラスタ形状がリソース消費とライフサイクル余力を決めます。
- 作成または更新後にAPI、ノード準備状態、システムワークロード、ストレージを確認します。
- アドオンと更新手順をリリース固有のものとして扱い、望ましいクラスタ状態を保存します。
