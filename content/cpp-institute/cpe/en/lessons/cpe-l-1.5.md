---
id: cpe-l-1.5
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-1.5]
lang: en
title: "Operator precedence, associativity, and expression evaluation"
summary: "How C++ operator precedence and associativity rules group operands in complex expressions, and when parentheses are required to avoid subtle bugs."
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

## A report change rearranges its calculation

A developer writes `int mask = 1 << 2 + 1;` expecting `(1 << 2) + 1 = 5`, but the program stores `8` instead. Elsewhere, she writes `if (flags & MASK == 0)` expecting to test a bit, and the condition behaves backwards. Both expressions are valid C++ syntax, yet neither means what she intended because C++ groups operators strictly by **precedence** and **associativity**, not by whitespace or programmer intuition.

## Binding strength, grouping, and evaluation order

### Precedence vs. associativity

Two rules determine how the C++ compiler groups operands and operators into an expression tree:

- **Precedence**: determines which operator binds **tighter** when two different operators appear side by side. For example, `*` has higher precedence than `+`, so `2 + 3 * 4` is grouped as `2 + (3 * 4)`, giving `14`.
- **Associativity**: determines the grouping direction when two operators of the **same precedence** appear in sequence:
  - **Left-to-right** (most binary operators, including `*`, `/`, `%`, `+`, `-`, `<<`, `>>`, relational, equality, bitwise, and logical `&&`, `||`): `20 / 5 * 2` is grouped as `(20 / 5) * 2 = 8`, **not** `20 / (5 * 2) = 2`.
  - **Right-to-left** (unary prefix operators like `!`, `~`, `++x`, `--x`, unary `-`, and all assignment operators `=`, `+=`, `-=`, etc.): `x = y = 7` is grouped as `x = (y = 7)`, assigning `7` to `y` and then `7` to `x`.

### Key C++ precedence hierarchy (highest to lowest)

You do not need to memorize every obscure C++ operator, but for the CPE exam you must know the relative order of these core groups:

1. **Postfix** (left-to-right): `x++`, `x--`, `()`, `[]`, `.`
2. **Unary prefix** (right-to-left): `++x`, `--x`, `+x`, `-x`, `!`, `~`
3. **Multiplicative** (left-to-right): `*`, `/`, `%`
4. **Additive** (left-to-right): `+`, `-`
5. **Bitwise shift** (left-to-right): `<<`, `>>`
6. **Relational** (left-to-right): `<`, `<=`, `>`, `>=`
7. **Equality** (left-to-right): `==`, `!=`
8. **Bitwise AND** (left-to-right): `&`
9. **Bitwise XOR** (left-to-right): `^`
10. **Bitwise OR** (left-to-right): `|`
11. **Logical AND** (left-to-right): `&&`
12. **Logical OR** (left-to-right): `||`
13. **Assignment and compound assignment** (right-to-left): `=`, `+=`, `-=`, `*=`, `/=`, `%=`, `&=`, `|=`, `^=`, `<<=`, `>>=`

### Surprising precedence traps in C++

Three specific precedence relationships catch even experienced programmers off guard:

- **Additive (`+`, `-`) is higher than shift (`<<`, `>>`)**: `1 << 2 + 1` means `1 << (2 + 1)` (`8`), not `(1 << 2) + 1` (`5`). Compilers with `-Wall` even emit a `-Wparentheses` warning for this.
- **Equality (`==`, `!=`) is higher than bitwise (`&`, `^`, `|`)**: `flags & MASK == 0` means `flags & (MASK == 0)`. Always wrap `(flags & MASK)` in parentheses.
- **Logical AND (`&&`) is higher than logical OR (`||`)**: `a || b && c` means `a || (b && c)`, just as multiplication binds tighter than addition.

### Precedence is not evaluation order

**Precedence determines grouping, not necessarily the order in which subexpressions are evaluated at runtime.** For example, in `f() + g() * h()`, `*` binds `g()` and `h()` together, but C++ does not guarantee whether `f()`, `g()`, or `h()` is called first. (Exceptions with guaranteed left-to-right evaluation include `&&`, `||`, and the comma operator.)

