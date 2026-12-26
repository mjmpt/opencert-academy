---
id: aip-l-4.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.2
lang: ja
title: 'アプリケーションのパフォーマンス: レイテンシーの最適化、ストリーミング、キャッシング、スループットのスケーリング'
summary: レイテンシー最適化推論、ConverseStream、プロンプトキャッシング、クロスリージョン推論、トークンを考慮したリトライ処理を使って、Amazon Bedrock の応答レイテンシーを下げ、スループットをスケールさせる方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/latency-optimized-inference.html
  title: Optimize model inference for latency
  checked: 2026-12-06
  expect:
  - Latency-optimized inference for foundation models
  - Standard latency rates
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Inference using Converse API
  checked: 2026-12-06
  expect:
  - ConverseStream response
  - ContentBlockDeltaEvent events
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html
  title: Prompt caching for faster model inference
  checked: 2026-12-06
  expect:
  - Time To Live
  - cache checkpoints
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/scaling-throughput-best-practices.html
  title: Scaling and throughput best practices
  checked: 2026-12-06
  expect:
  - bedrock-mantle endpoint
  - exponential backoff with random jitter
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
  title: Route model inference requests across AWS Regions with cross-Region inference
  checked: 2026-12-06
  expect:
  - Geographic Cross-Region Inference
  - Global Cross-Region Inference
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
Amazon Bedrock 上のリアルタイムのエージェント支援コパイロットでは、朝のピーク時に 2 つの本番環境のボトルネックが発生しています。第一に、バックエンドが同期的な応答を待つため、画面にテキストが現れるまでにエージェントが数秒待たされ、さらにターンごとに 3,000 トークンのポリシープロンプトが再処理されています。第二に、単一リージョンのトラフィックの急増により HTTP 429 と 503 のエラーが発生し、攻撃的すぎるリトライループと `bedrock-mantle` 上の過大な `max_tokens` の値によって、利用可能なスループット容量がさらに速く枯渇しています。レイテンシー最適化推論、`ConverseStream`、プロンプトキャッシング、クロスリージョン推論、トークンを意識した同時実行制御を使って、最初のトークンまでの時間を短縮し、スループットをきれいにスケールさせる必要があります。
:::

## 押さえておくべきこと

### レイテンシー最適化推論

Amazon Bedrock は、選択したモデルに対して、ファインチューニングや精度の犠牲なしに応答時間を短縮するための、レイテンシー最適化推論（プレビュー版）を提供しています。リクエストごとに `"performanceConfig": {"latency": "optimized"}` を渡すことでオプトインします（デフォルトは `"standard"`）。現在、レイテンシー最適化推論は、Amazon Nova Pro（`us-east-1`、`us-east-2`、`us-west-2`）、Anthropic Claude 3.5 Haiku（`us-east-2`、`us-west-2`）、Meta Llama 3.1 70B Instruct（`us-east-2`、`us-west-2`）、Meta Llama 3.1 405B Instruct（`us-east-2`）について、クロスリージョン推論プロファイルを通じてサポートされています。

可用性を守るための自動フォールバックのルールが 2 つあります。アカウントがあるモデルのレイテンシー最適化の利用クォータに達すると、Bedrock は標準のレイテンシーでリクエストを処理しようとし、標準のレイテンシーの料金で課金します。また、Meta Llama 3.1 405B では、入力と出力の合計が 11K トークンを超えるリクエストは、自動的に標準モードにフォールバックします。提供されたレイテンシーの設定は、API のレスポンス、AWS CloudTrail のログ、および `"model-id+latency-optimized"` の CloudWatch で確認できます。

### ConverseStream によるストリーミング応答

長い回答で完全な生成を待つと、ユーザーが感じる応答性が低下します。`ConverseStream` を呼び出す（`bedrock:InvokeModelWithResponseStream` の権限が必要）と、`stream` フィールドを通じて出力が段階的にストリーミングされ、最初に表示されるトークンまでの時間が短くなります。イベントは決まった順序で届きます。

