---
id: vcfadm-l-4.1a
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.1
- vmware-vcf-admin-4.2
title: VCF の展開経路と配置先を選ぶ
summary: VCF の展開経路を選択し、インベントリを管理する vCenter とドメインを特定します。
scenario: An infrastructure team plans to import an existing vSphere cluster into a VCF fleet. The change ticket names the hosts but does not
  identify which vCenter or domain should manage them. The team must confirm the target model before starting the workflow.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
  title: Planning a Successful VMware Cloud Foundation 9.0 Deployment
  checked: 2026-12-18
  expect:
  - each esx host is configured as part of a cluster
  - each workload domain is built with its own vcenter server
  - deployment pathways include
- url: https://blogs.vmware.com/cloud-foundation/2025/07/03/vcf-9-0-deployment-pathways/
  title: Deployment Pathways for VMware Cloud Foundation 9
  checked: 2026-12-18
  expect:
  - deploy a new vcf instance
  - converge an existing vcenter deployment to vcf
  - import a vcenter deployment into vcf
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
地域のサービスプロバイダーには、既存の vCenter Server が管理する 2 つの vSphere クラスターがあります。一方は業務アプリケーションを実行し、もう一方は開発システムを実行しています。開発クラスターには、新しいプラットフォームサービスを稼働させる容量があります。インフラチームは、このクラスターを VMware Cloud Foundation (VCF) フリートにインポートする計画です。変更チケットには ESX ホスト名がありますが、管理先の vCenter や VCF ドメインは記載されていません。

展開ワークフローを開く前に、管理者は既存インベントリを VCF モデルに対応付ける必要があります。新しい VCF インスタンスを展開するのか、既存の vCenter 環境を Converge するのか、その環境を既存の VCF 展開へ Import するのかを決めます。各経路はプラットフォームに異なる変更を加えます。変更時間帯の前に、インベントリの所有関係と移行先ドメインを明確にします。
:::

## 知っておくべきこと

### 階層を理解する

ESX ホストは仮想マシンにコンピュートを提供します。ホストを vSphere クラスターにまとめ、vCenter Server がクラスターのインベントリとワークロードを管理します。VCF は、これらの慣れた vSphere コンポーネントを、より大きなプライベートクラウド構造の一部として使用します。

Workload Domain はワークロード用リソースをまとめる論理的な単位です。VCF 9 の展開ガイドでは、各 Workload Domain が専用の vCenter Server で管理されると説明しています。VCF インスタンスには複数のドメインを含められます。フリートは複数の VCF インスタンスをまとめ、プライベートクラウドは複数のフリートで構成できます。

この階層は、チームが所有関係を割り当てる際に重要です。ホストはクラスターに属し、クラスターは vCenter が管理し、vCenter は VCF インスタンスとドメインモデルに関連付けられます。変更依頼にホスト名しかない場合、管理者は管理元の vCenter と想定するドメインを確認する必要があります。

### 展開経路を選ぶ

VCF 9 にはプラットフォームを導入する複数の経路があります。新しい VCF インスタンスの展開、既存フリートの拡張、既存 vCenter 環境の Converge、vCenter 環境の Import が含まれます。それぞれ開始時の環境が異なります。

新規展開では、VCF インスタンスとその Management Domain を構築します。Converge では、既存 vCenter 環境を VCF Management Domain として再利用します。Import では、既存 vCenter のインベントリを Workload Domain として VCF インスタンスに追加します。これらを同じ操作の別名として扱ってはいけません。

| 開始時の状態 | 候補となる経路 | 主な判断 |
|---|---|---|
| 対象環境に VCF インスタンスがない | 新しい VCF インスタンスを展開 | 新規インスタンスのホスト、ストレージ、ネットワーク、管理コンポーネントを特定する |
| 既存 vSphere 環境を VCF Management Domain として再利用する | 既存 vCenter を Converge | 現在の環境が変換要件を満たすか確認する |
| 既存 vCenter の環境をワークロード容量として追加する | vCenter 展開を Import | 対象 VCF インスタンスと Workload Domain を選ぶ |
| 既存 VCF フリートに別の VCF インスタンスが必要 | フリートを拡張 | 新しいインスタンスをフリートの運用モデルにどう組み込むか決める |

この表は変更レビューの判断材料です。選択した経路に対する最新の製品前提条件と互換性要件の確認に代わるものではありません。

### Management Domain を区別する

Management Domain は VCF インスタンスの管理コンポーネントをホストします。新しいインスタンスの最初の vSphere クラスターは、この Management Domain の一部として構成されます。Workload Domain はテナントやアプリケーション向けの容量を提供します。この区分を理解すると、コンポーネントの配置と変更影響を判断できます。

