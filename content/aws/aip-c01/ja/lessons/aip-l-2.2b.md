---
id: aip-l-2.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.2
lang: ja
title: バッチ、サーバーレス、非同期の推論パターン
summary: ペイロードサイズ、レイテンシーの許容度、トラフィックパターンに応じて、Amazon Bedrock のバッチ推論、Amazon SageMaker Serverless Inference、SageMaker Asynchronous Inference を選ぶ方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
  title: Process multiple prompts with batch inference
  checked: 2026-12-06
  expect:
  - generate responses asynchronously
  - Amazon S3 bucket
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/serverless-endpoints.html
  title: Deploy models with Amazon SageMaker Serverless Inference
  checked: 2026-12-06
  expect:
  - Serverless Inference
  - Provisioned Concurrency
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/async-inference.html
  title: Asynchronous inference
  checked: 2026-12-06
  expect:
  - Asynchronous inference
  - AsyncInferenceConfig object
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-eventbridge.html
  title: Monitor Amazon Bedrock job state changes using Amazon EventBridge
  checked: 2026-12-06
  expect:
  - GetModelInvocationJob
  - Batch inference jobs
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
ある法務分析チームは、毎週 3 つの非対話型ワークロードを実行しています。1 つ目は、150 万件の契約条項に対して基盤モデルを使い、夜間にまとめて抽出する処理です。2 つ目は、短いバーストの合間に数時間アイドル状態になるカスタムの PyTorch ドキュメント分類器コンテナです。3 つ目は、450 MB の PDF バンドルを受け取り、1 ジョブあたり最大 25 分かかるマルチモーダルのドキュメントパーサーです。リアルタイムのインスタンスを 24 時間稼働させると、アイドル時間に費用が無駄になります。一方、同期型の API ゲートウェイは 25 分のジョブでタイムアウトします。チームは、Amazon Bedrock のバッチ推論、Amazon SageMaker Serverless Inference、Amazon SageMaker Asynchronous Inference の中から選ばなければなりません。
:::

## 押さえておくべきこと

### Amazon Bedrock のバッチ推論

Amazon Bedrock のバッチ推論を使うと、**Amazon S3 バケット**に保存されたファイルの中で、多数のプロンプトをまとめて送信し、レスポンスを S3 に**非同期で生成**させられます。数百万件のオンライン呼び出しを発行し、クライアント側のレート制限を管理する代わりに、`InvokeModel` または `Converse` API の形式でレコードをパッケージ化し、単一のバッチジョブを送信します。完了したら、S3 から出力ファイルを取得します。

Bedrock のバッチ推論について、文書化された次の 3 つのルールに注意してください。

- **プロビジョニングされたモデルは使えません。** バッチ推論は、Provisioned Throughput のモデルではサポートされていません。
- **Converse 形式でのツール呼び出しの制限。** `Converse` の呼び出しタイプで構成されたバッチジョブは、ツール呼び出しをサポートしません。`toolConfig` を含むレコードは、400 エラーで失敗します。バッチジョブ内でツール呼び出しが必要な場合は、呼び出しタイプを `InvokeModel` にしてジョブを作成し、各 `modelInput` をモデル固有の形式で指定します。構造化出力は両方の呼び出しタイプで動作します。
- **イベント駆動の監視。** `GetModelInvocationJob` をループでポーリングすると（コンピュートを無駄にし、API のレート制限に抵触するおそれがあります）、代わりに Amazon EventBridge のルールを使い、**バッチ推論ジョブ**の状態変化にほぼリアルタイムで反応します。

（レッスン `aip-l-4.1` では、バッチ推論の料金割引を詳しく扱います。）

### Amazon SageMaker Serverless Inference とコールドスタート

**Amazon SageMaker Serverless Inference** は、EC2 のインスタンスタイプを選んだりスケーリングポリシーを書いたりすることなく、カスタム ML モデルをホストします。トラフィックが止まると、エンドポイントは 0 までスケールダウンします。課金されるのはコンピュートの実行時間と処理されたデータ量だけなので、断続的または予測できないトラフィックのバーストに対してコスト効率が高くなります。

モデルが Serverless Inference に適合するかどうかは、主要なアーキテクチャの仕様と制限によって決まります。

