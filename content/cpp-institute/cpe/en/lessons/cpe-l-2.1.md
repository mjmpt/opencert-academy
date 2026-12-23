---
id: cpe-l-2.1
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-2.1]
lang: en
title: Conditional Statements with if, else, and else if
summary: Write branching logic in C++ using if, else, and else if, manage block scopes, avoid dangling else ambiguity, and understand truthy conversions.
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/cpp/cpp/if-else-statement-cpp
    title: "if-else Statement (C++)"
    checked: 2026-12-23
    expect: ["if-else", "condition"]
  - url: https://cppinstitute.org/cpe
    title: "C++ Institute CPE-20-01 Certification"
    checked: 2026-12-23
    expect: ["CPE-20-01", "Flow Control and Functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A threshold report needs one decision per reading

You are writing firmware for an industrial server rack monitor. Every second, the monitor reads an internal temperature sensor, checks an active alert counter, and verifies whether the cooling controller is armed. Depending on the temperature reading, the software must classify the rack as normal, warning, or critical, and only engage backup fans when the system is armed. Without clear branching rules, a single misplaced semicolon or unbraced `else` clause could silently bind to the wrong `if` statement and trigger the wrong hardware action.

## Conditional suites and first matching branches

### Syntax of if, else, and else if

A conditional statement lets your program choose which statements to execute based on a boolean condition. In C++, the `if` keyword is followed by a parenthesized condition expression. If that expression evaluates to `true`, the controlled statement or block executes. If it evaluates to `false`, execution skips that branch.

You can attach an optional `else` branch to handle the `false` case. When you need to test multiple mutually exclusive conditions in sequence, you chain `else if` clauses. C++ evaluates each condition from top to bottom and executes only the first branch whose condition is `true`. Once a matching branch finishes, the remaining `else if` and `else` branches are skipped entirely.

```cpp
if (score >= 90) {
    grade = 'A';
} else if (score >= 80) {
    grade = 'B';
} else {
    grade = 'C';
}
```

Notice that `else if` is not a separate keyword in C++. It is simply an `else` branch whose single controlled statement happens to be another `if` statement.

### Truthy and falsy conversions in conditions

Although conditions often use relational operators (`<`, `<=`, `>`, `>=`) or equality operators (`==`, `!=`) that produce a `bool`, C++ accepts any expression that can be contextually converted to `bool`. Integral types, floating-point types, and pointers all convert automatically inside an `if (...)` condition:

* Zero values (`0`, `0.0`, `'\0'`, and `nullptr`) convert to `false` (falsy).
* Any non-zero numeric value (positive or negative, such as `1`, `-3`, or `0.5`) and any non-null pointer convert to `true` (truthy).

Because of this implicit conversion, writing `if (activeAlerts)` is valid C++ and means `if (activeAlerts != 0)`.

### Block scope and single-statement branches

Each `if` or `else` controls a single statement by default. If you omit curly braces `{ }`, only the very next statement belongs to the branch, regardless of how you indent subsequent lines. Wrapping a branch in curly braces creates a compound statement (a block), which groups multiple statements together and establishes a new local scope.

Variables declared inside a `{ }` block exist only until the closing brace `}` of that branch. They cannot be referenced in later `else if` branches, in the `else` branch, or after the conditional completes. C++17 also introduced an optional init-statement inside `if (init; condition)`, where the initialized variable stays in scope for the `if` and any attached `else` branches.

### The dangling else problem

When you nest an `if` inside another `if` without curly braces and follow it with an `else`, the C++ grammar resolves the ambiguity using the nearest-unmatched-`if` rule. That means an `else` always pairs with the closest preceding `if` that does not already have an `else`, even if your indentation suggests it belongs to the outer `if`.

| Construct | Behavior without braces | Recommended practice |
| :--- | :--- | :--- |
| Single-statement `if` | Controls only the first statement after `if (...)` | Use `{ }` braces even for one-line bodies |
| Nested `if` with `else` | `else` binds to the inner `if` (dangling `else`) | Wrap the outer `if` body in `{ }` braces |
| `if (a = b)` | Assigns `b` to `a`, then tests truthiness of `a` | Use `==` for equality; enable `-Wall` warnings |
| Trailing semicolon `if (cond);` | Empty null statement becomes the `if` body | Never place `;` immediately after `if (...)` |

### Assignment (=) versus equality (==) in conditions

One of the most famous bugs in C and C++ is typing `=` (assignment) instead of `==` (equality comparison) inside a condition. Because assignment in C++ is an expression whose result is the assigned value, `if (x = 5)` is syntactically valid: it overwrites `x` with `5`, and since `5` is non-zero, the condition evaluates to `true` every single time. By contrast, `if (x = 0)` assigns `0` to `x` and always evaluates to `false`. Compilers with `-Wall` emit a warning when they see an unparenthesized assignment in a condition.

## Trace a boundary through if and else

The following complete program implements the server rack monitor described in the scenario. It demonstrates `if`, `else if`, and `else`, local block scope, truthy integer conversion, and explicit braces to prevent a dangling `else`.

```cpp
#include <iostream>

int main() {
    int temperature = 78;
    int activeAlerts = 2;
    bool systemArmed = true;

    if (temperature >= 90) {
        std::cout << "Status: Critical overheating\n";
    } else if (temperature >= 75) {
        int margin = 90 - temperature;
        std::cout << "Status: Warning (" << margin << " degrees below critical)\n";
    } else {
        std::cout << "Status: Normal\n";
    }

    // Truthy conversion: non-zero integer evaluates to true
    if (activeAlerts) {
        std::cout << "Active alerts: " << activeAlerts << "\n";
    }

    // Braces prevent the dangling else ambiguity
    if (systemArmed) {
        if (temperature < 60) {
            std::cout << "Heater engaged\n";
        }
    } else {
        std::cout << "System disarmed\n";
    }

    return 0;
}
```

When compiled with `g++ -std=c++17 -Wall -Wextra` and executed, the program prints:

```text
Status: Warning (12 degrees below critical)
Active alerts: 2
```

Walk through the execution step by step:

1. `temperature` is `78`. The first condition `temperature >= 90` evaluates to `false`, so the program checks the `else if` condition `temperature >= 75`, which is `true`.
2. Inside the `else if` block, `margin` is initialized to `90-78` (`12`) and printed. When execution reaches the closing brace `}`, `margin` goes out of scope and is destroyed. The `else` branch is skipped.
3. Next, `if (activeAlerts)` converts `2` to `true` because `2 != 0`, so it prints `Active alerts: 2`.
4. Finally, `if (systemArmed)` is `true`, so execution enters the outer block and tests `temperature < 60` (`false`). Because the outer `if` is wrapped in `{ }`, the `else` clause belongs to `if (systemArmed)` rather than the inner `if`, so `System disarmed` is not printed.

## Check both sides of a threshold

The [Microsoft Learn if-else example](https://learn.microsoft.com/en-us/cpp/cpp/if-else-statement-cpp) shows one branch for a true condition and another for a false condition. The fixture applies that form to classifying an export count.

```cpp
#include <cassert>
#include <iostream>
#include <string>

std::string classify(int rows)
{
    if (rows < 0) {
        return "invalid";
    } else if (rows >= 10) {
        return "review";
    } else {
        return "routine";
    }
}

int main()
{
    assert(classify(-1) == "invalid");
    assert(classify(9) == "routine");
    assert(classify(10) == "review");
    std::cout << classify(10) << '\n';
}
```

The check for an invalid negative count runs first. The review threshold includes ten, and all other valid counts produce routine. Test nine and ten because a strict greater-than test would incorrectly classify the boundary even though most examples above and below it still pass. Each return ends the function on the chosen path. Braces make that path unambiguous if a statement gets added later. A different test could pass a zero count to ensure the positive threshold is independent of valid empty output.

## Align braces and tests with the routing rule

* **Placing a semicolon after the condition:** Writing `if (temperature > 90);` creates an empty null statement as the entire body of the `if`. Any block `{ ... }` that follows will execute unconditionally every time.
* **Using `=` instead of `==`:** Writing `if (mode = 1)` mutates `mode` and always evaluates to `true`. Always double-check equality operators and compile with `-Wall`.
* **Relying on indentation instead of braces:** C++ ignores whitespace. Writing two indented statements under `if (cond)` without `{ }` means the second statement runs unconditionally, and an unbraced nested `if` followed by `else` binds the `else` to the inner `if`.
* **Testing floating-point values for exact equality:** Expressions like `if (x == 0.3)` can fail unexpectedly due to binary floating-point rounding. Prefer range comparisons such as `std::abs(x-0.3) < 1e-9`.
* **Assuming `else if` checks all branches:** Once any branch in an `if / else if / else` chain evaluates to `true`, all later branches are skipped, even if their conditions would also be `true`.

## Predict the chosen branch for the exam

* Expect trace-the-output questions with nested `if` statements lacking braces, testing whether you know that `else` binds to the nearest unmatched `if`.
* Watch for `if (x = 0)` or `if (x = 5)` in code snippets: remember that assignment returns the assigned value and converts `0` to `false` and non-zero values to `true`.
* Know that negative integers (such as `-1`) and non-empty pointers are truthy in C++ conditions; only `0`, `0.0`, `'\0'`, `false`, and `nullptr` are falsy.
* Be ready to spot scope errors where a variable declared inside an `if` block is referenced after the closing brace.

## Check adjacent values and the fallback

* `if`, `else if`, and `else` evaluate conditions sequentially and execute at most one matching branch.
* Any expression convertible to `bool` is valid in a condition: zero and `nullptr` are `false`, while all non-zero values are `true`.
* Curly braces `{ }` group multiple statements into a compound block and define a local variable scope.
* Without braces, a dangling `else` always pairs with the closest preceding unmatched `if`.
* Using `=` instead of `==` in a condition performs assignment rather than comparison and is a frequent source of logic bugs.
