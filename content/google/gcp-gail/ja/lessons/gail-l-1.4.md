---
id: gail-l-1.4
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-1.4
lang: ja
title: Google の基盤モデル：Gemini、Gemma、Veo、マルチモーダルのユースケース
summary: Gemini Enterprise Agent Platform 上で Google の Gemini、Gemma、Veo、Lyria、Embedding の各モデルファミリーから選ぶ方法と、効果的なマルチモーダルプロンプトの設計を解説します。
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/google-models
  title: Google models
  checked: 2026-12-13
  expect:
  - deep work in complex
  - long-horizon coding and autonomous
  - Generates full-length music tracks
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/open-models/use-gemma
  title: Use Gemma open models
  checked: 2026-12-13
  expect:
  - available in several sizes
  - Mobile devices and laptops
  - trained with human language
- url: https://gemma.ai/
  title: Gemma Documentation
  checked: 2026-12-13
  expect:
  - Our most capable open models
  - Quantization-Aware Training
  - Tool calling
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/video/overview
  title: Generate videos with Agent Platform
  checked: 2026-12-13
  expect:
  - Text to video
  - First and last frames
  - reproducible video outputs
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/design-multimodal-prompts
  title: Design multimodal prompts
  checked: 2026-12-13
  expect:
  - Clear and detailed prompts
  - Specify the output format
  - degree of randomness
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
  title: Content generation parameters
  checked: 2026-12-13
  expect:
  - custom values for token sampling parameters
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-versions
  title: Model versions and lifecycle
  checked: 2026-12-13
  expect:
  - gemini-live-2.5-flash-native-audio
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
消費財とメディアを手がける企業は、4 つの異なるチームにわたって基盤モデルのポートフォリオを標準化したいと考えています。法務グループは、膨大なベンダー契約に対する深い推論を必要としています。デジタルマーケティングチームは、一貫したキャラクターを持つ商品画像と、ブランドの参照写真から生成される短い 1080p または 4K のキャンペーン動画を必要としています。カスタマーサービスグループは、高速で低コストのチャットボットと、自然な音声合成による音声サポートを求めています。最後に、現場エンジニアリング部門は、通信が途絶えた倉庫で頑丈なノートパソコン上でローカルに動作する、コンパクトなオープンモデルを必要としています。経営陣は、各ユースケースを適切な Google のモデルファミリーに対応付け、マルチモーダルプロンプトの実践的なガイドラインを定めなければなりません。
:::

## 押さえておくべきこと

### Gemini：マルチモーダル、長いコンテキスト、特化バリアント

Gemini は、テキスト、コード、画像、音声、動画にわたって理解と生成を行うように設計された、Google の主力マルチモーダル基盤モデルファミリーです。Gemini Enterprise Agent Platform 内では、Gemini モデルは明確に異なる機能と価格の階層にまたがるため、チームはコンピュートに対して過剰な支払いをせずに済みます。

- **フロンティアおよび Pro の推論モデル。** `Gemini 4 Argon` と `Gemini 4 Carbon` は複雑な実世界のタスクにおける深い作業に優れています。Argon は最大 100 万トークンの長い出力生成に対応します。`Gemini 4 Argon`、`Gemini 4 Carbon`、`Gemini 4 Neon` の防御的サイバーセキュリティのバリアントは、許可リストを通じて利用できます。Google は Gemini 4 Hydrogen とプレビュー版 Gemini 3.1 Pro について、100 万トークンのコンテキストウィンドウを説明しています。Gemini 2.5 Pro は 2026 年 10 月 20 日に提供終了しました。
- **主力および高速の階層。** `Gemini 3.8 Flash` は、長期的なコーディングと自律型エージェントのために構築されています。`Gemini 4 Hydrogen` と `Gemini 3.5 Flash` は、高速なエージェントの実行とツールの利用を提供します。`Gemini 3.1 Flash-Lite` と `Gemini 3.5 Flash-Lite` は、大量処理でレイテンシーに敏感な、コスト効率の高いトラフィックを処理します。
- **ライブ音声と音声モデル。** `Gemini 3.8 Live` は、リアルタイムの会話型音声のやり取りをサポートします。Gemini 2.5 Flash のネイティブ音声版は 2026 年 12 月 13 日に提供終了し、過去の例として扱ってください。一方、`Gemini 3.8 Flash TTS` と `Gemini 3.8 Flash-Lite TTS` は、表現力のある音声合成を提供します。
- **Gemini の画像モデル。** 視覚的な作成と編集のために、Google は `Gemini Nano Banana 2.1`、`Gemini 3.1 Flash Image`、`Gemini 3.1 Flash-Lite Image`（`Nano Banana 2 Lite`）、`Gemini 3 Pro Image`（推論を強化した構図、読みやすいテキストの描画、最大 14 件の参照入力にわたるキャラクターの一貫性）、`Gemini 2.5 Flash Image` は 2027 年 3 月 15 日に提供終了予定です。Google は Gemini 3.1 Flash-Lite Image を代替モデルとして挙げています。すべての Gemini モデルは 100 以上の言語をサポートしています。