- **メモリ、CPU、ストレージ。** RAM は 1024 MB（1 GB）、2048 MB、3072 MB、4096 MB、5120 MB、6144 MB（6 GB）から選べます。通常はモデルサイズ以上にする必要があります。vCPU は RAM に比例してスケールし、すべてのサーバーレスエンドポイントには 5 GB の一時ディスクストレージが与えられます。
- **コンテナの設計。** コンテナイメージは 10 GB が上限です。リアルタイムエンドポイントでは vCPU ごとにワーカーが生成されることがありますが、サーバーレスのコンテナでは、ワーカーを 1 つだけ実行し、モデルのコピーを 1 つだけ読み込むことが AWS によって推奨されています。SageMaker は、そのイメージのエスクロー済みコピーを、それを参照するすべてのエンドポイントが削除されるまで、SageMaker が所有する AWS KMS キーで暗号化します。
- **同時実行数のクォータ。** リージョンごとに最大 50 個のサーバーレスエンドポイントをホストでき、個々のエンドポイントは最大 200 の同時呼び出し数に制限できます（それを超える呼び出しはスロットリングされます）。アカウント全体で共有されるサーバーレスの同時実行数は、主要なリージョン（米国東部（バージニア北部）、米国東部（オハイオ）、米国西部（オレゴン）、欧州（アイルランド）、欧州（フランクフルト）、アジアパシフィック（東京）、シンガポール、シドニーなど）では 1,000、その他のサポートされているリージョンでは 500 です。
- **コールドスタートと Provisioned Concurrency。** アイドル状態のエンドポイントがトラフィックを受け取った場合、または同時リクエストがウォームな容量を超えて増えた場合、コンピュートを起動するため、モデルのサイズ、ダウンロード時間、コンテナの起動時間に応じてコールドスタートのレイテンシーが発生します。CloudWatch の `OverheadLatency` メトリクスを使って、コールドスタートの時間を監視します。予測可能なトラフィックのバーストでコールドスタートを避けるには、**Provisioned Concurrency** を有効にします（エンドポイントの最大同時実行数以下にする必要があります）。これにより、リソースは初期化された状態に保たれ、ミリ秒単位で応答できます。Provisioned Concurrency は Application Auto Scaling でスケールできますが、AWS は、Provisioned Concurrency を使う Serverless Inference の Application Auto Scaling は AWS CloudFormation ではサポートされていない、と注意喚起しています。
- **機能の除外と移行のルール。** Serverless Inference は、GPU、AWS Marketplace のモデルパッケージ、プライベートな Docker レジストリ、Multi-Model Endpoints、VPC 構成、ネットワーク分離、データキャプチャ、複数の本番バリアント、Model Monitor、推論パイプラインをサポートしません。サーバーレスエンドポイントはリアルタイムエンドポイントに更新できますが、変換後にサーバーレスへ戻すことはできません。リアルタイムエンドポイントをサーバーレスに変換しようとすると、`ValidationError` で失敗します。

### Amazon SageMaker Asynchronous Inference

**Amazon SageMaker Asynchronous Inference** は、受信したリクエストをキューに入れて非同期に処理します。そのため、**大きなペイロード（最大 1 GB）**、**長い処理時間（最大 1 時間）**、およびほぼリアルタイムのレイテンシーの許容度を持つワークロードに適しています。Serverless Inference とは異なり、SageMaker のエンドポイントインスタンス上で動作します（文書化された除外事項に該当しない限り、GPU インスタンスと VPC 構成をサポートします）。また、リクエストのキューが空になると、インスタンス数を 0 まで自動スケールダウンできます。

非同期モードを有効にするには、`CreateEndpointConfig` を呼び出す際に、`EndpointConfig` の中に **`AsyncInferenceConfig` オブジェクト**を追加します。`AsyncInferenceConfig` が付与されると、そのエンドポイントは非同期呼び出しのみを受け付けます。呼び出すには、リクエストのペイロードを Amazon S3 にアップロードし、S3 のポインターを **`InvokeEndpointAsync`** に渡します。SageMaker はリクエスト ID と出力先の S3 の場所をすぐに返し、作業をキューに入れ、予測結果を S3 に書き込みます。また、必要に応じて成功またはエラーの通知を Amazon SNS に発行します。