1. `messageStart` が、アシスタントの `role` とともに 1 回届きます。
2. `contentBlockIndex` で識別される各コンテンツブロックについて、`contentBlockStart`（ツール利用の場合）、増分の `text` を運ぶ 1 つ以上の `contentBlockDelta` イベント、`reasoningContent`（ターンをまたいで変更せずに保持する必要がある `signature` を伴う）、または部分的な `toolUse` の JSON が届き、その後に `contentBlockStop` が届きます。
3. `messageStop` が、`stopReason` とともに 1 回届きます。
4. 最後に `metadata` が 1 回届きます。これには `metrics`（`latencyMs`）と最終的な `usage`（`inputTokens`、`outputTokens`、`totalTokens`、およびプロンプトキャッシングが有効な場合は `cacheReadInputTokens` と `cacheWriteInputTokens`）が含まれます。

### レイテンシーを下げるためのプロンプトキャッシング

プロンプトキャッシングは、入力トークンのコストを下げるだけでなく、長く繰り返されるコンテキスト（システム指示、ツールカタログ、参照ドキュメントなど）について、冗長な接頭辞の計算を省くため、モデルがより速く生成を開始できるようにします。レイテンシーの改善を最大化するには、わずかなキャッシュミスを避けてください。

- **サーバーのアフィニティとクロスリージョン推論。** キャッシュのエントリは、書き込みリクエストを処理したサーバー上に保存されます。需要が高いときにプロンプトキャッシングとクロスリージョン推論を組み合わせると、別のリージョンやサーバーへのルーティングによってキャッシュの読み取りではなく書き込みが発生し、レイテンシーの改善が減ります。
- **同時実行時の競合。** 最初のリクエストが応答の生成を開始する前に送られた同一のリクエストは、それぞれ、キャッシュエントリを読み取るのではなく、新しいキャッシュエントリを書き込みます。
- **TTL の調整。** キャッシュヒットのたびに Time To Live（TTL）がリセットされます（Claude と Nova のデフォルトは 5 分、サポートされている Claude モデルでは任意の `"1h"`、GPT-5.6 以降と Amazon Ergo-1.0 では 30 分）。`"1h"` を選ぶと、5 分以上間隔が空くレイテンシーに敏感なフォローアップのために、ウォームな接頭辞を維持できます。また、安定した `tools` と `system` のブロックを `messages` より前に置くと、接頭辞が無効になることを防げます。

### Bedrock のエンドポイント全体でのスループットのスケーリングとエラー処理

スループットの管理は、Amazon Bedrock の 2 つの推論エンドポイントの間で根本的に異なります。

- **`bedrock-runtime`。** モデルごと、リージョンごとの入力と出力のトークンの合計クォータを使用します（モデル固有の出力トークンの消費率を伴う）。一部のモデルでは RPM のクォータも使用されます。バッチ推論、Provisioned Throughput、カスタムの推論プロファイルをサポートするのは `bedrock-runtime` だけです。
- **`bedrock-mantle`。** RPM のクォータは適用されません。公開された上限があるモデルについては、入力 TPM と出力 TPM のクォータが別々に使われます。重要な点として、`bedrock-mantle` は受け付け時に、実際の入力トークンに加えて、リクエストされた `max_tokens` の値全体を入力の容量に対してカウントし、未使用のトークンは完了後にのみ補充されます。`max_tokens` を人為的に高く設定したままにすると、同時実行数が不必要にスロットリングされます。

クォータは保証された容量ではなく、上限として扱ってください。エラーが発生した場合は、HTTP ステータスコードと API のエラータイプを慎重に区別してください。

