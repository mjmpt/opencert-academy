---
id: aip-l-1.2b
exam: aip-c01
lang: ja
title: "柔軟なモデルの切り替え、クロスリージョン推論、回復力のあるワークフロー"
summary: "AWS AppConfig と推論プロファイルでモデル選択を分離し、クロスリージョン推論で複数のリージョンに拡張し、Step Functions で堅牢なエラー処理を構築します。"
---

## シナリオ

ある世界的なカスタマーサポートプラットフォームでは、先月 2 件のインシデントが発生しました。第一に、推論トラフィックの急増が `us-east-1` のリージョンの容量上限に達し、ハードコードされたモデル ID により、CI/CD のコードを完全にデプロイすることなく運用チームがトラフィックを移せませんでした。第二に、モデルのエンドポイントがタイムアウトした際、オーケストレーションのワークフローはジッターを伴う再試行や、より軽量なフォールバックの経路への切り替えを行わず、すぐにクラッシュしました。コードを再デプロイせずにチームがモデルを動的に切り替えられるよう、コンプライアンスのルールの範囲内でリージョン間に推論を分散し、AWS Step Functions で障害を適切に処理できるよう、モデルへのアクセスを再設計する必要があります。

## 押さえておくべきこと

### AWS AppConfig によるモデル構成の分離

推論モデルの識別子や推論の設定をアプリケーションコードに直接記述すると、インシデント対応が遅くなります。AWS AppConfig を使うと、コードを再デプロイせずに、本番環境でアプリケーションの動作を更新できます。対象には、機能フラグ、自由形式の構成、AI モデル呼び出しの構成（モデル識別子、推論パラメータ、メッセージ、カスタムパラメータを、強く型付けされたデータとして保存）、AI プロンプト構成（独立してバージョン管理されるアーティファクトとして管理）が含まれます。

AWS AppConfig は、柔軟性と組み込みの安全制御を両立させています。

- **バリデーターとデプロイ戦略。** 構文と意味のバリデーターが、ロールアウト前にペイロードを検証し、デプロイ戦略によって変更を段階的に公開します。
- **自動ロールバック。** AppConfig は Amazon CloudWatch、Datadog、New Relic などのオブザーバビリティツールと統合されており、アラームが発生した場合に構成を自動的にロールバックします。
- **高速な取得。** EC2、Lambda、ECS、EKS で実行されるアプリケーションは、AWS AppConfig Agent が公開するローカルエンドポイントからキャッシュされた構成を取得するか、`StartConfigurationSession` と `GetLatestConfiguration` を直接使って取得します。
- **実験。** チームは、機能フラグのトリートメントを使って A/B テストと段階的なロールアウトを実行し、割り当てデータを Amazon Redshift、Snowflake、Databricks にエクスポートできます。

### 推論プロファイルによるルーティングとコスト追跡

単一リージョンの基盤モデル ARN を直接呼び出す代わりに、AppConfig の構成で Amazon Bedrock の推論プロファイルを参照できます。推論プロファイルは、モデルと、リクエストをルーティングできる 1 つ以上の AWS リージョンを定義します。Amazon Bedrock は 2 種類をサポートしています。

- **クロスリージョン（システム定義）の推論プロファイル。** AWS が事前に定義したもので、モデルのリクエストを複数のリージョンに分散させます。
- **アプリケーション推論プロファイル。** 利用者が作成し、CloudWatch で使用量のメトリクスを追跡し、タグを介してオンデマンドのコストを配分します。アプリケーション推論プロファイルは、1 つのリージョンの基盤モデルか、複数のリージョンにまたがるシステム定義のクロスリージョン推論プロファイルのどちらかを指すことができます。

推論プロファイルは、`InvokeModel`、`InvokeModelWithResponseStream`、`Converse`、`ConverseStream`、バッチジョブ（`CreateModelInvocationJob`）、エージェント（`CreateAgent` の `foundationModel`）、ナレッジベース、モデル評価、Prompt management、Bedrock Flows に渡せます。料金は常に、API を呼び出すリージョンに基づいて計算され、追加のルーティング料金はかかりません。推論プロファイルは現在 Provisioned Throughput をサポートしていないことにも注意してください。

### Geographic と Global のクロスリージョン推論の違い

システム定義のクロスリージョン推論プロファイルを選ぶときは、コンプライアンスとコストの優先順位に基づいて、Geographic と Global のルーティングのどちらかを選択します。

