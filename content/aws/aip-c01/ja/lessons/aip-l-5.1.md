---
id: aip-l-5.1
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-5.1
lang: ja
title: 'モデルと RAG の評価: 自動ジョブ、LLM-as-a-judge、ナレッジベースの評価'
summary: プログラムによるモデル評価、LLM-as-a-judge によるスコアリング、RAG の評価、S3 の評価レポートを使って、Amazon Bedrock で体系的な評価パイプラインを設計する方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
  title: Evaluate the performance of Amazon Bedrock resources
  checked: 2026-12-06
  expect:
  - semantic robustness
  - Programmatic model evaluation jobs
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-automatic.html
  title: Creating an automatic model evaluation job in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - automatic model evaluation job
  - prompt datasets
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-judge.html
  title: Evaluate model performance using another LLM as a judge
  checked: 2026-12-06
  expect:
  - generator model
  - evaluator model
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-kb.html
  title: Evaluate the performance of RAG sources using Amazon Bedrock evaluations
  checked: 2026-12-06
  expect:
  - Retrieve only
  - Retrieve and generate
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-evaluation-report.html
  title: Review model evaluation job reports and metrics in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Model evaluation home page
  - Amazon S3 bucket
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
コンプライアンスエンジニアリングチームは、社内のポリシーアシスタントを支える基盤モデルと検索バックエンドの両方をアップグレードする計画です。手動のデモでは、誤った回答が無関係な検索済みの一節によるものか、モデルの合成が弱いことによるものかを示せないため、ステークホルダーは場当たり的なスポットチェックに不満を持っています。さらに、チームは Amazon Bedrock の基盤モデルを、カスタマイズされたモデルや Bedrock の外で動作する外部モデルと比較し、ガバナンスのレビューのために監査可能なレポートを保存したいと考えています。ベンチマークを客観的に行うために、モデルと RAG パイプラインに対して適切な Amazon Bedrock の評価ワークフローを選択する必要があります。
:::

## 押さえておくべきこと

### プログラムによるモデル評価ジョブ

Amazon Bedrock の評価は、Amazon Bedrock の内外にあるモデルと Retrieval Augmented Generation（RAG）のソースを評価するための、構造化されたワークフローを提供します。プログラムによる（自動の）モデル評価ジョブは、タスク全体にわたって素早くスコアを計算するため、人によるラベル付けなしで候補をベンチマークできます。組み込みのデータセットに対して自動評価を実行することも、ドメインに合わせた独自のカスタムのプロンプトデータセットを用意することもできます。セマンティックな頑健性のような、計算によって得られる特性を測定できます。

Amazon Bedrock の評価ジョブは、6 種類のモデルカテゴリーをサポートしています。

- Amazon Bedrock でホストされる**基盤モデル**。
- **Amazon Bedrock Marketplace のモデル**。
- **カスタマイズされた基盤モデル**（例えばファインチューニングされたモデル）。
- **インポートされた基盤モデル**。
- インテリジェントなルーティングの構成のための**プロンプトルーター**。
- **Provisioned Throughput を持つモデル**。

自動ジョブは、固定されたプロンプトデータセット上で再現可能なスコアを計算するため、初期の候補のスクリーニング、プロンプトやモデルの更新後の回帰チェック、コストと品質を比べる複数モデルの並列比較に適しています。

### LLM-as-a-judge による評価

厳密な文字列のメトリクスでは自由記述の回答の品質を判断できない場合、ジャッジモデルを使うモデル評価ジョブは、**生成モデル**と**評価モデル**（2 つ目の LLM）を組み合わせます。データセットにプロンプトを用意すると、生成モデルがレスポンスを生成し、評価モデルが各プロンプトとレスポンスのペアを採点して、そのスコアの自然言語による説明を書きます。

ハイブリッドな環境全体で LLM-as-a-judge を柔軟にする、2 つのアーキテクチャ上の選択肢があります。

