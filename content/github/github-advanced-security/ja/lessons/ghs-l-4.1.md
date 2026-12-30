---
id: ghs-l-4.1
exam: github-advanced-security
lang: ja
title: "ネイティブ CodeQL とサードパーティ SARIF コードスキャンの選定"
summary: "GitHub CodeQL のセマンティック解析とサードパーティ製静的解析ツールを比較し、GitHub Code Security の制限内で相互運用可能な SARIF 2.1.0 取り込みパイプラインを設計します。"
---

:::brief マルチスキャナー統合監査
あるフィンテックのプラットフォームエンジニアリングチームは、マイクロサービスのモノレポ全体で 3 つの異なるセキュリティツールを運用しています。Java と TypeScript サービスには CodeQL、コンテナと Terraform の設定ミスには Trivy、社内 API のカスタムガードレールには Semgrep を使用しています。開発者は外部 CI ログに埋もれた検出結果を見落としがちで、セキュリティレビュー担当者もプルリクエストでのリグレッションを一元的に追跡する手段がありませんでした。3 つすべての出力を SARIF 経由で GitHub Code Security に統合することで、各アナライザーの強みを活かしたまま、レビュー担当者に単一の統合アラートフィードを提供できます。
:::

## ネイティブ CodeQL 解析とサードパーティスキャナー

GitHub Code Security は、静的コードスキャンにおいて相互補完的な 2 つのモデルをサポートしています。1 つは **CodeQL** を用いたネイティブ解析、もう 1 つは Static Analysis Results Interchange Format (**SARIF**) を介した**サードパーティ静的解析ツール**の結果取り込みです。どちらを選択するかは、成果物の種類、対応言語、解析の深さ、および運用コストによって決まります。

CodeQL はソースコードをデータとして扱います。正規表現で生のテキストを走査するのではなく、プログラムの抽象構文木 (AST)、制御フローグラフ、型階層、およびデータフロー関係を含む中間リレーショナル **データベース** を抽出します。次に、宣言型 **QL** 言語で記述されたクエリがそのデータベースを走査し、信頼できないユーザー入力を **ソース** (HTTP リクエストパラメーターなど) から関数境界を越えて危険な **シンク** (SQL 実行呼び出しやシェル起動など) まで追跡します。このセマンティックなアプローチにより、パターンマッチングリンターでは見逃される複数ファイル間のインジェクション、関数をまたぐデシリアライゼーション、パストラバーサルの欠陥を検出できます。さらに、経路上のサニタイザーが検出された場合は無効なアラートを抑制するため、誤検知も低く抑えられます。

サードパーティツールは、CodeQL の言語やドメインの対象範囲外を補完します。Checkov や tfsec などの Infrastructure-as-Code (IaC) スキャナーは、Terraform、Bicep、Kubernetes マニフェストを評価します。Trivy などのコンテナイメージスキャナーは、OS パッケージや Dockerfile のディレクティブをチェックします。Semgrep などの軽量ルールエンジンは、バイナリをコンパイルせずに組織固有のコーディング規約を数秒で強制できます。これらのツールは GitHub Actions または外部 CI ランナー内で実行し、その SARIF 出力を CodeQL アラートと並べてリポジトリの **Security** タブへ直接アップロードできます。

| 機能 | ネイティブ CodeQL | サードパーティ SARIF スキャナー |
|---|---|---|
| **解析モデル** | セマンティックリレーショナルデータベースと手続き間データフロー | ベンダーにより異なる (AST パターン、正規表現、IaC グラフ、コンテナレイヤー) |
| **対応ターゲット** | C/C++、C#、Go、Java、Kotlin、JavaScript、TypeScript、Python、Ruby、Swift、GitHub Actions | IaC (Terraform、Kubernetes)、コンテナ、未対応言語 (PHP、Scala、Elixir) |
| **Autofix サポート** | CodeQL アラートで Copilot Autofix および Agentic Autofix に対応 | GitHub Autofix は生成されない (サードパーティの修正メタデータがある場合はそれに依存) |
| **セットアップパス** | Default setup (ワークフロー不要) または Advanced setup (`github/codeql-action`) | `upload-sarif` または REST API を呼び出す Actions ワークフローや外部 CI |
| **アラート UI 統合** | 完全なデータフローパス、PR アノテーション、Security Overview | PR アノテーション、Security Overview、アラートライフサイクル追跡 |

:::exam-lens GH-500 における適切なアナライザーの選定
試験のシナリオでは、対象技術と解析要件が組み合わされて出題されることがよくあります。コンパイル済みの Java または C# サービス全体で手続き間テイント追跡が必要な場合は **CodeQL** を選択します。Terraform プラン、Dockerfile、または PHP のような未対応言語をスキャンしつつ、すべてのアラートを GitHub Security タブに集約したい場合は、**SARIF 2.1.0 をエクスポートするサードパーティツール** を選択します。
:::

