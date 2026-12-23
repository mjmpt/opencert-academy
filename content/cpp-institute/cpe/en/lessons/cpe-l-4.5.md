---
id: cpe-l-4.5
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids:
  - cpe-4.5
lang: en
title: Perform basic string operations and comparisons
summary: Learn how to compare std::string values, search with find and std::string::npos, extract substrings with substr, edit text with replace and erase, and convert between strings and numbers.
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

## A parser confuses a leading match with an absent label

Suppose your log-processing service receives status lines formatted like `"ERR-404:Resource_Not_Found"`. Your program must check whether a line starts with `"ERR"`, locate the colon `:` separator, extract the numeric status code (`404`) as an `int` for metrics, isolate the detail message, and normalize or redact sensitive substrings before archiving.

With C-style strings, comparing, searching, slicing, and parsing numbers requires error-prone pointer arithmetic. `std::string` provides clean member functions (`compare`, `find`, `substr`, `replace`, `erase`) along with relational operators and conversion helpers (`std::to_string`, `std::stoi`) that make text processing concise and safe.

## String search, slicing, and comparison results

### Comparing strings: relational operators and `compare()`

Unlike C-style `char*` pointers (where `a == b` compares memory addresses rather than characters), `std::string` overloads `==`, `!=`, `<`, `<=`, `>`, and `>=` to compare string contents lexicographically (character by character using ASCII/character codes):

```cpp
std::string a = "alpha";
std::string b = "beta";
bool same = (a == "alpha"); // true
bool less = (a < b);        // true ('a' < 'b')
```

Remember that comparisons are case-sensitive: `'A'` (ASCII 65) is less than `'a'` (ASCII 97), so `"Zoo" < "apple"` evaluates to `true`.

`std::string` also provides the `.compare()` member function, which returns an `int`:
- `0` if the two strings are equal.
- A negative value (`< 0`) if the calling string is lexicographically less than the argument.
- A positive value (`> 0`) if the calling string is lexicographically greater than the argument.

While `==` and `<` are clearer for whole-string comparisons, `compare()` is handy when you want a three-way result in a single call or when comparing a substring (`s.compare(pos, len, other)`).

### Searching with `find()` and checking `std::string::npos`

The `.find()` member function searches a `std::string` from left to right for a character or substring and returns the zero-based index (`std::size_t`) of the first match:

```cpp
std::string record = "ERR-404:Resource_Not_Found";
std::size_t colonPos = record.find(':'); // returns 7
```

You can also pass an optional starting index as the second argument: `record.find('-', 4)` starts searching at index `4`.

If the target character or substring is not found, `find()` returns the special constant `std::string::npos` (the largest possible value of `std::size_t`). Always compare the return value against `std::string::npos` before using it as an index:

```cpp
if (colonPos != std::string::npos) {
    // safe to use colonPos
}
```

Never store the result of `find()` in a signed `int` and check `< 0` unless you understand the risk: on 64-bit systems `std::string::npos` is an unsigned 64-bit value (`size_t(-1)`), and mixing signed and unsigned types triggers compiler warnings and subtle bugs. Always use `std::size_t` (or `auto`) and check `!= std::string::npos`.

### Extracting substrings with `substr()`

The `.substr(pos, count)` member function creates and returns a new `std::string` containing up to `count` characters starting at index `pos`:

```cpp
std::string code = record.substr(0, 7);       // "ERR-404"
std::string detail = record.substr(8);        // "Resource_Not_Found"
```

Notice two crucial details about `substr`:
1. The second argument is a **character count** (length), not an ending index. `record.substr(0, 7)` takes `7` characters starting at index `0` (indices `0` through `6`).
2. If you omit the second argument (or pass `std::string::npos`), `substr(pos)` extracts everything from `pos` to the end of the string.

If `pos > s.size()`, `substr` throws `std::out_of_range`. If `pos == s.size()`, `substr` returns an empty string `""`.

### Modifying strings: `replace()` and `erase()`

Both `replace()` and `erase()` modify the string in place (unlike `substr()`, which returns a new string):

