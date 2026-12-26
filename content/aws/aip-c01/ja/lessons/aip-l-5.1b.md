---
id: aip-l-5.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-5.1
lang: ja
title: 人による評価、プロンプトのテスト、本番バリアントによるオンライン A/B テスト
summary: 人による評価ジョブ、Prompt management のバージョンテスト、SageMaker AI の複数バリアントによる A/B テストと制御されたトラフィックの移行を使って、GenAI の変更を検証します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-human.html
  title: Creating a model evaluation job that use human workers in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - human workers
  - Manage a work team
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-test.html
  title: Test a prompt using Prompt management
  checked: 2026-12-06
  expect:
  - promptVariables field
  - Create version
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-ab-testing.html
  title: Testing models with production variants
  checked: 2026-12-06
  expect:
  - TargetVariant parameter
  - production variants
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
ある金融アドバイザリーチームは 2 つの更新を準備しています。1 つは Amazon Bedrock Prompt management で改訂された、顧客向けのプロンプトテンプレート、もう 1 つは Amazon SageMaker AI にデプロイされた新しくファインチューニングされたモデルです。自動評価ジョブは有望なスコアを示しましたが、プロダクトのレビュー担当者は、自動評価ツールが見落とした、微妙なトーンと書式のリグレッションを指摘しました。同時に、プラットフォームの信頼性エンジニアは、本番環境のレイテンシーと精度をまず検証せずに、ライブトラフィックの 100 パーセントを新しい SageMaker モデルへ一度に切り替えることを拒否しています。人による評価、再現可能なプロンプトのテスト、制御された複数バリアントの A/B テストを組み合わせて、両方の更新を安全に検証する必要があります。
:::

## 押さえておくべきこと

### 人を使ったモデル評価ジョブ

自動メトリクスと LLM ジャッジはスクリーニングを加速しますが、ドメインのニュアンス、ブランドのトーン、微妙なコンプライアンスの期待値を常に捉えられるとは限りません。Amazon Bedrock は、人のワーカーを使うモデル評価ジョブをサポートしています。自社の従業員または業界の専門家が出力をレビューし、評価と好みを提供できます。

Amazon Bedrock で人を使った評価ジョブを設定するには、3 つの運用上の要素が必要です。

- **ワークチームの管理。** タスクを割り当てる前に、Amazon Bedrock の中で人の評価者のワークチームを作成して管理します。
- **カスタムのプロンプトデータセット。** 人による評価ジョブは、レビュー担当者が判断しなければならないプロンプトやシナリオに合わせた、カスタムのプロンプトデータセットを使います。
- **ジョブのライフサイクルの操作。** 作成後は、実行中または完了した人による評価ジョブを一覧表示し、必要に応じてジョブを途中で停止し、不要になったジョブを削除し、完了した結果を Amazon Bedrock コンソールまたは Amazon S3 で確認できます。

### Amazon Bedrock Prompt management でのプロンプトのテスト

プロンプトの編集を本番に昇格させる前に、Amazon Bedrock Prompt management では、コンソールまたは API から、変更可能な `Prompt draft` と変更不可能な `Versions` の両方をテストできます。コンソールのプロンプトビルダーでは、`Configurations` ペインでモデルを選択し、`Test variables` に値を入力して、`Test window` ペインで `Run` を選択します。テスト変数の値は一時的なものであり、プロンプトを保存しても保存されない点に注意してください。ドラフトが期待どおりに動作したら、`Create version` を選択して、本番で使うための変更不可能なスナップショットを作成します。

管理されたプロンプトは、3 つのランタイムの統合パスでもテストできます。

