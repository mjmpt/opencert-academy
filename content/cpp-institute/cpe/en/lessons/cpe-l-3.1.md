---
id: cpe-l-3.1
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids:
  - cpe-3.1
lang: en
title: Declaring, Initializing, and Manipulating Vectors and Built-in Arrays
summary: Learn how to declare, initialize, resize, and safely index one-dimensional and multidimensional std::vector containers and C-style built-in arrays in C++.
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
  - url: https://learn.microsoft.com/en-us/cpp/cpp/arrays-cpp
    title: Microsoft Learn Arrays (C++) reference
    checked: 2026-12-23
    expect:
      - Arrays
      - array
review:
  expert:
    by: ""
    date: ""
  second:
    by: ""
    date: ""
status: draft
---

## A report mixes fixed rows with growing totals

Imagine you are building a temperature monitoring module for a small laboratory. Each sensor records hourly readings, and your program must store a fixed daily schedule of calibration constants alongside a growing list of live measurements. For the fixed calibration table, the number of rows and columns never changes at runtime. For the live measurements, sensors report new values every minute, so the container must grow dynamically as data arrives.

Choosing between a built-in C-style array and `std::vector` determines how you declare storage, initialize elements, pass dimensions, and guard against out-of-bounds access. On the CPE-20-01 exam, you are expected to read and write code using both one-dimensional and multidimensional containers, predict when `at()` throws an exception versus when `[]` causes undefined behavior, and understand how C++ lays out multidimensional arrays in memory.

## Array extents and vector size

### Declaring and initializing `std::vector`

`std::vector` is a sequence container defined in the `<vector>` header that stores elements of a single type in contiguous memory and manages its own heap allocation automatically. Unlike built-in arrays, a vector knows its current element count and can grow or shrink at runtime.

You can declare and initialize a `std::vector<int>` in several standard ways:

- Default initialization: `std::vector<int> values;` creates an empty vector with `size() == 0`.
- Count and optional value: `std::vector<int> zeros(5);` creates five elements value-initialized to `0`, while `std::vector<int> tens(5, 10);` creates five elements each set to `10`.
- Brace initialization (list initialization): `std::vector<int> scores = {85, 92, 78};` creates three elements with those exact values.

Be careful with parentheses versus braces when constructing a vector of integers. `std::vector<int> a(4, 9);` creates four elements equal to `9`, whereas `std::vector<int> b{4, 9};` creates two elements: `4` and `9`.

### Manipulating vectors: `push_back()`, `size()`, `at()`, and `[]`

To append an element to the end of a vector, call `push_back(value)`. If the vector has spare capacity, appending takes constant time. If its internal buffer is full, `std::vector` allocates a larger buffer, moves or copies existing elements, and appends the new element.

The `size()` member function returns the number of elements currently stored, typically as `std::size_t` (an unsigned integer type). Because `size()` is unsigned, subtracting from `0` or comparing a signed `int` with `size()` can trigger compiler warnings or wraparound bugs if you are not careful.

Both `vec[i]` and `vec.at(i)` access the element at zero-based index `i`, but they differ in bounds safety:

- `vec[i]` performs no bounds checking. Passing an index greater than or equal to `vec.size()` produces undefined behavior, which might read garbage memory or crash.
- `vec.at(i)` checks whether `i < vec.size()`. If the index is out of range, `at()` throws a `std::out_of_range` exception (from `<stdexcept>`), allowing your program to catch and handle the error cleanly.

### Built-in C-style arrays and fixed dimensions

A C-style built-in array has a fixed size that must be a compile-time constant expression in standard C++. You declare one as `int readings[4] = {10, 20, 30, 40};`. If you provide fewer initializers than the declared size, as in `int partial[4] = {10, 20};`, the remaining elements (`partial[2]` and `partial[3]`) are zero-initialized. If you omit the size when providing an initializer list, as in `int auto_sized[] = {1, 2, 3};`, the compiler deduces the size `3`.

