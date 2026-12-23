---
id: cpa-l-3.4b
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-3.4]
lang: en
title: "Passing arguments by pointer and comparing the three forms"
summary: "A pointer parameter receives an address copied by value into the callee. Dereferencing the parameter reaches the caller object while the pointer itself stays local. A null pointer argument signals absence and must be tested before dereference. Pointer parameters can be reseated inside the callee without affecting the caller pointer. Const placement on pointer parameters separates pointee protection from pointer protection."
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
## An optional address must not be dereferenced blindly

An optional sensor reading is passed to a recorder that must store the value only when a reading exists, and a configuration routine must update a caller setting through the handle it receives. The first draft dereferences the handle without a presence test and crashes on the absent case, while a second fault reseats the local handle and expects the caller handle to move with it. The repair tests for null before every dereference and documents that only the pointee, never the caller pointer variable, is shared.
## Pointer parameters, reference aliases, and local rebinding
### The pointer parameter mechanism

A pointer parameter is a value parameter whose type is a pointer type. The caller evaluates an address, usually with the address operator, and that address value is copied into the callee parameter object. Inside the callee, dereferencing the parameter reaches the caller object, while assigning a new address to the parameter changes only the local copy. That asymmetry is the whole mechanism: shared pointee, private pointer variable. Passing a pointer to a function that writes through it is the classic output parameter pattern that predates references and remains necessary for optional arguments, arrays, and interfaces that must signal absence. The callee receives no automatic knowledge of the pointee lifetime, so contracts about validity travel in documentation and null tests.

Pointer parameters accept the address of any object of a compatible type, a pointer variable passed onward, an array name decaying to a pointer to its first element, and nullptr for absence. A const pointee pointer such as a parameter of type pointer to const int receives the address of a read only view and forbids writes through dereference. A const pointer parameter forbids reseating the local copy, which is rarely useful for parameters and is regularly confused with pointee constness in exam items. Writing the qualifier position in words during a trace, pointee protected or pointer protected, removes that confusion.

### Null as an absence signal

The null pointer value, written nullptr in modern code, compares equal to no object address and must never be dereferenced. Functions receiving pointer parameters that may be null test the parameter first and branch around every dereference. The test reads naturally as `if (ptr != nullptr)` before reading or writing through ptr, and short-circuit logic can combine it with a guarded dereference in one condition. Dereferencing null is undefined behaviour, typically a crash, and no handler in ordinary code rescues it reliably. Exam items include a null argument call and ask for the printed result, and the correct answer always comes from the guarded branch that prints the absence message instead of a pointee value.

Pointer parameters also express optionality of the whole argument in a way references cannot, because a reference must always bind to some object. That expressive difference is the reason pointers survive beside references in the standard library and in C interfaces. The price is discipline: every dereference needs a guard, every lifetime assumption needs stating, and ownership of the pointee stays with the caller unless the contract says otherwise. The practice program passes a valid address for the present case, where the recorder adds through the pointer, and nullptr for the absent case, where the recorder prints a marker instead of touching memory.

### Value, reference and pointer side by side

The three mechanisms form one comparison the exam asks in several wordings. Pass by value copies the argument object and shares nothing. Pass by reference aliases the caller object under a parameter name and shares the object but not the handle, since no handle exists. Pass by pointer copies an address handle and shares the pointee through dereference, with null available as an absence value. Mutation visibility follows directly: never for value and const reference, always permitted for mutable reference and for pointee writes through a non const pointer. Reseating vocabulary applies only to the pointer form, binding vocabulary only to the reference form, and copying vocabulary chiefly to the value form.

Choosing among the forms is a contract decision with a performance footnote. Small scalars by value, large read only objects by const reference, mandatory caller objects by mutable reference, and optional or absent capable arguments by pointer cover most syllabus designs. A function that must reseat the caller pointer itself needs a pointer to pointer parameter, a level of indirection the syllabus mentions through pointer declarations without making it a core tracing skill. The practice program keeps to one indirection level and prints the pointee change beside the unchanged caller pointer arithmetic, so the shared pointee and private handle facts are both observable in one trace.

## Verify an optional pointed-to update

The program passes a valid address to a recorder that adds through the pointer, then passes nullptr to the same recorder, which prints an absence marker without dereferencing.

