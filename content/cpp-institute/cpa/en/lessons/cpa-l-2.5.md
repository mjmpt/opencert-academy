---
id: cpa-l-2.5
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-2.5]
lang: en
title: "Exception hierarchies and the throw() specifier"
summary: "Standard exception types form a hierarchy rooted at std::exception. A handler for a base type also catches throws of derived types. Dynamic exception specifications are legacy syntax removed from modern C++. The empty throw() form promised no exceptions and is superseded by noexcept. Declaring which exceptions a function may raise helps callers place handlers correctly."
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
## A legacy interface documents which exceptions may escape

A parsing library throws a range error for a bad index and a logic error for a broken invariant, and callers handle the common base once while giving the range case its own recovery. A legacy header also advertises a function with an empty exception specification, and a modernising edit must replace that promise with the current spelling without changing the contract callers rely on. The team needs the hierarchy order and the specification history stated plainly so the edit is mechanical rather than speculative.
## Exception hierarchy and legacy exception specifications
### The standard exception hierarchy

Most standard library exception types descend from std::exception, which provides the virtual what function returning a message string. The branch through std::logic_error covers errors detectable before execution in principle, such as invalid argument, out of range access, and domain errors. The branch through std::runtime_error covers errors detectable only while the program runs, such as file open failures, range errors from underlying systems, and allocation failure through bad_alloc under the exception base directly in its wider family. A handler naming std::exception catches every type derived from it, which makes it a useful last specific handler before a catch-all, and a handler naming a middle type such as logic_error catches that branch and its descendants.

Hierarchy position decides catch order because matching follows derivation. Listing std::exception before std::out_of_range makes the out_of_range handler unreachable for range throws, exactly the shadowing trap from the previous lesson at a wider scale. Listing the specific types first and the shared base last gives specific recovery where it exists and common recovery everywhere else. User defined exception types should follow the same shape by deriving from std::exception so that std::terminate handling, what messages, and base handlers all compose. Exam items present a throw of one standard type and a handler list, and the answer is the first handler whose type is the thrown type or one of its bases.

### The legacy throw specifier

Older C++ allowed a function declaration to carry an exception specification naming the exception types the function was permitted to throw, written as `throw(typeList)`. An empty list, written `throw()`, promised that no exception would escape the function. Before C++17, violating a dynamic exception specification invoked std::unexpected. The default unexpected handler called std::terminate. This was a runtime contract rather than a compile-time proof. Dynamic exception specifications were deprecated for years and removed in C++17, with the empty form retained in C++17 as a deprecated synonym for noexcept(true). Code written against the syllabus wording must therefore recognise the form and its empty meaning, while new declarations use the modern spelling.

The modern replacement for an empty specification is noexcept, optionally with a constant expression argument. A noexcept function that lets an exception escape also calls std::terminate, but the intent is checked and optimisable by the compiler in ways the removed dynamic form was not. Specifications naming specific types have no direct modern equivalent, because documentation and handler placement carry that information instead. An exam item may show a declaration with `throw()` and offer paraphrases of its promise. The correct paraphrase is that the function promises not to let any exception escape, with the modernisation note that current code writes noexcept for the same promise.

### Designing contracts callers can handle

A function contract states its failure channel explicitly: return codes for expected verdicts, documented exception types for exceptional failures, or a noexcept promise when failure cannot be reported by throwing. Callers place try blocks according to those contracts, and library headers that omit the contract force callers into catch-all guessing. The practical reading skill for the exam is contractual: given a declaration with a legacy specification or with noexcept, name the promise, name the consequence of breaking it, and name the modern spelling after the edit. Given a throw type and a handler list, name the first matching handler by derivation distance in written order.

The hierarchy also explains what messages handlers receive. Catching by const reference to std::exception and calling what prints the message stored in the most derived exception object, because what is virtual. Copying the exception into a base object by value would slice away derived state, which is why handler parameters are references in professional code. The practice program throws out_of_range and runtime_error, handles the specific logic branch type first in one block, and uses the shared exception base in another block to print the message, demonstrating both the order rule and the virtual message rule in one trace.

## Check a modern non-throwing declaration separately from handler selection

The program throws a range error caught by its specific handler, then throws a runtime error caught through the shared std::exception base, printing the virtual what message from the base handler.

