---
id: cpe-l-1.2
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-1.2]
lang: en
title: "C++ built-in data types and literals"
summary: "Fundamental C++ types for booleans, characters, signed and unsigned integers, floating-point values, and void, plus literal prefixes, suffixes, and escape sequences."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: "CPE: C++ Certified Entry-Level Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPE-20-01", "Syntax, Literals, and Operators"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/fundamental-types-cpp
    title: "Built-in types (Microsoft Learn C++)"
    checked: 2026-12-23
    expect: ["Built-in types", "int", "double", "bool"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A monitoring report chooses the wrong numeric type

An embedded sensor team is porting a data logger to C++. Each sensor packet contains a status flag, an ASCII grade code, a 16-bit port number, a high-resolution event counter that exceeds two billion, and a calibrated voltage reading. When a developer stores the event counter in a plain `int` or writes `012` thinking it means decimal twelve, the logger silently records wrong values. Choosing the right built-in data type and writing literals with the exact base prefix, type suffix, or escape sequence prevents these bugs before the code ever ships.

## Built-in types, literal bases, and suffixes

### Categories of built-in data types

C++ provides a set of fundamental (built-in) types that map directly to hardware-supported values:

- **Boolean (`bool`)**: stores logical truth values `true` or `false`. When printed to `std::cout` by default, `true` displays as `1` and `false` displays as `0`. Any non-zero numeric value converts to `true`, while `0` converts to `false`.
- **Character (`char`)**: occupies one C++ byte, which is eight bits on widely used platforms, such as `'A'` or `'7'`. Internally, `char` holds an integer character code (ASCII on most systems, where `'A'` is `65` and `'0'` is `48`).
- **Signed integer types**: `short` (or `short int`), `int`, `long` (or `long int`), and `long long` (or `long long int`). These represent negative, zero, and positive whole numbers. C++ guarantees minimum widths rather than exact byte counts on every platform: `short` is at least 16 bits, `int` is at least 16 bits (commonly 32 bits on modern desktops), `long` is at least 32 bits, and `long long` is at least 64 bits.
- **Unsigned integer types**: adding the `unsigned` modifier (`unsigned int`, `unsigned short`, `unsigned long`, `unsigned long long`, or `unsigned char`) restricts the type to non-negative values (`0` and above), doubling the maximum positive range for the same bit width.
- **Floating-point types**: `float` (single precision, typically 32 bits, about 6 to 7 significant decimal digits) and `double` (double precision, typically 64 bits, about 15 to 17 significant decimal digits) store numbers with fractional parts. `long double` offers extended precision.
- **The `void` type**: represents the absence of a value. You cannot declare a variable of type `void` (`void x;` is invalid), but `void` is used as the return type of functions that return no value, or in `void*` generic pointers.

### Integer literals, bases, and suffixes

An integer literal without a prefix is interpreted in **decimal** (base 10), such as `42`. C++ supports three other base prefixes:

- **Hexadecimal (base 16)**: prefix `0x` or `0X`, using digits `0` through `9` and letters `a` through `f` (or `A` through `F`). Example: `0x2A` equals `42`.
- **Octal (base 8)**: prefix `0` followed by digits `0` through `7`. Example: `052` equals `42` (`5 * 8 + 2`). Writing `08` is a compile error because `8` is not a valid octal digit.
- **Binary (base 2, C++14 and later)**: prefix `0b` or `0B`, using digits `0` and `1`. Example: `0b101010` equals `42`.

By default, an unsuffixed decimal integer literal has type `int` (or `long` / `long long` if the value does not fit in `int`). You can explicitly specify the type of an integer literal using **suffixes** (case-insensitive):

- `u` or `U` for `unsigned` (for example, `8080u`)
- `l` or `L` for `long` (for example, `100000L`)
- `ll` or `LL` for `long long` (for example, `9000000000LL`)
- Combined suffixes such as `ULL` for `unsigned long long`

### Floating-point, character, string, and boolean literals

- **Floating-point literals**: any literal containing a decimal point (such as `3.14` or `5.0`) or scientific notation exponent (`1.5e3` for `1500.0`, `2.5e-2` for `0.025`) has type `double` by default. Adding the suffix `f` or `F` (such as `0.75f`) makes it `float`. Adding `l` or `L` makes it `long double`.
- **Boolean literals**: `true` and `false` are keywords of type `bool`.
- **Character literals**: enclosed in **single quotes**, such as `'A'`, `'9'`, or `'\n'`. A character literal has type `char` and holds one character.
- **String literals**: enclosed in **double quotes**, such as `"Hello"`. Even a single character in double quotes, `"A"`, is a string literal (an array of `const char` containing `'A'` followed by a hidden null terminator `'\0'`), **not** a `char`.

### Escape sequences

Inside character and string literals, a backslash `\` starts an **escape sequence** to represent special or non-printable characters:

- `\n`: newline
- `\t`: horizontal tab
- `\\`: literal backslash character
- `\'`: literal single quote (needed inside `'...'`, as in `'\''`)
- `\"`: literal double quote (needed inside `"..."`, as in `"He said \"Hi\""`)
- `\0`: null character (integer value `0`, which marks the end of C-style strings)

| Literal Example | Category | Resulting C++ Type | Value / Notes |
| :--- | :--- | :--- | :--- |
| `true` | Boolean | `bool` | Logical true (`1` when printed by default) |
| `'A'` | Character | `char` | Single character (ASCII `65`) |
| `"A"` | String | `const char[2]` | `'A'` plus null terminator `'\0'` |
| `42` | Decimal integer | `int` | Base 10 value `42` |
| `0x2A` | Hexadecimal integer | `int` | Base 16 (`2 * 16 + 10 = 42`) |
| `052` | Octal integer | `int` | Base 8 (`5 * 8 + 2 = 42`) |
| `0b101010` | Binary integer | `int` | Base 2 (`32 + 8 + 2 = 42`) |
| `8080u` | Unsigned integer | `unsigned int` | Non-negative `8080` |
| `9000000000LL` | Long long integer | `long long` | Guaranteed at least 64 bits |
| `0.75f` | Floating-point | `float` | Single precision because of `f` |
| `3.14159` | Floating-point | `double` | Default type for floating literals |

## Read the types and values in a trace

The program below declares variables of each core built-in type, initializes them with different literal bases, suffixes, and escape sequences, and prints the results.

```cpp
#include <iostream>

int main() {
    bool isReady = true;
    char grade = 'A';
    int decVal = 42;
    int hexVal = 0x2A;
    int octVal = 052;
    int binVal = 0b101010;
    unsigned int port = 8080u;
    long long bigId = 9000000000LL;
    float ratio = 0.75f;
    double pi = 3.14159;

    std::cout << "bool: " << isReady << ", char: " << grade << '\n';
    std::cout << "42 in dec/hex/oct/bin: "
              << decVal << ' ' << hexVal << ' '
              << octVal << ' ' << binVal << '\n';
    std::cout << "port: " << port << ", bigId: " << bigId << '\n';
    std::cout << "ratio: " << ratio << ", pi: " << pi << '\n';
    std::cout << "Path:\tC:\\logs\\app.txt\n";
    return 0;
}
```

Step-by-step walkthrough:

1. `isReady` is initialized with `true` (`bool`). Printing it outputs `1`.
2. `grade` holds `'A'` (`char`), using single quotes.
3. `decVal`, `hexVal`, `octVal`, and `binVal` all store the exact same integer value `42`, written in four different bases.
4. `port` uses the `u` suffix to match `unsigned int`, and `bigId` uses `LL` for a `long long` literal, which has a width of at least 64 bits.
5. `ratio` uses `0.75f` (`float`), while `pi` uses `3.14159` (`double`).
6. The final `std::cout` line uses `\t` for a tab, `\\` to print each literal backslash in the Windows-style file path, and `\n` for a newline.

Compiled with `g++ -std=c++17 -Wall -Wextra` and executed, the output is:

```text
bool: 1, char: A
42 in dec/hex/oct/bin: 42 42 42 42
port: 8080, bigId: 9000000000
ratio: 0.75, pi: 3.14159
Path:	C:\logs\app.txt
```

## Verify both the literal type and its value

The [Microsoft Learn fundamental types reference](https://learn.microsoft.com/en-us/cpp/cpp/fundamental-types-cpp) describes built-in integer and floating-point categories. Its [numeric literals reference](https://learn.microsoft.com/en-us/cpp/cpp/numeric-boolean-and-pointer-literals-cpp) illustrates type suffixes and alternate integer bases. The fixture uses independent assertions for both spelling and numeric value.

```cpp
#include <iostream>
#include <limits>
#include <type_traits>

int main()
{
    constexpr auto mask = 0b1010u;
    constexpr auto attempts = 4LL;
    constexpr auto ratio = 0.5f;
    static_assert(std::is_same_v<decltype(mask), const unsigned int>);
    static_assert(std::is_same_v<decltype(attempts), const long long>);
    static_assert(std::is_same_v<decltype(ratio), const float>);
    static_assert(mask == 10u);
    static_assert(std::numeric_limits<unsigned int>::digits >= 16);
    std::cout << mask << ' ' << attempts << ' ' << ratio << '\n';
}
```

The prefix determines the base of the integer literal and the suffix chooses the group of candidate types. The small binary value fits unsigned int. The declarations themselves add const through constexpr, so the type assertions include that qualifier. The program prints `10 4 0.5`. Test the property's minimum using `numeric_limits` instead of hard-coding the size observed on a desktop. The suffix LL selects long long for this sample value, even on an implementation whose long long is wider than 64 bits.

## Avoid layout and conversion assumptions

- **Accidental octal literals**: Writing a leading zero on an integer such as `012` makes it octal (`10` in decimal), not `12`, and `08` or `09` fails to compile.
- **Confusing `'A'` with `"A"`**: `'A'` is a single `char`, whereas `"A"` is a string literal (`const char[2]`). Assigning `"A"` to a `char` variable fails to compile.
- **Forgetting that `double` is the default floating-point literal**: `3.14` has type `double`, not `float`. Assigning a `double` literal to a `float` may trigger a narrowing conversion warning unless you add `f` (`3.14f`).
- **Unescaped backslashes in file paths**: Writing `"C:\new\test.txt"` interprets `\n` as a newline and `\t` as a tab. Always double backslashes (`\\`) when you want literal backslashes.
- **Assigning negative values to `unsigned` types**: Assigning `-1` to an `unsigned int` does not produce `-1`; it wraps around using modulo arithmetic to a very large positive number.

## Interpret a literal's type for the exam

- Know the exact difference between `0x` (hex), `0` (octal), and `0b` (binary) prefixes, and be able to convert small octal or hex literals to decimal.
- Remember that `void` cannot be used to declare a regular variable, only function return types (or `void*`).
- Expect questions testing `char` vs string literals (`'x'` vs `"x"`) and escape sequences (`\n`, `\t`, `\\`, `\'`, `\"`, `\0`).
- Remember that unsuffixed `3.5` is `double` while `3.5f` is `float`, and `10LL` is `long long`.

## Review types independently of their spelling

- Core C++ built-in types include `bool`, `char`, signed/unsigned integers (`short`, `int`, `long`, `long long`), floating-point types (`float`, `double`), and `void`.
- Integer literals default to decimal (`42`) but support `0x` (hex), `0` (octal), and `0b` (binary) prefixes, plus `u`, `l`, and `ll` suffixes.
- Floating-point literals default to `double` unless suffixed with `f` (`float`) or `L` (`long double`).
- Character literals use single quotes (`'A'`), while string literals use double quotes (`"A"`) and include a null terminator.
- Escape sequences such as `\n`, `\t`, `\\`, and `\"` represent special characters inside character and string literals.
