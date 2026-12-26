---
id: aip-l-2.4b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.4
lang: ja
title: Bedrock のエラー、クォータ、SDK の再試行動作、API キーの扱い
summary: Bedrock API のエラーコードの診断、TPM と RPM のクォータの計画、標準とアダプティブの SDK 再試行モードの設定、Bedrock API キーの管理について解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/troubleshooting-api-error-codes.html
  title: Troubleshooting Amazon Bedrock API Error Codes
  checked: 2026-12-06
  expect:
  - 429 ThrottlingException
  - idle connection timeout
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/quotas.html
  title: Quotas for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - requests per minute
  - tokens per minute
- url: https://docs.aws.amazon.com/sdkref/latest/guide/feature-retry-behavior.html
  title: Retry behavior
  checked: 2026-12-06
  expect:
  - exponential backoff with full jitter
  - client-side rate limiter
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/api-keys.html
  title: API keys
  checked: 2026-12-06
  expect:
  - Amazon Bedrock API keys
  - bearer token instead of AWS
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
NAT ゲートウェイの背後で Amazon ECS 上で動作する、企業のドキュメント要約ワーカーが、午前のトラフィックのピーク時に失敗し始めました。CloudWatch のログには、HTTP 429 の `ThrottlingException` の急増、時折発生する HTTP 503 の `ServiceUnavailable` エラー、そして、トラフィックの少ない時間帯の後に、原因不明の 70 秒の遅延と、それに続く接続リセットが記録されています。一方、別のサンドボックスアカウントにいる開発者は、テスト用のコンテナに長期の Bedrock API キーをハードコードしており、セキュリティレビューで問題になりました。あなたは、障害モードそれぞれを診断し、クォータの枯渇とサービスの容量の上限を切り分け、マルチテナントとシングルリソースのワークロードに合わせて AWS SDK の再試行動作を調整し、VPC の接続切断を修正し、長期 API キーを本番で安全なパターンに置き換える必要があります。
:::

## 押さえておくべきこと

### Bedrock API のエラーコードと接続リセット

HTTP ステータスコードと Bedrock のエラータイプを理解すると、無駄な再試行や見当違いのエスカレーションを防げます。

- **クライアントエラーと認可エラー（400、403、404）。** `ValidationError`（400。SDK では `ValidationException` としても表示されます）は、ペイロードが API の制約またはスキーマのルールに違反していることを意味します。`NotAuthorized`（400）と `AccessDeniedException`（403）は、IAM の権限不足、期限切れの一時的な認証情報、または制限的な SCP を示します。`InvalidClientTokenId`（403）は無効なアクセスキー ID を、`IncompleteSignature`（400）は署名の不一致を示します。`RequestExpired`（400）はクロックのずれを示します。`ResourceNotFound`（404）はモデル ID またはエンドポイント名の誤りを示し、`FTUFormNotFilled`（404）は Anthropic のユースケースの詳細フォームが提出されていないことを意味します。Marketplace を経由するモデルでは、契約の保留中に 403 エラーが返されることもあります（`MPAgreementBeingCreated`、`AWS Marketplace Agreement Pending after 15 minutes`、または `AWS Marketplace Agreement Failed within 15 minutes`）。これらのいずれも、タイトなループで盲目的に再試行すべきではありません。
- **アカウントのクォータによるスロットリング（429 `ThrottlingException`）。** ワークロードがアカウントの Bedrock クォータを超えた場合に返されます。対処としては、指数バックオフとランダムなジッターを組み合わせること、Service Quotas を確認すること、クォータの引き上げをリクエストすること、または予測可能な継続的トラフィックに対して Reserved 階層や Provisioned Throughput を採用することがあります。
- **一時的な容量とサーバーのエラー（500、503、529）。** `InternalFailure`（500）、`ServiceUnavailable`（503）、`overloaded_error`（529）は、アカウントのクォータではなく、一時的なサーバーの問題、高いサービス需要、または提供容量の不足を示します。指数バックオフとランダムなジッターによる再試行（`Retry-After` ヘッダーがあればそれに従う）、AWS リージョンの切り替え、クロスリージョン推論の有効化、あるいは Reserved 階層や Provisioned Throughput による容量の予約により、これらのエラーに対処します。
- **アイドルな TCP 接続の切断（350 秒のタイムアウト）。** NAT ゲートウェイ、インターフェース VPC エンドポイント、ネットワークロードバランサーは、アイドル状態の TCP 接続を、クライアントに通知することなく 350 秒後に黙って切断します。ECS タスク、EKS の Pod、または EC2 インスタンスが、アイドル期間の後にプールされた接続を再利用すると、OS の TCP タイムアウト（多くの場合 70 秒以上）を待って停止してから、リセットされます。この問題を修正するには、2 つの協調した変更が必要です。Boto3 の `Config` オブジェクトで `tcp_keepalive=True` を設定することと、Linux カーネルの `net.ipv4.tcp_keepalive_time` を、既定の 7200 秒（2 時間）から 350 秒を十分に下回る値（`45` 秒など）に下げることです。

