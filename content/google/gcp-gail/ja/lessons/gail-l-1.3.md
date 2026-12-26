---
id: gail-l-1.3
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-1.3
lang: ja
title: 生成 AI のランドスケープの各レイヤー：Cloud TPU から Gemini Enterprise まで
summary: Google Cloud が AI インフラストラクチャ、基盤モデル、Gemini Enterprise Agent Platform、自律型エージェント、ビジネスアプリケーションをどのように分けているか、そして各レイヤーが企業の意思決定にとって何を意味するかを解説します。
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/tpu/docs/intro-to-tpu
  title: Introduction to Cloud TPU
  checked: 2026-12-06
  expect:
  - application-specific integrated circuits
  - on-chip high-bandwidth memory
  - 128x128 systolic array
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
  title: Gemini Enterprise Agent Platform
  checked: 2026-12-06
  expect:
  - enterprise-grade agents
  - Agent Development Kit
  - Agent Gateway
  - Agent Platform Memory Bank
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/agents
  title: Agents overview
  checked: 2026-12-06
  expect:
  - low-code development environment
  - Agent Runtime
  - Agent Registry
  - Cloud Observability
- url: https://docs.cloud.google.com/gemini/enterprise/docs
  title: What is Gemini Enterprise?
  checked: 2026-12-06
  expect:
  - intranet search, AI assistant
  - permissions-aware access
  - Agent Gallery
  - Gemini Notebook for business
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
ある製造コングロマリットは年次の AI 投資計画を最終調整しており、4 つの部門がそれぞれ正反対の方向に引っ張っています。機械学習研究チームは、大規模な推薦モデルをトレーニングするための専用アクセラレータクラスターを求めています。製品エンジニアリングチームは、社内の ERP API を呼び出すカスタムの多段階ワークフローを構築したいと考えています。セキュリティ部門は、ボットが社内の記録に触れる前に、単一の監査証跡とアクセス制御の基盤を求めています。一方、人事部門は、来月、コードを書かずに SharePoint、Jira、Confluence にまたがってポリシーを検索できるようにしたいと考えています。経営陣は、各チームが適切なレイヤーで購入または構築できるように、インフラストラクチャ、モデル、プラットフォーム、エージェント、アプリケーションを分けた明確なアーキテクチャの地図を必要としています。
:::

## 押さえておくべきこと

### レイヤー 1：インフラストラクチャ（CPU、GPU、Cloud TPU）

生成 AI のスタックの最下層には、コンピューティングインフラストラクチャがあります。Google Cloud では、組織は CPU、GPU、Cloud TPU の中からワークロードの計算要件に合うハードウェアを選びます。これらは Compute Engine、Google Kubernetes Engine（GKE）、Gemini Enterprise Agent Platform を通じて利用できます。

- **CPU。** 最大限の柔軟性を必要とする迅速なプロトタイピング、小規模なバッチサイズの単純または小型のモデル、多数のカスタム C++ TensorFlow 演算を伴うワークロード、またはホストの I/O やネットワーク帯域幅に制限されるタスクに最適です。
- **GPU。** 実効バッチサイズの大きい中規模から大規模のモデル、一部を CPU で実行しなければならないカスタムの PyTorch や JAX の演算を含むモデル、または Cloud TPU では利用できない TensorFlow 演算に適しています。
- **Cloud TPU。** Tensor Processing Unit は、Google が自社開発した、大規模な行列演算向けの特定用途向け集積回路（ASIC）です。TPU は、より大きなモデルとバッチサイズに対応するオンチップの広帯域メモリ（HBM）を備え、最小限のコード変更で接続されたスライス間にスケールし、加速線形代数（XLA）コンパイラを通じてグラフを 128x128 のシストリックアレイ行列演算ユニット（MXU）にコンパイルします。TPU は、メインのトレーニングループにカスタムの PyTorch や JAX 演算を含まない行列中心のモデル、数週間から数か月にわたるトレーニング、大きなバッチサイズ、ランキングや推薦システムにおける超大規模なエンベディングに優れています。

ビジネスリーダーにとっての含意は明確です。大規模なカスタムモデルをトレーニングまたは提供する場合を除き、ほとんどのチームは生の TPU スライスを直接プロビジョニングする必要はありません。マネージドの上位レイヤーがこのインフラストラクチャを自動的に利用します。

### レイヤー 2 と レイヤー 3：モデルと Gemini Enterprise Agent Platform

