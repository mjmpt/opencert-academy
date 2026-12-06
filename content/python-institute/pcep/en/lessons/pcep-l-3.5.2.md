---
id: pcep-l-3.5.2
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-3.5.2]
lang: en
title: "Transforming and searching strings with methods"
summary: "lower, upper, capitalize, title and swapcase, find, split, join, strip, lstrip, rstrip and replace, and the rule that string methods return new strings."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-05
    expect: ["str.lower", "str.upper", "str.find", "str.split", "str.join", "str.strip", "str.replace"]
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Strings"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-05
    expect: ["immutable"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A data-cleaning task: a CSV export from the HR system contains names typed by hand as `"  aNa  SILVA "`, `"BRUNO costa"` and `"carla  Dias"`. The script must trim the spaces, fix the capitalization and split the name into parts. Another script reads a line `"cpu,mem,disk"` and must turn it into a list, and a third has to replace a path separator in thousands of lines. All of it is done with string methods, and all of it depends on a single rule: strings never change, so every method returns a new one.

## What you need to know

### Strings are never changed in place

A **method** is a function that belongs to a type and is called with a dot: `text.upper()`. Because strings are immutable, every string method returns a **new string** and leaves the original untouched. Calling `text.upper()` on its own line and ignoring the result does nothing useful. You must store the result: `text = text.upper()`, or use it directly in an expression.

### Changing case

| Method | Effect | `"hELLo wORLD"` becomes |
|---|---|---|
| `lower()` | All letters to lowercase | `"hello world"` |
| `upper()` | All letters to uppercase | `"HELLO WORLD"` |
| `capitalize()` | First letter upper, the rest lower | `"Hello world"` |
| `title()` | First letter of each word upper, the rest lower | `"Hello World"` |
| `swapcase()` | Upper becomes lower and the reverse | `"HellO WorlD"` |

`lower()` is the standard way to compare text without regard to case: `answer.lower() == "yes"`.

### Searching with find()

`text.find(sub)` returns the **index of the first occurrence** of `sub`, or **`-1`** if it is not found. It never raises an error for a missing value. A second argument gives a start index, so you can find later occurrences. A related method, `index()`, behaves the same but raises `ValueError` when the text is missing. Remember that `find` returns a position, so a result of `0` means "found at the start", and a test `if text.find("x"):` is a bug. The correct tests are `text.find("x") != -1` or simply `"x" in text`.

### Splitting and joining

- `text.split()` with no argument splits at any run of **white space** and removes empty parts. `"a  b c".split()` gives `["a", "b", "c"]`.
- `text.split(sep)` splits at every occurrence of the separator: `"cpu,mem,disk".split(",")` gives `["cpu", "mem", "disk"]`. Consecutive separators produce empty strings: `"a,,b".split(",")` gives `["a", "", "b"]`.
- `sep.join(items)` does the opposite. It glues a list of **strings** together with `sep` between them: `"-".join(["a", "b"])` gives `"a-b"`. The items must all be strings, otherwise a `TypeError` appears. The separator comes first, which beginners often find backwards.

### Removing characters at the edges

| Method | Removes |
|---|---|
| `strip()` | White space from both ends |
| `lstrip()` | White space from the left end |
| `rstrip()` | White space from the right end |
| `strip(chars)` | Any of the characters in `chars` from both ends |

White space means spaces, tabs and line breaks. The characters in the argument form a **set of characters**, not a word: `"xxhixx".strip("x")` is `"hi"`, and `"abcba".strip("ab")` is `"c"`. Only the edges are touched, never the middle.

### Replacing

`text.replace(old, new)` returns a copy in which every occurrence of `old` is replaced with `new`. A third argument limits the number of replacements. If `old` does not appear, the result is equal to the original.

### Chaining methods

Because each method returns a string, calls can be chained from left to right: `name.strip().title()` first removes the spaces and then fixes the capitalization.

## How it works in practice

The name clean-up from the scenario:

```python
raw = "  aNa  SILVA "

clean = raw.strip().title()
print(clean)
print(clean.split())
print(raw)
```

The output is:

```
Ana  Silva
['Ana', 'Silva']
  aNa  SILVA
```

`strip()` removes the outer spaces, `title()` fixes the capitals, and the double space between the names is untouched, because `strip` works only at the edges. `split()` with no argument ignores the double space. The last line shows that `raw` was not changed.

Parsing a comma separated list:

```python
line = "cpu,mem,disk"
items = line.split(",")
print(items)
print(len(items))
print(" | ".join(items))
```

The output is `['cpu', 'mem', 'disk']`, `3` and `cpu | mem | disk`.

Searching and replacing in a path:

```python
path = "var/log/app/error.log"
print(path.find("log"))
print(path.find("tmp"))
print(path.replace("/", "\\"))
print(path.replace("log", "txt", 1))
```

The output is:

```
4
-1
var\log\app\error.log
var/txt/app/error.log
```

The first `log` starts at index 4. A missing text gives `-1`. The last line replaces only the first occurrence, because of the third argument `1`, so `error.log` is untouched.

A case-insensitive check, and the effect of forgetting to store the result:

```python
answer = "  YES "
print(answer.strip().lower() == "yes")

word = "disk"
word.upper()
print(word)
word = word.upper()
print(word)
```

The first `print` shows `True`. The second shows `disk`, because the result of `word.upper()` was thrown away. After the assignment, the third shows `DISK`.

Stripping characters:

```python
print("--report--".strip("-"))
print("data.csv".rstrip(".csv"))
```

The first prints `report`. The second prints `data`, because `rstrip(".csv")` removes any of the characters `.`, `c`, `s` and `v` from the right end, one after another, and stops at `a`. That is why `strip` with an argument is not a way to remove a suffix.

### Method summary

| Task | Call |
|---|---|
| Compare ignoring case | `a.lower() == b.lower()` |
| Remove outer spaces | `text.strip()` |
| Text to list of words | `text.split()` |
| List of strings to text | `", ".join(items)` |
| Where is it? | `text.find("x")`, `-1` if absent |
| Replace all | `text.replace("a", "b")` |

## Common pitfalls

- **Ignoring the return value.** `text.upper()` alone changes nothing. Assign the result.
- **Testing `if text.find("x"):`.** An index of 0 is false, and `-1` is true. Compare with `-1`, or use `in`.
- **Joining a list that contains numbers.** `"-".join([1, 2])` raises `TypeError`. Convert with `str()` first.
- **Reversing the roles in `join`.** The separator is the object, and the list is the argument.
- **Using `strip("abc")` as a prefix or suffix remover.** It removes any of those characters, not the word.
- **Expecting `split()` to drop empty parts when a separator is given.** `"a,,b".split(",")` keeps an empty string.

## Exam focus

- Predict the result of `lower()`, `upper()`, `capitalize()`, `title()` and `swapcase()`.
- Use `find()` and know that it returns `-1` for a missing text.
- Split a string into a list with `split()` and rebuild it with `join()`.
- Remove spaces or chosen characters from the edges with `strip()`, `lstrip()` and `rstrip()`.
- Replace text with `replace()`, and explain why the original string stays unchanged.

## Summary

- String methods return new strings, and the original is never modified.
- `lower()`, `upper()`, `capitalize()`, `title()` and `swapcase()` change the case.
- `find()` gives the index of the first match or `-1`.
- `split()` makes a list, and `join()` makes a string from a list of strings.
- `strip()`, `lstrip()` and `rstrip()` clean the edges and treat their argument as a set of characters.
- `replace()` substitutes text and can be limited by a count.
