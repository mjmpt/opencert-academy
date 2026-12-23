---
id: pcap-l-5.3.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-5.3.1]
lang: en
title: "Defining and using lambda functions"
summary: "Single-expression lambda functions, passing them as sort keys and arguments, storing them as objects, and when a named function is clearer."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python tutorial)"
    checked: 2026-12-23
    expect: ["Lambda Expressions", "syntactically restricted to a single expression"]
  - url: https://docs.python.org/3/reference/expressions.html
    title: "Expressions (Python language reference)"
    checked: 2026-12-23
    expect: ["Lambda expressions (sometimes called lambda forms) are used to create anonymous", "cannot contain statements"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Define and use lambda functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## An inline sorting rule needs a precise key

An online shop exports a price list as pairs of product name and price. The catalogue team needs the list sorted by price, from the most expensive to the cheapest, for a report due at the end of the change window. A developer adds a small helper function `def get_price(item): return item[1]` above the sort call. The helper is used only once. A reviewer suggests a lambda function, which is a short unnamed function written in place. The reviewer adds a second rule: if the logic grows beyond one expression, use a named `def` function instead. This lesson covers both sides of that rule.

## Lambda expressions and function values

### What a lambda is

The Python tutorial describes lambda expressions as small anonymous functions. You create one with the `lambda` keyword. The tutorial gives the example `lambda a, b: a+b`, which returns the sum of its two arguments. The part before the colon lists the parameters, and the part after the colon is one expression. The value of that expression is returned when the function is called.

The tutorial says that lambda functions are syntactically restricted to a single expression. Semantically, they are syntactic sugar for a normal function definition. The reference manual adds that the expression `lambda parameters: expression` yields a function object, and that functions created with lambda expressions cannot contain statements or annotations.

This means that a lambda cannot hold an assignment, a `for` loop, a `return` statement or a `try` block. It can call a function, use a conditional expression, or build a container. A `print` call is an expression, so `lambda: print("hi")` is valid, although a named function is usually clearer for side effects.

### Lambdas are function objects

A lambda is a function object like any other. You can store it in a variable, pass it as an argument, return it from another function, and call it later. The tutorial shows a function that returns a lambda that captures a value from the enclosing scope. The tutorial also shows a lambda passed as the `key` argument of `list.sort()`.

The reference manual's rule about parameters applies to lambdas too. A lambda can have default values, keyword-only parameters and a star parameter, for example `lambda x, y=2: x * y`. The rules are the same as for a `def` function, but the body must be one expression.

### Lambda or named function

Use a lambda when the function is short, used in one place, and clear at a glance. Sort keys and small transformations are the usual cases. Use a named `def` function when the body needs a statement, when the function is used in many places, when it needs a docstring, or when the name explains the intent. A named function also shows up clearly in tracebacks, while a lambda appears as `<lambda>`.

Assigning a lambda to a variable is allowed. Many style guides discourage it, because a `def` statement with the same name is easier to read and document. The exam asks you to recognise both forms, so you should be able to trace either one.

## Sort by a calculated key with equal-key fixtures

The first example sorts a list of pairs by the price in the second position. The lambda takes one item and returns its price.

```python
prices = [("pen", 1.5), ("book", 12.0), ("bag", 25.0)]

by_price = sorted(prices, key=lambda item: item[1], reverse=True)
print(by_price)
# [('bag', 25.0), ('book', 12.0), ('pen', 1.5)]

print(prices)
# [('pen', 1.5), ('book', 12.0), ('bag', 25.0)]
```

Trace the call. `sorted` calls the lambda once for each item and compares the returned prices. Because `reverse=True` is set, the largest price comes first. The original list is not changed, because `sorted` returns a new list. The second `print` shows the unchanged list.

The second example stores lambdas in a variable and calls them. It also shows a lambda that returns a function, which is the factory pattern.

```python
def make_multiplier(factor):
    return lambda value: value * factor

double = make_multiplier(2)
triple = make_multiplier(3)

print(double(5), triple(5))   # 10 15

tax = lambda amount: round(amount * 1.2, 2)
print(tax(10))                # 12.0
```

Step by step:

1. `make_multiplier(2)` runs its body, which creates a lambda that remembers `factor` equal to 2. That lambda is returned and stored in `double`.
2. `make_multiplier(3)` creates a second lambda that remembers `factor` equal to 3. It is stored in `triple`.
3. `double(5)` computes `5 * 2`, which is 10. `triple(5)` computes `5 * 3`, which is 15.
4. `tax` is a lambda with one parameter. `tax(10)` computes `round(10 * 1.2, 2)`, which is 12.0.

The third example shows the limit of the single expression. The lambda form cannot hold the discount rule in a clear way, so a named function is better.

```python
# Valid lambda: one expression.
discount = lambda price, member: price * 0.9 if member else price

# Not possible as a lambda: an assignment and a loop are statements.
# lambda price: total = price; for step in range(2): total += step

def final_price(price, member):
    if member:
        return round(price * 0.9, 2)
    return price

print(discount(100, True))     # 90.0
print(final_price(100, False)) # 100
```

The lambda in the first line works because its body is one conditional expression. The second block shows a statement form that cannot be written as a lambda, so it is commented out. The named function is longer, but each rule has its own line.

## Comparison: lambda versus def

| Feature | lambda | def |
|---|---|---|
| Name | anonymous, shows as `<lambda>` | has a name, shows in tracebacks |
| Body | one expression only | any number of statements |
| Docstring | none | supported |
| Typical use | short key or callback | reusable or documented logic |
| Assignment to a name | possible, not recommended | the normal way |

## Use a lambda to sort a queue by one field

The [Python tutorial's lambda example](https://docs.python.org/3/tutorial/controlflow.html#lambda-expressions) passes a lambda as a sort key for a list of pairs. Adapt the pair example to a queue with a text label and a priority number.

```python
tickets = [("scan", 3), ("load", 1), ("review", 3)]
ordered = sorted(tickets, key=lambda ticket: ticket[1])
assert ordered == [("load", 1), ("scan", 3), ("review", 3)]
assert tickets[0] == ("scan", 3)
print([label for label, priority in ordered])
```

The lambda returns the priority by indexing the input tuple. Every output still contains the original pair. It does not contain only the priority because the key function guides comparison rather than transforming the collection's members. The [sort stability note](https://docs.python.org/3/howto/sorting.html#sort-stability-and-complex-sorts) explains why the scan and review rows retain their relative order when the keys are equal. A tie-breaker belongs in the key when the report instead requires a separate order among equal priorities. Keep a test with repeated keys to distinguish a preserved tie order from that policy change.

## Keep the key distinct from the object being sorted

1. **Putting a statement in a lambda.** Assignments, loops and `return` are not expressions. Use `def` when you need them.
2. **Expecting a lambda to return something it does not compute.** The value of the lambda is the value of its one expression. If that expression is `print(...)`, the call prints the text and the lambda returns `None`.
3. **Forgetting the colon.** The syntax is `lambda parameters: expression`. Without the colon, the code is a syntax error.
4. **Using a lambda where the function is needed by name.** A lambda has no name, so code that reads `__name__` or uses a docstring needs a `def`.
5. **Sorting and expecting the list to change.** `sorted` returns a new list. `list.sort` changes the list in place and returns `None`.

## Trace lambda expressions and function values for the exam

- Predict the output of a lambda used as a `key` argument, including the effect of `reverse=True`.
- Recognise which code can be written as a lambda, and which needs statements and therefore a `def`.
- Trace a function that returns a lambda and explain the value that the lambda remembers.
- Choose between a lambda and a named function for a short or a complex task.

## Review the lambda expressions and function values contract

- A lambda is an anonymous function written as `lambda parameters: expression`.
- Its body is one expression, and the function returns that value.
- Lambdas can be passed as arguments, stored in variables and returned from functions.
- A lambda cannot contain assignments, loops, return statements or annotations.
- Use a named `def` function for complex logic, docstrings and reusable code.
- `sorted` returns a new list, while `list.sort` changes the list in place.
