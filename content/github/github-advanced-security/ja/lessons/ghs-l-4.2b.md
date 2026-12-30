---
id: ghs-l-4.2b
exam: github-advanced-security
lang: ja
title: "マトリックスビルド、スキャン頻度、およびコンパイル言語の構成"
summary: "多言語 CodeQL マトリックス戦略を設計し、push・pull request・schedule スキャン頻度のバランスを取り、none・autobuild・manual ビルドモードを適切に選択します。"
---

:::brief 多言語バックエンドのビルド遅延
ある物流企業は、Go ルーティングエンジン、カスタム CMake フラグを持つ C++ テレメトリパーサー、Java 課金 API、および TypeScript Web ポータルを含むモノレポを管理しています。単一ジョブの逐次的な CodeQL ワークフローではプルリクエストごとに 48 分かかり、C++ の `autobuild` ヒューリスティックが誤ったプリセットを選ぶたびにタイムアウトし、ある開発者がすべての言語を `build-mode: none` に切り替えた後は Go の解析に失敗するようになりました。パイプラインを言語ごとのマトリックスに分割し、明示的なビルドモードと調整されたトリガーを設定することで、カバレッジと速度の両方を改善できます。
:::

## 言語マトリックス戦略の設計

GitHub Actions では、**strategy matrix** を使用して CodeQL の抽出と解析を言語ごと (またはモノレポのコンポーネントごと) に並列ランナーへファンアウトできます。各言語がそれぞれ独立して CodeQL データベースを構築するため、`matrix` による並列化によって、プルリクエストの所要時間を全言語の合計時間から最も遅い単一言語の所要時間まで短縮できます。

マトリックスの信頼性を左右する設定が 2 つあります。

- **`fail-fast: false`**: CodeQL マトリックスでは常に `fail-fast: false` を設定してください。デフォルトでは、GitHub Actions は 1 つのジョブが失敗すると残りのすべてのマトリックスジョブを即座にキャンセルします。C++ のビルドヘッダー破損によって `c-cpp` マトリックスジョブが失敗した場合でも、`fail-fast: false` を設定していれば Go、Java、TypeScript のセキュリティスキャンは完了し、プルリクエスト結果を報告できます。
- **言語ごとの `build-mode` を指定した `matrix.include`**: `language: [c-cpp, go, java-kotlin, javascript-typescript]` のようなフラットなリストではなく、`matrix.include` を使用することで、各言語に正確な `build-mode` (`none`、`autobuild`、`manual`) と条件付きビルドステップを組み合わせることができます。

また、同じコミット上で同一言語の並列ジョブが互いのアラートを上書きしないように、`github/codeql-action/analyze@v3` に一意の `category` 値 (たとえば `category: "/language:${{ matrix.language }}/service:${{ matrix.service }}"`) を渡すことで、マトリックス内の **モノレポサブプロジェクト** を分離することもできます。

## コンパイル言語のビルドモード: none、autobuild、および manual

インタープリター言語 (`javascript-typescript`、`python`、`ruby`) は、コンパイルを行わずに常にソースファイルから直接抽出されます (`build-mode: none`)。コンパイル言語 (`c-cpp`、`csharp`、`go`、`java-kotlin`、`rust`、`swift`) は、選択された `build-mode` に応じてコンパイラ監視またはソースのみの抽出に依存します。

| ビルドモード | データベースの構築方法 | サポートされるコンパイル言語 | トレードオフと運用の適合性 |
|---|---|---|---|
| **`none`** | コンパイラを起動しないソースのみの抽出 | `c-cpp`、`csharp`、`java-kotlin`、`rust` (およびインタープリター言語。`go`、`swift`、`kotlin` は**対象外**) | 最速のセットアップ。カスタムビルドツールチェーンをスキップできるが、生成コード、プリプロセッサマクロ展開、未解決の外部型を見落とす |
| **`autobuild`** | CodeQL が標準ビルドツール (`mvn`、`gradle`、`dotnet`、`go build`、`cmake`) を検出し自動コンパイル | すべてのコンパイル言語 | プロジェクト構成が標準的ならカスタムスクリプト不要。カスタムビルドスクリプト、プライベート認証レジストリ、マルチターゲット CMake プリセットでは失敗する |
| **`manual`** | `init` と `analyze` の間で正確なコンパイルコマンドを実行 | すべてのコンパイル言語 | 複雑なビルドや生成コードに対して最高の解析精度。ビルドフラグ変更時に YAML の更新が必要 |

