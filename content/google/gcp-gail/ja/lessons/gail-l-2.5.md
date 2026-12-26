---
id: gail-l-2.5
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-2.5
lang: ja
title: エージェントのツール連携：ツール、API、メモリへのエージェントの接続
summary: AI エージェントが、関数呼び出し、Agent Garden のサンプル、Memory Bank、事前構築された Google Cloud API をどのように使うか、そして Agent Studio と Google AI Studio の違いを解説します。
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/agents
  title: Agents overview
  checked: 2026-12-13
  expect:
  - Agent Studio
  - Agent Gateway
  - Agent Registry
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tools/function-calling
  title: Introduction to function calling
  checked: 2026-12-13
  expect:
  - Fetching data
  - Taking action
  - OpenAPI schema format
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/agent-garden
  title: Agent Garden
  checked: 2026-12-13
  expect:
  - Ready-to-use samples
  - private data stores
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/scale/memory-bank
  title: Agent Platform Memory Bank
  checked: 2026-12-13
  expect:
  - long-term memories
  - Memory poisoning
- url: https://docs.cloud.google.com/document-ai/docs/overview
  title: Document AI overview
  checked: 2026-12-13
  expect:
  - unstructured data from documents
  - Form Parser
- url: https://docs.cloud.google.com/speech-to-text/docs
  title: Cloud Speech-to-Text documentation
  checked: 2026-12-13
  expect:
  - Google speech recognition
  - text transcription
- url: https://docs.cloud.google.com/natural-language/docs
  title: Cloud Natural Language documentation
  checked: 2026-12-13
  expect:
  - sentiment analysis
  - entity analysis
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/migrate/migrate-google-ai
  title: Migrate from Google AI Studio to Gemini Enterprise Agent Platform
  checked: 2026-12-13
  expect:
  - Google AI Studio
  - Provisioned Throughput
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
ある保険会社は、2 つのチームが競合する保険金請求のプロトタイプを構築した後、四半期ごとの AI 予算を見直しています。1 つ目のチームは、個人の API キーを使った Google AI Studio を利用し、モデルに保険の限度額を記憶から推測させました。2 つ目のチームは、Gemini Enterprise Agent Platform 上にエージェントを構築しました。そのエージェントは、アップロードされた事故の写真を読み取り、録音された損害鑑定人との通話を文字起こしし、PDF の修理見積もりを解析し、保険金請求のデータベースを照会し、再訪のたびに各契約者の連絡の希望を記憶します。セキュリティのリーダーは、2 つ目のチームがどのようにしてエージェントが承認されていない支払いを行うのを防いだのかを尋ねています。財務のリーダーは、顧客に公開する前に、なぜ会社がプロトタイプを Google AI Studio から Gemini Enterprise Agent Platform 上の Agent Studio に移行すべきなのかを尋ねています。
:::

## 押さえておくべきこと

### エージェントが関数呼び出しとデータストアを使う仕組み

単独の言語モデルは、プロンプトとそのトレーニングデータからテキストを生成するだけです。Gemini Enterprise Agent Platform 上では、AI エージェントが推論と外部ツールを使って、ワークフローを自動化し、システム全体で情報を発見し、統制された行動を取ります。エージェントを外部システムに接続する中核的な仕組みは 2 つあります。関数呼び出しと、Model Context Protocol（MCP）サーバーです。

関数呼び出し（ツールの使用とも呼ばれます）は、外部ツールの構造化された定義を、OpenAPI スキーマ形式に従ってモデルに与えます。ユーザーがプロンプトを送信すると、モデルは外部ツールが必要かどうかを判断します。モデルはコードを直接実行する代わりに、関数の名前と引数の値を指定した構造化データを返します。アプリケーションまたはエージェントのランタイムが関数を実行し、その結果を `functionResponse` メッセージでモデルに返すことで、モデルは回答を完成させます。関数呼び出しは、2 つの主要なビジネスパターンをサポートします。

- **データの取得。** 通貨換算、天気、ナレッジベースのパッセージ、または BigQuery 向けに SQL クエリに変換された自然言語のクエリなど、最新の事実を取得する。
- **行動の実行。** フォームの送信、サポートチケットの割り当て、アプリケーションの状態の更新、会話の引き継ぎなどの操作を実行する。

