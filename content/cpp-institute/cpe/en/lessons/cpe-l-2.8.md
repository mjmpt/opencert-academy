---
id: cpe-l-2.8
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-2.8]
lang: en
title: Basic Recursion and Call Stack Mechanics
summary: Solve problems with recursion in C++ using base cases and recursive steps, trace call stack frames, recognize stack overflow risk, and compare recursion with iteration.
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp
    title: "Functions (C++)"
    checked: 2026-12-23
    expect: ["Functions", "return"]
  - url: https://cppinstitute.org/cpe
    title: "C++ Institute CPE-20-01 Certification"
    checked: 2026-12-23
    expect: ["CPE-20-01", "Flow Control and Functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A helper recurses without reaching its base case

You are implementing mathematical utilities for a combinatorics tool: computing factorials (`n!`), summing integers from `1` to `n`, and generating Fibonacci numbers. Many mathematical definitions are expressed naturally in terms of smaller instances of themselves. Writing these as recursive functions in C++ is concise and readable, provided every recursive function has a reachable base case and stays well within the limits of the call stack.

## Recursive calls, base cases, and returned results

### Base case and recursive step

**Recursion** occurs when a function calls itself directly or indirectly. Every valid recursive function has two essential parts:

1. **Base case:** A simple condition that returns a result directly **without** making another recursive call. It stops the recursion.
2. **Recursive step:** A call to the same function with a **smaller or simpler input** that moves closer to the base case.

For example, factorial is defined as `factorial(n) = n * factorial(n-1)` with base case `factorial(0) = factorial(1) = 1`:

```cpp
int factorialRecursive(int n) {
    if (n <= 1) {
        return 1; // base case
    }
    return n * factorialRecursive(n-1); // recursive step
}
```

### How call stack frames work

Every time a function is called (including a recursive self-call), the runtime allocates a **stack frame** on the call stack. Each stack frame stores its own independent copy of:
* The function's parameters (such as `n`)
* Any local variables declared inside that call
* The return address (where execution resumes when the call finishes)

Because each call gets its own frame, `n` in `factorialRecursive(5)` is completely separate from `n` in `factorialRecursive(4)`. When `factorialRecursive(1)` hits the base case and returns `1`, its frame is popped off the stack, and control returns to `factorialRecursive(2)`, which computes `2 * 1` and returns `2`, unwinding frame by frame back to `factorialRecursive(5)`.

### Stack overflow risk

The call stack has a fixed, finite size (often a few megabytes). If a recursive function lacks a base case, has a recursive step that does not progress toward the base case (for example, calling `factorial(n)` instead of `factorial(n-1)`), or recurses too deeply (such as `sumTo(1000000)`), the stack runs out of space and crashes the program with a **stack overflow**.

### Recursion versus iteration

Any problem that can be solved with recursion can also be solved with an iterative loop (`for` or `while`), and vice versa. Choosing between them involves clear trade-offs:

| Aspect | Recursion | Iteration (`for` / `while`) |
| :--- | :--- | :--- |
| Memory usage | $O(\text{depth})$ stack frames | $O(1)$ constant stack space |
| Speed | Function call overhead per step | Faster; no repeated call/return overhead |
| Stack overflow risk | Yes, if depth is large or base case is missed | None from call depth |
| Code clarity | Very clean for trees, divide-and-conquer, math | Very clean for linear counting and accumulation |

Naive recursion can also repeat work unnecessarily. For example, naive `fibonacci(n)` makes two recursive calls (`fibonacci(n-1) + fibonacci(n-2)`), recomputing the same subproblems exponentially many times, whereas an iterative loop computes `fibonacci(n)` in linear time.

## Trace a small recursive countdown

The following program implements recursive `factorialRecursive`, iterative `factorialIterative`, recursive `sumTo`, and recursive `fibonacci`.

```cpp
#include <iostream>

int factorialRecursive(int n) {
    if (n <= 1) {
        return 1; // base case
    }
    return n * factorialRecursive(n-1); // recursive step
}

int factorialIterative(int n) {
    int result = 1;
    for (int i = 2; i <= n; ++i) {
        result *= i;
    }
    return result;
}

int sumTo(int n) {
    if (n <= 0) {
        return 0;
    }
    return n + sumTo(n-1);
}

int fibonacci(int n) {
    if (n <= 1) {
        return n;
    }
    return fibonacci(n-1) + fibonacci(n-2);
}

int main() {
    std::cout << "5! (recursive): " << factorialRecursive(5) << "\n";
    std::cout << "5! (iterative): " << factorialIterative(5) << "\n";
    std::cout << "Sum 1..6: " << sumTo(6) << "\n";
    std::cout << "Fibonacci(6): " << fibonacci(6) << "\n";
    return 0;
}
```

Compiled with `g++ -std=c++17 -Wall -Wextra`, the output is:

```text
5! (recursive): 120
5! (iterative): 120
Sum 1..6: 21
Fibonacci(6): 8
```

Trace `factorialRecursive(5)` down and back up the call stack:

1. `factorialRecursive(5)` suspends while waiting for `factorialRecursive(4)`, which suspends for `3`, `2`, and `1`. Five stack frames are active at the deepest point.
2. `factorialRecursive(1)` hits `n <= 1` and returns `1`.
3. `factorialRecursive(2)` computes `2 * 1 = 2` and returns `2`.
4. `factorialRecursive(3)` computes `3 * 2 = 6` and returns `6`.
5. `factorialRecursive(4)` computes `4 * 6 = 24` and returns `24`.
6. `factorialRecursive(5)` computes `5 * 24 = 120` and returns `120` to `main`.
7. Meanwhile, `factorialIterative(5)` computes the same `120` using a single stack frame and a `for` loop, and `sumTo(6)` unwinds `6 + 5 + 4 + 3 + 2 + 1 + 0 = 21`. `fibonacci(6)` returns `8` (from the sequence `0, 1, 1, 2, 3, 5, 8`).

## Trace the recursive sum of a short prefix

The [Microsoft Learn functions reference](https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp) documents ordinary C++ call and return behavior. The [C++ Institute syllabus](https://cppinstitute.org/cpe) includes basic recursive strategies. The sample assumes a small nonnegative upper value and adds the integer prefix while making the base case visible.

```cpp
#include <cassert>
#include <iostream>

int count_prefix(int value)
{
    if (value <= 0) {
        return 0;
    }
    return value + count_prefix(value - 1);
}

int main()
{
    assert(count_prefix(0) == 0);
    assert(count_prefix(1) == 1);
    assert(count_prefix(3) == 6);
    std::cout << count_prefix(3) << '\n';
}
```

Calling with three requires a result from the call with two, which in turn needs the result from the call with one. The next call reaches zero and returns without another call. The outstanding additions then return one, three, and six. The zero fixture tests immediate termination and the one fixture tests a call whose next visit is the base case. The larger fixture distinguishes the accumulation rule from a function that always stops successfully but loses a returning value.

The stopping condition also handles negative inputs by returning zero in this teaching example. A production caller could instead reject negative numbers based on its file contract. The positive branch reduces the integer by one as a concrete progress measure. If the recursive parameter is unchanged, the stopping condition is never approached in that branch. A recursion example with small counts teaches the order of local frames. It does not imply a bound that is valid for arbitrary inputs or toolchains. Prefer an iterative approach when a large input could demand a very deep call chain, and check the arithmetic range independently.

```oca-walkthrough
{
  "id": "cpe-l-2-8-flow",
  "platform": "C++ language fundamentals",
  "mode": "flow",
  "title": "Follow a small recursive sum",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Call the next smaller input"
    },
    {
      "id": "step1",
      "label": "Return from the base case"
    },
    {
      "id": "step2",
      "label": "Compose the earlier results"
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
      "label": "Call the next smaller input",
      "note": "The call with three waits for two, then one, then the base case zero.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Return from the base case",
      "note": "The argument zero returns zero without another call.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Compose the earlier results",
      "note": "The waiting calls produce one, then three, then six.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Verify progress before using recursive code on larger data

* **Omitting or never reaching the base case:** Forgetting `if (n <= 1) return 1;` or passing negative input to `if (n == 0)` causes infinite recursion until a stack overflow occurs.
* **Not progressing toward the base case:** Writing `return n * factorial(n);` or `factorial(n--)` (post-decrement passes the un-decremented `n`). causes infinite recursion. Always use `n-1`.
* **Using naive double recursion for large inputs:** `fibonacci(50)` with naive recursion performs billions of calls; use iteration or memoization for large `n`.
* **Forgetting `return` on the recursive step:** Writing `factorial(n-1);` without `return` in a non-void function causes undefined behavior.

## Read stack frames and returned values for the exam

* Expect trace questions on small recursive functions (`f(4)` or `f(5)`), including functions that print **before** vs **after** the recursive call (which reverses the print order during stack unwinding).
* Watch for post-decrement traps like `f(n--)` in a recursive call: `n--` passes the original `n` before decrementing, causing infinite recursion.
* Know the two mandatory components of recursion (base case and recursive step progressing toward it) and what happens when either is missing (stack overflow).
* Recognize when iteration is preferable to recursion (deep linear loops, performance-critical code, or avoiding stack overflow).

## Exercise zero, one, and a short chain

* A recursive function solves a problem by calling itself on smaller inputs until reaching a base case.
* Each recursive call allocates a new call stack frame with its own parameters, local variables, and return address.
* Missing a base case or failing to progress toward it leads to infinite recursion and a stack overflow.
* Iteration uses constant stack space and avoids call overhead, while recursion shines on naturally self-similar problems.
* Always use `n-1` (never `n--`) when passing a decremented value to a recursive call.