コンピュート容量が十分という理由だけで、どのクラスターも Management Domain になれると考えてはいけません。選択した展開経路がサポート対象か、ストレージやネットワークの構成、コンポーネント要件を満たすか確認します。設計によって、クラスターを管理する vCenter と、その後の運用方法も変わります。

### vCenter を所有境界として扱う

vCenter インベントリでは、管理対象のホスト、クラスター、仮想マシンを確認できます。クラスターと VCF の関係を変更するとき、チームは移行元の vCenter、対象 VCF インスタンス、対象ドメイン、Import または Converge 後の所有者を記録します。これにより、意図したインベントリに操作が適用されたことを確認できます。

チケットには既存ワークロードと連携システムの扱いも記載します。命名規則、監視、バックアップ、アクセス制御、ライフサイクル手順が現在の vCenter に結び付いていることがあります。仮想マシンが稼働し続けても、オペレーターがリソースを見つける方法は変わる場合があります。

### 開始前に確認する

管理者は、計画中の経路をベンダーの最新展開資料と照らし合わせます。VCF のバージョン、サポート対象のホストとクラスターの状態、対象 vCenter、ストレージとネットワークの前提条件を確認します。移行元と移行先のインベントリ識別子を記録し、アプリケーション検証とロールバック計画の責任者を確認します。

変更依頼で対象インスタンスやドメインを特定できない場合、設計上の疑問を解決するまでワークフローを開始しません。移行先を推測して Import を開始すると、操作後に修正しにくい配置問題が発生する可能性があります。

## 実務での進め方

プロバイダーの変更時間帯には、開発クラスターを Import する作業が予定されています。管理者は作業前にインベントリを確認し、次の計画を記録します。

1. 現在の vCenter インベントリでクラスター名と所属する ESX ホストを確認します。
2. それらのホストを現在管理している vCenter と、そこで実行されているワークロードを記録します。
3. 要求される結果が既存 vCenter を Management Domain として再利用することではなく、既存 VCF インスタンスにワークロード容量を追加することだと確認します。
4. Import 経路を選択し、対象 VCF インスタンスと Workload Domain を指定します。
5. 現行の VCF 9 資料で前提条件とサポート対象のクラスター構成を確認します。
6. アプリケーション所有者と運用チームが変更後にワークロードと監視を検証できることを確認します。
7. 変更チケットに移行元インベントリ、対象配置、検証責任者が記録された後でワークフローを開始します。

Import 後、管理者は結果のインベントリを計画と照合します。クラスターが意図した VCF インスタンスと Workload Domain に表示される必要があります。アプリケーション所有者がワークロードの可用性を確認し、運用チームは通常の監視とライフサイクル手順が引き続きシステムをカバーするか検証します。

この順序では、判断と実装を分けます。管理者は最初に必要な変更の種類を確認し、次にベンダーがサポートするワークフローを実行し、最後に所有境界を検証します。

:::predict チケットにはESXホスト名がありますが、管理元vCenterと移行先VCFドメインが記載されていません。この情報だけでインポート処理を開始できますか？
いいえ。既存のvCenter、対象クラスタ、移行先VCFインスタンス、配置先Workload Domainを先に特定します。インポート、コンバージ、インスタンスの新規デプロイでは、所有権と管理の結果が異なります。ホスト名だけでは移行先の境界も変更の影響も定まりません。
:::

:::warning よくある誤り
- 変更チケットに ESX ホストだけを記載する。移行元 vCenter と VCF の移行先を記録します。
- Import と Converge を同じ操作として扱う。既存 vCenter を Management Domain として使うのか、ワークロード容量として追加するのかで選びます。
- 現在のクラスター構成がサポート対象だと思い込む。変更時間帯の前に最新の展開ガイドを確認します。
- アプリケーションや運用の責任者を考慮しない。変更後にワークロードの健全性と監視を確認します。
- ワークフローの成功だけで配置が正しいと思う。クラスターが意図したインスタンスとドメインにあるか検証します。
- Management Domain と Workload Domain を任意のフォルダーとして扱う。VCF インスタンス内で役割が異なります。
:::

:::exam-lens 試験で問われる点
- ESX ホスト、vSphere クラスター、vCenter Server、Workload Domain、VCF インスタンスの関係を特定する。
- 環境の開始状態と意図する結果に基づき展開経路を選ぶ。
- Management Domain として再利用することと、ワークロード容量として Import することを区別する。
- 展開ワークフローの開始前に所有関係と配置先を確認する。
:::

## まとめ

- ESX ホストを vSphere クラスターにまとめ、vCenter Server が管理します。
- VCF はリソースを Workload Domain、インスタンス、フリートに編成します。
- 新規構築、既存 vCenter の再利用、Import、フリート拡張では開始状態に応じて経路を選びます。
- 変更前に移行元 vCenter と対象 VCF ドメインを記録します。
- 変更後にインベントリ配置、ワークロードの健全性、運用カバレッジを検証します。
