---
id: cpa-l-4.2
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-4.2]
lang: en
title: "Dereferencing pointers and the address-of operator"
summary: "The address-of operator yields a pointer to its operand object. Dereference yields the object stored at the pointed to address. The two operators are inverses on a valid binding. Dereference of a null or dangling pointer is undefined behaviour. Arrow access combines dereference with member selection for objects."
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
## A helper should update a member in a caller-owned record

A settings routine receives the address of a caller setting and must update the setting itself, but a first version updates only its local address copy and the caller setting never changes. A second version dereferences a handle after the target object has gone out of scope and prints garbage. The repair separates handle assignment from pointee assignment, guards the null case from the pointer lesson pattern, and keeps every dereference aimed at a live object.
## Address-of, indirection, and pointer lifetime
### Address-of: from object to handle

The unary address-of operator, written as an ampersand before one operand, yields a pointer value that designates that operand object. Its operand must be an lvalue designating an object or a function, because only entities with storage addresses can be pointed at. The result type is a pointer to the operand type, so `&stored` for an int stored has type pointer to int. Taking the address of a temporary or of a literal is ill formed for ordinary objects, which is why pointer parameters that need mutation require caller variables with homes. The address value itself is an implementation specific number or no number at all in the abstract machine, and correct code compares addresses for equality and difference without printing or interpreting the raw numeric form.

Address-of and dereference are emphasised as a pair because each undoes the other on a valid binding: the address of the dereferenced pointer is the original pointer, and dereferencing the address of an object yields that object. That inverse law is the mechanical check behind most pointer traces. When a trace reaches `*&stored`, the inner address operation and outer dereference cancel and the value is simply stored. When a trace reaches `&*ptr` for a valid ptr, the result is ptr unchanged. Exam items dress that cancellation inside larger expressions, and recognising the inverse pair collapses them instantly.

### Dereference: from handle to object

The unary dereference operator, written as a star before a pointer operand, designates the object stored at that address. The result is an lvalue of the pointee type, so it can be read in expressions and written as an assignment target. Assigning `*ptr = 20;` stores 20 into the pointee object, while assigning `ptr = nullptr;` stores null into the pointer variable, and confusing those two assignment targets is the scenario bug in its purest form. Dereference requires a valid pointer: non null and designating a live object of the pointee type for the current lifetime. Dereferencing null, an indeterminate pointer, or a dangling pointer whose pointee lifetime has ended is undefined behaviour with no portable printed result.

Subscripting a pointer, as in `ptr[2]`, is defined as dereferencing the pointer offset by two, which ties this lesson to the arithmetic lesson that follows. Member access through a pointer to an object uses the arrow operator, defined as dereference followed by dot selection on the resulting object. Function calls through a function pointer use call syntax directly on the pointer variable. Each access form therefore has one dereference story underneath it, and a trace that expands subscript and arrow into explicit dereference removes any doubt about which object is reached.

### Lifetime and the dangling danger

A pointer binding is only as good as the pointee lifetime behind it. When a block scope object ends, every pointer to it dangles, and reading or writing through the dangling handle is undefined even when the memory bytes happen to survive. Returning the address of a local variable is the canonical dangling construction, because the local lifetime ends at return while the returned handle lives on in the caller. The compiler warns about returning a local address in many cases, and the warning must be treated as an error. References returned to locals dangle by the same law in the functions block, since a reference is a non reseatable alias with the same lifetime dependence.

Safe pointer practice therefore pairs every binding with a lifetime argument: the pointee outlives every use through the handle, or the handle is reset to nullptr at the moment the pointee dies. The nullptr test pattern from the passing lesson is the runtime half of that discipline. Escape analysis in review asks one question per handle: which object, declared where, ending when. The practice program keeps every pointee alive in main scope for the whole trace, updates the pointee through dereference, reseats only the handle in a separate variable, and prints pointee values rather than addresses, so each inverse law application is observable without depending on representation numbers.

## Trace a controlled update through a live address

The program binds handles to live objects in main, updates pointees through dereference, accesses a struct through arrow syntax, and shows the inverse cancellation in a nested expression.

