---
id: aip-l-3.4b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.4
lang: ja
title: '透明性と説明可能性: モデルカード、電子透かし、引用、人による評価'
summary: SageMaker Model Cards でモデルの制約を文書化し、生成されたテキストと音声に電子透かしを埋め込み、ナレッジベースの引用を提示し、人による評価ジョブを整理する方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
  title: Amazon SageMaker Model Cards
  checked: 2026-12-06
  expect:
  - Intended uses of a model
  - Risk rating for model card
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/watermarking.html
  title: Watermarking in Amazon Bedrock
  checked: 2026-12-12
  expect:
  - statistical pattern
  - add the x-openai-watermark header with the value true
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-retrieval.html
  title: Retrieving information from data sources using Amazon Bedrock Knowledge Bases
  checked: 2026-12-06
  expect:
  - The RetrieveAndGenerate operation
  - deduplicated source chunks
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-human.html
  title: Creating a model evaluation job that use human workers in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - human-based model evaluation job
  - custom prompt dataset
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
ある企業のヘルスケアテクノロジーグループは、ガバナンス承認に向けて、臨床要約アシスタントと医療ポリシー検索ポータルを準備しています。社内監査人は、各モデルの想定用途、禁止用途、リスク評価、評価メトリクス、注意事項を記録した正式な成果物を求めています。製品コンプライアンス部門はまた、生成されたテキストと合成音声に知覚できない電子透かしを付与できるか、ポリシーリポジトリからの回答が各主張を支えたドキュメントのチャンクを証明できるか、そして公開前に専門家を正式な評価ジョブとして組織できるかを確認したいと考えています。SageMaker Model Cards、Amazon Bedrock の電子透かし、ナレッジベースの検索による引用、人による評価ジョブを組み合わせて、一貫した透明性の計画を立てる必要があります。
:::

## 押さえておくべきこと

### SageMaker Model Cards によるガバナンスの文書化

Amazon SageMaker Model Cards は、ガバナンス、監査、責任ある AI のレポートのために、ライフサイクル全体にわたる重要なモデルの詳細を、単一の構造化された記録として提供します。Model Cards は SageMaker Model Registry と直接統合されているため、チームはモデルのバージョンを登録する際に監査用のメタデータを添付できます。承認ステータスの更新以外のモデルカードへのすべての編集は、新しいモデルカードのバージョンを作成し、不変の変更履歴を維持します。また、どのモデルカードも PDF としてエクスポートして、関係者に配布できます。

SageMaker Python SDK または API を使ってモデルカードを作成する場合、内容は Model Card JSON スキーマ（`SageMakerModelCardSchema`）に従い、6 つのトップレベルのセクションを持ちます。

- **`model_overview`。** `model_description`、`model_creator`、`model_artifact` の S3 の場所、`algorithm_type`、`problem_type`、`model_owner` を記録します。
- **`intended_uses`。** `purpose_of_model`、`intended_uses`（適切な用途と不適切な用途、および開発時の前提）、`factors_affecting_model_efficiency`、`risk_rating`（`High`、`Medium`、`Low`、または `Unknown`）、`explanations_for_risk_rating` を文書化します。
- **`business_details`。** `business_problem`、`business_stakeholders`、`line_of_business` を記録します。
- **`training_details`。** `objective_function`（`Maximize` または `Minimize`）、`training_observations`、`training_job_details`（ARN、データセットの S3 パス、コンテナイメージの URI、メトリクス、ハイパーパラメーター）を格納します。
- **`evaluation_details`。** 評価の観察結果、`evaluation_job_arn`、データセットの URI、`metric_groups`（`number`/`string`/`boolean` の単純なメトリクス、`linear_graph`、`bar_chart`、`matrix` のメトリクス）を保持します。SageMaker Clarify または SageMaker AI Model Monitor が生成した JSON の評価レポートを S3 にアップロードし、その S3 URI を指定すると、メトリクスを自動的に解析できます。
- **`additional_information`。** `ethical_considerations`、`caveats_and_recommendations`、任意の `custom_details` を含みます。

### Amazon Bedrock の電子透かしによる来歴

Amazon Bedrock の電子透かしは、AI が生成したコンテンツに埋め込まれた、知覚できない機械可読の信号です。テキストモデルではトークンの選択に含まれる統計的なパターン、音声モデルでは音声に埋め込まれた信号となります。モデルプロバイダーが提供する、または支援する検出ツールは、その信号についてコンテンツを検査できますが、その挙動はプロバイダーによって大きく異なります。