チームが画像、PDF、音声、動画を使って Gemini を呼び出す場合、プロンプトの品質が重要です。Google のマルチモーダルプロンプト設計のガイダンスは、4 つの方法を推奨しています。明確で詳細な指示を与えること（たとえば、空港の掲示板を大まかに説明するのではなく、時刻と都市をリストに解析するようモデルに求める）、書式を固定するために少数ショットの例を含めること、複雑な視覚的推論のタスクを段階的な指示に分割すること、Markdown または JSON の出力形式を指定することです。チームはまた、temperature や top-P などのサンプリングパラメータは、選択したモデルが対応している場合に限り調整できます。Google は、多くの用途で temperature を 0.4 から始め、明らかなハルシネーションがある場合に下げることを提案しています。既定値と利用可能な設定はモデルによって異なります。さらに、`gs://` のメディア入力を読み取る際には、Agent Platform Service Agent が `roles/storage.objectViewer` を保持していることを確認してください。

### Gemma：柔軟なデプロイのための軽量なオープンウェイトモデル

Gemma は、Gemini と同じ研究と技術から構築された、軽量なオープンウェイトの生成 AI モデルのファミリーです。重み、カスタマイズ、またはホスティングの場所を直接管理したい組織を対象としています。Gemma はオープンウェイトであり、いくつかのサイズで利用できるため、チームは Gemini Enterprise Agent Platform、Google Kubernetes Engine（vLLM または JetStream 経由）、Dataflow の推論パイプライン、あるいは Ollama、llama.cpp、LM Studio、Hugging Face Transformers などのツールを使って、ノートパソコン、デスクトップ、モバイルデバイス上でローカルに、デプロイできます。

Gemma モデルは、事前トレーニング済み（ベース版。チューニングが必要）、命令チューニング済み（会話型のプロンプトに対応済み）、混合ファインチューニング版として提供されます。また、量子化を考慮したトレーニングやツール呼び出しなどの高度な機能も備えています。

- **汎用およびマルチモーダルの Gemma。** `Gemma 4`（31B、26B A4B、E4B、E2B のバリアント）は、すべてのバリアントでテキストと画像の入力をサポートし、コンパクトなエッジ向けの E4B と E2B のバリアントでは音声もサポートします。`Gemma 3` は、140 を超える言語でテキストと画像の入力を扱う 128K のコンテキストウィンドウを提供します。一方、`Gemma 3n`（E4B と E2B）は、リソースの少ないデバイス向けに、動画と音声の入力を追加します。
- **タスク固有の Gemma のバリアント。** Google は、特化したオープンモデルを提供しています。`CodeGemma`（コードの補完と生成）、`PaliGemma` と `PaliGemma 2`（画像のキャプション生成と視覚的な Q&A）、`ShieldGemma 2`（テキストと画像の安全性評価）、`TranslateGemma`（55 言語の翻訳）、`FunctionGemma`（特化した関数呼び出し）、`EmbeddingGemma`（エンベディング）、そしてヘルスケア向けの `MedGemma`、`MedSigLIP`、`TxGemma` です。

### Veo、Gemini Omni、Lyria、エンベディング

専用の動画、音楽と音声、ベクトル検索のワークロードのために、Google は Gemini と Gemma を補完する、特化したモデルファミリーを Gemini Enterprise Agent Platform で提供しています。