| Precedence Level | Operators | Associativity | Example Grouping |
| :--- | :--- | :--- | :--- |
| Postfix | `x++`, `x--` | Left-to-right | `(x++)` |
| Unary prefix | `++x`, `--x`, `!`, `~`, `-x` | Right-to-left | `!(~x)` |
| Multiplicative | `*`, `/`, `%` | Left-to-right | `(20 / 5) * 2` |
| Additive | `+`, `-` | Left-to-right | `2 + (3 * 4)` |
| Shift | `<<`, `>>` | Left-to-right | `1 << (2 + 1)` |
| Relational | `<`, `<=`, `>`, `>=` | Left-to-right | `(a + 1) < b` |
| Equality | `==`, `!=` | Left-to-right | `(5 > 3) == true` |
| Bitwise `&`, `^`, `|` | `&` then `^` then `|` | Left-to-right | `a \| (b & c)` |
| Logical `&&`, `||` | `&&` then `||` | Left-to-right | `a \|\| (b && c)` |
| Assignment | `=`, `+=`, `-=`, etc. | Right-to-left | `x = (y = 7)` |

## Trace the parsed operations and compare results

The program below evaluates several expressions whose results depend directly on precedence and associativity rules.

```cpp
#include <iostream>

int main() {
    int a = 2 + 3 * 4;
    int b = (2 + 3) * 4;
    int c = 20 / 5 * 2;
    int d = 1 << 2 + 1;
    bool e = (5 > 3) == true;
    int x = 0, y = 0;
    x = y = 7;

    std::cout << "a=" << a << " b=" << b << " c=" << c << '\n';
    std::cout << "d=" << d << " e=" << e << '\n';
    std::cout << "x=" << x << " y=" << y << '\n';
    return 0;
}
```

Step-by-step walkthrough:

1. `2 + 3 * 4`: `*` has higher precedence than `+`, so `3 * 4` (`12`) is added to `2`, giving `a = 14`.
2. `(2 + 3) * 4`: parentheses override precedence, evaluating `2 + 3` (`5`) first, giving `b = 20`.
3. `20 / 5 * 2`: `/` and `*` share the same precedence and associate left-to-right, so `(20 / 5) * 2` evaluates to `4 * 2 = 8`.
4. `1 << 2 + 1`: `+` has higher precedence than `<<`, so `2 + 1` (`3`) is evaluated first, and `1 << 3` produces `d = 8`. (With `-Wall`, `g++` also warns `suggest parentheses around '+' inside '<<'`.)
5. `(5 > 3) == true`: `5 > 3` is `true`, and `true == true` is `true` (`1`). Even without parentheses, `>` has higher precedence than `==`, so `5 > 3 == true` groups the same way.
6. `x = y = 7`: `=` associates right-to-left, so `y = 7` runs first and evaluates to `7`, which is then assigned to `x`.

Compiled with `g++ -std=c++17 -Wall -Wextra` and executed, the output is:

```text
a=14 b=20 c=8
d=8 e=1
x=7 y=7
```

## Compare a grouped average with a partial division

