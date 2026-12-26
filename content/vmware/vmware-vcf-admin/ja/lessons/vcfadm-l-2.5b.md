---
id: vcfadm-l-2.5b
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-2.5
title: vSphere Supervisorを準備して有効化する
summary: Supervisorを構成する前にコンピュート、ネットワーク、ストレージ、コンテンツの前提条件を確認します。
scenario: A change window is booked to enable Supervisor on a workload cluster. The operator has a storage policy and IP spreadsheet but has not
  checked cluster services, load balancing, or the Content Library. A failed activation would consume the window and delay a VKS pilot.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2026/08/13/operationalizing-vmware-cloud-foundation-control-plane-for-kubernetes-workloads/
  title: Operationalizing VMware Cloud Foundation Control Plane for Kubernetes Workloads
  checked: 2026-12-18
  expect:
  - vSphere ha and drs enabled
  - supported load balancer
  - subscribed content library
- url: https://blogs.vmware.com/cloud-foundation/2026/12/11/simplifying-kubernetes-deployment-with-vmware-vsphere-kubernetes-service-quickstart/
  title: Simplifying Kubernetes Deployment with VMware vSphere Kubernetes Service Quickstart
  checked: 2026-12-18
  expect:
  - both must be enabled on the target cluster
  - a storage policy
  - management and workload networks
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
ワークロードクラスタでSupervisorを有効化する変更時間帯が予約されています。担当者はストレージポリシーとIP一覧を用意しましたが、クラスタサービス、ロードバランサー、Content Libraryを確認していません。有効化に失敗すれば作業時間を消費し、VKSパイロットが遅れます。

Supervisorの有効化には複数のインフラ依存項目があります。ワークフローを開始する前にコンピュート、ストレージポリシー、ネットワーク設計、ロードバランサー、Kubernetesイメージを検証します。ウィザードの詳細と対応設計はVCFリリースおよび選択したネットワークスタックによって異なります。VCF 9.1.2で導入されたQuickstartは、高度なSupervisorワークフローより対象を絞っています。各リリースでウィザードの表示や手順は変わりますが、基礎となる設計入力を確認します。
:::

## 知っておくこと

### コンピュートの前提条件

SupervisorをホストするvSphereクラスタを選び、vSphere HAとDRSが有効であることを確認します。引用したVKS QuickstartではDRSをFully Automatedモードにする必要があります。これらのサービスはSupervisorとワークロードVMの配置、復旧を支援します。クラスタの互換性、CPUとメモリの余力、ホスト接続性、メンテナンス状態を確認します。余力不足のクラスタでは、初期構成チェックに合格しても、後の制御プレーン配置やワークロード作成で失敗することがあります。

選択したホストが一貫したネットワーク構成を持ち、必要な管理エンドポイントへ到達できることを確認します。複数ゾーン設計ではゾーン対応と容量配分を検証します。Supervisor有効化はクラスタレベルのプラットフォーム変更であるため、変更記録に対象クラスタと範囲を明記します。今日の空きリソースだけを理由にクラスタを選ばず、本番またはパイロットの境界に適するか確認します。

### ストレージポリシーと容量

Supervisor制御プレーンディスク用に対応ストレージポリシーを選択します。ポリシーは対象クラスタで利用でき、制御プレーンと予想ワークロードに十分な容量を持つ必要があります。VKSワークロードストレージは、vSphere Namespaceへ公開するストレージポリシーにも依存します。有効化前にデータストアの健全性、ポリシー準拠、容量、障害ドメイン設計を検証します。

ストレージ要件はポリシーを選ぶだけでは満たせません。ポリシーが存在しても対象クラスタで利用できない場合、データストアで非準拠の場合、配置条件が厳しすぎる場合があります。実際の準拠状態と空き容量を確認します。Kubernetes永続ボリュームを使う場合は、StorageClassと名前空間ポリシーで要求をプロビジョニングできるか確認します。通常の増加とライフサイクル操作のための余裕を残します。

### ネットワークとロードバランサーの前提条件

対応するSupervisorネットワークスタックを選択します。VCF Networking with VPCとvSphere Distributed Switch経路では構成入力や機能が異なります。管理ネットワークとワークロードネットワークには、定義済みのポートグループまたはVPC構成要素、IP範囲、マスク、ゲートウェイが必要です。必要な場合に一意でルーティング可能なアドレスであることを確認します。選択した設計に従い、制御プレーンとサービスエンドポイント用のアドレスを予約します。

VCF 9.1.2 VKS QuickstartはvSphere Distributed SwitchネットワークとFoundation Load Balancer（FLB）に対応します。NSXベースのネットワークでは、記事は高度なSupervisorデプロイワークフローを案内しています。Quickstartの制約をすべてのリリースやワークフローへ適用しないでください。実際のVCFバージョンに対応するウィザードとロードバランサー統合を確認します。

APIとワークロードの入口に必要なロードバランシングも設計します。対応ロードバランサー、アドレスプール、ネットワーク到達性、サービスモードを確認します。VPC集中型接続ではサービスモードの対応表が重要です。引用したVCF 9ネットワークガイダンスでは、vCenter Supervisorに集中型アクティブ/スタンバイが必要です。上流経路とファイアウォールが制御プレーン通信を許可することも検証します。

### Content LibraryとKubernetesイメージ