- **動画生成（`Veo` と `Gemini Omni`）。** `Veo 3.1 Generate`、`Veo 3.1 Fast`、`Veo 3.1 Lite preview` は、テキストのプロンプトと参照画像から、さまざまなレイテンシーとコストの階層で高品質な動画を作成します。`Gemini Omni 1.2 Flash` は、3 秒から 15 秒の動画を 360p、720p、1080p、または 4K の解像度で生成し、会話形式で編集します。テキストの応答も返します。Agent Platform Media Studio と API 全体にわたる主な機能には、テキストから動画、最初のフレームの画像から動画、最初と最後のフレームから動画、参照からの生成、動画の延長、編集、アップスケーリングがあります。また、再現可能な動画出力のための `generation_config.seed` と、カスタムの請求用 `labels` も含まれます。
- **音楽と音声（`Lyria`）。** `Lyria 3 Pro`（プレビュー）は、テキストと画像のプロンプトから、長い楽曲を生成します。`Lyria 3 Clip`（プレビュー）は 30 秒の音声クリップを生成します。`Lyria 2` はテキストのプロンプトから音楽を生成します。
- **エンベディング（`Embeddings for Text` と `Multimodal Embeddings`）。** テキストと画像を、100 以上の言語にわたるセマンティック検索、分類、クラスタリングのためのベクトルに変換します。

### モデルファミリーをビジネスのユースケースに合わせる

適切な Google のモデルファミリーを選ぶことは、4 つの問いから始まります。チームはマネージド API が必要か、それとも、ローカルまたは自己ホストの重みが必要か。どのようなモダリティが入力され、出力されるか。コンテキストウィンドウはどのくらい大きいか。そして、スループットには Flash-Lite のコスト効率が必要か、それともフロンティアの推論が必要か。

| モデルファミリー | 対応モダリティ | ホスティングと管理のモデル | 最適なビジネスユースケース |
|---|---|---|---|
| Gemini（テキストおよびマルチモーダル） | テキスト、コード、画像、音声、動画、PDF の入力。テキストまたは音声の出力 | Agent Platform 上の完全マネージドの API | 深い推論（1M コンテキスト）、自律型エージェント、チャットボット、ライブ音声 |
| Gemini の画像モデル | テキストと最大 14 件の参照画像の入力。高解像度の画像の出力 | Agent Platform 上の完全マネージドの API | 商品のビジュアル、複数ターンのキャンペーン編集、キャラクターの一貫性 |
| Gemma | テキスト、画像、音声、動画の入力（バリアントにより異なる）。テキストまたはエンベディングの出力 | Agent Platform、GKE、またはローカルのエッジデバイス上のオープンウェイト | オフラインのノートパソコンやモバイルアプリ、カスタムの PEFT チューニング、特化したドメインのタスク |
| Veo と Gemini Omni | テキストと参照フレームや動画の入力。360p から 4K の動画の出力 | Agent Platform 上のマネージド Media Studio と API | マーケティング動画のクリップ、ストーリーボードから動画への変換、アップスケーリングと編集 |
| エンベディングと Lyria | テキストや画像のベクトル（エンベディング）。テキストや画像から音楽へ（Lyria） | Agent Platform 上のマネージド API | セマンティック検索と RAG（エンベディング）、ブランドのサウンドトラック（Lyria） |

## 実際の仕組み

消費財とメディアの企業は、4 つのチームそれぞれを対応するモデルファミリーに割り当て、ビジュアルカタログのレビュー用にマルチモーダルプロンプトの改良をテストします。

```text
用途別のモデル割り当てとマルチモーダルプロンプトの改善

1. チーム別のモデル選択
   * 法務の契約審査 -> Gemini 4 Hydrogen（1M トークンのコンテキスト）
   * マーケティング用の画像と動画 -> Gemini 3 Pro Image（参照画像は最大 14 枚）と Veo 3.1 / Omni 1.2 Flash
   * 顧客向けチャットと音声エージェント -> Gemini 3.1 Flash-Lite と Gemini 3.8 Live / Flash TTS
   * 現場技術者のノート PC 用ツール -> Gemma 4 E4B（指示調整済み、Ollama/llama.cpp でローカル実行）

2. マルチモーダルプロンプトの問題解決（包装検査の写真）
   最初の指示: 「この商品ラベルについて説明してください。」
   問題: 項目別の構造化データを求めているのに、一般的な説明文が返る。
   改善後の指示: 「この画像から商品名、正味重量、アレルゲン一覧を読み取り、
                      JSON 形式で出力してください。文字の一部が隠れている場合は段階を追って検討してください。」
   サンプリング設定: 選んだモデルが対応する設定だけを使い、アプリケーションで JSON の必須項目を検証。
   ストレージ確認: gs:// URI を利用するため、Agent Platform Service Agent に roles/storage.objectViewer を付与。
```