### モデルとエンドポイントをまたぐクォータ

Bedrock は、ほとんどの基盤モデルの推論を、毎分のトークン数（TPM）と毎日のトークンのクォータで制御します。モデルによっては、より高い速度でトークンを消費します。エンベディングモデルは重要な例外です。これらは TPM ではなく毎分のリクエスト数（RPM）で制限されるため、エンベディングの容量計画とクォータの引き上げのリクエストは、RPM を対象にしなければなりません。

また、`bedrock-runtime` と `bedrock-mantle` は、モデルごとに別々のクォータ枠を適用します。つまり、同じ基になるモデルであっても、一方のエンドポイントへのトラフィックは、もう一方のエンドポイントのクォータを消費しません。さらに、実際のアカウントのクォータが、ドキュメントに記載されたデフォルト値と一致する保証はありません。AWS は、リージョンの要因、アカウントの経過年数、利用履歴、支払い履歴、不正利用、承認された引き上げのリクエストに基づいて、アカウントごとのクォータを調整します。トラフィックの規模を決める前に、対象のアカウントとリージョンの Service Quotas を必ず確認してください。

### AWS SDK の再試行モード、バックオフ、再試行クォータ

最新の AWS SDK の再試行動作は（組み込みの既定値になるまで `AWS_NEW_RETRIES_2026=true` で有効化されます）、3 つのモード（`standard`（既定）、`adaptive`、`legacy`）を提供します。設定は、優先度の高いものから低いものへの厳密な順序に従います。コード内の明示的なクライアントの `Config`、環境変数（`AWS_RETRY_MODE`、`AWS_MAX_ATTEMPTS`）、共有の `~/.aws/config` のキー（`retry_mode`、`max_attempts`）、SDK の既定値です。`max_attempts` の既定値は `3`（最初のリクエスト 1 回と再試行 2 回）です。`1` に設定すると再試行は無効になります。

SDK は、まずエラーコードで、次に HTTP ステータスコードでエラーを分類します。

- **再試行不可能なエラー**（`AccessDeniedException`、`ValidationException`、`ResourceNotFoundException`）は、再試行なしで即座に返されます。
- **一時的なエラー**（`RequestTimeout`、`InternalError`、I/O の失敗、または認識されない HTTP の 500/502/503/504）は、`50 ms` の基本遅延を使います。
- **スロットリングのエラー**（`ThrottlingException`、`TooManyRequestsException`、`ProvisionedThroughputExceededException`、`SlowDown`。スロットリングのコードを伴う HTTP 5XX 応答を含む）は、`1,000 ms` の基本遅延を使います。

`standard` と `adaptive` のどちらのモードも、指数バックオフとフルジッターを使って遅延を計算します。`delay = random(0, 1) * min(20,000 ms, base_delay * 2^retry)` です。フルジッターは、何百ものワーカーが同時に失敗したときに、再試行が同時に殺到する現象（thundering herd 問題）を防ぎます。1 回の再試行のバックオフの上限は 20 秒です。サービスが `x-amz-retry-after`（ミリ秒）のヘッダーを返す場合は 25 秒になります。このヘッダーはサーバー側でジッターが適用されるため、ジッターより優先されます。

持続的な障害の最中に再試行の連鎖的な殺到を防ぐため、`standard` と `adaptive` のモードでは、クライアントインスタンスごとに **再試行クォータ**（トークンバケット）を適用します。初期値は `500` トークンです。一時的なエラーの再試行ごとに `14` トークンを消費し、スロットリングの再試行ごとに `5` トークンを消費します。再試行が成功すると、その最後の再試行のコスト（`14` または `5`）が戻されます。初回の試行が成功すると `1` トークンが戻されます。バケットがゼロになると、SDK は再試行を停止し、成功によって予算が補充されるまで即座に失敗します。

