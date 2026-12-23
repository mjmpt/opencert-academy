---
id: cpe-l-2.6
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-2.6]
lang: en
title: Using return Statements in Typed and void Functions
summary: Return values from typed functions, use early return in void functions, understand implicit return conversions, and avoid undefined behavior from missing returns.
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/cpp/cpp/return-statement-cpp
    title: "return Statement (C++)"
    checked: 2026-12-23
    expect: ["return", "void"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp
    title: "Functions (C++)"
    checked: 2026-12-23
    expect: ["Functions", "return"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A function needs a valid result on every reachable path

You are writing validation and calculation helpers for a quality-control pipeline. One helper logs positive sensor readings and must exit early if a reading is zero or negative. Another helper computes a floating-point average and must guard against dividing by zero, while a third helper returns a `bool` indicating whether a value falls within a valid range. Understanding how `return` behaves in both `void` and non-void functions prevents subtle bugs and undefined behavior.

## Typed returns, early exit, and void functions

### Returning values from typed functions

A function whose return type is anything other than `void` (such as `int`, `double`, `bool`, or `std::string`) is a **typed** (value-returning) function. It must return a value using:

```cpp
return expression;
```

When `return expression;` executes, two things happen immediately:
1. `expression` is evaluated and converted (if needed) to the function's declared return type.
2. Control exits the function immediately and hands the resulting value back to the caller.

Any statements written after an executed `return` inside the same block are unreachable and will not run. You can return literals, variables, arithmetic expressions, or boolean comparisons directly (for example, `return x >= low && x <= high;`).

### Implicit conversions on return

If the expression in a `return` statement has a different type from the function's return type, C++ applies implicit conversion using the same rules as initialization:

* Returning an `int` literal `0` from a `double` function converts `0` to `0.0`.
* Returning a `double` (such as `3.9`) from an `int` function truncates the fractional part, returning `3`.
* If no valid implicit conversion exists (for example, returning `"hello"` from an `int` function), the compiler reports an error.

### Early return in void functions

A `void` function does not return a value to its caller. You do not need a `return` statement at the end of a `void` function; control returns automatically when execution reaches the closing brace `}`.

However, you can use a bare `return;` (with no expression) inside a `void` function to exit early, often as a **guard clause** when invalid input is detected:

```cpp
void logPositive(int value) {
    if (value <= 0) {
        return; // early exit; no value returned
    }
    std::cout << "Logged value: " << value << "\n";
}
```

Attempting to return a value from a `void` function (such as `return 0;`) is a compile-time error.

### Missing return in non-void functions (undefined behavior)

Every execution path through a non-void function (except `main`, which implicitly returns `0` if control reaches its closing brace) must execute a `return expression;` statement. If control reaches the closing brace `}` of a value-returning function without hitting a `return`, the C++ standard classifies this as **undefined behavior** (UB).

| Function category | `return;` (no value) | `return expr;` | Falling off the end `}` |
| :--- | :--- | :--- | :--- |
| `void` function | Valid (early exit) | Compile error | Valid (returns normally) |
| Non-void function (not `main`) | Compile error | Valid (converts `expr` to return type) | Undefined behavior (often `-Wreturn-type` warning) |
| `int main()` | Compile error | Valid (exit status to OS) | Valid (implicitly returns `0`) |

Even if a compiler emits only a warning (`-Wreturn-type`) rather than an error, the compiled program may return garbage stack data or crash at runtime.

### Return values and caller usage

When a non-void function returns a value, the caller can store it in a variable, pass it to another function, use it in an expression, or discard it. Ignoring a return value is legal in C++ unless the function is marked `[[nodiscard]]`, though discarding error codes is usually poor practice.

## Trace a returned value through its caller

The following program demonstrates all three patterns: a `void` function with an early `return;` guard clause, a `double` function that implicitly converts `int 0` to `0.0` on an empty count, and a `bool` function returning a compound boolean expression directly.

```cpp
#include <iostream>

void logPositive(int value) {
    if (value <= 0) {
        std::cout << "Ignored non-positive value: " << value << "\n";
        return; // early exit in a void function
    }
    std::cout << "Logged value: " << value << "\n";
}

double computeAverage(int total, int count) {
    if (count == 0) {
        return 0; // int 0 implicitly converted to double 0.0
    }
    return static_cast<double>(total) / count;
}

bool isInRange(int x, int low, int high) {
    return x >= low && x <= high;
}

int main() {
    logPositive(-5);
    logPositive(18);
    std::cout << "Average (empty): " << computeAverage(10, 0) << "\n";
    std::cout << "Average (valid): " << computeAverage(15, 4) << "\n";
    std::cout << "In range [10, 20] for 18: " << isInRange(18, 10, 20) << "\n";
    return 0;
}
```

Compiled with `g++ -std=c++17 -Wall -Wextra`, the output is:

```text
Ignored non-positive value: -5
Logged value: 18
Average (empty): 0
Average (valid): 3.75
In range [10, 20] for 18: 1
```

Step through the execution:

1. `logPositive(-5)` enters the `if (value <= 0)` branch, prints the ignored message, and hits `return;`. The second `std::cout` is skipped, and control returns to `main`.
2. `logPositive(18)` skips the `if` block, prints `Logged value: 18`, and returns automatically at the closing brace.
3. `computeAverage(10, 0)` hits `count == 0` and executes `return 0;`, which implicitly converts `0` to `double` `0.0` (printed as `0` by default stream formatting).
4. `computeAverage(15, 4)` casts `total` to `double` so floating-point division runs, returning `3.75`.
5. `isInRange(18, 10, 20)` evaluates `18 >= 10 && 18 <= 20` (`true`) and returns it; `std::cout` prints `true` as `1` by default.

## Use an early return while preserving the output contract

The [Microsoft Learn return statement examples](https://learn.microsoft.com/en-us/cpp/cpp/return-statement-cpp) contrast returning a value with a bare return from a void function. Apply both forms to a sample report that outputs only a nonnegative result.

```cpp
#include <cassert>
#include <iostream>
#include <sstream>

int adjusted(int measured, int reserved)
{
    if (reserved > measured) {
        return 0;
    }
    return measured - reserved;
}

void emit(std::ostream& output, int value)
{
    if (value == 0) {
        return;
    }
    output << value << '\n';
}

int main()
{
    assert(adjusted(5, 6) == 0);
    assert(adjusted(7, 6) == 1);
    std::ostringstream result;
    emit(result, 0);
    assert(result.str().empty());
    emit(result, 1);
    assert(result.str() == "1\n");
    std::cout << result.str();
}
```

The first function returns a numeric value from each path. The second either exits without emitting a line or writes the provided value to a stream. The stream records whether the side effect happened, so the test distinguishes a silent return from a character written before the return. A function's return type serves its callers whether the function is used in arithmetic or checked in a conditional. Printing a correct number inside a helper does not provide the caller a numeric return. Keep fixtures for each reachable path when reviewing a non-void function.

## Distinguish returning from displaying a result

* **Forgetting `return` on one branch of a non-void function:** For example, having `if (a > b) return a;` with no `else return b;`. When `a <= b`, control falls off the end, causing undefined behavior.
* **Returning a value from a `void` function:** Writing `return 1;` inside `void f()` fails to compile.
* **Using bare `return;` in a non-void function:** Writing `return;` inside `int f()` fails to compile because an `int` return value is required.
* **Accidental truncation on implicit return conversion:** Returning `3.75` from an `int` function silently truncates to `3` without an error.
* **Returning a reference or pointer to a local variable:** A local variable is destroyed when the function returns, leaving the caller with a dangling reference or pointer.

## Check return behavior by signature for the exam

* Know the exact rule for falling off the end of a function: valid in `void` functions and `main()` (which implicitly returns `0`), but **undefined behavior** in any other non-void function.
* Expect questions testing implicit conversion on `return` (such as `int` returning `double` `7.9`, which yields `7`).
* Recognize that `return;` (with no expression) is valid only in `void` functions and constructors/destructors, never in `int` or `double` functions.
* Trace early `return` statements carefully inside `if` blocks and loops: `return` exits the entire function immediately, not just the enclosing loop.

## Test a normal return and an early return

* Typed functions must return a value on every reachable code path; missing a `return` in a non-void function (other than `main`) causes undefined behavior.
* Return expressions are implicitly converted to the function's declared return type when a conversion exists.
* `void` functions do not return a value, may omit `return` at the end, and can use bare `return;` for early exit.
* Returning a boolean expression directly (`return a < b;`) is cleaner than wrapping it in `if (a < b) return true; else return false;`.
* `main()` is a special case in C++: reaching its closing brace without `return` is equivalent to `return 0;`.
