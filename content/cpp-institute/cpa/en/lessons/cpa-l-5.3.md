---
id: cpa-l-5.3
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-5.3]
lang: en
title: "Constructors and destructors: default construction and cleanup"
summary: "A constructor initialises a new object and shares the class name with no return type. A default constructor can be called with no arguments. Declaring any constructor suppresses the implicit default constructor. A destructor cleans up an object automatically at the end of its lifetime. Member initialiser lists run before constructor bodies in declaration order."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/constructors-cpp
    title: "Constructors (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["member initializer list", "explicit"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A scoped helper must clean up at the end of its lifetime

A report object holds a title and a row count that must start at safe values, and a handful of temporary reports must release their buffers when their block ends. A first draft declares a two argument constructor and then tries to declare a plain report array, which fails because no default constructor exists any more. The repair gives the class an explicit default constructor, initialises members in the initialiser list, and writes a destructor whose trace proves automatic cleanup at scope exit.
## Construction, default state, and destruction order
### Constructor basics and overload sets

A constructor has the same name as its class, no return type, and a parameter list that selects among overloaded constructors at each creation point. The default constructor is the one callable with no arguments, either written with an empty parameter list or formed by parameters that all carry defaults. When a class declares no constructors at all, the compiler supplies an implicit default constructor that value initialises members in the classic model. Declaring any constructor, even a one argument form, suppresses that implicit default constructor, so the plain array declaration in the scenario fails until a default form is written or added by defaults. Brace initialisation and direct initialisation select constructors by the same overload rules as function calls, with initializer list constructors preferred in brace form when viable.

Constructors typically sit in the public section so outside code can create objects, while a private constructor restricts creation to members and friends for controlled factory patterns. A constructor may be declared explicit to forbid implicit conversions in the copy lesson treatment. Member initialiser lists appear after the parameter list and a colon, initialising base subobjects and members in declaration order regardless of the written list order, before the constructor body runs. Const members and reference members must be initialised there, because they cannot be assigned in the body. Exam items trace which constructor runs for each creation spelling and in what order members and bases are initialised.

### Default construction in practice

Default construction happens for plain declarations, for array elements with a bracket count, for members of other objects that lack initialisers, and for static objects at program start. Each of those sites needs a viable default constructor, and the suppression rule is therefore a frequent compile failure diagnosis: adding a convenience constructor broke three unrelated creation sites that relied on the implicit form. The fix is usually to write the default constructor explicitly alongside the convenience form, often delegating or sharing the initialiser list logic. Members with in class initialisers keep those values when a constructor does not override them, which makes the implicit default constructor useful for simple aggregate like classes in the classic model.

The most vexing parse lurks at declaration sites: `Counter c();` inside a function declares a function returning a Counter rather than an object, because the parser prefers a declaration reading. Brace initialisation `Counter c{};` removes the ambiguity and selects the default constructor unmistakably. Exam items include that spelling trap alongside trace items. The professional habit is to prefer braces for default constructed locals that need no arguments, reserving parentheses for direct initialisation with arguments. Knowing both the suppression rule and the parse trap covers the default constructor surface of this objective.

### Destructors and automatic cleanup

A destructor has the class name preceded by a tilde, takes no parameters, returns nothing, and cannot be overloaded. It runs automatically when an object lifetime ends: at block scope exit in reverse construction order, at return unwinding, at delete release, and at program termination for static objects. The compiler supplies an implicit destructor that destroys members in reverse declaration order when no user destructor exists. A user written destructor is the cleanup hook for resources the constructor acquired, and its automatic invocation on every exit path is the foundation under exceptions, containers, and smart pointers. Writing output in a destructor, as the practice program does, makes the automatic timing directly observable in a trace.

Declaring a destructor changes the implicit generation of other special members in the classic model, a copy and move subtlety the split lesson develops. A class with a base subobject destroys the derived part first and then runs the base destructor, and virtual destructors in polymorphic bases extend that chain to the dynamic type, which the virtual lesson formalises. For this lesson the core skills are naming the destructor spelling, stating when it runs, ordering multiple destructions in reverse construction order, and diagnosing the suppressed default constructor after a first user constructor is added. Those four skills answer the majority of constructor and destructor items at associate level.

## Verify the counter before and after a nested scope

The program constructs a report object by default and by arguments, destroys block scope objects in reverse order with destructor output, and keeps a heap object alive until its explicit delete.

