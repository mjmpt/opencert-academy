---
id: vcfadm-l-4.3a
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.3
title: VCF Operations のコンポーネントとデプロイ方式を選択する
summary: VCF Operations の管理プレーンを Fleet の範囲、運用要件、デプロイ計画に対応付けます。
scenario: An infrastructure team is onboarding a second VCF instance and must decide how its operations platform will provide shared visibility
  without losing instance-level ownership.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
  title: 'Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud'
  checked: 2026-12-18
  expect:
  - a vcf fleet is a new vcf 9.0 term
  - multiple instances of vcf can be deployed
- url: https://blogs.vmware.com/cloud-foundation/2025/07/03/vcf-9-0-deployment-pathways/
  title: Deployment Pathways for VMware Cloud Foundation 9
  checked: 2026-12-18
  expect:
  - a high availability model is recommended for production environments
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
プラットフォームチームはプライマリデータセンターで VCF 9 を運用しており、災害復旧リージョンに2つ目の VCF Instance を追加する予定です。運用責任者はインフラストラクチャの健全性とライフサイクル状態を共通の画面で確認したい一方、各地域のチームには自身の Domain の責任を維持させたいと考えています。変更チケットでは、別の Operations 環境をデプロイするか、既存 Fleet に拡張するか、2つ目の Instance の構築が完了するまで監視を延期するかを決める必要があります。

適切な判断には、対象範囲と責任の明確化が必要です。VCF Operations は Private Cloud の運用を観測および管理する管理プレーンの一部です。その配置と構成は、Fleet の設計、運用対象のサービス、可用性要件に合わせます。Dashboard が表示できるだけでは統合が確立したことになりません。Inventory、Identity、ネットワーク到達性、所有権モデルが一致している必要があります。
:::

## 知っておくべきこと

### VCF Operations の役割を理解する

VCF Operations は VCF 環境を運用するための管理エクスペリエンスを提供します。管理者は Inventory と運用状態を理解し、健全性と容量の情報を確認し、管理タスクを調整するために使用します。Broadcom の Cloud Foundation 運用に関する記事が説明するように、VCF 9 では VCF Operations が刷新された Day 2 運用にも中心的な役割を果たします。したがって、任意の可視化アプライアンスではなく、依存関係とライフサイクル要件を持つプラットフォームサービスとして扱います。

Operations のビューの有用性は、収集データと対象範囲に左右されます。コンポーネントが登録されていない、到達できない、または意図した VCF Instance に正しく関連付けられていない場合、表示されないか、不完全に表示されることがあります。空の画面をインフラが存在しない証拠とみなす前に、オンボーディングと収集状態を確認します。反対に、オブジェクトが見えることは、オペレーターに変更権限がある証拠ではありません。監視の可視性と管理権限は別の事項です。

### Fleet 設計に合わせてデプロイする

VCF Fleet は、共通の管理の下で1つ以上の VCF Instance をまとめます。Modern Operations の記事では Fleet を VCF 9 の用語として説明し、複数 Instance の管理を取り上げています。設計上の問いは実務的です。どの Instance または Fleet が Operations サービスを所有し、どの管理環境を対象とし、どのように通信するかを特定します。中央サービスは重複した管理作業を減らせますが、Fleet 全体でのネットワーク到達性、Identity、Certificate、サービス可用性への依存を生みます。

すべての組織に単一のグローバル Operations デプロイが適切だと決めつけてはいけません。管理境界、接続性、サービス所有者が独立している環境では、別 Instance が適切な場合があります。中央運用が明確な設計目標であり、サポート対象の接続性と責任範囲を準備できている場合は、共有デプロイが適しています。この判断は Fleet Map と復旧設計に記録します。

Deployment Pathways の記事は、環境を VCF 管理下に置く方法として、デプロイモデルの選択や既存 vCenter 環境の Import を説明しています。これらはオンボーディング方法であり、Operations アーキテクチャの代替ではありません。既存環境を Import する場合は、中央 Operations が完全で整合した情報を報告すると期待する前に、Inventory の範囲とサポート対象構成を確認します。新しい環境では、VCF のデプロイの一部として Operations サービスを計画し、ワークフロー完了後に検証します。

| 設計上の選択 | 適する状況 | 承認前に確認する項目 |
|---|---|---|
| Fleet 共通 Operations サービス | 接続された VCF Instance を一元管理する | 範囲、到達性、Identity、Certificate、Role、復旧責任 |
| 独立した Operations 境界 | 地域や組織が独立した管理または接続制約を持つ | ローカル依存関係、委任アクセス、Backup と復旧の責任 |
| 既存環境の追加 | 既存 vCenter Inventory を VCF 管理に移す | Import の範囲、サポート対象構成、登録、Inventory 照合 |
| 新しい VCF 環境とのデプロイ | 新しい Management Domain とサービスを構築する | デプロイモデル、リソース容量、ネットワーク、DNS、時刻、稼働後の健全性 |

### コンポーネントと運用依存関係を計画する

アプライアンスまたはサービスに到達できるだけでは Operations のデプロイは完了しません。認証、データ収集、Alert の担当、ライフサイクル調整、Backup、復旧の運用経路が必要です。依存関係ごとに担当者を定めます。例えば、プラットフォームチームがネットワークと Identity の統合を維持し、Operations チームが Alert をトリアージし、Domain チームが Host や Workload の問題を解決する体制にできます。

正確なコンポーネントサイズ、Topology、機能の利用可否には、対象環境とリリースに対応するサポート済み設計ガイダンスを使います。詳細はリリースやデプロイモデルによって異なる場合があります。以前の環境のアプライアンス数やリソース値を、現行の Vendor ガイダンスを調べずに新規構築へコピーしてはいけません。容量計画には、選択した可用性モデルと監視対象 Inventory の見込みを反映します。Deployment Pathways の記事は、本番環境に High Availability Model を推奨しています。この推奨は Backup、復旧テスト、合意済みの停止手順の代わりにはなりません。

