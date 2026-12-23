---
id: cpa-l-5.5
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-5.5]
lang: en
title: "Inheritance: single and multiple, visibility and access levels"
summary: "A derived class inherits accessible members from its base classes. Public inheritance preserves the base access of inherited members. Protected inheritance lowers public base members to protected in the derived class. Private inheritance makes inherited members private to the derived class. Multiple inheritance can create ambiguous member paths that need qualification."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/inheritance-cpp
    title: "Inheritance (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["Single inheritance", "Multiple base classes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Multiple inheritance creates an ambiguous shared component

A report family shares an identity block from a common base, adds a hardware base on one branch, and restricts a legacy branch so its inherited interface stays internal. The first draft inherits privately by default and outside callers lose the base interface, while a diamond branch makes an owner name ambiguous for the compiler. The repair states the inheritance access explicitly per branch, qualifies ambiguous members, and documents which base subobject each path reaches.
## Base classes, access levels, and virtual inheritance
### Single inheritance mechanics

A derived class definition lists its base classes after a colon, each with an inheritance access specifier and the base class name, as in `class TempSensor : public Sensor`. Public inheritance preserves the access level of base members in the derived interface: public stays public, protected stays protected, and private base members remain inaccessible to the derived class even though the derived object contains a base subobject holding them. The derived constructor initialises the base subobject through its member initialiser list, calling the chosen base constructor before the derived body runs, a rule the constructor source page demonstrates with container examples. Derived objects can be used where base objects are expected under public inheritance, which is the substitutability contract that makes the access word public meaningful.

Member hiding governs name collisions between base and derived members of the same name. A derived member hides base members of the same name for unqualified lookup in derived scope, even when signatures differ, unless a using declaration restores the base overload set. That hiding across signatures is a notorious surprise: adding one derived overload can hide every base overload under that name. Qualified lookup through the base name reaches the hidden base member explicitly. Exam items trace unqualified calls in derived scope, qualified calls through a base name, and access attempts from outside code, covering hiding and visibility in one method: name the scope of the call site first.

### Access levels across the inheritance boundary

Inheritance access transforms base member access as seen through the derived class. Under public inheritance the transformation is identity. Under protected inheritance public base members become protected members of the derived class. Under private inheritance every accessible base member becomes private in the derived class, visible only inside the derived class itself. The default inheritance access is private for class and public for struct, which is why omitting the specifier in a class silently privatises the inherited interface and surprised the scenario author. Private base members are never accessible to derived code under any inheritance specifier, because access to the member itself was never granted; the derived object still contains those members as part of its base subobject, maintained through base member functions.

Frames the access table for a call site naming three scopes: the base class body, the derived class body, and outside code. A protected base member is reachable in base and derived bodies and through a derived object inside another derived object in the stricter rules beyond this level, while outside code never reaches it. A public base member under protected inheritance is reachable in derived bodies but not from outside code through the derived type, even though it remains reachable through a pure base object. Exam items vary one inheritance specifier at a time and ask for the access verdict from a named scope. The transformation table in the practice notes answers those items by lookup after the scope is named.

### Multiple inheritance and ambiguity

Multiple inheritance lists several base classes, and the derived object contains one subobject per base path. When two bases declare members with the same name, unqualified lookup in the derived class is ambiguous and the compiler rejects the reference until qualification through a base name selects one subobject explicitly. When the same base appears through two paths, the object contains two subobjects of that repeated base and qualified names distinguish them, while conversions to the repeated base pointer are ambiguous for the same reason. Virtual inheritance merges the repeated base into one shared subobject per final object, removing the duplication at a construction cost this level only needs to recognise. The classic diamond is the exam shape for all three ideas: two intermediate bases, one shared ancestor, and a most derived class choosing shared or duplicated storage by the virtual keyword placement.

Construction order for multiple bases follows declaration order in the base list, with virtual bases constructed before the direct bases that contain them under the standard rules. Destruction reverses construction order. Base constructor selection happens in the most derived constructor initialiser list, and intermediate constructors that name a virtual base constructor are honoured only when that intermediate is the most derived class. Those order facts let traces predict constructor and destructor print sequences in multiple inheritance stems, which the casting lesson reuses for cross casts between sibling subobject paths. The practice program keeps to single inheritance with one protected and one public branch contrasted, leaving diamond tracing as a recognition skill stated in this section.

## Verify two paths to one virtual base

The program derives a public branch that preserves the base interface and a protected branch that hides it from outside code, then traces member access and construction through each branch.