### レイテンシー、ペイロード、ボリュームによる選択

ワークロードの特性を、それぞれのサービスの境界に直接対応させてください。

- **Bedrock のバッチ推論**は、マネージドな Bedrock の基盤モデル向けのプロンプトからなる大規模なオフラインデータセットがあり、対話型の応答が不要で、エンドポイントの管理をせずに S3 から S3 への実行を望む場合に選びます。
- **SageMaker Serverless Inference**は、RAM が 6 GB 未満、コンテナサイズが 10 GB 未満のカスタム CPU モデルで、アイドル期間があり、推論時間が短い場合に選びます。予測可能なバーストが `OverheadLatency` によるコールドスタートを許容できない場合にのみ、Provisioned Concurrency を追加します。
- **SageMaker Asynchronous Inference**は、ペイロードがリアルタイムまたはサーバーレスの制限を超える場合（最大 1 GB）、処理に数分から最大 1 時間かかる場合、またはモデルが GPU のコンピュートを必要とし、ジョブの間は 0 までスケールダウンする必要がある場合に選びます。

## 実際の仕組み

Amazon Bedrock での夜間の契約抽出バッチジョブでは、S3 の入力ファイルの各行が `modelInput` の JSON オブジェクトを提供します。抽出パイプラインはツール定義も渡すため、チームは（`Converse` のバッチジョブは `toolConfig` を 400 エラーで拒否するので）`InvokeModel` の呼び出しタイプでバッチジョブを構成します。

```json
{
  "modelInput": {
    "messages": [
      {
        "role": "user",
        "content": "Extract the governing law and termination notice days from clause 14."
      }
    ],
    "max_tokens": 1024
  }
}
```

法務分析チームは、このアーキテクチャで 3 つのワークロードを実行します。

1. **夜間の 150 万条項の抽出:** `modelInput` を使った JSONL の入力ファイルを Amazon S3 にアップロードし、Bedrock のバッチ推論ジョブを開始します。そして、`GetModelInvocationJob` をポーリングする代わりに、Amazon EventBridge のルールを付与して、ジョブの完了イベントを取得します。
2. **断続的に動く PyTorch 分類器:** 単一ワーカーの CPU コンテナ（イメージ 10 GB 未満、RAM 最大 6144 MB）を SageMaker Serverless Inference にデプロイします。CloudWatch の `OverheadLatency` でコールドスタートを追跡し、朝のバーストがレイテンシーの目標を超えた場合にのみ Provisioned Concurrency を追加します。
3. **450 MB のマルチモーダルパーサー（実行時間 25 分）:** 各バンドルを Amazon S3 にアップロードし、`CreateEndpointConfig` で `AsyncInferenceConfig` を指定した SageMaker エンドポイントを構成します。`InvokeEndpointAsync` を呼び出し、完了通知のために Amazon SNS をサブスクライブします。キューが空になったら、インスタンスを 0 まで自動スケールさせます。

### バッチ、サーバーレス、非同期の推論の比較

| パターン | 最大ペイロード / 実行時間 | コールドスタート / アイドル時のスケーリング | コンピュートとホスティング | 主な制限 |
|---|---|---|---|---|
| Bedrock バッチ推論 | 大きな S3 のプロンプトファイル。オフラインの非同期ジョブ | サーバーレスのマネージドジョブ。アイドルインスタンスなし | マネージドな Bedrock の基盤モデル | Provisioned Throughput では非対応。Converse のバッチでは `toolConfig` 非対応 |
| SageMaker Serverless Inference | 同期リクエスト。RAM は最大 6144 MB | 0 までスケール。Provisioned Concurrency を使わない限り、コールドスタート（`OverheadLatency`）が発生する | CPU のみのマネージドコンテナ（イメージ最大 10 GB） | GPU 非対応、VPC 構成非対応、プライベートレジストリ非対応、リアルタイムからの巻き戻し不可 |
| SageMaker Asynchronous Inference | S3 ペイロードは最大 1 GB。実行時間は最大 1 時間 | キューに入ったリクエスト。インスタンス数は 0 まで自動スケール可能 | 完全な SageMaker インスタンス（CPU または GPU） | `AsyncInferenceConfig` を設定すると、`InvokeEndpointAsync` でのみ呼び出せる |

