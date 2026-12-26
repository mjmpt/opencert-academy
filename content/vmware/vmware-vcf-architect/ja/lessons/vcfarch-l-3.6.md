---
id: vcfarch-l-3.6
exam: vmware-vcf-architect
exam_version: 2V0-13.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-arch-3.6
title: 管理性 (Manageability) の設計
summary: fleet、一元化された VCF Operations、ホストライフサイクルワークフロー、RBAC ガバナンス、包括的なクラスター監視を網羅した、Day 0 から Day 2 まで拡張可能な VCF 運用設計を学びます。
scenario: 地域の競合企業を買収した結果、同じ人員数で 4 拠点にまたがる 2 つの VCF 環境を管理し、保守ウィンドウ中のチケット解決時間を短縮する必要があります。
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
  title: 'Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud'
  checked: 2026-12-18
  expect:
  - a vcf fleet is a new vcf 9.0 term
  - multiple instances of vcf can be deployed
- url: https://blogs.vmware.com/cloud-foundation/2025/09/18/10-vmware-cloud-foundation-9-enhancements-simplifying-your-day-2-operations/
  title: '10 VMware Cloud Foundation 9.0 Enhancements: Simplifying Your Day 2 Operations'
  checked: 2026-12-18
  expect:
  - host commissioning and decommissioning for existing or new workload domains
- url: https://blogs.vmware.com/cloud-foundation/2025/08/07/holistic-views-for-vsan-clusters-using-vcf-operations/
  title: Holistic Views for vSAN Clusters using VCF Operations
  checked: 2026-12-18
  expect:
  - benchmarking
  - new clusters prior to moving into production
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
あなたの会社は、自社データセンターを持つ地域の物流プロバイダーを買収しました。一夜にして、インフラ運用チームは命名規則が不統一で、監視ダッシュボードも分かれ、ESXi パッチ適用は手動のスプレッドシート管理、ホスト廃止もアドホックなチケット対応になっている第 2 のプライベートクラウド環境を引き継ぐことになりました。

CIO からは明確な方針が出されています。運用人員を倍増させてはいけません。代わりに、既存拠点と新規買収拠点の可視性を統合し、ホストの commissioning や decommissioning などの Day 2 作業を効率化し、RBAC を標準化し、ワークロードを本番投入する前にクラスターの健全性とベンチマークを 1 か所で確認できる VCF 管理性設計を提出する必要があります。
:::

## 知っておくべきこと

### 管理性設計の中核目標

VCF の設計手法において、管理性はライフサイクル全体を通じてプラットフォームをどれだけ効率的に展開、監視、更新、トラブルシューティング、拡張、廃止できるかを扱います。優れた管理性設計は、次の 4 つの実務的な問いに答えます。

- **可視性 (Visibility)**: オンコール担当者が 5 つの別々のコンソールを行き来せず、統合画面からストレージ、ネットワーク、コンピュートのボトルネックを特定できるか。
- **再現性 (Repeatability)**: ホストの組み込み、workload domain の展開、パッチ適用、証明書ローテーションといった定型作業が自動化され標準化されているか。
- **ガバナンス (Governance)**: すべてのチームが企業 ID に紐付いた最小権限アクセスを持ち、変更ウィンドウごとに明確な監査証跡が残るか。
- **ライフサイクルの安全性 (Lifecycle safety)**: 事前チェックとロールバック意識を備えた状態で、アップグレードや廃止作業を予測可能に実行できるか。

### VCF fleet と一元化された運用

VMware Cloud Foundation 9.0 では、VCF fleet は大規模プライベートクラウド管理を簡素化するために導入された新しい VCF 9.0 の用語です。単一の VCF fleet 内に複数の VCF instance を展開できるため、すべてを 1 つの巨大な management domain に詰め込むことなく、地域、事業部、買収先環境をまたいだ統一ガバナンスを実現できます。

VCF Operations は fleet 全体の中央運用プレーンとして機能します。拠点ごとに分断された監視スタックを維持する代わりに、運用担当者は 1 つの統合コンソールから fleet 全体のキャパシティ、インベントリ、ライセンス、コスト指標、アラート、ログ、構成コンプライアンスを追跡できます。アプリケーションの遅延悪化を示すチケットが届いた際も、複数の vCenter Server から CSV を書き出すことなく、仮想マシンからネットワーク層、ストレージ層まで症状をたどれます。

大規模運用を行う組織では、VCF 9.0 はチーム間の運用責任も明確に分離します。

