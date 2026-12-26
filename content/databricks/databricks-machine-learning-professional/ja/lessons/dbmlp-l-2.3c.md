---
id: dbmlp-l-2.3c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.3
lang: ja
title: bundle configuration と環境 secret を分離する
summary: Bundle target と variable を使って環境間で一貫した ML resource を配備し、credential はcommitしません。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/dev-tools/bundles/variables
  title: Bundle variables
  checked: '2026-12-19'
  expect:
  - variables
  - targets
- url: https://docs.databricks.com/aws/en/dev-tools/bundles/deployment-modes
  title: Bundle deployment modes
  checked: '2026-12-19'
  expect:
  - development mode
  - production mode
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
ML platform team が同じ scoring workflow を development、staging、production に配備しています。developer が production workspace URL と endpoint 名を local configuration file にコピーし、誤って commit しました。チームは重複した設定を Declarative Automation Bundle target に置き換え、secret を承認済みの credential system に保管し、各環境で確認可能な deployment plan を追加します。
:::

## What you need to know

### Bundle は resource を code として記述する

Databricks Declarative Automation Bundles は project source と resource 定義をまとめ、validation、deployment、実行に利用します。bundle には job、model serving endpoint、experiment など、対応する resource を定義できます。source control に設定を置くと、記録されていない console 操作の列より、意図する deployment をレビューし再現しやすくなります。

Target により、1つの bundle で複数の deployment 環境を表現できます。development target は developer の workspace path と development mode を使い、production target は本番固有の resource 値や deployment 動作を設定できます。可能な範囲で共通の resource 構造を1か所に保ち、差分を明示します。workspace ごとに bundle directory 全体を複製すると、定義が時間とともに食い違います。

Variable には target ごとに異なる catalog、schema、endpoint 名、workspace-relative path などの設定値を保持できます。名前を明確にし、すべての target で安全な場合に限り default を指定します。target を選ばない local deployment で production catalog が default にならないようにします。適用前に解決後の値を確認します。

### Credential は configuration と別に管理する

Workspace host と authentication は通常の model parameter ではありません。developer の設定済み profile や automation の承認済み service identity など、deployment context に対応した Databricks authentication mechanism を使用します。token、client secret、private key、password を bundle YAML、repository file、notebook、build log に書き込まないでください。名前に secret と付く variable でも、自動的に secret として扱われるわけではありません。

resource を配備する identity と、配備済み job を実行する identity は異なる場合があります。deployer には bundle resource の作成・更新権限が必要です。job または serving identity には、実行時に model artifact、feature table、必要な secret を読む権限が必要です。deployer に広い権限を与えても、runtime access が正しくなるとは限りません。各 identity を実際に使う段階で検証します。

非secretの値は明示し、secret の参照は承認済みの secret mechanism で解決させます。rendered configuration と log を確認し、credential の値が露出していないことを確かめます。process listing や build log に残る可能性がある場合、command-line argument で secret を渡さないでください。実行環境に対応した platform credential provider を使います。

### Deployment mode と state を慎重に扱う

Development mode と production mode は異なる workflow に対応します。Development mode は developer ごとの deployment を分離し、反復作業を支援できます。Production mode は統制された安定 resource を対象とします。target の mode は resource の命名や管理方法に影響するため、既存の production workspace に適用する前に挙動を確認します。

Bundle は deployment state を保持し、project が管理する resource の識別に役立てます。設定から resource を削除すると、lifecycle 上の影響が生じることがあります。破壊的変更を適用する前に deployment plan と state 変更を確認します。production update は code review と release identity を使います。validation command の成功は、resource が配備済みであることや deployment が成功したことを意味しません。

| 設定項目 | バンドルのターゲットまたは変数 | 認証情報の管理システム |
|---|---|---|
| Catalog と schema | はい、環境別の値 | いいえ |
| Endpoint または job 名 | はい、resource 定義または variable | いいえ |
| Workspace host | target context または対応 profile | secret 値ではない |
| Access token | bundle に平文で記載しない | はい、承認済み identity provider |
| Runtime secret | 対応する secret scope を参照 | はい、管理された secret store |

## How it works in practice

project は共通の model serving resource と staging、production の target を定義します。Target 固有の variable で適切な catalog、schema、endpoint 名を選択します。CI identity は対応する mechanism で authentication します。Bundle を validate した後、予想外の resource 置換や削除がないか deployment plan をレビューします。承認された release job だけが production target を適用します。