## SARIF 2.1.0 相互運用性の仕組み

SARIF (Static Analysis Results Interchange Format) は、ツールとプラットフォーム間で静的解析の検出結果を交換するために設計された OASIS 標準 JSON スキーマです。GitHub Code Security は **SARIF バージョン 2.1.0** ファイルを取り込みます。ワークフローが SARIF ドキュメントをアップロードすると、GitHub は各 run を解析し、ルールを登録し、ファイルの場所をリポジトリのコミットとプルリクエストの差分にマッピングして、インラインのプルリクエストコメント付きでアラートを表示します。

GitHub コードスキャン向けの有効な SARIF ファイルは、`runs` 配列を中心としています。各 run オブジェクトには次の 2 つの重要なセクションが含まれます。

1. **`tool.driver`**: スキャナー名、セマンティックバージョン、および `rules` 配列を識別します。各ルールには `id`、`shortDescription`、`fullDescription`、`help`、および `properties` を定義します。`properties` には、`security-severity` (`0.0` から `10.0` までの数値スコアで Critical、High、Medium、Low の重大度ラベルを算出するために使用) や `tags` (`external/cwe/cwe-089` などの CWE 識別子を含む) などが含まれます。
2. **`results`**: `ruleId`、任意の `level` (`error`、`warning`、`note`)、`message`、`locations` (リポジトリルートからの相対ファイル `uri` と `region` の行および列番号)、データフローステップ用の任意の `codeFlows`、およびアラート ID 追跡用の `partialFingerprints` を参照する個別の検出結果を一覧表示します。

```json
{
  "$schema": "https://json.schemastore.org/sarif-2.1.0.json",
  "version": "2.1.0",
  "runs": [
    {
      "tool": {
        "driver": {
          "name": "InternalPolicyScanner",
          "semanticVersion": "2.4.0",
          "rules": [
            {
              "id": "IAC-014",
              "shortDescription": { "text": "Public S3 bucket ACL configured" },
              "help": { "text": "Set bucket ACL to private and block public access." },
              "properties": {
                "tags": ["security", "external/cwe/cwe-284"],
                "security-severity": "8.2"
              }
            }
          ]
        }
      },
      "results": [
        {
          "ruleId": "IAC-014",
          "level": "error",
          "message": { "text": "Bucket analytics-raw grants public read access." },
          "locations": [
            {
              "physicalLocation": {
                "artifactLocation": { "uri": "infra/storage.tf", "uriBaseId": "%SRCROOT%" },
                "region": { "startLine": 18, "startColumn": 3 }
              }
            }
          ],
          "partialFingerprints": {
            "primaryLocationLineHash": "9e4a1c7f20b3d112:1"
          }
        }
      ]
    }
  ]
}
```

コミット間でのアラートの安定性は、**`partialFingerprints`** と **`automationDetails.id`** (または `github/codeql-action/upload-sarif` の `category` 入力) の 2 つのフィールドによって制御されます。安定したフィンガープリントがない場合、GitHub は行ベースのハッシュ計算を試みるため、ファイル内の無関係な行が移動した際に重複アラートや孤立アラートが発生する可能性があります。決定論的な `partialFingerprints` マップを指定しておけば、開発者が脆弱な関数を 20 行下に移動しても、GitHub は既存のオープンアラートを閉じて新規アラートを開くのではなく、既存アラートを更新します。

同様に、一意の **`category`** (`run.automationDetails.id` にマッピングされる) を設定することで、同じコミット内の別のスキャナーや別のコンポーネントが生成したアラートを別のツールのアップロードが上書きするのを防ぎます。2 つのアップロードが同じコミット SHA、ref、および category を共有する場合、GitHub は後のアップロードをその category の置き換えとして扱い、含まれていないアラートを `fixed` としてマークします。モノレポで `main` に対して Trivy と Checkov の両方を実行する場合は、`trivy-container` や `checkov-terraform` のように個別の category を割り当てて、互いの検出結果を消さないようにします。

:::warning category の衝突によるアラートの消失
同じブランチで複数の SARIF アップロードを、個別の `category` 値 (または `automationDetails.id` 値) なしで実行すると、新しいアップロードごとにデフォルト category の前回の解析結果が上書きされます。その結果、リポジトリに根本的な欠陥が残っているにもかかわらず、最初のツールからのアラートが突然 `fixed` と表示されてしまいます。
:::

## 強制される SARIF アップロード制限と切り捨て動作

