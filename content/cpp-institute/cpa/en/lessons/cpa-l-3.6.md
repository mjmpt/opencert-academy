---
id: cpa-l-3.6
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-3.6]
lang: en
title: "Conventions for the main function"
summary: "Every executable program has exactly one main function as its entry point. The standard forms return int and take no parameters or the argc and argv pair. Reaching the closing brace of main returns zero in modern C++. main cannot be overloaded, static, inline, or called by the program. argc counts the program name plus arguments, and argv holds null terminated strings."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/main-function-command-line-args
    title: "main function and command-line arguments (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["main function", "argc"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A command-line utility must report usage before reading input

A command line tool must accept an optional mode word, print whether it received one, and report success through its exit status. A draft declares main as void, overloads a second main for the argument form, and calls main recursively to restart processing. All three choices break the entry point rules. The repair uses one standard int form with the argc and argv parameters, checks the count before indexing, and returns an explicit status value.
## Hosted main signatures, argv, and exit status
### Standard signatures of main

The main function is the program entry point in the global namespace, and an executable program must define exactly one of its standard forms. The two portable forms are `int main()` and `int main(int argc, char* argv[])`, with equivalent spellings such as `char** argv` and the parameter names left free for the programmer to choose. Variants with a third environment parameter exist as common extensions and are not portable standard forms. The return type int is part of the standard form, and declaring main as void is a non standard extension accepted by some compilers for convenience. Overloading main is forbidden outright, which is why the restart draft with two signatures cannot compile in any case.

Before main runs, static objects with dynamic initialisation are initialised in a defined order across translation units for the cases the standard covers, and main then begins execution of its body. Returning from main destroys those static objects as part of program termination. Recursion into main by an explicit call from program code is forbidden for the portable forms under the current standard rules, and taking the address of main is likewise ill formed territory for the standard signature. Exam items treat main as special in exactly these ways: one definition, int return, no overloading games, and no self calls.

### argc and argv semantics

In the two parameter form, argc holds the count of command line words including the program name at index zero, so it is at least 1 in normal invocation. The argv parameter points to an array of pointers to null terminated strings, where argv[0] is the invoked program name by convention, argv[1] is the first user argument, argv[argc-1] is the last argument, and argv[argc] is a null pointer. Indexing argv beyond argc is undefined, and testing argc before reading argv[1] is the mandatory guard pattern. The parameter names argc and argv are traditional rather than required, and renaming them does not change the meaning because the types carry the contract.

Command line words are produced by the host environment splitting rule for the platform, with quoting letting one argument contain spaces on mainstream shells and runtimes. The program receives finished strings and never re splits them. Wide character entry with wmain is a Microsoft extension for Unicode command lines and sits outside the portable syllabus core. Exam items give an invocation line, ask for argc, ask for a named argv element, and ask which access would be out of bounds. Arrival at those answers needs only the counting rule, the zero index for the program name, and the null slot at argv[argc].

### Exit status and fall through

Reaching the closing brace of main without a return statement is defined in modern C++ as returning zero, a special case granted to main alone among typed functions. An explicit `return 0;` states the same success status visibly and is the conventional spelling in course code. Returning a nonzero value from main reports failure to the calling shell or test harness by convention, which automated graders read as the pass or fail signal for a whole run. The int return type of main belongs to the host contract rather than to any in program caller, because no in program caller receives it through an ordinary call.

Program termination through return from main and through reaching its end both trigger destruction of static objects and flushing of standard streams under the runtime rules. Calling exit functions from helpers, covered in libraries beyond this syllabus core, skips local destructors in the active call chain and is therefore a sharper tool than return. For this objective the tracing skills are signature recognition, argc and argv counting for a stated invocation, and the return zero equivalence at the closing brace. The practice program prints the count and the first user argument under an explicit guard, then returns zero visibly.

## Verify launch with an argument and without one

The program uses the portable two parameter form, guards the first argument access with an argc test, prints the count and the guarded element, and returns zero explicitly.

```cpp
#include <iostream>
int main(int argc, char* argv[]) {
    int shown = -1;
    if (argc > 1) {
        shown = static_cast<int>(argv[1][0]);
    }
    std::cout << argc << " " << shown << " " << (argc >= 1) << "\n";
    return 0;
}
```

Run with no user arguments, the runtime sets argc to 1 for the program name alone, the guard `argc>1` is false, and shown keeps its initial value `-1`. The printed line is 1, then `-1`, then 1 for the test that argc is at least one. Run with one user argument whose first letter is a, the guard passes, shown receives the character code of that first letter converted from the argv string, and argc prints 2. The guard is the entire safety story: without it the no argument run would read argv[1], which is the null slot rather than a string, and dereferencing it to take element zero would be undefined.

The explicit `return 0;` at the end reports success to the shell in both runs. Deleting that line would change nothing observable in the printed output, because reaching the closing brace of main is defined as returning zero, a rule granted to main and to no other typed function. The signature in this sample is one of the two portable forms, taken with parameter names argc and argv in their traditional spelling. A second overload of main, a void return spelling as a portable claim, or a recursive call to main would each move the program outside the standard entry point conventions this objective tests.

The program prints:

```text
1 -1 1
```

### Comparison table

| Invocation | argc | argv elements of interest |
| --- | --- | --- |
| Program name only | 1 | argv[0] program name, argv[1] is null pointer |
| Program plus one word | 2 | argv[1] is the first user argument |
| Program plus two words | 3 | argv[2] is the last user argument |
| Any normal invocation | At least 1 | argv[argc] is always the null pointer |

Count words including the program name, then subtract one to get user arguments. Guard every argv index with an argc test, and treat argv[argc] as the null terminator rather than as a readable string.

## Test the argument check as a separate outcome

The [Microsoft Learn main and command-line argument reference](https://learn.microsoft.com/en-us/cpp/cpp/main-function-command-line-args) documents the standard two-argument main form and the argument vector convention. The fixture requires one user-supplied label in a normal shell invocation.

```cpp
#include <cstdlib>
#include <iostream>

int main(int argc, char* argv[])
{
    if (argc != 2) {
        std::cerr << "Provide a report label.\n";
        return EXIT_FAILURE;
    }
    std::cout << "Report " << argv[1] << '\n';
    return EXIT_SUCCESS;
}
```

Run the program with `run-14` and expect one success output line. Run it without a label and check that it sends the usage line to standard error and reports failure. The runtime exposes the count first, so the program checks it before reading position one. Checking only printed text can miss a program that prints the correct usage but exits with a success status. A shell pipeline can use that status to decide whether to continue.

## Check argument count before reading a slot

- Reading argv[1] without first testing that argc exceeds one.
- Counting user arguments as argc instead of argc minus one for the program name.
- Declaring two main overloads for the parameterless and argument forms.
- Calling main recursively as a restart mechanism instead of looping in the body.
- Expecting a void main declaration to be a portable standard form.
- Forgetting that falling off main returns zero while ordinary typed functions may not fall through.

## Recognize portable entry point forms

- Recognise the two portable main signatures and their int return.
- Compute argc and named argv elements for a stated invocation.
- Guard argv access with an argc test before indexing.
- State the return zero equivalence at the closing brace of main.
- Name the restrictions that make main unlike an ordinary function.

## Check stderr, stdout, and process status

- Every executable program has exactly one main function as its entry point.
- The standard forms return int and take no parameters or the argc and argv pair.
- Reaching the closing brace of main returns zero in modern C++.
- main cannot be overloaded, static, inline, or called by the program.
- argc counts the program name plus arguments, and argv holds null terminated strings.
