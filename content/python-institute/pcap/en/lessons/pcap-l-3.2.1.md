---
id: pcap-l-3.2.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-3.2.1]
lang: en
title: "Analyzing string immutability and comparison behavior"
summary: "Why string methods return new strings instead of changing the original, why item assignment raises TypeError, and how == and < compare strings by code point."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/stdtypes.html#text-sequence-type-str
    title: "Text Sequence Type: str (Python Library Reference)"
    checked: 2026-12-23
    expect: ["immutable sequences of Unicode code points"]
  - url: https://docs.python.org/3/library/stdtypes.html#str.upper
    title: "str.upper (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Return a copy of the string"]
  - url: https://docs.python.org/3/reference/expressions.html#value-comparisons
    title: "Value comparisons (Python Language Reference)"
    checked: 2026-12-23
    expect: ["Comparisons"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A cleanup call leaves the saved name untouched

A reporting script cleans up customer names before it saves them. A developer writes `name.strip()` and `name.title()` and expects the stored value to change. The saved names still have the spaces and the wrong capitals. A second bug appears in the sorting of product codes: the list shows "B10" before "B9", and a manager asks why. Both problems come from two properties of Python strings. A string cannot be changed in place, so every operation produces a new string. Comparison operators compare the code points one position at a time. This lesson explains both properties, with the exact errors and results.

## Immutability, equality, and code-point ordering

### Strings are immutable

The Python documentation describes the `str` type as a sequence of Unicode code points, and it is immutable. Once a string object exists, its contents cannot change. Operations that transform text return a string value and leave the original object's contents alone.

The most common forms of this rule are:

- **Item assignment fails.** `s[0] = "P"` raises `TypeError`, because strings do not support item assignment.
- **Methods return new strings.** `s.upper()`, `s.strip()` and `s.replace()` return a new string. The original is not changed. The method call must be assigned, or the result is lost.
- **Augmented assignment rebinds the name.** `s += "x"` creates a new string and binds the name `s` to it. Another name that referred to the old string still refers to the old string.

The documentation for methods such as `str.upper()` says that they return a copy of the string. That wording is the signal that the original is untouched.

### Identity and equality

The `==` operator compares values. Two strings with the same code points are equal. The `is` operator compares identity, which is whether two names refer to the same object. Two equal strings can be separate objects, so `is` is the wrong tool for comparing text. Use `is` only when you need to test identity, for example `x is None`. A reviewer who sees `is` between two text values should ask whether `==` was meant. The two operators can give different answers for equal text, so the code should not rely on identity for text.

### Ordering

The relational operators `<`, `<=`, `>` and `>=` compare strings lexicographically. Python compares the first pair of characters that differ, using their code points. If one string is a prefix of the other, the shorter string is smaller. The comparison does not understand numbers or case. This is the source of the product code problem in the scenario.

The table shows the results for a few pairs.

| Expression | Result | Reason |
|---|---|---|
| `"B10" < "B9"` | True | the second characters are `1` and `9`, and `"1"` comes before `"9"` |
| `"Zebra" < "apple"` | True | `"Z"` (code point 90) is before `"a"` (code point 97) |
| `"pilot" < "pilots"` | True | the shorter string is a prefix of the longer one |
| `"abc" == "abc"` | True | the code points are the same |

### Case and comparison

Because comparison uses code points, uppercase ASCII letters sort before lowercase ASCII letters. A case-insensitive comparison needs a normalizing step. The method `str.casefold()` returns a form for caseless matching, and `str.lower()` is the usual choice for simple sorting.

## Compare cleaned values and sort product codes

The first example shows that a string method does not change the original.

```python
# immutable_methods.py
name = "  ada lovelace  "
clean = name.strip().title()
print(repr(name))     # '  ada lovelace  '
print(clean)          # Ada Lovelace
name = name.strip()
print(repr(name))     # 'ada lovelace'
```

The first `repr` shows the original with its spaces. The variable `clean` holds the new string. The reassignment in the last two lines is the only change to the name, and it creates a second string object.

The second example shows the error raised by item assignment.

```python
# item_assignment.py
code = "pilot"
try:
    code[0] = "P"
except TypeError as err:
    print(type(err).__name__)    # TypeError
    print(err)                   # 'str' object does not support item assignment
print(code)                      # pilot

code = code[0].upper() + code[1:]
print(code)                      # Pilot
```

The fix builds a new string from parts of the old one. The original object is never modified.

The third example shows aliasing. Two names can refer to one string, and a rebind of one name does not change the other.

```python
# aliasing.py
first = "pilot"
second = first
first += "s"
print(first)                     # pilots
print(second)                    # pilot
```

After `first += "s"`, the name `first` refers to a new object. The name `second` still refers to the original `"pilot"`.

The fourth example shows the ordering problem from the scenario and a fix.

```python
# product_codes.py
codes = ["B10", "B9", "B2"]
print(sorted(codes))             # ['B10', 'B2', 'B9']

def numeric_key(code):
    return code[0], int(code[1:])

print(sorted(codes, key=numeric_key))   # ['B2', 'B9', 'B10']
```

Plain sorting compares characters, so `"B10"` comes before `"B2"`, because `"1"` is less than `"2"`. The key function converts the numeric part to an integer. The sort then compares numbers, not characters. This is the fix the manager needed.

## Compare caseless text without overwriting the display label

The [string casefold reference](https://docs.python.org/3/library/stdtypes.html#str.casefold) gives the German sharp S as an example where a caseless matching form differs from ordinary lowercasing. The Python [expression reference](https://docs.python.org/3/reference/expressions.html#value-comparisons) describes comparison by numerical code points. Adapt the vendor example to a help desk lookup that preserves the human-facing label.

```python
label = "Straße"
query = "STRASSE"
comparison_key = label.casefold()
assert comparison_key == query.casefold()
assert label.lower() != query.lower()
assert label == "Straße"
print(comparison_key)
```

The method returns a value for caseless matching, and the original label remains available for display. The casefolded strings compare equal. Lowercasing the two strings would yield different results because the letter sharp S remains in the lowercased label. A test with only ASCII words would not distinguish the two policies in this example. Tests for lookup and display should therefore exercise the differing pair and the unchanged original.

Caseless comparison is separate from textual normalization. If the data source may represent the same accented character with combining marks, define a normalized form under the source contract before comparing. If a team stores human-facing names, avoid replacing the display label with a transformed comparison key. More than one input value can map to the same key. If those values identify distinct records, the lookup needs a policy for collisions or a separate stable ID. A successful equality check only establishes that the strings after transformation have equal code points.

## Avoid identity checks for textual values

- **Ignoring the return value of a string method.** `name.strip()` does nothing to `name`. Assign the result.
- **Expecting item assignment to work.** Build a new string with slicing and concatenation, or use a list of characters when many changes are needed.
- **Using `is` to compare text.** Use `==`. Identity is not a reliable test for equal strings.
- **Sorting numbers stored as text.** The result is alphabetical, not numerical. Convert the numeric part before sorting.
- **Expecting case-insensitive ordering.** Uppercase letters sort first. Normalize the case before comparing when you need caseless order. Normalizing a copy keeps the stored value unchanged, which is the safer choice for names and codes that users see.

## Trace rebinding and comparison for the exam

- Predict the result of a string method call, and state whether the original string changed.
- Identify the `TypeError` raised by item assignment on a string.
- Explain how two names that refer to one string behave after one of them is rebound.
- Predict the result of `==`, `<` and sorting for pairs of strings, including numbers stored as text.
- Choose a key function that sorts text containing numbers in numeric order.

## Check raw and cleaned values independently

- A `str` is immutable. Item assignment raises `TypeError`.
- String methods return a new string, and the original is unchanged. Assign the result.
- `==` compares values. `is` compares identity, which is the wrong test for text.
- Ordering compares code points, so `"B10"` sorts before `"B2"` and uppercase sorts before lowercase.
- A key function can convert the numeric part before sorting.
