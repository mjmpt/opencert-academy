---
id: cpe-l-3.4
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids:
  - cpe-3.4
lang: en
title: Dereferencing Pointers and Using the Address-Of Operator
summary: Learn how the address-of (&) and indirection (*) operators work together, how to read and mutate data through pointers, and how pointer arithmetic navigates arrays.
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: C++ Institute CPE-20-01 Exam Syllabus
    checked: 2026-12-23
    expect:
      - CPE-20-01
      - Vectors and Pointers
  - url: https://learn.microsoft.com/en-us/cpp/cpp/indirection-operator-star
    title: Microsoft Learn Indirection Operator (*) reference
    checked: 2026-12-23
    expect:
      - Indirection
      - pointer
  - url: https://learn.microsoft.com/en-us/cpp/cpp/address-of-operator-amp
    title: Microsoft Learn Address-of Operator (&) reference
    checked: 2026-12-23
    expect:
      - Address-of
review:
  expert:
    by: ""
    date: ""
  second:
    by: ""
    date: ""
status: draft
---

## A report helper should update only a selected field

Suppose you are writing a helper function that needs to update a caller's counter variable in place, or scan through a fixed buffer of sensor samples using a moving cursor. To inspect where a variable lives in memory, you need the address-of operator (`&`). To read or modify the value stored at that address, you need the indirection (dereference) operator (`*`).

Because C++ uses the symbols `&` and `*` in both declarations and expressions, beginners frequently confuse what each symbol means in context. On the CPE-20-01 exam, you will be asked to trace expressions involving `&x`, `*p`, pointer updates like `*p = 10`, pointer arithmetic on arrays, and the consequences of dereferencing `nullptr`.

## Address-of, indirection, and valid object lifetimes

### The address-of operator (`&`)

When applied as a unary prefix operator to an lvalue variable `x`, `&x` yields a pointer containing the memory address of `x`. If `x` has type `T`, then `&x` has type `T*` (or `const T*` if `x` is `const`).

Do not confuse the unary address-of operator in an expression (`int* p = &x;`) with the reference declarator in a type (`int& ref = x;`):

- In `int& ref = x;`, `&` is part of the declaration type and creates an alias `ref` for `x`.
- In `int* p = &x;`, `&x` is an expression that computes the address of `x` and stores it in `p`.

You can only take the address of an object that resides in addressable memory (an lvalue). Applying `&` to a temporary literal like `&42` is a compile error.

### The dereference (indirection) operator (`*`)

When applied to a pointer `p` of type `T*`, the unary dereference operator `*p` accesses the `T` object located at the address stored in `p`. Just like `&`, `*` has two distinct roles depending on context:

- In a declaration (`int* p = &x;`), `*` means "`p` is a pointer to `int`."
- In an expression (`*p = 75;` or `int y = *p;`), `*` means "follow the address in `p` to access the target object."

Because `*p` produces an lvalue referring to the target variable, you can both read through `*p` (`std::cout << *p;`) and write through `*p` (`*p = 75;`), provided `p` is not a pointer to `const` (`const int*`). Modifying `*p` directly changes the underlying variable whose address `p` holds.

### Pointer arithmetic on arrays

C++ allows integer addition and subtraction on pointers that point into elements of the same array (or one element past the end). Pointer arithmetic is automatically scaled by `sizeof(T)`, not raw bytes:

- If `p` points to `arr[0]` and `sizeof(int)` is `4` bytes, then `p + 1` advances the address by `4` bytes to point to `arr[1]`, and `p + i` points to `arr[i]`.
- The expression `*(p + i)` is equivalent to `p[i]` and `arr[i]`.
- Incrementing `++p` moves the pointer to the next array element.
- Subtracting two pointers into the same array (`p2-p1`) yields a signed integer (`std::ptrdiff_t`) equal to the number of elements between them, not the byte difference.

### Dereferencing `nullptr` and invalid pointers

Dereferencing `nullptr` (for example, `int* p = nullptr; int x = *p;`) is **undefined behavior**. It is not guaranteed to throw a C++ exception; on most systems it causes an immediate segmentation fault or access violation, and an optimizing compiler may even assume a dereferenced pointer is never null. Always verify `if (p != nullptr)` before applying `*p`. Likewise, never dereference a pointer that points one past the end of an array (`arr + N`); that address is valid for comparison and pointer arithmetic, not for reading or writing.

### Comparison of `&` and `*` in declarations versus expressions

| Syntax | Context | Meaning | Result / Effect |
| :--- | :--- | :--- | :--- |
| `int* p;` | Declaration | `p` is a pointer to `int` | Allocates pointer variable `p` |
| `int& r = x;` | Declaration | `r` is a reference to `int` | Binds alias `r` to `x` |
| `&x` | Expression | Address-of operator | Returns `int*` address of `x` |
| `*p` | Expression | Dereference operator | Accesses the `int` object at address `p` |
| `*(p + i)` | Expression | Offset and dereference | Accesses element `i` elements after `p` |

## Observe two pointers referring to the same live value

Let us trace a program that uses `&` to take a variable's address, reads and mutates that variable via `*ptr`, navigates an array with pointer arithmetic (`*(elem + 2)`, `elem += 3`, and `elem-samples`), and guards against dereferencing `nullptr`.