統合の品質は照合で確認します。VCF Instance の Inventory と VCF Operations の報告を比較します。期待する Management Component と Workload Domain が正しい範囲で表示されることを確認します。収集状態、更新時刻、コンポーネントの健全性を調べます。各チームを代表する Role でアクセスを試します。Super Administrator でログインできたことは、委任 Role が正しい証拠ではありません。

### 観測と制御を区別する

運用者は監視とライフサイクル制御を混同しがちです。監視は環境の証拠を示します。ライフサイクルワークフローはコンポーネントを変更または調整します。同じ製品画面に両方があっても、変更承認、対象選択、影響確認が引き続き必要です。健全性の指摘は調査の推奨であり、自動的に修復を許可するものではありません。Management Service や複数 Instance に影響する変更では、メンテナンス時間と Rollback 計画を記録します。

同様に、Alert はインシデント対応全体を構成するものではありません。Severity と担当者を割り当て、影響対象とイベントを関連付け、環境を変更する前に証拠を保存します。Operations Plane 自体が利用できない場合に備え、Component Interface への代替経路と復旧手順を準備します。中央可視性は一貫性を高めますが、管理障害中の唯一の情報源にしてはいけません。

## 実践での進め方

復旧リージョンには既存 vCenter 環境があります。プラットフォームチームはこれを2つ目の VCF Instance に Import し、両 Instance を共通の Operations チームから見えるようにする計画です。

1. 対象境界を記録します。Fleet 名、VCF Instance 名、リージョン、Management Domain、Workload Domain、vCenter、担当者を記載します。復旧リージョンから共有管理サービスへ到達できるか確認します。
2. 2つ目の環境に適用する VCF 9 の Deployment Pathway を確認します。変更時間の前に Import の範囲とサポート対象構成を確かめます。ワークフローの対象範囲が広い場合に、単一 Cluster だけ選択できると想定してはいけません。
3. Fleet 向けにサポートされる Operations Topology を選びます。共有サービスを使う場合は、Identity、ネットワーク、Certificate、可用性、Backup、復旧の依存関係を記録します。独立境界を使う場合は、それぞれの担当運用者を決めます。
4. VCF オンボーディングワークフローを完了し、コンポーネントタスクが終了するまで待ちます。ワークフローの成功だけで、すべてのオブジェクトが正しく報告されると判断してはいけません。
5. VCF Operations で、意図した2つの VCF Instance と Workload Domain が表示されることを確認します。名称とオブジェクト数をデプロイ記録と比較します。運用チームに公開する前に、欠落または重複した Inventory を調査します。
6. 各リージョンの代表オブジェクトについて、データ収集と更新時刻が進むことを確認します。運用上の前提を設定する前に、登録や接続のエラーを解決します。
7. 読み取り専用 Role と Operations Role を試します。各チームが適切な範囲を確認でき、Privilege が責任と一致することを確かめます。
8. 中央 Operations サービスへの接続が失われる想定で机上演習を行います。ローカルチームが影響コンポーネントを特定し、承認済みの代替 Interface を使い、文書化された経路でエスカレーションできることを確認します。
9. Inventory の照合、Role の確認、Backup 状態、担当記録が完了してから変更を終了します。

この手順は、デプロイ成功、Inventory 登録、最新の運用データ、認可済みアクセスという4種類の証拠を分けます。Installer の成功表示が示すのは最初の項目だけです。インシデント時に共有ビューを信頼するには、運用チームが4項目すべてを必要とします。

:::predict 設計レビューではデプロイ方式の選択を求められていますが、依頼にはFleetの可視化とワークロードリソースの直接制御が混在しています。コンポーネントを選ぶ前に何を明確にしますか？
可視化だけが必要なのか、対象インスタンスやワークロードへの管理操作も必要なのかを明確にし、管理境界、権限、接続性、復旧責任を確認します。その要件に合うVCF Operationsの配置とサービス構成を選びます。
:::

:::warning よくある落とし穴
- 2つ目の VCF Instance があるという理由だけで、Operations 境界を追加する。Fleet の範囲、可用性、接続性、所有権から決めます。
- 共通 Operations を使えば Instance や Workload Domain の責任がなくなると考える。ローカル責任とエスカレーション経路を明確にします。
- インストール成功を Inventory 完全性の証拠とみなす。期待するコンポーネントとデータ更新状況を照合します。
- 以前のリリースのサイズや Topology をコピーする。対象リリースと可用性モデルのガイダンスを確認します。
- Super Administrator で委任アクセスを検証する。代表的な Role と Scope でテストします。
- Alert や推奨を修復の承認として扱う。変更管理、影響確認、Rollback 計画を使います。
:::

:::exam-lens 試験のポイント
- VCF Operations と Fleet および VCF Instance の管理範囲を対応付けます。
- 接続性、可用性、所有権の要件から、共通または独立した Operations 境界を選びます。
- デプロイ完了、Inventory 登録、最新の運用データを区別します。
- 中央 Operations サービスを信頼する前に、アクセス、依存関係、復旧責任を検証します。
:::

## まとめ

- VCF Operations は VCF 環境を観測、管理するプラットフォームサービスです。
- Fleet 設計は VCF Instance 間の共通管理範囲を決めます。
- Import と新規デプロイでは、Inventory と統合をそれぞれ検証します。
- 可用性 Topology は現行 Vendor ガイダンスに従い、Backup と復旧計画も維持します。
- 運用への引き継ぎ前に、Inventory、収集の新しさ、Role Scope、代替手順を確認します。
