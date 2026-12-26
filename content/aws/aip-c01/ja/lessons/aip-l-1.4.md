---
id: aip-l-1.4
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.4
lang: ja
title: Amazon Bedrock Knowledge Bases で検索に使うベクトルストア
summary: Amazon Bedrock Knowledge Bases 向けに、ベクトル、リレーショナル、エンタープライズ検索、グラフのバックエンドを選択して構成します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
  title: Retrieve data and generate AI responses with Amazon Bedrock Knowledge Bases
  checked: 2026-12-06
  expect:
  - Managed Knowledge Base
  - Agentic Retrieval
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-it-works.html
  title: How Amazon Bedrock knowledge bases work
  checked: 2026-12-06
  expect:
  - Vector embeddings
  - floating-point vectors
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
  title: k-Nearest Neighbor (k-NN) search in Amazon OpenSearch Service
  checked: 2026-12-06
  expect:
  - knn_vector
  - KNNGraphMemoryUsage
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/AuroraPostgreSQL.VectorDB.html
  title: Using Aurora PostgreSQL as a Knowledge Base for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - bedrock_integration
  - vector_cosine_ops
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-structured.html
  title: Build a knowledge base by connecting to a structured data store
  checked: 2026-12-06
  expect:
  - structured data stores
  - GenerateQuery
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-kendra-genai-index.html
  title: Build an Amazon Bedrock knowledge base with an Amazon Kendra GenAI index
  checked: 2026-12-06
  expect:
  - Amazon Kendra GenAI index
  - re-ingesting data
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-graphs.html
  title: Build a knowledge base with Amazon Neptune Analytics graphs
  checked: 2026-12-06
  expect:
  - GraphRAG
  - Amazon Neptune Analytics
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
全社的な Q&A アシスタントの新しいエンタープライズアーキテクチャレビューが行われています。エンジニアリングチームは、Amazon S3 にポリシーの PDF を、リレーショナルのデータウェアハウスに顧客の指標を、既存の Amazon Aurora PostgreSQL クラスターを、成熟した Amazon Kendra の検索環境を保有しています。さらに、相互参照されたサービス名と根本原因が詰まった数千件のインシデントの事後レビューもあります。すべてのデータセットを 1 つの汎用的なベクトルインデックスに押し込むのではなく、適切な Amazon Bedrock Knowledge Bases のアーキテクチャを選び、各バックエンドを適切に構成する必要があります。
:::

## 押さえておくべきこと

### マネージド型と顧客管理型の Knowledge Base、ベクトルの基礎

Amazon Bedrock Knowledge Bases は、チームがカスタムの取り込みと検索のオーケストレーションを構築しなくても、検索拡張生成（RAG）を実装します。取り込み時には、非構造化ファイルがテキストに変換され、チャンクに分割され、**ベクトル埋め込み**に変換されて、ソースのマッピングを保持したままベクトルインデックスに書き込まれます。埋め込みには、精度を高めるための**浮動小数点ベクトル**（`float32`、次元あたり 32 ビット）を使うか、埋め込みモデルとベクトルストアの両方がバイナリベクトルをサポートする場合は、ストレージコストを抑えるための**バイナリベクトル**（次元あたり 1 ビット）を使えます。実行時には、ユーザーのクエリが同じモデルで埋め込まれ、保存されたベクトルと比較され、オプションの引用とともにプロンプトに挿入されます。

Bedrock は 2 つのデプロイモデルを提供します。

- **Amazon Bedrock マネージド Knowledge Base。** AWS が、取り込み、インデックス作成、ストレージの自動スケーリング、検索インフラストラクチャを管理します。マネージドモード専用の機能が追加されます。Amazon S3、SharePoint、Confluence、Google Drive、OneDrive、Web Crawler の組み込みコネクタ。検索時に強制されるドキュメントレベルのアクセス制御リスト（Web Crawler を除く）。PDF、PPTX、DOCX、ビジュアル、音声、動画にわたるスマートパース。多段のクエリ分解と反復的な十分性チェックのためのエージェント型検索。AgentCore Gateway（ナレッジベースを MCP ツールとして公開）と AgentCore Observability とのネイティブな統合。
- **顧客管理型 Knowledge Base。** 独自のベクトルストア（OpenSearch Serverless、Amazon Aurora、Amazon Neptune など）をプロビジョニングして管理し、パース、インデックス作成、ストレージの設定を直接制御します。サードパーティの SaaS コネクタ、ドキュメントレベルの権限、ネイティブの AgentCore Gateway 統合は、顧客管理モードでは利用できません。

### Amazon OpenSearch Service の k-NN