- **ランタイム API の直接呼び出し。** `InvokeModel`、`InvokeModelWithResponseStream`、`Converse`、または `ConverseStream` の `modelId` パラメーターに、プロンプトの ARN（バージョンを含む）を渡し、`promptVariables`（`{"variable_name": {"text": "value"}}`）に変数の値を指定します。`messages` と `system` はプロンプトテンプレートの中にあるため、プロンプトを直接呼び出す場合はそれらを省略します。
- **`Converse` と `ConverseStream` に対する Prompt management の制限。** 管理されたプロンプトの ARN と一緒に、`additionalModelRequestFields`、`inferenceConfig`、`system`、`toolConfig` を渡すことはできません。含めた `messages` は、プロンプトに既に定義されているメッセージの後に追加されます。`guardrailConfig` を渡すと、ガードレールはプロンプト全体を評価します。ただし、`ContentBlock` の中の `guardContent` ブロックを使えば、ガードレールの評価をそのブロックに厳密に限定できます。
- **フローとエージェント。** フローの中では、`CreateFlow` または `UpdateFlow` で `promptArn` を参照する `PromptNode` を含め、`InvokeFlow` でテストします。エージェントの場合は、コンソールのテストウィンドウでプロンプトとバージョンをインポートするか、プロンプトのテキストを `InvokeAgent` の `inputText` に渡します。

### SageMaker AI の本番バリアントによるオンライン A/B テスト

オフラインのテストでは、実際の本番のトラフィックパターン、ライブのペイロードでのレイテンシー、ユーザーの振る舞いは測定できません。Amazon SageMaker AI でモデルをホストする場合、複数バリアントのエンドポイントを使うと、単一のエンドポイントの背後に複数の `production_variant` の構成をデプロイできます。それぞれが独自のモデルアーティファクト、コンテナイメージ、インスタンスタイプ、初期インスタンス数を参照します。

SageMaker AI は、検証中にリクエストをルーティングする 2 つの方法をサポートしています。

- **加重トラフィックの分配。** エンドポイントの構成（`create_endpoint_config` または `endpoint_from_production_variants`）で、各バリアントに `initial_weight` を割り当てます。`Variant1` と `Variant2` の両方に `initial_weight=1` を設定すると、受信リクエストは 50/50（それぞれ `1/2`）に分割されます。
- **バリアントの直接指定。** `InvokeEndpoint` の呼び出しで `TargetVariant` を指定すると、そのリクエストを特定のバリアントに強制的に送り、ランダムなトラフィックの分割を上書きします。これにより、QA のスイートや社内のカナリアクライアントは、一般のユーザーに公開する前に `Variant2` をテストできます。

各推論のレスポンスは、それを処理したバリアントを識別し、SageMaker AI はバリアントごとに `Latency` や `Invocations` などの CloudWatch メトリクスを出力します。`Variant1` と `Variant2` の間で、ビジネスメトリクスと ML メトリクス（精度、適合率、再現率、F1 スコア、ROC/AUC など）を比較した後、`UpdateEndpointWeightsAndCapacities` を使ってトラフィックを段階的に移行します（例えば 50/50 から 25/75 へ、最後に 0/100 へ）。エンドポイントを再作成したり中断したりする必要はありません。`Variant2` がトラフィックの 100 パーセントを問題なく処理できたら、安全にエンドポイントを更新し、`Variant1` を削除できます。

### バージョン間でのリグレッションテストと品質ゲート

本番の GenAI パイプラインでは、昇格の前に、変更不可能なアーティファクトと再現可能なチェックを組み合わせる必要があります。`Create version` でプロンプトの編集を固定し、固定された `promptVariables` を使って `Converse` に対する自動テストスイートを実行し、微妙なエッジケースを人を使った評価のワークチームに回し、`TargetVariant` のスモークテストと加重の `UpdateEndpointWeightsAndCapacities` の移行によって、ライブの SageMaker のロールアウトを制御することで、チームはすべてのリリースで一貫した品質ゲートを適用します。

| 検証の仕組み | 対象のアーティファクト | トラフィックまたはデータセット | 主要な制御パラメーターまたは操作 |
|---|---|---|---|
| Prompt management のコンソールでのテスト | `Prompt draft` または `Versions` | 一時的な `Test variables` | `Run` が合格した後の `Create version` |
| Prompt management の `Converse` のテスト | 管理されたプロンプトの ARN（`prompt/ID:VERSION`） | 自動化された `promptVariables` のスイート | `modelId` にプロンプトの ARN、`promptVariables` |
| 人を使ったモデル評価 | ドメインのタスクにおけるモデルの出力 | ワークチームによるカスタムのプロンプトデータセット | ワークチームの管理、ジョブの作成、一覧表示、停止、削除 |
| SageMaker の `TargetVariant` ルーティング | ライブのエンドポイント上の特定のモデルバリアント | 隔離されたテストまたはカナリアのリクエスト | `InvokeEndpoint` の `TargetVariant` |
| SageMaker の加重 A/B ロールアウト | 複数の `production_variant` の候補 | ライブの本番トラフィックの割合 | `UpdateEndpointWeightsAndCapacities` |

