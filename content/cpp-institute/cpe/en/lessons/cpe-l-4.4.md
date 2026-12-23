---
id: cpe-l-4.4
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids:
  - cpe-4.4
lang: en
title: Declare, initialize, and manipulate std::string objects
summary: Learn how to declare and initialize std::string objects, inspect length and emptiness, access characters safely, concatenate text, and read full lines with std::getline versus stream extraction.
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: "CPE: C++ Certified Entry-Level Programmer Certification (C++ Institute)"
    checked: 2026-12-23
    expect:
      - CPE-20-01
      - Structures and Strings
  - url: https://learn.microsoft.com/en-us/cpp/standard-library/basic-string-class
    title: "basic_string class | Microsoft Learn"
    checked: 2026-12-23
    expect:
      - basic_string
  - url: https://learn.microsoft.com/en-us/cpp/standard-library/string
    title: "<string> | Microsoft Learn"
    checked: 2026-12-23
    expect:
      - string
review:
  expert:
    by: ""
    date: ""
  second:
    by: ""
    date: ""
status: draft
---

## A report loses the spaces in a text label

Suppose you are writing a registration CLI tool that prompts users for their full name, formats a personalized greeting, and validates that the entered name is not empty. If you used C-style `char` arrays (`char name[50]`), you would have to guard against buffer overflows manually, track null terminators (`'\0'`), and call `strcpy` or `strcat` for every operation.

C++ provides `std::string` in the `<string>` header to handle text safely and automatically. A `std::string` manages its own dynamic memory, grows as you append characters, knows its own length in constant time, and integrates directly with `std::cin`, `std::cout`, and `std::getline`.

## String construction, storage, and line input

### Including `<string>` and constructing `std::string` objects

Always include `<string>` whenever you declare or manipulate `std::string` objects (even if another header like `<iostream>` happens to pull it in indirectly on some compilers, relying on indirect includes is not portable).

`std::string` offers several convenient constructors and initialization forms:

```cpp
#include <string>

std::string s1;                // empty string ""
std::string s2 = "Hello";      // copy initialization from C-string literal
std::string s3("C++");         // direct initialization from C-string literal
std::string s4{"World"};       // brace initialization
std::string s5(5, '*');        // "*****" (5 copies of '*')
std::string s6(s2);            // copy of s2 ("Hello")
```

Notice `std::string s5(5, '*')` uses parentheses `(count, ch)` to repeat a character `count` times. Be careful not to use braces `{5, '*'}` here, because `{5, '*'}` would be interpreted as an initializer list of characters (`'\x05'` and `'*'`), producing a completely different string.

### Inspecting size: `size()`, `length()`, and `empty()`

To check how many characters a `std::string` currently holds, call `size()` or `length()`. Both return a `std::size_t` (an unsigned integer type) and are completely synonymous:

```cpp
std::string word = "C++17";
std::cout << word.size() << " " << word.length() << "\n"; // 5 5
```

Neither `size()` nor `length()` counts the internal null terminator; they return the exact number of characters in the string.

To test whether a string has zero characters, prefer `s.empty()` over `s.size() == 0`. `empty()` returns `true` when the string is empty and `false` otherwise, expressing your intent clearly.

### Character access: `[]` vs `at()`

You can read or modify individual characters inside a `std::string` using either the subscript operator `[]` or the `.at()` member function, with zero-based indices from `0` to `s.size()-1`:

```cpp
std::string text = "hello";
text[0] = 'H';        // "Hello"
char ch = text.at(4); // 'o'
```

| Access method | Bounds checked? | Out-of-range behavior | Typical use |
| --- | --- | --- | --- |
| `s[index]` | No | Undefined behavior | Hot loops where `index < s.size()` is already verified |
| `s.at(index)` | Yes | Throws `std::out_of_range` | Untrusted or dynamic indices where safety matters |

Remember that `s[s.size()]` is valid to read in C++11+ (it returns `'\0'`), yet modifying `s[s.size()]` is undefined behavior. To stay safe, treat valid character indices as `0` through `s.size()-1`.

### Concatenation: `+`, `+=`, and `append()`

You can join strings and characters using `+`, `+=`, or `.append()`:

```cpp
std::string a = "Hello";
std::string b = a + ", " + "C++!"; // creates a new string
a += " World";                     // modifies a in place
a.append(3, '!');                  // appends "!!!" in place
```

Keep two rules in mind when using `+`:

1. At least one operand of `+` must be a `std::string`. Writing `"Hello" + "World"` fails to compile because both operands are C-style string literals (`const char[]`), and C++ cannot add two pointers. Write `std::string("Hello") + "World"` or assign the first part to a `std::string` variable first.
2. When building a string in a loop, prefer `+=` or `append()` over `s = s + chunk`. `+=` and `append()` modify `s` in place and avoid allocating a brand-new temporary string on every iteration.

### Reading strings: `std::getline(std::cin, s)` vs `>>`

Reading text from an input stream (`std::cin` or `std::istringstream`) behaves very differently depending on whether you use the extraction operator `>>` or `std::getline`:

- `std::cin >> s` skips leading whitespace (spaces, tabs, newlines) and reads characters only until the next whitespace character. If the user types `Alice Johnson`, `std::cin >> s` stores only `"Alice"` and leaves `" Johnson"` in the input buffer.
- `std::getline(std::cin, s)` reads all characters, including spaces, up to the next newline character `'\n'`. It consumes the `'\n'` from the stream and discards it (it is not stored in `s`).

A classic trap occurs when you mix `>>` and `std::getline`:

```cpp
int id;
std::string name;
std::cin >> id;           // leaves '\n' in the input buffer!
std::getline(std::cin, name); // reads empty string up to that '\n'!
```

