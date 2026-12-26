---
id: aip-l-1.2c
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.2
lang: ja
title: 基盤モデルのカスタマイズとライフサイクルの管理
summary: ファインチューニング、強化ファインチューニング、モデル蒸留、カスタムモデルのインポート、SageMaker JumpStart のファインチューニング、Model Registry によるバージョン管理とデプロイの中から選択します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
  title: Customize your model to improve its performance for your use case
  checked: 2026-12-06
  expect:
  - Supervised fine-tuning
  - Reinforcement fine-tuning
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-distillation.html
  title: Customize a model with distillation in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - synthetic data
  - requestMetadata
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/import-pre-trained-model.html
  title: Import a pre-trained model into Amazon Bedrock
  checked: 2026-12-06
  expect:
  - custom model import jobs
  - proprietary model weights
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-registry.html
  title: Model Registration Deployment with Model Registry
  checked: 2026-12-06
  expect:
  - Model Registry
  - approval status
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/jumpstart-fine-tune.html
  title: Fine-Tune a Model
  checked: 2026-12-06
  expect:
  - transfer learning
  - model.tar.gz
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
ある医療ソフトウェアプロバイダーは、臨床の退院サマリーを厳密な施設の JSON スキーマに整形する抽出モデルを必要としています。大規模なフラッグシップモデルへのプロンプトで高い精度は得られますが、トークンごとの推論コストと応答レイテンシーが本番の予算を超えています。一方、別のチームは Amazon SageMaker AI で独自のオープンウェイトモデルをすでにトレーニングしており、モデルを本番に入れる前に、統一された推論、厳格なバージョンの系譜、正式なデプロイ承認を求めています。チームごとに適切なカスタマイズ手法を選び、バージョン管理されたライフサイクルのガバナンスを確立する必要があります。
:::

## 押さえておくべきこと

### Amazon Bedrock の教師ありファインチューニングと強化ファインチューニング

Amazon Bedrock は 3 つのマネージドなカスタマイズ方法をサポートしています。料金は、処理されたトークン（トレーニングコーパスのトークン数にエポック数を掛けたもの）と、カスタムモデルごとの月次のモデルストレージに基づきます。

- **教師ありファインチューニング。** 入力と出力のペアのラベル付きデータセットを使って、サポートされている基盤モデル（`us-east-1` や `us-west-2` などのサポートされているリージョンにおける一部の Amazon Nova、Claude 3 Haiku、Meta Llama モデルなど）をトレーニングします。モデルパラメータを調整すると、トレーニングデータに示された正確なタスクのパターンで精度が向上します。
- **強化ファインチューニング。** ラベル付きの出力ペアではなく、フィードバックに基づく学習で整合性を改善します。プロンプトのデータセットや既存の Bedrock の呼び出しログを提供し、候補の出力を採点する報酬関数を AWS Lambda で定義します。Bedrock は反復的なトレーニングを自動化し、学習の進捗を追跡するためのリアルタイムのメトリクスを表示します。

### より小さく高速なモデルのためのモデル蒸留

大規模な教師モデルがすでに品質目標を満たしているものの、本番で高コストすぎたり遅すぎたりする場合、**モデル蒸留**は、その能力をより小さく、高速で、費用対効果の高い生徒モデルに移します。Amazon Bedrock は、拡張されたデータを学習用と検証用のセットに分割し、結果の蒸留モデルをアカウント内で非公開に保つ単一のワークフローで蒸留を自動化します。

蒸留ジョブには、2 つの方法でデータを与えられます。

- **プロンプトの `.jsonl` データセット（任意のゴールデン例を含む）。** Bedrock は教師モデルを呼び出し、独自のデータ合成手法を適用して、多様な合成データ（最大 15,000 組のプロンプトと応答のペア）を生成することがあります。その合成に対して、教師モデルのオンデマンド推論料金が発生します。
- **CloudWatch と S3 の呼び出しログ。** 呼び出しロギングが有効な場合、`InvokeModel` または `Converse` の呼び出しに付与された `requestMetadata` を使ってログをフィルタリングできます。プロンプトのみを渡して（Bedrock が教師の回答を再生成）、または記録されたプロンプトと応答のペアを教師の回答を再生成せずに直接再利用できます。ただし、蒸留ジョブの教師モデルがログに記録されたモデルと一致している必要があります。

| カスタマイズ方法 | トレーニングのシグナル | 主な利点 | 重要な要件またはコストの注意点 |
|---|---|---|---|
| 教師ありファインチューニング | ラベル付きの入力と出力のペア | 特定のスタイルやタスクの出力を教える | サポートされているリージョンの対応 FM。トークン数とエポック数の積で課金 |
| 強化ファインチューニング | AWS Lambda の報酬関数 | 完全なラベル付き回答なしで品質を整合させる | プロンプトデータセットまたはログと、Lambda の報酬ロジックが必要 |
| モデル蒸留 | 教師の応答または呼び出しログ | 教師の品質をより小さい生徒モデルに圧縮 | 最大 15,000 組のデータ合成は教師のオンデマンド料金で課金 |
| カスタムモデルのインポート | 事前トレーニング済みの外部の重み | 独自の重みを Bedrock に持ち込む | オープンソースの FM または SageMaker でトレーニングされた Amazon Nova をサポート |
| SageMaker JumpStart のファインチューニング | S3 の `data.csv` または `.jpg` のクラスフォルダー | GPU インスタンスとハイパーパラメータを完全に制御 | S3 バケットは同じ AWS リージョンに存在する必要がある |

