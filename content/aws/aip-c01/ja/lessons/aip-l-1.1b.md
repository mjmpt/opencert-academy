---
id: aip-l-1.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.1
lang: ja
title: 概念実証と AWS Well-Architected レンズによる標準化されたレビュー
summary: Amazon Bedrock のプレイグラウンドと API クイックスタートで生成 AI の実現可能性を検証し、AWS Well-Architected Tool でアーキテクチャレビューを標準化します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/playgrounds.html
  title: Generate responses in the console using playgrounds
  checked: 2026-12-06
  expect:
  - experiment with foundation models
  - provisioned throughput
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/getting-started-api.html
  title: Get started with the API
  checked: 2026-12-06
  expect:
  - AmazonBedrockFullAccess
  - temporary credentials
- url: https://docs.aws.amazon.com/wellarchitected/latest/generative-ai-lens/generative-ai-lens.html
  title: 'Generative AI Lens: AWS Well-Architected Framework'
  checked: 2026-12-06
  expect:
  - AWS Well-Architected Tool
  - continuous improvement
- url: https://docs.aws.amazon.com/wellarchitected/latest/userguide/lenses.html
  title: Using lenses in AWS WA Tool
  checked: 2026-12-06
  expect:
  - Lens Catalog
  - maximum of 20 lenses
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
ある小売業のエンジニアリングチームは、Amazon Bedrock のモデルが正確な顧客対応の返信を作成し、返品を分類できるかを検証するため、2 週間の概念実証（PoC）が必要です。開発者はまずブラウザでの高速なテストを行い、その後にローカルのワークステーションや Amazon SageMaker AI のノートブックから Python スクリプトを実行したいと考えています。一方、クラウドアーキテクチャボードは、PoC を本番に移す前に繰り返し可能なレビュープロセスを求めています。これにより、チームごとに一貫性のないセキュリティやコストのチェックリストが作られることを防ぎます。
:::

## 押さえておくべきこと

### コンソールのプレイグラウンドでの迅速な実験

Amazon Bedrock コンソールには、ビルダーがコードを書かずに基盤モデルを対話的に試せるプレイグラウンドが含まれています。プレイグラウンドでは、プロンプト、モデルの構成、推論パラメータを並べて調整し、代表的なテスト入力に対して異なるモデルがどのように振る舞うかを確認できます。

コンソールを前提に PoC の計画を立てる前に、ドキュメントに記載された制約を一つ知っておく必要があります。ファインチューニングされた画像生成モデルなどのカスタムモデルは、コンソールのプレイグラウンドではサポートされていません。PoC でプロビジョンドスループットを備えたカスタムモデルを使う場合は、API を通じてプログラムから呼び出す必要があります。

### API への移行による PoC の検証

コードで統合を検証するため、AWS は AWS CLI、AWS SDK、Amazon SageMaker AI のノートブックを提供しています。AWS SDK は、次の 3 つの負荷の高い処理を自動的に行います。サービスリクエストの暗号署名、失敗したリクエストの再試行、エラーレスポンスの処理です。

PoC の認証方法は、セキュリティ体制によって選択が異なります。

- **30 日間有効な Amazon Bedrock API キー。** 最初の呼び出しをすばやく行うための、迅速な初期 API テストに適しています。
- **IAM ロールと IAM Identity Center。** より強固なセキュリティのために推奨されます。IAM ロールと AWS IAM Identity Center で管理されるワークフォースのアイデンティティはどちらも、一時的な認証情報を使用して、AWS CLI、AWS SDK、AWS API へのプログラムによるリクエストに署名します。
- **IAM ユーザーのアクセスキー（最後の手段のみ）。** PoC 環境で IAM ユーザーのアクセスキーが必要な場合は、長期的な認証情報として扱い、リスクを抑えます。IAM はアクセスキーを 12 時間に制限することを推奨しており、AWS は、`aws:CurrentTime` に対する `DateGreaterThan` を使ったインラインの拒否ポリシーを付与して、キーが自動的に期限切れになるようにすることを推奨しています。ルート認証情報は決して使わず、アプリケーションファイルにキーを直接保存せず、共有の AWS 認証情報ファイルはキーを平文で保存することを覚えておいてください。

