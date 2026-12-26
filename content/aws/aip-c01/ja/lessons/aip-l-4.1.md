---
id: aip-l-4.1
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.1
lang: ja
title: 'Amazon Bedrock のコスト最適化: トークンのカウント、キャッシング、ルーティング、バッチ、蒸留'
summary: 推論の前にトークンを数え、繰り返されるプロンプトの接頭辞をキャッシュし、プロンプトを動的にルーティングし、バッチジョブを実行し、モデルを蒸留することで、Amazon Bedrock の推論コストを削減します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/count-tokens.html
  title: Monitor your token usage by counting tokens before running inference
  checked: 2026-12-06
  expect:
  - CountTokens API
  - bedrock-mantle endpoint
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html
  title: Prompt caching for faster model inference
  checked: 2026-12-06
  expect:
  - Implicit Prompt Caching
  - Explicit Prompt Caching
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
  title: Process multiple prompts with batch inference
  checked: 2026-12-06
  expect:
  - InvokeModel or Converse API format
  - provisioned models
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-routing.html
  title: Understanding intelligent prompt routing in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - default prompt routers
  - response quality difference
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-distillation.html
  title: Customize a model with distillation in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - teacher model
  - invocation logs
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cost-management.html
  title: Track usage and costs in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Per-request metadata tagging
  - CUR 2.0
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
ある SaaS のカスタマーオペレーションチームは、3 つの Amazon Bedrock のワークロードを運用しています。1 つ目は、ユーザーのターンごとに 3,500 トークンのシステムプロンプトとツールカタログを付与する対話型のサポートコパイロット、2 つ目は 200,000 件のサポートチケットを分類する夜間のパイプライン、3 つ目は、英語の FAQ と複雑なトラブルシューティングの質問をすべて、あるファミリーの中で最も高価なモデルに送るクエリルーターです。財務部門は、カウントされていない過大な入力、同一のプロンプト接頭辞の全額料金での再処理、夜間のバッチジョブに対する同期的なリアルタイム呼び出し、そして必要以上に高性能なモデルの選択によって、毎月のコストが急増していることを指摘しています。推論コストを削減しつつ、プロンプトごとのコストの帰属を維持するために、Bedrock のトークンカウント、プロンプトキャッシング、インテリジェントなプロンプトルーティング、バッチ推論、モデルの蒸留を適用する必要があります。
:::

## 押さえておくべきこと

### 推論の前にトークンコストを見積もり、帰属させる

入力トークンと出力トークンのどちらも推論料金の原因となり、分単位と日単位のクォータに算入されます。`bedrock-runtime` の `CountTokens` API は、推論を実行する前に、リクエストが消費する正確な入力トークン数を、料金を発生させることなく計算します。トークン化はモデルファミリーによって異なるため、`invokeModel.body` の JSON 文字列または `converse` オブジェクト（`messages` と `system`）のいずれかと併せて、必ず対象の `modelId` を渡してください。呼び出し元には、`bedrock:CountTokens` と `bedrock:InvokeModel` の両方の IAM 権限が必要です。

重要な境界が 1 つあります。クロスリージョン推論（CRIS）を通じてのみ `bedrock-runtime` で利用可能な Anthropic Claude モデルには、`CountTokens` 用の `bedrock-runtime` のリージョン固有のエンドポイントがないため、`count_tokens` の SDK 呼び出しは検証エラーで失敗します。代わりに、SigV4 で署名された HTTP POST（プロジェクト ARN にスコープされた `bedrock-mantle:CountTokens`）、または `https://bedrock-mantle.<region>.api.aws/anthropic/v1/messages/count_tokens` への `x-api-key` リクエストを送信してください。`bedrock-mantle` のカウントエンドポイントはリクエストのスキーマを厳格に検証し、サポートされていないモデルのフィールドを HTTP 400 で拒否することに注意してください。

コスト最適化が実際に呼び出しごとの支出を下げているかを検証するには、トークンカウントを Amazon Bedrock のコスト追跡と組み合わせてください。ネイティブの手法（IAM プリンシパルによる帰属、アプリケーション推論プロファイル、プロジェクト、ワークスペース）は、AWS Cost Explorer と CUR 2.0 で、使用タイプごとに集計された請求額を日単位で報告します。一方、リクエストごとのメタデータタグ付けは、呼び出しごとのキーと値のタグをモデル呼び出しログに記録し、詳細なトークン分析を可能にします。

