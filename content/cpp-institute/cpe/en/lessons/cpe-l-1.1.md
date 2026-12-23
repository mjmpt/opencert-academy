---
id: cpe-l-1.1
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-1.1]
lang: en
title: "Valid C++ syntax elements, keywords, and code structures"
summary: "How C++ source files are broken into tokens, structured with preprocessor directives, semicolons, braces, and namespaces, and how valid identifiers are named."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: "CPE: C++ Certified Entry-Level Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPE-20-01", "Syntax, Literals, and Operators"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/basic-concepts-cpp
    title: "Basic concepts (Microsoft Learn C++)"
    checked: 2026-12-23
    expect: ["C++", "program"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/keywords-cpp
    title: "Keywords (Microsoft Learn C++)"
    checked: 2026-12-23
    expect: ["Keywords", "identifier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A diagnostic counter breaks the build

A junior developer joins a team maintaining a C++ telemetry service. On her first morning, she tries to add a small diagnostic counter to an existing source file, and the build fails immediately with three compiler errors. One error complains about an unknown identifier `cout`, another points to a line missing a semicolon, and a third rejects a variable she named `class`. Before she can write new features or debug build failures efficiently, she needs a clear mental model of how the C++ compiler reads source text: what counts as a token, how comments and preprocessor directives behave, why braces and semicolons matter, and which names are reserved by the language.

## Token categories, declarations, and qualified names

### Tokens and whitespace

When the C++ compiler processes a source file, it breaks the text into minimal meaningful units called **tokens**. The six categories of C++ tokens are:

- **Keywords**: words with fixed language meanings, such as `int`, `return`, `if`, `while`, and `namespace`.
- **Identifiers**: programmer-defined names for variables, functions, types, and namespaces.
- **Literals**: fixed values written directly in source code, such as `42`, `'A'`, or `"OK"`.
- **Operators**: symbols that perform operations, such as `+`, `=`, `<<`, and `==`.
- **Punctuators (separators)**: structural symbols such as `;`, `{`, `}`, `(`, `)`, and `,`.
- **String or header names** in specific contexts, such as `<iostream>`.

Whitespace (spaces, tabs, and newlines) separates adjacent tokens when they would otherwise merge into one token. For example, `int count;` requires whitespace between `int` and `count`, whereas `int count=0;` needs no space around `=`. Outside of string literals and preprocessor directives, C++ is free-form: extra spaces or line breaks do not change program meaning.

### Comments and preprocessor directives

Comments document code for human readers and are stripped out before compilation proper begins. C++ supports two comment styles:

- **Single-line comments** start with `//` and continue to the end of the current line.
- **Multi-line (block) comments** start with `/*` and end with `*/`. They can span multiple lines, but they do **not** nest. Putting `/* inner */` inside an outer `/* ... */` closes the outer comment at the first `*/`, leaving the rest as invalid syntax.

Lines beginning with `#` are **preprocessor directives**, handled before the compiler parses C++ grammar. The most common directive is `#include`, which inserts the contents of a header file at that location:

- `#include <iostream>` searches standard system include directories for the standard header `iostream`.
- `#include "config.h"` searches the local directory (relative to the current file) before falling back to system directories.

Notice that `#include` is **not** a C++ statement and does **not** end with a semicolon. Placing a semicolon after `#include <iostream>` is either harmless or, with macros like `#define`, a subtle bug.

### Semicolons, braces, and code blocks

In C++, a **statement** is a complete instruction executed at runtime, and most statements must end with a semicolon (`;`). Variable declarations (`int total = 0;`), assignments (`total = 5;`), function calls, and `return 0;` all require a trailing semicolon. Omitting a semicolon typically causes the compiler to report an error on the **following** line because it tries to parse both lines as one statement.

Curly braces `{` and `}` group zero or more statements into a **compound statement** (also called a **block**). Every function body, including `main()`, is enclosed in `{ ... }`. Blocks also define **lexical scope**: a variable declared inside a pair of braces exists only from its declaration until the closing `}` of that block. Compound statements themselves do not take a semicolon after the closing `}` (unlike class or struct definitions, which do require `;` after `}`).

### Namespaces and name resolution

Large C++ programs and the C++ Standard Library define thousands of names. To prevent naming collisions, C++ groups related identifiers inside **namespaces**. Every component of the C++ Standard Library lives inside the `std` namespace.

You can access names in `std` in three ways:

1. **Qualified lookup**: write `std::cout` and `std::endl` using the scope resolution operator `::`. This is explicit and avoids collisions.
2. **Using-declaration**: write `using std::cout;` to bring a single name into the current scope.
3. **Using-directive**: write `using namespace std;` to bring all names from `std` into the current scope. While common in short textbook examples, `using namespace std;` in header files or large projects can cause unexpected name conflicts.

### Identifiers and reserved keywords

An **identifier** is a name you choose for a variable, function, parameter, or user-defined type. C++ enforces strict rules for valid identifiers:

- The first character must be an ASCII letter (`A` through `Z`, `a` through `z`) or an underscore (`_`). It **cannot** be a digit.
- Remaining characters can be letters, digits (`0` through `9`), or underscores (`_`).
- Identifiers are **case-sensitive**: `total`, `Total`, and `TOTAL` are three distinct names.
- Identifiers cannot match any C++ **reserved keyword** (such as `int`, `return`, `class`, `bool`, `namespace`, `const`, `for`, `while`, `true`, `false`).
- Names beginning with an underscore followed by an uppercase letter (like `_Count`) or containing double underscores (`__value`) are reserved for the compiler and standard library implementation, so avoid them in application code.

| Syntax Element | Purpose | Ends with `;`? | Example |
| :--- | :--- | :--- | :--- |
| Preprocessor directive | Includes headers or defines macros before compilation | No | `#include <iostream>` |
| Single-line comment | Documents code until end of line | No | `// Initialize counter` |
| Multi-line comment | Documents code across lines; cannot nest | No | `/* Compute total */` |
| Declaration statement | Introduces an identifier and optional initial value | Yes | `int activeUsers = 12;` |
| Compound statement (block) | Groups statements and defines local scope | No | `{ int x = 1; }` |
| Scope resolution | Accesses a name inside a namespace or class | Part of expression | `std::cout` |

## Read and repair the source file

Consider a small program that tracks active users against a capacity limit. Every structural rule from this lesson appears in these 15 lines.

```cpp
#include <iostream>

int main() {
    // Single-line comment: declare and initialize two counters
    int activeUsers = 12;
    int max_users = 50;

    /* Multi-line comment:
       compute remaining capacity */
    int remaining = max_users - activeUsers;

    std::cout << "Active: " << activeUsers << '\n';
    std::cout << "Remaining: " << remaining << '\n';
    return 0;
}
```

Step-by-step walkthrough:

1. `#include <iostream>` instructs the preprocessor to include the standard I/O stream declarations before compilation starts. No semicolon is used here.
2. `int main()` begins the program's entry-point function, and `{` opens the function's compound statement block.
3. The `//` comment is ignored by the compiler, even though it contains a colon and words.
4. `int activeUsers = 12;` and `int max_users = 50;` demonstrate valid identifiers (`camelCase` and `snake_case`), keyword `int`, literal integers, and terminating semicolons.
5. The `/* ... */` comment spans two lines and ends at `*/`.
6. `std::cout` uses the scope resolution operator `::` to refer to `cout` inside the `std` namespace without needing `using namespace std;`.
7. `return 0;` ends the `main()` function and returns status `0` to the operating system. The closing `}` ends the function block.

When compiled with `g++ -std=c++17 -Wall -Wextra` and executed, the program prints:

```text
Active: 12
Remaining: 38
```

## Build a complete counter program from valid tokens

The [Microsoft Learn basic concepts example](https://learn.microsoft.com/en-us/cpp/cpp/basic-concepts-cpp) uses a small program with a standard library header and a qualified stream name. Its [keyword reference](https://learn.microsoft.com/en-us/cpp/cpp/keywords-cpp) distinguishes reserved words from usable identifiers. The diagnostics count and output text are course data. Save the program in a scratch source file and compile with a standard C++ toolchain.

```cpp
#include <iostream>

int main()
{
    const int diagnostics{3};
    std::cout << diagnostics << '\n';
}
```

The header supplies the declaration of the standard output stream. The token sequence `std::cout` names it in namespace std. The declaration uses the type keyword `int` and the identifier `diagnostics`. The braces in its initializer provide the initial value and the final semicolon completes the declaration. Different braces surround the body of main. The program writes 3. Compile a separate scratch version missing the semicolon and inspect where the compiler first reports the problem. A diagnostic may point at the following statement when that is where the token sequence can no longer be parsed. The browser exercise checks selected source patterns in the editor. Verify actual compilation with the native compiler.

```oca-lab
{
  "id": "cpe-l-1-1-counter-code",
  "type": "code",
  "lang": "cpp",
  "file": "diagnostics.cpp",
  "title": "Repair the diagnostic counter",
  "prompt": "Add the semicolon after the diagnostics declaration and qualify cout with std::. This exercise checks the source text; a native C++ compiler verifies the full program.",
  "trademark": "Source validation exercise. Microsoft is a registered trademark of Microsoft Corporation.",
  "starter": "#include <iostream>\n\nint main()\n{\n    const int diagnostics{3}\n    cout << diagnostics;\n}",
  "hint": "Use const int diagnostics{3}; and std::cout << diagnostics;",
  "tests": [
    {
      "name": "Completes the declaration",
      "mustMatch": "^\\s*const\\s+int\\s+diagnostics\\s*\\{\\s*3\\s*\\}\\s*;"
    },
    {
      "name": "Qualifies the standard output stream",
      "mustMatch": "^\\s*std\\s*::\\s*cout\\s*<<\\s*diagnostics\\s*;"
    }
  ]
}
```

## Recognize syntax errors and reserved spellings

- **Forgetting `std::` when `using namespace std;` is omitted**: Writing `cout << 5;` without `using namespace std;` or `using std::cout;` fails to compile with an undeclared identifier error.
- **Nesting block comments**: Writing `/* outer /* inner */ still inside */` fails because the first `*/` closes the entire comment, leaving `still inside */` as a syntax error.
- **Starting identifiers with a digit or using hyphens**: Names like `2ndValue` or `max-users` are illegal in C++; `max-users` is parsed as `max` minus `users`.
- **Putting a semicolon after `#include` or `if (...)`**: Adding `;` after `#include <iostream>;` or accidentally writing `if (x > 0); { ... }` changes program structure or breaks compilation.
- **Using reserved keywords as variable names**: Naming a variable `class`, `new`, `delete`, `switch`, or `return` causes immediate syntax errors because keywords have fixed roles.

## Trace source structure for the exam

- Expect questions that ask you to spot which identifier in a list of four is valid or invalid (watch for leading digits, hyphens, spaces, and C++ keywords).
- Be ready to identify why a short snippet fails to compile when a semicolon is missing, braces are unbalanced, or `std::` is omitted.
- Know the difference between `#include <header>` (system headers) and `#include "header"` (local headers), and remember that preprocessor directives do not use semicolons.
- Remember that C++ is case-sensitive: `Return` is a legal (though confusing) identifier, whereas `return` is a reserved keyword.

## Check what the compiler can identify

- C++ source code is tokenized into keywords, identifiers, literals, operators, and punctuators; whitespace separates adjacent tokens.
- Comments (`//` and `/* ... */`) are removed before compilation, and block comments cannot be nested.
- Preprocessor directives such as `#include <iostream>` begin with `#` and do not end with semicolons.
- Statements end with `;`, while `{ ... }` groups statements into blocks that define local scope.
- Standard library names live in namespace `std` and are accessed via `std::name`, `using std::name;`, or `using namespace std;`.
- Valid identifiers start with a letter or underscore, contain only letters, digits, or underscores, are case-sensitive, and cannot be C++ keywords.
