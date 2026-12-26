---
id: ghc-l-4.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-4.1
lang: ja
title: プロンプト構造、コンテキストの決定方法、作成のベストプラクティス
summary: Copilot のプロンプトを効果的に構成し、エディターやワークスペースが自動的にコンテキストを決定する仕組みを理解して、プロンプト作成のベストプラクティスを適用します。
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-engineering
  title: Prompt engineering for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - start general, then get specific
  - break complex tasks into simpler tasks
  - context
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/repository-indexing
  title: Repository indexing for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - index
  - copilot
  - context
- url: https://docs.github.com/en/copilot/get-started/best-practices
  title: Best practices for using GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - be specific about your requirements
  - provide examples
  - coding practices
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
ジュニア開発者がエディターで `README.md` だけを開いた状態で、Copilot Chat に「fix my data importer」と質問しました。対象プロジェクトは `encoding/csv` と閉じた 2 つのファイルに定義された独自リトライヘルパーを使う Go のマイクロサービスであるにもかかわらず、Copilot は `pandas` を使う汎用的な Python スクリプトを返しました。Copilot がどのように自動でコンテキストを決定するのか、大まかな意図から具体的な制約へとプロンプトをどう構成するのか、そして初回から正確なコードを引き出す日々のプロンプト作成習慣をチームに指導する必要があります。
:::

## 押さえておくべきこと

### GitHub Copilot がコンテキストを決定する方法

プロンプトは単独で評価されることはなく、Copilot は明示的な言葉やコメントと、環境から収集した暗黙の **context** を組み合わせて処理します。

- **IDE のインライン提案**: Copilot は、カーソルの**前後**のコード (Fill-in-the-Middle)、**現在のファイル名と拡張子**、**隣接する開いているタブ** (関連するシンボルや型の一致)、および **プロジェクト構造 / インポート** (content exclusions の対象を除く) を検査します。関連するインターフェースやモデルのファイルを隣接タブで開いておくと、補完品質が大幅に向上します。
- **IDE の Copilot Chat**: 開いているファイルやアクティブなテキスト選択に加えて、Chat は会話履歴、ワークスペース / リポジトリの **indexing** (プロジェクト全体のセマンティックコード検索)、明示的な `#` コンテキスト変数 (`#file`、`#selection`)、および有効な custom instructions を取り込みます。
- **GitHub.com および Copilot CLI**: コンテキストは、アクティブなリポジトリ、プルリクエストの差分、Issue 本文、Copilot Space のソース、`@path` によるファイル参照、および検出された `copilot-instructions.md` や `AGENTS.md` ファイルから取得されます。

### 効果的なプロンプトの構造と組み立て方

GitHub は、インラインコメント、Chat、CLI、エージェントのすべてに共通する明確なプロンプト構成パターンを示しています。

1. **全体から始め、具体的に落とし込む**: 何を構築または解決したいのかを簡潔な 1 文の目標として最初に述べ、その後に具体的な要件 (入力、戻り値の型、エラー時の挙動、ライブラリ、性能制限) を列挙します。
2. **重要な要件は冒頭と末尾に配置する**: LLM はプロンプトの先頭と末尾にある指示により強い重みを置くため、絶対に守るべき制約は長い段落の中ほどに埋もれさせず、先頭と末尾に配置します。
3. **複雑なタスクを小さなステップに分割する**: 複数モジュールにまたがる機能全体を 1 つの巨大なプロンプトで要求するのではなく、単一責任の関数や連続したサブタスクに分解します。
4. **良いコーディング慣行を通じて意図を伝える**: 意味のある関数名 (`process` ではなく `parseInvoiceCsvRow`)、明確なパラメーター型、トップレベルの docstring は、インライン補完にとって高精度なコンテキストシグナルとして機能します。

### プロンプト作成のベストプラクティス

- **明示的な入出力例や単体テストを提供する**: 期待される入力、エッジケース、戻り値の構造を示すことで、抽象的な文章よりも素早く曖昧さを取り除けます。
- **正確なファイルやシンボルを参照する**: モデルにファイル名やスキーマを推測させるのではなく、IDE Chat では `#file:path/to/file`、Copilot CLI では `@path` を使用します。
- **使用したいライブラリやパターンを肯定的に明示する**: 技術選択を曖昧にせず、「Go 標準ライブラリの `encoding/csv` を使用し、`fmt.Errorf` でラップしたエラーを返すこと」のように指定します。
- **段階的に反復する**: 一度に 300 行を生成し直すのではなく、小さなヘルパーを生成し、テストで検証してから、焦点を絞ったフォローアップで洗練させます。

| コンテキストシグナルまたはプラクティス | 対象 | Copilot に伝わる内容 | 開発者のアクション |
| --- | --- | --- | --- |
| カーソル前後のプレフィックスとサフィックス (FIM) | インライン提案 | 直近の構文、型、期待される処理の流れ | カーソル手前に明確なシグネチャ、型、コメントを書く |
| 隣接する開いているタブ | インライン提案と Chat | ドメインの構造体、インターフェース、ヘルパーパターン | 関連する `types`/`models` タブを開き、無関係なファイルを閉じる |
| ワークスペース / リポジトリのインデックス化 | IDE Chat、エージェント、GitHub.com | ファイル横断のアーキテクチャと既存のユーティリティ | ワークスペースをインデックス化し、シンボルや `#file` を明示する |
| 全体目標から具体的制約への流れ | Chat、CLI、エージェントプロンプト | 先にスコープ、冒頭と末尾に厳密なガードレール | 目標を先頭に置き、制約を箇条書きし、許可ライブラリを指定する |
| タスクの分解 | インライン提案と Chat | ステップごとの明確な単一責任ターゲット | 多段階のワークフローを連続する関数単位に分割する |

