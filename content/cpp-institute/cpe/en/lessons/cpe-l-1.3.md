---
id: cpe-l-1.3
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-1.3]
lang: en
title: "Structure and declaration of the main() function"
summary: "Standard signatures for C++ main(), command-line arguments argc and argv, exit status codes 0, EXIT_SUCCESS, and EXIT_FAILURE, and why void main() is non-standard."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: "CPE: C++ Certified Entry-Level Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPE-20-01", "Syntax, Literals, and Operators"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/main-function-command-line-args
    title: "main function and command-line arguments (Microsoft Learn C++)"
    checked: 2026-12-23
    expect: ["main", "argc", "argv"]
  - url: https://isocpp.org/wiki/faq/newbie
    title: "Newbie Questions (Standard C++ FAQ)"
    checked: 2026-12-23
    expect: ["C++", "FAQ"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A pipeline cannot read its filename argument

A build engineer is automating a C++ command-line utility inside a CI/CD pipeline. The pipeline script launches the program with a filename argument and checks the process exit code to decide whether to continue the deployment or fail the build. In the current codebase, the author wrote `void main()` and ignored command-line arguments completely. When the team moves from an old compiler to GCC with strict standard flags, the build breaks immediately. Understanding the standard `main()` signatures, `argc`/`argv`, and exit codes resolves both the compiler error and the pipeline integration.

## Hosted entry points, argument vectors, and exit status

### The role and standard signatures of `main()`

Every hosted C++ program (an application running under an operating system) must define a global function named `main`. Execution begins at `main()`, and a program can have only one `main()` function.

The ISO C++ standard guarantees two portable signatures for `main()`:

1. **No command-line parameters**:
   ```cpp
   int main()
   ```
   (In C++, `int main(void)` is equivalent to `int main()`, though `int main()` is the idiomatic C++ style.)
2. **With command-line parameters**:
   ```cpp
   int main(int argc, char* argv[])
   ```
   An equivalent form using pointer-to-pointer syntax is `int main(int argc, char** argv)`. Both forms receive the exact same arguments from the runtime environment.

### Command-line arguments: `argc` and `argv`

When a user or script launches a program from a terminal (for example, `./report_tool sales.csv`), the operating system passes those words to `main()` through `argc` and `argv`:

- **`argc` (argument count)**: an `int` giving the number of strings passed on the command line, **including the program name itself**. Therefore, `argc` is always at least `1` in normal hosted execution.
- **`argv` (argument vector)**: an array of `char*` C-style strings (`const` data should not be assumed, though modifying `argv` strings is rarely needed).
  - `argv[0]` holds the name (or path) used to invoke the program (or an empty string if the host environment does not provide one).
  - `argv[1]` through `argv[argc-1]` hold the actual command-line arguments passed after the program name.
  - `argv[argc]` is guaranteed by the C++ standard to be a null pointer (`nullptr`).

Note that the parameter names `argc` and `argv` are strong conventions rather than keywords. You could technically name them `count` and `args`, though using `argc` and `argv` is universally expected.

### Return values, implicit `return 0`, and `<cstdlib>` constants

`main()` must have return type `int`. That integer is passed back to the operating system (or calling shell/script) as the program's **exit status**:

- `0` indicates **successful execution**.
- Any non-zero value (commonly `1`) indicates **failure or an abnormal condition**.

C++ gives `main()` a special rule that no other non-`void` function has: **if execution reaches the closing `}` of `main()` without encountering a `return` statement, the compiler behaves as if `return 0;` were executed**. Even so, writing `return 0;` explicitly is common and makes intent clear to readers.

For even greater clarity, the `<cstdlib>` header defines two standard macros for exit status:

- `EXIT_SUCCESS`: expands to `0` (or an implementation-defined success code, `0` on POSIX and Windows).
- `EXIT_FAILURE`: expands to a non-zero failure code (typically `1`).

### Why `void main()` is non-standard

Some legacy tutorials and non-standard compilers allow `void main()`, but **the ISO C++ standard explicitly requires `main()` to return `int`**. Standard-conforming compilers such as GCC and Clang reject `void main()` with a compilation error (`error: '::main' must return 'int'`). Furthermore, `main()` cannot be overloaded, cannot be declared `inline` or `static`, and cannot be called recursively by your own code in standard C++.

| Signature / Construct | Standard C++? | Meaning / Behavior |
| :--- | :--- | :--- |
| `int main()` | Yes | Entry point without command-line arguments |
| `int main(int argc, char* argv[])` | Yes | Entry point receiving argument count and argument strings |
| `int main(int argc, char** argv)` | Yes | Equivalent to `char* argv[]` |
| `void main()` | No | Non-standard; rejected by ISO C++ compilers |
| Implicit end of `main()` | Yes | Equivalent to `return 0;` (special rule for `main` only) |
| `return EXIT_SUCCESS;` | Yes (`<cstdlib>`) | Portable success exit status |
| `return EXIT_FAILURE;` | Yes (`<cstdlib>`) | Portable failure exit status |

## Pass a value and observe the program result

The following program checks whether the caller supplied an input filename on the command line and returns `EXIT_FAILURE` or `EXIT_SUCCESS` accordingly.

```cpp
#include <cstdlib>
#include <iostream>

int main(int argc, char* argv[]) {
    std::cout << "Argument count: " << argc << '\n';
    std::cout << "Program name: " << argv[0] << '\n';

    if (argc < 2) {
        std::cout << "No input file provided.\n";
        return EXIT_FAILURE;
    }

    std::cout << "Input file: " << argv[1] << '\n';
    return EXIT_SUCCESS;
}
```

Step-by-step walkthrough:

1. `#include <cstdlib>` provides `EXIT_SUCCESS` and `EXIT_FAILURE`.
2. `int main(int argc, char* argv[])` accepts the argument count and argument array from the operating system.
3. `argv[0]` is printed first. Even when no user arguments are given, `argc` is `1` and `argv[0]` holds the executable's invocation path.
4. `if (argc < 2)` checks whether at least one user argument (`argv[1]`) was provided. If not, the program prints a message and returns `EXIT_FAILURE` (`1`).
5. When a filename like `report.csv` is passed, `argc` is `2`, `argv[1]` is `"report.csv"`, and the program returns `EXIT_SUCCESS` (`0`).

When compiled with `g++ -std=c++17 -Wall -Wextra` as `/tmp/test_cpe_1_3` and run twice (first with no arguments, then with `report.csv`), the terminal output and exit codes are:

```text
Argument count: 1
Program name: /tmp/test_cpe_1_3
No input file provided.
Exit code: 1
Argument count: 2
Program name: /tmp/test_cpe_1_3
Input file: report.csv
Exit code: 0
```

## Test a report program with and without its required argument

The [Microsoft Learn main and command-line argument reference](https://learn.microsoft.com/en-us/cpp/cpp/main-function-command-line-args) shows the standard two-parameter entry point and explains its argument vector in the Microsoft environment. Use the same portable signature in a scratch hosted program. The expected count is one user-supplied argument on a normal shell invocation.

```cpp
#include <cstdlib>
#include <iostream>

int main(int argc, char* argv[])
{
    if (argc != 2) {
        std::cerr << "Provide one report label.\n";
        return EXIT_FAILURE;
    }
    std::cout << "Report " << argv[1] << '\n';
    return EXIT_SUCCESS;
}
```

Running the compiled program with `run-14` prints `Report run-14`. Running without the label writes to standard error and reports failure to its parent process. The guard checks the expected number of arguments before reading `argv[1]`. A regular shell run usually supplies a name in position zero, but portable code should check the count rather than relying on a program-name string for critical behavior. A separate shell test can supply two user arguments and verify the same failure path. Do not equate output with success: a command can display a meaningful error and still correctly return failure.

```oca-walkthrough
{
  "id": "cpe-l-1-3-flow",
  "platform": "C++ language fundamentals",
  "mode": "flow",
  "title": "Trace a command-line argument guard",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Check argument count"
    },
    {
      "id": "step1",
      "label": "Reject the wrong count"
    },
    {
      "id": "step2",
      "label": "Use the argument"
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
      "label": "Check argument count",
      "note": "The report expects the normal shell program name and one supplied label.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Reject the wrong count",
      "note": "The error path writes to standard error and returns EXIT_FAILURE before indexing the label.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Use the argument",
      "note": "With the expected count the program reads argv[1], writes the report label, and returns success.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Check the argument count before indexing

- **Writing `void main()`**: Fails compilation on standard C++ compilers because ISO C++ requires `int` as the return type of `main()`.
- **Accessing `argv[1]` without checking `argc`**: If the user runs the program with no arguments, `argc` is `1` and `argv[1]` is `nullptr`. Reading `argv[1]` without checking `if (argc >= 2)` causes undefined behavior or a crash.
- **Forgetting that `argv[0]` is the program name**: Assuming `argv[0]` is the first user argument causes an off-by-one bug. User arguments start at `argv[1]`.
- **Treating `argv[1]` as an `int`**: Command-line arguments arrive as C-style strings (`char*`), even if the user types `42`. You must convert them (for example, with `std::stoi`) before doing arithmetic.
- **Assuming implicit `return 0;` applies to all functions**: Only `main()` has an implicit `return 0;` at its closing brace. Forgetting `return` in any other non-`void` function causes undefined behavior if control reaches the end.

## Read a main signature for the exam

- Know both standard `main()` signatures (`int main()` and `int main(int argc, char* argv[])` / `char** argv`) and recognize that `void main()` is invalid in standard C++.
- Expect questions asking for the value of `argc` or `argv[0]` when a program is invoked from the command line (remember to count the program name itself).
- Remember that reaching the end of `main()` without a `return` statement implicitly returns `0`.
- Know that `EXIT_SUCCESS` and `EXIT_FAILURE` are defined in `<cstdlib>` (not `<iostream>`).

## Confirm process status separately from printed text

- `main()` is the mandatory entry point of a hosted C++ program and must have return type `int`.
- The two standard signatures are `int main()` and `int main(int argc, char* argv[])` (or `char** argv`).
- `argc` counts all command-line tokens including the program name (`argv[0]`), and `argv[argc]` is always a null pointer.
- Returning `0` or `EXIT_SUCCESS` signals success to the OS; returning a non-zero value or `EXIT_FAILURE` signals failure.
- Reaching the closing brace of `main()` without a `return` statement implicitly returns `0`, a rule unique to `main()`.
- `void main()` is non-standard and rejected by standard-conforming C++ compilers.
