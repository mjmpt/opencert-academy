---
id: dbmlp-l-2.1b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.1
lang: ja
title: ガバナンスされたライフサイクル段階でモデルコードを昇格する
summary: 開発、ステージング、本番の責任を分け、モデルバージョンと検証ゲートで昇格を制御します。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
  title: MLOps workflows on Databricks
  checked: '2026-12-19'
  expect:
  - development
  - staging
  - production
- url: https://docs.databricks.com/aws/en/machine-learning/manage-model-lifecycle/
  title: Manage model lifecycle in Unity Catalog
  checked: '2026-12-19'
  expect:
  - model version
  - Unity Catalog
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
決済会社で新しい不正モデルがOffline評価に合格しました。エンジニアは、承認されたコード、特徴量、モデルバージョンを特定できる状態で本番へ移行したいと考えています。現在はNotebookをコピーし、本番Endpointを手動編集しています。ML責任者は監査可能で再現できるライフサイクル段階と昇格経路を定義する必要があります。
:::

## 知っておくべきこと

### 開発、ステージング、本番を分ける

開発ではデータサイエンティストが特徴量を調べ候補モデルを学習します。常に管理環境とは限らず、権限に応じて開発または承認済み本番データを使う場合があります。成果物はレビュー可能なコードと候補証拠であり、後でNotebookを再実行するという口約束ではありません。

ステージングは本番に近い環境でプロジェクトコードと連携をテストします。一時モデルとTable用のUnity Catalog資産を用意します。単体テストは関数を検査します。統合テストは特徴量、学習、推論、監視、サービング部品の接続を検査します。テスト後にステージング資産を削除しても、テスト結果とリリース証拠は保持できます。

本番にはより厳しいアクセス、変更制御が必要です。本番Jobは承認コード、既知依存関係、ガバナンス対象データを使います。デプロイ処理でソースバージョン、Target Workspace、Resource構成を明示します。通常リリース経路外の手動変更で稼働環境がソース定義からずれ、次のデプロイで上書きまたは再現不能になる場合があります。

### PipelineでコードとモデルArtifactのどちらを昇格するか決める

Databricksはコードとモデルのライフサイクル責任を説明しています。多くのMLOpsワークフローではコードを環境間で昇格し、本番データ、構成を使って移行先環境でモデルを学習します。これによりレビュー済みコードで作ったモデルを本番で使い、データアクセスも簡潔になる場合があります。学習済みモデルArtifactを環境間で昇格する方式もあります。学習が高コストの場合や、テスト済みの完全同一Artifactが必要な厳格な再現性要件に適します。

方式によって運用上の意味が異なります。コード昇格では、本番最終学習Runのデータや時期がステージングモデルと異なる場合があります。Artifact昇格では検証済みModel Byteを保てますが、本番依存関係、権限、データと互換性が必要です。「同一Artifact」「本番データ再学習」「ガバナンス付きの中間策」の何を不変条件にするか定めます。どのモデルを実際にデプロイしたか記録せずに両方式を混在させないでください。

Unity Catalog Model Registryはガバナンス対象モデルバージョンとライフサイクルMetadataを提供します。登録Model Versionは具体的Artifactと関連情報を識別します。`Champion`や`Challenger`などのAliasで選択状態を示せますが、Aliasは品質評価そのものではありません。検証Pipelineは候補が必要条件に合格した後だけAliasを割り当て、移動します。

### 明示的な検証、デプロイゲートを作る

モデル検証では必須Metadata、Signature、入力形式、権限、評価Metric、選択Sliceを確認できます。必要項目はユースケースのリスクによります。Regulated Decisionならコンプライアンス検査や人口統計、製品Slice別性能が必要かもしれません。消費者推薦なら品質とEndpointコストが中心です。結果を見た後で受入規則を変えて低品質を正当化しないよう、候補実行前に基準を決めます。

