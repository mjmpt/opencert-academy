---
id: cpe-l-2.2
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-2.2]
lang: en
title: Loop Constructs with while, do-while, and for
summary: Repeat code blocks in C++ using while, do-while, for, and range-based for loops, and distinguish entry-controlled from exit-controlled iteration.
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/cpp/cpp/iteration-statements-cpp
    title: "Iteration Statements (C++)"
    checked: 2026-12-23
    expect: ["while", "for", "do"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/for-statement-cpp
    title: "for Statement (C++)"
    checked: 2026-12-23
    expect: ["for"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A retry path reads the first item twice

You are building a telemetry collector that polls a battery management module. Some tasks require a fixed number of samples, such as summing the first five calibration readings. Other tasks must keep halving a voltage threshold until it drops below a safe limit, or prompt a user at least once before checking whether to retry. Choosing the right C++ loop construct keeps your iteration logic concise, predictable, and free of accidental infinite loops.

## Loop entry conditions and iteration updates

### Entry-controlled loops: while and for

An entry-controlled loop evaluates its continuation condition before executing the loop body. If the condition is `false` on the very first check, the body executes zero times.

The `while` loop is the simplest entry-controlled loop:

```cpp
while (condition) {
    // loop body
}
```

Use `while` when you do not know in advance how many iterations will be needed and the termination depends on a changing state inside the body.

The `for` loop is also entry-controlled, but it packs initialization, condition checking, and iteration update into a single header separated by semicolons:

```cpp
for (initialization; condition; update) {
    // loop body
}
```

Execution follows a strict four-step cycle:
1. The `initialization` runs once before the loop starts. Variables declared here (such as `int i = 0`) are scoped to the `for` loop.
2. The `condition` is tested. If `false`, the loop terminates immediately.
3. The loop body executes.
4. The `update` expression runs, and control returns to step 2.

Any of the three clauses in a `for` header may be omitted, though both semicolons must remain.

### Exit-controlled loop: do-while

An exit-controlled loop executes its body first and evaluates the condition afterward. In C++, `do-while` is the only exit-controlled loop:

```cpp
do {
    // loop body
} while (condition);
```

Because the condition sits at the bottom, the body of a `do-while` loop is guaranteed to execute at least once, even if `condition` is `false` initially. Notice that `do-while` requires a trailing semicolon `;` after the closing parenthesis of `while (condition);`.

| Loop type | Evaluation timing | Minimum executions | Typical use case |
| :--- | :--- | :--- | :--- |
| `for` | Entry-controlled (top) | 0 | Known iteration counts or index traversal |
| `while` | Entry-controlled (top) | 0 | Unknown count driven by state or input |
| `do-while` | Exit-controlled (bottom) | 1 | Menus, retries, or validation needing 1+ pass |
| Range-based `for` | Entry-controlled (top) | 0 | Iterating every element of an array or container |

### Range-based for loops

Introduced in C++11, the range-based `for` loop provides a clean way to iterate over every element in a fixed-size array or standard container without managing index variables manually:

```cpp
for (element_declaration : range_expression) {
    // use element
}
```

By value (`for (int r : readings)`), each element is copied into `r`, so modifying `r` does not affect the original array. If you want to avoid copying large objects or modify elements in place, use a reference (`for (int& r : readings)` or `for (const auto& r : readings)`).

### Infinite loops and termination

An infinite loop occurs when the loop condition never becomes `false`. Sometimes this is intentional, such as an event loop written as `while (true)` or `for (;;)` that exits via `break` or `return`. More often, an infinite loop is a bug caused by forgetting to update the loop control variable inside a `while` loop, or by using a condition that can never be falsified (for example, decrementing an `unsigned int` past `0`, which wraps around to a huge positive number).

## Compare while, do-while, and for on known data

The following program demonstrates all four loop forms side by side: a `for` loop for summing `1..5`, a `while` loop for halving a level, a `do-while` loop that executes once despite a false condition, and a range-based `for` loop over an array.

```cpp
#include <iostream>

int main() {
    // 1. Entry-controlled for loop
    int sum = 0;
    for (int i = 1; i <= 5; ++i) {
        sum += i;
    }
    std::cout << "For loop sum (1..5): " << sum << "\n";

    // 2. Entry-controlled while loop
    int level = 16;
    int steps = 0;
    while (level > 2) {
        level /= 2;
        ++steps;
    }
    std::cout << "While loop steps: " << steps << ", final level: " << level << "\n";

    // 3. Exit-controlled do-while loop (runs once even though condition is false)
    int attempts = 0;
    int target = 10;
    do {
        ++attempts;
    } while (target < 5);
    std::cout << "Do-while attempts: " << attempts << "\n";

    // 4. Range-based for loop over an array
    int readings[] = {21, 24, 19, 25};
    std::cout << "Readings:";
    for (int r : readings) {
        std::cout << " " << r;
    }
    std::cout << "\n";

    return 0;
}
```

Compiled with `g++ -std=c++17 -Wall -Wextra`, the output is:

```text
For loop sum (1..5): 15
While loop steps: 3, final level: 2
Do-while attempts: 1
Readings: 21 24 19 25
```

Step through each loop:

1. The `for` loop initializes `i = 1`, checks `i <= 5`, adds `i` to `sum`, and increments `i`. After `i = 5` is added (`sum = 15`), `++i` makes `i = 6`, `6 <= 5` is `false`, and the loop ends. `i` is out of scope outside the loop.
2. The `while` loop starts with `level = 16`. It halves `level` to `8`, `4`, and `2` across three iterations (`steps = 3`). On the fourth check, `2 > 2` is `false`, so the loop stops.
3. In the `do-while` loop, `target` is `10`, so `target < 5` is already `false`. Because the condition is checked at the bottom, `++attempts` still runs once, leaving `attempts == 1`.
4. The range-based `for` loop visits each of the four elements in `readings` in order and prints them separated by spaces.

## Check whether the first pass must occur

The [Microsoft Learn iteration statements reference](https://learn.microsoft.com/en-us/cpp/cpp/iteration-statements-cpp) compares the loop forms. Its [do-while example](https://learn.microsoft.com/en-us/cpp/cpp/do-while-statement-cpp) places the condition at the end of the body. The training probe intentionally starts with a false condition.

```cpp
#include <cassert>
#include <iostream>

int main()
{
    int free_slots{0};
    int before{0};
    while (free_slots > 0) {
        ++before;
        --free_slots;
    }

    int after{0};
    do {
        ++after;
    } while (free_slots > 0);

    int total{0};
    for (int step = 0; step < 3; ++step) {
        total += step;
    }
    assert(before == 0 && after == 1 && total == 3);
    std::cout << before << ' ' << after << ' ' << total << '\n';
}
```

The while header tests the current condition before the body, which makes the first count zero. The do-while body runs once before reaching the false condition, which makes the second count one. The counted for loop visits step values zero, one, and two. It never uses the exclusive boundary of three as an item. The final output is `0 1 3`. Count checks performed before and after the body separately when migrating a probe from one loop form to another, because equal results for nonempty input can hide an extra pass on empty input.

## Check initialization, range, and termination

* **Missing the semicolon after `do-while`:** Writing `while (cond)` at the end of a `do-while` without `;` causes a syntax error.
* **Accidental semicolon after `for` or `while`:** Writing `while (x < 10); { ++x; }` creates an empty loop body. If `x < 10` is `true`, the program hangs in an infinite loop because `++x` never executes.
* **Forgetting to update the control variable in `while`:** Unlike `for`, `while` has no dedicated update clause. Forgetting `++i` inside the body creates an infinite loop.
* **Referencing a `for`-header variable outside the loop:** A variable declared in `for (int i = 0; ...)` exists only inside the loop. Using `i` after the closing brace fails to compile unless `i` was declared before the loop.
* **Using an unsigned counter that counts down to `>= 0`:** An `unsigned int` can never be negative, so `for (unsigned i = 3; i >= 0; --i)` wraps around after `0` and loops indefinitely.

## Trace loop execution for the exam

* Be prepared to count exact iteration counts, especially for `do-while` loops whose initial condition is `false` (always 1 execution) versus `while` or `for` loops (0 executions).
* Know that `for (;;)` is valid C++ and creates an infinite loop equivalent to `while (true)`.
* Trace `for` loop execution order carefully: `update` happens after the body and before the next `condition` check, and pre-increment vs post-increment in the update expression (`++i` vs `i++`) produces the same loop count when the result is discarded.
* Remember that modifying the loop variable by value in a range-based `for` (`for (int x : arr)`) does not modify the array elements; a reference (`int& x`) is required to mutate them.

## Match the loop choice to the required first visit

* `while` and `for` are entry-controlled loops that check their condition before each iteration and may execute zero times.
* `do-while` is an exit-controlled loop that executes its body at least once before checking its condition and ends with a semicolon.
* A `for` header groups initialization, condition, and update; variables declared in the initialization clause are scoped to the loop.
* Range-based `for` loops iterate cleanly over arrays and containers without manual index tracking.
* Infinite loops can be written intentionally (`while (true)`, `for (;;)`) or arise accidentally from missing updates, stray semicolons, or unsigned underflow.
