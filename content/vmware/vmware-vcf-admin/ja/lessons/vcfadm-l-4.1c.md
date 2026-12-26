---
id: vcfadm-l-4.1c
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.1
title: VCFインスタンスとManagement Domainを構築する
summary: アプライアンスモデルを選び、Management Domainのデプロイ順序を検証します。
scenario: An organization approved a new VCF instance for a production site. The architect must choose the appliance model and make sure management
  services have the compute and network capacity they need before the first workload domain is added.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/07/03/vcf-9-0-deployment-pathways/
  title: Deployment Pathways for VMware Cloud Foundation 9
  checked: 2026-12-18
  expect:
  - a high availability model is recommended for production environments
  - sddc manager 9 is installed or upgraded
  - management domain
- url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
  title: Planning a Successful VMware Cloud Foundation 9.0 Deployment
  checked: 2026-12-18
  expect:
  - each workload domain is built with its own vcenter server
  - a vcf fleet can comprise of multiple vcf instances
  - a high availability model is recommended for production environments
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
組織は本番サイトに新しいVCFインスタンスを導入することを承認しました。アーキテクトはアプライアンスモデルを選び、最初のWorkload Domainを追加する前に管理サービス用のコンピュートとネットワーク容量を確保します。

VCFインスタンスはManagement Domainを含み、1つ以上のVI Workload Domainを持つことができます。Management Domainは環境を構築、管理するコンポーネントをホストします。Workload Domainはアプリケーション用の仮想インフラ容量を分離します。Management Domainはそれに依存する環境のライフサイクルと運用を支えるため、デプロイ前に両方の層を計画します。
:::

## 知っておくこと

### Management Domainの役割

Management Domainには、VCF管理のコアコンポーネントと、それを支えるvSphere基盤があります。デプロイモデルに従い、vCenter、NSX、SDDC Manager、VCF Operationsなどの管理サービスを含むVCFインスタンスの制御プレーンになります。モデルやリリースによって実際に配備されるアプライアンスは異なります。ホストするサービス、可用性要件、将来のFleet拡大に合わせて適切なサイズを計画します。

各Workload Domainは管理用の独自vCenter Serverを持ちます。独自クラスタと関連するネットワーク、ストレージ設計を使います。この分離によってワークロード容量、所有者、ライフサイクル作業の境界が明確になります。Workload DomainをManagement Domain配下の単なるフォルダーやリソースプールとみなさないでください。

### 可用性に合わせたアプライアンスモデルを選ぶ

Deployment Pathwaysの記事は、アプライアンス数の異なるSimple ModelとHigh Availability Modelを示しています。Simple Modelはアプライアンス数が少なく、可用性が限定されてもよい評価環境、非本番環境、小規模環境に適する場合があります。同記事は本番環境にHigh Availability Modelを推奨します。コンポーネントまたはハードウェア障害への保護を高めるためにアプライアンスを追加します。

製品記事に記載されたアプライアンス数はリリース固有です。インストールするバージョンに対応した最新の部品表、サイズガイド、設計要件を確認します。モデルをワークロードの重要度、復旧目標、インフラ容量、運用要員と比較します。小さいフットプリント自体は本番の可用性計画にはなりません。大きいフットプリントでも、十分なホスト、ストレージ、ネットワーク、バックアップ容量が必要です。

| 計画要素 | Simple Modelの検討 | High Availability Modelの検討 |
|---|---|---|
| アプライアンス規模 | 管理アプライアンスと初期リソース消費が少ない | 追加アプライアンス分の容量を確保する |
| 可用性 | 選択トポロジーの障害保護を確認 | 選択した管理サービスの可用性を高める設計 |
| サイト用途 | 文書化された可用性が環境要件に一致する場合 | 引用したVCF 9ガイダンスは本番環境に推奨 |
| 運用 | コンポーネントごとの復旧とバックアップを確認 | アプライアンスノード間の配置、ネットワーク、ストレージ、復旧を確認 |

### 初回デプロイを順序立てる

VCF Installerはデプロイパラメータを収集、検証し、選択したワークフローを実行します。デプロイ順序ではManagement Cluster、そのストレージとネットワーク構成、Management Domainコンポーネント、継続運用のための登録を設定します。引用したデプロイ経路ではSupervisorオプションを選ぶとVKSアプライアンスも配備されます。どのモデルでも必ず同じアプライアンスが導入されると思わず、対象バージョンのワークフローに従います。

開始前にホスト準備、DNS、時刻サービス、ストレージ経路、ネットワークマッピング、ライセンス、資格情報を確認します。アプライアンスのサイズと配置計画をレビューします。管理ネットワークからデプロイに必要なサービスへ到達でき、証明書と名前が承認済みFQDN計画に一致することを確認します。入力パラメータと検証結果を保存します。

