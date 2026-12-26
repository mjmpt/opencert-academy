---
id: gail-l-1.1b
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-1.1
lang: ja
title: ML ライフサイクルと基盤モデルの選び方
summary: Google Cloud が Gemini Enterprise Agent Platform 全体で機械学習ライフサイクルをどのように構成しているか、そして意思決定者がモダリティ、コンテキスト、セキュリティ、提供状況、コスト、ビジネス目標によってモデルをどのように選ぶかを解説します。
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
  title: Gemini Enterprise Agent Platform
  checked: 2026-12-13
  expect:
  - Build, scale, govern, and optimize
  - Agent Engine
  - Observability overview
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models
  title: Overview of models on Agent Platform
  checked: 2026-12-13
  expect:
  - Google first-party models
  - open-weights models
  - Model as a Service
  - Standard Pay-as-you-go
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/google-models
  title: Google models
  checked: 2026-12-13
  expect:
  - 1 million token context
  - most cost-efficient model
  - complex reasoning and coding
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-garden/explore-models
  title: Overview of Model Garden
  checked: 2026-12-13
  expect:
  - consistent deployment pattern
  - Active vulnerability scanning
  - Model Garden organization
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-versions
  title: Model versions and lifecycle
  checked: 2026-12-13
  expect:
  - generally available (GA) models
  - shorter availability periods
  - 45 days to migrate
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
あるグローバル物流企業は、年央のアーキテクチャと予算のレビューを実施しています。4 つの事業部門がそれぞれ別々の生成 AI プロジェクトを提案しました。1 つ目は、1 時間に数千件の PDF を処理する請求書抽出パイプラインです。2 つ目は、数百ページに及ぶベンダー契約書をレビューする法務契約アシスタントです。3 つ目は、顧客の配送追跡チャットボットです。4 つ目は、オープンウェイトモデルをテストする研究チームです。各部門は、廃止スケジュール、セキュリティスキャン、提供オプション、トークンの経済性を確認せずに、異なるモデルを選びました。エンジニアリング担当副社長は、各プロジェクトを機械学習ライフサイクルに対応付け、Google Cloud で適切な基盤モデルを選ぶための明確な基準を定める、単一のフレームワークを求めています。
:::

## 押さえておくべきこと

### Gemini Enterprise Agent Platform における ML ライフサイクルの段階

本番環境で信頼性の高い AI を提供するには、繰り返し可能な機械学習ライフサイクルに従います。データの取り込み、データの準備、モデルのトレーニング、モデルのデプロイ、モデルの管理です。Gemini Enterprise Agent Platform では、これらの段階は 4 つの統合されたプラットフォームの柱、つまり Build、scale、govern、optimize にまたがって対応付けられます。

- **データの取り込みと準備。** チームは RAG Engine（プライベートデータを LLM に接続）と Vector Search（自動チューニングされたエンジンでエンベディングを保存・検索）を使って、企業のレコードを接続し、コンテキストを準備します。あるいは、Colab Enterprise などのノートブックでチューニング用データセットを準備します。
- **モデルのトレーニングとカスタマイズ。** チームは Model Garden で、事前トレーニング済みの基盤モデル、ファインチューニング可能なモデル、タスク固有のソリューションを探します。また、Gemini の教師ありチューニング、プリファレンスチューニング、強化学習ファインチューニング、エンベディングチューニングを実行できます。
- **モデルのデプロイ。** モデルによって、チームはインフラストラクチャの管理をまったく必要としないマネージド API を Model as a Service（MaaS）で利用するか、Model Garden のオープンモデルを一貫したデプロイパターンでエンドポイントにデプロイするか、完全なエージェントワークフローを Agent Engine にデプロイします。
- **モデルの管理。** 稼働後、チームは Gen AI 評価サービス（適応型ルーブリック、オフライン評価、シミュレーション評価を含む）で出力品質を評価し、Cloud Observability でヘルス、レイテンシー、実行トレースを監視し、Agent Gateway と IAM を通じてポリシーを適用し、エンドポイントが期限切れになる前にアップグレードを計画できるよう、モデルバージョンの廃止日を追跡します。

### Model Garden でのモデルの発見、アクセス、セキュリティ確保

Model Garden は、Gemini Enterprise Agent Platform 上の中央の AI/ML ライブラリです。Google、パートナー、オープンコミュニティのモデルを発見、テスト、カスタマイズ、デプロイするために使われます。モデルは 3 つのカテゴリに分けられます。基盤モデル（Agent Studio、Agent Platform API、または SDK からカスタマイズできる事前トレーニング済みのマルチタスクモデル）、ファインチューニング可能なモデル（カスタムのノートブックやパイプラインでチューニングされるモデル）、タスク固有のソリューション（すぐに使えるプリビルトのモデル）です。

