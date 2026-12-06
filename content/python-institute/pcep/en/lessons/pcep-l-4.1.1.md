---
id: pcep-l-4.1.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-4.1.1, pcep-4.1.2]
lang: en
title: "Defining functions and returning values"
summary: "Why functions exist, def and call syntax, function names and bodies, the order of definitions and calls, return versus print, returning several values, and the implicit None."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Defining Functions"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["def", "Function definitions"]
  - url: https://docs.python.org/3/reference/simple_stmts.html
    title: "Simple statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["return"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A junior developer inherits a 300-line script that converts disk sizes in four different places. Each place has its own copy of the same three lines of arithmetic, and one copy has a typo that rounds the wrong way. A senior colleague asks her to move the conversion into a function, so there is exactly one copy to fix and test. In the same review, a function that is supposed to give back a value only prints it, and the caller receives `None`. Functions are the basic unit of reuse in Python, and the `return` statement is how they hand a result back.

## What you need to know

### Why use functions

A **function** is a named block of code that you can run whenever you need it. Functions give you three things.

- **Decomposition**: a large problem becomes several small, named steps, each easy to understand.
- **Reuse**: write the logic once and call it from many places, instead of copying it.
- **Maintainability**: a fix or a change happens in one place, and you can test the piece in isolation.

You have already used built-in functions, such as `print()`, `len()` and `input()`. A **user-defined function** is one that you write.

### Defining a function

A definition starts with the keyword `def`, then the function name, parentheses and a colon. The body is an indented block:

```python
def greet():
    print("Hello")
```

The name follows the same rules as a variable name: letters, digits and underscores, no digit first, not a keyword, and by convention lowercase with underscores (`convert_size`, not `ConvertSize`). A function name should be a verb or a short phrase that says what the function does. A function body cannot be empty. Use `pass` for a placeholder.

### Calling a function

To run the function, write its name followed by parentheses: `greet()`. Defining a function does **not** run it. Python only records that the name exists. The parentheses are what trigger the call. Writing `greet` without parentheses refers to the function object and does nothing visible.

### The order of definitions and calls

Python executes a file from top to bottom. The `def` statement must have been **executed before** the call that uses it, otherwise Python raises a `NameError`. The body of a function runs only when it is called. So a call that appears earlier in the file than the `def` fails, while a function that calls another function defined later in the file is fine, as long as both are defined before the first call runs.

```python
def second():
    print("second")

def first():
    second()
    print("first")

first()
```

This prints `second` and then `first`, because `first()` calls `second()` before its own `print`.

### Returning a value

The `return` statement ends the function call and **sends a value back** to the caller:

```python
def double(n):
    return n * 2
```

The caller can store the result (`x = double(5)`), use it in an expression (`double(5) + 1`), or pass it to another function (`print(double(5))`). Rules for `return`:

- `return` **terminates** the function at once. Statements after it in the same call are never executed.
- A function can have several `return` statements, for example one in each branch of an `if`. Only the first one reached runs.
- You can return **several values** by separating them with commas. Python packs them into a **tuple**, which the caller can unpack: `low, high = limits()`.
- A function without `return`, or with a bare `return`, gives back **`None`**. `None` is the value that stands for "no meaningful result". It is also what a function returns when execution reaches the end of the body without meeting a `return`.

### Return versus print

`print()` **displays** a value on the screen. `return` **gives** a value to the code that called the function. They are not the same, and mixing them up is a very common mistake.

| | `print(x)` | `return x` |
|---|---|---|
| Purpose | Show text to a person | Hand a value to the caller |
| Ends the function | No | Yes |
| The caller receives | `None` from the function | The value `x` |
| Can be reused in calculations | No | Yes |

A function that only prints cannot be used in an expression: `double(5) + 1` would fail if `double` printed instead of returning, because `None + 1` is a `TypeError`.

## How it works in practice

The size conversion from the scenario:

```python
def gb_to_mb(gb):
    return gb * 1024

print(gb_to_mb(2))
total = gb_to_mb(1) + gb_to_mb(3)
print(total)
```

The first call prints `2048`. The second line adds two results, 1024 and 3072, so the output is `4096`. The function is called three times, and the arithmetic exists once.

The same function written wrongly:

```python
def gb_to_mb_bad(gb):
    print(gb * 1024)

result = gb_to_mb_bad(2)
print(result)
```

The call prints `2048`, because of the `print` inside the function. Then `result` holds `None`, so the second `print` shows `None`. Using `result + 1` would raise a `TypeError`.

Several return values, and early return:

```python
def min_max(values):
    if len(values) == 0:
        return None, None
    return min(values), max(values)

low, high = min_max([7, 3, 9])
print(low, high)
print(min_max([]))
```

The first print shows `3 9`. The second shows `(None, None)`. When the list is empty, the first `return` runs and the function ends, so the second `return` is never reached.

The implicit `None`:

```python
def log(message):
    print("LOG:", message)

value = log("started")
print(value)
```

The output is `LOG: started` and then `None`.

Order of execution with a trace:

```python
print("start")

def show():
    print("inside")

print("before call")
show()
print("end")
```

The output is `start`, `before call`, `inside`, `end`. The definition prints nothing. The body runs only when `show()` is called.

### Return forms

| Code | The caller gets |
|---|---|
| `return 5` | `5` |
| `return a, b` | The tuple `(a, b)` |
| `return` | `None` |
| No `return` | `None` |
| `return x > 3` | `True` or `False` |

## Common pitfalls

- **Forgetting the parentheses on a call.** `greet` is the function object, and `greet()` runs it.
- **Calling a function before its `def` has run.** A `NameError` appears. Define first, or call it from code that runs later.
- **Printing instead of returning.** The caller receives `None`. Return the value and let the caller print it.
- **Writing code after `return`.** It never runs. Put cleanup logic before the `return`.
- **Expecting the function to change the caller's variable by itself.** A function returns a value, and the caller must assign it.
- **Unpacking the wrong number of values.** `a, b = f()` fails if `f` returns three values.

## Exam focus

- Explain how functions support decomposition, reuse and maintainability.
- Define a function with `def`, a valid name and a correctly indented body, and call it.
- Trace the order in which definitions, calls and the statements inside a function run.
- Use `return` to produce a value, store it, and use it in expressions.
- Say what a function returns when it has no `return` statement, and explain the difference between returning and printing.

## Summary

- A function is a named block defined with `def` and run by a call with parentheses.
- Defining a function does not run it, and the definition must run before the first call.
- `return` ends the call and sends a value back. Several values come back as a tuple.
- A function without `return` gives back `None`.
- `print()` shows a value, and `return` hands it to the caller.
- Functions let you write logic once, name it and test it separately.
