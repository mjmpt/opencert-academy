---
id: aip-l-2.3b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.3
lang: ja
title: エンタープライズのデータソースへの接続と CloudFormation によるデプロイ
summary: 非構造化ドキュメント、構造化 SQL ストア、Amazon Kendra の GenAI インデックスに基づいて Amazon Bedrock ナレッジベースの回答を根拠づけ、AWS CloudFormation でリソースをデプロイする方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-data.html
  title: Turning data into a knowledge base
  checked: 2026-12-06
  expect:
  - Amazon Redshift query engine
  - Amazon S3 Vectors
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-structured.html
  title: Build a knowledge base by connecting to a structured data store
  checked: 2026-12-06
  expect:
  - GenerateQuery API operation
  - structured data store
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-kendra-genai-index.html
  title: Build an Amazon Bedrock knowledge base with an Amazon Kendra GenAI index
  checked: 2026-12-06
  expect:
  - Amazon Kendra GenAI index
  - Amazon Bedrock Managed Knowledge Base
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/creating-resources-with-cloudformation.html
  title: Create Amazon Bedrock resources with AWS CloudFormation
  checked: 2026-12-06
  expect:
  - CloudFormation namespaces
  - multiple AWS accounts and Regions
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
ある小売分析グループは、社内アシスタントを展開しています。このアシスタントは、SharePoint と Amazon S3 にある PDF やアーキテクチャ図からポリシーの質問に答えなければなりません。また、Amazon Redshift と AWS Glue Data Catalog に保存された四半期ごとの売上表を要約し、Amazon Kendra にすでにインデックス化されている既存の社内コーパスを再利用する必要があります。経営層はさらに、すべてのナレッジベースと Bedrock プロジェクトを、手動のコンソール編集なしに、開発、ステージング、本番の各アカウントで一貫してデプロイすることを求めています。あなたは、データ接続のアーキテクチャを設計し、AWS CloudFormation でデプロイを自動化する必要があります。
:::

## 押さえておくべきこと

### 非構造化データソース、マルチモーダルの取り込み、ベクトルストア

Amazon Bedrock ナレッジベースは、7 種類のサポートされるソースタイプにわたって、非構造化データ（テキスト、Markdown、HTML、PDF、表・グラフ・図を含むマルチモーダルファイル）に接続します。対象となるソースは、**Amazon S3**、**Confluence**、**Custom**、**Google Drive**、**Microsoft OneDrive**、**Microsoft SharePoint**、**Web Crawler** です。

**取り込み**の過程で、Bedrock は各ファイルを解析し、コンテンツをトークン単位のチャンクに分割し、テキストと視覚要素をベクトル埋め込みに変換します（画像をテキストと一緒にインデックス化する場合は、Amazon Titan Multimodal Embeddings G1 や Cohere Embed v3 などのマルチモーダル埋め込みモデルを使います）。そして、そのベクトルをベクトルストアに書き込みます。サポートされるベクトルストアは次のとおりです。

- **OpenSearch Serverless** と **Amazon OpenSearch Service マネージドクラスター**
- **Amazon Neptune** と **Amazon Aurora（RDS）**
- **Pinecone**、**Redis Enterprise Cloud**、**MongoDB Atlas**
- **Amazon S3 Vectors**

ドキュメントが変更された場合は、データソースを同期して、追加、変更、削除を取り込みます。あるいは、サポートされるソースで直接取り込みと直接削除を使い、完全な同期を実行せずに更新を適用します。（レッスン `aip-l-1.4` と `aip-l-1.4b` では、ベクトルストアのトレードオフ、メタデータフィルタリング、増分同期の仕組みを詳しく扱います。）

### 構造化データストアと自然言語から SQL への変換

事前に定義されたスキーマを持つ表形式のデータは、チャンクに分割したりベクトル埋め込みに変換したりする必要はありません。代わりに、Amazon Bedrock ナレッジベースは **Amazon Redshift クエリエンジン**を通じて、**Amazon Redshift** または **AWS Glue Data Catalog（AWS Lake Formation）**に直接接続します。

クエリ時には、Bedrock がクエリのパターン、クエリ履歴、スキーマのメタデータを分析して、自然言語の質問を SQL クエリに変換し、関連する行を取得して、根拠のある回答を生成します。クエリを実行する前に、クエリエンジンを構成し、必要なアクセス許可を設定し、**構造化データストア**をナレッジベースと同期する必要があります。

Bedrock は、構造化データストア向けに 3 つのランタイムオペレーションを公開しています。

- **`Retrieve`。** 内部で自然言語のプロンプトを SQL に変換し、取得した表の抜粋を返します。
- **`RetrieveAndGenerate`。** プロンプトを SQL に変換し、一致するレコードを取得して、自然言語の応答を生成します。
- **`GenerateQuery` API オペレーション。** 検索を実行せずに、自然言語を独立して SQL に変換します。これにより、ワークフローは、生成された SQL を後続のシステムの中で検査、監査、または実行できます。

