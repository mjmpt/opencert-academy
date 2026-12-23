---
id: cpe-l-2.4
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-2.4]
lang: en
title: Multiple Selection with switch, case, and default
summary: Use switch, case, and default in C++ for multi-way branching on integral and enum types, manage fall-through with break, and scope variables inside case blocks.
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/cpp/cpp/switch-statement-cpp
    title: "switch Statement (C++)"
    checked: 2026-12-23
    expect: ["switch", "case", "default"]
  - url: https://cppinstitute.org/cpe
    title: "C++ Institute CPE-20-01 Certification"
    checked: 2026-12-23
    expect: ["CPE-20-01", "Flow Control and Functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A dispatch code produces two messages

You are building a command-line diagnostic utility that reads single-character commands from a technician (`'y'`, `'Y'`, `'n'`, `'N'`, and unknown keys) and also dispatches behavior based on a device's `Mode` enumeration (`Idle`, `Active`, `Fault`). Writing a long chain of `if / else if` statements works, but a `switch` statement expresses multi-way selection over discrete values much more clearly, provided you handle `break`, intentional fall-through, and variable scoping properly.

## Switch cases, break, default, and fall-through

### Eligible expressions and constant case labels

A `switch` statement evaluates one controlling expression and jumps directly to the matching `case` label:

```cpp
switch (expression) {
    case constant1:
        // statements
        break;
    case constant2:
        // statements
        break;
    default:
        // fallback statements
        break;
}
```

C++ imposes strict rules on what types can be used in `switch`:

* **Allowed controlling types:** Integral types (`int`, `char`, `short`, `long`, `bool`, and their `unsigned` variants) and enumeration types (`enum` and `enum class`).
* **Disallowed types:** Floating-point types (`double`, `float`) and strings (`std::string`, `const char*`) cannot be used in `switch`. Attempting `switch (name)` on a `std::string` fails to compile.
* **Constant case expressions:** Every `case` label must be a compile-time constant integral or enum expression (such as `1`, `'A'`, `Mode::Active`, or a `constexpr int`), and no two `case` labels in the same `switch` may have the same value. You cannot use variables or range expressions like `case x:` or `case 1..5:`.

### Fall-through behavior and the break statement

Unlike `if / else if` chains, `case` labels in a `switch` are entry points, not isolated blocks. Once execution jumps to a matching `case`, it continues sequentially downward through subsequent `case` labels until it hits a `break`, a `return`, or the closing brace `}` of the `switch`. This behavior is called **fall-through**.

* **Unintentional fall-through** is a common bug caused by forgetting `break;`. Execution spills into the next `case` and runs its code too.
* **Intentional fall-through** is useful when multiple values share the same action, such as stacking `case 'y':` directly above `case 'Y':`.

### The default label and its placement

The `default:` label handles any value that does not match any `case` label. It is optional: if no `case` matches and there is no `default:`, the `switch` simply does nothing and execution continues after the closing brace.

Although `default:` is conventionally placed last, C++ allows `default:` anywhere inside the `switch` body (even first or in the middle). Regardless of its position, `default:` only runs if none of the `case` labels match. If `default:` is placed before other `case` labels and omits `break;`, execution will fall through into the `case` below it.

| Feature | `switch` statement | `if / else if` chain |
| :--- | :--- | :--- |
| Tested expressions | Integral and enum constants only | Any boolean-convertible expression, ranges, strings, floats |
| Equality vs ranges | Exact equality (`==`) only | Supports `<`, `<=`, `>`, `>=`, `&&`, `\|\|` |
| Branch termination | Requires `break` (otherwise falls through) | Automatically exits after the matching branch |
| Typical strength | Clean dispatch tables for menus, opcodes, enums | Complex conditions and interval checks |

### Variable scope inside case blocks

All `case` labels inside a `switch` share the same enclosing block scope. If you declare and initialize a variable directly under one `case` (for example, `case 1: int x = 5; break;`), the compiler will reject a later `case 2:` or `default:` because jumping to `case 2:` would bypass the initialization of `x` while `x` is still in scope.

To declare local variables safely inside a `case`, wrap that `case` body in curly braces `{ ... }`. The braces create a dedicated inner scope, so `x` is destroyed before the next `case` label.

## Trace dispatch for known and unknown codes

The following program demonstrates character command dispatch with intentional fall-through (`'y'` and `'Y'`), a braced `{ ... }` block for a local `retries` variable, a `default:` fallback, and a second `switch` over an `enum class Mode`.

```cpp
#include <iostream>

enum class Mode { Idle, Active, Fault };

int main() {
    char cmd = 'Y';

    switch (cmd) {
        case 'y': // intentional fall-through for lowercase and uppercase
        case 'Y': {
            int retries = 3; // scoped inside braces
            std::cout << "Confirmed with " << retries << " retries.\n";
            break;
        }
        case 'n':
        case 'N':
            std::cout << "Cancelled.\n";
            break;
        default:
            std::cout << "Unknown command.\n";
            break;
    }

    Mode current = Mode::Active;
    switch (current) {
        case Mode::Idle:
            std::cout << "Mode: Idle\n";
            break;
        case Mode::Active:
            std::cout << "Mode: Active\n";
            break;
        case Mode::Fault:
            std::cout << "Mode: Fault\n";
            break;
    }

    return 0;
}
```

Compiled with `g++ -std=c++17 -Wall -Wextra`, the output is:

```text
Confirmed with 3 retries.
Mode: Active
```

Step through the execution:

1. `cmd` is `'Y'`. The `switch` compares `'Y'` against `'y'` (no match) and `'Y'` (match), jumping directly to `case 'Y':`.
2. Inside the braced block `{ ... }`, `retries` is initialized to `3`, the confirmation message prints, and `break;` exits the `switch` before `case 'n':`.
3. If `cmd` had been `'y'`, execution would enter `case 'y':` and immediately fall through into `case 'Y':`, running the exact same code.
4. In the second `switch`, `current` is `Mode::Active`. Execution jumps to `case Mode::Active:`, prints `Mode: Active`, and exits via `break;`.

## Verify that dispatch does not fall through

The [Microsoft Learn switch example](https://learn.microsoft.com/en-us/cpp/cpp/switch-statement-cpp) shows integral case labels, grouped labels, and a default. In the training dispatcher, status A and status B produce different report messages, and any other value produces a fallback.

```cpp
#include <cassert>
#include <iostream>
#include <string>

std::string disposition(char code)
{
    std::string result;
    switch (code) {
        case 'A':
            result = "assign";
            break;
        case 'B':
            result = "hold";
            break;
        default:
            result = "review";
            break;
    }
    return result;
}

int main()
{
    assert(disposition('A') == "assign");
    assert(disposition('B') == "hold");
    assert(disposition('X') == "review");
    std::cout << disposition('A') << '\n';
}
```

The first matched case starts executing at its label. Each break leaves the switch and preserves the assignment for that code. Deleting the first break makes the A path reach the assignment for B and overwrite its label. The code still reaches the final return, so checking only that a value was returned cannot catch the error. Test every distinct case and an unknown code. The placement of default at the end is a readability choice. It remains a fallback chosen only when no case value matches, though control can fall through to its statements from an earlier case if there is no break.

The browser exercise checks textual placement of the break between two exact case labels. It does not execute or compile C++. Compile the complete program above to test branch behavior and output.

```oca-lab
{
  "id": "cpe-l-2-4-switch-code",
  "type": "code",
  "lang": "cpp",
  "file": "dispatch.cpp",
  "title": "Stop the first case from falling through",
  "prompt": "Add break; after the A assignment. This browser exercise validates statement placement with a source pattern.",
  "trademark": "Source validation exercise. Microsoft is a registered trademark of Microsoft Corporation.",
  "starter": "switch (code) {\n    case 'A':\n        result = \"assign\";\n    case 'B':\n        result = \"hold\";\n        break;\n    default:\n        result = \"review\";\n        break;\n}",
  "hint": "Insert break; between the first assignment and case 'B':.",
  "tests": [
    {
      "name": "First case exits before the next label",
      "mustMatch": "case\\s+'A'\\s*:\\s*result\\s*=\\s*\\\"assign\\\"\\s*;\\s*break\\s*;\\s*case\\s+'B'\\s*:"
    }
  ]
}
```

## Make deliberate and accidental fall-through distinguishable

* **Forgetting `break` at the end of a `case`:** Without `break` (or `return`), execution falls through into the next `case` and executes unintended statements.
* **Using `switch` on `std::string` or `double`:** Only integral and enum types are permitted in `switch`. Using a string or floating-point value causes a compilation error.
* **Declaring an initialized variable in a `case` without `{ }`:** Writing `case 1: int x = 10; break; case 2: ...` fails to compile because `case 2:` jumps past the initialization of `x`. Always wrap such `case` bodies in `{ ... }`.
* **Using non-constant expressions in `case`:** Writing `case limit:` where `limit` is a mutable `int` variable fails to compile; `case` values must be compile-time constants.
* **Placing `break` inside a `switch` expecting to exit an outer loop:** `break` inside a `switch` exits only the `switch`, not an enclosing `for` or `while` loop.

## Choose the executed cases for the exam

* Expect trace-the-output questions where one or more `break;` statements are intentionally omitted, testing whether you trace fall-through execution accurately.
* Know which types are valid in `switch` (`int`, `char`, `enum`, `bool`) and which are invalid (`float`, `double`, `std::string`).
* Remember that `default:` can appear anywhere inside the `switch` (not just at the bottom) and falls through if it lacks `break;`.
* Spot compile errors caused by duplicate `case` values, non-constant `case` labels, or unbraced initialized variables inside a `case`.

## Check case isolation and the fallback

* `switch` performs multi-way selection on integral and enumeration expressions using compile-time constant `case` labels.
* Execution falls through from one `case` to the next unless stopped by `break`, `return`, or the end of the `switch`.
* `default` handles unmatched values, is optional, and may be placed at any position inside the `switch`.
* Wrap any `case` that declares and initializes local variables in `{ ... }` braces to isolate their scope.
* Use `if / else if` instead of `switch` when testing ranges, floating-point values, or strings.