| Operation | Signature | Behavior |
| --- | --- | --- |
| `substr` | `s.substr(pos, count)` | Returns a new `std::string`; does not modify `s` |
| `replace` | `s.replace(pos, count, newStr)` | Replaces `count` characters starting at `pos` with `newStr` |
| `erase` | `s.erase(pos, count)` | Removes `count` characters starting at `pos` |

For example:

```cpp
std::string text = "C++14 is old";
text.replace(3, 2, "17"); // "C++17 is old" (replaces 2 chars at index 3 with "17")
text.erase(5, 7);         // "C++17" (erases 7 chars starting at index 5)
```

Notice that `replace` does not require `newStr` to have the same length as `count`; the string grows or shrinks automatically. Calling `text.erase(pos)` with one argument removes everything from `pos` to the end of the string, and `text.clear()` (or `text.erase()`) empties the string completely.

### Converting between strings and numbers: `std::to_string` and `std::stoi`

The `<string>` header also provides free functions for converting between numeric types and `std::string`:

- `std::to_string(value)` converts an `int`, `long`, `double`, or similar numeric value into its `std::string` representation (`std::to_string(200)` returns `"200"`).
- `std::stoi(str)` parses a `std::string` as a base-10 `int` (`std::stoi("404")` returns `404`). Related functions include `std::stol` (`long`), `std::stod` (`double`), and `std::stof` (`float`).

If `std::stoi` receives a string that cannot be parsed as an integer (such as `"abc"`), it throws `std::invalid_argument`. If the parsed number exceeds the range of `int`, it throws `std::out_of_range`.

## Read a match position and extract the suffix

Let us trace a complete program that parses `"ERR-404:Resource_Not_Found"`, extracts the numeric code with `find()`, `substr()`, and `std::stoi()`, formats a status line with `std::to_string()`, compares strings with `<` and `compare()`, and edits a string with `replace()` and `erase()`.

1. Include `<iostream>` and `<string>`.
2. Extract `"ERR-404"` using `record.substr(0, 7)` and locate `':'` using `record.find(':')`.
3. Verify `colonPos != std::string::npos` before slicing `detail` with `record.substr(colonPos + 1)` and parsing `404` with `std::stoi(code.substr(dashPos + 1))`.
4. Build `"Status: 200"` using `std::to_string(200)`.
5. Compare `"alpha"` and `"beta"` using both `<` and `.compare()`.
6. Mutate `"C++14 is old"` into `"C++17"` using `.replace(3, 2, "17")` and `.erase(5, 7)`.

```cpp
#include <iostream>
#include <string>

int main() {
    std::string record = "ERR-404:Resource_Not_Found";
    std::string code = record.substr(0, 7);
    std::size_t colonPos = record.find(':');

    if (colonPos != std::string::npos) {
        std::string detail = record.substr(colonPos + 1);
        std::size_t dashPos = code.find('-');
        int numericCode = std::stoi(code.substr(dashPos + 1));
        std::cout << "Code: " << code << " (int=" << numericCode << ")\n";
        std::cout << "Detail: " << detail << "\n";
    }

    std::string status = "Status: " + std::to_string(200);
    std::cout << status << "\n";

    std::string a = "alpha";
    std::string b = "beta";
    std::cout << "a < b: " << std::boolalpha << (a < b) << "\n";
    std::cout << "compare: " << a.compare(b) << "\n";

    std::string text = "C++14 is old";
    text.replace(3, 2, "17");
    text.erase(5, 7);
    std::cout << "Edited: '" << text << "'\n";
    return 0;
}
```

Compiling with `g++ -std=c++17 -Wall -Wextra` and running produces:

```text
Code: ERR-404 (int=404)
Detail: Resource_Not_Found
Status: 200
a < b: true
compare: -1
Edited: 'C++17'
```

Notice that `a.compare(b)` returns `-1` (a negative integer) because `"alpha"` comes before `"beta"` lexicographically, and `text` is modified in place by `replace` and `erase`.

## Check the sentinel before extracting a status

