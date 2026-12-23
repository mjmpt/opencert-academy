---
id: cpa-l-1.8
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-1.8]
lang: en
title: "Type conversion, casting, promotion and sizeof"
summary: "Usual arithmetic conversions bring binary operands to a common type before the operation. Integral promotion widens small integer types toward int or unsigned int before promotion rules apply. Floating to integer conversion truncates toward zero and out of range results are undefined. Explicit casts with static_cast state the intended conversion in the source text. sizeof yields a size_t byte count and does not evaluate its operand expression."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/standard-conversions
    title: "Standard conversions (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["Integral promotions", "usual arithmetic conversions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A conversion hides the type used by arithmetic

A telemetry average is stored into an integer count and loses its fraction without anyone noticing, while a size calculation divides the byte size of an array by the byte size of a pointer obtained through a function parameter and reports one element. The maintainer must trace each conversion at the exact point where the language performs it, then make the intended conversions explicit so the values stop depending on silent rules.
## Promotions, initialization, and sizeof
### Usual arithmetic conversions and promotion

When a binary arithmetic operator has operands of different types, the usual arithmetic conversions first bring both operands to a common type. Floating types dominate integers in a fixed order from long double down to double and then float. With no floating operand, integral promotions apply first, lifting char and short values to int when int can hold their range or to unsigned int otherwise. Further rules then select unsigned long, long or unsigned int as the common type depending on the operand pair, with signedness interactions that can turn a comparison with a negative literal into an unsigned comparison. The result of the operation has the common type, and only afterwards does assignment convert to the target variable type if needed.

That ordering explains several classic surprises. Adding an int and an unsigned int yields an unsigned int because the common type rule picks the unsigned form at equal rank. Comparing `-1 < 1u` converts the negative literal to unsigned with a huge value, so the comparison is false. Dividing two ints truncates because both operands are integers at operation time, even when the destination is a double. Writing the conversion before the operation, with a cast on the operand that must change kind, is the reliable fix. Exam items trace the common type first and the stored value second, in that order, every time.

### Standard conversions in assignment and return

Assigning a floating value to an integer type truncates the fraction toward zero, so storing 2.9 gives 2 and storing the sum of 0.5 and 0.25 into an int gives 0. Storing a value outside the representable range of the target integer type is undefined behaviour in the floating to integer direction and implementation defined in the narrowing unsigned to signed direction, so range checks belong before such stores in real code. Converting an integer to a floating type can lose precision for very large values beyond the exact integer capacity of the significand. Converting between signed and unsigned types of matching width preserves the bit pattern and changes the interpretation, which the types lesson already used for the wrap example.

Return statements and argument passing apply the same conversion philosophy toward the declared return or parameter type. A function declared to return int that returns a double expression truncates the fraction. A function declared to take double that receives an int argument converts the argument upward. Brace initialisation rejects some narrowing conversions at compile time, which turns silent losses into visible errors and is therefore preferred for declarations. The exam expects learners to name the direction of each conversion in a trace: promotion upward is value preserving, truncation downward toward zero drops the fraction, and unsigned reinterpretation changes meaning without changing bits.

### Casts and the sizeof operator

A cast names the target type explicitly. The C style cast and the functional cast can perform several conversions at once, which hides intent. The named casts static_cast, dynamic_cast, const_cast and reinterpret_cast each perform one family of conversion and are checked by the compiler for that family. static_cast handles numeric conversions, void pointer conversions in the safe direction, pointer adjustments between related class types, and enum to integer conversions. dynamic_cast performs a checked downcast between polymorphic class types at run time. const_cast adds or removes cv qualification. reinterpret_cast reinterprets bits between unrelated pointer types and is the dangerous escape hatch. For this objective the working distinction is static_cast for ordinary explicit conversions in place of silent ones, with the other casts developed in the classes block.

The sizeof operator yields the size in bytes of a type or of an expression result, with result type std::size_t from the cstddef facilities. The operand expression is not evaluated when sizeof is applied to an expression, so `sizeof(x++)` reports the type size without incrementing x. Parentheses are required for a type name and optional for a simple expression. Applying sizeof to an array measures the whole array, while applying it to a pointer measures the pointer itself, which is the decay trap from the aggregates lesson. The idiom `sizeof(array)/sizeof(array[0])` counts elements while the array is still an array in scope. Sizes beyond one byte for char are implementation defined, so portable code queries sizes instead of hardcoding them.

## Observe promotions before explicitly converting a value

The program contrasts a silent truncating store with an explicit conversion, counts array elements with the sizeof idiom, and shows that sizeof does not evaluate an increment expression.

