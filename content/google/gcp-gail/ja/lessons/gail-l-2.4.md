---
id: gail-l-2.4
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-2.4
lang: ja
title: Gemini Enterprise Agent Platform で AI アプリケーションとエージェントを構築する
summary: 開発者とチームが、Gemini Enterprise Agent Platform 上の Model Garden、Agent Studio、Agent Search、RAG Engine、Agent Development Kit、Agent Runtime をどのように使うかを解説します。
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
  title: Gemini Enterprise Agent Platform
  checked: 2026-12-06
  expect:
  - Agent Development Kit
  - RAG Engine
  - Vector Search
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/agent-studio
  title: Agent Studio overview
  checked: 2026-12-17
  expect:
  - export snippets using View Code
  - test responses across up to two models
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/adk
  title: ADK
  checked: 2026-12-06
  expect:
  - workflow agents
  - dynamic routing
  - multi-agent architectures
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/runtime
  title: Agent Runtime
  checked: 2026-12-06
  expect:
  - Agent Runtime
  - Agents CLI
  - Agent2Agent open protocol
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/ground-responses-using-rag
  title: Ground responses using RAG
  checked: 2026-12-06
  expect:
  - Document layout parser
  - Check grounding API
  - Top-K Similarity
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-garden/explore-models
  title: Overview of Model Garden
  checked: 2026-12-06
  expect:
  - Foundation models
  - Fine-tunable models
  - Task-specific solutions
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
事前構築された社内アシスタントのパイロットを実施した後、あるエンジニアリング組織は、中核となる保険プラットフォーム向けに 2 つのカスタム AI 機能を構築する必要があります。1 つは、厳格な事実確認を伴って社内のポリシーマニュアルを照会する保険金請求のトリアージアシスタントです。もう 1 つは、リサーチ、データベースの検索、リスクの要約を専門のサブエージェントに委任する、マルチエージェントの引受システムです。チームの半数は、迅速なプロンプトのチューニングのためにビジュアルなキャンバスを好む一方、バックエンドのエンジニアは、CI/CD パイプライン、コンテナの制御、VPC Service Controls への準拠を備えた、標準の Python と Go のコードを求めています。プラットフォームアーキテクトとして、あなたは、**Gemini Enterprise Agent Platform** 内の開発者向けの構成要素が、モデルの選択から本番のランタイムまでどのように連携するかを示さなければなりません。
:::

## 押さえておくべきこと

### Model Garden と Agent Studio：モデルの選択とプロンプトのプロトタイピング

**Gemini Enterprise Agent Platform** 上のすべてのカスタムの構築は、モデルの選択と、その指示の形成から始まります。

- **Model Garden** は、Google、パートナー、オープンソースのコミュニティからモデルを発見、テスト、カスタマイズ、デプロイするための中央のカタログとして機能します。モデルは、**Foundation models**（Agent Studio、API、または SDK を通じてカスタマイズ可能）、**Fine-tunable models**（カスタムのノートブックやパイプラインを通じてチューニング）、**Task-specific solutions**（ほとんどがすぐに使える事前構築されたモデル）に分類されます。チームは、タスク、コレクション、プロバイダー、機能で絞り込みができ、セキュリティスキャンの指標を確認し、審査済みのモデルだけにデプロイを制限するために組織ポリシーを適用できます。
- **Agent Studio** では、本番コードを書く前にプロンプトを試せます。Configure でシステム指示と安全フィルタを設定し、Improve prompt で指示を調整します。Compare models で同じ入力を 2 つのモデルに送信し、回答が期待した根拠に基づくかを確認します。グラウンディングの情報源には Google Search や RAG Engine の社内資料を指定できます。View Code でコード スニペットを取得します。

### グラウンディングと RAG のオプション：Agent Search、RAG Engine、コンポーネント API

事前構築された社内検索では不十分な場合、Agent Platform は、マネージドの検索から組み合わせ可能な RAG API までの幅広い選択肢を提供します。