| 機能 | Geographic クロスリージョン推論 | Global クロスリージョン推論 |
|---|---|---|
| データの所在 | 地理的な境界内（米国、EU、APAC など） | 世界中のサポートされているすべての AWS 商用リージョン |
| ルーティングの範囲 | 地理的プロファイルで定義された AWS リージョン | サポートされているすべての AWS 商用リージョン |
| コスト | 呼び出し元リージョンの標準料金 | 約 10% の節約 |
| SCP の構成 | すべての宛先リージョンを許可するか、`bedrock:InferenceProfileArn` の例外を追加 | `"aws:RequestedRegion": "unspecified"` を許可 |
| 最適な用途 | データの所在とコンプライアンスのワークロード | 地理的な制限のないコスト最適化 |

どちらのオプションでも、トラフィックは AWS のネットワーク上に留まり、転送中に暗号化され、アカウント内で宛先リージョンを手動で有効にする必要はありません。CloudTrail は、ソースリージョンでのすべてのリクエストを記録し、推論が実際に実行されたリージョンを `additionalEventData.inferenceRegion` に示します。不正利用の検出のためにストレージが使われるモデルでは、プロンプトと出力は宛先リージョンに保存されます。

Geographic のクロスリージョン推論では、IAM と AWS Organizations のサービスコントロールポリシー（SCP）に特に注意してください。IAM ポリシーは、地理のプレフィックスが付いた推論プロファイル ARN（`us.` など）に対する `bedrock:InvokeModel` と、ソースリージョンおよびすべての候補の宛先リージョンにおける基盤モデルの ARN の両方に許可を与える必要があります。必要に応じて `bedrock:InferenceProfileArn` の条件キーで制限することもできます。`bedrock:InferenceProfileArn` は基盤モデルの評価では値が設定されるため（推論プロファイルの評価自体では設定されませんが）、リージョンを拒否する SCP は、他のすべての AWS サービスに宛先リージョンを開放することなく、`bedrock:InferenceProfileArn` を介してクロスリージョンのルーティングを例外にできます。

### Step Functions の Retry と Catch による回復力のあるオーケストレーション

クロスリージョン推論を使う場合でも、AWS は可用性の目標を達成するために、有限回数の再試行と、アプリケーション内での複数リージョンまたは複数モデルのフォールバックを追加することを推奨しています。AWS Step Functions では、`Task`、`Parallel`、`Map` の状態が `Retry` と `Catch` の配列をサポートし、回復力のあるエラー処理とワークフローのサーキットブレーカーを実装できます。

- **ジッターを伴う有限回の再試行。** 各リトライヤーは、`ErrorEquals`、`IntervalSeconds`、`MaxAttempts`、`BackoffRate`、任意の `MaxDelaySeconds`（指数的な増加を上限で抑える）、`JitterStrategy`（`FULL` または `NONE`）を指定します。`JitterStrategy` を `FULL` に設定すると、待機時間が 0 から計算された間隔の間でランダム化され、同期した再試行の嵐を防げます。
- **Catch によるフォールバック。** 再試行が尽きた後、または一致するリトライヤーがない場合、Step Functions は `Catch` のエントリを順に調べ、`Next` のフォールバック状態に遷移します（たとえば、バックアップモデルを呼び出す、またはキャッシュされた案内メッセージを返す）。`ResultPath` を使うと、入力を `$` で上書きするのではなく、元の状態の入力をエラーの `Cause` オブジェクトとともに保持できます。
- **エラーの一致ルール。** `States.TaskFailed`（`States.Timeout` を除くすべてのタスクエラー）、`States.Timeout`、`Lambda.ServiceException`、`Lambda.SdkClientException`、`Lambda.TooManyRequestsException`、`Sandbox.Timedout` に一致させます。`States.ALL` は単独で最後のエントリとして予約し、`States.ALL` は `States.Runtime` や `States.DataLimitExceeded` を捕捉しないことを覚えておいてください（ただし、`States.DataLimitExceeded` は明示的に指定できます）。

## 実際の仕組み

サポートプラットフォームは、アクティブなモデル識別子（たとえば、Geographic の米国推論プロファイル ID）と推論パラメータを、AWS AppConfig の AI モデル呼び出し構成に保存します。Lambda ワーカーは、AWS AppConfig Agent のローカルエンドポイントから構成を読み取り、Step Functions のステートマシン内で Bedrock を呼び出します。

スロットリングやタイムアウトに備えて、Step Functions の `Task` 状態では、フルジッターを伴う有限の指数バックオフと、セカンダリのフォールバック状態へ丁寧に縮退する `Catch` の遷移を定義します。