The [Microsoft Learn basic_string find reference](https://learn.microsoft.com/en-us/cpp/standard-library/basic-string-class#find) describes a match position and npos on failure. The [substr reference](https://learn.microsoft.com/en-us/cpp/standard-library/basic-string-class#substr) documents extracting from a valid position. The example uses these interfaces for three training report rows.

```cpp
#include <cassert>
#include <iostream>
#include <string>

std::string status(const std::string& line)
{
    const std::string marker{"state="};
    const auto offset = line.find(marker);
    if (offset == std::string::npos) {
        return "missing";
    }
    return line.substr(offset + marker.size());
}

int main()
{
    assert(status("state=ready") == "ready");
    assert(status("row7 state=hold") == "hold");
    assert(status("row7") == "missing");
    std::cout << status("state=ready") << '\n';
}
```

The leading match returns zero, which is an ordinary valid index. The internal match starts later and the absent case returns the string type's sentinel. Comparing the position to npos protects the calculation that adds the marker width. A simple truth test would mistake zero for false even though the search succeeded. If the marker exists and no text follows it, substr returns an empty result from the end position. Decide independently whether this empty status is allowed. The fixture demonstrates absence separately so a reviewer can test both conditions when describing the report format.

```oca-walkthrough
{
  "id": "cpe-l-4-5-flow",
  "platform": "C++ structures and strings",
  "mode": "flow",
  "title": "Handle the string search sentinel before slicing",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Match the leading marker"
    },
    {
      "id": "step1",
      "label": "Match an internal marker"
    },
    {
      "id": "step2",
      "label": "Reject the missing marker"
    }
  ],
  "edges": [
    {
      "from": "step0",
      "to": "step1",
      "label": "next"
    },
    {
      "from": "step1",
      "to": "step2",
      "label": "next"
    }
  ],
  "steps": [
    {
      "label": "Match the leading marker",
      "note": "A match at position zero is valid, so the suffix begins after the marker.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Match an internal marker",
      "note": "A positive match position still uses the marker width to find the suffix.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Reject the missing marker",
      "note": "npos indicates absence and produces missing without calling substr.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Guard npos before using an offset

- **Treating the second argument of `substr` as an end index**: `s.substr(2, 5)` extracts `5` characters starting at index `2`, not characters from index `2` to index `5`.
- **Using `find()` without checking `std::string::npos`**: Passing `std::string::npos` directly into `s.substr(pos + 1)` or `s[pos]` causes wrap-around or `std::out_of_range` exceptions. Always check `pos != std::string::npos`.
- **Treating `compare()` return value as a boolean**: `a.compare(b)` returns `0` when the strings are equal (which is falsy in `if (a.compare(b))`!). Write `if (a.compare(b) == 0)` or simply `if (a == b)`.
- **Assuming `substr()` modifies the original string**: `s.substr(...)` returns a new string and leaves `s` untouched, whereas `s.replace(...)` and `s.erase(...)` modify `s` in place.
- **Calling `std::stoi` on non-numeric text without error handling**: Passing `"ERR"` to `std::stoi` throws `std::invalid_argument` and terminates the program if uncaught.

## Predict string search and comparing text for the exam

- Know that `std::string` relational operators (`==`, `<`, `>`) compare lexicographically and are case-sensitive (`'Z' < 'a'`).
- Remember that `compare()` returns `0` for equal strings, `< 0` if the left string is smaller, and `> 0` if the left string is larger.
- Understand `find()` returning `std::string::npos` when no match is found, and `substr(pos, len)` taking a starting position and a character count.
- Distinguish in-place mutators (`replace`, `erase`) from non-mutating `substr`.
- Know `std::to_string` (number to `std::string`) and `std::stoi` (`std::string` to `int`).

## Check leading, internal, and absent matches

- `std::string` supports `==`, `!=`, `<`, `>`, and `.compare()` for case-sensitive lexicographical comparisons.
- `.find()` returns the index of the first match or `std::string::npos` if not found; always check `!= std::string::npos`.
- `.substr(pos, count)` returns a new substring of up to `count` characters starting at `pos`.
- `.replace(pos, count, str)` and `.erase(pos, count)` modify the string in place.
- `std::to_string` converts numbers to `std::string`, and `std::stoi` parses a `std::string` into an `int`.
