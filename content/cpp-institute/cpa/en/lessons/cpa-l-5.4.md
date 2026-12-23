---
id: cpa-l-5.4
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-5.4]
lang: en
title: "Overloading member functions and operators"
summary: "Member functions overload by parameter list like free functions in the same class. A const member function participates in overload selection for const objects. Operator overloads define member or friend functions named operator symbol. Built in operators cannot be overloaded and precedence cannot be changed. Operator functions follow arity, access and self assignment rules of the symbol."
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
## A class gets an additional query and a meaningful operator

A measurement class needs a readable print form, a way to add two measurements, and a comparison for ordering a report table. The first attempt overloads by return type only, then defines addition as a free function that cannot touch private state cleanly, then breaks chaining by returning the object by value. The repair overloads members by parameters including a const variant, defines addition as a member that returns a new object by value, and defines ordering through the less than operator with equality derived consistently.
## Member overload sets and user-defined operators
### Member function overloading including const

Member functions of one class form an overload set resolved by the same argument matching rules as free functions, with the implicit object argument added for non static members. A const member function and its non const twin can coexist because the cv qualification of the implicit object parameter differs, and overload resolution prefers the const twin for const objects and the non const twin for mutable objects. Static member functions overload among themselves and with non static members by declared parameters, since no implicit object participates for the static candidates. Return type again never selects an overload on its own. Exam items declare a value getter pair in const and non const forms and ask which twin runs for a const object, a mutable object read context, and a mutable object write context.

Hidden friend and member placement choices matter for operators in the next section. Member functions have privileged access to private state, while free functions need friendship or public accessors. Choosing member form for an operator that must modify the left operand is natural, and choosing friend form for symmetric operations on mixed types is the standard library pattern. The syllabus recognition skill is placement by arity and access need: which operand becomes the implicit object, which operands arrive as parameters, and whether private access is required. Naming those three facts classifies any operator candidate before its body is read.

### Operator overload mechanics

An overloaded operator is a function whose name is the keyword operator followed by the operator symbol, such as `operator+` or `operator<`. A member binary operator takes its left operand as the implicit object and one explicit parameter for the right operand. A friend or free binary operator takes both operands as explicit parameters. Unary operators take no explicit parameters in member form. The invocation syntax of the built in symbol selects the function, so `a+b` on class objects calls the addition overload invisibly. Assignment, subscript, function call, and arrow operators have placement restrictions: assignment and subscript and call and arrow must be members in the classic rules, while most arithmetic and comparison operators may be members or friends. The comma operator and the scope, member selection and ternary symbols cannot be overloaded at all.

Precedence, associativity and arity of built in operators are fixed by the language and survive overloading unchanged. Overload design therefore respects reader expectations formed by the built in symbols: addition returns a new combined object without modifying either operand in its pure form, assignment returns a reference to the modified left object to permit chaining, and comparisons return bool. Returning the left object by value from assignment or addition breaks chaining and creates temporaries that surprise callers, which is the scenario defect. Self assignment safety belongs to assignment design in the copy block spirit: a well written assignment handles being assigned to itself without releasing the resource it is about to copy.

### Designing a coherent operator set

A minimal coherent set for an ordered value type defines equality comparison and less than comparison as the primitive relations, with the remaining relational operators derivable by callers writing negations and swaps. Equality must be an equivalence consistent with less than: two objects compare unequal exactly when one is less than the other in either direction for a strict total ordering of the value abstraction. Stream insertion operators are conventionally friends that return the stream reference for chaining. Increment operators in prefix and postfix forms repeat the yielded value lesson from the operators block at class level: prefix returns a reference to the incremented object, postfix returns the old value by copy after incrementing. That pair is a favourite class level probe because it reuses the one lesson rule inside a new mechanism.

The practice program defines addition returning a new measurement by value, equality and less than as const members, and a prefix increment returning a reference to the incremented object for chaining. The trace adds two measurements without modifying either operand, compares results for ordering, and increments through the returned reference twice in one chain. Each printed value verifies one design rule: purity of addition, bool results from comparisons, and reference return from prefix increment. Exam stems present candidate operator declarations and ask which compile, which placement is legal for a given symbol, and what a chained expression yields. Arity counting plus result type naming answer those stems mechanically.

## Call separate overloads and compare an operator result

The program defines deterministic addition, equality and less than operators plus a prefix increment returning a reference, then traces a pure addition, two comparisons and a chained increment.

