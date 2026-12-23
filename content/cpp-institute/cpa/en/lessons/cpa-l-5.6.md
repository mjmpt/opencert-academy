---
id: cpa-l-5.6
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-5.6]
lang: en
title: "Class compatibility, static_cast and dynamic_cast"
summary: "A derived object binds to a base pointer or reference under public inheritance. An upcast from derived to base is implicit and safe in the hierarchy direction. A downcast from base to derived needs a checked cast spelling. dynamic_cast verifies the dynamic type at run time for polymorphic classes. static_cast performs compile time conversions with no run time type check."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/dynamic-cast-operator
    title: "dynamic_cast Operator (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["dynamic_cast", "downcast"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A report holds heterogeneous objects behind a base pointer

A report handler receives a base pointer that may hold either of two derived report objects and must recover the derived interface to print a variant footer. A first attempt casts blindly with a C style cast and calls derived operations on the wrong variant, while a second attempt uses the checked cast on a non polymorphic hierarchy and the build rejects it. The repair uses implicit upcasts for storing, dynamic_cast with a null test for recovering, and static_cast only where the hierarchy direction already guarantees the conversion.
## Static conversions and checked polymorphic downcasts
### Compatibility along the hierarchy

Under public inheritance, a pointer or reference to a derived object converts implicitly to a pointer or reference to an accessible unambiguous base. That upcast is the standard conversion that lets one handler accept every variant through the base interface. The reverse downcast, from base handle to derived handle, is never implicit, because the base handle may designate a pure base object with no derived part at all. Downcast spellings are static_cast, dynamic_cast, and in legacy code the C style cast, in increasing order of checking and decreasing order of blind trust for this purpose. Casting between unrelated sibling types and casting away constness belong to other named casts and must never be folded into hierarchy casts silently.

Reference and pointer downcasts differ in failure behaviour under dynamic_cast. A failed pointer cast yields nullptr, which the caller tests before dereference, while a failed reference cast throws std::bad_cast, which the caller handles with try and catch. A null pointer cast down remains null under dynamic_cast by the source rule that a null source pointer converts to a null destination pointer. A cast on an invalid pointer value that does not designate an object is undefined regardless of cast flavour. Exam items give a base handle, a dynamic object behind it, and a cast target, then ask for the resulting handle value or the exception outcome by those rules.

### static_cast checked at compile time only

static_cast performs the conversion determined by the static types of the expression and the target type, with no run time inspection of the dynamic object. Upcasts, numeric conversions, void pointer adjustments, enumerated conversions, and downcasts between related class types are all expressible with static_cast when the static types permit the conversion path. A downcast with static_cast on a base handle that actually designates a pure base object succeeds at the cast itself and produces a derived handle pointing at an object with no derived part, after which calling derived members is undefined behaviour. The cast compiles because the type system allows the path; safety is the programmer burden. That contrast is the central exam discrimination between the two named casts in this objective.

Using static_cast for a downcast is legitimate when the program has already verified the dynamic type by a tag field, a successful dynamic_cast test elsewhere, or construction knowledge that admits only the derived variant at that point. The cast then records a proof the compiler cannot see. Using it as the verification mechanism itself is the defect in the scenario. Exam answers that choose static_cast for an unchecked downcast recovery are wrong even though the spelling compiles, because the question asks for safe recovery behaviour rather than compilability alone. Reading each stem for whether dynamic type knowledge already exists decides between the casts.

### dynamic_cast verified at run time

dynamic_cast works on polymorphic class types, meaning hierarchies with at least one virtual function so that run time type information exists for the objects. The target type is a pointer or reference to a derived or related class, and the source is a pointer or reference to a related base or sibling in the hierarchy graph. At run time the operator inspects the dynamic type of the complete object and yields a handle to the requested subobject when the conversion is accessible and unambiguous, or null for pointers and a bad_cast exception for references when it is not. Cross casts between sibling subobjects of one complete object, and upcasts requiring pointer adjustment in multiple inheritance, are also dynamic_cast territory that static reasoning alone can miss. A non polymorphic source type makes the downcast form ill formed, which is the build failure in the scenario second attempt.

The practice program stores two derived objects through base pointers by implicit upcast, recovers the first with a successful dynamic_cast tested non null, attempts the second recovery against the wrong derived type and receives null, and uses one static_cast upcast explicitly to show the compile time form in its safe direction. The printed sequence separates success, guarded failure, and safe upcast in three tokens. That separation is the operational summary for the objective: upcasts implicit or static, downcasts dynamic with a test, and reference casts prepared for the bad_cast exception path.

## Test both eligible and ineligible derived cases

The program upcasts two derived objects to base pointers, recovers one with a successful dynamic_cast, receives null from a wrong target cast, and shows a safe static_cast upcast for contrast.

