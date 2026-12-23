---
id: cpa-l-5.1
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-5.1]
lang: en
title: "Object oriented principles: inheritance, encapsulation, polymorphism and abstraction"
summary: "Encapsulation bundles state with the operations that guard it behind an interface. Inheritance lets a derived class reuse and specialise a base class interface. Polymorphism lets one base interface select derived behaviour at run time. Abstraction exposes the essential contract and hides representation details. The four principles answer four different design questions and must not be merged."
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
## A service reporter needs more than one implementation

A device driver family shares a reading operation across three hardware variants, guards calibration state from stray writes, and lets a logger treat every variant through one common handle. A first design copies ninety percent of code per variant and exposes raw fields to every caller. The redesign names each principle job separately: hide the state, inherit the shared part, dispatch the differing part polymorphically, and publish one abstract contract to callers.
## Abstraction, state, and dynamic dispatch
### Encapsulation: state behind an interface

Encapsulation bundles data members with the member functions that operate on them, and makes the data private by default in a class so outside code can reach state only through the declared interface. Invariants such as a calibration value staying inside a valid range are then enforceable in exactly the functions that change state, because no caller can write the field directly. The struct to class contrast from the aggregates lesson is the access default flip: struct members are public unless stated, class members are private unless stated. Encapsulation is therefore a visibility architecture, not an inheritance feature, and a class with no base at all can be fully encapsulated.

Getters and setters are the visible surface of encapsulation, and their quality decides whether the principle is real or theatrical. A setter that validates its argument protects the invariant, while a setter that stores blindly reopens the field to any value through a decorated path. Member functions that compute derived values from private state, such as an average or a total, keep representation details inside the class while the caller sees results. Exam items identify the principle in a described design by its job: guarding mutable state behind functions is encapsulation, regardless of whether inheritance appears anywhere in the stem.

### Inheritance: reuse with specialisation

Inheritance defines a derived class that starts from a base class interface and state, then adds or specialises members for its variant. The base publishes the common contract, and derived classes inherit the right to be used wherever the base is expected, subject to the access and ambiguity rules developed in the inheritance lesson. Shared reading code lives once in the base, while variant specifics such as calibration constants, units, or message formats live in derived overrides and additions. Changing the common behaviour in one place propagates to every derived class, which is the maintenance dividend inheritance is bought for and the coupling cost it charges in return.

Inheritance is a taxonomy decision, not a code sharing shortcut in modern judgement. A derived class should be substitutable for its base in every context the base contract describes, which is the Liskov spirit behind the syllabus summary even when the name is not used. Using inheritance merely to borrow an unrelated implementation leaks the base contract into a design that does not satisfy it. Exam stems describe a family relationship with shared behaviour and specialised variants, and that described relationship is the inheritance marker. Stems that describe containment of one object inside another point to composition instead, a useful negative discrimination.

### Polymorphism and abstraction

Polymorphism in this course means run time behaviour selection: a call through a base pointer or reference to a virtual function executes the override belonging to the dynamic type of the object actually present. Static polymorphism through overloads and templates selects behaviour at compile time by argument types, a related but distinct mechanism the later lessons separate. The driver logger works because the base declares the reading operation virtual and each variant overrides it, so one call site serves every hardware type. Without virtual dispatch, the same call through a base handle would execute the base body for every object and the variant behaviour would vanish.

Abstraction is the publishing decision that supports the other three: callers depend on an interface, a set of promised operations and invariants, while representation and variant mechanics stay hidden behind it. An abstract base class with pure virtual functions is the extreme form, where the base cannot be instantiated and exists purely as a contract derived classes must fulfil. Encapsulation hides one object state, abstraction hides a whole family of representations behind one contract, and exam stems test that scope difference. Naming the job in a stem, guard state, reuse a family, dispatch behaviour, or publish a contract, selects the principle the question is asking about.

## Call two implementations through one interface

The program defines an encapsulated base sensor with a virtual reading, derives two variants with different readings, and calls both through base pointers to show dynamic dispatch over private state.

