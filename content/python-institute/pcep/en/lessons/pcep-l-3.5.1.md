---
id: pcep-l-3.5.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-3.5.1]
lang: en
title: "Strings, quotes, indexing and slicing"
summary: "String literals with single, double and triple quotes, escape sequences, multiline text, indexing and slicing characters, immutability, len(), and in and not in."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Strings", "slicing", "immutable"]
  - url: https://docs.python.org/3/reference/lexical_analysis.html
    title: "Lexical analysis (Python Language Reference)"
    checked: 2026-12-05
    expect: ["String and Bytes literals", "escape sequence"]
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

A support engineer must clean up a log line that arrives as one long string: `2026-12-05 ERROR disk=/dev/sda1 full`. She needs the date (the first ten characters), the severity word, and a check whether the line mentions `disk`. She also has to print a message that contains both quote types, a file path with backslashes and a line break. Strings look simple, but they come with rules for quotes, escapes and positions that are easy to get wrong.

## What you need to know

### Writing string literals

A **string** is a sequence of characters. You can write a literal in three ways, and all produce the same type, `str`.

| Form | Example | Notes |
|---|---|---|
| Single quotes | `'disk full'` | Can contain double quotes |
| Double quotes | `"disk full"` | Can contain single quotes |
| Triple quotes | `'''text'''` or `"""text"""` | Can span several lines, can contain both quote types |

The opening and closing quote must be of the same kind. To put a quote character **inside** a string you have three options: use the other kind of quote around it (`"It's fine"` or `'say "hi"'`), put a backslash before it (`'It\'s fine'`), or use a triple-quoted string.

### Escape sequences

A backslash in a string starts an **escape sequence**, a short code for a character that is hard to type.

| Sequence | Meaning |
|---|---|
| `\n` | New line |
| `\t` | Tab |
| `\\` | One backslash |
| `\'` | Single quote |
| `\"` | Double quote |

So `print("a\nb")` prints two lines, and `print("C:\\logs")` prints `C:\logs`. A single backslash before a character that is not an escape code can lead to surprises, especially in Windows paths such as `"C:\new"`, where `\n` becomes a new line. Double the backslash, or put an `r` before the opening quote to make a **raw string**, `r"C:\new"`, in which backslashes are literal.

### Multiline strings

Triple quotes keep line breaks exactly as typed:

```python
message = """Line one
Line two"""
```

The string has two lines. The indentation inside the triple quotes becomes part of the text, so do not indent the continuation lines if you do not want the spaces. Another way to write several lines is to put `\n` inside a normal string.

### Indexing and slicing

A string is a **sequence**, so it works like a list of one-character strings. The first character has index 0, the last has index -1. Slicing uses `text[start:stop:step]` with the same rules as for lists: the stop index is excluded, defaults fill missing values, and out-of-range limits are trimmed. A slice returns a **new string**. Asking for a single position that does not exist raises an `IndexError`.

For `text = "ERROR"`:

| Expression | Result |
|---|---|
| `text[0]` | `"E"` |
| `text[-1]` | `"R"` |
| `text[1:3]` | `"RR"` |
| `text[:2]` | `"ER"` |
| `text[2:]` | `"ROR"` |
| `text[::-1]` | `"RORRE"` |
| `text[::2]` | `"ERR"` |

### Immutability

Strings are **immutable**. You cannot change a character in place. `text[0] = "e"` raises a `TypeError`. To get a modified string, build a new one by slicing and joining: `"e" + text[1:]` gives `"eRROR"`. Every operation that seems to change a string actually returns a new one, and the original stays as it was.

### Length and membership

`len(text)` counts all characters, including spaces and escape sequences as one character each: `len("a\nb")` is `3`. The operators `in` and `not in` test whether a **substring** appears in a string: `"disk" in line` is `True` if those four characters occur next to each other. The test is case sensitive, so `"Disk" in "disk full"` is `False`.

### Strings as sequences in loops

Because a string is a sequence, a `for` loop visits its characters one by one, and `range(len(text))` visits the index numbers. A loop over the string is the right choice when you only need the characters, and the index version is the right choice when you need the position, for example to compare a character with its neighbor. The built-in `enumerate()` gives both at once. Strings also support `+` for joining and `*` for repetition, as shown in the operators lesson, and comparison operators compare them character by character, so `"abc" < "abd"` is `True`.

### Characters and their codes

Every character has a numeric code. The built-in `ord("A")` returns `65`, and `chr(65)` returns `"A"`. Comparisons between strings use these codes, which is why capital letters sort before lowercase letters. You rarely need the codes in daily scripts, but they explain why `"Zebra" < "apple"` is `True` and why sorting a list of mixed-case names puts the capitalized names first.

## How it works in practice

The log line from the scenario:

```python
line = "2026-12-05 ERROR disk=/dev/sda1 full"

print(line[:10])
print(line[11:16])
print(line[-4:])
print(len(line))
print("disk" in line)
print("warning" not in line)
```

The output is:

```
2026-12-05
ERROR
full
36
True
True
```

The date is the first ten characters, `line[:10]`. The severity starts after the space at index 10, so `line[11:16]` returns `ERROR`. The last four characters are `full`. Counting every character gives a length of 36.

Quotes and escapes in one print:

```python
print("She said \"stop\" and 'wait'")
print('It\'s a path: C:\\logs')
print("Name:\tAna\nRole:\tAdmin")
```

The output is:

```
She said "stop" and 'wait'
It's a path: C:\logs
Name:	Ana
Role:	Admin
```

The tab characters create the alignment, and `\n` splits the last print into two lines.

A multiline string:

```python
banner = """=== Report ===
Status: OK"""
print(banner)
print(len(banner))
```

This prints the two lines, and the length is 25: 14 characters in the first line, 1 for the line break and 10 in the second.

Immutability in action:

```python
word = "disk"
try:
    word[0] = "D"
except TypeError:
    print("cannot assign")

word = "D" + word[1:]
print(word)
```

The first part prints `cannot assign`. The second creates a new string, and `word` now refers to `Disk`. The old string `disk` was never modified.

Iterating over characters:

```python
count = 0
for ch in "mississippi":
    if ch == "s":
        count += 1
print(count)
```

This prints `4`.

## Common pitfalls

- **Mixing quote types.** `'it's'` ends the string at the second quote and fails. Use `"it's"` or escape the quote.
- **Backslashes in Windows paths.** `"C:\new\table"` contains a new line and a tab. Use `\\` or a raw string.
- **Trying to change a character.** `s[0] = "x"` is a `TypeError`. Build a new string.
- **Off-by-one in slices.** `s[0:5]` has five characters and excludes index 5.
- **Case differences in `in`.** The test distinguishes upper and lower case. Normalize with `lower()` first.
- **Indenting the lines of a triple-quoted string.** The spaces become part of the text.

## Exam focus

- Create strings with single, double and triple quotes, and include quotes and apostrophes inside them.
- Use the escape sequences `\n`, `\t`, `\\`, `\'` and `\"`, and predict the output.
- Read single characters and slices with positive and negative indexes, including steps.
- Explain why strings are immutable and which error appears when you try to change one.
- Use `len()`, `in` and `not in` on strings.

## Summary

- A string literal uses single, double or triple quotes, and triple quotes allow several lines.
- A backslash begins an escape sequence: `\n`, `\t`, `\\`, `\'` and `\"`.
- Indexes start at 0 and negative indexes count from the end, and slices follow `[start:stop:step]`.
- Strings are immutable, and changes are made by creating new strings.
- `len()` counts characters.
- `in` and `not in` test for a substring, with case sensitivity.
