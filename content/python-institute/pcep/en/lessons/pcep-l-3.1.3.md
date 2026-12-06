---
id: pcep-l-3.1.3
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-3.1.3]
lang: en
title: "Multidimensional lists"
summary: "Lists of lists as tables and grids, deeper nesting, reading and changing cells with two or three indexes, looping over rows and columns, and the shared-row trap of list repetition."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/datastructures.html
    title: "Data Structures (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Nested List Comprehensions", "More on Lists"]
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Lists"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-05
    expect: ["Sequence Types"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A capacity planner tracks CPU load for three racks, each with four servers, in a grid. Row 0 is rack A, row 1 is rack B and row 2 is rack C. She needs to read one server, update another, and compute the average load per rack. A colleague built the grid with `[[0] * 4] * 3`, and when he set one value in rack A, the same value appeared in racks B and C. Both the grid operations and the trap come from one idea: a list can hold other lists.

## What you need to know

### Lists of lists

A list can contain lists as elements. A list whose elements are lists of equal length works as a **two-dimensional** structure, like a table or a matrix:

```python
grid = [
    [10, 20, 30, 40],
    [50, 60, 70, 80],
    [90, 15, 25, 35],
]
```

`grid` has three **rows**, each with four **columns**. The outer list holds the rows. `len(grid)` is `3` and `len(grid[0])` is `4`. The rows do not have to be the same length. A list of lists with different lengths is called a **jagged** list, and it works, but loops must not assume a fixed width.

### Reading and writing with two indexes

To reach one cell, give the **row index first**, then the **column index**: `grid[row][column]`. Python first evaluates `grid[row]`, which is a list, and then indexes it again.

- `grid[0]` is the whole first row: `[10, 20, 30, 40]`.
- `grid[1][2]` is `70`, row 1 and column 2.
- `grid[-1][-1]` is `35`, the last cell.
- `grid[2][1] = 99` replaces a single value.

An out-of-range row or column raises `IndexError`. Slices work on each level as well: `grid[0][1:3]` is `[20, 30]`, and `grid[1:]` is the last two rows.

### Three dimensions and more

Nest one more level and you get a three-dimensional structure, for example several data centers, each with racks, each with servers. The reading rule stays the same: one index per level, from the outside in. In `cube[1][0][2]`, `1` picks the second block, `0` its first row and `2` the third value in that row.

```python
cube = [
    [[1, 2], [3, 4]],
    [[5, 6], [7, 8]],
]
print(cube[1][0][1])
```

This prints `6`. The first index chooses the second block `[[5, 6], [7, 8]]`, the second index its first row `[5, 6]`, and the third index the second value.

### Looping over a table

Nested loops visit every cell: the outer loop goes through rows and the inner loop through the values of one row.

```python
for row in grid:
    for value in row:
        ...
```

To use positions, loop over `range(len(grid))` and `range(len(grid[0]))`. Per-row results, such as the sum or the average of each row, are computed inside the outer loop after the inner loop, with an accumulator that is reset for each row.

### Copies of nested lists

A slice such as `grid[:]` copies only the outer list. The rows are the same list objects in both, so a change to a cell through one name shows in the other. To copy each row, make a slice of every row: `[row[:] for row in grid]`.

### Building a grid correctly

`[[0] * 4] * 3` repeats the **same inner list** three times. All three rows are one object, so setting `grid[0][0] = 5` changes every row. The safe way is to create a new inner list for each row:

```python
grid = []
for _ in range(3):
    grid.append([0] * 4)
```

Here `[0] * 4` runs three times and creates three separate lists. Multiplying a list of immutable numbers is safe for the inner list, but never repeat a list that contains a list.

## How it works in practice

The rack grid:

```python
load = [
    [10, 20, 30, 40],
    [50, 60, 70, 80],
    [90, 15, 25, 35],
]

print(load[1][2])
load[2][1] = 99
print(load[2])

for number, rack in enumerate(load):
    total = 0
    for value in rack:
        total += value
    print("Rack", number, "average", total / len(rack))
```

The first `print` shows `70`. After the assignment, the second shows `[90, 99, 25, 35]`. The loop resets `total` at the start of each rack. The averages are `25.0`, `65.0` and `62.25`, so the three output lines are:

```
Rack 0 average 25.0
Rack 1 average 65.0
Rack 2 average 62.25
```

Now the trap from the scenario:

```python
bad = [[0] * 4] * 3
bad[0][0] = 5
print(bad)

good = [[0] * 4 for _ in range(3)]
good[0][0] = 5
print(good)
```

The first print shows `[[5, 0, 0, 0], [5, 0, 0, 0], [5, 0, 0, 0]]`, because there is only one row object with three names. The second shows `[[5, 0, 0, 0], [0, 0, 0, 0], [0, 0, 0, 0]]`, because the comprehension builds three rows.

Summing a column needs the row loop with a fixed column index:

```python
column_total = 0
for row in load:
    column_total += row[0]
print(column_total)
```

This adds 10, 50 and 90 and prints `150`.

The shallow copy effect:

```python
a = [[1, 2], [3, 4]]
b = a[:]
b[0][0] = 99
print(a)
```

This prints `[[99, 2], [3, 4]]`, because `b[0]` and `a[0]` are the same inner list.

### Index reading guide

For `load` above:

| Expression | Result | Reads as |
|---|---|---|
| `len(load)` | `3` | Number of rows |
| `len(load[0])` | `4` | Number of columns in row 0 |
| `load[0]` | `[10, 20, 30, 40]` | Whole row |
| `load[1][0]` | `50` | Row 1, column 0 |
| `load[-1][-1]` | `35` | Last row, last column |
| `load[0][1:3]` | `[20, 30]` | Part of a row |

## Common pitfalls

- **Swapping row and column.** The first index is the row (the outer list), the second is the column.
- **Building a grid with `[[0] * n] * m`.** All rows are one object. Use a loop or a comprehension that creates a new row each time.
- **Treating `grid[:]` as a deep copy.** The rows are still shared. Copy each row.
- **Assuming all rows have the same length.** In a jagged list, `len(grid[0])` may not fit the other rows.
- **Forgetting to reset a running total per row.** The total of one row leaks into the next.
- **Using one index for a cell.** `grid[1]` is a whole row, not a value.

## Exam focus

- Read and write cells of two-dimensional and three-dimensional lists with multiple indexes.
- Trace nested loops over a table and give the output.
- Compute row totals and column totals.
- Recognize why `[[0] * n] * m` gives rows that are linked, and how to avoid it.
- Say what a shallow copy of a nested list shares.

## Summary

- A multidimensional list is a list that contains lists, one index per level, outermost first.
- `grid[row][column]` reads or changes a single cell.
- Nested loops visit every cell, and per-row work belongs in the outer loop.
- Rows may have different lengths, so do not assume a fixed width.
- Repeating a list of lists with `*` repeats the same inner list, not copies.
- A slice copy of the outer list still shares the rows.