```json
{
  "Comment": "Resilient model invocation with Retry and Catch fallback",
  "StartAt": "InvokePrimaryModel",
  "States": {
    "InvokePrimaryModel": {
      "Type": "Task",
      "Resource": "arn:aws:lambda:us-east-1:111122223333:function:InvokeBedrock",
      "TimeoutSeconds": 10,
      "Retry": [
        {
          "ErrorEquals": [
            "Lambda.TooManyRequestsException",
            "Lambda.ServiceException",
            "States.Timeout"
          ],
          "IntervalSeconds": 2,
          "MaxAttempts": 3,
          "BackoffRate": 2.0,
          "MaxDelaySeconds": 8,
          "JitterStrategy": "FULL"
        }
      ],
      "Catch": [
        {
          "ErrorEquals": [
            "States.TaskFailed",
            "States.Timeout"
          ],
          "ResultPath": "$.errorInfo",
          "Next": "FallbackModelOrStaticReply"
        }
      ],
      "End": true
    },
    "FallbackModelOrStaticReply": {
      "Type": "Pass",
      "Result": "Our assistant is experiencing high demand. Please retry shortly.",
      "End": true
    }
  }
}
```

`InvokeBedrock` が一時的なスロットリングに遭遇した場合、Step Functions は、最大 8 秒で上限を設けた `FULL` ジッターで最大 3 回再試行します。失敗が続くか、10 秒の `TimeoutSeconds` の制限を超えた場合、`Catch` ブロックは入力を `$.errorInfo` の下に保持し、`FallbackModelOrStaticReply` へきれいにルーティングします。一方、AppConfig のバリデーターと CloudWatch のアラームが、不正なデプロイからモデルの切り替えを守ります。

## よくある落とし穴

- **Geographic プロファイルのために、IAM や SCP でソースリージョンのみを許可すること。** IAM ポリシーと SCP が宛先リージョンを許可するか、`bedrock:InferenceProfileArn` の例外を含まない限り、クロスリージョン推論は失敗します。
- **推論プロファイルに Provisioned Throughput を付けようとすること。** 推論プロファイルは Provisioned Throughput をサポートしていません。
- **Step Functions の再試行で `JitterStrategy: "FULL"` を省略すること。** ジッターのない指数的な再試行は、並行する実行間で同期してしまい、スロットリングを悪化させます。
- **`States.ALL` がすべてのエラーを捕捉すると想定すること。** `States.ALL` は `States.Runtime` や `States.DataLimitExceeded` を捕捉できず、`States.TaskFailed` は `States.Timeout` を除外します。
- **厳格なデータの所在ルールの下で Global クロスリージョン推論を使うこと。** Global プロファイルは、世界中のサポートされている商用リージョンにルーティングします。処理を米国、EU、APAC の境界内にとどめる必要がある場合は、Geographic プロファイルを選んでください。

## 試験のポイント

- AWS AppConfig の AI モデル呼び出しとプロンプト構成を、いつ使うべきかを知る（コードを再デプロイせずにモデルやプロンプトを動的に更新、バリデーター、アラームに基づく自動ロールバック、ローカルの Agent と `StartConfigurationSession` / `GetLatestConfiguration` の比較）。
- Geographic のクロスリージョン推論（データの所在の境界、標準料金、宛先リージョンまたは `bedrock:InferenceProfileArn` による SCP のルール）と、Global のクロスリージョン推論（世界中の商用リージョン、約 10% の節約、`"aws:RequestedRegion": "unspecified"` の SCP）を対比させる。
- CloudTrail は、クロスリージョンのリクエストをソースリージョンに記録し、`additionalEventData.inferenceRegion` で処理が行われたリージョンを特定すること、そしてアプリケーション推論プロファイルは、タグベースのコスト配分のために、単一リージョンまたはシステム定義のクロスリージョンプロファイルをラップすることを知っておく。
- Step Functions の `Retry`（`BackoffRate`、`MaxDelaySeconds`、`JitterStrategy`）と `Catch`（`ResultPath`、`States.TaskFailed`、`States.Timeout`）の実行順序を理解する（再試行はキャッチャーより先に実行される）。

## まとめ

- モデル識別子、推論パラメータ、プロンプトをアプリケーションコードから切り離し、バリデーター、段階的なロールアウト、アラームで起動されるロールバックを備えた AWS AppConfig を使う。
- 複数リージョンでのスループットと回復力のために、システム定義のクロスリージョン推論プロファイルを使い、タグベースのコスト配分が必要な場合はアプリケーション推論プロファイルでラップする。
- リージョンのコンプライアンス境界には Geographic のクロスリージョン推論を、世界中で約 10% 低いコストには Global のクロスリージョン推論を選び、IAM と SCP のルールを一致させる。
- Step Functions で、`FULL` ジッターを伴う有限の再試行と `Catch` のフォールバック状態を実装し、タイムアウトや下流のエラーの間も丁寧に機能を縮退させる。
