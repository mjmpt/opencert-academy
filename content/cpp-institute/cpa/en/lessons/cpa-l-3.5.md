---
id: cpa-l-3.5
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-3.5]
lang: en
title: "Implementing recursion with base cases and call stacks"
summary: "A recursive function calls itself with a smaller argument toward a base case. Each call owns fresh parameters and locals on the call stack. The base case stops the descent and returns without another recursive call. Work after the recursive call runs during stack unwinding in reverse order. Unbounded recursion exhausts the stack and must be prevented by input guarantees."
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
## A recursive traversal needs a trustworthy stopping rule

A factorial helper multiplies its argument by a recursive call on one less, and a tree walker prints node labels in an order nobody predicted from the source layout. The first helper never terminates for zero input, and the walker output reverses the expected sequence because printing happens after the recursive calls. The repair names the base case for every input the contract allows and places the print deliberately before or after the recursive call to fix the output order.
## Recursive calls, base cases, and frames
### The recursive pattern: reduce, delegate, combine

A recursive function solves its problem by calling itself on a smaller instance and combining the returned subresult with the current step. Three parts make the pattern safe: a base case that answers directly without recursing, a reduction that moves every recursive argument toward the base case, and a combination step that uses the subresult. Factorial is the textbook shape: `n==0` returns 1, otherwise the function returns n times the call on n minus one. A summation helper follows the same skeleton with addition and a zero base. Removing any part breaks the pattern in a characteristic way: no base case means infinite descent, no reduction means the same call repeats, and no combination means the subproblem work is discarded.

Recursion depth equals the number of nested calls before the base case. Each activation owns its own parameters and locals, created on entry and destroyed on return, which is why a recursive factorial can hold different n values in simultaneous activations without interference. The set of live activations is the call stack, growing on each call and shrinking on each return. A depth bound keeps stack use finite, and tail like patterns where the recursive call is the final action can be optimised by some compilers without changing the logical trace. Exam items trace small depths by hand and ask for printed sequences or returned totals, and the stack listing method in this lesson answers them mechanically.

### Print placement decides output order

Statements before the recursive call run on the way down, in argument order from the outermost call inward. Statements after the recursive call run on the way up, in reverse order as the stack unwinds. A countdown printer that prints before recursing emits descending values, while the same printer with the print after the recursive call emits ascending values from the base case outward. That single placement choice is the most common recursion exam probe, and it generalises to tree traversals where visiting a node before or after its children defines preorder and postorder sequences. Tracing with an explicit stack table, one row per activation, prevents the intuitive left to right reading error that misorders unwinding output.

The base case activation also follows the placement rule. If the print sits after the recursive call but before the combine step, the base activation prints first on the way up. If the base case returns before any print statement in its activation, it contributes nothing to the output sequence. Both behaviours appear in the practice program, where a descending print before the recursive call and an ascending collection after it contrast in two helpers. Naming the phase of each statement, descent or unwinding, is the habit that makes either order predictable on sight.

### Termination contracts and stack limits

Every recursive function needs a termination argument its callers can check: a measure that strictly decreases on each recursive call and a base case reached when the measure hits its floor. Unsigned measures make the classic fault vivid, because decrementing an unsigned zero wraps to the largest value and the base test may never fire. Signed inputs outside the contract can break the measure in the same way, so validated entry points assert the precondition at the boundary. Infinite recursion exhausts the call stack and crashes the process, a failure mode with no handler recovery in ordinary code. Iterative rewrites avoid the stack cost for simple accumulation, while recursion remains clearest for tree shaped data whose depth is inherently variable.

Mutual recursion, where two functions call each other, follows the same descent rules with the base case reachable through either entry. The stack table method still applies, with activation rows alternating between the two functions. Tracer exercises at associate level stay within direct recursion on integers, strings, and small trees, and they reward the table method over intuition. The practice program traces a factorial style product with a printed descent log from a separate countdown helper, keeping the arithmetic result and the order demonstration in distinct functions so each trace stays short enough to verify by hand.

## Trace a recursive sum across a short array

The program computes a product recursively toward a base case at zero, prints a countdown on the descent phase, and returns an ascending sum built during unwinding.

```cpp
#include <iostream>
int productTo(int n) {
    if (n == 0) {
        return 1;
    }
    return n * productTo(n-1);
}
void countdown(int n) {
    if (n == 0) {
        return;
    }
    std::cout << n << " ";
    countdown(n-1);
}
int sumUp(int n) {
    if (n == 0) {
        return 0;
    }
    int rest = sumUp(n-1);
    return rest + 1;
}
int main() {
    int total = productTo(4);
    countdown(3);
    int raised = sumUp(3);
    std::cout << "| " << total << " " << raised << "\n";
    return 0;
}
```

