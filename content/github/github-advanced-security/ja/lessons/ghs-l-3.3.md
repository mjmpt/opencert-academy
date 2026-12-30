---
id: ghs-l-3.3
exam: github-advanced-security
lang: ja
title: "Dependency Review、マージ前チェック、およびライセンスコンプライアンス検証"
summary: "Dependency Review を使用してプルリクエスト内のマニフェストとロックファイルの差分を検査し、actions/dependency-review-action で深刻度、パッケージ、スコープ、SPDX ライセンスのゲートを強制します。"
---

:::brief プルリクエストのマージ後に発生した法務および AppSec エスカレーション
フロントエンドエンジニアがプルリクエストで PDF レンダリング用の npm パッケージを 1 つ追加したところ、ロックファイルの差分が 1,400 行に膨らみました。レビュアーの誰も `package-lock.json` を 1 行ずつスクロールして確認しなかったため、そのプルリクエストは `main` にマージされました。2 日後、Dependabot が推移的サブパッケージに関する 2 件の高深刻度アラートを出し、法務部門はネストされた 1 つの依存関係に自社のプロプライエタリ SaaS 配布ポリシーと両立しない **AGPL-3.0** ライセンスが含まれていることを発見しました。
:::

## プルリクエストへのサプライチェーン可視性の前倒し

Dependabot alerts はマニフェスト変更が着地した **後** に `main` を保護するため、チームはマージ後のホットフィックスや法務上の手戻りを強いられます。**Dependency review** (GitHub.com のパブリックリポジトリでは無料、Organization のプライベートおよびインターナルリポジトリでは **GitHub Code Security** に同梱) は、サプライチェーン検査をプルリクエストのレビューワークフローへ直接組み込みます。

プルリクエストがサポート対象のマニフェストまたはロックファイルを変更するたびに、GitHub はベースブランチとヘッドブランチ間の構造化された **依存関係差分 (dependency diff)** を計算し、プルリクエストの **Files changed** タブ内に **Dependency review** パネルを表示します。レビュアーには以下が提示されます。

- ロックファイル内の **直接** および **間接 (推移的)** 依存関係の両方にわたる **追加、削除、更新されたパッケージ**。
- GitHub Advisory Database からマッピングされた深刻度バッジ付きの **既知の脆弱性**。
- **ライセンスメタデータ** (`MIT`、`Apache-2.0`、`BSD-3-Clause`、`GPL-3.0`、`UNKNOWN` などの SPDX 識別子)。
- **パッケージ成熟度シグナル**: リリース日/経過日数 (誕生直後の不審なタイポスクワッティングパッケージを見抜くのに役立ちます) およびそのバージョンを使用している依存プロジェクト数。

視覚的な差分は人間のレビュアーを助けますが、締切のプレッシャー下では依然として警告を見落とすことがあります。Dependency Review に自動 CI 強制を組み合わせることで、アドバイザリメタデータを必須のマージゲートに変えられます。

| 機能 | Dependency review (PR UI リッチ差分) | `actions/dependency-review-action` | マージ後の Dependabot alerts |
|---|---|---|---|
| **実行タイミング** | PR の `Files changed` タブ上の対話型ビュー | `pull_request` 上の自動 GitHub Actions チェック | デフォルトブランチ上の継続的監視 |
| **マージを自動ブロックするか** | いいえ (レビュアー向けの情報表示 UI) | はい (ブランチ保護 / ルールセットの必須チェックと併用時) | いいえ (マージ後に通知) |
| **脆弱性の深刻度チェック** | 既知のすべてのアドバイザリを表示 | 設定可能なしきい値 (`fail-on-severity`) | 一致するすべてのアドバイザリを報告 |
| **SPDX ライセンスルールの強制** | 検出されたライセンスを表示 | `deny-licenses` または `allow-licenses` を強制 | ライセンスはチェックしない |
| **推移的ロックファイル差分の評価** | はい | はい (さらにコンパイル済みビルド用の Dependency Submission API スナップショット対応) | はい |