エージェントは、Agent Garden と MCP サーバーを通じて、外部 API、プライベートなデータストア、データベースのツールボックスにも接続できます。企業のエージェントはアクセス制御を尊重しなければならないため、Gemini Enterprise Agent Platform はツールの使用を **Agent Identity**、**Agent Registry**、**Agent Gateway** と組み合わせます。Agent Registry は、自社、Google、サードパーティのエージェントと MCP サーバーのための、一元化された照会可能なストアとして機能します。これには、MCP のツール名とマネージドの OAuth 2.0 接続も含まれます。Agent Identity は、デプロイされた各エージェントに一意の SPIFFE 形式の ID を割り当てるため、管理者は Cloud Storage のバケットや BigQuery のデータセットに対して、IAM の権限を直接付与できます。Agent Gateway は、実行時に送信されるすべてのツールまたはエージェントの呼び出しを傍受し、アクセスポリシーを適用して、Model Armor の検査を行います。

### Agent Garden の事前構築されたエージェントのサンプル

チームは、すべてのエージェントのワークフローを一から構築する必要はありません。**Agent Garden** は、Gemini Enterprise Agent Platform 内の厳選されたライブラリであり、検索拡張生成（RAG）、カスタマーサポート、リサーチの統合といった一般的な AI のパターンに対して、すぐに使える事前構築されたエージェントのサンプルを提供します。各サンプルには、Gemini Enterprise Agent Platform の RAG Engine、Gemini Enterprise Agent Platform の Vector Search、Gemini モデルと統合するように構築された、事前に設定されたロジックが含まれています。また、開発者が深いカスタマイズを望む場合のために、GitHub のソースコードも含まれています。

Agent Platform のコンソールから、チームはサンプルを選択し、プロジェクト、リージョン、モデルを設定して、3 つのデプロイオプションのいずれかを選びます。

- **Agents CLI でデプロイする。** 学習者、プロトタイピング、迅速なテストのための、Agent Runtime のインスタンスへの最も速い経路です。
- **Application Design Center で、エンドツーエンドの実装をデプロイする。** ガバナンス付きの Agent Platform などのテンプレートを使った、ローコードのビジュアルな設定の経路です。FinOps のコスト追跡、バージョン管理、コンプライアンス、CI/CD パイプラインを備えた、本格的な本番環境に適しています。
- **Agents CLI で Gemini Enterprise にデプロイして登録する。** エージェントを Agent Runtime にデプロイし、Gemini Enterprise に登録します。これにより、企業のユーザーは、中央のガバナンスの下でエージェントを発見し、呼び出せます。

デプロイの後、チームはチャットインターフェースでエージェントをテストし、デバッグパネルを切り替えて推論とツールの呼び出しを調べ、ツールのメニューを使ってプライベートなデータストアや外部 API を接続できます。

### 短期のセッションと Agent Platform Memory Bank

ビジネスのエージェントは、すべての会話を真新しいものとして扱ったり、何年分もの顧客の履歴を 1 つのプロンプトに詰め込もうとしたりすると、しばしば失敗します。Gemini Enterprise Agent Platform は、短期と長期の状態を、補完し合う 2 つのサービスに分けています。

- **Agent Platform Sessions。** 単一の会話の中で、ユーザーのメッセージ、エージェントの返信、ツールの操作（`SessionEvents`）の時系列の履歴を、ユーザー ID の範囲で維持します。
- **Agent Platform Memory Bank。** 複数のセッションにわたる長期的なメモリを、動的に抽出、統合、保存します。これにより、エージェントは、コンテキストウィンドウを肥大化させることなく、ユーザーの好み、過去のチケット、変化する事実を思い出せます。

静的な文書リポジトリに対する RAG とは異なり、Memory Bank は新しい会話が届くにつれて、継続的に進化します。特定の ID に範囲を絞った類似性検索、カスタマイズ可能な抽出ルール、自動的な有効期限（TTL）の失効、IAM の条件をサポートします。保存されたメモリは複数のセッションにわたって存続するため、チームは **メモリポイズニング** に対して備えなければなりません。メモリに保存された誤った情報や悪意のある情報が、将来のセッションを誤らせる可能性があります。推奨される防御策には、Model Armor の検査、レッドチーミング、重要な行動に対するサンドボックスでの実行、顧客管理の暗号化キー（CMEK）、データの所在地のためのリージョンへのデプロイ、VPC Service Controls が含まれます。

### 事前構築された Google Cloud の AI サービスとデータ API

エージェントは、Gemini の推論を、専門の Google Cloud サービスや事前構築された AI API と組み合わせることがよくあります。長い録音を文字起こししたり、複雑な税務書類を手作業で解析したりするよう汎用モデルに求める代わりに、エージェントは目的に特化した API を呼び出し、成果物をマネージドのデータサービスに保存します。