- **HTTP 429。** API のエラータイプ（`ThrottlingException`、レート制限のエラー、または `ModelNotReadyException`）を確認します。`bedrock-mantle` では、入力と出力の TPM が別々に設定されているかと、`max_tokens` を確認します。`bedrock-runtime` では、トークンの合計クォータと RPM を確認します。
- **HTTP 503。** 一時的な高い需要または容量の制約を示します（アカウントのクォータ超過ではありません）。指数バックオフとジッターを使ってリトライしてください。問題が続く場合は、トラフィックの増加を止め、同時実行数を減らし、クロスリージョン推論を検討してください。
- **HTTP 529（`overloaded_error`）。** 一時的な提供容量の制約です。`Retry-After` ヘッダーがあればそれを尊重し、ワーカーのリトライが同期しないようにランダムなジッターを加えてください。

リトライは上限付きで設定してください（例えば、Boto3 では `Config(retries={"total_max_attempts": 6, "mode": "standard"})`、OpenAI と Anthropic の SDK では `max_retries=5` を使い、合計 6 回の試行を行います）。重複したリトライを避けるため、読み取りタイムアウトはモデルの最大推論時間より長く設定してください。トラフィックは、トークンを意識したクライアントのレート制限と上限付きのキューを使い、一度に 1 段階ずつ増やしてください（RPM だけに頼ってはいけません）。非同期または緊急でないトラフィックは、バッチ推論または `flex` サービス階層にオフロードしてください。

### スループットと耐障害性のためのクロスリージョン推論

クロスリージョン推論は、AWS の暗号化されたネットワーク（決してパブリックインターネットではありません）を通じて、複数のリージョンにまたがってリクエストをルーティングします。手動でのリージョンの有効化を必要とせず、ルーティングの追加料金も発生させずに（課金は呼び出し元のリージョンのレートを使います）、単一リージョンを超えて実効的な容量を拡大します。コンプライアンスとコストに基づいて、2 種類のプロファイルタイプから選択します。

- **地理的クロスリージョン推論。** 定義された境界内（米国、EU、APAC など）で処理を行い、標準の料金です。プロファイル内のすべての宛先リージョンを SCP で許可する必要があります。
- **グローバルクロスリージョン推論。** 世界中のサポートされている商用リージョン全体にルーティングし、最大の容量と約 10% のコスト削減を提供します。SCP で `"aws:RequestedRegion": "unspecified"` を許可する必要があります。

CloudTrail は、送信元のリージョンにおけるすべてのクロスリージョンのリクエストを記録します。推論が実行されたリージョンは `additionalEventData.inferenceRegion` で識別されます。推論プロファイルは Provisioned Throughput をサポートしていないことも覚えておいてください。

## 実際の仕組み

次の Python の例は、上限付きの 6 回の試行リトライ予算と明示的な読み取りタイムアウトを持つ `bedrock-runtime` クライアントを構成し、クロスリージョン推論プロファイルの `MODEL_ID` を対象にし、`performanceConfig={"latency": "optimized"}` を有効にし、`converse_stream` を介して `contentBlockDelta` のテキストイベントをストリーミングしながら、最終的な `latencyMs` を取得します。

```python
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"

client_config = Config(
    read_timeout=120,
    retries={"total_max_attempts": 6, "mode": "standard"},
)
bedrock_runtime = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    config=client_config,
)

system_prompts = [
    {"text": "You are a concise customer support copilot."},
]
messages = [
    {
        "role": "user",
        "content": [{"text": "List three steps to reset multi-factor authentication."}],
    }
]

try:
    response = bedrock_runtime.converse_stream(
        modelId=MODEL_ID,
        system=system_prompts,
        messages=messages,
        inferenceConfig={"maxTokens": 300, "temperature": 0.2},
        performanceConfig={"latency": "optimized"},
    )
    for event in response["stream"]:
        if "contentBlockDelta" in event:
            text_chunk = event["contentBlockDelta"]["delta"].get("text", "")
            print(text_chunk, end="", flush=True)
        elif "metadata" in event:
            latency_ms = event["metadata"]["metrics"]["latencyMs"]
            print(f"\nLatency ms: {latency_ms}")
except ClientError as err:
    print("Stream error:", err.response["Error"]["Message"])
```

