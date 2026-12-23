---
id: dva3-l-3.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.2
lang: ja
title: 'デプロイのテストを自動化する: テストステージ、CodeBuild のレポート、トラフィック前のチェック'
summary: デリバリーパイプラインの中で自動テストを実行します。CodeBuild のテストレポート、デプロイ済みのステージに対する統合テスト、トラフィックを受ける前に新しい Lambda バージョンを検証する CodeDeploy のライフサイクルフック、API Gateway のカナリアチェックを扱います。
sources:
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
  title: Build specification reference for CodeBuild
  checked: 2026-12-13
  expect:
  - buildspec
  - phases
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/test-reporting.html
  title: Test reports in AWS CodeBuild
  checked: 2026-12-13
  expect:
  - test report
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/reference-appspec-file-structure-hooks.html
  title: AppSpec hooks section (CodeDeploy)
  checked: 2026-12-13
  expect:
  - beforeallowtraffic
  - afterallowtraffic
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/automating-updates-to-serverless-apps.html
  title: Deploying serverless applications gradually with AWS SAM
  checked: 2026-12-13
  expect:
  - deploymentpreference
  - canary
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/canary-release.html
  title: Set up an API Gateway canary release deployment
  checked: 2026-12-13
  expect:
  - canary
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
  title: 'Content Domain 3: Testing and Deployment (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to generate tests and automate repetitive testing workflows
  - Create application test events
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding
---

:::brief テストのゲートがないため壊れたビルドがデプロイ段階へ進んだ
注文サービスには、すでにパイプラインがありますが、そのテストは「ビルドがコンパイルできたか」だけです。先週の金曜日、あるリリースはパイプラインを通過したものの、チェックアウトを壊しました。新しいフィールド名が、DynamoDB テーブルの属性名と一致していなかったためです。このバグは、デプロイされた API への 1 回の呼び出しで見つけられたはずでした。事後レビューでは 3 つのことが求められました。パイプラインで見えるユニットテストの結果、昇格の前にデプロイ済みの開発ステージを呼び出す統合テスト、そして顧客のトラフィックが届く前に、本番の新しい Lambda バージョンに対して実行されるチェックです。このレッスンでは、AWS のサービスを使ってこれらのチェックを自動化する方法を扱います。
:::

## テスト段階、CodeBuild レポート、トラフィック前フックを自動化する

### テストがパイプラインのどこで実行されるか

| ステージ | 実行される内容 | AWS のツール | 失敗させる条件 |
|---|---|---|---|
| ビルド | ユニットテスト、リンティング、静的解析 | CodeBuild の `build` フェーズ | いずれかのテストが失敗したとき |
| 開発またはテストへのデプロイ | 実際のリソースに対する統合テストとコントラクトテスト | デプロイアクションの後の CodeBuild のテストアクション | API が誤ったデータやステータスを返したとき |
| 本番のトラフィック前 | トラフィックを受ける前に、新しいバージョンのスモークテスト | CodeDeploy の `BeforeAllowTraffic` フック | フックが `Failed` を報告したとき |
| 本番の切り替え中 | トラフィックが移動している間にアラームを監視 | CloudWatch アラームを使う CodeDeploy | アラームが `ALARM` の状態に入ったとき |
| 本番のトラフィック後 | 切り替えの後の最終チェック | CodeDeploy の `AfterAllowTraffic` フック | フックが `Failed` を報告したとき |

パイプラインの前の方にあるテストは、安価で速いです。後ろの方にあるテストは遅いですが、実際のリソースでしか現れない問題、つまり IAM の権限、テーブルの属性名、サービスのクォータ、ネットワークへのアクセスを見つけます。

### CodeBuild と buildspec

AWS CodeBuild は、マネージドなコンテナ内でビルドとテストのコマンドを実行します。`buildspec.yml` ファイルは、**フェーズ**（`install`、`pre_build`、`build`、`post_build`）、環境変数（Parameter Store や Secrets Manager からの値を含む）、次のステージへ渡す **成果物**、そして **レポート** を定義します。ゼロ以外のステータスで終了するコマンドはフェーズを失敗させ、失敗したビルドはパイプラインのアクションを失敗させます。

### CodeBuild のテストレポート

buildspec の `reports` セクションは、JUnit XML、Cucumber JSON、TestNG XML、NUnit などの形式のテスト結果ファイルを収集します。さらに、コードカバレッジのレポート（たとえば JaCoCo、Cobertura、Clover、SimpleCov）も収集します。CodeBuild は、各レポートグループの成功と失敗の件数と傾向をコンソールに表示するため、レビュー担当者は生のログを読まなくても、どのテストが失敗したかを確認できます。

### デプロイ後の統合テスト