## 実際の仕組み

リリースのワークフローでは、まず `bedrock-runtime` を使ってバージョン管理されたプロンプトを検証し、次に `TargetVariant` で新しい SageMaker のモデルバリアントを直接検証してから、`update_endpoint_weights_and_capacities` でライブの本番のウェイトを移行します。

```python
import boto3

bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")
sm_runtime = boto3.client("sagemaker-runtime", region_name="us-east-1")
sm = boto3.client("sagemaker", region_name="us-east-1")

prompt_resp = bedrock_runtime.converse(
    modelId="arn:aws:bedrock:us-east-1:111122223333:prompt/PROMPT_ID:VERSION",
    promptVariables={
        "customer_tier": {"text": "enterprise"},
        "topic": {"text": "portfolio rebalance"},
    },
)
print("Prompt test output:", prompt_resp["output"]["message"]["content"][0]["text"])

endpoint_name = "advisory-model-ab-endpoint"
variant_resp = sm_runtime.invoke_endpoint(
    EndpointName=endpoint_name,
    ContentType="text/csv",
    Body="0.42,1.18,3.05",
    TargetVariant="Variant2",
)
print("Targeted variant:", variant_resp["InvokedProductionVariant"])

sm.update_endpoint_weights_and_capacities(
    EndpointName=endpoint_name,
    DesiredWeightsAndCapacities=[
        {"VariantName": "Variant1", "DesiredWeight": 25},
        {"VariantName": "Variant2", "DesiredWeight": 75},
    ],
)
```

ウェイトの更新を実行する前に、チームは CloudWatch でバリアントごとの `Invocations` と `Latency` を、精度と F1 のメトリクスとあわせて確認します。`Variant2` がトラフィックの 75 パーセントで `Variant1` を上回ったら、`update_endpoint_weights_and_capacities` をもう一度、ウェイトを `0` と `1` にして呼び出し、`Variant1` を削除する前にリクエストの 100 パーセントを `Variant2` にルーティングします。

:::predict 新しい本番バリアントではプロンプト評価スコアが向上しましたが、レビュー担当者から、繰り返し発生するサポート事例への回答が悪化したと報告されています。リリース責任者はトラフィックを切り替える前に何をすべきですか？
現行バージョンと候補バージョンで同じ代表的なサポート事例を実行し、人による評価と失敗例を確認してください。回帰の内容が分かるまでトラフィックの切り替えを保留します。全体スコアだけでは、特定の事例で許容できる回答が維持されているとは判断できません。
:::

