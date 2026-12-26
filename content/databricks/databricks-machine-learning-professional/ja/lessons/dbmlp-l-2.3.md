---
id: dbmlp-l-2.3
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.3
lang: ja
title: Declarative Automation Bundlesで再現可能なML環境を定義する
summary: ML Job、Experiment、登録モデル、Serving Endpointを環境間でバージョン管理したリソースとして扱います。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/dev-tools/bundles
  title: What are Declarative Automation Bundles?
  checked: '2026-12-19'
  expect:
  - Declarative Automation Bundles
  - MLflow Experiments
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-bundles
  title: Deploy a serving endpoint with Declarative Automation Bundles
  checked: '2026-12-19'
  expect:
  - databricks bundle deploy
  - model_serving_endpoints
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-stacks
  title: 'MLOps Stacks: model development process as code'
  checked: '2026-12-19'
  expect:
  - source-controlled repository
  - development, staging, and production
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
医療分析チームは開発、テスト、本番のWorkspaceを分けています。エンジニアは各Workspaceで学習Job、MLflow Experiment、登録モデル、Serving Endpointを手作業で作成します。Endpoint設定が環境間でずれ、昇格先のCatalogを間違えることもあります。プラットフォーム責任者は、コードレビューで確認でき、デプロイシステムが各環境に適用できる再現可能なプロジェクト定義を求めています。
:::

## 知っておくべきこと

### 環境もプロジェクトの一部として扱う

MLプロジェクトにはPython学習コード以外にも、特徴量計算Job、モデル評価Task、MLflow Experiment、登録モデル、Serving Endpoint、権限、環境別設定が含まれます。これらの資産が手作業で作ったWorkspaceオブジェクトにしか存在しなければ、ソースリポジトリーにデプロイ状態を完全に記述できません。Workspaceを後から再作成する際に推測が必要になります。

Declarative Automation Bundlesは、旧名Databricks Asset Bundlesです。プロジェクトのソースファイルとDatabricksリソースをバージョン管理ディレクトリーで一緒に定義します。`databricks.yml`にBundleとTargetを記述します。リソース定義にはJobs、Pipelines、Model Serving Endpoint、MLflow Experiment、登録モデルを含められます。Bundleをデプロイ処理に一貫した入力として渡せるため、コード変更とともにリソース変更もレビュー可能です。

Bundleはセキュリティレビューではなく、構成の正しさを保証するものでもありません。アクセス、コンピュート選択、データ場所、サービスID、本番制御を引き続き確認します。Bundleは設定を可視化し再現可能にします。CIで宣言構成を検証、デプロイし、レビュー担当者は本番Workspaceに到達する前に変更内容を確認できます。

### Targetで環境を表現する

TargetはBundleを開発、ステージング、本番などの環境に対応付けます。Workspace Hostを選び、環境間で異なる値を定義できます。開発用Catalogで実験し、本番用Catalogで稼働モデルを管理する場合も、同じレビュー済みリソース構造を用い、デプロイ時に正しいTarget値を解決します。

環境差分を明示します。TargetではWorkspace Path、Catalog名、Endpointのモデルバージョン、その他対応プロパティに変数や上書き値を設定できます。Bundle全体を環境ごとに別ディレクトリーへ複製しないでください。構成のずれを招きます。一方、Workspace境界ごとに異なるリソースが必要なら、全環境に同じ値を強制しません。明示的Targetを使う単一コードベースなら比較、運用しやすくなります。

本番デプロイでは、必要最小限の権限だけを持つ自動化IDを使います。開発には開発者の対話IDが有用ですが、本番更新の唯一の手段にしません。環境資格情報は対応する認証方式と保護されたCI構成に置き、ソースファイルに含めないでください。コミットするBundleでは秘密情報を埋め込まず、参照だけを記述します。

### ML資産とリソース依存関係を定義する

Experiment Resourceは、プロジェクトデプロイに含める安定したTracking先を提供します。登録モデルResourceは適切なCatalogとSchema内のガバナンス対象モデルIDを宣言します。Serving Endpoint Resourceはデプロイする推論口とモデル構成を記述します。Jobsでモデルを学習、検証し、出力を後続Taskに渡せます。Resource参照と依存関係は意図した順序を表す必要があります。