Amazon Bedrock API を呼び出すために IAM ユーザーやロールを認可するには、初期の実験中に AWS マネージドポリシーの `AmazonBedrockFullAccess` を付与します。プリンシパルがサードパーティのモデルもサブスクライブする必要がある場合は、`aws-marketplace:ViewSubscriptions`、`aws-marketplace:Subscribe`、`aws-marketplace:Unsubscribe` を付与するインラインポリシーを追加します。PoC が終わったら、`AmazonBedrockFullAccess` を最小権限のアクセス許可に置き換え、一時的な IAM ユーザーを削除します。

### AWS WA Tool のレンズでレビューを標準化する

PoC で技術的な実現可能性が証明された後、本番デプロイの前に、チームは一貫したガバナンスを必要とします。AWS Well-Architected Tool（AWS WA Tool）では、レンズによって、アーキテクチャを文書化されたベストプラクティスに照らして測定し、改善計画を作成できます。定義されたすべてのワークロードには、AWS Well-Architected Framework Lens が自動的に適用されます。

AWS WA Tool は、2 種類のレンズカテゴリをサポートしています。

- **Lens Catalog のレンズ。** AWS が作成および管理する公式のレンズで、インストールなしですぐに利用できます。
- **カスタムレンズ。** ユーザーが定義したレンズで、カスタムの柱、質問、ベストプラクティス、改善計画を持ち、複数の AWS アカウントで共有できます。

1 つのワークロードには、一度に 5 つのレンズを追加でき、最大 20 個のレンズを適用できます。ワークロードからレンズを削除しても、AWS WA Tool は関連するデータを保持し、後でそのレンズを再び追加すると、データを復元します。

### ライフサイクル全体での Generative AI Lens の適用

Generative AI Lens はカスタムレンズとして提供されるため、公開されている AWS Well-Architected カスタムレンズの GitHub リポジトリからダウンロードし、AWS WA Tool にインポートします。インポートされると、アーキテクトは、スコーピング、モデル選択、カスタマイズ、開発、デプロイ、継続的改善という 6 つのライフサイクル段階すべてでワークロードをレビューするためにこれを使用します。

PoC の承認や本番対応のレビュー中、このレンズは、文書化された運用およびパフォーマンスの目標に基づいて、繰り返し可能な成功基準を確立するのに役立ちます。具体的には、一貫したモデル出力の品質の達成、許容できるパフォーマンスレベルの維持、推論のコストとパフォーマンスのバランス、エンドポイントの保護、責任ある AI の制御の検証などです。チームは、社内のコンプライアンス基準に合わせたカスタムの組織向けレンズを作成し、アカウント間で共有することで、PoC から本番までの承認ゲートを統一することもできます。

| アプローチ | 最適な段階 | 認証情報のモデル | 主な制限や制約 |
|---|---|---|---|
| コンソールのプレイグラウンド | 初期のプロンプトとモデルの検討 | コンソールのセッション | カスタムモデルはサポートされていない |
| API キーのクイックスタート | 最初のプログラムによる呼び出し | 30 日間有効な API キー | クイックスタート向けであり、厳格なエンタープライズのガバナンス向けではない |
| IAM を使った AWS SDK または CLI | アプリケーションの PoC と自動化 | IAM ロールまたは Identity Center の一時的な認証情報 | 平文のキーや期限のないユーザーキーを避ける |
| WA Tool の Generative AI Lens | アーキテクチャと準備状況のレビュー | AWS WA Tool のワークロードガバナンス | GitHub からカスタムレンズとしてインポートする必要がある |

## 実際の仕組み

小売チームは、コンソールのプレイグラウンドで基盤モデルを使い、サンプルの顧客メールに対するプロンプトの品質を確認することから始めます。プロンプトが安定したら、開発者は IAM Identity Center の一時的な認証情報と `boto3` を使って、SageMaker AI のノートブックから自動評価を実行します。