Amazon OpenSearch Service でマネージドまたは顧客管理の OpenSearch ベクトル検索を実行する場合、k-Nearest Neighbor（`k-NN`）プラグインは、ユークリッド距離またはコサイン類似度を使って最近傍を探します。インデックスで k-NN を有効にするには、`"index.knn": true` を設定し、型が `knn_vector` で必須の `dimension` を持つ 1 つ以上のフィールドを宣言します（リストあたり最大 10,000 個の浮動小数点数をサポート）。

クエリ時には、`vector` と `k`（最大 10,000）を指定した `knn` クエリを渡し、必ず最上位の `size` パラメータを含めてください。`size` を省略すると、合計で `k` 件のヒットではなく、シャードとセグメントごとに `k` 件のヒットが返されます。`knn` と `post_filter` を組み合わせると、`k` 件未満の結果になることがあります。高スループットのワークロードでは、`_msearch` を使って 1 つのリクエストに複数のベクトルクエリをまとめてください。

メモリのサイジングは、OpenSearch の k-NN のパフォーマンスにとって極めて重要です。OpenSearch Service は、インスタンスの RAM の半分を Java ヒープに割り当てます（上限は 32 GiB）。また、k-NN はデフォルトで残りの RAM の最大 50% を使用します。したがって、32 GiB のノードは、8 GiB の k-NN グラフを保持します（`32 * 0.5 * 0.5`）。各データノードで `KNNGraphMemoryUsage` CloudWatch メトリクスを `knn.memory.circuit_breaker.limit` と比較して監視してください。利用可能なグラフのメモリを超えると、レイテンシーが低下するためです。バージョン 2.17 以降の OpenSearch ドメインでは、バージョン 2.x 以降で作成された k-NN インデックスを UltraWarm またはコールドストレージに移行できます。その場合、グラフは最初のクエリで S3 から読み込まれ、TTL が切れると削除されます（ウォームインデックスでは、キャッシュのクリア API とウォームアップ API はブロックされます）。

### pgvector を使った Amazon Aurora PostgreSQL

すでにリレーショナルデータベースを運用しているチームは、トランザクションデータと一緒にベクトルを保存するために、Amazon Aurora PostgreSQL の DB クラスターを選ぶことがよくあります。前提条件は、`pgvector` 0.5.0 以降をサポートする Aurora PostgreSQL クラスター（すべての Aurora PostgreSQL 16 以降のバージョン、15.4 以降、14.9 以降、13.12 以降）、クラスターで有効化された **RDS Data API**、そして **AWS Secrets Manager** に保存されたデータベースの認証情報です。

PostgreSQL 内では、`vector` 拡張機能をインストールし（`CREATE EXTENSION IF NOT EXISTS vector;`）、`bedrock_integration` のような専用のスキーマを作成し、専用のログインロール（`bedrock_user`）に権限を付与します。必須の 4 つの列と、任意の 5 つ目の列を含むテーブルを作成します。

- `id`（`uuid PRIMARY KEY`）
- `embedding`（`vector(n)`。埋め込みモデルに合わせてサイズを設定します。たとえば、Titan v2 では `1024`、`512`、`256`、Titan v1.2 では `1536`、Cohere Embed では `1024`）
- `chunks`（`text`）
- `metadata`（ソースの帰属と取り込みのための `json`）
- `custom_metadata`（`jsonb`。任意。手動の変換コードなしで、Bedrock がメタデータファイルから自動的に入力します）

`vector_cosine_ops` を使った HNSW インデックスを追加します（並列インデックス構築のため、`pgvector` 0.6.0 以降では `ef_construction=256` を推奨）。また、`to_tsvector('simple', chunks)` に対する GIN の全文インデックスと、`custom_metadata` に対する GIN インデックスも追加します。Bedrock には、クラスターの ARN、Secrets Manager の ARN、データベース名、スキーマで修飾されたテーブル名を提供します。

### 構造化データストア、Kendra GenAI インデックス、Neptune GraphRAG

すべての企業のナレッジソースが、フラットなベクトルテーブルに適しているわけではありません。