```cpp
#include <iostream>
class Sensor {
protected:
    int calibration = 1;
public:
    void setCalibration(int value) {
        if (value > 0) {
            calibration = value;
        }
    }
    int read() const {
        return 10 * calibration;
    }
};
class TempSensor : public Sensor {
public:
    int boosted() const {
        return read() + calibration;
    }
};
class WrappedSensor : protected Sensor {
public:
    void prime() {
        setCalibration(3);
    }
    int boosted() const {
        return read() + calibration;
    }
};
int main() {
    TempSensor temp;
    temp.setCalibration(2);
    WrappedSensor wrapped;
    wrapped.prime();
    std::cout << temp.read() << " " << temp.boosted() << " " << wrapped.boosted() << "\n";
    return 0;
}
```

The TempSensor branch inherits publicly, so setCalibration and read remain public members of the derived type and outside code in main calls both successfully. Its boosted member adds the public read result 20 to the protected calibration member 2, which derived code may access, yielding 22. The base subobject is initialised by the implicit derived constructor chain before any derived member runs, with calibration holding the base member initialiser value 1 until the setter changes it to 2.

The WrappedSensor branch inherits protected, so the setter becomes a protected member of that derived type. Inside WrappedSensor, boosted may still call the setter logic path through read and the protected calibration member, because protected inheritance keeps those members reachable inside the derived class. Outside code in main calls the public boosted member instead of the now protected setter name, and the trace avoids the ill formed direct setter call on wrapped that protected inheritance forbids. The printed boosted value is read 30 plus calibration 3, which is 33. A private inheritance branch would go one step further and hide even boosted access to inherited members from further derived classes, while member bodies of WrappedSensor itself would still reach them.

The program prints:

```text
20 22 33
```

### Comparison table

| Base member | Public inheritance | Protected inheritance | Private inheritance |
| --- | --- | --- | --- |
| Public base member | Public in derived | Protected in derived | Private in derived |
| Protected base member | Protected in derived | Protected in derived | Private in derived |
| Private base member | Inaccessible to derived | Inaccessible to derived | Inaccessible to derived |
| Default when omitted | Private for class | Private for class | Private for class |

Transform access by lookup: inheritance specifier rows act on base member columns, and the accessing scope then decides reachability. Private base members form the inaccessible column under every specifier.

## Verify with addresses that a virtual base is shared

The [Microsoft Learn inheritance reference](https://learn.microsoft.com/en-us/cpp/cpp/inheritance-cpp) describes multiple inheritance and access control. Its [multiple base classes discussion](https://learn.microsoft.com/en-us/cpp/cpp/multiple-base-classes) covers virtual bases. The fixture observes a shared identifier record through two public inheritance paths.

```cpp
#include <cassert>
#include <iostream>

struct Identity { int number{7}; };
struct Readable : virtual Identity {};
struct Writable : virtual Identity {};
struct Record : Readable, Writable {};

int main()
{
    Record record;
    const Identity* from_read = static_cast<const Readable*>(&record);
    const Identity* from_write = static_cast<const Writable*>(&record);
    assert(from_read == from_write);
    assert(from_read->number == 7);
    std::cout << from_read->number << '\n';
}
```

Each path converts through a different immediate base, then reaches the shared virtual Identity subobject. Pointer comparison verifies that the observed state is the same object rather than two equal fields. Without virtual inheritance those two paths would lead to distinct base subobjects. If the class only needs to coordinate services rather than represent an actual subtype relationship, composition may give a simpler ownership model.

```oca-walkthrough
{
  "id": "cpa-l-5-5-flow",
  "platform": "C++ associate programming",
  "mode": "flow",
  "title": "Verify that both public paths share a virtual base",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Follow the Readable path"
    },
    {
      "id": "step1",
      "label": "Follow the Writable path"
    },
    {
      "id": "step2",
      "label": "Compare the subobject addresses"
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
      "label": "Follow the Readable path",
      "note": "The first conversion reaches the Identity virtual base through Readable.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Follow the Writable path",
      "note": "The second conversion reaches Identity through the other immediate base.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Compare the subobject addresses",
      "note": "The addresses compare equal because the complete object has one shared virtual base.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Keep class design aligned with the intended relationships

- Omitting the inheritance specifier in a class and silently privatising the base interface.
- Expecting derived code to access private base members through the base subobject.
- Calling a public base member through a protected derived type from outside code.
- Leaving a same named member from two bases unqualified and meeting ambiguity.
- Forgetting that a derived overload hides base overloads of the same name.
- Assuming a repeated diamond ancestor is automatically a single shared subobject.

## Trace base access and ambiguity for the exam

- Transform base access through public, protected and private inheritance.
- State the default inheritance access for class and struct.
- Name the scope that may access protected base members.
- Qualify ambiguous members in multiple inheritance paths.
- Trace base construction before derived construction in a chain.

## Inspect whether inherited state is shared or duplicated

- A derived class inherits accessible members from its base classes.
- Public inheritance preserves the base access of inherited members.
- Protected inheritance lowers public base members to protected in the derived class.
- Private inheritance makes inherited members private to the derived class.
- Multiple inheritance can create ambiguous member paths that need qualification.
