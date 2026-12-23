---
id: cpa-l-1.5
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-1.5]
lang: en
title: "Literals in decimal, octal, hexadecimal, binary and character forms"
summary: "A leading zero selects octal and 0x selects hexadecimal while 0b selects binary in modern C++. Suffixes such as u, l and f adjust the literal type after the digit sequence is read. Character literals hold one character value and bool literals are true and false. Floating literals may use decimal digits, a fraction, an exponent, or both. String literals are arrays of char with a terminating null character."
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
## A copied configuration literal has an unexpected base

A configuration file parser reads a device address written as 0177 and also accepts a mask written in hexadecimal. A junior developer treats 0177 as one hundred seventy seven and the mask logic fails on the bench. The team needs a precise account of how literal spelling selects the base and type before any assignment or conversion happens, so parser tests can name the exact value each spelling produces.
## Integer bases, suffixes, and character forms
### Integer literals and bases

An integer literal without a prefix is decimal, unless it begins with a single zero followed by digits, in which case it is octal. The literal 0177 is therefore octal for the decimal value 127, because the leading zero selects base eight and digits eight and nine would be invalid inside it. A literal beginning with 0x or 0X is hexadecimal, with digits 0 to 9 and letters a to f in either case, so 0x7f is also 127. A literal beginning with 0b or 0B is binary in C++14 and later, so 0b1111111 is 127 as well. Digit separators written as single apostrophes between digits, such as 1'000'000, are ignored by the compiler and exist only to make long literals readable. A separator cannot appear at the start, at the end, next to a prefix, or doubled.

The longest suffix is read after the digits. The letters u or U mark unsigned, l or L mark long, ll or LL mark long long, and combinations such as ul, lu, ull and llu mark the corresponding unsigned wide types. Suffix choice matters when a decimal literal would otherwise overflow int, because the type is chosen from the literal sequence and suffix by fixed rules that prefer a type able to hold the value. Hexadecimal and octal literals follow a slightly different selection that can pick an unsigned type earlier. An exam trace that assigns `0xffffffff` to an int relies on that selection plus the conversion to the target type, while a trace that assigns the same literal to an unsigned int stores the full value.

### Floating literals and exponents

A floating literal contains a decimal point, an exponent part introduced by e or E, or both. The literal 1.5 is a double, 1e3 is a double with value 1000.0, and 1.5e-2 is a double with value 0.015. A trailing f or F makes the literal a float, and a trailing l or L makes it a long double. Without a suffix the default floating literal type is double, which is why storing a bare decimal literal into a float draws a narrowing warning in brace initialisation. Hexadecimal floating literals with a p exponent exist in the standard and in C++17, but they are rare in course code and in exam stems beyond recognition that the p form belongs to hexadecimal floats.

An exponent shifts the value by a power of ten in decimal literals. The exponent sign is written without spaces and the exponent digits follow e or E directly. Writing 2e3 gives 2000.0, while writing 2e-3 gives 0.002. A literal such as 1e400 overflows double and becomes infinity in common evaluations rather than a compile error. Parser code should therefore validate ranges after conversion instead of trusting literal form. For exam tracing, the suffix and the presence of a point or exponent decide the type first, and only then does conversion to a target variable apply.

### Character, bool and string literals

A character literal encloses one character or one escape sequence in single quotes. Escape sequences begin with a backslash and include the newline escape, the tab escape, the backslash escape, the single quote escape, the double quote escape, and the null escape written as backslash followed by zero. Multi character constants in single quotes have implementation defined values and must be avoided. Single quotes denote one character, double quotes begin a string literal, and mixing them is a compile error rather than a style issue.

The bool literals are true and false, and they convert to integer 1 and 0 when used in arithmetic after promotion. A string literal in double quotes has array type with a terminating null character appended by the compiler, and adjacent string literals concatenate at compile time. A char literal cannot hold a whole word, and a string literal cannot be stored in a single char without narrowing to its first element semantics through indexing only. Wide and UTF prefixed literals such as L'a', u'a', U'a', u8'a' and their string forms exist for other encodings and name distinct types. Exam items test prefix recognition and the single quote versus double quote boundary most often.

## Use equivalent numeric literals with different spellings

The program prints the same decimal value reached through three bases, then shows the effect of suffixes and character literals on type and stored value.

