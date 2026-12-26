---
id: clf-l-3.7
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: ja
title: "AI と機械学習の用途に合わせて Transcribe、Comprehend、Textract、Bedrock を選ぶ"
summary: "AWS AI service、SageMaker AI と Bedrock の違い、document extraction、human oversight を含む責任ある AI 運用を解説します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon sagemaker ai, amazon lex"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SageMaker AI", "Build, train, and deploy ML and foundation models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock? (AWS documentation)"
    checked: 2026-12-24
    expect: ["foundation models"]
  - url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
    title: "What is Amazon Lex V2? (AWS documentation)"
    checked: 2026-12-24
    expect: ["conversational interfaces"]
  - url: https://docs.aws.amazon.com/decision-guides/latest/decision-guides/bedrock-or-sagemaker.html
    title: "Amazon Bedrock or Amazon SageMaker AI? (AWS Decision Guide)"
    checked: 2026-12-24
    expect: ["Amazon Bedrock", "Amazon SageMaker AI"]
  - url: https://docs.aws.amazon.com/textract/latest/dg/sync.html
    title: "Process single-page documents synchronously with Amazon Textract (AWS documentation)"
    checked: 2026-12-24
    expect: ["single-page documents", "JPEG, PNG, PDF, and TIFF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 保険請求の AI 自動化
保険会社は、請求書類の振り分けと顧客対応を改善したい一方、保険判断を無人で委ねることはできません。既存の AI service と custom model、foundation model の違いを見極め、人が判断を承認する運用を設計します。
:::

ある保険会社では毎日 5,000 件の保険金請求書がスキャン済み PDF として届き、事務員が手作業で請求システムに項目を入力しています。顧客は営業時間外でも電話で請求を報告したいと考えています。苦情対応チームは怒っている顧客のメールを見つけるためにすべてのメールを読んでおり、2 名のデータサイエンスチームは不正の可能性が高い請求を予測するモデルを構築したいと考えています。運用責任者はクラウドアーキテクトに、各グループに適した AWS サービスと、そのうち機械学習のスキルが必要なものはどれかを尋ねました。

## AWS の AI と Machine Learning の 3 つの層

### AWS における AI の 3 つのレイヤー

AWS は 3 つのレベルで AI および機械学習サービスを提供しています。自分で構築する部分が増えるほど制御性が高まり、必要なスキルも高くなります。

| レイヤー | 提供されるもの | 必要なスキル | 例 |
|---|---|---|---|
| **AI サービス** | 一般的なタスク向けに API 経由で提供される学習済みモデル | 開発者が API を呼び出すのみ。ML スキル不要 | Textract、Comprehend、Rekognition、Lex、Polly、Transcribe、Translate |
| **生成 AI サービス** | 基盤モデルとアシスタント | プロンプト設計、アプリ統合 | Amazon Bedrock、Amazon Q |
| **ML プラットフォーム** | 独自モデルを構築、学習、デプロイするツール | データサイエンティスト、ML エンジニア | Amazon SageMaker AI |

### 既製の AI サービス

| サービス | タスク | 保険会社での例 |
|---|---|---|
| **Amazon Textract** | スキャン文書から活字や手書き文字、フォーム、表を抽出 | 請求書の項目を読み取る |
| **Amazon Comprehend** | 自然言語処理: エンティティ、キーフレーズ、感情、言語 | ネガティブ感情で怒っているメールを検知 |
| **Amazon Rekognition** | 画像や動画の分析: 物体、シーン、顔、テキスト、不適切なコンテンツ | 損傷写真に車両が写っているか確認 |
| **Amazon Lex** | 音声とテキストによる対話型インターフェース（チャットボット）を構築 | 営業時間外の電話請求受付 |
| **Amazon Polly** | テキストを自然な音声に変換 | 電話口で請求ステータスを読み上げる |
| **Amazon Transcribe** | 音声をテキストに変換 | 録音通話を文字起こしして確認 |
| **Amazon Translate** | 言語間でテキストを翻訳 | 他言語で届いた請求書を翻訳 |
| **Amazon Kendra** | 社内文書を対象としたインテリジェント検索 | 質問形式で保険約款文書を検索 |

これらのサービスは従量課金制です。API にデータを送るだけで結果が返ります。サーバー選択やモデル学習は不要ですが、一部のサービスではカスタムラベルやカスタム語彙を追加できます。

### Amazon SageMaker AI

**Amazon SageMaker AI** は、機械学習モデルを構築、学習、デプロイするためのフルマネージドサービスです。データ準備用ノートブック、スケーラブルなコンピューティングでのマネージド学習、自動モデルチューニング、予測を提供するエンドポイントを備えています。自社の請求履歴で学習させる不正検知モデルのように、既製サービスでは対応できない場合にデータサイエンティストが利用します。SageMaker AI は ML インフラの構築・運用作業を取り除きますが、データとモデルを理解する必要性は残ります。

### Amazon Bedrock

**Amazon Bedrock** は、Amazon や他の AI 企業が提供する**基盤モデル（foundation models）**へ単一の API からアクセスできるようにします。インフラを管理せずに、テキスト生成、要約、質問応答、エージェント構築が可能です。自社データでモデルをカスタマイズしたり、検索機能を通じて社内知識と連携させたりできます。顧客への返信案作成や長い請求ファイルの要約といった生成 AI アプリケーションに適しています。

### Amazon Q

**Amazon Q** は AWS の生成 AI アシスタントです。**Amazon Q Developer** は開発者や IT 担当者がコードの作成、説明、トラブルシューティングを行い、AWS リソースを理解するのを支援します。**Amazon Q Business** はアクセス制御を維持しながら、企業独自のデータソースを使って質問に答えたりタスクを実行したりします。

### サービスの選び方

| 要件 | 選択するサービス |
|---|---|
| OCR、翻訳、音声処理などの一般的なタスク | AI サービス（Textract、Translate、Transcribe） |
| チャットボットまたは音声ボット | Amazon Lex |
| 基盤モデルを使った生成 AI アプリ | Amazon Bedrock |
| 開発者向けまたは社内知識向けアシスタント | Amazon Q |
| 自社データで学習させたカスタムモデル | Amazon SageMaker AI |

## 既製 AI service を素早く選ぶ

## AI request を確認して service を選ぶ

### 受付書類を read-only で文字起こしする

Amazon Textract は文書画像から文字、表、form field を抽出します。training fixture の CLI 例は `s3://oca-training-claims/sample-claim.pdf` を解析するものです。これは例の値であり、実 AWS 呼び出しや実顧客データを使う指示ではありません。実際の利用では承認済みの S3 object と IAM scope を確認します。

```bash
# Extract forms and tables from one synthetic, single-page claim in the training bucket.
aws textract analyze-document \
  --region eu-west-1 \
  --document '{"S3Object":{"Bucket":"oca-training-claims-example","Name":"sample/claim-48213.pdf"}}' \
  --feature-types FORMS TABLES \
  --query '{Pages:DocumentMetadata.Pages,BlockTypes:Blocks[].BlockType}' \
  --output json
```

返却 JSON の block と confidence は抽出結果を確認する材料で、保険請求の妥当性や顧客の意図を自動で承認するものではありません。低 confidence、欠落ページ、手書き欄があれば担当者へ回します。Amazon Comprehend は文章の sentiment/entities、Amazon Bedrock は managed foundation model access、SageMaker AI は custom model build/train/deploy の選択肢です。AI の出力には責任者、許可 data、誤判定時の escalation path を設定します。

### 実際の仕組み

アーキテクトは各チームの要件をサービスに対応づけます。

```text
チーム            要件                                サービス
請求受付          1 日 5,000 件のスキャン帳票読取     Amazon Textract（フォームおよび表）
コールセンター    営業時間外の音声請求受付            Amazon Lex ボット、Amazon Polly 音声
                                                      （コンタクトセンター経由）
苦情対応          怒っているメールの抽出              Amazon Comprehend 感情分析
データサイエンス  不正予測モデル                      Amazon SageMaker AI
請求担当者        長い請求ファイルの要約              Amazon Bedrock 基盤モデル
```

### 受付フロー

1. スキャンされた PDF が S3 バケットに保存されます。
2. S3 イベントが Lambda 関数を起動します。
3. 関数が Textract を呼び出し、文書のフォームと表を分析します。
4. Textract は「証券番号」とその値のようなキーと値のペアを、信頼度スコア付きで返します。
5. 関数は抽出項目を請求データベースに書き込みます。信頼度が低い項目のみ事務員の確認キューへ回します。

```text
aws textract analyze-document --document '{"S3Object":{"Bucket":"claims-inbox","Name":"2026/11/claim-48213.pdf"}}' --feature-types FORMS TABLES
```

事務員はすべての項目を手入力する必要がなくなり、不確実な項目だけを確認すればよくなります。

### 不正検知モデル

データサイエンスチームは 2 年分のラベル付き請求データを S3 にエクスポートし、SageMaker AI ノートブックで特徴量を準備し、マネージドコンピューティングでモデルを学習させてエンドポイントにデプロイします。請求システムは新しい請求ごとにエンドポイントを呼び出してリスクスコアを取得します。不正手口の変化に合わせて、チームは四半期ごとに再学習をスケジュールします。

### 責任ある AI の運用

アーキテクトは設計に 2 つのルールを加えます。モデルがフラグを立てた請求を却下する前には必ず人間が確認すること、そして顧客グループ間で不公平なバイアスが生じていないかモデルの結果を点検することです。AWS は Bedrock と SageMaker AI の両方で責任ある AI の実践を文書化しており、試験でも人間によるレビューと監視が顧客の責任として残ることが問われます。

### よくある落とし穴

- **既製の AI サービスで対応できるタスクに SageMaker AI を選ぶこと。** Textract や Translate が使えるなら、学習不要のそちらを利用してください。
- **Lex と Polly、Transcribe を混同すること。** Lex は対話を構築します。Polly はテキストを読み上げます。Transcribe は音声をテキストに変換します。
- **Bedrock がモデルをゼロから学習させると思い込むこと。** 既存の基盤モデルへのアクセスを提供し、必要に応じてカスタマイズできます。
- **Comprehend と Textract を混同すること。** Textract は文書からテキストを抽出します。Comprehend はテキストの意味を分析します。
- **AI の出力に確認が不要だと考えること。** 顧客に影響する判断には必ず人間を介在させてください。

### 試験のポイント

- Textract、Comprehend、Rekognition、Lex、Polly、Transcribe、Translate などの既製 AI サービスを業務タスクに対応づける。
- SageMaker AI がカスタムモデルの構築、学習、デプロイ向けであることを把握する。
- Amazon Bedrock を基盤モデルおよび生成 AI アプリ向けサービスとして識別する。
- Amazon Q を開発者およびビジネスユーザー向けの生成 AI アシスタントとして識別する。
- AI サービスは ML 専門知識が不要である一方、SageMaker AI は必要であることを理解する。

### まとめ

- AWS の AI サービスは、文書、テキスト、画像、音声、チャット向けの学習済みモデルを API 経由で提供します。
- Textract は文書を読み取り、Comprehend はテキストを分析し、Rekognition は画像と動画を分析します。
- Lex はチャットボットを構築し、Polly は話し、Transcribe は聞き取り、Translate は翻訳します。
- SageMaker AI はカスタムモデルの構築、学習、デプロイを行います。
- Bedrock は基盤モデルへのアクセスを提供し、Amazon Q は生成 AI アシスタントです。

:::predict 確認前に予測する: 録音通話の transcript 化、怒りを表す顧客 email の検出、GPU を自主管理せず foundation model で長い請求 file を要約するには、それぞれどの AWS service が適切ですか。
**Amazon Transcribe、Amazon Comprehend、Amazon Bedrock** です。音声 recognition、文章分析、managed foundation model application の役割を区別します。
:::
:::warning AI/ML の混同
- Amazon Bedrock は managed foundation model application 向けで、customer の custom model training platform そのものではありません。custom model の build/train/deploy は SageMaker AI を検討します。
- Textract は文書から text/form/table を抽出し、Comprehend は文章の言語的特徴を分析します。
- model output は業務判断の承認や責任者レビューの代わりになりません。
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.7 AI/ML) の確認点
- Transcribe は音声から text、Comprehend は natural language 分析、Textract は文書抽出です。
- Bedrock は foundation model を使う generative AI application、SageMaker AI は custom ML workflow です。
- managed service を選んでも data scope、output review、escalation の owner は必要です。
:::

:::warning マネージド AI の結果にも承認責任者が必要
Textract が読み取った保険金額を元の書類と照合し、差分や未抽出の欄は担当者が確認します。ページ数だけを根拠に保険金の支払いを承認しないでください。
:::

:::exam-lens clf-3.7 の AI サービス
書類のテキストやフォーム抽出は Textract、音声の文字起こしは Transcribe、既存の基盤モデルを使う生成 AI アプリは Bedrock、モデルの構築や学習が必要なら SageMaker AI を検討します。
:::
