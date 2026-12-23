---
id: cpe-l-1.4
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-1.4]
lang: en
title: "Arithmetic, relational, logical, and assignment operators"
summary: "How C++ arithmetic, integer division, modulo, prefix and postfix increment/decrement, relational, logical, and compound assignment operators evaluate values."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: "CPE: C++ Certified Entry-Level Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPE-20-01", "Syntax, Literals, and Operators"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/cpp-built-in-operators-precedence-and-associativity
    title: "C++ built-in operators, precedence, and associativity (Microsoft Learn C++)"
    checked: 2026-12-23
    expect: ["precedence", "associativity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A storage calculation loses its remainder

A warehouse packing application calculates how many full shipping boxes can be filled from `17` items when each box holds `5` items, how many leftover items remain, and what the exact average items per box is. The developer writes `17 / 5` expecting `3.4` and gets `3`. In another module, she writes `if (status = 1)` instead of `if (status == 1)`, causing every packet to be treated as valid. Mastering C++ arithmetic, increment/decrement, relational, logical, and assignment operators prevents these classic logic bugs.

## Arithmetic, comparisons, assignment, and resulting types

### Arithmetic operators and integer division

C++ provides five core binary arithmetic operators:

- `+` (addition), `-` (subtraction), `*` (multiplication), `/` (division), and `%` (modulo / remainder).

The behavior of `/` depends on the operand types:

- **Integer division**: when **both** operands are integer types (such as `int`, `long`, or `char`), `/` performs integer division and **truncates the fractional part toward zero**. Thus `17 / 5` evaluates to `3`, and `-17 / 5` evaluates to `-3`.
- **Floating-point division**: if **at least one** operand is a floating-point type (`float` or `double`), the other operand is promoted to floating-point and `/` produces a fractional result: `17.0 / 5` or `static_cast<double>(17) / 5` evaluates to `3.4`.

The **modulo operator `%`** returns the remainder of integer division (`17 % 5` is `2`). Both operands of `%` **must** be integer types; applying `%` to `double` or `float` is a compile-time error. Division or modulo by zero (`x / 0` or `x % 0`) with integers causes undefined behavior (typically a runtime crash).

### Prefix vs. postfix increment and decrement

The increment (`++`) and decrement (`--`) operators add or subtract `1` from a modifiable variable:

- **Prefix (`++x`, `--x`)**: modifies `x` **first**, then evaluates to the **new** value of `x`.
- **Postfix (`x++`, `x--`)**: saves the **original** value of `x`, modifies `x`, and evaluates to the **original** value.

When used as a standalone statement (`x++;` or `++x;`), both have the same final effect on `x`. The difference matters when the expression's value is assigned, printed, or passed to a function.

### Relational and equality operators

Relational operators compare two values and return a `bool` (`true` or `false`):

- `==` (equal to)
- `!=` (not equal to)
- `<` (less than)
- `<=` (less than or equal to)
- `>` (greater than)
- `>=` (greater than or equal to)

Never confuse `=` (assignment) with `==` (equality comparison). Writing `if (x = 5)` assigns `5` to `x` and evaluates to `5`, which converts to `true`.

### Logical operators

Logical operators combine or negate `bool` conditions (or values convertible to `bool`, where `0` is `false` and non-zero is `true`):

- **`&&` (Logical AND)**: returns `true` only if **both** operands are `true`.
- **`||` (Logical OR)**: returns `true` if **at least one** operand is `true`.
- **`!` (Logical NOT)**: unary operator that inverts truth value (`!true` is `false`, `!false` is `true`).

### Assignment and compound assignment operators

The simple assignment operator `=` stores the right-hand value into the left-hand variable and evaluates to the assigned value. C++ also provides **compound assignment operators** that combine an arithmetic operation with assignment:

- `+=`, `-=`, `*=`, `/=`, `%=`

For example, `total += 5;` is shorthand for `total = total + 5;` (with the left-hand side evaluated only once).

| Operator | Category | Example (`a = 17, b = 5`) | Result |
| :--- | :--- | :--- | :--- |
| `/` | Integer division | `a / b` | `3` (truncated toward zero) |
| `%` | Modulo (remainder) | `a % b` | `2` (integers only) |
| `++x` | Prefix increment | `int p = ++b;` | `b` becomes `6`, `p` is `6` |
| `x++` | Postfix increment | `int p = b++;` | `p` is `5`, `b` becomes `6` |
| `==` | Equality | `a == b` | `false` (`0`) |
| `!=` | Inequality | `a != b` | `true` (`1`) |
| `&&` | Logical AND | `(a > 10) && (b > 0)` | `true` (`1`) |
| `||` | Logical OR | `(a < 0) || (b == 5)` | `true` (`1`) |
| `!` | Logical NOT | `!(b == 5)` | `false` (`0`) |
| `%=` | Compound modulo | `a %= b;` | `a` becomes `2` |

## Reconcile a batch count by hand and in C++

The program below models the warehouse packing check, demonstrating integer division, modulo, `static_cast<double>`, prefix vs. postfix increment, and logical operators.

```cpp
#include <iostream>

int main() {
    int items = 17;
    int boxes = 5;
    int fullBoxes = items / boxes;
    int leftover = items % boxes;

    double exactAvg = static_cast<double>(items) / boxes;

    int count = 10;
    int pre = ++count;   // count becomes 11, pre is 11
    int post = count++;  // post is 11, count becomes 12

    bool canShip = (fullBoxes >= 3) && !(leftover == 0);

    std::cout << "fullBoxes=" << fullBoxes << " leftover=" << leftover << '\n';
    std::cout << "exactAvg=" << exactAvg << '\n';
    std::cout << "pre=" << pre << " post=" << post << " count=" << count << '\n';
    std::cout << "canShip=" << canShip << '\n';
    return 0;
}
```

Step-by-step walkthrough:

1. `items / boxes` divides two `int` values (`17 / 5`), producing `3`.
2. `items % boxes` computes the remainder (`17 % 5`), producing `2`.
3. `static_cast<double>(items) / boxes` converts `items` to `double` (`17.0`) before dividing by `5`, yielding `3.4`.
4. `int pre = ++count;` increments `count` from `10` to `11` first, then assigns `11` to `pre`.
5. `int post = count++;` assigns the current value `11` to `post`, then increments `count` to `12`.
6. `(fullBoxes >= 3)` is `true`, and `!(leftover == 0)` is `!(false)`, which is `true`. Combining them with `&&` yields `true` (`1`).

Compiled with `g++ -std=c++17 -Wall -Wextra` and executed, the output is:

```text
fullBoxes=3 leftover=2
exactAvg=3.4
pre=11 post=11 count=12
canShip=1
```

## Reconcile a whole-copy plan and a displayed ratio

The [Microsoft Learn multiplicative operators reference](https://learn.microsoft.com/en-us/cpp/cpp/multiplicative-operators-and-the-modulus-operator) distinguishes division and remainder. The published [operator precedence table](https://learn.microsoft.com/en-us/cpp/cpp/cpp-built-in-operators-precedence-and-associativity) places division before addition and assignment. The capacity and unit size below are course data.

```cpp
#include <cassert>
#include <iostream>

int main()
{
    const int capacity{959};
    const int size{48};
    const int copies = capacity / size;
    const int remainder = capacity % size;
    const double ratio = static_cast<double>(capacity) / size;
    assert(copies == 19);
    assert(remainder == 47);
    assert(copies * size + remainder == capacity);
    assert(ratio > 19.0 && ratio < 20.0);
    std::cout << copies << ' ' << remainder << '\n';
}
```

The two integer operands produce a quotient of 19 and a remainder of 47. The reconstruction checks how many original capacity units are accounted for. The explicit conversion to double occurs before division. Converting the result of the integer division would give 19.0, which no longer contains the fraction. Display a decimal ratio if the operator wants to understand utilization, but use the integer quotient for the number of copies that fit. Changing capacity to 960 produces 20 full copies and zero remaining. Keep that exact boundary next to the one-short case so an inappropriate rounding rule cannot pass both.

The sample's capacity and item size are nonnegative and positive respectively. A zero divisor is outside the arithmetic contract. Reject it before evaluating either division or remainder when the size is populated from a file or input stream. Signed adjustments are a different case. An integer quotient truncates toward zero in modern C++, and a negative dividend can produce a negative remainder. Distinguish the language behavior from how the planning service treats invalid negative capacity. For a reviewer, include which operands are integer and which display value is floating point so the conversion point stays visible.

## Avoid computing with a mismatched numeric representation

- **Expecting decimals from `int / int`**: Writing `double avg = 17 / 5;` still performs integer division first (`3`) and then converts `3` to `3.0`. Cast at least one operand to `double` before the `/` operator runs.
- **Using `%` with floating-point numbers**: `5.5 % 2.0` does not compile in C++; `%` is strictly for integer types.
- **Writing `=` instead of `==` in conditions**: `if (x = 0)` assigns `0` to `x` and evaluates to `false`, completely skipping the `if` body without a syntax error.
- **Chaining relational operators like math**: Writing `1 < x < 10` is valid C++ syntax, but it does **not** test whether `x` is between `1` and `10`. It evaluates `(1 < x)` to `0` or `1`, and then compares that `bool` to `10`, which is always `true`. Write `(1 < x) && (x < 10)` instead.
- **Modifying a variable multiple times in one expression**: Writing `x = x++ + ++x;` has undefined behavior in C++17 and earlier. Keep `++` and `--` to one modification per variable per full expression.

## Predict operator values and types for the exam

- Expect trace questions combining integer division (`/`), modulo (`%`), and prefix/postfix `++` or `--`.
- Watch carefully for `1 < x < 10` traps and `=` vs `==` traps in `if` conditions.
- Know that `%` requires integer operands and that `static_cast<double>(a) / b` avoids integer truncation.
- Be able to evaluate compound assignments (`+=`, `-=`, `*=`, `/=`, `%=`) accurately.

## Check arithmetic on both sides of a boundary

- Integer `/` truncates toward zero; floating-point `/` requires at least one floating-point operand.
- `%` computes the integer remainder and cannot be used on `float` or `double`.
- Prefix `++x` increments before returning the new value; postfix `x++` returns the old value before incrementing.
- Relational (`==`, `!=`, `<`, `<=`, `>`, `>=`) and logical (`&&`, `||`, `!`) operators return `bool` values.
- Compound assignments (`+=`, `-=`, `*=`, `/=`, `%=`) update a variable in place.
- Never chain relational comparisons like `a < b < c`; combine them explicitly with `&&`.