- **Agent Search による事前構築された検索。** **Agent Search**（**Agent Search on Gemini Enterprise Agent Platform Builder API** 経由）は、データストア全体に対する Google がマネージドする検索エンジンを提供します。**Agent Studio** で **Agent Search** を選択すると、開発者は最小限のセットアップで、プロンプトをデータストアのパスに直接バインドできます。
- **RAG Engine によるマネージドのコンテキストフレームワーク。** **RAG Engine** は、コンテキストを拡張したアプリケーション向けのマネージドのデータフレームワークとして、プライベートな企業データを LLM に接続し、ハルシネーションを減らして回答の精度を高めます。**Agent Studio** では、開発者は **RAG Engine** を選択し、コーパスを選び、**Top-K Similarity**（既定値は `20`）などの取得パラメータを調整します。
- **RAG のコンポーネント API を自由に組み合わせる。** RAG のライフサイクルを細かく制御する必要があるチームは、個々のサービスを組み立てることができます。**Grounding generation API**（モデルを取得プロバイダーに接続）、**Document layout parser**（ドキュメントを理解するために Document AI と Gemini を組み合わせる）、**Gemini Enterprise Agent Platform Vector Search**（自動チューニングされたベクトルデータベースのストレージと類似性検索）、**Check grounding API**（エンドユーザーに回答を返す前に、生成された RAG の出力を取得された事実と照合する）です。

### ADK によるカスタムのマルチエージェントのオーケストレーション

ワークフローが、単一のプロンプトではなく、ツールの呼び出し、委任、または決定的なビジネスルールを必要とする場合、開発者は **Agent Development Kit（ADK）** を使います。ADK は、オープンソースでモジュール式、モデルに依存しないフレームワークであり、**Python**、**TypeScript**、**Go**、**Java** で利用でき、複雑な AI エージェントの構築を標準的なソフトウェア開発のように感じさせます。

ADK の主な機能は次のとおりです。

- **柔軟なオーケストレーション。** **workflow agents** で構築された予測可能なパイプラインと、適応的な振る舞いのためにエージェントが調整する **dynamic routing** を組み合わせます。
- **ネイティブのマルチエージェントアーキテクチャ。** 協調してサブタスクを委任する、専門のエージェントのチームを組み立てます。
- **ツールのエコシステムと評価。** サードパーティのアプリケーションとカスタムのコードを統合し、**Agent Runtime**、**Cloud Run**、または **Google Kubernetes Engine** にローカルまたはグローバルにデプロイする前に、組み込みとパートナーの評価ツールでエージェントの実行の軌跡をテストします。

### Agent Runtime でのデプロイ、拡張、ガバナンス

構築が完了すると、エージェントにはマネージドの実行、セッションの状態、メモリ、エンタープライズのセキュリティが必要になります。**Agent Runtime**（レガシー API では `ReasoningEngine` という名前で、Agent Platform SDK v2.0.1 では `google-cloud-agentplatform` の下で、`client.runtimes`、`client.sessions`、`client.sandboxes`、`client.memory_banks` を通じて公開されます）は、基盤となるインフラストラクチャを抽象化する、完全にマネージドで独自の考えを持ったランタイムを提供します。

開発者は、ランタイムの契約に適合する、任意のコンテナ化されたエージェントをデプロイできます（Artifact Registry のイメージ、Dockerfile、またはビルド時の依存関係のスクリプトから）。文書化されたフレームワークのサポートレベルは 3 つです。

| フレームワークのサポートレベル | サポートされるツールとフレームワーク | デプロイのパス |
|---|---|---|
| **フルインテグレーション** | **Agent Development Kit（ADK）** | `adk`（Python）と `adkgo`（Go）の CLI を通じて、ADK、Agent Runtime、Google Cloud をまたぐネイティブ統合 |
| **Agent Platform SDK の統合** | **LangChain**、**LangGraph**、**AG2**、**LlamaIndex** | Agent Platform SDK とドキュメントにおける、マネージドのフレームワークのテンプレート |
| **カスタムテンプレート** | **CrewAI** およびカスタムのフレームワーク | Agent Runtime の契約を満たすように、カスタムのコンテナテンプレートを適応させる |

