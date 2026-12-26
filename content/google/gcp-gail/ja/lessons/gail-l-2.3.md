---
id: gail-l-2.3
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-2.3
lang: ja
title: Agent Search、Google Search によるグラウンディング、Gemini for CX による顧客体験の変革
summary: Agent Search、Grounding with Google Search、Gemini for customer experience の製品が、ストアフロントでの発見、会話型サポート、エージェントのコーチングをどのように支えるかを解説します。
origin: ai-draft
sources:
- url: https://cloud.google.com/gemini/customer-experience
  title: Gemini for customer experience
  checked: 2026-12-13
  expect:
  - Customer Experience Agent Studio
  - AI Commerce Search
  - Customer Experience Insights
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-vertex-ai-search
  title: Grounding with Agent Search
  checked: 2026-12-13
  expect:
  - Grounding with Agent Search
  - Grounding metadata
  - Grounding chunks
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-google-search
  title: Grounding with Google Search
  checked: 2026-12-13
  expect:
  - Grounding with Google Search
  - Google Search Suggestions
  - Inline citations
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
  title: Content generation parameters
  checked: 2026-12-13
  expect:
  - custom values for token sampling parameters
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
オムニチャネルの小売業者は、繁忙の休暇シーズンの四半期が終わった後、2 つの顧客からの苦情に直面しています。オンラインのショッパーは、Web サイトの検索バーが関係のないキーワード一致を返し、複数部分からなる商品の質問に答えられないと不満を述べています。一方、電話とチャットの顧客は、保留で長く待たされ、有人のオペレーターに転送されるたびに注文履歴を繰り返し伝えなければならないと訴えています。コンタクトセンターのスーパーバイザーは、ある地域で返金が急増した理由を突き止めるため、何週間もかけて通話の文字起こしを手作業でサンプリングしています。カスタマーエクスペリエンスのリーダーとして、あなたは Google Cloud のグラウンディングサービスと **Gemini for customer experience** のツールを組み合わせ、ストアフロントでの発見を近代化し、24 時間対応のサポートを自動化し、有人のオペレーターをコーチングし、ライブのサービスインサイトを明らかにする必要があります。
:::

## 押さえておくべきこと

### Agent Search による顧客向け回答のグラウンディング

顧客が Web サイトやモバイルアプリで質問するとき、グラウンディングされていない言語モデルは、製品ポリシーや古い保証条件を作り出すリスクがあります。**Grounding with Agent Search** は、対応する Gemini モデルを、自社の Web ページや非構造化ドキュメント（Cloud Storage に保存された PDF、HTML、TXT ファイルなど）に直接接続し、検索拡張生成（RAG）を実装します。

**Grounding with Agent Search** の主要な実装上の事実は次のとおりです。

- **データソースとセットアップ。** 管理者は、Google Cloud コンソールで **AI Applications** を有効にし（`global`、`eu`、`us` のロケーションで利用可能）、Web サイトの URL パターン（含めるルールと除外するルール、および任意の高度な Web サイトのインデックス作成を含む）、または、設定可能な同期の頻度とドキュメントの解析を伴う Cloud Storage のドキュメントフォルダからデータストアを作成します。
- **規模と組み合わせ。** 1 つのリクエストは最大 **10 件の Agent Search データソース** をサポートし、**Grounding with Google Search** と組み合わせることができます。アクセスは IAM の権限で制御されます（`Discovery Engine Viewer` または `Discovery Engine Editor` のロールを通じた `discoveryengine.servingConfigs.search`）。
- **検証可能な引用。** グラウンディングに成功した応答は、`groundingMetadata` を返します。これには、`retrievalQueries`、`groundingChunks`（取得された URI とタイトル）、`groundingSupport`（生成されたテキストのセグメントを特定のチャンクのインデックスに対応付けるもの）が含まれるため、ストアフロントやサポートのウィジェットに、インラインの引用を表示できます。ソースの関連性が低い場合や回答が不完全な場合には、メタデータが省略されることがあり、グラウンディングのサポートにおける信頼度スコアは Gemini 2.5 以降では利用できないことに注意してください。

