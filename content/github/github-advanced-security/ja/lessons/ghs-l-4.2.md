---
id: ghs-l-4.2
exam: github-advanced-security
lang: ja
title: "GitHub Actions および外部 CI での Code Security の有効化"
summary: "Default setup、高度な GitHub Actions ワークフロー、および外部 CI からの SARIF アップロードを使い分け、Code Security に必要なトークン権限を構成します。"
---

:::brief 混在する CI 環境全体でのコードスキャン標準化
ある小売企業のエンジニアリンググループは、GitHub Enterprise Cloud 上で 180 個のリポジトリを管理しています。およそ 140 個のマイクロサービスは GitHub Actions 上で直接ビルドされ、25 個のレガシー C# サービスは GitHub Actions 内でカスタムビルドステップを必要とし、15 個の規制対象決済サービスは今四半期中に Actions ランナーへ移行できない隔離された Jenkins クラスタ内で依然としてコンパイルされています。セキュリティチームは、単一の画一的なビルドパイプラインを強制することなく、3 つのグループすべてで CodeQL カバレッジを確保する必要があります。
:::

## Default setup、Advanced setup、および外部 CI の比較

GitHub Code Security には、CodeQL 解析のための 3 つのデプロイパスが用意されています。**Default setup**、コミットされたワークフローファイルを使う **Advanced setup**、およびスタンドアロン CodeQL CLI を使う **外部 CI** です。適切なモデルの選択は、リポジトリの言語要件、ビルドの複雑さ、および GitHub Actions でビルドをホストできるかどうかによって決まります。