- **構造化データストア。** テーブル形式のデータベースでは、行をベクトル埋め込みに変換せずに、Bedrock が直接接続します。クエリ時には、`Retrieve` と `RetrieveAndGenerate` が、自然言語の質問をスキーマに対する SQL クエリに変換します。また、カスタムのワークフローのために、`GenerateQuery` を独立して呼び出して SQL を返すこともできます。
- **Amazon Kendra GenAI インデックス。** すでに Amazon Kendra にコンテンツをインデックス化している組織は、Amazon Kendra GenAI インデックスを Bedrock のナレッジベースとして直接接続できます。既存のエンタープライズコネクタと高精度の検索を、複数の Bedrock アプリケーションで、インデックスの再構築やドキュメントの再取り込みなしに再利用できます。
- **Amazon Neptune Analytics（GraphRAG）。** 答えがドキュメントをまたいで広がる多段のエンティティ関係に依存する場合、標準のベクトル検索では不十分です。Bedrock GraphRAG は、ベクトル検索と Amazon Neptune Analytics のグラフを組み合わせます。最初のベクトル検索で関連するチャンクを見つけ、その後グラフのトラバースで、ソースをまたいで接続されたエンティティや構造要素（セクションのタイトルなど）を取得します。GraphRAG は現在、Amazon S3 のデータソースのみをサポートします（データソースあたりデフォルトで 1,000 ファイル、最大 10,000 まで調整可能、または S3 のフォルダーに分割）。7 つのサポートされているリージョンで実行され、Neptune Analytics の自動スケーリングとカスタムのグラフ構築の構成を無効にし、グラフの構築とコンテキストの強化には選択された基盤モデルを使用します（Claude 3 Haiku などの従来のモデルは避けてください）。GraphRAG で階層的なチャンキングを使う場合、検索は親チャンクに置き換えずに、子チャンクを直接返します。障害や残存するグラフの課金を防ぐため、Neptune Analytics のグラフを削除する前に、必ずナレッジベースを削除してください（またはデータソースの削除ポリシーを `RETAIN` に設定してください）。

## 実際の仕組み

既存の Aurora PostgreSQL クラスターを Amazon Bedrock Knowledge Bases 向けに準備するため、データベース管理者は、Bedrock にクラスター ARN と Secrets Manager のシークレット ARN を登録する前に、RDS クエリエディタまたは `psql` を使って次の SQL セットアップを実行します。

```sql
CREATE EXTENSION IF NOT EXISTS vector;
SELECT extversion FROM pg_extension WHERE extname = 'vector';

CREATE SCHEMA bedrock_integration;
CREATE ROLE bedrock_user WITH PASSWORD 'ReplaceWithStrongPassword' LOGIN;
GRANT ALL ON SCHEMA bedrock_integration TO bedrock_user;

CREATE TABLE bedrock_integration.bedrock_kb (
  id uuid PRIMARY KEY,
  embedding vector(1024),
  chunks text,
  metadata json,
  custom_metadata jsonb
);

CREATE INDEX ON bedrock_integration.bedrock_kb
  USING hnsw (embedding vector_cosine_ops) WITH (ef_construction = 256);

CREATE INDEX ON bedrock_integration.bedrock_kb
  USING gin (to_tsvector('simple', chunks));

CREATE INDEX ON bedrock_integration.bedrock_kb
  USING gin (custom_metadata);
```

`vector(1024)` は Amazon Titan Text Embeddings V2 の既定の次元と一致しています。また、3 つのインデックスが、1 つの Aurora クラスターで、HNSW のコサイン類似ベクトル検索、キーワードのテキストマッチング、JSONB のカスタムメタデータフィルタリングを高速化します。

### Knowledge Base のバックエンドオプションの比較

| バックエンドのオプション | 最適な用途 | 主なしくみ | 主な運用要件 |
|---|---|---|---|
| マネージド Knowledge Base | エンタープライズのコネクタと ACL による迅速な提供 | AWS 管理のストレージ、スマートパース、エージェント型検索 | マネージドサービスのため、カスタムのベクトル基盤の制御は制限される |
| OpenSearch Service k-NN | フィルタと `_msearch` を使った大規模なベクトル検索 | ノードの RAM 内の `knn_vector` インデックスと HNSW グラフ | `KNNGraphMemoryUsage` を非ヒープ RAM の 50% 未満に保つ |
| Aurora PostgreSQL（`pgvector`） | PostgreSQL と ACID のメタデータに標準化しているチーム | `vector(n)` の HNSW `vector_cosine_ops` + GIN インデックス | `pgvector` 0.5.0 以降、RDS Data API、Secrets Manager が必要 |
| 構造化データストア | 自然言語で照会されるテーブル形式のデータベース | `GenerateQuery` を介して自然言語を SQL に変換 | データベースのスキーマとクエリエンジンの権限が必要 |
| Amazon Kendra GenAI インデックス | 既存の Kendra のエンタープライズ検索への投資の再利用 | 既存の Kendra インデックスに Bedrock を直接接続 | ドキュメントの再取り込みは不要 |
| Neptune Analytics（GraphRAG） | リンクされたドキュメントをまたぐ多段の推論 | ベクトル検索に続くグラフの関係のトラバース | S3 のみ、自動スケーリングなし、グラフを削除する前にナレッジベースを削除 |

:::predict 職員向け検索では最新のポリシー該当箇所が見つかりますが、アクセス制限のある人事文書を閲覧できない利用者が、該当するチャンクを取得できてしまいます。意味上の関連性が高ければ返してよいのでしょうか。
いいえ。検索結果の取得では、利用者の認可と設定済みのデータ境界を守る必要があります。アクセス制御と絞り込みの設計を修正し、Knowledge Base の応答を頼りにする前に、許可された問い合わせと制限対象の問い合わせの両方を検証してください。
:::

