---
id: dbmlp-l-2.3b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.3
lang: ja
title: Bundle TargetとRelease変数を構成する
summary: Bundle Targetと変数で、隔離ML Workspace間のJobs、Experiment、Model、Endpointを一貫してデプロイします。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/dev-tools/bundles
  title: What are Declarative Automation Bundles?
  checked: '2026-12-19'
  expect:
  - Databricks resources
  - jobs and pipelines as source files
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-bundles
  title: Deploy a serving endpoint with Declarative Automation Bundles
  checked: '2026-12-19'
  expect:
  - bundle deploy
  - --target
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
データサイエンスチームは開発Workspaceに学習Job、MLflow Experiment、登録モデル、Serving Endpointを持っています。運用担当者は各リソースをステージング、本番に手動で再作成します。構成がずれ、ある環境だけモデル更新でEndpointが変更されました。プラットフォームエンジニアはプロジェクトを一度定義し、デプロイ時に環境固有値を制御する必要があります。
:::

## 知っておくべきこと

### プロジェクトをBundleとして記述する

Declarative Automation Bundlesは、プロジェクトのソースファイル、設定、Databricks Resourceをバージョン管理構成で定義します。BundleにはNotebookやPythonソース、Job定義、Pipeline、Experiment、登録モデル、Model Serving Endpointを含められます。コードと一緒に構成をレビューし、環境Targetへまとめてデプロイします。

これによりリソース管理方法が変わります。担当者は引き続きUIでEndpointを調べられますが、Bundle外の変更は次回Deployで上書きされる場合があります。ResourceをBundle管理するとチームで合意している場合、正本を一元化できます。緊急手動変更をした場合、後からソース定義にも記録し構成差異を残しません。

Bundle設定では共有プロジェクト構造とTarget固有設定を分けます。共有定義はJob Task、Endpoint Resource、Experiment、Model参照などを記述します。TargetはWorkspace Host、Catalog、Schema、Run-as ID、Deployment Modeなど環境固有値を定めます。変数を使うとデプロイ時にモデルバージョンなどを渡せます。レビューが別構成として必要な根本的挙動差を変数で隠さないでください。

### Targetで環境を隔離する

開発、ステージング、本番Targetは意図したWorkspaceとData Assetを指します。開発Deployが本番Catalogに誤書込みしないようにします。環境が分かるResource名と権限を使います。ステージングTargetでは統合テスト向けの一時Catalogや小さなコンピュートを使う場合があります。本番は承認済みの制御IDとLive Workload構成を使います。

Target選択はDeploy Commandの一部です。同じソースを使っていても`dev`へのDeployと`prod`へのDeployは異なる操作です。デプロイ前に選択Targetへ解決された構成をレビューします。ValidationでResource変更前に設定欠落や無効参照を検出します。YAML解析成功だけではTarget Workspace権限や参照モデルの存在を証明しません。

Databricks CLIでBundleをDeploy、Validateし状態を確認できます。CLI Versionと認証方式をRelease Workflowで管理します。共有本番Pipelineでは開発者個人TokenではなくTargetに適切なIDを使います。そのIDには必要なWorkspace Resourceだけの権限を割り当てます。

### 定義を複製せずモデルVersionを管理する

Endpoint Resourceは登録モデルとVersionを参照できます。ステージングと本番で異なるVersionを使うならTarget別変数または承認済みRelease Parameterで渡します。Endpoint定義を再利用しながら選択Artifactを明示し、各TargetでDeployしたVersionを記録できます。

Releaseで完全なArtifactが必要なら、Productionを暗黙にAliasへ向けないでください。Aliasは承認後に動き、後のDeployが別Versionを解決する場合があります。再現性が必要なら明示VersionをDeployするか、解決済みModel IDを記録します。変更可能Aliasはライフサイクル状態に便利ですが、Bundleと運用担当者間で一貫した意味を定義します。

同じ原則をCatalogとSchemaにも使います。環境別に名称を変えながらResource構造を維持できます。明示的設計が必要としない限り、ステージングと本番でOutput Tableを共有しません。一時テストデータを隔離し、Resource名とWorkspaceを使い回して本番Endpointを上書きしないようにします。

