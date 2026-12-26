---
id: lpiweb-l-020
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-035.3
lang: ja
title: Node.js SQLite ステートメントを安全に使う
summary: Node.js サービスを SQLite に接続し、単一テーブルの読み取りと書き込みにプリペアドステートメントを使用します。
origin: ai-draft
sources:
- url: https://nodejs.org/api/sqlite.html
  title: SQLite (Node.js API)
  checked: '2026-12-13'
  expect:
  - database.prepare(sql[, options])
  - Binding parameters
- url: https://www.sqlite.org/lang_expr.html
  title: SQL Language Expressions (SQLite)
  checked: '2026-12-13'
  expect:
  - Parameters
  - question mark
- url: https://www.sqlite.org/lang_createtable.html
  title: CREATE TABLE (SQLite)
  checked: '2026-12-13'
  expect:
  - PRIMARY KEY
  - NOT NULL
- url: https://www.sqlite.org/lang_update.html
  title: UPDATE (SQLite)
  checked: '2026-12-13'
  expect:
  - WHERE clause
status: draft
---

:::brief シナリオ
地域のワークショップでは、貸し出し用ノートパソコンを管理する Node.js ページを使っています。スタッフは、レコードの作成、貸し出し中の端末の一覧表示、返却日の更新、重複エントリの削除を行う必要があります。最近のバグ報告では、SQL 構文を含む検索値によってクエリが変更されたことが判明したため、チームは文字列を組み立てて SQL を作成する方法をプリペアドステートメントに置き換えています。
:::

## 知っておくべきこと

### 1 つのテーブルで便利なワークフローを実現できる

SQLite はリレーショナルデータをテーブルに保存します。テーブルは列と行を定義し、SQL ステートメントはそれらを操作します。簡易な備品台帳では、整数の識別子、資産タグ、借用者名、貸し出し日、任意の返却日を持つ `loans` テーブルを 1 つ使用できます。主キーにより各行に安定した識別子が付与され、後から更新や削除を行う際に利用できます。

列制約は、データベースの境界で基本的なデータ品質を保護します。`NOT NULL` は必須列の値が欠落するのを防ぎます。`UNIQUE` は、貸し出し参照番号のように重複が無効な項目で、値の重複を防ぎます。`CHECK` は、値を許可された範囲または集合に制限できます。明確なフィードバックを返すにはアプリケーションでの検証が引き続き有用ですが、データベース制約は別のコード経路からデータベースに書き込まれる場合にもデータを保護します。

SQLite は柔軟な型付け規則を使用するため、宣言する型と制約を慎重に選びます。日付は一貫した形式で保存し、一貫した方法で比較します。アプリケーションでよく使われる規約の 1 つは ISO 形式の日付文字列ですが、スキーマとアプリケーションで形式を一致させる必要があります。最初の演習では 1 つのテーブルと少数の明示的な列に絞り、各操作を簡単に確認できるようにします。

### CRUD 操作で対象の行を指定する

作成には `INSERT`、読み取りには `SELECT`、更新には `UPDATE`、削除には `DELETE` を使用します。`SELECT` では必要な列を指定し、公開レスポンスで `SELECT *` に依存しないようにします。`WHERE` のフィルターは対象行を限定します。`WHERE` 句がない場合、更新または削除はテーブル内のすべての行に適用されます。

1 件のレコードを変更するときは、主キーまたは別の一意キーで絞り込みます。アプリケーションで既存の行と存在しない識別子を区別する必要がある場合は、更新または削除の後に API の変更件数を確認します。一致する行がなかった場合に、成功したと報告してはいけません。削除する場合は、ステートメントを実行する前に、認可とビジネスルールに従ってレコードの識別情報を確認します。

### プリペアドステートメントで値と SQL を分離する

ユーザー入力を SQL テキストに連結してステートメントを作成してはいけません。検索語のような値はデータであり、SQL 構文ではありません。プリペアドステートメントでは、SQL 内にプレースホルダーを置き、値を別途バインドします。これにより SQLite エンジンは、送信された文字列を実行可能なクエリ構造ではなく値として扱えます。

プレースホルダーが表すのは値であり、テーブル名、列名、並べ替え方向ではありません。ユーザーが並べ替えオプションを選べる場合は、少数の許可されたラベルを、アプリケーションコード内の固定 SQL 断片に対応付けます。識別子を値のようにバインドしようとしてはいけません。SQL の構造はプログラムで管理し、変化するデータはすべてバインドします。

現在の Node.js バージョンには、組み込みの `node:sqlite` API が用意されています。`DatabaseSync` は同期 API を提供します。小規模なローカルの例では扱いやすい一方、データベース操作の実行中はイベントループをブロックします。高スループットのサーバーや長時間実行されるクエリに自動的に適しているわけではありません。選択した Node.js バージョンがこの API に対応している必要があり、デプロイではアプリケーション向けに記載されたバージョンを使用します。