```cpp
#include <iostream>
void record(int* slot, int amount) {
    if (slot == nullptr) {
        std::cout << "absent ";
        return;
    }
    *slot += amount;
}
int main() {
    int stored = 10;
    int* handle = &stored;
    record(handle, 5);
    record(nullptr, 5);
    int* localCopy = handle;
    localCopy = nullptr;
    std::cout << stored << " " << (handle != nullptr) << "\n";
    return 0;
}
```

The first call copies the address of stored into the slot parameter. The null test fails, so execution dereferences slot and adds 5 to the caller object, raising stored from 10 to 15. The pointer variable handle in main still holds the same address, because the callee copy was never reseated in this call and a reseat would have affected only the copy in any case. The second call passes nullptr, the guard prints absent, and the bare return exits before any dereference can occur.

The localCopy experiment sets a second pointer variable in main to the same address and then assigns nullptr to that local variable. The printed output line deliberately avoids printing raw addresses, and the stored value prints 15, proving that reseating one handle never disturbed the object or the other handle. A printed address would be implementation specific and would also be the wrong teaching point. The observable contract is exactly the asymmetry stated in the lesson: pointee shared, handle private, null guarded.

The program prints:

```text
absent 15 1
```

### Comparison table

| Aspect | By value | By reference | By pointer |
| --- | --- | --- | --- |
| What the callee receives | A copy of the argument object | An alias name for the object | A copy of an address value |
| Caller object mutation | Never through the parameter | Yes for mutable reference | Yes through dereference |
| Absence signal | A sentinel value must be chosen | None, binding is mandatory | nullptr natively |
| Reseating effect | Not applicable to objects | Not applicable, binding is fixed | Local handle only, caller handle intact |
| Argument forms accepted | Values and temporaries | Lvalues for mutable form | Addresses and null |

Name the shared thing in every trace: nothing for value, the object for reference, and the pointee for pointer. The null test then sits naturally in the pointer column and nowhere else.

## Return a successful update without reassigning the caller pointer

The [Microsoft Learn functions reference](https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp) contrasts value and reference parameters. The [nullptr reference](https://learn.microsoft.com/en-us/cpp/cpp/nullptr) describes marking the absence of an object pointer. The example uses a pointer value copied into a helper and validates it before indirection.

```cpp
#include <cassert>
#include <iostream>

bool mark(int* selected)
{
    if (selected == nullptr) {
        return false;
    }
    *selected += 2;
    selected = nullptr;
    return true;
}

int main()
{
    int units{7};
    int* option = &units;
    assert(mark(option));
    assert(option == &units && units == 9);
    assert(!mark(nullptr));
    std::cout << units << '\n';
}
```

The pointed-to update changes the caller's live integer. Assigning null to the local pointer parameter does not change option because the address was passed by value. Optional absence is handled before dereferencing. In a real interface, a non-null address still needs a lifetime guarantee from the caller. Test the absence path and a live value separately.

```oca-walkthrough
{
  "id": "cpa-l-3-4b-flow",
  "platform": "C++ associate programming",
  "mode": "flow",
  "title": "Trace a copied pointer and its target",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Copy the live address"
    },
    {
      "id": "step1",
      "label": "Modify the designated object"
    },
    {
      "id": "step2",
      "label": "Reassign the local pointer"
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
      "label": "Copy the live address",
      "note": "The pointer parameter receives a copy of the caller's address.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Modify the designated object",
      "note": "Dereferencing the validated pointer updates the caller's units.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Reassign the local pointer",
      "note": "Clearing the local pointer does not change the caller's pointer variable.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Keep a copied address separate from its target

- Dereferencing a pointer parameter before a null test in the absent case.
- Expecting a reseat of the callee pointer copy to move the caller pointer variable.
- Confusing a const pointer parameter with a pointer to const pointee.
- Passing a large object by value when the contract only needs optional read access.
- Writing through a pointer to const parameter and expecting it to compile.
- Printing a raw address as a trace value instead of the pointee state it reaches.

## Recognize null and caller mutation for the exam

- State that a pointer parameter is an address copied by value.
- Guard every dereference with a null test for optional arguments.
- Distinguish pointee sharing from handle sharing in a trace.
- Choose pointer passing when absence must be representable.
- Read const placement on pointer parameters by guarded object.

## Check copied pointer state and pointed-to state

- A pointer parameter receives an address copied by value into the callee.
- Dereferencing the parameter reaches the caller object while the pointer itself stays local.
- A null pointer argument signals absence and must be tested before dereference.
- Pointer parameters can be reseated inside the callee without affecting the caller pointer.
- Const placement on pointer parameters separates pointee protection from pointer protection.
