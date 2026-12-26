---
id: gail-l-2.1
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-2.1
lang: ja
title: 生成 AI における Google Cloud の強み：ガバナンス、オープン性、インフラストラクチャ、ローコードのアクセス
summary: Gemini Enterprise Agent Platform、Model Garden、Cloud TPU、AI Hypercomputer、ローコードツールが、企業の AI 導入をどのように支えるかを解説します。
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-garden/explore-models
  title: Overview of Model Garden
  checked: 2026-12-06
  expect:
  - Model security scanning
  - Control access to specific models
- url: https://docs.cloud.google.com/tpu/docs/intro-to-tpu
  title: Introduction to Cloud TPU
  checked: 2026-12-06
  expect:
  - Tensor Processing Units
  - high-bandwidth memory
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
  title: Gemini Enterprise Agent Platform
  checked: 2026-12-06
  expect:
  - Low-code canvas
  - Agent Gateway
  - Partner models
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/responsible-ai
  title: Responsible AI
  checked: 2026-12-06
  expect:
  - built-in content filtering
  - safety attribute scoring
- url: https://docs.cloud.google.com/docs/ai-ml
  title: AI and ML
  checked: 2026-12-06
  expect:
  - AI Hypercomputer
  - Colab Enterprise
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
四半期ごとのクラウド運営委員会の会議で、あるグローバル保険会社は、生成 AI の取り組みを孤立した実験から、全社で共有される標準へと移行させたいと考えています。3 つのグループがそれぞれ相反する要求を持っています。情報セキュリティの責任者は、製品チームが公開リポジトリから審査されていないオープンウェイトをダウンロードし、レビューを迂回していることを懸念しています。財務およびインフラストラクチャの責任者は、1 つのモデルベンダーに会社をロックインすることなく、大規模なトレーニングと提供ジョブのスケーリングを予測可能にしたいと考えています。一方、オペレーションのアナリストは、小さなワークフローの要求のたびに、なぜ Python エンジニアリングのスプリントを何か月も待たなければならないのかを問うています。クラウド戦略のリーダーとして、あなたは Google Cloud が、単一のプラットフォーム上で、企業としての準備、モデルのオープン性、専用の AI インフラストラクチャ、より広いチームのアクセスにどのように対応しているかを説明する必要があります。
:::

## 押さえておくべきこと

### 企業としての準備：セキュリティ、ガバナンス、責任ある AI

チームがモデルやエージェントが企業のルールに従っていることを証明できないと、企業の導入は停滞します。**Gemini Enterprise Agent Platform**（略して **Agent Platform**）は、企業データに基づいた、企業向けグレードのエージェントを構築、拡張、ガバナンス、最適化するように作られています。ガバナンスは後から取り付けるのではなく、プラットフォームに組み込まれています。

- **アクセスとトラフィックの制御。** **Identity & IAM** は、Google Cloud IAM を通じてエージェントのアクセス制御と権限を管理します。一方、**Agent Gateway** は、エージェントのトラフィックのルーティング、保護、監視を行う中央のゲートウェイとして機能します。組織はまた、プロジェクトや組織全体でエージェントを安全に共有できます。さらに、**Agent Registry** は、Model Context Protocol（MCP）サーバー、ツール、AI エージェントを保存し、ガバナンスを適用します。
- **ポリシーとコンテンツの保護措置。** セマンティックガバナンスにより、管理者は安全で準拠したエージェントの動作のためのポリシーを設定でき、コンテンツセキュリティは入力と出力を監視してフィルタリングします。**Model Garden** は、組織、フォルダ、またはプロジェクトのレベルで **Model Garden 組織ポリシー** を追加し、管理者が審査済みのモデルを許可し、それ以外のすべてを拒否できるようにします。
- **モデルのセキュリティスキャン。** Google は、自社が提供する提供用およびチューニング用のコンテナをテストしてベンチマークを行い、コンテナのアーティファクトにアクティブな脆弱性スキャンを適用します。注目されているパートナーのサードパーティモデルは、真正性を確認するためにモデルのチェックポイントスキャンを受けます。HuggingFace Hub のモデルは、HuggingFace とそのサードパーティのスキャナーによって、マルウェア、pickle ファイル、Keras Lambda レイヤー、シークレットについてスキャンされます。安全でないモデルは Model Garden でのデプロイがブロックされ、疑わしいモデルや、リモートでのコード実行が可能なモデルは、デプロイ前にレビューのためにフラグが立てられます。
- **組み込みの責任ある AI のツール。** Agent Platform の生成 AI API は、Google の AI 原則を念頭に置いて構築されています。Vertex AI Studio は組み込みのコンテンツフィルタリングを提供し、生成 AI API にはセーフティ属性のスコアリングが含まれているため、チームはセーフティフィルターをテストし、リスク許容度に合った信頼度のしきい値を設定できます。Google Cloud はまた、不正使用の監視を実施し、顧客に利用規定（AUP）と生成 AI の禁止用途ポリシーに従うことを求めています。