Agent Runtime は、**VPC-SC** への準拠、**IAM** による認証、関数呼び出し、そして **Agent2Agent（A2A）** のオープンプロトコル（プレビュー）をサポートするため、さまざまなフレームワークで構築されたエージェントが相互に連携できます。本番への提供のために、統合された **Agents CLI** は、事前構築された ReAct、RAG、マルチエージェントのテンプレート、インタラクティブなプレイグラウンド、自動化された **Terraform** のインフラストラクチャ、**Cloud Build** の CI/CD パイプライン、組み込みの **Cloud Trace** と **Cloud Logging** のオブザーバビリティを提供します。**Agent Runtime** と並んで、より広いプラットフォームは、状態、再利用可能なスキル、規模に応じたトラフィックのガバナンスを管理するために、**Agent Platform Sessions**、**Agent Platform Memory Bank**、**Skill Registry**、**Agent Garden**、**Managed Agents API**、**Agent Gateway** を加えています。

## 実際の仕組み

プラットフォームアーキテクトは、2 つの保険のエンジニアリングプロジェクトを、Agent Platform のビルドとランタイムのスタックに対応付けます。

```text
保険向け独自AI構築の構成

Project A: 保険請求の振り分け支援（迅速なプロンプト + 検証済みRAG）
  1. モデル選定: 組織ポリシーの下でModel GardenのGemini 3.7 Flashを審査する。
  2. 試作: Agent Studioでシステム指示と複数案を並べて改善する。
  3. 根拠付け: 文書レイアウトパーサーで規則の手引きをRAG Engineへ取り込み、
     Top-K Similarity = 20に設定してCheck grounding APIで回答根拠を検証する。

Project B: 複数エージェントによる引受システム（独自コード + 管理された拡張）
  1. 制御: ADK (Python)で調査、DB照会、要約を担当するエージェントを作成する。
  2. データ用ツール: AlloyDB/Cloud SQLとVector Searchを接続し、A2A相互運用を有効にする。
  3. 展開: Agents CLI (Terraform + Cloud Build CI/CD)でひな型を作成し、
     VPC-SC、IAM、Sessions、Memory Bank、Cloud Trace のテレメトリを備えたAgent Runtimeへ展開する。
```

両方のチームは、同じ統制されたプラットフォーム上で作業しながら、それぞれの問題が必要とする正確な抽象度を使います。保険金請求のトリアージには、ビジュアルなプロンプトと厳格な RAG の検証を、引受にはフルのマルチエージェントのソフトウェアエンジニアリングを使います。

:::predict アシスタントは正確なリリースノートを作成できます。次は変更申請も登録させたいと考えています。書き込み権限を与える前に何を実証すべきですか。
申請案を変更申請のスキーマと照合します。対象の変更について承認を求め、呼び出し元の権限を適用し、作成されたチケットを確認します。下書きの品質だけでは書き込みの許可を判断できません。
:::

