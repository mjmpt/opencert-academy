---
id: pcap-l-5.1.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-5.1.1]
lang: en
title: "Building and filtering data with comprehensions"
summary: "List, set and dictionary comprehensions, with filters, conditional expressions and the scoping rules that the Python documentation describes."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/datastructures.html
    title: "Data Structures (Python tutorial)"
    checked: 2026-12-23
    expect: ["List Comprehensions", "Nested List Comprehensions"]
  - url: https://docs.python.org/3/reference/expressions.html
    title: "Expressions (Python language reference)"
    checked: 2026-12-23
    expect: ["There are no tuple comprehensions", "Filtering in comprehensions"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Build and filter data structures using comprehensions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A report keeps closed rows by mistake

A support team exports the order list from the shop database as a list of dictionaries. Each order has an id, a status and a total. The manager asks for three things before the Monday change window: the ids of paid orders, the set of statuses that appear in the export, and a lookup table from order id to total for paid orders only. A junior developer writes three loops with three empty lists and three `append` calls. The result works, but the code is long, and a typo in one loop goes unnoticed. You rewrite the three loops as comprehensions, which makes each result one readable expression.

## Comprehension expressions and filter clauses

### What a comprehension is

A comprehension builds a container from an iterable in one expression. The Python tutorial describes the list form as a concise way to create lists. The general shape is a bracket or brace pair that contains an expression, followed by a `for` clause, and then zero or more `for` or `if` clauses.

Python has three display forms of comprehension:

- **List comprehension**: square brackets, produces a `list`.
- **Set comprehension**: curly braces with one expression, produces a `set` with no duplicates.
- **Dictionary comprehension**: curly braces with a `key: value` pair, produces a `dict`.

The reference manual also states that there are no tuple comprehensions. A parenthesised comprehension is a generator expression, which produces values lazily and is not a tuple. That is a frequent exam trap, so keep it in mind when you see round brackets.

### Transforming and filtering

The first part after the opening bracket is the **output expression**. It is evaluated once for each item that the `for` clause produces. An optional `if` clause after the `for` clause keeps only the items where the condition is true. The filter runs before the output expression, so items that fail the filter never reach the expression.

The `if` clause in this position has no `else`. It only decides whether an item is kept. If you want to choose between two values for every item, you use a **conditional expression** inside the output part instead. The two forms look similar and do different jobs.

### Scoping rules

The reference manual explains that a comprehension runs in its own implicitly nested scope. The loop variable does not leak into the surrounding code. In Python 3, a name that you use as a loop variable in a comprehension does not exist after the comprehension finishes, unless it existed before. This matters in code review, because older examples in blogs show Python 2 behaviour for list comprehensions.

### Choosing the right container

Use a list comprehension when order and duplicates matter. Use a set comprehension when you only need unique values and do not care about order. Use a dictionary comprehension when you need fast lookup by key. A comprehension that becomes hard to read after two `for` clauses or three conditions is a sign that a plain loop or a helper function is clearer.

## Build a new collection from checked rows

The export is a list of dictionaries. Here is the data, followed by the three comprehensions.

```python
orders = [
    {"id": 101, "status": "paid", "total": 40.0},
    {"id": 102, "status": "refunded", "total": 15.5},
    {"id": 103, "status": "paid", "total": 99.9},
]

# List comprehension with a filter: ids of paid orders, in input order.
paid_ids = [o["id"] for o in orders if o["status"] == "paid"]
print(paid_ids)            # [101, 103]

# Set comprehension: unique statuses. sorted() turns the set into a list.
statuses = {o["status"] for o in orders}
print(sorted(statuses))    # ['paid', 'refunded']

# Dictionary comprehension: order id to total, paid orders only.
totals = {o["id"]: o["total"] for o in orders if o["status"] == "paid"}
print(totals)              # {101: 40.0, 103: 99.9}
```

Now add a conditional expression. Every item gets a label, so the `if` belongs to the output part and needs an `else`.

```python
labels = ["big" if o["total"] >= 50 else "small" for o in orders]
print(labels)              # ['small', 'small', 'big']
```

The output for each order is checked against 50. Order 101 is 40.0, so it is labelled small. Order 102 is 15.5, so it is small. Order 103 is 99.9, so it is big.

Finally, show the mistake that the exam likes to test. The filter form cannot have an `else`:

```python
# SyntaxError: a filter clause has no else part.
# bad = [o["id"] for o in orders if o["total"] >= 50 else 0]
```

To keep every item, move the conditional into the output expression:

```python
ids_or_zero = [o["id"] if o["total"] >= 50 else 0 for o in orders]
print(ids_or_zero)         # [0, 0, 103]
```

Check the scope rule as well:

```python
doubled = [o["id"] * 2 for o in orders]
print("o" in globals())    # True only if a name o existed before
```

The variable `o` belongs to the comprehension. If no `o` was defined earlier in the program, the second line prints `False`, which shows that the loop variable did not leak.

## Comparison of the three forms

| Form | Syntax | Result | Duplicates | Typical use |
|---|---|---|---|---|
| List | `[expr for x in it if cond]` | `list` | kept | ordered results, a new list of values |
| Set | `{expr for x in it if cond}` | `set` | removed | unique values, membership tests |
| Dictionary | `{k: v for x in it if cond}` | `dict` | keys unique | lookup by key |
| Generator | `(expr for x in it if cond)` | generator | kept | lazy, one value at a time |

The table is useful for exam questions because the output brackets decide the type. Round brackets do not create a tuple.

## Extract IDs after filtering a tuple of sample rows

The [Python tutorial's list comprehension examples](https://docs.python.org/3/tutorial/datastructures.html#list-comprehensions) construct a list through an explicit loop and then demonstrate the equivalent comprehension. Apply that structure to a change export that includes waiting rows.

```python
rows = [("R1", True), ("R2", False), ("R3", True)]
checked = [label for label, done in rows if done]
explicit = []
for label, done in rows:
    if done:
        explicit.append(label)

assert checked == explicit == ["R1", "R3"]
assert len(rows) == 3
print(checked)
```

The `for` clause unpacks each tuple before the trailing condition uses its Boolean flag. The expression `label` is evaluated only for rows that pass the filter. The false row contributes nothing to the output, and it remains in the source list. This differs from a conditional expression preceding the first `for`, which can produce a fallback value while still keeping one output for each input row.

For a real export, establish whether a missing or blank flag means unchecked, invalid, or unknown. Feed an explicit Boolean when the import contract has that type. Text such as `"False"` is truthy and would pass this particular condition even though its spelling suggests otherwise. A zero-row fixture should produce an empty result. A mixed fixture should preserve the sequence order of the accepted input rows.

## Separate filtering rows from transforming values

1. **Putting `else` in the filter part.** The filter form is `for x in it if cond`. A conditional value needs `expr_if_true if cond else expr_if_false` before the `for`.
2. **Expecting a tuple from round brackets.** Round brackets create a generator expression. Use `tuple(...)` when you need a tuple.
3. **Using a comprehension for side effects.** Calling `print` or `append` inside a comprehension builds a throwaway list of `None` values. Use a plain `for` loop instead.
4. **Duplicate keys in a dictionary comprehension.** The last value for a key wins. If two orders share an id, the second overwrites the first without a warning.
5. **Reading the loop variable after the comprehension.** The variable is local to the comprehension in Python 3. Assign the result to a name and use that name instead.

## Trace comprehension expressions and filter clauses for the exam

- Predict the type and the content of a list, set or dictionary comprehension from its brackets and clauses.
- Tell the difference between a filter `if` (no `else`) and a conditional expression (with `else`).
- Recognise that round brackets do not produce a tuple.
- Trace the iteration order and the output for a comprehension over a list of dictionaries or tuples.

## Review the comprehension expressions and filter clauses contract

- A comprehension builds a list, set or dictionary from an iterable in one expression.
- The `for` clause supplies the items, the optional `if` clause keeps items, and the output expression transforms them.
- A conditional expression chooses between two values and always needs an `else`.
- Set comprehensions remove duplicates and dictionary comprehensions keep the last value for a repeated key.
- Round brackets create a generator expression, not a tuple.
- Comprehension loop variables are local to the comprehension in Python 3.