- **Amazon Nova Sonic の音声モデル。** Amazon Nova 2 Sonic と Amazon Nova 2.5 Sonic は、生成されたすべての音声に、デフォルトで聞き取れない電子透かしを埋め込みます。これは無効にできません。レスポンスで返されるテキストの書き起こしには電子透かしは入りません。音声ファイルの電子透かしを確認するには、AWS アカウントチームに問い合わせてください。
- **Anthropic Claude のテキストモデル。** サポートされている Claude モデル（Fable 5 から 5.2、Mythos 5 から 5.2、Haiku 4.5 と 5.5、Opus 4.5 から 5.5、Sonnet 4.5 から 5.5 を含む）は、デフォルトでテキストの電子透かしを埋め込みます。これは無効にできず、リクエストの変更も不要で、API のレスポンス形式も変わりません。ただし、Claude 4.5 および 4.6 のモデルでは、`temperature`、`top_p`、`top_k` をデフォルト以外の値に設定すると、出力が電子透かしを確実に保持しなくなります。対象となる組織は、Anthropic に検出へのアクセスを申請できます。
- **OpenAI GPT のテキストモデル。** サポートされている GPT-5.6 と GPT-6 のモデルでは、電子透かしはデフォルトでオフです。有効にするには、Responses API では、`bedrock-runtime` または `bedrock-mantle` エンドポイントに送信するリクエストに HTTP ヘッダー `x-openai-watermark: true` を含めます。`bedrock-runtime` の Converse と InvokeModel でもこのヘッダーを使えます。OpenAI の電子透かしは AWS GovCloud（US）リージョンでは利用できません。また、そのリージョンでサポートされていないモデル（GPT-6 Astra や GPT-6.1 Sol など）に対して Ultrafast の `service_tier` を指定すると、HTTP 400 で拒否されます。`True` や `1` のような無効なヘッダー値を送信したり、ヘッダーを重複させたりすると、`false` またはヘッダーなしでは電子透かしはオフのままです。`True` や `1` のような値、または重複ヘッダーでは、生成の前に HTTP 400 エラーが返されます。

アーキテクトは、電子透かしの厳格な制約をコンプライアンスチームに伝える必要があります。電子透かしは目に見えるラベルやユーザーへの通知ではありません。検出は確率的であり（特に短いテキストでは信頼性が低く、見逃しと誤検出の両方が起こり得ます）、編集、言い換え、翻訳、圧縮、トリミングによって信号が弱まったり消えたりすることがあります。電子透かしがないからといって人間が書いたことは証明されず、電子透かしが検出されたからといって誰が生成したか、誰かが編集したかどうか、内容が正確かどうかは証明されません。

### Amazon Bedrock Knowledge Bases における情報源の帰属と引用

検索拡張生成（RAG）のワークロードでは、説明可能性は、各回答の裏にある正確な根拠をユーザーに示せるかどうかにかかっています。Amazon Bedrock Knowledge Bases は、透明性とオーケストレーションのさまざまなニーズに合わせた、4 つの検索 API オペレーションを提供しています。

- **`Retrieve`。** ナレッジベースに問い合わせ、最も関連性の高い情報源のチャンクまたは画像を配列として返します。検索と生成を切り離すため、アプリケーションは基盤モデルを呼び出す前に、情報源の一節を検査、フィルタリング、または表示できます。
- **`RetrieveAndGenerate`。** `GenerateQuery`（構造化データストアに接続されている場合）、`Retrieve`、`InvokeModel` を 1 つのマネージドな RAG 呼び出しにまとめます。これにより、特定の情報源のチャンクを指す引用付きの自然言語の回答が生成されます。データソースに視覚的な要素が含まれる場合、モデルはそれらの画像からの洞察を取り込み、画像についても情報源の帰属を提供します。
- **`GenerateQuery`。** ユーザーの自然言語による質問を、接続された構造化データストアと互換性のある構造化クエリに変換します。
- **`AgenticRetrieveStream`。** 基盤モデルを使って、複雑なクエリをサブクエリに分解し、ナレッジベースから関連する一節を反復的に取得し、十分かどうかを評価して、重複を除いた情報源のチャンクを、可観測性のためのトレースイベントとともに返します。

`Retrieve` と `RetrieveAndGenerate` はどちらも、結果を再ランク付けモデルに渡すことをサポートしています。これにより、引用や生成の前に、返される根拠の関連性ランキングを改善できます。