### 外部モデルと SageMaker でトレーニングされたモデルのインポート

データサイエンスチームが Amazon Bedrock の外でモデルをすでにカスタマイズしている場合、2 つのインポート経路があります。

- **カスタムモデルのインポートジョブ。** 独自のモデルの重みを持つ、カスタマイズされたオープンソースの基盤モデル（Llama や Mistral AI など）をインポートし、オンデマンドの推論を実行して Bedrock の機能を使います。
- **Amazon Nova のカスタムモデル作成。** 専用の SageMaker AI のトレーニングレシピを使って、Amazon SageMaker AI 上でファインチューニングされた Amazon Nova モデルをインポートします。

Amazon SageMaker JumpStart で直接ファインチューニングを行う場合は、モデルカードで `fine-tunable` が `Yes` と記載されたモデルに対して転移学習を実行します。トレーニングデータは、**同じ AWS リージョン**の Amazon S3 バケットに配置します（テキストモデルでは、1 列目に整数のクラスラベル、2 列目にテキストを持つ `data.csv` が必要です。ビジョンモデルでは、`.jpg` ファイルを保持するクラスのサブディレクトリが必要です）。`p3.2xlarge`（GPU 1 基）、`p3.8xlarge`（GPU 4 基）、`p3.16xlarge`（GPU 8 基）、`p3dn.24xlarge`（GPU 8 基）などの GPU コンピュートを、`p2` や `g4` のオプションとともに選択し、`Epochs`、`Learning rate`、`Batch size`（マルチ GPU インスタンスでは GPU あたりのバッチサイズに GPU 数を掛けたもの）を含むハイパーパラメータを調整します。JumpStart は、トレーニング済みのアーティファクトを `model.tar.gz` として S3 に出力し、親モデル、トレーニングジョブの ARN、出力パスを記録します。

### Model Registry でのバージョン管理、ガバナンス、ライフサイクル

カスタムモデルのトレーニングは、運用上の課題の半分にすぎません。チームは、バージョンが進化しても、再現可能なガバナンスを必要とします。Amazon SageMaker Model Registry は、本番モデルのための中央カタログを提供します。

- **カタログ化と系譜。** 1 つの問題を解決するモデルの反復を **Model Package Group**（モデルグループ）にまとめ、パイプラインの各実行を番号付きの**モデルバージョン**として登録し、グループを **Collections** に整理します。Model Registry は、再現性のために系譜を追跡し、トレーニングのメトリクスのメタデータを関連付け、Amazon SageMaker Model Cards を表示します。
- **ステージング、承認、デプロイ。** モデルライフサイクルの進行のためのステージング構成を定義し、昇格の前に各バージョンの**承認ステータス**を管理し、承認済みのモデルをユーザー間で共有し、新しいバージョンが承認されると自動化された CI/CD による本番デプロイをトリガーします。

## 実際の仕組み

医療チームは、本番ではフラッグシップの教師モデルを使用し、`Converse` API の呼び出しに `requestMetadata` を付けて退院サマリーのリクエストにタグを付けています。呼び出しロギングが有効な場合、タグ付けされたログは後で、記録されたプロンプトと応答のペアを使って Amazon Bedrock のモデル蒸留ジョブに供給でき、教師の出力を再生成する費用をかけずに、より小さい生徒モデルをトレーニングできます。

```python
import boto3

client = boto3.client("bedrock-runtime", region_name="us-east-1")
MODEL_ID = "anthropic.claude-opus-4-7"

response = client.converse(
    modelId=MODEL_ID,
    messages=[
        {
            "role": "user",
            "content": [
                {
                    "text": "Extract diagnosis and follow-up instructions as JSON."
                }
            ],
        }
    ],
    requestMetadata={
        "useCase": "discharge-summary-json",
        "environment": "production",
    },
)

print(response["output"]["message"]["content"][0]["text"])
```

一方、データサイエンスチームは、SageMaker パイプラインからファインチューニングされた JumpStart の `model.tar.gz` アーティファクトを、SageMaker Model Registry の Model Group に登録します。レビューアは、添付されたトレーニングメトリクスと Model Card を確認し、モデルバージョンの承認ステータスを更新します。すると CI/CD パイプラインが、承認されたバージョンをステージングから本番へ昇格させます。あるいは、オープンウェイトや Nova のカスタマイズを Amazon Bedrock にインポートして、統一された呼び出しを行います。

