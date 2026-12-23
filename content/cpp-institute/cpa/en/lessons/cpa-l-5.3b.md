---
id: cpa-l-5.3b
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-5.3]
lang: en
title: "Copy and explicit constructors with ownership discipline"
summary: "A copy constructor initialises a new object from an existing object of the same type. The compiler generated copy copies members by value and can share owned pointers dangerously. The explicit keyword forbids implicit single argument conversions to the class type. A user declared destructor or copy operation should prompt a deliberate copy policy. Return by value and pass by value invoke copy or move construction paths."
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
## Copied records must keep independent owned values

A buffer class owns a heap array, and a routine that copies the object ends up with two handles to one allocation that gets released twice. A second fault lets an integer convert silently into a measurement object through its one argument constructor, hiding a units bug at a call site. The repair writes an explicit deep copy constructor, marks the conversion constructor explicit, and states the ownership policy in the class so copies either own independently or are forbidden.
## Copy construction and explicit conversions
### Copy construction mechanics

A copy constructor is a constructor whose first parameter is a reference to the same class type, conventionally const reference, with any later parameters carrying defaults. It runs when an object is initialised from another object of the same type: direct copy initialisation, pass by value argument materialisation, return by value in the classic model, and catch by value handling. The compiler generated copy constructor initialises each member from the corresponding member of the source, which is a correct deep copy for value members such as ints and strings. For a member that is an owning pointer, the generated copy duplicates the address value only, so two objects then own one allocation. That shallow result is behaviourally correct as a bit copy and disastrous as an ownership copy, which is why owning classes must write their own copy constructor or forbid copying.

A deep copy constructor allocates fresh storage for the owned resource and copies the contents, giving the new object independent ownership. The matching copy assignment operator, outside the strict title of this objective but inseparable in practice, follows the same deep policy for already constructed objects. The classic rule of three states that a class needing a user declared destructor usually needs deliberate copy construction and copy assignment as well, because all three describe the same owned resource. Move construction in modern code transfers ownership instead of copying contents and refines the policy further, while the syllabus core remains the copy form and its explicit variant.

### Explicit constructors and implicit conversions

A constructor callable with one argument, or with all but one arguments defaulted, can be used implicitly to convert that argument type to the class type. The implicit conversion fires in copy initialisation such as assigning an int to a measurement variable, in argument passing to a function expecting the class type, and in return statements needing the class type. Those silent conversions hide units and intent bugs of exactly the scenario kind. Marking the constructor explicit forbids the implicit path while keeping direct initialisation and explicit cast construction available, so `Measurement m(5);` still compiles while `Measurement m = 5;` does not. The explicit keyword is therefore a statement that conversion needs visible intent at the call site.

Explicitness interacts with overload resolution by removing candidates from implicit conversion sequences, which can turn an ambiguous or surprising call into a clean error or a clean selection. Brace initialisation with a single element still considers explicit constructors for direct list initialisation, a nuance exam items may probe at recognition level. Constructors with many required arguments are never implicit conversion candidates because no single argument can form them. The working rule for this objective is simple: a one argument constructor that is not meant as a conversion should be explicit, and a one argument constructor that is meant as a conversion should say so by its naming and documentation.

### Ownership policy as a class decision

Every owning class must state its copy policy in the type system where possible: deep copy freely, move without copying, or forbid copying by deleting the copy constructor. Deleting the copy constructor makes pass by value and copy initialisation ill formed, which is the correct policy for unique ownership handles such as scoped locks and single connection objects. Deep copying is correct for value like buffers whose copies must evolve independently. The generated shallow copy is correct only when no member owns a resource that the destructor releases. Diagnosing a double release in review therefore starts with the copy policy question: which constructor ran for the second handle, and did it allocate or did it alias?

The practice program contrasts a value member class copied correctly by the generated form with an owning pointer class whose hand written deep copy constructor allocates a fresh two element block and copies contents. Deleting both handles after the deep copy releases two distinct blocks safely, and the printed contents prove the copy carried the values. The explicit measurement constructor then refuses an implicit assignment conversion in a commented contrast, while direct construction succeeds and prints. Those three traces cover copy selection, deep ownership, and explicit conversion control in one program.

## Copy the value and modify one instance

The program copies a value class with the generated form, deep copies an owning buffer class with a hand written copy constructor, releases both handles safely, and constructs an explicit only measurement directly.

