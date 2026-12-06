---
id: pcep-l-4.1.5
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-4.1.5]
lang: en
title: "Variable scope: local and global names"
summary: "Local and global scopes, how Python resolves a name, shadowing, the global keyword, the UnboundLocalError trap and why too many globals cause bugs."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/executionmodel.html
    title: "Execution model (Python Language Reference)"
    checked: 2026-12-05
    expect: ["scope", "Naming and binding"]
  - url: https://docs.python.org/3/tutorial/classes.html
    title: "Classes (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Python Scopes and Namespaces", "global"]
  - url: https://docs.python.org/3/reference/simple_stmts.html
    title: "Simple statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["global"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A script counts how many files it has processed. A function `process()` increments a variable called `count`, and at the end the main code prints `count`. The output is `0`, although the function ran ten times. A second function reads a global `limit` without any problem, but the moment someone adds `limit += 1` to it, the whole function fails with a strange message. Both mysteries come from the rules for **scope**: which part of the program can see which name.

## What you need to know

### Scope and namespaces

A **scope** is the region of a program in which a name is visible. A **namespace** is the mapping from names to values that belongs to a scope. For the exam, two scopes matter.

- The **global scope** holds names created at the top level of the file, outside any function. Every function in the file can **read** global names.
- A **local scope** is created each time a function runs. It holds the function's parameters and any names assigned inside the function. These names exist only during the call and are invisible outside it.

A name that is assigned in a function is **local** to that function, even if a global name with the same spelling exists. When the function ends, its local names disappear.

### How Python looks up a name

When the code uses a name, Python searches in this order and stops at the first match:

1. The **local** scope of the current function.
2. The scope of any **enclosing** function (when functions are nested).
3. The **global** scope of the file.
4. The **built-in** names such as `print`, `len` and `range`.

If the name is not found anywhere, the result is a `NameError`. This lookup explains why a function can read a global variable, and why a local variable is not visible from outside.

### Shadowing

If a function assigns to a name that also exists globally, the function creates a **new local variable** with that name. The global one is untouched. This is called **shadowing**.

```python
level = "global"

def show():
    level = "local"
    print(level)

show()
print(level)
```

This prints `local` and then `global`. Shadowing also happens with built-in names: assigning `len = 5` makes the function `len()` unreachable in that scope.

### The global keyword

To **assign** to a global variable from inside a function, declare the name with `global` at the top of the function:

```python
count = 0

def process():
    global count
    count += 1
```

Now `count` inside `process` refers to the global variable, and each call changes it. Without the `global` line, `count += 1` is an assignment, so Python treats `count` as local to the function, finds no value for it, and raises an **`UnboundLocalError`** (a kind of `NameError`) on the first run. Reading a global needs no declaration. Only assigning does.

Note that `global` is not needed to change the content of a mutable global object. `items.append(5)` on a global list works without it, because it does not assign to the name.

### Parameters are local

A function's parameters are local variables. Rebinding a parameter inside the function does not change the caller's variable: after `def f(x): x = 99`, calling `f(a)` leaves `a` as it was. The function receives a reference to the same object, so a mutating call such as `x.append(1)` on a list does affect the caller's list, but assignment to the name does not.

### Why many globals are risky

Functions that depend on and change globals are hard to understand and to test, because their behavior depends on what happened before the call. Two functions may change the same variable and break each other. The cleaner design is to **pass values in as arguments and return results**. Use globals sparingly, for constants (`MAX_RETRIES = 3`) and configuration that does not change.

## How it works in practice

The counter bug from the scenario:

```python
count = 0

def process():
    count = 1

for _ in range(3):
    process()
print(count)
```

The output is `0`. Inside `process`, `count = 1` creates a local variable that disappears at the end of the call. The global `count` was never touched. The fix is a `global count` line, or better, returning a value:

```python
def process(count):
    return count + 1

count = 0
for _ in range(3):
    count = process(count)
print(count)
```

The output is `3`, and no global declaration is needed.

The `UnboundLocalError`:

```python
limit = 10

def read_only():
    return limit + 1

def broken():
    limit += 1
    return limit

print(read_only())
print(broken())
```

The first print shows `11`. The call to `broken()` raises `UnboundLocalError`, because the assignment `limit += 1` makes `limit` a local name, and the local `limit` has no value yet when the addition starts. Adding `global limit` as the first line of `broken` makes it work, and it returns `11`.

Where each name lives:

```python
total = 100

def report(items):
    subtotal = len(items) * 2
    return total + subtotal

print(report([1, 2, 3]))
print(subtotal)
```

The first `print` shows `106`: `total` is found in the global scope, and `subtotal` is local. The last line raises a `NameError`, because `subtotal` exists only while `report` runs.

Parameters are local:

```python
def reset(value):
    value = 0

number = 5
reset(number)
print(number)
```

The output is `5`. Assigning `0` rebinds the local name `value` only.

A mutable argument behaves differently:

```python
def add_item(items):
    items.append("new")

queue = ["a"]
add_item(queue)
print(queue)
```

The output is `['a', 'new']`. The function changed the list object that both names refer to.

### Name resolution examples

| Situation | Result |
|---|---|
| Read a global inside a function | Works, the global scope is searched |
| Assign to a name inside a function | Creates a local variable |
| Assign to a global name after reading it in the same function | `UnboundLocalError` |
| Use a local name outside its function | `NameError` |
| `global x` then assign | Changes the global variable |
| Call `x.append()` on a global list | Works without `global` |

## Common pitfalls

- **Assigning to a global name in a function and expecting the global to change.** Python creates a local variable instead. Use `global`, or return the value.
- **Reading and then assigning the same global name in a function.** This raises `UnboundLocalError`.
- **Using a local variable outside the function.** It does not exist there and raises `NameError`.
- **Reusing a name like `list` or `sum` for your own variable.** You shadow the built-in and break later calls.
- **Declaring `global` for no reason.** It makes functions depend on hidden state. Pass arguments and return values.
- **Assuming that rebinding a parameter changes the caller's variable.** It does not. Only mutation of a shared object is visible.

## Exam focus

- Distinguish local and global scope, and say where a given name is visible.
- Explain how Python resolves a name inside a function: local first, then enclosing, then global, then built-in.
- Recognize shadowing and predict which variable is printed.
- Use `global` to change a global variable from a function, and know when it is not needed.
- Explain why excessive use of global variables is risky.

## Summary

- Names assigned in a function are local, and local names disappear when the function ends.
- Functions can read global names, but assigning creates a local name unless `global` is declared.
- Python looks up names in the order local, enclosing, global, built-in.
- A local name with the same spelling as a global one shadows it.
- Assigning to a global name after using it in the same function causes `UnboundLocalError`.
- Passing arguments and returning results is safer than sharing global state.