```yaml
bundle:
  name: churn-model-release

variables:
  catalog:
    description: Catalog used by the target environment
  endpoint_name:
    description: Serving endpoint for this target

targets:
  staging:
    mode: development
    default: true
    variables:
      catalog: ml_staging
      endpoint_name: churn-staging
  production:
    mode: production
    variables:
      catalog: ml_prod
      endpoint_name: churn-prod
```

この excerpt は target ごとの非secret configuration を示します。Bundle schema と対応 field は更新されることがあるため、現在の schema に照らして project を validate します。identity はこの file の外で設定します。runtime secret は variable に値をコピーせず、対応する secret mechanism で参照します。

production deployment 前に reviewer は target、解決済み resource 名、workspace identity、permission、予定変更を確認します。pipeline は非対話型の release identity を使い、credential を含めずに deployment log を保管します。deployment 後、endpoint または job が存在し、意図した model version を参照することを確認します。さらに runtime test で、別の実行 identity が必要な data と secret にアクセスできることを検証します。

deployment が失敗したら、operator は再試行前に選択した target と失敗箇所を記録します。configuration validation error なら source を修正して再レビューします。authentication error なら設定済み identity と workspace access を調べます。runtime access error なら release identity の権限を広げるのではなく、job identity の grant を調べます。この区別で修正を失敗段階に限定できます。各環境の解決済み非secret値を release record に残します。この記録により、どの catalog、schema、endpoint 名に model を配備したかを説明し、意図した configuration への rollback を支援できます。

### ケース例: 設定と認証情報を分離する

CI 実行は bundle を解析できても、ワークスペースへの接続時に失敗することがあります。レビュー済み変更ではターゲットホストは正しいものの、保護された CI ID に必要なワークスペースアクセスがなく、ジョブは認証できません。対応担当者はコマンド、選択ターゲット、認証方式、プリンシパル ID、失敗段階を確認します。トークンを表示したり個人認証情報をリポジトリへ追加したりしません。構成には意図したワークスペースとリソースを記載し、認証は対応する保護機構から提供します。

ID を確認したら、宣言済みリソースの検証とデプロイに必要な権限だけを持つか調べます。広範な管理者 ID は不足するリソース許可を隠し、ワークフロー誤りの影響も大きくします。最初は非本番ターゲットで検証し、意図した experiment、モデル、エンドポイント参照が解決することを確認してから計画を適用します。デプロイで状態差異が報告されたら、宣言 bundle と現在のワークスペースリソースを比較し、場外編集かソース変更かを特定します。近道として状態削除やデプロイモード変更をしません。

安全な復旧では、bundle リビジョン、ターゲット、プリンシパル、検証出力を一緒に保持します。認証情報がローテーションしたら、承認手順で保護された CI 設定を更新し再検証します。未対応リソースプロパティやワークスペース状態との差異がある場合はソース定義を修正し、diff をレビューします。その後、意図したターゲットへデプロイし、結果のリソース状態を確認します。これで秘密を露出したり手動変更を隠したりせず、宣言構成、ID、適用リソースの追跡可能な連鎖を維持できます。

:::predict CI は bundle を解析し、意図したステージングホストを解決しましたが、設定済み自動化プリンシパルでワークスペース認証に失敗します。bundle を変える前に何を調べるべきですか？
選択ターゲット、対応認証方式、実効プリンシパル、保護された CI 認証設定、必要かつ範囲を絞ったワークスペース権限を確認します。認証情報をソースに含めず、認証または認可の失敗をリソース構成の不具合と区別します。
:::

:::warning よくある落とし穴
- **token を bundle configuration にcommitする。** credential は対応する identity と secret system で管理します。
- **production 値を default にする。** production target は明示的に選択させます。
- **workspace ごとに bundle 全体を複製する。** resource 定義を共有し、必要な差分を分離します。
- **deployer access と runtime access を混同する。** 各 identity を使用 resource に対して個別にテストします。
- **resource 変更を確認せず production plan を適用する。** deployment 前に解決済み plan を調べます。
- **validation を deployment とみなす。** Validation は configuration を確認し、deployment が workspace resource を変更します。
:::

:::exam-lens 試験のポイント
- Bundle target と variable が環境別 deployment をどう支援するか説明する。
- resource configuration と authentication credential を分ける。
- development と production の deployment 動作を区別する。
- deploy 時と runtime の permission を分けて特定する。
- production update の適用前に target と変更内容を確認する。
:::

## Summary

- Bundle は ML resource と workflow をレビュー可能な project configuration として定義します。
- Target は resource 定義全体を複製せずに環境差分を表します。
- Variable は configuration 用であり、平文 credential 用ではありません。
- Deployment identity と runtime identity には別の permission が必要です。
- production target を適用する前に validate してレビューします。
