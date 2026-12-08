---
id: cpe-l-2.7
exam: cpe
exam_version: "exam version CPE-20-01 (Active). Syllabus date not stated."
objective_ids: [cpe-2.7]
lang: en
title: Passing Arguments by Value, Reference, and Pointer
summary: Choose between pass-by-value, pass-by-reference (T& and const T&), and pass-by-pointer (T* and const T*) based on mutability, copy cost, and nullability.
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/cpp/cpp/references-cpp
    title: "References (C++)"
    checked: 2026-12-08
    expect: ["References", "reference"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp
    title: "Functions (C++)"
    checked: 2026-12-08
    expect: ["Functions", "return"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

You are designing a utility library with four operations: doubling a numeric score without altering the caller's original variable, swapping two integers in place, printing a potentially large `std::string` label without copying it, and optionally resetting a counter only if a valid address is provided. Selecting the right parameter-passing mechanism (`T`, `T&`, `const T&`, `T*`, or `const T*`) controls whether a function can mutate caller data, whether copies are made, and whether "no object" (`nullptr`) is allowed.

## What you need to know

### Pass by value (T)

When a parameter is declared by value (`int x`), the function receives an independent **copy** of the caller's argument. Any modifications made to `x` inside the function affect only the local copy; the caller's original variable remains untouched.

* **Best for:** Small built-in types (`int`, `double`, `char`, `bool`) when the function does not need to modify the caller's variable.
* **Drawback:** Copying large objects (such as large `std::string` or `std::vector` values) on every call wastes time and memory.

### Pass by reference (T& and const T&)

A reference parameter (`int& ref`) binds directly as an alias to the caller's argument without copying it.

* **Non-const reference (`T&`):** Allows the function to read and **modify** the caller's variable directly (for example, `void swapByReference(int& a, int& b)`). A `T&` parameter requires an lvalue (an addressable variable) and cannot bind to a literal like `5` or a temporary expression.
* **Const reference (`const T&`):** Avoids copying large objects while guaranteeing the function **cannot modify** the argument. Because it promises not to mutate, `const T&` can bind to variables, literals, and temporary objects.

References cannot be null and cannot be reseated to refer to a different object after initialization.

### Pass by pointer (T* and const T*)

A pointer parameter (`int* ptr`) receives a copy of a memory address. Inside the function, dereferencing `*ptr` accesses the caller's object.

* **Non-const pointer (`T*`):** Can modify the caller's object via `*ptr = 0;` **and** can accept `nullptr` to represent an optional or absent object. Always check `if (ptr != nullptr)` before dereferencing.
* **Const pointer-to-const (`const T*`):** Can read `*ptr` and accept `nullptr`, while preventing modification of the pointed-to value.

At the call site, passing a variable to a pointer parameter requires the address-of operator (`&counter`).

| Mechanism | Copies object? | Modifies caller? | Accepts `nullptr`? | Accepts literals/temporaries? |
| :--- | :--- | :--- | :--- | :--- |
| `T` (by value) | Yes | No | No | Yes |
| `T&` (reference) | No | Yes | No | No |
| `const T&` (const ref) | No | No | No | Yes |
| `T*` (pointer) | No (copies address) | Yes (via `*ptr`) | Yes | No |
| `const T*` (ptr to const) | No (copies address) | No | Yes | No |

### When to use each mechanism

Follow this practical rule of thumb in modern C++:
1. Use **pass by value (`T`)** for small, cheap-to-copy types when you do not want to mutate the caller's variable.
2. Use **const reference (`const T&`)** for larger objects (like `std::string` or structs) that the function only needs to read.
3. Use **non-const reference (`T&`)** when the function must mutate the caller's variable and an object is always required.
4. Use **pointer (`T*` or `const T*`)** when passing "nothing" (`nullptr`) is a meaningful option.

## How it works in practice

The following program demonstrates all five parameter styles in action and shows how each affects the caller's variables.

```cpp
#include <iostream>
#include <string>

int doubleByValue(int x) {
    x *= 2;
    return x;
}

void swapByReference(int& a, int& b) {
    int temp = a;
    a = b;
    b = temp;
}

void printLabel(const std::string& label) {
    std::cout << "Label: " << label << "\n";
}

void resetIfPresent(int* ptr) {
    if (ptr != nullptr) {
        *ptr = 0;
    }
}

void inspectPointer(const int* ptr) {
    if (ptr != nullptr) {
        std::cout << "Pointer value: " << *ptr << "\n";
    } else {
        std::cout << "Pointer is null\n";
    }
}

int main() {
    int score = 25;
    int doubled = doubleByValue(score);
    std::cout << "After value call: score=" << score << ", doubled=" << doubled << "\n";

    int first = 10, second = 99;
    swapByReference(first, second);
    std::cout << "After swap: first=" << first << ", second=" << second << "\n";

    std::string tag = "Sensor-A";
    printLabel(tag);

    int counter = 7;
    inspectPointer(&counter);
    resetIfPresent(&counter);
    inspectPointer(&counter);
    resetIfPresent(nullptr);
    inspectPointer(nullptr);

    return 0;
}
```

Compiled with `g++ -std=c++17 -Wall -Wextra`, the output is:

```text
After value call: score=25, doubled=50
After swap: first=99, second=10
Label: Sensor-A
Pointer value: 7
Pointer value: 0
Pointer is null
```

Trace each call:

1. `doubleByValue(score)` copies `25` into `x`. Modifying `x *= 2` produces `50`, which is returned into `doubled`, while `score` stays `25`.
2. `swapByReference(first, second)` binds `a` to `first` and `b` to `second`. Swapping `a` and `b` directly exchanges `first` (`99`) and `second` (`10`).
3. `printLabel(tag)` binds `label` as a `const std::string&` to `tag`, printing `Sensor-A` with zero string copying.
4. `inspectPointer(&counter)` receives the address of `counter`, checks `ptr != nullptr`, and prints `7`. `resetIfPresent(&counter)` sets `*ptr = 0`, mutating `counter` to `0`.
5. `resetIfPresent(nullptr)` and `inspectPointer(nullptr)` handle `nullptr` safely without dereferencing.

## Common pitfalls

* **Dereferencing a null pointer:** Calling `*ptr = 0;` without checking `if (ptr != nullptr)` causes undefined behavior (typically a crash) when `nullptr` is passed.
* **Passing a literal to a non-const reference:** Calling `swapByReference(10, 20)` fails to compile because a non-const `int&` cannot bind to temporary rvalues.
* **Expecting pass-by-value to mutate caller variables:** Writing `void increment(int x) { ++x; }` leaves the caller's variable unchanged.
* **Confusing `const int* p` with `int* const p`:** `const int* p` (or `int const* p`) means the pointed-to `int` is read-only; `int* const p` means the pointer address itself cannot be reassigned, though `*p` can still be modified.

## Exam focus

* Expect trace-the-output questions mixing value and reference parameters (for example, `void f(int a, int& b)`), asking for the values of variables in `main` after `f` returns.
* Know which calls compile: `const T&` accepts literals (`f(5)`), while `T&` does not.
* Verify pointer syntax at call sites (`&x`) versus reference syntax at call sites (`x`).
* Recognize why `const T&` is preferred over `T` for large read-only objects (avoids copying while protecting against accidental mutation).

## Summary

* Pass by value (`T`) copies the argument and leaves the caller's variable unchanged.
* Pass by non-const reference (`T&`) aliases the caller's variable so the function can mutate it without copying, and requires an lvalue.
* Pass by const reference (`const T&`) avoids copying while preventing modification, and accepts both variables and temporaries.
* Pass by pointer (`T*`, `const T*`) passes an address, requires `&` at the call site for variables, and supports `nullptr` for optional arguments.
* Always check `ptr != nullptr` before dereferencing a pointer parameter.