However, an uninitialized local built-in array such as `int raw[4];` inside a function contains indeterminate (garbage) values. Built-in arrays also do not have a `.size()` member function, cannot be resized, and do not perform bounds checking on `arr[i]`.

### Multidimensional arrays and row-major layout

Both built-in arrays and `std::vector` support multiple dimensions, though their memory layouts differ:

- A C-style 2D array such as `int matrix[3][4];` allocates a single contiguous block of `3 * 4 = 12` integers in **row-major order**. All four elements of row `0` appear first in memory (`matrix[0][0]` through `matrix[0][3]`), followed immediately by row `1`, and then row `2`.
- When initializing a 2D built-in array, you may group rows with nested braces (`int m[2][3] = {{1, 2, 3}, {4, 5, 6}};`) or omit the first dimension when initializing (`int m[][3] = {{1, 2, 3}, {4, 5, 6}};`), because the compiler needs the inner column count to compute row offsets.
- A 2D vector is declared as `std::vector<std::vector<int>> grid;`. Each outer element is itself an independent `std::vector<int>`. Because each inner vector manages its own heap buffer, rows do not sit in one contiguous block, and different rows can even have different lengths (a jagged structure).

### Comparison of `std::vector` and built-in C-style arrays

| Feature | `std::vector<T>` | Built-in array `T arr[N]` |
| :--- | :--- | :--- |
| Size flexibility | Dynamic; grows via `push_back()` | Fixed at compile time |
| Memory location | Header on stack, elements on heap | All elements in place (stack or static) |
| Knows its size | Yes, via `size()` | No member function; must track `N` separately |
| Bounds-checked access | Yes, via `at(index)` | No; `arr[index]` is always unchecked |
| Copy assignment | `v2 = v1;` copies all elements | `a2 = a1;` is a compile error |
| 2D memory layout | Separate heap buffer per row | Single contiguous row-major block |

## Walk a fixed grid and build a dynamic collection

Let us trace a complete program that exercises vector initialization, `push_back()`, `size()`, `[]` versus `at()` exception handling, a C-style 2D array, and a 2D `std::vector`.

1. Include `<iostream>`, `<stdexcept>`, and `<vector>`.
2. Initialize `scores` with three integers and append `95` using `push_back()`.
3. Print `scores.size()`, access index `0` with `[]`, and access index `3` with `at()`.
4. Call `scores.at(10)` inside a `try` block to observe the `std::out_of_range` exception.
5. Declare a 2x3 C-style array `matrix` and a jagged 2D vector `grid`, then read elements from both.

```cpp
#include <iostream>
#include <stdexcept>
#include <vector>

int main() {
    std::vector<int> scores = {85, 92, 78};
    scores.push_back(95);
    std::cout << "Vector size: " << scores.size() << '\n';
    std::cout << "First (operator[]): " << scores[0] << '\n';
    std::cout << "Last (at): " << scores.at(3) << '\n';

    try {
        std::cout << scores.at(10) << '\n';
    } catch (const std::out_of_range& ex) {
        std::cout << "Caught out_of_range: " << ex.what() << '\n';
    }

    int matrix[2][3] = {
        {1, 2, 3},
        {4, 5, 6}
    };
    std::cout << "C-style matrix[1][2]: " << matrix[1][2] << '\n';

    std::vector<std::vector<int>> grid = {
        {10, 20},
        {30, 40, 50}
    };
    std::cout << "Vector grid[1][2]: " << grid.at(1).at(2) << '\n';
    return 0;
}
```

When compiled with `g++ -std=c++17 -Wall -Wextra` and executed, the program prints:

```text
Vector size: 4
First (operator[]): 85
Last (at): 95
Caught out_of_range: vector::_M_range_check: __n (which is 10) >= this->size() (which is 4)
C-style matrix[1][2]: 6
Vector grid[1][2]: 50
```

