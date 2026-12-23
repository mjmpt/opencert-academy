---
id: pcpp1-l-039
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-5.1
lang: en
title: Commit reliable SQLite updates
summary: Use sqlite3 connections, cursors, parameterized SQL, and explicit transaction boundaries to update an application
  database safely.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/sqlite3.html
  title: sqlite3, DB-API 2.0 interface for SQLite databases
  checked: '2026-12-23'
  expect:
  - DB-API 2.0 interface for SQLite databases
  - Connection objects
- url: https://docs.python.org/3/library/sqlite3.html#transaction-control
  title: sqlite3 transaction control
  checked: '2026-12-23'
  expect:
  - Transaction control
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A partially saved report leaves database rows out of sync

A small equipment service company records technician assignments in SQLite. A nightly import should change several work orders as one unit, but an invalid technician identifier currently leaves the team unsure which earlier updates persisted. The operator needs a clear transaction boundary, parameterized statements, and a recovery path that preserves the previous committed data.

## Connections, transaction boundaries, and bound parameters

### Connections, cursors, and SQL

Python's `sqlite3` module provides a DB-API interface to SQLite. A connection represents a database session and provides methods for executing SQL, creating cursors, committing changes, and closing resources. A cursor executes statements and exposes fetched rows. For simple statements, `Connection.execute()` creates and returns a cursor, so a separate cursor variable is optional. Keeping a named cursor can still help when code needs to fetch rows in distinct steps.

Opening a connection to a file creates the database if it does not exist. That behavior is useful for a new local store but can conceal a misspelled path in a production script. Validate the configured path before connecting when accidentally creating a second empty database would be harmful. A connection context manager manages transaction completion: leaving the `with` block commits an open transaction on success and rolls it back when an exception escapes. It does not close the connection. Call `close()` or use an explicit cleanup pattern after the transaction.

SQL values should be passed as parameters rather than assembled into a string. Parameter binding keeps values separate from SQL syntax and avoids quoting mistakes and injection vulnerabilities. The placeholder style used in this lesson is `?`, supported by SQLite's DB-API interface. A parameter can supply a value, but it cannot stand in for a table name or a column name. Identifiers that must vary should be selected from a strict allowlist and quoted according to a deliberate design.

### Transactions and failure handling

A transaction groups changes into a unit that should either become committed together or be rolled back together. The application should decide where that unit begins and ends. A work-order import may update several records and an audit row; committing after each row would permit a partially applied batch. If a later row fails validation or violates a database constraint, rollback should undo the earlier updates in that transaction.

Python's connection behavior depends on its transaction configuration. The module reference documents the `autocommit` setting and legacy transaction control. When code relies on implicit transactions, understand when the driver begins them and which statements trigger that behavior. For predictable application code, set transaction behavior intentionally and keep the transaction boundary visible. In the example, the connection context manager wraps the batch and commits or rolls it back based on whether the block exits normally. It is not a substitute for catching and reporting errors at the appropriate application boundary.

SQLite can enforce constraints such as primary keys and foreign keys. A foreign key declaration alone is not enough to assume every connection enforces foreign key checks; enable and verify the setting for the application’s connections when those constraints are part of the integrity design. Constraints are the final defense against invalid relationships, while input checks provide clearer operational messages before executing SQL.

### Reading and writing rows

`execute()` runs one statement with bound values. `executemany()` applies one statement to a sequence of parameter sets, which is convenient for repeated inserts or updates. It does not make input trustworthy, and a large batch still needs validation and a transaction plan. For reads, `fetchone()` returns one row or `None`, `fetchmany()` returns a batch, and iteration over the cursor streams rows without first building a second full list in memory.

By default, rows are tuples. Setting `Connection.row_factory` to `sqlite3.Row` allows access by column name while retaining indexed access. Choose a row representation that suits the caller. Avoid fetching an unbounded result set into memory when a cursor can be iterated. Use explicit columns instead of `SELECT *` in stable application code because schema changes can otherwise change the shape and meaning of the result.

