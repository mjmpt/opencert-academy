---
id: cpa-l-3.8
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-3.8]
lang: en
title: "Macros: parameterised and non-parameterised expansion"
summary: "A non-parameterised macro replaces its name with a fixed token sequence. A parameterised macro substitutes argument token sequences into its body. Expansion is textual and happens before parsing and type checking. Arguments are evaluated each time the macro body mentions the parameter text. const, inline functions and templates replace macros for typed code."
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
## A macro expansion changes grouping at the call site

A legacy header defines a square macro and a maximum style macro, and a report computes a value by passing an incrementing counter to the square macro. The result is not the square of the final counter because the argument text is pasted twice and evaluated twice. A second call passes a comma inside a function argument and breaks the macro argument split. The team needs the textual expansion model stated exactly, then replaces the arithmetic macros with typed functions where evaluation discipline matters.
## Object-like and function-like macro replacement
### Object-like macros and textual replacement

A non-parameterised macro, also called an object-like macro, is created by `#define NAME replacement`. Every later occurrence of NAME as a preprocessing token is replaced by the replacement token sequence before parsing begins. The replacement may be a single literal, a type name, or a whole declaration fragment. Because replacement is textual, the macro name has no scope, no type, and no linkage in the language sense: it does not exist after preprocessing. Renaming collisions therefore happen at the token level, and a macro named like a type or a variable rewrites otherwise correct code in surprising places. `#undef NAME` removes the definition from that point onward and is the standard way to stop a macro leaking into included headers.

Function-like macro names are recognised only when immediately followed by an opening parenthesis in the invocation, with the distinction between object-like and function-like definitions resting on the absence of whitespace between the macro name and its parameter list at definition time. That whitespace rule surprises readers: a space before the opening parenthesis in a `#define` line creates an object-like macro whose replacement text starts with a parenthesis. Exam items probe that exact spacing distinction, together with the rule that a macro invocation is fully expanded token by token before the compiler proper sees it.

### Parameterised macros and argument substitution

A parameterised macro is defined as `#define NAME(param) body` and invoked as NAME(argument), where each argument is a raw token sequence captured up to the matching closing parenthesis at the same nesting level. Commas inside nested parentheses belong to the inner call and do not split macro arguments, while a top level comma always splits. Substitution pastes the argument tokens into every body position that mentions the parameter name, followed by rescanning for further macro expansion. Stringizing with hash and token pasting with double hash exist as advanced operators and sit at the edge of this objective. The crucial consequence is evaluation count: a parameter mentioned twice in the body evaluates its argument expression twice, with every side effect repeated.

Textual substitution also ignores types and precedence context. A macro body without parentheses around its parameters or around the whole replacement can regroup an invoking expression in ways the author did not intend, producing arithmetic that differs from the function call it imitates. The classic failures are a square macro applied to a sum, where multiplication binds inside the pasted operands instead of around them, and a maximum macro whose condition repeats an incrementing argument. Parenthesised bodies fix precedence but never fix double evaluation. Typed inline functions and const variables carry types, evaluate arguments once, and respect scope, which is why modern code replaces arithmetic macros with them.

### When macros remain the right tool

Macros retain legitimate jobs that functions cannot do: conditional compilation keys, include guards, token pasting for generating declarations, source location capture, and stringizing names for diagnostics. Those jobs operate on tokens and preprocessing state, exactly where textual power is the point. Arithmetic and behaviour abstraction moved to functions, templates, and const objects as the language grew those tools. Exam judgement items therefore ask which abstraction fits a stated need: a compile time constant with a type points to const, a callable computation with one evaluation points to a function, and build variant selection points to conditional directives with simple object-like macros.

The practice program expands a square macro on a plain variable, where double textual mention is harmless because the argument has no side effect, and then shows the increment trace that exposes double evaluation when the argument does have a side effect. A parenthesised body is defined for the safe precedence shape, separating the two failure modes from each other. The printed values distinguish the harmless case from the harmful case by the final counter value, which is the observable a learner can predict from expansion alone without running anything.

## Compare a grouped expansion with a typed function

The program expands an object-like macro, a parenthesised square macro on a side effect free argument, and the same macro on an incrementing argument to expose double evaluation.

