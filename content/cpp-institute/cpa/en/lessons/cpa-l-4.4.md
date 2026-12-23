---
id: cpa-l-4.4
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-4.4]
lang: en
title: "Dynamic memory with new, delete and delete[]"
summary: "new allocates storage and constructs an object, returning a pointer to it. delete destroys the object and releases its storage for reuse. Arrays allocated with new[] require delete[] with matching brackets. Overwriting a sole pointer to allocated storage leaks that storage. A dangling pointer after delete must be reset or go out of use."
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
## A dynamic array's cleanup must match its allocation

A report builds a table whose row count arrives at run time, allocates it with a scalar form, and later frees it with the array form after a refactor, corrupting the heap on some runs. A second leak appears when a retry loop overwrites the only pointer to a fresh allocation before freeing the previous one. The repair matches allocation and release forms pair by pair, nulls pointers after release, and uses container types where ownership can be automatic.
## Array allocation, lifetime, and ownership
### new for single objects and new[] for arrays

The new expression allocates raw storage, constructs an object or array of objects in it, and returns a pointer to the first constructed object. The scalar form `new int` creates one int, initialising it to zero in the value initialisation spelling `new int()` or leaving it indeterminate in the plain spelling. The array form `new int[count]` creates count default initialised elements and requires a run time convertible count. A failed scalar allocation throws std::bad_alloc by default in modern code rather than returning null, a behaviour difference from the oldest C style forms that exam items may still probe by recognition. Dynamic objects have no scope block lifetime: they live until an explicit delete or program termination reclaims the storage, whichever the contract intends.

Constructors run during allocation and destructors run during release, which makes new and delete the manual pair behind every owning container. An array allocation with a class element type runs the default constructor per element, and the matching array delete runs each destructor in reverse order. Mismatched forms, scalar delete on an array allocation or array delete on a scalar allocation, are undefined behaviour even when a given allocator tolerates the pairing in a test run. Exam items match the two forms by structure first and treat any mismatch as the defect, before tracing any values touched through the pointers.

### delete, delete[] and the dangling state

The delete expression destroys the pointed to object and releases its storage to the allocator for reuse. After delete, the pointer variable still holds the old address value unless the program assigns a new value such as nullptr to it; the pointer is then dangling and any use of its old value, including dereference and comparison against the pointee, is undefined territory apart from assignment over it. Resetting to nullptr after delete turns the dangling state into a testable absence state that the null guard pattern handles. Double deletion of the same storage is undefined behaviour, typically heap corruption, and the reset discipline prevents it by making the second release a no-op in guarded patterns or a visible null case in traced code.

Deleting nullptr is defined and does nothing, which makes guarded cleanup uniform. Deleting a pointer that was never allocated by new, such as the address of a stack variable, is undefined behaviour because the storage did not come from the allocator. Ownership discipline is the human half of the mechanism: exactly one owner pointer releases each allocation exactly once, transfers of ownership are documented, and borrowed pointers are never deleted. Raw owning pointers in new code are largely replaced by smart pointers and containers, which the pointers source page emphasises, while this syllabus objective retains the raw pair as the foundational mechanism those tools automate.

### Leaks and their prevention

A memory leak occurs when allocated storage becomes unreachable with no pointer remaining to release it. The retry loop in the scenario leaks on every pass after the first because the assignment overwrites the sole handle before the previous block is released. Leaks also occur on early return paths that skip a delete, on exception paths that unwind past manual cleanup, and on overwrite of a handle during reassignment to a fresh allocation. A long running process leaks toward exhaustion, while a short process may exit with operating system reclamation hiding the defect until a valgrind style tool or a long run exposes it. Exam items trace handle assignments over a sequence of allocations and releases and ask how many blocks remain reachable at each point.

Prevention patterns are mechanical. Allocate into a local handle, release the old block before overwriting the handle, reset to nullptr after release, and place releases on every exit path including early returns. Containers such as vector and string, and smart pointers such as unique_ptr in modern code, move the release into destructors that run on every exit path automatically. The practice program allocates a scalar int and a three element array, writes through both, releases each with its matching form, resets both handles to nullptr, and prints only values read before release plus the null tests after reset. That trace separates reachable storage from freed storage without ever printing address numbers.

## Count destruction on a matching delete expression

The program allocates one int and one three element array with the matching new forms, reads values through both, releases each with its matching delete form, resets the handles to nullptr, and prints the null tests.