### プロンプトキャッシングによる入力トークンコストの削減

プロンプトキャッシングにより、対応するモデルは、毎ターンすべてを再処理するのではなく、長く繰り返されるプロンプトの接頭辞を再利用できます。これにより、入力トークンのコストと応答のレイテンシーを削減できます。Amazon Bedrock は 2 つのモードをサポートしています。

- **暗黙的なプロンプトキャッシング（Implicit Prompt Caching）。** Bedrock とモデルは、リクエスト内にキャッシュマーカーがなくても、一致するプロンプトの接頭辞を自動的に再利用しようとします。これはベストエフォートであり、同一の接頭辞であってもキャッシュヒットは保証されません。Amazon Nova モデルは、キャッシュの使用状況フィールドを報告せず、キャッシュの読み取りを課金せずに、テキストプロンプトに対する暗黙的なキャッシングを提供します。OpenAI GPT-5.5 以前のモデルは、1,024 トークン以上の接頭辞を自動的にキャッシュしようとし、キャッシュ書き込みの料金はかからず、キャッシュ読み取りは割引されます。
- **明示的なプロンプトキャッシング（Explicit Prompt Caching）。** キャッシュチェックポイントを配置して、再利用可能な正確な境界を示します（`Converse` の `cachePoint`、コンテンツブロック上の `cache_control`、またはサポートされている Claude モデル向けのトップレベルの自動キャッシング、OpenAI GPT-5.6 以降では `prompt_cache_options.mode` を伴う `prompt_cache_breakpoint`）。

課金対象のキャッシングでは、キャッシュに書き込まれたトークンはモデルのキャッシュ書き込みレート（OpenAI GPT-5.6 以降の場合は、キャッシュされていない入力の 1.25 倍など、標準レートを超えることがあります）で課金されます。キャッシュヒットは割引されたキャッシュ読み取りレートで課金され、残りのトークンは標準の入力レートで支払われます。`Converse` では、`inputTokens` はキャッシュされていないトークンのみを報告するため、入力トークンの合計は `inputTokens + cacheReadInputTokens + cacheWriteInputTokens` に等しくなります。OpenAI の Responses API のレスポンスでは、`input_tokens` にはすでに `cached_tokens` と `cache_write_tokens` が含まれています。キャッシュから読み取られたトークンは、Anthropic と OpenAI のキャッシングモデルでは、レート制限にカウントされません。

サイレントなミスやエラーを避けるため、正確な配置と TTL のルールに従ってください。

- **接頭辞の順序。** チェックポイントは `tools`、次に `system`、次に `messages` の順に評価され、最小トークンのしきい値（モデルによって 512 から 4,096 トークン。Nova では最大 20K トークン）が、各チェックポイントの前に累積的に適用されます。`tools` を変更すると、キャッシュされた `system` と `messages` は無効になります。1 リクエストあたり最大 4 つのチェックポイント（または 4 回の書き込み）が許可されており、Claude のルックバックチェックは、チェックポイントの前にある約 20 のコンテンツブロックを確認します。
- **TTL の挙動。** Claude と Nova のデフォルトの TTL は 5 分です（ヒットするたびにリセットされます）。GPT-5.6 以降（`prompt_cache_options.ttl` を `"30m"` に設定）と Amazon Ergo-1.0 のデフォルトは 30 分です。サポートされている Claude モデルは `"ttl": "1h"` を受け付けます。これは、フォローアップのターンが 5 分から 1 時間の間隔で届く場合に理想的です。TTL の長いエントリは、必ず TTL の短いエントリより前に配置する必要があります。また、5 分のみのモデルに `ttl` を送信すると `ValidationException` が発生します。
- **エンドポイントの制限。** プロンプトキャッシングはオンデマンドのエンドポイントでのみ動作し、バッチ推論 API では決して動作しません。また、キャッシュのエントリは処理サーバー上に存在します（需要の高いクロスリージョンのルーティングでは、キャッシュの読み取りではなく書き込みが発生することがあります）。

### インテリジェントなプロンプトルーティング

Amazon Bedrock のインテリジェントなプロンプトルーティングは、着信する各プロンプトについて応答品質を予測し、同じファミリー内の 2 つのモデルの間で動的にルーティングする、単一のサーバーレスエンドポイントを提供します（リージョンによって、Amazon Nova ファミリーと Meta Llama ファミリーのサポート対象モデル）。すぐに Amazon Bedrock のデフォルトのプロンプトルーターから始めることも、`--models`、`--fallback-model`、`--routing-criteria`（`responseQualityDifference`）を指定して `CreatePromptRouter`（`create-prompt-router` CLI）で構成されたルーターを作成することもできます。

