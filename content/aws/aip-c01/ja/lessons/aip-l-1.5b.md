---
id: aip-l-1.5b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.5
lang: ja
title: Amazon Bedrock Knowledge Bases、リランカー、ツールによる検索品質
summary: Retrieve、RetrieveAndGenerate、GenerateQuery、AgenticRetrieveStream の中から選び、リランキングとメタデータフィルターで結果を調整し、検索をモデルのツールとして公開します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-retrieval.html
  title: Retrieving information from data sources using Amazon Bedrock Knowledge Bases
  checked: 2026-12-06
  expect:
  - RetrieveAndGenerate operation
  - deduplicated source chunks
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-test.html
  title: Test your knowledge base with queries and responses
  checked: 2026-12-06
  expect:
  - optional metadata filters
  - customer-managed knowledge bases
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/rerank.html
  title: Improve the relevance of query responses with a reranker model in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - reranker model
  - override the default ranking
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/rerank-use.html
  title: Use a reranker model in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - list of RerankResult objects
  - inlineDocumentSource field
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/tool-use.html
  title: Use a tool to complete an Amazon Bedrock model response
  checked: 2026-12-06
  expect:
  - Client-side tool use
  - Server-side tool use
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
ある企業のエンジニアリングチームは、製品マニュアル、リリースノート、社内の構造化された分析ストアを対象に、Amazon Bedrock Knowledge Bases を基盤とするサポートアシスタントを運用しています。サポートエンジニアは、パイロットテスト中に 3 つの失敗パターンを報告しました。第一に、複数部分からなるトラブルシューティングの質問は、システムが質問をより小さな検索に分割しない限り、関連する段落を見逃します。第二に、Knowledge Base が大量の候補チャンクを返すと、無関係なパッセージがプロンプトを埋め尽くし、トークンのコストとレイテンシーが増える一方で、質問への回答に必要な正確なセクションが依然として欠けていました。第三に、ユーザーが特定の製品リリースについて尋ねると、古いリリースのチャンクが生成された回答に混入することがありました。チームは、各ワークロードにどの Knowledge Base の検索 API が適しているか、リランカーモデルとメタデータフィルターを適用するかどうか、そして単一の固定呼び出しではなく、モデルのツールインターフェイスの背後で検索を公開するかどうかを決める必要があります。
:::

## 押さえておくべきこと

### Knowledge Base の検索操作の選択

Amazon Bedrock Knowledge Bases は 4 つの主要なクエリ操作を公開しています。どれを選ぶかは、オーケストレーション、フォーマット、構造化データの変換に対して、アプリケーションがどれだけ制御を必要とするかによって決まります。

- **`Retrieve`** は、クエリに最も関連するソースのチャンクまたは画像を、データソースから配列として返します。生成の前で停止するため、スコアを確認したり、カスタムのフィルタリングやプロンプトの整形を適用したり、複数のソースからのチャンクを組み合わせたり、独自の推論パイプラインに結果を渡したりできます。
- **`RetrieveAndGenerate`** は、`Retrieve` と `InvokeModel` 操作を結合し、検索拡張生成のワークフロー全体を 1 回の呼び出しで実行します。特定のソースチャンクへの引用を含む自然言語の応答を返します。データソースに視覚的な要素が含まれる場合、モデルはそれらの画像からの洞察を取り入れ、そのソースの帰属を提供できます。Knowledge Base が構造化データストアに接続されている場合、`RetrieveAndGenerate` は内部で `GenerateQuery` も呼び出します。
- **`GenerateQuery`** は、自然言語のユーザークエリを、構造化データストア向けの形式のクエリに変換します。実行前に生成されたクエリを確認、検証、またはログに記録したい場合や、アプリケーションが基盤となるストアに対してカスタムの認可を強制する場合に、直接使用します。
- **`AgenticRetrieveStream`** は、Amazon Bedrock のマネージド Knowledge Base 上での、複雑で複数部分からなる質問を対象とします。基盤モデルを使って複雑なクエリをサブクエリに分解し、Knowledge Base から関連情報を反復的に取得し、取得した結果が十分かどうかを評価します。観測のためのトレースイベントとともに、重複排除されたソースのチャンクを返します。

AWS は、検索の精度を最適化し、マネージドな体験を得るために、Amazon Bedrock マネージド Knowledge Base を推奨しています。テストの挙動は、顧客管理の Knowledge Base とマネージドの Knowledge Base で異なることに注意してください。たとえば、`AgenticRetrieveStream` はマネージドの Knowledge Base で利用できます。