### Amazon Bedrock の人による評価ジョブ

自動化されたメトリクスや LLM ジャッジは、医療や法務のトリアージといった機微な分野における、ドメインの専門家によるレビューの代わりにはなりません。Amazon Bedrock は、指定された人のワークチームが、お客様が管理するプロンプトに対してモデルの出力を採点するための、人によるモデル評価ジョブをサポートしています。このワークフローを設定するには、人による評価に合わせたカスタムのプロンプトデータセットを準備し、人の評価者のためのワークチームを作成して管理し、評価ジョブのライフサイクル（作成、一覧表示、停止、削除の操作）を管理します。人による評価の結果を SageMaker Model Cards と組み合わせると、本番環境への昇格前に、テストプロンプト、レビュアーの所見、文書化された注意事項を結び付ける、エンドツーエンドの記録が作成されます。

## 実際の仕組み

検証可能なガバナンスの成果物と、`bedrock-runtime` または `bedrock-mantle` 上の任意の OpenAI テキストの電子透かし機能を併用するアプリケーションを構築する場合は、バージョン管理されたモデルカードの JSON ペイロード（SageMaker Model Registry 用）を維持し、OpenAI クライアントを正確な `x-openai-watermark` ヘッダーで構成します。次の Python スクリプトは、`SageMakerModelCardSchema` に一致する有効なモデルカードの辞書を構築し、両方のエンドポイント向けに文書化された Responses API のクライアント設定を示します。

```python
import json
from openai import OpenAI

# For bedrock-mantle, use /openai/v1 and model ID openai.gpt-5.6-sol.
MODEL_ID = "us.openai.gpt-5.6-sol"  # bedrock-runtime

model_card_content = {
    "model_overview": {
        "model_description": "Clinical policy assistant for internal care teams.",
        "model_creator": "Healthcare Platform AI",
        "algorithm_type": "Retrieval Augmented Foundation Model",
        "model_owner": "Clinical Risk Governance",
    },
    "intended_uses": {
        "purpose_of_model": "Summarize internal clinical policy documents with citations.",
        "intended_uses": "Internal policy lookup by credentialed clinicians.",
        "factors_affecting_model_efficiency": "Performance drops on unindexed local protocols.",
        "risk_rating": "Medium",
        "explanations_for_risk_rating": "Human clinician verifies all citations before care decisions.",
    },
    "additional_information": {
        "ethical_considerations": "Do not use for autonomous diagnosis or billing appeals.",
        "caveats_and_recommendations": "Display Knowledge Base citations alongside every answer.",
    },
}

print("Serialized Model Card JSON:")
print(json.dumps(model_card_content, indent=2))

# Requires OPENAI_BASE_URL (bedrock-runtime or bedrock-mantle endpoint) and OPENAI_API_KEY in environment
client = OpenAI(default_headers={"x-openai-watermark": "true"})
response = client.responses.create(
    model=MODEL_ID,
    input="Write a brief patient handout explaining appointment check-in steps.",
)
print(response.output_text)
```

検索ポータル自体については、生成された各段落が特定の S3 のドキュメントのチャンクや画像にリンクバックするように `RetrieveAndGenerate` を呼び出してください。複数ステップのクエリで、各サブクエリと取得されたチャンクを示すトレースイベントが必要な場合は、`AgenticRetrieveStream` を使用してください。

### AWS における透明性と来歴の仕組みの比較

| 仕組み | 生成される成果物または信号 | 適用範囲とエンドポイント | 主な制約 |
|---|---|---|---|
| SageMaker Model Cards | バージョン管理された JSON の記録と PDF エクスポート | SageMaker AI と Model Registry | 承認の更新以外の編集は新しいバージョンを作成します |
| Bedrock のテキストと音声の電子透かし | 知覚できないトークンのパターンまたは音声信号 | OpenAI Responses API は `bedrock-runtime` と `bedrock-mantle`（プロバイダーにより異なります） | 確率的であり、編集や短いテキストによって弱まります |
| Knowledge Bases の `RetrieveAndGenerate` | チャンクと画像の引用を伴う根拠のある回答 | Amazon Bedrock Knowledge Bases | チャンクの品質と検索の関連性に依存します |
| Knowledge Bases の `AgenticRetrieveStream` | 重複を除いたチャンクとサブクエリのトレースイベント | Amazon Bedrock Knowledge Bases | 最終的な回答ではなく、取得された根拠とトレースを返します |
| Bedrock の人による評価ジョブ | ドメインの専門家による評価結果 | Amazon Bedrock のモデル評価 | カスタムのプロンプトデータセットと管理されたワークチームが必要です |

