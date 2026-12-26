---
id: aip-l-4.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.2
lang: ja
title: '検索とベクトル検索のパフォーマンス: OpenSearch のサイジング、k-NN のチューニング、リランキング'
summary: Amazon Bedrock Knowledge Bases の検索とリランキングと合わせて Amazon OpenSearch Service の k-NN のメモリとクエリをチューニングし、関連性、レイテンシー、コストのバランスを取る方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/sizing-domains.html
  title: Sizing Amazon OpenSearch Service domains
  checked: 2026-12-06
  expect:
  - Calculating storage requirements
  - Choosing instance types and testing
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
  title: k-Nearest Neighbor (k-NN) search in Amazon OpenSearch Service
  checked: 2026-12-06
  expect:
  - knn.memory.circuit_breaker.limit statistic
  - KNNGraphMemoryUsage metric on each data node
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-retrieval.html
  title: Retrieving information from data sources using Amazon Bedrock Knowledge Bases
  checked: 2026-12-06
  expect:
  - RetrieveAndGenerate operation
  - deduplicated source chunks
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/rerank.html
  title: Improve the relevance of query responses with a reranker model in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - reranker model
  - decrease cost and latency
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
プラットフォームチームは、Amazon OpenSearch Service のベクトルストアを使う Amazon Bedrock Knowledge Bases 上に構築された、社内のエンジニアリングアシスタントを支えています。ドキュメントコーパスが増えるにつれて、サポートチケットには相反する 2 つの障害が報告されました。第一に、検索クエリが関連するセクションを取りこぼすことがあったため、チームはベクトルクエリの `k` を増やして、より多くの候補をプロンプトに取り込みました。その結果、入力トークン数が増え、基盤モデル（FM）のレイテンシーが上がりましたが、それでもコンテキストウィンドウの上位にはトピック外の一節が残っていました。第二に、朝のピーク時のトラフィック中に、OpenSearch のデータノードでレイテンシーが急激に跳ね上がりました。検索経路を診断し、OpenSearch ドメインのサイジングと k-NN クエリの挙動を調整し、リランカーモデルを追加することで、回答品質とエンドツーエンドの効率の両方が改善するかを判断する必要があります。
:::

## 押さえておくべきこと

### ベクトルワークロード向けの OpenSearch ドメインのサイジング

Amazon OpenSearch Service のドメインをサイジングするための単一の公式はありません。AWS のサイジングのガイダンスは、ストレージ要件、OpenSearch の仕組み、サービスの挙動に基づいて、まず教育的な初期見積もりから始め、その見積もりを、最も重要なステップである、代表的なワークロードでのドメインのテストと性能の監視のための出発点として扱います。ドメインの容量を計画する際は、負荷テストを実行する前に、ストレージ要件を評価し、シャードの数を選び、インスタンスタイプを選択し、推奨される CloudWatch アラームを設定します。

ベクトル検索のワークロードでは、k-NN のグラフ構造がクエリ中にメモリ上に存在するため、各データノードの RAM はディスク容量と同じくらい重要です。OpenSearch Service は、インスタンスの RAM の半分を Java ヒープに割り当てます（最大ヒープサイズは 32 GiB に制限されます）。デフォルトでは、k-NN プラグインは、残りの半分の RAM のうち最大 50 パーセントをベクトルグラフに使用できます。例えば、32 GiB の RAM を持つインスタンスタイプは、16 GiB を Java ヒープに割り当て、ヒープの外に 16 GiB を残します。これは 8 GiB の k-NN グラフに対応します（`32 * 0.5 * 0.5`）。グラフのメモリ使用量がその予算を超えると、検索の性能が低下します。

その境界を監視するには、利用可能なインスタンスの RAM と並べて、各データノードの `KNNGraphMemoryUsage` の CloudWatch メトリクスを、`knn.memory.circuit_breaker.limit` の統計値とともに確認してください。OpenSearch は `_cluster/settings` API を通じて k-NN のチューニング設定を公開していますが、マネージドの OpenSearch Service では `knn.memory.circuit_breaker.enabled` や `knn.circuit_breaker.triggered` は変更できません。また、バージョン 2.x 以降で作成された k-NN インデックスは、バージョン 2.17 以降のドメイン上で UltraWarm またはコールド（cold）ストレージに移行でき、あまり使われないベクトルのホットストレージのコストを削減できます。ウォームの k-NN インデックスは、キャッシュのクリアとウォームアップの API をブロックします。最初のクエリで、OpenSearch は Amazon S3 からグラフファイルをメモリにダウンロードし、TTL が切れると自動的に削除します。

