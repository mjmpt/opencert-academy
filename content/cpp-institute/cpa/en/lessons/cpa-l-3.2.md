---
id: cpa-l-3.2
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-3.2]
lang: en
title: "Typed and void functions with return statements"
summary: "The return type promises the type of value a typed function delivers to each caller. A void function promises no value and uses bare return only for early exit. Every path through a typed function must return a value of a compatible type. Locals are destroyed during return unwinding in reverse construction order. The return expression converts to the declared type before the caller resumes."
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
## A helper prints a value that the caller expects to receive

A scoring helper is declared to return int while one branch returns a double average and another branch falls through a loop that may run zero times. Callers store the result confidently and receive truncated or indeterminate values depending on the path. The repair aligns the declared type with every return expression, gives the zero iteration path its own return, and separates a purely reporting void routine from the typed helpers that feed it values.
## Typed returns and void side effects
### The return type as a contract

A typed function declares a non void return type, and every executed return supplies an expression that converts to that type. Callers are entitled to use that value as an expression of the declared type, so the declaration is a contract about both presence and kind of result. Returning a double from an int function truncates the fraction toward zero during the conversion to the return type. Returning an int from a double function widens it upward. Returning a string literal through a function declared to return std::string materialises a string object from the literal. The contract is checked at every return statement by the compiler, which is why a single mismatched branch fails the whole translation unit even when tests never take that branch.

Paths matter as much as expressions. A typed function whose branches all return values still breaks its contract if control can reach the closing brace through a zero iteration loop or an unchecked condition. Compilers warn about reaching the end of a non void function, and that warning identifies a genuine undefined behaviour risk when a caller uses the result. The disciplined shapes are a final return after the decision structure, or guards that each return so the remaining path ends in one obvious return. Exam items inspect every path for a missing return before they evaluate any expression values.

### Void functions and bare returns

A void function declares that no value is delivered, so its call appears as a statement rather than as part of an expression. Using a void call inside a larger expression, storing its result, or applying arithmetic to it is a compile error because there is no value to operate on. The function body may use bare `return;` for early exit and otherwise simply reaches its end. Nothing is converted at a bare return because no return type exists to convert toward. Reporting helpers, printers, and state changers are natural void functions, and they receive their inputs as parameters rather than delivering outputs through the return channel. Output parameters by reference or pointer are the alternative channel developed in the argument passing lessons.

The scenario reporter is void because its job is the act of printing, not the production of a value. The typed verdict helper from the return lesson remains the contrasting case: int return type, value on every path, conversion at every return. Exam items mix the two shapes in one stem and ask which calls compile in which contexts. The method is to read the declaration first: a void call can only stand alone as a statement, while a typed call can stand wherever a value of its declared type is usable.

### Return mechanics during exit

Executing a return statement evaluates the return expression first, then converts it to the declared return type, then destroys local objects in reverse construction order, and finally resumes the caller. That order is observable when locals have destructors that print, as class lessons demonstrate, and when the return expression calls a helper with its own side effects. A return that names a local object by value copies or moves it into the result, after which the local itself is destroyed. Returning a reference to a local is a different and dangerous pattern belonging to the pointer and reference lessons, where the returned handle outlives its pointee.

A function may contain many return statements, and the first one executed determines the delivered value. Guard style helpers exploit that freedom, returning a verdict at the first failed check and reserving the final return for the all passed path. The cost is path auditing, which the contract idea makes systematic: list every path, name its return or prove it cannot reach the end. The practice program shows one guard return and one final return in a typed helper, plus a void reporter with a bare return, all in one trace so the three mechanics sit side by side.

## Verify numeric return and a separate output action

The program combines a typed helper with a guard return and a final return, and a void reporter with a bare early return, printing the delivered values and the reporting sequence together.

```cpp
#include <iostream>
int score(int raw) {
    if (raw < 0) {
        return 0;
    }
    return raw / 2;
}
void announce(int value) {
    if (value == 0) {
        std::cout << "zero ";
        return;
    }
    std::cout << "positive ";
}
int main() {
    int a = score(-4);
    int b = score(9);
    announce(a);
    announce(b);
    std::cout << a << " " << b << "\n";
    return 0;
}
```

The score helper receives `-4` on the first call, the guard condition is true, and the return delivers integer 0, converting nothing because the literal is already int. The second call receives 9, the guard passes, and the final return performs integer division, delivering 4 with the fraction discarded by integer division rather than by return conversion. Both calls deliver an int on every path because the only paths are the guard return and the final return, and the loop free body has no fall through path.

The announce helper receives 0 first, prints zero, and returns bare before the positive print can run. It then receives 4, fails the guard test, and prints positive after the block. The caller stores both score results before the announcements, so the printed line order is zero, positive, then the stored values 0 and 4. Any attempt to store the result of announce into an int variable would be a compile error, because the void declaration promises no delivered value.

The program prints:

```text
zero positive 0 4
```

### Comparison table

| Feature | Typed function | Void function |
| --- | --- | --- |
| Declaration return type | int, double, string and similar value types | void |
| Return statement | `return expression;` with conversion | Bare `return;` or fall through |
| Call used as a value | Yes, in expressions of the declared type | No, statement position only |
| Missing return on a path | Undefined behaviour when result is used | Normal exit, no value promised |
| Typical job | Compute and deliver a verdict | Report, print or change state |

Read the declared return type before tracing any body. The declaration decides whether a value exists at the call site, which return spellings are legal, and whether a missing return is a contract breach.

## Reuse a returned amount before displaying it

The [Microsoft Learn return reference](https://learn.microsoft.com/en-us/cpp/cpp/return-statement-cpp) describes returning an expression or using a bare return in a void function. The fixture verifies a returned number separately from formatting output.

```cpp
#include <cassert>
#include <iostream>
#include <sstream>

int remaining(int capacity, int reserved)
{
    return capacity - reserved;
}

void emit(std::ostream& out, int units)
{
    if (units == 0) {
        return;
    }
    out << units;
}

int main()
{
    const int available = remaining(12, 4);
    std::ostringstream line;
    emit(line, 0);
    assert(line.str().empty());
    emit(line, available);
    assert(available == 8 && line.str() == "8");
    std::cout << line.str() << '\n';
}
```

The typed function returns a value that the caller can reuse. The void operation writes that value only when the fixture's policy says to emit it. If the calculator printed the number instead of returning it, the caller could not use that printed text as an integer expression. The test for zero confirms that the bare return prevents any output on that path.

## Keep computation distinct from display formatting

- Letting one branch of a typed function reach the closing brace without returning.
- Storing the result of a void call as if a value had been delivered.
- Returning a floating expression from an int function and expecting rounding.
- Writing a bare return in a typed function or a valued return in a void function.
- Forgetting that locals are destroyed during return unwinding before the caller resumes.
- Auditing only the happy path returns and missing the zero iteration fall through path.

## Classify function return forms for the exam

- State the contract made by a declared return type.
- Audit every path of a typed function for a delivered value.
- Distinguish valued return from bare return legality by declaration.
- Trace conversion of a return expression to the declared type.
- Identify call contexts that a void function cannot appear in.

## Test output and returned values independently

- The return type promises the type of value a typed function delivers to each caller.
- A void function promises no value and uses bare return only for early exit.
- Every path through a typed function must return a value of a compatible type.
- Locals are destroyed during return unwinding in reverse construction order.
- The return expression converts to the declared type before the caller resumes.