```cpp
#include <iostream>
#include <string>
class Report {
    std::string title;
    int rows;
public:
    Report() : title("empty"), rows(0) {
        std::cout << "made ";
    }
    Report(const std::string& name, int count) : title(name), rows(count) {
        std::cout << "made ";
    }
    ~Report() {
        std::cout << "gone ";
    }
    int rowCount() const {
        return rows;
    }
};
int main() {
    Report* heap = new Report("heap", 4);
    {
        Report first;
        Report second("daily", 9);
        std::cout << first.rowCount() << " " << second.rowCount() << " ";
    }
    std::cout << heap->rowCount() << " ";
    delete heap;
    std::cout << "end\n";
    return 0;
}
```

The heap allocation selects the two argument constructor and prints made, then the block declares the default constructed first report, printing made again with rows zero, and the named second report, printing made a third time with rows nine. The row counts print 0 and 9 in construction order of the two locals. Leaving the block destroys second before first in reverse construction order, printing gone twice at block exit, before any later statement in main runs.

After the block, the heap object is still alive because dynamic lifetime ignores block scope, so its row count prints 4, and only the explicit delete runs its destructor, printing the third gone before the final end token. The full printed sequence is three made tokens, the two counts, two gone tokens, the heap count, one gone token, and end. That sequence proves the three lifetime rules at once: block objects die at scope exit in reverse order, heap objects live until delete, and the destructor runs automatically on both paths without any explicit call in the program text.

The program prints:

```text
made made made 0 9 gone gone 4 gone end
```

### Comparison table

| Creation site | Constructor needed | Destructor timing |
| --- | --- | --- |
| Plain declaration `Report r;` | Default constructor | Block exit in reverse order |
| Argument declaration | Matching overload by arguments | As per its storage duration |
| Array of objects `Report r[3];` | Default constructor per element | Reverse element order at exit |
| Heap object from new | Selected overload at allocation | Explicit delete expression |
| Static object | Default or selected at start up | Program termination |

Separate creation selection from lifetime timing. The creation spelling picks the constructor by overload rules, while the storage duration picks the destructor moment, and conflating the two moments is the usual source of order errors in traces.

## Count live objects through automatic cleanup

The [Microsoft Learn constructors reference](https://learn.microsoft.com/en-us/cpp/cpp/constructors-cpp) describes default constructors. Its [destructors reference](https://learn.microsoft.com/en-us/cpp/cpp/destructors-cpp) describes destruction of automatic objects at scope exit. This fixture uses a separate integer trace rather than a real external resource.

```cpp
#include <cassert>
#include <iostream>

struct ScopeReport {
    static int live;
    ScopeReport() { ++live; }
    ~ScopeReport() { --live; }
    ScopeReport(const ScopeReport&) = delete;
};

int ScopeReport::live = 0;

int main()
{
    assert(ScopeReport::live == 0);
    {
        ScopeReport first;
        ScopeReport second;
        assert(ScopeReport::live == 2);
    }
    assert(ScopeReport::live == 0);
    std::cout << ScopeReport::live << '\n';
}
```

Each constructor records its creation and each destructor reverses that count. The objects created inside the block leave scope at its closing brace and are destroyed in reverse construction order. This fixture tests the final count rather than relying on a manually invoked destructor. Copying is explicitly disabled because the simple trace only counts normal construction calls. A real scope owner should similarly define how copying and moving affect its resource.

```oca-walkthrough
{
  "id": "cpa-l-5-3-flow",
  "platform": "C++ associate programming",
  "mode": "flow",
  "title": "Observe automatic construction and destruction",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Construct both guards"
    },
    {
      "id": "step1",
      "label": "Verify the active scope"
    },
    {
      "id": "step2",
      "label": "Leave the block"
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
      "label": "Construct both guards",
      "note": "The two declarations increment the class-wide live-object count.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Verify the active scope",
      "note": "Both objects are still alive while control remains inside the block.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Leave the block",
      "note": "The automatic objects are destroyed in reverse order and the live count returns to zero.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Keep destructor behavior non-throwing and observable

- Expecting the implicit default constructor to survive after declaring any other constructor.
- Writing `Report r();` and creating a function declaration instead of an object.
- Calling a destructor explicitly as a cleanup routine instead of letting lifetime end it.
- Expecting a heap object to die at the end of the enclosing block.
- Initialising const or reference members in the constructor body instead of the list.
- Assuming member initialisation follows written list order rather than declaration order.

## Trace construction and cleanup for the exam

- Select constructors for declarations with and without arguments.
- State the suppression rule for the implicit default constructor.
- Place destructor runs on scope exit, return, delete and termination.
- Order destructions in reverse construction order.
- Recognise the most vexing parse declaration trap.

## Verify lifecycle without manual destruction

- A constructor initialises a new object and shares the class name with no return type.
- A default constructor can be called with no arguments.
- Declaring any constructor suppresses the implicit default constructor.
- A destructor cleans up an object automatically at the end of its lifetime.
- Member initialiser lists run before constructor bodies in declaration order.
