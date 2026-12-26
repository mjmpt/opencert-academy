---
id: lpiweb-l-020
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-035.3
lang: en
title: Use Node.js SQLite statements safely
summary: Connect a Node.js service to SQLite and use prepared statements for single-table reads and writes.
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

:::brief Scenario
A community workshop has a Node.js page for tracking loaner laptops. Staff need to create a record, list open devices, update a return date, and remove a duplicate entry. A recent bug report shows that a search value containing SQL syntax changed the query, so the team is replacing string-built SQL with prepared statements.
:::

## What you need to know

### One table can support a useful workflow

SQLite stores relational data in tables. A table defines columns and rows, and SQL statements operate on them. A modest equipment register can use one `loans` table with an integer identifier, an asset tag, borrower name, checkout date, and optional returned date. The primary key gives each row a stable identifier for later updates and deletes.

Column constraints protect basic data quality at the database boundary. `NOT NULL` prevents a missing value in a required column. `UNIQUE` prevents duplicate values where duplicates are invalid, such as a loan reference. `CHECK` can restrict a value to an allowed range or set. Application validation remains useful for clear feedback, while database constraints protect the data if another code path writes to the database.

SQLite uses flexible typing rules, so choose the declared types and constraints deliberately. Store dates in a consistent representation and compare them consistently. A common application convention is an ISO-style date string, but the schema and application must agree. Keep the first exercise to one table and a small set of explicit columns so that each operation is easy to review.

### CRUD operations name the intended rows

Create uses `INSERT`, read uses `SELECT`, update uses `UPDATE`, and delete uses `DELETE`. A `SELECT` should name the columns it needs rather than relying on `SELECT *` in a public response. A filter in `WHERE` limits the target rows. Without a `WHERE` clause, an update or delete applies to every row in the table.

For a single-record change, filter by the primary key or another unique key. After an update or delete, check the API's change count when the application needs to distinguish an existing row from a nonexistent identifier. Do not silently report success if no row matched. For deletes, confirm the record identity through authorization and business rules before issuing the statement.

### Prepared statements keep values separate from SQL

Never build a statement by concatenating user input into SQL text. A value such as a search term is data, not SQL syntax. A prepared statement uses placeholders in the SQL and binds values separately. The SQLite engine can then treat a submitted string as a value rather than executable query structure.

Placeholders represent values, not table names, column names, or sort directions. If a user can choose a sort option, map a small set of allowed labels to fixed SQL fragments in application code. Do not attempt to bind an identifier as if it were a value. Keep the SQL structure controlled by the program and bind all changing data.

Node.js provides a built-in `node:sqlite` API in current versions. `DatabaseSync` provides a synchronous API, which is straightforward for a small local example but blocks the event loop while a database operation runs. It is not automatically suitable for a high-throughput server or long-running queries. The selected Node.js version must support the API, and deployment should use a version documented for the application.

With a prepared statement, `.get()` retrieves one row, `.all()` retrieves matching rows, and `.run()` executes a write. Bind parameters in the documented order or by their supported names. Close the database when the process lifecycle ends. In a long-lived service, open it during application setup and avoid creating a new connection for every route request.

### Transactions and operational boundaries

Each individual SQL statement is atomic, but a multi-step business operation may need a transaction so that related changes commit together or roll back together. The basic single-table objective can be practiced without complex transactions, yet the same principle matters when a later application performs multiple dependent writes.

SQLite is an embedded database stored in a file. The application must protect the file with appropriate filesystem permissions and backups. Avoid placing a writable database under a public static directory. Do not expose raw SQL errors or database paths to an end user. Log enough operational context for diagnosis without logging secrets or unnecessary personal data.

## How it works in practice

The workshop uses the built-in Node API and keeps database operations behind small functions. The example creates the table if needed, inserts an approved loan, and reads only the fields needed by the page.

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

The placeholders are positional. The values passed to `.run()` are not inserted into the SQL source string. The open-loan query selects explicit columns and uses `IS NULL`, which is the appropriate test for a missing return date. A comparison such as `returned_on = NULL` does not express the same test in SQL.

The route should validate user input before calling the database layer, while the statement still binds every value. Validation and parameterization solve different problems. Validation checks whether a value is acceptable to the application. Parameterization prevents the value from changing the SQL structure.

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

Before exposing this function from a route, verify the caller may modify the selected loan. If the returned result reports zero changed rows, present a not-found outcome rather than claiming that a return was recorded. A delete route should have an explicit confirmation or equivalent workflow when accidental removal would matter.

Test the data layer with values that include apostrophes and SQL punctuation. A borrower name such as `O'Neil` should be stored as text. A string resembling a condition should not broaden a query. Also test duplicate identifiers, missing required values, an unknown row ID, and a query that intentionally returns no rows. These checks exercise both the SQL and the application behavior around it.

## Comparison

