---
id: cpa-l-3.1
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-3.1]
lang: en
title: "Defining, declaring and invoking functions"
summary: "A declaration introduces a function name, return type and parameter types for callers. A definition supplies the body and may appear only once in a program. A call passes arguments whose types convert to the parameter types. A prototype must be visible before a call in the same translation unit. Free functions live at namespace scope while member functions live in a class."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp
    title: "Functions (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["A function is a block of code", "parameter list"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A caller compiles but cannot link to the helper

A growing utility splits into a helper file and a main file, and the main file calls a helper before the compiler has seen any truthful statement about it. The build fails at the call site, not at the helper, which confuses the author. The repair separates declaration from definition, puts a visible prototype before the call, and keeps exactly one definition in exactly one translation unit.
## Function declarations, definitions, and calls
### Anatomy of a declaration and a definition

A function declaration consists of a return type, a function name, and a parameter list in parentheses, optionally followed by qualifiers and a semicolon. Parameter names in a declaration are optional because callers match by type and position, while the definition usually names its parameters because the body uses them. A definition adds a compound statement body after the declaration head. The declaration may appear many times across a program, provided the statements agree, while the definition must appear exactly once in the whole program under the one definition rule. A header file conventionally holds declarations for other files, and one source file holds each definition.

Callers need only the declaration to compile a call, because the linker resolves the definition at build time by matching the declared signature. That separation is why a call site error about an undeclared identifier appears in the file that lacked the prototype, even though the helper definition is perfectly valid in its own file. Restating the truthful fix: put the declaration where every caller can see it before the first call in its translation unit. Default argument values, covered in a later lesson, are written in declarations and never repeated in the definition inside the same scope.

### Invoking a function: arguments become parameters

At a call, each argument expression is evaluated and converted to the corresponding parameter type, then the callee begins with its parameters holding those converted values. too many arguments, too few arguments without defaults, and arguments with no viable conversion are compile errors at the call site. A call to a function with an empty parameter list written as `f()` passes no arguments, and a definition written with the void keyword inside the parentheses states the same empty list explicitly. The return value, when the function is not void, becomes an expression value at the call site that can be stored, printed, compared, or passed onward as an argument to another call.

Function scope facts complete the invocation picture. Parameters are local variables of the callee, created per call and destroyed at return. A function declared at namespace scope is a free function, while a function defined inside a class definition is a member function specialised in the classes block. Recursive calls obey the same invocation rules with a fresh set of parameters per call, which the recursion lesson traces. Exam items give a declaration, a definition, and several calls, then ask which calls compile and what each returns. The method is mechanical: match argument count first, then check each argument conversion to its parameter type.

### Linkage, visibility and the one definition rule

A function defined in one translation unit and declared in another is linked by name and signature across object files at build time. Giving a free function internal linkage with static at namespace scope restricts it to its translation unit, which is sometimes wanted for private helpers and sometimes a cause of duplicate definition confusion when copied into headers. Inline functions are the sanctioned way to place a definition in a header seen by many translation units. The one definition rule is the organising law: one definition per function in the program, unlimited agreeing declarations. Violating it produces linker errors about multiple definitions, while missing a visible declaration produces compiler errors at call sites. Keeping those two failure stages apart saves hours of misdirected debugging.

The practice program mirrors the two file world inside one file for readability: a prototype appears before main, the definition appears after main, and main calls the function freely because the prototype made the signature visible first. That layout is legal C++ in a single translation unit and teaches the exact visibility rule that matters when files multiply. Exam stems use the same layout trick, placing the definition below the call and relying on the prototype above it. Recognising the prototype as the licence to call is the expected skill, and recognising its absence as the compile error is the negative half of the same skill.

## Compile one interface with a separate definition

The program declares a helper before main, defines it after main, and calls it twice with different arguments so the return values prove the declaration licence and the conversion at each call.

```cpp
#include <iostream>
int scaledSum(int a, int b);
int main() {
    int first = scaledSum(3, 4);
    int second = scaledSum(10, 1);
    std::cout << first << " " << second << "\n";
    return 0;
}
int scaledSum(int a, int b) {
    return a * 10 + b;
}
```

The prototype `int scaledSum(int a, int b);` appears before main, so both calls inside main compile against a known signature with return type int and two int parameters. The definition after main supplies the single body that the linker binds to those calls. Argument count matches at every call, and each argument is already an int, so no conversion question arises in this sample beyond identity.

The first call passes 3 and 4, the body computes 3 times 10 plus 4, and first stores 34. The second call passes 10 and 1, giving 101, stored in second. The printed line is therefore 34 and 101. Deleting the prototype line would make the first call the error site in source order, even though the definition below main is unchanged, which demonstrates that visibility, not definition existence, is the licence a caller needs.

The program prints:

```text
34 101
```

### Comparison table

| Element | Appears how often | Who needs it |
| --- | --- | --- |
| Declaration (prototype) | Once per translation unit that calls | Every caller before its first call |
| Definition with body | Exactly once in the whole program | The linker and the executing call |
| Call site | Once per invocation in source text | The compiler checking arguments |
| Default argument values | In a visible declaration only | Callers that omit trailing arguments |
| Parameter names | Meaningful in the definition body | The callee implementation |

Diagnose a function failure by stage: a compiler complaint at a call usually means a missing visible declaration, while a linker complaint after compilation usually means a missing or duplicated definition.

## Use a declaration and definition in separate files

The [Microsoft Learn functions reference](https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp) distinguishes declarations from definitions and illustrates declaring an interface before calling it. Save the two blocks as the indicated files in one scratch directory.

```cpp
// report.cpp
#include <cassert>
#include <iostream>

int normalize_units(int measured);

int main()
{
    assert(normalize_units(3) == 6);
    std::cout << normalize_units(3) << '\n';
}
```

```cpp
// normalize.cpp
int normalize_units(int measured)
{
    return measured * 2;
}
```

Compile and link both with `g++ -std=c++17 report.cpp normalize.cpp -o report`. The caller can compile with the declaration alone, but linking the executable requires the matching definition from normalize.cpp. A real shared interface usually places its declaration in a header that both files include, so a change can be checked at both compile sites. The native run should print six. Testing source compilation without the link stage would miss an omitted translation unit.

## Keep signatures consistent across translation units

- Calling a function in a file that has seen no declaration of it yet.
- Defining the same free function in two translation units and meeting the linker multiple definition error.
- Repeating default argument values in the definition after writing them in the declaration.
- Writing a call with the wrong argument count and expecting a runtime failure instead of a compile error.
- Treating an empty parameter list and a void parameter list as different calls to pass one argument.
- Declaring a return type in the definition that disagrees with the prototype callers compiled against.

## Trace compile and link roles for the exam

- Name the parts of a function declaration and of a definition.
- State where a prototype must appear so a call compiles.
- Distinguish compiler call errors from linker definition errors.
- Trace argument to parameter matching at a call site.
- Recall the one definition rule for a free function.

## Verify the call through the delivered binary

- A declaration introduces a function name, return type and parameter types for callers.
- A definition supplies the body and may appear only once in a program.
- A call passes arguments whose types convert to the parameter types.
- A prototype must be visible before a call in the same translation unit.
- Free functions live at namespace scope while member functions live in a class.
