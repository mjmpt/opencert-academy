---
id: nca-l-1.3
exam: nutanix-nca
exam_version: NCA 7.5
objective_ids:
- nca-1.3
lang: ja
title: 展開、更新、移行、健全性確認に適した Nutanix ツールを選ぶ
summary: Foundation、Life Cycle Manager、Nutanix Move、Nutanix Cluster Check をクラスターのライフサイクル上の作業に対応付けます。
scenario: An operations queue contains a new-cluster deployment, a planned software upgrade, a migration project, and a pre-change health review.
  The administrator must route each task to the right Nutanix tool and avoid using a deployment utility on an existing cluster.
origin: ai-draft
sources:
- url: https://www.nutanix.com/library/datasheets/nci
  title: Nutanix Cloud Infrastructure
  checked: 2026-12-18
  expect:
  - Foundation and Foundation Central for initial deployment
  - Lifecycle Manager (LCM)
- url: https://www.nutanix.com/products/life-cycle-manager
  title: Nutanix Life Cycle Manager
  checked: 2026-12-18
  expect:
  - automates and orchestrates software and firmware updates
  - automatically identifies available updates and compliance gaps
  - automates pre-upgrade health checks
- url: https://www.nutanix.com/blog/flexible-vm-migrations-to-the-nutanix-cloud-platform-with-move-directpath
  title: Flexible VM Migrations to the Nutanix Cloud Platform with Move DirectPath
  checked: 2026-12-18
  expect:
  - Nutanix Move migration tool
  - orchestrated workflow that helps prepare, validate, and migrate workloads
- url: https://next.nutanix.com/how-it-works-22/running-nutanix-cluster-check-log-collector-using-prism-web-console-37399
  title: Running Nutanix Cluster Check and Log Collector using Prism Web Console
  checked: 2026-12-18
  expect:
  - NCC (Nutanix Cluster Check) is a framework of scripts that can help diagnose cluster health
  - Actions > Run Checks
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
システムチームの運用キューには、導入したばかりのクラスター、予定済みソフトウェア更新、VM 移行プロジェクト、保守時間帯前の健全性確認に関する四つのチケットがあります。新任の管理者はランブックに複数のツールが載っているのを見て、各チケットにどれを使うべきか質問します。上級運用担当者は変更前に作業を適切なツールへ割り当てる必要があります。
:::

## 知っておくべきこと

### ツールとライフサイクル段階の対応

Nutanix のツールはインフラストラクチャ作業の異なる段階を支援します。Foundation と Foundation Central は初期展開を支援します。Life Cycle Manager（LCM）はソフトウェアとファームウェアの更新を調整します。Nutanix Move はワークロード移行のワークフローを提供します。Nutanix Cluster Check（NCC）は健全性や構成の問題を見つけるのに役立つチェックを実行します。Prism は管理インターフェースであり、運用担当者はそこで状態を確認し、多くのクラスター作業を実行します。

これらの製品は同じプロジェクトに登場することがありますが、互いの代わりにはなりません。展開ではクラスターを作成または準備します。ライフサイクル管理では対応する更新を適用します。移行では対応する環境間でワークロードを移します。健全性確認は現在の状態を示す情報を収集します。すべてを一般的な「Nutanix 作業」として扱うと、誤った順序になったり、別のシステムへ変更を加えたりする恐れがあります。

### 初期展開の Foundation

Foundation は Nutanix ノードとクラスターの初期構成、展開に関係します。Nutanix は Foundation と Foundation Central を初期展開用のツールとして説明しています。展開計画では、対応するノードとソフトウェアの組み合わせ、管理ネットワークとクラスター用ネットワークの詳細、使用するハイパーバイザーと AOS の構成を考慮します。具体的な選択肢はハードウェアとリリースによって異なります。

Foundation は稼働中クラスターへの容量追加で通常使用する方法ではありません。Nutanix の展開ガイダンスでは、初期イメージ作成と構成を、稼働中クラスターで Prism のクラスター拡張ワークフローを使う方法と区別しています。ライブ拡張では現在のクラスター拡張手順に従い、互換性を確認します。ノードを再イメージする作業と、準備済みノードを既存クラスターに追加する作業は別です。

### 対応する更新のための Life Cycle Manager

LCM はソフトウェアとファームウェアのライフサイクルの一部を管理します。Nutanix は、LCM が更新を自動化、調整し、バージョンのインベントリを保持して、利用可能な更新を特定し、依存関係を検証すると説明しています。ワークフローでは健全性確認を実行し、更新計画を生成できます。これにより推測作業を減らせますが、運用担当者は計画、リリースノート、互換性、保守要件を確認する必要があります。

変更前に対象範囲を特定します。インベントリ操作では現在のコンポーネントとバージョンを確認できます。更新計画では対象として選ばれたコンポーネントと依存関係を確認できます。予定されたアップグレードには、定義済みの保守時間帯、変更に適したロールバックまたは復旧計画、作業後のワークロード動作を確認する担当者が必要です。「更新が利用可能」と「今すぐ安全に適用できる」を同じ意味にしないでください。

### ワークロード移行の Nutanix Move

Nutanix Move は、対応する移行元から Nutanix の移行先へワークロードを移すワークフローを支援します。Nutanix は Move を、ワークロードの準備、検証、移行を支援する調整されたワークフローと説明しています。ツールはデータ転送を整理しますが、アプリケーションレベルの準備と最終切り替えの判断はプロジェクトチームが担います。

