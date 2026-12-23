---

id: cdl-l-1.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.2]
lang: ja
title: "クラウドのモデルとサービスモデル: プライベート、ハイブリッド、マルチクラウド、IaaS、PaaS、SaaS"
summary: "組織がプライベートクラウド、ハイブリッドクラウド、マルチクラウドのどれを選ぶのか、また IaaS、PaaS、SaaS が利用者と提供者の間で作業をどう分担するのかを説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-hybrid-cloud
    title: "What is hybrid cloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["hybrid cloud"]
  - url: https://cloud.google.com/learn/what-is-multicloud
    title: "What is multicloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["multicloud"]
  - url: https://cloud.google.com/learn/paas-vs-iaas-vs-saas
    title: "PaaS vs IaaS vs SaaS vs CaaS (Google Cloud)"
    checked: 2026-11-24
    expect: ["Infrastructure as a service", "Platform as a service", "Software as a service"]
  - url: https://cloud.google.com/learn/what-is-cloud-computing
    title: "What is cloud computing? (Google Cloud)"
    checked: 2026-11-24
    expect: ["cloud computing"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Encrypt Cloud Interconnect traffic", "HA VPN over Cloud Interconnect"]
  - url: https://cloud.google.com/sdk/gcloud/reference/compute/instances/describe
    title: "gcloud compute instances describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["describe a virtual machine instance"]
  - url: https://cloud.google.com/sdk/gcloud/reference/run/services/describe
    title: "gcloud run services describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["omitting metadata specific to this deployment and status info"]
  - url: https://cloud.google.com/run/docs/reference/rest/v1/namespaces.services
    title: "Cloud Run v1 Service resource (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["latestReadyRevisionName"]
  - url: https://cloud.google.com/run/docs/managing/revisions
    title: "Manage Cloud Run revisions (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["immutable revision"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "Cloud Run overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["fully managed application platform"]
  - url: https://cloud.google.com/compute/docs/reference/rest/v1/instances
    title: "Compute Engine v1 Instance resource (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["disks[].boot"]
  - url: https://cloud.google.com/run/docs/logging
    title: "Logging and viewing logs in Cloud Run (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Logs Explorer", "Cloud Run Revision"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 1つの病院グループが抱える3つの配置制約
地域の病院グループには3つのアーキテクチャ上の現実があります。1つ目は、規制審査が終わるまで電子カルテ (EHR) の主要データベースを自院のデータセンターに置く必要があることです。2つ目は、臨床分析チームがBigQueryとGoogle Cloud AIモデルで非識別化コホートを分析したいことです。3つ目は、予約基盤が別のパブリッククラウドで動く小規模クリニックチェーンを買収したことです。CIOは設計チケットを開きます。「当社の環境に当てはまるクラウドモデルを整理し、今後のワークロードごとに適切なサービスモデルを割り当ててください」
:::

## ワークロードの配置場所で見るクラウドモデル

クラウドアーキテクチャは2つの別の軸で整理します。**クラウド配置モデル**はインフラストラクチャが*どこで*動き、誰が共有するかを示します。**サービスモデル**はソフトウェアとハードウェアのどこまでを提供者が運用するかを示します。

- **プライベートクラウド**: 1つの組織専用のクラウド型インフラストラクチャです。オンプレミスまたはホスト施設で運用します。自動化とセルフサービスを使いつつ最大限の制御を得られますが、機器の設備投資、容量計画、パッチ適用は組織が担います。
- **ハイブリッドクラウド**: オンプレミスまたはプライベートクラウドと**パブリッククラウド**を組み合わせ、両方の環境からサービスを使います。EHR記録を院内に保ちながらGoogle Cloudでコピーを分析する病院は典型的な**ハイブリッド**構成です。
- **マルチクラウド**: **2つ以上のパブリッククラウドプロバイダー**のサービスを同時に使います。最適な機能の選択、地域規制への対応、単一ベンダー依存の回避、病院が買収したクリニックのような統合を目的に導入します。

| 配置モデル | ワークロードの場所 | よくある事業要因 | 主な運用上のトレードオフ |
|---|---|---|---|
| プライベートクラウド | 1組織専用 | 厳格なコンプライアンス、レガシー連携、安定負荷 | 容量、機器費、保守を社内で負担 |
| ハイブリッドクラウド | オンプレミスと接続したパブリッククラウド | 段階移行、地域内データ保存、ピーク対応 | 2環境のセキュリティ、監視、接続が必要 |
| マルチクラウド | 2つ以上のパブリッククラウド | 最適なツール、買収、ベンダー耐障害性 | より広いスキルとクラウド横断の統制 |

ハイブリッドとマルチクラウドは**相互排他的ではありません**。大規模な規制対象企業は両方を同時に使うことがあります。OCIコンテナイメージなどの標準やKubernetesなどのツールは移植性の向上に役立ちます。

## 制御と運用負荷のバランスを取るサービスモデル

サービスモデルは技術スタックの各層について、顧客とGoogle Cloudの責任を分けます。

- **Infrastructure as a service (IaaS)**: Googleは物理施設、ネットワーク機器、ストレージ、サーバー、仮想化を管理します。顧客はゲストOS、パッチ、ランタイム、アプリケーション、データを管理します (**Compute Engine** VMなど)。OSを細かく制御したい場合や、特定カーネルだけに対応するレガシー製品に使います。
- **Platform as a service (PaaS)**: Googleはプラットフォームとスケーリングを管理します。開発者はコードまたはコンテナイメージを提供し、**Cloud Run**や**App Engine**などを設定します。独自イメージを提供するチームは、そのイメージ内の依存関係を保守します。
- **Software as a service (SaaS)**: Googleはブラウザーから使える完成したアプリケーション (**Google Workspace**、**Looker**) を提供します。顧客はユーザーのプロビジョニング、アクセス方針、業務データを管理し、インフラ保守の大部分を手放します。

| スタックの層 | オンプレミス | IaaS | PaaS | SaaS |
|---|---|---|---|---|
| 業務データとユーザーアクセス | 顧客 | 顧客 | 顧客 | 顧客 |
| アプリコードとロジック | 顧客 | 顧客 | 顧客 | 提供者 |
| ホストOSまたはマネージドランタイム保守 | 顧客 | 顧客 | 提供者 | 提供者 |
| 仮想化、サーバー、ストレージ | 顧客 | 提供者 | 提供者 | 提供者 |
| 物理データセンターと電力 | 顧客 | 提供者 | 提供者 | 提供者 |

## Compute Engine VMとCloud Runサービスを調査

病院のシステムは2チームで運用しています。インフラチームはゲストOSへパッチを当てる前に放射線画像VMのブートディスクを特定する必要があります。アプリチームは紹介APIをCloud Runへデプロイしたばかりで、どのリビジョンがリクエストを処理するか確認します。両方の結果を変更チケットへ記録します。

この端末はGoogle公式コマンドを模しています。[Compute Engineインスタンスの確認](https://cloud.google.com/sdk/gcloud/reference/compute/instances/describe#EXAMPLES)と[Cloud Runサービスの確認](https://cloud.google.com/sdk/gcloud/reference/run/services/describe#EXAMPLES)を参照してください。リソース名、イメージ、出力はシミュレーションです。VMは`us-central1-a`ゾーン、Cloud Runサービスは`us-central1`リージョンにあります。各課題の**Hint**でプロジェクトと場所を含む完全なコマンドを確認します。

'''
```oca-lab
{
  "id": "cdl-l-1-2-gcloud-service-responsibility",
  "type": "terminal",
  "title": "ブートディスクとトラフィックを処理するCloud Runリビジョンを特定",
  "prompt": "放射線画像VMを調査し、API設定をエクスポートして、どのリビジョンがトラフィックを受け取るか確認します。",
  "promptText": "cloud-review$",
  "hostTitle": "Google Cloud CLI",
  "envBadge": "Simulation",
  "welcome": "Google Cloud CLIのシミュレーションです。出力は一部省略されています。すべてのコマンドは読み取り専用です。",
  "helpText": "Hintで現在の課題に使う公式コマンドを表示します。ここで実行して模擬リソースを確認します。",
  "trademark": "Google Cloud、Compute Engine、Cloud RunはGoogle LLCの商標です。OpenCert Academyは独立した組織です。",
  "commands": {
    "gcloud compute instances describe radiology-viewer --project=oca-hospital-review --zone=us-central1-a --format=yaml": "disks:\n- boot: true\n  deviceName: radiology-viewer\n  mode: READ_WRITE\n  source: https://www.googleapis.com/compute/v1/projects/oca-hospital-review/zones/us-central1-a/disks/radiology-viewer\n  type: PERSISTENT\nname: radiology-viewer\nstatus: RUNNING",
    "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=export": "apiVersion: serving.knative.dev/v1\nkind: Service\nmetadata:\n  name: referrals-api\nspec:\n  template:\n    spec:\n      containers:\n      - image: us-central1-docker.pkg.dev/oca-hospital-review/apps/referrals-api:2026-12-23\n  traffic:\n  - latestRevision: true\n    percent: 100",
    "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=yaml": "apiVersion: serving.knative.dev/v1\nkind: Service\nmetadata:\n  name: referrals-api\nspec:\n  template:\n    spec:\n      containers:\n      - image: us-central1-docker.pkg.dev/oca-hospital-review/apps/referrals-api:2026-12-23\n  traffic:\n  - latestRevision: true\n    percent: 100\nstatus:\n  latestCreatedRevisionName: referrals-api-00007-j7m\n  latestReadyRevisionName: referrals-api-00006-z3t\n  traffic:\n  - percent: 100\n    revisionName: referrals-api-00006-z3t"
  },
  "tasks": [
    {
      "id": "identify-vm-boot-disk",
      "prompt": "us-central1-aのVMを調べ、boot: trueのディスクを特定します。",
      "hint": "gcloud compute instances describe radiology-viewer --project=oca-hospital-review --zone=us-central1-a --format=yaml",
      "accept": [
        "^gcloud\\s+compute\\s+instances\\s+describe\\s+radiology\\-viewer\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-zone=us\\-central1\\-a\\s+\\-\\-format=yaml$"
      ],
      "success": "radiology-viewer VMはRUNNINGです。同じ名前の永続ディスクがブートディスクです。"
    },
    {
      "id": "export-service-config",
      "prompt": "us-central1のCloud Runサービス設定をエクスポートし、設定されたイメージを確認します。",
      "hint": "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=export",
      "accept": [
        "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=export$"
      ],
      "success": "設定にはArtifact Registry内のreferrals-apiイメージが指定されています。"
    },
    {
      "id": "read-serving-revision",
      "prompt": "状態を含むCloud Runサービスを読み、最新作成リビジョンとトラフィックを受け取るリビジョンを比較します。",
      "hint": "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=yaml",
      "accept": [
        "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=yaml$"
      ],
      "success": "リビジョン00007が最も新しく作成されています。00006はReady状態で、引き続きトラフィックの100%を受け取っています。",
      "diagnostics": [
        {
          "match": "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=export$",
          "why": "export形式にはサービス状態が含まれません。Readyリビジョンとトラフィックを確認するには--format=yamlを使います。"
        }
      ]
    }
  ]
}
```

### 変更チケットに記録する内容

- **放射線画像VM。** `disks[].boot`フィールドでブートディスクを特定します。`status: RUNNING`はVMが稼働中であることを示します。保守を予定する前に、インフラチームがゲストOSのリリースと適用済みパッチを別途確認します。
- **API設定。** `spec.template.spec.containers[].image`に設定済みイメージが表示されます。エクスポートを変更審査に添付します。イメージ内の依存関係を更新する責任はアプリチームにあります。
- **APIトラフィック。** `status.latestCreatedRevisionName`は最新リビジョンを示します。`status.traffic`ではリクエストがまだ前のリビジョンへ届いていることが分かります。[Logs Explorer](https://cloud.google.com/run/docs/logging#viewing-logs-cloud-logging)で**Cloud Run Revision**を選び、`referrals-api-00007-j7m`で絞り込みます。変更を閉じる前に新しいリビジョンのイベントを確認します。

## 病院グループのワークロードを対応付ける

2つの軸を使うと、曖昧な議論を説明可能なポートフォリオへ変えられます。

```text
ワークロード                 配置モデル           サービスモデル             理由
---------------------------  -------------------  -------------------------  ------------------------------------
主要EHRデータベース          プライベート/オンプレ オンプレミス (維持)         規制審査中
コホート研究分析             ハイブリッド         PaaS (BigQuery)            非識別化コピーを照会
クリニック予約基盤           マルチクラウド       SaaS (買収した提供者)      買収時に引き継いだ
新しい患者ポータル           パブリッククラウド   PaaS (Cloud Run)           小規模チームに管理スケールを提供
旧式放射線画像               パブリッククラウド   IaaS (Compute Engine)      ベンダーが特定OSイメージのみ認定
スタッフのメールと文書       パブリッククラウド   SaaS (Workspace)           汎用業務でサーバー運用の価値がない
```

**サービスモデルの選択は後から変更できます。** 規制当局が承認した後、病院はEHRデータベースをマネージドサービスへ移行できます。さらに後で放射線画像サーバーをGKEまたはCloud Runのコンテナへ再設計し、OSパッチ作業を減らせます。

## モデル間のガバナンス、ID、コストのトレードオフ

単一のプライベートデータセンターから**ハイブリッド**や**マルチクラウド**へ移ると、サーバーホスト以外の日常運用も変わります。

- **一貫したIDとアクセス**: オンプレミス、Google Cloud、別クラウドに別々のユーザーディレクトリがあると、孤立アカウントや監査漏れが発生します。シングルサインオン (SSO)を集中管理し、Cloud IAMでロールをフェデレーションすると、全環境で退職者のアクセスを一貫して外せます。
- **ネットワークとレイテンシ**: オンプレミスとクラウドVPCの間に接続を計画します。Cloud VPNはトラフィックを暗号化します。Cloud Interconnectはプライベート接続を提供しますが、暗号化は別途構成します。例としてHA VPN over Cloud Interconnectがあります。頻繁に通信するアプリ層は主要データベースの近くに置き、データセンター間の遅い往復を避けます。
- **スキルとツールの負荷**: 2つのパブリッククラウドを使うと、エンジニアは異なるIAM構文、課金ダッシュボード、監視画面、ネットワーク構成を理解する必要があります。共通コンテナ基盤とSQL標準を合意すると、環境をまたぐ作業が容易になります。ただし、各提供者固有のネットワークとIAMは別々にテストします。
- **共有責任の変化**: IaaSではパッチ予定、ホストファイアウォール、バックアップ訓練をオンプレミス同様に続けます。PaaSとSaaSでは設定管理、IAM最小権限、DLPルール、監査ログ監視へ運用の重点が移ります。

## プライベートクラウドが適する場面を評価

伸縮する需要、マネージドAI、グローバル展開にはパブリッククラウドが適しますが、**プライベートクラウド**も限定された状況では妥当です。国家主権法が外部ホスティングを禁じる場合、償却済み機器で安定した予測可能な負荷が動いている場合、隔離された工場内のリアルタイムシステムが極めて低いローカル遅延を要する場合などです。クラウド提供者が新しいリージョン境界、主権制御、エッジ機器を追加するため、前提は毎年見直します。例外ごとに責任者、コンプライアンス上の理由、再検討日を記録し、一時的なオンプレミス維持が放置された島になって分析、災害復旧、新しい患者サービスを遅らせないようにします。

中央のアーキテクチャカタログに各ワークロードの**サービスモデル階層**を記録すれば、経営層はエンジニア時間の使い道を把握できます。IaaS VMからマネージドPaaSやSaaSへ段階的に移ると、保守時間を機能提供へ回し、既定セキュリティを高め、予想外の停止を減らせます。

:::predict クリニックの管理者が「SaaSメールを買ったので、従業員が患者の表計算を公開したりフィッシングに引っかかったりした場合、Google Cloudに責任がある」と言います。正しいですか？
**いいえ。** SaaSを含むすべてのクラウドモデルで、ユーザーID、多要素認証、アクセス権、データ分類、外部共有方針は**顧客の責任**です。SaaSはハードウェアやパッチを任せますが、データガバナンスは移しません。
:::

:::warning 習慣でIaaSを選んだり、ハイブリッドとマルチクラウドを混同したりしない
Compute Engineへ移行してもゲストOSの保守はチームに残ります。マネージドコンテナで動かせるアプリにはCloud Runを検討し、アプリの依存関係の責任者を決めます。配置モデルでは、自社データセンターと1つのパブリッククラウドを接続した環境はハイブリッドです。複数のパブリッククラウドのサービスを使う環境がマルチクラウドです。
:::

:::exam-lens Cloud Digital Leaderがcdl-1.2で問う内容
ローカルデータ所在地、ピーク負荷、買収などの手掛かりから**プライベート**、**ハイブリッド**、**マルチクラウド**配置を区別します。**制御**と**運用負荷**のバランスで**IaaS**、**PaaS**、**SaaS**を選び、どのモデルでも**顧客データ、ユーザー、アクセス判断は顧客側に残る**ことを理解します。
:::