### k-NN インデックスとクエリの挙動の設定

Amazon OpenSearch Service において、k-Nearest Neighbor（k-NN）検索は、ユークリッド距離またはコサイン類似度を使って、ベクトル空間内で最も近いベクトルを見つけます。インデックスでベクトル検索を有効にするには、インデックス設定で `index.knn` を `true` に設定し、`knn_vector` データ型と必須の `dimension` パラメーターを持つ 1 つ以上のフィールドを定義します。各 `knn_vector` フィールドは、設定された次元に一致する、最大 10,000 個の浮動小数点数のリストをサポートし、`_bulk` API を使ってベクトルを読み込みます。

クエリの構造は、結果の件数と、クラスターの処理量の両方に直接影響します。`_search` リクエストでは、`knn` クエリ句が対象の `vector` と `k` を指定します。`k` は見つける最近傍の数を設定し、最大値は 10,000 です。ただし、検索リクエストでトップレベルの `size` オプションも設定する必要があります。`size` を省略すると、OpenSearch はクエリ全体に対して `k` 件の結果を返すのではなく、シャードとセグメントごとに `k` 件を返します。これにより、ペイロードのサイズと後続の処理が膨らみます。

フィルタリングとバッチ処理も、負荷がかかったときのクエリの挙動を変えます。

- **ポストフィルタリングは結果を減らす場合がある。** `knn` クエリを `post_filter` 句と組み合わせると、OpenSearch は最初に `k` 件の最近傍を取得し、その後でフィルターを適用するため、レスポンスの件数が `k` 件未満になることがあります。
- **一括検索はリクエストのオーバーヘッドを減らす。** 大量のクエリを処理する場合、`_msearch` API は 1 回の HTTP 呼び出しで複数の JSON 検索リクエストを受け付け、性能を維持したまま、サブリクエストごとに `search_type`（例えば `dfs_query_then_fetch`）などのオプションを指定できます。

### Knowledge Bases の検索オペレーションの選択

Amazon Bedrock Knowledge Bases は、企業データに問い合わせるための 4 つの API オペレーションを提供しています。それぞれ、異なるレベルの制御とレイテンシーの予算に適しています。

- **`Retrieve`** は、データから最も関連性の高いソースのチャンクまたは画像を配列として返します。検索を `InvokeModel` から切り離すため、最終的な FM のプロンプトを組み立てる前に、アプリケーション内でチャンクを検査、フィルタリング、変換、またはリランキングできます。
- **`RetrieveAndGenerate`** は、`Retrieve` と `InvokeModel` を 1 回のマネージド呼び出しにまとめ、特定のソースのチャンクへの引用を付けた自然言語の応答を返します。データソースに視覚的な要素が含まれる場合、モデルはそれらの画像からの洞察を取り込み、ソースの帰属を含めることができます。
- **`GenerateQuery`** は、ユーザーの自然言語による質問を、構造化データストアに適したクエリに変換します。
- **`AgenticRetrieveStream`** は、FM を使って複雑なクエリをサブクエリに分解し、ナレッジベースから反復的に情報を取得し、根拠が十分かどうかを評価して、重複を除いたソースのチャンクを、可観測性のためのトレースイベントとともにストリーミングします。

単純な 1 ターンの検索には、`RetrieveAndGenerate` がアプリケーションの接着コードを最小限にします。カスタムのプロンプトの組み立て、厳格なトークン予算、外部ツールとの統合が必要な場合は、`Retrieve` を直接呼び出すと、生成モデルに届くチャンクの数を制御できます。1 回のベクトル検索では答えの半分を取りこぼす複数ホップの質問では、`AgenticRetrieveStream` が、追加のオーケストレーションのレイテンシーとモデル呼び出しを引き換えに、検索の網羅性と組み込みのトレースの可視性を高めます。

### 取得件数、コンテキストサイズ、リランキングのバランス

FM のプロンプトに取得するチャンクを増やすと、入力トークンの消費と生成のレイテンシーが増えます。しかし、`k` を大幅に減らすと、質問に答える一節を取りこぼすリスクがあります。テキストデータについては、リランキングがこの緊張関係を解決します。Amazon Bedrock のリランカーモデルは、ユーザーのクエリと候補ドキュメントのリストとの間の関連性スコアを計算し、その計算されたシグナルに従ってリストを並べ替えます。