ユーザーのプロンプトが特定の列と並べ替えの意図を指定すると、クエリの精度は目に見えて向上します（たとえば、曖昧な依頼ではなく、`"Total Purchased Amount To Date"` という列名と `"highest"` を指定する場合です）。

### Amazon Kendra GenAI インデックスとの統合

すでに **Amazon Kendra GenAI インデックス**を運用している組織は、それを Amazon Bedrock のナレッジベースのソースとして直接接続できます。これにより、インデックスを再構築したりドキュメントを再取り込みしたりすることなく、複数の Bedrock アプリケーションが既存のインデックス済みの社内コンテンツを共有できます。Kendra の高精度な検索と、Bedrock の生成型のオーケストレーションおよびツールを組み合わせられます。ただし、最適化された検索精度と完全マネージドなエクスペリエンスを求める新規の導入では、AWS は代わりに **Amazon Bedrock Managed Knowledge Base** を明確に推奨しています。

### AWS CloudFormation による再現可能なデプロイ

環境間で構成がずれるのを防ぐため、生成 AI のスタックを宣言的な AWS CloudFormation テンプレートでモデル化し、**複数の AWS アカウントとリージョン**に同一のリソースをプロビジョニングします。Amazon Bedrock は、リソースタイプを 2 つの **CloudFormation の名前空間**の下に整理しています。

- **`AWS::Bedrock`。** Amazon Bedrock のエージェント、ナレッジベース、フロー、ガードレール、プロンプトを含むコントロールプレーンのリソース。
- **`AWS::BedrockMantle`。** `bedrock-mantle` 推論エンドポイント上で動作するプロジェクト。

CloudFormation テンプレートを使うと、API Gateway のリソースやデータストアなど、他の AWS インフラストラクチャと並行して、再現可能なロールアウトが可能になります。

## 実際の仕組み

小売アシスタントの構造化分析ストアのために、エンジニアリングチームは `bedrock-agent-runtime` の上に薄い Python の `boto3` ディスパッチャーを構築します。このディスパッチャーは、直接の回答を返す（`retrieve_and_generate`）、生の表の抜粋を取得する（`retrieve`）、後続のガバナンスレビュー用に単独の SQL を生成する（`generate_query`）のいずれかを選択します。

```python
import boto3

client = boto3.client("bedrock-agent-runtime", region_name="us-east-1")


def dispatch_structured_query(mode: str, payload: dict) -> dict:
    operations = {
        "sql_only": client.generate_query,
        "retrieve_only": client.retrieve,
        "answer": client.retrieve_and_generate,
    }
    if mode not in operations:
        raise ValueError(f"Unsupported mode: {mode}")
    return operations[mode](**payload)


if __name__ == "__main__":
    print("Dispatcher initialized for:", client.meta.endpoint_url)
```

小売企業のシナリオでは、チームは 3 つの部分からなるデータとデプロイの計画を実装します。

1. **非構造化のマニュアルと図:** SharePoint と Amazon S3 のソースを、Amazon S3 Vectors または OpenSearch Serverless を基盤とするナレッジベースに接続します。マルチモーダルの埋め込みモデルを使い、図とテキストの両方を検索可能にします。更新については、増分の取り込みまたは直接の取り込みを実行します。
2. **四半期ごとの売上表:** Amazon Redshift と AWS Glue Data Catalog（AWS Lake Formation で管理）を、Amazon Redshift クエリエンジン経由で構造化データストアとして接続します。アナリストが実行前に生成された SQL をレビューしたい場合は `GenerateQuery` を使い、会話形式の要約には `RetrieveAndGenerate` を使います。
3. **既存の社内コーパスとデプロイ:** 既存の Amazon Kendra GenAI インデックスを接続して、すぐに再利用できるようにします（新しいコーパスでは Amazon Bedrock Managed Knowledge Base を目指します）。そして、すべての Bedrock リソースを `AWS::Bedrock` と `AWS::BedrockMantle` の CloudFormation テンプレートに落とし込み、複数アカウントへの再現可能なロールアウトを行います。

### エンタープライズのデータソースの選択肢の比較

| データの種類 | サポートされるソース | 処理の仕組み | 主なランタイム API |
|---|---|---|---|
| 非構造化データとマルチモーダルデータ | S3、SharePoint、OneDrive、Google Drive、Confluence、Web Crawler、Custom | 解析、チャンク化を行い、ベクトルストア（OpenSearch Serverless や Amazon S3 Vectors など）に埋め込む | `Retrieve`、`RetrieveAndGenerate` |
| 構造化された表形式のデータ | Amazon Redshift、AWS Glue Data Catalog（AWS Lake Formation） | スキーマのメタデータとクエリ履歴を、Amazon Redshift クエリエンジン経由で SQL に変換する | `Retrieve`、`RetrieveAndGenerate`、`GenerateQuery` |
| 既存の Kendra コーパス | Amazon Kendra GenAI インデックス | ドキュメントを再取り込みせずに、既存の Kendra インデックスを再利用する | `Retrieve`、`RetrieveAndGenerate` |