移行計画には、移行元と移行先の互換性、ネットワークマッピング、ストレージ要件、VM の依存関係、保守時期、検証基準が含まれます。テスト移行を行うことで、本番移行より前に構成上の問題を見つけられます。切り替え後はゲスト OS、アプリケーション、監視、バックアップの各プロセスを確認します。Move は移行用ツールであり、Prism や継続的なプラットフォーム運用の代わりではありません。

### クラスター健全性確認の NCC

Nutanix Cluster Check は、クラスターのコンポーネントや構成に対するチェックを実行するフレームワークです。変更前に確認すべき状態を管理者が見つけるのに役立ちます。Prism Element Web Console Guide では、Health ダッシュボードからチェックを実行する方法を説明しています。運用担当者は対象チェックを選び、タスクの状態と出力を確認できます。

NCC の結果は証拠であり、変更を自動承認するものではありません。警告が想定内なのか、対処が必要なのかを判断します。チェックの成功は、その時点で実行されたチェックの範囲とシステム状態に限られます。結果を読み、失敗を調査し、変更の前提条件と照らし合わせます。保守判断を裏付ける場合は、レポートを変更記録に添付します。

| ツール | 典型的な作業 | 代わりにはならないもの |
|---|---|---|
| Foundation または Foundation Central | ノードまたはクラスターの初期展開 | 既存クラスターでの Prism 拡張ワークフロー |
| Life Cycle Manager | インベントリと対応するソフトウェアまたはファームウェア更新 | リリースノート、互換性確認、運用担当者の承認 |
| Nutanix Move | 対応ワークロードの準備、検証、移行 | アプリケーション検証と定常運用 |
| Nutanix Cluster Check | 選択したクラスター健全性チェックの実行 | 結果の読解と検出された状態の解決 |
| Prism | Nutanix リソースの確認と管理 | 専用ツールを持つ専門ワークフロー |

## 実務での動作

予定された保守時間帯では、証拠を残し、点検と変更実行を分ける順序で作業します。

1. Prism で対象クラスターを特定し、現在の健全性、容量、関連アラートを記録します。
2. クラスターに必要な NCC チェックを実行します。失敗と警告を確認します。変更を妨げる項目を解決するか、妨げない理由を記録します。
3. LCM のインベントリで現在のソフトウェアとファームウェアのバージョンを調べます。対象リリースで利用できる更新と依存関係を確認します。
4. リリースノートと互換性要件を読みます。変更責任者と共に対象コンポーネント、更新順序、保守時間帯、復旧計画を確認します。
5. 承認済みの LCM 計画を適用します。変更中はタスクとシステム状態を監視します。予定した確認が終わるまでチケットを完了にしません。
6. 更新後にアプリケーションアクセス、VM の状態、クラスター健全性、アラートを確認します。証拠を変更記録に添付します。

チケットが移行に関するものであれば、Move の準備と検証ワークフローを使って切り替えを予定します。初期クラスター展開なら Foundation の文書に従います。この振り分けは、慣れているツールではなく必要なライフサイクル作業を基準に選ぶことで、よくある誤りを防ぎます。

:::predict チケットには、新規導入ノード、承認済みソフトウェア更新、別のプラットフォームから移行する VM、保守前の健全性レビューが含まれます。各ライフサイクル作業にどのツールを対応させますか。また、レビュー後にクラスターが変化した場合、どの証拠を更新する必要がありますか？
初期導入には Foundation または Foundation Central、対応するソフトウェアおよびファームウェア更新には LCM、ワークロード移行には Nutanix Move、クラスター健全性診断には NCC を使用します。健全性レビュー後の拡張、移行、その他の変更で環境が変わった場合は、次の作業に関係する証拠を更新します。完了済みのチェックが示すのは、その時点で選択されたチェックにより観測された状態であり、後の状態を保証するものではありません。
:::

:::warning よくある誤り
- **稼働中クラスターへのノード追加に Foundation を使用する。** 既存クラスターでは文書化された Prism 拡張ワークフローを使います。
- **LCM に表示されたすべての更新を直ちに適用する。** 互換性、依存関係、健全性、承認済みの保守計画を確認します。
- **NCC の成功を完全な準備完了保証とみなす。** 実行されたチェックと警告、その制限を確認します。
- **Move が業務アプリケーションを検証すると考える。** サービス動作を検証し、切り替えを承認するのはアプリケーション所有者です。
- **変更後の確認を省略する。** VM 状態、アラート、健全性、アプリケーションアクセスを変更計画と照合します。
:::

:::exam-lens 試験で注目する点
- Foundation を初期展開、LCM を更新、Move を移行、NCC を健全性確認に対応付けます。
- 初期展開と既存クラスター拡張を区別します。
- 変更適用の前に LCM のインベントリ、互換性確認、更新計画を行う理由を説明します。
- 健全性確認の出力を、確認が必要な運用上の証拠として解釈します。
:::

## まとめ

- Nutanix の各ツールは異なるライフサイクル作業を対象とします。
- Foundation は初期展開を支援し、既存クラスターの拡張には Prism のワークフローを使用します。
- LCM は対応するソフトウェアやファームウェアの更新をインベントリ化し、調整します。
- Nutanix Move はワークロード移行を整理し、アプリケーションチームがサービスを検証します。
- NCC はクラスター健全性を確認します。変更前に管理者が結果を解釈する必要があります。