Model Garden は 3 つのモデルファミリーを扱います。Google の第一者モデル（Gemini、Gemma、Veo、Lyria）、主要な AI プロバイダーのパートナーモデル（Anthropic Claude、Grok、Mistral AI など）、オープンウェイトモデル（DeepSeek、Llama、Qwen など）です。チームはタスク、モデルコレクション、プロバイダー、または機能でカタログのエントリを絞り込み、MaaS マネージド API とカスタムエンドポイントのデプロイを選ぶ前に、各モデルカードを確認します。

エンタープライズのガバナンスについて、Model Garden は Google が提供する提供用およびチューニング用のコンテナに対し、アクティブな脆弱性スキャンとベンチマークを適用します。注目されているサードパーティのパートナーモデルは、真正性を確認するためにチェックポイントのスキャンを受けます。また、HuggingFace Hub のモデルはマルウェア、pickle ファイル、Keras Lambda レイヤー、シークレットについてスキャンされます。安全でないモデルはデプロイがブロックされ、疑わしいモデルは手動レビューのためにフラグが立てられます。管理者は、組織、フォルダ、またはプロジェクトのレベルで Model Garden の組織ポリシーを設定し、チームが審査済みのモデルだけをデプロイできるようにすることもできます。

### 基盤モデルを選ぶための基準

モデルを選ぶことは、Agent Platform のモデルガイドに記載された 7 つの基準にわたる、ビジネス面とアーキテクチャ面のトレードオフです。

- **モダリティと機能。** 入力と出力をタスクに合わせます。Gemini モデルは、テキスト、画像、動画、音声、コードを扱うほか、思考モデル、インターフェース操作のための Computer Use、バウンディングボックス検出などの特殊な機能も備えています。Gemini Nano Banana 2.1 や Gemini 3 Pro Image のような画像モデルは、ビジュアル資産を作成・編集します。Veo 3.1 や Gemini Omni 1.2 Flash は動画を生成し、Lyria モデルは音楽と音声クリップを生成します。
- **コンテキストウィンドウ。** 長いドキュメントには、大きなコンテキストウィンドウ向けに構築されたモデルが必要です。Gemini 4 Argon は最大 100 万トークンの長い出力生成に対応します。この上限は出力についてのものであり、入力コンテキストウィンドウを示すものではありません。Google は Gemini 4 Hydrogen とプレビュー版 Gemini 3.1 Pro について、100 万トークンのコンテキストウィンドウを説明しています。Gemini 2.5 Pro は 2026 年 10 月 20 日に提供終了しました。ワークロードの規模を決める前に、現在のモデル制限を確認してください。Gemma 3 は 128K のコンテキストウィンドウを提供します。
- **セキュリティとガバナンス。** そのモデルが Model Garden の組織ポリシーで管理できるか、セキュリティスキャンを通過しているか、また Agent Gateway、IAM、組み込みのセーフティフィルターの背後にルーティングできるかを確認します。
- **提供状況と信頼性。** 本番のワークロードには、安定したライフサイクルが必要です。標準トラックの一般提供（GA）Gemini モデルは、初回リリース後少なくとも 12 か月間利用できます。提供期間が短いモデルでは、廃止日が発表されてから少なくとも 45 日間の移行期間が与えられます。プレビューモデルは GA の廃止保証の対象外であり、移行計画なしに本番の SLA の基盤とすべきではありません。
- **コストとパフォーマンス。** 大量処理で、レイテンシーに敏感なタスクには、Gemini 3.1 Flash-Lite（低レイテンシーの LLM トラフィック向けに Google が最もコスト効率の高いモデルとしている）や Gemini 3.5 Flash-Lite のような、小型で高速な階層が適しています。一方、Gemini 3.5 Flash は、Flash 階層の価格で Pro に近いコーディングと並列のエージェント性能を提供します。金融、法務、科学分野にわたる深い多段階の作業には、Gemini 4 Argon や Gemini 4 Carbon のようなフロンティアモデルが正当化されます。消費オプションには、Standard Pay-as-you-go、Priority Pay-as-you-go、Flex Pay-as-you-go があります。Model Garden のオープンモデルは、チューニング、エンドポイントの予測、Colab Enterprise について計算料金が発生することに注意してください。
- **カスタマイズ。** プロンプト設計では不十分な場合、候補モデルが教師ありファインチューニング、プリファレンスチューニング、強化学習ファインチューニングをサポートしているか、またはカスタムのノートブックでのチューニング用にオープンウェイトを提供しているかを確認します。

### ビジネスユースケース：作成、要約、発見、自動化