```cpp
#include <iostream>
class Sensor {
    int calibration = 1;
public:
    void setCalibration(int value) {
        if (value > 0) {
            calibration = value;
        }
    }
    int getCalibration() const {
        return calibration;
    }
    virtual int read() const {
        return 10 * calibration;
    }
    virtual ~Sensor() = default;
};
class TempSensor : public Sensor {
public:
    int read() const override {
        return 20 * getCalibration();
    }
};
class SlowSensor : public Sensor {
public:
    int read() const override {
        return 5 * getCalibration();
    }
};
int main() {
    TempSensor temp;
    temp.setCalibration(2);
    SlowSensor slow;
    slow.setCalibration(3);
    Sensor* first = &temp;
    Sensor* second = &slow;
    std::cout << first->read() << " " << second->read() << " " << temp.getCalibration() << "\n";
    return 0;
}
```

The calibration field is private in the base, so the derived classes and main can reach it only through the getter and setter interface. Setting temp calibration to 2 and slow calibration to 3 stores those values through the validated setter, and the getter later prints the temp value 2 from the same encapsulated state. A direct write to the field from main would be a compile error, which is encapsulation operating exactly as designed.

The calls first->read() and second->read() are written identically through base pointers, yet the first executes the TempSensor override returning 20 times 2, which is 40, and the second executes the other derived override returning 5 times 3, which is 15. That selection by dynamic type is run time polymorphism, made possible by the virtual declaration in the base and inheritance of the common interface by both derived classes. The abstract contract published to the logger is the base read operation, while the representation and the arithmetic stay inside each variant.

The program prints:

```text
40 15 2
```

### Comparison table

| Principle | Design job | Marker in a stem |
| --- | --- | --- |
| Encapsulation | Guard state behind member functions | Private fields with validated accessors |
| Inheritance | Reuse a family interface and specialise it | Derived class extends a base class |
| Polymorphism | Select variant behaviour at run time | Virtual call through a base handle |
| Abstraction | Publish a contract, hide representations | Callers depend on an interface only |

Name the job before naming the principle. Four stems can share the same class diagram and differ only in the job emphasised, and the job phrase is the discriminating evidence in each stem.

## Use one abstract interface with two report implementations

The [Microsoft Learn virtual functions reference](https://learn.microsoft.com/en-us/cpp/cpp/virtual-functions) shows selecting a derived override through a base reference or pointer. The [abstract classes reference](https://learn.microsoft.com/en-us/cpp/cpp/abstract-classes-cpp) distinguishes pure virtual requirements. This native fixture applies that pattern to report widths.

```cpp
#include <cassert>
#include <iostream>

struct Report {
    virtual ~Report() = default;
    virtual int width() const = 0;
};

struct Compact : Report {
    int width() const override { return 12; }
};

struct Detailed : Report {
    int width() const override { return 24; }
};

int render_width(const Report& report)
{
    return report.width();
}

int main()
{
    const Compact compact;
    const Detailed detailed;
    assert(render_width(compact) == 12 && render_width(detailed) == 24);
    std::cout << render_width(detailed) << '\n';
}
```

The caller accepts the declared shared interface and asks the selected concrete object to supply a width. Dynamic dispatch chooses the implementation corresponding to the actual object. The fixture verifies both concrete results through the base reference rather than just invoking each method directly. A concrete class can satisfy the abstract signature and still provide the wrong policy, so retain independent expectations for each implementation.

## Keep state and the caller contract separate

- Calling private fields with public getters and setters that validate nothing encapsulation at all.
- Using inheritance only to borrow unrelated code instead of a substitutable family contract.
- Expecting a non virtual call through a base handle to select derived behaviour.
- Describing containment of a member object as inheritance between the two types.
- Merging all four principles into one vague object oriented answer when a stem asks for one job.
- Exposing representation fields publicly and calling the result abstraction.

## Trace abstraction and polymorphism for the exam

- Match a design job description to one of the four principles.
- Recognise encapsulation by private state behind a validating interface.
- Recognise inheritance by a derived class specialising a base contract.
- Recognise polymorphism by virtual dispatch through a base handle.
- Recognise abstraction by callers depending on an interface contract.

## Verify behavior through the actual caller type

- Encapsulation bundles state with the operations that guard it behind an interface.
- Inheritance lets a derived class reuse and specialise a base class interface.
- Polymorphism lets one base interface select derived behaviour at run time.
- Abstraction exposes the essential contract and hides representation details.
- The four principles answer four different design questions and must not be merged.
