---
id: cpa-l-5.8
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-5.8]
lang: en
title: "Friend classes and friend functions"
summary: "A friend declaration grants a function or class access to private members. Friendship is not inherited, reciprocal, or transitive. A friend function is not a member and has no implicit this object. Granting friendship trades encapsulation for a stated access need. Friend operators provide symmetric access for binary operations on class objects."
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
## A comparison helper needs narrow access to internal state

A measurement class must print its private units in a stream operator and total two private counters in a free helper, while unrelated code must stay locked out. Making the fields public would satisfy the helper and betray every other caller. The repair grants friendship to exactly the stream operator and the helper, keeps the fields private, and documents that the grant does not extend to derived classes of a friend or to functions the friend chooses to call.
## Friend functions, friend classes, and encapsulation
### Granting access outside the member set

A friend declaration inside a class grants the named function or class the same access to private and protected members as a member function enjoys. The declaration appears in any access section and does not change its own visibility. A free friend function is defined at namespace scope like any function, with its declaration inside the class acting as a hidden declaration that argument dependent lookup can find for operator calls. Friendship must be declared; there is no implicit access for functions that merely operate on the class type in their signatures. The grant is the class author trading a named slice of encapsulation for a named need, and disciplined headers keep the friend list short and purposeful.

A friend class grant extends access to every member function of that class, which suits a manager or view class designed around the private representation. The grant power of a whole class is correspondingly broad, and review treats it with the same suspicion as public fields unless the paired classes are designed together. Member functions defined inside a friend class still obey their own class rules for other types. Exam items name the accessing code, check for a matching friend declaration in the class, and answer access from the declaration presence alone, without regard to how related the accessing code feels to the class purpose.

### Limits of friendship: no inheritance, no transitivity

Friendship is not inherited: a derived class of a friend class does not become a friend, and a derived class of the granting class does not inherit the friendship granted to a free function. Friendship is not reciprocal: if class A befriends class B, B members gain access to A privates while A members gain no access to B privates unless B grants it separately. Friendship is not transitive: a friend function that calls a helper does not lend its access to that helper, because access follows the calling function identity at the access expression, and only the friend function body itself may name the private member. Those three negatives are the standard exam discriminations in this objective and each negates a plausible sounding overgeneralisation from the grant definition.

The practical consequence is that helper decomposition around private access must keep the sensitive expression inside the friend function itself and pass results outward through parameters and returns. Refactoring the sensitive line into a non friend helper breaks access even when the helper is called only from the friend. The practice program keeps every private read inside the two granted functions: a free total helper reads both counters, and a stream insertion friend prints the private units. No derived class of the friend helper concept and no transitive call appears, because a free function has no derived form in the program. The printed values prove the grants operate while unrelated main code never names a private member directly.

### Friend operators and symmetric operands

Binary operators between a class object and a foreign type, or between two class objects where the left operand must not become a member receiver, are natural friend functions taking both operands explicitly. Stream insertion is the canonical case because the left operand is an output stream from the standard library, which cannot gain a member function in the user class. The friend defines `operator<<` at namespace scope, receives the stream and the object by reference, writes through public or granted access, and returns the stream reference for chaining. Hidden friend definitions written inside the class body combine declaration and definition with argument dependent lookup visibility, a modern idiom recognition item beyond the core trace.

Friendship changes nothing about overload resolution, operator purity expectations, or return type design from the operator lesson. A symmetric arithmetic operator defined as a friend still returns a new object by value and still cannot change built in precedence. Access is the only new ingredient: the friend body may name private members that a free non friend body could not. Exam items that ask why a particular operator must be a friend point to operand order or private access, and items that ask whether a friend operator can modify operands point back to its parameter types. The practice program prints through a friend stream operator so the access grant and the chaining return are both observable in the output.

## Use one friend without exposing mutable fields

The program keeps measurement fields private, grants friendship to a free total helper and a stream insertion operator, and prints through both granted functions while main uses only the public interface.

