---
id: pcap-l-5.1.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-5.1.2]
lang: en
title: "Nested comprehensions, flattening and tracing iteration order"
summary: "Multiple for clauses, nested comprehensions over matrices, flattening lists of lists, and how to trace the order of iteration and filtering."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/datastructures.html
    title: "Data Structures (Python tutorial)"
    checked: 2026-12-23
    expect: ["Nested List Comprehensions", "Unpacking in Lists and List Comprehensions"]
  - url: https://docs.python.org/3/reference/expressions.html
    title: "Expressions (Python language reference)"
    checked: 2026-12-23
    expect: ["Complex comprehensions", "the comprehension is executed in a separate implicitly nested scope"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Construct and interpret nested comprehensions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A nested report scrambles the order of its rows

A data team stores sales figures in a grid. Each row is one store and each column is one week. The Friday change window includes a report script. The script must do three things: list every daily figure in one flat list, pick the figures for one week across all stores, and list the stores that sold more than 100 units in a given week. The first draft uses three nested `for` loops with `append` calls. A reviewer asks for the same logic as comprehensions, and asks that you explain the order in which Python visits the rows and columns. This lesson covers the nested form and the reading order that the exam expects you to know.

## Nested loops and nested comprehension clauses

### Several for clauses in one comprehension

A comprehension may hold more than one `for` clause. The Python tutorial says that the initial expression can be any arbitrary expression, including another list comprehension. When you write two `for` clauses, the second one is nested inside the first. Python takes the first item from the first iterable, then runs through every item of the second iterable, then moves on to the next item of the first iterable.

The equivalent plain loops are the easiest way to reason about a nested comprehension. The first `for` clause is the outer loop and the later `for` clauses are inner loops, in the same order as they appear. The output expression is evaluated in the innermost loop body. Any `if` clause that appears after the loops is checked in the innermost loop as well.

### A nested comprehension as an expression

A comprehension can be the output expression of another comprehension. The tutorial example transposes rows and columns with an inner comprehension that runs once for each column index. The inner comprehension is evaluated in the scope of the outer loop, so it can use the current outer value. The reference manual notes that each comprehension runs in an implicitly nested scope. The outer loop variable is visible to the inner comprehension because the inner one is part of the outer one.

### Flattening with unpacking

A list of lists is often flattened with two `for` clauses. The first clause picks one row, and the second picks each value in that row. Python 3 also allows unpacking in comprehensions. The tutorial shows that unpacking can be used to build a new list. The key point for the exam is that the two forms give the same result: the order of the values is row by row, left to right.

### Reading the order of iteration

When you trace a nested comprehension, write the loops out in your head. For `[(x, y) for x in [1, 2] for y in "ab"]`, the outer loop gives `x = 1` first. The inner loop then gives `y = "a"` and `y = "b"`. The outer loop moves to `x = 2` and the inner loop runs again. The result is `[(1, 'a'), (1, 'b'), (2, 'a'), (2, 'b')]`. Changing the order of the `for` clauses changes the result, even when the same values appear.

An `if` clause after the loops filters each pair before it reaches the output expression. A filter that refers to `x` can be written after the first `for` clause, but a filter that refers to `y` must appear after the second `for` clause, otherwise the name `y` does not exist yet.

### Limits of nesting

Nested comprehensions are concise, but each extra `for` clause hides a loop. Two levels are usually clear. Three levels, or a nested comprehension with a conditional expression inside, are a sign to write a function with plain loops and name the intermediate steps.

## Trace flattening and transposition on the same matrix

Start with a small grid. Row 0 is store A, row 1 is store B, and row 2 is store C. The columns are weeks 1 to 3.

```python
sales = [
    [120, 95, 130],   # store A
    [80, 110, 105],   # store B
    [140, 90, 60],    # store C
]

# Flatten: outer loop over rows, inner loop over values.
flat = [value for row in sales for value in row]
print(flat)
# [120, 95, 130, 80, 110, 105, 140, 90, 60]

# Column 1 (week 2) across all stores: inner comprehension runs per row.
week2 = [row[1] for row in sales]
print(week2)
# [95, 110, 90]

# Transpose: one new row per week, built from the columns.
by_week = [[row[w] for row in sales] for w in range(3)]
print(by_week)
# [[120, 80, 140], [95, 110, 90], [130, 105, 60]]

# Stores that sold more than 100 in a week: filter in the innermost loop.
big = [(store, week)
       for store in "ABC"
       for week in range(3)
       if sales["ABC".index(store)][week] > 100]
print(big)
```

Trace the filter by hand. The outer loop visits stores A, B and C. For each store, the inner loop visits weeks 0, 1 and 2, and the `if` clause decides whether the pair is kept.

- Store A: 120 in week 0 passes, 95 in week 1 fails, 130 in week 2 passes. The pairs are `('A', 0)` and `('A', 2)`.
- Store B: 80 in week 0 fails, 110 in week 1 passes, 105 in week 2 passes. The pairs are `('B', 1)` and `('B', 2)`.
- Store C: 140 in week 0 passes, 90 in week 1 fails, 60 in week 2 fails. The pair is `('C', 0)`.

The printed list is `[('A', 0), ('A', 2), ('B', 1), ('B', 2), ('C', 0)]`. The order follows the loops exactly: store first, then week.

Now compare a correct filter with a filter that refers to a name defined later:

```python
# Correct: w is defined by the second for clause, so the if may use it.
ok = [w for s in range(2) for w in range(3) if w > 0]
print(ok)   # [1, 2, 1, 2]

# Incorrect: the if clause uses s before the for clause that defines it.
# NameError at run time, because s does not exist yet.
# bad = [w for w in range(3) if s > 0 for s in range(2)]
```

The first comprehension drops week 0 for each of the two stores. It keeps weeks 1 and 2 for both stores, so the list has four items.

## Comparison: nested comprehension versus nested loops

| Feature | Nested comprehension | Nested loops |
|---|---|---|
| Result | new list built in one expression | you create the list and call `append` |
| Outer loop | first `for` clause | first `for` statement |
| Filter | `if` clause after the loops | `if` statement inside the inner loop |
| Readability | good for two levels | better for three levels or many steps |
| Side effects | avoid them | allowed, for example printing |

## Flatten rows and then transpose columns

The [Python tutorial's nested comprehension example](https://docs.python.org/3/tutorial/datastructures.html#nested-list-comprehensions) transposes a rectangular matrix and spells out its equivalent loops. The [list comprehension section](https://docs.python.org/3/tutorial/datastructures.html#list-comprehensions) also demonstrates flattening. Adapt both patterns to a two-row sampling grid.

```python
grid = [[10, 11, 12], [20, 21, 22]]
flattened = [value for row in grid for value in row]
transposed = [[row[index] for row in grid] for index in range(3)]
assert flattened == [10, 11, 12, 20, 21, 22]
assert transposed == [[10, 20], [11, 21], [12, 22]]
print(transposed)
```

The flat list follows the row loop and then the value loop. The transpose creates one inner list for each column index. Its inner row loop gathers the value at that index from both rows. A ragged input still works for flattening because each inner loop visits only existing values. The chosen transpose expression requires every row to provide the indexed column. Confirm that shape before using a configured number of columns. A report that silently truncates a row could otherwise hide a missing reading.

```oca-walkthrough
{
  "id": "pcap-l-5-1-2-flow",
  "platform": "Python standard language and library",
  "mode": "flow",
  "title": "Trace a rectangular matrix by column",
  "caption": "Illustrative trace of the runnable CPython example.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "step0",
      "label": "Select column zero"
    },
    {
      "id": "step1",
      "label": "Select column one"
    },
    {
      "id": "step2",
      "label": "Select column two"
    }
  ],
  "edges": [
    {
      "from": "step0",
      "to": "step1",
      "label": "next"
    },
    {
      "from": "step1",
      "to": "step2",
      "label": "next"
    }
  ],
  "steps": [
    {
      "label": "Select column zero",
      "note": "Visit both rows for index zero to produce 10 and 20.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Select column one",
      "note": "Visit both rows for index one to produce 11 and 21.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Select column two",
      "note": "Visit both rows for index two to produce 12 and 22.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Preserve the expected shape and iteration order

1. **Reversing the `for` clauses.** The outer loop is always the first `for` clause. Writing the loops in the wrong order changes the output order or raises a `NameError`.
2. **Referring to a loop variable before its clause.** A filter can only use names defined by the `for` clauses to its left.
3. **Mixing up rows and columns.** `row[w]` picks a column for each row. `sales[w]` picks a whole row. Check the index names when you write a transposition.
4. **Forgetting that the output is a flat list.** A nested comprehension returns one list per output expression. Add brackets around the output expression when you want a list of lists.
5. **Using a deep nest for every task.** Three nested levels with a conditional expression are hard to read. Split the work into named steps.

## Trace nested loops and nested comprehension clauses for the exam

- Trace the output of a nested comprehension by writing out the equivalent nested loops, in the same order.
- Predict the result of flattening a list of lists, including the order of the values.
- Identify which `for` clause a filter can refer to, and recognise a `NameError` caused by a wrong order.
- Explain how an inner comprehension in the output part depends on the outer loop variable.

## Review the nested loops and nested comprehension clauses contract

- A comprehension can hold several `for` clauses, and the first one is the outermost loop.
- An `if` clause filters in the innermost loop, so names used in it must be defined by the clauses before it.
- A comprehension can appear inside another comprehension, which is how transposition works.
- Flattening uses two `for` clauses and keeps the row-by-row order.
- Trace nested comprehensions by writing the equivalent loops, outer first.
- Above two levels, a function with plain loops is usually easier to read.