- **Cloud Storage とデータベース。** エージェントは、生の音声、PDF、成果物を Cloud Storage のバケットに保存します。また、IAM で範囲を絞った権限とデータベースのツールボックスを通じて、構造化された運用データや BigQuery のデータセットを照会します。
- **Cloud Speech-to-Text。** Google の音声認識をアプリケーションに統合し、エージェントがストリーミング、短い、または長い音声を送信して、正確なテキストの文字起こしを受け取れるようにします。
- **Document AI。** 文書の非構造化データを、データベースに適した構造化されたフィールド、表、キーと値のペアに変換します。チームは、Enterprise Document OCR、構造化フォーム向けの Form Parser、文脈を理解したチャンク向けの Gemini layout parser、またはカスタムの抽出器、分類器、分割器などのプロセッサを選択し、その出力を Cloud Storage、BigQuery、Agent Search と統合します。
- **Cloud Natural Language API。** 感情分析、エンティティ分析、エンティティの感情分析、コンテンツの分類、構文分析のための、事前構築された自然言語の理解を提供します。

### Google AI Studio と Agent Studio の選択

リーダーは、チームがいつ Google AI Studio にとどまり、いつ Gemini Enterprise Agent Platform 上の Agent Studio に移るべきかをよく尋ねます。Google AI Studio は、個人の Google アカウントと API キーの認証を使って Gemini API（`generativelanguage.googleapis.com`）にアクセスするためのブラウザインターフェースです。初期の個人的な実験には適していますが、企業向けのサービスレベルアグリーメント（SLA）、コンプライアンス認証、専用のキャパシティ、MLOps のツールが欠けています。さらに、Gemini API の無料枠では、プロンプトと応答が Google の製品の改善に使用される場合があります。

| 比較の観点 | Google AI Studio（Gemini API） | Gemini Enterprise Agent Platform 上の Agent Studio |
|---|---|---|
| エンドポイントとサインアップ | Google アカウントによる `generativelanguage.googleapis.com` | Google Cloud の課金アカウントによる `aiplatform.googleapis.com` |
| 認証とセキュリティ | API キーまたは OAuth | IAM のサービスアカウント、OAuth、Virtual Private Cloud |
| コンプライアンスと SLA | SLA なし。HIPAA や SOC2 のコンプライアンス認証なし | 24 時間対応の企業向けサポート、SLA、HIPAA、SOC2、データの所在地、CMEK |
| モデルとキャパシティへのアクセス | グローバルエンドポイント上の Google のモデル | Model Garden の Google とサードパーティのモデル、Provisioned Throughput |
| データプライバシーの保証 | 無料枠のデータは Google の製品の改善に使われる可能性がある（有料枠では使われない） | プロンプト、応答、データは Google の製品の改善に決して使用されない |
| ライフサイクルと MLOps | 標準の機能セット。MLOps のスイートはなし | フルの MLOps：モデルのチューニング、評価、Model Monitoring、Model Registry |

Google AI Studio から Agent Studio に移行する際、チームは必要な Google Cloud の API を有効にし（Gemini Enterprise Agent Platform API、Cloud Storage API、Cloud Logging API、Cloud Monitoring API、Cloud Trace API を含む）、ダウンロードしたプロンプトのファイルをインポート用に JSON に変換し、チューニング用のデータセットを Cloud Storage にアップロードし、カスタムモデルを Agent Platform 上で再トレーニングし、使われていない API キーを削除します。

## 実際の仕組み

保険金請求のチームは、データベースへの書き込みが実行される前に、受け付けた各顧客のリクエストを、Gemini Enterprise Agent Platform 上の統制されたツールのパイプラインに対応付けます。

```text
1. 受付（Cloud Storage + Cloud Speech-to-Text + Document AI）
   * 契約者が修理請求書PDFと録音した通話音声をCloud Storageへアップロードする。
   * エージェントがDocument AI Form Parserを呼び出し、明細、業者、合計額を抽出する。
   * エージェントがCloud Speech-to-Textを呼び出し、通話音声を文字起こしする。
   * エージェントがCloud Natural Language APIを呼び出し、感情を評価してエンティティを検出する。

2. 文脈と記憶（Function Calling経由のMemory Bank + BigQuery）
   * エージェントがMemory Bank RetrieveMemoriesを呼び出す（契約者ユーザーIDに範囲を限定）。
   * モデルがOpenAPIスキーマを使ってget_policy_coverage(policy_id="POL-4419")を選ぶ。
   * Agent GatewayがSPIFFE Agent IdentityとModel Armor ポリシーを検証する。
   * ランタイムがBigQueryの保険金請求テーブルを照会し、functionResponseで補償限度額を返す。

3. 承認を伴う操作（人の確認 + 記憶の更新）
   * DB内の請求状態を更新する操作案は、利用者または査定担当者の確認を必要とする。
   * 承認後、Memory Bank GenerateMemoriesが次回以降の希望連絡方法を記録する。
```