The [Microsoft Learn precedence and associativity table](https://learn.microsoft.com/en-us/cpp/cpp/cpp-built-in-operators-precedence-and-associativity) places multiplication and division above addition, with left association within the multiplicative group. The [expressions reference](https://learn.microsoft.com/en-us/cpp/cpp/expressions-cpp) provides language context for value computation and side effects. Adapt the grouping rules to an average of two sample report counts.

```cpp
#include <cassert>
#include <iostream>

int main()
{
    const int west{12};
    const int east{8};
    const int wrong = west + east / 2;
    const int whole = (west + east) / 2;
    const double fractional = (west + 9) / 2.0;
    assert(wrong == 16);
    assert(whole == 10);
    assert(fractional == 10.5);
    std::cout << wrong << ' ' << whole << ' ' << fractional << '\n';
}
```

The unparenthesized expression divides east first and then adds west. It computes a valid integer with the wrong meaning for the ticket. The parentheses make the sum the left operand of division in the revised case. Because those operands are both integers, an odd sum is truncated. The final demonstration uses a double divisor to keep the fractional part. Each of these statements explains what the compiler groups. It does not assert which operand subexpression starts evaluating first for operators that do not specify sequencing.

| Expression | Parsed operation | Displayed result |
|---|---|---|
| `west + east / 2` | Add west after dividing east | 16 |
| `(west + east) / 2` | Divide the combined count as integers | 10 |
| `(west + 9) / 2.0` | Divide the combined count with floating-point arithmetic | 10.5 |

A test with west equal to zero could let either form appear correct because there is no nonzero amount to include in the numerator. Use distinct nonzero counts and add an odd total when the output should preserve fractions. A reviewer can also assign the numerator to a named intermediate before passing it to a reusable average helper. That gives the compiler the same grouping and makes the intended unit of the calculation clear.

```oca-walkthrough
{
  "id": "cpe-l-1-5-flow",
  "platform": "C++ language fundamentals",
  "mode": "flow",
  "title": "Compare two expressions with the same operators",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Apply division before addition"
    },
    {
      "id": "step1",
      "label": "Honor explicit parentheses"
    },
    {
      "id": "step2",
      "label": "Check the divisor type"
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
      "label": "Apply division before addition",
      "note": "The ungrouped expression divides east by two and then adds west to obtain 16.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Honor explicit parentheses",
      "note": "The grouped expression adds west and east first, then divides the sum to obtain 10.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Check the divisor type",
      "note": "Using 2.0 makes the division floating-point and preserves the sample half value.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Make intended grouping explicit in mixed expressions

- **Assuming `*` always runs before `/` or `/` before `*`**: `*`, `/`, and `%` have **equal** precedence and group left-to-right. Thus `12 / 3 * 2` is `(12 / 3) * 2 = 8`, not `12 / 6 = 2`.
- **Omitting parentheses around `&` with `==` or `!=`**: `x & 1 == 0` parses as `x & (1 == 0)`, which is `x & 0 = 0`, always false.
- **Forgetting that `<<` has lower precedence than `+` and `-`**: `std::cout << a + b;` works because `+` binds tighter than `<<`, whereas `std::cout << (a < b);` requires parentheses around `a < b` because `<<` binds tighter than `<`.
- **Assuming `&&` and `||` have equal precedence**: `true || false && false` evaluates as `true || (false && false)` which is `true`, not `(true || false) && false`.
- **Relying on whitespace to show grouping**: Writing `2+3 * 4` or `1 << 2+1` does not change precedence; the compiler ignores spaces around operators.

## Apply precedence and associativity for the exam

- Expect expressions mixing `/`, `*`, `%`, `+`, `-` where left-to-right associativity determines the exact integer result.
- Know the precedence order: unary > multiplicative > additive > shift > relational > equality > bitwise (`&` > `^` > `|`) > logical (`&&` > `||`) > assignment.
- Watch for `std::cout << a < b;` (compile error without parentheses because `<<` has higher precedence than `<`) and `flags & mask == 0`.
- Remember that assignment (`=`, `+=`) associates **right-to-left**, enabling chained assignments like `a = b = 5;`.

## Check expression grouping against the requirement

- Operator **precedence** decides which operator binds tighter when operators differ; **associativity** breaks ties among operators of equal precedence.
- Most binary operators associate left-to-right; unary prefix operators and assignment operators associate right-to-left.
- Multiplicative (`*`, `/`, `%`) outranks additive (`+`, `-`), which outranks shift (`<<`, `>>`), which outranks relational (`<`, `>`) and equality (`==`, `!=`).
- Equality (`==`, `!=`) outranks bitwise `&`, `^`, `|`, so bit-mask tests always need parentheses: `(flags & mask) == 0`.
- Logical `&&` outranks `||`.
- Use explicit parentheses whenever an expression mixes bitwise, shift, relational, or logical operators so both the compiler and human readers agree on the grouping.
