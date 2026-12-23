---
id: cpa-l-3.3
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-3.3]
lang: en
title: "Function overloading and default parameter values"
summary: "Overloaded functions share a name and differ by parameter type list. Overload resolution uses argument count and conversions, never the return type alone. Default arguments fill omitted trailing parameters at the call site. Defaults are written once in a visible declaration and never repeated in the definition. Ambiguous calls with no best match are compile errors."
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
## A default argument makes a call ambiguous

A formatting helper must accept either an int count or a string label, and a second helper must work with one argument normally and two arguments when a width is supplied. A first attempt overloads by return type only and writes defaults in both declaration and definition, producing ambiguity and redefinition errors. The repair overloads by parameter types, places defaults on trailing parameters in the declaration, and keeps every call resolvable to exactly one best candidate.
## Overload sets and default argument visibility
### Overloading by parameter list

Functions may share one name when their parameter type lists differ, forming an overload set. A call selects one candidate by matching argument count after defaults are considered, then ranking implicit conversion sequences for each argument from exact match through promotion to standard conversion. The best candidate must be better than every rival for the chosen argument list, otherwise the call is ambiguous and ill formed. Return type never participates in overload resolution for ordinary functions, so two functions that differ only in return type cannot coexist. cv qualifiers on member functions and a few other details refine the rules in the classes block, but the associate level core is parameter lists plus conversion ranking.

Exact matches beat promotions, promotions beat conversions, and a call with an int argument prefers an int overload over a long overload over a double overload in the usual ranking. Ellipsis parameters and initializer list parameters sit at the edges of the ranking and rarely decide syllabus items beyond recognition. Overload sets are the mechanism behind sized formatting, typed parsing, and container operations throughout the standard library. Exam items present three candidates and one call, then ask which candidate runs. The method is to eliminate candidates by argument count first, then rank the conversions of the survivors argument by argument.

### Default arguments for trailing parameters

A default argument supplies a value for a parameter when the caller omits it, and defaults may only fill trailing parameters from the first default onward. Writing `void show(int value, int width = 8)` lets callers write show(3) or show(3, 4), while show() still fails because the first parameter has no default. Defaults are written in a declaration visible to the caller, because the call site needs them to complete the argument list. Repeating a default in the definition in the same scope is a redefinition error, and defaults differing across translation units for one function are a hazard kept in headers by convention. A parameter with a default may still be passed explicitly, overriding the stored default for that call.

Default expressions are evaluated at each call that omits the argument, in the caller context, not once at declaration time in the classic model. That evaluation timing matters when a default calls a function or reads a variable, although textbook examples use literals. A function whose parameters all carry defaults can be called with zero arguments, which often makes it double as a default constructor for classes in later lessons. Exam items count how many arguments a call must supply minimum, which calls are legal with defaults, and which defaults may appear in the definition. The trailing rule plus the single declaration rule answer most of those items.

### Ambiguity and resolution failures

Ambiguity arises when two candidates are each better in different arguments, or equally good by conversion ranking. The call `pick(1, 2.0)` against candidates taking (int, int) and (double, double) is ambiguous because each candidate wins one argument and loses the other. No runtime tie break exists; the compiler rejects the call and the programmer must cast one argument or rename a function. A missing candidate for an argument count is a simpler failure with the same compile error outcome at the call site. Overload design therefore keeps conversion neighbourhoods apart, typically by naming operations distinctly when argument types can cross convert freely.

The practice program overloads a label helper on int and string parameters, then adds a width parameter with a default in the declaration only. Calls select the int overload, the string overload, the two argument form, and the one argument form using the default as intended. The definition after the calls repeats no default. Tracing those four calls exercises candidate elimination by count, exact match selection on the first argument type, and default completion on the omitted trailing argument, which together cover the responsive syllabus surface for this objective.

## Trace call selection through different argument lists

The program declares an overloaded label helper and a width helper with one trailing default, then calls every candidate once so each selection rule appears in the output.