- **推論を再実行せずに外部モデルを評価する。** Amazon Bedrock の生成モデルを選択する代わりに、Amazon Bedrock 以外のモデルの推論レスポンスのデータを、プロンプトデータセットの中に自分で持ち込めます。レスポンスのデータが提供されると、Amazon Bedrock はモデルの呼び出しのステップを飛ばし、お客様のレスポンスを評価モデルに直接送ります。
- **CLI と API による OpenAI Responses API のサポート。** `bedrock-mantle` エンドポイント上の OpenAI Responses API を通じて呼び出される生成モデルは、AWS CLI と Amazon Bedrock API を通じて評価ジョブでサポートされますが、Amazon Bedrock コンソールではそれらを選択できません。

Amazon Bedrock の組み込みメトリクス（それぞれ専用の評価プロンプトに裏付けられています）から選択することも、ビジネスルールに合わせたカスタムのメトリクスを定義することもできます。サポートされている評価モデルには、Amazon Nova（例: `amazon.nova-pro-v1:0`、`amazon.nova-micro-v1:0`、`amazon.nova-premier-v1:0`、`amazon.nova-2-lite-v1:0`）、Anthropic Claude（Claude 3.5、3.7、Haiku、Sonnet 4/4.5/4.6、Opus 4.5/4.6/4.7/4.8 を含む）、Meta Llama（`meta.llama3-1-70b-instruct-v1:0`、`meta.llama3-3-70b-instruct-v1:0`）、Mistral Large（`mistral.mistral-large-2402-v1:0`、`mistral.mistral-large-2407-v1:0`）、OpenAI GPT（`openai.gpt-5.4`、`openai.gpt-5.5`）があります。クロスリージョンの推論プロファイルもサポートされています。組み込みとカスタムの評価モデルの一覧はわずかに異なることに注意してください（例えば、`mistral.mistral-large-2407-v1:0` と `meta.llama3-3-70b-instruct-v1:0` はカスタムメトリクスの評価モデルの一覧に現れます）。コンソールでは、メトリクスのサマリーカードに、データセットの最初の 5 つのプロンプトに対する説明とともにスコアのヒストグラムが表示され、完全なレポートは S3 に保存されます。

### RAG の評価: Retrieve only と Retrieve and generate

RAG アシスタント全体を最終的な回答の段階でだけ評価すると、失敗がベクトル検索の段階で起きたのか、テキスト生成の段階で起きたのかが分かりません。Amazon Bedrock の RAG 評価は、LLM を使って、Amazon Bedrock Knowledge Bases と外部の RAG ソースの両方（これも、お客様自身の推論レスポンスのデータを提供することで）のメトリクスを計算します。評価データセットは、ユーザーのクエリと、正解（期待される検索済みのテキストと期待されるレスポンス）のペアを提供するため、評価モデルは既知の回答に対する整合性を測定できます。

Amazon Bedrock は、2 つの異なる RAG の評価モードをサポートしています。

- **Retrieve only。** Amazon Bedrock Knowledge Base または外部の RAG ソースが返した一節だけを、期待される検索済みのテキストに照らして評価します。チャンキング、埋め込み、k-NN のパラメーター、リランキングを調整するときに、生成 FM の挙動について費用を払ったり、混同したりせずに使ってください。
- **Retrieve and generate。** 検索された一節と、レスポンス生成モデルが生成した要約（または外部の RAG のレスポンスのデータ）の両方を評価します。リリース前に、エンドツーエンドの根拠のある回答、有用性、モデルと検索の相乗効果を検証するために使ってください。

### 評価レポートとメトリクスのレビュー

評価ジョブが終了し、モデル評価のホームページにある「Model evaluations」の表で、そのステータスが `Ready` に変わると、Amazon Bedrock コンソールでスコアと説明を直接確認したり、ジョブの作成時に指定した Amazon S3 バケットから完全な出力の成果物をダウンロードしたりできます。完全な評価レポートを S3 に保持しておくと、自動化された品質ゲート、モデルのリリースをまたいだ過去との比較、品質、レイテンシー、トークン効率についてのステークホルダーへの報告が可能になります。