**Default setup** は、ワークフローファイル不要の最速オプションです。リポジトリの **Settings > Code security** (または組織レベルでの一括設定) から有効にすると、GitHub はリポジトリ内のサポート対象言語を自動検出し、クエリスート (`default` または `security-extended`) を選択して、必要に応じてスレットモデルを有効化し、`.github/workflows/*.yml` ファイルを追加することなく GitHub Actions 上で CodeQL 解析を実行します。コンパイル言語については、サポートされている言語 (C/C++、C#、Java、Rust) で Default setup が `build-mode: none` を使用するため、カスタムビルドスクリプトを必要としません。GitHub は基盤となる CodeQL エンジンを自動更新し、コードベースに新しい言語が追加された際にも追従します。

**Advanced setup** は、`.github/workflows/codeql.yml` を生成してリポジトリにコミットします。カスタムビルドコマンド、ビルドモードが混在するマトリックス構成、カスタム `.ql` クエリパック、`paths-ignore` フィルター、特定のランナーラベル (`runs-on: [self-hosted, linux]` など)、またはサードパーティの SARIF アップロードが必要な場合は、必ず Advanced setup を使用してください。同じリポジトリで Default setup と高度な CodeQL Actions ワークフローを同時に実行することはできません。Advanced setup を有効にすると、CodeQL の Default setup は無効になります。

**外部 CI** は、スタンドアロン **CodeQL CLI** (リリースバンドルとしてダウンロード、または Jenkins、Azure Pipelines、CircleCI、GitLab CI エージェントに事前インストール) を使用してローカルでデータベースを構築し、解析を実行し、得られた SARIF ファイルを HTTPS 経由で GitHub へアップロードします。このパスでは、既存のオンプレミスツールチェーン、専用ハードウェアランナー、エアギャップ環境のアーティファクトミラーを維持したまま、アラートを GitHub に集約できます。

| デプロイオプション | リポジトリ内のワークフローファイル | ビルドのカスタマイズ | ランナーの場所 | 主なユースケース |
|---|---|---|---|---|
| **Default setup** | なし (GitHub が管理) | クエリスート (`default` / `security-extended`) と言語の切り替えのみ | GitHub ホストまたは構成済み組織ランナー | 標準リポジトリへの迅速な展開 |
| **Advanced setup** | あり (`.github/workflows/codeql.yml`) | YAML の完全制御、カスタムビルドステップ、カスタムパック、サードパーティ SARIF | GitHub Actions (`ubuntu-latest`、セルフホスト) | 複雑なビルド、カスタムクエリ、モノレポの category 分割 |
| **外部 CI** | Jenkins / Azure DevOps などで管理 | `codeql` CLI によるネイティブ CI パイプラインの完全制御 | 外部 CI エージェント | GitHub Actions 外の規制対象またはレガシービルドファーム |

:::exam-lens Default setup と Advanced setup の判断基準
GH-500 では、**Default setup** を除外する 3 つの手がかりに注目してください。ビルド時のカスタムコンパイルフラグやプライベートアーティファクトレジストリ認証、カスタム CodeQL クエリまたは `.github/codeql/codeql-config.yml` ファイル、そしてデフォルト以外のスキャン頻度やパス除外です。これらのいずれかが必要な場合は **Advanced setup** (または CodeQL CLI を使用する外部 CI) が必要になります。
:::

## 高度な CodeQL Actions ワークフローの構造

高度な CodeQL ワークフローは、1 つのジョブ内で主に 3 つのステージを実行します。リポジトリのチェックアウトとツール初期化、ソース抽出またはコンパイル、そしてデータベース解析と SARIF アップロードです。

```yaml
name: "CodeQL"

on:
  push:
    branches: ["main"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "30 2 * * 1"

jobs:
  analyze:
    name: Analyze (${{ matrix.language }})
    runs-on: ubuntu-latest
    permissions:
      actions: read
      contents: read
      security-events: write

    strategy:
      fail-fast: false
      matrix:
        include:
          - language: javascript-typescript
            build-mode: none

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Initialize CodeQL
        uses: github/codeql-action/init@v3
        with:
          languages: ${{ matrix.language }}
          build-mode: ${{ matrix.build-mode }}

      - name: Perform CodeQL Analysis
        uses: github/codeql-action/analyze@v3
        with:
          category: "/language:${{ matrix.language }}"
```

ワークフローまたはジョブレベルの **`permissions`** ブロックに十分注意してください。リポジトリでデフォルトの `GITHUB_TOKEN` を読み取り専用権限に制限している場合 (標準的なセキュリティ強化ベースライン)、次の権限を明示的に付与しないと CodeQL ジョブはアップロード時に失敗します。

- **`security-events: write`**: SARIF 解析結果をリポジトリの Code Security アラートストアへアップロードするために必要です。
- **`contents: read`**: プライベートリポジトリまたは内部リポジトリで `actions/checkout` がソースファイルを読み取るために必要です。
- **`actions: read`**: プライベートリポジトリで `github/codeql-action/init` がワークフローの状態を確認し構成詳細を取得するために必要です。

:::warning フォークからのプルリクエストにおける最小権限トークン
パブリックの **フォーク** から作成されたプルリクエストは読み取り専用の `GITHUB_TOKEN` で実行され、アップストリームリポジトリの `security-events` へ書き込むことはできません。GitHub は信頼できない PR ブランチに書き込みトークンを付与することなくフォークベースの PR 解析を安全に処理します。信頼できないチェックアウトと `pull_request_target` を組み合わせてこの境界をバイパスしないでください。リポジトリシークレットと書き込みトークンが任意のフォークコードに露出する恐れがあります。
:::

ブラウザ上のワークベンチで、不完全な CodeQL ワークフローファイルを修正する演習を行いましょう。

```oca-lab
{
  "id": "ghs-l-4-2-workflow-yaml",
  "type": "code",
  "lang": "yaml",
  "file": ".github/workflows/codeql.yml",
  "title": "codeql.yml の権限と CodeQL アクションを修正する",
  "prompt": "analyze ジョブに security-events: write 権限を付与し、python 向けに github/codeql-action/init@v3 で CodeQL を初期化し、github/codeql-action/analyze@v3 で解析を完了するようにワークフローを更新してください。",
  "trademark": "GitHub ドキュメントに基づくブラウザシミュレーション。GitHub、CodeQL、および GitHub Advanced Security は GitHub, Inc. の商標です。OpenCert Academy は GitHub と提携しておらず、承認も受けていません。",
  "starter": "name: CodeQL\non:\n  push:\n    branches: [main]\njobs:\n  analyze:\n    runs-on: ubuntu-latest\n    permissions:\n      contents: read\n      security-events: TODO\n    steps:\n      - uses: actions/checkout@v4\n      - name: Initialize CodeQL\n        uses: TODO_INIT\n        with:\n          languages: python\n      - name: Perform CodeQL Analysis\n        uses: TODO_ANALYZE\n",
  "hint": "TODO を write に、TODO_INIT を github/codeql-action/init@v3 に、TODO_ANALYZE を github/codeql-action/analyze@v3 に置き換えてください。",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "すべての TODO プレースホルダーを有効な権限とアクション参照に置き換えてください。"
    }
  ],
  "tests": [
    {
      "name": "security-events: write 権限が付与されている",
      "mustMatch": "^\\s+security-events:\\s*write\\s*$",
      "okMsg": "ジョブトークンで SARIF 結果を GitHub Code Security へアップロードできます。",
      "failMsg": "permissions 配下に security-events: write を設定してください。"
    },
    {
      "name": "init@v3 で CodeQL を初期化している",
      "mustMatch": "^\\s+uses:\\s*github/codeql-action/init@v3\\s*$",
      "okMsg": "CodeQL 初期化ステップが構成されました。",
      "failMsg": "Initialize CodeQL ステップに uses: github/codeql-action/init@v3 を設定してください。"
    },
    {
      "name": "analyze@v3 でデータベースを解析している",
      "mustMatch": "^\\s+uses:\\s*github/codeql-action/analyze@v3\\s*$",
      "okMsg": "CodeQL 解析および SARIF アップロードステップが構成されました。",
      "failMsg": "Perform CodeQL Analysis ステップに uses: github/codeql-action/analyze@v3 を設定してください。"
    }
  ]
}
```

## CodeQL CLI を使った外部 CI システムの統合

ビルドが Jenkins、Azure Pipelines、またはオンプレミスのビルドサーバー内で実行される場合は、GitHub Actions ラッパーの代わりに **CodeQL CLI** (`codeql`) を使用します。この CLI は Actions ワークフローとまったく同じ 3 つのフェーズに対応しています。

1. **データベースの作成 (`codeql database create`)**: インタープリター言語 (`python`、`javascript-typescript`、`ruby`) ではビルドコマンドは不要です。コンパイル言語では、CodeQL がコンパイラ呼び出しを追跡できるように、ネイティブビルドスクリプトをラップする `--command` を渡します。
2. **データベースの解析 (`codeql database analyze`)**: 対象のクエリスート (`codeql/java-queries:codeql-suites/java-security-extended.qls` など) を実行し、`--format=sarif-latest` を出力します。
3. **SARIF のアップロード (`codeql github upload-results`)**: `security_events` スコープを持つ GitHub App インストールトークンまたは個人用アクセストークン (fine-grained token の場合は `code-scanning` 書き込み権限) で認証し、正確な `--commit`、`--ref`、および `--repository` メタデータを渡します。

```bash
# 1. 外部の Maven ビルドを実行しながら CodeQL データベースを作成する
codeql database create codeql-db-java \
  --language=java-kotlin \
  --source-root=. \
  --command="mvn clean package -DskipTests"

# 2. データベースを解析して SARIF 2.1.0 ファイルを書き出す
codeql database analyze codeql-db-java \
  codeql/java-queries:codeql-suites/java-security-extended.qls \
  --format=sarif-latest \
  --output=java-results.sarif

# 3. 結果を GitHub Code Security へアップロードする
codeql github upload-results \
  --repository=retail-org/payments-core \
  --ref="refs/heads/main" \
  --commit="$(git rev-parse HEAD)" \
  --sarif=java-results.sarif \
  --github-auth-stdin < /run/secrets/ghas-token
```

`--github-auth-stdin` を渡すことで、認証情報をプロセスのコマンドラインや Jenkins のコンソールログから排除できます。また、アラートがプルリクエストの差分に正確にマッピングされるように、`--ref` の値は GitHub が期待する厳密な Git ref 形式 (ブランチプッシュの場合は `refs/heads/<branch>`、プルリクエスト検証の場合は `refs/pull/<pr_number>/merge`) と一致させる必要があります。

:::predict 確認前に予測してみましょう: Jenkins パイプラインが `main` をターゲットとするプルリクエストブランチをローカルでビルドし、`--ref=refs/pull/412/merge` ではなく `--ref=refs/heads/feature/checkout` を指定して `codeql github upload-results` を実行しました。アラートはどこに表示されますか。
アラートは PR #412 の **プルリクエストチェック** としてではなく、`feature/checkout` ブランチに対して記録されます。外部 CI システムからプルリクエストのアノテーションを表示し PR ステータスチェックをトリガーするには、GitHub が評価するコミット SHA に一致する `refs/pull/<number>/merge` (またはプルリクエスト解析用に構成された PR ヘッド ref) に対して結果をアップロードします。
:::

冒頭の小売エンジニアリンググループに立ち返ると、チームは 140 個の標準マイクロサービスに **Default setup** を数分で有効化し、25 個のカスタム C# サービスには `security-events: write` を備えた **Advanced setup** の `.github/workflows/codeql.yml` ファイルをコミットし、15 個の規制対象決済サービスについては Jenkins で **CodeQL CLI** を実行して `codeql github upload-results` 経由で SARIF を公開するように構成しました。