```cpp
#include <iostream>
#define BASE_VALUE 40
#define SQUARE(x) ((x) * (x))
int main() {
    int base = BASE_VALUE;
    int plain = 3;
    int plainSquare = SQUARE(plain);
    int counter = 3;
    int movedSquare = SQUARE(counter++);
    std::cout << base << " " << plainSquare << " " << movedSquare << " " << counter << "\n";
    return 0;
}
```

The object-like macro BASE_VALUE expands textually to the literal 40 before parsing, so base initialises to 40 exactly as a literal written in the source would. No variable named BASE_VALUE ever exists in the compiled program. The square macro body `((x) * (x))` receives the argument token plain at both x positions, expanding to a multiplication of plain by plain with parentheses fixing the grouping, giving 9.

The counter call pastes the token sequence for the postfix increment at both x positions, so the expanded expression increments counter twice and multiplies the yielded values 3 and 4 in some order, giving 12 while counter ends at 5. A function call square(counter++) would evaluate its argument once, yield 3, and square to 9 with counter ending at 4. The printed quadruple 40, 9, 12 and 5 therefore separates textual expansion from call semantics in one line, which is the exact discrimination the exam objective tests.

The program prints:

```text
40 9 12 5
```

### Comparison table

| Feature | Macro expansion | Function call |
| --- | --- | --- |
| Argument evaluation count | Once per mention in the body | Once per call for a value parameter |
| Type checking | None, tokens are pasted | Parameters enforce declared types |
| Scope and renaming | Name must be undefined to stop leaks | Ordinary lexical scope applies |
| Precedence in caller | Body parentheses decide grouping | Call binds as one primary expression |
| Debugging view | Expanded text reaches the compiler | Function body is the authored text |
| Best modern use | Token level and build level tasks | Computation and behaviour abstraction |

Expand a macro invocation by hand into plain tokens before reading any meaning into it. Evaluation count, grouping and type errors all become visible in the expanded form, and the function call intuition can then be compared token by token.

## Test grouping around a harmless macro argument

The [Microsoft Learn define directive reference](https://learn.microsoft.com/en-us/cpp/preprocessor/hash-define-directive-c-cpp) explains how a function-like macro substitutes actual argument tokens. Use pure arithmetic arguments in this fixture and compare the result with a typed helper.

```cpp
#include <cassert>
#include <iostream>

#define REPORT_BASE 4
#define TWICE(value) (2 * (value))

constexpr int twice(int value)
{
    return 2 * value;
}

int main()
{
    const int sample = TWICE(REPORT_BASE + 1);
    assert(sample == 10);
    assert(sample == twice(REPORT_BASE + 1));
    std::cout << sample << '\n';
}
```

The inner parentheses keep the argument addition together before multiplication. The outer parentheses protect grouping when the resulting macro expression is embedded elsewhere. A typed function accepts a value as its argument and avoids text-level surprises. Before relying on an existing function-like macro, inspect how many times it expands each argument. Use a typed expression with intentional evaluation behavior if inputs can have side effects.

## Keep macros free of repeated side effects

- Spacing a function-like macro definition so it becomes an object-like definition instead.
- Mentioning a side effect argument twice in a macro body and evaluating it twice.
- Omitting parentheses in a macro body and letting caller precedence regroup the result.
- Expecting type checking or scope rules to apply to macro names after expansion.
- Letting a macro leak into headers without an undef strategy for other files.
- Splitting a macro argument at a comma that belongs to a nested function call.

## Trace macro substitution for the exam

- Expand object-like and parameterised macros into token sequences.
- Count side effect evaluations from parameter mentions in a macro body.
- Apply parentheses discipline to macro bodies and arguments.
- Distinguish the whitespace rule at a function-like definition.
- Choose const or function abstractions over arithmetic macros by evaluation need.

## Test arithmetic only after checking replacement structure

- A non-parameterised macro replaces its name with a fixed token sequence.
- A parameterised macro substitutes argument token sequences into its body.
- Expansion is textual and happens before parsing and type checking.
- Arguments are evaluated each time the macro body mentions the parameter text.
- const, inline functions and templates replace macros for typed code.
