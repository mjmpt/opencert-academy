---
id: cpe-l-1.6
exam: cpe
exam_version: "exam version CPE-20-01 (Active). Syllabus date not stated."
objective_ids: [cpe-1.6]
lang: en
title: "Short-circuit evaluation in logical expressions"
summary: "How C++ logical AND (&&) and logical OR (||) use short-circuit evaluation to guard unsafe operations and why side effects on the right-hand side may be skipped."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: "CPE: C++ Certified Entry-Level Programmer (C++ Institute)"
    checked: 2026-12-08
    expect: ["CPE-20-01", "Syntax, Literals, and Operators"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/logical-and-operator-amp-amp
    title: "Logical AND operator: && (Microsoft Learn C++)"
    checked: 2026-12-08
    expect: ["Logical AND", "short-circuit"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/logical-or-operator-pipe-pipe
    title: "Logical OR operator: || (Microsoft Learn C++)"
    checked: 2026-12-08
    expect: ["Logical OR"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A reporting module computes the average score per student using `if (count != 0 && (total / count) > 5)`. A reviewer asks whether `(total / count)` could still divide by zero when `count` is `0`. Meanwhile, in another function, a developer writes `if (isCached || ++hits > 0)` expecting `hits` to increment on every request, only to discover that `hits` never increases when `isCached` is `true`. Both behaviors come from a single C++ guarantee: **short-circuit evaluation**.

## What you need to know

### How short-circuit evaluation works

Unlike most C++ operators, the built-in logical operators `&&` and `||` guarantee **strict left-to-right evaluation** and **short-circuiting**:

1. **Logical AND (`left && right`)**:
   - C++ evaluates `left` first.
   - If `left` is **`false`**, the entire `&&` expression can never be `true`, so C++ **does not evaluate `right` at all** and immediately returns `false`.
   - Only if `left` is **`true`** does C++ evaluate `right`.
2. **Logical OR (`left || right`)**:
   - C++ evaluates `left` first.
   - If `left` is **`true`**, the entire `||` expression is already guaranteed to be `true`, so C++ **does not evaluate `right` at all** and immediately returns `true`.
   - Only if `left` is **`false`** does C++ evaluate `right`.

Notice that there is also a **sequence point** (sequenced-before relationship) between `left` and `right`: all side effects of `left` are guaranteed to complete before `right` is evaluated (if `right` is evaluated at all).

### Guarding unsafe operations

Short-circuit evaluation is the standard C++ idiom for writing safe guard conditions in a single `if` statement:

- **Preventing division by zero**:
  ```cpp
  if (count != 0 && (total / count) > 5)
  ```
  When `count` is `0`, `count != 0` is `false`, so `(total / count)` is never executed.
- **Preventing null pointer dereference**:
  ```cpp
  if (ptr != nullptr && *ptr > 0)
  ```
  When `ptr` is `nullptr`, `ptr != nullptr` is `false`, so `*ptr` is never dereferenced.
- **Preventing out-of-bounds array access**:
  ```cpp
  if (index >= 0 && index < size && arr[index] == target)
  ```
  `arr[index]` is only accessed after both bounds checks pass.

In every guard, **order is critical**: if you reverse the operands (`(total / count) > 5 && count != 0`), the division runs first and crashes when `count` is `0`.

### Side-effect traps

Because the right-hand operand may be skipped completely, placing **side effects** (such as `++x`, `--x`, assignments `x = y`, or function calls that modify state or print output) on the right side of `&&` or `||` is a common source of bugs:

- In `if (a == 0 && ++b > 0)`: if `a` is non-zero, `++b` **never executes**, so `b` stays unchanged.
- In `if (a == 0 || ++b > 0)`: if `a` is `0`, `++b` **never executes**, so `b` stays unchanged.

If a side effect must always happen, perform it in a separate statement before the `if` condition rather than inside `&&` or `||`.

### Contrast with bitwise `&` and `|`

Do not confuse logical `&&` / `||` with bitwise `&` / `|`. Bitwise `&` and `|` **never short-circuit**: both operands are always evaluated, and their evaluation order is unspecified.

| Expression | Left Operand | Is Right Evaluated? | Final Result |
| :--- | :--- | :--- | :--- |
| `false && right` | `false` | **No** (short-circuited) | `false` |
| `true && right` | `true` | Yes | Result of `bool(right)` |
| `true || right` | `true` | **No** (short-circuited) | `true` |
| `false || right` | `false` | Yes | Result of `bool(right)` |
| `false & right` | `false` | **Yes** (bitwise `&` never short-circuits) | `0` |

## How it works in practice

The program below demonstrates both a division-by-zero guard and how `||` and `&&` skip calling a helper function `checkLimit(20)` when the left operand already determines the result.

```cpp
#include <iostream>

bool checkLimit(int value) {
    std::cout << "checkLimit called with " << value << '\n';
    return value > 10;
}

int main() {
    int count = 0;
    int total = 100;

    if (count != 0 && (total / count) > 5) {
        std::cout << "Average exceeds 5\n";
    } else {
        std::cout << "Safe skip: count is zero\n";
    }

    bool fastPass = true || checkLimit(20);
    bool fastFail = false && checkLimit(20);

    std::cout << "fastPass=" << fastPass << " fastFail=" << fastFail << '\n';
    return 0;
}
```

Step-by-step walkthrough:

1. `count` is `0`. In `count != 0 && (total / count) > 5`, the left operand `count != 0` evaluates to `false`.
2. Because `&&` short-circuits on `false`, `(total / count) > 5` is skipped completely, avoiding division by zero, and execution enters the `else` branch.
3. In `true || checkLimit(20)`, the left operand is `true`. Because `||` short-circuits on `true`, `checkLimit(20)` is **never called**, so nothing is printed by `checkLimit`.
4. In `false && checkLimit(20)`, the left operand is `false`. Because `&&` short-circuits on `false`, `checkLimit(20)` is again **never called**.
5. The final line prints `fastPass=1 fastFail=0`.

Compiled with `g++ -std=c++17 -Wall -Wextra` and executed, the output is:

```text
Safe skip: count is zero
fastPass=1 fastFail=0
```

Notice that `checkLimit called with 20` never appears in the output at all.

## Common pitfalls

- **Putting the guard on the wrong side**: Writing `(total / count) > 5 && count != 0` or `*ptr > 0 && ptr != nullptr` evaluates the unsafe expression first and crashes before the guard runs.
- **Expecting right-hand `++` or `--` to always execute**: In `(a > 0) || (b++ > 0)`, if `a > 0` is `true`, `b` is **not** incremented. Exam questions frequently test whether you notice that `b` keeps its original value.
- **Using `&` or `|` instead of `&&` or `||` in guards**: `ptr != nullptr & *ptr > 0` evaluates `*ptr` even when `ptr` is `nullptr`, causing a crash.
- **Overloading `&&` or `||` for custom types**: While C++ allows overloading `&&` and `||`, user-defined overloads behave like normal function calls and **lose short-circuit evaluation** (both arguments are always evaluated). Stick to built-in `bool` logic for short-circuiting.

## Exam focus

- Expect trace questions with `++x` or `--x` on the right side of `&&` or `||` where short-circuiting skips the increment or decrement.
- Remember the exact rules: `&&` stops on `false`; `||` stops on `true`.
- Be able to identify the correct operand order for safe pointer (`ptr != nullptr && ...`), division (`denom != 0 && ...`), and array bounds (`i < n && ...`) guards.
- Know that bitwise `&` and `|` do **not** short-circuit.

## Summary

- Built-in `&&` and `||` always evaluate their left operand first and short-circuit if the result is already determined.
- `&&` skips the right operand when the left operand is `false`; `||` skips the right operand when the left operand is `true`.
- Short-circuiting enables safe single-line guards against division by zero, null pointer dereference, and out-of-bounds indexing when the guard is placed on the **left**.
- Avoid placing side effects (`++`, `--`, assignments, or state-changing calls) on the right side of `&&` or `||` unless skipping them is intentional.
- Bitwise `&` and `|` always evaluate both operands and never short-circuit.
