---
id: pcap-l-5.3.3
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-5.3.3]
lang: en
title: "Defining and using closures"
summary: "Inner functions that keep access to names from an enclosing scope, the nonlocal statement, function factories, and the late-binding trap in loops."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-23
    expect: ["closure variable", "May be explicitly defined with the nonlocal keyword to allow write access"]
  - url: https://docs.python.org/3/reference/simple_stmts.html
    title: "Simple statements (Python language reference)"
    checked: 2026-12-23
    expect: ["The nonlocal statement", "If a name is not bound in any nonlocal scope"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Define and use closures"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Two generated checkers need different stored limits

A payment team calculates the total for an invoice with a value added tax rate. There are two rates in use: a standard rate and a reduced rate for books. The team wants one helper that is built once for each rate and then called for each line item. A developer writes a function that takes the amount and the rate every time, and passes the rate on every call. A reviewer suggests a function factory: a function that builds and returns a new function with the rate already fixed. This is a closure. The same review also finds a loop that builds several small functions and gives the wrong result for all of them. This lesson explains how closures work, how `nonlocal` changes a captured name, and how to avoid the loop trap.

## Enclosing bindings and closure lifetime

### Nested functions and enclosing scopes

A function can be defined inside another function. The inner function can read names that belong to the enclosing function. The glossary defines a closure variable as a free variable referenced from a nested scope that is defined in an outer scope rather than being resolved from the global or builtin namespaces. A free variable is a name that the inner function uses but does not assign.

When the outer function returns the inner function, the inner function keeps a link to the names it uses. The outer function's call has finished, but the captured names still exist. This is what makes the returned function a closure. The closure reads the enclosing name each time it runs, so it sees the latest value of that name.

### Reading versus rebinding

A closure can read a captured name without any special statement. If the inner function assigns to that name, Python treats it as a new local variable, unless you declare it. The reference explains that the `nonlocal` statement causes the listed identifiers to refer to previously bound variables in the nearest enclosing scope. The glossary states the same idea: a closure variable may be explicitly defined with the `nonlocal` keyword to allow write access.

The reference also says that a name bound in more than one nonlocal scope uses the nearest binding. If the name is not bound in any enclosing function, a `SyntaxError` is raised. The `global` statement is a different tool. It refers to module-level names, not to enclosing functions.

### Function factories

A function factory is an outer function that returns a configured inner function. Each call to the factory creates a new closure with its own captured values. The captured values belong to that call, so two closures from the same factory do not share state unless they capture the same object.

Use a factory when the same behaviour needs different fixed values, such as a tax rate, a prefix or a retry limit. A class with one method does the same job. A closure is shorter when the state is small and the behaviour is one function.

### The late-binding trap

A closure reads the variable of the enclosing scope, not a copy of its value at the time the inner function was created. If the outer variable changes later, the closure sees the new value. This matters in loops. When several lambdas or inner functions are created inside a loop and all of them refer to the loop variable, they all see the value that the variable has when they are called. The usual fix is to bind the current value as a default argument, or to create the closure in a separate function that receives the value as a parameter.

## Check a captured threshold after the factory returns

The first example builds one function for each tax rate. The inner function uses `rate`, which belongs to the outer function.

```python
def make_tax_calculator(rate):
    def calculate(amount):
        return round(amount * (1 + rate), 2)
    return calculate

vat = make_tax_calculator(0.2)
reduced = make_tax_calculator(0.05)

print(vat(100))         # 120.0
print(reduced(100))     # 105.0
print(vat(50))          # 60.0
```

Trace the factory call `make_tax_calculator(0.2)`:

1. The outer function receives `rate` equal to 0.2 in its local namespace.
2. The inner function `calculate` is defined. It refers to `rate`, so `rate` becomes a free variable of `calculate`.
3. The outer function returns `calculate`, and the call ends. The returned function is stored in `vat`.
4. `vat(100)` computes `round(100 * (1 + 0.2), 2)`, which gives 120.0.

The second call to the factory, with 0.05, creates a separate closure with its own `rate`. Calling `reduced` does not change `vat`.

The second example uses `nonlocal` to keep a counter. Each counter has its own captured `count`.

```python
def make_counter():
    count = 0
    def increment():
        nonlocal count
        count += 1
        return count
    return increment

c1 = make_counter()
c2 = make_counter()

print(c1(), c1(), c2())   # 1 2 1
```

Without `nonlocal`, the line `count += 1` would make `count` a local variable of `increment`. Reading it would fail with an `UnboundLocalError`, because the name has no value in the local scope yet. With `nonlocal`, the line rebinds the `count` of `make_counter`. The arguments of `print` are evaluated from left to right, so the output is 1, 2 and then 1 for the second counter.

The third example shows the late-binding trap. The first version creates lambdas in a loop.

```python
def make_greeters_wrong():
    greeters = []
    for name in ["ana", "ben"]:
        greeters.append(lambda: f"hello {name}")
    return greeters

def make_greeters_right():
    greeters = []
    for name in ["ana", "ben"]:
        greeters.append(lambda name=name: f"hello {name}")
    return greeters

print([g() for g in make_greeters_wrong()])   # ['hello ben', 'hello ben']
print([g() for g in make_greeters_right()])   # ['hello ana', 'hello ben']
```

In the wrong version, the lambdas share one `name` variable. The loop ends with `name` equal to `"ben"`, and the lambdas read that value when they are called. In the right version, `name=name` is a default argument. Python evaluates the default when the lambda is created, so each lambda keeps its own value.

## Comparison: closure, class and default argument

| Approach | Holds state in | Best for | Weakness |
|---|---|---|---|
| Closure | captured variables of the enclosing function | one behaviour with a few fixed values | state is hard to inspect from outside |
| Class with one method | instance attributes | several methods or a larger state | more code for a small job |
| Default argument | the function's defaults | a value fixed at creation time | visible to callers, can be overwritten |

## Create independent predicates with a factory

The [Python tutorial's lambda example](https://docs.python.org/3/tutorial/controlflow.html#lambda-expressions) returns a callable that references a parameter from its enclosing function. The [execution model](https://docs.python.org/3/reference/executionmodel.html#resolution-of-names) explains how free names resolve. Adapt the factory to a report with independently configured thresholds.

```python
def at_least(limit):
    def accepts(value):
        return value >= limit
    return accepts

review, urgent = at_least(10), at_least(20)
assert review(12)
assert not urgent(12)
assert urgent(20)
print(review(12), urgent(12))
```

Each factory call supplies a separate enclosing binding for limit. The functions continue reading those bindings after the calls that created them return. Both predicates can test the same input and take different branches. A comprehension that instead closes over a single shared iteration variable can produce callables that all see the final binding. Exercise two rules with a value between their thresholds to catch that defect. Also compare the rule's equality boundary rather than assuming it is strict.

```oca-walkthrough
{
  "id": "pcap-l-5-3-3-flow",
  "platform": "Python standard language and library",
  "mode": "flow",
  "title": "Trace a captured bound",
  "caption": "Illustrative trace of the runnable CPython example.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "step0",
      "label": "Create the review predicate"
    },
    {
      "id": "step1",
      "label": "Create the urgent predicate"
    },
    {
      "id": "step2",
      "label": "Evaluate the same value"
    }
  ],
  "edges": [
    {
      "from": "step0",
      "to": "step1",
      "label": "next"
    },
    {
      "from": "step1",
      "to": "step2",
      "label": "next"
    }
  ],
  "steps": [
    {
      "label": "Create the review predicate",
      "note": "The first call creates a closure over the limit 10.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Create the urgent predicate",
      "note": "The second call creates its own closure over the limit 20.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Evaluate the same value",
      "note": "A value of 12 passes the review predicate and fails the urgent predicate.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Separate per-call closure state from loop bindings

1. **Assigning to a captured name without nonlocal.** The assignment creates a local variable. Declare `nonlocal` first when you need to rebind the outer name.
2. **Expecting the closure to keep the value at creation time.** A closure reads the enclosing variable when it is called. A later change to that variable is visible.
3. **Creating closures in a loop without binding the value.** All closures share the same loop variable. Bind the current value as a default argument, or use a factory.
4. **Using nonlocal for a global name.** `nonlocal` refers to an enclosing function scope. For module-level names, use `global`.
5. **Using nonlocal at module level.** There is no enclosing function, so the statement is a `SyntaxError`.

## Trace enclosing bindings and closure lifetime for the exam

- Trace the value returned by a function factory, and show that each factory call creates an independent closure.
- Predict the effect of a `nonlocal` statement on a counter or an accumulator.
- Recognise the late-binding trap in closures created in a loop, and identify the correct fix.
- Explain how a closure keeps access to names from an enclosing scope after that scope has returned.

## Review the enclosing bindings and closure lifetime contract

- A closure is an inner function that keeps access to names from an enclosing scope.
- A function factory returns a configured closure, and each call creates an independent one.
- Assigning to an enclosing name needs the `nonlocal` statement.
- Closures read enclosing variables when they are called, so late binding can surprise you in loops.
- Bind the current value as a default argument, or use a factory, to capture a loop value.
- Use `global` for module-level names, and `nonlocal` for names in an enclosing function.
