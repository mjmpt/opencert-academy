---
id: cpe-l-2.5
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-2.5]
lang: en
title: Defining, Declaring, and Invoking Functions
summary: Declare function prototypes, write definitions, invoke functions with parameter lists, and apply function overloading and default arguments in C++.
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp
    title: "Functions (C++)"
    checked: 2026-12-23
    expect: ["Functions", "return"]
  - url: https://cppinstitute.org/cpe
    title: "C++ Institute CPE-20-01 Certification"
    checked: 2026-12-23
    expect: ["CPE-20-01", "Flow Control and Functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A report calls a helper before the compiler knows it

You are organizing a sensor-calibration module. Your `main` function needs to format integer and floating-point metrics and scale raw readings using an optional multiplier. Rather than duplicating logic inside `main`, you break the tasks into named functions, place their prototypes at the top of the file (or in a header), and provide their full implementations below. To keep call sites clean, you also overload `printMetric` for different types and supply a default scaling factor.

## Function declarations, definitions, and calls

### Function declarations (prototypes) versus definitions

In C++, the compiler reads source files from top to bottom. A function must be **declared** before it is called.

* A **function declaration (prototype)** tells the compiler the function's return type, name, and parameter types, ending with a semicolon `;`. Parameter names are optional in a prototype, though including them improves readability.
* A **function definition** provides the actual body `{ ... }` containing the statements to execute.

```cpp
int add(int a, int b); // declaration (prototype)

int main() {
    int sum = add(3, 4); // invocation (call)
    return 0;
}

int add(int a, int b) {  // definition
    return a + b;
}
```

A function can be declared multiple times (as long as the signatures match), but it must have only one definition in the program (the One Definition Rule).

### Header and source file separation

In multi-file C++ projects, function declarations are placed in **header files** (`.h` or `.hpp`), while function definitions are placed in **source files** (`.cpp`). Any `.cpp` file that `#include`s the header learns the function signatures so it can call them, and the linker connects those calls to the compiled definitions.

### Parameter lists and function invocation

When you invoke (call) a function, you supply **arguments** inside parentheses matching the function's **parameters** in number, order, and compatible types. Functions with no parameters use empty parentheses `void greet();` (or `greet()` at the call site). Note that in C++, `void f()` means the function takes zero parameters.

### Function overloading basics

C++ allows multiple functions in the same scope to share the same name, provided their **parameter lists differ** in the number of parameters or the types of parameters. This is called **function overloading**.

* **Valid overloads:** `void print(int x);` and `void print(double x);` or `void print(int x, int y);`.
* **Invalid overload:** Changing **only** the return type (for example, `int compute(int x);` and `double compute(int x);`) is a compile error, because the compiler cannot tell which function to call from `compute(5);` alone.

When you call an overloaded function, the compiler performs **overload resolution** to pick the best match based on the argument types.

### Default arguments

You can assign default values to trailing parameters in a function declaration:

```cpp
int scaleReading(int raw, int factor = 2);
```

If the caller omits `factor` (`scaleReading(15)`), the compiler automatically supplies `2`. If the caller provides an argument (`scaleReading(15, 4)`), the explicit value overrides the default.

| Rule | Detail | Example |
| :--- | :--- | :--- |
| Trailing position | Default arguments must be rightmost parameters | `void f(int a, int b = 1);` (valid); `void f(int a = 1, int b);` (invalid) |
| Declared once | Specify defaults in the prototype, not repeated in the definition | Prototype: `int g(int x = 5);` / Definition: `int g(int x) { ... }` |
| Overload ambiguity | Avoid defaults that collide with another overload | `void h(int x);` + `void h(int x, int y = 0);` is ambiguous for `h(1)` |

## Compile the caller and helper as one program

The following program places prototypes for overloaded `printMetric` functions and `scaleReading` (with a default argument) above `main`, invokes them inside `main`, and defines them below `main`.

```cpp
#include <iostream>

// Function declarations (prototypes)
void printMetric(int value);
void printMetric(double value);
int scaleReading(int raw, int factor = 2);

int main() {
    printMetric(42);
    printMetric(3.14);
    std::cout << "Default factor: " << scaleReading(15) << "\n";
    std::cout << "Explicit factor: " << scaleReading(15, 4) << "\n";
    return 0;
}

// Function definitions
void printMetric(int value) {
    std::cout << "Integer metric: " << value << "\n";
}

void printMetric(double value) {
    std::cout << "Floating metric: " << value << "\n";
}

int scaleReading(int raw, int factor) {
    return raw * factor;
}
```

Compiled with `g++ -std=c++17 -Wall -Wextra`, the output is:

```text
Integer metric: 42
Floating metric: 3.14
Default factor: 30
Explicit factor: 60
```

Walk through the compilation and execution:

1. Before reading `main`, the compiler sees the three prototypes. It knows `printMetric` has two overloads (`int` and `double`) and `scaleReading` takes two `int` parameters with `factor` defaulting to `2`.
2. `printMetric(42)` has an `int` argument, so overload resolution selects `printMetric(int)`.
3. `printMetric(3.14)` has a `double` argument, so overload resolution selects `printMetric(double)`.
4. `scaleReading(15)` omits the second argument, so the compiler inserts the default `2` and returns `15 * 2` (`30`).
5. `scaleReading(15, 4)` supplies both arguments explicitly, returning `15 * 4` (`60`).
6. Notice that the definition `int scaleReading(int raw, int factor)` does **not** repeat `= 2`, because the default was already specified in the prototype.

## Use a declaration before the definition

The [Microsoft Learn functions reference](https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp) describes function declarations and definitions. The course adaptation places the declaration before the caller and the definition afterward, so the compiler can check the call without moving the helper body.

```cpp
#include <cassert>
#include <iostream>

int labels_required(int rows, int per_sheet);

int main()
{
    assert(labels_required(13, 6) == 3);
    assert(labels_required(12, 6) == 2);
    std::cout << labels_required(13, 6) << '\n';
}

int labels_required(int rows, int per_sheet)
{
    const int whole = rows / per_sheet;
    return whole + (rows % per_sheet != 0 ? 1 : 0);
}
```

The declaration tells the compiler the name, parameter types, and result type. The definition supplies the implementation. The call with 13 rows and six labels per sheet gives three sheets, because two full sheets leave a remainder of one. Exactly twelve rows give two sheets. The training fixture establishes a positive units-per-sheet contract, which a real caller that accepts user input should validate independently.

Remove the declaration in a scratch copy to test the visibility requirement. The compiler must see a usable declaration at the calling point. Removing the definition instead is a different failure under an ordinary build because a translation unit can compile with the declaration while the final program cannot link to the missing definition. A compile-only check therefore cannot prove that a new public helper is both declared and defined in the program.

## Keep declarations and definitions consistent

* **Calling a function before declaring it:** Placing `main` above a helper function without a prototype causes an "identifier not found" compile error.
* **Repeating default arguments in both prototype and definition:** Writing `= 2` in both the declaration and the definition causes a redefinition compile error.
* **Placing a default argument before a non-default parameter:** `void f(int a = 1, int b)` is illegal; all parameters to the right of a defaulted parameter must also have defaults.
* **Overloading by return type alone:** Two functions with the same name and parameter list cannot differ only in return type.
* **Ambiguous overload calls:** Combining `void log(int x)` with `void log(int x, int level = 1)` makes `log(5)` ambiguous and fails to compile.

## Recognize prototypes and return values for the exam

* Expect questions asking which overload is selected (or whether a call is ambiguous) when passing literals like `5`, `3.14`, or `'a'`. Remember that floating-point literals like `3.14` are `double`, not `float`.
* Verify default-argument rules: defaults must be trailing (rightmost), and they must not be repeated in the definition if already given in the prototype.
* Distinguish a declaration (`returnType name(params);`) from a definition (`returnType name(params) { ... }`).
* Know that changing only parameter names (`int f(int a);` vs `int f(int b);`) does not create an overload; parameter **types** or **count** must differ.

## Check both compile and link stages

* A function declaration (prototype) introduces the function's signature before use; a definition supplies its implementation body.
* Header files hold declarations while `.cpp` source files hold definitions in multi-file programs.
* Function overloading lets multiple functions share a name as long as their parameter types or parameter counts differ (never by return type alone).
* Default arguments must appear at the rightmost positions of the parameter list and are specified once in the declaration.
* Calling an overloaded function triggers overload resolution to select the best matching signature.
