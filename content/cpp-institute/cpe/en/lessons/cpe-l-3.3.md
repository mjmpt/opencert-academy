---
id: cpe-l-3.3
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids:
  - cpe-3.3
lang: en
title: Declaring and Initializing Pointers and Using nullptr
summary: Master pointer declaration syntax, avoid the multi-variable pointer declaration trap, eliminate uninitialized wild pointers, and use nullptr safely in C++.
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: C++ Institute CPE-20-01 Exam Syllabus
    checked: 2026-12-23
    expect:
      - CPE-20-01
      - Vectors and Pointers
  - url: https://learn.microsoft.com/en-us/cpp/cpp/pointers-cpp
    title: Microsoft Learn Pointers (C++) reference
    checked: 2026-12-23
    expect:
      - Pointers
      - pointer
review:
  expert:
    by: ""
    date: ""
  second:
    by: ""
    date: ""
status: draft
---

## A reading may be absent from an update

In a device driver or configuration manager, a function often needs an optional reference to an object: either a valid target exists, or no target is currently attached. A plain C++ reference (`int&`) cannot represent "no object" because a reference must always bind to a valid variable at initialization. A pointer, by contrast, is a variable that stores a memory address and can also hold a special null value indicating that it points to nothing.

If you declare a pointer without initializing it, or if you misread C++ declaration syntax when declaring two variables on one line, your program can silently corrupt memory or fail to compile. The CPE-20-01 exam tests pointer declaration syntax, the difference between `nullptr`, `NULL`, and `0`, and how to guard against null pointers before dereferencing.

## Pointer declarations, addresses, and nullptr

### Pointer declaration syntax

A pointer variable stores the memory address of an object of a specific type. You declare a pointer by placing an asterisk (`*`) between the base type and the variable name:

```cpp
int* ptr = nullptr;
double *rate = nullptr;
```

Both `int* ptr` and `int *ptr` declare `ptr` as a pointer to `int`. Whitespace around `*` does not change the type. However, placing `*` next to the type (`int* ptr`) can create a subtle visual trap when declaring multiple variables in a single statement.

### The multi-variable declaration trap

In C++ grammar, the `*` modifier binds to the individual declarator (variable name), not to the base type on the left. Consider this line:

```cpp
int* p1, p2;
```

Many beginners assume both `p1` and `p2` are pointers to `int`. In reality, `p1` has type `int*`, while `p2` has type `int` (a plain integer, not a pointer). To declare two pointers on one line, you must repeat the asterisk before each name: `int *p1 = nullptr, *p2 = nullptr;`. Even better, declare one pointer per line so the intent is unmistakable and every pointer can be initialized clearly.

### Uninitialized (wild) pointers

A local pointer declared without an initializer, such as `int* wild;`, contains an indeterminate garbage address left on the stack. Such a pointer is called a **wild pointer** or uninitialized pointer. Because it does not equal `nullptr`, a check like `if (wild != nullptr)` will evaluate to `true` even though `wild` does not point to any valid object. Dereferencing a wild pointer causes undefined behavior.

Always initialize every pointer at the point of declaration: either to the address of an existing object (`int* p = &value;`), to dynamically allocated memory, or to `nullptr`.

### `nullptr` versus `NULL` and `0`

Prior to C++11, programmers represented a null pointer using the integer literal `0` or the macro `NULL` (usually defined as `0` or `0L`). That caused ambiguity when a function was overloaded for both an integer and a pointer:

- Passing `0` or `NULL` to overloaded functions `void inspect(int)` and `void inspect(int*)` calls `inspect(int)`, or produces an ambiguous call error if `NULL` is `0L` and multiple integer/pointer overloads exist.
- `nullptr` (introduced in C++11) is a keyword of type `std::nullptr_t`. It implicitly converts to any pointer type (`int*`, `double*`, `void*`, class pointers) and to `bool` (`false`), but it does **not** convert to `int`. Therefore, `inspect(nullptr)` unambiguously selects `inspect(int*)`.

### Checking pointers before use

Before dereferencing a pointer that might be null, always test it explicitly with `if (p != nullptr)` or the concise boolean condition `if (p)`. Both evaluate to `true` when `p` holds a non-null address and `false` when `p` is `nullptr`. Note that checking `if (p != nullptr)` only protects against null pointers; it cannot detect a wild (uninitialized) pointer or a dangling pointer whose target has already been destroyed.

### Comparison of null pointer representations

| Representation | C++ type | Converts to `int`? | Overload resolution for `f(int)` vs `f(int*)` | Recommended in modern C++? |
| :--- | :--- | :--- | :--- | :--- |
| `nullptr` | `std::nullptr_t` | No | Calls `f(int*)` unambiguously | Yes (always prefer) |
| `0` | `int` | Yes (it is `int`) | Calls `f(int)` | No (legacy style) |
| `NULL` | Implementation macro (`0` or `0L`) | Yes | Calls `f(int)` or ambiguous | No (legacy C macro) |

## Link a non-owning pointer to a live value