## Verify rollback after a controlled constraint failure

The service imports assignments with a transaction around all updates. Each incoming record is validated before SQL runs, and values remain bound parameters. If a work order is absent or a database constraint fails, the exception exits the context and the transaction is rolled back.

```python
import sqlite3

updates = [("Mira", 4102), ("Jon", 4103)]

with sqlite3.connect("service.db") as connection:
    connection.row_factory = sqlite3.Row
    connection.execute("PRAGMA foreign_keys = ON")
    cursor = connection.execute(
        "SELECT id, technician FROM work_order WHERE id = ?",
        (4102,),
    )
    existing = cursor.fetchone()
    if existing is None:
        raise LookupError("work order 4102 does not exist")

    for technician, work_order_id in updates:
        if not technician.strip():
            raise ValueError("technician name cannot be blank")
        result = connection.execute(
            "UPDATE work_order SET technician = ? WHERE id = ?",
            (technician, work_order_id),
        )
        if result.rowcount != 1:
            raise LookupError(f"work order {work_order_id} was not updated")

connection.close()
```

This abbreviated example assumes the schema has already been created and validated. It illustrates the control flow, not a production schema migration. The `with` block owns the transaction outcome. A normal exit commits. If validation raises `ValueError`, lookup raises `LookupError`, or SQLite raises an exception, the connection context rolls back the active transaction before the error propagates. The explicit `close()` matters because the connection context manager does not close it. In real code, wrap connection lifetime in `contextlib.closing()` or close it in `finally` so cleanup also happens when an exception leaves the block.

For inserts, use the same binding rule:

```python
rows = [(4104, "Rin"), (4105, "Sam")]
connection.executemany(
    "INSERT INTO work_order (id, technician) VALUES (?, ?)",
    rows,
)
```

If `executemany()` fails partway through, the transaction determines whether earlier changes remain pending or are rolled back. Do not catch a database exception inside the transaction and then continue as though all rows succeeded. Either re-raise it so the connection context can roll back, or explicitly roll back before beginning a separate recovery operation.

A useful operational sequence is: validate the input file, open the intended database, start the batch transaction, apply changes, verify expected row counts, then commit. Log a batch identifier and the exception summary, but do not log secrets or full sensitive records. If the batch fails, report that no batch changes were committed and retain enough sanitized context to investigate. This is stronger than printing “import failed” after a partial commit because the transaction boundary gives the message a defined meaning.

### Compare query and update patterns

| Operation | Python method | Typical result | Main review point |
| --- | --- | --- | --- |
| One read or change | `execute(sql, parameters)` | Cursor | Bind each value and inspect the result |
| Repeated same-shape statement | `executemany(sql, rows)` | Cursor | Validate every row and define rollback scope |
| Read one known row | `fetchone()` | One row or `None` | Handle the missing-row case |
| Stream a result | Iterate over cursor | One row at a time | Avoid unnecessary result materialization |

### Inspecting and maintaining the database

Use `commit()` only when you intentionally own the transaction boundary and are not relying on the connection context manager to do it. A common defect is to assume that closing a connection commits pending changes. Do not rely on that assumption. State the transaction policy in code and test both success and failure paths against a temporary database created by the test itself.

SQLite is an embedded database, not a network database server. Its database file can be copied or backed up, but a live copy must be made using a safe backup method when concurrent activity could modify the database. The Python `Connection.backup()` method is designed to copy a database while it is being accessed. For a small administrative program, avoid hand-copying the file during active writes and then calling the result a consistent backup.

## Verify rollback of a two-step local SQLite update