```oca-lab
{
  "id": "gail-2.4-review",
  "type": "branch",
  "title": "変更申請を登録する",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "審査者が承認したのはステージング環境の変更です。現在の案は本番環境を指定しています。エージェントはどう対応しますか。",
      "choices": [
        {
          "label": "以前の承認を再利用する。",
          "verdict": "avoid",
          "outcome": "書き込みが承認範囲を超えます。",
          "explain": "対象環境も承認内容の一部です。"
        },
        {
          "label": "処理を止め、新しい対象について承認を求める。",
          "verdict": "best",
          "outcome": "本番環境は変更されません。",
          "explain": "元の承認はステージング環境に限られていました。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "承認済みの申請を送信後、応答がタイムアウトしました。次に何をしますか。",
      "choices": [
        {
          "label": "申請固有の参照番号で照会する。",
          "verdict": "best",
          "outcome": "作成済みのチケットを検出できます。",
          "explain": "タイムアウトだけでは書き込みの成否が分かりません。"
        },
        {
          "label": "新しい参照番号ですぐに再送する。",
          "verdict": "avoid",
          "outcome": "同じ変更に二件のチケットが作られるおそれがあります。",
          "explain": "参照番号を変えると重複を検出しにくくなります。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **厳格な事実確認が必要なときに、生のモデルプロンプトを使うこと。** 影響の大きい保険金請求や、ポリシーに関する回答では、**RAG Engine** または **Agent Search** を **Check grounding API** と組み合わせ、ユーザーが見る前に、記述が取得されたチャンクに照らして確認されるようにしてください。
- **生の VM の上で、エージェントのインフラストラクチャを一から作り直すこと。** **Agent Runtime** は、スケーリング、コンテナのビルド、**VPC-SC**、**IAM**、セッション、メモリバンクを初めから扱うため、エンジニアはエージェントのロジックに集中できます。
- **ADK によってチームが 1 つのプログラミング言語やフレームワークに縛られると考えること。** ADK は Python、TypeScript、Go、Java をサポートし、**Agent Runtime** は LangChain、LangGraph、AG2、LlamaIndex のマネージドの SDK テンプレートと、CrewAI や独自のフレームワーク向けのカスタムコンテナも提供します。
- **プロンプトのテストを省く。** Agent Studio で入力とグラウンディングの情報源をそろえて回答を比較します。ワークフローを組む前に、安全フィルタが正当な保険金請求を遮断しないか確認します。
- **本番のライフサイクルのツールを見落とすこと。** エージェントのデプロイは最初のステップにすぎません。**Agents CLI** を Terraform、Cloud Build、Cloud Trace、Agent Platform のオブザーバビリティのトレースと組み合わせて使い、本番のエージェントをテスト可能で監査可能な状態に保ちましょう。
:::

:::exam-lens 試験のポイント
- **Agent Platform** の各構築ツールの明確な役割を知る。**Model Garden**（モデルの発見、スキャン、組織ポリシー）、**Agent Studio**（モデルの比較、プロンプトの改良、グラウンディングの切り替え）、**Agent Search**（マネージドの RAG 検索）、**RAG Engine**（コーパスと Top-K Similarity を備えたマネージドのコンテキストフレームワーク）、**ADK**（多言語のオープンソースのマルチエージェントフレームワーク）、**Agent Runtime**（マネージドのコンテナ化された実行）。
- RAG のコンポーネント API を自由に組み合わせる仕組みを理解する。**Grounding generation API**、**Document layout parser**、**Vector Search**、**Check grounding API**。
- **Agent Runtime** のフレームワークのサポートレベル（ADK の **フルインテグレーション**、LangChain/LangGraph/AG2/LlamaIndex の **SDK 統合**、CrewAI/カスタムの **カスタムテンプレート**）、**A2A** の相互運用性、**Agents CLI** による本番の自動化（Terraform、Cloud Build、Cloud Trace）を認識する。
- ビジネス要件をビルドの選択に結び付ける。より速いローコードのグラウンディングには **Agent Studio** と **Agent Search** または **RAG Engine** を、カスタムのマルチエージェントのワークフローには **ADK** と **Agent Runtime** を選ぶ。
:::

## まとめ

- **Gemini Enterprise Agent Platform** は、**Model Garden**、**Agent Studio**、RAG と検索のサービス、**ADK**、**Agent Runtime** にまたがる、エンドツーエンドの開発者向けのスタックを提供します。
- **Model Garden** は、セキュリティスキャンと組織ポリシーとともに、Google、パートナー、オープンモデルを一元化します。一方、**Agent Studio** は、ビジュアルなプロンプト設計と並べての比較テストを加速します。
- チームは、必要な RAG のカスタマイズの度合いに応じて、事前構築された **Agent Search**、**RAG Engine**、または組み合わせ可能な API（**Grounding generation API**、**Document layout parser**、**Vector Search**、**Check grounding API**）のどれかを選びます。
- **Agent Development Kit（ADK）** は、Python、TypeScript、Go、Java にわたるマルチエージェントのワークフローに、ソフトウェアエンジニアリングの実践をもたらします。
- **Agent Runtime** と **Agents CLI** は、インフラストラクチャのひな形を用意することなく、コンテナ化されたエージェントを本番でデプロイし、保護し（**VPC-SC**、**IAM**）、接続し（**A2A**）、監視します。
