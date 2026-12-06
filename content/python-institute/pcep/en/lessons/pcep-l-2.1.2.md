---
id: pcep-l-2.1.2
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-2.1.2, pcep-2.1.3]
lang: en
title: "Multiple paths with elif, compound and nested conditions"
summary: "if-elif-else chains evaluated in order, unreachable and redundant branches, several separate ifs, nesting one decision inside another, and combining conditions with Boolean operators."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python Tutorial)"
    checked: 2026-12-05
    expect: ["if Statements", "elif"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["if", "elif", "else"]
  - url: https://docs.python.org/3/reference/expressions.html
    title: "Expressions (Python Language Reference)"
    checked: 2026-12-05
    expect: ["Boolean operations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A helpdesk portal assigns a priority to each new ticket. Rules from the ticket template: an outage of the whole company is `P1`, an outage affecting one department is `P2`, a single user who cannot work is `P3`, and everything else is `P4`. A developer wrote four separate `if` statements, and tickets of the whole company get labeled `P1`, `P2` and `P4` one after another. A second developer rewrote the code as a chain with `elif`, but put the broadest test first, and now every ticket is `P2`. Both bugs come from not knowing how Python moves through multiple conditions.

## What you need to know

### The elif chain

When there are more than two paths, add `elif` (short for "else if") between `if` and `else`:

```python
if condition_1:
    ...
elif condition_2:
    ...
elif condition_3:
    ...
else:
    ...
```

Python evaluates the conditions **in order, from top to bottom**. At the first condition that is true, it runs that block and **skips all the remaining branches**, including later conditions that would also be true. The condition lines after the matching one are not even evaluated. If none is true, the `else` block runs, if there is one. The `else` branch is optional and must be last. An `if-elif` chain without `else` can run no block at all.

You can have as many `elif` branches as you need. Each has its own condition, its own colon and its own indented block, written at the same level as the `if`.

### Order matters

Because the first match wins, the order of the branches is part of the logic. Two typical mistakes follow from it.

- An **unreachable branch**: a later condition that can never be true because an earlier branch has already caught every case. With `if score >= 50:` first and `elif score >= 90:` second, the second branch never runs, because every value above 90 is also above 50.
- A **redundant branch**: a test that repeats information the earlier branches have already settled. After `if x < 0:` and `elif x > 0:`, the final `else` already means `x == 0`, so a third test `elif x == 0:` followed by `else` is unnecessary.

The rule of thumb: put the **most specific** condition first, or order ranges so that each condition is narrower than the previous ones.

### if-elif versus separate if statements

A chain with `elif` selects **at most one** branch. A series of independent `if` statements checks **every** condition, and several blocks can run:

```python
x = 15
if x > 10:
    print("A")
if x > 5:
    print("B")
```

This prints `A` and `B`. Written with `elif` instead of the second `if`, it prints only `A`. Use separate `if` statements when the checks are independent, and `elif` when the cases exclude each other.

### Compound conditions

A **compound condition** joins tests with `and`, `or` and `not`. `if age >= 18 and has_id:` requires both. `if day == "Sat" or day == "Sun":` requires either. Short-circuit evaluation applies, so the second test may not run. Parentheses can make the grouping obvious.

### Nested conditionals

An `if` statement can sit inside the block of another one. The inner decision is made only when the outer condition allowed the program to get there:

```python
if logged_in:
    if role == "admin":
        print("Admin panel")
    else:
        print("User page")
else:
    print("Please sign in")
```

Each level adds one level of indentation. The inner `else` belongs to the inner `if`, because it is at the same indentation as that `if`. Deep nesting is hard to read. Often a compound condition (`logged_in and role == "admin"`) or an `elif` chain says the same thing flatter, though the two are not always equivalent. In the example above, the inner `else` handles logged-in users who are not admins, and a flat version needs an extra branch to keep that meaning.

### Tracing multi-branch code

To trace, go down the chain with the real values, write down each condition's result and stop at the first `True`. For nested code, evaluate the outer condition first and enter the inner statement only if the outer block runs.

## How it works in practice

The ticket priority rules, written correctly:

```python
scope = "department"

if scope == "company":
    priority = "P1"
elif scope == "department":
    priority = "P2"
elif scope == "user":
    priority = "P3"
else:
    priority = "P4"

print(priority)
```

The value `"department"` fails the first test, passes the second, and the chain stops. The output is `P2`. If the value were `"printer"`, no test would match and the `else` would set `P4`.

Now the numeric version where order matters. A grading function with the tests in the wrong order:

```python
score = 95

if score >= 50:
    grade = "pass"
elif score >= 90:
    grade = "distinction"
else:
    grade = "fail"

print(grade)
```

The output is `pass`, even though 95 deserves a distinction, because `score >= 50` matched first and the second branch can never run. The fix is to test the narrow range first:

```python
if score >= 90:
    grade = "distinction"
elif score >= 50:
    grade = "pass"
else:
    grade = "fail"
```

Now `95` gives `distinction`, `70` gives `pass` and `20` gives `fail`.

Nested decisions with a combined condition:

```python
age = 20
member = True

if age >= 18:
    if member:
        price = 8
    else:
        price = 12
else:
    price = 5

print("Price:", price)
```

The outer test is true for 20, so the inner statement runs. `member` is `True`, so `price` is 8 and the output is `Price: 8`. A flat equivalent with `elif` is `if age < 18: price = 5`, then `elif member: price = 8`, then `else: price = 12`, which gives the same result for all inputs because the age is checked first.

### Choosing a structure

| Situation | Use | Why |
|---|---|---|
| Mutually exclusive cases | `if` / `elif` / `else` | Only one branch runs |
| Independent checks | Separate `if` statements | Each check may run |
| A second decision that depends on the first | Nested `if` | Inner test runs only after the outer one passes |
| Two tests that must both hold | `and` in one condition | Flatter than nesting |
| A catch-all | Final `else` | Handles everything left over |

## Common pitfalls

- **Using separate `if` statements for exclusive cases.** Several blocks run, and the last assignment wins. Use `elif`.
- **Putting the broadest condition first.** Later branches become unreachable. Order from narrow to broad.
- **Writing `elif` with no condition or `else` with a condition.** `elif` always needs a condition, and `else` never has one.
- **Repeating a test that an earlier branch settled.** It adds noise and invites mistakes when the rules change.
- **Misplacing an `else` in nested code.** The `else` pairs with the `if` at the same indentation, not with the nearest `if` above it in the text.
- **Leaving the variable unassigned on one path.** If a chain has no `else`, a variable set in each branch may not exist. Add `else` or assign a default first.

## Exam focus

- Trace an `if-elif-else` chain and state which single branch runs for given values.
- Explain that conditions are evaluated in order until a match is found, and that later branches are then skipped.
- Spot unreachable, redundant or badly ordered branches in a snippet.
- Rewrite nested conditions as compound conditions, and the reverse, where the meaning is the same.
- Tell when separate `if` statements produce a different result from an `elif` chain.

## Summary

- `elif` adds more conditions between `if` and `else`, and only the first true branch runs.
- Order matters: put specific tests before general ones.
- `else` is optional, comes last and has no condition.
- Separate `if` statements are all checked, so more than one block can run.
- Conditions can be combined with `and`, `or` and `not`, and decisions can be nested by indenting an `if` inside a block.
- Trace by going down the chain and stopping at the first true condition.