各ワークロードを正確なモダリティとホスティングの階層に合わせることで、同社は大量のチャットに重いフロンティアモデルを使うことを避け、同時に、現場エンジニアには Gemma 4 E4B によるオフラインの機能を提供しています。

:::predict 広告用に、提供された写真の説明と、承認済みの絵コンテに基づく新しい動画が必要です。画像理解の試験だけで両方を評価できますか。
写真の説明は目に見える細部と照合します。生成動画は動き、一貫性、絵コンテとの一致を別に評価します。画像を理解できても動画を生成できるとは限りません。
:::

:::warning よくある落とし穴
- **単純で大量のチャットに、主力の推論モデルを使うこと。** Gemini 4 Argon のようなフロンティアモデルは、複雑な法務や財務の推論に優れていますが、Flash-Lite のモデルは、大量のトラフィックを高速かつ手頃な価格に保ちます。
- **チューニングせずに事前トレーニング済みの Gemma をデプロイすること。** 事前トレーニング済みのベースの Gemma のバリアントは、チャットの指示に対して訓練されていません。命令チューニング済みのバリアントをそのまま使うか、先に事前トレーニング済みのベースをファインチューニングしましょう。
- **曖昧なマルチモーダルプロンプトを書くこと。** 画像を単に説明するようモデルに求めると、散文が返ってきます。必要なフィールド、JSON または Markdown の形式、段階的な推論を明示的に指定しましょう。
- **すべてのモデルがサンプリング設定に対応すると考えること。** temperature、top-P、top-K を設定する前にモデル別のドキュメントを確認してください。Google はカスタムサンプリング値を無視するモデルについて説明しています。
- **メディアファイルの Cloud Storage の IAM 権限を忘れること。** Agent Platform Service Agent（および Interactions API の呼び出し元）が `roles/storage.objectViewer` を持っていない限り、マルチモーダルの `gs://` リクエストは HTTP 403 で失敗します。
:::

:::exam-lens 試験のポイント
- Agent Platform 上の Gemini の階層を理解する。フロンティアや Pro のモデル（Argon は最大 100 万トークンの出力に対応し、Hydrogen は 100 万トークンの入力コンテキストを持つ）、Flash の主力モデルと Flash-Lite のコスト効率の高いモデル、ライブや TTS の音声モデル、Gemini の画像モデル。
- Gemma を、Agent Platform、GKE、またはローカルのエッジデバイス全体で動作する、Google の軽量なオープンウェイトモデルのファミリーとして理解する。CodeGemma、PaliGemma、ShieldGemma 2、MedGemma などの特化したバリアントを含む。
- 動画の生成、編集、アップスケーリングには Veo 3.1 と Gemini Omni 1.2 Flash を、音楽の生成には Lyria を、セマンティック検索には Embeddings を、それぞれ認識する（再現性のための `generation_config.seed` を含む）。
- マルチモーダルプロンプト設計のベストプラクティスを適用する。具体的な指示、少数ショットの例、タスクの分解、出力形式のルール、モデルが対応するサンプリング設定。
- モダリティ、レイテンシー、コスト、コンテキストの長さ、オープンウェイトとマネージド API の要件に基づいて、ビジネスシナリオをモデルファミリーに対応付ける。
:::

## まとめ

- Gemini は、フロンティアの推論モデルを含むマネージドなマルチモーダルモデルを提供します。Argon は最大 100 万トークンの出力に対応し、Hydrogen は 100 万トークンの入力コンテキストを持ちます。高速な Flash-Lite 階層、リアルタイム音声と TTS、画像の生成と編集も提供します。
- Gemma は、エッジデバイス（E2B/E4B）からサーバークラスター（27B/31B）までのサイズのオープンウェイトモデルを提供し、コード、ビジョン、安全性、翻訳、ヘルスケアのためのドメインバリアントも備えています。
- Veo 3.1 と Gemini Omni 1.2 Flash は、テキストまたは参照フレームから動画を生成、延長、編集、アップスケーリングします。Lyria は音楽トラックを作成し、Embeddings はベクトル検索を支えます。
- 効果的なマルチモーダルプロンプトは、明確な指示、少数ショットの例、段階的な分解、明示的な出力形式を組み合わせ、選択したモデルが対応する場合のみサンプリング設定を使い、それが決定性を保証すると考えないでください。
- 各事業部門を適切なモデルファミリーに対応付けることで、クラウドとエッジの環境全体で、コスト、レイテンシー、データガバナンス、デプロイの柔軟性が最適化されます。
