---
id: vcfadm-l-2.5a
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-2.5
title: vSphere Supervisorとサービス境界を説明する
summary: vSphereサービス、名前空間、VKSのKubernetes制御プレーンとしてSupervisorを説明します。
scenario: A platform team is asked to let developers create Kubernetes clusters and VMs without granting vCenter administrator access. The infrastructure
  lead wants shared governance, resource limits, and a consistent view of both workload types.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/07/16/vmware-cloud-foundation-9-0-purpose-built-for-app-modernization/
  title: 'VMware Cloud Foundation 9.0: Purpose-Built for App Modernization'
  checked: 2026-12-18
  expect:
  - the vsphere supervisor, an embedded runtime
  - virtualmachine resource
  - same namespace and management fabric
- url: https://blogs.vmware.com/cloud-foundation/2026/08/13/operationalizing-vmware-cloud-foundation-control-plane-for-kubernetes-workloads/
  title: Operationalizing VMware Cloud Foundation Control Plane for Kubernetes Workloads
  checked: 2026-12-18
  expect:
  - control plan, referred to as the vsphere supervisor
  - vsphere namespaces
  - resource boundaries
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
プラットフォームチームは、開発者にvCenter管理者権限を与えずにKubernetesクラスタとVMを作成させたいと考えています。インフラ責任者は両方のワークロードに一貫した運用ビューを使い、リソース制限と共有ガバナンスを適用したいと考えています。

vSphere SupervisorはvSphereと統合されたKubernetes制御プレーンを提供します。既存のvSphere基盤と並行してプラットフォームサービスとKubernetes APIを利用できます。管理者がリソースとアクセスの境界を定義し、開発者はその範囲内でKubernetesツールと宣言的リソースを使ってサービスを利用します。VKSはこのプラットフォーム上にKubernetesワークロードクラスタを提供します。VM ServiceはKubernetesネイティブなVMライフサイクル管理を行います。そのためSupervisorはコンテナと従来型VMアプリケーションの両方を実行するチームに利用できます。
:::

## 知っておくこと

### Supervisorはサービス制御プレーン

vSphere Supervisorは、仮想マシンとコンテナ管理サービスを公開する組み込みランタイムです。ワークロードクラスタの別名ではありません。Supervisor制御プレーンがプラットフォームリソースを管理し、権限を持つ利用者向けにサービスAPIを提供します。VKSクラスタは、このプラットフォームを通してプロビジョニングされる別のKubernetesワークロードクラスタです。障害調査では、Supervisorの状態、VKS制御プレーン、アプリケーションPodを別の層として扱います。

このサービスモデルはvCenterとESXに統合されています。インフラ管理者は引き続きホスト、クラスタ、容量、プラットフォームの正常性を管理します。開発者はKubernetes互換APIエンドポイントを使い、割り当てられたサービスを利用します。これにより定型的なプロビジョニング依頼を減らしつつ、vSphere管理層でインフラガバナンスを維持できます。

### vSphere Namespaceはテナント境界

vSphere Namespaceは、一連の利用者とワークロードに対してアクセスとリソース消費を限定します。管理者が名前空間を作成し、権限を割り当て、CPU、メモリ、ストレージなどの上限を定義します。ストレージポリシーと容量上限は利用者がプロビジョニングできる範囲を制約します。ロールはどの利用者がリソースを表示または作成できるかを決めます。セルフサービスのプラットフォーム境界となるため、アプリケーションチームなど明確な責任者グループに対応させます。

vSphere NamespaceとVKSクラスタ内のKubernetes namespaceは別物です。vSphere NamespaceはSupervisorサービスのインフラ側の境界です。Kubernetesワークロードクラスタ内のnamespaceは、そのクラスタ内のAPIオブジェクトを整理します。vSphere管理者はSupervisor境界のアクセスを委任し、クラスタ管理者はKubernetes側のnamespaceとRoleBindingを管理できます。プラットフォームとアプリケーションの責任者が異なる場合は両方の境界を記録します。