VKSクラスタはノードイメージの取得にContent Libraryを必要とします。VKS Quickstartの記事では、UbuntuやPhoton OSなどのリリースイメージを同期したサブスクライブライブラリを示しています。選択したライブラリへ到達でき、意図したデポまたはソースを購読し、予定するリリースのイメージが同期されていることを確認します。テンプレートを利用できないContent Libraryオブジェクトだけではクラスタ作成の依存を満たしません。

利用者がクラスタを要求する前にKubernetesバージョンとイメージのライフサイクルを計画します。利用可能なリリース、ライブラリ同期方法、バージョン変更の承認者を確認します。インターネット接続がない環境では、リポジトリやイメージ配布設計に追加準備が必要です。変更時間帯の前に製品リリースに対応したエアギャップ手順を確認します。

| 依存項目 | 有効化前の確認 | ワークロード利用前の証拠 |
|---|---|---|
| コンピュート | HA/DRS状態、対応ホスト、容量、メンテナンス状態 | クラスタ健全性と配置可能リソース |
| ストレージ | ポリシー利用可否、準拠、空き容量 | Supervisorポリシー選択済み、名前空間ポリシー利用可能 |
| ネットワーク | 管理/ワークロード経路、アドレス範囲、ゲートウェイ、経路 | 重複なし、エンドポイント到達可能、スタック対応済み |
| ロードバランシング | 対応統合、サービスモード、アドレスプール | APIエンドポイントアドレスとバックエンド経路が構成済み |
| Content Library | 購読状態とイメージ同期状態 | 選択したKubernetesリリースのノードイメージを確認 |

## 実務での手順

VKSパイロットでは、4ホストのワークロードクラスタでSupervisorを有効化し、vSANポリシー、静的制御プレーンIP、VDSワークロードネットワークを使用します。

1. vSphere HAとDRSが有効で、文書化されたQuickstart経路ではDRSがFully Automatedモードであることを確認します。
2. クラスタの健全性、ホスト接続性、CPUとメモリの余力、予定メンテナンスを確認します。
3. vSANポリシーがクラスタで利用でき、準拠しており、制御プレーンディスクとパイロット用に十分な容量があることを確認します。
4. 管理ネットワークとワークロードネットワーク、静的アドレス範囲、サブネットマスク、ゲートウェイ、必要なDNSを記録します。既存ネットワークやプールとの重複を確認します。
5. 選択したワークフローとリリースが予定するネットワークスタックとロードバランサーに対応するか確認します。VCF 9.1.2 QuickstartではVDSとFLBを使います。文書化されたNSX構成では高度なワークフローを選びます。
6. サブスクライブContent Libraryを検証し、予定するKubernetesリリースのノードイメージがあることを確認します。
7. 有効化を開始し、各構成状態を監視します。Supervisorの状態がRunningになったらAPIサーバーアドレスを記録します。
8. ワークロードクラスタを作成する前に、ライブラリイメージ、名前空間ポリシー、ネットワーク経路、ロードバランサープールが利用可能であることを確認します。

有効化がConfiguringのままの場合は、再試行前にSupervisor概要の失敗条件を確認します。コンピュートゾーンまたはクラスタ健全性、ストレージポリシー、ネットワーク/IP構成、ロードバランサー到達性、ライブラリ/イメージのどの依存関係か分類します。該当する問題を修正し、検証をやり直します。無関係な設定を変更すると、失敗した前提条件が分かりにくくなります。

:::predict 開発者が同じプロジェクト名前空間で新しいVKSクラスタとVMを要求しています。ワークロード種別ごとに別々のプラットフォームガバナンスが必要ですか？
必ずしも必要ではありません。同じvSphere Namespaceで両方のサービスを提供できますが、VMとKubernetesクラスタそれぞれに必要なサービス、権限、ストレージ、ネットワーク、容量を確認します。VMの作成成功だけでは、VKSクラスタの作成経路が利用可能だとは判断できません。
:::

:::warning よくある誤り
- HA、DRS、クラスタ容量、ホスト接続性を確認せず有効化を開始する。
- 対象クラスタの準拠状況と容量を確認せずストレージポリシーを選ぶ。
- ホスト、管理、ワークロード、サービスネットワークと重複するIP範囲を使う。
- すべてのSupervisorワークフローが同一のネットワークスタックとロードバランサーに対応すると思う。
- VCF 9.1.2 QuickstartがVDSとFLBに対応するにもかかわらず、NSXネットワーク設計に使う。
- Content Libraryが作成済みというだけでノードイメージも同期済みだと思う。
- SupervisorがRunningとなりAPIエンドポイントが利用可能になる前に有効化完了と判断する。
:::

:::exam-lens 試験で確認する点
- コンピュート、ネットワーク、ストレージ、ロードバランサー、Content Libraryの前提条件を特定する。
- 有効化前に管理およびワークロード用のアドレス情報を準備する。
- 製品リリースと選択ネットワークスタックに合う有効化ワークフローを選ぶ。
- 有効化後にSupervisorの健全性とAPI到達性を確認する。
:::

## まとめ

- Supervisor有効化には正常なクラスタ、HA/DRS、使用可能なストレージポリシー、ネットワーク、ロードバランシング、Kubernetesイメージが必要です。
- VCFリリースとウィザードによって対応ネットワークとロードバランサーが異なります。
- VCF 9.1.2 QuickstartはVDSとFLBを使い、NSXネットワークには高度なワークフローを使います。
- VKSワークロードを作成する前にSupervisorがRunningとなりAPIを公開することを確認します。
