---
id: cpa-l-5.2
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-5.2]
lang: en
title: "Classes, access specifiers, scope resolution and the this pointer"
summary: "A class bundles data members and member functions under one type name. Access specifiers public, protected and private gate each member section. The scope resolution operator qualifies member names outside the class definition. The this pointer designates the object on which a member function runs. Static members belong to the class rather than to any one object."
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
## A fluent update must keep record state encapsulated

A counter class grows a reset operation defined in a second file, a reporting function outside the class must read the count through the public interface, and a setter parameter shares the field name with the member it must assign. The first draft qualifies members incorrectly, tries to write the private field from a free function, and assigns the parameter to itself so the field never changes. The repair uses qualified definitions, respects the access sections, and disambiguates the parameter through this.
## Class access, scope resolution, and this
### Class anatomy and access sections

A class definition introduces a new type whose members are listed under access specifiers. The public section is reachable from everywhere, the private section is reachable only inside the class and its friends, and the protected section adds derived classes to the audience, a distinction the inheritance lessons develop. Members declared without any specifier in a class are private by default. Data members hold per object state, member functions operate on that state, and static data members hold one shared value for the whole class. A member function defined inside the class definition is implicitly inline in the classic model, while a declaration inside the class with a definition elsewhere is the multi file pattern the scenario needs.

Access is a compile time visibility rule, not a security boundary and not a storage rule. Changing a member from private to public does not move storage; it changes which names other code may use. Exam items place one access attempt in each section context: member code, derived class code, friend code, and unrelated outside code. The method is to name the accessing code first, then read the section of the member it wants. That order answers every visibility question in this block without memorising per member exceptions.

### Qualified definitions with the scope resolution operator

Defining a member function outside its class definition writes the qualified name with the class name and the scope resolution operator, as in `void Counter::reset()`. The qualification tells the compiler which class scope the definition belongs to and grants it the same access rights as a body written inside the class. Return type comes first in the out of class spelling, followed by the qualified name and parameter list. Static member functions defined out of class repeat neither the static keyword nor access specifiers in the definition line. Constructor definitions out of class follow the same pattern with the class name written twice in the qualification, a spelling the constructor lesson treats in full.

Outside code that merely declares objects writes the class name plainly, while code that names a static member or an enumerator nested in the class writes the qualified member name. Confusing those two settings produces either an unqualified member error or a redundant qualification warning in different tools. Exam items show a declaration inside the class and a candidate definition outside it, then ask which spelling compiles and which access the defined body enjoys. The qualification rule plus the inside access rule together answer both halves.

### The this pointer inside member functions

Inside a non static member function, the keyword this is a pointer to const qualified conceptually to the current object, of pointer to the class type passed implicitly as a hidden first parameter. Writing `this->count` designates the member of the current object even when a parameter shares the name count, which is the scenario setter fix: `this->count = count;` stores the parameter into the member. Omitting this in that assignment would assign the parameter to itself and leave the member unchanged, a silent defect with no compiler complaint. The this pointer is also the return value of fluent interface functions that return a reference to the current object, a pattern later lessons use for operator chaining.

Static member functions have no this pointer because they are not called on an object, and using this inside one is ill formed. A const member function receives a this pointer to a const view of the object, forbidding member writes through it, which the const member lesson formalises. Comparing this with nullptr is a notorious trap: inside a member function reached through a null object pointer, this may compare equal to null in some implementations while dereferencing members through it remains undefined, so null guards belong at call sites on the handle. Exam items trace `this->member` assignments with same named parameters and ask which storage changed, answered by the alias rule alone.

## Define a member outside its class declaration

The program defines a counter class with a qualified out of class reset definition, a this disambiguated setter, and a static member counter, printing the state after each operation.

```cpp
#include <iostream>
class Counter {
    int count;
    static int created;
public:
    Counter(int start) : count(start) {
        ++created;
    }
    void setCount(int count) {
        this->count = count;
    }
    int getCount() const {
        return count;
    }
    void reset();
    static int createdCount() {
        return created;
    }
};
int Counter::created = 0;
void Counter::reset() {
    count = 0;
}
int main() {
    Counter first(5);
    Counter second(9);
    first.setCount(7);
    second.reset();
    std::cout << first.getCount() << " " << second.getCount() << " " << Counter::createdCount() << "\n";
    return 0;
}
```

The setter parameter count shadows the member name inside setCount. The assignment through this writes the parameter value 7 into the first object member, and the getter later prints 7 for that object. Without the this qualification the same assignment would have stored the parameter into itself and the object member would have stayed at its constructor value 5. The qualified reset definition runs with full member access despite sitting outside the class text, so it zeroes the second object member correctly.

The static member created is defined once outside the class with the qualified name and incremented by the constructor through the class scope. Two objects were constructed in main, so createdCount returns 2 even though neither object owns a private copy of that value. The printed line is therefore 7, 0 and 2. Each value isolates one mechanism from this lesson: this disambiguation, qualified definition access, and class shared static state.

The program prints:

```text
7 0 2
```

### Comparison table

| Context | Can access private member | Mechanism |
| --- | --- | --- |
| Member function body | Yes | Ordinary member names and this |
| Out of class member definition | Yes | Class qualified name with :: |
| Derived class body | No for private, yes for protected | Inheritance access rules |
| Friend function or class | Yes by grant | Friend declaration in the class |
| Unrelated outside code | No | Must use the public interface |

Name the accessing code before reading the access section. Qualified definitions count as inside code for access purposes, this selects the current object member against a same named parameter, and static members answer to the class rather than to an instance.

## Return a reference to the same updated object

The [Microsoft Learn this pointer reference](https://learn.microsoft.com/en-us/cpp/cpp/this-pointer) describes the implicit address available to a nonstatic member function. The [scope resolution reference](https://learn.microsoft.com/en-us/cpp/cpp/scope-resolution-operator) covers naming members outside the class. The adaptation keeps an integer private and returns the live receiver from its setter.

```cpp
#include <cassert>
#include <iostream>

class Budget {
public:
    Budget& set_limit(int limit);
    int limit() const { return limit_; }

private:
    int limit_{0};
};

Budget& Budget::set_limit(int limit)
{
    this->limit_ = limit;
    return *this;
}

int main()
{
    Budget budget;
    Budget& result = budget.set_limit(7);
    assert(&result == &budget && budget.limit() == 7);
    std::cout << result.limit() << '\n';
}
```

Scope resolution associates the definition with Budget. Inside the member, this points to the object receiving the call. Returning dereferenced this by reference preserves identity, making a chained call use the same object. The fixture checks the target address and final value. A caller retaining that reference still needs the Budget object to outlive its use.

## Return the receiver only under a deliberate interface contract

- Assigning a same named parameter to itself and leaving the member unchanged.
- Omitting the class qualification in an out of class member definition.
- Repeating static on an out of class static member definition line.
- Using this inside a static member function that has no current object.
- Expecting two objects to hold separate copies of a static data member.
- Testing this against nullptr inside a member reached through a null handle.

## Recognize access and scoped members for the exam

- State the audience of public, protected and private sections.
- Write qualified out of class member definitions with ::.
- Use this to disambiguate a member from a same named parameter.
- State that static members are shared by the whole class.
- Distinguish access for member bodies from access for outside code.

## Verify which object a method updates

- A class bundles data members and member functions under one type name.
- Access specifiers public, protected and private gate each member section.
- The scope resolution operator qualifies member names outside the class definition.
- The this pointer designates the object on which a member function runs.
- Static members belong to the class rather than to any one object.