```oca-lab
{
  "id": "aip-c01-eval-review-001",
  "type": "branch",
  "title": "評価の回帰を確認する",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "検索のみの実行では関連するサポート用パッセージが見つかりますが、生成された回答の根拠評価は低くなっています。レビュー担当者は次に何を調べるべきですか？",
      "choices": [
        {
          "label": "生成された回答を取得済みのパッセージと比較し、生成設定を調べる。",
          "verdict": "best",
          "outcome": "回帰が見られる段階に焦点を当ててレビューできる。",
          "explain": "検索結果に関連性があるため、次に確認すべきなのは回答でのコンテキストの利用方法です。",
          "next": "second"
        },
        {
          "label": "回答を確認せずに検索結果の件数を増やす。",
          "verdict": "avoid",
          "outcome": "根拠に基づく回答の評価が低い理由は分からないままである。",
          "explain": "関連するパッセージが検索されたことは、すでに証拠で示されています。"
        }
      ]
    },
    "second": {
      "prompt": "候補バージョンの全体スコアは高くなりましたが、人によるレビューでは、繰り返し発生するサポート事例の回答が悪化したと分かりました。安全なリリース判断は何ですか？",
      "choices": [
        {
          "label": "全体スコアが向上したため、トラフィックを切り替える。",
          "verdict": "avoid",
          "outcome": "特定事例の回帰がユーザーに届く可能性がある。",
          "explain": "全体スコアでは、把握済みの繰り返し発生する失敗を解消できません。"
        },
        {
          "label": "切り替えを保留し、サポート事例で両方のバージョンを比較する。",
          "verdict": "best",
          "outcome": "報告された回帰の証拠に基づいてリリースを判断できる。",
          "explain": "トラフィックを変更する前に、代表的な事例と人による評価を確認する。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **コンソールの `Test variables` がプロンプトと一緒に保存されると想定すること。** Prompt management のテスト変数の値は一時的なものであり、保存すると消えます。リグレッションの入力は、テストスイートのコードに保存してください。
- **`Converse` で管理されたプロンプトの ARN と一緒に `inferenceConfig` や `system` を渡すこと。** `modelId` が Prompt management の ARN である場合、Amazon Bedrock は `additionalModelRequestFields`、`inferenceConfig`、`system`、`toolConfig` を拒否します。
- **管理されたプロンプトにおける `guardrailConfig` の適用範囲を誤解すること。** `guardContent` ブロックで特定の `ContentBlock` のエントリに絞り込まない限り、`guardrailConfig` を指定するとガードレールがプロンプト全体に適用されます。
- **A/B の移行中にエンドポイントの構成ではなくウェイトを変更すること。** エンドポイントを再作成せずにトラフィックの割合をライブで調整するには、`UpdateEndpointWeightsAndCapacities` を使ってください。
- **`TargetVariant` がエンドポイントのウェイトの分割に従うと想定すること。** `InvokeEndpoint` で `TargetVariant` を渡すと、ランダムなトラフィックの分配が上書きされ、その呼び出しは指定されたバリアントだけにルーティングされます。
:::

:::exam-lens 試験のポイント
- 人を使った評価ジョブが自動メトリクスをどう補完するか、そしてそれにはマネージドなワークチームとカスタムのプロンプトデータセットが必要であることを把握してください。
- `Converse` で Prompt management のプロンプトを呼び出す方法（`modelId` にプロンプトの ARN、`promptVariables` のマップ）と、禁止されている 4 つのリクエストフィールド（`additionalModelRequestFields`、`inferenceConfig`、`system`、`toolConfig`）を覚えてください。
- SageMaker AI の複数バリアントの A/B テストを理解してください。同じ `initial_weight` はトラフィックを均等に分割し、`TargetVariant` は直接呼び出しのために加重ルーティングを上書きし、`UpdateEndpointWeightsAndCapacities` はエンドポイントのダウンタイムなしでライブのトラフィックを移行します（例: 50/50 から 25/75、そして 0/100 へ）。
- 古いバリアントを廃止する前に、CloudWatch のバリアントごとの `Latency` と `Invocations` が、トラフィックの分布と性能をどう確認するかを把握してください。
:::

## まとめ

- Amazon Bedrock の人を使ったモデル評価ジョブは、専門家による人の判断が必要な場合に、マネージドなワークチームとカスタムのプロンプトデータセットを使います。
- Prompt management では、一時的な変数でドラフトをテストし、`Create version` で変更不可能なバージョンをスナップショットとして保存し、`Converse`、フロー（`PromptNode`）、または `InvokeAgent` を通じてバージョンを呼び出せます。
- `Converse` で管理されたプロンプトを呼び出すには、`system`、`inferenceConfig`、`toolConfig`、`additionalModelRequestFields` を省略し、必要な追加の `messages` を加える必要があります。
- SageMaker AI の本番バリアントは、初期のトラフィックウェイト、`TargetVariant` による上書き、CloudWatch のバリアントごとのメトリクス、そしてライブの `UpdateEndpointWeightsAndCapacities` による移行によって、ダウンタイムなしの A/B テストを可能にします。
