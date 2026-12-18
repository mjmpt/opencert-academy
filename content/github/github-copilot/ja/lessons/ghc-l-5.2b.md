---
id: ghc-l-5.2b
exam: github-copilot
lang: ja
title: セキュリティの強化とパフォーマンスの最適化
summary: GitHub Copilot を使って一般的な脆弱性を検出して修正し、アルゴリズム上のボトルネックを最適化します。AI の提案を CodeQL やベンチマークと組み合わせます。
---

## シナリオ

社内分析ポータルのリリース前監査で、レビュアーが2つの問題を発見しました。検索ハンドラーがクエリパラメーターを連結して SQL 文字列を組み立て、`innerHTML` を使ってユーザー名を表示しています。また、バッチレポートのエンドポイントは、ネストしたループとデータベースへの繰り返しアクセスが原因で、10,000件のレコードの処理に14秒かかっています。GitHub Copilot を使って一般的なセキュリティ脆弱性を見つけて修正し、パフォーマンスのボトルネックを最適化するとともに、すべての変更を再現可能なセキュリティスキャンとベンチマークで裏付ける必要があります。

## 知っておくべきこと

### Copilot によるセキュリティ問題の特定と修正

新たに導入されるアプリケーションの不具合の多くは、よく知られた種類に分類できます。**cross-site scripting (XSS)**、**SQL injection**、**cross-site request forgery (CSRF)**、ハードコードされたシークレット、安全でないデシリアライズ、認可チェックの不足などです。GitHub Copilot Chat と Copilot code review は、開発者がこうしたパターンを素早く見つけ、安全な API を使って書き換えるのに役立ちます。

- **SQL injection**: クエリ内の文字列連結やテンプレート補間を、**parameterized queries**（`$1`、`?`、または ORM のバインドパラメーター）に置き換えます。
- **Cross-site scripting (XSS)**: 安全でない DOM の出力先（`innerHTML`、`dangerouslySetInnerHTML`）を、安全なテキスト代入（`textContent`）またはフレームワークによってエスケープされるテンプレートに置き換え、信頼できない入力を検証またはサニタイズします。
- **シークレットと設定の強化**: ハードコードされたキーやトークンを環境変数またはシークレットマネージャーに移し、TLS 検証を強制し、ユーザーリソースにアクセスする前に最小権限のチェックを適用します。

GH-300 で重要な点として、GitHub は、Copilot Chat が一般的な脆弱性の発見と修正を支援する一方で、**包括的なセキュリティ分析を Copilot Chat だけに頼ってはならない**と明示しています。Copilot による修正は、必ず再現可能な **GitHub code scanning (CodeQL)**、**Dependabot**、**secret scanning** と組み合わせてください。

### パフォーマンス最適化の提案

既存のコードがすべての機能テストに合格していても、本番規模の負荷では次の理由で性能が低下することがあります。

- **非効率なアルゴリズム計算量**: ネストしたループで二次時間の `O(n^2)` スキャンを行っている場合、**hashmap/dictionary**（`O(1)` で検索）や数学的なふるいを使うと、実行時間を大幅に短縮できます。
- **冗長な計算と N+1 クエリ**: 不変の値をループ内で再計算したり、ループの反復ごとに SQL クエリを1回ずつ実行したりする代わりに、バッチ処理または `JOIN` を使います。
- **過剰なメモリ割り当て**: 大きな配列を作成したり巨大な文字列をメモリ内で連結したりする代わりに、ストリーミングイテレーターやバッファー付きライターを使います。

Copilot にパフォーマンス最適化を依頼するときは、最適化の**前後の測定**（実行時間、プロファイラーの出力、または `EXPLAIN ANALYZE` のクエリプラン）を必須にし、エッジケースの動作が変わっていないことを確認してください。

| 対象領域 | よくある問題 | Copilot による修正パターン | 必須の再現可能な検証 |
| --- | --- | --- | --- |
| フロントエンド JS の XSS | `el.innerHTML = "Hi " + name` | `el.textContent` または安全な DOM の構築に切り替える | CodeQL JS/TS analysis と XSS unit test |
| SQL injection | `"SELECT ... WHERE id = " + id` | parameterized query のプレースホルダーと入力検証 | CodeQL taint tracking と SQLi を検出する negative test |
| ループ内の線形検索 | 配列のメンバー確認をネストして行う `O(n^2)` | `Set` または hashmap（`dict`）でインデックス化し、`O(1)` で検索する | ベンチマーク比較と同値性テスト |
| N+1 database queries | `for` ループ内で子レコードをクエリする | `WHERE id IN (...)` による単一のバッチクエリ、または `JOIN` クエリ | Database `EXPLAIN ANALYZE` と integration test |
| 素数計算や計算負荷の高い処理 | 項目ごとに単純な試し割りを行う | エラトステネスの篩またはメモ化を使って事前計算する | 計測用ハーネスとベースラインとの一致確認 |

## 実際の進め方

シナリオにある2つの問題に取り組みます。まずセキュリティを強化し、次に測定可能なパフォーマンス改善を行います。