:::exam-lens Dependency Review とライセンスポリシールールの前提条件
GH-500 では、Dependency Review を推奨する前に 2 つのアーキテクチャ上の前提条件を確認してください。
1. リポジトリで **Dependency graph** が有効化されている必要があります (またプライベート/インターナルリポジトリでは **GitHub Code Security** のライセンスが必要です)。
2. `actions/dependency-review-action` では、**`allow-licenses` と `deny-licenses` は相互排他的** です。同じステップ内で両方の入力を同時に指定することはできません。`MIT`、`Apache-2.0`、`BSD-3-Clause` のみを許可する厳格な規制製品では許可リスト (`allow-licenses`) を選び、`GPL-3.0` や `AGPL-3.0` のような特定のコピーレフトライセンスのみを禁止する場合は拒否リスト (`deny-licenses`) を選択してください。
:::

## `actions/dependency-review-action` による強制の自動化

dependency review を必須ステータスチェックにするには、`pull_request` でトリガーされる GitHub Actions ワークフローを追加し、リポジトリの **ruleset** またはブランチ保護ルール内でそのチェックを必須にします。`permissions` ブロックと主な構成入力に注目してください。

```yaml
name: Dependency Review Gate
on:
  pull_request:
    branches: [ main, "release/*" ]

permissions:
  contents: read
  pull-requests: write

jobs:
  dependency-review:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Enforce vulnerability, license, and package policies
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          fail-on-scopes: runtime
          deny-licenses: GPL-3.0, AGPL-3.0, LGPL-3.0
          deny-packages: pkg:npm/event-stream, pkg:npm/ua-parser-js@0.7.29
          warn-only: false
          comment-summary-in-pr: on-failure
```

各入力の挙動を理解しておくと、ロールアウト時の誤った想定を防げます。

- **`fail-on-severity`**: 追加または更新された依存関係が指定したしきい値 (`low`、`moderate`、`high`、または `critical`) 以上の脆弱性を導入した場合にチェックを失敗させます。
- **`fail-on-scopes`**: `runtime` 依存関係のみで失敗させるか、`development` 依存関係でも失敗させるかを制御します (デフォルトは `runtime` を評価)。ロックファイルにスコープメタデータがない場合、通常パッケージは保守的に `runtime` として扱われます。
- **`deny-licenses` 対 `allow-licenses`**: 検出された SPDX ライセンス文字列をチェックします。法務部門が不明またはカスタムライセンスの明示的な承認を求める場合は **`allow-licenses`** を使用してください (`allow-dependencies-licenses` で免除されない限り、`UNKNOWN` パッケージは `allow-licenses` チェックに失敗します)。
- **`deny-packages` および `deny-groups`**: CVE が割り当てられる前であっても、Package URL (`purl`) によって既知の侵害済みパッケージや特定の npm/Maven 名前空間をブロックします。
- **`comment-summary-in-pr`**: PR に簡潔な Markdown テーブルを直接投稿します (`always`、`on-failure`、または `never`)。ワークフロートークンに `pull-requests: write` 権限が必要です。信頼できないフォークに対して `pull-requests: write` が制限されるパブリックリポジトリのフォーク PR では、`comment-summary-in-pr: never` を設定するかコメントステップを明示的にガードしてください。
- **`warn-only: true`**: 導入初週に、ノイズの多い `UNKNOWN` ライセンスメタデータを整理したり `allow-dependencies-licenses` に既存のライセンス例外を文書化したりする間、マージをブロックせずにポリシー違反を収集して PR コメントを投稿するのに便利です。
- **`external-dependency-submission-wait-timeout`**: `actions/dependency-review-action` を、Dependency Submission API 経由で Maven/Gradle スナップショットを送信する別ジョブまたは別ワークフローと組み合わせる場合、ベースブランチと比較する前にヘッドコミットの依存関係スナップショットを待機するようアクションを構成します。

