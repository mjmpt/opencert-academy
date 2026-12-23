---
id: dva3-l-1.1b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: ja
title: 'コードから AWS を呼び出す: SDK、CLI、再試行と回復力'
summary: SDK と CLI がリクエストに署名して送信する仕組み、指数バックオフとジッターによる再試行、そして AWS やサードパーティーのサービスへの回復力のある呼び出し方を説明します。
sources:
- url: https://docs.aws.amazon.com/sdkref/latest/guide/feature-retry-behavior.html
  title: Retry behavior (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - retry
  - backoff
- url: https://docs.aws.amazon.com/sdkref/latest/guide/standardized-credentials.html
  title: Credential providers (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - credential provider chain
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Programming.Errors.html
  title: Error handling with DynamoDB
  checked: 2026-12-13
  expect:
  - provisionedthroughputexceededexception
  - exponential backoff
- url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-files.html
  title: Configuration and credential file settings (AWS CLI)
  checked: 2026-12-13
  expect:
  - credentials
  - profile
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro documentation overview
  checked: 2026-12-13
  expect:
  - Spec-driven coding
  - generating code, tests
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Carry out a conversation with the Converse API
  checked: 2026-12-13
  expect:
  - Converse API
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/dva-03-in-scope-services.html
  title: DVA-C03 in-scope AWS services
  checked: 2026-12-13
  expect:
  - Amazon Bedrock AgentCore
  - Amazon Quick
  - Kiro
- url: https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_Converse.html
  title: Converse (Amazon Bedrock Runtime API Reference)
  checked: 2026-12-13
  expect:
  - modelId
  - stopReason
---

:::brief SDK の再試行が一時的な throttling を二重課金へ拡大した
あなたのチームのインポートジョブは、毎晩 40,000 件のレコードを Amazon DynamoDB にコピーしています。週に 2 回は途中で `ProvisionedThroughputExceededException` により停止し、あるときは、パートナーの価格 API が応答しなくなったため 1 時間止まったままになりました。このジョブは AWS へは SDK を使って呼び出し、パートナーへは通常の HTTP で呼び出しています。すでに障害が起きているサービスに過剰な負荷をかけずに、両方の呼び出しが短時間の障害を乗り越えられるようにする必要があります。
:::

## SDK クライアント、再試行、タイムアウト、backoff を安全に設定する

### すべての AWS サービスは HTTPS API である

すべての AWS サービスは HTTPS API を公開しています。リクエストは操作名（`PutItem`、`SendMessage`）を指定し、パラメーターを含み、Signature Version 4 を使って認証情報で**署名**されます。これにより、サービスはどのプリンシパルが送信したかを判断できます。通常、これを手作業で組み立てることはありません。

- **AWS SDK**（Python の boto3、JavaScript、Java、.NET、Go など）は、API を言語のオブジェクトで包み、リクエストに署名し、データをシリアライズし、再試行を行います。
- **AWS CLI v2** は、同じ API に基づくコマンドラインツールです。`aws <service> <operation> --parameter value` の形式で使います。
- AWS SAM や CloudFormation などの**インフラストラクチャツール**も、同じ API を代わりに呼び出します。

これらはすべて、**認証情報プロバイダーチェーン**と呼ばれる決まった順序で認証情報を探します。一般的なチェーンでは、まずコード内の明示的な設定を確認し、次に環境変数、共有の設定ファイルと認証情報ファイル、Web ID やSSO、最後にコンテナやインスタンスのロールの認証情報を確認します。順序は SDK によって少し異なります。そのため AWS の標準的なルールは、コードに鍵を含めてはいけないということです。Lambda 関数、ECS タスク、EC2 インスタンスなどのコンピューティングサービスでは、SDK がロールの認証情報を自動的に見つけます。

### 区別すべきエラー

| 分類 | 例 | 再試行するか |
|---|---|---|
| クライアントエラー（4xx）、リクエストが誤っている | `ValidationException`、`AccessDeniedException`、`ResourceNotFoundException` | しない。リクエストを修正する |
| スロットリング | `ThrottlingException`、`ProvisionedThroughputExceededException`、`TooManyRequestsException` | する。バックオフを使う |
| サーバーエラー（5xx）、一時的な障害 | `InternalServerError`、`ServiceUnavailable` | する。バックオフを使う |
| タイムアウトと接続リセット | 読み取りタイムアウト、DNS の失敗 | 呼び出しを繰り返しても安全な場合はする |

成功するはずのないリクエスト（権限の欠如など）を再試行すると、時間とクォータを無駄にします。

### 指数バックオフとジッター

多くのクライアントが同時に再試行すると、全員が同時にサービスへ戻ってきます。**指数バックオフ**は、失敗するたびに待ち時間を長くします（たとえば 100 ms、200 ms、400 ms、800 ms）。**ジッター**は、各待ち時間にランダム性を加えるため、クライアントが足並みをそろえて再試行しないようにします。DynamoDB のドキュメントは、スロットリングされたリクエストに指数バックオフを推奨しており、AWS SDK はこれをすでに自動で行っています。SDK の再試行動作には設定があります。**最大試行回数**、**再試行モード**（たとえば `standard` または `adaptive`）、タイムアウトです。一部の SDK にある `adaptive` モードは、スロットリングを検出すると、クライアントの送信速度も落とします。

コードを変更せずに、これらを設定できます。環境変数または共有の設定ファイルを使います。

```ini
# ~/.aws/config
[default]
region = eu-west-1
retry_mode = standard
max_attempts = 5
```

Python で 1 つのクライアントに設定する場合は、次のようにします。

```python
import boto3
from botocore.config import Config

cfg = Config(
    retries={"max_attempts": 6, "mode": "standard"},
    connect_timeout=3,
    read_timeout=10,
)
dynamodb = boto3.client("dynamodb", config=cfg)
```

**タイムアウト**は必ず設定してください。タイムアウトのない呼び出しは、非常に長い時間ハングすることがあります。その間、スレッド、接続、あるいは料金が発生する Lambda の呼び出しを占有してしまいます。

### サードパーティー呼び出しの回復力

SDK は AWS への呼び出しを自動で再試行します。その他の HTTP の依存先に対しては、同じ考え方を自分で追加します。

- **指数バックオフとジッターによる再試行**。一時的な障害に限り、再試行の上限は小さくします。
- 接続と読み取りの**タイムアウト**。
- **サーキットブレーカー**。連続した失敗が一定数に達すると、ブレーカーが「開き」、一定のクールダウン期間中は呼び出しが即座に失敗します。これにより、自分のスレッドと障害中のサービスの両方を守ります。クールダウン後は、試験的に 1 回だけ呼び出しを通し（「半開き」）、成功すれば再び閉じます。
- **冪等性**。再試行によって、2 回目の請求や 2 回目の注文が作成されてはいけません。受信側が重複を無視するために使う冪等性キーを送るか、条件付き書き込みを使ってください。
- **フォールバック**。依存先が停止しているときは、キャッシュされたデータやデフォルトのデータを返します。今は実行できない作業はキューに入れます。
- **デッドレターの処理**。再試行を使い切った失敗は、人やジョブが確認できる場所に送ります。

### ページネーションとバッチ処理

一覧取得やスキャンの操作はページを返します。応答には継続トークン（`NextToken`、`LastEvaluatedKey`、`NextContinuationToken`）が含まれることがあります。このトークンを無視するループは、最初のページしか処理せず、黙って終わってしまいます。SDK にはペジネーターが用意されています。`BatchWriteItem`（最大 25 件のアイテム）や SQS の `SendMessageBatch`（最大 10 件のメッセージ）などのバッチ操作は、往復の回数を減らしますが、**部分的に失敗する**ことがあります。応答には未処理のアイテムが示されるため、それらだけを再試行する必要があります。

### AI 支援によるコード開発

コードアシスタントは、仕様から関数の下書きを作成したり、補完を提案したり、コードを説明したり、リファクタリングを提案したりできます。出力は変更案として扱います。開発者はマージ前に動作、依存関係、権限、セキュリティ上の指摘を確認します。仕様に記載がなければ、生成されたテストが境界条件を見落とすことがあります。仕様と受け入れテストをバージョン管理し、レビュー担当者が意図した動作と生成された変更を比較できるようにします。

Kiro は仕様駆動開発をサポートします。要件、設計、実装タスクをレビュー可能な状態にし、生成コードをテストとセキュリティツールで確認します。Amazon Bedrock Runtime はモデル推論を提供し、Amazon Bedrock AgentCore はエージェントアプリケーションをサポートします。Amazon Quick は試験範囲に含まれるマネージド AI アプリケーションです。タスクとデータ制御に合うサービスを選びます。

### AWS マネージド AI サービスの統合

アプリケーションは Amazon Bedrock Runtime API を通じてマネージドモデルを呼び出せます。承認済みモデルにリクエストを送り、返された応答を処理します。モデルへのアクセスはアプリケーションの IAM ロールで管理し、モデルを慎重に選び、リクエストと応答のデータを検証します。モデルの応答は信頼できない入力です。認可や業務ルールを迂回させてはいけません。

例えば、サポートサービスは個人情報を除いたチケット概要をモデルに送り、分類案を人の担当者が確認できるよう保存できます。アプリケーションはスロットリングとサービスエラーに対応し、送信データを最小限にし、生成テキストを実行命令として扱わないようにします。Bedrock Converse API は、対応モデル間で一貫したメッセージインターフェースを提供します。

| 開発作業 | 適した用途 | 開発者が確認する点 |
| --- | --- | --- |
| コード補完 | 定型的なローカルコードの下書き | ロジック、依存関係、権限を確認 |
| コードレビュー支援 | 潜在的な不具合の指摘 | コードとテストで各指摘を確認 |
| マネージドモデルの推論 | 承認済み入力の分類や要約 | データ処理を確認し、出力を信頼しない |

よくある誤りは、テストなしで生成コードをマージすること、ポリシー承認なしに機密データを送ること、アプリケーションに広すぎる IAM 権限を与えること、生成された出力をそのまま実行することです。

```oca-lab
{
  "id": "dva3-l-1-1b-sdk-retry-triage",
  "type": "branch",
  "title": "SDK の再試行と二重課金インシデントを診断する",
  "prompt": "決済ワーカーで ThrottlingException が急増し、一時的な遅延後に二重課金が発生しました。次の手順を選んでください。",
  "trademark": "AWS 公式ドキュメントに基づくブラウザーシミュレーションです。Amazon Web Services および AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "start": "retry",
  "nodes": {
    "retry": {
      "prompt": "ワーカーは待機なしで即座に再試行を繰り返しています。再試行ストームを安全に解消するのはどれですか。",
      "choices": [
        {
          "label": "上限付き指数バックオフと jitter、および冪等トークンを使う",
          "next": "verify",
          "verdict": "best",
          "outcome": "再試行トラフィックが平滑化され二重課金が止まりました",
          "explain": "jitter 付き backoff が競合を抑え、冪等キーが重複の副作用を防ぎます。"
        },
        {
          "label": "待機時間ゼロのまま最大再試行回数を倍にする",
          "verdict": "avoid",
          "outcome": "throttling が悪化し重複書き込みが増えました",
          "explain": "即時再試行はすでに逼迫している下流エンドポイントをさらに圧迫します。"
        }
      ]
    },
    "verify": {
      "prompt": "サーバーが書き込みを確定した後にクライアントタイムアウトが起きました。状態確認の安全な方法はどれですか。",
      "choices": [
        {
          "label": "同じ冪等キーで再試行し、サーバー側で重複排除させる",
          "verdict": "best",
          "outcome": "二重課金せず既存の結果が返されました",
          "explain": "ネットワーク結果が不確実なときでも冪等性が安全な再試行を保証します。"
        },
        {
          "label": "再試行のたびに新しい注文 ID を生成する",
          "verdict": "avoid",
          "outcome": "再試行ごとに別の課金が作られました",
          "explain": "キーを変えるとサーバー側の重複排除が効きません。"
        }
      ]
    }
  }
}
```

## 再試行に jitter と冪等キーを組み合わせる

サポートのハンドラーは、承認済みモデル ID と、マスキング手順で既にサニタイズされたチケット概要を受け取ります。この呼び出しは同じリクエスト内で下書きを返します。`stopReason` を確認し、使用する前に人のレビュー担当者へテキストを回します。モデルの出力は信頼できないデータとして扱います。

```python
import boto3


def summarize_ticket(approved_model_id: str, sanitized_ticket: str) -> str:
    runtime = boto3.client("bedrock-runtime")
    response = runtime.converse(
        modelId=approved_model_id,
        messages=[{
            "role": "user",
            "content": [{"text": f"Summarize this support ticket in one sentence: {sanitized_ticket}"}],
        }],
        inferenceConfig={"maxTokens": 128},
    )

    stop_reason = response["stopReason"]
    if stop_reason != "end_turn":
        raise ValueError(f"Review incomplete model response: {stop_reason}")

    message = response["output"]["message"]
    draft = "".join(
        block["text"] for block in message["content"] if "text" in block
    ).strip()
    return draft
```


夜間のインポートを、3 つのステップで直します。

1. **スロットリングの再試行は SDK に任せる。** `max_attempts` を増やし、`standard` モードを使います。それでも DynamoDB がスロットリングする場合、本当の解決策は再試行の追加ではなく、容量の見直しです（DynamoDB のレッスンを参照）。
2. **バッチの部分的な失敗を処理する。** `BatchWriteItem` は `UnprocessedItems` を返すことがあります。リストが空になるまで、バックオフを使って繰り返します。

```python
import random
import time

def write_all(client, table, items):
    request = {table: [{"PutRequest": {"Item": i}} for i in items]}
    delay = 0.1
    while request:
        resp = client.batch_write_item(RequestItems=request)
        request = resp.get("UnprocessedItems") or {}
        if request:
            time.sleep(delay + random.uniform(0, delay))  # jitter
            delay = min(delay * 2, 5)                      # exponential, capped
```

3. **パートナーへの呼び出しを守る。** HTTP リクエストを、タイムアウト、上限付きの再試行、サーキットブレーカーで包みます。最小限のブレーカーには、失敗カウンターとタイムスタンプがあれば十分です。

```python
import time
import requests

class Breaker:
    def __init__(self, limit=5, cooldown=30):
        self.limit, self.cooldown = limit, cooldown
        self.failures, self.opened_at = 0, 0.0

    def call(self, url):
        if self.failures >= self.limit and time.time() - self.opened_at < self.cooldown:
            raise RuntimeError("circuit open: skipping call")
        try:
            r = requests.get(url, timeout=(3, 10))
            r.raise_for_status()
            self.failures = 0
            return r.json()
        except requests.RequestException:
            self.failures += 1
            self.opened_at = time.time()
            raise
```

ブレーカーが開いているときは、ジョブは待つ代わりにそのレコードを「後で再試行」キューに書き込みます。インポートは完了し、失敗した価格は翌朝に処理されます。

スクリプトで「アクセス拒否」を調査するときに、CLI がどの認証情報を使うかを確認するには、`aws sts get-caller-identity` を実行します。SDK のチェーンが解決したアカウントとプリンシパルの ARN が表示されます。ジョブが意図したロールで動いているかを確認する、最も速い方法です。

:::predict 一時的なスロットリング中に指数バックオフへ jitter を加えると役立つのはなぜですか。
jitter が再試行タイミングを分散させるため、全クライアントが同時に再集中して負荷を悪化させるのを防ぎます。
:::

:::warning 非冪等な書き込み操作で無制限の再試行を避ける
- **すべてを再試行すること。** `AccessDeniedException` や `ValidationException` は、何度試しても失敗します。再試行するのは、スロットリング、5xx、ネットワークエラーだけにしてください。
- **バックオフなしで再試行すること。** 間隔を置かない再試行ループは、すべてのクライアントが一斉にサービスを叩くため、短い速度低下を停止に変えてしまいます。
- **タイムアウトを設定しないこと。** ハングした依存先は、Lambda をそのタイムアウトまで止めてしまい、待ち時間分の料金を払うことになります。
- **`UnprocessedItems` やページネーショントークンを無視すること。** ジョブは成功と報告しますが、データが欠けています。
- **アクセスキーをコードやコンテナイメージに直接書くこと。** ロールと認証情報チェーンを使い、ローカルのキーは `~/.aws/credentials` のプロファイルに保管してください。
- **冪等でない呼び出しを盲目的に再試行すること。** 再試行された「カードに請求する」は、二重に請求することがあります。冪等性キーを使ってください。
:::

:::exam-lens throttling、タイムアウト、再試行ストームを診断する
- スロットリングには、ジッター付きの指数バックオフを選べるようにしてください。SDK は既定で再試行を行うことも知っておいてください。
- 再試行すべきエラー（スロットリング、5xx）と、修正すべきエラー（4xx の認可と検証のエラー）を区別してください。
- 障害中のサードパーティー依存先に対するパターンとしてサーキットブレーカーを、繰り返し失敗する作業にはデッドレターキューを認識してください。
- 認証情報プロバイダーチェーンを説明し、埋め込んだ鍵よりロールが優れている理由を説明できるようにしてください。
- コードでページネーションとバッチの部分的な失敗を正しく扱えるようにしてください。

重要なポイント:

- SDK と CLI は API 呼び出しに署名し、認証情報プロバイダーチェーンを通じて認証情報を見つけます。
- スロットリングと一時的なエラーは、指数バックオフとジッターで再試行します。認可や検証のエラーは再試行しません。
- すべてのクライアントに、タイムアウトと最大試行回数を設定してください。
- サードパーティーの呼び出しには、サーキットブレーカー、フォールバック、冪等性キーを使ってください。
- バッチ呼び出しでは、ページネーショントークンと `UnprocessedItems` をループして処理してください。
:::