すべての基盤モデルの判断は、最終的には試験ガイドで強調されている 4 つのビジネス価値パターンのいずれかに対応します。

- **作成。** マーケティングコピー、ソフトウェアコード、商品のビジュアル（Gemini Nano Banana 2.1、Gemini 3 Pro Image）、プロモーション動画（Veo 3.1、Gemini Omni 1.2 Flash）、音声トラック（Lyria 3）を生成します。
- **要約。** 長い財務書類、法務契約、顧客の文字起こしを、ドキュメントを手作業で分割することなく、長いコンテキストに対応した Gemini モデルで凝縮します。
- **発見。** RAG Engine と Vector Search でモデルを企業ドキュメントに接続し、従業員と顧客が社内カタログ全体から正確でグラウンディングされた回答を取得できるようにします。
- **自動化。** 推論を重視したモデル、Computer Use の機能、Agent Engine でのマネージドデプロイを使って、多段階のエージェントワークフローを実行し、ビジネスシステム全体でタスクを実行します。

| モデルの階層またはオプション | 例のモデル | 典型的な強み | 主なトレードオフ |
|---|---|---|---|
| フロンティアおよび Pro の推論 | Gemini 4 Argon、Gemini 4 Carbon | 深い多段階の推論とコーディング。Argon は最大 100 万トークンの出力に対応し、Gemini 4 Hydrogen は 100 万トークンの入力コンテキストを持つ | Flash-Lite 階層より、トークン単価と遅延が高い |
| バランス型の Flash の主力 | Gemini 3.8 Flash、Gemini 3.5 Flash | 長期的なコーディング、自律型エージェント、制御された思考の予算 | Argon ほど超深いフロンティア研究には特化していない |
| 大量処理向けの Flash-Lite | Gemini 3.1 Flash-Lite、Gemini 3.5 Flash-Lite | 高スループットのトラフィックに対する最低コストと最低レイテンシー | 複雑なタスクでの深い推論の余地が狭い |
| パートナーモデルとオープンモデル | Claude、Grok、Mistral AI、Gemma、Llama、DeepSeek、Qwen | ベンダーの多様性、オープンウェイトのカスタマイズ、移植可能な提供 | オープンモデルは、エンドポイントの計算とセキュリティレビューの支払いが必要 |

## 実際の仕組み

物流企業は、予算レビュー中に構造化されたスコアリングワークシートを適用し、4 つのプロジェクトのそれぞれに適切なモデル階層、アクセス経路、ライフサイクル計画を割り当てます。

```text
物流業務のモデル選定表（Gemini Enterprise Agent Platform）

1. 大量の請求書から抽出（毎時 10,000 件の PDF、厳密な JSON 出力）
   基準: マルチモーダルの PDF 入力、要求当たりの費用の低さ、一般提供版の安定性
   選択: MaaS 経由の Gemini 3.1 Flash-Lite（Standard または Flex Pay-as-you-go）
   ライフサイクル: 一般提供の 12 か月枠（公開は May 7, 2026、提供終了は May 7, 2027 以降）

2. 法務部での取引先契約の審査（300 ページの PDF、複雑な条項の推論）
   基準: 1M トークンの入力コンテキスト、複数段階の深い推論、引用の品質
   選択: MaaS 経由の Gemini 4 Hydrogen と RAG Engine
   ライフサイクル: 提供終了予定を監視し、2026/2027 年の各期日前に移行経路を検証

3. 顧客向けの配送追跡チャットボット（音声とテキストで低遅延の応答）
   基準: 応答速度、ツールの利用、オンライン評価、可観測性
   選択: Agent Engine で Gemini 3.8 Flash を展開し、Gen AI evaluation service を利用
   ライフサイクル: Cloud Observability でオンライン指標とトレースを追跡

4. 重みを公開したモデルの研究試験（専門分野での実験）
   基準: 重みを制御でき、厳格な管理境界を設けられること
   選択: 組織ポリシーの許可リストにある Model Garden のオープンモデル
   管理: コンテナとチェックポイントのスキャン状況を確認し、エンドポイント用 VM の計算費用を見積もる
```

大量の抽出処理を Flash-Lite にルーティングし、複雑な契約にはフロンティアの推論モデルを確保しておくことで、同社は過剰な支出を避けつつ、すべての本番アプリが、承認されたセキュリティ体制を持つサポート対象の GA リリース上で稼働するようにしています。

:::predict 小型モデルは要求当たりの費用が半分ですが、人の確認が必要な出荷記録は倍になります。予算の判断にはどの比較が必要ですか。
同じ出荷サンプルで処理全体の費用を計算します。確認時間、修正、納期遅れも含め、必要なサービス水準で正しく処理できた一件当たりの費用を比較します。
:::