### 世界の知識と最新の Web 情報のための Grounding with Google Search

**Agent Search** が回答を独自のカタログとヘルプセンターに根付かせる一方で、**Grounding with Google Search** は Gemini モデルを、公開されている Web データ、世界の知識、リアルタイムのインターネット情報に接続します。また、画像生成モデルに視覚的なコンテキストを提供するために、（プレビュー版の）**Grounding with Google Image Search** も含まれます。

顧客向けのアプリで **Grounding with Google Search** をデプロイすることには、特定の運用上およびコンプライアンス上のルールが伴います。

- **検索候補の表示要件。** API の応答に **Google Search Suggestions**（以前は Search Entry Points と呼ばれていました）が含まれる場合、本番のアプリケーションは、サービス固有の規約と料金の条件に基づく免除が適用されない限り、提供された検索候補のチップを表示しなければなりません。チップは、提供された HTML と CSS（`renderedContent`）を使って描画し、グラウンディングされた応答の幅に合わせ、ライトモードとダークモードの両方に綺麗に適応させ、中間画面や、並べて表示される競合する検索結果を挟まずに、タップすると直接 Search の結果ページに遷移させる必要があります。
- **設定と上限。** カスタム temperature に対応するモデルでは、Google は検索のグラウンディングの開始値として `1.0` を推奨しています。設定前に対象モデルを確認してください。このサービスの既定の上限は、1 日あたり **100 万件のグラウンディングプロンプト** です。緯度と経度（`latLng`）による地理的なローカライズをサポートし、特定のドメインの除外（`exclude_domains`）を許可し、`robots.txt` の `Google-Extended` を通じた発行者のオプトアウトを尊重します。
- **ツールの組み合わせと Gemini 3 の請求。** Gemini API では、同じ `generateContent` のリクエストで、検索ツール（`googleSearch`）と検索以外のツール（関数呼び出しや RAG Engine の取得など）を混在させることはできません。複数のツールは、すべてのツールが検索ツールである場合にのみサポートされます。**Gemini 3** モデルでは、課金は Gemini が生成し Search に送信した検索クエリごとに数えられます。つまり、1 つの複雑な顧客のプロンプトが、複数の課金対象の検索クエリを引き起こすことがあります。

### Gemini for customer experience：コマース、サポート、コーチング

**Gemini for customer experience**（**Gemini for CX**）は、検索、ショッピング、購入後のサービスを、言語やアクセントをまたいで自然なリアルタイムの音声を実現するネイティブの音声モデルと、**Universal Commerce Protocol（UCP）** や **Agent Payments Protocol（AP2）** を含むオープンプロトコルとともに、単一のプラットフォームに統合します。そのコアの提供内容は、顧客のライフサイクル全体をカバーします。

- **AI Commerce Search。** 基本的なキーワードの検索バーを、コマース向けに調整された LLM に置き換えます。この LLM は、ショッパーの意図を理解し、パーソナライズされた結果と推薦を提供し、AI を活用した要約と複数ターンの回答を生成して、コンバージョンと訪問者あたりの売上を高めます。
- **Shopping agent（プレビュー中）。** 商品の発見から会計まで、専用のマルチモーダルなショッピングのコンシェルジュとして機能します。リアルタイムの在庫を確認し、複雑なカートを作成し、ロイヤルティプログラムやプロモーションを適用し、同意に基づいたアクションを実行します。
- **Customer Experience Agent Studio。** あらゆるスキルレベルの従業員が、エンジニアリングの手間をほとんどかけずに、数日で 24 時間対応のマルチモーダルなサポートエージェントを構築、テスト、デプロイできる、ドラッグアンドドロップのキャンバスです。これらのサポートエージェントは **Shopping agent** と直接接続するため、すべてのサービスのやり取りで過去のショッピングのコンテキストが保持されます。
- **Agent Assist。** **AI Coach** と **AI Trainer** を通じて、有人のカスタマーサービスのオペレーターに、その場でのコーチング、次に取るべき最善のアクションのガイダンス、パーソナライズされたトレーニングのシミュレーションを提供します。これにより、チームは、より高い精度で問題をより速く解決し、同時に燃え尽き症候群と離職を減らせます。
- **Customer Experience Insights。** オペレーション全体にわたる顧客の会話を分析し、リアルタイムの品質保証とより良い結果のために、自然言語でサービスのトレンドを明らかにします。
- **Food Ordering agent。** レストラン向けに専用に作られており、モバイル、Web、電話、キオスク、車内システムをまたいだ多言語のマルチモーダルな注文を処理し、一貫したブランドの声を保ちます。

