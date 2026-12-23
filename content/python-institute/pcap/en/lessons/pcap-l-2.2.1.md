---
id: pcap-l-2.2.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-2.2.1]
lang: en
title: "Defining and integrating custom exception classes"
summary: "Writing your own exception classes that derive from Exception, adding attributes that describe the failure, and catching a family of errors through a shared base class."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/errors.html#user-defined-exceptions
    title: "User-defined Exceptions (Python Tutorial)"
    checked: 2026-12-23
    expect: ["User-defined Exceptions"]
  - url: https://docs.python.org/3/tutorial/errors.html
    title: "Errors and Exceptions (Python Tutorial)"
    checked: 2026-12-23
    expect: ["derived from the Exception class"]
  - url: https://docs.python.org/3/library/exceptions.html#base-classes
    title: "Base classes (Python Library Reference)"
    checked: 2026-12-23
    expect: ["used mostly as base classes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## The importer needs domain-specific error handling

A warehouse system reserves stock for customer orders. Today the reserve function raises a plain `ValueError` when stock is short, and the order service cannot tell this case apart from a bad order number, which also raises `ValueError`. The change ticket asks for a dedicated error that carries the product code, the requested quantity and the available quantity. The order service must catch every stock problem with one clause, and must still be able to handle a single case, such as an out-of-stock item, separately. Custom exception classes solve this. This lesson explains how to define them, what to put in them, and how a shared base class makes a family of errors easy to catch.

## Define custom exceptions with structured attributes

### Why define your own exception

The built-in exceptions describe general failures, such as a wrong type or a missing key. A business rule, such as "not enough stock to reserve", needs its own name. A custom exception gives the failure a name that the code can test. It also keeps the data about the failure in one object. Compare the two approaches. A plain `ValueError("W-9 short by 3")` must be parsed by the caller to learn the numbers. A custom exception stores the numbers as attributes that the caller reads directly.

### Deriving from Exception

A custom exception is a class that derives from `Exception`. The tutorial states that exceptions should typically be derived from the `Exception` class, either directly or indirectly. Deriving from `BaseException` is possible, but it makes an ordinary `except Exception` clause miss the new error, which is almost never what you want. The library reference describes the built-in base classes, which are meant to be used as parents for other exceptions.

The simplest custom exception has no body:

```text
class StockError(Exception):
    pass
```

Such a class behaves like any other exception. It can be raised, caught and displayed. Its message is whatever is passed to the constructor.

### Adding attributes

A subclass can accept extra arguments and store them as attributes. The base constructor is called with a message, so that `str(err)` and `err.args` still work. The pattern is:

```text
class OutOfStockError(StockError):
    def __init__(self, sku, requested, available):
        super().__init__(f"{sku}: requested {requested}, available {available}")
        self.sku = sku
        self.requested = requested
        self.available = available
```

The call to `super().__init__` sets the message and the `args` tuple. The three assignments store the data for code that needs it, without parsing the message.

### A family of errors through a base class

The base class `StockError` is the handle for the whole family. Every error that derives from it can be caught with `except StockError`. A clause for a child class, such as `OutOfStockError`, must come before the base clause if it should run first. This is the same ordering rule as for built-in exceptions.

### Comparison of exception designs

| Design | Catch one case | Catch the family | Data for the caller |
|---|---|---|---|
| `ValueError` with a text message | no | no | parse the text |
| Custom class with no attributes | yes | yes, with a base class | parse the text |
| Custom class with a base class and attributes | yes | yes | read attributes |

## Use a family of import errors

The first program defines the family and the specific error. The base class has no extra attributes, and the child class stores the stock numbers.

```python
# stock_errors.py
class StockError(Exception):
    """Base class for problems with stock."""

class OutOfStockError(StockError):
    def __init__(self, sku, requested, available):
        super().__init__(f"{sku}: requested {requested}, available {available}")
        self.sku = sku
        self.requested = requested
        self.available = available

def reserve(stock, sku, qty):
    available = stock.get(sku, 0)
    if qty > available:
        raise OutOfStockError(sku, qty, available)
    stock[sku] = available-qty
    return stock[sku]
```

Note that `reserve` does not need to know about the base class. It raises the specific error, and the caller decides how far to catch.

The second program is the order service. It handles the specific case first and then the rest of the family.

```python
# order_service.py
from stock_errors import StockError, OutOfStockError, reserve

stock = {"W-9": 2}

def place_order(sku, qty):
    try:
        left = reserve(stock, sku, qty)
        return f"reserved, {left} left"
    except OutOfStockError as err:
        return f"short by {err.requested-err.available} for {err.sku}"
    except StockError as err:
        return f"stock problem: {err}"

print(place_order("W-9", 1))    # reserved, 1 left
print(place_order("W-9", 5))    # short by 4 for W-9
```

Trace the two calls:

1. `place_order("W-9", 1)` reserves one unit. The stock drops from 2 to 1, and the function returns `reserved, 1 left`.
2. `place_order("W-9", 5)` finds 1 unit available, so `reserve` raises `OutOfStockError` with `requested=5` and `available=1`.
3. The first except clause matches. It reads the attributes and builds the shortage message. The result is `short by 4 for W-9`.

The `except StockError` clause would catch the same error, but only as a generic family member. It is placed second, so the specific clause runs first. If the two clauses were swapped, the specific clause would never run.

The third program uses the base class for a different error. Suppose a later function raises `StockError` directly, for a product that has been withdrawn from sale.

```python
# withdrawn.py
from stock_errors import StockError

def check_sale(sku, withdrawn):
    if sku in withdrawn:
        raise StockError(f"{sku} is withdrawn from sale")
    return True

try:
    check_sale("W-7", {"W-7"})
except StockError as err:
    print("caught:", err)      # caught: W-7 is withdrawn from sale
```

The order service does not need a new clause. The family clause catches the new error, because it derives from `StockError`.

## Keep an invalid row identifiable to the caller

The [Python exception tutorial](https://docs.python.org/3/tutorial/errors.html#user-defined-exceptions) directs application exceptions to derive from `Exception` and describes adding attributes to convey error details. The example applies that pattern to a row validation request. The row number and input text are course data.

```python
class ImportProblem(Exception):
    pass

class BadQuantity(ImportProblem):
    def __init__(self, number, value):
        super().__init__(f"invalid quantity on row {number}")
        self.number = number
        self.value = value

def parse_quantity(number, value):
    try:
        return int(value)
    except ValueError as exc:
        raise BadQuantity(number, value) from exc

try:
    parse_quantity(4, "bad")
except ImportProblem as error:
    assert isinstance(error, BadQuantity)
    assert error.number == 4 and error.value == "bad"
    assert isinstance(error.__cause__, ValueError)
    print(error)
```

The output is `invalid quantity on row 4`. Deriving from the shared base allows the caller to handle all import problems, then inspect a specific instance when it needs row details. The initializer passes a short message to the parent constructor and exposes the row and raw value as separate attributes. A test can assert those values without extracting them from a formatted message.

Test successful conversion separately. A value of `"12"` should return an integer and never instantiate the error. A caller that catches only `BadQuantity` will receive the dedicated conversion failure, but unrelated exceptions still propagate. This distinction prevents a broad catch from suppressing interruptions or failures elsewhere in the job. Keep actual customer values out of general diagnostics if the caller only needs a row or record identity.

## Preserve caller access to the original failure

- **Deriving from `BaseException` by mistake.** An `except Exception` clause in the caller does not catch it, so the error escapes.
- **Forgetting to call the base constructor.** Without `super().__init__`, the message can be empty, and `args` no longer describes the failure.
- **Parsing the message to get the data.** Store the data as attributes, and let the message be for people.
- **Placing the base clause before the child clause.** The child clause never runs.
- **Creating a class for every small message.** Use a custom exception when a caller needs to tell the case apart. A single message does not need its own class.

## Select the exception class and data for the exam

- Define a custom exception class that derives from `Exception` and explain why that base is chosen.
- Write a constructor that passes a message to the base class and stores extra attributes.
- Choose between catching a specific custom class and catching the base class of a family.
- Predict which except clause runs for an error raised by a child class.
- Recognize that a custom exception is caught by a clause for its base class.

## Test specific and generic handler behavior

- A custom exception is a class that derives from `Exception`, directly or through another custom class.
- A base class such as `StockError` lets callers catch a whole family of errors with one clause.
- Store the failure data as attributes, and pass a readable message to `super().__init__`.
- Place the specific clause before the family clause in the except chain.
- A custom exception is caught by any clause that names one of its base classes.
