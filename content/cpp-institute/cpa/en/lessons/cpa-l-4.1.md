---
id: cpa-l-4.1
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-4.1]
lang: en
title: "Declaring and initialising pointers to variables, objects, functions and aggregates"
summary: "A pointer variable stores the address of an object of a compatible type. Initialisation with the address operator binds the pointer to a live object. nullptr is the typed null value for a pointer with no pointee. Arrays decay to pointers to their first element in most expressions. Function pointers store function addresses and are called through the pointer."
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
## A callback and a data field use different pointer types

A registry keeps a handle to the currently selected record, an array walker starts at the first element, and a dispatcher chooses between two report functions by address. The first draft declares an untyped handle initialised to zero, prints a variable through the handle name instead of through dereference, and calls a function pointer as if it held the function name. The repair declares each pointer with its pointee type, initialises it from an address expression, and uses it according to whether the pointee is data or code.
## Pointers to objects, aggregate members, and functions
### Pointer declarations and the pointee type

A pointer declaration names a pointee type followed by a star and the pointer variable name, as in `int* ptr;`. The star in a declaration is part of the declarator spelling and does not dereference anything at declaration time. The pointee type is a compatibility contract: an int pointer may hold addresses of int objects, and storing an address of a different incompatible type without a cast is a compile error. The void pointer type is the generic address holder that can receive any object address implicitly and must be cast back before dereference. Pointer variables themselves are ordinary objects with size, lifetime and assignment rules of their own, distinct from the objects they point at. Initialising a pointer from the address of a named object with the ampersand operator is the fundamental binding act this objective tests.

An uninitialised pointer holds an indeterminate address value, and using it before assignment is undefined behaviour. The disciplined forms are initialising at declaration from a known object, or initialising to nullptr when no pointee exists yet. The literal zero and the macro NULL convert to null pointer values for compatibility, while nullptr is the typed modern spelling with its own type std::nullptr_t that converts to every pointer type. Exam declarations ask which initialisations compile for a given pointee type, which values a pointer may hold before its first object assignment, and whether a declaration or a dereference is being described by a star in a given line.

### Pointers to objects, arrays and aggregates

A pointer to a class or struct object is initialised exactly like a pointer to a scalar: with the address of an object of that type. Member access through such a pointer uses the arrow operator, which combines dereference and dot selection in one spelling. An array name in an expression generally decays to a pointer to its first element, so `int* first = values;` binds the pointer to the element at index zero without an ampersand. Taking the address of an array element with `&values[2]` binds to that later element, and pointer arithmetic from there walks the aggregate. A pointer to a whole array has a distinct type that includes the array bound and is rarely needed at this level beyond recognition.

Aggregate pointees include strings, vectors, and user structs, all reached by the same ampersand and arrow rules. A pointer to a vector element remains valid only while that element storage lives and the vector does not reallocate, a lifetime caveat the dynamic memory lesson completes. Initialising a pointer from a function return that yields an address, such as a factory returning a pointer, transfers the binding responsibility to the factory contract. Exam items combine decay, first element addressing, and arrow access in short traces, and the mechanical method is to name the pointee object for every pointer variable before evaluating any member access through it.

### Pointers to functions

A function has an address, and a function pointer variable stores that address with a declaration that names the function signature: return type, star, variable name in parentheses, and parameter types. The declaration `int (*operation)(int)` declares a pointer that may hold the address of a function taking an int and returning an int. Initialisation writes the function name, with or without an ampersand, and both spellings name the function address in modern C++. Calling through the pointer uses function call syntax on the pointer variable, and the parentheses of the dummy parameter list in a declaration are the classic reading trap: the parenthesised star group binds tighter than the parameter list, which is why the declaration is written that way.

Function pointers enable dispatch tables and callbacks that the scenario dispatcher needs, and they convert to and from void pointers only through the cast rules that respect representation limits. Comparing function pointers for equality with nullptr and with the same named function is meaningful, while arithmetic on function pointers is not part of the language. A function pointer variable is uninitialised until assigned a function address or nullptr, and calling through an uninitialised or null function pointer is undefined behaviour. Exam items read the declaration spelling, assign two functions to one pointer variable in turn, and predict which body runs for each call through the variable.

## Invoke a function pointer with a live record

The program binds a pointer to an int object, a pointer to the first array element, and a function pointer assigned two functions in turn, printing through each handle in the mode its pointee allows.

