---
id: pcep-l-3.1.3
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-3.1.3]
lang: en
title: "Multidimensional lists"
summary: "Lists of lists as tables and grids, deeper nesting, reading and changing cells with two or three indexes, looping over rows and columns, and the shared-row trap of list repetition."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/datastructures.html
    title: "Data Structures (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Nested List Comprehensions", "More on Lists"]
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Lists"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Sequence Types"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Report: Updating Rack A Overwrote Racks B and C Simultaneously
A capacity planner stores CPU utilization for 3 racks x 4 servers in a 2D list. A colleague initialized an empty grid with `grid = [[0] * 4] * 3`, set `grid[0][0] = 5`, and watched every single rack's first server jump to `5` at once. Mastering multi-index access (`grid[row][col]`), row vs column traversal, shallow copies, and safe grid initialization eliminates Python's most notorious nested-list trap.
:::

## Indexing 2D tables and 3D cubes from outside in

A multidimensional list is simply a list whose elements are other lists (rows can even vary in length, called a **jagged list**):

```python
load = [
    [10, 20, 30, 40],
    [50, 60, 70, 80],
    [90, 15, 25, 35],
]
```

Always read indexes **from outermost to innermost** (`grid[row][column]` for 2D; `cube[block][row][column]` for 3D):

| Expression on `load` | Value | Meaning |
|---|---|---|
| `len(load)` | `3` | Number of rows |
| `len(load[0])` | `4` | Number of columns in row 0 |
| `load[1]` | `[50, 60, 70, 80]` | Entire second row (a `list`) |
| `load[1][2]` | `70` | Row 1, column 2 |
| `load[-1][-1]` | `35` | Last row, last column |
| `load[0][1:3]` | `[20, 30]` | Slice inside row 0 |

For a 3D list `cube = [[[1, 2], [3, 4]], [[5, 6], [7, 8]]]`, `cube[1][0][1]` selects block 1 (`[[5, 6], [7, 8]]`), then row 0 (`[5, 6]`), then index 1 -> **`6`**.

## Why `[[0] * 4] * 3` creates linked rows (and the safe alternative)

Multiplying a list of **immutable numbers** (`[0] * 4`) is safe because integers cannot be mutated in place. Multiplying a list of **mutable lists** (`[[0] * 4] * 3`) repeats **three references to the exact same inner list object**:

```python
bad = [[0] * 4] * 3
bad[0][0] = 5
print(bad)    # [[5, 0, 0, 0], [5, 0, 0, 0], [5, 0, 0, 0]]

# Safe: build a brand-new inner list per row
good = []
for _ in range(3):
    good.append([0] * 4)
# Or list comprehension: good = [[0] * 4 for _ in range(3)]
good[0][0] = 5
print(good)   # [[5, 0, 0, 0], [0, 0, 0, 0], [0, 0, 0, 0]]
```

The exact same reference rule applies to shallow copying: `b = a[:]` copies only the outer list, so `b[0][0] = 99` still modifies `a[0][0]`. Copy every inner row explicitly with `[row[:] for row in a]` (or `copy.deepcopy(a)`).

## Interactive Python 3 workbench: read cells and sum a column in `rack_grid.py`

Update `rack_grid.py` below so it sums **column 0** across all three racks (`10 + 50 + 90 = 150`) and prints `150`:

```oca-lab
{
  "id": "pcep-l-3-1-3-grid-code",
  "type": "code",
  "lang": "python",
  "file": "rack_grid.py",
  "title": "Sum Column 0 Across a 2D Rack Load Grid",
  "prompt": "Fix the loop in rack_grid.py so col_total adds the first server (index 0) of every rack in load and prints 150.",
  "trademark": "Browser-based Python 3 practice workbench. Python is a registered trademark of the Python Software Foundation. OpenCert Academy is not affiliated with the Python Software Foundation or Python Institute.",
  "starter": "load = [[10, 20, 30, 40], [50, 60, 70, 80], [90, 15, 25, 35]]\ncol_total = 0\nfor row in load:\n    col_total += row[1]\nprint(col_total)",
  "hint": "Column 0 is index 0: change row[1] to row[0] so it sums 10 + 50 + 90 = 150.",
  "diagnostics": [
    { "match": "row\\[1\\]", "why": "row[1] reads the second column (20 + 60 + 15 = 95). Column 0 is row[0]." }
  ],
  "tests": [
    {
      "name": "Sums column 0 (row[0]) and prints 150",
      "mustMatch": "row\\[0\\]",
      "expectOutput": "150",
      "okMsg": "Exact column 0 total: 10 + 50 + 90 = 150.",
      "failMsg": "Read index 0 from each row so output prints exactly 150."
    }
  ]
}
```

## Computing per-row averages without leaking totals

When summarizing each row inside a nested loop, remember to **reset the accumulator inside the outer loop** before entering the inner loop:

```python
load = [
    [10, 20, 30, 40],
    [50, 60, 70, 80],
    [90, 15, 25, 35],
]

for idx, rack in enumerate(load):
    total = 0                  # reset fresh for every rack
    for value in rack:
        total += value
    print("Rack", idx, "average", total / len(rack))
```