例えば、Amazon Nova Pro と組み合わせて、フォールバックモデルとして Amazon Nova Lite を設定し、応答品質の差を 10% に設定すると、ルーターは Nova Pro の予測応答品質が Nova Lite を 10% 超上回る場合にのみ、リクエストを Nova Pro に転送します。それ以外の場合は、Nova Lite がより低いコストで応答します。文書化されている 3 つの制約に注意してください。インテリジェントなプロンプトルーティングは英語のプロンプトにのみ最適化されていること、アプリケーション固有のパフォーマンスデータに動的に適応できないこと、そして専門分野では初期のトレーニングデータに依存することです。

### 大量の非同期ワークロードのためのバッチ推論

数千のプロンプトに即時の応答が必要ない場合、バッチ推論は Amazon S3 に保存された JSONL の入力ファイルを非同期に処理し、出力ファイルを S3 に書き戻します（ポーリングを避けるため、EventBridge の通知を使用できます）。レコードは `InvokeModel` または `Converse` のいずれかの形式で作成し、構造化された出力は両方の呼び出しタイプで機能します。設計上重要な制約が 2 つあります。プロビジョニングされたモデルではバッチ推論はサポートされないこと、そして `Converse` の呼び出しタイプを使うバッチジョブはツール呼び出しをサポートしないことです（`toolConfig` は HTTP 400 で失敗します。バッチジョブでツール呼び出しが必要な場合は、モデルネイティブのペイロードを使う `InvokeModel` の呼び出しタイプを使用してください）。

### より小さく、速く、安価なモデルのためのモデル蒸留

モデル蒸留は、より大きく高性能な教師モデル（teacher model）から、より小さく、速く、コスト効率の高い生徒モデル（student model）へ、タスク固有の能力を移します。Amazon Bedrock Model Distillation は、教師モデルからの応答の生成を自動化し、必要に応じて独自のデータ合成技術を適用します（トレーニングデータセットを最大 15k のプロンプトと応答のペアまで拡張でき、合成された教師モデルの呼び出しには、教師モデルのオンデマンドレートで課金されます）。そして、データを訓練用と検証用のセットに分割し、お客様のアカウントだけがアクセスできる非公開の生徒モデルをファインチューニングします。

`.jsonl` 形式の入力プロンプトを指定できます（任意で、正解となるプロンプトと応答のペアを含めることもできます）。または、`requestMetadata` でフィルタリングした、本番環境の CloudWatch Logs や S3 の呼び出しログを再利用することもできます。呼び出しログから直接プロンプトと応答のペアを取得する場合、蒸留ジョブで指定された教師モデルが、ログに記録されたモデルと一致していれば、Bedrock は教師の応答を再生成せずに済みます（教師モデルの推論コストを節約できます）。

## 実際の仕組み

サポートコパイロットのリクエストを送信する前に、アプリケーションは `count_tokens` で入力トークン量を確認し（課金前に過大なプロンプトをトリミングできるように）、長い静的なシステム指示の直後に `cachePoint` を配置し、`requestMetadata` を付与して、呼び出しログがワークロードごとのトークン使用量を記録できるようにします。

```python
import boto3
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"
TOKEN_BUDGET = 8000
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")

system_blocks = [
    {"text": "You are a support operations assistant. " * 250},
    {"cachePoint": {"type": "default"}},
]
messages = [
    {
        "role": "user",
        "content": [{"text": "Summarize refund eligibility for annual enterprise plans."}],
    }
]

count_resp = bedrock_runtime.count_tokens(
    modelId=MODEL_ID,
    input={"converse": {"system": system_blocks[:1], "messages": messages}},
)
if count_resp["inputTokens"] > TOKEN_BUDGET:
    raise ValueError(f"Prompt exceeds budget: {count_resp['inputTokens']} tokens")

try:
    response = bedrock_runtime.converse(
        modelId=MODEL_ID,
        system=system_blocks,
        messages=messages,
        requestMetadata={"workload": "support-copilot", "tier": "cached"},
    )
    usage = response["usage"]
    total_input = (
        usage["inputTokens"]
        + usage.get("cacheReadInputTokens", 0)
        + usage.get("cacheWriteInputTokens", 0)
    )
    print(f"Total input tokens: {total_input}, cached read: {usage.get('cacheReadInputTokens', 0)}")
except ClientError as err:
    print("Bedrock error:", err.response["Error"]["Message"])
```

