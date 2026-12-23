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
    checked: 2026-12-23
    expect: ["if Statements"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-23
    expect: ["if", "else"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-23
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

## Confirm which backup state reaches the console

The [Python tutorial's conditional example](https://docs.python.org/3/tutorial/controlflow.html#if-statements) reads a number and chooses a branch based on a comparison. The [language reference for the if statement](https://docs.python.org/3/reference/compound_stmts.html#the-if-statement) explains that the selected suite executes after its condition is true, or that the else suite executes if all conditions are false. Adapt that pattern to the support incident. The messages and the capacity threshold below are sample values for the ticket.

```python
for free_gb in (49, 50, 51):
    if free_gb >= 50:
        decision = "Backup can start"
    else:
        decision = "Warning"
    print(free_gb, decision)
```

Look at the indentation of the three statements after the loop header. The `if` and `else` belong to one decision. Each has a body further to the right. The print statement aligns with the `if`, so it runs once after the chosen body assigns a decision. For 49, execution skips the first body and assigns `Warning`. For 50 and 51, it takes the first body. The condition uses `>=`, so 50 is sufficient. With a strict greater-than test, exactly 50 would follow the other path.

| Free space, in GB | Result of `free_gb >= 50` | Printed decision |
|---|---|---|
| 49 | False | Warning |
| 50 | True | Backup can start |
| 51 | True | Backup can start |

A variation uses a simple `if` to print a warning and follows it with an unindented statement that prints authorization. Dedenting the second print takes it outside the decision. It then executes for any input that reaches it. An alternative is to initialize `decision` to a default at the start of each iteration and change it when the condition is true. That works if the default is appropriate and initialization happens on every record. Initializing once before the loop can allow a stale success from the previous record to leak into a later failure. The two explicit branches above make the assignments easy to audit.

Test with a sequence that places a failed reading after a successful reading. That order is useful because an unset decision may be obvious in the first iteration, while a carried-over decision can look plausible later. With a valid outcome chosen on every branch, one output line always corresponds to the current reading. The report can still contain a wrong threshold, so check the threshold against the ticket. Also confirm the input type. A measurement returned as text such as `"50"` cannot be ordered against integer 50 with `>=` in Python 3. Convert the field if it is valid numeric input at the boundary, then evaluate the backup rule.

If both branches carry out a backup action as well as print a line, keep the action in the same suite as its required capacity decision. A test can then verify the message and whether the action was reached. Checking the message alone would miss a backup call placed after the branch.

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