| 操作 | 入力の扱い | 返される出力 | 最適な用途 |
|---|---|---|---|
| `Retrieve` | Knowledge Base に対する単一のクエリ | 関連するチャンクまたは画像の配列 | カスタムのプロンプト、外部モデル、または検索後の処理 |
| `RetrieveAndGenerate` | 単一のクエリ。構造化の場合は `GenerateQuery` を呼び出す | チャンクと画像の引用を含む生成されたテキスト | 最小限のアプリケーションコードによる標準的なエンドツーエンドの RAG |
| `GenerateQuery` | 自然言語のユーザーの質問 | 構造化ストアのクエリ | 構造化データに対する直接の確認またはカスタムの実行 |
| `AgenticRetrieveStream` | サブクエリに分解された複雑なクエリ | 重複排除されたソースのチャンクとトレースイベント | マネージドの Knowledge Base での多段のルックアップ |

### リランカーモデルによる関連性の向上

デフォルトのベクトル検索は、バックエンドのストアの類似度スコアを使って候補チャンクを順位付けします。このため、トピックは近いが役に立たないパッセージが、正確な回答より上位に来ることがあります。Amazon Bedrock の**リランカーモデル**は、ユーザーのクエリと候補のテキストドキュメントの間の関連性のシグナルを識別するように訓練されており、計算された関連性スコアに従ってそれらのドキュメントを並べ替えます。

リランキングは、本番システムの品質とコストの両方に対処します。

- **より高い関連性と精度。** `Retrieve` または `RetrieveAndGenerate` の実行中に、あるいは AWS マネジメントコンソールでテストする際にリランカーモデルを適用すると、Amazon Bedrock Knowledge Bases が決定したデフォルトの順位付けを上書きします。
- **生成のコストとレイテンシーの低減。** リランキング後の上位の結果がより正確になるため、最終的な回答を生成する基盤モデルに渡すチャンクの数を減らすことができ、入力のトークン量と応答のレイテンシーを削減できます。
- **テキストデータの制約。** Amazon Bedrock のリランカーモデルは、テキストデータでのみ動作します。検索パイプラインが視覚的なグラウンディングのために生の画像に大きく依存する場合、リランキングはテキストのドキュメントにのみ適用されます。

リランカーは 2 通りの方法で使用できます。`Retrieve` または `RetrieveAndGenerate` の内部にリランカーの構成を直接付与する方法（コンソールの構成ペインのリランキングの下で設定する方法も含む）と、Agents for Amazon Bedrock のランタイムエンドポイントを通じて **`Rerank`** API を直接呼び出す方法です。`Retrieve` からのパッセージを外部のデータベースや検索エンジンの結果とマージし、生成の前に統一された関連性の順位付けが必要な場合、`Rerank` を直接呼び出すと便利です。

### メタデータによるフィルタリングとテストでの検索の検証

検索の品質が悪くなるのは、埋め込みモデルが質問を誤解したからではなく、インデックスに間違ったテナント、製品のバージョン、ドキュメントのステータスのチャンクが含まれているためであることがよくあります。Amazon Bedrock で Knowledge Base をテストする際、データソース内のどのドキュメントが検索対象になるかを制限するために、**任意のメタデータフィルター**を指定できます。メタデータフィルターの有無でテストすると、回答が悪い原因が、弱いクエリの言い回しではなく、古いドキュメントや別のドメインのドキュメントにあるのかを切り分けられます。

Knowledge Base をアプリケーションにデプロイする前、またはエージェントに接続する前にテストする場合は、検索と生成を別々に評価してください。まず `Retrieve` を実行して、期待するチャンクが返された配列の先頭に現れることを確認します。次にリランカーモデルを切り替えて、並べ替えられたチャンクを比較します。最後に `RetrieveAndGenerate`（またはマネージドの Knowledge Base では `AgenticRetrieveStream`）をテストして、引用とトレースイベントが期待されるソースと一致することを確認します。Amazon Bedrock Knowledge Bases のサービスロールが、選択したリランカーモデルを呼び出す権限を持っていることを確認してください。コンソールでは、権限が不足している場合にサービスロールを直接更新できます。

### モデルのツール利用による検索の公開

すべてのユーザーのターンに対して単一の `RetrieveAndGenerate` 呼び出しをハードコードすると、挨拶や追加の確認の質問に対しても Knowledge Base の検索が強制され、モデルが的を絞ったクエリを作成することができなくなります。検索を**ツール**として公開すると、検索が必要かどうかはモデルが判断し、検索クエリのパラメータを組み立てます。Amazon Bedrock では、モデルがツールを自分で実行するわけではありません。メッセージとともにツールの定義を渡し、アプリケーションか Amazon Bedrock のいずれかがツールを実行し、その結果を最終的な回答のためにフィードバックします。

