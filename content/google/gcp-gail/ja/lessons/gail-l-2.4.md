---
id: gail-l-2.4
exam: gcp-gail
lang: ja
title: "Gemini Enterprise Agent Platform で AI アプリケーションとエージェントを構築する"
summary: "開発者とチームが、Gemini Enterprise Agent Platform 上の Model Garden、Agent Studio、Agent Search、RAG Engine、Agent Development Kit、Agent Runtime をどのように使うかを解説します。"
---

## シナリオ

事前構築された社内アシスタントのパイロットを実施した後、あるエンジニアリング組織は、中核となる保険プラットフォーム向けに 2 つのカスタム AI 機能を構築する必要があります。1 つは、厳格な事実確認を伴って社内のポリシーマニュアルを照会する保険金請求のトリアージアシスタントです。もう 1 つは、リサーチ、データベースの検索、リスクの要約を専門のサブエージェントに委任する、マルチエージェントの引受システムです。チームの半数は、迅速なプロンプトのチューニングのためにビジュアルなキャンバスを好む一方、バックエンドのエンジニアは、CI/CD パイプライン、コンテナの制御、VPC Service Controls への準拠を備えた、標準の Python と Go のコードを求めています。プラットフォームアーキテクトとして、あなたは、**Gemini Enterprise Agent Platform** 内の開発者向けの構成要素が、モデルの選択から本番のランタイムまでどのように連携するかを示さなければなりません。

## 押さえておくべきこと

### Model Garden と Agent Studio：モデルの選択とプロンプトのプロトタイピング

**Gemini Enterprise Agent Platform** 上のすべてのカスタムの構築は、モデルの選択と、その指示の形成から始まります。

- **Model Garden** は、Google、パートナー、オープンソースのコミュニティからモデルを発見、テスト、カスタマイズ、デプロイするための中央のカタログとして機能します。モデルは、**Foundation models**（Agent Studio、API、または SDK を通じてカスタマイズ可能）、**Fine-tunable models**（カスタムのノートブックやパイプラインを通じてチューニング）、**Task-specific solutions**（ほとんどがすぐに使える事前構築されたモデル）に分類されます。チームは、タスク、コレクション、プロバイダー、機能で絞り込みができ、セキュリティスキャンの指標を確認し、審査済みのモデルだけにデプロイを制限するために組織ポリシーを適用できます。
- **Agent Studio** は、本番のコードに拡張する前に、モデルを発見し、システム指示を洗練させ、プロンプトを最適化するための、一元化されたワークスペースです。**Interactive canvas view**（ライブのコードプレビューと並んだ、2 ペインのビジュアルデザイン）、並べて比較できる自然言語によるプロンプトの改良、長いプロンプト向けの **summarized history minimap** とスラッシュコマンド、調整可能な思考レベル、構造化された出力の制御、カスタマイズ可能なセーフティフィルター、そして直接のグラウンディングの切り替え（**Google Search**、**Google Maps**、**RAG Engine**、**Agent Search**、または **Elasticsearch**）を備えています。チームは、**Gemini 3.7 Flash**、低レイテンシーの画像生成のための **Nano Banana 2**、動画のための **Veo 3.1** などのモデルでプロトタイプを作成できます。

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
INSURANCE CUSTOM AI BUILD ARCHITECTURE

Project A: Claims-Triage Assistant (Rapid Prompt + Verified RAG)
  1. Model selection: vet Gemini 3.7 Flash in Model Garden under org policy.
  2. Prototyping: refine system instructions and side-by-side variants in Agent Studio.
  3. Grounding: ingest policy manuals with Document layout parser into RAG Engine
     (Top-K Similarity = 20) and verify claims with Check grounding API.

Project B: Multi-Agent Underwriting System (Custom Code + Managed Scale)
  1. Orchestration: write specialized research, DB lookup, and summary agents in ADK (Python).
  2. Data tools: connect AlloyDB/Cloud SQL and Vector Search; enable A2A interoperability.
  3. Deployment: scaffold with Agents CLI (Terraform + Cloud Build CI/CD), deploy to
     Agent Runtime with VPC-SC, IAM, Sessions, Memory Bank, and Cloud Trace telemetry.
