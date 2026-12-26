---
id: vcfadm-l-4.1d
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.1
title: ホストを登録しWorkload Domainを作成する
summary: 未割り当てホストを準備し、明確な設計を基にVCF 9のWorkload Domainワークフローを使います。
scenario: An existing VCF instance is ready to add an application workload domain. The hosts appear as unassigned in vCenter, but their network
  pools and target vCenter configuration are not yet approved. The operator must prepare the hosts and select a supported creation path.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/09/18/10-vmware-cloud-foundation-9-enhancements-simplifying-your-day-2-operations/
  title: '10 VMware Cloud Foundation 9.0 Enhancements: Simplifying Your Day 2 Operations'
  checked: 2026-12-18
  expect:
  - new workload domains are deployed through vcf operations
  - host commissioning and decommissioning
  - network pool creation/expansion/deletion
- url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
  title: Planning a Successful VMware Cloud Foundation 9.0 Deployment
  checked: 2026-12-18
  expect:
  - each workload domain is built with its own vcenter server
  - additional virtual infrastructure (vi) workload domains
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
既存VCFインスタンスにアプリケーションWorkload Domainを追加します。ホストはvCenterで未割り当てですが、ネットワークプールと対象vCenterの構成が未承認です。担当者はホストを準備し、対応する作成経路を選ぶ必要があります。

VCF 9でワークロード容量を追加する操作はvSphereクラスタ作成だけではありません。Workload Domainは独自vCenter Serverと定義済みのホスト、ストレージ、ネットワーク範囲を持ちます。担当者は対象ホストが利用可能であることを確認し、ネットワークを準備し、対応ワークフローでドメインを作成し、作成後のインベントリが想定VCFインスタンスに管理されていることを確認します。
:::

## 知っておくこと

### VCF 9ワークフローの境界を理解する

VCF 9 Day 2ワークフローの記事は、一般的な作業の実行場所が変わったことを説明します。新しいWorkload DomainはVCF Operationsからデプロイします。Workload Domain向けのホスト登録/解除はvCenterで行います。ネットワークプール作成と管理もvCenterを通じて行い、Workload Domainの操作にはVCF SSOとvCenter Server Linking構成が必要な場合があります。

タスクと製品バージョンに対応したインターフェイスを使います。前のVCFリリースで使ったからという理由で古いSDDC Manager画面を使用しないでください。大きな操作の一部がVCF OperationsとvCenterに分かれることがあります。ドメイン作成とホスト/ネットワーク準備は、インターフェイス上の異なる所有者と作業です。

### ホストの所有者と準備状態を確認する

vCenterの未割り当てホストを調べ、識別情報、ESXバージョン、ファームウェア、ネットワークアダプター、ストレージアクセス、ライフサイクル状態を照合します。各ホストがこのWorkload Domain用であり、既存クラスタや管理タスクにまだ所属していないことを確認します。ホストセットは選択設計と現行互換性要件を満たす必要があります。

承認済みのホストだけを登録します。必要な管理/ストレージネットワークへ到達でき、ネットワークプールに選択アーキテクチャに必要なトランスポートまたはワークロードネットワーク情報があることを確認します。ホストごとにアダプター数や物理接続が異なる場合は割り当て前にアップリンク、チーミング方式を検証します。vCenterでUnassignedと表示されるだけの理由でホストを追加しないでください。

### ドメインネットワークとvCenter連携を準備する

必要に応じてWorkload Domainの計画には管理、vMotion、ストレージ、NSXまたはワークロードトラフィックを含めます。ネットワークプールに選択アーキテクチャで必要なIP範囲と構成を含めます。VLAN、MTU、ゲートウェイ、DNS、NTP、物理スイッチ接続を確認します。管理Domainや既存Workload Domainと重複しないことも検証します。

VCF 9のWorkload Domainネットワークとプール作業では、VCF SSOとvCenter Server Linkingが必要な場合があります。変更時間帯前にこの前提を検証します。対象Workload vCenter、ID関係、ワークフロー権限を確認します。連携不足でネットワーク操作が利用できなくなったり、意図しないvCenterを変更したりすることがあります。

### 所有者を明確にしてWorkload Domainを作成する

VCF 9ではVCF Operationsから新しいWorkload Domainを開始します。対象VCFインスタンス、承認済みホストセット、ストレージ方式、ネットワーク計画を選択します。ワークフローは個別のvCenter管理境界を作成します。確定前に選択名、DNSエントリ、IP割り当て、ストレージ設計、所有者を検証します。

ワークフロー完了後は、Workload DomainがVCFインスタンスインベントリに表示され、そのvCenterが意図したクラスタを管理することを確認します。ホスト所属、ストレージ健全性、NSX/ネットワーク準備、ライフサイクルインベントリを確認します。vCenterにクラスタが見えてもVCF Operationsに表示されなければ管理引き継ぎは完了していません。ワークロードを追加する前にワークフローと登録状態を調べます。

