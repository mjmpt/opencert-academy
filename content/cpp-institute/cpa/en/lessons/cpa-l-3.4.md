---
id: cpa-l-3.4
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-3.4]
lang: en
title: "Passing arguments by value and by reference"
summary: "Pass by value copies each argument into a fresh parameter object. Pass by lvalue reference binds the parameter directly to the caller object. Pass by const reference reads the caller object without a defensive copy. Mutations through a reference parameter are visible to the caller. References must be initialised and cannot be reseated to another object."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp
    title: "Functions (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["A function is a block of code", "parameter list"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A helper mutates a caller value unexpectedly

A tally routine must add an amount to a caller counter, while a reporting routine must read a long message without copying it and must never alter it. A first design passes everything by value, so the tally never changes the caller counter and the report copies a large string on every call. The repair passes the tally target by mutable reference and the message by const reference, making the mutation contract visible in the parameter types.
## Value and reference parameter objects
### Pass by value: independent copies

Pass by value initialises each parameter as a new object copied from its argument. Assignments to the parameter modify only that copy, and the caller object is unchanged when the function returns. Copying can be expensive for large class objects such as long strings and vectors, although copy elision and move semantics soften the cost in return paths. Value parameters are the right default for small scalar inputs, for inputs the function needs to own and modify privately, and for types intended to be handed over permanently. The classic exam trace calls a function that increments its parameter and then prints the caller variable unchanged, and the unchanged print is the signature of value semantics.

Value parameters also accept any expression of a convertible type, including literals and temporaries, because the copy is materialised from the argument value. That permissiveness is a convenience for small inputs and a trap for large ones, where passing a temporary string by value still constructs a parameter string. Performance judgement at associate level is qualitative: small built in types by value, large class types by const reference when read only access suffices, and mutable reference only when caller mutation is the documented purpose.

### Pass by lvalue reference: the caller object itself

An lvalue reference parameter binds directly to the caller object, so the parameter name is an alias for that object during the call. Assignments through the reference name modify the caller variable, parameter reads see current caller state, and no copy is made on entry. A reference must be initialised when declared, and the binding cannot be reseated later because assigning to a reference name assigns to the referred object. Arguments must be lvalues of a compatible type, so literals and temporaries cannot bind to a non const lvalue reference parameter. That binding restriction is itself a useful guard: a function that demands a mutable reference announces that it needs an object with a durable home.

Reference parameters are the standard channel for output results that a single return value cannot carry, and for in place tally updates in the scenario. They also serve as the honest mutable contract in reviews: a reference parameter in a declaration tells every caller that its argument may change during the call. Const reference parameters keep the no copy benefit while forbidding modification through the parameter, so read only access to large objects is stated in the type. The contrast between the three parameter forms is a comparison table the exam revisits in the pointer lesson with a third mechanism.

### Choosing the parameter form by contract

Contract first, mechanism second is the selection discipline. A function that only reads a small integer takes it by value and pays nothing measurable. A function that reads a large string takes it by const reference and pays no copy. A function that must update the caller counter takes it by mutable reference, or by pointer with an explicit null contract in the split lesson, and documents the mutation. A function that needs its own scratch copy to sort or normalise may take by value deliberately, even for a large type, because ownership of the copy is the point. Those four contracts cover the parameter design space at this level.

The practice program implements the tally and the report from the scenario with the two reference forms, plus a value helper that proves caller invariance by contrast. The counter increments through the reference name and the caller prints the new total. The length reporter reads a constructed string through a const reference and returns its size without copying. The value helper increments its private copy while the caller variable stays fixed. Three parameter types, three observable contracts, one printed trace that separates them without any ambiguous wording.

## Compare a returned copy with an in-place update

The program updates a counter through a mutable reference, reads a string through a const reference, and contrasts both with a value parameter whose increments stay private.

```cpp
#include <iostream>
#include <string>
void addTo(int& target, int amount) {
    target += amount;
}
int textSize(const std::string& text) {
    return static_cast<int>(text.size());
}
void bumpCopy(int value) {
    ++value;
}
int main() {
    int total = 10;
    addTo(total, 5);
    std::string message = "ready";
    int len = textSize(message);
    int plain = 7;
    bumpCopy(plain);
    std::cout << total << " " << len << " " << plain << "\n";
    return 0;
}
```

The addTo call binds target directly to total, so the statement `target+=amount` adds 5 to the caller object itself. Total prints 15 after the call, which is impossible under value semantics and is the defining observable of reference binding. The amount parameter is passed by value as a small int copy, which is the economical form for that input and is never needed after the call.

The textSize call binds its const reference parameter to message without copying the string, reads size 5, and returns it through the int return type, stored as len. The bumpCopy call copies plain into a private parameter, increments the copy to 8 inside the function, and discards it at return, leaving plain printing 7. The final line is therefore 15, 5 and 7. Each value isolates one contract: mutation visible, read without copy, and mutation invisible.

The program prints:

```text
15 5 7
```

### Comparison table

| Parameter form | Caller object after call | Copy made | Expression arguments allowed |
| --- | --- | --- | --- |
| By value | Unchanged by callee writes | Yes, a fresh parameter object | Yes, including temporaries |
| By mutable reference | Modified through the alias | No | Lvalues only |
| By const reference | Unchanged, writes forbidden | No | Yes, temporaries bind too |
| By pointer | Modified through dereference when non null | No, the address is copied | Addresses of objects |

Read the parameter type as the contract sentence: value means private copy, mutable reference means caller mutation by alias, and const reference means read only access without a copy. The mutation visibility in a trace confirms which sentence was operative.

## Apply the same adjustment to a copy and to an alias

The [Microsoft Learn references example](https://learn.microsoft.com/en-us/cpp/cpp/references-cpp) describes references as alternate names for objects. The [functions reference](https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp) discusses parameter passing. This fixture compares adjusted values while checking which integer changed in the caller.

```cpp
#include <cassert>
#include <iostream>

int adjusted(int units)
{
    return ++units;
}

void adjust_in_place(int& units)
{
    ++units;
}

int main()
{
    int original{5};
    const int result = adjusted(original);
    assert(result == 6 && original == 5);
    adjust_in_place(original);
    assert(original == 6);
    std::cout << result << ' ' << original << '\n';
}
```

The first parameter is a local copy. The second refers to the caller's integer. Both calculations eventually show six in this fixture, so the intermediate check is the evidence that distinguishes their effects. For a read-only parameter that borrows an existing object, a const reference can document the intent to avoid mutation through it. Verify the behavior actually promised to the caller, including whether the argument is changed.

## Make ownership and mutating intent visible

- Passing a tally target by value and expecting the caller variable to change.
- Binding a literal to a non const lvalue reference parameter.
- Trying to reseat a reference parameter to a different object mid function.
- Copying a large string by value into a read only reporter on every call.
- Forgetting that const reference forbids writes through the parameter name.
- Returning a reference to a local parameter copy and handing back a dangling alias.

## Recognize pass-by-value and reference behavior

- Predict caller state after mutation through a reference parameter.
- State that references must be initialised and cannot be reseated.
- Choose const reference for read only access to a large object.
- Explain why temporaries cannot bind to a mutable lvalue reference.
- Contrast value copy invisibility with reference alias visibility.

## Check caller state as well as result

- Pass by value copies each argument into a fresh parameter object.
- Pass by lvalue reference binds the parameter directly to the caller object.
- Pass by const reference reads the caller object without a defensive copy.
- Mutations through a reference parameter are visible to the caller.
- References must be initialised and cannot be reseated to another object.