```cpp
#include <iostream>
#include <string>
std::string label(int value) {
    return "int";
}
std::string label(const std::string& text) {
    return "text";
}
std::string show(int value, int width = 8) {
    return std::to_string(value) + ":" + std::to_string(width);
}
int main() {
    std::string a = label(5);
    std::string b = label(std::string("x"));
    std::string c = show(3);
    std::string d = show(3, 4);
    std::cout << a << " " << b << " " << c << " " << d << "\n";
    return 0;
}
```

The call label(5) matches the int parameter exactly, while the string overload would need a user defined conversion from int to string that does not exist in this form, so the int candidate is selected and returns the word int. The call with a string argument constructed explicitly matches the const string reference overload exactly and returns text. Each call is resolved by parameter type at compile time, before any execution, and the strings prove which body ran.

The show helper carries its default in its only declaration, which is also its definition in this single file sample. The call show(3) supplies one argument, the default 8 completes width, and the result is 3:8. The call show(3, 4) supplies both arguments and overrides the default locally, giving 3:4. The printed line joins the four results with single spaces as int, text, 3:8 and 3:4. In a multi file program the default would sit in the header declaration and the definition in a source file would repeat none of it.

The program prints:

```text
int text 3:8 3:4
```

### Comparison table

| Call feature | Rule | Failure when broken |
| --- | --- | --- |
| Same name, different parameters | Forms one overload set | Return type alone cannot overload |
| Best candidate selection | Exact match beats promotion beats conversion | No best candidate means ambiguous call |
| Default argument position | Trailing parameters only | A default before a required parameter is ill formed |
| Default argument location | One visible declaration | Repeating it in the definition is an error |
| Omitted argument | Default evaluated for that call | Explicit argument overrides the default |

Resolve a call in three passes: filter by viable argument count including defaults, rank conversions for the survivors, and confirm one candidate beats every rival in every argument. Most overload errors are found in the third pass.

## Check which overload uses the visible default

The [Microsoft Learn function overloading reference](https://learn.microsoft.com/en-us/cpp/cpp/function-overloading) describes selecting candidates based on arguments. The [default arguments reference](https://learn.microsoft.com/en-us/cpp/cpp/default-arguments) explains how an omitted trailing argument is supplied. The independent string and integer fixtures make selection visible.

```cpp
#include <cassert>
#include <iostream>
#include <string>

std::string ticket(int number, int copies = 1)
{
    return std::to_string(number) + ":" + std::to_string(copies);
}

std::string ticket(const std::string& value)
{
    return "label:" + value;
}

int main()
{
    assert(ticket(7) == "7:1");
    assert(ticket(7, 3) == "7:3");
    assert(ticket(std::string{"07"}) == "label:07");
    std::cout << ticket(7) << '\n';
}
```

The integer call can use the default second argument or explicitly supply it. The string call selects the other parameter type, preserving its leading zero. Adding another ticket overload with only an int parameter could make the one-integer call ambiguous because both candidates could accept it with the same conversion quality. Keep distinct tests for the omitted and explicit argument paths, and declare defaults where callers can see them.

## Avoid defaults that create overlapping viable calls

- Overloading two functions by return type only and expecting selection by result use.
- Writing a default for a non trailing parameter while a later parameter has none.
- Repeating a default argument value in the definition after the declaration.
- Expecting a runtime choice between overloads when selection is entirely compile time.
- Creating two candidates that each win one argument of a mixed call, making it ambiguous.
- Believing a default evaluated once at declaration replaces per call evaluation.

## Resolve simple overloaded calls for the exam

- Select an overload by argument count and conversion ranking.
- State that return type alone never overloads an ordinary function.
- Apply the trailing rule for default arguments.
- Locate defaults in declarations and never repeat them in definitions.
- Recognise ambiguous calls that no candidate wins outright.

## Verify the selected overload and its returned value

- Overloaded functions share a name and differ by parameter type list.
- Overload resolution uses argument count and conversions, never the return type alone.
- Default arguments fill omitted trailing parameters at the call site.
- Defaults are written once in a visible declaration and never repeated in the definition.
- Ambiguous calls with no best match are compile errors.
