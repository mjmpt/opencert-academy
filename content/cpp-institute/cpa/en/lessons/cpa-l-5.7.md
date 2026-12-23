---
id: cpa-l-5.7
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-5.7]
lang: en
title: "Virtual functions, overriding and const members"
summary: "A virtual base function dispatches to the derived override for the dynamic object type. An overriding function must match the base signature to override it. Hiding a virtual function with a different signature stops base dispatch for that name. A virtual destructor ensures complete cleanup through a base pointer delete. Const member functions cannot modify ordinary members of the object."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/virtual-functions
    title: "Virtual Functions (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["virtual function", "derived class"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A const caller must reach the intended override

A shape report calls a draw operation through base pointers and each derived shape must print its own letter, while a base pointer delete must run the derived cleanup before the base cleanup. The first draft declares the base function without virtual, so every call prints the base letter, and a derived function with an added parameter hides the base name instead of overriding it. The repair marks the base operation virtual, matches signatures exactly, adds a virtual destructor, and const qualifies the read only report operations.
## Virtual member signatures and const access
### Virtual dispatch through base handles

Declaring a member function virtual in a base class makes calls through a pointer or reference to that base dispatch to the override in the dynamic type of the complete object. The static type of the handle decides which functions are visible at the call site, while the dynamic type decides which body runs for virtual functions among those visible functions. Non virtual calls always resolve to the body of the static handle type, which is the behaviour the scenario draft exhibits. Every override of a virtual function is itself virtual whether or not the keyword repeats in the derived declaration, and repeating virtual or adding override states the intent and enables compiler checking of the match. The override specifier turns a signature mismatch from silent hiding into a compile error, which is the recommended modern spelling.

Qualifying a virtual call with the class scope resolution operator suppresses virtual dispatch for that call and names the exact body to run, which is the escape hatch for a derived override that needs to invoke a specific base implementation directly. Calling a virtual function from a constructor or destructor during object creation dispatches only to the class currently being constructed or destroyed, because the complete dynamic type is not yet or no longer present. Those two suppression settings are the standard exam probes beyond the basic dispatch trace. The practice program shows plain dispatch through base pointers, the primary skill, with qualified suppression named as the recognition counterpart.

### Override, hiding and signature matching

An override must match the base virtual function in parameter types, cv qualification of the implicit object, ref qualification where present, and return type compatibility under the covariant return allowance for related pointers and references. A derived function with the same name but different parameters does not override; it hides every base function of that name in derived scope lookup, including the virtual one for calls written in derived scope. Calls written through a base handle still dispatch virtually to a true override of the base signature when one exists in the dynamic type. That split between derived scope hiding and base handle dispatch is the subtlest discrimination in this objective and the one exam stems probe with an extra parameter in the derived declaration.

A pure virtual function declared with the suffix `= 0` makes its class abstract: no direct object of that class can be created, and every concrete derived class must supply an override to become instantiable. Abstract bases are the purest publish a contract form from the principles lesson. A class with a pure virtual destructor still needs a definition for that destructor, a spelling curiosity that follows from derived destruction chaining into the base body. Virtual functions cannot be static, because dispatch needs an implicit object whose dynamic type selects the body. Exam items classify candidate derived declarations as override, hiding, or compile error under override checking, using signature matching as the whole method.

### const objects and const member functions

Declaring a member function const qualifies its implicit this parameter as a pointer to const, so ordinary data members are read only inside the body. Calling a const member function on a non const object is allowed, while calling a non const member function on a const object is ill formed. Overload twins differing only in const qualification select the const twin for const objects and the mutable twin for mutable objects in contexts where the chosen body may write, as the operator lesson introduced. Mutable data members are the deliberate exception that remain writable inside const member functions for caches and bookkeeping state, a recognition item beyond the core trace. Static members are not governed by the constness of an object call and follow their own access rules.

Const correctness composes upward: a const member function may call only const member functions on its object, may pass the object by const reference safely, and returns values that cannot be used to mutate the object unless a mutable member or an explicit cast escapes the discipline. Base handlers that take const base references therefore call const virtual operations safely on every derived variant. The practice program marks every read operation const, stores objects as mutable locals, calls them normally, and deletes a derived object through a base pointer whose virtual destructor guarantee is stated in the walkthrough rather than printed. The printed letters prove dispatch, and the destructor rule protects the same program pattern at cleanup time.

## Verify dispatch through a const base reference

The program dispatches a virtual letter operation through base pointers to two derived overrides, deletes one derived object through its base pointer, and marks the read operations const.