`build-mode: none` の正確な言語境界を把握しておく必要があります。Java、C#、C/C++、Rust では `none` が機能しますが、**`go`、`swift`、および `kotlin` は CodeQL ワークフローで `build-mode: none` をサポートしておらず**、`autobuild` または `manual` コンパイルが必要です。Java と Kotlin のソースファイルが混在する `java-kotlin` リポジトリで `build-mode: none` を選択すると、Kotlin ファイルは未解析または不完全なままになりますが、`autobuild` または `manual` であれば両方がコンパイルされます。

:::exam-lens コンパイルコード向けビルドモードの選定
試験問題で、独自の SDK 環境変数、プライベート NuGet/Maven フィード、またはカスタム CMake フラグが必要なために `autobuild` ステップが失敗する C/C++ や Java プロジェクトが説明されている場合、正しい修正方法は `build-mode` を **`manual`** に切り替え、`init` と `analyze` の間に明示的なビルドステップを追加することです。標準的な Java または C# リポジトリで生成コードの検査が不要でありビルドメンテナンスをゼロにしたい場合は **`none`** が有効です。Go または Swift の場合は **`autobuild`** または **`manual`** が必須です。
:::

物流企業のモノレポ要件を解決する完全な多言語マトリックスワークフローは次のとおりです。

```yaml
name: "CodeQL Matrix"

on:
  push:
    branches: ["main", "release/*"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "15 3 * * 1"

jobs:
  analyze:
    name: Analyze (${{ matrix.language }})
    runs-on: ${{ matrix.os }}
    permissions:
      actions: read
      contents: read
      security-events: write

    strategy:
      fail-fast: false
      matrix:
        include:
          - language: c-cpp
            build-mode: manual
            os: ubuntu-latest
          - language: go
            build-mode: autobuild
            os: ubuntu-latest
          - language: java-kotlin
            build-mode: none
            os: ubuntu-latest
          - language: javascript-typescript
            build-mode: none
            os: ubuntu-latest

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Initialize CodeQL
        uses: github/codeql-action/init@v3
        with:
          languages: ${{ matrix.language }}
          build-mode: ${{ matrix.build-mode }}

      - name: Build C++ telemetry parser
        if: matrix.language == 'c-cpp'
        run: |
          sudo apt-get update && sudo apt-get install -y cmake ninja-build
          cmake -S telemetry -B build -G Ninja -DENABLE_TELEMETRY=ON
          cmake --build build

      - name: Perform CodeQL Analysis
        uses: github/codeql-action/analyze@v3
        with:
          category: "/language:${{ matrix.language }}"
```

`if: matrix.language == 'c-cpp'` によってカスタム CMake ステップを C++ ランナーのみに限定しつつ、`go` は CodeQL 組み込みの `autobuild` (`init@v3` に `build-mode: autobuild` を渡すと `analyze@v3` 内で自動的に処理される) に任せ、`java-kotlin` と `javascript-typescript` はコンパイルなしで抽出させている点に注目してください。

:::warning autobuild と manual ステップを併用しない
`build-mode: autobuild` を指定している (または `github/codeql-action/autobuild@v3` を呼び出す古い v2/v3 テンプレートで `build-mode` を省略している) にもかかわらず、同じジョブ内に手動コンパイルコマンドも追加すると、CodeQL の作業が重複するか、カスタムビルド成果物と `autobuild` が競合して失敗します。`build-mode: manual` は明示的なビルドステップと厳密に組み合わせ、`build-mode: autobuild` の場合は手動ビルドステップを置かないでください。
:::

## スキャン頻度とイベントトリガーの定義

CodeQL のスキャン頻度は、**開発者へのフィードバック速度** と **ランナー分の消費量** および **新規公開クエリのカバレッジ** のバランスを取ります。標準的なワークフローでは 3 つのトリガーを組み合わせます。