生成の前に候補をフィルタリングして並べ替えることで、リランカーを使えば、より少なく、より関連性の高い結果を取得して、生成 FM のプロンプトに入れられます。より小さく、よりクリーンな一節の集合を生成モデルに渡すと、回答の適切さと正確さが向上すると同時に、生成のコストと生成のレイテンシーの両方が下がります。リランカーを評価する際は、次の 3 つの運用上の制約を念頭に置いてください。

- **テキストデータのみ。** Amazon Bedrock のリランキングはテキストデータのみをサポートしているため、画像のチャンクは別途扱う必要があります。
- **直接の API と Knowledge Bases との統合。** `Rerank` オペレーションを、リランカーモデル、ユーザーのクエリ、ドキュメントのリストとともに直接呼び出すことができます。または、`Retrieve` や `RetrieveAndGenerate`（またはコンソールでのテスト）の内部にリランカーモデルを接続して、Knowledge Bases のデフォルトのランキングを上書きできます。
- **リランキングのコストとステップの追加。** リランカーモデルは、Amazon Bedrock の料金に基づいて独自の呼び出しコストが発生し、検索パイプラインにスコアリングのステップを追加します。そのため、生成トークンの削減と誤った回答の減少による効果が、リランカーの料金を上回る場合にだけ、リランキングは元が取れます。

| 手法 | 主な強み | レイテンシーとコストのトレードオフ | 最適な用途 |
|---|---|---|---|
| 明示的な `size` を伴う OpenSearch の `knn` | シャードをまたいだ返却件数の合計を制限する | シャードごと、セグメントごとの肥大化を避ける | OpenSearch へのダイレクトなベクトルクエリ |
| OpenSearch の `_msearch` | 複数の k-NN クエリを 1 回の呼び出しにまとめる | リクエストごとのネットワークのオーバーヘッドを減らす | 大量の同時検索 |
| リランカーなしの Knowledge Bases の `Retrieve` | オーケストレーションのオーバーヘッドが最も少ない | `k` を大きいままにすると、生成トークンが増える | レイテンシーに敏感な単純な検索 |
| リランカーを伴う `Retrieve` または `RetrieveAndGenerate` | クエリとの関連性でテキストのチャンクを並べ替える | リランカーのコストが加わり、生成トークンは減る | 簡潔なコンテキストが必要な曖昧なクエリ |
| `AgenticRetrieveStream` | 複雑なクエリを反復的に分解する | 複数の FM と検索のステップ | トレースイベントが必要な複数部分からなる質問 |

## 実際の仕組み

エンジニアリングチームは、まず各 OpenSearch データノードの `KNNGraphMemoryUsage` を確認し、グラフのメモリが非ヒープの 50 パーセントの予算（`32 GiB` のノードでは `8 GiB`）以内に収まっていることを検証します。次に、カスタムの検索層で使われている OpenSearch の検索リクエストを監査します。以前は、開発者が `size` を省略し、`post_filter` を渡していたため、複数シャードのインデックス間で結果の件数が一貫しませんでした。修正後の OpenSearch の k-NN 検索のペイロードは次のとおりです。

```json
{
  "size": 5,
  "query": {
    "knn": {
      "embedding_vector": {
        "vector": [0.12, -0.04, 0.31, 0.08],
        "k": 20
      }
    }
  },
  "post_filter": {
    "range": {
      "doc_year": {
        "gte": 2024,
        "lte": 2026
      }
    }
  }
}
```

この構成では、`k` を `20` に設定して、`post_filter` が 2024 年から 2026 年に公開されたドキュメントに結果を絞り込む前に、クエリに十分な候補の近傍を与えています。一方、`"size": 5` により、クラスターはシャードごとに `20` 件を返すのではなく、すべてのシャードとセグメントをまたいで最大 5 件の合計ヒットを返すようにしています。