Amazon Bedrock は、API とモデルファミリーに応じて 3 つのツール利用のモードをサポートしています。

- **クライアント側のツール利用。** アプリケーションのコードがモデルからのツール呼び出しのリクエストを受け取り、検索の呼び出し（`Retrieve` や `Rerank` など）を実行して、その結果を返します。これは、Responses、Chat Completions、Converse、`InvokeModel` の各 API で機能し、ほとんどのカスタムの RAG ワークフローに適合します。
- **サーバー側のツール利用。** 現在は Responses API で利用可能で、Amazon Bedrock が、モデルの代わりに、登録済みの AWS Lambda 関数または AgentCore Gateway を呼び出します。クライアントのアプリケーションコードでツール呼び出しをオーケストレーションせずに、一元化された安全なツールの実行が必要な場合にこれを選びます。
- **Anthropic Claude のツール利用。** Anthropic が定義するツールの種類（`computer_*`、`bash_*`、`text_editor_*`、`memory_*`）と、`bedrock-runtime` または `bedrock-mantle` 上の Anthropic Messages API の形式を使い、専門的なコンピュータの利用、コードの実行、ファイルの編集、永続的なメモリ、またはきめ細かいツールのストリーミングを行います。

ツール利用は、ツールの実行と同時、または実行後に、検証済みの JSON をモデルに返させたい場合に、構造化出力とも組み合わせられます。

## 実際の仕組み

候補の検索と最終的なコンテキストの組み立てを切り離すため、サポートチームは `Retrieve` を呼び出し（または複数のソースからドキュメントを取得し）、候補のテキストチャンクを `bedrock-agent-runtime` 上の `Rerank` 操作に渡します。`Rerank` のリクエストには 3 つのフィールドが必要です。`queries`（`type` を `TEXT` に設定し、クエリを `textQuery` に入れた 1 つの `RerankQuery` オブジェクトを含む配列）、`sources`（`type` を `INLINE` に設定し、各ドキュメントを `inlineDocumentSource` に入れた `RerankSource` オブジェクトの配列）、`rerankingConfiguration`（モデルの ARN と `numberOfResults` を含む）です。各 `RerankDocument` は、`textDocument` の `TEXT` 文字列、または `jsonDocument` の `JSON` オブジェクトのいずれかをサポートします。

```python
import boto3

client = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

response = client.rerank(
    queries=[
        {
            "type": "TEXT",
            "textQuery": {"text": "How do I reset gateway timeout settings?"}
        }
    ],
    sources=[
        {
            "type": "INLINE",
            "inlineDocumentSource": {
                "type": "TEXT",
                "textDocument": {
                    "text": "Release 4.2 notes: gateway timeout defaults to 30 seconds and can be updated in settings."
                }
            }
        },
        {
            "type": "INLINE",
            "inlineDocumentSource": {
                "type": "TEXT",
                "textDocument": {
                    "text": "Release 4.2 overview: added regional failover support for edge nodes."
                }
            }
        },
        {
            "type": "INLINE",
            "inlineDocumentSource": {
                "type": "TEXT",
                "textDocument": {
                    "text": "Appendix: resetting device network interfaces removes cached routes."
                }
            }
        }
    ],
    rerankingConfiguration={
        "type": "BEDROCK_RERANKING_MODEL",
        "bedrockRerankingConfiguration": {
            "modelConfiguration": {
                "modelArn": "arn:aws:bedrock:us-east-1::foundation-model/cohere.rerank-v3-5:0"
            },
            "numberOfResults": 2
        }
    }
)

for result in response["results"]:
    print(f"Index: {result['index']}, Score: {result['relevanceScore']}")
```

レスポンスには、`results` 内の `RerankResult` オブジェクトのリストが返されます。各オブジェクトは、`document`、`relevanceScore`、および入力の `sources` 配列に対応する 0 始まりの `index` を含みます。結果が複数のページにまたがる場合は、返された `nextToken` を後続の呼び出しで渡してください。`numberOfResults` を `2` に設定することで、チームは生成のプロンプトを組み立てる前に、3 番目のパッセージを破棄します。