### ステップ 1: XSS と SQL injection を修正する

安全でない JavaScript の DOM レンダラーと Node の SQL ハンドラーがあるとします。

```javascript
// Unsafe before
function displayUser(name) {
  const el = document.getElementById("user-banner");
  el.innerHTML = `Welcome, ${name}`;
}

async function getUserInvoices(db, userId) {
  return db.query(`SELECT id, total_cents FROM invoices WHERE user_id = '${userId}'`);
}
```

Copilot Chat に `#file` でファイルを添付して、次のように依頼します。

```text
Analyze #file:src/portal.js for security vulnerabilities (XSS, SQL injection, missing validation).
Explain each vulnerability briefly and provide a hardened version using safe DOM APIs and parameterized SQL queries without changing valid output.
```

Copilot は `innerHTML` を `textContent` に置き換えて HTML/script injection を無効化し、テンプレート補間をパラメーター化されたクエリのバインドに変えることを提案します。

```javascript
// Hardened after
function displayUser(name) {
  const el = document.getElementById("user-banner");
  el.textContent = `Welcome, ${name}`;
}

async function getUserInvoices(db, userId) {
  return db.query("SELECT id, total_cents FROM invoices WHERE user_id = $1", [userId]);
}
```

CodeQL スキャン（または GitHub Actions の code scanning workflow）を実行し、`name` に `<img src=x onerror=alert(1)>` を、`userId` に `' OR '1'='1` を渡す回帰テストを追加して、修正を確認します。

### ステップ 2: 計算または検索処理のボトルネックを最適化する

レポートスクリプトが、50,000件のトランザクションレコードを20,000件のフラグ付きアカウント ID と照合する際に、ネストしたリスト検索（`if tx.account_id in flagged_list`）を行い、二次時間の実行が発生しているとします。プロファイリング情報と厳密な同値性の条件を含めて、Copilot に次のように依頼します。

```text
Optimize #file:reports/match_flagged.py for time complexity while preserving exact output order and return schema.
Include a short timing harness using `time.perf_counter()` so I can verify speedup on 50,000 records.
```

Copilot は `flagged_list` を Python の `set`（hashmap 検索）または辞書に変換し、照合処理を `O(n * m)` から `O(n + m)` に短縮します。ベンチマーク用ハーネスを最適化の前後で実行し、同じ入力でシリアライズした出力を diff して、高速化したコードが同一の結果を生成することを確認します。

## よくある落とし穴

- **Copilot Chat のセキュリティレビューを CodeQL の代わりにする**: Chat は、コントローラー、ミドルウェア、ORM にまたがる複数ファイルの taint flow を見落とすことがあります。必ず専用の SAST と secret scanning を実行してください。
- **ベンチマークをせずに「最適化」されたコードを受け入れる**: LLM が提案するマイクロ最適化は、実際のボトルネックに効果がないまま、メモリ割り当てを*増やしたり*、可読性を損ねたりすることがあります。最適化の前後で測定してください。
- **パフォーマンス改善で微妙な動作を変えてしまう**: 順序と要素数を維持するよう Copilot に指示していない場合、リストを `set` に切り替えると、重複が暗黙に取り除かれたり、反復順序が変わったりします。
- **AI が生成した修正は非決定的になり得ることを忘れる**: 同じセキュリティプロンプトを2回実行しても、異なる検証ライブラリが提案される場合があります。`.github/copilot-instructions.md` で推奨するサニタイザーを標準化してください。
- **プロファイリング前に最適化する**: インデックスのない SQL クエリを見落とし、起動時にめったに実行されないコードを書き換えても、労力が無駄になります。プロファイラーまたは `EXPLAIN` の出力を、先にプロンプトに貼り付けてください。

## 試験の重点項目

- Copilot が parameterized queries、安全な DOM API、入力検証を使って、一般的なセキュリティ脆弱性（**XSS**、**SQL injection**、**CSRF**、ハードコードされたシークレット）の検出と修正をどのように支援するかを把握する。
- Copilot Chat のセキュリティチェックの限界を理解する。修正には役立ちますが、徹底したセキュリティ分析には **GitHub code scanning (CodeQL)** が必要です。
- ベンチマークと同値性テストで裏付けながら、ネストしたループを hashmaps/sets に置き換える、冗長な計算をなくす、アルゴリズムの効率を高めるといった **パフォーマンス最適化** に Copilot を活用する。

## まとめ

- GitHub Copilot は、XSS や SQL injection などの一般的な問題を特定し、`textContent` や parameterized queries といった具体的な修正を提案します。
- 包括的なセキュリティ保証には、Copilot と併せて再現可能な code scanning (CodeQL)、Dependabot、secret scanning が引き続き必要です。
- パフォーマンスのボトルネックに対して、プロファイラーや計測の情報を提示すると、Copilot はより適切なデータ構造（hashmaps、sets）やアルゴリズムの改善を提案します。
- 最適化の前後で必ずベンチマークを行い、自動テストで出力が一致することを確認します。