```cpp
#include <iostream>
class Shape {
public:
    virtual char letter() const { return 'B'; }
    virtual ~Shape() = default;
};
class Circle : public Shape {
public:
    char letter() const override { return 'C'; }
};
class Square : public Shape {
public:
    char letter() const override { return 'S'; }
};
int main() {
    Shape* items[2];
    Circle circle;
    Square square;
    items[0] = &circle;
    items[1] = &square;
    Shape* heapShape = new Circle;
    char heapLetter = heapShape->letter();
    delete heapShape;
    std::cout << items[0]->letter() << items[1]->letter() << heapLetter << "\n";
    return 0;
}
```

Both array elements hold base pointers, yet the first call dispatches to the Circle override and prints C, while the second dispatches to the Square override and prints S. The static type at both call sites is identical, so the differing letters prove selection by dynamic object type under the virtual declaration. Removing virtual from the base declaration would make both calls execute the base body and print B twice, which is the scenario defect in one keyword.

The heap object is allocated as a Circle, read through a base pointer with the same dispatch result C stored before release, and deleted through that base pointer. Because the base destructor is virtual, deletion runs the Circle destructor path first and then the Shape destructor, completing the object cleanup even though the static handle type is the base. With a non virtual base destructor that same delete spelling would be undefined behaviour for the derived part. The printed letters are C, S and C with no separators from the character output calls, and every read operation is const qualified so the mutable stack objects and the heap object all accept the calls under const correctness.

The program prints:

```text
CSC
```

### Comparison table

| Declaration pairing | Derived scope call | Base handle call |
| --- | --- | --- |
| Base virtual, derived same signature | Derived body | Derived override body dispatched |
| Base virtual, derived different parameters | Derived hiding body | Base virtual dispatch continues separately |
| Base non virtual, derived same name | Derived body by hiding | Base body by static type |
| Qualified call with scope operator | Named class body directly | Virtual dispatch suppressed |
| Pure virtual base function | Derived must override to instantiate | Base object creation forbidden |

Classify a derived declaration by signature equality first: exact match overrides, different parameters hide, and the override keyword converts a mismatch into a compile error. Then name the handle static type and the object dynamic type for every call trace.

## Confirm that a const override is selected through the base

The [Microsoft Learn virtual functions reference](https://learn.microsoft.com/en-us/cpp/cpp/virtual-functions) describes runtime dispatch. Its [override specifier reference](https://learn.microsoft.com/en-us/cpp/cpp/override-specifier) describes checking that a declaration actually overrides a base virtual member. The fixture calls through a const reference.

```cpp
#include <cassert>
#include <iostream>

struct Reader {
    virtual ~Reader() = default;
    virtual int count() const { return 1; }
};

struct Buffered : Reader {
    int count() const override { return 4; }
};

int inspect(const Reader& reader)
{
    return reader.count();
}

int main()
{
    const Reader baseline;
    const Buffered buffered;
    assert(inspect(baseline) == 1);
    assert(inspect(buffered) == 4);
    std::cout << inspect(buffered) << '\n';
}
```

The virtual member is callable on the const reference, and its const-qualified override dispatches to Buffered as expected. Omitting const on the derived declaration would change its signature. With override present, the compiler diagnoses that mismatch. The native assertions verify both the baseline behavior and the case where the caller holds the base interface for a derived object.

```oca-walkthrough
{
  "id": "cpa-l-5-7-flow",
  "platform": "C++ associate programming",
  "mode": "flow",
  "title": "Dispatch a const virtual member through its base interface",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Bind the const base reference"
    },
    {
      "id": "step1",
      "label": "Match the const-qualified override"
    },
    {
      "id": "step2",
      "label": "Check the runtime result"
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
      "label": "Bind the const base reference",
      "note": "The same caller accepts either a Reader or a Buffered object.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Match the const-qualified override",
      "note": "Buffered uses the exact const signature and the override specifier verifies the relation.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Check the runtime result",
      "note": "The derived object returns four even through the Reader interface.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Match const qualifiers when overriding methods

- Forgetting virtual in the base and expecting derived bodies through base handles.
- Adding a parameter to a derived function and calling the result an override.
- Deleting a derived object through a base pointer with a non virtual destructor.
- Calling a non const member function on a const object.
- Expecting virtual dispatch to reach the final derived type during base construction.
- Omitting override and letting a signature typo degrade into silent hiding.

## Recognize overriding and overloading for the exam

- Trace virtual dispatch by dynamic type through base handles.
- Classify override versus hiding by signature matching.
- State the virtual destructor rule for polymorphic deletion.
- Apply const member qualification to read only operations.
- Recognise pure virtual functions and abstract base classes.

## Test polymorphic behavior through a base interface

- A virtual base function dispatches to the derived override for the dynamic object type.
- An overriding function must match the base signature to override it.
- Hiding a virtual function with a different signature stops base dispatch for that name.
- A virtual destructor ensures complete cleanup through a base pointer delete.
- Const member functions cannot modify ordinary members of the object.