### Model Garden によるオープンなアプローチ

企業がすべてのタスクに単一のモデルを求めることはまれです。高度な推論を行う顧客向けエージェント、高速な文書の要約、動画の生成、予算内のプライベートな分類器には、それぞれ異なる要件があります。Google Cloud は、**Model Garden** を通じてオープンなアプローチをサポートしています。これは AI と ML のモデルライブラリであり、一貫したデプロイのパターンと、モデルのチューニング、評価、提供のための組み込みの統合機能を備えて、Google、パートナー、オープンモデルを 1 か所にまとめています。

Model Garden はアセットを 3 つのカテゴリに整理しています。

- **基盤モデル。** チームが **Agent Studio**、Agent Platform API、または Agent Platform SDK を使ってチューニングやカスタマイズができる、事前トレーニング済みのマルチタスクの大規模モデルです。
- **ファインチューニング可能なモデル。** データサイエンスチームがカスタムのノートブックやパイプラインを使ってファインチューニングできるモデルです。
- **タスク固有のソリューション。** ほとんどがすぐに使える事前構築済みのモデルで、多くの場合、企業のデータでカスタマイズできます。

Agent Platform を通じて、組織は Google のモデル（**Gemini**（**Gemini 3.1 Pro** と **Gemini 3 Flash** を含む）、動画用の **Veo**（**Veo 3.1** を含む）、音楽と音声用の **Lyria**（**Lyria 3** を含む））、マネージド API として提供されるキュレーションされた **パートナーモデル**（**Claude**、**Grok**、**Mistral** を含む）、そして柔軟な提供オプションを持つ **オープンモデル**（**Llama**、**DeepSeek**、**Mistral**、**Qwen** を含む）から選べます。提供オプションは、Cloud TPU 上の Hex-LLM コンテナ、Cloud GPU 上の vLLM、PyTorch の推論向けの HuggingFace Deep Learning Containers にまたがり、チームはプラットフォームのワークフローを作り直すことなく、モデルや提供用のハードウェアを切り替えられます。

### AI に最適化されたインフラストラクチャ：Cloud TPU と AI Hypercomputer

モデルの品質と提供のレイテンシーは、基盤となるハードウェアに依存します。Google Cloud は **AI Hypercomputer** を提供しています。これは、システムレベルの共同設計を用いて、AI のトレーニング、チューニング、提供にわたる効率と生産性を高めるスーパーコンピューターのアーキテクチャです。シリコンのレイヤーでは、Google は **Tensor Processing Unit（TPU）** を開発しています。これは、機械学習のワークロードを加速するために設計された、自社開発の特定用途向け集積回路（ASIC）です。

TPU は大規模な行列演算のために作られており、チームがより大きなモデルとより大きなバッチサイズを実行できるように、オンチップの **高帯域幅メモリ（HBM）** を備えています。TPU はまた、スライスと呼ばれるグループに接続でき、コードの変更をほとんど、あるいはまったく必要とせずにワークロードをスケールできます。TPU で実行されるコードは、加速線形代数（**XLA**）コンパイラによって、128x128 のシストリックアレイ行列演算ユニット（MXU）向けの機械語にコンパイルされます。Cloud TPU は、Compute Engine、Google Kubernetes Engine、または Gemini Enterprise Agent Platform の中から直接、トレーニングとオンライン予測のために利用できます。

CPU、GPU、TPU のどれを選ぶかは、ワークロードの形状によって決まります。

| ハードウェア | 最適なワークロード | 避けるべき場合 |
|---|---|---|
| CPU | 最大限の柔軟性を必要とする迅速なプロトタイピング、単純または小規模なモデル、小さなバッチ、I/O に依存するワークロード、カスタムの C++ TensorFlow 演算 | 行列演算が重い大規模なトレーニング、または高スループットの提供 |
| GPU | 大きなバッチを伴う中規模から大規模のモデル、一部が CPU で実行されるカスタムの PyTorch や JAX 演算を含むモデル、TPU の TensorFlow 演算が利用できない場合 | TPU スライスの方がよくスケールする、数週間にわたる大規模な行列トレーニング |
| TPU | 行列演算が中心のモデル、数週間から数か月のトレーニング、大きなバッチを伴う大規模モデル、ランキングや推薦のための超大規模なエンベディング | トレーニングループ内での頻繁な分岐、要素ごとの演算、高精度の演算、動的なテンソル形状、またはカスタム演算 |

