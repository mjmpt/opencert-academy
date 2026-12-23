---
id: pcep-l-3.5.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-3.5.1]
lang: en
title: "Strings, quotes, indexing and slicing"
summary: "String literals with single, double and triple quotes, escape sequences, multiline text, indexing and slicing characters, immutability, len(), and in and not in."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-23
    expect: ["Strings", "slicing", "immutable"]
  - url: https://docs.python.org/3/reference/lexical_analysis.html
    title: "Lexical analysis (Python Language Reference)"
    checked: 2026-12-23
    expect: ["String and Bytes literals", "escape sequence"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Sequence Types"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident Triage Task: Parsing Fixed-Width Syslog Lines Safely
A support engineer must inspect incoming alert strings formatted as `2026-12-05 ERROR disk=/dev/sda1 full`. She needs the 10-character ISO date, the 5-character severity tag, and a fast check for whether `"disk"` appears anywhere in the line. She also has to emit Windows paths containing backslashes and messages mixing single and double quotes. Mastering string literals, escape sequences, zero-based slicing, and string immutability prevents broken parsers and accidental newline corruption.
:::

## String literal forms, quotes, and escape sequences

In Python, every text value is an instance of **`str`**, a Unicode sequence of characters. Single quotes, double quotes, and triple quotes all create the exact same `str` type:

| Literal form | Example | When to choose it |
|---|---|---|
| Single quotes | `'disk full'` | Standard text or text containing unescaped double quotes (`'say "ok"'`) |
| Double quotes | `"It's full"` | Text containing apostrophes or single quotes without needing backslashes |
| Triple quotes | `'''...'''` or `"""..."""` | Multi-line banners, docstrings, or text containing both quote kinds |
| Raw string | `r"C:\new\logs"` | Windows paths and regular expressions where `\` must stay literal |

Inside ordinary (non-raw) string literals, a backslash (`\`) begins an **escape sequence**:

| Escape | Meaning | `len()` contribution |
|---|---|---|
| `\n` | Line feed (new line) | 1 character (`len("a\nb") == 3`) |
| `\t` | Horizontal tab | 1 character |
| `\\` | Literal single backslash | 1 character (`len("\\") == 1`) |
| `\'` | Literal single quote inside single-quoted string | 1 character |
| `\"` | Literal double quote inside double-quoted string | 1 character |

Watch out for Windows paths inside normal strings: `"C:\new\table"` contains a newline (`\n`) followed by `ew`, then a tab (`\t`) followed by `able`. Either escape every backslash (`"C:\\new\\table"`) or prefix a raw string (`r"C:\new\table"`). Note one subtle raw-string rule tested on Python exams: a raw string **cannot end with an odd number of backslashes** (`r"C:\"` is a `SyntaxError`).

### Multi-line triple-quoted strings and indentation

Triple-quoted strings preserve every line break and every leading space verbatim:

```python
banner = """=== Report ===
Status: OK"""
print(len(banner))   # 25 (14 + 1 newline + 10)
```

If you indent lines inside a triple-quoted string inside a function, those leading spaces become part of the string value.

## Indexing, slicing, and string immutability

Because `str` is a **sequence** like `list` and `tuple`, indexing starts at `0` from the left and `-1` from the right, and slicing uses `text[start:stop:step]` where `stop` is always **excluded** and out-of-range slice endpoints trim silently without error. Single out-of-range indexing (`text[99]`) raises **`IndexError`**.

For `text = "ERROR"`:

| Expression | Result | Why |
|---|---|---|
| `text[0]` / `text[-1]` | `"E"` / `"R"` | First and last characters |
| `text[1:3]` | `"RR"` | Characters at indexes `1` and `2` |
| `text[:2]` / `text[2:]` | `"ER"` / `"ROR"` | Prefix up to index 2; suffix from index 2 onward |
| `text[::2]` | `"ERR"` | Every second character (indexes `0, 2, 4`) |
| `text[::-1]` | `"RORRE"` | Full reversed copy |
| `text[10:20]` | `""` | Out-of-range slice trims to empty string safely |

### Immutability rule

Strings are strictly **immutable**. Reassigning a character in place (`text[0] = "e"`) raises **`TypeError: 'str' object does not support item assignment`**. Instead, build a new string by slicing and concatenating (`text = "e" + text[1:]`) and bind the variable to that new string.

## Membership (`in`), iteration, and Unicode code points (`ord`/`chr`)

- **`in` and `not in`** test whether a **contiguous substring** exists anywhere inside a string. The check is **case-sensitive**: `"disk" in "disk full"` is `True`, whereas `"Disk" in "disk full"` is `False`. Also remember the empty string is always present: `"" in "abc"` evaluates to `True`.
- **Iteration**: `for ch in word:` visits each one-character string in order; `range(len(word))` or `enumerate(word)` provides indexes alongside characters.
- **Concatenation (`+`) and repetition (`*`)**: `"hi" + "!"` joins strings; `"=" * 5` repeats `"====="`; `"x" * 0` or `"x" * -2` yields `""`.
- **Lexicographical comparisons & character codes**: Python compares strings character by character using **Unicode code points** returned by **`ord(ch)`** (inverse **`chr(code)`**). Because `ord("A") == 65`, `ord("Z") == 90`, and `ord("a") == 97`, **all uppercase ASCII letters sort before all lowercase ASCII letters**, making `"Zebra" < "apple"` evaluate to **`True`** and `"10" < "2"` evaluate to **`True`** (comparing `'1'` (49) against `'2'` (50)).

## Parsing a sample log line in Python 3

```python
line = "2026-12-05 ERROR disk=/dev/sda1 full"

date_part = line[:10]          # '2026-12-05'
severity = line[11:16]         # 'ERROR'
tail_word = line[-4:]          # 'full'
print(date_part, severity, tail_word)
print(len(line), "disk" in line, "warning" not in line)   # 36 True True

# Escapes and mixed quotes
print("She said \"stop\" and 'wait'")
print('Path: C:\\logs\\app.log')
print("Name:\tAna\nRole:\tAdmin")

# Immutability workaround: construct a new string
word = "disk"
word = "D" + word[1:]
print(word)                    # Disk

# Counting matches with a character loop
s_count = 0
for ch in "mississippi":
    if ch == "s":
        s_count += 1
print(s_count)                 # 4
```

:::predict Predict before running: what does this snippet print?
```python
s = "a\nb\\c"
print(len(s), s[::-1][0], "Z" < "a")
```
It prints **`5 c True`**. The string `s` holds 5 characters (`'a'`, newline `'\n'`, `'b'`, single backslash `'\\'`, `'c'`). Reversing `s` puts `'c'` at index `0`. Finally, `ord('Z')` (90) is less than `ord('a')` (97), so `"Z" < "a"` is `True`.
:::

## Extract fixed-width labels from a sample reading

The [Python tutorial's string slicing example](https://docs.python.org/3/tutorial/introduction.html#text) uses a labeled diagram to show that slice bounds sit between characters. It also shows how an out-of-range slice differs from an out-of-range index. Apply those rules to a fixed-width record for the ticket. The sample text uses an explicit record layout for teaching. Check the actual producer's format before using position-based parsing.

```python
record = "A14 READY"
assert record[:3] == "A14"
assert record[3] == " "
assert record[4:] == "READY"
assert record[-1] == "Y"
assert record[9:12] == ""
print(record[:3], record[4:], sep=":")
```

The identifier takes the first three positions, so its slice ends at position three without consuming the space stored at that position. The status begins at position four. Omitting its stop uses the remainder of the string. The final index returns the letter Y. The string contains nine characters, so a slice starting at nine is empty. Indexing directly at position nine would raise `IndexError`. The printed line is `A14:READY`.

Now consider a malformed input with fewer than four characters. The identifier slice can still return a shorter substring, and the status slice may be empty without raising an error. Validate the minimum length and separator if the ticket contract requires both fields. Test a record with an unexpected separator, an empty line, and a status containing Unicode characters. Python `str` indexes Unicode code points. A visually accented letter may be represented by one code point or by a base letter and a combining mark. A protocol that defines offsets in encoded bytes needs byte-oriented parsing with the protocol's encoding. For this example the labels and space are ASCII and the positions are defined in characters.

:::warning Common string literal and slicing traps on PCEP-30-03
- **Unescaped matching quotes**: `'it's'` terminates early and raises `SyntaxError`; wrap in double quotes `"it's"` or escape `'it\'s'`.
- **Accidental escape sequences in Windows paths**: `"C:\new\test"` injects a newline and tab; double backslashes (`\\`) or use a raw string (`r"C:\new\test"`).
- **Trying in-place mutation (`s[0] = "A"`)**: raises `TypeError`; strings are immutable and must be rebuilt via slicing or methods.
- **Counting escape characters as 2 chars in `len()`**: `\n`, `\t`, and `\\` each count as **1** character.
- **Expecting `"Zebra" < "apple"` to be `False`**: uppercase ASCII letters have lower Unicode code points (65..90) than lowercase letters (97..122), so `"Zebra" < "apple"` is `True`.
:::

:::exam-lens PCEP objective 3.5.1 string fundamentals checklist
- Write valid single, double, triple-quoted, and raw string literals containing quotes, tabs, newlines, and literal backslashes.
- Evaluate positive/negative indexes, `[start:stop:step]` slices (including `[::-1]`), out-of-range slice trimming vs index `IndexError`, and `len()` with escapes.
- Explain string immutability (`TypeError`), case-sensitive `in`/`not in` substring checks, character iteration, and Unicode code-point ordering (`ord`, `chr`).
:::