```

両方のチームは、同じ統制されたプラットフォーム上で作業しながら、それぞれの問題が必要とする正確な抽象度を使います。保険金請求のトリアージには、ビジュアルなプロンプトと厳格な RAG の検証を、引受にはフルのマルチエージェントのソフトウェアエンジニアリングを使います。

## よくある落とし穴

- **厳格な事実確認が必要なときに、生のモデルプロンプトを使うこと。** 影響の大きい保険金請求や、ポリシーに関する回答では、**RAG Engine** または **Agent Search** を **Check grounding API** と組み合わせ、ユーザーが見る前に、記述が取得されたチャンクに照らして確認されるようにしてください。
- **生の VM の上で、エージェントのインフラストラクチャを一から作り直すこと。** **Agent Runtime** は、スケーリング、コンテナのビルド、**VPC-SC**、**IAM**、セッション、メモリバンクを初めから扱うため、エンジニアはエージェントのロジックに集中できます。
- **ADK によってチームが 1 つのプログラミング言語やフレームワークに縛られると考えること。** ADK は Python、TypeScript、Go、Java をサポートし、**Agent Runtime** は LangChain、LangGraph、AG2、LlamaIndex のマネージドの SDK テンプレートと、CrewAI や独自のフレームワーク向けのカスタムコンテナも提供します。
- **完全なオーケストレーションのコードを書く前に、Agent Studio を飛ばすこと。** **Agent Studio** の 2 ペインのキャンバス、プロンプトの比較、グラウンディングの切り替えを使うと、カスタムのコードに投資する前に、指示の欠陥やセーフティフィルターの問題を見つけられます。
- **本番のライフサイクルのツールを見落とすこと。** エージェントのデプロイは最初のステップにすぎません。**Agents CLI** を Terraform、Cloud Build、Cloud Trace、Agent Platform のオブザーバビリティのトレースと組み合わせて使い、本番のエージェントをテスト可能で監査可能な状態に保ちましょう。

## 試験のポイント

- **Agent Platform** の各構築ツールの明確な役割を知る。**Model Garden**（モデルの発見、スキャン、組織ポリシー）、**Agent Studio**（ビジュアルなキャンバス、プロンプトの改良、グラウンディングの切り替え）、**Agent Search**（マネージドの RAG 検索）、**RAG Engine**（コーパスと Top-K Similarity を備えたマネージドのコンテキストフレームワーク）、**ADK**（多言語のオープンソースのマルチエージェントフレームワーク）、**Agent Runtime**（マネージドのコンテナ化された実行）。
- RAG のコンポーネント API を自由に組み合わせる仕組みを理解する。**Grounding generation API**、**Document layout parser**、**Vector Search**、**Check grounding API**。
- **Agent Runtime** のフレームワークのサポートレベル（ADK の **フルインテグレーション**、LangChain/LangGraph/AG2/LlamaIndex の **SDK 統合**、CrewAI/カスタムの **カスタムテンプレート**）、**A2A** の相互運用性、**Agents CLI** による本番の自動化（Terraform、Cloud Build、Cloud Trace）を認識する。
- ビジネス要件をビルドの選択に結び付ける。より速いローコードのグラウンディングには **Agent Studio** と **Agent Search** または **RAG Engine** を、カスタムのマルチエージェントのワークフローには **ADK** と **Agent Runtime** を選ぶ。

## まとめ

- **Gemini Enterprise Agent Platform** は、**Model Garden**、**Agent Studio**、RAG と検索のサービス、**ADK**、**Agent Runtime** にまたがる、エンドツーエンドの開発者向けのスタックを提供します。
- **Model Garden** は、セキュリティスキャンと組織ポリシーとともに、Google、パートナー、オープンモデルを一元化します。一方、**Agent Studio** は、ビジュアルなプロンプト設計と並べての比較テストを加速します。
- チームは、必要な RAG のカスタマイズの度合いに応じて、事前構築された **Agent Search**、**RAG Engine**、または組み合わせ可能な API（**Grounding generation API**、**Document layout parser**、**Vector Search**、**Check grounding API**）のどれかを選びます。
- **Agent Development Kit（ADK）** は、Python、TypeScript、Go、Java にわたるマルチエージェントのワークフローに、ソフトウェアエンジニアリングの実践をもたらします。
- **Agent Runtime** と **Agents CLI** は、インフラストラクチャのひな形を用意することなく、コンテナ化されたエージェントを本番でデプロイし、保護し（**VPC-SC**、**IAM**）、接続し（**A2A**）、監視します。
