---
id: cpa-l-4.3
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-4.3]
lang: en
title: "Pointer arithmetic and pointer comparisons"
summary: "Pointer arithmetic steps between elements of one array object. Adding an integer to a pointer offsets the element index by that amount. Subtracting pointers in one array yields an element count difference. Relational comparisons are defined within one array object including its end. Equality comparisons test whether two pointers designate the same element."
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
## A pointer loop needs a valid end boundary

A buffer walker computes how many readings remain from the current position, then checks whether the walk has reached the end. A first version adds byte counts to the pointer and lands inside elements, while a second version subtracts pointers from different allocations and prints a meaningless number. The repair does all arithmetic in element units within one array, uses the one past end position as the sentinel, and compares pointers only where the language defines the comparison.
## Within-array arithmetic and ordering
### Element units, not bytes

Adding an integer to a pointer to an array element yields a pointer to the element offset by that many elements, not that many bytes. The result may designate any element of the same array object or the one past the last element position. Forming a pointer beyond the one past end position by arithmetic is undefined, even when the address computation itself looks harmless. Subtracting an integer moves the element index downward with the same bounds rule. Pointer arithmetic on a pointer that does not designate an array element produces undefined results except for the special single object treatment where the object behaves as an array of length one for these operations. Exam traces therefore track an index alongside every pointer variable and reject offsets that leave the array plus its end position.

The compiler scales the integer offset by the pointee size internally. A pointer to int advanced by one moves by the byte size of int on the target, while a pointer to char advanced by one moves by one byte. Code that adds byte counts to a typed pointer lands at wrong elements, which is the scenario bug. The correct idiom names offsets in elements and, when a byte distance is genuinely needed, converts through character pointers or explicit difference computations. Subscripting a pointer with an index is defined through this same element arithmetic, so `ptr[2]` and `*(ptr+2)` designate the same element and can be used interchangeably in traces.

### Differences between pointers in one array

Subtracting two pointers that designate elements of the same array object, or its one past end position, yields a signed count of elements between them as a ptrdiff_t value. The subtraction `endPtr-beginPtr` is the element count idiom taught in the aggregates lesson in arithmetic form. Subtracting pointers from different arrays or unrelated objects is undefined behaviour, and the numeric result of such a subtraction carries no meaning even when a program prints it without crashing. A single object may be treated as an array of length one for difference purposes against its one past end position, giving differences of zero or one. Pointers to functions do not support arithmetic or difference operations at all.

Scaling cuts both ways in a difference. The byte distance between two int pointers eight bytes apart on a four byte int target is a difference of two elements, because the division by element size is part of the operation. Exam items exploit that scaling by giving element positions and asking for the difference value, which is simply the index gap. Keeping an index shadow for every pointer in a trace makes the difference a subtraction of shadow indices, which is the reliable mechanical method for both arithmetic and comparison questions on this objective.

### Comparisons within one array

Equality operators on pointers test whether both designate the same element, both are the one past end position of the same array, or both are null where applicable. Relational operators are defined for pointers into the same array object including its end position, ordering by element index. Comparing pointers from unrelated objects with relational operators is unspecified in ordering terms for the syllabus model and must not be used to predict program output. The canonical walk condition `ptr != end` uses equality for the sentinel test, while indexed bounds use the relational form against the end pointer within the same array. Comparing a pointer with nullptr is the absence test from the passing lesson and is defined for every pointer type.

The one past end pointer is a sentinel value that may be formed and compared but must never be dereferenced. Loops that advance a walker pointer test against the end pointer before each dereference, exactly as index loops test against size. Dereferencing the end position reads outside the array object and is undefined. The practice program walks a four element array with a pointer and an end pointer, prints each element through dereference, reports the remaining count by subtraction before the walk and after one step, and prints the equality of the finished walker with the end sentinel. Every operation stays inside one array object, so every printed value is defined.

## Traverse a pointer range without using its sentinel as data

The program walks a four element array with a pointer and an end pointer, printing elements by dereference, a difference count before and after one step, and the sentinel equality at the end.

```cpp
#include <iostream>
#include <cstddef>
int main() {
    int values[4] = {5, 9, 2, 4};
    int* begin = values;
    int* end = values + 4;
    std::ptrdiff_t span = end-begin;
    int* walker = begin;
    int firstValue = *walker;
    ++walker;
    std::ptrdiff_t remaining = end-walker;
    int secondValue = *walker;
    while (walker != end) {
        ++walker;
    }
    bool finished = (walker == end);
    std::cout << span << " " << firstValue << " " << remaining << " " << secondValue << " " << finished << "\n";
    return 0;
}
```

