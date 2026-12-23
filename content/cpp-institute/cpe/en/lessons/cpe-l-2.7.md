---
id: cpe-l-2.7
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-2.7]
lang: en
title: Passing Arguments by Value, Reference, and Pointer
summary: Choose between pass-by-value, pass-by-reference (T& and const T&), and pass-by-pointer (T* and const T*) based on mutability, copy cost, and nullability.
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/cpp/cpp/references-cpp
    title: "References (C++)"
    checked: 2026-12-23
    expect: ["References", "reference"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp
    title: "Functions (C++)"
    checked: 2026-12-23
    expect: ["Functions", "return"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A helper unexpectedly changes its caller's count

You are designing a utility library with four operations: doubling a numeric score without altering the caller's original variable, swapping two integers in place, printing a potentially large `std::string` label without copying it, and optionally resetting a counter only if a valid address is provided. Selecting the right parameter-passing mechanism (`T`, `T&`, `const T&`, `T*`, or `const T*`) controls whether a function can mutate caller data, whether copies are made, and whether "no object" (`nullptr`) is allowed.

## Value, reference, and pointer parameters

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

## Observe the caller state after each call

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

## Compare one copy with two explicit mutation interfaces

The [Microsoft Learn references example](https://learn.microsoft.com/en-us/cpp/cpp/references-cpp) describes a reference as an alias for an object. The [functions reference](https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp) discusses passing parameters by value or reference. Adapt the parameter forms to a sample counter and observe what each call changes.

```cpp
#include <cassert>
#include <iostream>

int add_copy(int value)
{
    return ++value;
}

void add_reference(int& value)
{
    ++value;
}

bool add_pointer(int* value)
{
    if (value == nullptr) {
        return false;
    }
    ++(*value);
    return true;
}

int main()
{
    int count{4};
    assert(add_copy(count) == 5 && count == 4);
    add_reference(count);
    assert(count == 5);
    assert(add_pointer(&count) && count == 6);
    assert(!add_pointer(nullptr));
    assert(count == 6);
    std::cout << count << '\n';
}
```

The copy receives a distinct integer object, so incrementing it leaves the caller's count at four. The reference parameter names the original object and changes it to five. In the pointer case the pointer value itself is copied, but it contains the address of the caller object. Dereferencing it mutates that object. The null case is explicit and returns false before dereferencing. The exact final count is six.

For a converter that returns a new result, pass small scalar inputs by value under this contract. For a required in-place update with a valid object, the reference makes the parameter type explicit. A pointer can represent the absence of an object, but the parameter contract still needs a rule for null. A reader who sees an ampersand in a reference declaration and the address-of operator in a call should distinguish these uses from one another. Verify the count before and after each call, then test the failure case.

```oca-walkthrough
{
  "id": "cpe-l-2-7-flow",
  "platform": "C++ language fundamentals",
  "mode": "flow",
  "title": "Trace caller state under each parameter form",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Pass a copy"
    },
    {
      "id": "step1",
      "label": "Bind a reference"
    },
    {
      "id": "step2",
      "label": "Pass an address"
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
      "label": "Pass a copy",
      "note": "add_copy returns a changed integer and the caller's count stays at four.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Bind a reference",
      "note": "add_reference mutates the caller's integer and raises it to five.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Pass an address",
      "note": "add_pointer dereferences a validated pointer and raises the same integer to six.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Reserve mutation for a clearly named interface

* **Dereferencing a null pointer:** Calling `*ptr = 0;` without checking `if (ptr != nullptr)` causes undefined behavior (typically a crash) when `nullptr` is passed.
* **Passing a literal to a non-const reference:** Calling `swapByReference(10, 20)` fails to compile because a non-const `int&` cannot bind to temporary rvalues.
* **Expecting pass-by-value to mutate caller variables:** Writing `void increment(int x) { ++x; }` leaves the caller's variable unchanged.
* **Confusing `const int* p` with `int* const p`:** `const int* p` (or `int const* p`) means the pointed-to `int` is read-only; `int* const p` means the pointer address itself cannot be reassigned, though `*p` can still be modified.

## Trace argument passing for the exam

* Expect trace-the-output questions mixing value and reference parameters (for example, `void f(int a, int& b)`), asking for the values of variables in `main` after `f` returns.
* Know which calls compile: `const T&` accepts literals (`f(5)`), while `T&` does not.
* Verify pointer syntax at call sites (`&x`) versus reference syntax at call sites (`x`).
* Recognize why `const T&` is preferred over `T` for large read-only objects (avoids copying while protecting against accidental mutation).

## Check caller state and the null case separately

* Pass by value (`T`) copies the argument and leaves the caller's variable unchanged.
* Pass by non-const reference (`T&`) aliases the caller's variable so the function can mutate it without copying, and requires an lvalue.
* Pass by const reference (`const T&`) avoids copying while preventing modification, and accepts both variables and temporaries.
* Pass by pointer (`T*`, `const T*`) passes an address, requires `&` at the call site for variables, and supports `nullptr` for optional arguments.
* Always check `ptr != nullptr` before dereferencing a pointer parameter.