1. **`pull_request` (`branches: ["main"]`)**: 保護されたブランチをターゲットとするすべてのプルリクエストでマージコミット (`refs/pull/<n>/merge`) をスキャンします。これにより、マージ前に新しく導入された脆弱性を捕捉し、インラインのプルリクエストアノテーションや Copilot Autofix の提案を有効にできます。
2. **`push` (`branches: ["main", "release/*"]`)**: デフォルトブランチおよびリリースブランチに直接取り込まれたコミットをスキャンし、リポジトリのベースラインアラート状態を最新の状態に保ち、解消されたアラートを `fixed` に遷移させます。
3. **`schedule` (`cron`)**: デフォルトブランチに対して定期的 (通常は週 1 回、アクティブなリポジトリでは毎晩) に実行します。なぜ変更のないコードをスケジュールでスキャンするのでしょうか。GitHub がアクションバンドルを通じて **新しく改善された CodeQL クエリ** を継続的に提供しているためです。スケジュールスキャンは更新されたクエリで既存コードを再解析し、その週にアプリケーションコードの変更がなくても新たに検出可能になった脆弱性パターンを発見します。

| トリガー | スキャン対象 | 主なセキュリティ目的 | 頻度の指針 |
|---|---|---|---|
| **`pull_request`** | ターゲットブランチに対するマージコミット | マージ前に新しい脆弱性をブロック | 保護ブランチへのすべての PR。必要に応じてドキュメント用に `paths` / `paths-ignore` で調整 |
| **`push`** | デフォルトブランチおよびリリースブランチ | 正確なベースラインアラート状態 (`open` / `fixed`) を維持 | `main` およびリリースブランチへのすべての push |
| **`schedule`** | デフォルトブランチ (`HEAD`) | 新しくリリースされた CodeQL クエリを既存コードへ適用 | 週次 (デフォルト) または重要度の高いリポジトリでは日次 |

`schedule` を使用する場合は `paths-ignore` に注意してください。cron でトリガーされる `schedule` イベントは、GitHub Actions ワークフロートリガーレベルの `paths` および `paths-ignore` フィルターを無視する (`push` や `pull_request` とは異なる) ため、スケジュール実行では引き続き更新された CodeQL クエリでコードベース全体がチェックされます。一方、`push` や `pull_request` に `paths-ignore: ["**/*.md", "docs/**"]` を追加するとテクニカルライターがドキュメントを更新した際のランナー分消費を抑えられますが、リポジトリのブランチ保護またはルールセットで CodeQL ステータスチェックの合格がすべての PR で必須とされている場合は**例外**です。`paths-ignore` でワークフローをスキップすると、必須ステータスチェックが永続的に `Expected` 状態のままになり、ドキュメント PR がマージできなくなります。

:::predict 確認前に予測してみましょう: ブランチ保護ルールにより、`main` へのすべてのプルリクエストで `Analyze (javascript-typescript)` チェックの合格が必須になっています。`codeql.yml` の `on.pull_request` 配下に `paths-ignore: ['docs/**']` を追加したところ、ある開発者が `docs/architecture.md` のみを編集する PR を作成しました。この PR はマージできますか。
**いいえ。** `paths-ignore` によって PR でのワークフロー実行が抑止されると、必須ステータスチェックが一切実行されず永続的に保留状態 (`Expected: Waiting for status to be reported`) のままとなり、マージがブロックされます。CodeQL ステータスチェックが必須のリポジトリでは、`on.pull_request` から `paths-ignore` を削除するか、ワークフロートリガー全体をスキップするのではなくジョブ内で軽量なパスフィルタリングステップを使用します。
:::

`fail-fast: false`、言語ごとの `build-mode` ペア (C++ には `manual`、Go には `autobuild`、Java と TypeScript には `none`)、およびバランスの取れた `push`、`pull_request`、`schedule` トリガーを組み合わせることで、物流チームは 4 つの言語すべてを確実に解析しながら、プルリクエストのスキャン時間を 48 分から 12 分未満に短縮できました。
