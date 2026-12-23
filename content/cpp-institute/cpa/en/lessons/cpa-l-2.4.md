---
id: cpa-l-2.4
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-2.4]
lang: en
title: "Exception handling with try, catch and throw"
summary: "A try block guards statements that may throw, and throw raises an exception object. Execution transfers to the first matching catch handler in written order. A catch-all handler written with ellipsis must be last. Catch handlers match by type compatibility, including base class handlers for derived throws. An uncaught exception terminates the program, so handlers must match real failure modes."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/try-throw-and-catch-statements-cpp
    title: "try, throw, and catch Statements (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["try block", "catch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A batch distinguishes a bad request from an unexpected failure

A file loader throws a typed error when the file cannot be opened and another typed error when the contents are malformed. Without handlers the program dies at the first missing file, and error text gives the operator no hint about recovery. The loader needs throw points at the failure sites, ordered handlers that give specific recovery first, and a catch-all last resort that reports and stops rather than pretending recovery succeeded.
## Try blocks, thrown objects, and matching handlers
### try blocks and throw expressions

A try block encloses statements that might throw, followed by one or more catch handlers. The throw expression creates an exception object of the thrown type, usually by value, and transfers control out of the try block at once, skipping the remaining statements in the block. Local objects in scopes unwound by the throw are destroyed during transfer, which is why resource owning types pair naturally with exceptions. Code after a throw in the same path is unreachable for that execution. Throwing a literal such as an int is legal C++ and appears in syllabus examples, while production code prefers exception class objects that carry messages, often derived from std::exception. The thrown type, not the throw site text, is what handlers match against.

Execution inside a try block proceeds normally until a throw, a function call that throws, or an operation that raises an exception such as a failed allocation or a checked string access. Only the matching handler path changes control flow; an exception that no following handler matches continues propagating to the caller of the function containing the try block. That propagation is the mechanism that lets a low level helper signal failure without knowing the recovery policy of its caller. Exam traces follow the throw point, skip to the handler list, and select the first matching handler in written order, ignoring later handlers even when they look more specific.

### catch matching order and the catch-all

Each catch handler names a parameter type, and handlers are tested in written order against the thrown exception type. A handler matches when the thrown type is the handler type or is derived from it in a compatible way, with the usual qualification conversions for references and pointers. Because the first match wins, a base class handler placed before a derived class handler will capture derived exceptions and the derived handler becomes unreachable for those throws. Ordering handlers from most specific to most general is therefore a correctness rule, not a style preference. The catch-all form `catch(...)` matches every exception type and is legal only as the last handler for its try block, because any handler after it could never be reached.

Handlers commonly take the exception by const reference, avoiding a copy while forbidding modification of the caught object through that handle. A handler may log, recover, substitute a default, clean up, or rethrow. A bare rethrow written as `throw;` inside a handler propagates the current exception object itself, preserving its original dynamic type, while `throw exceptionObject;` copies a new object of the possibly sliced static type. That distinction between rethrowing the active exception and throwing a fresh object is a frequent exam probe. The catch-all handler in production code logs and either rethrows or terminates deliberately, because swallowing an unknown exception and continuing usually hides corruption.

### Propagation and termination

If no handler in the current function matches, the exception propagates out of the function after destroying its locals, to the caller, and so on until a matching handler is found or the exception escapes main. An exception that escapes main calls std::terminate and the program ends without normal cleanup of the kind handlers provide. That terminal behaviour is why library style code documents which exceptions its functions may throw and why application code places a top level handler around the risky region. Stack unwinding order destroys locals from the innermost scope outward, which traces can observe through destructor output in class oriented examples.

Exceptions are for exceptional conditions, not for routine control flow or for expected validation branches that occur on every run. Using throw for a normal empty input check forces the expensive unwinding path onto a common case and hides the logic from branch tracing. Return codes and guard returns from the previous lesson remain the right tool for predictable verdicts. The exam nevertheless expects fluent tracing of throw, matching, skipping, and propagation, because the syllabus lists the mechanism as a core objective. Fluency means following one throw through handler order and naming the exact statement where execution resumes in every branch.

## Catch the precise domain failure and observe a fallback

The program throws two different exception types from one loader, handles the specific type first, falls back to a general handler, and shows the statements after a throw being skipped.

```cpp
#include <iostream>
#include <stdexcept>
#include <string>
std::string load(int mode) {
    if (mode == 1) {
        throw std::runtime_error("open failed");
    }
    if (mode == 2) {
        throw std::out_of_range("bad index");
    }
    return "loaded";
}
int main() {
    int seen = 0;
    try {
        std::string text = load(1);
        ++seen;
        std::cout << text << "\n";
    } catch (const std::out_of_range& e) {
        std::cout << "range ";
    } catch (const std::runtime_error& e) {
        std::cout << "runtime ";
    } catch (...) {
        std::cout << "unknown ";
    }
    try {
        std::string text = load(3);
        ++seen;
        std::cout << text << "\n";
    } catch (...) {
        std::cout << "unknown ";
    }
    std::cout << seen << "\n";
    return 0;
}
```

