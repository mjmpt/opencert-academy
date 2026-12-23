---
id: cpa-l-1.4
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-1.4]
lang: en
title: "Predefined standard types, ranges and internal representations"
summary: "Built in types fall into integral, floating point and void families defined by the standard. Minimum ranges are guaranteed while exact sizes beyond char vary by implementation. Signed integer negative values use a two complement representation on current implementations. Floating point types approximate fractional values with the IEEE representation on common targets. Type synonyms such as signed and signed int name the same type."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/fundamental-types-cpp
    title: "Built-in types (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["Built-in types", "integral"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## An input record has a larger range than a desktop type assumption

A telemetry logger stores a sensor count, a pressure reading and an on or off flag, and a port to another compiler changes the printed size of a long value. The team must explain which facts about types are promised by the language and which facts are properties of one implementation. The lesson goal is to separate guaranteed minima and relationships from platform sizes that code must query with sizeof instead of assuming.
## Standard type guarantees and implementation details
### Integral types and guaranteed minima

Integral types represent whole numbers and include bool, the character types, and the signed and unsigned integer types built from short, int, long and long long with optional signed or unsigned modifiers. The standard guarantees minimum ranges and a size ordering: char is at least 8 bits, short at least 16 bits, int at least 16 bits, long at least 32 bits, and long long at least 64 bits, with each type at least as wide as the previous one in the chain. Exact widths beyond those minima are implementation defined. On many desktop targets int is 32 bits and long is 32 bits on Windows but 64 bits on Linux, so code that prints a hardcoded long maximum is describing a platform, not the language. Exam answers that state a universal size for long or for pointers are distractors unless the question names an implementation.

Signed types hold positive, negative and zero values. Unsigned types hold zero and positive values over a range that starts at zero and reaches one less than a power of two related boundary. Converting a negative value to an unsigned type of the same width wraps modulo the range size, which is defined behaviour for unsigned arithmetic as well. The character types are integral types with special roles: plain char is a distinct type from signed char and unsigned char even when it shares a representation with one of them on a given target. bool is a distinct integral type whose values are true and false, stored in at least one byte with implementation defined size beyond that minimum.

### Floating point types and approximation

Floating point types are float, double and long double, ordered so that double is at least as wide as float and long double is at least as wide as double. They store an approximation governed by a sign, an exponent and a significand, using the IEEE 754 representation on all common desktop and server targets. That representation cannot store most decimal fractions exactly, so repeated addition of 0.1 accumulates a small error. Code must compare floating results with a tolerance in real work and must not use equality as a general test for computed fractional values. The exam expects recognition that a value such as 0.1 has no exact binary form in a float or double, while values such as 0.5 and 0.25 are exact because they are powers of two fractions.

Range and precision pull in opposite directions. A double reaches far larger magnitudes than a float and carries more decimal digits of precision, roughly fifteen significant decimal digits against roughly six or seven for float under the common IEEE formats. Converting a double that is too large for float yields infinity rather than a defined error in many operations. Integer to floating conversion can also lose precision for very large integers beyond the exact integer capacity of the significand. Choosing double as the default floating type, and float only when storage or interface requirements demand it, is the safe professional default that exam items reward.

### Internal representation and synonyms

For signed integers the current standard mandates a two complement representation, which fixes how negative values map to bit patterns and removes the old alternative representations. Overflow of a signed integer during arithmetic is still undefined behaviour, so representation knowledge does not license overflowing a signed type. Unsigned overflow wraps modulo one more than the maximum value, which code can use deliberately for mask arithmetic. Character types encode text in an execution character set, with char and the signed or unsigned char variants sharing byte size but remaining distinct types for overload and conversion purposes. Wide character types and the UTF sized char8_t, char16_t and char32_t types exist for other encodings and are distinct types as well.

Several spellings name synonyms of one type. The groups include short and short int, int and signed and signed int, unsigned and unsigned int, and the corresponding long forms. Writing `unsigned bananas` declares an unsigned int variable named bananas, and writing plain `signed` declares a signed int. A variable cannot have type void, because void describes an empty set of values used for function returns and generic pointers. An exam item that lists type names and asks which pair names the same type is testing exactly this synonym table, and an item that asks which size is guaranteed is testing the minima rather than a remembered platform table.

## Inspect type properties through numeric limits

The program stores a count, a flag and a fractional pressure in the three families, then prints only guaranteed representation facts, so the output is stable across compilers.

