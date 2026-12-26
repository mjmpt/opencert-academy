---
id: ghc-l-5.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-5.1
lang: ja
title: コード生成、リファクタリング、ドキュメント作成、コンテキスト切り替えの削減
summary: GitHub Copilot を使って定型コードを生成し、読みにくい関数をリファクタリングし、ドキュメントを作成して、なじみのないコードベースでも作業の流れを保ちます。
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/refactor-code/improve-code-readability
  title: Improving code readability and maintainability (GitHub Docs)
  checked: 2026-12-18
  expect:
  - descriptive variable names
  - nested logic
  - code readability
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/refactor-code/refactor-design-patterns
  title: Refactoring code to use design patterns (GitHub Docs)
  checked: 2026-12-18
  expect:
  - design patterns
  - maintainable
  - factory
- url: https://learn.microsoft.com/en-us/training/modules/developer-use-cases-for-ai-with-github-copilot/
  title: Developer use cases for AI with GitHub Copilot (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - productivity
  - software development lifecycle
  - github copilot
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
新しく採用されたフルスタックエンジニアが、ドキュメントのない 4,000 行の Python と TypeScript のサービスを引き継ぎました。そこには深くネストされた `if/else` チェーン、意味が分かりにくい一文字のパラメーター（`a`、`b`、`c`）、そして API の docstring が一つもありません。なじみのない regex を理解したり、モジュールを追跡したり、README のセクションを作成したりするたびに、ブラウザーのタブを十個も行き来して作業の勢いが失われます。開発者がワークスペース内で作業の流れを保ちながら、GitHub Copilot によってコード生成、リファクタリング、ドキュメント作成、コードベースの学習をどのように加速できるかを示す必要があります。
:::

## 知っておくべきこと

### コード生成とコンテキスト切り替えの削減

GitHub Copilot は、構文の確認、regex の構築、定型コードのひな形作成、リポジトリに関する質問をエディター、ターミナル CLI、またはプルリクエスト画面内で行えるため、コンテキストの切り替えを減らします。

- **定型コード、データモデル、regex**: 説明的なコメントや型定義を使ってインライン補完を利用し、DTO、シリアライザー、CLI 引数パーサー、検証済みの正規表現をひな形から作成できます。フォーラムを検索するためにファイルから離れる必要はありません。
- **なじみのないコードベースの学習を加速**: 多数のファイルを順番に読んだり、チームメイトの作業を中断したりする代わりに、複雑なモジュールを選択し、Copilot Chat（**Ask** モード、または `@workspace` / `#file` を使用）に、リポジトリ内の実際の型を使って実行フローの要約、依存関係の整理、言語特有の機能（Go のチャネル、Rust のライフタイム、Python のデコレーターなど）の説明を依頼できます。
- **SDLC の作業の流れを維持**: Software Development Lifecycle 全体を通じて、IDE で最初のひな形を生成し、Copilot CLI または Copilot Spaces でリポジトリの履歴や issue を確認し、GitHub.com で PR の差分を要約できます。ツールを何度も切り替える必要はありません。

### 可読性と保守性を高めるリファクタリング

GitHub は、外から観察できる動作を変えずに Copilot で保守性を高める、具体的で効果の高いリファクタリングのワークフローを紹介しています。

- **分かりにくい識別子の名前変更**: インラインチャットまたは Chat プロンプトを使い、意味の分かりにくいパラメーター名（`a, b, c`）を自己説明的な名前（`name, age, revealAge`）に置き換えます。
- **ネストされた条件分岐と連続する `if/else` チェーンを平坦化**: 多段にネストされた `if` ブロックを早期 return（ガード節）に変換し、長く連続する `if/elif` の分岐を辞書や map による検索、またはポリモーフィズムに置き換えます。
- **大きすぎる関数を分割**: モノリシックな関数を、単一の責務を持つ、単体テストしやすい小さなヘルパー関数に分割します。
- **デザインパターンを適用**: オブジェクト生成の繰り返しや密結合したイベントハンドラーを、複雑さに応じて **Factory**、**Strategy**、**Observer** などの標準的なパターンにリファクタリングします。

### ドキュメントの生成

Copilot は、次の 3 つの粒度で技術ドキュメント作成を加速します。

1. **インライン docstring と API コメント**: `/doc` またはインラインチャットを使って、実装に基づき、パラメーター、戻り値、発生する例外を正確に説明する JSDoc、Google 形式の Python docstring、Go doc コメントを生成します。
2. **テンプレートと README ファイル**: Copilot Chat に、リポジトリ内の実際のスクリプトに基づく、セットアップ、設定、使用例、コントリビューションの手順を含む `README.md` のテンプレート作成を依頼します。
3. **アーキテクチャ図と PR の要約**: 既存のモジュールから Mermaid のフローチャートやシーケンス図を生成し、Copilot のプルリクエスト要約を使って、レビュー担当者が意図をすぐ理解できるようにします。

| 生産性向上タスク | 最適な Copilot の利用画面 | 推奨するプロンプトの方法 | 人による検証手順 |
| --- | --- | --- | --- |
| 定型コードと regex の生成 | インライン候補または Inline Chat | 型付きシグネチャ、説明的なコメント、2 つのテストケースを書く | 有効な入力と不正な入力の両方で単体テストを実行する |
| ネストされたロジックのリファクタリング | Inline Chat または Edit モード | 「戻り値を正確に維持し、早期 return / map 検索を使う」と指定する | リファクタリングの前後で既存のテストスイートを実行する |
| デザインパターンへのリファクタリング | Chat / Agent モード | 対象のパターン（Factory、Strategy）を指定し、呼び出し元を `#file` で添付する | 抽象化によって過剰設計にならず、結合度が下がることを確認する |
| docstring と README | `/doc` または Chat（`Ask` モード） | `#file:package.json` または `#file:src/` を参照し、実際のコマンドに基づかせる | ドキュメントに記載されたすべてのフラグ、コマンド、戻り値のエラーがコードと一致することを確認する |
| なじみのないコードベースへのオンボーディング | Chat（`Ask` モード）または Copilot Spaces | 選択したモジュールのエントリーポイント、データフロー、副作用を尋ねる | エディターで引用されたファイルパスと行参照を抜き取り確認する |

## 実際の使用例

引き継いだサービスで、実際にリファクタリングとドキュメント作成を進める例を見てみましょう。`src/pricing/discount.py` に、意味が分かりにくく、深くネストされた関数があるとします。

```python
def calc(a, b, c, d):
    if a is not None:
        if b > 0:
            if c == "vip":
                return b * 0.8
            elif c == "partner":
                return b * 0.85
            elif c == "staff":
                if d:
                    return b * 0.7
                else:
                    return b * 0.9
            else:
                return b
        else:
            return 0
    else:
        return 0
```

リファクタリングの前に、動作を固定するテストが存在しない場合は、Ask モードを使って特性テストを生成します。次に関数を選択し、Inline Chat（または Edit モードの Chat）を開いて、制約を明示したプロンプトを入力します。

```text
#file:src/pricing/discount.py のこの関数を、戻り値やエッジケースの動作を変更せずにリファクタリングしてください。
1. パラメーター名を説明的な名前（`account_id`、`subtotal`、`tier`、`is_verified`）に変更します。
2. 早期 return を使って深いネストをなくします。
3. 固定レートの `tier` に関する `if/elif` チェーンを辞書のマッピングに置き換えます。
4. パラメーターと戻り値の動作を説明する、簡潔な Python docstring を追加します。
```

Copilot は、すっきりと平坦なロジックを提案します。

```python
TIER_RATES = {
    "vip": 0.8,
    "partner": 0.85,
}


def calculate_discounted_total(
    account_id: str | None,
    subtotal: float,
    tier: str,
    is_verified: bool,
) -> float:
    """Return the discounted subtotal for a customer tier while preserving zero floors."""
    if account_id is None or subtotal <= 0:
        return 0
    if tier in TIER_RATES:
        return subtotal * TIER_RATES[tier]
    if tier == "staff":
        return subtotal * (0.7 if is_verified else 0.9)
    return subtotal
```

次に、`grep -rn "calc(" src/ tests/` を実行するか、Agent モード / Edit モードに作業対象内の呼び出し元を更新するよう依頼し、続けて `pytest` を再実行してすべての呼び出し元とテストが通ることを確認します。

### 実例診断: リファクタリングを受け入れる前に動作を確認する

リファクタリングが成功したと言えるのは、構造を改善しつつ契約を変えていない場合です。例の calc(a,b,c,d) には、None、正の値、vipカテゴリ、フォールバック経路によって動作が変わる分岐があります。生成された calculate_discounted_total は読みやすく見えても、ゼロを欠損値として扱ったり、vip以外に割引を適用したり、フォールバックの戻り値を変えたりする可能性があります。バージョンを比較する前に、従来の分岐条件を確認し、期待結果を書き出してください。

動作表を使うとレビューが具体的になります。None入力、ゼロ、正のvip金額、正の非vip金額、現在の関数が受け入れる負のケースを含めます。各入力について以前の出力を記録し、同じ入力で両方の実装を実行します。負の金額を拒否すべきなら、それは別の動作変更です。クリーンアップに隠さず、明示的に提案してテストしてください。関数名やパラメーター順序を変える前に呼び出し元を検索します。

同じ方針は生成されたコメントやドキュメントにも当てはまります。docstringには提案する設計ではなく、例外や境界動作を含め、現在のコードが実際に行うことを記述します。リファクタリング後は差分を確認し、既存のテストスイートを実行して、カバレッジのない分岐には対象を絞ったテストを追加します。テストのアサーションが生成実装とは独立して要件を表している範囲でのみ、テストスイートの成功は有用です。

:::predict 証拠: calc は小計がゼロのとき0を返しますが、提案された calculate_discounted_total はゼロを欠損と見なしてNoneを返します。既存のテストにはゼロのケースがありません。これは安全なリファクタリングですか。どの証拠を追加すべきですか。
動作を維持する変更ではありません。既存の契約に基づくゼロ小計のケースを追加し、旧版と新版の結果を比較してから、実装を修正するか意図的な契約変更の承認を得てください。テストスイートはこの分岐をカバーしていません。
:::

:::warning よくある落とし穴
- **既存テストなしでのリファクタリング**: テストで動作を確認する前に Copilot にネストされた条件分岐を書き換えさせると、エッジケース（`subtotal == 0` と負の値など）の扱いが気付かないうちに変わることがあります。
- **単純なコードへの重いデザインパターンの適用**: Copilot に、単純な 2 つのクラスへ Factory や Observer を導入するよう依頼すると、明瞭さの向上ではなく不要な定型コードが増えます。
- **生成されたドキュメントのコマンドを検証せずに受け入れる**: `package.json` や `Makefile` がコンテキストに含まれていない場合、Copilot は README に実在しそうな CLI フラグや環境変数名を作り出すことがあります。
- **インシデント対応時に Copilot の説明を鵜呑みにする**: プレッシャーのある状況で、なじみのないコードベースを学ぶときは、Copilot の要約を地図として扱い、正確な分岐条件をソースファイルで直接確認します。
- **リポジトリ全体の呼び出し元を更新せずに公開関数の名前を変更する**: 単一関数に対する Inline Chat では、閉じたファイル内の呼び出し箇所は自動で名前変更されません。IDE の名前変更リファクタリング、または複数の呼び出し元を対象にした Edit / Agent モードを使います。
:::

:::exam-lens 試験の重点項目
- GH-300 の主要な生産性向上ワークフロー、つまり **コード生成**（定型コード、コメントからのコード生成、regex）、**リファクタリング**（説明的な名前、ガード節、`if/else` チェーンの平坦化、デザインパターン）、**ドキュメント作成**（docstring、README テンプレート、図）を認識する。
- Copilot が **学習を加速**（なじみのないコードの要約、コンテキスト内での構文や API の説明）し、IDE と CLI 内で **コンテキスト切り替えを減らす**方法を説明する。
- リファクタリング中の動作維持に既存テストと明示的な制約（「すべての戻り値を維持する」）が必要な理由を理解する。
:::

## まとめ

- GitHub Copilot は、エディター内で定型コードを生成し、なじみのないモジュールを説明し、読みづらいコードをリファクタリングし、ドキュメントの草案を作成することで、開発者の作業の流れを保ちます。
- 効果の高いリファクタリングには、説明的な変数名、早期 return のガード節、長い `if/elif` チェーンの代わりとなる辞書による振り分け、目的を絞ったデザインパターンがあります。
- 実際のプロジェクトファイルに基づくドキュメント作成のプロンプトを使うと、README、docstring、図が実際のコマンドやシグネチャを反映します。
- リファクタリングの前に必ずテストで動作を固定し、名前を変更したシンボルがすべての呼び出し元に反映されていることを確認します。