ワークフロー完了後はコンポーネントの健全性とインベントリ登録を検証します。管理用vCenterが意図したクラスタを管理し、VCF Operationsがインスタンスを認識し、ライフサイクルインベントリが作成され、必要なコンポーネントが正常と報告されることを確認します。Installer完了は確認点の1つです。運用準備にはコンポーネント健全性、バックアップ、アクセス制御、所有者の記録も必要です。

### 本番容量と復旧を考慮する

管理アプライアンスはコンピュート、メモリ、ストレージ、ネットワーク帯域を消費します。成長、一時的なライフサイクル作業、障害復旧用の余裕を確保します。対応する配置設計を使い、可用性コンポーネントを分散します。単一ホストまたはデータストア障害でアーキテクチャの可用性想定が崩れないか確認します。

管理コンポーネントのバックアップと復旧手順を計画します。資格情報、証明書、DNS、NTP、ネットワーク依存関係を記録し、管理します。復旧試験では管理アクセスを回復し、運用を再開できることを確認します。Management Domainは通常のアプリケーションクラスタではないため、復旧依存関係を手順書と所有者に明記します。

## 実務での手順

組織は新規インスタンスで本番用High Availability Modelを選び、初回デプロイ後にVKS対応Workload Domainを追加する予定です。

1. 新規インスタンス経路、対象サイト、Management Domain、初期Workload Domainの範囲を確認します。
2. インストール済みVCFバージョンに対応するHigh Availability Modelを選び、最新アプライアンスサイズと部品表を確認します。
3. すべての管理アプライアンス、成長、ライフサイクル作業用にクラスタコンピュート、ストレージ、管理ネットワーク容量を確保します。
4. ホスト互換性、VLAN、IPプール、DNS、逆引き、NTP、資格情報、ライセンス、証明書を検証します。
5. ネットワーク、ストレージ、ID、運用担当者とデプロイパラメータシートをレビューします。保守時間帯の前に阻害要因を解決します。
6. Installer検証を実行し、失敗と警告を確認して根本入力または依存項目を修正します。
7. Management Domainをデプロイし、コンポーネント処理完了まで待ちます。vCenter、SDDC Manager、VCF Operations、その他の選択コンポーネントを検証します。
8. バックアップと復旧の担当を確認し、VCFインベントリを記録します。その後、Workload DomainとSupervisor有効化を別作業として計画します。

Management Domainデプロイが完了してもVCF Operationsに想定インベントリが表示されない場合、Workload Domainを作成する前に登録と管理接続を確認します。部分的に登録されたプラットフォームで拡張を続けず、管理プレーン統合を修正してFleetビューを検証します。

:::predict 本番計画ではHigh Availability Modelを選択しましたが、Management Domainには追加アプライアンスや復旧用のストレージが予約されていません。モデル選択だけで準備完了の根拠になりますか？
いいえ。選択したモデルが導入リリースでサポートされ、コンピュート、ストレージ、ネットワーク、配置、復旧の容量で支えられる必要があります。本番向けガイダンスはHigh Availability Modelを推奨しますが、その推奨だけではサイトが各コンポーネントを収容し、復旧できることは証明されません。
:::

:::warning よくある誤り
- 可用性要件ではなく初期リソースコストだけを基にアプライアンスモデルを選ぶ。
- Management Domainを通常のWorkload Domainとして扱う。
- 古い記事のアプライアンス数が全リリースにそのまま適用されると思う。
- 管理サービス、アップグレード、復旧用のコンピュートやストレージを不足させる。
- DNS、ネットワーク、ストレージ、証明書入力が未完成のままInstallerを開始する。
- Installer完了をバックアップ、アクセス制御、インベントリ登録完了の証拠とする。
- 管理コンポーネントの健全性を確認せずWorkload Domainを追加する。
:::

:::exam-lens 試験で確認する点
- Management Domainの役割とWorkload Domainとの関係を説明する。
- 可用性と本番要件に合わせたアプライアンスモデルを選択する。
- 新規VCFインスタンスの検証とデプロイ順序を特定する。
- デプロイ後にコンポーネント健全性と管理登録を検証する。
:::

## まとめ

- Management DomainはVCFインスタンスを運用するコアサービスをホストします。
- Workload Domainは独自vCenter管理のコンピュートとワークロード境界を持ちます。
- 現行リリースガイダンスと可用性要件からモデルとサイズを選びます。
- デプロイ入力を検証し、Installerの証拠を保存します。
- 拡張前にインベントリ登録、健全性、バックアップ、復旧計画を確認します。
