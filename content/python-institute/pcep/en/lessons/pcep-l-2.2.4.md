---
id: pcep-l-2.2.4
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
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

## Scenario

A network engineer needs a quick overview of which ports are open on which servers. The data is a small table: three servers and four ports each. She could write twelve `print` statements, but the table will grow next month. A nested loop handles any size: the outer loop walks through the servers and the inner loop walks through the ports of the current server. To read, write and trace such code, you need to know exactly in what order the iterations happen.

## What you need to know

### Loops inside loops

A **nested loop** is a loop in the block of another loop. For each single iteration of the **outer** loop, the **inner** loop runs from start to finish. The inner loop is restarted every time, and its variable begins again at its first value.

```python
for outer in range(2):
    for inner in range(3):
        print(outer, inner)
```

The output is six lines:

```
0 0
0 1
0 2
1 0
1 1
1 2
```

The outer variable changes slowly, and the inner variable changes quickly, like the hands of a clock. The total number of times the inner block runs is the **product** of the loop sizes: 2 times 3 is 6. This product rule is also a warning. Two loops of 1,000 items produce a million iterations, so nesting is a cost to watch.

### Indentation shows the nesting

The inner `for` is indented one level deeper than the outer one, and its block one level deeper still. A statement written at the outer level, after the inner loop, runs once per outer iteration. A statement written at the inner level runs once per inner iteration. Misplacing one line by one indentation level changes the program completely.

### The order of execution

To trace a nested loop:

1. Take the first value for the outer variable.
2. Run the entire inner loop with all its values.
3. Run any statements that follow the inner loop in the outer block.
4. Take the next outer value, and go back to step 2.

Writing a table with one row per outer iteration and several inner values per row is the most reliable way to avoid errors.

### Combining loops with conditions

Loops and conditions can nest in any combination. An `if` inside a loop filters the items. A loop inside an `if` runs only when a condition holds. A `while` can contain a `for` and the other way round.

```python
for n in range(1, 11):
    if n % 2 == 0:
        print(n)
```

This prints the even numbers 2, 4, 6, 8, 10. The `if` runs on every pass, and the `print` only on the passes where the test is true.

### Processing grouped data

Nested loops fit data that has a natural second level: a table with rows and columns, a list of lists, servers that each have several ports, orders that each have several lines. The outer loop picks one group, and the inner loop processes the members of that group. The lesson on multidimensional lists will show these structures in detail.

### Controlling the line breaks

When you print a table, the usual pattern is to print the cells of one row with `end=""` or a separator, then print an empty line when the inner loop finishes. The empty `print()` after the inner loop is at the outer level, so it runs once per row.

## How it works in practice

The port overview from the scenario:

```python
servers = ["web1", "web2", "db1"]
ports = [22, 80, 443]

for server in servers:
    print("Checking", server)
    for port in ports:
        print("  port", port)
```

For each server the program prints a header line and then the three ports, so the output has 3 times 4 = 12 lines. The first four are:

```
Checking web1
  port 22
  port 80
  port 443
```

The header line is in the outer block, so it runs three times. The `port` line is in the inner block, so it runs nine times.

A multiplication table with a row per outer iteration:

```python
for row in range(1, 4):
    for col in range(1, 5):
        print(row * col, end="\t")
    print()
```

The output is three lines. Each line holds four products separated by tabs:

```
1	2	3	4
2	4	6	8
3	6	9	12
```

The `print()` is aligned with the inner `for`, so it runs once after each complete row, and it supplies the new line that `end="\t"` suppressed.

A triangle of stars shows an inner loop that depends on the outer variable:

```python
for size in range(1, 5):
    for _ in range(size):
        print("*", end="")
    print()
```

The inner loop runs `size` times, so the lines have 1, 2, 3 and 4 stars:

```
*
**
***
****
```

Combining a loop and a condition to count matches in grouped data:

```python
racks = [[1, 0, 1], [0, 0, 1], [1, 1, 1]]
active = 0

for rack in racks:
    for slot in rack:
        if slot == 1:
            active += 1

print("Active slots:", active)
```

Each inner list is one rack, and each 1 means an occupied slot. The counts per rack are 2, 1 and 3, so the output is `Active slots: 6`.

### Counting iterations

| Structure | Inner block runs |
|---|---|
| `for i in range(3): for j in range(4):` | 3 times 4 = 12 |
| `for i in range(5): for j in range(i):` | 0 + 1 + 2 + 3 + 4 = 10 |
| `for i in range(2): for j in range(0):` | 0 (empty inner range) |
| Outer 100 items, inner 100 items | 10,000 |

The second row shows that when the inner range depends on the outer variable, you add the inner counts instead of multiplying.

## Common pitfalls

- **Wrong indentation of the line after the inner loop.** At the inner level it runs after every cell. At the outer level it runs after every row.
- **Reusing the same variable for both loops.** `for i in ...: for i in ...:` overwrites the outer variable. Use different names such as `row` and `col`.
- **Forgetting that the inner loop restarts.** Its variable begins again at its first value on each outer pass.
- **Miscounting the iterations of dependent ranges.** If the inner range depends on the outer variable, add the counts per pass instead of multiplying.
- **Nesting when one pass is enough.** A nested loop over two big lists can be slow. Check whether a single loop or a dictionary lookup would do.
- **Forgetting the empty `print()` between rows.** Without it, the whole table appears on one line.

## Exam focus

- Trace a nested loop and list the pairs of values in the right order.
- Count how many times the inner block runs.
- Say whether a statement runs once per inner iteration or once per outer iteration, from its indentation.
- Combine `for`, `while` and `if` in one structure and predict its output.
- Use nested loops to process a table or a list of lists.

## Summary

- A nested loop runs its inner loop completely for every iteration of the outer loop.
- The outer variable changes slowly and the inner variable changes quickly.
- Indentation decides which statements belong to which loop.
- Conditions inside loops filter or select items, and loops inside conditions run only when the test is true.
- The number of inner iterations is the product of the loop sizes, or the sum of the inner counts when the inner range depends on the outer variable.
- Nested loops are the natural tool for tables and grouped data.
