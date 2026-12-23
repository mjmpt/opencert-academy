---
id: cpe-l-3.6
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids:
  - cpe-3.6
lang: en
title: Managing Dynamic Memory with new, delete, and delete[]
summary: Understand stack versus heap allocation, how to allocate and free single objects and arrays with new, delete, and delete[], and how to prevent leaks and dangling pointers.
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: C++ Institute CPE-20-01 Exam Syllabus
    checked: 2026-12-23
    expect:
      - CPE-20-01
      - Vectors and Pointers
  - url: https://learn.microsoft.com/en-us/cpp/cpp/new-and-delete-operators
    title: Microsoft Learn new and delete operators reference
    checked: 2026-12-23
    expect:
      - new
      - delete
  - url: https://learn.microsoft.com/en-us/cpp/cpp/delete-operator-cpp
    title: Microsoft Learn delete Operator (C++) reference
    checked: 2026-12-23
    expect:
      - delete
review:
  expert:
    by: ""
    date: ""
  second:
    by: ""
    date: ""
status: draft
---

## A legacy exercise owns a dynamic array

Suppose a function must create an object or a buffer whose size is only known at runtime and whose lifetime must outlast the function call that created it. Local variables live on the stack and are destroyed automatically when their enclosing block exits, so returning a pointer to a local variable leaves the caller with a broken address. To control object lifetime manually and allocate storage whose size is determined at runtime, C++ provides dynamic memory allocation on the **heap** (free store) using `new` and `delete`.

Manual heap management gives you full control, but it also makes you responsible for pairing every allocation with the matching deallocation. On the CPE-20-01 exam, you will be tested on `new` versus `new[]`, `delete` versus `delete[]`, memory leaks, double-delete errors, and dangling pointers.

## Matching allocation and deallocation forms

### Stack versus heap memory

Every C++ program uses two primary regions for local and dynamic data:

- **The stack (automatic storage):** Fast, fixed-capacity per thread, managed automatically by the compiler. Variables declared inside a function (`int x = 5;`) are pushed when entered and destroyed in reverse order when the block ends.
- **The heap (dynamic storage / free store):** Much larger pool of memory managed manually (or via containers like `std::vector` and smart pointers). Objects created with `new` remain alive until you explicitly destroy them with `delete` or `delete[]`.

### Allocating and freeing single objects: `new` and `delete`

To allocate a single object of type `T` on the heap, use `new T` (uninitialized for built-in types) or `new T(args)` / `new T{args}` (initialized):

```cpp
int* single = new int(42);
```

`new int(42)` allocates enough heap memory for one `int`, initializes it to `42`, and returns an `int*` pointing to that memory. When you are done with the object, release it with `delete`:

```cpp
delete single;
single = nullptr;
```

Calling `delete` destroys the object and returns its memory to the heap. Notice that `delete` does **not** automatically clear the pointer variable itself; `single` still holds the old address until you explicitly assign `single = nullptr;`. Calling `delete` on `nullptr` is guaranteed by the C++ standard to be a safe no-op.

### Allocating and freeing dynamic arrays: `new[]` and `delete[]`

When you need a dynamic array whose length `n` is determined at runtime, use the array form `new T[n]`:

```cpp
int* buffer = new int[count]{10, 20, 30, 40};
```

You must free an array allocated with `new[]` using the matching array form `delete[]`:

```cpp
delete[] buffer;
buffer = nullptr;
```

Using plain `delete buffer;` on memory allocated with `new[]` (or `delete[] single;` on memory allocated with `new`) is **undefined behavior**. For class types with destructors, `delete[]` ensures the destructor runs for every element in the array before freeing the block.

### Memory leaks, dangling pointers, and double delete

Three classic bugs arise when `new` and `delete` are mismanaged:

- **Memory leak:** Allocated heap memory is never freed, or the last pointer holding its address is overwritten or goes out of scope. If a loop leaks memory repeatedly, the program can exhaust available RAM.
- **Dangling pointer:** A pointer still holds the address of heap memory that has already been passed to `delete` or `delete[]`. Dereferencing a dangling pointer causes undefined behavior.
- **Double delete:** Calling `delete` twice on the same non-null address corrupts the heap allocator's metadata and causes undefined behavior or a crash. Setting `ptr = nullptr;` immediately after `delete ptr;` prevents double-delete bugs because `delete nullptr;` does nothing.

### Comparison of stack allocation, `new`/`delete`, and `new[]`/`delete[]`

| Allocation form | Lifetime | Initialization example | Required deallocation | Mismatch consequence |
| :--- | :--- | :--- | :--- | :--- |
| Stack variable (`int x = 5;`) | Scope block | `int arr[4] = {1, 2};` | Automatic on block exit | Never call `delete` (undefined behavior) |
| Single heap (`new T`) | Until `delete` | `int* p = new int(42);` | `delete p;` | `delete[] p;` is undefined behavior |
| Array heap (`new T[n]`) | Until `delete[]` | `int* a = new int[n]{};` | `delete[] a;` | `delete a;` is undefined behavior |

## Pair a native array allocation with its release

The following program allocates both a single `int` and a dynamic `int` array on the heap, uses them, frees each with its matching `delete` or `delete[]` operator, sets both pointers to `nullptr`, and demonstrates that calling `delete` on `nullptr` is harmless.

