---
id: cpe-l-3.2
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids:
  - cpe-3.2
lang: en
title: Accessing Vector Data Using the data() Method
summary: Understand how std::vector::data() exposes a raw pointer to contiguous storage, how to pass it to C-style APIs, and when reallocations invalidate that pointer.
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: C++ Institute CPE-20-01 Exam Syllabus
    checked: 2026-12-23
    expect:
      - CPE-20-01
      - Vectors and Pointers
  - url: https://learn.microsoft.com/en-us/cpp/standard-library/vector-class
    title: Microsoft Learn vector class reference
    checked: 2026-12-23
    expect:
      - vector
      - data
review:
  expert:
    by: ""
    date: ""
  second:
    by: ""
    date: ""
status: draft
---

## A legacy helper needs the address and length of a vector

Suppose you are integrating a modern C++ application with a legacy C library or an operating system API that processes audio samples or sensor buffers. That library expects a raw pointer and a count, such as `void process(const int* samples, std::size_t count)`, because C functions know nothing about `std::vector`. You still want the safety and convenience of `std::vector` in your C++ code, so you need a clean way to hand the underlying buffer to the C function without copying all the elements into a separate array.

The `data()` member function of `std::vector` bridges this gap. To use it safely, you need to understand its return type, the contiguous storage guarantee, what happens on an empty vector, and why operations like `push_back()` can silently invalidate a pointer obtained from `data()`.

## Contiguous storage and borrowed pointers

### The contiguous storage guarantee

The C++ standard guarantees that elements of a `std::vector<T>` (except for the special `std::vector<bool>` specialization) are stored contiguously in memory. If `vec` has `N` elements, then for every valid index `i` from `0` to `N-1`, the expression `&vec[i]` equals `&vec[0] + i`. Because the elements sit side by side just like a built-in array, a raw pointer to the first element can be used with pointer arithmetic or array indexing to traverse the entire vector.

### Return type and `const` correctness of `data()`

Calling `vec.data()` returns a pointer to the first element in the vector's internal array:

- On a non-const `std::vector<T>`, `vec.data()` returns `T*`. You can both read and modify elements through this pointer, as long as you stay within `0` to `vec.size()-1`.
- On a `const std::vector<T>` (or a `const std::vector<T>&` parameter), `vec.data()` returns `const T*`. This prevents the callee from modifying the vector's contents while still allowing read-only access.

Before C++11 added `data()`, developers often wrote `&vec[0]`. However, `&vec[0]` triggers undefined behavior when `vec` is empty because `vec[0]` attempts to reference a nonexistent element. In contrast, calling `vec.data()` on an empty vector is always well-defined.

### Empty vector behavior

When `vec.empty()` is `true` (`vec.size() == 0`), calling `vec.data()` returns a valid pointer value (often `nullptr`, though an implementation may return a non-null pointer if the vector still holds reserved capacity from earlier allocations). In either case, **you must never dereference** the pointer returned by `data()` when `vec.size() == 0`. Always pass `vec.size()` alongside `vec.data()` to any C-style function so the function knows how many elements are safe to read or write.

### Pointer invalidation on reallocation

A pointer obtained from `vec.data()` points directly into the vector's current heap buffer. Whenever `vec` reallocates its internal buffer, that old heap block is freed and the elements are moved or copied to a new, larger block. Reallocation happens when:

- `push_back()`, `emplace_back()`, or `insert()` causes `size()` to exceed `capacity()`.
- `reserve(new_cap)` requests a capacity greater than the current `capacity()`.
- `shrink_to_fit()` chooses to reallocate to a smaller buffer.

Once reallocation occurs, any pointer previously saved from `vec.data()` becomes a **dangling pointer**. Dereferencing that stale pointer causes undefined behavior. Therefore, if you modify the vector's size, always call `vec.data()` again afterward before passing the pointer to another function.

### Comparison of ways to access `std::vector` elements