```cpp
#include <iostream>
class Price {
    int cents;
public:
    Price(int value) : cents(value) {}
    int value() const { return cents; }
};
class Buffer {
    int* data;
public:
    Buffer() : data(new int[2]) {
        data[0] = 4;
        data[1] = 9;
    }
    Buffer(const Buffer& other) : data(new int[2]) {
        data[0] = other.data[0];
        data[1] = other.data[1];
    }
    ~Buffer() {
        delete[] data;
    }
    int at(int index) const {
        return data[index];
    }
};
class Measurement {
    int units;
public:
    explicit Measurement(int value) : units(value) {}
    int value() const { return units; }
};
int main() {
    Price first(12);
    Price second = first;
    Buffer original;
    Buffer copy = original;
    int copiedSum = copy.at(0) + copy.at(1);
    Measurement direct(6);
    std::cout << second.value() << " " << copiedSum << " " << direct.value() << "\n";
    return 0;
}
```

The Price copy initialisation `Price second = first;` selects the compiler generated copy constructor, which copies the single int member by value, so second prints 12 independently of any later change to first. No allocation is involved, and the generated form is a correct deep copy for this value member class. The Buffer copy initialisation selects the hand written copy constructor instead, which allocates a fresh two element array and copies both contents, so copy holds its own block with values 4 and 9 summing to 13.

At block exit the destructors run in reverse construction order for both Buffer objects and both array releases target distinct allocations, so no double release occurs. The Measurement object is direct initialised with parentheses, which explicit constructors permit, and its value prints 6. The implicit assignment form that the scenario rejects would be a compile error under the explicit declaration and is deliberately absent from the program text. The printed line 12, 13 and 6 therefore demonstrates generated value copying, deliberate deep copying, and explicit conversion control as three separate policies.

The program prints:

```text
12 13 6
```

### Comparison table

| Copy situation | Constructor selected | Ownership result |
| --- | --- | --- |
| Value members only | Compiler generated copy | Independent member copies |
| Owning pointer member | Hand written deep copy needed | Fresh allocation per copy |
| Unique ownership handle | Copy constructor deleted | Copies are compile errors |
| One argument conversion ctor | Implicit unless explicit | Explicit forbids silent conversion |
| Direct initialisation | Explicit constructors allowed | Visible intent at the site |
| Pass or return by value | Copy or move path in classic model | Policy decides cost and safety |

Ask the ownership question first for every copy: does any member own a resource the destructor releases. The answer selects generated copy, deep copy, or deleted copy, and the explicit keyword separately governs single argument conversion intent.

## Copy an owning record and inspect whether its state is independent

The [Microsoft Learn constructor reference](https://learn.microsoft.com/en-us/cpp/cpp/constructors-cpp#explicit_constructors) demonstrates suppressing a converting constructor by declaring it explicit. The [copy constructors section](https://learn.microsoft.com/en-us/cpp/cpp/constructors-cpp#copy_and_move_constructors) explains copying from an existing object. The adapted record owns its collection through a vector.

```cpp
#include <cassert>
#include <iostream>
#include <type_traits>
#include <vector>

struct Report {
    std::vector<int> readings;
    explicit Report(int first) : readings{first} {}
    Report(const Report&) = default;
};

int main()
{
    static_assert(!std::is_convertible_v<int, Report>);
    Report original{7};
    Report revised{original};
    revised.readings.push_back(8);
    assert(original.readings.size() == 1 && revised.readings.size() == 2);
    std::cout << original.readings.size() << ' ' << revised.readings.size() << '\n';
}
```

The explicit first-value constructor allows direct initialization and disallows an implicit conversion from int. The defaulted copy constructor copies the vector, which owns separate element storage for this fixture. Mutating the copied vector leaves the original unchanged. If a class instead contains a raw pointer, memberwise copying would copy the address and would not establish independent ownership of the pointed-to storage.

## Distinguish a copied object from implicit construction

- Letting the generated shallow copy alias an owning pointer between two objects.
- Releasing one allocation twice through shallow copied handles.
- Writing a copy constructor that takes the object by value and copies it to copy it.
- Omitting explicit on a conversion constructor and hiding a units bug at call sites.
- Expecting explicit to block direct initialisation with parentheses or braces.
- Declaring a destructor while leaving the copy policy accidental instead of deliberate.

## Interpret copy and explicit constructor calls

- Select the copy constructor form for copy initialisation traces.
- Explain shallow versus deep copying for owning pointer members.
- Apply explicit to forbid implicit single argument conversions.
- State that explicit still allows direct initialisation.
- Name the rule of three as the ownership policy prompt.

## Check source preservation after updating the copy

- A copy constructor initialises a new object from an existing object of the same type.
- The compiler generated copy copies members by value and can share owned pointers dangerously.
- The explicit keyword forbids implicit single argument conversions to the class type.
- A user declared destructor or copy operation should prompt a deliberate copy policy.
- Return by value and pass by value invoke copy or move construction paths.