| 構成要素 | 主な目的 | 主な管理者 |
|---|---|---|
| vSphere Namespace | Supervisor利用者のリソース、権限、サービス境界 | vSphereまたはプラットフォーム管理者 |
| VKSクラスタ | アプリケーション用Kubernetes制御プレーンとワーカーノード | Kubernetesクラスタ管理者 |
| Kubernetes namespace | 1つのKubernetesクラスタ内のオブジェクトを整理 | Kubernetesアプリケーションまたはクラスタ管理者 |
| Supervisor | VM、VKSなどのサービスを公開するプラットフォーム制御プレーン | vSphereプラットフォーム管理者 |

### Supervisorは複数のワークロードサービスを提供する

VKSはKubernetesクラスタを展開、管理するKubernetesランタイムです。VM Serviceは`VirtualMachine`リソースを使い、Kubernetesネイティブな方法でVMを定義、管理します。マニフェストにはCPU、メモリ、ディスク、ゲストカスタマイズ、ストレージを記述できます。テンプレートはContent Libraryに整理できます。制御プレーンはvSphere、ネットワーク、ストレージと連携してVMライフサイクルを管理します。

このサービスによって混在ワークロードを共通の制御プレーンで扱えます。従来型のミドルウェアVMをVMのまま維持し、新しいアプリケーション要素をKubernetesクラスタで実行できます。サービスインターフェイスはVMをコンテナに変換しません。クラウドネイティブワークロードと並行してVMを宣言的に要求、管理できる仕組みです。

必要に応じてコンテナレジストリ、バックアップ、DNS、証明書ストア、継続的デリバリーなどのSupervisorサービスも有効化できます。追加サービスはそれぞれ独立した機能として管理します。共有環境で有効化する前に、前提条件、名前空間アクセス、リソース消費、ライフサイクル責任者を確認します。

### ロール境界とクォータを意図的に適用する

インフラ管理者はvSphere環境全体を管理します。開発者のアクセスは割り当てられた名前空間と権限に限定します。1つの名前空間でVKSクラスタを作成できる利用者が、vCenter全体の権限や他チームのストレージポリシーへ自動的にアクセスできるわけではありません。vSphere NamespaceとKubernetes RBACの両方で最小権限を使います。

クォータは容量計画を適用可能な境界へ変えます。上限を設定する前に、制御プレーンとワーカーノードの消費量、永続ストレージ、アップグレード用の余裕を見積もります。上限が低すぎると、クラスタ更新やノード交換ができないことがあります。上限が高すぎると、1チームが他ワークロード用の容量を消費できます。実際の使用量と成長予測を確認してクォータを見直します。

## 実務での手順

インフラ責任者は、開発チームに1つのVKSクラスタと複数のVMを作成させたいと考えています。チームは本番名前空間を変更できません。

1. 開発用vSphere Namespaceを作成し、VKSとVM Serviceの利用に必要な最小ロールを開発グループへ割り当てます。
2. 承認済みストレージポリシーを選択し、予定するクラスタとVMに基づいてCPU、メモリ、ストレージのクォータを設定します。
3. 必要なContent Libraryとプラットフォームサービスをその名前空間で利用可能にします。
4. 設計するSupervisorに必要なネットワークとロードバランサーの前提条件を構成します。
5. 開発者にSupervisor Kubernetesエンドポイントを使用させ、適切なAPIリソースでVKSクラスタとVMを要求させます。
6. 開発者が開発名前空間のリソースを表示、管理できる一方、本番リソースや全体設定を変更できないことを確認します。
7. 各管理インターフェイスで使用クォータ、VMオブジェクト、VKS正常性、サービス正常性を確認します。

VKSクラスタ作成がリソースエラーで失敗した場合、ユーザーロールを変える前に名前空間上限とクラスタ容量を調べます。VKSクラスタが正常でもアプリケーションnamespaceが見つからない場合は、ワークロードクラスタのKubernetes構成を調査します。リソースを所有する層に基づいて障害を分類します。

:::predict 開発者はリソース制限付きでVMとKubernetesクラスタを作成する必要がありますが、vCenter管理者権限は付与できません。どのプラットフォーム境界が適切ですか？
vSphere Supervisorとその名前空間ガバナンス境界を使い、開発者グループに必要なリソース権限とサービス権限を割り当てます。SupervisorはvSphereサービスと統合されたKubernetes制御プレーンを提供します。広範なvCenter管理権限は要件を超え、求められている限定的なガバナンスも実現しません。
:::