1. Allocate a single `int` initialized to `42` with `new int(42)` and print `*single`.
2. Call `delete single;` and immediately set `single = nullptr;`.
3. Call `delete single;` a second time to show that deleting `nullptr` is a safe no-op.
4. Allocate a 4-element array with `new int[count]{10, 20, 30, 40}`, sum its elements, and print the total.
5. Free the array with `delete[] buffer;` and set `buffer = nullptr;`.

```cpp
#include <iostream>

int main() {
    int* single = new int(42);
    std::cout << "Single heap value: " << *single << '\n';
    delete single;
    single = nullptr;

    // Deleting nullptr is a safe no-op
    delete single;

    int count = 4;
    int* buffer = new int[count]{10, 20, 30, 40};
    int sum = 0;
    for (int i = 0; i < count; ++i) {
        sum += buffer[i];
    }
    std::cout << "Dynamic array sum: " << sum << '\n';

    delete[] buffer;
    buffer = nullptr;
    std::cout << "Buffer freed: " << (buffer == nullptr ? "yes" : "no") << '\n';
    return 0;
}
```

Compiling with `g++ -std=c++17 -Wall -Wextra` and running produces:

```text
Single heap value: 42
Dynamic array sum: 100
Buffer freed: yes
```

In this example, `new` and `delete` are matched one-to-one, `new[]` and `delete[]` are matched one-to-one, and both pointers are reset to `nullptr` after deallocation so neither can become a dangling pointer or cause a double-delete error.

## Count cleanup for an allocated array

The [Microsoft Learn new and delete reference](https://learn.microsoft.com/en-us/cpp/cpp/new-and-delete-operators) distinguishes freeing a single object from freeing an array allocated with new[]. The fixture counts destructor calls around one allocation and matching release.

```cpp
#include <cassert>
#include <iostream>

struct Item {
    static int destroyed;
    int value{};
    ~Item() { ++destroyed; }
};

int Item::destroyed = 0;

int main()
{
    Item* values = new Item[3]{};
    values[1].value = 7;
    assert(values[1].value == 7);
    assert(Item::destroyed == 0);
    delete[] values;
    values = nullptr;
    assert(Item::destroyed == 3 && values == nullptr);
    std::cout << Item::destroyed << '\n';
}
```

The allocation creates three objects with initialized integer members. The indexing operation occurs within the allocated extent. The matching delete[] expression destroys the three elements and releases the allocation. Reassigning the sole local owner to null records that it now owns no allocation. That reassignment would not update any other aliases, so avoid keeping another pointer beyond the release. Test count and release behavior without running a program that uses a mismatched release. Standard containers such as vector give an application-level owner that tracks size and handles destruction when it leaves scope. Keep this explicit allocation example focused on learning the syntax and its ownership obligation.

```oca-walkthrough
{
  "id": "cpe-l-3-6-flow",
  "platform": "C++ collections and object lifetimes",
  "mode": "flow",
  "title": "Track the lifetime of a dynamic array",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Allocate three objects"
    },
    {
      "id": "step1",
      "label": "Use a valid position"
    },
    {
      "id": "step2",
      "label": "Release with delete[]"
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
      "label": "Allocate three objects",
      "note": "new[] creates the storage and initializes three Item objects.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Use a valid position",
      "note": "Visit only positions from zero to two while the allocation is live.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Release with delete[]",
      "note": "The matching expression destroys all three elements and releases the storage.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Distinguish owning storage from a borrowed pointer

- **Mismatched `new[]` and `delete`:** Freeing `new int[10]` with `delete ptr;` instead of `delete[] ptr;` is undefined behavior. Always pair `new` with `delete` and `new[]` with `delete[]`.
- **Forgetting to reset pointers to `nullptr` after `delete`:** Leaving the old address in `ptr` creates a dangling pointer; a later `delete ptr;` causes a double-delete crash, whereas `delete nullptr;` is safe.
- **Overwriting a heap pointer before freeing it:** Writing `int* p = new int(1); p = new int(2);` leaks the first `int` because its address is lost forever.
- **Calling `delete` on a stack variable's address:** Writing `int x = 5; int* p = &x; delete p;` causes undefined behavior because `x` was not allocated with `new`.
- **Ignoring early returns before `delete`:** If a function returns early on an error path before reaching `delete ptr;`, the allocated memory leaks. (In production C++, prefer `std::vector` or smart pointers like `std::unique_ptr` to avoid manual `delete`.)

## Trace memory ownership for the exam

- Know the exact pairing rule: `new` requires `delete`, and `new[]` requires `delete[]`.
- Remember that `delete p;` does not set `p` to `nullptr`; you must assign `p = nullptr;` yourself.
- Understand that `delete nullptr;` and `delete[] nullptr;` are guaranteed safe no-ops in C++.
- Be able to identify memory leaks (lost pointer or missing `delete`), dangling pointers (use after `delete`), and double-delete bugs in short code snippets.

## Prefer a bounded owner for repeated application use

- Stack memory is automatic and tied to scope, whereas heap memory allocated with `new` or `new[]` persists until freed with `delete` or `delete[]`.
- Always match `new` with `delete` and `new[]` with `delete[]`; mixing them causes undefined behavior.
- Set pointers to `nullptr` immediately after `delete` or `delete[]` to eliminate dangling pointers and accidental double deletes.
- Deleting `nullptr` is always safe and does nothing.
- Never call `delete` on the address of a stack or global variable.
