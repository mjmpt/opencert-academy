---
id: dbmlp-l-2.3b
exam: databricks-machine-learning-professional
lang: ja
title: Bundle TargetとRelease変数を構成する
summary: Bundle Targetと変数で、隔離ML Workspace間のJobs、Experiment、Model、Endpointを一貫してデプロイします。
---

## シナリオ

データサイエンスチームは開発Workspaceに学習Job、MLflow Experiment、登録モデル、Serving Endpointを持っています。運用担当者は各リソースをステージング、本番に手動で再作成します。構成がずれ、ある環境だけモデル更新でEndpointが変更されました。プラットフォームエンジニアはプロジェクトを一度定義し、デプロイ時に環境固有値を制御する必要があります。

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

## よくある落とし穴

- **Bundle管理EndpointをUIのみで編集する。** 次のDeployでソース構成に戻る場合があります。
- **TargetをレビューせずDeployする。** 誤Targetで本番Resourceを予期せず変更する可能性があります。
- **全Targetで同じCatalogを共有する。** ステージングテストが本番Data、Modelを汚染することがあります。
- **解決Versionを記録せず変更可能Aliasに依存する。** 後日のDeployで別Artifactになる場合があります。
- **ValidationをAccess Testとして扱う。** 各Workspaceで実Model、Feature権限を確認します。
- **本番自動化に開発者IDを使う。** Scopeを絞った制御Service IDを利用します。

## 試験での着眼点

- Bundle構成に含めるDatabricks Resourceを特定します。
- 共有プロジェクト定義とTarget固有値を分けます。
- Target、Variableで環境とModel Versionを制御します。
- Bundle外の変更がソースとの差異になる理由を説明します。
- Release検証にステージング統合と本番ID確認を含めます。

## まとめ

- BundleはMLコードとResourceをソース管理されたプロジェクトとして定義します。
- TargetはWorkspaceと環境固有設定を選びます。
- VariableでEndpoint定義を複製せずModel Versionを選択できます。
- Bundle管理Resourceはソース経由で変更し再Deployします。
- Target WorkspaceでResource構成と実行時アクセスを検証します。
- ソースRevision、Target、解決Version、Deploy結果を記録します。
