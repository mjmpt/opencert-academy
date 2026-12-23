---
id: pca-l-1.1b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.1]
lang: ja
title: "アーキテクトの視点でケーススタディを読む"
summary: "試験で使われるケーススタディの読み方を説明します。事業要件と技術要件、制約、既存環境を抜き出し、Google Cloudのサービスと設計上の選択に対応づける方法を扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/framework
    title: "Google Cloud Well-Architected Framework"
    checked: 2026-11-24
    expect: ["well-architected framework"]
  - url: https://cloud.google.com/architecture/framework/reliability
    title: "Well-Architected Framework: reliability pillar"
    checked: 2026-11-24
    expect: ["reliability"]
  - url: https://cloud.google.com/architecture/framework/security
    title: "Well-Architected Framework: security pillar"
    checked: 2026-11-24
    expect: ["security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 取締役会レビューで厳格な期限下のケーススタディ制約を評価する
受験者が試験画面を開くと、画面が2つに分かれています。片側には架空の会社について書かれた2ページの説明があり、もう片側には「患者記録の保存に最適なストレージオプションはどれか」といった問題が表示されています。Googleは、各試験に2つのケーススタディが含まれ、ケーススタディの問題が試験全体の20から30パーセントを占めると公表しています。4つのケーススタディ（Altostrat Media、Cymbal Retail、EHR Healthcare、KnightMotives Automotive）は試験ガイドで公開されているので、事前に学習できます。試されるのは本文を暗記することではありません。アーキテクトが顧客の依頼書を読むように、読めるかどうかが問われます。
:::

## ケーススタディから機能・技術・業務の手がかりを抽出する

### ケーススタディの構成

ケーススタディには、通常次の内容が書かれています。

- **会社概要**: 業種、規模、市場、事業の特徴。
- **ソリューションの構想**: 会社が何をしたいか（例: 生成AIでコンテンツをパーソナライズする、小売の業務を近代化する、ヘルスケアのプラットフォームをクラウドに移行する）。
- **既存の技術環境**: データセンター、データベース、アプリケーション、ネットワーク、現在のクラウド利用状況。
- **事業要件**: 成長、コスト、市場投入までの時間、顧客体験、コンプライアンス。
- **技術要件**: 可用性、レイテンシ、スケーラビリティ、セキュリティ、統合、データの扱い。
- **経営陣の発言**: CEOまたはCTOの見解。本当の優先順位がここに表れることがよくあります。

### 要件の抽出

メモを取りながら各ケーススタディを読み、表を作ります。列は、要件、種類（事業または技術）、根拠になる文、設計上の意味です。重要な言い回しは次のとおりです。

| 本文中の表現 | 考えられる設計上の意味 |
|---|---|
| 「運用の負荷を減らす」「小規模なIT チーム」 | マネージドサービスやサーバーレスサービス（Cloud Run、GKE Autopilot、Cloud SQL、BigQuery） |
| 「世界中のユーザー」「世界規模で低レイテンシ」 | グローバルロードバランシング、CDN、必要に応じたマルチリージョンのデータ |
| 「規制対象のデータ」「医療記録」「プライバシー法」 | データの所在地、CMEK、VPC Service Controls、監査ログ、アクセス制御 |
| 「変更できないレガシーアプリケーション」 | まずCompute EngineまたはGoogle Cloud VMware Engineへリホスト |
| 「季節的なピーク」 | オートスケーリング、マネージドインスタンスグループ、サーバーレス、キャパシティ計画 |
| 「生成AIを使う」「エージェント」 | Gemini Enterprise Agent Platform経由のGeminiモデル、Model Garden、会社のデータによるグラウンディング、Model Armor |
| 「大規模データセットの分析」 | BigQuery、Dataflow、Pub/Sub |
| 「リージョンが障害を起こしても稼働し続ける必要がある」 | テスト済みのフェイルオーバーを備えたマルチリージョン設計 |

### 制約と既存環境

制約は選択肢を絞り込みます。既存のライセンス、データセンターとの契約、チームのスキル、必要なオンプレミスシステム、予算上限、期限などです。既存環境からは、何と統合するか、何を移行するかが分かり、現実的な移行経路（まずリホストし、後でモダナイズする）が見えてくることがよくあります。

### チェックリストとしてのWell-Architected Framework

各ケーススタディについて、Frameworkの柱を順に確認します。オペレーショナルエクセレンス（どう運用するか）、セキュリティ（ID、データ保護、コンプライアンス）、信頼性（可用性と復旧）、コスト最適化、パフォーマンス最適化、サステナビリティです。良い回答は、明示された要件を満たし、本文が強調している柱に違反しません。

### ケーススタディの問題に答える

1. まず問題を読み、関連する要件をケーススタディの中から探す。
2. 明示された要件に反する選択肢を除外する（誤ったリージョン、「運用の手間を減らす」と書かれているのに非マネージドなもの、コンプライアンスで必要なのに暗号化を制御できないもの）。
3. 残った選択肢の中から、最もマネージドで、最もシンプルで、示された優先順位に最も合うものを選ぶ。
4. 技術的には可能だが過剰な選択肢に注意する（コスト削減が求められているのに、すべてをマルチリージョンにするなど）。

### ケーススタディごとの要件マップの作成

試験前に、公開されている4つのケーススタディそれぞれについて、1ページのマップを用意します。内容は、会社の主な目標、最も重要な要件3から5件、制約、現在のシステム、目標アーキテクチャのスケッチです。答えを左右しそうな表現（データ所在地のルール、少人数のチームなど）もメモしておきます。試験中は、ゼロから読み直す必要はなく、分割画面で細部を確認するだけで済みます。1つのケーススタディあたり数分を節約でき、段落の途中に隠れた要件を見落とすリスクも減ります。

マップを使って練習します。各要件について、魅力的に見えるが誤りである不正解の選択肢を1つ書き、なぜ誤りなのかを書きます。これは、ケーススタディの問題の多くが頼りにしている除外のステップを鍛えます。

```oca-lab
{
  "id": "pca-l-1-1b-case-tradeoff",
  "type": "branch",
  "title": "ケーススタディに合うアーキテクチャ判断を選ぶ",
  "prompt": "小売ケースで2大陸への迅速展開、在庫トランザクションの強一貫性、最小限の運用人員が求められています。",
  "trademark": "Google Cloud Professional Cloud Architect 試験ガイドに基づくブラウザシミュレーションラボです。Google Cloud および gcloud は Google LLC の商標です。OpenCert Academy は Google LLC と提携していません。",
  "start": "db",
  "nodes": {
    "db": {
      "prompt": "最小運用負荷でグローバル強一貫性を満たすDBはどれですか。",
      "choices": [
        {
          "label": "マルチリージョン構成のCloud Spanner",
          "next": "compute",
          "verdict": "best",
          "outcome": "マネージド運用でグローバルACID一貫性と水平拡張を実現",
          "explain": "Spannerはグローバル強一貫性と省運用の要件に合致します。"
        },
        {
          "label": "手動複製する自己管理PostgreSQL VM",
          "verdict": "avoid",
          "outcome": "運用負荷が高くスプリットブレインの危険がある",
          "explain": "最小運用人員の要件に反します。"
        }
      ]
    },
    "compute": {
      "prompt": "季節バーストのあるステートレス決済APIで運用負荷を最小化する実行環境はどれですか。",
      "choices": [
        {
          "label": "グローバル外部Application LB配下のCloud Run",
          "verdict": "best",
          "outcome": "ゼロスケールと低い運用負荷を両立",
          "explain": "サーバーレスコンテナはバースト型ステートレスAPIに最適です。"
        },
        {
          "label": "繁忙期ピークに合わせた固定Compute Engine VM",
          "verdict": "avoid",
          "outcome": "年間コストが無駄になりパッチ負荷も増える",
          "explain": "過剰な固定VMはコストと省運用目標に反します。"
        }
      ]
    }
  }
}
```

## Trace constraints directly to Google Cloud design choices

Take a short invented case in the same style (not one of Google's): "TerraFresh, a meal-kit company, runs its order system on two on-premises servers with MySQL. Marketing wants recommendations based on purchase history. The IT team has four people. Orders spike before holidays. Customer data must stay in the EU."

The architect's extraction:

| Requirement | Type | Design implication |
|---|---|---|
| Four-person IT team | Business / constraint | Prefer managed services |
| Holiday spikes | Technical | Autoscaling compute, managed database with read replicas |
| EU data residency | Compliance | EU regions only; organization policy to restrict resource locations |
| Recommendations from history | Business | BigQuery for analytics, a recommendation model or Gemini-based personalization |
| Existing MySQL | Existing environment | Migrate to Cloud SQL for MySQL with Database Migration Service |

A possible design: the web and API tier on Cloud Run in `europe-west1`, Cloud SQL for MySQL with high availability, order events published to Pub/Sub and loaded into BigQuery, recommendations computed in BigQuery and served through the API, and an organization policy that restricts resource locations to EU regions:

```bash
gcloud resource-manager org-policies allow \
  constraints/gcp.resourceLocations in:eu-locations \
  --organization=123456789012
```

「TerraFreshは、データベースサーバーのパッチ適用の手間を減らしたい。どうすべきか」という問題には、すぐに答えられます。MySQLをCompute Engine上で運用するのではなく、Cloud SQLへ移行することです。

「無停止」「データレジデンシー厳守」「既存メインフレーム」などの語句は、一見魅力的でも不適合な選択肢を即座に除外する鍵になります。

:::predict 少ない運用人員で複数リージョンへ迅速展開したいケーススタディでは、どのトレードオフが最重要ですか。
自己管理VMよりも運用負荷を最小化できるマネージド/サーバーレスサービス（Cloud Run、GKE Autopilot、Spanner、BigQuery）が有利です。
:::

:::warning ケーススタディの事実を無視した汎用構成図を提案しない
- **ケースの本文ではなく一般知識で答えること。** ケーススタディは優先順位を述べています。それを使ってください。
- **経営陣の発言を見落とすこと。** 2つの妥当な選択肢のどちらを選ぶかは、この発言が決めることがよくあります。
- **過剰設計。** 本文がコストやシンプルさを強調している場合、マルチリージョンや独自のソリューションは誤りです。
- **既存環境を無視すること。** 「変更できない」レガシーアプリケーションは、リファクタリングの回答を除外します。
- **コンプライアンスの語句を忘れること。** 「医療」「子ども」「カード情報」「主権」といった語は、保存、場所、アクセスの設計を変えます。
- **公開されたケーススタディを事前に読まないこと。** 試験中に初めて読むと時間を失います。
:::

:::exam-lens 選択肢を絞り込む決定的な表現をケーススタディから見抜く
- ケーススタディから、事業要件、技術要件、制約を抽出する。
- 重要な表現を、Google Cloudの設計上の選択に対応づける。
- Well-Architected Frameworkの柱を、回答を確認するチェックリストとして使う。
- 明示された要件を破る選択肢を除外し、最もシンプルなマネージドソリューションを選ぶ。

主なポイント:

- ケーススタディは、会社、ソリューションの構想、現在の環境、要件を説明している。
- 文ごとに、要件と設計上の意味に変換する。
- 制約と既存環境は、現実的な選択肢を絞り込む。
- Well-Architected Frameworkで、各回答を確認できる。
- 公開されている4つのケーススタディは、試験前に読んでおく。
:::