The [Python sqlite3 transaction context example](https://docs.python.org/3/library/sqlite3.html#how-to-use-the-connection-context-manager) documents automatic commit or rollback on context exit. Its [placeholder examples](https://docs.python.org/3/library/sqlite3.html#how-to-use-placeholders-to-bind-values-in-sql-queries) bind data through parameters. The lesson fixture uses an in-memory database with a known constraint.

```python
import sqlite3

connection = sqlite3.connect(":memory:")
try:
    connection.execute("CREATE TABLE reports (identifier TEXT PRIMARY KEY)")
    with connection:
        connection.execute("INSERT INTO reports VALUES (?)", ("R14",))
    try:
        with connection:
            connection.execute("INSERT INTO reports VALUES (?)", ("R16",))
            connection.execute("INSERT INTO reports VALUES (?)", ("R14",))
    except sqlite3.IntegrityError:
        pass
    else:
        raise AssertionError("duplicate key should fail")
    rows = connection.execute("SELECT identifier FROM reports ORDER BY identifier").fetchall()
    assert rows == [("R14",)]
    print(rows)
finally:
    connection.close()
```

The first work block commits its insert. In the next block the first statement succeeds and the duplicate key fails. Letting that error leave the transaction context triggers rollback of the whole new transaction, so R16 is absent afterward. Binding values preserves the statement's structure. The context manager handles the transaction but does not close the Connection, which is why the fixture closes it explicitly.

```oca-walkthrough
{
  "id": "pcpp1-l-039-flow",
  "mode": "flow",
  "platform": "Python professional programming",
  "title": "Track a committed row and a failed transaction",
  "caption": "Illustrative trace of the runnable Python fixture.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "phase0",
      "label": "Commit the first transaction"
    },
    {
      "id": "phase1",
      "label": "Reject the duplicate"
    },
    {
      "id": "phase2",
      "label": "Roll back the whole second block"
    }
  ],
  "edges": [
    {
      "from": "phase0",
      "to": "phase1",
      "label": "next"
    },
    {
      "from": "phase1",
      "to": "phase2",
      "label": "next"
    }
  ],
  "steps": [
    {
      "label": "Commit the first transaction",
      "note": "The R14 insert completes and the first work block exits normally.",
      "activeNodes": [
        "phase0"
      ]
    },
    {
      "label": "Reject the duplicate",
      "note": "The second work block inserts R16 and then hits the duplicate R14 key constraint.",
      "activeNodes": [
        "phase1"
      ]
    },
    {
      "label": "Roll back the whole second block",
      "note": "The exception leaves the transaction context and R16 is not persisted.",
      "activeNodes": [
        "phase2"
      ]
    }
  ]
}
```

## Separate transaction ownership from connection cleanup

- **Building SQL with f-strings for values.** Use placeholders and a parameter sequence. String interpolation changes data into SQL syntax and can produce injection defects.
- **Committing every row in a batch.** Keep one explicit transaction for the logical import when all-or-nothing behavior is required.
- **Assuming the connection context closes resources.** It handles commit or rollback, but the connection still needs to be closed.
- **Ignoring `rowcount` or missing rows.** A statement can execute without changing the intended record. Check the application’s expected outcome.
- **Catching an error and continuing inside a failed transaction.** Propagate it or roll back deliberately before taking another action.
- **Assuming declared foreign keys are enforced automatically.** Enable and verify enforcement for each relevant connection.

## Trace commits and rollbacks for the exam

- Distinguish a connection, which represents the database session, from a cursor, which executes statements and retrieves rows.
- Bind SQL values with placeholders instead of concatenating them into the statement.
- Explain how a connection context manager commits on normal exit and rolls back when an exception escapes.
- Select `execute()` for one statement and `executemany()` for repeated parameter sets.
- Handle result fetching and missing rows explicitly.

## Confirm committed rows and rejected partial work

- A connection controls database interaction and transaction completion; cursors execute statements and expose results.
- Parameter binding separates data values from SQL code.
- Transaction scope determines whether a multirow operation is atomic.
- Connection context management does not close the connection.
- Validate inputs, check affected rows, and let failures trigger a deliberate rollback.
- Use the official `sqlite3` reference to verify transaction behavior for the Python version in use.
