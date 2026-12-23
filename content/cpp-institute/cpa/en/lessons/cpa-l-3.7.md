---
id: cpa-l-3.7
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-3.7]
lang: en
title: "Conditional compilation with preprocessor directives"
summary: "Preprocessor directives run before compilation proper and shape the token stream. #if tests a constant expression while #ifdef tests whether a macro is defined. Skipped groups are discarded, so their contents need not compile as C++. After preprocessing, the remaining groups must still form valid declarations. Header guards use #ifndef with #define to include a header once per translation unit."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/preprocessor/preprocessor-directives
    title: "Preprocessor directives (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["Preprocessor directives", "#define"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A report build has two feature configurations

One source file must build for a bench rig with a sensor attached and for a field unit without it, selecting diagnostics only in a debug build. Commenting code in and out by hand for each target produced a matrix of stale copies. The repair moves target selection into conditional compilation groups keyed by defined macros, so one file carries both variants and the preprocessor keeps exactly the group each build needs.
## Preprocessor conditions and selected source branches
### How directives shape tokens before parsing

The preprocessor processes directives line by line before the compiler proper parses C++ grammar. Inclusion directives splice header text into the file, definition directives create macros, and conditional directives keep or discard whole groups of lines. Discarded groups are not tokenised into the program, so they may contain unfinished statements, unknown identifiers, or alternate syntax without affecting compilation. Kept groups must then parse as ordinary valid code in context. That two stage picture explains why a syntax error in a disabled branch is invisible, and why an enabled branch that leaves unbalanced braces fails even though every visible line looks plausible in isolation.

Directives begin with a hash character as the first non whitespace token on a line, and a directive ends at the end of its line unless a backslash continues it. A semicolon after a directive is not part of the directive grammar and becomes stray token text or, after a definition, part of the replacement list, which the macro lesson explores. Conditional groups nest, and nesting must balance within the translation unit. Exam items present a small file with defined and undefined macros and ask for the resulting token stream or the printed output, which is a pure exercise in keeping and discarding groups in order.

### The conditional directives

The `#if` directive keeps its group when its constant expression evaluates to a nonzero value at preprocessing time. Identifiers in the expression that are not defined macros, and not written as defined tests, evaluate to zero, which makes `#if FEATURE_X` silently false when the macro was never defined. The defined operator tests macro existence directly and forms the basis of `#ifdef name` and `#ifndef name` shorthand. The `#elif` directive chains further tests in order, `#else` provides the fallback group, and `#endif` closes the group. A single conditional group may contain at most one else branch, and elif branches after a taken branch are not evaluated for selection even though their expressions must still be preprocessable in the usual processing.

Macro definition state is the input to every test. Command line definitions from the build system, earlier `#define` directives in the file, and definitions arriving through included headers all count, in source order. An `#undef` removes a definition from that point onward. Header guards exploit the pattern: `#ifndef CONFIG_H` followed by `#define CONFIG_H` and the header body, closed by `#endif`, makes a second inclusion discard the body because the guard macro now exists. That triple is the most common conditional compilation pattern in real code bases and a guaranteed exam recognition item.

### Selection in practice

Build variants are selected by defining macros such as DEBUG, SENSOR_PRESENT, or a platform name through the build system, then writing conditional groups around the differing declarations and statements. Both variants live in one source file, and the discarded variant is invisible to the compiler proper, so the surviving code must be complete and balanced on its own. A frequent defect is declaring a variable in the kept branch of one conditional while an `#endif` boundary misplaces its use in a later group, producing errors that look unrelated to preprocessing until the group structure is drawn. Drawing the kept lines as a flat token list, exactly as the practice program traces, is the debugging method that resolves those reports.

The practice program defines one macro in the source, tests it with ifdef, tests an undefined name with ifndef, evaluates an if with a defined test in an elif chain, and keeps a discarded group containing deliberately invalid tokens that would not compile if they survived. The printed output lists only the values from kept groups. That output is the flat token stream after preprocessing, read as an ordinary program. The same reading method answers exam items that print values, ask which declaration survives, or ask whether a discarded syntax error matters.

## Compile both macro configurations independently

The program defines a feature macro, selects kept groups with ifdef, ifndef and an if with a defined test, and leaves an invalid discarded group that proves skipped text never reaches the compiler proper.