Deploymentでは検証済み候補の昇格、現行モデルとの比較、Serving Infrastructure作成を実施できます。Pipelineは学習段階から曖昧さのないModel URIまたはVersionを受け取ります。可変Notebook状態や暗黙の「latest」モデル名に依存しないでください。Registration APIがModel Versionを返したら、検証、デプロイへ同じVersionを渡し、全段階で同じ候補を扱います。

デプロイと推論は別のライフサイクル責任です。Deployment PipelineはEndpointとTrafficを構成します。Inference Pipelineは入力を送り予測を記録します。Batch JobがEndpointとは異なる古いモデルVersionでスコアリングを続ける場合があります。各経路のVersionを記録しRelease同期方法を計画します。Rollback時に、どの旧Version、Traffic構成、Feature定義を組み合わせるか把握します。

### 遷移ごとに証拠を保持する

モデルVersionまたは作成RunへソースCommit、学習データ期間、Feature定義、Metric、検証Statusを添付します。Releaseを誰がいつ承認したか監査記録を残します。CI/CD Pipelineで検証失敗時や手動承認が必要な時にレビュー担当者へ通知できます。ゲート失敗時は昇格を停止し、次候補を黙って選ばず行動可能な証拠を出します。

組織に応じて開発、ステージング、本番のCatalogまたはSchemaを分けます。Resource名とアクセス制御で境界を明確にします。本番WorkflowのService PrincipalにはFeature読取、モデル登録またはLoad、Endpoint更新に必要なGrantだけを与えます。開発者の広い権限でテストすると本番権限不足が隠れます。

| ライフサイクル段階 | 主な責任 | 典型的証拠 |
|---|---|---|
| 開発 | Experiment、Pipelineコード作成 | MLflow Run、ソースCommit、候補Metric |
| ステージング | 本番相当環境で統合Releaseを検査 | 単体、統合テスト、一時資産 |
| 検証 | 特定候補の昇格可否を判断 | Version URI、Schema検査、Metric、Slice結果 |
| 本番デプロイ | Job、Endpoint、承認Versionを構成 | Deployment記録、モデルVersion、Traffic設定 |
| 監視 | 品質、Drift、サービス障害を検出 | Inference Table、Monitor Metric、Alert |

## 実務での動作

不正対策チームは開発Catalogで候補を作りVersion URIを生成します。ステージングPipelineはそのURIを正確にLoadし、入力Signature、代表Holdout Score、Serving IDのFeature依存読取権限を確認します。Release段階では検査合格後に候補を昇格します。本番デプロイは選択VersionとEndpoint構成を記録します。

```text
開発環境で学習
  -> 候補モデルの URI を記録
  -> ステージング環境でその URI を検証
  -> 承認後、本番環境に登録または昇格
  -> 記録したバージョンをデプロイ
  -> 推論とエンドポイントの動作を監視
```

コード昇格を選ぶ場合も、比較、検証用にステージング候補を記録し、本番学習コードを承認済み本番入力で実行します。本番Artifact Versionを別に記録します。Release記録に本番で再学習したことを記し、監査担当者がデプロイByteをステージングと完全同一と誤解しないようにします。

:::predict 開発とステージングはどちらも成功しましたが、ステージングジョブで検証したモデル URI は `models:/risk/42` です。別の実行でエイリアスが変更された後、本番タスクは `Champion` を解決します。誤った置き換えを防ぐ制御は何ですか？
テスト済みモデル URI または明示的なバージョンをリリースワークフローに渡し、本番操作が同じ承認済み候補に解決されることを確認します。意図的な再学習は、独自の系譜と検証証拠を持つ別個の本番成果物として記録します。
:::

### ステージをまたいで候補 ID を保持する

リリース記録では、レビュー済みコードとそのコードが生成したモデル成果物を区別します。エイリアスだけを渡すパイプラインでは、ステージングと本番の間で別バージョンに入れ替わることがあります。正確な URI、カタログとモデル名、バージョン、生成実行、コミットを昇格判断の入力として記録します。各段階で解決済み ID を報告し、レビュー担当者が検証に合格した候補と登録またはデプロイされる候補を比較できるようにします。