過大な上限ではなく `maxTokens` を `300` に設定すると、トークンの予約を小さく保てます。また、`converse_stream` は、完全な生成を待つのではなく、最初のデルタをすぐに表示します。

### 適切なパフォーマンス最適化の手法の選択

| 手法 | 主に改善される指標 | 適用範囲または要件 | 主なトレードオフ |
|---|---|---|---|
| `performanceConfig`（`optimized`） | エンドツーエンドの応答レイテンシー | プレビュー版。対象の CRIS モデルとリージョンのみ | クォータ超過時、または 11K トークン超過（Llama 405B）の場合は Standard にフォールバックする |
| `ConverseStream` | 最初のトークンまでの時間 | `InvokeModelWithResponseStream` が必要 | クライアントがデルタを組み立て、最後に `metadata` を扱う必要がある |
| プロンプトキャッシング | 接頭辞の処理レイテンシーと入力コスト | 動的な入力の前にある静的な接頭辞 | 需要が高い CRIS のルーティングや並列のバーストでは、キャッシュを逃すことがある |
| 地理的 CRIS | 境界内でのマルチリージョンのスループット | 米国、EU、APAC のプロファイル。SCP で宛先を許可する | 標準のリージョン料金。Provisioned Throughput は不可 |
| グローバル CRIS | グローバルな容量と約 10% の節約 | 商用リージョン。SCP で `unspecified` を許可する | 世界中のどの商用リージョンでもデータが処理される |

:::predict リクエストキューは requests-per-minute の上限を下回っていますが、大きなプロンプトと高い `max_tokens` 設定によって `bedrock-mantle` で受け入れ失敗が発生しています。チームはまずどの制限を調べるべきですか？
入力トークンと `max_tokens` の合計予約を含む、トークン受け入れと同時実行数を調べてください。現実的な出力上限を設定し、トークン量を追跡します。一時的な容量応答には、RPM だけの上限を上げるのではなく、上限付きのバックオフとジッターを使ってください。
:::

