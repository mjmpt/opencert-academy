---
id: pcep-l-2.2.4
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-2.2.4]
lang: en
title: "Nested loops and combined control structures"
summary: "Putting one loop inside another, the order in which iterations happen, mixing loops with conditions, and using nested loops for tables and grouped data."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python Tutorial)"
    checked: 2026-12-05
    expect: ["for Statements", "range"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["for", "while"]
  - url: https://docs.python.org/3/tutorial/datastructures.html
    title: "Data Structures (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Looping Techniques"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Audit Script Requirement: Multi-Server Port Matrix & Rack Inventory
A network engineer needs to verify three standard ports (`22`, `80`, `443`) across a growing list of servers and count occupied bays across a 2D rack matrix (`[[1, 0, 1], [0, 0, 1], [1, 1, 1]]`). Hard-coding twelve print calls breaks the instant a fourth server arrives. Nesting loops cleanly, and reading exact indentation levels, lets you process rows, columns, and grouped structures of any size while predicting exact iteration counts by hand.
:::

## How nested loops execute: outer slow, inner fast

In a **nested loop**, the entire **inner loop runs from start to finish** for **every single pass** of the **outer loop**, restarting its loop variable from the beginning each time:

```python
for outer in range(2):
    for inner in range(3):
        print(outer, inner)
```

Output (6 lines: `2 x 3`):
```text
0 0
0 1
0 2
1 0
1 1
1 2
```

Notice the clock-hand rhythm: `outer` ticks slowly (`0`, then `1`), while `inner` cycles completely (`0, 1, 2`) on each outer tick.

### Counting exact inner-block executions

| Nested structure | How to count executions | Total inner runs |
|---|---|---|
| Independent bounds (`range(3)` x `range(4)`) | Multiply: `3 * 4` | `12` |
| Dependent inner bound (`for i in range(5): for j in range(i):`) | **Sum** each outer pass: `0 + 1 + 2 + 3 + 4` | `10` |
| Empty inner bound (`for i in range(2): for j in range(0):`) | `0 + 0` | `0` |
| Large nested loops (`1,000` x `1,000`) | Multiply: `1,000 * 1,000` | `1,000,000` (watch performance) |

## Reading indentation to locate per-row vs per-cell statements

A single indentation shift completely alters when a statement runs:

```python
for row in range(1, 4):
    for col in range(1, 5):
        print(row * col, end="\t")   # runs 12 times (once per cell)
    print()                          # runs 3 times (once per finished row)
```

Output:
```text
1	2	3	4
2	4	6	8
3	6	9	12
```

Because `print()` sits aligned with `for col ...` (inside the `row` loop, outside the `col` loop), it emits one line break after every completed row. Indenting `print()` one level deeper would put every single number on its own line; dedenting it out of both loops would print all 12 numbers on one giant line.

### Building triangular patterns with dependent bounds

```python
for size in range(1, 5):
    for _ in range(size):
        print("*", end="")
    print()
```

This prints 1, 2, 3, and 4 asterisks across four rows (`_` signals by convention that the inner loop value itself is unused).

## Combining loops with conditionals and grouped data

Loops and `if` blocks nest freely in either order: an `if` inside a loop filters elements, while a loop inside an `if` executes only when a precondition passes.

### Scanning servers and ports

```python
servers = ["web1", "web2", "db1"]
ports = [22, 80, 443]

for server in servers:
    print("Checking", server)         # outer block: runs 3 times
    for port in ports:
        print("  port", port)         # inner block: runs 9 times
```

### Counting occupied slots in a 2D list of racks

```python
racks = [[1, 0, 1], [0, 0, 1], [1, 1, 1]]
active = 0

for rack in racks:
    for slot in rack:
        if slot == 1:
            active += 1

print("Active slots:", active)        # Active slots: 6
```

Each outer iteration binds `rack` to one inner list (`[1, 0, 1]`, then `[0, 0, 1]`, then `[1, 1, 1]`), and the inner loop inspects every `slot` inside that rack. You can also nest a `while` loop inside a `for` loop (for instance retrying a connection up to 3 times per server in a server list) or place a `for` loop inside an `if` block so iteration happens only when a precondition passes. Whenever you trace mixed nested structures on PCEP, build a small two-column trace table tracking the outer variable, the inner variable, and any accumulator side by side so no skipped pass or per-row reset goes unnoticed.

:::predict Predict before running: how many `#` characters does this snippet print in total?
```python
for i in range(4):
    for j in range(i):
        print("#", end="")
```
It prints **`6`** `#` characters (`######`). Because `j` depends on `i`, sum the inner counts for `i = 0, 1, 2, 3`: `0 + 1 + 2 + 3 = 6`.
:::

:::warning Common nested-loop pitfalls on PCEP-30-03
- **Reusing the same loop variable name (`for i in ...: for i in ...:`)**: the inner loop overwrites the outer variable on every pass, corrupting subsequent outer logic. Use descriptive pairs (`row`/`col`, `server`/`port`).
- **Multiplying instead of summing when the inner bound depends on the outer variable**: always trace row by row (`0 + 1 + 2 + ...`).
- **Misplacing the row-ending `print()`**: align it with the inner `for`, not inside it and not outside the outer `for`.
- **Nesting unnecessarily over huge lists**: two 10,000-item lists require 100 million passes; consider a `set` or `dict` lookup instead when checking membership.
:::

:::exam-lens PCEP objective 2.2.4 nested control structures checklist
- Trace exact `(outer, inner)` pair order for nested `for` and `while` loops, confirming the inner loop restarts fresh on each outer pass.
- Count total inner executions for both fixed-size (product) and outer-dependent (sum) bounds.
- Distinguish per-cell vs per-row vs post-loop statements strictly by indentation, and combine nested loops with `if` filters on tables and lists of lists.
:::
