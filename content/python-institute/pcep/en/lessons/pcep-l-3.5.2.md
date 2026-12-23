---
id: pcep-l-3.5.2
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-3.5.2]
lang: en
title: "Transforming and searching strings with methods"
summary: "lower, upper, capitalize, title and swapcase, find, split, join, strip, lstrip, rstrip and replace, and the rule that string methods return new strings."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-23
    expect: ["str.lower", "str.upper", "str.find", "str.split", "str.join", "str.strip", "str.replace"]
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Strings"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-23
    expect: ["immutable"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Data-Cleaning Ticket: Normalizing Messy HR CSV Exports
An HR export arrives with inconsistent whitespace and casing such as `"  aNa  SILVA "` and `"  cpu , mem , disk  "`. Downstream scripts must trim outer spaces, normalize casing, split fields into lists, swap path separators, and reassemble clean delimiter-separated rows. Every transformation uses built-in `str` methods, and every single one obeys one non-negotiable rule: **strings are immutable, so methods never edit the original in place; they always return a new string**.
:::

## Case conversion and the immutable return-value rule

Calling `word.upper()` on its own line calculates the uppercase string and immediately discards it unless you assign the return value (`word = word.upper()`) or pass it straight into another expression:

| Method | Behavior | Result on `"hELLo wORLD"` |
|---|---|---|
| `.lower()` | All cased characters to lowercase | `"hello world"` |
| `.upper()` | All cased characters to uppercase | `"HELLO WORLD"` |
| `.capitalize()` | First character uppercase, all remaining lowercase | `"Hello world"` |
| `.title()` | First letter of each word uppercase, rest lowercase | `"Hello World"` |
| `.swapcase()` | Flips uppercase to lowercase and vice versa | `"HellO WorlD"` |

For case-insensitive comparisons, normalize both sides (or the input) with `.lower()` (e.g., `answer.strip().lower() == "yes"`).

## Searching substrings: `find()` vs `index()`

- **`text.find(sub[, start[, end]])`** returns the **lowest index** where `sub` starts, or **`-1`** if absent. It never raises an exception on missing text.
- **`text.index(sub[, start[, end]])`** behaves identically on hits, but raises **`ValueError`** when `sub` is absent.

**Critical truthiness trap**: never write `if text.find("x"):` to check whether `"x"` was found. If `"x"` starts at index **`0`**, `0` is **falsy** (so the `if` skips a real match), while **`-1`** (not found) is **truthy** (so the `if` triggers on a miss). Always write **`if text.find("x") != -1:`** or, even clearer, **`if "x" in text:`**.

## Splitting, joining, trimming edges, and replacing

### `split()` vs `split(sep)` and `sep.join(items)`

| Operation | Example | Output | Important detail |
|---|---|---|---|
| `text.split()` | `"a   b\tc".split()` | `['a', 'b', 'c']` | Collapses runs of any whitespace; strips leading/trailing whitespace |
| `text.split(sep)` | `"a,,b".split(",")` | `['a', '', 'b']` | Splits at **every** exact `sep`; consecutive separators yield empty `""` items |
| `sep.join(seq)` | `"-".join(["a", "b"])` | `"a-b"` | Called **on the separator**; every item in `seq` must be `str` (else `TypeError`) |

### Edge trimming: `strip()`, `lstrip()`, `rstrip()`

- Without an argument, `strip()` removes leading and trailing **whitespace** (spaces, `\t`, `\n`, `\r`). `lstrip()` trims only the left edge; `rstrip()` trims only the right edge. Interior whitespace is never touched.
- With a `chars` argument, `strip(chars)` treats `chars` as a **set of individual characters**, **not** a whole prefix or suffix substring. For example, `"abcba".strip("ab")` strips `'a'` and `'b'` from both ends until hitting `'c'`, returning `"c"`. Likewise, `"status.csv".rstrip(".csv")` strips `.`, `c`, `s`, and `v` from the right (and even eats the trailing `s` of `"status"` if it reaches it!).

### Replacing substrings: `replace(old, new[, count])`

`text.replace(old, new)` returns a new string with every occurrence of `old` replaced by `new`. Passing a third integer argument limits replacements from left to right (`"var/log/err.log".replace("log", "txt", 1)` returns `"var/txt/err.log"`).

### Method chaining

Because every transformation returns a new `str`, you can chain calls left-to-right: `raw.strip().lower().replace("/", "-")`.

## Interactive Python 3 workbench: normalize and join fields in `clean_names.py`

Fix `clean_names.py` below so `clean` trims outer whitespace from `raw`, converts it to lowercase, splits on `","`, and prints `"cpu|mem|disk"`:

```oca-lab
{
  "id": "pcep-l-3-5-2-str-methods",
  "type": "code",
  "lang": "python",
  "file": "clean_names.py",
  "title": "Chain String Methods to Clean and Rejoin CSV Fields",
  "prompt": "Fix clean_names.py so it stores the stripped, lowercased string, splits on comma, and joins with '|' to print exactly: cpu|mem|disk",
  "trademark": "Browser-based Python 3 practice workbench. Python is a registered trademark of the Python Software Foundation. OpenCert Academy is not affiliated with the Python Software Foundation or Python Institute.",
  "starter": "raw = \"  CPU,MEM,DISK  \"\nraw.strip().lower()\nparts = raw.split(\",\")\nprint(\"|\".join(parts))",
  "hint": "String methods return a new string: assign clean = raw.strip().lower() and call clean.split(\",\") instead of ignoring the return value.",
  "diagnostics": [
    { "match": "^\\s*raw\\.strip\\(\\)\\.lower\\(\\)\\s*$", "why": "Calling raw.strip().lower() without assigning it discards the new string. Assign raw = raw.strip().lower() (or clean = ...)." }
  ],
  "tests": [
    {
      "name": "Stores cleaned string and outputs cpu|mem|disk",
      "mustMatch": "=\\s*raw\\.strip\\(\\)\\.lower\\(\\)|=\\s*raw\\.lower\\(\\)\\.strip\\(\\)",
      "expectOutput": "cpu|mem|disk",
      "okMsg": "Captured the returned string cleanly and joined into cpu|mem|disk.",
      "failMsg": "Assign the return value of strip().lower() so stdout prints exactly cpu|mem|disk."
    }
  ]
}
```

## Chaining string methods in production cleanup scripts

```python
raw = "  aNa  SILVA "
clean = raw.strip().title()
print(clean)             # Ana  Silva  (interior double space kept)
print(clean.split())     # ['Ana', 'Silva'] (split() collapses runs of spaces)
print(raw)               #   aNa  SILVA   (original untouched)

path = "var/log/app/error.log"
print(path.find("log"))                  # 4
print(path.find("tmp"))                  # -1
print(path.replace("log", "txt", 1))     # var/txt/app/error.log
```

:::predict Predict before running: what does this snippet print?
```python
word = "disk"
word.upper()
print(word, "axbxa".strip("ax"), "a,,b".split(","))
```
It prints **`disk b ['a', '', 'b']`**. `word.upper()` without assignment leaves `word` as `"disk"`. `"axbxa".strip("ax")` removes both `'a'` and `'x'` from either end until `'b'`. Splitting `"a,,b"` on explicit `","` preserves the empty string between consecutive commas.
:::

## Keep empty fields visible while normalizing a report

The [built-in string methods reference](https://docs.python.org/3/library/stdtypes.html#str.split) demonstrates `'1,2,,3'.split(',')`, which retains an empty field between adjacent delimiters. It also shows splitting on whitespace with no explicit separator, where consecutive whitespace is treated as one separator. The course example below adapts the documented explicit separator behavior for a pipe-delimited report whose third field may be empty.

```python
raw = " E-42 | READY | "
fields = raw.split("|")
ticket = fields[0].strip()
status = fields[1].strip().lower()
owner = fields[2].strip()
clean = "|".join([ticket, status, owner])
assert clean == "E-42|ready|"
assert clean.split("|") == ["E-42", "ready", ""]
print(clean)
```

The first call produces three strings, including the third field with a space. Stripping that field removes the space and leaves an empty string. Lowercasing the status returns new text, which is stored in `status`. The record ID retains its original case. The final join preserves a separator after the status because the empty owner field still belongs to the record. The original `raw` is unchanged.

| Input variation | What to verify |
|---|---|
| Last field is empty | Output retains the trailing pipe |
| Owner name contains spaces | Strip edge spaces and preserve interior spaces |
| Status uses mixed case | Store the value returned by `lower()` |
| Fewer than three fields | Detect invalid shape before positional access |

The exact input dialect matters. Bare whitespace splitting would discard edge whitespace and would leave pipe characters inside the tokens. It would also lose the positional meaning of intentionally empty fields. If the report represents quoted strings in which an embedded pipe is allowed, an ordinary split cannot determine which separators are outside quotes. Use the format's published parser rules. Test invalid shape before accessing the third field, which would otherwise raise `IndexError` when the delimiter is missing.

Check the position returned by `find()` before using it as a condition. Zero means the search matched at the start, and negative one means that no match was found. A plain truth test would reverse those two expectations because zero is falsy and negative one is truthy. Compare the result to negative one, or use membership when you only need a yes-or-no answer. The browser workbench checks its specific normalization result. The sample here verifies the meaning of explicit delimiters and unaffected label casing with CPython.

:::warning Common string method traps on PCEP-30-03
- **Discarding the returned string**: `s.strip()` alone does nothing; always assign `s = s.strip()`.
- **Using `if s.find(sub):` as a boolean found test**: index `0` is falsy and `-1` (missing) is truthy; test `s.find(sub) != -1` or `sub in s`.
- **Joining non-strings (`",".join([1, 2, 3])`)**: raises **`TypeError`**; convert elements to strings first.
- **Calling `items.join(",")` backwards**: `join` is a method on the **separator string** (`",".join(items)`), not on the list.
- **Treating `strip("abc")` as suffix/prefix removal**: it strips **any individual character** in the set `{'a', 'b', 'c'}` from both ends.
:::

:::exam-lens PCEP objective 3.5.2 string methods checklist
- Predict exact outputs for `lower`, `upper`, `capitalize`, `title`, and `swapcase`, remembering that originals never mutate.
- Contrast `find()` (returns `-1` on miss) with `index()` (raises `ValueError`) and avoid the `if s.find(...):` truthiness bug.
- Use `split()` (whitespace collapsing) vs `split(sep)` (keeps empties), `sep.join(str_list)`, `strip`/`lstrip`/`rstrip` character sets, and `replace(old, new, count)`.
:::