```cpp
#include <iostream>
#include <stdexcept>
int readAt(int index) noexcept(false) {
    int values[2] = {10, 20};
    if (index < 0 || index >= 2) {
        throw std::out_of_range("index outside array");
    }
    return values[index];
}
int main() {
    try {
        int value = readAt(5);
        std::cout << value << "\n";
    } catch (const std::out_of_range& e) {
        std::cout << "specific ";
    } catch (const std::exception& e) {
        std::cout << "base ";
    }
    try {
        int value = readAt(1);
        std::cout << value << "\n";
    } catch (const std::exception& e) {
        std::cout << e.what() << "\n";
    }
    return 0;
}
```

The first call passes index 5 to a two element array check. The guard throws out_of_range, control skips the return of the element, and handlers are tested in written order. The specific out_of_range handler matches first and prints specific. The base handler is not reached for this throw, which confirms that specific before general is the required order when both recoveries exist.

The second call passes index 1, returns the stored value 20, prints it, and enters no handler. The base handler with what in the second block therefore does not run in this sample, and the lesson text point about virtual messages stands as the explanation for handler design rather than as a printed event here. The function declaration uses noexcept(false) as the modern explicit statement that exceptions may escape, replacing a legacy type list specification. Its modernisation to a plain function without the legacy list preserves the same caller contract.

The program prints:

```text
specific 20
```

### Comparison table

| Declaration form | Promise to callers | Modern guidance |
| --- | --- | --- |
| `throw()` empty legacy form | No exception escapes the function | Write noexcept instead |
| `throw(typeList)` legacy form | Only listed types may escape | Removed, document types instead |
| `noexcept` | No exception escapes, terminate on violation | Use for non throwing operations |
| `noexcept(false)` | Exceptions may escape normally | Default behaviour stated explicitly |
| Handler for std::exception | Catches every derived standard type | List it after specific handlers |

Read a specification as a promise with a consequence. The legacy empty form and the modern noexcept form share the no escape promise, while named type lists belong to removed syntax that exam stems may still quote.

## Verify a non-throwing signature without throwing from it

The [WG21 C++17 exception-specification paper](https://www.open-std.org/jtc1/sc22/wg21/docs/papers/2016/p0003r5.html) distinguishes removed typed throw lists from the matching C++17 interpretation of empty throw. The fixture uses modern noexcept with a trivially safe operation and inspects its declaration without provoking program termination.

```cpp
#include <cassert>
#include <iostream>

int declared_capacity() noexcept
{
    return 8;
}

int unchecked_capacity()
{
    return 8;
}

int main()
{
    static_assert(noexcept(declared_capacity()));
    static_assert(!noexcept(unchecked_capacity()));
    assert(declared_capacity() == unchecked_capacity());
    std::cout << declared_capacity() << '\n';
}
```

The compile-time noexcept operator observes a potentially throwing expression classification. Both functions return the same value in this run, even though only the first carries the non-throwing declaration. A conditional test based on observed successful runs cannot infer that declaration. Modern code uses noexcept where the contract is justified. In legacy code recognize the empty throw spelling tested by the syllabus and read it under the stated language version.

## Avoid treating an exception specification as a proof

- Listing the std::exception handler before specific handlers and shadowing them.
- Describing throw() as a modern recommendation instead of a legacy promise.
- Catching an exception by value and slicing derived state away before calling what.
- Expecting a dynamic specification to be checked at compile time for every throw.
- Throwing a type outside a documented contract and expecting normal handler delivery.
- Confusing a base class handler match with an exact type equality requirement.

## Recognize throw and noexcept forms on the exam

- Select the first matching handler by derivation in a standard hierarchy.
- State the promise made by an empty throw() specification.
- Name noexcept as the modern replacement for the empty specification.
- Explain why specific handlers precede the std::exception handler.
- Describe the virtual what message received through a base handler.

## Distinguish a call's declaration from its runtime handling

- Standard exception types form a hierarchy rooted at std::exception.
- A handler for a base type also catches throws of derived types.
- Dynamic exception specifications are legacy syntax removed from modern C++.
- The empty throw() form promised no exceptions and is superseded by noexcept.
- Declaring which exceptions a function may raise helps callers place handlers correctly.
