---
id: cpe-l-2.2b
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-2.2]
lang: en
title: Loop Control Statements and Nested Loops
summary: Control loop execution with break and continue, manage inner and outer nested loops, prevent off-by-one errors, and reason about loop invariants.
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/cpp/cpp/break-statement-cpp
    title: "break Statement (C++)"
    checked: 2026-12-23
    expect: ["break"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/continue-statement-cpp
    title: "continue Statement (C++)"
    checked: 2026-12-23
    expect: ["continue"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A nested rack scan exits too early

You are writing a seat-allocation routine that scans rows and columns of an auditorium grid to find the first available odd-numbered seat matching a specific product code. Some columns must be skipped immediately, and once a match is found, the search must stop without scanning the rest of the grid. If you misunderstand how `break` and `continue` interact with nested loops, or misjudge loop bounds by one index, your program will either miss valid seats or read past the end of an array.

## Which loop owns break and continue

### The break statement

The `break` statement immediately terminates the innermost enclosing loop (`for`, `while`, or `do-while`) or `switch` statement. Control transfers directly to the first statement after that enclosing construct.

```cpp
for (int i = 0; i < 10; ++i) {
    if (i == 4) {
        break; // exits the loop when i reaches 4
    }
    std::cout << i << " ";
}
// prints: 0 1 2 3
```

When `break` executes, neither the remaining statements in the loop body nor the loop's update expression run.

### The continue statement

The `continue` statement skips the remainder of the current iteration of the innermost enclosing loop and jumps to the next iteration check. Its exact destination depends on the loop type:

* In a `for` loop, `continue` jumps to the `update` expression (`++i`), and then evaluates the `condition`.
* In a `while` or `do-while` loop, `continue` jumps directly to the `condition` check.

Because `while` and `do-while` jump straight to the condition, any loop counter update placed after `continue` inside a `while` body will be skipped, which can easily cause an infinite loop.

| Statement | Scope of effect | Behavior in `for` loop | Behavior in `while` / `do-while` |
| :--- | :--- | :--- | :--- |
| `break` | Innermost loop or `switch` | Exits loop immediately | Exits loop immediately |
| `continue` | Innermost loop only | Runs update clause, then checks condition | Skips rest of body, checks condition |
| `return` | Entire enclosing function | Exits all loops and returns from function | Exits all loops and returns from function |

### Nested loops and controlling inner vs outer loops

A nested loop places one loop inside the body of another. For every single iteration of the outer loop, the inner loop runs to completion (unless interrupted). If an outer loop runs $M$ times and an inner loop runs $N$ times, the inner body executes $M \times N$ times.

Crucially, `break` and `continue` affect only the **innermost** loop in which they appear. Placing `break` inside an inner loop exits only that inner loop; the outer loop continues to its next iteration. To exit both loops cleanly without `goto`, you can:

1. Maintain a boolean flag (`bool found = false;`) and include `!found` in the outer loop's condition.
2. Move the nested loop into a helper function and use `return` when the target is found.

### Off-by-one errors and boundary conditions

An off-by-one error occurs when a loop executes one too many or one too few times. In C++, arrays are zero-indexed, meaning an array of size `N` has valid indices `0` through `N-1`.

* Using `i <= N` instead of `i < N` accesses `arr[N]`, which is out of bounds and causes undefined behavior.
* Using `i < N-1` skips the last valid element `arr[N-1]`.

Using half-open intervals (`for (int i = 0; i < N; ++i)`) makes the iteration count immediately obvious: the loop runs exactly `N` times.

### Loop invariants

A loop invariant is a condition that holds true before the loop begins, remains true after every iteration of the loop body, and helps prove that the loop produces the right result when it terminates. For example, in an array summation loop `for (int i = 0; i < n; ++i) { total += a[i]; }`, the invariant at the start of each iteration is that `total` equals the sum of `a[0]` through `a[i-1]`. When the loop ends at `i == n`, the invariant guarantees `total` holds the sum of all `n` elements.

## Trace skipped slots and subsequent racks

The following program searches a 3-by-4 grid using nested `for` loops. It uses `continue` to skip even columns, `break` to exit the inner loop upon finding `r * c == 3`, and a `found` flag to stop the outer loop as well. It also demonstrates off-by-one-safe traversal of a 4-element array.

```cpp
#include <iostream>

int main() {
    // Print odd pairs (r, c) in a 3x4 grid, stopping when r * c == 3
    bool found = false;
    for (int r = 1; r <= 3 && !found; ++r) {
        for (int c = 1; c <= 4; ++c) {
            if (c % 2 == 0) {
                continue; // skip even columns in the inner loop
            }
            std::cout << "Checking (" << r << ", " << c << ")\n";
            if (r * c == 3) {
                std::cout << "Match found at (" << r << ", " << c << ")\n";
                found = true;
                break; // exits inner loop only; !found exits outer loop
            }
        }
    }

    // Off-by-one safe array traversal: indices 0 to size - 1
    int data[4] = {10, 20, 30, 40};
    int total = 0;
    for (int i = 0; i < 4; ++i) {
        total += data[i];
    }
    std::cout << "Array total: " << total << "\n";

    return 0;
}
```

Compiled with `g++ -std=c++17 -Wall -Wextra`, the output is:

```text
Checking (1, 1)
Checking (1, 3)
Match found at (1, 3)
Array total: 100
```

Walk through the trace:

1. `r` starts at `1` (`1 <= 3 && !false` is `true`). The inner loop starts with `c = 1`.
2. `c = 1` is odd, so `Checking (1, 1)` prints. `1 * 1 == 3` is `false`.
3. `c = 2` is even, so `continue` skips `Checking (1, 2)` and jumps to `++c` (`c = 3`).
4. `c = 3` is odd, so `Checking (1, 3)` prints. `1 * 3 == 3` is `true`, so `Match found at (1, 3)` prints, `found` becomes `true`, and `break` exits the inner loop.
5. Control returns to the outer loop's `++r` (`r = 2`), and the condition `2 <= 3 && !found` evaluates to `false` because `found` is `true`. The outer loop exits without checking rows 2 or 3.
6. The second loop uses `i = 0; i < 4; ++i` to sum indices `0, 1, 2, 3`, producing `100` without reading out of bounds.

## Verify that an inner break leaves the outer loop running

The [Microsoft Learn break reference](https://learn.microsoft.com/en-us/cpp/cpp/break-statement-cpp) explains that break transfers control out of the closest enclosing loop or switch. The [continue reference](https://learn.microsoft.com/en-us/cpp/cpp/continue-statement-cpp) describes the next iteration. Apply both to rows of synthetic equipment statuses.

```cpp
#include <cassert>
#include <iostream>

int main()
{
    constexpr int racks[2][4]{{0, 1, 2, 1}, {1, 0, 1, 2}};
    int visited{0};
    int accepted{0};
    for (const auto& rack : racks) {
        for (int status : rack) {
            ++visited;
            if (status == 0) {
                continue;
            }
            if (status == 2) {
                break;
            }
            ++accepted;
        }
    }
    assert(visited == 7 && accepted == 3);
    std::cout << visited << ' ' << accepted << '\n';
}
```

The first rack visits three statuses and records one accepted item. Its break skips the last status of that rack. The outer loop then visits the second rack, which contributes four visits and two accepted items. Counting visits before testing status preserves evidence even for skipped and terminating items. If the code needs to stop the entire scan, the inner break alone does not provide that outcome. Compare the number of visited racks and accepted positions in a separate test so a premature outer exit cannot appear correct.

## Avoid confusing inner exits with full-loop completion

* **Assuming `break` exits all nested loops:** `break` only exits the innermost loop. Without a flag or `return`, the outer loop keeps running.
* **Skipping the counter update with `continue` in a `while` loop:** If `++i;` appears after `if (cond) continue;` inside a `while` loop, `i` never increments when `cond` is true, causing an infinite loop.
* **Using `continue` inside a `switch` expecting to skip the `switch`:** `continue` only applies to loops, not `switch`. Inside a `switch` nested in a loop, `continue` jumps to the next iteration of the enclosing loop.
* **Off-by-one bounds (`<=` instead of `<`):** Writing `for (int i = 0; i <= 4; ++i)` on a 4-element array accesses `data[4]`, causing undefined behavior.

## Locate loop-control targets for the exam

* Trace nested loops with `break` and `continue` carefully: verify which loop each statement actually controls.
* Watch for `while` loops that use `continue` before updating the loop variable, a classic exam trap for infinite loops.
* Check loop boundary operators (`<` vs `<=`, `>` vs `>=`) and starting values (`0` vs `1`) to calculate exact iteration counts.
* Remember that `break` inside a `switch` statement exits the `switch`, not an outer loop that contains the `switch`.

## Count visits and matching records separately

* `break` exits the innermost enclosing loop or `switch` immediately.
* `continue` skips the rest of the current iteration and jumps to the update clause (`for`) or condition (`while`, `do-while`).
* In nested loops, `break` and `continue` affect only the innermost loop; use a boolean flag or helper function `return` to exit outer loops cleanly.
* Use half-open bounds (`0` to `< N`) to avoid off-by-one errors on zero-indexed arrays.
* A loop invariant describes a property that stays true across every iteration and confirms correctness at termination.
