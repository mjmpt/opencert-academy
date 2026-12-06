---
id: pcep-l-2.1.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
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

## Scenario

A support team keeps a small script that checks the free space on a file server before the nightly backup. The ticket says: "If free space is below 50 GB, print a warning. Otherwise print that the backup can start." The first version prints the warning and the "backup can start" message at the same time, because the second message was written outside the conditional block. The fix is a single keyword, but you have to understand how Python decides which lines belong to the decision and which do not.

## What you need to know

### The if statement

An `if` statement runs a block of code only when a **condition** is true. The condition is any expression that Python can treat as true or false, most often a comparison or a combination of comparisons with `and`, `or` and `not`. The general shape:

```python
if condition:
    statement_1
    statement_2
```

Three parts matter. The keyword `if` starts the statement. The condition is followed by a **colon**. The lines that belong to the statement form a block and must be **indented** by the same amount, normally four spaces. The block ends at the first line that returns to the earlier level. If the condition is false, Python skips the whole block and continues with the next line after it.

### Conditions

The condition does not need to be a comparison. Python applies its truthiness rules: `0`, `0.0`, `""` (empty string), empty collections and `None` are false. Almost everything else is true. Comparing a value to `True` explicitly (`if done == True:`) is legal and unnecessary. Write `if done:`. The opposite is `if not done:`. Remember `==` for comparison, because a single `=` in a condition is a `SyntaxError`.

### The if-else statement

Adding `else` gives the statement a second path that runs when the condition is false:

```python
if condition:
    # runs when the condition is true
else:
    # runs when the condition is false
```

Exactly one of the two blocks runs, never both and never neither. The `else` line has no condition of its own, ends with a colon, and is written at the same indentation level as its `if`. Anything that should happen in both cases belongs after the whole statement, at the outer level.

### Tracing which branch runs

Tracing means following the program by hand with a given set of values. For each `if` line:

1. Evaluate the condition with the current values.
2. If it is true, run its block and skip the `else` block.
3. If it is false, skip its block and run the `else` block if there is one.
4. Continue with the first line after the whole statement.

A block is **skipped** when its condition is false, and in that case none of its lines run, not even a line that looks harmless. This also means a variable that is only created inside a skipped block does not exist afterwards, and using it raises a `NameError`.

### Other things you should recognize

- A one-line form exists, `if x > 0: print(x)`, but the block form is preferred because it is easier to read and to extend.
- A condition can combine tests: `if disk_free < 50 and not maintenance:`.
- Comparison chains work too: `if 0 <= percent <= 100:`.
- An `if` with an empty block is not allowed. Use `pass` as a placeholder.

## How it works in practice

The backup script from the scenario, with the bug:

```python
free_gb = 42

if free_gb < 50:
    print("Warning: low disk space")
print("Backup can start")
```

With `free_gb` equal to 42 the output is:

```
Warning: low disk space
Backup can start
```

The second `print` is not indented, so it is not part of the `if`. It runs every time. The ticket wants two alternatives, so use `else`:

```python
free_gb = 42

if free_gb < 50:
    print("Warning: low disk space")
else:
    print("Backup can start")
```

Now the output is only `Warning: low disk space`. Change `free_gb` to `80` and the output becomes `Backup can start`. Whatever the value, exactly one message appears.

Here is a trace with a slightly longer example:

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

Trace: `31 > 30` is true, so the block under `if` runs. `alarm` becomes `True` and `Too warm` is printed. The `else` block is skipped. Python continues after the statement and prints `alarm is True`. The two lines of output are:

```
Too warm
alarm is True
```

A decision on user input uses the conversion from the earlier lesson:

```python
age = int(input("Age: "))
if age >= 18:
    print("Adult account")
else:
    print("Needs a guardian")
```

With the input `18` the condition `18 >= 18` is true and the output is `Adult account`. With `17` it is `Needs a guardian`. The equals sign in `>=` matters. If the rule said "older than 18" the comparison would be `>`, and the value 18 would go to the `else` branch. Boundary values like this are the typical source of off-by-one mistakes in conditions.

### Choosing the right test

| Task | Condition | Notes |
|---|---|---|
| Value is exactly 10 | `x == 10` | Two equals signs |
| Value is not 10 | `x != 10` | Or `not x == 10` |
| Value is in a range | `0 <= x < 10` | Chained comparison |
| Text is not empty | `if name:` | Empty string is false |
| Flag is false | `if not flag:` | Avoid `flag == False` |
| Two conditions at once | `a > 0 and b > 0` | Both must be true |

## Common pitfalls

- **Forgetting the colon.** `if x > 5` without a colon is a `SyntaxError`. The same holds for `else`.
- **Wrong indentation of the follow-up line.** A line that should run in both cases but is indented under `if` runs only when the condition is true. A line that should run only for one case but is not indented runs always.
- **Using `=` instead of `==`.** `if x = 5:` is a syntax error. Use `==`.
- **Writing `else` with a condition.** `else x > 5:` is invalid. `else` has no condition. The next lesson introduces `elif` for that.
- **Off-by-one in boundaries.** `>` and `>=` give different answers for the boundary value. Test the exact boundary.
- **Using a variable created only inside a skipped block.** If the `if` was skipped, the name was never created, and the later use fails with a `NameError`. Assign a default before the `if`.

## Exam focus

- Write and read `if` and `if-else` statements with correct colons and indentation.
- Build conditions from comparisons and Boolean operators, and use truthiness for empty values.
- Trace which branch runs for a given value, and say what is printed.
- Recognize when a block is skipped, and what that means for the rest of the program.
- Place a statement correctly so that it runs in one case, or in every case.

## Summary

- `if condition:` runs its indented block only when the condition is true.
- `else:` provides the other path, and exactly one of the two blocks runs.
- Indentation decides which statements belong to the decision.
- Conditions are Boolean expressions, and empty values and zero count as false.
- Trace by evaluating the condition, running one block and then continuing after the statement.
- A skipped block creates no variables, so assign defaults before the `if` when you need them later.