| 評価モード | 評価の対象 | 必要な主な入力 | 最適な使用場面 |
|---|---|---|---|
| プログラムによる自動評価 | 組み込みまたはカスタムのデータセット上の単一モデル | 組み込みまたはカスタムのプロンプトデータセット | 素早いベースラインのスクリーニングとセマンティックな頑健性のチェック |
| LLM-as-a-judge（組み込みメトリクス） | ジャッジ LLM によって採点される生成モデルのレスポンス | プロンプトデータセット（任意で外部のレスポンス） | 標準的な基準による自由記述のレスポンスの採点 |
| LLM-as-a-judge（カスタムメトリクス） | ドメインのルーブリックに対する生成モデルのレスポンス | プロンプトデータセットとカスタムのメトリクスの定義 | 専門的なビジネスやコンプライアンスのルーブリックの適用 |
| RAG 評価（Retrieve only） | ナレッジベースまたは外部のリトリーバーのチャンク | クエリと、正解の期待される検索済みテキスト | FM の生成から検索の品質を切り分ける |
| RAG 評価（Retrieve and generate） | 検索されたチャンクと生成された要約 | クエリ、正解のテキスト、期待されるレスポンス | エンドツーエンドの RAG の精度全体を検証する |

## 実際の仕組み

Bedrock の RAG と LLM-as-a-judge の評価スイートを起動する前に、コンプライアンスチームは Python のスクリプトを書いて、正解のデータセットを検証し、データセットを Amazon S3 にアップロードする前に、サポートされているモデル ID を使って生成モデルと評価モデルの候補の組み合わせを準備します。

```python
import json

SUPPORTED_BUILT_IN_JUDGES = {
    "amazon.nova-pro-v1:0",
    "anthropic.claude-sonnet-4-20250514-v1:0",
    "meta.llama3-1-70b-instruct-v1:0",
}

def build_rag_eval_record(query, expected_contexts, expected_answer, external_response=None):
    if not query or not expected_contexts or not expected_answer:
        raise ValueError("RAG evaluation requires query, expected contexts, and expected answer.")
    record = {
        "query": query,
        "groundTruthContexts": expected_contexts,
        "groundTruthAnswer": expected_answer,
    }
    if external_response is not None:
        record["externalModelResponse"] = external_response
    return record

def validate_judge_selection(generator_id, evaluator_id):
    if generator_id == evaluator_id:
        raise ValueError("Select two different models for generator and evaluator.")
    if evaluator_id not in SUPPORTED_BUILT_IN_JUDGES:
        raise ValueError(f"Unsupported judge model: {evaluator_id}")
    return {"generator": generator_id, "evaluator": evaluator_id}

sample = build_rag_eval_record(
    query="What is the retention window for audit logs?",
    expected_contexts=["Audit logs must be retained for seven years in immutable storage."],
    expected_answer="Audit logs are retained for seven years in immutable storage.",
)
pair = validate_judge_selection(
    generator_id="amazon.nova-2-lite-v1:0",
    evaluator_id="anthropic.claude-sonnet-4-20250514-v1:0",
)
print(json.dumps({"pair": pair, "sample": sample}, indent=2))
```

チームはまず **Retrieve only** の評価を実行し、2 つのナレッジベースの構成を比較して、`groundTruthContexts` に対する検索の整合性を確認します。より高いスコアのリトリーバーに決めた後、Bedrock の生成モデルの候補全体に対して **Retrieve and generate** の評価を実行し、外部モデルの事前に取得済みのレスポンスを使った LLM-as-a-judge のジョブも実行します。コンソールでは、メトリクスのサマリーカードのヒストグラムと最初の 5 つのプロンプトの説明を確認し、ジョブのステータスが `Ready` になったら完全な S3 のレポートをダウンロードして、スコアとコストのバランスが最も優れたモデルを選びます。