### Releaseをプロジェクト全体として検証する

Deploy前にBundle ValidationとTargetを確認します。次にData、Model、Experiment、Endpoint Resourceへのアクセスを確認します。BundleでEndpointを作成できても、Package依存関係やUnity Catalog Grantが不足してモデルをLoadできない場合があります。Resource定義だけでなく、ステージングの実Workloadを統合検査します。

Deploy後にEndpoint状態、Model Version、Job Run、Output Pathを確認します。BundleソースRevisionとTargetを記録します。EndpointをUIから変えると後続Bundle Deployがソース定義へ戻す可能性があります。Bundleをソース変更して再Deployし、レビュー済み状態を稼働Resourceに一致させます。

| Bundleの考慮事項 | 共有構成 | Target固有値 |
|---|---|---|
| Workspace | Resource構造 | Workspace Host、Deployment Mode |
| Data | Table、Feature参照 | 各環境のCatalog、Schema |
| Model | Endpoint Resource定義 | 登録Model Version |
| Identity | Run-as項目の形式 | 環境Service Principal |
| Compute | JobまたはEndpoint Resource種別 | Workspaceが許可するサイズ、Policy |

## 実務での動作

チームは1つのServing Endpoint Resourceを定義し、TargetごとにWorkspace、Catalog、Schema、承認Model Versionを設定します。開発Deployは反復向けの小さいモデルVersionを使います。本番DeployにはRelease承認済みVersionを明示して渡します。どちらのTargetを更新する前にもソース変更をレビューします。

```bash
databricks bundle validate --target dev
databricks bundle deploy --target dev --var model_version=12

# After staging validation and release approval:
databricks bundle validate --target prod
databricks bundle deploy --target prod --var model_version=12
```

Release LogにはCommit、Target、解決済みModel Version、Endpoint状態を記録します。ステージングDeploy後、合成要求でEndpointをQueryします。本番前にTargetが本番Catalogを参照することとDeploy IDがModel、必須Feature Tableを読めることを確認します。

### ケース例: テスト済みモデルバージョンをリリースに結び付ける

ステージングエンドポイントはモデルバージョン 12 で正常で、リリースチケットも本番向けにバージョン 12 を承認しています。昇格前にノートブック実行がバージョン 13 を登録し、変更可能なエイリアスが新バージョンへ移りました。bundle ターゲットは不変バージョンではなくエイリアスを解決します。そのため検証成功だけでは本番がどの成果物を読み込むか分かりません。運用担当者はターゲット設定、登録済みモデル履歴、承認記録、エンドポイントリソースで解決済みモデル ID を確認します。リリースにバージョン 12 が必要なら、bundle または承認済みリリースパラメーターで明示的に解決し、本番ターゲットを再検証します。

チームはステージング受け入れに合格したものと同じレビュー済みソースリビジョンとモデルバージョンを昇格します。変更適用前に本番ワークスペース、カタログとスキーマ、デプロイ ID、エンドポイント名、解決済みのサービングモデルを確認します。デプロイ後はエンドポイント状態とサービングバージョンを検査し、合成要求を送って応答形状を確認します。記録にはコミット、ターゲット、解決バージョン、検証結果、デプロイ結果、テスト要求の結果を含めます。緊急 UI 編集でエンドポイントが変わった場合は変更を記録し、次のリリース前に bundle 定義を更新して、ソースと実行時状態が競合する基準にならないようにします。

この証拠でリソース設定と成果物承認を分けられます。エンドポイントが正常でも未承認バージョンを提供していることがあり、登録済みバージョンも必要な受け入れ検査に合格したとは限りません。ターゲット名やエイリアスだけでは成果物 ID を確定できません。正確なソースリビジョンと解決済みモデルバージョンがレビュー済みリリース証拠と一致するときだけ、デプロイ判断を正当化できます。