`count_tokens` には `cachePoint` のないテキストブロックが渡されること、そして `Converse` は `inputTokens` でキャッシュされていないトークンのみを報告するため、`total_input` はキャッシュされていない数、キャッシュ読み取り数、キャッシュ書き込み数を合計していることに注意してください。

### 適切な Bedrock のコスト最適化の手段の選択

| 最適化の手段 | コスト削減の仕組み | 最適なワークロード | 主な制約 |
|---|---|---|---|
| `CountTokens` | API の料金なしで過大な入力を防ぎます | 事前のプロンプトのトリミングとコストの見積もり | CRIS のみの Claude モデルには `bedrock-mantle` エンドポイントが必要です |
| プロンプトキャッシング | 繰り返される接頭辞の読み取りを割り引き、クォータを節約します | マルチターンのチャット、エージェント、繰り返されるシステムとツール | オンデマンドのみ。最小の接頭辞は 512 から 4,096 トークンです |
| インテリジェントなプロンプトルーティング | 簡単なクエリを、より安価な同一ファミリーのモデルにルーティングします | 複雑さが混在する英語のプロンプト（Nova/Llama） | 英語のみ。1 つのファミリー内の 2 つのモデルから選択します |
| バッチ推論 | 大規模なデータセットを S3 で非同期に処理します | 夜間の分類とオフラインでの情報付加 | プロビジョニングされたモデルは不可。`Converse` のバッチでは `toolConfig` 不可 |
| モデル蒸留 | 大きな教師モデルを、ファインチューニングされた生徒モデルに置き換えます | 範囲が狭く、大量の特化したタスク | 合成された教師データには、オンデマンドの教師モデルの料金が発生します |

:::predict サポートアシスタントには繰り返し使うシステムプロンプトとツール定義がありますが、最新の `Converse` メトリクスでは `inputTokens` が減少し、`cacheReadInputTokens` が増加しています。`inputTokens` の減少値は入力全体の量を示していますか？
いいえ。`Converse` では、入力全体の量を把握するために `inputTokens`、`cacheReadInputTokens`、`cacheWriteInputTokens` を合計してください。プロンプトの構成を変更する前に、これらの値をレイテンシーとコストと照らし合わせてください。再利用可能なプレフィックスをキャッシュ可能な状態に保つため、リクエスト固有のメッセージより前に安定した内容を配置してください。
:::