```cpp
#include <iostream>
int main() {
    double total = 9.0;
    int count = 2;
    double average = total / count;
    int stored = total / count;
    int roundedStyle = static_cast<int>(total / count + 0.5);
    int readings[4] = {5, 9, 2, 4};
    std::size_t elements = sizeof(readings) / sizeof(readings[0]);
    int probe = 7;
    std::size_t probeSize = sizeof(probe++);
    bool comparison = (-1 < 1u);
    std::cout << average << " " << stored << " " << roundedStyle << " " << elements << "\n";
    std::cout << probe << " " << probeSize << " " << comparison << "\n";
    return 0;
}
```

The division `total/count` has a double operand, so the int count converts upward and the quotient is the double 4.5, stored into average without loss. Storing the same expression into the int variable stored truncates toward zero to 4, which is the silent loss from the scenario. Adding 0.5 before an explicit static_cast to int gives 5.0 worth of truncation to 5, showing that rounding must be written deliberately when it is wanted. Elements uses the sizeof idiom while the array is intact and correctly reports 4.

The probe variable starts at 7. The sizeof expression mentions probe with a postfix increment, but sizeof does not evaluate its operand, so probe still prints 7 afterwards while probeSize records the byte size of int on the sample target. Byte sizes for int are implementation defined in general, yet the printed probe value is the portable teaching point and the element count is portable as well. The final comparison converts the negative literal to unsigned in the usual conversions, producing a huge unsigned value that is not less than 1u, so the bool prints 0. That single value demonstrates why mixed signed and unsigned comparisons need explicit casts in reviewed code.

The program prints:

```text
4.5 4 5 4
7 4 0
```

### Comparison table

| Conversion point | Where it happens | Sample effect |
| --- | --- | --- |
| Binary operation | Common type chosen before the operation | `9.0/2` stays floating point |
| Store into int | After the operation result exists | 4.5 truncates to 4 |
| Explicit static_cast | Exactly at the written cast | 4.5 plus 0.5 becomes 5 |
| sizeof on an array | Whole array measured in scope | Element count idiom gives 4 |
| sizeof on an expression | Operand is not evaluated | Postfix increment does not run |
| Signed with unsigned | Usual conversions decide signedness | `-1 < 1u` is false |

Trace conversions in operation order: common type first, operation second, store third. Most wrong answers move the store conversion to the front of the trace and then predict fractional or signed results that never occur.

## Measure expression type independently from stored element size

The [Microsoft Learn standard conversions reference](https://learn.microsoft.com/en-us/cpp/cpp/standard-conversions) describes integral promotions. Its [sizeof reference](https://learn.microsoft.com/en-us/cpp/cpp/sizeof-operator) distinguishes the size of an object from a result computed by arithmetic. The fixture tests both without assuming the machine's int byte count.

```cpp
#include <cassert>
#include <iostream>
#include <type_traits>

int main()
{
    const short left{3};
    const short right{4};
    const auto sum = left + right;
    static_assert(std::is_same_v<decltype(sum), const int>);
    static_assert(sizeof(sum) == sizeof(int));
    assert(static_cast<short>(sum) == 7);
    std::cout << sum << '\n';
}
```

Both operands promote to int before addition, so deducing the result with auto produces an int variable with the specified const qualification. The explicit narrow conversion is safe for the known small value. The size of either input is a property of short and need not equal the size of the promoted result. Verify the destination range before applying the same conversion to an arbitrary input count.

## Keep type width separate from arithmetic result

- Expecting a double destination to rescue an integer division that already truncated.
- Comparing a negative signed value with an unsigned value without considering the common type.
- Using sizeof on a decayed pointer parameter and expecting the caller array size.
- Believing sizeof evaluates a postfix increment in its operand expression.
- Storing a floating result into an int and expecting rounding instead of truncation toward zero.
- Using a C style cast where a named cast would state one checked conversion family.

## Predict expression types for the exam

- Determine the common type of a mixed arithmetic expression.
- Trace truncation when a floating result is stored into an integer.
- Use static_cast to make an intended conversion explicit.
- Count array elements with sizeof while the array is in scope.
- State that sizeof does not evaluate its operand expression.

## Verify static types and numeric results separately

- Usual arithmetic conversions bring binary operands to a common type before the operation.
- Integral promotion widens small integer types toward int or unsigned int before promotion rules apply.
- Floating to integer conversion truncates toward zero and out of range results are undefined.
- Explicit casts with static_cast state the intended conversion in the source text.
- sizeof yields a size_t byte count and does not evaluate its operand expression.