モデルEndpointには、Serving対象Entityとトラフィック構成を宣言できます。Endpointがモデルを提供する前にモデル名とバージョンが必要です。学習Jobが新バージョンを作る場合があります。リリース処理でバージョン選択方法を決め、そのEndpoint構成をデプロイします。宣言Endpointファイルは望ましい状態を示します。各デプロイはファイルの構成を適用し、Bundle外の手作業変更を戻す可能性があります。

BundleがEndpoint構成を管理した後は、場当たり的なクリックで変更しないでください。手作業変更を加えると正本が2つになります。緊急変更を行った場合は記録し、次のデプロイ前にバージョン管理ファイルへ反映します。Bundleデプロイが宣言済みResource構成全体を置き換える場合があるため、差分を慎重にレビューします。

### CLIで検証してデプロイする

Databricks CLIには、TargetへBundleを検証、デプロイするコマンドがあります。検証はデプロイ前に構成問題を検出します。デプロイは選択TargetのBundleリソースをアップロードし、適用します。CIでは必ず環境を明示します。特に本番と開発でWorkspace Profileが違う場合は重要です。

検証はモデルの統計品質をテストせず、Servingリクエストが動くことも証明しません。CLIとWorkspaceコンテキストに対してBundle構成を確認します。続いて特徴量アクセス、モデル読み込み、リクエストスキーマ、Endpoint準備状況、監視をテストします。Bundleリビジョン、Target、モデルバージョン、テスト結果を関連付けたデプロイ記録を保存します。

| Resource | Bundleでの役割 | 環境固有の判断 |
|---|---|---|
| MLflow Experiment | 安定したTracking先 | プロジェクトPathまたはWorkspace Experiment名 |
| 登録モデル | ガバナンス対象モデルID | 各環境のCatalogとSchema |
| 学習Job | 特徴量、学習、検証の再現可能な処理 | コンピュート、データ、実行ID |
| Serving Endpoint | 推論構成 | Workspace、モデルバージョン、負荷、トラフィック経路 |
| Bundle Target | デプロイ環境の選択 | Workspace Hostと承認済み変数上書き |

## 実務での動作

チームはGitにプロジェクトを保存します。Bundleは学習Job、MLflow Experiment、ガバナンスCatalog下の登録モデル、Serving Endpointを定義します。開発と本番Targetは異なるWorkspace HostとモデルCatalogを参照します。Endpointテンプレートでは選択モデルバージョンに変数を使い、開発向けの既定値とレビュー済み本番上書き値を設定します。

```yaml
bundle:
  name: claims-model

targets:
  dev:
    default: true
    mode: development
    workspace:
      host: https://dev-workspace.example
  prod:
    mode: production
    workspace:
      host: https://prod-workspace.example

resources:
  model_serving_endpoints:
    claims_endpoint:
      name: claims-risk
      config:
        served_entities:
          - name: claims-risk-v1
            entity_name: main.ml.claims_risk
            entity_version: '1'
            workload_size: Small
            scale_to_zero_enabled: true
        traffic_config:
          routes:
            - served_entity_name: claims-risk-v1
              traffic_percentage: 100
```

ここに示す値は構成例にすぎません。実プロジェクトでは、環境に適したWorkspace、Catalog、モデルバージョン、負荷サイズ、IDを選びます。CIではPull Request時に単体テストとBundle検証を実施します。承認済みMergeでステージングへデプロイし、統合テストでJobとEndpointを検証します。その後、リリース承認を得て、本番Targetでレビュー済み構成をデプロイします。

```sh
databricks bundle validate -t dev
databricks bundle deploy -t dev
```

デプロイ後、チームはEndpointが提供するモデルバージョンを確認し、テスト要求を送り、予測形状を検証します。デプロイ出力と現行Bundleリビジョンを保存します。Rollbackでは、正常確認済みのBundle構成またはモデルバージョンをレビュー済み手順で再デプロイします。リネージをインシデント調査に使えるよう、Endpointが戻ったように見せる目的で登録モデルバージョンを削除しません。

レビュー担当者が登録モデルの場所を変更したり、新バージョンへのトラフィックを増やしたりする差分を見ると、変更内容がソース管理上で明らかになります。プラットフォームIDでデプロイします。アナリストにはモデル結果とEndpoint状態を読み取れる権限を与え、本番書き込み全般を許可しません。これによりリソース作成を再現可能にし、人間によるリリース判断も監査可能になります。