| Access method | Return type | Safe on empty vector? | Bounds-checked? | Typical use case |
| :--- | :--- | :--- | :--- | :--- |
| `vec.data()` | `T*` or `const T*` | Yes (do not dereference) | No | Passing buffer to C-style pointer APIs |
| `&vec[0]` | `T*` | No (undefined behavior) | No | Legacy pre-C++11 code on non-empty vectors |
| `vec[i]` | `T&` or `const T&` | No (undefined behavior) | No | Fast indexed element access when `i` is valid |
| `vec.at(i)` | `T&` or `const T&` | Safe (throws `std::out_of_range`) | Yes | Indexed access when `i` may be out of bounds |

## Borrow an element view for a bounded call

The following program demonstrates how `data()` interacts with C-style functions, both read-only (`const int*`) and in-place mutating (`int*`), checks an empty vector, and shows how `push_back()` triggers reallocation and changes the pointer returned by `data()`.

1. Define `sum_c_array(const int* ptr, std::size_t count, int* out_sum)` to read a buffer via a `const int*` pointer.
2. Define `scale_in_place(int* ptr, std::size_t count, int factor)` to modify elements via a non-const `int*` pointer.
3. Call `empty_vec.data()` safely without dereferencing it.
4. Capture `raw_ptr = readings.data()` and `cap_before = readings.capacity()`, pass `readings.data()` and `readings.size()` to both C-style helpers, and verify the updated sum.
5. Push `20` new elements with `push_back()`, forcing reallocation, and compare `raw_ptr` with the new `readings.data()`.

```cpp
#include <cstddef>
#include <iostream>
#include <vector>

void sum_c_array(const int* ptr, std::size_t count, int* out_sum) {
    int total = 0;
    for (std::size_t i = 0; i < count; ++i) {
        total += ptr[i];
    }
    *out_sum = total;
}

void scale_in_place(int* ptr, std::size_t count, int factor) {
    for (std::size_t i = 0; i < count; ++i) {
        ptr[i] *= factor;
    }
}

int main() {
    std::vector<int> empty_vec;
    std::cout << "Empty size: " << empty_vec.size() << '\n';

    std::vector<int> readings = {4, 8, 15, 16};
    int* raw_ptr = readings.data();
    std::size_t cap_before = readings.capacity();

    int sum = 0;
    sum_c_array(readings.data(), readings.size(), &sum);
    std::cout << "Initial sum: " << sum << '\n';

    scale_in_place(raw_ptr, readings.size(), 2);
    sum_c_array(readings.data(), readings.size(), &sum);
    std::cout << "Scaled sum: " << sum << '\n';

    for (int i = 0; i < 20; ++i) {
        readings.push_back(i);
    }
    std::cout << "Capacity grew from " << cap_before << " to " << readings.capacity() << '\n';
    std::cout << "Pointer changed: " << (raw_ptr != readings.data() ? "yes" : "no") << '\n';
    return 0;
}
```

Compiling with `g++ -std=c++17 -Wall -Wextra` and running produces:

```text
Empty size: 0
Initial sum: 43
Scaled sum: 86
Capacity grew from 4 to 32
Pointer changed: yes
```

In this run, `readings` started with capacity `4` and initial sum `43`. Scaling through `raw_ptr` doubled every element in place, raising the sum to `86`. After the loop pushed `20` more values, capacity grew to `32` and `readings.data()` moved to a new memory address, making `raw_ptr` stale. Notice that we only compared `raw_ptr != readings.data()` after reallocation and did not dereference `raw_ptr`.

## Pass both storage and element count to a bounded reader

