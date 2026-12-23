---
id: pcap-l-5.3.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-5.3.2]
lang: en
title: "Transforming and filtering iterables with map() and filter()"
summary: "How map() and filter() return lazy iterators in Python 3, how they pair with named functions and lambdas, and when a comprehension is the clearer choice."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python documentation)"
    checked: 2026-12-23
    expect: ["Return an iterator that applies function to every item of iterable", "Construct an iterator from those elements of iterable for which function"]
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python tutorial)"
    checked: 2026-12-23
    expect: ["Lambda Expressions"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Transform and filter iterable data using"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A transform pipeline has already consumed its input

A marketing team sends a discount to every customer with a loyalty score of 60 or more. The data arrives as a list of scores. The script must add a bonus of 5 to each score, keep only the scores that qualify, and print a message for each score. A developer writes the first version with `map` and `filter`, then runs the bonus step twice in the same script. The second run prints nothing, and nobody notices until the report is wrong. The reviewer explains that `map()` and `filter()` return iterators in Python 3, not lists, and that an iterator can be used only once. This lesson covers the behaviour, the exam trap, and the choice between these functions and comprehensions.

## Lazy map and filter objects

### map() returns an iterator

The built-in reference describes `map(function, iterable, /, *iterables)` as a function that returns an iterator that applies `function` to every item of `iterable`, yielding the results. The word iterator matters. `map()` does not build a list. It calls the function when the next value is requested. If nobody requests a value, the function is never called.

When you pass more than one iterable, the function receives one item from each iterable. The reference says that the iterator stops when the shortest iterable is exhausted. The function must take as many arguments as there are iterables.

### filter() returns an iterator

The reference describes `filter(function, iterable, /)` as a function that constructs an iterator from those elements of `iterable` for which `function` is true. It also says that `filter(function, iterable)` is equivalent to the generator expression `(item for item in iterable if function(item))`. If `function` is `None`, the identity function is used, so every element that is false is removed.

This equivalence helps you reason about `filter()`. Read it as a comprehension with an `if` clause, but with a function call in place of the condition.

### Iterators are used once

An iterator remembers its position. When you convert it to a list, the iterator is used up. A second conversion gives an empty list. The same happens if you loop over the iterator twice. To use the results twice, store them in a list first.

`len()` does not work on a `map` or a `filter` object, because these objects do not have a length. Convert them to a list, or use `sum()` or a `for` loop on them.

### Choosing a tool

`map()` and `filter()` are useful when you already have a named function that you want to reuse. Comprehensions are usually easier to read when the transformation is short and written in place. Both forms produce the same values. The exam often asks you to choose between a comprehension and a `map` or `filter` call, and to predict the output of a lazy iterator. Keep the iterator behaviour in mind in both cases.

## Separate selecting records from converting them

The scores are a list of integers. The script creates a bonus iterator and a filter iterator, then converts each one to a list.

```python
scores = [55, 72, 91, 40]

bonus = map(lambda s: s + 5, scores)
qualified = filter(lambda s: s >= 60, scores)

print(type(bonus).__name__)     # map
print(list(bonus))              # [60, 77, 96, 45]
print(list(bonus))              # []
print(list(qualified))          # [72, 91]
```

Trace the lines in order:

1. `map(lambda s: s + 5, scores)` returns a map object. Nothing is computed yet, and the lambda has not run.
2. `filter(lambda s: s >= 60, scores)` returns a filter object. Nothing is computed yet.
3. `type(bonus).__name__` prints `map`. This confirms that the value is an iterator object.
4. `list(bonus)` runs the lambda once for each score: 55 becomes 60, 72 becomes 77, 91 becomes 96, and 40 becomes 45. The list is printed.
5. The second `list(bonus)` finds the iterator already used up, so the result is an empty list.
6. `list(qualified)` keeps the scores that are 60 or more. 55 and 40 are dropped, and the printed list is `[72, 91]`.

The next example uses a named function, two iterables, and the identity form of `filter()`:

```python
def grade(score):
    return "pass" if score >= 60 else "fail"

print(list(map(grade, scores)))
# ['fail', 'pass', 'pass', 'fail']

names = ["ana", "ben", "cy"]
ages = [31, 27]
print(list(map(lambda n, a: f"{n}:{a}", names, ages)))
# ['ana:31', 'ben:27']

print(list(filter(None, [0, 1, "", "a", None, [], [2]])))
# [1, 'a', [2]]
```

The `map` with two iterables stops after two items, because `ages` is the shorter iterable. The `filter(None, ...)` call removes each value that is false, namely 0, the empty string, `None` and the empty list. The values 1, `"a"` and `[2]` are true, so they remain.

Finally, the lazy behaviour can be shown with `print` as the function:

```python
calls = map(print, [1, 2])
print("nothing printed yet")
result = list(calls)     # prints 1 and 2 here
print(result)            # [None, None]
```

The first `print` call inside the `map` is not executed until `list(calls)` runs. The `print` function returns `None`, so the list holds two `None` values.

## Comparison: map, filter and comprehensions

| Task | map or filter | Comprehension | Result type in Python 3 |
|---|---|---|---|
| Add 5 to each score | `map(lambda s: s + 5, scores)` | `[s + 5 for s in scores]` | iterator versus list |
| Keep scores of 60 or more | `filter(lambda s: s >= 60, scores)` | `[s for s in scores if s >= 60]` | iterator versus list |
| Reuse a named function | `map(grade, scores)` | `[grade(s) for s in scores]` | iterator versus list |
| Two iterables | `map(f, a, b)` | `[f(x, y) for x, y in zip(a, b)]` | iterator versus list |

## Observe a one-use filter and map pipeline

The [built-in filter reference](https://docs.python.org/3/library/functions.html#filter) describes yielding only input items whose predicate is true. The [map reference](https://docs.python.org/3/library/functions.html#map) describes applying a function to items through an iterator. The fixture uses both to process unsigned decimal duration fields.

```python
raw = [" 7 ", "bad", "0", "12"]
trimmed = map(str.strip, raw)
usable = filter(str.isdecimal, trimmed)
amounts = map(int, usable)
assert list(amounts) == [7, 0, 12]
assert list(amounts) == []
assert raw == [" 7 ", "bad", "0", "12"]
print(sum(map(int, filter(str.isdecimal, map(str.strip, raw)))))
```

Map yields trimmed strings, filter keeps those for which the method returns true, and the last map converts the selected strings to integers. A zero is still valid under this fixture's policy. Filtering converted integers with `filter(None, ...)` would instead remove zero because its truth value is false. Consuming the final iterator to inspect it also advances upstream iterators. The second list is empty because the first list used all its values. Make a list once if two callers need to inspect a small result, or rebuild the pipeline for each run when the data source can be read again.

## Materialize a result only when the caller needs it

1. **Reusing a map or filter object.** The first use consumes it. Store the results in a list if you need them twice.
2. **Expecting map to run immediately.** The function runs only when a value is requested. A call to `map` alone does nothing.
3. **Calling len() on a map or filter.** These objects have no length. Use `list()` first.
4. **Forgetting that map stops at the shortest iterable.** Extra items in a longer iterable are ignored.
5. **Using a lambda with statements inside.** The function passed to `map` or `filter` must be a callable. A lambda holds one expression, so use a named `def` for longer logic.

## Trace lazy map and filter objects for the exam

- Predict the output of `list(map(...))` and `list(filter(...))`, and recognise when the result is empty because the iterator is used up.
- Explain that `map()` and `filter()` return iterators in Python 3, and state what that means for when the function runs.
- Trace a `map` over two iterables and say where it stops.
- Recognise the equivalence between `filter()` and a comprehension with an `if` clause.

## Review the lazy map and filter objects contract

- `map(function, iterable)` returns an iterator that applies the function to each item when values are requested.
- `filter(function, iterable)` returns an iterator of the items for which the function is true.
- Both functions return iterators in Python 3, not lists.
- An iterator is used up after one pass, so a second `list()` call returns an empty list.
- With several iterables, `map()` stops at the shortest one.
- Use a comprehension for short inline work, and a named function with `map` or `filter` when the function is reused.