```cpp
#include <iostream>
int main() {
    int count = -12;
    unsigned int level = 12u;
    unsigned int wrapped = static_cast<unsigned int>(count);
    bool active = true;
    double pressure = 0.5;
    float ratio = 0.25f;
    double tenth = 0.1;
    bool tenthExact = (tenth == 0.1);
    int promoted = static_cast<int>(pressure + ratio);
    std::cout << count << " " << (wrapped > level) << " " << active << "\n";
    std::cout << pressure << " " << ratio << " " << tenthExact << " " << promoted << "\n";
    std::cout << sizeof(char) << " " << (sizeof(short) >= sizeof(char)) << "\n";
    return 0;
}
```

The first line shows signed and unsigned interpretation of one bit pattern at matching width. The variable count holds `-12` as a signed int. Converting it to unsigned int gives a large positive value because the conversion wraps modulo the unsigned range, so the comparison `wrapped>level` is true and prints 1. The flag active prints as 1 because bool output without boolalpha uses the numeric form. None of this depends on printing a platform maximum; the wrap fact is defined by the conversion rule for matching widths.

The second line uses exact binary fractions. Pressure 0.5 and ratio 0.25 are exact, their sum 0.75 converts to int by truncation toward zero as integer 0 in the promoted variable only if the cast is applied after addition, and the trace value shown is therefore 0. The comparison `tenth==0.1` compares a double literal with the same literal stored in a double, so it is true in this direct case; the teaching point is that computed decimal fractions would not share that guarantee. The final line prints guaranteed facts only: sizeof(char) is 1 by definition and the short type is at least as wide as char by the standard size ordering.

The program prints:

```text
-12 1 1
0.5 0.25 1 0
1 1
```

### Comparison table

| Fact | Guaranteed by standard | Platform specific |
| --- | --- | --- |
| sizeof(char) | Exactly 1 byte | Not applicable |
| short width | At least 16 bits | May be wider |
| long width | At least 32 bits | 32 bits on Windows, 64 bits on Linux desktops |
| double versus float width | Double at least as wide as float | Exact byte sizes vary |
| 0.1 in binary | No exact finite binary form | Approximation error depends on type |
| Negative signed pattern | Two complement representation | Arithmetic overflow remains undefined |

Sort every type fact into one column before answering. Questions that name no implementation can only rely on the guaranteed column, and that sorting step removes most size based distractors.

## Check the type's signedness and available value precision

The [Microsoft Learn limits reference](https://learn.microsoft.com/en-us/cpp/standard-library/numeric-limits-class) documents properties including digits and is_signed for types with specialized limits. The [fundamental types reference](https://learn.microsoft.com/en-us/cpp/cpp/fundamental-types-cpp) distinguishes supported arithmetic types. This fixture asks for portable properties rather than asserting the target has a particular int size.

```cpp
#include <iostream>
#include <limits>

int main()
{
    using Count = unsigned long long;
    static_assert(!std::numeric_limits<Count>::is_signed);
    static_assert(std::numeric_limits<Count>::digits >= 64);
    static_assert(std::numeric_limits<int>::is_signed);
    std::cout << std::numeric_limits<int>::digits << ' '
              << std::numeric_limits<Count>::digits << '\n';
}
```

Digits counts value bits for these integer types, excluding the sign bit for a signed type. The native output reports the local properties. The assertions use guarantees needed by the example, not a local byte count. A data format specifying an exact width should use a matching supported type and explicit encoding rules rather than assuming an ordinary type and native object representation match the format.

## Separate portable minimums from local observations

- Stating a universal byte size for long or for int beyond the guaranteed minima.
- Expecting decimal fractions such as 0.1 to be stored exactly in float or double.
- Treating signed overflow as defined wrap because unsigned overflow wraps.
- Confusing plain char, signed char and unsigned char as one interchangeable type.
- Assigning `0.1` computed through additions and then testing equality with a literal.
- Printing a platform maximum from memory instead of querying the type with sizeof.

## Read signedness and precision for the exam

- Match a type name to its family: integral, floating point or void.
- Recall guaranteed minimum widths and the size ordering between integer types.
- Recognise synonym spellings that name the same signed or unsigned type.
- Explain why 0.1 is approximate in binary floating point types.
- State the result of converting a negative value to an unsigned type of equal width.

## Check actual range requirements before choosing a type

- Built in types fall into integral, floating point and void families defined by the standard.
- Minimum ranges are guaranteed while exact sizes beyond char vary by implementation.
- Signed integer negative values use a two complement representation on current implementations.
- Floating point types approximate fractional values with the IEEE representation on common targets.
- Type synonyms such as signed and signed int name the same type.