After `std::cin >> id`, the newline character from pressing Enter remains in the stream. The immediate `std::getline` sees that `'\n'` right away and reads an empty line. To fix this, discard the leftover newline with `std::cin.ignore()` (or `std::getline(std::cin >> std::ws, name)` to skip leading whitespace before reading the line).

## Read and update an independent string value

Let us trace a complete program that demonstrates `std::string` constructors, `size()`, `empty()`, `[]`, `at()`, `+`, `+=`, `append()`, and reading a full line with `std::getline` followed by `>>`.

1. Include `<iostream>`, `<sstream>` (to simulate user input cleanly with `std::istringstream`), and `<string>`.
2. Construct `greeting`, `stars` (using the `(count, char)` constructor), and `target`.
3. Build `message` with `+`, then extend it in place with `.append(" ")` and `+= stars`.
4. Print `message`, `message.size()`, `message.empty()`, `message[0]`, and `message.at(message.size()-1)`.
5. Use `std::istringstream input("Alice Johnson\n42\n")` to demonstrate `std::getline(input, fullName)` reading the full line including the space, followed by `input >> badge` reading the integer `42`.

```cpp
#include <iostream>
#include <sstream>
#include <string>

int main() {
    std::string greeting = "Hello";
    std::string stars(5, '*');
    std::string target("C++");

    std::string message = greeting + ", " + target + "!";
    message.append(" ");
    message += stars;

    std::cout << "Message: " << message << "\n";
    std::cout << "Length: " << message.size() << ", empty: " << std::boolalpha << message.empty() << "\n";
    std::cout << "First char: " << message[0] << ", last char: " << message.at(message.size()-1) << "\n";

    std::istringstream input("Alice Johnson\n42\n");
    std::string fullName;
    std::getline(input, fullName);
    int badge = 0;
    input >> badge;
    std::cout << "Name: " << fullName << ", Badge: " << badge << "\n";
    return 0;
}
```

Compiling with `g++ -std=c++17 -Wall -Wextra` and running produces:

```text
Message: Hello, C++! *****
Length: 17, empty: false
First char: H, last char: *
Name: Alice Johnson, Badge: 42
```

Notice that `std::getline` captured `"Alice Johnson"` intact (13 characters including the space) and consumed the `'\n'`, allowing `input >> badge` to read `42` cleanly on the next line.

## Preserve a label with spaces when reading and copying

The [Microsoft Learn string getline reference](https://learn.microsoft.com/en-us/cpp/standard-library/string-functions#getline) describes extracting a whole line up to the delimiter. The [basic_string reference](https://learn.microsoft.com/en-us/cpp/standard-library/basic-string-class) documents construction, size, and appending. The exercise feeds a known line through the documented interface.

```cpp
#include <cassert>
#include <iostream>
#include <sstream>
#include <string>

int main()
{
    std::istringstream input{"rack A\nrack B"};
    std::string original;
    assert(std::getline(input, original));
    assert(original == "rack A");
    auto label = original;
    label += " ready";
    assert(label == "rack A ready");
    assert(original.size() == 6);
    std::cout << label << '\n';
}
```

Whole-line reading captures the embedded space and consumes the newline delimiter. Ordinary extraction into a string would instead stop at the whitespace, which would violate this fixture's label contract. The copy stored in label changes after appending, and original retains its six character elements. Test an empty line separately from an input stream that has already reached its end, because a valid blank record can exist. The size of an ordinary std::string counts its character elements. For a UTF-8 encoded byte string, that count can differ from the visible number of letters.

## Understand what copy and length describe

- **Concatenating two C-string literals with `+`**: Writing `"foo" + "bar"` fails to compile because neither operand is a `std::string`. Ensure at least one operand is a `std::string`.
- **Mixing `std::cin >> x` and `std::getline` without clearing the newline**: `>>` leaves the trailing `'\n'` in the stream, causing a subsequent `std::getline` to return an empty string unless you call `std::cin.ignore()` or use `std::ws`.
- **Using `{5, '*'}` instead of `(5, '*')`**: Braced initialization calls the `std::initializer_list<char>` constructor, creating a 2-character string instead of five asterisks.
- **Indexing an empty string with `s[0]`**: Calling `s[0]` or `s.at(0)` on an empty string is invalid (`s.at(0)` throws `std::out_of_range`). Check `!s.empty()` first.
- **Expecting `std::cin >> s` to read spaces**: `>>` stops at the first whitespace character; use `std::getline` whenever input may contain spaces.

## Trace operations on std::string for the exam

- Know that `#include <string>` is required for `std::string` and `std::getline`.
- Understand that `size()` and `length()` return the same value (the character count without any null terminator) and `empty()` returns `true` when `size() == 0`.
- Contrast `s[i]` (no bounds check) with `s.at(i)` (throws `std::out_of_range` on invalid index).
- Recognize why `std::string("a") + "b"` compiles while `"a" + "b"` does not.
- Expect questions testing the interaction between `>>` and `std::getline` when reading mixed numeric and line-based input.

## Confirm that input whitespace is handled deliberately

- `std::string` (from `<string>`) manages character storage automatically and supports constructors such as `std::string s("text")` and `std::string s(n, ch)`.
- `size()` and `length()` return the number of characters, while `empty()` checks whether the string has length `0`.
- Use `[]` for unchecked character access and `at()` when you want `std::out_of_range` protection.
- Concatenate strings with `+` (when at least one side is a `std::string`), `+=`, or `append()`.
- Use `std::cin >> s` for whitespace-delimited words and `std::getline(std::cin, s)` for full lines containing spaces.