The product helper descends through n values 4, 3, 2 and 1, each delegating to one less, until the activation with n equal to zero returns 1 from the base case. Unwinding multiplies successively: 1 times 1 gives 1 at the n equal to 1 level, times 2 gives 2, times 3 gives 6, and times 4 gives 24. The stored total prints 24. Each activation held its own n throughout, which the unwind multiplications prove because four different factors contributed in reverse nesting order.

The countdown helper prints on the descent phase before its recursive call, so it emits 3, 2 and 1 in that order, then the activation at zero returns silently and unwinding adds no prints. The sumUp helper recurses first, stores the subresult, and adds one per level during unwinding, returning 3 for an input of 3. The final printed segment after the countdown tokens is the separator, 24 and 3. Moving the countdown print after its recursive call would reverse the emitted sequence to 1, 2 and 3, which is the placement lesson in one move.

The program prints:

```text
3 2 1 | 24 3
```

### Comparison table

| Statement position | Phase | Example order for input 3 |
| --- | --- | --- |
| Before the recursive call | Descent | 3, then 2, then 1 |
| Base case returns first | Descent ends | No print from the zero activation |
| After the recursive call | Unwinding | 1, then 2, then 3 |
| Combine step uses subresult | Unwinding | Totals grow toward the outer call |
| Missing base case | Never ends | Stack exhaustion and a crash |

Draw one row per activation with its argument, its phase, and its return value. Descent rows fill top to bottom, unwinding rows resolve bottom to top, and any printed sequence must follow that table rather than source order.

## Recurse over a bounded prefix without reading past it

The [Microsoft Learn functions reference](https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp) explains ordinary function calls and returns. C++ Institute's [CPA syllabus](https://cppinstitute.org/cpa) includes implementing recursion. The adapted report demonstrates a clear base case followed by one smaller call.

```cpp
#include <cassert>
#include <cstddef>
#include <iostream>

int prefix_total(const int* values, std::size_t count)
{
    if (count == 0) {
        return 0;
    }
    return prefix_total(values, count - 1) + values[count - 1];
}

int main()
{
    const int values[]{2, 4, 8};
    assert(prefix_total(values, 0) == 0);
    assert(prefix_total(values, 1) == 2);
    assert(prefix_total(values, 3) == 14);
    std::cout << prefix_total(values, 3) << '\n';
}
```

Each active call reduces count by one before recursion and reads only its valid last index. The zero case returns without accessing the array. This interface assumes that the supplied count does not exceed the underlying array's extent. For large production inputs, consider an iterative traversal that does not allocate a stack frame for each item. Test the base case and the final total to catch both a missing stop and loss of one return value.

```oca-walkthrough
{
  "id": "cpa-l-3-5-flow",
  "platform": "C++ associate programming",
  "mode": "flow",
  "title": "Trace a recursive prefix total",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Reduce the prefix length"
    },
    {
      "id": "step1",
      "label": "Return at zero"
    },
    {
      "id": "step2",
      "label": "Combine results"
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
      "label": "Reduce the prefix length",
      "note": "The calls with counts three, two, and one each ask for a smaller prefix.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Return at zero",
      "note": "The empty prefix contributes zero and performs no indexing.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Combine results",
      "note": "The waiting calls add their valid elements and return fourteen.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Verify progress and check input bounds

- Omitting the base case so descent never stops and the stack is exhausted.
- Recursing on the same argument value instead of a reduced measure.
- Printing after the recursive call while expecting descent order output.
- Assuming activations share one parameter object across nested calls.
- Decrementing an unsigned measure past zero and wrapping to the largest value.
- Expecting a return from deep in the stack to skip the combine steps on the way up.

## Predict recursion and return order for the exam

- Trace descent and unwinding phases with a per activation table.
- Name the base case, reduction and combination parts of a recursive helper.
- Predict print order from placement before versus after the recursive call.
- Compute a small recursive product or sum by unwinding multiplications.
- State the stack exhaustion consequence of non terminating recursion.

## Check empty and nonempty prefixes

- A recursive function calls itself with a smaller argument toward a base case.
- Each call owns fresh parameters and locals on the call stack.
- The base case stops the descent and returns without another recursive call.
- Work after the recursive call runs during stack unwinding in reverse order.
- Unbounded recursion exhausts the stack and must be prevented by input guarantees.
