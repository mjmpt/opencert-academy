---
id: pcep-l-1.2.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-1.2.1]
lang: en
title: "Python keywords, indentation, statements and comments"
summary: "Reserved words, expressions versus statements, how indentation builds blocks, what indentation errors look like, and how comments document or disable code."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/lexical_analysis.html
    title: "Lexical analysis (Python Language Reference)"
    checked: 2026-12-23
    expect: ["Indentation", "Identifiers and keywords", "Comments"]
  - url: https://docs.python.org/3/library/keyword.html
    title: "keyword module (Python Library Reference)"
    checked: 2026-12-23
    expect: ["keyword", "kwlist"]
  - url: https://peps.python.org/pep-0008/
    title: "PEP 8, Style Guide for Python Code"
    checked: 2026-12-23
    expect: ["Indentation", "Comments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Code Review Request: CI Failure on Line 14
A teammate opens a pull request with the note "works locally," yet CI fails immediately with `IndentationError` on line 14. Opening the diff reveals three structural bugs: a variable is named `class`, mixed tabs and spaces break block alignment inside `discount()`, and an old calculation was "commented out" by wrapping it inside a bare triple-quoted string. Every comment you leave on the PR traces directly back to Python's lexical and block-structure rules.
:::

## Reserved keywords vs built-in names

A **keyword** is reserved by Python's grammar and can **never** serve as a variable, function, or class identifier (`if`, `elif`, `else`, `for`, `while`, `in`, `def`, `return`, `class`, `import`, `try`, `except`, `pass`, `break`, `continue`, `and`, `or`, `not`, `lambda`, `True`, `False`, `None`). Assigning `class = "gold"` stops compilation with `SyntaxError` before line 1 executes.

Inspect your interpreter's exact reserved word list programmatically via the `keyword` module:

```python
import keyword
print(keyword.iskeyword("while"))   # True
print(keyword.iskeyword("total"))   # False
print(len(keyword.kwlist))
```

Two exam-tested distinctions:

- **Case sensitivity**: keywords are case sensitive. `True`, `False`, and `None` are capitalized keywords; `true` or `LAMBDA` is an ordinary identifier (`true` triggers `NameError` if unassigned, whereas `LAMBDA = 0.5` is syntactically legal, though poor style).
- **Keywords vs built-ins**: `print`, `len`, `int`, and `list` are **built-in names**, not keywords. Python technically permits `print = 3`, which silently shadows the built-in function and crashes the next `print(...)` call with `TypeError: 'int' object is not callable`. Never shadow built-ins.

## Expressions vs statements

- An **expression** evaluates to a **value** (`7`, `x + 1`, `len(names)`, `"a" * 3`, `price > 100`) and can appear anywhere Python expects a value (inside `print(...)`, on the right side of `=`, or as an `if` condition).
- A **statement** performs an **action** (`total = 0`, `import keyword`, `return price`, `if ...:`, `for ...:`). Statements contain expressions; plain expressions cannot contain statements.

Quick mental test: if you can place a piece of code directly inside `print(...)`, it is an expression.

## Indentation defines block structure (and errors)

Unlike brace-delimited languages (`{ ... }`), Python defines every compound block strictly through **leading whitespace** after a colon (`:`):

```python
temperature = 31
if temperature > 30:
    print("High")
    print("Check the cooling")
print("Done")
```

PEP 8 and language-reference rules every PCEP candidate must know:

- **Four spaces per indentation level** is the universal PEP 8 standard.
- **Consistency within a block**: every statement belonging to the same block must align to the exact same column; dedenting returns control to an enclosing level that previously existed.
- **No mixing tabs and spaces**: ambiguous tab/space mixes trigger **`TabError`** (a subclass of `IndentationError`, itself a subclass of `SyntaxError`), detected at compile time before line 1 runs.
- **No empty blocks**: an `if` or `def` body containing only comments triggers `IndentationError`. Insert **`pass`** (the null no-op statement) as a valid placeholder.

### Compile-time indentation errors vs silent logic bugs

| Failure | Python behavior | Example cause |
|---|---|---|
| Unexpected indent / unindent mismatch | `IndentationError` at compile time | Line indented after a non-colon line, or dedent aligns with no prior block |
| Mixed tabs and spaces | `TabError` at compile time | Editor inserted a `\t` on one line and 4 spaces on the next |
| Valid indent at the **wrong** level | **No error raised** (silent logic bug) | `return` dedented out of an `if` block runs unconditionally |

## Comments and temporarily disabling code

A **comment** starts with `#` (outside string literals) and extends to the end of the line. Write comments to explain **why** a business constraint exists (for example `# retry counter; upstream API caps at 3 attempts`), not to restate obvious syntax (`# add 1 to x`). PEP 8 recommends at least two spaces before an inline `#` comment and one space after `#`.

Python has **no dedicated multi-line comment syntax**. To disable multiple lines temporarily during debugging, prefix each line with `#` (most editors toggle `#` across a selection with one shortcut). Wrapping code in an unassigned triple-quoted string (`""" ... """`) creates a string object literal rather than a true comment, breaks immediately if the disabled code already contains triple quotes, and can accidentally become a function's docstring when placed at the top of a `def` body.

## Fixing the pull request step by step

Original broken PR:

```python
class = "gold"                    # SyntaxError: 'class' is a reserved keyword
LAMBDA = 0.5                      # Legal (case sensitive), but misleading

def discount(price):
    if price > 100:
        rate = 0.1
      return price * (1 - rate)   # IndentationError: unindent does not match outer level
    return price
```

Clean, PEP 8 compliant revision:

```python
tier = "gold"
rate = 0.5

def discount(price):
    if price > 100:
        return price * 0.9
    return price

print(discount(200))   # 180.0
# print(discount(50))  # temporarily disabled while testing VIP orders
```

Notice how the indentation level of each `return` encodes the entire branching logic: `return price * 0.9` executes only when `price > 100`, while `return price` executes at function scope whenever the `if` condition is false.

| Construct | Core rule | Typical review bug |
|---|---|---|
| Keyword | Reserved, case sensitive | Naming a variable `class`, `from`, `in`, or `lambda` |
| Built-in name | Predefined, shadowable (do not shadow) | Writing `list = [1, 2]` or `print = 5` |
| Expression vs statement | Produces a value vs performs action | Writing an assignment inside a plain `if` condition |
| Indented block | Consistent indentation, typically four spaces per level, with a statement such as `pass` | Mixing tabs and spaces or dedenting a line too far |
| Comment | `#` to end of line | Wrapping disabled code in bare `"""..."""` |

:::predict Predict before running: what happens when Python executes the following snippet?
```python
flag = true
if flag:
    # TODO: alert team
print("done")
```
It stops at **compile time** with **`IndentationError`** (expected an indented block after `if flag:`), **not** `NameError` for `true`. Because comments do not count as statements, the `if` body is empty (needs `pass`), and syntax/indentation checks always finish across the entire file before line 1 runs `flag = true`.
:::

## Inspect a comment inside a failing branch

The [Python lexical reference](https://docs.python.org/3/reference/lexical_analysis.html#comments) distinguishes comments from hash characters inside a string literal. The [PEP 8 indentation examples](https://peps.python.org/pep-0008/#indentation) show how to lay out blocks and continued expressions. The following code review combines those examples with an adapted ticket label.

```python
def route(ticket):
    if ticket == "#hold":
        return "wait"  # No owner has approved the ticket.
    return "review"

print(route("#hold"))
print(route("ready"))
```

The first hash is part of the text compared with the ticket. The second hash starts a comment, which has no effect on either return. Count the indentation from the left margin. The function body starts at four spaces, and the conditional return starts at eight. The final return lines up with the conditional header, so it remains in the function while staying outside the conditional block. The two calls print `wait` and `review`.

During review, try moving the final return four spaces deeper. The modified file still compiles, yet the false branch has no return statement and therefore gives the caller `None`. A compile check catches a broken block boundary only when the changed layout violates the grammar. Testing both inputs catches a valid but incorrect boundary. This is also why a comment should describe the policy behind the branch rather than repeat a line of Python. The policy may explain why approval is required even if a future version stores the same state under a different label.

:::warning Common PCEP structure and indentation pitfalls
- **Assuming `true`, `false`, or `none` are keywords**: only capitalized `True`, `False`, and `None` are Python keywords.
- **Putting only a `#` comment inside an `if` or `def` block**: comments do not count as statements; add `pass`.
- **Confusing `IndentationError` with a runtime error**: both `IndentationError` and `TabError` occur during compilation before line 1 executes.
- **Treating an unassigned `"""..."""` string as a block comment**: it is a string literal, not a comment, and behaves as a docstring at the start of modules/functions.
:::

:::exam-lens PCEP objective 1.2.1 structural checklist
- Identify Python keywords (`keyword.iskeyword`, `keyword.kwlist`), remember case sensitivity, and distinguish keywords from built-in names.
- Classify expressions vs statements in short code snippets.
- Trace block membership strictly from indentation, spot `IndentationError` / `TabError`, use `pass` for empty blocks, and use `#` comments properly.
:::