このワークフローは、機密性の高い顧客のファイルを統制された Google Cloud の境界の内側に保ち、すべての外部呼び出しを Agent Gateway を通してルーティングし、読み取りの検索と、状態を変更する行動を分離します。

:::predict 再度電話してきた顧客が先月の保険金請求について尋ねています。エージェントのメモでは未処理ですが、請求 API では処理済みです。どちらを回答に使いますか。
アクセス権と請求の識別情報を確認してから、システムの最新記録を使います。過去のメモは会話の背景として扱います。どの請求を取得したか確認できなければ、担当者に照合を依頼します。
:::

:::warning よくある落とし穴
- **一度に多くのアクティブなツールをエージェントに与えること。** 重複する関数が多すぎると、誤ったツールや最適でないツールを選ぶリスクが高まります。関連するツールだけを有効にし、10～20 個程度を目安となる推奨最大数とします。これは指針であり、最低数や固定上限ではありません。ツールカタログが大きい場合は、会話のコンテキストに応じて動的に選択します。
- **検証せずに影響の大きい書き込みを実行すること。** ユーザーの確認なしに、関数呼び出しでデータベースを更新したり注文を送信したりすることを許すと、モデルの引数が誤っている場合に、高くつくミスにつながるリスクがあります。
- **関数とパラメータの説明を曖昧に書くこと。** モデルは、適切なツールを選び、有効な入力を与えるために、スキーマの名前、説明、そして強い型のパラメータ（列挙型や整数など）に依存します。
- **本番のアプリを Google AI Studio の無料枠に置いたままにすること。** 個人の API キーで、規制の対象となる、または顧客に公開するワークロードを実行すると、SLA、HIPAA と SOC2 のコンプライアンス、VPC の統制、企業のデータプライバシーの約束を犠牲にすることになります。
- **Memory Bank のガバナンスの統制を省略すること。** リージョンの分離、TTL の制限、Model Armor のチェックなしにセッションをまたぐ事実を保存すると、将来のセッションがメモリポイズニングとコンプライアンス違反にさらされます。
:::

:::exam-lens 試験のポイント
- 関数呼び出しが、データの取得と行動の実行のためにモデルを外部システムに橋渡しすること、そして Agent Registry と Agent Gateway が MCP サーバーとツールのトラフィックを統制することを知る。
- Agent Garden を、事前構築されたエージェントのサンプルの供給源として認識する（RAG、データベースのツールボックス、Application Design Center の企業向けデプロイのオプションを含む）。
- Agent Platform Sessions（単一の会話のイベント履歴）と Agent Platform Memory Bank（セッションをまたぐ長期的なパーソナライゼーション）を区別する。
- Google Cloud の事前構築された API をエージェントのタスクに対応付ける。音声の文字起こしには Cloud Speech-to-Text、非構造化文書を構造化データに変えるには Document AI、感情分析とエンティティ分析には Cloud Natural Language API。
- Google AI Studio から Gemini Enterprise Agent Platform 上の Agent Studio に移行すべきときを特定する。企業の SLA、IAM、コンプライアンス（HIPAA、SOC2）、Model Garden の幅広さ、Provisioned Throughput、フルの MLOps。
:::

## まとめ

- エージェントは、OpenAPI で定義された関数呼び出し、MCP サーバー、そして Agent Identity、Agent Registry、Agent Gateway によって統制されるプライベートなデータストアを通じて、外部の環境とやり取りします。
- Agent Garden は、すぐに使えるサンプルによって提供を加速し、Application Design Center を通じて、迅速な CLI によるプロトタイピングや、統制された企業へのロールアウトをサポートします。
- Agent Platform Sessions は現在の会話の履歴を追跡する一方、Agent Platform Memory Bank は、IAM と Model Armor の保護の下で、セッションをまたぐユーザーの事実を抽出し統合します。
- Cloud Storage、BigQuery、Cloud Speech-to-Text、Document AI、Cloud Natural Language API などの事前構築されたサービスは、カスタムの ML トレーニングなしに、エージェントに専門的な機能を与えます。
- Google AI Studio は初期の個人的なプロトタイピングに適しています。一方、Gemini Enterprise Agent Platform 上の Agent Studio は、企業のセキュリティ、SLA、コンプライアンス、専用のキャパシティ、フルの MLOps を提供します。