**アダプティブモード**は、`standard` モードに、クライアント側のレートリミッターを重ねたものです。スロットリングの応答を追跡し、送信前の最初のリクエストであっても、遅延させたりブロックしたりします。`adaptive` モードは、クライアントが 1 つのリソースまたは 1 つの API に大量のトラフィックを送り、最初のリクエストのレイテンシーが変動しても許容できる場合にのみ使用してください。マルチテナントまたはマルチリソースのサービスでは、`adaptive` モードを避けてください。1 つのテナントやモデルでスロットリングが発生すると、同じ SDK クライアントインスタンスを共有するすべてのリクエストが遅くなるためです。新しいコードでは、`legacy` モードも避けてください。標準化された再試行クォータがなく、SDK の言語によって動作が一貫していないためです。

### 短期の Bedrock API キーと長期の Bedrock API キー

Amazon Bedrock API キーを使うと、呼び出し元は SigV4 の認証情報ではなく、ベアラートークン（`Authorization: Bearer <token>` または `AWS_BEARER_TOKEN_BEDROCK`）で認証できます。種類は 2 つあります。

- **短期 API キー**は、最長 12 時間で期限切れになります（または、生成したコンソールや IAM セッションが終了すると期限切れになります）。生成した IAM プリンシパルから権限を継承し、生成されたリージョンにスコープされます。長時間実行されるアプリケーションでは、公式の `aws-bedrock-token-generator` パッケージ（Python の `provide_token()`、JavaScript の `getTokenProvider()`、Java の `BedrockTokenGenerator`）を使います。これはトークンを自動的にキャッシュして更新します。本番環境では、短期キーが推奨されます。
- **長期 API キー**は、`bedrock.amazonaws.com` 向けの `iam:CreateServiceSpecificCredential` を通じて作成され、アタッチされたポリシーを持つ IAM ユーザーに紐付けられ、設定された有効期限まで有効です。長期キーは、探索目的に厳密に限って推奨されます。

ベアラートークンを使ったすべての API 呼び出しは、キー自体はログに記録せずに、AWS CloudTrail に記録されます。ガバナンスのポリシーでは、`bedrock:bearerTokenType` の条件キー（`SHORT_TERM` または `LONG_TERM`）と組み合わせて `bedrock:CallWithBearerToken` と `bedrock-mantle:CallWithBearerToken` を使い、API キーの利用を制限できます。また、`iam:ServiceSpecificCredentialAgeDays` で長期キーの有効期間に上限を設けられます。キーが漏えいした場合は、長期キーであればサービス固有の認証情報を無効化、リセット、または削除し、短期キーであればセッションを無効化して `CallWithBearerToken` を拒否します。

## 実際の仕組み

NAT ゲートウェイの背後にあるマルチテナントの ECS ワーカーでは、`standard` の再試行モードを維持します（テナントをまたぐ `adaptive` による遅延を避けるため）。レイテンシーが許せば `max_attempts` を控えめに増やします。`tcp_keepalive=True` を有効にし、OS の `net.ipv4.tcp_keepalive_time=45` と組み合わせます。ベアラー認証が必要な場合は、短期のベアラートークンを動的に取得します。

```python
import os
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError

os.environ["AWS_NEW_RETRIES_2026"] = "true"

MODEL_ID = "MODEL_ID"

retry_config = Config(
    retries={"mode": "standard", "max_attempts": 5},
    tcp_keepalive=True,
    connect_timeout=5,
    read_timeout=60,
)

client = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    config=retry_config,
)

try:
    response = client.converse(
        modelId=MODEL_ID,
        messages=[{"role": "user", "content": [{"text": "Summarize ticket 902."}]}],
    )
    print(response["output"]["message"]["content"][0]["text"])
except ClientError as err:
    code = err.response["Error"]["Code"]
    if code in ("ThrottlingException", "ServiceUnavailable"):
        print(f"Transient or quota limit after retries: {code}")
    else:
        raise
```

