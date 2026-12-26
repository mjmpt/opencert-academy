---
id: aif-l-3.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.1
lang: ja
title: AWS における RAG（検索拡張生成）とベクトルストア
summary: RAG が自社のドキュメントに基づいて基盤モデルの回答を根拠づける仕組み、Amazon Bedrock Knowledge Bases のパイプライン、および埋め込みを保存する AWS データベース（OpenSearch Service、pgvector を備えた
  Aurora および RDS for PostgreSQL、Neptune Analytics、S3 Vectors）を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
  title: Amazon Bedrock Knowledge Bases
  checked: 2026-11-24
  expect:
  - knowledge bases
  - retrieval augmented generation
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-setup.html
  title: Prerequisites for using a vector store you created for a knowledge base (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - neptune analytics
  - amazon s3 vectors
  - aurora
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
  title: k-NN search (Amazon OpenSearch Service)
  checked: 2026-11-24
  expect:
  - vector
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/AuroraPostgreSQL.VectorDB.html
  title: Aurora PostgreSQL as a vector database (pgvector)
  checked: 2026-11-24
  expect:
  - pgvector
- url: https://docs.aws.amazon.com/neptune-analytics/latest/userguide/vector-index.html
  title: Vector indexing in Neptune Analytics
  checked: 2026-11-24
  expect:
  - vector search index
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - chunking
  - semantic chunking
  - hierarchical chunking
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
ある製造業のフィールドエンジニアは、毎日何十回もヘルプデスクに電話をかけ、「ポンプモデル P-400 の M12 ボルトのトルク設定値はいくつか」といった質問をしています。答えは、Amazon S3 に保存されている 9,000 件の PDF サービスマニュアル、技術速報、スプレッドシートの中にあります。基盤モデル単体を使った試験的なチャットボットは、マニュアルを見たことがなかったため、自信満々に誤ったトルク値を回答してしまいました。サービスディレクターはプロジェクトチケットを起票し、「回答は必ず自社のドキュメントから生成し、どのドキュメントを参照したかを示し、エンジニアリング部門が新しい技術速報を公開したら常に最新の状態に保つこと」と指示しました。
:::

## 押さえておくべきこと

### RAG とは

**RAG（Retrieval Augmented Generation：検索拡張生成）**は、検索と生成を組み合わせた手法です。ユーザーが質問すると、システムはまず自社データから最も関連性の高い箇所を**検索（Retrieve）**し、その箇所でプロンプトを**拡張（Augment）**して、モデルがそれに基づいて回答を**生成（Generate）**します。モデルの重みは変化しません。知識はリクエスト時に検索されたテキストから提供されます。

RAG は 3 つの課題を同時に解決します。

- **非公開の知識**: モデルがトレーニングされていないドキュメントをもとに回答できます。
- **最新性**: ドキュメントを更新すれば、再トレーニングなしで次の回答から変更が反映されます。
- **追跡可能性**: 回答に参照元の箇所を引用として示せるため、ユーザーが確認できます。

また、提供されたテキストのみに基づいて回答するよう指示するため、ハルシネーションを減らす効果もありますが、完全になくせるわけではありません。

### RAG パイプライン

**取り込み（事前に実行し、変更時に繰り返す）:**

1. S3 バケットなどのデータソースからドキュメントを読み込みます。
2. ドキュメント（PDF、Word、HTML、表など）をテキストに**解析（Parse）**します。
3. テキストをパッセージ単位に**チャンク分割（Chunk）**します。
4. 埋め込み（Embeddings）モデルを使用して、各チャンクの**埋め込み（Embedding）**を作成します。
5. ベクトル、チャンクのテキスト、およびメタデータを**ベクトルストア**に保存します。

**クエリ（リクエストごとに実行）:**

1. 同じ埋め込みモデルを使ってユーザーの質問を埋め込みに変換します。
2. 質問ベクトルに最も近いチャンクをベクトルストアから検索します（キーワード検索と組み合わせることも多く、ハイブリッド検索と呼ばれます）。
3. 必要に応じて、製品モデルやドキュメントの日付などのメタデータでフィルタリングします。
4. 上位のチャンクを「これらのみに基づいて回答する」という指示とともにプロンプトに組み込みます。
5. 基盤モデル（FM）が、チャンクへの引用付きで回答を生成します。

### Amazon Bedrock Knowledge Bases

**Amazon Bedrock Knowledge Bases** はマネージド型の RAG サービスです。データソースを指定し、埋め込みモデルとベクトルストアを選択するだけで、解析、チャンク分割、埋め込み作成、保存、検索を自動的に処理します。アプリケーションからは、チャンクの検索のみを行う呼び出しや、検索と引用付き回答の生成を 1 回の呼び出しで行う処理が可能です。チャンク分割の戦略には、固定サイズ、階層型（Hierarchical）、セマンティック（Semantic）のほか、各ファイルがすでに 1 つのパッセージである場合のチャンク分割なし（No chunking）があります。ビジネス用途としては、社内ヘルプデスク、規程や人事向けアシスタント、顧客向けセルフサービス、契約書や調査資料の検索などが挙げられます。

### AWS のベクトルストア

| ストア | 概要 | 選ばれる主な理由 |
|---|---|---|
| Amazon OpenSearch Service および OpenSearch Serverless | k-NN ベクトル検索と全文検索を備えた検索エンジン | 大規模なハイブリッド検索（キーワードとベクトル）が可能。Knowledge Bases がインデックスを自動作成できる |
| Amazon Aurora PostgreSQL | pgvector 拡張機能を備えたリレーショナルデータベース | リレーショナルデータや SQL と同じ場所にベクトルを保持できる。チームがすでに PostgreSQL を運用している |
| Amazon RDS for PostgreSQL | pgvector に対応するマネージド型 PostgreSQL | 標準の RDS 上で Aurora と同じ考え方を採用できる |
| Amazon Neptune Analytics | ベクトル検索インデックスを備えたグラフ分析エンジン | 関係性が重要なケース（GraphRAG）：部品、アセンブリ、サプライヤーなど |
| Amazon S3 Vectors | Amazon S3 内のベクトルバケットとインデックス | クエリ頻度が低い大規模なベクトルセットを低コストで保存できる |

Bedrock Knowledge Bases は、Pinecone、Redis Enterprise Cloud、MongoDB Atlas などの一部のサードパーティ製ストアにも対応しています。

AWS ドキュメントから押さえておくべき点として、ストアのベクトル次元数は埋め込みモデルと一致させる必要があります（たとえば一部のテキスト埋め込みモデルでは 1,024 次元）。また、Neptune Analytics グラフが持てるベクトルインデックスは 1 つだけで、グラフ作成時に同時に作成する必要があります。S3 Vectors は、クエリが常時発生しない環境でのコスト効率の高いストレージを目的としています。

### RAG とファインチューニングの比較

| 観点 | RAG | ファインチューニング |
|---|---|---|
| モデル自体は変わるか | 変わらない | 変わる（重みが更新される） |
| 知識の更新方法 | ドキュメントを再同期する | 再トレーニングする |
| 参照元の引用 | 自然に提示できる | 利用できない |
| 主なコスト | 埋め込み処理、ベクトルストア、長くなるプロンプト | トレーニングジョブ、モデルの保管、ホスティング |
| 適している用途 | 変化する事実、非公開ドキュメント | スタイル、形式、タスク固有の振る舞い |

## 実際の仕組み

クラウドチームは Bedrock Knowledge Bases を使ってサービスマニュアルアシスタントを構築します。

```text
ナレッジベース: field-service-kb (変更 CHG-6120)

データソース     s3://svc-manuals-prod/ (PDFマニュアル、告知、仕様書)
メタデータファイル  文書ごとに用意: product_model, doc_type, published_date
解析             仕様書の表を処理する基盤モデルパーサー
チャンク化       階層型 (親セクションと小さな子チャンク)
埋め込み         テキスト埋め込みモデル、1,024次元
ベクトルストア   OpenSearch Serverlessベクターコレクション (クイック作成)
同期             毎晩実行し、エンジニアリング部門の告知公開時にもオンデマンドで実行
検索             ハイブリッド検索、上位6チャンク、product_model = ユーザー選択で絞り込み
生成             指示付きFM: ソースのみに基づいて回答し、文書とページを引用する
                ソースに回答がない場合は「マニュアルに記載なし」と伝える
アクセス         アプリ用IAMロール、S3バケットは非公開、KMS暗号化
```

### リクエストの例

```text
質問: ポンプP-400のM12ボルトの締め付けトルクは?
フィルター: product_model = P-400
取得結果: P-400 Service Manual rev 7、セクション5.3 (表5-2)
           告知 SB-2026-14 (シリアル番号が40000以上の場合、表5-2に優先)
回答:   シリアル番号が40000未満の場合は、表5-2の値を
          P-400 Service Manual rev 7から使用します。シリアル番号が40000以降の場合は告知SB-2026-14に
          更新値が記載されています。このポンプのシリアル番号はいくつですか?
ソース: [manual rev 7 p.88] [SB-2026-14 p.1]
```

モデルはマニュアルと新しい技術速報の両方を見つけ出し、推測するのではなくシリアル番号を確認する質問を返しました。これはディレクターが求めていた動作そのものです。

### ベクトルストアの選定

チームは OpenSearch Serverless を選択しました。「M12」のような部品番号は埋め込み検索だけではうまく一致しないことがあるためハイブリッド検索が有効であり、さらに Knowledge Bases がベクトルインデックスを自動作成できるためです。後日、信頼性チームから「故障しているモデルと同じシールを使用しているポンプはどれか」という質問をしたいという要望が出ました。こうした関係性に基づく質問に対応するため、チームは Neptune Analytics 上に 2 つ目のナレッジベースを構築する計画を立てています。

:::predict マニュアルと新しい 公告 の内容が P-400 について食い違う場合、ヘルプデスクはどの証拠を信頼すべきですか。
取得された資料には、製品モデル、マニュアルの改訂版、公告 の識別子、および 公告 が適用されるシリアル番号の範囲が記載されています。トルク値を示す前に、ポンプのシリアル番号を確認してください。40000 未満ならマニュアルの表を引用し、40000 以上なら 公告 を引用します。どちらかの情報源が検索結果に含まれない場合、または範囲を確認できない場合は、利用可能な資料だけでは回答を確定できないと伝え、出典確認のためにチケットを引き継ぎます。この判断では、モデルの一般的な記憶ではなく、取得したメタデータと本文を使います。引用は、記載した値を裏付け、対象機器の型式に正確に適用される場合にのみ有用です。現場作業で参照する前に、ナレッジベースの同期記録でも文書が最新であることを担当者が確認してください。
:::

:::warning よくある落とし穴
- **RAG によってモデル自体が変わると思い込むこと。** RAG はリクエスト時にコンテキストを追加するだけで、モデルの重みは変わりません。
- **埋め込み次元数の不一致。** ベクトルインデックスの次元数は埋め込みモデルと一致している必要があり、異なると取り込みに失敗します。
- **チャンクが大きすぎる、または小さすぎること。** チャンクが大きすぎると関連性が薄れてトークン消費が増え、小さすぎると文脈が失われます。チャンク分割戦略は必ずテストする必要があります。
- **「分からない」と答える指示を入れないこと。** この指示がないと、検索で該当情報が見つからないときにモデルが推測で穴埋めをしてしまうおそれがあります。
- **アクセス制御を忘れること。** ナレッジベースはインデックス化したすべてのドキュメントの内容を出力し得ます。ユーザーが閲覧を許可されたドキュメントのみをインデックス化するか、メタデータでフィルタリングする必要があります。
:::

:::exam-lens 試験のポイント
- RAG を定義し、自社データに基づいて回答を根拠づける仕組みを説明できるようにする。
- Amazon Bedrock Knowledge Bases とそのビジネス用途を説明する。
- OpenSearch Service、Aurora および RDS for PostgreSQL（pgvector）、Neptune Analytics など、Knowledge Bases がサポートする AWS のベクトルストアを識別する。
- 最新性、引用、コストの観点から RAG とファインチューニングを比較する。
:::

## まとめ

- RAG は関連する箇所を検索してプロンプトに追加し、モデルがそれに基づいて回答を生成する仕組みです。
- 取り込み処理ではドキュメントの解析、チャンク分割、埋め込み作成、保存を行い、クエリ処理では質問を埋め込みに変換して類似検索を行います。
- Bedrock Knowledge Bases は RAG パイプライン全体をマネージドで実行し、引用付きで回答を返します。
- 埋め込みの保存先として OpenSearch、pgvector 対応の Aurora や RDS、Neptune Analytics、S3 Vectors を利用できます。
- 変化する知識や非公開ドキュメントには RAG を使い、振る舞いの調整にはファインチューニングを使います。