```cpp
#include <iostream>
int main() {
    int octalValue = 0177;
    int hexValue = 0x7f;
    int binaryValue = 0b1111111;
    unsigned int mask = 0xffu;
    long big = 1000000L;
    double small = 1.5e-2;
    char letter = 'A';
    char digitChar = '7';
    bool flag = true;
    int flagInt = flag;
    std::cout << octalValue << " " << hexValue << " " << binaryValue << "\n";
    std::cout << mask << " " << big << " " << small << "\n";
    std::cout << letter << " " << digitChar << " " << flagInt << "\n";
    return 0;
}
```

The first line reaches 127 through three spellings. The octal literal 0177 uses base eight, the hexadecimal literal 0x7f uses base sixteen with f as fifteen, and the binary literal 0b1111111 uses seven one bits. All three store the same int value, and the printed line confirms the equivalence. The parsing bug disappears once the leading zero is recognised as a base selector rather than a decorative zero.

The second line shows suffix and exponent effects. The suffix u on 0xffu marks an unsigned literal with value 255, the suffix L on the decimal literal marks a long with value one million, and the floating literal 1.5e-2 is a double with value 0.015 because the exponent moves the point two places left. The third line shows plain character and bool literals: letter holds A, digitChar holds the character 7 rather than the number seven, and converting true to int gives 1. Printing digitChar shows the glyph 7, while storing it into an int would give the character code instead of the digit value.

The program prints:

```text
127 127 127
255 1000000 0.015
A 7 1
```

### Comparison table

| Spelling | Base or kind | Value in sample |
| --- | --- | --- |
| 0177 | Octal from leading zero | 127 |
| 0x7f | Hexadecimal from 0x prefix | 127 |
| 0b1111111 | Binary from 0b prefix | 127 |
| 0xffu | Hexadecimal unsigned literal | 255 |
| 1.5e-2 | Decimal floating literal with exponent | 0.015 |
| '7' | Character literal | Glyph 7 with a character code value |

Read the prefix and suffix before the digits. The base is chosen by the opening characters and the type is refined by the closing suffix, and both decisions happen before any conversion to a variable.

## Show four notations with the same numeric meaning

The [Microsoft Learn numeric literals examples](https://learn.microsoft.com/en-us/cpp/cpp/numeric-boolean-and-pointer-literals-cpp) describe the radix prefixes and type suffixes. The report fixture writes the same small unsigned value using four spellings.

```cpp
#include <iostream>
#include <type_traits>

int main()
{
    constexpr auto decimal = 26u;
    constexpr auto octal = 032u;
    constexpr auto hex = 0x1Au;
    constexpr auto binary = 0b11010u;
    static_assert(decimal == octal && octal == hex && hex == binary);
    static_assert(std::is_same_v<decltype(binary), const unsigned int>);
    std::cout << decimal << ' ' << octal << ' ' << hex << ' ' << binary << '\n';
}
```

The literal spellings guide source parsing and do not prescribe later stream formatting. All four values print as decimal 26 with default stream flags. The unsigned suffix and the small representable value make the literal type unsigned int, and the constexpr variable's declaration adds const. A leading zero without an explicit hexadecimal or binary prefix can instead select octal. A source change that appears to add display padding can therefore change the compiled value.

## Distinguish source notation from displayed representation

- Reading 0177 as decimal 177 because the leading zero was treated as decoration.
- Using digits 8 or 9 inside an octal literal, which the compiler rejects.
- Placing digit separators at the start or end of a literal where they are ill formed.
- Expecting a bare decimal literal to be a float when the default floating type is double.
- Confusing the character literal for digit seven with the integer value seven.
- Writing a word in single quotes and expecting a string type to result.

## Infer literal values and types for the exam

- Convert a literal among decimal, octal, hexadecimal and binary spellings.
- Name the type selected by common suffixes on integer and floating literals.
- Distinguish character literals from string literals by quoting and type.
- Apply a decimal exponent to obtain the floating value of a literal.
- Recognise valid and invalid digit separator placement.

## Check values after parsing and before formatting

- A leading zero selects octal and 0x selects hexadecimal while 0b selects binary in modern C++.
- Suffixes such as u, l and f adjust the literal type after the digit sequence is read.
- Character literals hold one character value and bool literals are true and false.
- Floating literals may use decimal digits, a fraction, an exponent, or both.
- String literals are arrays of char with a terminating null character.
