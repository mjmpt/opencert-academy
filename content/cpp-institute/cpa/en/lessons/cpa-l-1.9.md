---
id: cpa-l-1.9
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-1.9]
lang: en
title: "Declaration modifiers: signed, unsigned, static and const"
summary: "signed and unsigned select the value range interpretation of an integer type. static at namespace or block scope changes linkage or lifetime according to context. A block scope static keeps one object with a lifetime spanning the whole run. const makes an object read only after initialisation and binds qualifier placement to meaning. const interacts with pointers in two distinct positions that must not be confused."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/fundamental-types-cpp
    title: "Built-in types (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["Built-in types", "integral"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A report unexpectedly retains its call count

A settings module needs a counter that must survive between calls without becoming visible to other files, a limit that no function may change, and a loop variable that must never wrap below zero. The first draft makes the counter a global, the limit a plain variable, and the loop variable signed, inviting edits from the wrong places. The fix uses the four declaration modifiers in their four precise jobs, each in the scope where that job is defined.
## Signedness, const qualifiers, and static storage
### signed and unsigned as range selectors

The keywords signed and unsigned qualify integer types. Unsigned types represent zero and positive values and wrap modulo one more than the maximum on overflow, which is defined behaviour. Signed types represent negative, zero and positive values, and signed arithmetic overflow is undefined behaviour. Plain signed alone means signed int, plain unsigned alone means unsigned int, and the modifier may appear on either side of short, long and long long spellings. Character types have their own signedness rules: signed char is always signed, unsigned char is always unsigned, and plain char follows the target default while remaining a distinct type from both. Converting between signed and unsigned types of matching width preserves bits and changes interpretation, as traced in the conversion lesson.

Choosing unsigned for a loop counter or a size is correct when negative values are impossible by construction, and choosing signed is correct when arithmetic may cross zero. The dangerous case is a mixed expression where usual conversions quietly pick the unsigned common type, turning a negative test false. Reviewers therefore look for casts at signedness boundaries and for loop conditions written so the counter type matches the comparison. Exam items ask which range a declared type can hold, what value a wrap produces, and which spelling names unsigned int. Those three questions cover most of the signed and unsigned syllabus surface.

### static for linkage and for lifetime

At namespace scope, static gives a variable or function internal linkage: the name is visible only within its translation unit, which is the classic way to hide module state from other files. Inside a function, static gives a block scope variable static storage duration: one object is created and initialised once, retains its value between calls, and lives until program termination. A member declared static belongs to the class as a whole rather than to each object, and functions may access it without an object, a fact the classes block uses for shared counters. The three uses share one keyword and three contexts, and naming the context is the entire skill. Initialisation of a block scope static happens the first time control reaches its declaration, after which the initialiser does not run again.

The scenario counter needs the block scope form: one call count per function, invisible elsewhere, persistent across calls. A namespace scope static would instead hide a file level variable from other translation units while still sharing it among all functions in the file. A class static member shares one value across all instances of a class. Exam items place static in each of the three contexts and ask who can see the name and how long the object lives. Answering with the context named first prevents the common error of describing lifetime when the question asked about visibility, or the reverse.

### const for read only objects and qualified pointers

The const qualifier makes an object read only after initialisation. A const int must receive a value at declaration and cannot be assigned afterwards. A const object passed by const reference lets a function read without copying and without permission to modify, which is the standard read only parameter form developed in the functions block. For pointers, placement decides meaning. A pointer to const int, written with const before the pointee type, forbids modification through the pointer while the pointee itself may change through other handles. A const pointer to int, written with const after the star in the declaration spelling, forbids reseating the pointer while still permitting modification of the pointee. A pointer to const int that is itself const forbids both. Reading the declaration from the variable name outward is the reliable parsing habit.

Const also applies to member functions in the classes block, where it promises not to modify the object on which the function runs. At this objective level the essential facts are init once and read only thereafter, the three pointer const placements, and the use of const reference parameters for read only access to large objects. A const variable whose initialiser depends on run time input is still const, because constness governs assignment after initialisation rather than compile time known values. constexpr is a separate stronger promise about constant evaluation and is not required here, and treating the two keywords as synonyms is a recognised distractor pattern.

## Observe a static local value across repeated calls