### チーム全体で使えるローコードおよびノーコードのツール

Google Cloud は、開発者向けの SDK と並んで、アナリスト、アプリケーションチーム、事業部門が使いやすいツールを提供することで、希少な ML の専門家への依存を減らしています。

- **ノーコードと事前構築されたオプション。** **Gemini Enterprise** は、社内検索、AI アシスタント、エージェント型のプラットフォームをすぐに提供します。**Agent Search** は、企業データに対して Google 品質の検索を提供します。一方、**Agent Garden** は事前構築済みのエージェントのライブラリを提供し、Model Garden の **タスク固有のソリューション** は、最小限のセットアップで動作します。
- **ローコードでの作成。** **Agent Studio** は、複雑なマルチエージェントの推論ループを設計し、プロンプトを改良し、モデルを視覚的にテストするための、ローコードのキャンバスを提供します。
- **事前トレーニング済みの API とマネージドノートブック。** チームは、**Document AI**、**Cloud Translation**、**Speech-to-Text**、**Text-to-Speech**、**Cloud Vision**、**Cloud Natural Language API** などの既製のサービスを呼び出せます。また、Google Cloud のセキュリティとコンプライアンスが組み込まれた、マネージドの **Colab Enterprise** と **Agent Platform Workbench** のノートブック内で共同作業することもできます。

## 実際の仕組み

運営委員会に答えるため、クラウド戦略のリーダーは各チームの要件を特定の Google Cloud の機能に対応付け、次の四半期のための 4 段階の導入ポリシーを定めます。

```text
保険会社の AI プラットフォーム標準（四半期の展開）

1. ガバナンスとアクセス管理
   * Model Garden の組織ポリシーを適用し、審査済みの Gemini と Llama モデルだけを許可。
   * エージェントのすべての通信を IAM でアクセス制御した Agent Gateway 経由に設定。
   * 組み込みの安全フィルターを有効化し、公開前に安全性属性のしきい値をテスト。

2. モデルとハードウェアの選択
   * Model Garden で Gemini 3.1 Pro、パートナーのモデル、重みが公開されたモデルを比較。
   * 行列計算の多い大規模モデルの学習は Agent Platform 経由で Cloud TPU スライスを利用。
   * TPU が対応しない独自の PyTorch 演算がある処理は GPU を利用。

3. チームへの導入支援
   * 業務分析担当者: Gemini Enterprise と Agent Search で社内規則を検索。
   * 製品開発担当者: Agent Studio のローコードキャンバスと Agent Garden の既存パターンを利用。
   * ML エンジニア: Colab Enterprise、Agent Platform Pipelines、ADK を利用。
```

Model Garden の組織ポリシーを Agent Gateway およびハードウェアに合わせたコンピュートと組み合わせることで、セキュリティチームはモデルの出所を厳密に管理し続けられます。一方、製品チームと運用チームは、カスタムのインフラストラクチャコードを待つことなく、数日でワークフローを出荷できます。

:::predict 保険会社は試作環境でモデルを切り替えられます。移行先の事業者は保険金請求データの処理場所をまだ文書化していません。移植性だけで移行を承認できますか。
処理場所とアクセス制御が要件を満たすまでは実際の請求記録を試験に使いません。管理体制を審査する間は合成データで移植性を試します。
:::