Knowledge Bases のパイプラインについては、チームは、生の 15 件のチャンクを生成 FM に直接送る方式から、`Retrieve`（および標準の Q&A 経路では `RetrieveAndGenerate`）にリランカーモデルを接続する方式に移行しました。リランカーはテキストのチャンクをユーザーのクエリに対してスコアリングし、デフォルトのランキングを上書きするため、アプリケーションは、スコアの高い上位数件の一節だけを生成モデルのプロンプトに渡します。複数のドキュメントにまたがる複雑な分析クエリについては、チームはリクエストを `AgenticRetrieveStream` にルーティングし、FM が質問をサブクエリに分解して、トレースイベント付きの重複を除いたチャンクを返すようにしました。最後に、代表的な負荷テストを OpenSearch ドメインに対して再実行し、`KNNGraphMemoryUsage` が安定していること、エンドツーエンドの応答レイテンシーが下がったことを確認します。

:::predict OpenSearch のベクトル検索で、リクエストに `k` は指定されていますがトップレベルの `size` がないため、想定よりはるかに多くのパッセージが返されています。その結果、生成プロンプトが長くなり、レイテンシーも上昇しています。チームはまず何を変更すべきですか？
トップレベルの `size` を明示して返されるヒット総数を制限し、代表的なクエリで `k` を調整してください。`post_filter` によって最終的な結果数が減っているかも確認します。これにより、候補の検索と後続処理に送るパッセージ数を切り分けられます。
:::

:::warning よくある落とし穴
- **OpenSearch の `knn` クエリで `size` を省略すること。** `size` がないと、OpenSearch は合計で `k` 件ではなく、シャードごと、セグメントごとに `k` 件を返すため、後続のプロンプトが溢れ、ネットワーク帯域が無駄になります。
- **k-NN のグラフメモリの予算を超えること。** `KNNGraphMemoryUsage` が非ヒープ RAM の 50 パーセントを超えるままにすると、メモリの圧迫が起こり、検索レイテンシーが劣化します。`knn.memory.circuit_breaker.limit` と照らし合わせて監視してください。
- **`post_filter` があるときに `k` 件の結果を期待すること。** `post_filter` は最近傍の選択の後で実行されるため、厳格なメタデータの条件によって、返されるリストが `k` 件を下回ることがあります。
- **テキスト以外のチャンクをリランカーに送ること。** Amazon Bedrock のリランカーモデルはテキストデータでのみ動作します。画像のチャンクを含むマルチモーダルなナレッジベースでは、画像にリランキングを頼ることはできません。
- **OpenSearch の初期サイジングの後に負荷テストを省略すること。** ストレージの見積もりは基準値にすぎません。代表的なクエリの同時実行数でテストしなければ、シャードとメモリのボトルネックが本番環境まで隠れたままになります。
:::

:::exam-lens 試験のポイント
- OpenSearch Service の k-NN のメモリの分配を把握してください。インスタンスの RAM の半分が Java ヒープに割り当てられ（最大 32 GiB）、k-NN はデフォルトで残りの半分のうち最大 50 パーセントを使用します。
- OpenSearch の `knn` クエリに `k` と `size` の両方が現れる理由、`post_filter` がヒット件数を減らす仕組み、そして大量のクエリに `_msearch` を使うべき場合を理解してください。
- Amazon Bedrock Knowledge Bases における `Retrieve`、`RetrieveAndGenerate`、`GenerateQuery`、`AgenticRetrieveStream` を区別してください。
- リランキングの呼び出しが追加されても、Bedrock のリランカーモデルを追加すると全体の FM のコストとレイテンシーが下がる場合を理解し、テキストのみという制約に注意してください。
:::

## まとめ

- 初期の OpenSearch ドメインのサイジングは、ストレージ、シャード、インスタンスタイプを見積もり、その後、代表的なワークロードのテストと CloudWatch の監視によって検証されます。
- OpenSearch の k-NN 検索には、`index.knn` の有効化、`dimension` を持つ `knn_vector` フィールド、`k` とあわせた明示的な `size`、そして `KNNGraphMemoryUsage` の `knn.memory.circuit_breaker.limit` に対する追跡が必要です。
- Amazon Bedrock Knowledge Bases は、カスタムのパイプライン向けの `Retrieve`、引用付きのマネージドな RAG 向けの `RetrieveAndGenerate`、構造化ストア向けの `GenerateQuery`、反復的な分解向けの `AgenticRetrieveStream` を提供します。
- Amazon Bedrock のリランカーモデルは、`Rerank`、`Retrieve`、または `RetrieveAndGenerate` を通じて、クエリの関連性でテキストのチャンクを並べ替えます。これにより、FM に渡すチャンクを減らして、生成のコストとレイテンシーを下げられます。