ハードウェアの上には、**モデルレイヤー** があります。これは、Google のモデル（Gemini、Veo、Lyria）、厳選されたサードパーティのパートナーモデル（Claude、Grok、Mistral など）、オープンウェイトモデル（Llama、DeepSeek、Mistral、Qwen など）にわたって、基盤となる機能を提供します。このレイヤーでモデルを選ぶことで、チームはニューラルネットワークを一から設計することなく、推論の深さ、モダリティ、レイテンシー、コストのトレードオフを検討できます。

**プラットフォームレイヤー** は、Gemini Enterprise Agent Platform です。生のモデルを本番ソフトウェアに変えます。Agent Platform は、ライフサイクル全体を 4 つの柱を中心に整理しています。

- **Build。** Model Garden（200 を超える基盤モデル）、RAG Engine、Vector Search、Agent Studio、Agent Garden、Agent Development Kit（ADK）を使って、システムを迅速に作成し、グラウンディングします。
- **Scale。** Agent Platform Sessions および、セッションをまたいだ継続性のための Agent Platform Memory Bank と並んで、マネージドのサーバーレスランタイム（Agent Engine / Agent Runtime）上でワークロードをデプロイします。
- **Govern。** Agent Gateway、IAM、セマンティックガバナンス、コンテンツセキュリティを使って、すべてのやり取りにわたるセキュリティとコンプライアンスを適用します。
- **Optimize。** オフライン評価、シミュレーション評価、オンラインモニタリング、プロンプトの最適化、トレース、トポロジービューを通じて、本番の品質を測定し、デバッグします。

プラットフォームレイヤーへの投資は、差別化につながらない基盤の手間を省きつつ、企業データ、モデルの選択、ガバナンスルールに対する完全な管理権を保持させてくれます。

### レイヤー 4：エージェントと企業のガバナンス

**エージェント** は、推論モデルと、ツール、メモリ、指示を組み合わせ、外部システムをまたいで多段階の企業タスクを完了させます。たとえば、サポートチケットの解決、見込み顧客の調査、経費ワークフローの自動化などです。Gemini Enterprise Agent Platform では、組織は技術的なスキルに応じて 3 つのエージェント開発の経路から選べます。

- **Agent Studio（ローコード）。** コードを書かずに、モデルの発見、プロンプトのテスト、ビジネス中心のエージェントの構築を行うためのビジュアルなワークスペースです。
- **Managed Agents API（マネージドコード）。** 実行時には Interactions API と組み合わせて使う、設定ベースで REST を優先した API です。マウントされたスキルとアーティファクトを備えた、マネージドのサンドボックス内の自律型エージェントのためのものです。
- **Agent Development Kit（ADK）（カスタムコード）。** 複雑なマルチエージェントのオーケストレーションを構築する開発者のための、モジュール式でモデルに依存しないフレームワークです。チームは、Agent Garden のプリビルトのサンプルから始めることもできます。また、CodeMender（コードのセキュリティパッチ適用）や Gemini Deep Research Agent などの専門的な Google のエージェントから始めることもできます。

重要なのは、エージェントのレイヤーには、マルチエージェント規模向けに構築された企業ガバナンスが含まれていることです。デプロイされたエージェントは Agent Registry に登録され、IAM で管理される、SPIFFE 形式の一意の Agent Identity を受け取り（OAuth 2.0 のユーザー委任によるツールアクセスは Agent Identity Auth Manager が処理します）、Model Armor の検査のために Agent Gateway を通じてトラフィックをルーティングします。App Design Center は、繰り返し利用できる安全なインフラストラクチャのテンプレートを提供します。一方、Cloud Observability（Cloud Trace、Cloud Logging、Cloud Monitoring、Topology）と Gen AI 評価サービスは、レイテンシー、トークンコスト、推論のトレースを監視します。

### レイヤー 5：アプリケーション（Gemini Enterprise）

スタックの最上位には、**アプリケーションレイヤー** があります。API や SDK よりも、すぐに生産性を高めたい日常的なナレッジワーカーのために作られています。Gemini Enterprise は、社内検索、AI アシスタント、エージェント型のプラットフォームであり、Confluence、Jira、Microsoft SharePoint、ServiceNow などのシステムへのプリビルトのコネクタを通じて、組織のデータを接続します。