```cpp
#include <iostream>
#define FEATURE_ON 1
int main() {
#if defined(FEATURE_ON)
    int base = 10;
#else
    int base = 99;
#endif
#ifdef FEATURE_ON
    base += 1;
#endif
#ifndef FEATURE_OFF
    base += 2;
#endif
#if FEATURE_ON > 5
    base += 100;
    int broken = ;
#else
    base += 1000;
#endif
    std::cout << base << "\n";
    return 0;
}
```

The defined test for FEATURE_ON is true, so the kept group declares base as 10 and the else value 99 is discarded. The ifdef group keeps its addition, raising base to 11. FEATURE_OFF was never defined, so the ifndef group keeps its addition as well, raising base to 13. The numeric test `FEATURE_ON>5` compares 1 with 5 and is false, so the else group keeps its addition of 1000. Total base is therefore 1013, and that single value is printed.

The discarded if branch contains a declaration missing its initialiser expression, written in the sample to prove the point that discarded text must be preprocessable yet never reaches parsing. If that line were kept, the program would not compile at all. Its invisibility in the successful build is the operational definition of a skipped group. The ifndef addition also demonstrates the zero evaluation rule from the other side: an undefined name is simply absent for ifdef style tests, which is a true outcome here rather than the silent zero that a bare `#if FEATURE_OFF` would produce.

The program prints:

```text
1013
```

### Comparison table

| Directive | Keeps the group when | Classic use |
| --- | --- | --- |
| `#if expr` | Expression is nonzero, undefined names read as 0 | Version or capability arithmetic |
| `#ifdef name` | Macro name is defined | Feature presence tests |
| `#ifndef name` | Macro name is not defined | Header guards and absence tests |
| `#elif expr` | Earlier groups were skipped and expression is nonzero | Chained alternatives |
| `#else` | All earlier conditions were false | Fallback variant |
| `#endif` | Closes the innermost open group | Required terminator |

Reduce the file to its kept lines before reading any C++ meaning. Undefined names in a bare if expression count as zero, while defined and ifdef test existence itself, and that distinction decides several exam traces.

## Verify both forms of a compile-time report option

The [Microsoft Learn conditional compilation reference](https://learn.microsoft.com/en-us/cpp/preprocessor/hash-if-hash-elif-hash-else-and-hash-endif-directives-c-cpp) specifies the branches controlled by preprocessor conditions. This fixture changes only the report label at build time.

```cpp
#include <iostream>

int main()
{
#if defined(REPORT_DETAIL) && REPORT_DETAIL
    std::cout << "detail\n";
#else
    std::cout << "summary\n";
#endif
}
```

Build first with no definition and expect summary. Compile again with `g++ -std=c++17 -DREPORT_DETAIL=1 report.cpp -o report-detail` and expect detail. Checking defined and then the macro value distinguishes an absent setting or a value of zero from an enabled setting. Only the selected branch enters the corresponding compilation. A local test that compiles a single configuration cannot establish that the ignored branch would build in a supported configuration.

```oca-walkthrough
{
  "id": "cpa-l-3-7-flow",
  "platform": "C++ associate programming",
  "mode": "flow",
  "title": "Compile separate binaries for each feature setting",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Build without the definition"
    },
    {
      "id": "step1",
      "label": "Build with REPORT_DETAIL=1"
    },
    {
      "id": "step2",
      "label": "Run both binaries"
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
      "label": "Build without the definition",
      "note": "The preprocessor selects the summary branch.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Build with REPORT_DETAIL=1",
      "note": "The condition enables the alternative detail branch.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Run both binaries",
      "note": "The different expected output confirms which branch each build included.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Test for definition or value as the build policy requires

- Expecting a syntax error inside a discarded group to fail the build.
- Using a bare undefined macro name in #if and expecting a definedness test.
- Leaving a conditional group unclosed so the rest of the file is discarded or misread.
- Declaring a variable in one kept group and using it outside the surviving structure.
- Placing the guard define after the header body instead of before it in a header guard.
- Adding a semicolon after a directive and expecting terminator grammar to absorb it.

## Trace preprocessor evaluation for the exam

- Reduce a file through conditional groups to its kept token stream.
- Distinguish #if arithmetic, defined tests, and ifdef existence tests.
- State that discarded groups do not reach compilation proper.
- Recognise the header guard triple in a header file.
- Apply the undefined name as zero rule inside #if expressions.

## Check the binary built for each supported setting

- Preprocessor directives run before compilation proper and shape the token stream.
- #if tests a constant expression while #ifdef tests whether a macro is defined.
- Skipped groups are discarded, so their contents need not compile as C++.
- After preprocessing, the remaining groups must still form valid declarations.
- Header guards use #ifndef with #define to include a header once per translation unit.