1. Initialize `threshold = 50` and `ptr = &threshold`.
2. Print `threshold` and `*ptr`, then assign `*ptr = 75` and verify that `threshold` changed to `75`.
3. Declare `samples[4] = {10, 20, 30, 40}` and let `elem` decay to `&samples[0]`.
4. Read `*elem`, `*(elem + 2)`, advance `elem += 3`, and compute the element distance `elem-samples`.
5. Test `maybe_null != nullptr` before attempting to dereference `maybe_null`.

```cpp
#include <iostream>

int main() {
    int threshold = 50;
    int* ptr = &threshold;

    std::cout << "Before: threshold = " << threshold << ", *ptr = " << *ptr << '\n';
    *ptr = 75;
    std::cout << "After: threshold = " << threshold << ", *ptr = " << *ptr << '\n';

    int samples[4] = {10, 20, 30, 40};
    int* elem = samples;

    std::cout << "Element 0: " << *elem << '\n';
    std::cout << "Element 2 via *(elem + 2): " << *(elem + 2) << '\n';

    elem += 3;
    std::cout << "After elem += 3: " << *elem << '\n';
    std::cout << "Distance from start: " << (elem - samples) << '\n';

    int* maybe_null = nullptr;
    if (maybe_null != nullptr) {
        std::cout << *maybe_null << '\n';
    } else {
        std::cout << "Skipped dereference of nullptr\n";
    }
    return 0;
}
```

Compiling with `g++ -std=c++17 -Wall -Wextra` and running outputs:

```text
Before: threshold = 50, *ptr = 50
After: threshold = 75, *ptr = 75
Element 0: 10
Element 2 via *(elem + 2): 30
After elem += 3: 40
Distance from start: 3
Skipped dereference of nullptr
```

Assigning `*ptr = 75` modified `threshold` directly because `ptr` held `&threshold`. In the array section, `elem + 2` stepped forward by two `int` elements (`8` bytes on a typical 32-bit `int` platform) to `30`, `elem += 3` moved to `samples[3]` (`40`), and `elem-samples` returned `3` elements rather than `12` bytes.

## Follow a value update through two non-owning pointers

The [Microsoft Learn indirection operator reference](https://learn.microsoft.com/en-us/cpp/cpp/indirection-operator-star) explains that dereferencing a pointer expression gives access to the object it designates. The sample uses only two live integer objects whose lifetime covers every pointer access.

```cpp
#include <cassert>
#include <iostream>

int main()
{
    int source{5};
    int replacement{9};
    int* selected = &source;
    int* alias = selected;
    *selected = 7;
    assert(source == 7 && *alias == 7);
    selected = &replacement;
    assert(*selected == 9 && *alias == 7);
    std::cout << *selected << ' ' << *alias << '\n';
}
```

Assigning through selected changes source because selected holds its address. Copying that pointer into alias had saved another address to the same object. Assigning selected a different address later changes only the pointer variable, so alias still refers to source. The program prints `9 7`. Keep dereferences within the lifetime of the designated object. A nonnull pointer by itself does not prove that the earlier object is still live. In the fixture both objects remain in the enclosing block for the full check.

## Check nullness and lifetime before using indirection

- **Confusing `*p++` with `(*p)++`:** Postfix `++` has higher precedence than unary `*`. `*p++` returns `*p` and advances the pointer `p` to the next element, whereas `(*p)++` increments the pointed-to value itself.
- **Reassigning `p` instead of `*p`:** Writing `p = 75;` tries to assign an integer to a pointer (a compile error), whereas `*p = 75;` writes `75` into the target object.
- **Expecting pointer arithmetic to step by 1 byte:** `p + 1` advances by `sizeof(*p)` bytes, not `1` byte. Similarly, `p2-p1` gives the count of elements, not bytes.
- **Dereferencing `nullptr` or one-past-the-end pointers:** Both `*nullptr` and `*(arr + N)` cause undefined behavior even if no crash occurs immediately.
- **Returning `&local_var` from a function:** A local variable is destroyed when its function returns, leaving the caller with a dangling pointer whose dereference is undefined behavior.

## Trace pointer and pointed-to values for the exam

- Be ready to trace code where `*p` modifies an original variable through a pointer, or where two pointers alias the same variable.
- Know the precedence difference between `*p++` (dereference old address, increment pointer) and `(*p)++` (increment target value).
- Remember that pointer addition `p + k` and subtraction `p2-p1` operate in units of `sizeof(T)` elements, not raw bytes.
- Recognize that dereferencing `nullptr` is undefined behavior (not a caught exception).

## Distinguish a pointer assignment from a value update

- The address-of operator `&x` returns a pointer (`T*`) to the memory location of `x`.
- The dereference operator `*p` accesses the object at the address stored in `p`, allowing both reads and writes.
- Pointer arithmetic (`p + i`, `p++`, `p2-p1`) scales automatically by `sizeof(T)` and is valid only within the same array (plus one past the end for address formation).
- Dereferencing `nullptr` or a dangling pointer produces undefined behavior; always guard with `if (p != nullptr)`.
- Watch operator precedence in expressions like `*p++` versus `(*p)++`.
