---
id: cpa-l-1.7b
exam: cpa
exam_version: "exam version CPA-21-02 (Active); CPA-21-01 (Retired). Syllabus date not stated."
objective_ids: [cpa-1.7]
lang: en
title: "Structures, unions and enumerations as aggregates"
summary: "['A struct groups named members of possibly different types into one aggregate object.', 'A union stores its members in overlapping storage and only one member is active at a time.', 'An enumeration defines named integer constants for a small set of meaningful values.', 'enum class enumerators are scoped and typed, unlike plain enum enumerators.', 'Member access uses dot for objects and arrow for pointers to objects.']"
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-10
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/fundamental-types-cpp
    title: "Built-in types (Microsoft Learn)"
    checked: 2026-12-10
    expect: ["Built-in types", "integral"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A configuration record must travel as one unit holding a port number, a retry count and an enabled flag, while a status code must be one of a small named set and a raw packet overlays an integer view on the same bytes as four individual bytes. The team needs the three aggregate tools separated: a struct for a bundle of values, an enum for named choices, and a union only for deliberate storage overlap.
## What you need to know
### Structures as named bundles

A struct definition lists named members of possibly different types, and an object of that struct type holds one storage slot per member in declaration order with possible padding between members. Brace initialisation fills members in declaration order, and omitted trailing members are value initialised. Member access on an object uses the dot operator, as in `cfg.port`, while access through a pointer to the struct uses the arrow operator, as in `cfgPtr->port`, which is equivalent to dereferencing the pointer and then applying dot. A struct with only public members and no constructors behaves as a plain aggregate, and modern C++ allows member initialisers and member functions in structs as well, blurring the old structure versus class folklore. The syllabus distinction that matters operationally is the default member access: struct members are public by default, class members are private by default, a point the classes block develops fully.

Structs nest inside vectors, arrays and other structs, and a vector of structs is the standard in memory table for records with mixed field types. Copying a struct object copies each member, and assignment does the same when the compiler generated operations are used. Passing a struct by value copies the bundle, while passing by const reference reads it in place. Exam items trace field values after brace initialisation, after assignment through dot or arrow, and after a range loop that modifies elements through a reference variable. Padding means sizeof a struct can exceed the sum of member sizes, so byte counting questions must use sizeof on the object rather than adding member sizes by hand.

### Unions as overlapping storage

A union declares members that all begin at the same address, so the storage is large enough for the largest member and only one member is active at a time. Writing through one member and reading through a different member of an object type is restricted by the standard, with a narrow common initial sequence exception for related standard layout types and with char access to the underlying bytes being the classic safe pattern. The honest summary for associate level work is that a union is a deliberate type punning device for low level layouts, not a general container. Reading the inactive member gives unspecified or undefined results depending on the member kinds, and exam items exploit exactly that by asking which reading is defined.

The classic defined use is a tagged union inside a larger design, where a separate tag member records which alternative is active and code reads only that alternative. Modern C++ usually prefers std::variant for type safe alternatives, but the syllabus objective names unions, so the recognition fact is storage overlap plus the one active member rule. A union object also has restrictions on non trivial members in its classic form, and brace initialisation initialises the first named member. Byte overlay examples with an array of unsigned char members read the representation legally, because character access to object bytes is permitted and is how serialisation code inspects stored values.

### Enumerations as named value sets

An enumeration defines a type whose enumerators are named constants with integer values. A plain enum assigns values from zero upward unless an enumerator gives an explicit value, and later enumerators continue from the previous value plus one. Plain enumerators leak into the enclosing scope and convert implicitly to integers, which can cause name collisions and silent arithmetic. An enum class declares a strongly typed scoped enumeration whose enumerators are reached through the enum name, as in `Mode::fast`, and values do not convert implicitly to integers. The scoped form is the modern default for new code, and the syllabus expects recognition of both forms because legacy headers still expose plain enums.

Enumerations model a closed set of choices such as a status code, a direction, or a protocol level. Switch statements over an enum class are exhaustive in intent and the compiler can warn about a missing enumerator. Storing an enum in a variable and comparing it with another enumerator of the same type is the normal use, while printing it needs a cast to its underlying integer type unless an overload is provided. Underlying types can be fixed with a colon clause such as `: unsigned int` to pin the storage choice. Exam items assign enumerator values from an explicit starting value and from gaps, and they test the scope difference between plain and scoped forms.

## How it works in practice

The program bundles a configuration record in a struct, stores a status choice in a scoped enum, and overlays bytes through a union read through its character member.

```cpp
#include <iostream>
#include <cstddef>
enum class Level : int { low = 2, mid, high = 9 };
struct Config {
    int port = 8080;
    int retries = 3;
    bool enabled = true;
};
union Word {
    unsigned int whole;
    unsigned char bytes[4];
};
int main() {
    Config cfg{9000, 2, false};
    Config* ptr = &cfg;
    ptr->port = 9001;
    Level level = Level::mid;
    Word word;
    word.whole = 1u;
    int midValue = static_cast<int>(level);
    std::cout << cfg.port << " " << cfg.retries << " " << cfg.enabled << "\n";
    std::cout << midValue << " " << static_cast<int>(Level::high) << "\n";
    std::cout << static_cast<int>(word.bytes[0]) << "\n";
    return 0;
}
```

The struct is brace initialised in declaration order, so the port starts at 9000, retries at 2 and enabled at false, overriding the member default initialisers for the fields actually listed. Assigning through the pointer with arrow changes the port to 9001, which the later dot access prints from the same object. The record is one object with three named fields, and both access spellings reach the same storage because the pointer holds the object address.

The enum values follow the assignment rule: low is explicitly 2, mid continues at 3, and high jumps to the explicit 9. Casting the scoped enum to int gives 3 for mid, which is printed. The union stores one unsigned int with value 1, and reading the first byte member gives the low byte of that representation on the little endian target used for the sample, printing 1. That byte reading is the permitted character access pattern. Reading a different sized integer member after writing whole would be the undefined pattern the lesson warns against, and no such read appears in the program.

The program prints:

```text
9001 2 0
3 9
1
```

### Comparison table

| Tool | Storage rule | Selection rule |
| --- | --- | --- |
| struct | One slot per member, possibly with padding | All members are simultaneously active |
| union | All members share one storage region | Exactly one member is active |
| enum class | One enumerator value in a fixed underlying type | Enumerators are scoped by the enum name |
| plain enum | One enumerator value in an integer compatible type | Enumerators leak into the enclosing scope |

Ask the storage question first: simultaneous fields point to a struct, overlapping alternatives point to a union, and a closed choice set points to an enumeration. The access syntax then follows from whether the handle is an object or a pointer.

## Common pitfalls

- Adding member sizes by hand and forgetting padding between struct members.
- Reading an inactive union member of a different type and expecting a defined value.
- Assuming plain enum enumerators start at one when they start at zero by default.
- Using a plain enumerator name without its enum prefix after declaring an enum class.
- Mixing dot and arrow access so the wrong operator is applied to the handle in hand.
- Expecting whole struct assignment to share storage instead of copying each member.

## Exam focus

- Trace struct field values after brace initialisation and pointer assignment.
- State the storage rule that separates struct from union.
- Compute enumerator values with explicit values and with continuation.
- Distinguish scoped enum class access from plain enum scope leakage.
- Choose dot or arrow access from whether the handle is an object or a pointer.

## Summary

- A struct groups named members of possibly different types into one aggregate object.
- A union stores its members in overlapping storage and only one member is active at a time.
- An enumeration defines named integer constants for a small set of meaningful values.
- enum class enumerators are scoped and typed, unlike plain enum enumerators.
- Member access uses dot for objects and arrow for pointers to objects.