| 機能または製品 | 主な顧客との接点 | 主なデータまたは AI の仕組み | 主なビジネス上の成果 |
|---|---|---|---|
| **Grounding with Agent Search** | Web のヘルプセンター、社内外の Q&A アプリ | 最大 10 件の Web サイトまたは Cloud Storage のドキュメントデータストアに対する RAG | 独自のコンテンツに基づく、事実に即した引用付きの回答 |
| **Grounding with Google Search** | オープンワールドの質問、時事問題、視覚的なコンテキスト | 検索候補を伴う、公開された Google の Web と画像の検索 | インライン引用付きの最新の世界の知識 |
| **AI Commerce Search** と **Shopping agent** | デジタルのストアフロントでの発見と会計 | コマース向けに調整された LLM、マルチモーダルな推論、UCP と AP2 | コンバージョンの向上、カートの完了、訪問者あたりの売上の増加 |
| **Customer Experience Agent Studio** | 24 時間対応の音声およびチャットによる顧客サポート | ドラッグアンドドロップのワークフローのキャンバス、ネイティブのリアルタイム音声、Shopping agent のコンテキストの共有 | 履歴を繰り返さずに、より速いセルフサービスでの解決 |
| **Agent Assist** と **Customer Experience Insights** | ライブのコンタクトセンターのオペレーターとサービスの QA | リアルタイムの AI Coach、AI Trainer のシミュレーション、自然言語によるトレンド分析 | 対応時間の短縮、オペレーターの燃え尽き症候群の軽減、データに基づく QA |

## 実際の仕組み

小売の CX チームは、ストアフロントの検索、セルフサービスのサポート、ライブのコンタクトセンターの運用をまたぐ、連携したロールアウトを設計します。

```text
小売向けオムニチャネル顧客体験の構成

1. 店舗での商品検索と購入
   * AI Commerce Searchで、商品カタログの検索意図に合う検索欄を提供する。
   * 買い物支援エージェント (preview)が複数商品のカート作成と会員特典を案内する。
   * ヘルプ・保証のQ&A ウィジェットはGrounding with Agent Search（規則のPDF + サイトのURL）を使い、
     groundingMetadataから文中引用を表示する。

2. 24/7セルフサービス支援
   * Customer Experience Agent Studioで音声とチャットの支援処理経路を展開する。
   * サポート担当エージェントは買い物支援エージェントから過去のやりとりを直接参照する。

3. 担当者対応と品質確認
   * 複雑な引き継ぎ案件はAgent Assist (AI Coach + AI Trainer)を使って担当者へ引き継ぐ。
   * Customer Experience Insightsがすべての会話記録を監視し、地域別の返金急増を検知する。
```

ポリシーに関する **Agent Search** のグラウンディングを、**AI Commerce Search**、**Customer Experience Agent Studio**、**Agent Assist**、**Customer Experience Insights** と組み合わせることで、この小売業者は、ストアフロントの検索の取り逃しを解消し、繰り返しの引き継ぎをなくし、スーパーバイザーに返金の傾向に対するリアルタイムの可視性を与えています。

:::predict 顧客が今日の営業時間と自分の返金状況を尋ねています。公開ウェブ検索だけで回答全体の根拠を得られますか。
営業時間は最新の公開情報で確認します。返金については本人確認後、権限のある注文システムで照会します。利用できない場合は状況を確認できないと伝えます。
:::