```cpp
#include <iostream>
class Measurement {
    int units;
public:
    explicit Measurement(int value) : units(value) {}
    Measurement operator+(const Measurement& other) const {
        return Measurement(units + other.units);
    }
    bool operator==(const Measurement& other) const {
        return units == other.units;
    }
    bool operator<(const Measurement& other) const {
        return units < other.units;
    }
    Measurement& operator++() {
        ++units;
        return *this;
    }
    int value() const {
        return units;
    }
};
int main() {
    Measurement first(4);
    Measurement second(5);
    Measurement total = first + second;
    ++first;
    ++first;
    bool ordered = first < second;
    bool level = (total == Measurement(9));
    std::cout << first.value() << " " << total.value() << " " << ordered << " " << level << "\n";
    return 0;
}
```

The addition call selects the member operator with first as the implicit object and second as the explicit parameter. The body constructs a fresh measurement holding 9 and returns it by value, leaving both operands at 4 and 5 after the call. Storing that result in total gives a value reading of 9. Purity is observable because first still reads 4 before its own increments, which a mutating addition design would have disturbed.

The prefix increment runs twice on first as separate statements, raising units from 4 to 6 and returning a reference to the same object each time. The less than comparison then asks whether 6 is below 5 and stores false, printing 0. The equality comparison between total and a temporary measurement holding 9 is true, printing 1. The final line is therefore 6, 9, 0 and 1. A postfix increment in place of either prefix statement would have yielded the old value where a value was used, repeating the operators block rule inside member form.

The program prints:

```text
6 9 0 1
```

### Comparison table

| Operator form | Implicit object | Explicit parameters | Typical result |
| --- | --- | --- | --- |
| Member binary `a+b` | Left operand a | Right operand b | New combined object by value |
| Friend binary `a+b` | None | Both operands | New combined object by value |
| Member unary `-a` | Operand a | None | New negated object by value |
| Assignment `a=b` | Left operand a | Right operand b | Reference to a for chaining |
| Prefix `++a` | Operand a | None | Reference to incremented a |
| Postfix `a++` | Operand a | Dummy int parameter | Old value by copy |

Count operands before reading bodies: the implicit object supplies one operand for members, explicit parameters supply the rest, and the dummy int parameter marks postfix form. Result type naming then predicts chaining behaviour.

## Verify overload selection and addition for a value object

The [Microsoft Learn function overloading reference](https://learn.microsoft.com/en-us/cpp/cpp/function-overloading) describes selecting an overload from its parameter list. The [operator overloading examples](https://learn.microsoft.com/en-us/cpp/cpp/operator-overloading) show operators implemented with functions. The fixture defines an independent value and adds two without changing either operand.

```cpp
#include <cassert>
#include <iostream>

struct Units {
    int amount;

    int value() const { return amount; }
    int value(int multiplier) const { return amount * multiplier; }

    Units operator+(const Units& right) const
    {
        return Units{amount + right.amount};
    }
};

int main()
{
    const Units first{3};
    const Units second{5};
    const Units total = first + second;
    assert(first.value() == 3 && first.value(2) == 6);
    assert(total.value() == 8 && second.value() == 5);
    std::cout << total.value() << '\n';
}
```

Calling value with an extra integer selects the second member even though both return int. The addition expression calls the overloaded member on first with second as the right operand. Both inputs remain unchanged. A future overload of a compound assignment operator could intentionally update its left operand, so tests should check both results and operand state against the documented operation contract.

## Keep operator meaning consistent with the value type

- Overloading member functions by return type difference alone.
- Returning an addition result by reference to a local temporary object.
- Modifying operands inside a pure arithmetic operator that callers expect to be side effect free.
- Trying to overload precedence, ternary selection, scope resolution or member selection symbols.
- Writing postfix increment without the dummy int parameter that marks the form.
- Calling a const twin on a mutable object in a write context and losing the mutation.

## Resolve overloaded members and operators for the exam

- Count implicit and explicit operands for member and friend operators.
- State that precedence and arity cannot be changed by overloading.
- Return new objects by value from pure arithmetic operators.
- Return references from assignment and prefix increment for chaining.
- Select const member overloads for const objects.

## Check that addition returns a new result

- Member functions overload by parameter list like free functions in the same class.
- A const member function participates in overload selection for const objects.
- Operator overloads define member or friend functions named operator symbol.
- Built in operators cannot be overloaded and precedence cannot be changed.
- Operator functions follow arity, access and self assignment rules of the symbol.
