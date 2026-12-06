---
id: pcep-l-1.2.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-1.2.1]
lang: en
title: "Python keywords, indentation, statements and comments"
summary: "Reserved words, expressions versus statements, how indentation builds blocks, what indentation errors look like, and how comments document or disable code."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/lexical_analysis.html
    title: "Lexical analysis (Python Language Reference)"
    checked: 2026-12-05
    expect: ["Indentation", "Identifiers and keywords", "Comments"]
  - url: https://docs.python.org/3/library/keyword.html
    title: "keyword module (Python Library Reference)"
    checked: 2026-12-05
    expect: ["keyword", "kwlist"]
  - url: https://peps.python.org/pep-0008/
    title: "PEP 8, Style Guide for Python Code"
    checked: 2026-12-05
    expect: ["Indentation", "Comments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A teammate sends you a pull request with the note "this works on my machine". The reviewer's CI job fails with an indentation error on line 14. In the same file a variable is called `class` and another one `lambda`, and a block of old code has been "disabled" by wrapping it in a long string. You are asked to review the file. Everything you will say in the review comes from five basic rules of Python structure: keywords are reserved, code is made of expressions and statements, indentation defines blocks, indentation must be consistent, and comments exist for people and for temporarily switching code off.

## What you need to know

### Keywords

A **keyword** is a word that Python reserves for its own grammar. It has a fixed meaning, and you cannot use it as the name of a variable, function or any other identifier. Examples are `if`, `else`, `elif`, `while`, `for`, `in`, `def`, `return`, `class`, `import`, `try`, `except`, `pass`, `break`, `continue`, `and`, `or`, `not`, `True`, `False` and `None`. The language reference lists them in the section on identifiers and keywords, and the `keyword` module can show the list for your exact version:

```python
import keyword
print(keyword.iskeyword("while"))
print(keyword.iskeyword("total"))
```

The first call returns `True` and the second returns `False`. `keyword.kwlist` holds the whole list. Keywords are **case sensitive**: `True` is a keyword and `true` is just an ordinary, undefined name. If you try to assign to a keyword, as in `class = 5`, Python stops with a `SyntaxError` before running anything, because the grammar has no meaning for that sentence.

Do not confuse keywords with built-in function names such as `print`, `len` or `input`. Those are ordinary names that Python provides for you. Technically you can overwrite them (`print = 3` is legal), but you should not, because you lose the function for the rest of the program.

### Expressions and statements

An **expression** is anything that produces a value: `7`, `x + 1`, `len(names)`, `"a" * 3`, `price > 100`. An expression can appear wherever a value is needed, for example inside a call, on the right side of an assignment, or as an `if` condition.

A **statement** is an instruction that does something. An assignment (`total = 0`), an `import`, a `return`, a `for` loop and an `if` block are all statements. A statement may contain expressions, but an expression by itself is not allowed to contain a statement. A simple statement normally fills one line. A compound statement such as `if` or `for` ends its first line with a colon and owns an indented block.

```python
total = 10 + 5     # statement; "10 + 5" is the expression
print(total * 2)   # statement made of a call expression
```

A practical test: if you can put it inside `print( ... )`, it is an expression. If you cannot, it is a statement.

### Indentation builds blocks

Many languages mark blocks with braces. Python marks them with **indentation**: the spaces at the beginning of a line. After a line that ends in a colon, the following more-indented lines form the block, and the block ends at the first line that returns to the previous indentation level.

```python
temperature = 31
if temperature > 30:
    print("High")
    print("Check the cooling")
print("Done")
```

The two `print` calls that say "High" and "Check the cooling" belong to the `if`. The last line is outside the block and always runs. The syntax rules around this come with a few details:

- The usual convention, from PEP 8, is **four spaces** per level.
- All lines of one block must use the **same** indentation.
- Mixing tabs and spaces in the same file is a trap. The language reference explains how tabs are converted and says that inconsistent use is rejected, because two people can see different widths for the same tab. Configure your editor to insert spaces when you press Tab.
- A block cannot be empty. If you need a placeholder, write `pass`, which does nothing.

### Errors caused by indentation

Python reports two typical problems. If a line is indented without a reason, such as after a line that does not open a block, you get an `IndentationError` with the message "unexpected indent". If a statement that needs a block has nothing indented under it, or a later line returns to a level that matches no earlier line, you get an `IndentationError` too. Mixing tabs and spaces so that the meaning would be ambiguous raises a `TabError`. All of them are found before the program runs, because they are part of the grammar.

A related and more dangerous problem raises no error at all: a line that is indented one level too few or too many may still be valid, and it silently belongs to a different block. The structure of the program is the indentation, so a wrong level is a wrong program.

### Comments

A **comment** starts with `#` and runs to the end of the line. Python ignores it. Use comments to explain **why** something is done, not to repeat what the code already says. A comment can sit on its own line or after code on the same line. PEP 8 recommends at least two spaces before an inline comment and a single space after the `#`.

Comments are also the normal way to **temporarily disable** lines while debugging. Put `#` in front of each line, run the program, and take the `#` away again. Editors have a shortcut that comments out a selected block. Python has no special multi-line comment syntax. A triple-quoted string that is not assigned to anything is only a string value that nothing uses. It happens to be ignored at run time, but it is not a comment, and a block containing triple quotes inside it would break the trick.

## How it works in practice

Here is the file under review, with the problems numbered in comments:

```python
class = "gold"          # 1 invalid: class is a keyword
LAMBDA = 0.5            # fine: names are case sensitive, this is not a keyword

def discount(price):
    if price > 100:
        rate = 0.1
      return price * (1 - rate)   # 2 inconsistent indentation
    return price
```

Fix problem 1 by renaming the variable to something meaningful such as `tier`, and then problem 2 by aligning the `return` with the `if` block it belongs to. The right shape is:

```python
tier = "gold"
rate = 0.5

def discount(price):
    if price > 100:
        return price * 0.9
    return price

print(discount(200))
print(discount(50))
```

The output is `180.0` and then `50`. Notice that the first `return` is inside the `if` block, so it happens only for prices above 100, and the final `return price` is at function level, so it runs when the `if` was skipped. The two `return` statements sit at different indentation levels, and that difference is the whole logic of the function.

To disable a line while testing, comment it out:

```python
print(discount(200))
# print(discount(50))   # disabled while debugging
```

Only the first line runs now, and the output is `180.0`.

### Quick reference

| Concept | Rule | Typical mistake |
|---|---|---|
| Keyword | Reserved, cannot be an identifier, case sensitive | Naming a variable `class` or `for` |
| Expression | Produces a value, can sit inside another expression | Calling an assignment an expression |
| Statement | Performs an action, occupies its own line | Writing a statement where a value is needed |
| Block | Lines after a colon, indented equally | Mixed or uneven indentation |
| Comment | `#` to the end of the line | Using a bare string as a "comment" |

## Common pitfalls

- **Using a keyword as a variable name.** `class`, `def`, `from`, `in`, `is` and `lambda` are common victims. Pick a descriptive name such as `category` or `source` instead.
- **Capitalizing keywords.** `True`, `False` and `None` need their capital letter. `true` is only an undefined name, and the error appears later as a `NameError`.
- **Mixing tabs and spaces.** The file looks fine in your editor and fails on the server. Use four spaces everywhere.
- **Empty blocks.** An `if` with only a comment inside is invalid. Add `pass` to say "nothing here yet".
- **Changing the indentation level by accident.** If two lines look aligned but one is inside a block and one is not, the program does something different from what you read.
- **Commenting what instead of why.** `x = x + 1  # add one to x` adds nothing. A comment such as `# retry counter, the API allows three attempts` does.

## Exam focus

- Recognize which words are keywords and know why they cannot become identifiers.
- Tell an expression (produces a value) from a statement (performs an action) in a short code sample.
- Read a snippet and decide which lines belong to which block purely from the indentation.
- Spot an indentation error, such as an unexpected indent or a missing block.
- Use `#` to document or to temporarily disable code, and know that Python has no block comment syntax.

## Summary

- Keywords such as `if`, `while`, `def` and `class` are reserved. They cannot be identifiers, and they are case sensitive.
- Expressions produce values. Statements perform actions and may contain expressions.
- Python uses indentation to define blocks, with four spaces per level as the convention.
- Inconsistent or unexpected indentation produces an `IndentationError` or `TabError` before the program runs.
- A block cannot be empty. Use `pass` as a placeholder.
- A comment starts with `#`. It documents the code or temporarily switches lines off.