:::warning よくある落とし穴
- **1 回の API 呼び出しで Google Search のグラウンディングと関数呼び出しを組み合わせること。** Gemini API は、同じ `generateContent` の呼び出しで `googleSearch` と、関数呼び出しや RAG Engine などの検索以外のツールを混在させたリクエストを拒否します。検索以外のツールは、別々のリクエストまたはオーケストレーションのステップに分けてください。
- **Google Search のグラウンディングの応答から検索候補を取り除くこと。** Grounding with Google Search が Search Suggestions を返す場合、指定どおりにチップを表示しない（スタイルを変更する、幅を合わせない、Search の結果ページへの直接のタップをさせない）と、免除の対象でない限り、表示要件に違反します。
- **Google Search のグラウンディングに、顧客向けの temperature を低い既定値のままにしておくこと。** カスタム temperature に対応するモデルでは、Google は過度に制限的な設定を避けるため、Grounding with Google Search に `1.0` を推奨しています。変更前に対象モデルを確認してください。
- **ストアフロントの検索とポリシーに関する Q&A を、切り離されたサイロとして扱うこと。** **Customer Experience Agent Studio** が **Shopping agent** とグラウンディングされたポリシーのデータストアに直接接続されていれば、サポートの間に、顧客がカートや注文のコンテキストを繰り返し伝える必要はありません。
- **Gemini 3 の Search グラウンディングのクエリごとの課金を無視すること。** 1 つの複雑なプロンプトが、Gemini 3 に複数の課金対象の Google Search クエリを発行させることがあるため、高いトラフィックの下では、プロンプトの設計とクエリの分岐を監視してください。
:::

:::exam-lens 試験のポイント
- **Grounding with Agent Search**（最大 10 件の独自の Web サイトまたは Cloud Storage のドキュメントデータストア、IAM で制御、インラインの引用）と、**Grounding with Google Search**（公開された Web の知識、1 日あたり最大 100 万プロンプト、検索候補の表示ルール、およびカスタム temperature に対応するモデル向けの `1.0` 推奨値）のどちらを選ぶかを知る。
- 単一の `generateContent` の呼び出しで `googleSearch` と検索以外のツールを組み合わせることに対する **Gemini API** の制限を知り、**Gemini 3** が生成された検索クエリごとにどのように課金するかを理解する。
- Google Cloud のドキュメントに記載されている **Gemini for customer experience**（**Gemini for CX**）の製品を特定する。**AI Commerce Search**、**Shopping agent**、**Customer Experience Agent Studio**、**Agent Assist**（**AI Coach** と **AI Trainer**）、**Customer Experience Insights**、**Food Ordering agent**。
- **Customer Experience Agent Studio** を **Shopping agent** と接続することで、発見とサポートの間で顧客の履歴が保持される仕組みを理解する。
:::

## まとめ

- **Grounding with Agent Search** は、Gemini の回答を、検証可能なインラインの引用と IAM のアクセス制御を備えた、最大 10 件のエンタープライズの Web サイトまたはドキュメントのデータストアに根付かせます。
- **Grounding with Google Search** は、Search Suggestions の表示ルール、1 日あたりのプロンプトの上限、単一種類のツールの制約によって統制された、ライブの公開された Web と画像のコンテキストをモデルにもたらします。
- **AI Commerce Search** と **Shopping agent** は、ストアフロントでの商品の発見、カートの作成、会計のコンバージョンを改善します。
- **Customer Experience Agent Studio** は、ショッピングのワークフローと履歴のコンテキストを共有する、24 時間対応の音声およびチャットのサポートエージェントを迅速にデプロイできるようにします。
- **Agent Assist** は、**AI Coach** と **AI Trainer** によってライブのオペレーターをコーチングし、**Customer Experience Insights** は、顧客の会話をリアルタイムのサービス分析に変えます。