:::predict サポートチームは、現在のモデルが予算を超えているため、より小さなモデルを使いたいと考えています。候補モデルの蒸留は完了しましたが、保留評価セットでは必須項目の見落としが増えました。現在のモデルと置き換えるべきですか？
いいえ。コスト目標を理由に回答の契約条件を無視してはいけません。失敗を調査し、候補モデルまたは学習例を修正して、デプロイ前に保留評価セットの要件に対する評価をやり直す間は、現在のモデルを使い続けます。
:::

カスタマイズは、測定で明らかになった不足に応じて選びます。プロンプトと検索で必要なコンテキストと形式を提供できるなら、効果が実証されていない追加学習は作業を増やすだけです。教師ありファインチューニングは、ラベル付きの例で繰り返し使える回答パターンを学習させる場合に適しています。強化ファインチューニングは、定義済みの基準に照らして出力を評価できる学習信号がある用途に向いています。蒸留では、大きなモデルの挙動を生成した学習例で小さなモデルに移せますが、チームはそれらの例をレビューし、学習後のモデルを評価する必要があります。カスタムモデルのインポートとSageMaker JumpStartでは制御方法が異なるため、選択前にホスティングとライフサイクルの責任を比較します。

候補ごとにデータセットの出所と評価の根拠を保管します。学習例と、動作確認に使う保留ケースを分け、カスタマイズを正当化した具体的なタスクで失敗がないか調べます。学習ジョブの成功が示すのは、ジョブが完了したことだけです。そのモデルがアプリケーションに適しているとは限りません。Model Registryで候補の版を管理し、デプロイは意図的にレビュー可能な手順として行います。リリース後は、評価時に使った品質指標と運用シグナルを継続して監視します。性能が許容範囲を下回った場合は、最新版が自動的に優れていると見なさず、記録されたロールバックまたは再学習の手順を使います。

:::warning よくある落とし穴
- **一致しない呼び出しログから蒸留すること。** 呼び出しログのプロンプトと応答のペアを再利用する場合、蒸留ジョブに設定された教師モデルがログに記録されたモデルと一致している必要があります。一致しないと、ログは無視されます。
- **蒸留でのデータ合成の料金を見落とすこと。** Bedrock のデータ合成を有効にすると、データセットが最大 15,000 組まで拡張され、教師モデルのオンデマンド推論料金でアカウントに課金されます。
- **SageMaker JumpStart のトレーニングデータを別のリージョンに置くこと。** クロスリージョンのリクエストはサポートされていないため、S3 のトレーニングバケットは SageMaker 環境と同じ AWS リージョンに存在する必要があります。
- **マルチ GPU インスタンス間でバッチサイズを拡大するのを忘れること。** `p3.8xlarge`（GPU 4 基）などのマルチ GPU インスタンスでは、合計のバッチサイズを GPU に分割するか、GPU あたりのバッチサイズに GPU 数を掛けてください。
- **Nova とオープンソースモデルで誤った Bedrock のインポートワークフローを使うこと。** オープンソースの重み（Llama、Mistral AI）はカスタムモデルのインポートジョブを使いますが、SageMaker でトレーニングされた Amazon Nova モデルは、専用の SageMaker トレーニングレシピと Bedrock のカスタムモデル作成が必要です。
:::

:::exam-lens 試験のポイント
- Bedrock のカスタマイズ方法を要件に対応付ける。教師ありファインチューニング（ラベル付きのペア）、強化ファインチューニング（Lambda の報酬関数）、モデル蒸留（`.jsonl` プロンプトまたは `requestMetadata` でフィルタリングされた呼び出しログによる、教師から生徒への圧縮）。
- Bedrock の 2 つのインポート経路を知る。オープンソースの FM にはカスタムモデルのインポートジョブ、ファインチューニングされた Amazon Nova モデルには専用の SageMaker AI のレシピを使ったカスタムモデル作成。
- SageMaker JumpStart のファインチューニングの要件を覚えておく。`fine-tunable: Yes`、同じリージョンの S3 バケット、`data.csv` と `.jpg` のサブディレクトリ、`Epochs`、`Learning rate`、`Batch size`、`model.tar.gz` の出力。
- SageMaker Model Registry の概念を理解する。Model Package Group、モデルバージョン、Collections、Model Cards、系譜、ステージング構成、承認ステータス、CI/CD の自動化。
:::

## まとめ

- ラベル付きのタスクへの適応には教師ありファインチューニングを、AWS Lambda の報酬関数が静的なラベルよりも品質を適切に評価する場合には強化ファインチューニングを、教師の精度をより小さく安価な生徒モデルに移すには蒸留を使います。
- 本番の `InvokeModel` または `Converse` のリクエストに `requestMetadata` を付与し、蒸留ジョブが既存の呼び出しログをフィルタリングして再利用できるようにします。
- 外部のオープンソースモデルはカスタムモデルのインポートジョブでインポートし、SageMaker でトレーニングされた Nova モデルは専用のトレーニングレシピを使って Amazon Bedrock に持ち込みます。
- SageMaker Model Registry でモデルバージョン、トレーニングメトリクス、系譜、ステージングのライフサイクル、承認ステータスを追跡し、安全な CI/CD デプロイを自動化します。