```oca-lab
{
  "id": "gail-2.1-review",
  "type": "branch",
  "title": "事業者の変更を評価する",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "代替サービスは架空の請求データで機能試験に合格しました。ほかに何を確認しますか。",
      "choices": [
        {
          "label": "処理場所とアクセス管理の責任分担を調べる。",
          "verdict": "best",
          "outcome": "審査担当者が管理策を方針と照合できます。",
          "explain": "機能試験だけではデータの処理場所は分かりません。",
          "next": "second"
        },
        {
          "label": "対応モデル数を数える。",
          "verdict": "avoid",
          "outcome": "データ所在地の問題は未解決です。",
          "explain": "カタログの規模は選択肢の多さを示しますが、処理場所は示しません。"
        }
      ]
    },
    "second": {
      "prompt": "方針で許可されたリージョンは一つです。提案された予備経路は別のリージョンを使います。責任者は何を実証すべきですか。",
      "choices": [
        {
          "label": "通常のエンドポイントだけを記録する。",
          "verdict": "avoid",
          "outcome": "予備経路は未検証のままです。",
          "explain": "通常時の処理場所だけでは復旧時の動作は分かりません。"
        },
        {
          "label": "障害時も許可範囲内で切り替わるか、安全に停止することを試す。",
          "verdict": "best",
          "outcome": "障害時の経路も試験できます。",
          "explain": "障害中も処理場所の制限が適用されます。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **オープンなアプローチとは、統制がゼロであることだと考えること。** Google、パートナー、オープンモデルを提供しても、組織が審査されていないすべてのチェックポイントを許可しなければならないわけではありません。Model Garden の組織ポリシーとチェックポイントのスキャン指標を使い、デプロイを承認済みのモデルに限定しましょう。
- **すべてのワークロードを Cloud TPU に載せること。** TPU は密な行列演算と固定のテンソル形状に優れていますが、頻繁な分岐、動的な形状、またはトレーニングループ内のカスタム演算を含むワークロードは、TPU では性能が低く、GPU や CPU の方が適しています。
- **テストせずに組み込みのセーフティフィルターに頼ること。** デフォルトのフィルターとセーフティ属性のスコアリングは有害な出力の削減に役立ちますが、チームは依然として、ユースケースごとのセーフティテスト、影響の大きい判断に対する人間による監督、そして Markdown や HTML をブラウザでレンダリングする場合の出力のサニタイズが必要です。
- **すべての事業チームにカスタムコードを書かせること。** 日常的な文書の抽出や社内の Q&A に Python パイプラインを求めると、ボトルネックが生まれます。Document AI、Agent Search、Agent Studio のローコードのキャンバスのような事前構築された API により、専門家ではないチームも速く動けます。
- **サードパーティモデルのセキュリティスキャンの警告を無視すること。** Model Garden は安全でない HuggingFace モデルをブロックしますが、疑わしいとマークされたモデルや、リモートでのコード実行が可能なモデルは、依然としてデプロイできてしまうため、まず徹底したセキュリティレビューが必要です。
:::

:::exam-lens 試験のポイント
- **Gemini Enterprise Agent Platform** が、**IAM**、**Agent Gateway**、セマンティックガバナンス、コンテンツセキュリティ、**Model Garden 組織ポリシー**、コンテナとチェックポイントのセキュリティスキャン、**責任ある AI** のセーフティフィルターを通じて、企業としての準備をどのように支えるかを理解する。
- **Model Garden** におけるオープンなアプローチを理解する。Google のモデル（**Gemini**、**Veo**、**Lyria**）、キュレーションされた **パートナーモデル**（**Claude**、**Grok**、**Mistral**）、**オープンモデル**（**Llama**、**DeepSeek**、**Mistral**、**Qwen**）が、一貫したパターンでデプロイされることを把握する。
- **AI Hypercomputer** と **Cloud TPU** の役割（HBM、XLA コンパイラ、128x128 の MXU、スライスを備えたカスタム ASIC）を知り、ワークロードがどのような場合に CPU、GPU、TPU に適するかを判断する。
- ローコードとノーコードのツール（**Agent Studio**、**Agent Search**、**Agent Garden**、**Gemini Enterprise**、事前トレーニング済みの AI API）を、組織全体の AI へのより広いアクセスに結び付ける。
:::

## まとめ

- Google Cloud は、企業のガバナンス、オープンなモデルのエコシステム、カスタムの AI インフラストラクチャ、ローコードのツールを、1 つの統合されたスタックに組み合わせています。
- **Agent Platform** は、デプロイを準拠させ続けるために、**Identity & IAM**、**Agent Gateway**、セマンティックガバナンス、コンテンツセキュリティ、責任ある AI の制御を提供します。
- **Model Garden** は、Google、パートナー、オープンモデルを一元化し、脆弱性とチェックポイントのスキャンに加え、チームがデプロイできるモデルを管理する組織ポリシーを備えています。
- **AI Hypercomputer** と **Cloud TPU** は、大規模で行列演算が中心のトレーニングと提供を加速し、多様なワークロード要件に対して CPU と GPU を補完します。
- **Agent Studio**、**Agent Garden**、**Agent Search**、**Gemini Enterprise**、事前トレーニング済みの AI API は、すべてのタスクに深い ML エンジニアリングを必要とせずに、生成 AI を製品、運用、アナリストのチームに届けます。