```oca-lab
{
  "id": "vcfadm-25a-namespace-governance-branch",
  "title": "Supervisorで開発者アクセスの範囲を定める",
  "prompt": "KubernetesとVMのセルフサービス要求に対し、統制されたプラットフォーム境界を選択します。",
  "start": "access-request",
  "nodes": {
    "access-request": {
      "prompt": "開発者はリソース上限付きでKubernetesクラスタとVMを必要としていますが、vCenter管理者権限は与えられません。プラットフォームチームはどの境界を定義すべきですか？",
      "choices": [
        {
          "label": "両方のリソースを利用できるよう、開発者をvCenter Administratorsグループに追加する。",
          "verdict": "avoid",
          "outcome": "権限の範囲が要求を超えている",
          "explain": "管理者グループへの追加は意図したリソース境界を迂回し、プロジェクトのクォータやサービスアクセスも記録しません。チケットではvCenter管理者権限を避けるよう明記されています。"
        },
        {
          "label": "適切なSupervisor名前空間のガバナンスを設定し、開発者グループに範囲を限定した権限、クォータ、サービスを割り当てる。",
          "verdict": "best",
          "outcome": "要求に合う範囲限定のサービス境界になる",
          "explain": "SupervisorはKubernetes制御プレーンを通じて統合vSphereサービスを提供します。名前空間の権限とリソース上限を使えば、プラットフォーム全体の管理権限を与えずに、要求されたセルフサービス範囲を設定できます。",
          "next": "verify-scope"
        }
      ]
    },
    "verify-scope": {
      "prompt": "名前空間を作成し、開発者がVMを要求できるようになりました。同じプロジェクトでクラスタ作成を有効にする前に、運用担当者は何を確認すべきですか？",
      "choices": [
        {
          "label": "VM作成に成功したので、追加のサービス確認なしでKubernetesクラスタも作成できると判断する。",
          "verdict": "avoid",
          "outcome": "一方のリソース成功だけでは、もう一方の経路を検証できない",
          "explain": "VM要求の成功だけでは、VKSクラスタに必要なKubernetes制御プレーン、ストレージ、ネットワークサービスが名前空間で利用可能だとは確認できません。"
        },
        {
          "label": "VM要求とKubernetes要求の両方について、名前空間に割り当てたサービス、リソース上限、権限、必要なストレージとネットワークポリシーを確認する。",
          "verdict": "best",
          "outcome": "両方のリソース経路が統制され、利用可能になる",
          "explain": "同じ名前空間から両種類のリソースを提供できますが、それぞれに設定済みサービスと容量が必要です。この確認で、チケットが求めた境界を検証できます。"
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning よくある誤り
- VKSワークロードクラスタを「Supervisor」と呼ぶ。Supervisorはサービスを提供するプラットフォーム制御プレーンです。
- vSphere Namespaceとワークロードクラスタ内のKubernetes namespaceを混同する。
- Supervisorサービス権限を設定する代わりに、広範なvCenterロールを付与する。
- 制御プレーン、ワーカー、ストレージ、アップグレード用の余裕を考慮せずクォータを決める。
- VM ServiceがVMをKubernetes Podへ変えると思う。VMはKubernetesネイティブリソースで管理されるVMです。
- 所有者とリソース要件を確認せず追加のSupervisorサービスを有効化する。
:::

:::exam-lens 試験で確認する点
- vSphere統合Kubernetesプラットフォーム制御プレーンとしてのSupervisorの役割を説明する。
- Supervisor、vSphere Namespace、VKSクラスタ、Kubernetes namespaceを区別する。
- 権限、クォータ、ストレージポリシー、サービスを名前空間境界へ対応付ける。
- KubernetesネイティブVM管理とコンテナ管理を区別する。
:::

## まとめ

- SupervisorはvSphereと統合されたKubernetes互換制御プレーンを通じてプラットフォームサービスを公開します。
- vSphere Namespaceはサービス利用者のリソース、アクセス、ポリシー境界です。
- VKSクラスタとKubernetes namespaceは別の層です。
- VM ServiceはVMをコンテナへ変えず、宣言的なKubernetesリソースで管理します。
- 通常運用とライフサイクル変更を考慮した最小権限とクォータを適用します。