プリペアドステートメントでは、`.get()` は 1 行を取得し、`.all()` は一致する行を取得し、`.run()` は書き込みを実行します。文書化された順序またはサポートされている名前でパラメーターをバインドします。プロセスのライフサイクルが終了するときにデータベースを閉じます。長時間稼働するサービスでは、アプリケーションのセットアップ時にデータベースを開き、ルートリクエストごとに新しい接続を作成しないようにします。

### トランザクションと運用上の境界

個々の SQL ステートメントはアトミックですが、複数の手順から成るビジネス操作では、関連する変更をまとめてコミットまたはロールバックできるよう、トランザクションが必要になる場合があります。基本的な単一テーブルの目標は複雑なトランザクションなしで練習できますが、後続のアプリケーションで依存関係のある複数の書き込みを行う場合にも同じ原則が重要です。

SQLite はファイルに保存される組み込みデータベースです。アプリケーションは適切なファイルシステム権限とバックアップによってファイルを保護する必要があります。書き込み可能なデータベースを公開静的ディレクトリに置かないでください。エンドユーザーに生の SQL エラーやデータベースのパスを公開してはいけません。秘密情報や不要な個人データを記録せず、診断に必要な運用上の情報を十分にログに残します。

## 実際の動作

このワークショップでは組み込み Node API を使い、データベース操作を小さな関数の中にまとめます。例では必要に応じてテーブルを作成し、承認済みの貸し出しを登録して、ページに必要なフィールドだけを読み取ります。

```js
const { DatabaseSync } = require('node:sqlite');

const db = new DatabaseSync('workshop.sqlite');
db.exec(`
  CREATE TABLE IF NOT EXISTS loans (
    id INTEGER PRIMARY KEY,
    asset_tag TEXT NOT NULL,
    borrower TEXT NOT NULL,
    checked_out_on TEXT NOT NULL,
    returned_on TEXT
  )
`);

const insertLoan = db.prepare(`
  INSERT INTO loans (asset_tag, borrower, checked_out_on)
  VALUES (?, ?, ?)
`);
const listOpen = db.prepare(`
  SELECT id, asset_tag, borrower, checked_out_on
  FROM loans
  WHERE returned_on IS NULL
  ORDER BY checked_out_on, id
`);

insertLoan.run('LT-204', 'Mina Patel', '2026-12-13');
const openLoans = listOpen.all();
console.log(openLoans);
```

プレースホルダーは位置指定です。`.run()` に渡す値は SQL のソース文字列に挿入されません。貸し出し中の端末を検索するクエリは明示的な列を選択し、返却日が欠落しているかどうかを調べる適切な方法である `IS NULL` を使用します。`returned_on = NULL` のような比較では、SQL で同じ判定を表せません。

ルートから呼び出す前に、データベース層を呼び出すユーザー入力を検証する必要があります。それでも、ステートメントではすべての値をバインドします。検証とパラメーター化は異なる問題を解決します。検証は、値がアプリケーションで許容されるかを確認します。パラメーター化は、値によって SQL の構造が変わるのを防ぎます。

```js
const updateReturn = db.prepare(`
  UPDATE loans SET returned_on = ? WHERE id = ?
`);
const deleteLoan = db.prepare('DELETE FROM loans WHERE id = ?');

function markReturned(id, returnedOn) {
  if (!Number.isInteger(id) || id < 1) {
    throw new TypeError('A positive loan identifier is required');
  }
  if (typeof returnedOn !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(returnedOn)) {
    throw new TypeError('Use a date in YYYY-MM-DD form');
  }
  return updateReturn.run(returnedOn, id);
}
```

この関数をルートから公開する前に、呼び出し元に選択した貸し出しレコードを変更する権限があることを確認します。結果が変更行数ゼロを示す場合は、返却を記録したと主張せず、見つからなかったことを示します。誤削除が問題になる場合、削除ルートには明示的な確認または同等のワークフローを設けます。

アポストロフィや SQL の句読記号を含む値を使って、データ層をテストします。`O'Neil` のような借用者名はテキストとして保存される必要があります。条件式に見える文字列を使っても、クエリの対象が拡大してはいけません。また、識別子の重複、必須値の欠落、不明な行 ID、意図的に行を返さないクエリもテストします。これらの確認で、SQL とその周辺にあるアプリケーションの動作の両方を検証できます。

## 比較

| 操作 | SQL 形式 | 安全なアプリケーションパターン |
|---|---|---|
| 行を作成する | `INSERT INTO ... VALUES (...)` | 変化する各値をバインドする |
| 行を取得する | `SELECT columns FROM ... WHERE ...` | フィルター値をバインドし、選択するフィールドを限定する |
| 行を変更する | `UPDATE ... SET ... WHERE id = ?` | 明確な条件を含め、変更件数を確認する |
| 行を削除する | `DELETE FROM ... WHERE id = ?` | 先に認可を行い、一意な行を対象にする |
| 列名を選択する | SQL 識別子 | ユーザーの選択を固定の許可リストに対応付け、バインドしない |

### 診断例: 値をbindしても行のpredicate不足は修復できない