成果物を昇格する方針なら、ステージング検証は後にデプロイするものと同じ成果物に適用します。コードを昇格する方針では、本番で新しい成果物を学習することがありますが、新バージョンとして明示し、サービング前に本番ポリシーに従って評価します。どちらの方式でも環境設定と権限を明示します。ステージングでは、幅広い本番書き込み権限を付与せずに関連統合動作を試します。ステージングエンドポイントの成功は任意の本番バージョンを許可するものではなく、記録された候補と契約に対する証拠です。証拠が一致しなければ移行を止め、ID 不一致を解消してゲートを再実行します。都合のよいエイリアスを同一性の証明として扱いません。

```oca-lab
{
  "id": "dbmlp-21b-promotion-identity",
  "type": "branch",
  "title": "昇格後も承認済みモデル ID を維持する",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "ステージングでは `models:/risk/42` を検証しましたが、本番タスクが受け付けるのは `Champion` エイリアスだけです。デプロイを許可する前に、リリース責任者は何をすべきですか？",
      "choices": [
        {
          "label": "テスト済み URI または明示的バージョンをワークフローに渡し、本番候補の解決結果を確認する。",
          "verdict": "best",
          "outcome": "リリースゲートで、デプロイ対象とステージング合格候補を比較できます。",
          "explain": "明示的な ID により、検証証拠をデプロイ対象に適用できます。",
          "next": "gate"
        },
        {
          "label": "ステージング中に一度エイリアスを解決し、本番前に変更されないとみなす。",
          "verdict": "avoid",
          "outcome": "後からエイリアスが更新され、未テストのモデルが本番に指定される可能性があります。",
          "explain": "エイリアスは変更可能な参照であり、それだけでは候補 ID を保てません。"
        }
      ]
    },
    "gate": {
      "prompt": "正確なバージョンは一致しますが、ステージングレポートに特徴量スキーマの検証がありません。変更で特徴量列の型が変わりました。適切な次の手順は何ですか？",
      "choices": [
        {
          "label": "昇格を止め、変更された特徴量の契約チェックを追加して、関連するステージングゲートを再実行する。",
          "verdict": "best",
          "outcome": "本番変更前に不足していたリスク証拠をテストできます。",
          "explain": "列の型変更は検索とモデル署名の互換性の両方に影響することがあります。"
        },
        {
          "label": "候補バージョンは不変なので、そのまま進める。",
          "verdict": "avoid",
          "outcome": "ID は確定していますが、変更された契約は未テストです。",
          "explain": "正確な成果物参照があっても、挙動変更のゲート検証は必要です。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **本番Catalogを試験場所にする。** 一時ステージング資産を隔離し、本番書込みを制限します。
- **Versionなしに「latest」を昇格する。** Task間で候補URIまたはVersionを明示します。
- **Model Aliasを検証済み状態とみなす。** Metric、形式、ポリシー検査後にAliasを変更します。
- **コード昇格とArtifact昇格を混同する。** 本番で再学習するかテスト済みArtifactをデプロイするか記録します。
- **開発者Workspaceだけでテストする。** ステージング、本番IDで権限と動作を確認します。
- **BatchとEndpointのVersionが違う可能性を忘れる。** 各Inference経路を記録、監視します。
:::

:::exam-lens 試験での着眼点
- 開発、ステージング、検証、デプロイ、監視の責任を対応付けます。
- コード昇格とモデルArtifact昇格を比較します。
- Unity CatalogのModel VersionとAliasが表すものを特定します。
- 不適格候補を停止する検証ゲートを設計します。
- Pipeline段階間で明示的Model Versionを渡し、本番挙動を記録します。
:::

## まとめ

- 開発、ステージング、本番には異なるデータ、アクセス、運用制御があります。
- コード昇格とArtifact昇格は、同一Byteと本番データ再学習の異なる要件に応えます。
- Unity Catalog Model VersionとAliasはID、来歴、選択状態を管理しますが品質を証明しません。
- 明示的な検証ゲートとVersion URIで不適格候補の昇格を防ぎます。
- 各推論経路、Release遷移、Rollback構成の証拠を保持します。