```cpp
#include <iostream>
int triple(int value) {
    return value * 3;
}
int negate(int value) {
    return -value;
}
int main() {
    int stored = 8;
    int* ptr = &stored;
    int values[3] = {5, 9, 2};
    int* first = values;
    int (*operation)(int) = triple;
    int viaFirst = operation(4);
    operation = negate;
    int viaSecond = operation(4);
    int* nothing = nullptr;
    std::cout << *ptr << " " << first[1] << " " << viaFirst << " " << viaSecond << " " << (nothing == nullptr) << "\n";
    return 0;
}
```

The pointer ptr is initialised from the address of stored, so dereferencing it in the print yields the int value 8. The pointer first is initialised from the array name, which decays to the address of element zero, and subscripting through it at index 1 reaches the second element value 9 exactly as direct array indexing would. Both bindings follow the same rule: name a live object address at initialisation, then reach the object through the handle in the syntax its kind requires.

The function pointer operation first holds the address of triple, so the call through it with argument 4 runs the triple body and yields 12. Reassigning the same pointer variable to the address of negate changes which function later calls select, and the second call yields `-4`. The pointer variable itself was never rebound to a data object, because its pointee type is a function signature rather than int. The null pointer nothing compares equal to nullptr and prints 1 for that test. No call is attempted through nothing, which would be undefined behaviour rather than a fifth printed value.

The program prints:

```text
8 9 12 -4 1
```

### Comparison table

| Pointer kind | Initialised from | Reached by |
| --- | --- | --- |
| Pointer to int object | `&stored` | Dereference and simple assignment targets |
| Pointer to first array element | Array name or `&values[0]` | Subscripting and pointer arithmetic |
| Pointer to struct object | `&cfg` | Arrow member access |
| Function pointer | Function name or `&functionName` | Call syntax on the pointer variable |
| Null pointer | nullptr literal | Comparison tests, never dereference or call |

For every pointer declaration, state the pointee type and the object bound at initialisation. The pointee kind then dictates the access syntax, and mismatched syntax is visible before any value tracing begins.

## Use a typed function pointer with an aggregate record

The [Microsoft Learn pointer reference](https://learn.microsoft.com/en-us/cpp/cpp/pointers-cpp) distinguishes pointers to object and function types. The [function pointers reference](https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp#function-pointers) shows the parentheses that bind a pointer declarator. The adapted report uses a callback to read an ordinary structure.

```cpp
#include <cassert>
#include <iostream>

struct Reading {
    int units;
};

int inspect(const Reading& reading)
{
    return reading.units;
}

int main()
{
    using Inspector = int (*)(const Reading&);
    const Reading reading{7};
    const Reading* selected = &reading;
    Inspector action = nullptr;
    assert(action == nullptr);
    action = &inspect;
    assert(action(*selected) == 7);
    std::cout << action(*selected) << '\n';
}
```

The object pointer provides a live reading, and the function pointer designates code with a matching parameter and result type. The declaration's parentheses distinguish this type from a function declaration returning a pointer. On the null path the fixture checks presence without calling it. Treat function and object addresses according to their respective types. Neither null check substitutes for the lifetime contract of a borrowed object passed to the function.

```oca-walkthrough
{
  "id": "cpa-l-4-1-flow",
  "platform": "C++ associate programming",
  "mode": "flow",
  "title": "Use two different pointer roles for one report",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Select a live object"
    },
    {
      "id": "step1",
      "label": "Bind the matching callback"
    },
    {
      "id": "step2",
      "label": "Apply the callback"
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
      "label": "Select a live object",
      "note": "The Reading pointer refers to a local object that remains alive.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Bind the matching callback",
      "note": "The Inspector function pointer receives the address of inspect.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Apply the callback",
      "note": "Dereferencing the object supplies the argument to the validated callback.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Check pointer declarations before matching interfaces

- Declaring a pointer without a pointee object or nullptr and then using its indeterminate address.
- Printing the pointer variable while expecting the pointed to value to appear.
- Reading function pointer declarations without the parenthesised star group.
- Assigning a data address to a function pointer variable whose pointee type is a signature.
- Using zero as a modern null spelling in new code instead of nullptr.
- Forgetting that array decay binds to element zero without an ampersand expression.

## Recognize pointer declarations in short exam snippets

- Match a pointer declaration to its pointee type and bound object.
- State the value held by a nullptr initialised pointer variable.
- Trace subscript access through a pointer bound to an array first element.
- Read and assign a function pointer declaration with its parenthesised group.
- Distinguish declaration stars from dereference stars by position.

## Test a selected target and an unset target

- A pointer variable stores the address of an object of a compatible type.
- Initialisation with the address operator binds the pointer to a live object.
- nullptr is the typed null value for a pointer with no pointee.
- Arrays decay to pointers to their first element in most expressions.
- Function pointers store function addresses and are called through the pointer.