| 運用ロール | 主な対象範囲 | 主な VCF 管理機能 | 典型的なアクセス境界 |
| :--- | :--- | :--- | :--- |
| Fleet Administrator | VCF fleet 全体と共有ガバナンス | fleet ライフサイクル統括、ライセンス、ID フェデレーション、グローバルポリシー | fleet 運用全体の読み書き権限 |
| Infrastructure Administrator | VCF instance および workload domain | ホスト commissioning/decommissioning、クラスター拡張、ネットワーク/ストレージ設定 | 割り当てられた VCF instance または workload domain |
| Security and Auditor | コンプライアンス、証明書、監査証跡 | 証明書ライフサイクル追跡、ログ保持確認、構成ドリフトレポート | 読み取り専用権限およびセキュリティポリシー管理 |
| Application Owner / Tenant | 仮想マシンおよび仮想ネットワーク | セルフサービス利用、VM コンソール、アプリレベルメトリクス | スコープ化されたプロジェクトまたはテナント空間のみ |

### Day 2 運用とホストライフサイクルの簡素化

運用負荷は初期展開時よりも Day 2 の保守フェーズで急速に蓄積します。VCF 9.0 は、既存または新規 workload domain に対するホストの commissioning および decommissioning を含め、Day 2 作業向けの効率化されたワークフローを導入しています。スプレッドシートの手動チェックリストを追い、個別の CLI スクリプトでドライブ消去、DNS 削除、インベントリ更新を行う代わりに、ガイド付きの自動 VCF ライフサイクルワークフローを使用します。

Day 2 の管理性を適切に設計するために、次の項目について明確な標準を定めます。

- **命名規則**: VCF instance、workload domain、クラスター、ESXi ホスト、vDS スイッチ、ポートグループ、ストレージポリシー、データストアに予測可能な接頭辞と接尾辞を使います。たとえば拠点コード、環境 (`prod` または `dev`)、役割 (`mgmt`、`wld`、`edge`)、連番を含めます。
- **ホストライフサイクル手順**: 新規ホストをフリープールへ追加する前提条件、クラスターへの割り当て手順、および退役ハードウェアを decommissioning する前にワークロードと vSAN データを安全に退避させる手順を文書化します。
- **アップグレードリングと保守ウィンドウ**: 非本番 workload domain を Ring 0、副次的なリージョン domain を Ring 1、ミッションクリティカルな本番 domain を Ring 2 に分類します。本番変更ウィンドウを予約する前に、すべてのパッチを Ring 0 で検証します。
- **証明書とパスワード管理**: 認証情報のローテーションスケジュールと証明書有効期限アラートを自動化し、TLS 証明書切れによる週末の予期せぬ停止を防ぎます。

### 包括的な vSAN 可視化と本番投入前ベンチマーキング

管理性は障害後の受動的なアラート対応だけでなく、予防的な把握も重要です。VCF Operations は vSAN クラスター向けの包括的なビュー (holistic views) を提供しており、クラスター容量、レジリエンス状態、パフォーマンス診断、ハードウェア健全性を統合ダッシュボードに集約します。

これらの包括的ビューにおける重要な運用機能が、本番稼働へ移行する前に新規クラスターでベンチマーキングを行うことです。ミッションクリティカルなデータベースや仮想デスクトッププールを新規構築ハードウェアへ移行する前に、管理者は再現可能な健全性および性能チェックを実行し、スループット、遅延、IOPS のベースラインを記録します。VCF Operations にそのベースラインを残しておくことで、移行後に真の性能劣化が起きたのか、通常のピーク時間帯の挙動なのかを迅速に見分けられます。

### ID 管理、RBAC、ログ収集、構成ドリフト

拡張可能な管理性設計では、ローカルの共有アカウントや手動のパスワード管理表を排除します。VCF fleet を企業の ID プロバイダー (要件に応じて SAML/OIDC や LDAP) と連携し、入退社に合わせて自動的にプラットフォームアクセスが調整されるようにします。セキュリティグループを fleet、instance、domain、テナント各層の最小権限 RBAC ロールへマッピングします。

ID ガバナンスと併せて、集中ログ管理と構成ドリフト検知を組み込みます。ESXi、vCenter、NSX、SDDC Manager、vSAN のログを VCF Operations 内の集中ログ管理へ転送し、セキュリティ監査に必要なストリームは企業 SIEM へもエクスポートします。希望状態のクラスタープロファイルとアラート閾値を定義し、緊急トラブルシューティング時に行われた計画外の手動変更を次回のコンプライアンススキャンで検知できるようにします。

## 実務での進め方

エンタープライズ環境向けに VCF 管理性設計を作成する際は、次の実務ステップを順に進めます。

