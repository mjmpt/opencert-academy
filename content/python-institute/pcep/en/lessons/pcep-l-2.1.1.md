---
id: pcep-l-2.1.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-2.1.1]
lang: en
title: "Making decisions with if and if-else"
summary: "Writing conditions, running a block only when a condition is true, choosing between two paths with else, tracing which branch runs and recognizing a skipped block."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python Tutorial)"
    checked: 2026-12-05
    expect: ["if Statements"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["if", "else"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-05
    expect: ["Comparisons", "Boolean Operations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Support Script Bug: Both "Warning" and "Backup Can Start" Print Together
A pre-backup disk check script is supposed to warn when free space drops below 50 GB, and otherwise print `"Backup can start"`. When `free_gb` is `42`, the script prints **both** messages because the second `print()` sits dedented outside the conditional block. Understanding `if` vs `if-else`, truthy conditions, boundary operators, and skipped blocks turns branching from guesswork into exact execution tracing.
:::

## How `if` and `if-else` control execution flow

An **`if`** statement evaluates a Boolean condition and executes its indented block **only** when the condition is truthy:

```python
if condition:
    statement_1
    statement_2
```

Adding **`else:`** (aligned with `if`, carrying **no condition of its own**) creates a strict two-way fork where **exactly one** block runs:

```python
free_gb = 42

if free_gb < 50:
    print("Warning: low disk space")
else:
    print("Backup can start")
```

With `free_gb = 42`, only `"Warning: low disk space"` prints; with `free_gb = 80`, only `"Backup can start"` prints. Statements written **after** the `if-else` structure at the outer indentation level run unconditionally on both paths.

### Conditions, truthiness, and boundary discipline

- **Truthiness shorthand**: Python treats `0`, `0.0`, `""`, empty collections (`[]`, `{}`, `()`), and `None` as falsy, and nearly everything else as truthy. Write idiomatic `if name:` instead of `if name != "":` and `if not done:` instead of `if done == False:`.
- **Single-line vs block form**: `if x > 0: print(x)` is legal syntax, yet PEP 8 prefers the multi-line indented block for readability.
- **Empty block placeholder**: an `if` or `else` header must own at least one statement; place `pass` inside a stubbed branch.
- **Boundary precision (`>` vs `>=`)**: testing `if age >= 18:` includes `18`, whereas `if age > 18:` sends `18` to the `else` branch. Always trace exact boundary values (`17`, `18`, `19`) by hand.

## Tracing branches and watching for skipped-block variables

Trace conditional code in four mechanical steps: evaluate the condition with current values -> execute the matching branch -> skip the non-matching branch completely -> resume at the first dedented line afterward.

```python
temperature = 31
alarm = False

if temperature > 30:
    alarm = True
    print("Too warm")
else:
    print("Normal")

print("alarm is", alarm)
```

Output:
```text
Too warm
alarm is True
```

Notice why `alarm = False` was initialized **before** the `if`: if a variable is assigned **only** inside a branch that gets skipped, referencing that variable afterward raises **`NameError`**. Always initialize shared variables before the `if` or assign them on every branch (`if` and `else`).

| Testing goal | Clean Python condition | Exam caution |
|---|---|---|
| Exact match | `x == 10` | Single `=` raises `SyntaxError` |
| Non-match | `x != 10` | Clearer than `not x == 10` |
| Range check | `0 <= x < 10` | Chained comparison evaluates `x` once |
| Non-empty text | `if name:` | Empty `""` is falsy |
| False flag | `if not flag:` | Avoid `flag == False` |
| Combined guard | `if free_gb < 50 and not maint:` | Both conditions must hold |

### Fixing the backup check bug side by side

```python
# Buggy version: second print runs unconditionally
free_gb = 42
if free_gb < 50:
    print("Warning: low disk space")
print("Backup can start")   # prints EVEN when free_gb is 42

# Fixed version: mutually exclusive if-else
free_gb = 42
if free_gb < 50:
    print("Warning: low disk space")
else:
    print("Backup can start")
```

### Checking user input with exact thresholds

Combine `input()`, `int()`, and `if-else` carefully whenever a rule names a numeric boundary:

```python
age = int(input("Age: "))
if age >= 18:
    print("Adult account")
else:
    print("Needs a guardian")
```

Test three inputs right around the boundary: `17` enters `else` (`Needs a guardian`), `18` satisfies `18 >= 18` (`Adult account`), and `19` enters `if`. If the specification read "older than 18" instead of "18 or older," switching `>=` to `>` sends `18` to `else`. Always verify the exact boundary value when reading PCEP conditional questions, because off-by-one choices between `<` and `<=` or `>` and `>=` are among the most common exam distractors.

:::predict Predict before running: what happens when this snippet executes?
```python
free_gb = 80
if free_gb < 50:
    status = "LOW"
print(status)
```
Python raises **`NameError: name 'status' is not defined`**. Because `80 < 50` is `False`, the entire `if` block is skipped, so `status` is never bound before `print(status)` runs. Initialize `status = "OK"` before the `if` or assign `status` in an `else:` block.
:::

:::warning Common `if` and `if-else` pitfalls on PCEP-30-03
- **Attaching a condition to `else:`**: `else free_gb >= 50:` is a `SyntaxError`; `else:` never accepts a condition (use `elif` for extra conditions).
- **Omitting the colon (`:`)**: both `if condition:` and `else:` require a trailing colon.
- **Writing `=` instead of `==`**: `if x = 5:` fails at compile time with `SyntaxError`.
- **Misaligning a follow-up statement**: indenting a shared line accidentally moves it inside `else:`; dedenting a branch line runs it unconditionally.
- **Off-by-one boundary tests**: confusing `<` with `<=` fails at the exact threshold value.
:::

:::exam-lens PCEP objective 2.1.1 decision checklist
- Write valid `if` and `if-else` blocks with colons, consistent indentation, and `pass` for stubbed branches.
- Apply Python truthiness (`0`, `""`, `None`, empty collections are falsy) and exact boundary operators (`<`, `<=`, `>`, `>=`, `==`, `!=`).
- Trace branch execution accurately, identify skipped blocks, and spot `NameError` from variables assigned only inside a skipped branch.
:::
