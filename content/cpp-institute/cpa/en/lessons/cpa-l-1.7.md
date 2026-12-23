---
id: cpa-l-1.7
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-1.7]
lang: en
title: "Declaring and manipulating arrays and vectors"
summary: "A built in array has a fixed size fixed at declaration and stores elements contiguously. A std::vector owns dynamic storage and tracks its size at run time. Indexing starts at zero and the last valid index is size minus one. Range based for visits elements by value unless the loop variable is a reference. Aggregate initialisation fills elements in order and zero fills omitted trailing elements."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/pointers-cpp
    title: "Pointers (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["pointer is a variable that stores the memory address"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## An import grows beyond the original record array

A sensor program reads a fixed block of seven calibration numbers, then later needs a growing list of readings whose length is known only while the program runs. The first version uses one mechanism for both jobs and fails when the count changes. The redesign uses a fixed array where the count is a compile time fact and a vector where the count is a run time fact, with the same zero based indexing rules in both places.
## Array extents, vector size, and element operations
### Built in arrays: fixed size and contiguous storage

A built in array declares a constant count of elements of one type, as in `int values[4];`, and every element occupies contiguous storage in order. The count must be a converted constant expression, with a literal or a const integer variable being the classic forms. Indexing uses square brackets with indices from zero to count minus one, and the subscript expression is equivalent to dereferencing a pointer offset from the first element. An array variable decays to a pointer to its first element in most expressions, which is why array names appear where pointers are expected. Assignment between whole arrays is not allowed, because an array is not an assignable object in this sense; elements are copied one by one or through loops and algorithms.

Initialisation fills elements in order inside braces. A partial list zero fills the remaining elements for built in types. The size can be deduced from such a list when no explicit count is written, in the form `int values[] = {5, 9, 2};` with three elements. Passing an array to a function decays it to a pointer for the parameter, after which sizeof inside the callee measures the pointer rather than the original array. That decay fact is tested repeatedly and is the reason vectors, which carry their size with them, are preferred for variable length data in modern code.

### std::vector: dynamic size with the same indexing

A std::vector object from the vector header owns storage for a run time number of elements of one type and supplies the same subscript syntax. Its size member function returns the current element count, and push_back appends one element while possibly reallocating the storage. Reserve and capacity describe preallocated room, which is an important performance topic but secondary here. The constructor with a count and a value creates that many copies, and brace initialisation creates a vector from a list. Because the size travels with the object, functions taking a vector by const reference know the element count without a separate size parameter. That self describing property is the main design advantage over a bare array parameter.

Vectors of built in types and vectors of class types follow the same access rules. The subscript operator performs no bounds checking, while at performs a checked access that throws std::out_of_range. Erasing and inserting in the middle shift elements and can invalidate iterators and references. For the syllabus core, the operational facts are push_back growth, size tracking, checked versus unchecked access, and the distinction between size and capacity. An exam item that asks for the element count after a sequence of push_back and pop_back calls is testing size arithmetic only, and an item that asks which access throws is testing at against subscript.

### Traversal patterns shared by both containers

Index loops run while the index stays below size, which keeps the last element reachable at size minus one and avoids the classic off by one that reads one past the end. Range based for loops visit each element in order without an explicit index, copying the element into the loop variable by default. Adding an ampersand to the loop variable makes it a reference, so assignments through it modify the stored element. Adding const to that reference makes read only traversal explicit. Choosing between the loop forms is a clarity decision: use the index form when the position itself is needed, and the range form when only the values matter. Both forms appear in the practice program feeding the same accumulated total, and the equality of the two totals is the check that the traversal covered every element exactly once.

Aggregate initialisation interacts with traversal in one more way. Omitting trailing elements in a brace list leaves them value initialised, which for numbers means zero, so a partially filled array read by a full loop still produces deterministic values. That fact surprises learners who expect garbage, and it is guaranteed for static storage and for brace initialised automatic arrays that list at least one element. A wholly uninitialised automatic array holds indeterminate values, so reading it before writing is undefined. The professional habit is to brace initialise or to assign every element before the first read.

## Build dynamic report rows from a bounded source

The program fills a fixed array and a run time vector with the same four values, traverses the array by index and the vector by range, and prints the shared total plus the size before and after one append.