両方のインターフェイスで結果を照合します。VCF Operationsではドメインが意図したインスタンスに関連付けられ、未解決タスクがないことを確認します。vCenterでは想定するデータセンター、クラスタ、ホスト、ネットワークがあることを確認します。vCenterがVCF IDと連携し、担当者のロールが対象ドメインに限定されていることも確認します。これらの確認で、物理クラスタは存在するものの誤った管理境界に関連付けられているエラーを検出できます。

運用連絡先がドメインのバックアップ、監視、保守体制を確認するまで本番VMを追加しないでください。Workload Domainデプロイは管理境界と支援コンポーネントを作成します。アプリケーションの受け入れは別の準備判断です。完成設計、デプロイオブジェクト名、アドレス予約、承認済みパラメータシートからの差異を記録します。この記録により運用チームは意図した設計と後の構成ドリフトを区別できます。

| 作業 | VCF 9での担当ワークフロー | 検証結果 |
|---|---|---|
| Workload Domainデプロイ | VCF Operations | 対象VCFインスタンス配下にドメインが表示 |
| ホスト登録/解除 | vCenter | 承認済みホストだけがドメインに割当済み |
| ネットワークプール作業 | vCenter | 必要なIP範囲とワークロードネットワーク情報が利用可能 |
| ドメインネットワーク前提 | 必要に応じVCF SSOとvCenter Server Linking | 対象ドメインのネットワークオブジェクトを操作可能 |
| デプロイ後検証 | VCF OperationsとvCenter | インベントリ、ホスト、ストレージ、ネットワーク、ライフサイクル状態が一致 |

## 実務での手順

チームは既存VCFインスタンスに4ホストのアプリケーションドメインを追加します。ホストは未割り当てで、ドメインはNSXワークロードネットワークを必要としています。

1. 対象VCFインスタンス、Workload Domain名、vCenter、承認済みホストセットを確認します。
2. ホスト互換性、ESX状態、ファームウェア、アダプター、ストレージアクセス、物理スイッチ経路を確認します。
3. 対応vCenterワークフローでネットワークプールを構成または拡張します。Workload Domainに必要なVCF SSOとvCenter Server Linkingを確認します。
4. 承認済み4ホストだけを登録し、想定どおり未割り当て状態が解除されたことを確認します。
5. VCF OperationsでWorkload Domainデプロイを開始し、対象VCFインスタンスと設計値を選択します。
6. デプロイ前に管理/ワークロードネットワーク値、ストレージ方式、DNS、NTP、コンポーネントサイズを検証します。
7. ワークフローを監視します。完了後、新しいvCenter、ドメインインベントリ、ホスト所属、NSX状態、ライフサイクル情報を確認します。
8. 健全性を検査し、新vCenter、ネットワークプール、ホストライフサイクル、ドメイン運用の責任者を記録します。

Workload Domainにネットワークプールがない場合、追加ホスト登録前に止めます。vCenterのネットワークプール表示、必要なSSO/Link状態、プールIP構成を調べます。ドメインは作成されたがFleetインベントリにない場合は、重複ドメインを作成せず登録とワークフロー状態を解決します。

:::predict 登録記録では、予定するWorkload Domainに2台のホストが記載されていますが、3台目は別のクラスタに割り当てられたままです。ドメイン作成の変更を進める前に、何を解決する必要がありますか？
予定する全ホストの所有状態と準備状況を確認し、3台目の現在のクラスタ所有者と調整します。インベントリに表示されているだけでは、新しいドメインで利用できるとは限りません。記録が古い可能性もあるため、利用可能と判断する前に現在の割り当てと検出状態を検証します。
:::

:::warning よくある誤り
- vSphereクラスタを作成すればVCF Workload Domainになると思う。
- ホスト所有者とネットワーク準備を確認せずドメインデプロイを開始する。
- VCF 9でVCF OperationsまたはvCenterへ移動した作業に古いSDDC Manager画面を使う。
- Workload Domainネットワーク操作に必要なVCF SSOやvCenter Server Linkingを省略する。
- アップリンクまたはストレージ構成が異なるホストを設計検証せず割り当てる。
- ホスト登録とWorkload Domain作成を同一の作業として扱う。両者は別工程です。
- VCF OperationsとvCenterのインベントリ/健全性一致を確認せず変更を閉じる。
:::

:::exam-lens 試験で確認する点
- VCF 9でWorkload Domainデプロイを開始するインターフェイスを特定する。
- ドメインデプロイとホスト登録、ネットワークプール作業を区別する。
- ホスト、ネットワーク、ストレージ、vCenter関係の前提条件を検証する。
- 作成後にドメイン登録とインベントリを確認する。
:::

## まとめ

- VCF 9のWorkload DomainはVCF Operationsからデプロイします。
- ホスト登録とネットワークプール作業はvCenterワークフローを使います。
- Workload Domainは独自vCenterと明確な容量/ネットワーク境界を持ちます。
- 必要に応じてVCF SSOとvCenter Server Linkingを確認します。
- VCF OperationsとvCenterでホスト、ストレージ、ネットワーク、ドメインインベントリが一致することを検証します。