```oca-lab
{
  "id": "aip-l-4-2-token-capacity-review",
  "type": "branch",
  "title": "推論容量のシグナルを確認する",
  "prompt": "文書化されたトークン予約とリクエストの証拠を使って、容量への対応を選択してください。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "bedrock-mantle のキューは RPM 上限未満ですが、長いプロンプトと大きすぎる max_tokens 値が受け入れ失敗と同時に発生しています。オペレーターは何を確認すべきですか？",
      "choices": [
        {
          "label": "最大出力の予約を変えずに RPM 上限を引き上げる。",
          "verdict": "avoid",
          "outcome": "この変更では観測された制約に対処できない",
          "explain": "記録された失敗は、リクエスト率が上限未満でもトークン予約が圧迫されている状況と一致します。"
        },
        {
          "label": "トークン量と、予約される入力トークン数に max_tokens を加えた値を測定し、現実的な出力上限を設定する。",
          "verdict": "best",
          "next": "second",
          "outcome": "調査内容が受け入れ時のシグナルに合っている",
          "explain": "RPM だけではトークン受け入れを把握できません。また、過大な出力上限は生成前に容量を予約します。"
        }
      ]
    },
    "second": {
      "prompt": "出力上限は現実的な値になりましたが、短いバーストで一時的な 503 応答がまだ発生します。次に行う管理された対応は何ですか？",
      "choices": [
        {
          "label": "リクエストが成功するまで、失敗のたびにすぐ再試行する。",
          "verdict": "avoid",
          "outcome": "この再試行方法は容量への負荷を増大させる可能性がある",
          "explain": "失敗直後に繰り返し再試行すると、呼び出しが同期して一時的なサービス制約の最中に負荷を追加することがあります。"
        },
        {
          "label": "バックオフとジッターを使って再試行回数を制限し、Retry-After がある場合は従い、トークンを考慮したキュー深度を監視する。",
          "verdict": "best",
          "outcome": "再試行の間隔が制御され、容量の証拠も確認できる",
          "explain": "ジッターを伴う上限付き再試行は同期したバーストを避け、トークンを考慮したキュー監視は関連するワークロードを追跡します。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **`bedrock-mantle` で `max_tokens` をモデルの最大値に設定すること。** 受け付けチェックは `input tokens + max_tokens` を予約するため、膨らんだ上限は、未使用のトークンが補充される前に、同時実行の容量を枯渇させます。
- **RPM だけのレート制限を使うこと。** 1 分あたりのリクエスト数が同じでも、ワークロードによってトークン量は大きく異なることがあります。常に、トークンを意識した同時実行数とキューの上限を適用してください。
- **バックオフやジッターなしで 503 や 529 のエラーを積極的にリトライすること。** 同期したリトライの嵐は、容量の制約を増幅させます。`Retry-After` ヘッダーを尊重し、ランダムなジッターを加え、合計の試行回数を制限してください。
- **厳格なリージョン固定の SCP の下でグローバル CRIS が機能すると想定すること。** グローバルなクロスリージョン推論では、SCP で `"aws:RequestedRegion": "unspecified"` を許可する必要があります。一方、地理的 CRIS では、プロファイル内の各宛先リージョンを許可する必要があります。
- **推論プロファイルに Provisioned Throughput があると期待すること。** クロスリージョンの推論プロファイルと Provisioned Throughput は別々の仕組みであり、推論プロファイルは Provisioned Throughput をサポートしていません。
:::

:::exam-lens 試験のポイント
- `performanceConfig: {"latency": "optimized"}` がクォータ超過時にどのように振る舞うか（Standard にフォールバックし、Standard の料金で課金される）と、Meta Llama 3.1 405B の 11K トークンの上限を把握してください。
- `ConverseStream` のイベントの順序（`messageStart`、`contentBlockStart`、`contentBlockDelta`、`contentBlockStop`、`messageStop`、`metadata`）と、`latencyMs` やキャッシュのトークンメトリクスが現れる場所を理解してください。
- `bedrock-runtime` のクォータ（トークンの合計と任意の RPM）と、`bedrock-mantle` のクォータ（入力と出力の TPM が別々、`max_tokens` の受け付け時の予約、RPM なし）を比較してください。
- 地理的 CRIS（データの居住地、標準のコスト）とグローバル CRIS（世界中へのルーティング、約 10% の節約、`unspecified` の SCP ルール、CloudTrail の `additionalEventData.inferenceRegion`）を比較してください。
:::

## まとめ

- レイテンシー最適化推論は、対応する CRIS モデルについて `performanceConfig` を通じて応答時間を短縮します。クォータやトークンのしきい値を超えると Standard モードにフォールバックします。
- `ConverseStream` は、`contentBlockDelta` のイベントを即座にストリーミングし、最後の `metadata` イベントで `usage` と `latencyMs` を報告することで、体感レイテンシーを下げます。
- プロンプトキャッシングは、静的な `tools` と `system` のブロックを動的なメッセージの前に置き、サーバーのアフィニティを維持したときに、繰り返される長い接頭辞を高速化します。
- 耐障害性のあるスループットのスケーリングは、トークンを意識したレート制限、厳密な `max_tokens` の上限、429/503/529 応答に対するジッター付きの指数バックオフ、そして段階的なトラフィックの増加を組み合わせます。
- 地理的およびグローバルのクロスリージョン推論プロファイルは、AWS のプライベートネットワーク上で容量を拡大し、データの居住地のコンプライアンスとコスト削減のバランスを取ります。