```oca-lab
{
  "id": "aip-l-4-1-prompt-cache-review",
  "type": "branch",
  "title": "プロンプトキャッシュの証拠を確認する",
  "prompt": "リクエストメトリクスとプロンプトの構成に基づき、測定結果に沿ったキャッシュ対応を選択してください。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "サポートリクエストでは同じシステム指示とツールが繰り返され、メトリクスにはキャッシュ読み取りが示されています。入力全体の量を見積もる前に、管理者は何を確認すべきですか？",
      "choices": [
        {
          "label": "inputTokens、cacheReadInputTokens、cacheWriteInputTokens を合計し、安定した内容が可変メッセージより前にあることを確認する。",
          "verdict": "best",
          "next": "second",
          "outcome": "見積もりにキャッシュ済み入力が含まれ、再利用可能なプレフィックスが保たれる",
          "explain": "Converse の inputTokens にはキャッシュ済みトークンが含まれず、前方の内容を変更すると後続のキャッシュ済み内容が無効になることがあります。"
        },
        {
          "label": "inputTokens をリクエスト全体の合計として扱い、ユーザーの内容をプロンプトの先頭に移動する。",
          "verdict": "avoid",
          "outcome": "見積もりからキャッシュ済みトークンが抜け、プレフィックスの再利用性が低下する",
          "explain": "このメトリクスにはキャッシュのトークン数が含まれません。また、安定した内容より前に可変の内容を置くと、キャッシュの再利用が減ることがあります。"
        }
      ]
    },
    "second": {
      "prompt": "計上方法を修正した後もキャッシュ読み取りは安定していますが、新しいデプロイでツールブロックが変更されました。次に何を確認すべきですか？",
      "choices": [
        {
          "label": "リクエスト数が変わらないため、以前のキャッシュヒット率が当てはまると判断する。",
          "verdict": "avoid",
          "outcome": "この判断ではプロンプトの構成変更が考慮されていない",
          "explain": "リクエスト数が同じでも、ツールの変更後に同じ内容をキャッシュ可能な状態に保てたとは限りません。"
        },
        {
          "label": "ツール変更後のシステムとメッセージのキャッシュ動作を確認し、新しいメトリクスと比較する。",
          "verdict": "best",
          "outcome": "影響を受けたキャッシュの順序を確認できる",
          "explain": "ツールを変更すると、その後に続くシステムとメッセージのキャッシュが無効になることがあります。そのため、新しい構成について新たな証拠が必要です。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **プロンプトキャッシングが有効な `Converse` で `inputTokens` を誤って読むこと。** `Converse` では、`inputTokens` はキャッシュされたトークンを除外します。入力量の合計を計算するには、常に `cacheReadInputTokens` と `cacheWriteInputTokens` を加算してください。一方、OpenAI の Responses API の `input_tokens` には、両方がすでに含まれています。
- **変動するコンテンツを静的なコンテンツより前に置くこと、または TTL の順序を逆にすること。** `tools` を変更すると、後続の `system` と `messages` のキャッシュが無効になります。また、1 時間の TTL のチェックポイントより前に 5 分の TTL のチェックポイントを置くと、順序のルールに違反します。
- **CRIS のみの Claude モデルに対して `bedrock-runtime` で `count_tokens` を呼び出すこと。** これらのモデルは、SigV4 または API キーを使って、`bedrock-mantle` の `/anthropic/v1/messages/count_tokens` への HTTP POST が必要です。
- **`toolConfig` を含む `Converse` のバッチジョブを送信すること。** `Converse` の呼び出しタイプを使うバッチジョブは、`toolConfig` を HTTP 400 で拒否します。ツール呼び出しを行うバッチのレコードは、代わりに `InvokeModel` を使って作成してください。
- **インテリジェントなプロンプトルーティングがライブのフィードバックから学習すると期待すること。** プロンプトルーターは、英語のプロンプトについて事前にトレーニングされた品質予測に依存しており、お客様のアプリケーション固有のメトリクスからルーティングの判断を調整することはありません。
:::

:::exam-lens 試験のポイント
- `bedrock-runtime` 上の `CountTokens` と、`bedrock-mantle` 上の `/anthropic/v1/messages/count_tokens` をいつ使うかを把握してください。また、`CountTokens` には推論料金がかからないことを覚えておいてください。
- 明示的なプロンプトキャッシングの仕組みを習得してください。`tools -> system -> messages` の評価順序、累積的な最小トークンのしきい値、最大 4 つのチェックポイント、TTL のルール（`5m`、`1h`、`30m`）、そしてバッチ推論でプロンプトキャッシングを使えない理由です。
- インテリジェントなプロンプトルーティングにおける `responseQualityDifference` とフォールバックモデルの仕組み、および英語のみ、同一ファミリーの 2 つのモデルという制約を理解してください。
- 呼び出しログ（`requestMetadata` でフィルタリングし、教師モデルが一致するもの）から既存のプロンプトと応答のペアを再利用できる場合と、最大 15k ペアまで新しい教師の出力を合成する場合を見分けてください。
:::

## まとめ

- `CountTokens` は、標準モデルでは `bedrock-runtime`、CRIS のみの Claude モデルでは `bedrock-mantle` を使い、推論の前に正確なモデル固有の入力トークンを料金なしで測定します。
- プロンプトキャッシングは、`tools`、`system`、`messages` にわたる繰り返しの接頭辞のコストを下げます。チェックポイントの最小値、TTL の順序、API 固有のトークン計算に注意してください。
- インテリジェントなプロンプトルーティングは、フォールバックモデルに対する予測応答品質の差を使って、同一ファミリーの 2 つのモデルの間で動的に選択します。
- バッチ推論は、大規模な S3 の JSONL データセットを非同期に処理し、モデル蒸留は、教師モデルの出力や呼び出しログから、より小さく安価な非公開の生徒モデルをファインチューニングします。
- 事前のカウント、キャッシング、`requestMetadata` を組み合わせることで、チームは Cost Explorer や CUR 2.0 とあわせて、呼び出しログで節約効果を検証できます。
