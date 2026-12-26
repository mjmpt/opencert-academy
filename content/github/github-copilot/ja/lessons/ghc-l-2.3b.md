---
id: ghc-l-2.3b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.3
lang: ja
title: コードレビュー、Spaces、Spark、カスタム指示、プロンプトファイル
summary: Copilot code review、Spaces、PR summaries、custom instructions、prompt files、Chat slash commands を活用してリポジトリの品質を標準化し、Spark のライフサイクルを理解する。
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/use-copilot-agents/use-code-review
  title: Using GitHub Copilot code review (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot code review
  - fix with copilot
  - comment
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/spaces
  title: About GitHub Copilot Spaces (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot spaces
  - evergreen expert
  - copilot free
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/custom-instructions
  title: Custom instructions for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - personal instructions
  - repository custom instructions
  - organization custom instructions
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-files
  title: Prompt files for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - .prompt.md
  - .github/prompts/
  - standalone markdown templates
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
エンジニアリングチームは、一貫したプルリクエストレビュー、レガシーマイクロサービスを読む新入社員のオンボーディングの迅速化、VS Code と GitHub.com で共通のテスト生成プロンプトの標準化を目指しています。現在、開発者は毎朝 Copilot Chat に同じスタイルルールを貼り付け、曖昧な PR の説明を書き、Copilot Spaces と通常のチャットの違いや、GitHub Spark がプロトタイピングにどう役立つのかを尋ねています。コードレビュー、Spaces、PR summaries、custom instructions、prompt files、Chat commands を使って、チームの Copilot ワークフローを標準化する必要があります。
:::

## 知っておくべきこと

### Copilot code review と Pull Request summaries

GitHub.com（および対応する IDE 内）では、**Copilot code review** がプルリクエストの差分とメタデータを平均30秒未満で分析し、**High**、**Medium**、**Low** の重大度ラベルが付いたインラインコメントと、クリック可能な修正案を提示します。試験で特に重要な点は次の2つです。

- **レビュー状態**: デフォルトでは、Copilot は `Approve` や `Request changes` ではなく `Comment` レビューを投稿するため、明示的に別の設定をしない限り、必須の人間による承認を満たしません。レビューコメントの **Fix with Copilot** をクリックすると、Copilot cloud agent が有効な場合、そのエージェントに修正を委任するプルリクエストコメントの下書きが作成されます。
- **カスタムレビュー基準**: Copilot code review は、個人設定で無効にされていない限り、リポジトリのカスタム指示に従います。これにより、チームはアクセシビリティ、セキュリティ、ロギングのチェックリストをすべての PR で自動的に適用できます。

プルリクエストの作成者向けには、**Copilot pull request summaries** が Copilot アイコン（`Summary`）から、PR の説明欄またはコメント内に概要を直接生成します。Copilot は概要の生成時に説明欄の既存テキストを無視するため、空の説明欄から始め、公開前に生成結果を編集してください。

### Copilot Spaces と GitHub Spark

- **Copilot Spaces**: Spaces は、Copilot Free を含むすべての Copilot ライセンスで利用できる、厳選して共有できるナレッジコンテナです。Space には、リポジトリ、コードファイル、プルリクエスト、issue、自由記述のメモやトランスクリプト、画像、アップロードしたファイルをまとめ、Copilot Chat が参照する根拠付きコンテキストを用意できます。Space 内の GitHub ベースのソースはリポジトリの変更に合わせて自動同期されるため、オンボーディング、インシデント対応手順書、複数リポジトリにまたがるアーキテクチャのための、常に更新された専門知識アシスタントとして利用できます。組織所有の Space ではロールベースの共有（`admin`、`editor`、`viewer`、`no access`）に対応します。個人所有の Space は非公開のままにするか、指定したユーザーと共有するか、閲覧のみ可能な形で公開できます。
- **GitHub Spark**: GitHub Spark は、管理されたストレージと推論機能を使って、フルスタックのWebプロトタイプ（「sparks」）を自然言語で作成・プレビューし、その後 GitHub リポジトリにエクスポートするためのマイクロアプリビルダーとして登場しました。2026年8月時点で、GitHub は `github.com` の独立した Spark エクスペリエンスの終了を発表しました（2026年8月4日に新しい Spark の作成を無効化し、2026年8月31日にダッシュボードからのエクスポートを終了）。自然言語によるアプリのプロトタイピングは、VS Code、Copilot CLI、GitHub Copilot app の GitHub Copilot ワークフローに直接移行します。GH-300 では、最新の Copilot agent ワークフローとあわせて、Spark の概念（リポジトリへのエクスポートに対応した迅速な自然言語アプリのプロトタイピング）を理解しておきましょう。

### Custom instructions と prompt files の違い

チームは、相互に補完する次の2つの Markdown 方式で Copilot の動作をカスタマイズできます。

- **Custom instructions（常時適用されるコンテキスト）**: 対象範囲内の Copilot のやり取りに自動的に挿入されます。GitHub は、**Personal instructions**（GitHub.com またはローカル CLI でのユーザー設定）、**Repository custom instructions**（リポジトリ全体に適用する `.github/copilot-instructions.md`、パスの `applyTo` glob を指定する `.github/instructions/*.instructions.md`、およびエージェント向けの `AGENTS.md`）、**Organization custom instructions**（組織全体のセキュリティ／コンプライアンス基準）をサポートしています。リポジトリ全体の指示と、対象パスに一致する指示が両方ある場合は、どちらも適用されます。
- **Prompt files（`.github/prompts/*.prompt.md`）**: チャットで手動で呼び出す、再利用可能な独立した Markdown テンプレートです（VS Code、Visual Studio、JetBrains IDEs、Xcode で対応）。Prompt files は入力変数を受け取り、許可する `tools`（`runSubagent` など）を宣言できます。API security review や React form scaffolding のような、繰り返し実行するワークフローの標準化に役立ちます。

### Copilot Chat の制限、オプション、フィードバック、コマンド

Copilot Chat は、コーディング、デバッグ、テスト、リポジトリのワークフロー向けに設計されています（一般的な非コーディングの話題には対応しておらず、主な対応言語は英語です）。ユーザーは **`@` mentions**（ファイル、issue、PR、リポジトリ、拡張機能）または `#` variables（`#file`、`#selection`）で対象を絞ったコンテキストを追加できます。また、GitHub.com では `/new`、`/clear`、`/delete`、`/rename` などの **`/` slash commands**、対応する IDE では `/tests`、`/fix`、`/explain`、`/doc` などのコマンドを使って一般的な作業を効率化できます。組織のポリシーで **Opt in to user feedback collection** が有効な場合、ユーザーは回答に対して高評価／低評価を送信できます。また、モデル選択ドロップダウンと利用枠によって、リクエストごとのクレジット消費が決まります。

| 機能 | 起動方法／場所 | 対象範囲／持続性 | 適した用途 |
| --- | --- | --- | --- |
| `.github/copilot-instructions.md` | 自動 | リポジトリ全体 | 技術スタック、ビルド／テストコマンド、コーディング規約 |
| `.github/instructions/*.instructions.md` | パス glob に基づいて自動適用 | リポジトリ内の一致するファイル | 言語別またはディレクトリ別のルール |
| `.github/prompts/*.prompt.md` | Chat で手動選択 | 呼び出した1つのタスク | 再利用可能なチェックリスト、テスト生成、API レビュー |
| Copilot Spaces | GitHub／IDE で Space を開くか、Space に質問 | 複数リポジトリにまたがる同期済みナレッジコンテナ | オンボーディング、アーキテクチャに関する質問、共有チーム手順書 |
| Copilot code review | PR で `Copilot` をレビュアーに指定 | プルリクエストの差分とメタデータ | 重大度ラベル付きの自動レビューコメントと修正 |

## 実際の使用方法

リポジトリ全体の指示、パス別のレビュー基準、再利用可能な prompt file を `.github/` に用意して標準化します。

まず、常時適用するビルドとスタイルのルールを `.github/copilot-instructions.md` に作成します。

```markdown
# Project Standards
- Language: TypeScript 5 with strict mode enabled.
- Build and verify changes with `npm run lint && npm test`.
- Never log raw authorization headers, JWTs, or user email addresses.
```

次に、`.github/instructions/sql-review.instructions.md` を追加します。これにより、SQL やリポジトリ層を扱うときに、Copilot code review と IDE Chat がデータベースのルールを適用します。

```markdown
---
applyTo: "src/db/**/*.ts"
---
- Enforce parameterized queries on every database call.
- Require explicit query timeouts and transaction rollback handling on multi-step writes.
```

続いて、オンデマンドのセキュリティチェック用に `.github/prompts/api-security-review.prompt.md` を作成します。

```markdown
---
mode: ask
---
Review the selected endpoint or #file for:
1. Authentication and authorization enforcement before data access.
2. Input schema validation and safe error responses without stack traces.
3. Rate-limiting or pagination guards on list endpoints.
```

最後に、組織所有の `Payments Architecture` という名前の **Copilot Space** を作成し、主要なサービスリポジトリとインシデント対応手順書の Markdown メモを追加します。エンジニアリング組織に `viewer` アクセスを付与すると、新入社員はシニアエンジニアの作業を中断することなく、同期される最新ファイルを根拠に質問できます。

### 共同作業の各サーフェスに役割を与える

リポジトリ カスタム指示は、サポート対象ランタイム、ビルド コマンド、ログ制限、依存関係の追加方法など、繰り返し適用する安定したルールに適しています。パス固有の指示ファイルは、ファイルの一部に別のルールを適用する場合に使えます。プロンプト ファイルは、APIエンドポイントのレビューやテスト計画の生成など、必要時に使うチェックリストに適しています。入力内容を明確に指定し、機密情報を含む例を埋め込まないでください。どの仕組みも強制制御として扱ってはいけません。マージ可否を決めるのは、引き続きブランチ保護、CI、権限、人間レビューです。

Copilot Spaceには、あるトピックに関する選択済みリポジトリやメモを共有コンテキストとしてまとめられます。オンボーディング用Spaceを作る場合、対象ユーザーに閲覧権限があるリポジトリとランブックを選び、添付ソースが最新で共有範囲が意図した閲覧者に限られていることを確認します。Spaceはチーム資料に基づく質問をしやすくしますが、主張をソース ファイルと照合することや、本番変更の承認に代わるものではありません。

レビュー コメントやPull Request要約も、人間のワークフローへの入力です。生成された要約は、公開前に実際の差分と照合します。レビュー コメントが正しく関連性があるか、実際の不具合を示しているか、単にスタイル上の好みを言い換えているだけかを評価します。作成者は最終説明を正確に保ち、レビュー担当者はリポジトリで求められる承認責任を保持します。

Sparkはこのレッスンでは製品ライフサイクルの題材として扱います。ライフサイクル状況を教える場合、コースで引用されている公式発表の日付を使い、確認せずに過去の状態を現在の情報として提示しないでください。日常の実践では、ここで扱う持続的な区別に重点を置きます。Spaceは整理されたコンテキストを提供し、指示は繰り返し適用されるガイダンスを提供し、プロンプト ファイルは再利用可能なタスク テンプレートを提供し、コードレビューや要約はPull Requestのワークフローを支援します。利便機能がチームのセキュリティ境界に変わらないよう、役割を分けてください。

:::predict 根拠: チームは同じSQLルールを毎回チャットに貼り付け、必要時に使うエンドポイント チェックリストを求めています。また、AIによるPull Request要約が必須承認を満たすか尋ねています。これらの要件に合うツールは何ですか？
回答: 繰り返し適用するルールはリポジトリまたはパス固有のカスタム指示に置き、エンドポイント チェックリストにはプロンプト ファイルを使います。生成要約やレビュー コメントは人間承認の代わりにならないため、承認を維持します。
:::

:::warning よくある落とし穴
- **タスク固有のプロンプトを `.github/copilot-instructions.md` に入れる**: 一度限りのテンプレートを常時適用する指示に詰め込むと、すべてのチャットプロンプトが肥大化し、指針が薄まります。オンデマンドのタスクは `.github/prompts/*.prompt.md` に移してください。
- **Copilot Summary をクリックする前に PR の説明を一部入力する**: Copilot は概要の生成時に PR の説明欄にある既存テキストを無視します。空欄から始めるか、先に概要を生成してからメモを追加してください。
- **複数の組織の非公開リポジトリを1つの Space に混在させる**: Space 内で異なる組織や非公開／組織の境界をまたいでデータを混在させると、Copilot in the cloud でチャットが正しく動作しないことがあります。
- **Copilot code review がデフォルトでマージをブロックすると考える**: Copilot はデフォルトで `Comment` レビューを投稿するため、リポジトリのブランチ保護では引き続き人間の承認ルールが必要です。
- **Copilot Chat でコーディング以外の雑学や未検証の事実を尋ねる**: Chat はコーディングタスク向けに設計されており、結果は非決定的で、モデルの制限も受けます。
:::

:::exam-lens 試験の重点項目
- **Custom instructions**（常時適用、自動：personal、リポジトリ全体の `.github/copilot-instructions.md`、パス固有の `.github/instructions/*.instructions.md`、`AGENTS.md`、organization）と、**prompt files**（`.github/prompts/*.prompt.md`、手動で呼び出す）の違いを見分ける。
- **Copilot code review** の仕組み（重大度ラベル、デフォルトの `Comment` レビュー状態、`Fix with Copilot`、カスタム指示への対応）と、**PR summaries** が既存の説明テキストを無視することを理解する。
- **Copilot Spaces**（Free を含むすべてのプランで利用可能な、複数ソースの同期コンテキストコンテナ、組織と個人で異なる共有ロール）と、**GitHub Spark**（自然言語によるアプリのプロトタイピングという概念と Copilot ワークフローへの移行）を理解する。
- Copilot Chat のコンテキスト指定方法（`@` mentions、`/` slash commands、モデル選択、フィードバック収集）を把握する。
:::

## まとめ

- Copilot code review は重大度ラベル付きのフィードバックと `Fix with Copilot` の提案を提供し、リポジトリのカスタム指示に従います。
- Copilot Spaces はリポジトリ、PR、issue、ドキュメント、メモをまとめて、自動同期される共有チームコンテキストを作成します。
- Custom instructions は個人、リポジトリ、パス、組織の各スコープで自動適用されます。一方、`.prompt.md` ファイルは再利用可能なオンデマンドのプロンプトテンプレートを提供します。
- Copilot Chat は `@` によるコンテキスト指定、`/` slash commands、モデル選択、任意のフィードバックに対応しつつ、プランの利用枠とコーディング中心の用途の範囲内で動作します。
