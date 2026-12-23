---
id: cpe-l-1.7
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-1.7]
lang: en
title: "Basic input/output streams and stream manipulators"
summary: "Using std::cin, std::cout, and std::cerr with extraction and insertion operators, plus formatting output with std::endl, std::setw, std::left, std::right, std::fixed, and std::setprecision."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: "CPE: C++ Certified Entry-Level Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPE-20-01", "Syntax, Literals, and Operators"]
  - url: https://learn.microsoft.com/en-us/cpp/standard-library/iostream
    title: "iostream (Microsoft Learn C++)"
    checked: 2026-12-23
    expect: ["cout", "cin", "cerr"]
  - url: https://learn.microsoft.com/en-us/cpp/standard-library/iomanip
    title: "iomanip (Microsoft Learn C++)"
    checked: 2026-12-23
    expect: ["setw"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A report row prints without its expected alignment

An inventory CLI tool prints a summary table of item names, quantities, and unit prices, while reporting invalid inputs to an error log. Without formatting, columns drift out of alignment and prices like `50.00` print as `50`. By using `<iostream>` streams (`std::cout`, `std::cin`, `std::cerr`) together with `<iomanip>` manipulators (`std::setw`, `std::left`, `std::right`, `std::fixed`, `std::setprecision`), the developer produces clean, aligned reports and separates normal output from error diagnostics.

## Input extraction, stream state, and width manipulators

### Standard I/O streams in `<iostream>`

Including `<iostream>` provides the core standard stream objects in namespace `std`:

- **`std::cout` (standard output)**: buffered output stream for normal program results, used with the **insertion operator `<<`**. Multiple values can be chained: `std::cout << "Qty: " << qty << '\n';`.
- **`std::cin` (standard input)**: buffered input stream for reading from the keyboard or redirected input, used with the **extraction operator `>>`**. By default, `>>` skips leading whitespace (spaces, tabs, newlines) and stops at the next whitespace character. You can chain extractions: `std::cin >> width >> height;`.
- **`std::cerr` (standard error)**: unbuffered output stream for error messages and diagnostics, also used with `<<`. Because `std::cerr` writes to standard error rather than standard output, error messages remain visible on the terminal even if `stdout` is redirected to a file, and appear immediately without waiting for buffer flushing.

### `std::endl` vs. `'\n'`

- **`std::endl`** inserts a newline character **and flushes** the output buffer. Flushing forces buffered text to appear immediately, which is helpful for prompts or debugging, but repeated flushing inside tight loops can slow down I/O.
- **`'\n'`** (or `"\n"`) inserts a newline character **without** forcing an immediate flush, making it faster for general output.

### Stream manipulators in `<iomanip>`

Stream manipulators adjust how data is formatted. Parameterized manipulators like `std::setw` and `std::setprecision` require `#include <iomanip>`, while `std::left`, `std::right`, `std::fixed`, and `std::endl` are available through `<iostream>` (or `<iomanip>`).

- **`std::setw(n)`**: sets the **minimum field width** to `n` characters for the **next** output item only. Unlike other manipulators, `setw` is **non-sticky** (it resets after printing one value). If the value is wider than `n`, C++ prints the entire value without truncating it.
- **`std::left` and `std::right`**: control alignment within the `setw` field (padding with spaces by default). `std::right` is the default for numbers; `std::left` aligns text to the left edge. Both are **sticky** (they remain active until changed).
- **`std::fixed`**: forces floating-point numbers to print in fixed-point decimal notation (such as `50.00`) instead of switching to scientific notation (`5e+01`). It is **sticky**.
- **`std::setprecision(p)`**: sets the number of digits printed. Without `std::fixed`, `p` is the total number of significant digits. **With `std::fixed`**, `p` is the exact number of digits after the decimal point (for example, `std::fixed << std::setprecision(2)` prints `50.00`). `std::setprecision` is **sticky**.

| Stream / Manipulator | Header | Sticky? | Purpose |
| :--- | :--- | :--- | :--- |
| `std::cout` | `<iostream>` | N/A | Buffered standard output stream (`<<`) |
| `std::cin` | `<iostream>` | N/A | Standard input stream (`>>`), skips leading whitespace |
| `std::cerr` | `<iostream>` | N/A | Unbuffered standard error stream (`<<`) |
| `std::endl` | `<iostream>` | No | Inserts newline and flushes output buffer |
| `std::setw(n)` | `<iomanip>` | **No** (next item only) | Sets minimum field width to `n` characters |
| `std::left` / `std::right` | `<iostream>` | Yes | Aligns output left or right inside `setw` width |
| `std::fixed` | `<iostream>` | Yes | Uses fixed-point decimal notation for floats |
| `std::setprecision(p)` | `<iomanip>` | Yes | Sets significant digits, or decimal places with `fixed` |

## Compare a checked input and a formatted output

The program below formats a two-line inventory table with aligned columns and two decimal places, and includes a `std::cerr` check for invalid quantities.

```cpp
#include <iomanip>
#include <iostream>

int main() {
    int units = 4;
    double unitPrice = 12.5;
    double subtotal = units * unitPrice;

    std::cout << std::left << std::setw(12) << "Item"
              << std::right << std::setw(8) << "Qty"
              << std::setw(12) << "Total" << '\n';

    std::cout << std::fixed << std::setprecision(2);
    std::cout << std::left << std::setw(12) << "Sensor"
              << std::right << std::setw(8) << units
              << std::setw(12) << subtotal << '\n';

    if (units <= 0) {
        std::cerr << "Error: quantity must be positive." << std::endl;
    }
    return 0;
}
```

Step-by-step walkthrough:

1. `#include <iomanip>` provides `std::setw` and `std::setprecision`; `#include <iostream>` provides `std::cout`, `std::cerr`, `std::left`, `std::right`, `std::fixed`, and `std::endl`.
2. In the header row, `std::left` aligns `"Item"` to the left of a 12-character field (`setw(12)`). Then `std::right` switches to right alignment for `"Qty"` (width 8) and `"Total"` (width 12). Notice `setw` must be repeated before each field because it is not sticky.
3. `std::fixed << std::setprecision(2)` configures all subsequent floating-point outputs to display exactly two digits after the decimal point.
4. `"Sensor"` prints left-aligned in 12 characters, `4` prints right-aligned in 8 characters, and `50.00` prints right-aligned in 12 characters.
5. If `units <= 0` were true, `std::cerr` would report the error to standard error and flush with `std::endl`.

Compiled with `g++ -std=c++17 -Wall -Wextra` and executed, the output is:

```text
Item             Qty       Total
Sensor             4       50.00
```

## Verify a formatted row without requiring keyboard input

The [Microsoft Learn iostream reference](https://learn.microsoft.com/en-us/cpp/standard-library/iostream) identifies the standard streams. The [iomanip function reference](https://learn.microsoft.com/en-us/cpp/standard-library/iomanip-functions) documents the width manipulator. The adapted fixture uses memory-backed streams to make its input and output reproducible.

```cpp
#include <cassert>
#include <iomanip>
#include <iostream>
#include <sstream>

int main()
{
    std::istringstream input{"type 7"};
    std::string label;
    int count{};
    assert(input >> label >> count);
    std::ostringstream report;
    report << std::left << std::setw(6) << label
           << std::right << std::setw(3) << count;
    assert(report.str() == "type    7");
    std::cout << report.str() << '\n';
}
```

Token extraction reads the label and the integer. The output supplies a width before each field. With label type, the left field pads by two spaces. The width-three integer field adds another two spaces before seven. Those separate width operations make the exact line useful as a regression check. The width does not cut down a wider label, so add a test with a long label when downstream software needs fixed columns. Similarly, a test with a nonnumeric count should check the failed extraction path rather than allowing a default-initialized variable to appear as a normal result.

## Keep stream state and field width separate

- **Assuming `std::setw(n)` applies to multiple outputs**: `std::cout << std::setw(6) << a << b;` applies width `6` **only** to `a`, leaving `b` with width `0` (no padding). Always place `std::setw` before each value you want padded.
- **Forgetting `#include <iomanip>`**: Using `std::setw` or `std::setprecision` with only `<iostream>` fails to compile.
- **Reversing `<<` and `>>` arrows**: `std::cout` uses `<<` (data flows out into the stream), while `std::cin` uses `>>` (data flows from the stream into a variable).
- **Expecting `std::cin >> str` to read a full line with spaces**: `std::cin >> str` stops at the first space or newline. Use `std::getline(std::cin, str)` when you need spaces inside input text.
- **Thinking `std::setw(4)` truncates a 6-digit number**: `std::setw` sets a **minimum** width; longer values are printed in full rather than cut off.

## Trace extraction and formatting for the exam

- Know the exact difference between `std::cout` (standard output), `std::cin` (standard input), and `std::cerr` (unbuffered standard error).
- Expect questions testing that `std::setw` is **not sticky** (applies only to the next output item) and **never truncates** values wider than the specified width.
- Remember that `std::fixed << std::setprecision(2)` prints two digits **after** the decimal point, whereas `std::setprecision(2)` alone prints two **total** significant digits.
- Know that `std::endl` outputs a newline **and** flushes the stream buffer.

## Validate input shape and rendered columns

- `<iostream>` provides `std::cout` (`<<`), `std::cin` (`>>`), and unbuffered `std::cerr` (`<<`).
- `std::endl` inserts a newline and flushes the stream; `'\n'` inserts a newline without flushing.
- `<iomanip>` provides `std::setw(n)` and `std::setprecision(p)`.
- `std::setw(n)` applies only to the next output item and sets a minimum width without truncating longer values.
- `std::left`, `std::right`, `std::fixed`, and `std::setprecision(p)` are sticky manipulators that remain in effect until changed.