Gemini Enterprise は、SSO と権限を考慮したアクセスによって組み込みの信頼性を備えた、単一のマルチモーダル検索インターフェースを提供します。また、Agent Gallery にすぐに使えるエージェント、カスタマイズ可能な RAG アシスタントを備えています。従業員はまた、Gemini Enterprise と並んでビジネス向けの Gemini Notebook を使い、メモを整理し、ソースを要約し、成果物を作成します。Gemini Enterprise は、Business、Standard、Plus、Pay-as-you-go、Frontline の各エディションで提供され、3 つの管理画面と統合されています。Agent Platform（ポリシー、ゲートウェイ、オブザーバビリティ用）、Gemini Enterprise Admin（ライセンス、コネクタ、ユーザー権限用）、Google Workspace 管理コンソール（Workspace ドメインのポリシーと監査ログ用）です。

| ランドスケープのレイヤー | 主要な Google Cloud の提供物 | 主なユーザーまたはチーム | 主要なビジネス上の判断 |
|---|---|---|---|
| インフラストラクチャ | Cloud TPU、GPU、CPU（Compute Engine、GKE） | ML プラットフォームとシステムエンジニア | 生のコンピューティングコスト、バッチサイズ、トレーニング速度を最適化する |
| モデル | Gemini、Veo、Lyria、Claude、Mistral、Llama、Qwen | AI 開発者とデータサイエンティスト | モダリティ、推論の深さ、トークン単価のバランスを取る |
| プラットフォーム | Gemini Enterprise Agent Platform（RAG Engine、Vector Search、Model Garden） | アプリエンジニアリングと MLOps のチーム | カスタム AI システムを構築、拡張、ガバナンス、最適化する |
| エージェント | Agent Studio、ADK、Managed Agents API、Agent Runtime、Agent Gateway | プロコードの開発者とローコードのビルダー | ID、ツール、ガードレールを使って多段階のタスクを自動化する |
| アプリケーション | Gemini Enterprise、Agent Gallery、ビジネス向け Gemini Notebook | すべてのナレッジワーカーとビジネス管理者 | すぐに使える検索、チャット、プリビルトのエージェントを素早く導入する |

## 実際の仕組み

製造コングロマリットは、各部門の要求を、スタックの適切な最上位レイヤーに対応付け、不要なカスタムインフラストラクチャの作業を避けます。

```text
製造業の要件と技術層の対応表

要望 1: SharePoint、Jira、Confluence を横断する人事規則の検索（期間は 1 か月）
  層: アプリケーション（Gemini Enterprise）
  対応: 既存のコネクタ、SSO、権限を反映する検索、Agent Gallery を有効化。
  理由: 独自のコードが不要で、Gemini Enterprise Admin から管理できる。

要望 2: 社内 API を呼び出して ERP の例外注文を処理するワークフロー
  層: エージェントとプラットフォーム（Gemini Enterprise Agent Platform）
  対応: ADK で構築するか Agent Studio で試作し、Agent Runtime に展開。
  理由: SPIFFE Agent Identity を割り当て、Agent Gateway と Model Armor を経由できる。

要望 3: マネージド基盤モデルを使う文書要約サービス
  層: モデルとプラットフォーム（MaaS と RAG Engine）
  対応: Gemini API を呼び出し、Cloud Observability のトレースと生成 AI 評価を利用。
  理由: VM やアクセラレータのクラスタを管理する必要がない。

要望 4: ランキング用の巨大な埋め込みを数週間かけて学習
  層: インフラストラクチャ（GKE または Agent Platform 経由の Cloud TPU）
  対応: 静的なテンソル形状（128/8 の倍数）で Cloud TPU スライスを利用。
  理由: 大規模バッチで行列計算の多い処理は TPU の HBM と MXU の設計に合う。
```

人事の要求をアプリケーションレイヤーに配置し、Cloud TPU を大規模なランキングモデルのためだけに厳密に確保することで、同社は迅速なビジネス上の成果を届けると同時に、ハードウェアのチューニングが重要な箇所に、限られたエンジニアリングの時間を集中させています。

:::predict 工場には計算資源と検証済みモデルがあります。担当者は今もモデルの画面から作業指示システムに結果を転記しています。どの投資が遅延の解消に役立ちますか。
アプリケーション連携と承認処理に予算を割きます。試験導入の前後で作業指示一件の所要時間を測ります。推論だけを速くしても転記は残ります。
:::

