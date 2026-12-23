---
id: saa-l-2.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: ja
title: "サーバーレスアーキテクチャ: Lambda、Fargate、API Gateway、Step Functions"
summary: "リクエスト処理と非同期メディア処理を分離し、Step Functions ワークフローでのリトライ動作を検証します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
    title: "Understanding Lambda function scaling"
    checked: 2026-12-23
    expect: ["reserved concurrency", "provisioned concurrency"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
    title: "Choose between REST APIs and HTTP APIs"
    checked: 2026-12-23
    expect: ["jwt", "api keys"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/choosing-workflow-type.html
    title: "Choosing workflow type in Step Functions"
    checked: 2026-12-23
    expect: ["at-most-once", "at-least-once"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
    title: "Handling errors in Step Functions workflows"
    checked: 2026-12-23
    expect: ["maxdelayseconds", "backoffrate"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html
    title: "Invoke an AWS Lambda function with Step Functions"
    checked: 2026-12-23
    expect: ["lambda:invoke", "payload"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html
    title: "AWS CLI reference: stepfunctions validate-state-machine-definition"
    checked: 2026-12-23
    expect: ["--definition", "diagnostics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief アップロードがワーカーの処理速度を上回っている
小規模なメディアチームが写真アップロードを受け付けています。キャンペーン後、サムネイル作成と画像スキャンの最中にバックエンドがタイムアウトしています。チームは、ユーザーに永続的なアップロードと保留ステータスを表示し、処理完了後に結果を見せる必要があります。Web サーバー群を維持することなく、重複を処理し失敗ジョブを調査できる構成が求められます。
:::

## ブラウザをいつ離れてよいか決める

ユーザーはアップロード許可を求め、返された署名付き URL で S3 にオブジェクトを送信し、API に処理ステータスを問い合わせます。安定したアップロード ID でステータスを永続保存してください。処理が保留中であることを示しつつ保存完了を返せます。ワーカーはアップロード通知またはキュー内のジョブを消費し、ID を使って公開レコードが複数作られるのを防ぎます。タイムアウト後に別ジョブを開始する前に、どのステップが記録済みか確認できます。

JWT オーソライザーと Lambda 統合を備えたシンプルなステータス API には Amazon API Gateway HTTP API を使用します。API キー付きの API Gateway 使用量プラン、マネージド API キャッシュ、または REST API 限定機能が必要な場合は REST API を選択してください。API キーは使用量プランでクライアントを識別し、オーソライザーがアクセスを制御します。進捗のライブ更新に双方向接続が必要なら WebSocket API を使用します。持続接続が不要ならステータスエンドポイントのポーリングも選択肢です。

クライアントがバックプレッシャーをどこで知るか計画してください。API Gateway は受信リクエストをスロットリングできます。HTTP 429 を受け取った呼び出し元は待機して上限付きで再試行できます。キューはワーカーの準備が整うまで承認済み作業を保持する別の場所になります。キューの滞留時間と失敗メトリクスをチームに見える状態で保ってください。アップロード API の成功応答は、キュー済みスキャンが進んだことを証明するものではありません。

## バースト処理と長時間処理の境界を設定する

| 作業 | AWS オプション | 設計境界 |
|---|---|---|
| 数秒でサムネイルをリサイズする | Lambda | 実測作業量からメモリ、タイムアウト、同時実行数を決める |
| 100 分かかるバッチをトランスコードする | ECS 上の Fargate タスク | CPU とメモリをサイジングしタスク完了を監視する |
| 複数ステップを待機し失敗を記録する | Step Functions | ワークフロータイプを選びタスクのリトライとキャッチを定義する |
| 下流サービス飽和時にジョブを保持する | SQS | バックログを追跡しワーカーを繰り返し安全にする |

オンデマンドの Lambda Event Function 呼び出しは最大 30 分まで実行できます。Lambda Managed Instances も同期呼び出しで最大 30 分、対象の非同期およびイベントソースマッピング呼び出しで最大 90 分まで対応します。Amazon MQ と Amazon DocumentDB のイベントソースマッピングは 90 分制限の例外です。オンデマンド関数では設定メモリが CPU 割り当てにも影響します。トレーニング環境でより大きいメモリ設定を試し、同じ入力セットで処理時間と計算コストを比較してから選んでください。一時ストレージは処理中の中間ファイルを保持できます。実行環境が置き換えられてもアプリ状態を失わないよう、最終レコードと派生オブジェクトは永続的に書き込みます。

予約済み同時実行数（reserved concurrency）はアカウントの同時実行枠の一部を関数へ確保すると同時に、その関数の同時実行上限も設定します。適切な同時実行水準を測定した後に、データベースなどの依存先を保護する用途で使います。プロビジョニング済み同時実行数（provisioned concurrency）は予測可能な起動要件向けに環境を事前初期化しますが、キャパシティコストが発生します。API が高速な写真ステータス応答を必要としつつサムネイル処理がバーストするなら、異なる同時実行設定を持つ別々の関数にできます。予約設定前にアカウントとリージョンのクォータを確認してください。

Fargate は Amazon ECS などのサービスでコンテナ用コンピュートを提供します。チームはイメージとタスク要件（CPU やメモリ）を提供し、基盤コンピュートは AWS が運用します。100 分間連続するトランスコードジョブは、上記の最長 Event Function 呼び出しを超えるため ECS タスクとして実行できます。アプリログとジョブ状態はコンテナの外に保管してください。呼び出し元が Fargate タスク停止をどう知るか、中間結果をどう書き込むか、どの失敗ジョブを再試行してよいかを定めます。

## ベンダーの制限付きリトライ例を適応させる

AWS Step Functions ガイドには [MaxDelaySeconds 付き Retry の例](https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html) と [最適化 Lambda 呼び出しの例](https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html) があります。これらをサンプル JSONPath ワークフローに組み合わせます。関数名とアップロードワークフローは例示用です。実際のワークフローには特定の Lambda 関数を呼び出す権限を与え、デプロイ前にレスポンス契約を検証してください。

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {
        "FunctionName": "scan-image-training",
        "Payload.$": "$"
      },
      "Retry": [
        {
          "ErrorEquals": ["Lambda.TooManyRequestsException"],
          "IntervalSeconds": 2,
          "MaxAttempts": 3,
          "BackoffRate": 2,
          "MaxDelaySeconds": 5
        }
      ],
      "Catch": [
        {
          "ErrorEquals": ["States.ALL"],
          "ResultPath": "$.scanError",
          "Next": "ProcessingFailed"
        }
      ],
      "End": true
    },
    "ProcessingFailed": {
      "Type": "Fail",
      "Error": "ScanFailed"
    }
  }
}
```

Lambda が毎回スロットリングする場合、再試行前の待機時間は 2 秒、4 秒、5 秒です。リトライ予算は初回呼び出し後の追加 3 回です。再試行を使い切ると、Catch ブロックがオブジェクト型入力の `scanError` にエラー出力を格納し、`ProcessingFailed` へ遷移します。関数応答が成功するとこのサンプルは終了します。完全なシステムでは、成功結果をスキャン結果に応じた判断とステータス設定ステップへ接続してください。常に検証失敗する破損画像は、一時的なスロットリングとは別ケースです。恒久的失敗に追加リトライを重ねてもジョブは復旧せず時間だけを消費します。

ステートマシンを作らずに定義を検査するには、JSON を `photo-scan.asl.json` として保存し、[ドキュメント化された検証コマンド](https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html) を使います。サンドボックス内で設定済みの AWS CLI v2 認証情報と対象リージョンを使用してください。

```bash
aws stepfunctions validate-state-machine-definition --region eu-west-1 \
  --type STANDARD --definition file://photo-scan.asl.json \
  --severity WARNING
```

結果と診断メッセージを確認します。`OK` 結果でも警告が含まれる場合があります。構文検証の成功は、実行ロール、実関数、その応答をテストするものではありません。分離演習では成功結果と制御された一時失敗の両方をテストしてください。同じアップロードの重複イベントが複数レコードを公開しないことを確認します。再試行時に完了済み操作を特定できるよう、各ステップで同じアップロード ID を通します。

既知のトレーニングオブジェクトを使い、API がアップロードを受け付けた時刻、最初のワークフロータスクが開始した時刻、アプリが最終ステータスを表示した時刻を記録します。失敗演習では入力アップロード ID、エラー名、試行タイミングを保持します。これにより運用担当者はワークフロー開始後のリトライ遅延と遅いバックログを区別できます。ジョブをリプレイする場合は同じ ID を再利用し、完了済みサムネイルやメタデータレコードを認識できるようにしてください。たとえばサムネイルキーを入力オブジェクトバージョンと選択寸法に基づく形にします。ユーザーが差し替え画像をアップロードした後に、リトライが新しい出力を上書きしないことも確認してください。

このサンプルはタスクレベルで処理可能なエラーを捕捉します。`States.ALL` を一般的なフォールバックとして使う前にドキュメント化されたエラー一致ルールを確認してください。最終アプリステータスを書き込まずに終了する実行にはアラームを設定します。

## 業務プロセスに合わせてワークフロータイプを選ぶ

Step Functions Standard は永続的な実行履歴を提供し、最大 1 年のワークフローに対応し、レビューなどのアクティビティを待機できます。Standard ワークフロー実行は exactly-once セマンティクスを持ちますが、設定したリトライによりタスクが意図的に再呼び出しされる場合があります。繰り返し作業を認識できる外部操作を設計してください。Express ワークフローは最大 5 分です。非同期 Express は at-least-once 実行、同期 Express は at-most-once 実行を提供します。タイプを切り替える前にリトライ、ログ、統合要件を個別に確認してください。最大実行時間、統合パターン、繰り返しの業務影響からワークフロータイプを選択します。

:::exam-lens 処理、オーケストレーション、受け付けを別要件に対応付ける
下流作業が続いている間でもリクエストは応答できます。Lambda 関数はタスクを実行し、Step Functions はステップを調整し、キューは作業を緩衝します。Lambda の時間制限を満たせないジョブにはその実行時間を支える環境が必要です。信頼性の高いリトライが求められたら、再実行が既存データへ与える影響を確認してください。
:::