### ケース例: 解決されたデプロイ先を確認する

リリース候補は pull request 内の bundle 検証に合格しましたが、ステージングデプロイでは本番ワークスペースのホストが報告されます。YAML は解析でき、CLI も成功終了するため、運用担当者は構文検証を宛先の証明とみなさず、実効ターゲットを調べる必要があります。コマンドの明示ターゲット、`databricks.yml` のターゲット定義、対応する変数上書き、認証済みプロファイル、検証出力のホストを照合します。ソースリビジョンと解決済みワークスペース ID をリリースチケットに記録します。不一致があればデプロイ前に停止し、リリース責任者にターゲットまたは保護された CI 設定の修正を依頼します。

ホストがステージングと一致した後、レビュー担当者はターゲットのカタログ、スキーマ、run-as ID、モデルバージョン、エンドポイント名も適切か確認します。開発にあるモデルバージョンがステージングにあるとは限らず、エンドポイント定義が有効でもサービング ID に特徴量テーブルの読み取り権限があるとは限りません。検証後、ステージングでモデル読み込み、要求スキーマ、エンドポイント準備状態、合成予測を統合チェックします。全工程で正確なレビュー済み bundle リビジョンを使用します。デプロイ後の UI 手動編集は記録し、次のデプロイ前にソースと整合させます。bundle が宣言された望ましい状態だからです。

リリース記録には、コミット、明示ターゲット、解決済みワークスペースホスト、ID、モデルバージョン、検証出力、デプロイ後チェックを残し、操作を再現できるようにします。承認値と異なるものがあれば不一致を解消するまで本番変更を行いません。開発と本番で似た名前のカタログやエンドポイントを使う場合は特に重要です。コマンド成功は CLI が検証を実行した証拠であり、意図した環境を選んだ証拠やモデルが利用者に適している証拠ではありません。

:::predict pull request は `databricks bundle validate` に合格しましたが、解決済みホストは本番ワークスペースを指し、リリースチケットには staging とあります。デプロイ前に運用担当者は何を確認すべきですか？
チケットと照らし、明示 CLI ターゲット、解決済みターゲット設定と上書き、認証済みプロファイル、報告されたワークスペースホストを確認します。意図したステージング ID とリソース値が一貫して解決するまでデプロイを停止します。構文成功だけでは正しい宛先を確認できません。
:::

:::warning よくある落とし穴
- **BundleをJobファイルだけとして扱う。** プロジェクトとともに移行する対応ML Resourceを含めます。
- **環境ごとに無関係なコピーを保守する。** 明示的Targetと制御された上書きで構成差異を減らします。
- **Bundle YAMLに資格情報を含める。** 秘密情報には保護された認証と環境構成を使います。
- **デプロイ後にEndpointを手動編集する。** 緊急変更を次のデプロイ前にソースへ反映します。
- **検証成功がモデル品質の証明だと思う。** 構成検証後にモデル確認と統合テストを実施します。
- **Targetを明示せずデプロイする。** 意図したWorkspaceを選び、リリースログ内のTargetを確認します。
:::

:::exam-lens 試験での着眼点
- BundleがコードとResource定義をパッケージ化し、再現可能なデプロイを行う方法を説明します。
- Experiment、登録モデル、Serving Endpointがデプロイ可能なResourceであると認識します。
- Targetで同一プロジェクトを異なるWorkspace環境向けに構成します。
- Bundleデプロイが宣言構成を適用し、手動変更を上書きする場合があると理解します。
- Bundle検証とモデル評価、Serving統合テストを区別します。
:::

## まとめ

- Declarative Automation Bundlesはプロジェクトコードと対応Databricks Resourceを一緒に記述します。
- TargetがWorkspaceと環境固有設定を解決します。
- MLflow Experiment、登録モデル、Jobs、Serving Endpointをコード管理できます。
- CLI検証とデプロイでリリースを再現可能にしますが、モデル品質は検証しません。
- Bundle管理対象への手動変更は後続デプロイで上書きされる可能性があります。
- 本番リリースではTarget、Bundleリビジョン、モデルバージョン、検証証拠を関連付けます。