## 実際の仕組み

先ほどのジュニア開発者の曖昧なリクエスト (「fix my data importer」) を、適切なコンテキスト設定と構造化されたプロンプトを使って、インラインコーディングと Chat の両方で書き直します。

まず **インライン補完** では、Copilot が正確な `InvoiceRow` 構造体を参照できるよう `internal/importer/types.go` を隣接タブで開き、そのうえで `internal/importer/csv.go` に説明的なシグネチャとコメントを記述します。

```go
package importer

import (
	"encoding/csv"
	"fmt"
	"io"
)

// ParseInvoices reads CSV rows from r using the header row (id,amount_cents,currency).
// It skips empty lines, rejects negative amounts, and returns all valid InvoiceRow records.
func ParseInvoices(r io.Reader) ([]InvoiceRow, error) {
```

`ParseInvoices` はパッケージ (`encoding/csv`)、パラメーター (`io.Reader`)、開いているタブの構造体 (`InvoiceRow`)、失敗ルール (空行のスキップ、負の金額の拒否) を明示しているため、インラインのゴーストテキストが即座に Go のコードベースに沿った内容になります。

次に **Copilot Chat** では、関連ファイルを明示的に添付し、全体目標から具体的な要件へとプロンプトを構成します。

```text
Update #file:internal/importer/csv.go to support streaming large CSV files without loading the full file into memory.

Requirements:
- Use Go standard library `encoding/csv` and match error wrapping style in #file:internal/importer/errors.go.
- Process rows one at a time via a callback `func(InvoiceRow) error` and stop immediately on callback error.
- Reject negative `amount_cents` or non-3-letter `currency` codes with a descriptive row-numbered error.
- Do not add external third-party dependencies.
```

このプロンプトでは、冒頭で高レベルな目標を示し、`#file` で正確なファイルを固定し、制約を明確に列挙し、最後に依存関係に関する重要な境界条件を配置しています。

:::predict Copilot は `README.md` だけを見た状態で `pandas` を使うインポーターを提案しました。しかし、このリポジトリは Go の `encoding/csv` と、閉じたファイルにある独自の再試行ヘルパーを使います。この2つの不一致を解消するには、どのコンテキスト変更とプロンプト構成が必要ですか。

**回答:** 関連する Go のインターフェースと再試行ヘルパーのファイルを開くか、Chat に明示的に添付します。次に目標を示し、入力、エラー処理、依存関係、戻り値の具体的な制約を続けます。必須の要件はプロンプトの冒頭と末尾に置き、インポーターをレビュー可能な段階に分けます。
:::

:::warning よくある落とし穴
- **プロンプトを送る前に関連するインターフェースやスキーマのタブを閉じてしまう**: `types.go` や `schema.prisma` を閉じたままインライン補完に頼ると、Copilot は記憶からフィールド名を推測せざるを得なくなります。
- **「make this better」のような曖昧な 1 行プロンプトを書く**: 目標指標 (レイテンシ、可読性、エラー処理) や言語制約がなければ、Copilot は任意のデフォルト値を採用してしまいます。
- **1 つのプロンプトでサブシステム全体を要求する**: 巨大なプロンプトは脆く中途半端に統合されたコードを生み出します。連続するステップに分解する方がクリーンでテスト可能な単位になります。
- **重要なセキュリティ制約や API 制約を長文の途中に埋もれさせる**: 必ず守るべき制約はプロンプトの冒頭と末尾に配置してください。
- **`handleData(x)` のような汎用的な関数名を使う**: 貧弱な命名はモデルから意図の手がかりを奪います。明確な名前と型注釈によって補完は自動的に改善されます。
:::

:::exam-lens 試験のポイント
- 各サーフェスで Copilot がコンテキストを決定する方法 (FIM によるカーソル前後のコード、ファイル名と拡張子、隣接する開いているタブ、プロジェクト構造、ワークスペース / リポジトリのインデックス化、`#file`/`@` 参照、custom instructions) を特定できるようにします。
- 推奨されるプロンプト構造 (**全体から始めて具体的に落とし込む**、重要な要件を**冒頭と末尾**に置く、複雑なタスクを小さなサブタスクに分割する、具体例を提供する) を理解しておきます。
- Chat の設定を変更しなくても、関連する隣接ファイルを開くことと説明的な識別子を使うことでインライン補完が改善する理由を認識します。
:::

## まとめ

- Copilot は周囲のコード (FIM)、アクティブなファイル名、開いているエディタータブ、ワークスペースインデックス、明示的なファイル参照から自動的にコンテキストを収集します。
- 適切に構造化されたプロンプトは、全体目標で始まり、具体的な制約が続き、重要なルールを冒頭と末尾に配置します。
- 複雑なタスクを小さなステップに分解し、関数や型にわかりやすい名前を付けることで、より高精度なコードを作成できます。
- 関係のないタブを閉じ、主要なスキーマやインターフェイスのファイルを開いたままにすることで、インライン補完時に不要な情報がコンテキストに混ざるのを防げます。