GitHub は、プルリクエストチェックの応答性を維持し、ストレージの枯渇を防ぐために、SARIF 取り込みに対して厳格なサイズおよびボリューム制限を適用しています。ノイジーなサードパーティスキャナーを統合する際には、どの制限がハードアップロード拒否を引き起こし、どの制限がサイレントな切り捨てを引き起こすかを理解することが重要です。

| SARIF プロパティ | ハード制限またはソフト制限 | 上限超過時の動作 |
|---|---|---|
| **Gzip 圧縮後ファイルサイズ** | 最大 10 MB | Payload Too Large エラーでアップロード拒否 |
| **1 SARIF ファイルあたりの run 数** | 最大 20 run | アップロード拒否 |
| **1 run あたりのルール数** | 最大 25,000 ルール | アップロード拒否 |
| **1 run あたりの検出結果数** | 25,000 件まで許可、上位 5,000 件を保存 | 重大度順で上位 5,000 件に切り捨て |
| **1 検出結果あたりのロケーション数** | 1,000 件まで許可、上位 100 件を保存 | 上位 100 件に切り捨て |
| **1 検出結果あたりのスレッドフローロケーション数** | 10,000 件まで許可、上位 1,000 件を保存 | 上位 1,000 件に切り捨て |

**gzip 圧縮後 10 MB** と **保存上限 5,000 件** の違いに注目してください。生の SARIF JSON ファイルが 45 MB あっても、`gzip` で圧縮すれば 5 MB 未満に収まり転送制限を通過することがよくありますが、カスタムスクリプトから非圧縮でアップロードすると即座に失敗します。逆に、レガシーコードベースの初回スキャンで 1 つの run に 8,400 件の検出結果が生成された場合、GitHub はアップロード自体 (25,000 件まで) は受け入れますが、重大度で並べ替えた **上位 5,000 件** のみを保存し、ワークフロー実行と解析ステータスに警告を出力します。

:::predict 確認前に予測してみましょう: Checkov ワークフローが、1 つの run に 7,200 件の結果を含む 4.2 MB (gzip 圧縮済み) の SARIF ファイルをアップロードし、すべての結果に `security-severity` プロパティが設定されていません。このアップロードは失敗しますか、完全に成功しますか、それとも切り捨てられて成功しますか。
このアップロードは **切り捨てられて成功します**。gzip 圧縮後 4.2 MB は 10 MB のハード制限未満であり、7,200 件の結果は 1 run あたり 25,000 件のハード制限未満であるため、GitHub はペイロードを受け入れ、上位 **5,000 件** の結果を保持し、残りの 2,200 件を破棄します。ルールに `security-severity` プロパティを追加することで重要な検出結果が切り捨て後も確実に残るようにするか、ディレクトリと category ごとにスキャンを分割して各 run を 5,000 件未満に抑えます。
:::

## GitHub Actions からのサードパーティ SARIF アップロード

GitHub Actions では、サードパーティツールがビルドステップ中に `.sarif` ファイルを出力し、`github/codeql-action/upload-sarif@v3` に渡します。このジョブには `security-events: write` 権限 (さらにコードをチェックアウトするための `contents: read`、プライベートリポジトリでワークフロー成果物を参照する場合は `actions: read`) が必要です。

```yaml
name: Third-party IaC scan
on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  terraform-scan:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      security-events: write
    steps:
      - name: Checkout code
        uses: actions/checkout@v4

      - name: Run Trivy config scan
        uses: aquasecurity/trivy-action@0.28.0
        with:
          scan-type: config
          scan-ref: infra/
          format: sarif
          output: trivy-iac.sarif
        continue-on-error: true

      - name: Upload SARIF results
        uses: github/codeql-action/upload-sarif@v3
        with:
          sarif_file: trivy-iac.sarif
          category: trivy-iac
```

スキャナーステップに `continue-on-error: true` を設定しておくと、`upload-sarif` が Security タブに検出結果を公開する前に非ゼロの終了コードでジョブが中断されるのを防げます。その後、強制適用は個々の YAML ファイル内のアドホックな終了コードではなく、GitHub の **code scanning protection rulesets** を通じて一元的に制御します。

冒頭のフィンテックのモノレポ監査に立ち返ると、プラットフォームチームは Java と TypeScript のセマンティックデータフロー解析に **CodeQL** を維持し、**Trivy** (`category: trivy-iac`) と **Semgrep** (`category: semgrep-guardrails`) の結果を決定論的な `partialFingerprints` 付きの SARIF 2.1.0 としてエクスポートし、カスタムルールに `security-severity` マッピングを適用することで、すべてのアラートをリポジトリの Security タブおよび Security Overview に一貫して表示できるようになります。