隔離されたテストパイプラインで IAM ユーザーのアクセスキーが一時的に必要になった場合、セキュリティエンジニアは、キーが 2 週間の PoC 期間を過ぎて使用できないように、インラインの期限切れポリシーを付与します。また、`AmazonBedrockFullAccess` と並べて、モデルのサブスクリプション用のインラインポリシーも付与します。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "TimeBoundAccess",
      "Effect": "Deny",
      "Action": "*",
      "Resource": "*",
      "Condition": {
        "DateGreaterThan": {
          "aws:CurrentTime": "2026-12-20T00:00:00Z"
        }
      }
    },
    {
      "Sid": "MarketplaceBedrock",
      "Effect": "Allow",
      "Action": [
        "aws-marketplace:ViewSubscriptions",
        "aws-marketplace:Unsubscribe",
        "aws-marketplace:Subscribe"
      ],
      "Resource": "*"
    }
  ]
}
```

IAM の重要な詳細を一つ補足します。明示的な `Deny` と `DateGreaterThan` は、タイムスタンプを過ぎるとすべてのアクションをブロックします。一方、`AmazonBedrockFullAccess` と `MarketplaceBedrock` は、テスト期間中の Bedrock の利用とモデルのサブスクリプションを許可します。本番環境へ昇格する前に、アーキテクトは Generative AI Lens を AWS WA Tool にインポートし、ワークロードに追加し（レンズの上限 20 個以内に収める）、セキュリティ、信頼性、コスト最適化、運用の優秀性を対象とした調査結果と改善計画を記録します。

:::predict プレイグラウンドでポリシーに関するレビュー済みプロンプト20件を試したところ、18件に正しく回答しました。ただし、貼り付けた抜粋を使い、オペレーター一人のアカウントで実行しました。これで本番利用を承認できますか？
いいえ。この結果から分かるのは、限定的な品質比較の結果までで、本番運用の準備ができたことではありません。維持管理されているマニュアルの情報源を使って検索をテストし、アプリケーションの認証情報、アクセス権、運用時の動作、残った失敗を確認してから承認してください。
:::

有用な概念実証では、試行ごとに質問、モデル識別子、推論設定、入力の版、レビュー結果を正確に記録します。レビュー担当者が確認できる規模に比較対象を絞りつつ、日常的なリクエストと既知の難しいケースを含めます。プレイグラウンドの結果から、モデルが指定形式に従うか、必須項目を見落とすかを確認できます。しかし、それだけでは、同時負荷がある本番環境での動作、サービスレベル、業務システムへの安全なアクセスは確認できません。次の判断を支える根拠をチームが説明できるようになってから、コンソールでの試行をAPIクイックスタートに進めます。

Well-Architectedレビューでは、各指摘事項に責任者と根拠の情報源を割り当てます。回答品質に関する指摘には、レビュー済みの評価セットを根拠として示します。認証情報に関する指摘には、アプリケーションが使う予定のアクセス方法と、必要最小限の権限を示します。容量に関する指摘には、想定トラフィックと、その根拠となる測定値を明記します。これにより、モデル、プロンプト、データソースが変わっても、レビューを再現できます。試作データがその環境に適切であることを確認し、本番環境へのデプロイ前に何を置き換える必要があるか記録します。

```oca-lab
{
  "id": "aip11b-branch-01",
  "type": "branch",
  "title": "運用上の判断を見直す",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "試作品は、貼り付けたマニュアルの文章を基にポリシーの質問に答えます。本番運用の準備ができたと判断する前に、どのような根拠を集めるべきですか？",
      "choices": [
        {
          "label": "維持管理されている情報源を使ってレビュー済みの質問をテストし、アクセス要件と運用要件を確認します。",
          "verdict": "best",
          "outcome": "レビューでは、回答の根拠と本番運用上の責任を確認します。",
          "explain": "プレイグラウンドで成功しても、情報源が最新であることやデプロイの準備が整ったことは証明されません。",
          "next": "second"
        },
        {
          "label": "デモに説得力があったので承認する。",
          "verdict": "avoid",
          "outcome": "本番運用に必要な根拠がまだ検証されていません。",
          "explain": "小規模なデモだけでは、アーキテクチャレビューを完了できません。"
        }
      ]
    },
    "second": {
      "prompt": "評価結果は許容範囲ですが、失敗した一件は必須の回答項目に関するものでした。次に何をすべきですか？",
      "choices": [
        {
          "label": "失敗を記録し、候補を修正または却下してから、レビュー済みのケース一式を再実行します。",
          "verdict": "best",
          "outcome": "判断を具体的な合格条件に結び付けています。",
          "explain": "必須項目は回答の契約条件の一部です。"
        },
        {
          "label": "この一件は無視して、すぐに承認する。",
          "verdict": "avoid",
          "outcome": "既知の契約違反が本番環境に持ち込まれます。",
          "explain": "平均スコアが高くても、必須条件を満たす必要があります。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **コンソールのプレイグラウンドでカスタムモデルをテストしようとすること。** コンソールのプレイグラウンドはカスタムモデルをサポートしていません。プロビジョンドスループットを備えたカスタムモデルは、API を通じて呼び出してください。
- **PoC のリポジトリに認証情報をコミットすること。** プロジェクトのディレクトリに、キーの直接記述や認証情報ファイルを置かないでください。開発にルートユーザーの認証情報を使ってはいけません。
- **`AmazonBedrockFullAccess` と長期の IAM キーを残したままにすること。** `AmazonBedrockFullAccess` は範囲を絞ったポリシーに置き換え、一時的な IAM ユーザーのキーは `aws:CurrentTime` を使って期限を設定し、作業が終わったらテスト用の IAM ユーザーを削除してください。
- **サードパーティモデルのマーケットプレイスのアクセス許可を省略すること。** プロバイダーのモデルをサブスクライブするプリンシパルには、`aws-marketplace:ViewSubscriptions`、`aws-marketplace:Subscribe`、`aws-marketplace:Unsubscribe` が必要です。
- **WA Tool のレビューを一度きりのイベントとして扱うこと。** Generative AI Lens には継続的改善が含まれます。モデル、プロンプト、カスタマイズの必要性が変化するに応じて、ワークロードを再評価してください。
:::

:::exam-lens 試験のポイント
- コンソールのプレイグラウンドでは、プロンプトと推論パラメータを対話的にテストできるが、カスタムモデルにはプロビジョンドスループットを備えたプログラムによる API 呼び出しが必要であることを知っておく。
- IAM ユーザーの長期アクセスキーより、一時的な認証情報（IAM ロールまたは IAM Identity Center）を優先する。アクセスキーが必要な場合は、`aws:CurrentTime` に対する `DateGreaterThan` で期限を強制する。
- AWS WA Tool のレンズの仕組みを理解する。Well-Architected Framework Lens は自動的に適用される。Lens Catalog のレンズは AWS が管理する。カスタムレンズはユーザーが定義し、アカウント間で共有できる。一度に 5 つ追加でき、ワークロードごとに最大 20 個まで追加できる。
- Generative AI Lens は、公開されている AWS Well-Architected カスタムレンズの GitHub リポジトリから AWS WA Tool にインポートされることを覚えておく。
:::

## まとめ

- Amazon Bedrock コンソールのプレイグラウンドで PoC の検討を開始し、プロンプトとパラメータを迅速に反復する。自動テストやカスタムモデルには、SDK またはノートブックに切り替える。
- AWS SDK を使い、暗号リクエスト署名、再試行、エラー処理を自動化する。
- PoC のプログラムによるアクセスは、IAM ロールまたは IAM Identity Center の一時的な認証情報で保護する。短期の IAM ユーザーキーが避けられない場合は、`aws:CurrentTime` による期限切れポリシーを適用する。
- Generative AI Lens を AWS Well-Architected Tool にカスタムレンズとしてインポートし、チームとアカウントをまたいで一貫した繰り返し可能なアーキテクチャレビューを実行する。