パイプラインの開発またはテストのステージにある、別の CodeBuild のアクションが、デプロイされたエンドポイントに対して統合テストを実行します。デプロイのアクションは API の URL をエクスポートします（たとえば CloudFormation の出力を、出力変数として渡すか、`aws cloudformation describe-stacks` で読み取ります）。テストはテストデータを作成し、API を呼び出し、応答を確認し、後始末をします。テストでは、テスト環境だけにアクセスできる専用のテストロールを使います。

### Lambda 向けの CodeDeploy ライフサイクルフック

CodeDeploy（直接、または SAM の `DeploymentPreference` を通じて）が Lambda のエイリアスのトラフィックを切り替えるとき、AppSpec ファイルは 2 つのフック関数を指定できます。

- **`BeforeAllowTraffic`**: 新しいバージョンが公開された後、トラフィックが移動する前に実行されます。テスト関数が、テストイベントを使って新しいバージョンを直接呼び出し、その結果を確認します。
- **`AfterAllowTraffic`**: すべてのトラフィックが移動した後に実行され、最終的な検証を行います。

各フック関数は、結果を CodeDeploy API の `PutLifecycleEventHookExecutionStatus` を呼び出して `Succeeded` または `Failed` として報告しなければなりません。`Failed` の結果や、タイムアウトまでに応答がないと、デプロイは停止し、エイリアスはロールバックされます。ECS のブルー/グリーンデプロイには、さらに多くのフックがあります。たとえば `AfterAllowTestTraffic` は、**テストリスナー** が新しいタスクセットにテストトラフィックを送った後に実行されます。

### 自動テストとしてのアラーム

デプロイは、CloudWatch アラーム（エラー率、レイテンシー、失敗したチェックアウトなどのビジネス指標）を指定できます。カナリアまたは線形の切り替えの間に、いずれかのアラームが `ALARM` の状態に入ると、CodeDeploy は停止してロールバックします。これにより、本番の監視がリリースのゲートになります。

### API Gateway のカナリアリリース

REST API のステージには **カナリア** を設定できます。ステージのトラフィックのうち一定の割合が新しいデプロイに送られ、残りは現在のデプロイに残ります。カナリアは独自のログとメトリクスを持ち、ステージ変数を上書きできるため、別の Lambda のエイリアスを呼び出せます。カナリアのメトリクスを確認したあとで、カナリアを **昇格** させる（ステージのデプロイになる）か、削除します。

### AI 支援によるテスト生成

DVA-C03 のテストタスクには、テストの生成と反復作業の自動化に AWS AI ツールを使う内容が追加されています。開発者は、承認済みのコーディングアシスタントに、ハンドラー、受け入れ基準、障害報告を基に単体テストの案を作らせることができます。提案されたケースを実際の契約と照合してください。正常系と異常系の両方を確認します。無効な入力、再試行、重複イベント、境界値も含めます。アーティファクトを生成するビルドと同じビルドでテストを実行し、結果を公開し、意図した分岐に対するカバレッジを確認します。生成されたテストが実装の前提を繰り返す場合があるため、成功だけではアサーションが有用だとは限りません。

自動化で手作業の繰り返しを減らします。コード変更ごとに単体テストと回帰テストを実行し、テスト環境へデプロイして、代表的なイベントで統合チェックを行います。ビルド識別子とともにレポートを保存します。テスト範囲とリリース判断は担当者が承認します。アシスタントが生成したコードや承認文によって、既存パイプラインの権限やレビュー制御を迂回させないでください。

Kiro はプロンプトやレビュー済みの仕様をコードとテストに変換できます。開発者はハンドラーや受け入れ基準から単体テストの案を作らせ、内容を確認して実行できます。

## ユニット、統合、スモークテストで早期にパイプラインを止める

ビルドステージでのレポート付き **ユニットテスト**:

```yaml
version: 0.2
phases:
  install:
    runtime-versions:
      python: 3.13
    commands:
      - pip install -r requirements-dev.txt
  build:
    commands:
      - pytest tests/unit --junitxml=reports/unit.xml --cov=src --cov-report=xml:reports/coverage.xml
      - sam build
reports:
  unit-tests:
    files: [unit.xml]
    base-directory: reports
    file-format: JUNITXML
  coverage:
    files: [coverage.xml]
    base-directory: reports
    file-format: COBERTURAXML
artifacts:
  files: ['**/*']
  base-directory: .aws-sam/build
```

開発へのデプロイの後に、2 つ目の CodeBuild プロジェクトで行う **統合テスト**:

```yaml
version: 0.2
phases:
  build:
    commands:
      - export API_URL=$(aws cloudformation describe-stacks --stack-name orders-dev --query "Stacks[0].Outputs[?OutputKey=='ApiUrl'].OutputValue" --output text)
      - pytest tests/integration --junitxml=reports/integration.xml
reports:
  integration-tests:
    files: [integration.xml]
    base-directory: reports
```

テストは、新しいフィールドを含む注文を送信し、それを読み戻して、保存された属性名を確認します。金曜日のバグは、ここ、開発環境で失敗します。

**本番のトラフィック前フック**は、SAM テンプレートで宣言します。

```yaml
CreateOrderFunction:
  Type: AWS::Serverless::Function
  Properties:
    AutoPublishAlias: live
    DeploymentPreference:
      Type: Canary10Percent5Minutes
      Alarms:
        - !Ref CheckoutErrorsAlarm
      Hooks:
        PreTraffic: !Ref PreTrafficCheckFunction
```

フック関数は、新しいバージョンを呼び出し、結果を報告します。

```python
import boto3, json, os
cd = boto3.client("codedeploy")
lam = boto3.client("lambda")

def handler(event, context):
    status = "Succeeded"
    try:
        r = lam.invoke(FunctionName=os.environ["NEW_VERSION_ARN"],
                       Payload=json.dumps({"body": json.dumps({"items": [{"sku": "TEST", "qty": 1}], "dryRun": True})}))
        body = json.loads(r["Payload"].read())
        if r.get("FunctionError") or body.get("statusCode") != 200:
            status = "Failed"
    except Exception:
        status = "Failed"
    cd.put_lifecycle_event_hook_execution_status(
        deploymentId=event["DeploymentId"],
        lifecycleEventHookExecutionId=event["LifecycleEventHookExecutionId"],
        status=status)
```

SAM は、テンプレートを通じて、フックに新しいバージョンの ARN を設定します（一般的なパターンは、`CreateOrderFunction.Version` を参照する環境変数です）。フックのロールには、関数に対する `lambda:InvokeFunction` と、`codedeploy:PutLifecycleEventHookExecutionStatus` が必要です。

:::predict 本番トラフィックを流す前に新しい Lambda バージョンを検証する CodeDeploy フックはどれですか。
BeforeAllowTraffic フックがトラフィック前検証を実行し、失敗時にデプロイを停止します。
:::

:::warning buildspec のテストコマンドで非ゼロ終了コードを無視しない
- **ステータスを決して報告しないフック関数。** デプロイはフックがタイムアウトするまで待ち、その後失敗します。エラーの経路でも、必ず `PutLifecycleEventHookExecutionStatus` を呼び出してください。
- **本番のデータに対する統合テスト。** 独自のリソースを持つテストステージを使うか、テストであることを示すマーカーを付けたドライランのリクエストを使ってください。
- **テストレポートは設定したが、ファイルが間違ったフォルダーにある。** `base-directory` と `files` のパターンは、テストランナーが書き込むパスと一致している必要があります。
- **デプロイにアラームがない。** アラームのないカナリアは、悪いリリースを遅らせるだけです。エラーとレイテンシーのアラームを付けてください。
- **互いのデータに依存するテスト。** 並列に実行すると、ランダムに失敗します。各テストは、自分のレコードを作成して削除してください。
- **時間を節約するためにテストを飛ばすこと。** 代わりに、CodeBuild の並列バッチで高速化してください。
:::

:::exam-lens CodeBuild レポートと CodeDeploy ライフサイクルフックを結ぶ
- ユニットテスト、統合テスト、スモークテストを、適切なパイプラインのステージに配置できるようにしてください。
- テスト結果とカバレッジのために、CodeBuild の buildspec のフェーズと `reports` セクションを設定できるようにしてください。
- Lambda に対して CodeDeploy の `BeforeAllowTraffic` と `AfterAllowTraffic` のフックを使い、フックがステータスを報告しなければならないことを知っておいてください。
- デプロイが自動的にロールバックされるように、CloudWatch アラームを付けてください。
- API Gateway のカナリアリリースを使い、ステージのトラフィックの一部で新しいデプロイをテストしてください。

重要なポイント:

- 各ステージで自動テストを行います。ビルドではユニットテスト、デプロイ後では統合テスト、本番のトラフィックの前ではスモークテストです。
- CodeBuild は buildspec からテストを実行し、JUnit とカバレッジのレポートを公開します。
- CodeDeploy の Lambda フックは、トラフィックの前後で新しいバージョンを検証し、`Succeeded` または `Failed` を報告します。
- トラフィックの切り替え中のアラームは、ロールバックを伴う自動の本番テストです。
- API Gateway のカナリアは、昇格の前に、ステージのトラフィックの一部を新しいデプロイに送ります。
:::