:::predict RAG 評価では検索のみの関連性スコアが高い一方、検索と生成を行う実行では根拠に基づく回答の評価が低くなっています。レビュー担当者はまずどの段階を調べるべきですか？
生成された回答を取得済みのパッセージと照合し、生成設定を調べてください。検索関連性が高いことは有用なコンテキストが届いたことを示し、根拠に基づく回答の評価が低いことは、そのコンテキストを回答にどう使ったかに問題があることを示します。回帰箇所を特定するときは、二つの評価段階を分けて確認してください。
:::

:::warning よくある落とし穴
- **悪い回答をデバッグするときに、エンドツーエンドの RAG 評価だけを実行すること。** Retrieve only のジョブを省略すると、エラーが検索されたチャンクの欠落から来ているのか、生成モデルの幻覚から来ているのかを区別できなくなります。
- **RAG の評価データセットから正解を省略すること。** RAG の評価には、評価モデルが整合性を検証できるように、期待される検索済みのテキストと期待されるレスポンスが必要です。
- **コンソールがすべてのプロンプトの説明を表示すると期待すること。** メトリクスのサマリーカードに説明が表示されるのは、データセットの最初の 5 つのプロンプトだけです。完全な結果は Amazon S3 から取得してください。
- **Bedrock コンソールで OpenAI Responses API の生成モデルを選択しようとすること。** `bedrock-mantle` 上の OpenAI Responses API を通じて呼び出されるモデルは、AWS CLI と Bedrock API を通じてのみ評価ジョブでサポートされます。
- **外部モデルを不必要に再度呼び出すこと。** Bedrock 以外のモデルを評価する場合は、その推論レスポンスのデータをプロンプトデータセットに含めて、Bedrock がモデルの呼び出しを飛ばし、直接評価するようにしてください。
:::

:::exam-lens 試験のポイント
- 自動のモデル評価（組み込みまたはカスタムのプロンプトデータセット、セマンティックな頑健性などのメトリクス）と、LLM-as-a-judge（2 つのモデル、生成と評価、組み込みとカスタムのメトリクス、コンソールのヒストグラムと最初の 5 つの説明、完全な S3 レポート）を区別してください。
- 推論レスポンスのデータを持ち込むことで、Bedrock 以外のモデルと外部の RAG ソースを評価する方法を把握してください（Bedrock は呼び出しを飛ばします）。
- Retrieve-only と Retrieve-and-generate の RAG 評価のどちらを選ぶべきか、および正解の要件を把握してください。
- 生成モデルとしてサポートされている 6 種類の Bedrock モデルのタイプと、ジョブのステータスが `Ready` になったときに完全な評価出力がどこにあるかを覚えてください。
:::

## まとめ

- Amazon Bedrock の評価は、Bedrock のモデル、カスタマイズまたはインポートされたモデル、プロンプトルーター、Provisioned Throughput のモデル、ナレッジベース、外部のモデルや RAG ソースをベンチマークします。
- プログラムによる評価ジョブは、組み込みまたはカスタムのプロンプトデータセットを使い、セマンティックな頑健性などのメトリクスを計算します。
- LLM-as-a-judge は、生成モデル（または提供された外部のレスポンスのデータ）と、サポートされている評価モデルを組み合わせて、組み込みまたはカスタムのメトリクスの下で、スコアと説明を返します。
- RAG の評価は、**Retrieve only**（期待されるテキストに対してチャンクの検索を切り分ける）と **Retrieve and generate**（エンドツーエンドのレスポンス全体を評価する）に分かれます。
- ジョブが `Ready` に達すると、サマリーのヒストグラムと最初の 5 つの説明がコンソールに表示されます。完全なレポートは、お客様の Amazon S3 バケットに保存されます。