:::predict レビュー記録では、生成されたサンプルの一つにウォーターマークのシグナルが確認されました。一方、編集済みサンプルにはシグナルがなく、両者には異なる変換処理が行われています。シグナルがないことから、編集済みサンプルを人が作成したと判断できますか？
いいえ。ウォーターマークの検出は確率的であり、変換によってシグナルが消えることがあります。結果は限定的な証拠として記録し、サンプルの履歴を保持してください。シグナルの不在を人による作成の証明とみなさず、承認済みの来歴確認とレビュー手順を使用してください。
:::

:::warning よくある落とし穴
- **電子透かしを目に見える開示や著作の証明とみなすこと。** 電子透かしは目に見える通知ではなく、確率的で知覚できない信号です。編集、言い換え、短い応答によって消えることがあり、電子透かしがないことは人が作成したことを決して証明しません。
- **ヘッダー値の誤り。** `x-openai-watermark` は 1 回だけ指定します。有効にするには `true`、無効にするには `false` を使います。どちらの Responses API エンドポイントでも、重複したヘッダーや `True`、`1` は HTTP 400 の原因になります。
- **電子透かしが重要な場合に、Claude 4.5 または 4.6 のモデルでデフォルトのサンプリングパラメーターを変更すること。** これらのモデルでは、デフォルト以外の `temperature`、`top_p`、`top_k` の値によって、電子透かしを確実に埋め込めなくなります。
- **自動的に組み込みの引用が得られると期待して `Retrieve` を選ぶこと。** `Retrieve` は、カスタムのパイプライン向けに生の情報源のチャンクを返します。一方、`RetrieveAndGenerate` は、チャンクと画像の情報源の帰属が付いた回答を生成します。
- **バージョン管理されたモデルカードではなく、非公式の Wiki に文書を書くこと。** Wiki は、デプロイされた成果物から乖離していきます。SageMaker Model Cards は、`intended_uses`、`risk_rating`、Clarify や Model Monitor の JSON レポート、注意事項を、Model Registry の不変のバージョンに直接紐付けます。
:::

:::exam-lens 試験のポイント
- SageMaker Model Cards の JSON スキーマの 6 つのセクション、`risk_rating` の 4 つの列挙値（`High`、`Medium`、`Low`、`Unknown`）、PDF エクスポート、S3 からの Clarify や Model Monitor の JSON レポートの自動解析を把握してください。
- プロバイダーごとの電子透かしの挙動を比較してください。Nova Sonic の音声（デフォルトでオン、音声のみで、書き起こしには入らない）、Anthropic Claude のテキスト（デフォルトでオン、4.5/4.6 でデフォルト以外のサンプリングの影響を受ける）、OpenAI GPT のテキスト（デフォルトでオフ、両エンドポイントの Responses API で `x-openai-watermark: true` によってオプトインする）です。
- ナレッジベースの検索オペレーションを区別してください。`Retrieve`（生のチャンク）、`RetrieveAndGenerate`（チャンクと画像の引用を伴う完全な RAG）、`GenerateQuery`（構造化ストアのクエリ生成）、`AgenticRetrieveStream`（トレースイベントを伴う反復的なサブクエリの分解）です。
- Bedrock の人によるモデル評価ジョブを、管理されたワークチームとカスタムのプロンプトデータセットをモデル品質の評価に取り入れるための仕組みとして認識してください。
:::

## まとめ

- SageMaker Model Cards は、ガバナンスのドキュメント（`intended_uses`、`risk_rating`、トレーニングと評価の詳細、注意事項）を、不変のバージョン管理と Model Registry との統合によって標準化します。
- Amazon Bedrock の電子透かしは、Nova Sonic の音声と、Claude またはオプトインした OpenAI のテキストに、知覚できない信号を埋め込みます。これは確率的な検出と編集による制限を受けます。
- ナレッジベースの `RetrieveAndGenerate` は回答にチャンクと画像の引用を付与し、`AgenticRetrieveStream` は分解された多段階の検索のためにトレースイベントを出力します。
- Amazon Bedrock の人によるモデル評価ジョブは、ドメインの専門家がモデルの振る舞いを判断する必要がある場合に、カスタムのプロンプトデータセットと管理されたワークチームを組み合わせます。