The program keeps a persistent call counter with a block scope static, protects a limit with const, counts with an unsigned variable, and prints values through both pointer const arrangements.

```cpp
#include <iostream>
int tally() {
    static int calls = 0;
    ++calls;
    return calls;
}
int main() {
    const int limit = 3;
    int value = 10;
    const int* readOnlyView = &value;
    int* const fixedPointer = &value;
    unsigned int remaining = 3u;
    --remaining;
    int first = tally();
    int second = tally();
    *fixedPointer += 1;
    std::cout << first << " " << second << " " << limit << " " << remaining << "\n";
    std::cout << *readOnlyView << " " << value << "\n";
    return 0;
}
```

The tally function declares its counter static inside the block. The first call initialises it to zero, increments it to one and returns one. The second call skips the initialiser, increments the same stored object to two and returns two. That persistence across calls with file local visibility is exactly the block scope static contract. A non static local would restart at zero on every call and print one twice.

The limit is const initialised to 3 and only read afterwards. The read only view points at value without permission to modify through it, while the fixed pointer may not be reseated but may modify value through dereference, raising it from 10 to 11. The unsigned remaining starts at 3 and a decrement leaves 2, safely inside the unsigned range. The final line prints the same current value 11 through both the ordinary variable and the read only view, confirming that modifying through one handle is visible through every other handle to the same object. No assignment to limit and no reseat of fixedPointer appears, because both would be compile errors.

The program prints:

```text
1 2 3 2
11 11
```

### Comparison table

| Modifier and context | Visibility or lifetime effect | Value effect |
| --- | --- | --- |
| unsigned int variable | Ordinary scope | Stores zero and positive values, wraps on overflow |
| static inside a function | Function local name, run long lifetime | Initialised once, retains value between calls |
| static at namespace scope | One translation unit only | File private state |
| const int | Ordinary scope | Read only after initialisation |
| Pointer to const | Pointee protected through this pointer | Reads allowed, writes through it forbidden |
| Const pointer | Pointer variable protected | Reseating forbidden, pointee writes allowed |

Name the context before the effect: which scope holds the declaration decides whether static changes visibility, lifetime, or class sharing. The same habit separates the two pointer const positions by asking which object the qualifier guards.

## Observe a static local without confusing it with automatic state

The [Microsoft Learn storage classes reference](https://learn.microsoft.com/en-us/cpp/cpp/storage-classes-cpp) describes a static local's lifetime. The [const reference](https://learn.microsoft.com/en-us/cpp/cpp/const-cpp) explains a read-only object declaration. The fixture checks which state survives two short calls.

```cpp
#include <cassert>
#include <iostream>

unsigned visit()
{
    static unsigned calls{0};
    const unsigned step{1};
    calls += step;
    return calls;
}

int main()
{
    const unsigned first = visit();
    const unsigned second = visit();
    assert(first == 1u && second == 2u);
    std::cout << first << ' ' << second << '\n';
}
```

The static local persists between calls. The automatic const step is available during each call and is not modified. The fixture is single-threaded and intentionally tests one increment per call. If a counter in production can be used concurrently, define the concurrency and ownership policy independently; the static modifier alone does not make increments atomic.

## Read modifiers in the context of their declaration

- Describing namespace scope static as lifetime extension when its job is internal linkage.
- Expecting a block scope static initialiser to run on every call.
- Writing a const pointer as if it also made the pointee read only.
- Trying to assign a const object after its declaration instead of initialising it there.
- Letting an unsigned counter decrement below zero and expecting a negative value.
- Confusing const with constexpr as if both promised compile time evaluation.

## Trace storage lifetime and mutability for the exam

- State the range and wrap behaviour of an unsigned type.
- Name the visibility and lifetime effect of static in each context.
- Distinguish a pointer to const from a const pointer.
- Recognise that a const object must be initialised at declaration.
- Predict a persistent counter trace built on a block scope static.

## Test separate calls before relying on persisted state

- signed and unsigned select the value range interpretation of an integer type.
- static at namespace or block scope changes linkage or lifetime according to context.
- A block scope static keeps one object with a lifetime spanning the whole run.
- const makes an object read only after initialisation and binds qualifier placement to meaning.
- const interacts with pointers in two distinct positions that must not be confused.