```cpp
#include <iostream>
int main() {
    int* single = new int(7);
    int* block = new int[3];
    block[0] = 5;
    block[1] = 9;
    block[2] = 2;
    int sum = *single + block[0] + block[1] + block[2];
    delete single;
    single = nullptr;
    delete[] block;
    block = nullptr;
    bool singleGone = (single == nullptr);
    bool blockGone = (block == nullptr);
    std::cout << sum << " " << singleGone << " " << blockGone << "\n";
    return 0;
}
```

The scalar allocation constructs one int with value 7, and the array allocation constructs three ints whose elements are then assigned 5, 9 and 2 through subscripting. The sum reads the scalar through dereference and the array through indices before any release happens, giving 7 plus 5 plus 9 plus 2, which is 23. Reading after release would be a dangling use, so the trace order reads first and releases second by construction.

The scalar handle is released with scalar delete, the array handle with array delete, and each handle is immediately reset to nullptr. The delete of a null pointer in a later cleanup would be a defined no-op under the same pattern. Both null tests therefore print 1, and the printed line is 23 followed by two ones. No block remains reachable and unreleased at the end of main, and no handle retains a dangling address value after its reset, which together discharge the leak and dangling obligations of the objective.

The program prints:

```text
23 1 1
```

### Comparison table

| Allocation form | Matching release | Reset discipline |
| --- | --- | --- |
| `new int(v)` scalar | `delete ptr` | Assign nullptr after release |
| `new int[count]` array | `delete[] ptr` | Assign nullptr after release |
| `new Config(args)` object | `delete ptr` runs the destructor | Ownership transfer documented |
| No allocation, null handle | delete on nullptr does nothing | Guarded cleanup stays uniform |
| Stack object address | No delete allowed | Lifetime ends at scope exit |

Pair forms structurally before tracing values: scalar with scalar, array with brackets, and object pointer with its destructor. Then follow handles: every release is followed by a reset, and every dereference precedes its release.

## Confirm complete cleanup of a three-element allocation

The [Microsoft Learn new and delete operators reference](https://learn.microsoft.com/en-us/cpp/cpp/new-and-delete-operators) distinguishes single-object and array forms. The local fixture counts three destructor calls from a matched allocation and release.

```cpp
#include <cassert>
#include <iostream>

struct Record {
    static int destroyed;
    int id{};
    ~Record() { ++destroyed; }
};

int Record::destroyed = 0;

int main()
{
    Record* owned = new Record[3]{};
    owned[0].id = 14;
    assert(owned[0].id == 14);
    delete[] owned;
    owned = nullptr;
    assert(Record::destroyed == 3 && owned == nullptr);
    std::cout << Record::destroyed << '\n';
}
```

The valid access occurs only during the allocation lifetime. Matching delete[] destroys all initialized elements, releases their storage, and the sole local owner is then set to null. Other aliases would not be updated by that assignment. For application state that needs automatic cleanup across regular and exceptional exits, prefer an owning container such as vector or a matching smart pointer. The raw fixture here tests the exam's allocation and release forms directly without running an invalid variant.

```oca-walkthrough
{
  "id": "cpa-l-4-4-flow",
  "platform": "C++ associate programming",
  "mode": "flow",
  "title": "Track cleanup from a matched array release",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Allocate three records"
    },
    {
      "id": "step1",
      "label": "Use only the live range"
    },
    {
      "id": "step2",
      "label": "Release every element"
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
      "label": "Allocate three records",
      "note": "The array form creates and initializes three objects.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Use only the live range",
      "note": "The report assigns its sample ID to the first valid element.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Release every element",
      "note": "delete[] destroys the three records and releases the allocation.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Keep borrowed and owning pointers distinct

- Releasing an array allocation with scalar delete or the reverse pairing.
- Overwriting the sole pointer to a live allocation and leaking the block.
- Using a pointer after delete without resetting it to nullptr first.
- Deleting the same allocation twice through two copied handles.
- Deleting the address of a stack object that never came from the allocator.
- Skipping release on an early return path and leaking on that exit only.

## Recognize new, delete, and delete[] for the exam

- Match new with delete and new[] with delete[] by structure.
- State that delete on nullptr is defined and does nothing.
- Describe the dangling state and the reset to nullptr remedy.
- Trace reachable allocation counts through overwrite sequences.
- Name constructor and destructor runs paired with allocation and release.

## Verify cleanup without exercising invalid memory use

- new allocates storage and constructs an object, returning a pointer to it.
- delete destroys the object and releases its storage for reuse.
- Arrays allocated with new[] require delete[] with matching brackets.
- Overwriting a sole pointer to allocated storage leaks that storage.
- A dangling pointer after delete must be reset or go out of use.