本番の IAM ロールが長期 API キーを受け入れないようにしつつ、必要に応じて短期のベアラートークンは許可するには、次の IAM ポリシーをアタッチします。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Deny",
      "Action": [
        "bedrock:CallWithBearerToken",
        "bedrock-mantle:CallWithBearerToken"
      ],
      "Resource": "*",
      "Condition": {
        "StringEquals": {
          "bedrock:bearerTokenType": "LONG_TERM"
        }
      }
    }
  ]
}
```

### AWS SDK の再試行モードの比較

| 機能 | 標準モード | アダプティブモード | レガシーモード |
|---|---|---|---|
| 既定の状態 | すべてのワークロードの既定 | オプトインのみ | 後方互換性のためだけ |
| 標準化された再試行クォータ | あり（500 トークンのバケット） | あり（500 トークンのバケット） | SDK によって異なる |
| 最初のリクエストを遅延させられるか | いいえ | はい（クライアント側のレートリミッター） | いいえ |
| エラータイプごとのバックオフ | あり（一時的は 50 ms、スロットリングは 1000 ms） | あり（一時的は 50 ms、スロットリングは 1000 ms） | SDK によって異なる |
| 最適なワークロード | 一般的な用途とマルチテナントのサービス | シングルリソースで、スロットリングが多いジョブ | 既存のレガシーコードのみ |

:::predict 証拠: 朝の集中時間帯に worker が HTTP 429 応答を記録し、長時間アイドル状態が続いた後にプール済み接続が停止します。最初に調査すべき原因を二つ挙げてください。
429 応答は quota throttling とみなし、該当エンドポイントのアカウントとモデル quota を確認します。アイドル接続は別に調査し、ネットワークの idle timeout より短い TCP keepalive 設定になっているか確認します。Backoff は throttling の負荷を抑え、keepalive は古くなったプール済み接続の再利用を防ぎます。
:::

:::warning よくある落とし穴
- **503 の `ServiceUnavailable` をアカウントのクォータの上限と見なすこと。** 429 の `ThrottlingException` は、アカウントのクォータを超えたことを示します。一方、503 と 529 の `overloaded_error` は、一時的なサービスの容量の制約を示します。これらには、クロスリージョン推論や予約された容量が効果的です。
- **Linux の sysctl を変更せずに `tcp_keepalive=True` を有効にすること。** Linux は `net.ipv4.tcp_keepalive_time` の既定値を 7200 秒にしているため、カーネルの間隔を 350 秒未満に下げない限り、NAT ゲートウェイと VPC エンドポイントは、アイドル状態の接続を 350 秒で黙って切断し続けます。
- **共有のマルチテナントクライアントで `adaptive` の再試行モードを使うこと。** アダプティブのレートリミッターは SDK のクライアントインスタンスごとに動作するため、1 つのテナントやモデルが引き起こしたスロットリングで、そのクライアントを使う他のすべてのテナントの最初のリクエストが遅くなります。
- **エンベディングのパイプラインを、TPM ではなく RPM でサイズ決めすること。** エンベディングモデルは、トークン数ではなく毎分のリクエスト数（RPM）で制限されます。
- **長期の Bedrock API キーを本番にデプロイすること。** 長期キーは、探索のためだけを意図した永続的な IAM ユーザーの認証情報を生成します。本番のワークロードでは、IAM ロールか、自動更新される短期トークンを使ってください。
:::

:::exam-lens 試験のポイント
- `ThrottlingException`（429、アカウントのクォータ）と、`ServiceUnavailable`（503、容量）、`overloaded_error`（529、容量）、`ValidationError`（400、再試行不可能な入力エラー）を区別する。
- NAT や VPC エンドポイントでの 350 秒のアイドル切断に対する、2 段階の修正を理解する。SDK の `tcp_keepalive=True` と、350 秒未満の OS の `net.ipv4.tcp_keepalive_time` の組み合わせです。
- 標準とアダプティブの再試行モード、設定の優先順位（クライアントのコード > 環境変数 > `~/.aws/config` > SDK の既定値）、フルジッターの計算式、500 トークンの再試行クォータを理解する。
- `bedrock-runtime` と `bedrock-mantle` がクォータを別々に追跡すること、およびエンベディングモデルは TPM ではなく RPM を使うことを理解する。
- 短期キー（最長 12 時間、セッションから権限を継承、リージョンにスコープ）と長期キーの違い、および IAM の制御（`bedrock:CallWithBearerToken`、`bedrock:bearerTokenType`、`iam:CreateServiceSpecificCredential`）を理解する。
:::

## まとめ

- 原因に合わせてエラー処理を行う。400、403、404 のクライアントエラーは即座に失敗させ、429、500、503、529 のエラーにはジッター付きのバックオフを適用し、持続的な容量にはクロスリージョン推論か Provisioned Throughput を使います。
- テキスト生成の容量は TPM のクォータに基づいて計画し、エンベディングの容量は RPM のクォータに基づいて計画します。また、`bedrock-runtime` と `bedrock-mantle` は独立したクォータを保持することを覚えておいてください。
- `standard` の再試行モードを既定として維持します。これにより、フルジッターと 500 トークンの再試行クォータがサービスを保護しつつ、無関係なリソースをまたいで最初のリクエストを遅らせることはありません。
- 頻繁なスロットリングを想定するシングルリソースでレイテンシーを許容できるバッチの呼び出し元にのみ、`adaptive` の再試行モードを使います。
- 長期 API キーより、IAM ロールか、自動更新される短期トークンを優先します。また、`bedrock:CallWithBearerToken` の条件でトークンのルールを強制します。