```cpp
#include <iostream>
struct Setting {
    int level = 4;
    int mode = 1;
};
int main() {
    int stored = 10;
    int* ptr = &stored;
    *ptr = 20;
    Setting cfg;
    Setting* view = &cfg;
    view->level = 7;
    int cancelled = *&stored;
    int* sameHandle = &*ptr;
    bool sameBinding = (sameHandle == ptr);
    std::cout << stored << " " << cfg.level << " " << cfg.mode << " " << cancelled << " " << sameBinding << "\n";
    return 0;
}
```

The assignment `*ptr=20` designates the int object stored through the handle ptr and stores 20 into it, so the direct variable read prints 20. Had the code assigned nullptr to ptr instead, stored would have remained 10 while the handle changed, which is the target confusion the lesson names. The struct pointee is reached through view with arrow access, setting level to 7 while mode keeps its member initialiser value 1, and both facts print from the object through ordinary dot access in the output statement.

The nested expression `*&stored` first takes the address of stored and then dereferences it, cancelling to the object itself, so cancelled receives 20. The handle expression `&*ptr` dereferences a valid pointer and retakes its address, yielding the original handle value, so sameHandle compares equal to ptr and sameBinding prints 1. Both cancellations are exact identities on valid bindings and need no runtime support to predict. Every pointee in the program lives in main scope until after the final print, so no dereference in the trace is dangling.

The program prints:

```text
20 7 1 20 1
```

### Comparison table

| Expression | Designates | Assignment effect |
| --- | --- | --- |
| `&stored` | Address handle for stored | Binds a pointer variable to stored |
| `*ptr` | The pointee object itself | Writes into the pointee object |
| `ptr = nullptr` | The pointer variable itself | Clears the handle, pointee untouched |
| `&*ptr` | Original handle value | Identity on a valid binding |
| `*&stored` | The stored object itself | Identity on any named object |
| `view->level` | Member through the pointee | Writes the member of the pointee |

Expand arrow and subscript forms into dereference during a trace, then apply the inverse cancellations. The assignment target after expansion names the object that actually changes, which resolves most pointer write questions.

## Update a live object through a borrowed pointer

The [Microsoft Learn indirection operator reference](https://learn.microsoft.com/en-us/cpp/cpp/indirection-operator-star) documents using an object pointer to refer to its target. The adapted fixture defines a null-aware update with a single live record.

```cpp
#include <cassert>
#include <iostream>

bool mark(int* address)
{
    if (address == nullptr) {
        return false;
    }
    *address = 9;
    return true;
}

int main()
{
    int record{3};
    int* chosen = &record;
    assert(mark(chosen));
    assert(chosen == &record && record == 9);
    assert(!mark(nullptr));
    std::cout << record << '\n';
}
```

An address-of expression obtains the location of record. The assignment through the indirection expression updates that object without rebinding chosen. The fixture also tests absence separately so a caller does not assume every pointer has a target. A nonnull pointer still requires a valid lifetime. In this example the local record lives for the full duration of both tested operations.

## Keep the pointer assignment distinct from its target

- Assigning to the pointer variable while expecting the pointee value to change.
- Dereferencing a null or uninitialised handle and expecting a recoverable error.
- Returning the address of a local object and using the dangling handle in the caller.
- Taking the address of a temporary that has no durable object behind it.
- Reading arrow access as two unrelated operators instead of dereference plus member selection.
- Printing an address numeric value and treating its digits as portable information.

## Read pointer expressions for the exam

- Apply the address-of and dereference inverse laws in nested expressions.
- State the assignment target difference between handle and pointee writes.
- Expand arrow and subscript access into dereference for tracing.
- Name undefined behaviour cases for null and dangling dereference.
- Bind a pointer with ampersand to objects of scalar, array and struct types.

## Verify the pointed-to value and the address separately

- The address-of operator yields a pointer to its operand object.
- Dereference yields the object stored at the pointed to address.
- The two operators are inverses on a valid binding.
- Dereference of a null or dangling pointer is undefined behaviour.
- Arrow access combines dereference with member selection for objects.