1. **fleet と instance の所有範囲を確立する**: どの拠点と事業部を同じ VCF fleet に含めるかを決めます。VCF Operations の統合可視性を保ったまま、独立した保守ウィンドウが必要なリージョンに別 VCF instance が必要か確認します。
2. **命名規則とタグ付けを標準化する**: すべての論理オブジェクトと物理オブジェクトを網羅した命名規則表と、必須メタデータタグ (コストセンター、アプリ所有者、環境、バックアップ階層) を公開します。
3. **RBAC と ID 連携を設計する**: 企業ディレクトリのグループを fleet、instance、domain、テナントのロールにマッピングします。ID プロバイダーで MFA を強制し、ローカルの緊急用アカウントは非常時のみに制限します。
4. **Day 2 ホストライフサイクルワークフローを文書化する**: 既存または新規 workload domain 向けのホスト commissioning および decommissioning 手順を標準化し、初期負荷試験、ファームウェア基準、DNS クリーンアップ、資産廃棄チケットまで含めます。
5. **包括的監視とアラートを構成する**: vSAN クラスター向けの VCF Operations 包括的ビューを有効化します。不要な警告を減らすようアラート閾値を調整し、重大通知を ITSM チケット基盤へ直接連携します。
6. **本番投入前ベンチマーキングのゲートを設ける**: すべてのクラスター構築チケットに、本番ワークロードを配置する前に VCF Operations でベースラインベンチマーキングを実施する必須チェック項目を追加します。
7. **ライフサイクルリングとバックアップ検証を定期化する**: アップグレードリング別の四半期パッチ適用ウィンドウと、管理プレーンバックアップおよび設定復元の自動検証テストを計画します。

:::predict 4つの買収拠点にまたがって、現在2つの VCF instance が稼働しています。運用担当者には fleet 全体の共有可視性が必要ですが、WAN が途絶えても配送拠点でのローカル保守を妨げてはいけません。両方の制約を満たす管理性の判断は何ですか？
回答: VCF Fleet を使って各 instance の可視性を一元化しつつ、fleet への接続が失われた場合に各拠点で必要となるローカル運用手順と依存関係を文書化して検証します。中央の可視性があっても、ローカルで復旧する要件はなくなりません。
:::

:::warning よくある誤り
- **拠点や買収先ごとに不統一な命名を残す**: `esxi-temp-04` のようなレガシーホスト名を残すと、障害時の切り分けが遅くなり、拠点コードや環境コードを解析する自動化スクリプトも壊れます。
- **過剰権限の共有管理者アカウントを使う**: すべてのエンジニアに VCF fleet 全体のグローバル管理者権限を与えると影響範囲が拡大し、設定ミス時の監査証跡も失われます。
- **本番投入前のクラスターベンチマーキングを省略する**: ベンチマーキングなしで新規クラスターへ本番 VM を移行すると、NIC ファームウェア不備、NVMe ドライブ劣化、MTU 不一致に利用者からの苦情が出るまで気付けません。
- **手動かつ非文書化のホスト decommissioning**: VCF の decommissioning ワークフローを使わずにホストを切断すると、古い DNS エントリ、孤立したインベントリ、不均衡な vSAN コンポーネントが残ります。
- **デフォルト閾値によるアラート疲れ**: すべての低重要度警告をオンコール通知へ送ると、運用者が通知をミュートしてしまい、本当の重大障害を見逃します。
- **アップグレードリングを定義しない**: 最初にプライマリ本番 workload domain へパッチを当てると、重要業務システムそのものが検証環境になってしまいます。
:::

:::exam-lens 試験で問われる点
試験目標 `vmware-vcf-arch-3.6` では、手作業を減らし、ガバナンスを標準化し、大規模 VCF 展開を予測可能に保つ運用設計判断が問われます。次のトピックに備えてください。

- VCF 9.0 の fleet が複数の VCF instance を統一ガバナンスと VCF Operations の一元可視性配下にどうまとめるか。
- 既存または新規 workload domain に対するホスト commissioning および decommissioning を含む Day 2 ワークフローの設計。
- vSAN クラスター向け VCF Operations の包括的ビュー、特に本番稼働前に新規クラスターをベンチマーキングする運用。
- マルチ domain 環境における RBAC、企業 ID 連携、監査ログ、命名規則、アップグレードリングの構成。
- セキュリティ、インフラ、テナント各チームへの権限委譲と一元的な運用可視性のバランス。
:::

## まとめ

管理性の設計は、複雑なマルチ拠点 VCF 展開を再現可能で観測可能なプライベートクラウド基盤へ変えます。複数の VCF instance を VCF fleet に整理し、VCF Operations で診断機能と包括的な vSAN クラスタービューを一元化し、本番移行前に新規クラスターをベンチマーキングし、Day 2 のホスト commissioning と decommissioning を自動化することで、人員を増やさずに運用を拡張できます。明確な命名規則、最小権限 RBAC、構造化されたアップグレードリングによって、すべての変更ウィンドウを安全かつ監査可能に保てます。