Notice how `scores.at(10)` did not corrupt memory or crash the process. Instead, it threw `std::out_of_range`, which the `catch` handler intercepted. Meanwhile, `matrix[1][2]` accesses row `1`, column `2` (the sixth integer in row-major order, `6`), and `grid.at(1).at(2)` safely indexes the second row of the jagged vector (`50`).

## Produce rack totals with a fixed input and dynamic output

The [Microsoft Learn arrays reference](https://learn.microsoft.com/en-us/cpp/cpp/arrays-cpp) illustrates built-in multidimensional arrays. The [vector reference](https://learn.microsoft.com/en-us/cpp/standard-library/vector-class#push_back) demonstrates appending to a vector. This fixture applies both to two fixed input rows and an output collection filled at run time.

```cpp
#include <cassert>
#include <iostream>
#include <vector>

int main()
{
    const int rack[2][3]{{2, 0, 3}, {4, 1, 0}};
    std::vector<int> totals;
    for (const auto& readings : rack) {
        int total{0};
        for (int count : readings) {
            total += count;
        }
        totals.push_back(total);
    }
    assert(totals.size() == 2);
    assert(totals.at(0) == 5 && totals.at(1) == 5);
    std::cout << totals.at(0) << ' ' << totals.at(1) << '\n';
}
```

The inner loop walks three integer positions per row. The range declaration uses a reference for each row so it retains the row's array extent. The output vector starts empty, and each completed outer iteration appends one total. A size assertion verifies the number of submitted rows independently of the values inside them. Since both sample totals equal five, a second fixture with distinct totals is useful when checking order. Use the actual number of elements, rather than a remembered capacity or an unrelated array dimension, before making a positional access.

## Check shapes and valid indices before access

- **Confusing parentheses and braces in vector constructors:** Writing `std::vector<int> v(5, 2);` creates five elements all equal to `2`, whereas `std::vector<int> v{5, 2};` creates two elements (`5` and `2`). Always check which delimiter is used on exam questions.
- **Using `[]` without verifying bounds:** Indexing `vec[vec.size()]` is off by one and causes undefined behavior. Remember that valid indices run from `0` through `size()-1`.
- **Leaving a local built-in array uninitialized:** Declaring `int buf[10];` inside a function leaves every element with indeterminate values. Initialize with `int buf[10] = {};` if you want all zeros.
- **Omitting the inner dimension of a 2D built-in array:** Writing `int m[2][] = {{1, 2}, {3, 4}};` fails to compile. Only the leftmost (first) dimension may be omitted when an initializer is present.
- **Assuming `std::vector<std::vector<int>>` is a single contiguous block:** Each inner vector allocates its own memory, so row `0` and row `1` are not adjacent in memory like a C-style `int arr[R][C]`.

## Trace array and vector behavior for the exam

- Know the exact difference between `vec[i]` (unchecked, undefined behavior on bad index) and `vec.at(i)` (bounds-checked, throws `std::out_of_range`).
- Expect questions testing `std::vector<int> v(n, val)` versus `std::vector<int> v{n, val}`, as well as partial initialization of built-in arrays where trailing elements become `0`.
- Remember that C++ stores multidimensional built-in arrays in row-major order: the rightmost index changes fastest in memory.
- Be ready to trace `push_back()` increasing `size()` by `1` and adding the element at index `size()-1`.
- Understand that `std::vector` supports direct assignment (`v2 = v1`) and comparison (`v2 == v1`), whereas built-in arrays cannot be assigned with `=`.

## Match the collection to the required size changes

- `std::vector<T>` manages dynamic contiguous storage, tracks its length with `size()`, and grows with `push_back()`.
- Use `at(i)` when you need bounds checking (`std::out_of_range` on failure) and `operator[]` when the index is already guaranteed valid.
- Built-in arrays (`T arr[N]`) have compile-time fixed sizes, no `.size()` method, and zero-initialize trailing elements when partially braced.
- Multidimensional built-in arrays use contiguous row-major layout, and only the first dimension can be omitted during initialization.
- `std::vector<std::vector<int>>` creates a vector of independent vectors, allowing jagged rows but without a single contiguous buffer.