```cpp
#include <iostream>
#include <vector>
int main() {
    int fixed[3] = {5, 9, 2};
    std::vector<int> readings;
    readings.push_back(5);
    readings.push_back(9);
    readings.push_back(2);
    readings.push_back(4);
    int indexTotal = 0;
    for (std::size_t i = 0; i < 3; ++i) {
        indexTotal += fixed[i];
    }
    int rangeTotal = 0;
    for (int value : readings) {
        rangeTotal += value;
    }
    int first = fixed[0];
    int lastByIndex = readings[readings.size()-1];
    readings[0] = 6;
    std::cout << indexTotal << " " << rangeTotal << " " << first << " " << lastByIndex << "\n";
    std::cout << readings.size() << " " << readings[0] << " " << readings.at(1) << "\n";
    return 0;
}
```

The fixed array holds 5, 9 and 2, so the index loop adds 16. The vector receives those three values plus a fourth value 4 through push_back, so the range loop adds 20 and the vector size is 4. The first element read through index zero is 5 in both containers. The last vector element reached through size minus one is the fourth value 4, confirming that the greatest valid index is one less than size. Assigning through readings[0] after the totals are computed changes the stored first element to 6 without changing the already printed totals, which print 16 and 20 in that order.

The second printed line confirms size tracking and checked access. The size is still 4 after an element assignment, because assignment changes a value rather than the count. The element at index 0 now prints 6, and at(1) returns the checked second element 9. Had at been called with index 4 on this vector, it would throw std::out_of_range, while the subscript form would read outside the valid range with undefined behaviour. That contrast is the operational rule to carry into every container question on this objective.

The program prints:

```text
16 20 5 4
4 6 9
```

### Comparison table

| Question | Built in array | std::vector |
| --- | --- | --- |
| Where is the count known? | At compile time in the declaration | At run time through size() |
| How does it grow? | It cannot grow after declaration | push_back appends and may reallocate |
| What travels to a function? | Decays to a pointer to first element | The object carries its own size |
| Checked access | No member at() exists | at() throws std::out_of_range |
| Whole object assignment | Not available for arrays | Available and copies elements |

Decide growth first: a count fixed at compile time points to an array, and a count discovered while the program runs points to a vector. Indexing rules are then identical, so the decision is about lifetime and size knowledge rather than syntax.

## Verify vector membership after extending a fixed input range

The [Microsoft Learn array reference](https://learn.microsoft.com/en-us/cpp/cpp/arrays-cpp) explains array extents and indexing. The [vector reference](https://learn.microsoft.com/en-us/cpp/standard-library/vector-class#push_back) describes appending and how capacity changes can invalidate references. Copy a bounded source into a vector and grow the resulting report.

```cpp
#include <cassert>
#include <iostream>
#include <iterator>
#include <vector>

int main()
{
    const int source[]{3, 5, 8};
    std::vector<int> report(std::begin(source), std::end(source));
    const auto saved_index = report.size() - 1;
    report.push_back(13);
    assert(report.size() == 4);
    assert(report.at(saved_index) == 8);
    assert(report.back() == 13);
    std::cout << report.size() << ' ' << report.back() << '\n';
}
```

The source array has three initialized positions. The vector copies that range and appends a fourth item. This fixture reuses a saved index rather than a pointer because appending may reallocate element storage. Appending does not shift the indices of existing elements. Other modifications such as insertion or removal can shift them, so use a durable record identifier instead if the application needs to track records through those changes.

## Avoid stale element addresses across container mutation

- Reading index equal to size and treating the one past end position as an element.
- Expecting sizeof inside a callee to measure the caller array after decay to a pointer.
- Writing a range loop variable without a reference and wondering why stored elements do not change.
- Expecting a partially brace initialised array to hold garbage past the listed elements.
- Using subscript with a run time index instead of the checked at for input driven positions.
- Forgetting the vector header and treating push_back as a built in array operation.

## Interpret fixed and dynamic sequences for the exam

- State the valid index range for an array or vector of a given size.
- Choose between a fixed array and a vector by when the count is known.
- Predict size after push_back and pop_back sequences.
- Select checked access with at for indices derived from input.
- Trace totals from index loops and range loops over the same data.

## Check the stored range after modifying a vector

- A built in array has a fixed size fixed at declaration and stores elements contiguously.
- A std::vector owns dynamic storage and tracks its size at run time.
- Indexing starts at zero and the last valid index is size minus one.
- Range based for visits elements by value unless the loop variable is a reference.
- Aggregate initialisation fills elements in order and zero fills omitted trailing elements.