```cpp
#include <iostream>
class Measurement {
    int units;
    int spare;
public:
    Measurement(int firstValue, int secondValue) : units(firstValue), spare(secondValue) {}
    int unitsValue() const { return units; }
    friend int totalUnits(const Measurement& left, const Measurement& right);
    friend std::ostream& operator<<(std::ostream& out, const Measurement& item);
};
int totalUnits(const Measurement& left, const Measurement& right) {
    return left.units + right.units + left.spare + right.spare;
}
std::ostream& operator<<(std::ostream& out, const Measurement& item) {
    out << item.units;
    return out;
}
int main() {
    Measurement first(4, 1);
    Measurement second(5, 2);
    int combined = totalUnits(first, second);
    std::cout << first << " " << combined << " " << first.unitsValue() << "\n";
    return 0;
}
```

The totalUnits free function is declared a friend inside the class, so its body may read the private units and spare members of both parameters directly. It returns 4 plus 5 plus 1 plus 2, which is 12, stored in combined. A non friend free function with the same signature would fail to compile at the first private member name, which is the grant operating as a compile time lock with exactly two keys in this program.

The stream insertion friend receives the standard output stream as its left operand and the measurement as its right operand. It writes the private units value 4 through the granted access and returns the stream reference, allowing the surrounding output chain to continue with the combined total and the public unitsValue result. The printed line is 4, 12 and 4. Main never names a private member, so encapsulation for every unauthorised caller remains intact while the two authorised functions perform their stated jobs.

The program prints:

```text
4 12 4
```

### Comparison table

| Access path | Private member reachable | Reason |
| --- | --- | --- |
| Member function body | Yes | Inside the class grant by definition |
| Declared friend function | Yes | Explicit friend declaration names it |
| Member of a friend class | Yes | Whole class grant covers its members |
| Derived class of a friend | No | Friendship is not inherited |
| Helper called by a friend | No | Friendship is not transitive |
| Reader friend in reverse direction | No | Friendship is not reciprocal |

Check the friend list in the class text for the exact accessing function or class. Related purposes, inheritance from a friend, and calls made by a friend confer no access, and the declaration presence is the whole test.

## Grant access to one comparison function

The [Microsoft Learn friend reference](https://learn.microsoft.com/en-us/cpp/cpp/friend-cpp) describes a nonmember function whose declaration grants access to private class members. The sample uses only that narrow grant to compare two counts.

```cpp
#include <cassert>
#include <iostream>

class Count {
public:
    explicit Count(int value) : value_(value) {}

private:
    int value_;
    friend bool lower(const Count& left, const Count& right);
};

bool lower(const Count& left, const Count& right)
{
    return left.value_ < right.value_;
}

int main()
{
    const Count smaller{3};
    const Count larger{7};
    assert(lower(smaller, larger) && !lower(larger, smaller));
    std::cout << lower(smaller, larger) << '\n';
}
```

Lower can read both private fields because the class explicitly names this nonmember function as a friend. The declaration leaves other callers with the normal public interface. The fixture tests both comparison directions and keeps mutation outside the granted operation. When adding a friend, identify the exact collaboration it serves so the access relationship stays reviewable.

## Keep friendship direction and scope explicit

- Making fields public to satisfy one helper instead of granting friendship narrowly.
- Expecting a derived class of a friend class to inherit the access grant.
- Moving a private read into a helper called by the friend and expecting access to follow.
- Assuming friendship granted one way creates access in the reverse direction.
- Defining a friend operator for a stream type that cannot receive a member function.
- Granting friendship to a whole class when one function grant would suffice.

## Recognize friend declarations for the exam

- Name the access granted by a friend function declaration.
- Name the broader access granted by a friend class declaration.
- State the three negatives: not inherited, not reciprocal, not transitive.
- Define a friend stream operator returning the stream reference.
- Keep private reads inside the granted function body.

## Test the specified collaboration, not public access

- A friend declaration grants a function or class access to private members.
- Friendship is not inherited, reciprocal, or transitive.
- A friend function is not a member and has no implicit this object.
- Granting friendship trades encapsulation for a stated access need.
- Friend operators provide symmetric access for binary operations on class objects.
