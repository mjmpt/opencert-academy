---
id: cpa-l-1.6
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-1.6]
lang: en
title: "std::string objects, escape sequences and string operations"
summary: "std::string owns a sequence of char values and manages its storage automatically. size, length, compare, substr, insert, append and erase cover the core syllabus operations. Escape sequences let control characters and quotes appear inside string literals. Indexing with [] skips bounds checking while at throws std::out_of_range for bad indices. String comparison orders lexicographically by character codes."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/basic-concepts-cpp
    title: "Basic Concepts (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["main function and command-line arguments", "C++ type system"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A report parser takes a substring from an absent label

A log formatter builds a line from a timestamp, a level word and a message, then extracts the level word back out for a summary counter. The first version reads past the end with raw indexing and prints a stray control character that breaks the log viewer. The maintainer must use checked access, correct escapes, and the standard substring and insertion operations to make the produced line and the extracted field agree byte for byte.
## String storage, search positions, and controlled edits
### Creating strings and reading characters

A std::string object stores a sequence of char values with its own size, and it can be default initialised to empty, initialised from a literal, built from a repeated character, or copied from another string. The member functions size and length both return the character count as a size_type value. The subscript operator returns a reference to the character at an index counted from zero, and it performs no bounds checking. The member function at returns the same kind of reference but throws std::out_of_range when the index is at or beyond size, with the single exception that at(size) on a string is defined to return the null character reference in the classic interface. Checked access is the professional default for input derived data, while raw indexing is reserved for indices already proven inside the range.

Strings also expose iterators and a conversion to a null terminated character pointer through c_str and data. The storage is guaranteed null terminated since C++11, so c_str points at the first character and the character after the last element within size is null. Modifying a string while holding a borrowed pointer or iterator from it is dangerous because reallocation can invalidate the borrow. Exam items test the difference between size and capacity, the zero based index of the first character, and the exception thrown by at for an invalid index. Counting characters in a literal for size teaches the same off by one discipline as counting elements in an array.

### Escape sequences in literals

Escape sequences start with a backslash inside a literal and produce one character whose glyph may be invisible. The common escapes cover newline, tab, carriage return, backslash itself, single quote, double quote, and null. The backslash and the following character together count as one character in the stored string. The literal text tab followed by an escaped tab therefore contributes exactly one tab character to size, even though it occupies two source characters. A greedy octal or hexadecimal escape can swallow following digits, so writers separate such escapes with string concatenation when the next character is a digit. That subtlety rarely appears in exam stems beyond recognition of the basic escapes.

An unrecognised escape such as `\q` is ill formed or implementation defined territory and must not be relied on. Raw string literals prefixed with R and delimited parentheses can hold backslashes literally, which helps regular expressions and file paths, but raw strings stay outside the core of this objective except for recognition. Print statements that meant to show a backslash path must double the backslash in an ordinary literal. The stray control character in the scenario came from an intended separator written as a single backslash followed by a letter that formed an escape, and the fix is to write the intended glyphs explicitly.

### Core operations: compare, substr, insert and friends

The member function compare compares two strings lexicographically by character codes and returns a negative value when the object sorts before the argument, zero when they are equal, and a positive value when it sorts after. The relational operators on strings implement the same ordering as bool results. The member function substr(pos, len) returns a new string holding up to len characters starting at pos, stopping at the end of the object when len exceeds the remainder. The member function insert(pos, text) inserts text before the character at pos and shifts the tail right. Append adds text at the end, erase removes a range, replace substitutes a range, and find returns the index of a substring or the constant npos when absent. None of these member functions modifies the argument string passed to substr or compare.

Concatenation with the plus operator builds a new string from two operands without modifying either one. Assignment replaces the whole content. Passing a string by value copies it, while passing by const reference reads it without a copy, a distinction the functions block develops in full. For this objective the operational core is enough: know the return type of each operation, know which object is modified, and know the index arithmetic for substr and insert. The practice program extracts a field with substr after finding its start with find, inserts a marker, compares two levels, and erases a trailing separator, printing each intermediate form.

## Verify a string insertion and a missing marker

The program builds a formatted line, extracts the level by searching for the separator, inserts a marker, compares strings, and removes the separator with checked access where an index comes from input positions.