バックエンドの選定は、アクセスのされ方と運用責任者の確認から始めます。ベクトルストアは埋め込みを使った意味検索に対応しますが、アプリケーション側には適切な文書アクセス制御、メタデータフィルター、更新計画も必要です。明示的な関係を保つ構造化レコードや問い合わせには、リレーショナルストアが適する場合があります。既存の検索機能とインデックス済みコンテンツで要件を満たせるなら、エンタープライズ検索がより適した選択肢です。質問の答えを得るうえでエンティティ間のつながりが重要な場合、グラフストアでエンティティと関係を表現できます。Knowledge Base の構成は、特定のストレージ製品への好みではなく、データと問い合わせの要件に基づいて決めてください。

代表的な問い合わせセットを使って判断します。該当箇所との高い一致が必要な質問、構造化された条件が必要な質問、レコード間の関係が必要な質問を含めてください。検索された情報源の関連性を確認し、権限とメタデータフィルターによって、依頼者が見てはならない情報が除外されることを確かめます。取り込みの鮮度と検索品質は別々に追跡してください。ベクトルインデックスが正常でも古い文書が含まれていることがあり、文書が最新でも、分割やインデックス作成の方法によって有用な箇所を見つけにくいことがあります。選定したバックエンドの判断基準と運用責任者を記録してください。

:::warning よくある落とし穴
- **OpenSearch の `knn` クエリで `size` を省略すること。** `size` がないと、OpenSearch は合計で `k` 件の近傍ではなく、シャードとセグメントごとに `k` 件の近傍を返します。
- **OpenSearch のノードの RAM に対して k-NN グラフを大きくしすぎること。** 非ヒープメモリの半分（32 GiB のノードでは 8 GiB）を超えると、パフォーマンスが低下するか、`knn.memory.circuit_breaker.limit` が作動します。
- **Aurora PostgreSQL で RDS Data API または `custom_metadata` を忘れること。** Bedrock は RDS Data API と Secrets Manager の認証情報を必要とします。また、`custom_metadata jsonb` を省略すると、取り込みの前に、すべてのメタデータの属性ごとに個別の列を追加しなければなりません。
- **ナレッジベースを削除する前に Neptune Analytics のグラフを削除すること。** ナレッジベースを削除しても、基盤となるグラフは削除されません。また、データソースの削除ポリシーが `RETAIN` に設定されていない限り、先にグラフを削除すると失敗することがあります。
- **階層的なチャンキングと GraphRAG を組み合わせたときに親チャンクを期待すること。** GraphRAG は、親チャンクに置き換えず、特定の子チャンクを返します。
:::

:::exam-lens 試験のポイント
- マネージド Knowledge Base の機能（サードパーティのコネクタ、ACL の権限、スマートパース、エージェント型検索、AgentCore Gateway/Observability）を、顧客管理のベクトルストアと区別する。
- Aurora PostgreSQL の前提条件（`pgvector` 0.5.0 以降、RDS Data API、Secrets Manager、`bedrock_integration.bedrock_kb` のスキーマ、HNSW の `vector_cosine_ops` と GIN インデックス）を知る。
- OpenSearch の k-NN のサイジング（`KNNGraphMemoryUsage`、32 GiB でのヒープの上限、グラフには残りの RAM の 50%）と、クエリのルール（`k` と `size`、`post_filter` の挙動）を知る。
- 特殊なバックエンドを要件に対応付ける。構造化された SQL テーブルには `GenerateQuery`、既存の Kendra の再利用には Kendra GenAI インデックス、ドキュメントをまたぐ多段の関係には Neptune Analytics GraphRAG。
:::

## まとめ

- Amazon Bedrock Knowledge Bases は、RAG の取り込みと実行時の検索を自動化し、フルマネージドのインフラストラクチャか、顧客管理のベクトルストアを提供します。
- OpenSearch Service の k-NN は、グラフのメモリがノードの RAM の予算内に収まり、クエリが `k` と `size` の両方を指定している場合に、スケーラブルなベクトル検索を提供します。
- `pgvector` 0.5.0 以降、RDS Data API、Secrets Manager、HNSW と GIN のインデックスを備えた Aurora PostgreSQL により、リレーショナルのチームは 1 つのデータベースでベクトルとメタデータのワークロードをホストできます。
- 構造化データストア（`GenerateQuery`）、Amazon Kendra GenAI インデックス、Amazon Neptune Analytics GraphRAG は、すべてのデータを単純なベクトルに押し込むことなく、テーブル形式の SQL、既存のエンタープライズ検索、多段のエンティティ推論に対応します。