:::predict 請求処理チームは毎晩大量のアーカイブを投入し、アナリストは翌朝までに結果を必要としています。別の顧客向けチャット機能は、やり取りの最中に応答する必要があります。それぞれのワークロードに合う推論方式はどれですか？
完了期限を満たせるキュー内のアーカイブにはバッチ推論を使い、チャットには同期型の real-time 経路を使います。対話型リクエストでも、キューに入れた応答を許容し、時間がかかってよい場合は、ペイロードとレイテンシー要件に照らして asynchronous 推論を評価します。方式は、特定のエンドポイントを一律に好むかどうかではなく、ワークロードのスケジュールと応答仕様で決めます。
:::

:::warning よくある落とし穴
- **Bedrock のバッチ推論で、`toolConfig` を付けた `Converse` 形式を使うこと。** `Converse` のバッチモードでは、`toolConfig` を含むレコードは 400 エラーで失敗します。バッチジョブでツール定義が必要な場合は、呼び出しタイプを `InvokeModel` に切り替えてください。
- **SageMaker のリアルタイムエンドポイントをサーバーレスに変換しようとすること。** インスタンスベースのリアルタイムエンドポイントをサーバーレスに更新すると `ValidationError` が発生します。また、サーバーレスからリアルタイムへの変換は一方向です。
- **Serverless Inference に GPU または VPC で分離されたモデルをデプロイすること。** GPU と VPC 構成はどちらも Serverless Inference で除外されています。代わりにリアルタイムエンドポイントまたは非同期エンドポイントを使ってください。
- **サーバーレスのコンテナ内で複数のワーカーを起動すること。** リアルタイムのコンテナとは異なり、サーバーレスのコンテナは 1 つのワーカーで 1 つのモデルのコピーを読み込み、6 GB の RAM の上限内に収める必要があります。
- **バッチの完了を確認するために `GetModelInvocationJob` を継続的にポーリングすること。** 頻繁なポーリングはコンピュートを消費し、API のスロットリングを招くおそれがあります。後続の処理は Amazon EventBridge のイベントによってトリガーしてください。
:::

:::exam-lens 試験のポイント
- Bedrock のバッチ推論は Amazon S3 を読み書きし、`Converse` のジョブでは `toolConfig` を拒否します（代わりに `InvokeModel` が必要です）。プロビジョニングされたモデル上では実行されず、状態変化について EventBridge と統合されていることを理解する。
- SageMaker Serverless Inference の制限（RAM 1024 から 6144 MB、一時ストレージ 5 GB、コンテナの最大 10 GB、エンドポイントごとの最大同時実行数 200、リージョン単位のアカウントの同時実行数 500 または 1,000、`OverheadLatency`、Provisioned Concurrency、GPU や VPC などの除外された機能）を理解する。
- SageMaker Asynchronous Inference の仕様（S3 経由で最大 1 GB のペイロード、最大 1 時間の処理時間、`CreateEndpointConfig` の `AsyncInferenceConfig`、`InvokeEndpointAsync`、SNS の通知、0 までの自動スケーリング）を理解する。
:::

## まとめ

- Bedrock のバッチ推論は、エンドポイントを管理せずに、大量のプロンプトデータセットを S3 から S3 へ非同期に処理し、EventBridge と組み合わせてポーリングをなくします。
- SageMaker Serverless Inference は、アイドル期間に CPU モデルを 0 までスケールダウンします。`OverheadLatency` でコールドスタートを測定し、予測可能なバーストには Provisioned Concurrency でウォームアップします。
- SageMaker Asynchronous Inference は、最大 1 GB のペイロードと 1 時間の実行時間を扱います。アイドル時には、キュー上のインスタンスを 0 までスケールダウンできます。
- ペイロードサイズ、実行時間、GPU や VPC の要件、レイテンシーの許容度を一致させることで、リアルタイムのタイムアウトと、アイドル時のコンピュートの無駄の両方を防げます。
