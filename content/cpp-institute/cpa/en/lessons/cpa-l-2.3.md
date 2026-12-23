---
id: cpa-l-2.3
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-2.3]
lang: en
title: "The return statement as a function exit"
summary: "return ends a value returning function and supplies the result to the caller. A bare return ends a void function and may appear as an early guard exit. Execution after a return in the same block is unreachable. Local objects are destroyed on return, in reverse order of construction. Falling off the end of a value returning function is undefined behaviour."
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
## An early return bypasses a later report action

A validation helper checks a record field by field and must stop at the first bad field, while a dispatcher must hand a computed score back to its caller. A draft lets execution continue past the first failure and overwrite the verdict, and a second function reaches its closing brace without producing the promised score. The repair uses early returns as guards and gives every path of a typed function exactly one meaning: return a value or do not fall through.
## Return paths and value construction
### return with a value

In a function whose return type is not void, `return expression;` evaluates the expression, converts the result to the declared return type, destroys local objects as the function exits, and resumes execution in the caller with the converted value. The conversion follows the same rules as assignment to a variable of the return type, including truncation when a double expression returns from an int function. A return statement may appear in several places in one function, and the first one executed wins because it ends the call. Multiple returns are natural in guard style code where each check either proves an early verdict or passes control to the next check. The value expression is evaluated exactly once at the moment the return executes.

Falling off the end of a non void function without a return is undefined behaviour when the caller uses the result, with the sole special case of main where reaching the closing brace is equivalent to returning zero. Compilers warn about control reaching the end of a non void function, and that warning must be treated as an error in reviewed code. A function that promises int must return on every path that can complete normally, including paths through loops that might run zero times. Structuring verdict code with an initial result and explicit returns on each branch makes the promise auditable line by line.

### Bare return in void functions

A function declared to return void uses a bare `return;` to exit early without a value, and reaching the closing brace exits equivalently. Guard clauses are the standard use: when a precondition fails, a void function logs or cleans up and returns at once instead of wrapping the real work in a deep else nest. The bare return still destroys local objects during exit, so resource handling written as destructors runs correctly on early paths as well as on the natural end. A bare return in a value returning function is a compile error, and a value return in a void function is also a compile error, because the two contracts are different types of promise.

Return from main carries process meaning. Returning from main with value zero signals success to the operating system, and a nonzero value signals failure by convention. Recent standards specialise main as the one function where falling off the end returns zero, which the main conventions lesson develops. For ordinary functions in this lesson, the exit meaning is purely local control flow: the caller resumes with the returned value or with no value for void functions. Exam traces place returns inside branches and loops and ask for the printed sequence, and the correct trace stops the simulation of that call at the first executed return.

### Unreachable code and exit order

Statements after a return in the same execution path never run, because control has already left the function. Code placed after an unconditional return in a block is unreachable, and compilers may warn about it. Reachability is path sensitive: a statement after an if block that contains a return is reachable whenever the if condition was false, so it is not dead code. Tracing returns therefore requires branch awareness. An unconditional return at block top makes the rest of the block dead, while a conditional return makes the rest of the block the continuation for the false path. Both patterns appear in the practice program, where the guard return runs only on the bad field path.

Destruction order on return unwinds locals in reverse construction order before the caller resumes. Observable output from destructors therefore appears immediately after the return point in execution order, which class oriented traces rely on. The return value expression itself is evaluated before those destructors for locals that are not part of the returned object, under the sequenced rules for the return statement. For associate level tracing, the operational rule is simple: evaluate the return expression, destroy locals in reverse order, then continue in the caller. Early return guards that skip later processing must still respect that order, and writing guards before side effects that need cleanup keeps the order effortless.

## Check the early fallback against a normal result

The program returns a verdict from a typed helper at the first bad field, exits early from a void reporter on a zero count, and shows a statement after a conditional return running only on the passing path.

```cpp
#include <iostream>
int verdict(int first, int second) {
    if (first <= 0) {
        return -1;
    }
    if (second <= 0) {
        return -2;
    }
    return 7;
}
void report(int count) {
    if (count == 0) {
        std::cout << "empty ";
        return;
    }
    std::cout << "full ";
}
int main() {
    int a = verdict(4, 0);
    int b = verdict(3, 5);
    report(0);
    report(2);
    std::cout << a << " " << b << "\n";
    return 0;
}
```

The verdict helper receives first 4, which passes the first guard, and second 0, which fails the second guard and returns `-2` at once. The final return of 7 is unreachable on that call because control already left the function. The second call passes both guards and reaches the final return, producing 7. The two stored values print as `-2` and `7`, showing that the first executed return determines the result of each call independently. There is no shared state between calls to confuse the trace.

The report helper prints empty and returns immediately when count is zero, so no full text appears for that call. With count 2 the guard condition is false, no return runs inside the branch, and execution continues to the full print after the block. The printed sequence is therefore empty, then full, then the two verdict numbers on the same line. If the bare return were deleted, the zero call would print empty followed immediately by full, which is the overwritten verdict defect from the scenario in miniature.

The program prints:

```text
empty full -2 7
```

### Comparison table

| Situation | Return form | Caller receives |
| --- | --- | --- |
| Typed function with a verdict | `return verdictValue;` | The converted verdict value |
| Void function guard failure | Bare `return;` | Immediate resumption, no value |
| All guards pass in a typed helper | Final `return successValue;` | The success value |
| Void function reaching its end | No return statement needed | Normal resumption |
| main reaching its end | Implicit zero in modern C++ | Success status to the operating system |

At each return, name three things: the value handed over or the absence of one, the locals destroyed during exit, and the statement where the caller resumes. A trace that names all three cannot confuse early exits with branch skips.

## Separate returning a fallback from constructing the normal result

The [Microsoft Learn return statement reference](https://learn.microsoft.com/en-us/cpp/cpp/return-statement-cpp) describes transfer of control and the result expression. The sample tracks a side effect that should occur only for a valid report count.

```cpp
#include <cassert>
#include <iostream>

int eligible(int count, int& accepted)
{
    if (count <= 0) {
        return 0;
    }
    ++accepted;
    return count;
}

int main()
{
    int accepted{0};
    assert(eligible(0, accepted) == 0);
    assert(accepted == 0);
    assert(eligible(4, accepted) == 4);
    assert(accepted == 1);
    std::cout << accepted << '\n';
}
```

The early return produces the fallback without changing accepted. The valid path advances the count before returning its value. Testing only the return would miss an update moved before the guard. If the function later owns a local resource whose lifetime ends at return, normal scope exit destroys that local object. Design the cleanup contract so the caller does not need to infer it from which return statement ran.

## Trace cleanup on a regular function exit

- Letting a typed function fall off its end on a zero iteration path.
- Continuing processing after a failed guard because the early return was omitted.
- Writing a value return in a void function or a bare return in a typed function.
- Calling code after an unconditional return reachable and expecting it to run.
- Forgetting that the return expression converts to the declared return type.
- Expecting locals to survive the return that destroys them during exit.

## Predict the returned value and skipped block

- Trace first executed return wins behaviour in guard style helpers.
- State the consequence of falling off a non void function.
- Distinguish bare return in void functions from value return in typed functions.
- Recognise unreachable statements after an unconditional return.
- Name the caller resumption point after each kind of return.

## Verify results and the number of completed actions

- return ends a value returning function and supplies the result to the caller.
- A bare return ends a void function and may appear as an early guard exit.
- Execution after a return in the same block is unreachable.
- Local objects are destroyed on return, in reverse order of construction.
- Falling off the end of a value returning function is undefined behaviour.