```cpp
#include <iostream>
#include <string>
int main() {
    std::string line = "10:20 INFO ready\n";
    std::string level = line.substr(6, 4);
    std::size_t split = line.find(' ');
    std::string stamp = line.substr(0, split);
    std::string built = stamp + "|";
    built.insert(built.size(), level);
    bool same = (level.compare("INFO") == 0);
    bool before = (level < "WARN");
    std::string cleaned = line;
    cleaned.erase(cleaned.size()-1);
    char first = cleaned.at(0);
    std::cout << level << " " << stamp << " " << same << " " << before << "\n";
    std::cout << built << "\n";
    std::cout << cleaned.size() << " " << first << "\n";
    return 0;
}
```

The literal line holds a timestamp, a space, the word INFO, a space, the word ready, and one newline character from the escape at the end. Its size is therefore 17 including the newline as a single character. The substr call starting at index 6 with length 4 extracts INFO, because indices 0 to 4 hold the timestamp, index 5 holds the first space, and indices 6 to 9 hold the level. The find call locates the first space at index 5, and the substr from zero with that length extracts the timestamp without the trailing space. Blind counting from one would shift every field by one position.

The built string concatenates the timestamp and a pipe, then inserts the level at the end position given by size, producing the combined stamp and level form. compare returns zero against INFO, so same prints 1. INFO sorts before WARN because I precedes W in character code order, so before prints 1. Erasing the last character removes the newline, leaving size 16, and at(0) returns the checked first character 1. Had raw indexing been used with an index derived from a possibly malformed line, an out of range read would have been undefined instead of a catchable exception.

The program prints:

```text
INFO 10:20 1 1
10:20|INFO
16 1
```

### Comparison table

| Operation | Object modified | Typical result |
| --- | --- | --- |
| `substr(pos, len)` | None, returns a new string | Up to len chars from pos |
| `insert(pos, text)` | The string itself | Text placed before pos |
| `compare(other)` | None, returns an int sign | Negative, zero or positive |
| `level < other` | None, returns bool | Lexicographic ordering test |
| `at(index)` | None, returns a reference | Checked character access |
| `operator[]` | None unless assigned through it | Unchecked character access |

For each operation name the modified object first. Half of the wrong answers in string questions come from believing that substr or compare changed the original string.

## Keep an unmodified record when adding a display prefix

The [Microsoft Learn basic_string reference](https://learn.microsoft.com/en-us/cpp/standard-library/basic-string-class#insert) describes positional insertion. Its [substr reference](https://learn.microsoft.com/en-us/cpp/standard-library/basic-string-class#substr) documents extracting part of a string from a known position. The example uses explicit copies to preserve a source row.

```cpp
#include <cassert>
#include <iostream>
#include <string>

int main()
{
    const std::string original{"state=ready"};
    std::string display = original;
    display.insert(0, "R14 ");
    const auto offset = display.find("state=");
    assert(offset == 4);
    assert(display.substr(offset + 6) == "ready");
    assert(original == "state=ready");
    assert(display.find("missing") == std::string::npos);
    std::cout << display << '\n';
}
```

The insert operates on the display copy. Searching the completed row identifies the start of the marker, and adding its length finds the state. In a function that handles unknown input, check for npos before using any offset arithmetic. A leading match at zero is valid, so a plain truth test would incorrectly reject that position. The test checks the unchanged source and the expected output independently.

## Check search results before calculating offsets

- Counting an escape sequence as two stored characters when it contributes one.
- Using [] with an input derived index and replacing a checkable error with undefined behaviour.
- Expecting substr to modify the source string instead of returning a new string.
- Calling insert with a position counted from one instead of from zero.
- Comparing strings by length when the ordering is lexicographic by character codes.
- Forgetting that a string literal gains a terminating null character beyond its visible glyphs.

## Trace std::string operations for the exam

- Compute size and extracted substrings with zero based index arithmetic.
- Select at instead of [] when an index may be out of range.
- Interpret the sign returned by compare and the bool result of string ordering.
- Predict insert, append and erase results on a short string.
- Name the character produced by common escape sequences.

## Test leading searches, absence, and unchanged inputs

- std::string owns a sequence of char values and manages its storage automatically.
- size, length, compare, substr, insert, append and erase cover the core syllabus operations.
- Escape sequences let control characters and quotes appear inside string literals.
- Indexing with [] skips bounds checking while at throws std::out_of_range for bad indices.
- String comparison orders lexicographically by character codes.