Let us trace a program that demonstrates proper pointer initialization, proves the `int* a, b;` declaration trap using `std::is_pointer_v`, compares `inspect(0)` against `inspect(nullptr)`, and guards dereferencing with `if (ptr != nullptr)`.

1. Define two overloads: `inspect(int)` and `inspect(int*)`.
2. Declare `reading = 42`, `p1 = &reading`, and `p2 = nullptr`.
3. Declare `int* a = &reading, b = 10;` and print `std::is_pointer_v<decltype(a)>` and `std::is_pointer_v<decltype(b)>` to verify their actual types.
4. Call `inspect(0)`, `inspect(nullptr)`, `inspect(p1)`, and `inspect(p2)` to observe overload selection and null-check behavior.

```cpp
#include <iostream>
#include <type_traits>

void inspect(int value) {
    std::cout << "inspect(int): " << value << '\n';
}

void inspect(int* ptr) {
    if (ptr != nullptr) {
        std::cout << "inspect(int*): valid value = " << *ptr << '\n';
    } else {
        std::cout << "inspect(int*): null pointer\n";
    }
}

int main() {
    int reading = 42;
    int* p1 = &reading;
    int* p2 = nullptr;

    // Declaration trap: a is int*, but b is plain int
    int* a = &reading, b = 10;
    std::cout << "a is pointer: " << std::boolalpha << std::is_pointer_v<decltype(a)> << '\n';
    std::cout << "b is pointer: " << std::boolalpha << std::is_pointer_v<decltype(b)> << '\n';

    inspect(0);
    inspect(nullptr);
    inspect(p1);
    inspect(p2);
    return 0;
}
```

Compiling with `g++ -std=c++17 -Wall -Wextra` and running produces:

```text
a is pointer: true
b is pointer: false
inspect(int): 0
inspect(int*): null pointer
inspect(int*): valid value = 42
inspect(int*): null pointer
```

Look closely at the output: `a` is a pointer (`true`), while `b` on the same line is a plain `int` (`false`). Furthermore, `inspect(0)` resolved to `inspect(int)`, whereas `inspect(nullptr)` resolved to `inspect(int*)` and safely hit the `else` branch because `ptr != nullptr` was `false`.

## Distinguish an absent reading from a zero reading

The [Microsoft Learn nullptr reference](https://learn.microsoft.com/en-us/cpp/cpp/nullptr) describes a null pointer constant and how it converts to a pointer type. Apply that distinction to an optional reading sent to a report.

```cpp
#include <cassert>
#include <iostream>

int main()
{
    int inspected{0};
    const int* reading = nullptr;
    assert(reading == nullptr);
    reading = &inspected;
    assert(reading != nullptr);
    assert(*reading == 0);
    inspected = 4;
    assert(*reading == 4);
    std::cout << *reading << '\n';
}
```

The pointer starts with a known null value. Assigning the address of the live variable changes presence without copying its integer. The integer itself can be zero, and this zero reading is distinct from a missing pointer. The const in the pointer declaration prevents writing through that pointer. The original variable can still be updated by its owner, so the final read displays four. Observe the pointer and the numeric field separately when testing an absent fixture. Checking only the dereferenced result has no meaning in the absent case.

## Initialize pointer variables before testing them

- **Assuming `int* p1, p2;` declares two pointers:** Only `p1` is `int*`; `p2` is a plain `int`. Always put one declaration per line or repeat `*` on each variable (`int *p1, *p2;`).
- **Leaving local pointers uninitialized:** `int* p;` does not initialize `p` to `nullptr`. It holds garbage, passes `if (p != nullptr)`, and causes undefined behavior if dereferenced.
- **Using `NULL` or `0` instead of `nullptr`:** `0` and `NULL` have integer types, which can silently call an `int` overload instead of a pointer overload.
- **Assigning an incompatible pointer type without a cast:** An `int*` cannot point directly to a `double` variable (`int* p = &my_double;` is a compile error) because C++ pointers are strongly typed.
- **Treating `if (p != nullptr)` as a guarantee that `p` is valid:** A pointer can be non-null and still invalid if it is uninitialized or points to memory that has already been freed or gone out of scope.

## Recognize pointer declarations for the exam

- Expect questions testing `int* a, b;` where `b` is an `int`, not an `int*`.
- Know why `nullptr` (type `std::nullptr_t`) is superior to `0` and `NULL` in function overload resolution and template code.
- Remember that an uninitialized local pointer has an indeterminate value, not `nullptr`.
- Be able to trace `if (p != nullptr)` and `if (p)` conditionals and recognize when `p` is safely guarded versus when dereferencing occurs unconditionally.

## Check that presence and value are separate states

- A pointer stores a memory address (or `nullptr`) and is declared with `*` bound to each variable name.
- In `int* p1, p2;`, `p1` is `int*` and `p2` is `int`; declare one pointer per line to avoid mistakes.
- Never leave a pointer uninitialized; initialize it to a valid address or `nullptr`.
- Prefer `nullptr` over `0` or `NULL` because `nullptr` has type `std::nullptr_t` and never matches integer overloads.
- Check `if (p != nullptr)` before dereferencing any pointer that may be null.