```cpp
#include <iostream>
class Report {
public:
    virtual ~Report() = default;
    virtual int pages() const { return 1; }
};
class DailyReport : public Report {
public:
    int pages() const override { return 12; }
    int extras() const { return 3; }
};
class WeeklyReport : public Report {
public:
    int pages() const override { return 40; }
};
int main() {
    DailyReport daily;
    WeeklyReport weekly;
    Report* first = &daily;
    Report* second = &weekly;
    DailyReport* recovered = dynamic_cast<DailyReport*>(first);
    DailyReport* mistaken = dynamic_cast<DailyReport*>(second);
    Report* explicitUp = static_cast<Report*>(&daily);
    int recoveredExtras = recovered != nullptr ? recovered->extras() : -1;
    int mistakenPages = mistaken != nullptr ? mistaken->pages() : -1;
    std::cout << recoveredExtras << " " << mistakenPages << " " << explicitUp->pages() << "\n";
    return 0;
}
```

Both derived objects are stored through base pointers by implicit upcast, and virtual dispatch through explicitUp later still calls the DailyReport pages body returning 12. The dynamic_cast from first to DailyReport succeeds because the complete object behind first is a DailyReport, the result is tested non null, and extras reads the derived only member value 3 through the recovered handle. That member is invisible through the base handle before the cast, which is the recovery purpose in the scenario.

The dynamic_cast from second to DailyReport fails at run time because the complete object behind second is a WeeklyReport, so the pointer result is nullptr and the guarded ternary stores `-1` instead of calling pages through an invalid handle. A static_cast in that same downward direction would have compiled and produced a non null dangling interpretation with undefined member calls, which is exactly the blind cast defect the scenario removes. The printed line is therefore 3, `-1` and 12, separating checked success, checked failure, and safe upcast in one output.

The program prints:

```text
3 -1 12
```

### Comparison table

| Conversion | Spelling | Failure behaviour |
| --- | --- | --- |
| Derived handle to base handle | Implicit, or static_cast up | No failure, safe direction |
| Base handle to true derived type | dynamic_cast plus null test | Null or bad_cast on mismatch |
| Base handle to wrong derived type | dynamic_cast yields null | Guarded branch handles absence |
| Base handle downcast blindly | static_cast downward spelling | Compiles, undefined member calls |
| Reference downcast mismatch | dynamic_cast reference form | Throws std::bad_cast |
| Non polymorphic downcast | dynamic_cast ill formed | Compile error at the cast site |

Direction plus knowledge decides the spelling: upward needs no check, downward needs either prior dynamic knowledge for static_cast or a dynamic_cast with its null or exception failure path handled. A cast that merely compiles is not a safe recovery.

## Verify a checked pointer conversion through two actual types

The [Microsoft Learn dynamic_cast reference](https://learn.microsoft.com/en-us/cpp/cpp/dynamic-cast-operator) shows a runtime-checked cast and the null result for a failed pointer conversion. Its [static_cast reference](https://learn.microsoft.com/en-us/cpp/cpp/static-cast-operator) contrasts explicit conversions whose validity cannot generally be checked at runtime. The fixture uses standard public inheritance.

```cpp
#include <cassert>
#include <iostream>

struct Record { virtual ~Record() = default; };
struct Detailed : Record { int count{8}; };
struct Compact : Record {};

int main()
{
    Detailed detailed;
    Compact compact;
    const Record* first = &detailed;
    const Record* second = &compact;
    const auto* matched = dynamic_cast<const Detailed*>(first);
    assert(matched && matched->count == 8);
    assert(dynamic_cast<const Detailed*>(second) == nullptr);
    std::cout << matched->count << '\n';
}
```

Both initial conversions go from a known derived object to its base. The tested downcast then evaluates the actual polymorphic object. The first pointer designates a Detailed object and succeeds, while the second yields null. Check the pointer before accessing the derived member. A static downcast is not a checked replacement where the actual object type varies at runtime.

## Verify the result before selecting derived-only state

- Downcasting with static_cast as the verification mechanism instead of a checked cast.
- Calling members through a dynamic_cast result without a null test on pointers.
- Using dynamic_cast on a hierarchy with no virtual functions.
- Expecting a failed reference dynamic_cast to yield a null reference instead of an exception.
- Treating an upcast adjustment in multiple inheritance as a plain address copy.
- Casting away constness or between unrelated types and calling it a hierarchy cast.

## Read class compatibility and cast outcomes for the exam

- State the implicit upcast rule for public inheritance handles.
- Recover a derived handle with dynamic_cast and a null test.
- Predict null from a failed pointer dynamic_cast.
- Predict bad_cast from a failed reference dynamic_cast.
- Reserve static_cast downcasts for already verified dynamic types.

## Check pointer conversion assumptions at runtime

- A derived object binds to a base pointer or reference under public inheritance.
- An upcast from derived to base is implicit and safe in the hierarchy direction.
- A downcast from base to derived needs a checked cast spelling.
- dynamic_cast verifies the dynamic type at run time for polymorphic classes.
- static_cast performs compile time conversions with no run time type check.