```oca-lab
{
  "id": "gail-1.1b-review",
  "type": "branch",
  "title": "出荷業務の試験導入を計画する",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "両モデルとも英語の試験に合格しました。予定件数の半分はスペイン語です。どう判断しますか。",
      "choices": [
        {
          "label": "代表的なスペイン語の出荷記録で両方を試す。",
          "verdict": "best",
          "outcome": "両言語で必要な確認作業を見積もれます。",
          "explain": "英語のサンプルではスペイン語の精度を確かめられません。",
          "next": "second"
        },
        {
          "label": "英語のサンプル数を倍にする。",
          "verdict": "avoid",
          "outcome": "スペイン語の作業量が未測定のままです。",
          "explain": "同じ集団から例を増やしても、未検証の集団は残ります。"
        }
      ]
    },
    "second": {
      "prompt": "一方のモデルは手書き帳票で必要な精度に届きません。手書き帳票は別に振り分けられます。どの範囲で開始できますか。",
      "choices": [
        {
          "label": "全体の平均値で全帳票を承認する。",
          "verdict": "avoid",
          "outcome": "手書き帳票は依然として目標を満たしません。",
          "explain": "印刷帳票が多いと手書きの低い精度が平均に表れにくくなります。"
        },
        {
          "label": "検証済みの形式で試験導入し、手書き帳票は人に回す。",
          "verdict": "best",
          "outcome": "試験導入の範囲が明確になります。",
          "explain": "別経路に振り分ければ、既知の問題がある帳票を自動処理から外せます。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **すべてのワークロードにフロンティアモデルを使うこと。** 単純で大量処理の分類や抽出を最上位の推論モデルにルーティングすると、コストとレイテンシーが不必要に膨らみます。
- **フォールバックなしでプレビューモデルを本番にデプロイすること。** プレビューモデルには GA の廃止保証がありません。本番アプリには、少なくとも 12 か月の提供期間を持つ GA モデル、またはテスト済みの移行計画が必要です。
- **古い GA モデルの廃止日を無視すること。** Gemini 2.5 Pro、Gemini 2.5 Flash、Gemini 2.5 Flash-Lite は 2026 年 10 月 20 日に提供終了しました。過去の例として扱い、移行前に Google のライフサイクル表で現在の代替 ID を確認してください。
- **オープンモデルを Cloud で無料で実行できると考えること。** オープンウェイトモデルには独自の API 上乗せ料金はありませんが、カスタムトレーニング、エンドポイントを提供する VM、Colab Enterprise については、依然として計算料金を支払います。
- **Model Garden の組織ポリシーを省略すること。** 組織レベルの許可リストがなければ、チームは審査されていないか、フラグの立ったサードパーティのチェックポイントをデプロイし、セキュリティ基準に違反してしまう可能性があります。
:::

:::exam-lens 試験のポイント
- ML ライフサイクルの 5 つの段階（データの取り込み、データの準備、モデルのトレーニング、モデルのデプロイ、モデルの管理）を理解し、Agent Platform が Build、scale、govern、optimize にわたって作業をどのように整理しているかを把握する。
- Model Garden の役割を、Google の第一者モデル、パートナーモデル、オープンウェイトモデルの統一カタログとして理解し、そのコンテナ/チェックポイントのセキュリティスキャンと組織ポリシーも含めて把握する。
- ビジネス要件を選択基準に対応付ける。モダリティ、コンテキストウィンドウ（100 万トークンなど）、セキュリティ、GA と短期トラックと Preview の提供状況、コスト/パフォーマンスの階層、カスタマイズ。
- MaaS マネージド API（インフラの管理が不要）と、Model Garden の自己デプロイ型エンドポイントを区別する。
- ビジネス目標を、生成 AI の 4 つの価値パターン（作成、要約、発見、自動化）に結び付ける。
:::

## まとめ

- Gemini Enterprise Agent Platform は、ML ライフサイクル全体で、モデルの発見、チューニング、デプロイ、ガバナンス、評価、オブザーバビリティを統合します。
- Model Garden は、一貫したデプロイパターン、脆弱性スキャン、組織ポリシーの制御を備えた、Google、パートナー、オープンウェイトのモデルを提供します。
- モデルを選ぶには、モダリティ、コンテキストウィンドウ、セキュリティ、提供の保証、コスト階層（Standard、Priority、Flex Pay-as-you-go）、チューニングの必要性のバランスを取る必要があります。
- GA モデルは、最低 12 か月の提供期間、または廃止前に少なくとも 45 日の移行通知がある短期トラックを提供します。
- ワークロードを作成、要約、発見、自動化に合わせることで、単純な大量処理のタスクにフロンティアの推論費用を払いすぎることを防げます。