```oca-lab
{
  "id": "gail-1.3-review",
  "type": "branch",
  "title": "工場で時間がかかる工程を特定する",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "推論は二秒ですが、監督者は毎回四分かけて結果を入力し直します。どの試験がこの遅延に対応しますか。",
      "choices": [
        {
          "label": "確認用の作業指示案に結果を自動入力する。",
          "verdict": "best",
          "outcome": "監督者は入力済みの記録を確認できます。",
          "explain": "指示案の作成で、計測した転記時間を短縮できます。",
          "next": "second"
        },
        {
          "label": "より高速なアクセラレータを買う。",
          "verdict": "avoid",
          "outcome": "再入力には依然として四分かかります。",
          "explain": "計算に使うのは全工程のうちわずか数秒です。"
        }
      ]
    },
    "second": {
      "prompt": "指示案で時間は短縮しましたが、機械名を間違えることがあります。どの条件で送信を止めますか。",
      "choices": [
        {
          "label": "選択した設備台帳の記録との一致を必須にする。",
          "verdict": "best",
          "outcome": "不一致なら修正まで送信が止まります。",
          "explain": "設備の識別子によって作業先が決まります。"
        },
        {
          "label": "機械の説明が自然なら受け入れる。",
          "verdict": "avoid",
          "outcome": "もっともらしい指示案が別の班に届くおそれがあります。",
          "explain": "文章が自然でも対象の設備が正しいとは限りません。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **アプリケーションで足りる場面で、インフラストラクチャレイヤーから積み上げること。** 標準的な社内検索のために GPU や TPU のクラスターをプロビジョニングすると、Gemini Enterprise にはプリビルトの SaaS コネクタと権限を考慮したアクセスが最初から備わっているため、数か月を無駄にします。
- **Cloud TPU でカスタムの Python ループや動的な形状を実行すること。** XLA コンパイラは、最初のバッチのためにグラフを実行時にコンパイルし、128 の倍数に揃っていない次元をパディングするため、動的なテンソル形状や分岐ロジックは TPU の効率を下げます。
- **共有のサービスアカウントでエージェントをデプロイすること。** 汎用的な共有の認証情報を使うと、データに対して誰が行動したかが分からなくなります。各エージェントに IAM 内の一意の Agent Identity を割り当て、呼び出しを Agent Gateway を通じてルーティングしましょう。
- **モデルの選択をプラットフォーム全体だと考えること。** 生のモデル API には、Agent Platform のサービスと組み合わせない限り、企業向けの RAG、セッションメモリ、オブザーバビリティのトレース、ポリシーの適用がありません。
- **管理画面の分離を見落とすこと。** プラットフォームのセキュリティチームは Agent Platform で Agent Gateway と IAM を管理しますが、ワークスペースとコネクタの権限は Gemini Enterprise Admin と Google Workspace 管理コンソールにあります。
:::

:::exam-lens 試験のポイント
- 生成 AI のランドスケープの 5 つのレイヤー（インフラストラクチャ、モデル、プラットフォーム、エージェント、アプリケーション）と、各レイヤーで購入するか構築するかのビジネス上の価値を理解する。
- CPU、GPU、Cloud TPU（ASIC、HBM、XLA コンパイラ、128x128 の MXU、行列中心の大バッチトレーニング）を比較し、どのワークロードにどれが適するかを知る。
- Gemini Enterprise Agent Platform の 4 つの柱（Build、Scale、Govern、Optimize）と、3 つのエージェントの経路（Agent Studio、Managed Agents API、ADK）を認識する。
- Agent Registry、Agent Identity、Agent Gateway、Model Armor、Cloud Observability が、企業のエージェントをどのようにガバナンスするかを理解する。
- Gemini Enterprise を、社内検索、プリビルトの SaaS コネクタ、権限を考慮したアクセス、Agent Gallery、ビジネス向け Gemini Notebook を提供する、エンドユーザー向けのアプリケーションレイヤーとして把握する。
:::

## まとめ

- 生成 AI のランドスケープは、インフラストラクチャ、モデル、プラットフォーム、エージェント、アプリケーションの 5 つのレイヤーにまたがり、組織は適切な抽象度で機能を採用できます。
- Cloud TPU は、カスタム ASIC、HBM、XLA コンパイルを使い、大規模で行列中心のトレーニングと超大規模なエンベディングのワークロードを加速します。一方、GPU と CPU は、カスタムの演算や小規模なプロトタイプを担当します。
- Gemini Enterprise Agent Platform は、ファーストパーティ、パートナー、オープンモデルを、Build、Scale、Govern、Optimize の柱を通じて、企業データとガバナンスに接続します。
- エージェントのレイヤーは、Agent Identity、Agent Registry、Agent Gateway によって保護された、ローコード（Agent Studio）、マネージドコード（Managed Agents API）、プロコード（ADK）の構築をサポートします。
- Gemini Enterprise は、SaaS ツール全体にわたる権限を考慮した検索、Agent Gallery のアシスタント、ビジネス向け Gemini Notebook を通じて、アプリケーションレイヤーで即座に価値を提供します。
