---
id: pca-l-2.5
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.5]
lang: ja
title: "事前構築済みのAI API、Gemini Enterpriseの機能、ソリューションにおけるModel Garden"
summary: "Googleの AI API(ビジョン、音声、翻訳、ドキュメント、検索と会話)、AIエージェントやNotebookLMなどのGemini Enterpriseの機能、Model Gardenのモデルを、業務ワークフローに選んで統合する方法です。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/vision/docs
    title: "Cloud Vision documentation"
    checked: 2026-11-24
    expect: ["vision"]
  - url: https://cloud.google.com/speech-to-text/docs
    title: "Speech-to-Text documentation"
    checked: 2026-11-24
    expect: ["speech"]
  - url: https://cloud.google.com/vertex-ai/generative-ai/docs/model-garden/explore-models
    title: "Model Garden overview"
    checked: 2026-11-24
    expect: ["model garden"]
  - url: https://docs.cloud.google.com/gemini/platform/models/evaluation/dataset?hl=en
    title: "Prepare your evaluation dataset (Google Cloud)"
    checked: 2026-12-23
    expect: ["prompt", "response", "reference"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief サポートポータルが事前学習済みAI APIとModel Gardenで開発を加速
ある不動産管理会社は、1四半期以内にAIで手早く成果を出したいと考えています。スキャンされた賃貸契約書を読み取り、日付と家賃を抽出すること。入居者との電話を文字起こしして要約すること。3,000件の規約文書をもとに入居者の質問に答える検索ボックスを追加すること。そして、社内のナレッジを使って管理者の返信を下書きするアシスタントを用意することです。同社の開発者は2人で、データサイエンティストはいません。アーキテクトは、カスタムのモデル学習を行わずに価値を生み出す、事前構築済みのサービスとモデルを選ばなければなりません。
:::

## 事前学習済みAPI、基盤モデル、独自学習を適切に選択する

### 事前構築済みのAI API

Google Cloudには、機械学習の学習を必要としないAPIがあります。

| APIファミリー | 役割 | 利用例 |
|---|---|---|
| ビジョン | 画像のラベル付け、テキスト(OCR)、物体、顔(ポリシーの制限付き)、セーフサーチ | メーターの写真にある文字を読み取る |
| ドキュメント処理(Document AI) | 事前学習済みまたはカスタムの抽出機能で、フォーム、請求書、契約書から構造化データを抽出する | 賃貸契約の日付と家賃の抽出 |
| Speech-to-Text と Text-to-Speech | 音声の文字起こしと音声合成 | 通話の文字起こし |
| 翻訳 | テキストと文書の翻訳 | 多言語の入居者へのメッセージ |
| 動画 | 動画内のラベル、ショット、テキストの検出 | 点検動画 |
| 自然言語 | エンティティ、感情、分類 | 苦情のルーティング |
| 検索と会話 | 自社コンテンツに対するエンタープライズ検索と、それを根拠にしたチャット体験 | 入居者からの質問への回答 |

事前構築済みAPIは、リクエストごと、または単位ごと(ページ、分、文字数)に課金されます。タスクがAPIの想定する用途に合う場合は、最も速い方法です。

### Geminiモデルと Gemini Enterprise

**Geminiモデル**は、テキスト、画像、音声、動画、コードを1つのモデルで扱います。管理型AIプラットフォームのAPIを通じて利用します。よくある使い方は、要約、構造化出力による抽出、分類、下書き作成、マルチモーダルな理解です。**Gemini Enterprise**は、社員にAIアシスタントと**AIエージェント**を提供します。企業のデータソースに接続され、権限が尊重されます。また、**NotebookLM**のようなツールも含みます。NotebookLMでは、利用者が選んだ文書をもとに質問の根拠を示し、引用付きの回答を得られます。

### Model Garden

**Model Garden**は、Googleのモデル、パートナーのモデル、オープンモデルのカタログです。テストしたり、エンドポイントにデプロイしたり、多くの場合はチューニングしたりできます。サイズ、ライセンス、言語、コストの点で、標準のモデルより特定のオープンモデルやパートナーモデルが適している場合に使います。

### 統合のパターン

- アプリケーションからの**同期API呼び出し**(利用者が文書をアップロードしたときにフィールドを抽出する)。
- 大量の未処理データに対する、Cloud Runジョブまたはパイプラインを使った**バッチ処理**。
- **イベント駆動**: Cloud Storageにファイルが置かれると、イベントが処理を起動し、結果がBigQueryやデータベースに届く。
- **人の介在(Human in the loop)**: 信頼度が低い結果はレビューのキューに入る。
- **グラウンディング**: 誤答を減らすため、取得した社内文書を根拠にし、引用を付けて回答を作る。

### 選択の手順

1. 事前構築済みAPIでタスクを直接解決できるか。できれば、それを使います。
2. 社内の知識を使う言語タスクやマルチモーダルなタスクか。その場合は、グラウンディングを使ったGeminiか、エンタープライズ検索を使います。
3. 社員が多くの情報源をまたいでアシスタントを必要としているか。その場合は、Gemini Enterpriseのエージェントと NotebookLM を使います。
4. コスト、ライセンス、言語の理由で特定のモデルが必要か。その場合は、Model Gardenを使います。
5. その後に初めて、カスタムの学習を検討します。

### 価値の測定

AI機能を拡大する前に、役に立っているかを測定します。賃貸契約1件あたりの節約時間、エスカレーションなしで処理された通話の件数、チケットを起こさずに答えられた入居者の質問の数、返信の下書きに管理者が費やした時間などです。数週間にわたって、パイロットグループと対照グループを比較します。1件あたりの費用は小さくても時間を節約しない機能は、拡大する価値がありません。

## AIアプリ向けにグラウンディング、評価、プライバシー境界を設ける

アーキテクトによる四半期の計画は次のとおりです。

1. **賃貸契約**: 契約書用または独自のカスタム抽出機能を備えたDocument AIが、Cloud Storageのバケットからスキャンされた契約書を処理します。信頼度スコア付きの抽出フィールドはBigQueryに格納されます。信頼度が0.85未満の項目は、レビュー画面に回されます。
2. **通話**: Speech-to-Textが録音を文字起こしします(回線で録音の同意通知を流します)。Geminiが各通話を固定のJSON構造(トピック、問題、要求された対応、緊急度)に要約し、チケットと一緒に保存します。
3. **入居者向け検索**: 3,000件の規約文書を対象にしたエンタープライズ検索アプリです。回答には情報源を引用し、入居者ポータルに組み込みます。
4. **管理者アシスタント**: 文書リポジトリとチケットシステムへのコネクタを備えたGemini Enterpriseです。管理者は、特定の建物の文書についてNotebookLMのノートブックを使います。

構造化出力を使う、通話の要約ステップは次のとおりです。

```python
from google import genai
client = genai.Client(vertexai=True, project="pm-ai", location="europe-west1")
schema = {"type": "object", "properties": {
    "topic": {"type": "string"}, "issue": {"type": "string"},
    "requested_action": {"type": "string"},
    "urgency": {"type": "string", "enum": ["low", "medium", "high"]}}}
resp = client.models.generate_content(
    model="gemini-2.5-flash", contents=[transcript_text],
    config={"response_mime_type": "application/json", "response_schema": schema})
```

モデルは学習させません。リリース前に、文書1件、音声1分、千トークンあたりの費用を見積もり、200件のサンプルで品質を確認します。

### 賃貸契約pilotの評価基準を決める

review済みsample 200件をholdout setとして使い、scan page、画質の低い画像、異なる契約書layout、例外的な条項を含めます。各itemについて入力、期待するfield値、抽出結果を記録します。rentと契約日のfield-level exact matchを別々に集計します。全体scoreだけでは、支払いや更新判断に関わる重要fieldの失敗が見えにくくなります。信頼度0.85未満をhuman reviewへ送る基準は、値が正しいという証明ではなく確認先の振り分けとして扱います。

Geminiの通話要約では、本番に近いpromptを用意し、生成した`response`と人が確認した`reference`を対応付けます。[Google Gen AIのevaluation data guide](https://docs.cloud.google.com/gemini/platform/models/evaluation/dataset?hl=en)によると、既存responseの評価には`prompt`と`response`が必要で、`reference`は参照回答を使うmetric向けの任意項目です。pilot前に合格基準を定めます。たとえば高リスクsampleではJSON形式が正しく、urgency判定もすべて正しいことを求めます。そのうえで、対照groupと処理時間、escalation率を比較します。品質、privacy review、完了caseあたり費用がteam目標を満たした場合にだけ拡大します。

### AI機能のガバナンス

事前構築済みのサービスにも、ルールが必要です。どのデータを送ってよいか、どのリージョンで動くか、入力と出力をどれだけ保持するか、顧客に届く前に誰が出力をレビューするか、利用者が誤った回答をどう報告するかを決めてください。必要のない個人データは、Sensitive Data Protectionでマスクします。出力ごとにモデルのバージョンを記録します。家賃の変更のように、法的または財務的な影響を伴う判断には、人によるレビューの段階を残します。

代表サンプルでAPI精度を先行検証し、トークン/API単価を予算監視してください。

:::predict ゼロからの独自学習より事前学習済みGoogle Cloud AI APIを選ぶべき場面はいつですか。
視覚・翻訳・音声・文書抽出など汎用タスクで精度要件を満たし、独自データ準備が不要な場合です。
:::

:::warning データ管理策なしに機密PIIや規制対象プロンプトを送信しない
- **事前構築済みAPIで足りるタスクにカスタム学習を使う。** 数か月を無駄にします。まず事前構築済みの選択肢を確認してください。
- **信頼度の扱いがない。** 品質の低い抽出結果が、確認されないままシステムに入ります。信頼度の低い結果は、人に回してください。
- **グラウンディングされていない回答を顧客に返す。** モデルは間違えることがあります。文書を根拠にし、情報源を示してください。
- **アシスタントの権限を無視する。** 社員が見てはいけない文書を見られてしまいます。元の文書の権限を尊重するコネクタを使ってください。
- **単位ごとの費用を見積もらない。** 従量課金は驚くほど高くつきます。ページ、分、トークンごとに見積もってください。
- **個人データをレビューせずに送る。** データをマスクするか最小限にし、リージョンと保持期間の設定を確認してください。

- **すべての呼び出しに大きなモデルを使う。** 小さく速いモデルは、抽出や分類を、はるかに低いコストでうまくこなすことが多くあります。まず小さいモデルを試し、難しいケースにだけ大きいモデルを使ってください。
:::

:::exam-lens データ準備度と市場投入速度でAIの内製/採用を判断する
- Google AI API(ビジョン、ドキュメント、音声、翻訳、自然言語、検索と会話)を区別し、タスクに合うものを選べること。
- Geminiモデルを、構造化出力とグラウンディングを使って統合できること。
- Gemini Enterpriseのエージェントと NotebookLM が何を提供するか分かっていること。
- Model Gardenを使って他のモデルを選び、デプロイできること。
- 事前構築済みAPIからカスタム学習までの段階的な順序を理解していること。

主なポイント:

- 事前構築済みAPIは、学習なしで一般的なタスクを解決します。
- Geminiモデルは言語タスクとマルチモーダルなタスクを扱います。社内データでグラウンディングしてください。
- Gemini EnterpriseとNotebookLMは、権限を尊重しながら社員にアシスタントとエージェントを提供します。
- Model Gardenは、特定のニーズに合う代替モデルを提供します。
- 信頼度のしきい値、人によるレビュー、費用の見積もり、データガバナンスが、AI機能を安全に公開するための条件です。
:::