:::predict 人事チームは S3 のポリシーファイルについて質問し、財務チームは SQL アクセス用にすでにカタログ化された管理対象テーブルから合計値を求めています。両方のデータセットをベクトル store にコピーすべきですか？
いいえ。非構造化のポリシー文書には適した Knowledge Base の検索経路を使い、財務のクエリには自然言語を Redshift query engine 経由の SQL に変換する構造化データ統合を使います。それぞれのデータソースが認可済みであることと、回答経路がデータの形式に合っていることを確認します。既存の Kendra GenAI index が必要なアプリケーションにすでに使われている場合は、それを再利用する選択肢もあります。
:::

:::warning よくある落とし穴
- **構造化された Redshift のテーブルをベクトルのチャンクに変換すること。** 構造化ストアは、ベクトル埋め込みを使わずに、Amazon Redshift クエリエンジン経由で直接テーブルを照会します。表の行をベクトル化すると、リレーショナルなフィルタリングと集計の精度が失われます。
- **ワークフローが SQL 文そのものを必要とする場合に `RetrieveAndGenerate` を選ぶこと。** 後続のプロセスが Bedrock の外で SQL を検査、ログ記録、実行する必要がある場合は、独立した `GenerateQuery` API オペレーションを使ってください。
- **新しい Bedrock アプリのためだけに新しい Kendra GenAI インデックスを構築すること。** 既存の Kendra GenAI インデックスを再利用すれば再取り込みを避けられます。ただし、AWS は新規の構築には Amazon Bedrock Managed Knowledge Base を推奨しています。
- **`AWS::Bedrock` と `AWS::BedrockMantle` の CloudFormation 名前空間を混同すること。** コントロールプレーンのエージェント、ナレッジベース、フロー、ガードレール、プロンプトは `AWS::Bedrock` の下にあり、`bedrock-mantle` のプロジェクトは `AWS::BedrockMantle` の下にあります。
- **直接の取り込みが利用できるのに、小さな S3 の更新のたびに完全な同期を実行すること。** サポートされるデータソースで直接の取り込みと直接の削除を使えば、コーパス全体を低速に再インデックスするのを避けられます。
:::

:::exam-lens 試験のポイント
- 7 種類の非構造化データソースと 8 種類のベクトルストアの選択肢（Amazon S3 Vectors、OpenSearch Serverless、Aurora RDS、Neptune を含む）、およびマルチモーダル埋め込みのサポートを理解する。
- 構造化データストアの統合を理解する。Amazon Redshift と AWS Glue Data Catalog（AWS Lake Formation）を Amazon Redshift クエリエンジン経由で接続し、ベクトル埋め込みは不要であること。また、`GenerateQuery`、`Retrieve`、`RetrieveAndGenerate` の役割の違いを理解する。
- Amazon Kendra GenAI インデックスを再利用すべき場合と、Amazon Bedrock Managed Knowledge Base を採用すべき場合を理解する。
- 2 つの CloudFormation 名前空間（コントロールプレーンのリソース向けの `AWS::Bedrock` と、`bedrock-mantle` のプロジェクト向けの `AWS::BedrockMantle`）を理解し、複数アカウントとマルチリージョンで再現可能なデプロイを行えるようにする。
:::

## まとめ

- Amazon Bedrock ナレッジベースは、Amazon S3、SharePoint、Confluence、Web Crawler などのソースから非構造化・マルチモーダルのドキュメントを取り込み、OpenSearch Serverless や Amazon S3 Vectors を含むベクトルストアに格納します。
- 構造化データストア（Amazon Redshift と AWS Glue Data Catalog）は、Amazon Redshift クエリエンジンを通じて、自然言語のクエリを SQL に変換します。その際、ベクトル埋め込みは作成しません。
- `GenerateQuery` API は、検索とは独立して単独の SQL クエリを生成します。一方、`Retrieve` と `RetrieveAndGenerate` は、検索またはエンドツーエンドの回答を実行します。
- 既存の Amazon Kendra GenAI インデックスは、再取り込みなしで Bedrock アプリケーションを支えられます。ただし、新規の構築には Amazon Bedrock Managed Knowledge Base が推奨されます。
- `AWS::Bedrock` と `AWS::BedrockMantle` を使う AWS CloudFormation テンプレートは、アカウントとリージョンをまたぐ Bedrock のデプロイを標準化します。