The first try block calls load with mode 1, which throws a runtime_error before returning. Control leaves the try block at once, so the increment of seen and the print of text inside that block never run. Handlers are tested in written order: out_of_range does not match a runtime_error, runtime_error matches, and the handler prints runtime. The catch-all is not reached because the first match wins. Seen remains zero after this block.

The second try block calls load with mode 3, which passes both throw tests and returns loaded. The increment runs, seen becomes one, and loaded prints. The catch-all handler for that block does not run because no exception occurred. The final printed line is therefore runtime on its own line followed by loaded and one on the next printed sequence as laid out in the output block. The values prove the two core rules at once: a throw skips the rest of its try block, and a normal return runs the block to completion with no handler involvement.

The program prints:

```text
runtime loaded
1
```

### Comparison table

| Event | Control path | Statements skipped or run |
| --- | --- | --- |
| Throw inside try | First matching catch handler runs | Rest of the try block is skipped |
| No throw inside try | Block completes normally | Every statement in the block runs |
| Specific handler listed first | Matched before general handlers | Later handlers do not run for that throw |
| Catch-all listed last | Matches any unmatched exception type | Specific handlers still win when listed first |
| No matching handler | Propagates to the caller | Locals are destroyed during unwinding |

Trace with three questions in order: where was the throw, which handler types were tested before the match, and which statements were skipped. The catch-all position is decided by that order, and it must be last to remain reachable.

## Verify that a specific handler runs before a base handler

The [Microsoft Learn exception handling reference](https://learn.microsoft.com/en-us/cpp/cpp/try-throw-and-catch-statements-cpp) describes moving control from a throw to a matching handler. Use two known standard exception subclasses to exercise the handler sequence.

```cpp
#include <cassert>
#include <iostream>
#include <stdexcept>
#include <string>

std::string classify(int value)
{
    try {
        if (value < 0) {
            throw std::invalid_argument("negative value");
        }
        if (value > 8) {
            throw std::runtime_error("capacity exceeded");
        }
        return "accepted";
    } catch (const std::invalid_argument&) {
        return "invalid";
    } catch (const std::exception&) {
        return "failed";
    }
}

int main()
{
    assert(classify(-1) == "invalid");
    assert(classify(9) == "failed");
    assert(classify(8) == "accepted");
    std::cout << classify(-1) << '\n';
}
```

Both exception types derive from std::exception, so putting the base first would mask the specific classification. Catching by const reference preserves the dynamic object without copying it. The success path never enters any handler. Use exact expected classifications rather than considering any caught error acceptable. A catch-all is appropriate only where the boundary can handle or propagate genuinely unknown exceptions.

```oca-walkthrough
{
  "id": "cpa-l-2-4-flow",
  "platform": "C++ associate programming",
  "mode": "flow",
  "title": "Match thrown exceptions in handler order",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Check the narrow handler"
    },
    {
      "id": "step1",
      "label": "Use the base handler next"
    },
    {
      "id": "step2",
      "label": "Keep the normal result separate"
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
      "label": "Check the narrow handler",
      "note": "An invalid_argument matches the first catch and is reported as invalid.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Use the base handler next",
      "note": "A runtime_error skips the narrow catch and matches std::exception.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Keep the normal result separate",
      "note": "A valid input returns accepted without invoking a catch.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Choose catch order before broad handlers

- Placing a base class handler before the derived handler it shadows for derived throws.
- Writing catch-all anywhere but last, making later handlers unreachable.
- Expecting statements after a throw inside the try block to run for that call.
- Catching by value and slicing a derived exception into its base type unexpectedly.
- Swallowing an unknown exception in a catch-all and continuing as if recovery happened.
- Using exceptions for routine validation that occurs on every normal run.

## Match exception types to handlers for the exam

- Follow a throw to the first matching catch handler in written order.
- State that catch-all must be the last handler of its try block.
- Distinguish bare rethrow from throwing a new exception object.
- Name the statements skipped when a throw unwinds a try block.
- Explain propagation when no local handler matches.

## Test success, known errors, and propagation separately

- A try block guards statements that may throw, and throw raises an exception object.
- Execution transfers to the first matching catch handler in written order.
- A catch-all handler written with ellipsis must be last.
- Catch handlers match by type compatibility, including base class handlers for derived throws.
- An uncaught exception terminates the program, so handlers must match real failure modes.