## Dependency Review API と Submission API によるコンパイルビルドの扱い

解決済みロックファイルをコミットしない Java (Maven/Gradle)、C/C++、または Rust プロジェクト (あるいは条件付きビルドフラグによって依存関係が変わる場合) では、プルリクエスト内の静的なマニフェスト差分からは推移的パッケージが見えません。GitHub は CI 内で 2 つの API の組み合わせをサポートしています。

1. PR ワークフロー内でプロジェクトをビルドし、`gradle/actions/dependency-submission` や `advanced-security/maven-dependency-submission-action` などのエコシステムアクションを用いて、ヘッドコミットの解決済み依存関係スナップショットを **Dependency Submission API** へ送信します。
2. **Dependency Review REST API** (`GET /repos/{owner}/{repo}/dependency-graph/compare/{basehead}`)、あるいは送信済みスナップショットの待機/読み取りを構成した `actions/dependency-review-action` を使用して、その送信済みスナップショットをベースブランチの dependency graph と比較します。

:::warning `actions/dependency-review-action` におけるフォーク PR トークンの制約
パブリックリポジトリで外部の **フォーク** からコントリビューターがプルリクエストを開くと、セキュリティ上の理由から GitHub は `pull_request` ワークフローへ読み取り専用の `GITHUB_TOKEN` を提供します。依存関係比較チェック自体は `contents: read` で成功しますが、`comment-summary-in-pr: on-failure` または `always` を設定していると、フォーク PR 向けにガードまたは無効化しない限り PR コメントの投稿が 403 権限エラーで失敗します。
:::

## CLI を使った Dependency Review REST API のテスト

プラットフォームエンジニアはワークフローゲートを強制する前に、`gh api` を使用してターミナルからブランチ間の依存関係比較を直接テストできます。

```bash
# Dependency Review API を使用して main とフィーチャーブランチ間の依存関係を比較する
gh api "repos/octo-web/storefront/dependency-graph/compare/main...feature/pdf-export" \
  --jq '.[] | {
    change: .change_type,
    pkg: .package_url,
    license: .license,
    vulns: ([.vulnerabilities[]?.severity] | join(","))
  }'
```

`.change_type` (`added`、`removed`)、`.license`、および `.vulnerabilities` を検査することで、`actions/dependency-review-action` がプルリクエストの差分で何を認識しているかを正確に確認できます。

:::predict 確認前に予測してみましょう: 開発者が `express` を `4.17.1` (既知の moderate 脆弱性あり) から `4.19.2` (パッチ適用済み) へアップグレードする PR を開きました。一方で、`package-lock.json` にはすでに `main` に存在していた無関係なパッケージ `lodash` の未修正の `high` 脆弱性が残っています。ワークフローは `actions/dependency-review-action@v4` を `fail-on-severity: high` で実行しています。この PR は失敗しますか。
いいえ。Dependency Review 比較エンジンは PR 差分で導入された **変更済み** の依存関係 (`express` の `4.19.2`) のみを評価します。`lodash` はすでに `main` 上にまったく同じバージョンで存在しており、この PR で追加も更新もされていないため、Dependency Review チェックは成功します。
:::

## 今後のライセンスおよび推移的依存関係のトラブル防止

マージ後の法務および AppSec エスカレーションへの再発防止策は次のとおりです。

- **Dependency Review を有効化し、`actions/dependency-review-action@v4` を追加する**: すべてのリポジトリの `pull_request` ワークフローに組み込み、`fail-on-severity: high` および `deny-licenses: GPL-3.0, AGPL-3.0` (または法務承認済みの明示的な `allow-licenses` ポリシー) を設定します。
- **`dependency-review` ジョブのステータスチェックを必須にする**: `main` と `release/*` を対象とする Organization リポジトリルールセットで必須化し、推移的な脆弱性およびライセンスの自動検証を通過しない限り肥大化したロックファイル差分がマージされないようにします。