Output: `Rack 0 average 25.0`, `Rack 1 average 65.0`, `Rack 2 average 62.25`.

### Tracing nested list comprehensions and flattening a matrix

Two-dimensional structures frequently appear in PCEP questions paired with nested comprehensions. Remember that the **outer comprehension** runs once per row while the **inner comprehension** builds each row independently:

```python
# Build a 3x4 zero matrix safely (3 independent inner lists)
matrix = [[0 for col in range(4)] for row in range(3)]
matrix[1][2] = 7

# Flatten a 2D list into a 1D list (clauses read in the exact order of nested for loops)
flat = [cell for row in matrix for cell in row if cell > 0]
print(flat)   # [7]
```

Reading nested loops inside a comprehension left-to-right (`for row in matrix` first, then `for cell in row`) guarantees you never invert row and column order during an exam trace.

:::predict Predict before running: what does this snippet print?
```python
a = [[1, 2], [3, 4]]
b = a[:]
b[0][1] = 88
print(a[0][1], b[0][1])
```
It prints **`88 88`**. `a[:]` creates a **shallow copy** of only the outer list; `a[0]` and `b[0]` still point to the exact same inner list object `[1, 2]`, so mutating `b[0][1]` mutates `a[0][1]` too.
:::

## Transpose a rectangular rack report and preserve row independence

The [Python tutorial's matrix example](https://docs.python.org/3/tutorial/datastructures.html#nested-list-comprehensions) transposes a rectangular list of lists. It shows the same operation as nested `for` loops. The [common sequence reference](https://docs.python.org/3/library/stdtypes.html#common-sequence-operations) presents a different vendor example in which sequence repetition creates several references to one list. The code below combines those ideas with two rows of rack readings and independent output columns. The readings are course data.

```python
rows = [[11, 12, 13], [21, 22, 23]]
columns = [[] for _ in range(3)]
for index in range(3):
    for row in rows:
        columns[index].append(row[index])
assert columns == [[11, 21], [12, 22], [13, 23]]
columns[0].append(99)
assert columns[1] == [12, 22]
assert rows[0] == [11, 12, 13]
print(columns)
```

Track which object receives each append. For index zero, the inner loop visits the first row and then the second row, appending 11 and 21 to the first output column. At index one it appends 12 and 22 to the second column. The third pair goes to column two. The comprehension creates three empty lists with separate identities, so appending 99 to column zero leaves column one unchanged. Repeating a list with `[[]] * 3` would create references to the same inner list and each append would be visible at all three output positions.

This calculation expects every source row to have at least three readings. A row with two values would cause the access at index two to raise `IndexError`, and the earlier output columns may already contain data. Before doing the transpose in an operator tool, validate the row lengths if the source cannot guarantee a rectangle. An alternative is to design a policy for missing cells. The decision changes the meaning of any later total or average, so do not silently substitute zero for a missing reading unless the reporting contract calls for it.

| Input or edit | Expected observation |
|---|---|
| Two rows of three readings | Three columns, each with two readings before the edit |
| Append to column zero | Column one and the original rows retain their values |
| Row contains only two readings | Indexing its third reading raises `IndexError` |
| Repeated reference used for output | All three output columns see each append |

Preserve the distinction between the outer collection and its members when making copies. A shallow slice of the source rows creates a new outer list whose members are the original inner rows. The transpose above instead creates new inner lists and fills them with the existing immutable integers. The browser workbench checks a narrower indexing and total task. Confirm this separate list construction in CPython before applying it to reports with missing or irregular rows.

A per-column aggregate also needs a rule for a report with no rows. The loop can still produce three empty output columns because it starts by creating those columns before visiting any rows. A sum of an empty column is zero, while a mean computed by dividing by its length would raise `ZeroDivisionError`. Test the zero-row input before reporting that the absence of readings is a measured zero.

:::warning Common multidimensional list pitfalls
- **Reversing row and column indexes**: `grid[1][2]` is row `1`, column `2`, never column `1`, row `2`.
- **Creating a 2D list via `[[0] * cols] * rows`**: all rows share one inner list object; always use `[[0] * cols for _ in range(rows)]` or an explicit loop.
- **Expecting `grid[:]` to clone inner rows**: slice copies are shallow; clone inner rows via `[row[:] for row in grid]`.
- **Forgetting to reset `total = 0` inside the outer row loop**: row 0's sum leaks into row 1 and row 2.
- **Assuming every row has `len(grid[0])` columns**: jagged lists raise `IndexError` if a shorter row is indexed past its length.
:::

:::exam-lens PCEP objective 3.1.3 multidimensional list checklist
- Read, slice, and update 2D and 3D lists cleanly from outermost index inward (`grid[r][c]`, `cube[b][r][c]`).
- Traverse rows and columns with nested loops to compute row totals, column totals, and averages.
- Diagnose the `[[0] * n] * m` shared-row aliasing bug and shallow-copy (`grid[:]`) inner-list sharing.
:::