The [Microsoft Learn vector data reference](https://learn.microsoft.com/en-us/cpp/standard-library/vector-class#data) documents obtaining a pointer to a vector's first element and that element data is contiguous. The teaching example borrows the storage only while the vector is stable.

```cpp
#include <cassert>
#include <cstddef>
#include <iostream>
#include <vector>

int sum(const int* values, std::size_t count)
{
    int total{0};
    for (std::size_t index = 0; index < count; ++index) {
        total += values[index];
    }
    return total;
}

int main()
{
    std::vector<int> readings{2, 4};
    assert(sum(readings.data(), readings.size()) == 6);
    readings.push_back(8);
    assert(sum(readings.data(), readings.size()) == 14);
    const std::vector<int> empty;
    assert(sum(empty.data(), empty.size()) == 0);
    std::cout << sum(readings.data(), readings.size()) << '\n';
}
```

Each call receives a current pointer and length. It completes before the vector is modified again. The second call obtains the pointer anew instead of assuming the previous address survived a possible reallocation caused by push_back. An empty vector still supplies a valid empty range to this interface because the loop performs no indexing when count is zero. It is not necessary to assume what pointer value data returns in the empty case. The call borrows storage. The reader does not own it or free it.

```oca-walkthrough
{
  "id": "cpe-l-3-2-flow",
  "platform": "C++ collections and object lifetimes",
  "mode": "flow",
  "title": "Borrow contiguous vector storage for one call",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Obtain pointer and length"
    },
    {
      "id": "step1",
      "label": "Finish the bounded call"
    },
    {
      "id": "step2",
      "label": "Reacquire after modification"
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
      "label": "Obtain pointer and length",
      "note": "data supplies the current element address and size supplies the range length.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Finish the bounded call",
      "note": "The reader sums only positions below the supplied length and does not keep the pointer.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Reacquire after modification",
      "note": "After adding an element, obtain the current pointer and size again before reading.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Acquire the address again after storage changes

- **Dereferencing `vec.data()` when the vector is empty:** Even though calling `vec.data()` on an empty vector does not crash, dereferencing `*vec.data()` or `vec.data()[0]` when `size() == 0` is undefined behavior.
- **Caching `vec.data()` across `push_back()` or `insert()` calls:** Storing `int* p = vec.data();`, appending elements, and then reading `*p` risks reading freed memory if the vector reallocated.
- **Forgetting to pass `vec.size()` to C-style APIs:** A raw pointer does not carry length information. Always pair `vec.data()` with `vec.size()` so the callee knows where the buffer ends.
- **Writing past `vec.size()` into spare `capacity()`:** Even if `capacity() > size()`, elements at indices `>= size()` are unconstructed. Writing through `data()` beyond `size()-1` violates container invariants.
- **Assuming `std::vector<bool>` has a `data()` pointer to `bool`:** `std::vector<bool>` is a bit-packed specialization and does not store `bool` objects contiguously, so it does not provide a `bool* data()` method.

## Trace data and size for the exam

- Know that `vec.data()` returns `T*` for a non-const `std::vector<T>` and `const T*` for a `const std::vector<T>`.
- Understand why `vec.data()` is safer than `&vec[0]` when a vector might be empty: `vec.data()` is well-defined on an empty vector, whereas `&vec[0]` is undefined behavior.
- Expect questions where `push_back()` or `reserve()` invalidates a pointer previously obtained from `data()`.
- Remember that `std::vector` elements (for standard types like `int` or `double`) are guaranteed to be stored contiguously, enabling direct interoperability with C pointer APIs.

## Use the pointer only within its valid lifetime

- `std::vector<T>::data()` returns a raw pointer (`T*` or `const T*`) to the first element of the vector's contiguous internal buffer.
- Calling `data()` on an empty vector is valid, but the returned pointer must never be dereferenced when `size() == 0`.
- Pair `vec.data()` with `vec.size()` when calling C-style functions that accept `(T*, std::size_t)`.
- Any operation that reallocates the vector's buffer, such as `push_back()` exceeding `capacity()`, invalidates all pointers previously returned by `data()`.
- Never use `data()` to read or write beyond `vec.size()` elements.