The end pointer is formed by adding the element count 4 to the first element pointer, landing on the one past end sentinel without dereferencing it. The span difference between sentinel and begin is 4 elements, printed first. Dereferencing the walker at the start yields the first element 5, and one increment step, which adds one element unit internally scaled by the int size, moves the walker to index 1. The remaining difference from index 1 to the sentinel is 3, and dereferencing there yields the second element 9. Both difference values are pure index gaps in the shadow trace.

The while loop tests walker against the sentinel with equality, increments through indices 2 and 3, and stops at index 4 where the test fails. The finished comparison prints 1 because walker and end designate the same sentinel position of the same array. No dereference of the sentinel occurs anywhere in the program. A byte based offset added to the int pointer would have landed inside element storage and produced different element reads, which is why the element unit rule, rather than the target byte layout, governs every predicted value in the trace.

The program prints:

```text
4 5 3 9 1
```

### Comparison table

| Operation | Unit or meaning | Defined scope |
| --- | --- | --- |
| `begin+2` | Element index advanced by 2 | Same array, up to one past end |
| `end-begin` | Element count difference | Same array including sentinel |
| `walker==end` | Same position test | Same array sentinel protocol |
| `walker<end` | Lower index test | Same array including sentinel |
| `ptr==nullptr` | Absence test | Any pointer type |
| Difference across allocations | No portable meaning | Undefined, do not trace a value |

Carry an index shadow beside every pointer and convert each arithmetic step into index arithmetic. Differences become subtractions of indices, comparisons become index comparisons, and out of bounds steps become visible as indices outside the valid range.

## Use the one-past pointer as a boundary only

The [Microsoft Learn additive operators reference](https://learn.microsoft.com/en-us/cpp/cpp/additive-operators-plus-and) describes pointer addition and subtraction within an array. The fixture uses one-past as the end of a half-open range and checks its length without dereferencing it.

```cpp
#include <cassert>
#include <iostream>

int main()
{
    const int readings[]{1, 4, 9};
    const int* const start = readings;
    const int* const end = start + 3;
    int total{0};
    for (const int* current = start; current != end; ++current) {
        total += *current;
    }
    assert(end - start == 3 && total == 14);
    std::cout << total << '\n';
}
```

The loop reads three valid array elements and compares the cursor to the end sentinel before applying indirection. Subtracting these two pointers yields the number of array positions between them. The arithmetic assumption is that both address values refer into the same array or one past it. For separate objects do not infer a meaningful traversal order or byte length from subtracting their addresses. A test of the sum and range size preserves both pieces of the range contract.

```oca-walkthrough
{
  "id": "cpa-l-4-3-flow",
  "platform": "C++ associate programming",
  "mode": "flow",
  "title": "Trace a half-open array range",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Set both bounds"
    },
    {
      "id": "step1",
      "label": "Check before reading"
    },
    {
      "id": "step2",
      "label": "Stop at the sentinel"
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
      "label": "Set both bounds",
      "note": "Start points to the first element and end points one past the last.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Check before reading",
      "note": "Each loop comparison precedes dereferencing the cursor.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Stop at the sentinel",
      "note": "At end the condition is false, and the sentinel is never dereferenced.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Limit pointer differences to the owning array

- Adding a byte count to a typed pointer and landing inside an element.
- Dereferencing the one past end sentinel pointer at loop exit.
- Subtracting pointers from different allocations and expecting a meaningful count.
- Forming a pointer beyond the one past end position by arithmetic.
- Expecting a difference result in bytes instead of in elements.
- Using relational comparison across unrelated objects to order their addresses.

## Evaluate valid pointer positions for the exam

- Convert pointer arithmetic into element index arithmetic.
- Compute pointer differences within one array as index gaps.
- Use the one past end sentinel with equality loop tests.
- State that the sentinel may be compared but never dereferenced.
- Reject arithmetic and difference across unrelated allocations.

## Check where iteration stops and how many values it read

- Pointer arithmetic steps between elements of one array object.
- Adding an integer to a pointer offsets the element index by that amount.
- Subtracting pointers in one array yields an element count difference.
- Relational comparisons are defined within one array object including its end.
- Equality comparisons test whether two pointers designate the same element.