:::predict サポートへの問い合わせではリリース 4.2 のタイムアウト設定を求めていますが、最初の検索結果には汎用ネットワーク付録と古いリリースノートが含まれています。生成の前にチームは何を変更すべきですか？
`Retrieve` をリリース 4.2 のメタデータフィルター付きで実行し、候補チャンクを確認してから、テキストの結果を再ランキングし、最も関連性の高い箇所だけを残します。根拠から、無関係な付録が上位に来ることと、別リリースの文書が対象になっていることの二つの検索上の問題が分かります。フィルターは対象となる文書を制限し、再ランキングは対象内のテキストの順序を変えます。整った回答によって検索の欠陥が見えなくならないよう、生成を呼び出す前に返されたチャンクを比較します。質問に複数の依存する部分がある場合は、管理対象ナレッジベースで `AgenticRetrieveStream` を試し、サブクエリのトレースを確認します。再ランキングではリリースのメタデータを検証できず、検索テストの代わりにもなりません。
:::

:::warning よくある落とし穴
- **検索を先に確認せずに生成を評価すること。** `Retrieve` が正しいチャンクを一度も返さない場合、生成のプロンプトを調整しても、ハルシネーションは直りません。`RetrieveAndGenerate` をテストする前に、代表的なクエリと任意のメタデータフィルターを使って、必ず `Retrieve` をテストしてください。
- **リランカーモデルに非テキストのチャンクを送ること。** リランキングはテキストデータのみをサポートします。サポートされていないバイナリや画像のペイロードを渡すと、失敗するか、視覚的な関連性のシグナルが回避されます。
- **リランカーモデルのサービスロールの権限を省略すること。** Knowledge Base のクエリにリランカーを追加するには、Knowledge Base のサービスロールが、そのリランカーモデルの ARN に対する呼び出しの権限を持つ必要があります。
- **カスタムのオーケストレーションが必要なときに `RetrieveAndGenerate` を使うこと。** `RetrieveAndGenerate` は検索と `InvokeModel` を結合しているため、カスタムのスコアリング、複数ストアのマージ、または条件付きのルックアップが必要な場合は、`Retrieve` とクライアント側またはサーバー側のツール利用に切り替えてください。
- **`AgenticRetrieveStream` がお客様管理の Knowledge Base で動作すると想定すること。** `AgenticRetrieveStream` によるサブクエリへの分解と反復的な十分性チェックは、すべてのお客様管理の構成ではなく、マネージドの Knowledge Base に適用されます。
:::

:::exam-lens 試験のポイント
- `Retrieve`（カスタムのパイプライン向けにチャンクまたは画像を返す）、`RetrieveAndGenerate`（引用と画像の帰属を伴う完全な RAG）、`GenerateQuery`（自然言語から構造化ストアのクエリへ）、`AgenticRetrieveStream`（マネージドの Knowledge Base でのクエリの分解と反復的な検索）の正確な境界を知る。
- リランカーモデルが下流の FM のコストとレイテンシーを削減する理由を理解する。上位 k 件の精度が高いと、プロンプトに渡すチャンクを減らせる。
- `Rerank` の 3 つの必須のリクエストフィールド（`queries`、`sources`、`rerankingConfiguration`）、`TEXT` と `JSON` の `RerankDocument` の型、返される `RerankResult` のフィールド（`document`、`relevanceScore`、`index`、およびページ分割のための `nextToken`）を知る。
- クライアント側のツール利用（Responses、Chat Completions、Converse、`InvokeModel` にまたがり、アプリケーションがツールを実行する）と、サーバー側のツール利用（Responses API で、Bedrock が Lambda 関数または AgentCore Gateway を呼び出す）を区別する。
:::

## まとめ

- `Retrieve` は検索を生成から切り離し、`RetrieveAndGenerate` は `Retrieve`、構造化ストア向けの `GenerateQuery`、そして `InvokeModel` を引用付きで組み合わせます。
- `AgenticRetrieveStream` は、マネージドの Knowledge Base 上で複雑なクエリをサブクエリに分解し、重複排除されたソースのチャンクをトレースイベントとともにストリーミングします。
- リランカーモデルは、テキストの候補を関連性スコアで並べ替え、Knowledge Base のデフォルトの順位付けを上書きしてプロンプトのサイズを減らします。
- 任意のメタデータフィルターは、Knowledge Base のテストと実行時のクエリで、検索対象となるソースのドキュメントを絞り込みます。
- モデルのツール利用により、FM はクライアント側の実行、またはサーバー側の Lambda と AgentCore Gateway の実行を通じて、必要に応じて検索をトリガーできます。