workshopでは`UPDATE loans SET returned_on = ? WHERE id = ?`をprepareし、日付とloan IDを渡します。別のwrite文は`DELETE FROM loans WHERE id = ?`としてprepareされています。どちらも変更値をSQLテキストから分離しますが、パラメーター化だけでは対象行が正しいと証明できません。更新結果が変更行数0を示す場合、指定IDが存在しない可能性があるため、成功と表示せずnot foundを返します。削除前には、認可と一意なIDの選択を確認します。有効な行、存在しない行ID、SQL句読点を含むテキスト値をテストしてください。句読点はデータのままであり、`WHERE`条件は書き込み対象を意図した行に限定する必要があります。

:::predict prepare済みのupdateに日付とIDをbindしたところ、変更行数が0でした。それでもリクエストには成功メッセージが返ります。更新完了を報告する前にルートは何を確認しますか?
データベースの変更行数を確認し、対象行がない場合はID不一致としてnot foundを返します。bindingはSQL構造を保護しますが、行に一致したことや呼び出し元に変更権限があることは確認しません。正確な`WHERE id = ?`predicateを保ち、書き込み前に認可してください。
:::

```oca-lab
{
  "id": "lpiweb-l-020-bind-sql-values-and-check-row-result",
  "type": "branch",
  "title": "SQLの値をbindし、行の結果を確認する",
  "prompt": "リクエストデータをSQLから分離し、対象行の結果を検証します。",
  "trademark": "文書化されたAPIに基づくNode.jsとSQLiteの例題です。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "検索欄には`O'Neil`やSQL句読点が入る場合があります。検索値によってSQL構造が変わらない形式はどれですか。",
      "choices": [
        {
          "label": "アポストロフィを置換してから送信文字列をSQL文へ連結する。",
          "verdict": "avoid",
          "outcome": "手動のescapeは壊れやすく、入力に依存するクエリ構造が残ります。",
          "explain": "データベースdriverのparameter bindingを使ってください。"
        },
        {
          "label": "テーブル名をplaceholderでbindし、借り手値は連結する。",
          "verdict": "avoid",
          "outcome": "placeholderはテーブル識別子をbindできず、ユーザー値も安全になりません。",
          "explain": "識別子は固定し、変化する値はすべてbindしてください。"
        },
        {
          "label": "`SELECT id, borrower FROM loans WHERE borrower = ?`をprepareし、送信値をbindする。",
          "verdict": "best",
          "outcome": "値が個別に渡され、SQLiteはデータとして扱います。",
          "explain": "placeholderは値を表し、SQL構文を表しません。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "updateは`UPDATE loans SET returned_on = ? WHERE id = ?`を使い、ID 99で変更数0を返しました。ルートは何を報告しますか。",
      "choices": [
        {
          "label": "SQLエラーなしでstatementが実行されたため成功を返す。",
          "verdict": "avoid",
          "outcome": "実行成功はIDに一致する行があったことを意味しません。",
          "explain": "レコードを更新したと報告する前に変更数を確認してください。"
        },
        {
          "label": "not foundを返し、認可と日付検証の確認を維持する。",
          "verdict": "best",
          "outcome": "対象行がないことに応じた結果となり、他の保護も維持されます。",
          "explain": "正確なpredicateと変更数0は意味のある証拠です。"
        },
        {
          "label": "同じwriteを`WHERE`句なしで再試行する。",
          "verdict": "avoid",
          "outcome": "predicateを削除するとテーブルの全loanが更新される可能性があります。",
          "explain": "ID不一致を隠すためにwriteの対象を広げないでください。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **検索語を SQL に連結する。** SQL を準備し、検索語を値としてバインドします。
- **書き込みで `WHERE` を忘れる。** 実行前に、更新と削除のステートメントに条件があることを確認します。
- **`= NULL` を使う。** NULL の確認には `IS NULL` または `IS NOT NULL` を使います。
- **パラメーターのバインドでビジネスデータも検証されると思い込む。** 必須フィールド、形式、許可された値は別途検証します。
- **テーブル名または列名をバインドする。** パラメーターは値に使います。識別子はアプリケーションで固定された選択肢から選びます。
- **変更行数ゼロの結果を無視する。** 要求された識別子に一致するレコードがなかったことを報告します。
:::

:::exam-lens 試験のポイント
- 1 つのテーブルの行を作成、読み取り、更新、削除する SQL ステートメントを特定する。
- リクエストから受け取った値にプリペアドステートメントを使う理由を説明する。
- 更新または削除を対象の行に限定する `WHERE` 条件を選ぶ。
- 主キーと基本的な制約が、行の識別と必須データの保護に使われることを認識する。
- 入力の検証と SQL パラメーターのバインドを区別する。
:::

## まとめ

- 主キーは、1 件のレコードを変更する際に安定した行識別子を提供します。
- `INSERT`、`SELECT`、`UPDATE`、`DELETE` は基本的なテーブル操作を実行します。
- プリペアドステートメントは、リクエストの値と SQL の構造を分離します。
- 明確な `WHERE` 条件により、誤ってテーブル全体を変更するのを防ぎます。
- データを検証し、影響を受けた行数を確認して、運用面でデータベースファイルを保護します。