:::predict ステージングはモデルバージョン 12 で受け入れに合格しましたが、本番前に変更可能なエイリアスがバージョン 13 に移り、bundle はそのエイリアスを参照しています。昇格前に何を検証すべきですか？
本番ターゲットの正確なモデル ID を解決して記録し、承認済みバージョン 12 とステージングでテストした bundle リビジョンに一致することを確認します。その後ターゲットを検証し、デプロイ後にサービングバージョンを確認します。エイリアス名だけでは読み込まれる成果物は特定できません。
:::

```oca-lab
{
  "id": "dbmlp-2-3b-version-promotion",
  "type": "branch",
  "title": "レビュー済み bundle バージョンを昇格する",
  "start": "candidate",
  "nodes": {
    "candidate": {
      "prompt": "ステージングはモデルバージョン 12 で合格しましたが、本番 bundle の変更可能なエイリアスは現在バージョン 13 を指します。リリース責任者が最初にすべきことは何ですか？",
      "choices": [
        {
          "label": "エンドポイントは検証済みなのでエイリアスをデプロイする。",
          "verdict": "avoid",
          "outcome": "未承認または未テストの成果物が本番に入る可能性があります。",
          "explain": "ターゲット検証で変更可能エイリアスは固定されません。デプロイ前に解決成果物をリリースチケットと一致させる必要があります。"
        },
        {
          "label": "昇格を止め、本番ターゲットを承認済みモデルバージョンとレビュー済みソースリビジョンに解決する。",
          "verdict": "best",
          "outcome": "リリース候補を明示的かつレビュー可能な成果物証拠に結び付けられます。",
          "explain": "承認ではバージョン 12 とステージングでテストしたリビジョンが対象です。両方を確認すれば、エイリアス変更による候補のすり替えを防げます。",
          "next": "verify"
        }
      ]
    },
    "verify": {
      "prompt": "ターゲットは明示的にバージョン 12 と承認済みコミットへ解決されます。昇格確認を完了するにはどの証拠が必要ですか？",
      "choices": [
        {
          "label": "明示ターゲットをデプロイし、ワークスペース、エンドポイント状態、サービングバージョン、合成応答を検証する。",
          "verdict": "best",
          "outcome": "デプロイ済みリソースと成果物を承認済みリリースに照合できます。",
          "explain": "デプロイ後証拠で、エンドポイントが実際に提供するモデルと要求経路の応答を確認できます。"
        },
        {
          "label": "CLI コマンドが成功終了したことだけを記録する。",
          "verdict": "avoid",
          "outcome": "実効宛先やサービング成果物が記録に残りません。",
          "explain": "コマンド状態だけでは、ワークスペース、エンドポイント状態、モデルバージョン、要求動作を確認できません。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **Bundle管理EndpointをUIのみで編集する。** 次のDeployでソース構成に戻る場合があります。
- **TargetをレビューせずDeployする。** 誤Targetで本番Resourceを予期せず変更する可能性があります。
- **全Targetで同じCatalogを共有する。** ステージングテストが本番Data、Modelを汚染することがあります。
- **解決Versionを記録せず変更可能Aliasに依存する。** 後日のDeployで別Artifactになる場合があります。
- **ValidationをAccess Testとして扱う。** 各Workspaceで実Model、Feature権限を確認します。
- **本番自動化に開発者IDを使う。** Scopeを絞った制御Service IDを利用します。
:::

:::exam-lens 試験での着眼点
- Bundle構成に含めるDatabricks Resourceを特定します。
- 共有プロジェクト定義とTarget固有値を分けます。
- Target、Variableで環境とModel Versionを制御します。
- Bundle外の変更がソースとの差異になる理由を説明します。
- Release検証にステージング統合と本番ID確認を含めます。
:::

## まとめ

- BundleはMLコードとResourceをソース管理されたプロジェクトとして定義します。
- TargetはWorkspaceと環境固有設定を選びます。
- VariableでEndpoint定義を複製せずModel Versionを選択できます。
- Bundle管理Resourceはソース経由で変更し再Deployします。
- Target WorkspaceでResource構成と実行時アクセスを検証します。
- ソースRevision、Target、解決Version、Deploy結果を記録します。