| Operation | SQL form | Safe application pattern |
|---|---|---|
| Create a row | `INSERT INTO ... VALUES (...)` | Bind each changing value |
| Retrieve rows | `SELECT columns FROM ... WHERE ...` | Bind filter values and limit selected fields |
| Change a row | `UPDATE ... SET ... WHERE id = ?` | Include a precise predicate and inspect changes |
| Remove a row | `DELETE FROM ... WHERE id = ?` | Authorize first and target a unique row |
| Choose a column name | SQL identifier | Map user choice to a fixed allowlist, do not bind it |

### Worked diagnostic: a bound value cannot repair a missing row predicate

The workshop prepares `UPDATE loans SET returned_on = ? WHERE id = ?` and calls it with a date and a loan identifier. A separate write statement is prepared as `DELETE FROM loans WHERE id = ?`. Both keep changing values separate from SQL text, but parameterization alone does not prove the target row is correct. If an update reports zero changed rows, the supplied identifier may not exist; the route should report not found rather than claiming success. Before a delete, verify authorization and the selected unique identifier. Test a valid row, an unknown row ID, and a text value containing SQL punctuation in a field. The punctuation should remain data, while the `WHERE` condition should still limit the write to the intended row.

:::predict A prepared update binds a date and ID and reports zero changed rows. A request still receives a success message. What should the route verify before reporting the update as complete?
Inspect the database change count and treat zero affected rows as an unmatched identifier, then return a not-found outcome. Binding protects SQL structure but does not confirm that a row matched or that the caller may modify it. Keep the precise `WHERE id = ?` predicate and authorize before writing.
:::

```oca-lab
{
  "id": "lpiweb-l-020-bind-sql-values-and-check-row-result",
  "type": "branch",
  "title": "Bind SQL values and check the row result",
  "prompt": "Keep request data separate from SQL and verify the target row outcome.",
  "trademark": "Illustrative Node.js and SQLite exercise based on documented APIs.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A search field can contain `O'Neil` or SQL punctuation. Which query form keeps the search value from changing the SQL structure?",
      "choices": [
        {
          "label": "Concatenate the submitted text into the SQL string after replacing apostrophes.",
          "verdict": "avoid",
          "outcome": "Manual escaping is fragile and leaves query structure dependent on input.",
          "explain": "Use the database driver's parameter binding."
        },
        {
          "label": "Bind the table name as a placeholder and concatenate the borrower value.",
          "verdict": "avoid",
          "outcome": "Placeholders bind values, not table identifiers, and the user value remains unsafe.",
          "explain": "Keep identifiers fixed and bind every changing value."
        },
        {
          "label": "Prepare `SELECT id, borrower FROM loans WHERE borrower = ?` and bind the submitted value.",
          "verdict": "best",
          "outcome": "The value is passed separately and SQLite treats it as data.",
          "explain": "A placeholder represents a value, not SQL syntax.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "An update uses `UPDATE loans SET returned_on = ? WHERE id = ?` and returns zero changes for ID 99. What should the route report?",
      "choices": [
        {
          "label": "Return success because the statement executed without a SQL error.",
          "verdict": "avoid",
          "outcome": "Execution success does not mean a row matched the identifier.",
          "explain": "Inspect the change count before claiming the record was updated."
        },
        {
          "label": "Return a not-found outcome and retain authorization and date validation checks.",
          "verdict": "best",
          "outcome": "The response matches the absence of a target row while preserving other safeguards.",
          "explain": "A precise predicate and a zero-row result are meaningful evidence."
        },
        {
          "label": "Retry the same write without the `WHERE` clause.",
          "verdict": "avoid",
          "outcome": "Removing the predicate could update every loan in the table.",
          "explain": "Never broaden a write to hide an unmatched identifier."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Concatenating a search term into SQL.** Prepare the SQL and bind the term as a value.
- **Forgetting `WHERE` on a write.** Review update and delete statements for a predicate before execution.
- **Using `= NULL`.** Use `IS NULL` or `IS NOT NULL` for null checks.
- **Assuming parameter binding validates business data.** Validate required fields, formats, and allowed values separately.
- **Binding a table or column name.** Parameters are for values; select identifiers from fixed application choices.
- **Ignoring a zero-row result.** Report that the requested identifier did not match a record.
:::

:::exam-lens Exam focus
- Identify the SQL statement used to create, read, update, and delete one table's rows.
- Explain why prepared statements are used for values from a request.
- Choose a `WHERE` predicate that limits an update or delete to the intended row.
- Recognize primary keys and basic constraints as protections for row identity and required data.
- Distinguish input validation from SQL parameter binding.
:::

## Summary

- A primary key provides a stable row identifier for single-record changes.
- `INSERT`, `SELECT`, `UPDATE`, and `DELETE` implement basic table operations.
- Prepared statements keep request values separate from SQL structure.
- A precise `WHERE` condition prevents accidental whole-table changes.
- Validate data, check affected rows, and protect the database file operationally.
